// @File subscribers.go
// @Description MQTT主题订阅管理
// @Author  wuhanqin
// @Create  2024/8/8 11:38

package mqtthandler

import (
	"context"
	"encoding/json"
	"runtime/debug"
	"sync"

	"git.utapp.cn/das-go/internal/das-config-server/api"
	"git.utapp.cn/das-go/internal/das-config-server/common"
	conf "git.utapp.cn/das-go/internal/das-config-server/go-control/config"
	goControlMqtt "git.utapp.cn/das-go/internal/das-config-server/go-control/mqtt"
	goControlRedis "git.utapp.cn/das-go/internal/das-config-server/go-control/redis"
	goControlService "git.utapp.cn/das-go/internal/das-config-server/go-control/service"
	"git.utapp.cn/das-go/internal/das-config-server/service"
	"git.utapp.cn/das-go/internal/das-config-server/service/srv_interface"
	"git.utapp.cn/das-go/internal/pkg/datasource"

	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/log"
	mqtt "github.com/eclipse/paho.mqtt.golang"
)

const (
	ZNYFK_ACQ_YX                 = "ZNYFK_ACQ_YX"                  // 遥信数据主题
	UIOT_HB_T30_CLOSE_RING_ALARM = "/UIOT/HB/T30/CLOSE_RING_ALARM" // 合环告警主题
	PW_GRID_ACQ_YKREQ            = "PW_GRID_ACQ_YKREQ"             // 并网控制指令主题
)

var (
	srvOnce           sync.Once
	autoBalanceSvcIns srv_interface.AutoBalanceService
	ringAlarmSvcIns   srv_interface.RingAlarmService
	blackStartSvcIns  srv_interface.BlackStartService
	// bsMsgLocks 按 microgridMrid 串行化"自平衡-黑启动"状态消息处理, 保证同微网消息时序
	// MQTT 回调线程不能被业务逻辑阻塞(否则数采YK应答等回调无法处理,导致 waitForControlResults 误超时)
	bsMsgLocks sync.Map // map[string]*sync.Mutex, key=MicrogridMrid
)

// initServices 包级初始化：只执行一次 service.NewService()，避免每次消息都新建临时结构
func initServices() error {
	var initErr error
	var bsErr error
	srvOnce.Do(func() {
		srv := service.NewService()
		autoBalanceSvcIns, initErr = srv.AutoBalanceService()
		if initErr != nil {
			return
		}
		ringAlarmSvcIns = srv.RingAlarmService()
		blackStartSvcIns, bsErr = srv.BlackStartService()
		if bsErr != nil {
			initErr = bsErr
			return
		}
	})
	// 双重检查：如果 Once 已执行但自平衡服务仍为 nil（之前初始化失败），尝试重新初始化
	if autoBalanceSvcIns == nil {
		srv := service.NewService()
		autoBalanceSvcIns, initErr = srv.AutoBalanceService()
		if initErr != nil {
			return initErr
		}
		ringAlarmSvcIns = srv.RingAlarmService()
		blackStartSvcIns, bsErr = srv.BlackStartService()
		if bsErr != nil {
			return bsErr
		}
	}
	return initErr
}

// RegistrySubscribers 添加要订阅的主题
func RegistrySubscribers(ctx context.Context, mtClient mqtt.Client) error {
	// 获取服务实例（包级缓存，只初始化一次）
	if err := initServices(); err != nil {
		return err
	}

	// 定义要订阅的主题和QoS级别
	topics := map[string]byte{
		ZNYFK_ACQ_YX:                 1, // QoS 1: 至少一次
		UIOT_HB_T30_CLOSE_RING_ALARM: 1, // QoS 1: 至少一次，合环告警主题
		PW_GRID_ACQ_YKREQ:            1, // QoS 1: 至少一次，并网控制指令

	}

	for topic, qos := range topics {
		token := mtClient.Subscribe(topic, qos, func(client mqtt.Client, msg mqtt.Message) {
			handleMqttMessage(msg.Topic(), msg.Payload(), ringAlarmSvcIns, blackStartSvcIns)
		})

		// 等待订阅完成
		if token.Wait() && token.Error() != nil {
			log.Errorf("订阅主题 %s 失败: %v", topic, token.Error())
			return token.Error()
		}
		log.Infof("成功订阅主题: %s, QoS: %d", topic, qos)
	}

	// 订阅遥控响应主题（go-control模块）- 统一处理所有数采响应（遥控、总召、参数）
	if err := subscribeYkResponse(mtClient); err != nil {
		return err
	}

	// 订阅自平衡-黑启动协同消息
	if err := subscribeAutoBalanceBlackStart(mtClient); err != nil {
		return err
	}

	return nil
}

// subscribeYkResponse 订阅数采遥控响应消息
func subscribeYkResponse(mtClient mqtt.Client) error {
	// 获取Redis工具实例
	redisCli, err := datasource.GetRedisManager().GetClient("DB0")
	if err != nil {
		log.Errorf("获取Redis客户端失败: %v", err)
		return err
	}

	// 创建go-control的Redis客户端包装器（使用底层原生Redis Client）
	redisUtil := goControlRedis.NewClient(redisCli.Client)

	// 创建MQTT客户端包装器
	mqttClient := goControlMqtt.NewClientWithExisting(mtClient)

	// 创建数采服务实例
	acqService := goControlService.NewAcqService(redisUtil, mqttClient)

	// 订阅数采响应主题
	handler := func(client mqtt.Client, message mqtt.Message) {
		acqService.HandleAcqResponse(message)
	}

	token := mtClient.Subscribe(conf.MqttTopicZNYFKAcqYkRsp, 1, handler)
	if token.Wait() && token.Error() != nil {
		log.Errorf("订阅数采响应主题 %s 失败: %v", conf.MqttTopicZNYFKAcqYkRsp, token.Error())
		return token.Error()
	}

	log.Infof("成功订阅数采响应主题: %s, QoS: 1", conf.MqttTopicZNYFKAcqYkRsp)
	return nil
}

// subscribeAutoBalanceBlackStart 订阅自平衡-黑启动协同消息
// 关键设计: MQTT 回调必须立即返回, 不能阻塞 MQTT 分发 goroutine
// 原因: paho mqtt 默认所有回调串行执行于同一分发 goroutine, 若此回调阻塞(如同步等数采 YK 应答),
//
//	会导致 subscribeYkResponse 等其他订阅的回调无法被处理, 引发死锁/超时误判.
//
// 方案: handler 内 goroutine 化 + 按 microgridMrid 加锁保持同微网消息时序.
func subscribeAutoBalanceBlackStart(mtClient mqtt.Client) error {
	topic := common.AUTO_BALANCE_BLACK_START_STATE

	handler := func(client mqtt.Client, msg mqtt.Message) {
		// 1. 复制 payload: mqtt.Message 释放后底层 buffer 不可访问, 必须先拷贝
		payloadCopy := append([]byte(nil), msg.Payload()...)
		topicCopy := msg.Topic()

		// 2. 解析 microgridMrid 仅用于加锁决策, 解析失败也需立即返回
		var probe api.BlackStartStateMessage
		mrid := ""
		if err := json.Unmarshal(payloadCopy, &probe); err == nil {
			mrid = probe.MicrogridMrid
		} else {
			log.Errorf("[自平衡-黑启动协同] 解析消息失败! 错误=%v", err)
			return
		}
		if mrid == "" {
			log.Errorf("[自平衡-黑启动协同] 消息 microgridMrid 为空, 丢弃 payload=%s", string(payloadCopy))
			return
		}

		// 3. 按 microgridMrid 取串行锁 (LoadOrStore 保证 map 写入原子性)
		lockI, _ := bsMsgLocks.LoadOrStore(mrid, &sync.Mutex{})
		lock := lockI.(*sync.Mutex)

		// 4. 启动 goroutine, 持锁执行实际业务
		//    panic-safe: 单条消息异常不影响 MQTT 回调线程与同微网后续消息
		go func() {
			defer func() {
				if r := recover(); r != nil {
					log.Errorf("处理自平衡-黑启动MQTT消息发生异常: topic=%s, panic=%v\n堆栈:\n%s",
						topicCopy, r, string(debug.Stack()))
				}
			}()
			lock.Lock()
			defer lock.Unlock()
			handleAutoBalanceBlackStartMessage(topicCopy, payloadCopy)
		}()
	}

	token := mtClient.Subscribe(topic, 1, handler)
	if token.Wait() && token.Error() != nil {
		log.Errorf("订阅自平衡-黑启动状态主题 %s 失败: %v", topic, token.Error())
		return token.Error()
	}

	log.Infof("成功订阅自平衡-黑启动状态主题: %s, QoS: 1", topic)
	return nil
}

// handleAutoBalanceBlackStartMessage 处理自平衡-黑启动协同消息
func handleAutoBalanceBlackStartMessage(topic string, payload []byte) {
	defer func() {
		if r := recover(); r != nil {
			log.Errorf("处理自平衡-黑启动MQTT消息发生异常: topic=%s, panic=%v\n堆栈:\n%s", topic, r, string(debug.Stack()))
		}
	}()

	log.Infof("[自平衡-黑启动协同] 收到MQTT消息 - Topic: %s, Payload: %s", topic, string(payload))

	// 解析消息
	var stateMsg api.BlackStartStateMessage
	if err := json.Unmarshal(payload, &stateMsg); err != nil {
		log.Errorf("[自平衡-黑启动协同] 解析消息失败! 错误=%v", err)
		return
	}

	// 验证消息来源
	if stateMsg.Source != api.MessageSourceBlackStart {
		log.Warnf("[自平衡-黑启动协同] 消息来源无效: %s", stateMsg.Source)
		return
	}

	// 获取自平衡服务实例（包级缓存）
	if err := initServices(); err != nil {
		log.Errorf("[自平衡-黑启动协同] 自平衡服务初始化失败: %v", err)
		return
	}
	if autoBalanceSvcIns == nil {
		log.Errorf("[自平衡-黑启动协同] 自平衡服务未初始化")
		return
	}

	// 根据动作和步骤执行相应操作
	// 自平衡/并网SOC维护启停与光伏限功率规则:
	// 1. 离网开始(OffGrid+Start)  -> 停止并网SOC维护 + 停止自平衡，保持光伏限功率
	// 2. 离网成功(OffGrid+Finish) -> 开启自平衡(黑启动成功,系统在离网运行,由自平衡接管光伏)
	// 3. 并网开始(OnGrid+Start)   -> 仅停止自平衡，保持光伏限功率
	// 4. 并网成功(OnGrid+Finish)  -> 取消光伏限功率(大电网已可吸收过剩功率)并启动并网SOC维护
	// 5. 并网异常(OnGrid+Failure) -> 恢复自平衡(并网失败,系统仍在离网运行,光伏保持受限)
	processMrid := stateMsg.ProcessMrid

	switch stateMsg.Action {
	case service.BlackStartOnGrid:
		if stateMsg.Step == api.StepStart {
			// 收到并网指令,仅停止自平衡调控,保持光伏限功率直到并网成功
			// 并网过程中微网仍离网运行，取消限功率会导致光伏满发，而且和并网过程切除分布式电源冲突
			log.Infof("[自平衡-黑启动协同] 微网%s收到并网指令,停止自平衡调控(保持光伏限功率)",
				stateMsg.MicrogridMrid)
			autoBalanceSvcIns.Stop(stateMsg.MicrogridMrid)
			// 过渡态: 清空黑启动稳态记录, 重启时不应被恢复
			autoBalanceSvcIns.MarkBSState(stateMsg.MicrogridMrid, "")
		} else if stateMsg.Step == api.StepFinish {
			// 并网成功:停自平衡 → 启动并网SOC维护 (内部onSwitch钩子会自动取消光伏限功率, 无需外层重复调用)
			autoBalanceSvcIns.Stop(stateMsg.MicrogridMrid)
			log.Infof("[自平衡-黑启动协同] 微网%s并网成功,启动并网SOC维护(自动取消光伏限功率)",
				stateMsg.MicrogridMrid)
			ctx := context.Background()
			// 业务段切换:并网前自平衡 vs 并网后SOC维护是不同段,强制新 sm(避免前端按 sm 聚合时把两段并到一起)
			if err := autoBalanceSvcIns.StartGridSOCMaintenanceWithProcessFreshSession(ctx, stateMsg.MicrogridMrid, processMrid); err != nil {
				log.Errorf("[自平衡-黑启动协同] 启动并网SOC维护失败: %v", err)
			} else {
				// 稳态: 记录 SOC 维护, 重启时按此恢复
				autoBalanceSvcIns.MarkBSState(stateMsg.MicrogridMrid, string(service.ModeGridSOCMaintenance))
			}
		} else if stateMsg.Step == api.StepFailure {
			// 并网失败(重试耗尽或切除失败),系统仍在离网运行,恢复自平衡调控
			log.Infof("[自平衡-黑启动协同] 微网%s并网失败,恢复自平衡调控",
				stateMsg.MicrogridMrid)
			autoBalanceSvcIns.StopGridSOCMaintenance(stateMsg.MicrogridMrid)
			ctx := context.Background()
			// 业务段切换:并网前自平衡 vs 并网失败后自平衡是不同段,强制新 sm
			// (避免前端按 sm 聚合时把"并网前 + 并网后"两段当成一段连续历史)
			if err := autoBalanceSvcIns.StartWithProcessFreshSession(ctx, stateMsg.MicrogridMrid, processMrid); err != nil {
				log.Errorf("[自平衡-黑启动协同] 启动自平衡服务失败: %v", err)
			} else {
				// 稳态: 记录自平衡, 重启时按此恢复
				autoBalanceSvcIns.MarkBSState(stateMsg.MicrogridMrid, string(service.ModeAutoBalance))
			}
		}

	case service.BlackStartOffGrid:
		ctx := context.Background()
		if stateMsg.Step == api.StepStart {
			// 1. 先停并网SOC维护：离网流程中黑启动服务将接管储能(切除负荷、储能构网)，
			//    SOC维护周期下发的充放电指令会与构网控制争抢同一批PCS，须在流程开始前退出。
			log.Infof("[自平衡-黑启动协同] 微网%s收到离网流程开始指令,停止并网SOC维护",
				stateMsg.MicrogridMrid)
			autoBalanceSvcIns.StopGridSOCMaintenance(stateMsg.MicrogridMrid)
			// 2. 再停自平衡调控(避免构网与自平衡指令冲突)
			// 保持光伏限功率:离网/构网过程中光伏受限可避免功率过剩冲击构网过程
			log.Infof("[自平衡-黑启动协同] 微网%s停止自平衡调控任务(保持光伏限功率)",
				stateMsg.MicrogridMrid)
			autoBalanceSvcIns.Stop(stateMsg.MicrogridMrid)
			// 过渡态: 清空黑启动稳态记录, 重启时不应被恢复
			autoBalanceSvcIns.MarkBSState(stateMsg.MicrogridMrid, "")
		} else if stateMsg.Step == api.StepFinish {
			// 黑启动离网成功,停止并网SOC维护(幂等兜底,正常已在离网开始时停止)并开启自平衡调控
			log.Infof("[自平衡-黑启动协同] 微网%s黑启动离网成功,开启自平衡调控",
				stateMsg.MicrogridMrid)
			autoBalanceSvcIns.StopGridSOCMaintenance(stateMsg.MicrogridMrid)
			// 业务段切换:黑启动离网前的"等待启动阶段"(无 sm 持久化) → 离网成功后开始自平衡是不同段,强制新 sm
			if err := autoBalanceSvcIns.StartWithProcessFreshSession(ctx, stateMsg.MicrogridMrid, processMrid); err != nil {
				log.Errorf("[自平衡-黑启动协同] 启动自平衡服务失败: %v", err)
			} else {
				// 稳态: 记录自平衡, 重启时按此恢复
				autoBalanceSvcIns.MarkBSState(stateMsg.MicrogridMrid, string(service.ModeAutoBalance))
			}
		}

	default:
		log.Warnf("[自平衡-黑启动协同] 未知参数，动作: %s, 步骤: %s", stateMsg.Step, stateMsg.Action)
	}
}

// handleMqttMessage 处理MQTT消息
// 对应Java方法: @ServiceActivator(inputChannel = "mqttInputChannel") public void handleMessage(Message<?> message)
func handleMqttMessage(topic string, payload []byte, ringAlarmService srv_interface.RingAlarmService, startService srv_interface.BlackStartService) {
	defer func() {
		if r := recover(); r != nil {
			log.Errorf("处理MQTT消息发生异常: topic=%s, panic=%v", topic, r)
		}
	}()

	log.Infof("收到MQTT消息 - Topic: %s, Payload: %s", topic, string(payload))

	// 根据不同的topic进行处理
	switch topic {
	case ZNYFK_ACQ_YX:
		// 处理遥信数据
		//log.Info("收到遥信数据，Topic: ZNYFK_ACQ_YX")
		// TODO: 添加遥信数据处理逻辑

	case UIOT_HB_T30_CLOSE_RING_ALARM:
		// 处理合环告警
		log.Info("收到合环告警消息")
		if err := ringAlarmService.HandleMQTTMessage(string(payload)); err != nil {
			log.Errorf("处理合环告警消息失败: %v, payload: %s", err, string(payload))
		}
	case PW_GRID_ACQ_YKREQ:
		// 处理并网控制指令
		log.Info("收到并网控制指令，Topic: PW_GRID_ACQ_YKREQ")
		// (#2) 该主题直接触发真实并网控制(切除负荷/PV、储能循环调压),分发前必须做来源校验:
		// 严格模式(默认)要求 v2 HMAC 签名通过,验签不过直接拒;legacy/off 跳过(与遥控入口
		// 口径一致,#8 已有 ERROR 降级告警)。解析失败同样拒绝,不进入业务流程。
		var gridMsg api.GridYkresq
		if err := json.Unmarshal(payload, &gridMsg); err != nil {
			log.Errorf("并网控制指令解析失败,拒绝受理: err=%v, payload=%s", err, string(payload))
			return
		}
		if ok, reason := gridMsg.VerifyHMAC(); !ok {
			log.Errorf("并网控制指令%s,拒绝受理: nodeKey=%s, uuid=%s, payload=%s", reason, gridMsg.NodeKey, gridMsg.UUID, string(payload))
			return
		}
		if err := startService.HandleMQTTMessage(string(payload)); err != nil {
			log.Errorf("处理并网控制指令失败: %v, payload: %s", err, string(payload))
		}
	default:
		log.Warnf("未处理的MQTT主题: %s", topic)
	}
}

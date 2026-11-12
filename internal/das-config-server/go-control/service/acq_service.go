package service

import (
	"encoding/json"
	conf "git.utapp.cn/das-go/internal/das-config-server/go-control/config"
	"git.utapp.cn/das-go/internal/das-config-server/go-control/model"
	myMqtt "git.utapp.cn/das-go/internal/das-config-server/go-control/mqtt"
	"git.utapp.cn/das-go/internal/das-config-server/go-control/redis"
	mqtt "github.com/eclipse/paho.mqtt.golang"
	"log"
	"strings"
	"time"
)

// acqTaskIDPrefix 数采回包 taskId 的固定前缀。
// 数采下发时会统一加 "MQTT_" 前缀并原样回显，而 Go 端的 Redis 精确键
// (yk_acq_rsp_result:{mrid}:{taskId})、任务管理器 map key、锁归属校验用的都是
// 无前缀的 TaskID(createTaskInfo 生成)。若不在入口归一化，精确键永远 miss，
// 每次都退化成按 mrid 的旧键兜底(M2 并发隔离失效)。
const acqTaskIDPrefix = "MQTT_"

// normalizeAcqTaskID 剥掉数采约定的 taskId 前缀，使其与 Go 端下发的 TaskID 对齐。
// TrimPrefix 幂等:数采某天不再加前缀时原样返回，本端无需同步改动。
func normalizeAcqTaskID(taskID string) string {
	normalized := strings.TrimPrefix(taskID, acqTaskIDPrefix)
	if normalized != taskID {
		log.Printf("数采响应 taskId 归一化: %s -> %s (剥离 %q 前缀,与 Go 端 TaskID 对齐)", taskID, normalized, acqTaskIDPrefix)
	}
	return normalized
}

// AcqService 数采服务，负责与数采系统的交互
type AcqService struct {
	redisUtil  *redis.Client
	mqttClient *myMqtt.Client
}

// NewAcqService 创建新的数采服务实例
func NewAcqService(redisUtil *redis.Client, mqttClient *myMqtt.Client) *AcqService {
	return &AcqService{
		redisUtil:  redisUtil,
		mqttClient: mqttClient,
	}
}

// SubscribeAcqResponses 订阅数采响应消息
func (as *AcqService) SubscribeAcqResponses() error {
	// 订阅数采响应主题
	handler := func(c mqtt.Client, message mqtt.Message) {
		as.HandleAcqResponse(message)
	}

	err := as.mqttClient.Subscribe(conf.MqttTopicZNYFKAcqYkRsp, handler)
	if err != nil {
		log.Printf("订阅数采响应主题失败: %v", err)
		return err
	}

	log.Printf("成功订阅数采响应主题: %s", conf.MqttTopicZNYFKAcqYkRsp)
	return nil
}

// HandleAcqResponse 处理数采响应消息（公开方法）
func (as *AcqService) HandleAcqResponse(message mqtt.Message) {
	// 先解析出 code 字段，判断响应类型
	var baseRsp struct {
		Code   string `json:"code"`
		TaskID string `json:"taskId"`
	}
	if err := json.Unmarshal(message.Payload(), &baseRsp); err != nil {
		log.Printf("处理消息失败，无法转换成对象: %v", err)
		return
	}

	// 根据 code 判断响应类型
	switch baseRsp.Code {
	case conf.YkCodeYkRsp:
		// 遥控响应（默认）
		log.Printf("==>接收到前置采集(通过MQTT)应答【遥控】消息, 主题:%s, payload:%s", message.Topic(), string(message.Payload()))
		as.handleYKResponse(message, baseRsp)
	case conf.YkCodePwCallYxRsp, conf.YkCodePwCallYcRsp:
		// 总召响应
		log.Printf("==>接收到前置采集(通过MQTT)应答【总召】消息, 主题:%s, payload:%s", message.Topic(), string(message.Payload()))
		as.handlePWCallResponse(message, baseRsp)
	case conf.YkCodePwParamGetRsp, conf.YkCodePwParamSetRsp, conf.YkCodePwParamActivateRsp, conf.YkCodePwParamCancelRsp:
		// 参数响应
		log.Printf("==>接收到前置采集(通过MQTT)应答【参数相关】消息, 主题:%s, payload:%s", message.Topic(), string(message.Payload()))
		as.handlePWParamResponse(message, baseRsp)
	case conf.YkCodeSetpointRsp:
		// 设点响应
		log.Printf("==>接收到前置采集(通过MQTT)应答【设点】消息, 主题:%s, payload:%s", message.Topic(), string(message.Payload()))
		as.handleYKResponse(message, baseRsp)
	default:
		log.Printf("不支持的功能码：%s!", baseRsp.Code)
	}
}

// handleYKResponse 处理遥控响应
func (as *AcqService) handleYKResponse(message mqtt.Message, baseRsp struct {
	Code   string `json:"code"`
	TaskID string `json:"taskId"`
}) {
	var rspInfo model.AcqCtrlRspInfo
	err := json.Unmarshal(message.Payload(), &rspInfo)
	if err != nil {
		log.Printf("解析遥控响应失败: %v", err)
		return
	}

	// 入口归一化:剥离数采的 "MQTT_" 前缀,使写入的精确键与等待方查询的 TaskID 一致
	taskID := normalizeAcqTaskID(rspInfo.TaskID)

	log.Printf("已解析遥控响应: code=%s, taskId=%s, data条数=%d", rspInfo.Code, taskID, len(rspInfo.Data))

	// 处理响应数据并存储到Redis
	for _, data := range rspInfo.Data {
		result := &model.AcqCtrlRspResult{
			Code:   rspInfo.Code,
			MRID:   data.MRID,
			Result: data.Result,
			Reason: data.Reason,
			TaskID: taskID,
			Type:   data.Type,
		}

		typeName := "未知"
		switch data.Type {
		case int(model.Select):
			typeName = "预置"
		case int(model.Execute):
			typeName = "执行"
		case int(model.Directctrl):
			typeName = "直接控制"
		}

		// 存储到Redis
		err := as.redisUtil.SetYKAcqRspResult(result)
		if err != nil {
			log.Printf("存储遥控响应结果到Redis失败: %v", err)
		} else {
			log.Printf("已存储YK [%s] 响应结果到Redis, MRID=%s, result=%d", typeName, data.MRID, data.Result)
		}
	}
}

// handlePWCallResponse 处理总召响应
func (as *AcqService) handlePWCallResponse(message mqtt.Message, baseRsp struct {
	Code   string `json:"code"`
	TaskID string `json:"taskId"`
}) {
	var rspInfo model.AcqPWCallRspInfo
	if err := json.Unmarshal(message.Payload(), &rspInfo); err != nil {
		log.Printf("解析总召响应失败: %v", err)
		return
	}

	if rspInfo.Data.DeviceId == "" {
		log.Printf("无效的总召响应: deviceId为空")
		return
	}

	// 入口归一化:总召结果按 taskId 建键,同样必须剥离数采的 "MQTT_" 前缀
	taskID := normalizeAcqTaskID(rspInfo.TaskID)

	// 转换成 AcqPWUpRspResult 并存储到Redis
	acqPWUpRspResult := &model.AcqPWUpRspResult{
		Code:   rspInfo.Code,
		MRID:   rspInfo.Data.DeviceId,
		Result: rspInfo.Data.Result,
		Reason: rspInfo.Data.Reason,
		TaskID: taskID,
	}

	// 将 Data 序列化成 JSON 字符串
	if dataBytes, err := json.Marshal(rspInfo.Data); err != nil {
		log.Printf("序列化总召响应数据失败: %v", err)
		return
	} else {
		acqPWUpRspResult.Data = string(dataBytes)
	}

	if err := as.redisUtil.SetPWUpAcqRspResult(conf.RedisKeyPwcallAcqRspResult, taskID, acqPWUpRspResult); err != nil {
		log.Printf("存储总召响应结果到Redis失败: %v", err)
	} else {
		log.Printf("已存储总召响应结果到Redis, taskId=%s", taskID)
	}
}

// handlePWParamResponse 处理参数响应
func (as *AcqService) handlePWParamResponse(message mqtt.Message, baseRsp struct {
	Code   string `json:"code"`
	TaskID string `json:"taskId"`
}) {
	var rspInfo model.AcqPWParamRspInfo
	if err := json.Unmarshal(message.Payload(), &rspInfo); err != nil {
		log.Printf("解析参数响应失败: %v", err)
		return
	}

	if rspInfo.Data.DeviceId == "" {
		log.Printf("无效的参数响应: deviceId为空")
		return
	}

	// 入口归一化:参数结果同样按 taskId 建键
	taskID := normalizeAcqTaskID(rspInfo.TaskID)

	// 转换成 AcqPWUpRspResult 并存储到Redis
	acqPWUpRspResult := &model.AcqPWUpRspResult{
		Code:   rspInfo.Code,
		MRID:   rspInfo.Data.DeviceId,
		Result: rspInfo.Data.Result,
		Reason: rspInfo.Data.Reason,
		TaskID: taskID,
	}

	// 将 Data 序列化成 JSON 字符串
	if dataBytes, err := json.Marshal(rspInfo.Data); err != nil {
		log.Printf("序列化参数响应数据失败: %v", err)
		return
	} else {
		acqPWUpRspResult.Data = string(dataBytes)
	}

	if err := as.redisUtil.SetPWUpAcqRspResult(conf.RedisKeyPwparamAcqRspResult, taskID, acqPWUpRspResult); err != nil {
		log.Printf("存储参数响应结果到Redis失败: %v", err)
	} else {
		log.Printf("已存储参数响应结果到Redis, taskId=%s", taskID)
	}
}

// WaitForAcqResponse 等待数采响应
func (as *AcqService) WaitForAcqResponse(mrid string, timeoutSec int) (*model.AcqCtrlRspResult, error) {
	// 计算超时时间
	timeout := time.After(time.Duration(timeoutSec) * time.Second)
	ticker := time.NewTicker(100 * time.Millisecond)
	defer ticker.Stop()

	for {
		select {
		case <-timeout:
			return nil, &model.YKResultReason{
				Reason:   "等待数采响应超时",
				YKResult: model.YKRspResultTimeout,
			}
		case <-ticker.C:
			// 尝试从Redis获取结果
			result, err := as.redisUtil.GetYKAcqRspResult(mrid)
			if err != nil {
				log.Printf("从Redis获取数采响应出错: %v", err)
				continue
			}

			if result != nil {
				return result, nil
			}
		}
	}
}

// SendCtrlRequestToAcq 发送遥控请求到数采
func (as *AcqService) SendCtrlRequestToAcq(reqInfo *model.AcqCtrlReqInfo) error {
	reqJSON, _ := json.Marshal(reqInfo)
	log.Printf("正在发送遥控请求到数采: payload:%s", string(reqJSON))

	// 清空内存库中数采响应的遥控结果，以便后续存放数采响应的遥控结果
	// 按 taskId 区分的精确键 + 旧键(按 mrid) 一并清理
	for _, data := range reqInfo.Data {
		mrid := data.MRID
		// 1) 清理按 taskId 的精确键
		if reqInfo.TaskID != "" {
			if err := as.redisUtil.DelYKAcqRspResultByMRIDAndTaskID(mrid, reqInfo.TaskID); err != nil {
				log.Printf("删除旧的数采遥控结果(taskId键)失败, mrid=%s, taskId=%s, error: %v", mrid, reqInfo.TaskID, err)
			}
		}
		// 2) 兼容旧键(按 mrid),也清理一遍防止历史脏数据
		legacyKey := conf.RedisKeyYkAcqRspResult + ":" + mrid
		oldResult, _ := as.redisUtil.GetYKAcqRspResult(mrid)
		if oldResult != nil {
			if err := as.redisUtil.Del(legacyKey); err != nil {
				log.Printf("删除旧的数采遥控结果(legacy键)失败, key: %s, error: %v", legacyKey, err)
			} else {
				log.Printf("已清空旧的数采遥控结果, key: %s", legacyKey)
			}
		}
	}

	// 通过MQTT发送请求
	err := as.mqttClient.Publish(conf.MqttTopicZNYFKAcqYkReq, reqInfo)
	if err != nil {
		log.Printf("发送遥控请求到数采失败: %v", err)
		return err
	}

	log.Printf("已通过MQTT发送遥控请求到数采")
	return nil
}

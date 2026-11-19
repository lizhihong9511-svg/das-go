package service

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"strings"
	"sync"
	"time"

	conf "git.utapp.cn/das-go/internal/das-config-server/go-control/config"
	"git.utapp.cn/das-go/internal/das-config-server/go-control/model"
	myMqtt "git.utapp.cn/das-go/internal/das-config-server/go-control/mqtt"
	"git.utapp.cn/das-go/internal/das-config-server/go-control/redis"
	util2 "git.utapp.cn/das-go/internal/das-config-server/go-control/util"
	"git.utapp.cn/das-go/internal/das-config-server/store"
	"git.utapp.cn/das-go/internal/das-config-server/store/database"
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

var (
	defaultControlService *ControlService
	controlServiceOnce    sync.Once
)

// syncWaitTimeoutSec 同步等待控制结果(遥控/直接控制/设点)的超时秒数。
// 需小于遥控点锁的 TTL(23 秒)，避免锁先过期被 CheckTaskStatus 误判为超时。
const syncWaitTimeoutSec = 20

// defaultAcqResultReasonRedisMiss 数采侧在 Redis key 不存在时填入的默认 Reason 文案。
const defaultAcqResultReasonRedisMiss = "未找到"

// InitControlService 初始化全局 ControlService 单例（在应用启动时调用一次）
func InitControlService(mqttClient *myMqtt.Client, redisClient *redis.Client) error {
	var initErr error
	controlServiceOnce.Do(func() {
		defaultControlService, initErr = NewControlService(mqttClient, redisClient)
	})
	return initErr
}

// GetControlService 获取全局 ControlService 实例，调用方无需传参、无需 new
// 注意：必须先调用 InitControlService 完成初始化，否则返回 nil
func GetControlService() *ControlService {
	return defaultControlService
}

// Close 关闭 ControlService 持有的 TaskSubmitter,主要用于服务优雅退出。
// 该方法是幂等的（底层 TaskSubmitter.Close 由 sync.Once 保护）。
func (cs *ControlService) Close() {
	if cs == nil {
		return
	}
	if cs.mqMsgHandler != nil && cs.mqMsgHandler.TaskSubmitter != nil {
		cs.mqMsgHandler.TaskSubmitter.Close()
	}
}

// ControlService 遥控业务服务
type ControlService struct {
	mqMsgHandler  *MQMsgHandler
	equipmentRepo store.EquipmentRepository
	redisClient   *redis.Client
}

// NewControlService 创建新的遥控业务服务
// mqttClient: go-control MQTT客户端
// redisClient: go-control Redis客户端
func NewControlService(mqttClient *myMqtt.Client, redisClient *redis.Client) (*ControlService, error) {
	// 初始化 YKTaskListManager（单例）
	taskManager := GetInstance(redisClient)

	// 初始化 UserRpcService（先创建,再注入到锁竞争分支）
	userRpcService := NewUserRpcServiceImpl()

	// 初始化 YKPointLocker（注入 userRpcService,用于锁竞争时获取真实用户等级）
	ykPointLocker := NewYKPointLocker(redisClient, taskManager, userRpcService)

	// 初始化 TaskSubmitter
	taskSubmitter := NewTaskSubmitter(redisClient, mqttClient)

	// 初始化设备查询Repository（用于配网遥控MRID解析）
	var equipmentRepo store.EquipmentRepository
	factory, err := database.GetRDSFactory()
	if err != nil {
		return nil, fmt.Errorf("初始化设备查询Repository失败: %w", err)
	}
	equipmentRepo = factory.EquipmentRepository()

	// 创建并返回 ControlService
	return &ControlService{
		mqMsgHandler: NewMQMsgHandler(
			mqttClient,
			redisClient,
			ykPointLocker,
			taskManager,
			taskSubmitter,
			userRpcService,
		),
		equipmentRepo: equipmentRepo,
		redisClient:   redisClient,
	}, nil
}

// SendYkCmd 发送遥控请求
func (s *ControlService) SendYkCmd(req model.CtrlReqInfo) error {
	// 如果时间戳为0，自动设置为当前时间
	if req.Time == 0 {
		req.Time = time.Now().UnixMilli()
		log.Printf("遥控请求time字段为0，自动设置为当前时间戳: %d", req.Time)
	}

	req.Code = conf.YkCodeYkReq

	// F2:系统身份消息在 ControlService 层统一 HMAC 签名,业务方零改造。
	// v2:签名覆盖 taskId/nonce/code/time 与载荷摘要,改任一字段即验签失败。
	if err := s.signSystemMsgIfNeeded(&req.ReqInfo, util2.ControlDataDigest(req.Data)); err != nil {
		return err
	}

	// 将请求对象转换为JSON字符串
	reqJson, err := json.Marshal(req)
	if err != nil {
		log.Printf("序列化遥控请求失败: %v", err)
		return fmt.Errorf("序列化遥控请求失败")
	}

	s.mqMsgHandler.HandleMsg(conf.MQTagTypeControl, string(reqJson))
	return nil
}

// SendYkCmdSyn 发送遥控请求（同步执行）
// 发送请求后轮询 Redis 等待 MQTT 返回结果，超时 30 秒
// 不依赖 gin.Context，适用于后台服务直接调用
func (s *ControlService) SendYkCmdSyn(req model.CtrlReqInfo) *model.SyncCmdResult {
	if len(req.Data) == 0 {
		return &model.SyncCmdResult{Success: false, Reason: "遥控数据不能为空"}
	}
	var mrids []string
	for _, data := range req.Data {
		if data.MRID == "" {
			return &model.SyncCmdResult{Success: false, Reason: "遥控MRID不能为空"}
		}
		mrids = append(mrids, data.MRID)
	}
	if err := s.SendYkCmd(req); err != nil {
		log.Printf("同步遥控发送失败: %v", err)
		return &model.SyncCmdResult{Success: false, Reason: err.Error()}
	}
	results, success := s.waitForControlResults(req.UUID, mrids, syncWaitTimeoutSec)
	if !success {
		var reasons []string
		for _, r := range results {
			if r.Result != conf.YKRspResultSuccess {
				reasons = append(reasons, "设备"+r.Mrid+": "+r.Reason)
			}
		}
		reason := "等待遥控结果超时"
		if len(reasons) > 0 {
			reason = strings.Join(reasons, "; ")
		}
		return &model.SyncCmdResult{Success: false, Reason: reason}
	}
	return &model.SyncCmdResult{Success: true, Reason: ""}
}

// SendYkCmdSynDetail 发送遥控请求（同步执行），并返回每个 MRID 的明细结果
// 与 SendYkCmdSyn 的区别：SendYkCmdSyn 在成功时丢弃了逐点结果，只返回聚合的 Success；
// 本方法保留逐点结果列表，便于调用方统计部分成功/部分失败。
// 与 SendSetCmdSynDetail 保持一致的"逐点明细"模型（两者共用 waitForControlResults）。
func (s *ControlService) SendYkCmdSynDetail(req model.CtrlReqInfo) ([]model.TmpControlResult, error) {
	return s.SendYkCmdSynDetailWithTimeout(req, syncWaitTimeoutSec)
}

// SendYkCmdSynDetailWithTimeout 发送遥控请求（同步执行），并返回每个 MRID 的明细结果。
// timeoutSec 为本次等待结果的超时秒数，供"逐台单点下发"场景按点收敛耗时；
// 小于等于 0 时回落到 syncWaitTimeoutSec，且不允许超过 syncWaitTimeoutSec
// （遥控点锁 TTL 为 23 秒，超过会让锁先过期并被 CheckTaskStatus 误判为超时）。
func (s *ControlService) SendYkCmdSynDetailWithTimeout(req model.CtrlReqInfo, timeoutSec int) ([]model.TmpControlResult, error) {
	if len(req.Data) == 0 {
		return nil, fmt.Errorf("遥控数据不能为空")
	}
	var mrids []string
	for _, data := range req.Data {
		if data.MRID == "" {
			return nil, fmt.Errorf("遥控MRID不能为空")
		}
		mrids = append(mrids, data.MRID)
	}
	if err := s.SendYkCmd(req); err != nil {
		log.Printf("同步遥控发送失败: %v", err)
		return nil, err
	}
	// 复用与设点一致的逐点等待逻辑：轮询 t_tmp_control_result:{uuid}:{mrid}
	results, _ := s.waitForControlResults(req.UUID, mrids, clampSyncWaitTimeout(timeoutSec))
	return results, nil
}

// SendPwYkCmdSyn 发送配网遥控请求（根据设备类型解析MRID）同步方法
// 发送请求后轮询 Redis 等待 MQTT 返回结果，超时 30 秒
func (s *ControlService) SendPwYkCmdSyn(c context.Context, req model.CtrlReqInfo) *model.SyncCmdResult {
	// 如果时间戳为0，自动设置为当前时间
	if req.Time == 0 {
		req.Time = time.Now().UnixMilli()
	}

	req.Code = conf.YkCodeYkReq

	// 解析 MRID（无副作用，返回副本）
	resolved, err := s.resolvePwYkData(c, req.Data)
	if err != nil {
		return &model.SyncCmdResult{Success: false, Reason: err.Error()}
	}
	req.Data = resolved

	// 发送请求
	if err := s.sendPwYkCmdInternal(req); err != nil {
		log.Printf("同步配网遥控发送失败: %v", err)
		return &model.SyncCmdResult{Success: false, Reason: err.Error()}
	}

	// 提取解析后的设备 MRID（用于轮询 Redis 结果）
	var mrids []string
	for _, data := range resolved {
		mrids = append(mrids, data.MRID)
	}

	// 等待结果（与设点共用同一套等待逻辑）
	results, success := s.waitForControlResults(req.UUID, mrids, syncWaitTimeoutSec)
	if !success {
		var reasons []string
		for _, r := range results {
			if r.Result != conf.YKRspResultSuccess {
				reasons = append(reasons, "设备"+r.Mrid+": "+r.Reason)
			}
		}
		reason := "等待遥控结果超时"
		if len(reasons) > 0 {
			reason = strings.Join(reasons, "; ")
		}
		return &model.SyncCmdResult{Success: false, Reason: reason}
	}
	return &model.SyncCmdResult{Success: true, Reason: ""}
}

// SendPWParamCmdSyn 发送配网参数相关请求命令（同步执行）
// 发送请求后轮询 Redis 等待 MQTT 返回结果，超时 30 秒
func (s *ControlService) SendPWParamCmdSyn(req model.PWParamReqInfo) *model.SyncCmdResult {
	// 复用异步发送逻辑
	_, err := s.SendPWParamCmd(req)
	if err != nil {
		log.Printf("同步配网参数命令发送失败: %v", err)
		return &model.SyncCmdResult{Success: false, Reason: err.Error()}
	}

	// 参数命令只有一个设备
	mrid := req.Data.DeviceId
	if mrid == "" {
		log.Printf("同步配网参数命令设备ID为空")
		return &model.SyncCmdResult{Success: false, Reason: "设备ID为空"}
	}

	tmpResult := s.waitForPWParamResult(req.UUID, mrid, 30)
	if tmpResult == nil {
		return &model.SyncCmdResult{Success: false, Reason: "等待参数命令结果超时"}
	}
	if tmpResult.Result != conf.YKRspResultSuccess {
		return &model.SyncCmdResult{Success: false, Reason: tmpResult.Reason}
	}
	return &model.SyncCmdResult{Success: true, Reason: ""}
}

// waitForPWParamResult 轮询 Redis 等待配网参数命令结果
// 参照 Java: waitForPWResults，过滤"未找到"默认值，只返回最终状态（成功/失败）
func (s *ControlService) waitForPWParamResult(uuid string, deviceId string, timeoutSec int) *model.TmpPWResult {
	if s.redisClient == nil {
		log.Printf("同步等待配网参数结果失败: Redis客户端未初始化")
		return nil
	}

	startTime := time.Now()
	timeout := time.Duration(timeoutSec) * time.Second

	for time.Since(startTime) < timeout {
		key := fmt.Sprintf("%s:%s:%s", conf.RedisKeyTmpPWResult, uuid, deviceId)
		var result model.TmpPWResult
		err := s.redisClient.GetObject(key, &result)
		if err != nil {
			log.Printf("获取配网参数结果失败: %v", err)
			time.Sleep(500 * time.Millisecond)
			continue
		}
		// 过滤默认值：Redis中key不存在时GetObject返回零值结构体
		if result.UUID == "" && result.DeviceId == "" {
			time.Sleep(500 * time.Millisecond)
			continue
		}
		// 检查是否为真实响应(而非"未找到"的默认填充)
		// 使用常量 + 明确警告文案与数采侧的耦合关系。
		if strings.Contains(result.Reason, defaultAcqResultReasonRedisMiss) {
			time.Sleep(500 * time.Millisecond)
			continue
		}
		// 已收到实际结果，检查是否为最终状态
		if result.Result == conf.YKRspResultSuccess || result.Result == conf.YKRspResultFailed {
			return &result
		}
		// 中间状态，继续等待
		time.Sleep(500 * time.Millisecond)
	}

	log.Printf("等待配网参数结果超时, uuid=%s, deviceId=%s", uuid, deviceId)
	return nil
}

// resolvePwYkData 解析配网遥控 MRID，返回新的数据副本（不修改入参）
func (s *ControlService) resolvePwYkData(c context.Context, data []model.CtrlReqData) ([]model.CtrlReqData, error) {
	if s.equipmentRepo == nil {
		return nil, fmt.Errorf("设备查询服务未初始化")
	}

	resolved := make([]model.CtrlReqData, len(data))
	copy(resolved, data)

	for i := range resolved {
		ctrlReqData := &resolved[i]
		mrid := ctrlReqData.MRID

		parts := strings.Split(mrid, ":")
		if len(parts) <= 1 || parts[1] == "" {
			return nil, fmt.Errorf("传参遥控点异常")
		}
		id := parts[0]

		// 查询设备
		equipment, err := s.equipmentRepo.GetByIdContext(c, id)
		if err != nil || equipment == nil {
			return nil, fmt.Errorf("设备查询为空")
		}

		log.Printf("查询设备: mrid=%s, name=%s", equipment.Mrid, equipment.Name)

		ykMrid := ""
		if equipment.ParentMrid == nil || *equipment.ParentMrid == "" {
			ykMrid = equipment.Mrid + ":" + parts[1]
		} else {
			// 查询绑定的RTU
			rtu, err := s.equipmentRepo.GetByIdContext(c, *equipment.ParentMrid)
			if err != nil || rtu == nil {
				return nil, fmt.Errorf("设备绑定的rtu查询为空")
			}

			var rtuEquipType, rtuEquipSmallType int64
			if rtu.EquipmentType != nil {
				rtuEquipType = *rtu.EquipmentType
			}
			if rtu.EquipmentSmalltype != nil {
				rtuEquipSmallType = *rtu.EquipmentSmalltype
			}
			log.Printf("rtu类型: equipmentType=%d, equipmentSmallType=%d", rtuEquipType, rtuEquipSmallType)

			isDtu := rtu.EquipmentType != nil && *rtu.EquipmentType == 20003
			isFtu := rtu.EquipmentType != nil && *rtu.EquipmentType == 20004

			var resolvedID string
			if isFtu || isDtu {
				resolvedID = rtu.Mrid
			} else {
				// SCU控制自身
				resolvedID = equipment.Mrid
			}
			ykMrid = resolvedID + ":" + parts[1]
		}

		// 把"改写前的一次设备 mrid"记到 EquipmentMRID 上，随请求透传到任务上下文。
		// 用途一：响应阶段（BaseTask.handleCtrlRspInfo）据此把二次设备 mrid 还原成一次设备 mrid，
		//         回填 TmpControlResult.deviceId（对齐 Java ControlMQConsumer 的"二次转一次"）。
		// 用途二：修正操作记录，GenYKRecordInfo 优先取 EquipmentMRID 作为 equipment_mrid，
		//         否则回落取 mrid 冒号前半段会记成二次设备（RTU/FTU/DTU）。
		// 该字段仅在本进程内随 HandleMsg 传递，不会下发到采集服务（采集只收 AcqYKReqData）。
		ctrlReqData.EquipmentMRID = equipment.Mrid
		ctrlReqData.MRID = ykMrid
	}

	return resolved, nil
}

// sendPwYkCmdInternal 将已解析的遥控请求序列化并发送给 MQTT
func (s *ControlService) sendPwYkCmdInternal(req model.CtrlReqInfo) error {
	// F2:系统身份消息统一 HMAC 签名
	if err := s.signSystemMsgIfNeeded(&req.ReqInfo, util2.ControlDataDigest(req.Data)); err != nil {
		return err
	}
	reqJson, err := json.Marshal(req)
	if err != nil {
		log.Printf("序列化遥控请求失败: %v", err)
		return fmt.Errorf("序列化遥控请求失败")
	}

	s.mqMsgHandler.HandleMsg(conf.MQTagTypeControl, string(reqJson))
	return nil
}

// SendPwYkCmd 发送配网遥控请求（根据设备类型解析MRID）
func (s *ControlService) SendPwYkCmd(c *gin.Context, req model.CtrlReqInfo) error {
	// 如果时间戳为0，自动设置为当前时间
	if req.Time == 0 {
		req.Time = time.Now().UnixMilli()
		log.Printf("配网遥控请求time字段为0，自动设置为当前时间戳: %d", req.Time)
	}

	req.Code = conf.YkCodeYkReq
	resolved, err := s.resolvePwYkData(c, req.Data)
	if err != nil {
		return err
	}
	req.Data = resolved

	return s.sendPwYkCmdInternal(req)
}

// SendPWCallCmd 发送配网总召请求命令
// 返回操作描述和错误
func (s *ControlService) SendPWCallCmd(req model.PWCallReqInfo) (string, error) {
	// 操作类型：0-总召遥信,1-总召遥测
	operDesc := ""
	switch req.Data.Type {
	case 0: // 总召遥信
		operDesc = "总召遥信"
		req.Code = conf.YkCodePwCallYxReq
		if len(req.Data.Paras) == 0 {
			return "", fmt.Errorf("传入的量测参数(paras)为空！")
		}
	case 1: // 总召遥测
		operDesc = "总召遥测"
		req.Code = conf.YkCodePwCallYcReq
		if len(req.Data.Paras) == 0 {
			return "", fmt.Errorf("传入的量测参数(paras)为空！")
		}
	default:
		return "", fmt.Errorf("传入的操作类型(type)不支持！")
	}

	// 设置时间戳
	req.Time = time.Now().UnixMilli()

	// F2:系统身份消息统一 HMAC 签名
	if err := s.signSystemMsgIfNeeded(&req.ReqInfo, util2.PWCallDataDigest(req.Data)); err != nil {
		return "", err
	}

	// 将请求对象转换为JSON字符串
	reqJson, err := json.Marshal(req)
	if err != nil {
		log.Printf("序列化总召请求失败: %v", err)
		return "", fmt.Errorf("序列化总召请求失败")
	}

	// 处理消息
	s.mqMsgHandler.HandleMsg(conf.MQTagTypePwcall, string(reqJson))
	return operDesc, nil
}

// SendPWParamCmd 发送配网参数相关请求命令
// 返回操作描述和错误
func (s *ControlService) SendPWParamCmd(req model.PWParamReqInfo) (string, error) {
	// 操作类型：0-参数查询,1-参数设置,2-参数激活,3-撤销参数设置
	operDesc := ""
	switch req.Data.Type {
	case 0: // 参数查询
		operDesc = "参数查询"
		req.Code = conf.YkCodePwParamGetReq
		if len(req.Data.Paras) == 0 {
			return "", fmt.Errorf("传入的量测参数(paras)为空！")
		}
	case 1: // 参数设置
		operDesc = "参数设置"
		req.Code = conf.YkCodePwParamSetReq
		if len(req.Data.Paras) == 0 {
			return "", fmt.Errorf("传入的量测参数(paras)为空！")
		}
	case 2: // 参数激活
		operDesc = "参数激活"
		req.Code = conf.YkCodePwParamActivateReq
	case 3: // 撤销参数设置
		operDesc = "撤销参数设置"
		req.Code = conf.YkCodePwParamCancelReq
	default:
		return "", fmt.Errorf("传入的操作类型(type)不支持！")
	}

	// 设置时间戳：仅在调用方未提供时补全。
	// Time 参与 v2 HMAC 签名，HTTP 客户端若已按原始 Time 自签，这里必须保留其值，
	// 否则服务端覆盖后验签必然失败（SendSetCmd 已是"仅补零"口径，此处对齐）。
	if req.Time == 0 {
		req.Time = time.Now().UnixMilli()
	}

	// F2:系统身份消息统一 HMAC 签名
	if err := s.signSystemMsgIfNeeded(&req.ReqInfo, util2.PWParamDataDigest(req.Data)); err != nil {
		return "", err
	}

	// 将请求对象转换为JSON字符串
	reqJson, err := json.Marshal(req)
	if err != nil {
		log.Printf("序列化参数请求失败: %v", err)
		return "", fmt.Errorf("序列化参数请求失败")
	}

	// 处理消息
	s.mqMsgHandler.HandleMsg(conf.MQTagTypePwparam, string(reqJson))
	return operDesc, nil
}

// SendSetCmd 发送设置点请求命令
func (s *ControlService) SendSetCmd(req model.SetpointReqInfo) error {
	// 设置命令码
	req.Code = conf.YkCodeSetpointReq

	// 如果时间戳为0，自动设置为当前时间
	if req.Time == 0 {
		req.Time = time.Now().UnixMilli()
		log.Printf("设置点请求time字段为0，自动设置为当前时间戳: %d", req.Time)
	}

	// F2:系统身份消息统一 HMAC 签名
	if err := s.signSystemMsgIfNeeded(&req.ReqInfo, util2.SetpointDataDigest(req.Data)); err != nil {
		return err
	}

	// 将请求对象转换为JSON字符串
	reqJson, err := json.Marshal(req)
	if err != nil {
		log.Printf("序列化设置点请求失败: %v", err)
		return fmt.Errorf("序列化设置点请求失败")
	}

	// 处理消息
	s.mqMsgHandler.HandleMsg(conf.MQTagTypeSetpoint, string(reqJson))
	return nil
}

// signSystemMsgIfNeeded 如果 reqInfo 是系统身份消息(@@XXX@@),
// 在 ControlService 层统一填 HMAC 签名,业务方(黑启动/自平衡/定时任务)零改造。
// 密钥从 env DAS_GO_CONTROL_SYSTEM_SECRET 读,永不外发。
//
// v2 签名覆盖: operator / uuid / signTs / taskId / nonce / code / time / 载荷摘要
//   - 改测点(MRID)、改控制值、改控制类型 → 载荷摘要变化 → 验签失败
//   - 换 taskId / 换 nonce 绕幂等去重 → 签名变化 → 验签失败
//   - 改 time 续期绕过期检查 → 签名变化 → 验签失败
//
// 调用方必须在调用前把 Code / Time 填好(它们参与签名),并传入与 req.Data
// 对应的载荷摘要。
//
// dataDigest 由调用方按请求类型计算:
//
//	CtrlReqInfo     → util2.ControlDataDigest(req.Data)
//	SetpointReqInfo → util2.SetpointDataDigest(req.Data)
//	PWCallReqInfo   → util2.PWCallDataDigest(req.Data)
//	PWParamReqInfo  → util2.PWParamDataDigest(req.Data)
func (s *ControlService) signSystemMsgIfNeeded(reqInfo *model.ReqInfo, dataDigest string) error {
	if !util2.NewYKCommonUtil().SkipUserCheck(reqInfo.Operator) {
		return nil // 普通用户消息,无需签名
	}
	// AUTH_MODE=off:接收方(checkControlAuth/HandleMsg)已整体跳过鉴权与验签,
	// 发送方也不再补签 —— 该模式下允许完全不配置 DAS_GO_CONTROL_SYSTEM_SECRET。
	// 仅限本地/联调调试,日志会在降级时打 ERROR 告警(见 util.GetAuthMode)。
	if util2.GetAuthMode() == util2.AuthModeOff {
		log.Printf("[AUTH-OFF] 系统身份消息签名已跳过(AUTH_MODE=off,无需密钥),operator=%s, uuid=%s", reqInfo.Operator, reqInfo.UUID)
		return nil
	}
	// 已有签名(外部 HTTP 客户端自带),不覆盖,留给接收方验签。
	// 注意:v2 的 taskId/nonce 也参与签名,所以客户端必须自己把这两个字段
	// 一并填好再签。这里若替它补填,签名立刻失效 —— 与其静默失败,不如明确报错。
	if reqInfo.Signature != "" && reqInfo.SignTs > 0 {
		if reqInfo.TaskID == "" || reqInfo.Nonce == "" {
			return fmt.Errorf("系统身份消息自带 signature 时必须同时携带 taskId 和 nonce(两者均参与 v2 签名),operator=%s", reqInfo.Operator)
		}
		return nil
	}
	secret, ok := util2.SystemSecret()
	if !ok {
		return fmt.Errorf("DAS_GO_CONTROL_SYSTEM_SECRET 未配置,系统身份消息无法签名,operator=%s", reqInfo.Operator)
	}
	// F6:系统身份消息必带 TaskID + Nonce(接收方做幂等去重)
	if reqInfo.TaskID == "" {
		reqInfo.TaskID = uuid.New().String()
	}
	if reqInfo.Nonce == "" {
		reqInfo.Nonce = uuid.New().String()
	}
	reqInfo.SignTs = time.Now().Unix()
	reqInfo.Signature = util2.SignRequest(secret, util2.SignPayload{
		Operator:   reqInfo.Operator,
		UUID:       reqInfo.UUID,
		SignTs:     reqInfo.SignTs,
		TaskID:     reqInfo.TaskID,
		Nonce:      reqInfo.Nonce,
		Code:       reqInfo.Code,
		Time:       reqInfo.Time,
		DataDigest: dataDigest,
	})
	return nil
}

// SendSetCmdSyn 发送设置点请求命令（同步执行）
// 发送请求后轮询 Redis 等待 MQTT 返回结果
func (s *ControlService) SendSetCmdSyn(req model.SetpointReqInfo) *model.SyncCmdResult {
	if len(req.Data) == 0 {
		return &model.SyncCmdResult{Success: false, Reason: "设置点数据不能为空"}
	}

	// 提取所有 MRID
	var mrids []string
	for _, data := range req.Data {
		if data.MRID == "" {
			return &model.SyncCmdResult{Success: false, Reason: "设置点MRID不能为空"}
		}
		mrids = append(mrids, data.MRID)
	}

	// 复用异步发送逻辑
	if err := s.SendSetCmd(req); err != nil {
		log.Printf("同步设点命令发送失败: %v", err)
		return &model.SyncCmdResult{Success: false, Reason: err.Error()}
	}

	// 等待结果（与配网遥控共用同一套等待逻辑）
	results, success := s.waitForControlResults(req.UUID, mrids, syncWaitTimeoutSec)
	if !success {
		var reasons []string
		for _, r := range results {
			if r.Result != conf.YKRspResultSuccess {
				reasons = append(reasons, "设备"+r.Mrid+": "+r.Reason)
			}
		}
		reason := "等待设点结果超时"
		if len(reasons) > 0 {
			reason = strings.Join(reasons, "; ")
		}
		return &model.SyncCmdResult{Success: false, Reason: reason}
	}
	return &model.SyncCmdResult{Success: true, Reason: ""}
}

// SendSetCmdSynDetail 发送设置点请求命令（同步执行），并返回每个 MRID 的明细结果
// 与 SendSetCmdSyn 的区别：返回逐点的结果列表，便于调用方统计部分成功/部分失败。
func (s *ControlService) SendSetCmdSynDetail(req model.SetpointReqInfo) ([]model.TmpControlResult, error) {
	return s.SendSetCmdSynDetailWithTimeout(req, syncWaitTimeoutSec)
}

// SendSetCmdSynDetailWithTimeout 发送设置点请求命令（同步执行），并返回每个 MRID 的明细结果。
// timeoutSec 语义同 SendYkCmdSynDetailWithTimeout：<=0 回落到 syncWaitTimeoutSec，
// 且不允许超过该值（避免超过遥控点锁 TTL 被误判超时）。
func (s *ControlService) SendSetCmdSynDetailWithTimeout(req model.SetpointReqInfo, timeoutSec int) ([]model.TmpControlResult, error) {
	if len(req.Data) == 0 {
		return nil, fmt.Errorf("设置点数据不能为空")
	}

	// 提取所有 MRID
	var mrids []string
	for _, data := range req.Data {
		if data.MRID == "" {
			return nil, fmt.Errorf("设置点MRID不能为空")
		}
		mrids = append(mrids, data.MRID)
	}

	// 复用异步发送逻辑
	if err := s.SendSetCmd(req); err != nil {
		log.Printf("同步设点命令发送失败: %v", err)
		return nil, err
	}

	// 等待结果（与配网遥控共用同一套等待逻辑）
	results, _ := s.waitForControlResults(req.UUID, mrids, clampSyncWaitTimeout(timeoutSec))
	return results, nil
}

// clampSyncWaitTimeout 收敛同步等待超时：<=0 取默认值，且不超过 syncWaitTimeoutSec（锁 TTL 约束）。
func clampSyncWaitTimeout(timeoutSec int) int {
	if timeoutSec <= 0 || timeoutSec > syncWaitTimeoutSec {
		return syncWaitTimeoutSec
	}
	return timeoutSec
}

// waitForControlResults 轮询 Redis 等待控制命令（遥控/设点）执行结果
// 读取 t_tmp_control_result:{uuid}:{mrid}，参照 Java waitForResults 逻辑
func (s *ControlService) waitForControlResults(uuid string, mrids []string, timeoutSec int) ([]model.TmpControlResult, bool) {
	if s.redisClient == nil {
		log.Printf("同步等待控制结果失败: Redis客户端未初始化")
		return nil, false
	}
	if len(mrids) == 0 {
		return nil, true
	}

	startTime := time.Now()
	timeout := time.Duration(timeoutSec) * time.Second

	for time.Since(startTime) < timeout {
		allDone := true
		allSuccess := true
		resultList := make([]model.TmpControlResult, 0, len(mrids))

		for _, mrid := range mrids {
			key := fmt.Sprintf("%s:%s:%s", conf.RedisKeyTmpControlResult, uuid, mrid)
			var result model.TmpControlResult
			err := s.redisClient.GetObject(key, &result)
			if err != nil {
				allDone = false
				break
			}
			// 过滤默认值：Redis中key不存在时返回零值结构体
			if result.UUID == "" && result.Mrid == "" {
				allDone = false
				break
			}
			// 已收到实际结果，检查是否已进入终态（成功/失败/超时）
			// 注意：超时同样属于终态，必须在此结束等待，否则同步接口会一直空等到整体超时，
			// 导致明明所有点都已返回（含超时）却被告知"等待设点结果超时"。
			if result.Result != conf.YKRspResultSuccess &&
				result.Result != conf.YKRspResultFailed &&
				result.Result != conf.YKRspResultTimeout {
				allDone = false
				break
			}
			resultList = append(resultList, result)
			if result.Result != conf.YKRspResultSuccess {
				allSuccess = false
			}
		}

		if allDone {
			return resultList, allSuccess
		}

		time.Sleep(100 * time.Millisecond)
	}

	log.Printf("同步等待控制结果超时, uuid=%s, mrids=%v", uuid, mrids)
	return nil, false
}

// GetPWCmdResult 获取配网相关请求命令结果
func (s *ControlService) GetPWCmdResult(uuid, mrids string) ([]model.PwCmdResult, error) {
	if s.redisClient == nil {
		return nil, fmt.Errorf("Redis客户端未初始化")
	}

	mridArr := strings.Split(mrids, ",")
	resultList := make([]model.PwCmdResult, 0, len(mridArr))

	for _, mrid := range mridArr {
		if mrid == "" {
			continue
		}

		result := model.PwCmdResult{
			UUID:   uuid,
			MRID:   mrid,
			Result: 0,
			Paras:  nil,
			Reason: "未找到遥控结果,请确认是否发起过遥控操作！",
		}

		key := conf.RedisKeyTmpPeiwangResult + ":" + uuid + ":" + mrid
		err := s.redisClient.GetObject(key, &result)
		if err != nil {
			log.Printf("获取遥控结果失败! 原因：从内存库获取遥控结果失败！key=%s, err=%v", key, err)
			return nil, fmt.Errorf("获取遥控结果失败! 原因：从内存库获取遥控结果失败！")
		}

		// 如果Redis中没有该key，GetObject返回nil，result保持默认值
		resultList = append(resultList, result)
	}

	return resultList, nil
}

// GetYkCmdResult 获取遥控请求命令结果
func (s *ControlService) GetYkCmdResult(uuid, mrids string) ([]model.TmpControlResult, error) {
	if s.redisClient == nil {
		return nil, fmt.Errorf("Redis客户端未初始化")
	}

	mridArr := strings.Split(mrids, ",")
	resultList := make([]model.TmpControlResult, 0, len(mridArr))

	for _, mrid := range mridArr {
		if mrid == "" {
			continue
		}

		result := model.TmpControlResult{
			UUID:   uuid,
			Mrid:   mrid,
			Result: 0,
			Reason: "未找到遥控结果,请确认是否发起过遥控操作！",
		}

		key := conf.RedisKeyTmpControlResult + ":" + uuid + ":" + mrid
		err := s.redisClient.GetObject(key, &result)
		if err != nil {
			log.Printf("获取遥控结果失败! 原因：从内存库获取遥控结果失败！key=%s, err=%v", key, err)
			return nil, fmt.Errorf("获取遥控结果失败! 原因：从内存库获取遥控结果失败！")
		}

		resultList = append(resultList, result)
	}

	return resultList, nil
}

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
	"git.utapp.cn/das-go/internal/das-config-server/store"
	"git.utapp.cn/das-go/internal/das-config-server/store/database"
	"github.com/gin-gonic/gin"
)

var (
	defaultControlService *ControlService
	controlServiceOnce    sync.Once
)

// InitControlService 初始化全局 ControlService 单例（在应用启动时调用一次）
func InitControlService(mqttClient *myMqtt.Client, redisClient *redis.Client) {
	controlServiceOnce.Do(func() {
		defaultControlService = NewControlService(mqttClient, redisClient)
	})
}

// GetControlService 获取全局 ControlService 实例，调用方无需传参、无需 new
// 注意：必须先调用 InitControlService 完成初始化，否则返回 nil
func GetControlService() *ControlService {
	return defaultControlService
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
func NewControlService(mqttClient *myMqtt.Client, redisClient *redis.Client) *ControlService {
	// 初始化 YKTaskListManager（单例）
	taskManager := GetInstance(redisClient)

	// 初始化 YKPointLocker
	ykPointLocker := NewYKPointLocker(redisClient, taskManager)

	// 初始化 TaskSubmitter
	taskSubmitter := NewTaskSubmitter(redisClient, mqttClient)

	// 初始化 UserRpcService
	userRpcService := NewUserRpcServiceImpl()

	// 初始化设备查询Repository（用于配网遥控MRID解析）
	var equipmentRepo store.EquipmentRepository
	if factory, err := database.GetRDSFactory(); err == nil {
		equipmentRepo = factory.EquipmentRepository()
	} else {
		log.Printf("初始化设备查询Repository失败: %v", err)
	}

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
	}
}

// SendYkCmd 发送遥控请求
func (s *ControlService) SendYkCmd(req model.CtrlReqInfo) error {
	// 如果时间戳为0，自动设置为当前时间
	if req.Time == 0 {
		req.Time = time.Now().UnixMilli()
		log.Printf("遥控请求time字段为0，自动设置为当前时间戳: %d", req.Time)
	}

	req.Code = conf.YkCodeYkReq

	// 将请求对象转换为JSON字符串
	reqJson, err := json.Marshal(req)
	if err != nil {
		log.Printf("序列化遥控请求失败: %v", err)
		return fmt.Errorf("序列化遥控请求失败")
	}

	s.mqMsgHandler.HandleMsg(conf.MQTagTypeControl, string(reqJson))
	return nil
}

// SendPwYkCmdSyn 发送配网遥控请求（根据设备类型解析MRID）同步方法
// 发送请求后轮询 Redis 等待 MQTT 返回结果，超时 30 秒
func (s *ControlService) SendPwYkCmdSyn(c *gin.Context, req model.CtrlReqInfo) *model.SyncCmdResult {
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
		parts := strings.Split(data.MRID, ":")
		if len(parts) > 0 && parts[0] != "" {
			mrids = append(mrids, parts[0])
		}
	}

	results, success := s.waitForResultWithDetail(req.UUID, mrids, 30*time.Second)
	if !success {
		var reasons []string
		for _, r := range results {
			if r.Result != 1 {
				reasons = append(reasons, "设备"+r.MRID+": "+r.Reason)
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

	results, success := s.waitForResultWithDetail(req.UUID, []string{mrid}, 30*time.Second)
	if !success || len(results) == 0 {
		reason := "等待参数命令结果超时"
		if len(results) > 0 && results[0].Reason != "" {
			reason = results[0].Reason
		}
		return &model.SyncCmdResult{Success: false, Reason: reason}
	}
	return &model.SyncCmdResult{Success: true, Reason: ""}
}

// waitForResultWithDetail 轮询 Redis 等待配网命令执行结果，返回详细结果列表
func (s *ControlService) waitForResultWithDetail(uuid string, mrids []string, timeout time.Duration) ([]model.PwCmdResult, bool) {
	if s.redisClient == nil {
		log.Printf("同步等待遥控结果失败: Redis客户端未初始化")
		return nil, false
	}
	if len(mrids) == 0 {
		return nil, true
	}

	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()

	ticker := time.NewTicker(500 * time.Millisecond)
	defer ticker.Stop()

	resultList := make([]model.PwCmdResult, 0, len(mrids))

	for {
		select {
		case <-ctx.Done():
			log.Printf("同步等待遥控结果超时, uuid=%s, mrids=%v", uuid, mrids)
			return resultList, false
		case <-ticker.C:
			allDone := true
			allSuccess := true
			resultList = resultList[:0]

			for _, mrid := range mrids {
				key := conf.RedisKeyTmpPeiwangResult + ":" + uuid + ":" + mrid
				var result model.PwCmdResult
				err := s.redisClient.GetObject(key, &result)
				if err != nil {
					allDone = false
					break
				}
				resultList = append(resultList, result)
				if result.Result != 1 {
					allSuccess = false
				}
			}

			if allDone {
				return resultList, allSuccess
			}
		}
	}
}

// resolvePwYkData 解析配网遥控 MRID，返回新的数据副本（不修改入参）
func (s *ControlService) resolvePwYkData(c *gin.Context, data []model.CtrlReqData) ([]model.CtrlReqData, error) {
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
		equipment, err := s.equipmentRepo.GetById(c, id)
		if err != nil || equipment == nil {
			return nil, fmt.Errorf("设备查询为空")
		}

		log.Printf("查询设备: mrid=%s, name=%s", equipment.Mrid, equipment.Name)

		ykMrid := ""
		if equipment.ParentMrid == nil || *equipment.ParentMrid == "" {
			ykMrid = equipment.Mrid + ":" + parts[1]
		} else {
			// 查询绑定的RTU
			rtu, err := s.equipmentRepo.GetById(c, *equipment.ParentMrid)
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

		ctrlReqData.MRID = ykMrid
	}

	return resolved, nil
}

// sendPwYkCmdInternal 将已解析的遥控请求序列化并发送给 MQTT
func (s *ControlService) sendPwYkCmdInternal(req model.CtrlReqInfo) error {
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

	// 设置时间戳
	req.Time = time.Now().UnixMilli()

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

// SendSetCmdSyn 发送设置点请求命令（同步执行）
// 发送请求后轮询 Redis 等待 MQTT 返回结果，超时 30 秒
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

	// 清除旧的设点结果，避免读到历史数据
	if s.redisClient != nil {
		for _, mrid := range mrids {
			key := conf.RedisKeyYkAcqRspResult + ":" + mrid
			if err := s.redisClient.Del(key); err != nil {
				log.Printf("清除旧设点结果失败, key: %s, error: %v", key, err)
			}
		}
	}

	// 复用异步发送逻辑
	if err := s.SendSetCmd(req); err != nil {
		log.Printf("同步设点命令发送失败: %v", err)
		return &model.SyncCmdResult{Success: false, Reason: err.Error()}
	}

	// 等待结果
	results, success := s.waitForSetpointResult(mrids, 30*time.Second)
	if !success {
		var reasons []string
		for _, r := range results {
			if r.Result != conf.YKRspResultSuccess {
				reasons = append(reasons, "设备"+r.MRID+": "+r.Reason)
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

// waitForSetpointResult 轮询 Redis 等待设点命令执行结果
func (s *ControlService) waitForSetpointResult(mrids []string, timeout time.Duration) ([]model.AcqCtrlRspResult, bool) {
	if s.redisClient == nil {
		log.Printf("同步等待设点结果失败: Redis客户端未初始化")
		return nil, false
	}
	if len(mrids) == 0 {
		return nil, true
	}

	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()

	ticker := time.NewTicker(100 * time.Millisecond)
	defer ticker.Stop()

	resultList := make([]model.AcqCtrlRspResult, 0, len(mrids))

	for {
		select {
		case <-ctx.Done():
			log.Printf("同步等待设点结果超时, mrids=%v", mrids)
			return resultList, false
		case <-ticker.C:
			allDone := true
			allSuccess := true
			resultList = resultList[:0]

			for _, mrid := range mrids {
				result, err := s.redisClient.GetYKAcqRspResult(mrid)
				if err != nil || result == nil {
					allDone = false
					break
				}
				resultList = append(resultList, *result)
				if result.Result != conf.YKRspResultSuccess {
					allSuccess = false
				}
			}

			if allDone {
				return resultList, allSuccess
			}
		}
	}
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

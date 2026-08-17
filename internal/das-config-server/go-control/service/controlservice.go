package service

import (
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
func (s *ControlService) SendPwYkCmdSyn(c *gin.Context, req model.CtrlReqInfo) bool {
	return true
}

// SendPwYkCmd 发送配网遥控请求（根据设备类型解析MRID）
func (s *ControlService) SendPwYkCmd(c *gin.Context, req model.CtrlReqInfo) error {
	if s.equipmentRepo == nil {
		return fmt.Errorf("设备查询服务未初始化")
	}

	// 如果时间戳为0，自动设置为当前时间
	if req.Time == 0 {
		req.Time = time.Now().UnixMilli()
		log.Printf("配网遥控请求time字段为0，自动设置为当前时间戳: %d", req.Time)
	}

	req.Code = conf.YkCodeYkReq

	// 遍历每个遥控数据，根据设备类型解析MRID
	for i := range req.Data {
		ctrlReqData := &req.Data[i]
		mrid := ctrlReqData.MRID

		parts := strings.Split(mrid, ":")
		if len(parts) <= 1 || parts[1] == "" {
			return fmt.Errorf("传参遥控点异常")
		}
		id := parts[0]

		// 查询设备
		equipment, err := s.equipmentRepo.GetById(c, id)
		if err != nil {
			return fmt.Errorf("设备查询为空")
		}

		log.Printf("equipment: %+v", equipment)

		ykMrid := ""
		if equipment.ParentMrid == nil || *equipment.ParentMrid == "" {
			ykMrid = equipment.Mrid + ":" + parts[1]
		} else {
			// 查询绑定的RTU
			rtu, err := s.equipmentRepo.GetById(c, *equipment.ParentMrid)
			if err != nil {
				return fmt.Errorf("设备绑定的rtu查询为空")
			}

			var rtuEquipType, rtuEquipSmallType int64
			if rtu.EquipmentType != nil {
				rtuEquipType = *rtu.EquipmentType
			}
			if rtu.EquipmentSmalltype != nil {
				rtuEquipSmallType = *rtu.EquipmentSmalltype
			}
			log.Printf("rtu: equipmentType=%d, equipmentSmallType=%d", rtuEquipType, rtuEquipSmallType)

			isDtu := rtu.EquipmentType != nil && *rtu.EquipmentType == 20003 &&
				rtu.EquipmentSmalltype != nil && *rtu.EquipmentSmalltype == 100024
			isFtu := rtu.EquipmentType != nil && *rtu.EquipmentType == 20004 &&
				rtu.EquipmentSmalltype != nil && *rtu.EquipmentSmalltype == 100018

			if isFtu || isDtu {
				id = rtu.Mrid
			} else {
				// SCU控制自身
				id = equipment.Mrid
			}
			ykMrid = id + ":" + parts[1]
		}

		ctrlReqData.MRID = ykMrid
	}

	// 将请求对象转换为JSON字符串，调用通用遥控下发逻辑
	reqJson, err := json.Marshal(req)
	if err != nil {
		log.Printf("序列化遥控请求失败: %v", err)
		return fmt.Errorf("序列化遥控请求失败")
	}

	s.mqMsgHandler.HandleMsg(conf.MQTagTypeControl, string(reqJson))
	return nil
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

		key := fmt.Sprintf("%s:%s:%s", conf.RedisKeyTmpPeiwangResult, uuid, mrid)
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

		key := fmt.Sprintf("%s:%s:%s", conf.RedisKeyTmpControlResult, uuid, mrid)
		err := s.redisClient.GetObject(key, &result)
		if err != nil {
			log.Printf("获取遥控结果失败! 原因：从内存库获取遥控结果失败！key=%s, err=%v", key, err)
			return nil, fmt.Errorf("获取遥控结果失败! 原因：从内存库获取遥控结果失败！")
		}

		resultList = append(resultList, result)
	}

	return resultList, nil
}

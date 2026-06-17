package control

import (
	"encoding/json"
	"fmt"
	"log"
	"strings"
	"time"

	"git.utapp.cn/das-go/internal/das-config-server/go-control/config"
	"git.utapp.cn/das-go/internal/das-config-server/go-control/model"
	myMqtt "git.utapp.cn/das-go/internal/das-config-server/go-control/mqtt"
	"git.utapp.cn/das-go/internal/das-config-server/go-control/redis"
	"git.utapp.cn/das-go/internal/das-config-server/go-control/service"
	"git.utapp.cn/das-go/internal/das-config-server/mqtthandler"
	"git.utapp.cn/das-go/internal/das-config-server/store"
	"git.utapp.cn/das-go/internal/das-config-server/store/database"
	"git.utapp.cn/das-go/internal/pkg/datasource"
	"git.utapp.cn/das-go/internal/pkg/response"
	"github.com/gin-gonic/gin"
)

// RemoteControlController 遥控控制器
type RemoteControlController struct {
	MQMsgHandler  *service.MQMsgHandler
	equipmentRepo store.EquipmentRepository
	redisClient   *redis.Client
}

func newRemoteControlController() *RemoteControlController {
	// 获取 Redis 客户端（使用项目公共组件）
	redisClient, err := datasource.GetRedisManager().GetClient("DB0")
	if err != nil {
		log.Printf("获取 Redis 客户端失败: %v", err)
		return nil
	}

	// 包装为 go-control/redis.Client 类型
	goControlRedis := redis.NewClient(redisClient.Client)

	// 获取 MQTT 生产者（使用项目公共组件）
	mqttProducer := mqtthandler.GetPublisher()

	// 包装已有的MQTT客户端为 go-control/mqtt.Client
	mqttClient := myMqtt.NewClientWithExisting(mqttProducer.GetClient())

	// 初始化 YKTaskListManager（单例）
	taskManager := service.GetInstance(goControlRedis)

	// 初始化 YKPointLocker
	ykPointLocker := service.NewYKPointLocker(goControlRedis, taskManager)

	// 初始化 TaskSubmitter
	taskSubmitter := service.NewTaskSubmitter(goControlRedis, mqttClient)

	// 初始化 UserRpcService
	userRpcService := service.NewUserRpcServiceImpl()

	// 初始化设备查询Repository（用于配网遥控MRID解析）
	var equipmentRepo store.EquipmentRepository
	if factory, err := database.GetRDSFactory(); err == nil {
		equipmentRepo = factory.EquipmentRepository()
	} else {
		log.Printf("初始化设备查询Repository失败: %v", err)
	}

	// 创建并返回 RemoteControlController
	return &RemoteControlController{
		MQMsgHandler: service.NewMQMsgHandler(
			mqttClient,
			goControlRedis,
			ykPointLocker,
			taskManager,
			taskSubmitter,
			userRpcService,
		),
		equipmentRepo: equipmentRepo,
		redisClient:   goControlRedis,
	}
}

// InstallControlTestRouter 控制测试路由注册（兼容已有引用）
func InstallControlTestRouter(router *gin.Engine) {
	// 控制测试路由占位
}

// InstallRemoteControlRouter 注册遥控路由
func InstallRemoteControlRouter(router *gin.Engine) {
	g := router.Group("/config/gxjc/control")
	ctrl := newRemoteControlController()
	g.POST("/sendYkCmd", ctrl.sendYkCmd)
	g.POST("/sendPwYkCmd", ctrl.sendPwYkCmd)
	g.POST("/sendPWCallCmd", ctrl.sendPWCallCmd)
	g.POST("/sendPWParamCmd", ctrl.sendPWParamCmd)
	g.GET("/getPWCmdResult", ctrl.getPWCmdResult)
	g.GET("/getYkCmdResult", ctrl.getYkCmdResult)
}

// sendYkCmd 发送遥控请求
// @Summary 发送遥控请求
// @Description 接收遥控请求参数并下发遥控指令
// @Tags 遥控控制
// @Accept json
// @Produce json
// @Param request body model.CtrlReqInfo true "遥控请求参数"
// @Success 200 {object} response.ApiResult "请求成功"
// @Router /config/gxjc/control/sendYkCmd [post]
func (ctrl *RemoteControlController) sendYkCmd(c *gin.Context) {
	var req model.CtrlReqInfo
	if err := c.ShouldBindJSON(&req); err != nil {
		response.FailWithMessage(c, 400, "请求参数错误: "+err.Error())
		return
	}

	if req.Operator == "" {
		response.FailWithMessage(c, 400, "操作人不能为空")
		return
	}
	if req.UUID == "" {
		response.FailWithMessage(c, 400, "UUID不能为空")
		return
	}
	if len(req.Data) == 0 {
		response.FailWithMessage(c, 400, "遥控数据不能为空")
		return
	}

	// 将请求对象转换为JSON字符串
	reqJson, err := json.Marshal(req)
	if err != nil {
		log.Printf("序列化遥控请求失败: %v", err)
		response.FailWithMessage(c, 500, "序列化遥控请求失败")
		return
	}

	ctrl.MQMsgHandler.HandleMsg(config.MQTagTypeControl, string(reqJson))
	response.WriteYfkResponse(c, nil, "发送遥控请求命令成功！")

}

// sendPwYkCmd 发送配网遥控请求命令
// @Summary 发送配网遥控请求命令
// @Description 发送配网遥控请求命令（根据设备类型解析MRID）
// @Tags 遥控控制
// @Accept json
// @Produce json
// @Param request body model.CtrlReqInfo true "遥控请求参数"
// @Success 200 {object} response.ApiResult "请求成功"
// @Router /config/gxjc/control/sendPwYkCmd [post]
func (ctrl *RemoteControlController) sendPwYkCmd(c *gin.Context) {
	var req model.CtrlReqInfo
	if err := c.ShouldBindJSON(&req); err != nil {
		response.FailWithMessage(c, 400, "请求参数错误: "+err.Error())
		return
	}

	if req.Operator == "" {
		response.FailWithMessage(c, 400, "操作人不能为空")
		return
	}
	if req.UUID == "" {
		response.FailWithMessage(c, 400, "UUID不能为空")
		return
	}
	if len(req.Data) == 0 {
		response.FailWithMessage(c, 400, "遥控数据不能为空")
		return
	}

	if ctrl.equipmentRepo == nil {
		response.FailWithMessage(c, 500, "设备查询服务未初始化")
		return
	}

	// 遍历每个遥控数据，根据设备类型解析MRID
	for i := range req.Data {
		ctrlReqData := &req.Data[i]
		mrid := ctrlReqData.MRID

		parts := strings.Split(mrid, ":")
		if len(parts) <= 1 || parts[1] == "" {
			response.FailWithMessage(c, 400, "传参遥控点异常")
			return
		}
		id := parts[0]

		// 查询设备
		equipment, err := ctrl.equipmentRepo.GetById(c, id)
		if err != nil {
			response.FailWithMessage(c, 400, "设备查询为空")
			return
		}

		log.Printf("equipment: %+v", equipment)

		ykMrid := ""
		if equipment.ParentMrid == nil || *equipment.ParentMrid == "" {
			ykMrid = equipment.Mrid + ":" + parts[1]
		} else {
			// 查询绑定的RTU
			rtu, err := ctrl.equipmentRepo.GetById(c, *equipment.ParentMrid)
			if err != nil {
				response.FailWithMessage(c, 400, "设备绑定的rtu查询为空")
				return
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
		response.FailWithMessage(c, 500, "序列化遥控请求失败")
		return
	}

	ctrl.MQMsgHandler.HandleMsg(config.MQTagTypeControl, string(reqJson))
	response.WriteYfkResponse(c, nil, "发送配网遥控请求命令成功！")
}

// sendPWCallCmd 发送配网总召请求命令
// @Summary 发送配网总召请求命令
// @Description 发送配网总召请求命令（总召遥信/总召遥测）
// @Tags 遥控控制
// @Accept json
// @Produce json
// @Param request body model.PWCallReqInfo true "总召请求参数"
// @Success 200 {object} response.ApiResult "请求成功"
// @Router /config/gxjc/control/sendPWCallCmd [post]
func (ctrl *RemoteControlController) sendPWCallCmd(c *gin.Context) {
	var req model.PWCallReqInfo
	if err := c.ShouldBindJSON(&req); err != nil {
		response.FailWithMessage(c, 400, "请求参数错误: "+err.Error())
		return
	}

	if req.UUID == "" {
		response.FailWithMessage(c, 400, "传入的【客户端请求UUID唯一编号】不能为空")
		return
	}

	if req.Data.DeviceId == "" {
		response.FailWithMessage(c, 400, "传入的具体总召信息(data)为空！")
		return
	}

	// 操作类型：0-总召遥信,1-总召遥测
	operDesc := ""
	switch req.Data.Type {
	case 0: // 总召遥信
		operDesc = "总召遥信"
		req.Code = config.YkCodePwCallYxReq
		if len(req.Data.Paras) == 0 {
			response.FailWithMessage(c, 400, "传入的量测参数(paras)为空！")
			return
		}
	case 1: // 总召遥测
		operDesc = "总召遥测"
		req.Code = config.YkCodePwCallYcReq
		if len(req.Data.Paras) == 0 {
			response.FailWithMessage(c, 400, "传入的量测参数(paras)为空！")
			return
		}
	default:
		response.FailWithMessage(c, 400, "传入的操作类型(type)不支持！")
		return
	}

	// 设置时间戳
	req.Time = time.Now().UnixMilli()

	// 将请求对象转换为JSON字符串
	reqJson, err := json.Marshal(req)
	if err != nil {
		log.Printf("序列化总召请求失败: %v", err)
		response.FailWithMessage(c, 500, "序列化总召请求失败")
		return
	}

	// 处理消息
	ctrl.MQMsgHandler.HandleMsg(config.MQTagTypePwcall, string(reqJson))
	response.WriteYfkResponse(c, nil, fmt.Sprintf("发送【配网%s】请求命令成功！", operDesc))
}

// sendPWParamCmd 发送配网参数相关请求命令
// @Summary 发送配网参数相关请求命令
// @Description 发送配网参数相关（参数查询、参数设置、参数激活、撤销参数设置）请求命令
// @Tags 遥控控制
// @Accept json
// @Produce json
// @Param request body model.PWParamReqInfo true "参数请求参数"
// @Success 200 {object} response.ApiResult "请求成功"
// @Router /config/gxjc/control/sendPWParamCmd [post]
func (ctrl *RemoteControlController) sendPWParamCmd(c *gin.Context) {
	var req model.PWParamReqInfo
	if err := c.ShouldBindJSON(&req); err != nil {
		response.FailWithMessage(c, 400, "请求参数错误: "+err.Error())
		return
	}

	if req.UUID == "" {
		response.FailWithMessage(c, 400, "传入的【客户端请求UUID唯一编号】不能为空")
		return
	}

	if req.Data.DeviceId == "" {
		response.FailWithMessage(c, 400, "传入的具体信息(data)为空！")
		return
	}

	// 操作类型：0-参数查询,1-参数设置,2-参数激活,3-撤销参数设置
	operDesc := ""
	switch req.Data.Type {
	case 0: // 参数查询
		operDesc = "参数查询"
		req.Code = config.YkCodePwParamGetReq
		if len(req.Data.Paras) == 0 {
			response.FailWithMessage(c, 400, "传入的量测参数(paras)为空！")
			return
		}
	case 1: // 参数设置
		operDesc = "参数设置"
		req.Code = config.YkCodePwParamSetReq
		if len(req.Data.Paras) == 0 {
			response.FailWithMessage(c, 400, "传入的量测参数(paras)为空！")
			return
		}
	case 2: // 参数激活
		operDesc = "参数激活"
		req.Code = config.YkCodePwParamActivateReq
	case 3: // 撤销参数设置
		operDesc = "撤销参数设置"
		req.Code = config.YkCodePwParamCancelReq
	default:
		response.FailWithMessage(c, 400, "传入的操作类型(type)不支持！")
		return
	}

	// 设置时间戳
	req.Time = time.Now().UnixMilli()

	// 将请求对象转换为JSON字符串
	reqJson, err := json.Marshal(req)
	if err != nil {
		log.Printf("序列化参数请求失败: %v", err)
		response.FailWithMessage(c, 500, "序列化参数请求失败")
		return
	}

	// 处理消息
	ctrl.MQMsgHandler.HandleMsg(config.MQTagTypePwparam, string(reqJson))
	response.WriteYfkResponse(c, nil, fmt.Sprintf("发送【配网%s】请求命令成功！", operDesc))
}

// getPWCmdResult 获取配网相关请求命令结果
// @Summary 获取配网相关请求命令结果
// @Description 获取配网相关（总召，参数查询、设置等）请求命令结果
// @Tags 遥控控制
// @Accept json
// @Produce json
// @Param uuid query string true "客户端请求UUID唯一编号"
// @Param mrids query string true "设备Mrid列表(用逗号分割)"
// @Success 200 {object} response.ApiResult{data=[]pwCmdResult} "查询成功"
// @Router /config/gxjc/control/getPWCmdResult [get]
func (ctrl *RemoteControlController) getPWCmdResult(c *gin.Context) {
	uuid := c.Query("uuid")
	mrids := c.Query("mrids")

	if uuid == "" {
		response.FailWithMessage(c, 400, "传入的【客户端请求UUID唯一编号】不能为空")
		return
	}
	if mrids == "" {
		response.FailWithMessage(c, 400, "传入的【设备Mrid列表】不能为空")
		return
	}

	if ctrl.redisClient == nil {
		response.FailWithMessage(c, 500, "Redis客户端未初始化")
		return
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

		key := fmt.Sprintf("%s:%s:%s", config.RedisKeyTmpPeiwangResult, uuid, mrid)
		err := ctrl.redisClient.GetObject(key, &result)
		if err != nil {
			log.Printf("获取遥控结果失败! 原因：从内存库获取遥控结果失败！key=%s, err=%v", key, err)
			response.FailWithMessage(c, 500, "获取遥控结果失败! 原因：从内存库获取遥控结果失败！")
			return
		}

		// 如果Redis中没有该key，GetObject返回nil，result保持默认值
		resultList = append(resultList, result)
	}

	response.WriteYfkResponse(c, nil, resultList)

}

// getYkCmdResult 获取遥控请求命令结果
// @Summary 获取遥控请求命令结果
// @Description 获取遥控（控分/控合）请求命令结果
// @Tags 遥控控制
// @Accept json
// @Produce json
// @Param uuid query string true "客户端请求UUID唯一编号"
// @Param mrids query string true "遥控点Mrid列表(用逗号分割)"
// @Success 200 {object} response.ApiResult{data=[]model.TmpControlResult} "查询成功"
// @Router /config/gxjc/control/getYkCmdResult [get]
func (ctrl *RemoteControlController) getYkCmdResult(c *gin.Context) {
	uuid := c.Query("uuid")
	mrids := c.Query("mrids")

	if uuid == "" {
		response.FailWithMessage(c, 400, "传入的【客户端请求UUID唯一编号】不能为空")
		return
	}
	if mrids == "" {
		response.FailWithMessage(c, 400, "传入的【遥控点Mrid列表】不能为空")
		return
	}

	if ctrl.redisClient == nil {
		response.FailWithMessage(c, 500, "Redis客户端未初始化")
		return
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

		key := fmt.Sprintf("%s:%s:%s", config.RedisKeyTmpControlResult, uuid, mrid)
		err := ctrl.redisClient.GetObject(key, &result)
		if err != nil {
			log.Printf("获取遥控结果失败! 原因：从内存库获取遥控结果失败！key=%s, err=%v", key, err)
			response.FailWithMessage(c, 500, "获取遥控结果失败! 原因：从内存库获取遥控结果失败！")
			return
		}

		resultList = append(resultList, result)
	}

	response.WriteYfkResponse(c, nil, resultList)
}

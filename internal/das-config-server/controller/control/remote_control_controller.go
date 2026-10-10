package control

import (
	"fmt"

	"git.utapp.cn/das-go/internal/das-config-server/go-control/model"
	"git.utapp.cn/das-go/internal/das-config-server/go-control/service"
	util2 "git.utapp.cn/das-go/internal/das-config-server/go-control/util"
	"git.utapp.cn/das-go/internal/pkg/response"
	"github.com/gin-gonic/gin"
)

// RemoteControlController 遥控控制器
type RemoteControlController struct {
	controlService *service.ControlService
}

func newRemoteControlController() *RemoteControlController {
	return &RemoteControlController{
		controlService: service.GetControlService(),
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
	g.POST("/sendPwYkCmdSyn", ctrl.sendPwYkCmdSyn)
	g.POST("/sendPWCallCmd", ctrl.sendPWCallCmd)
	g.POST("/sendPWParamCmd", ctrl.sendPWParamCmd)
	g.POST("/sendPWParamCmdSyn", ctrl.sendPWParamCmdSyn)
	g.POST("/sendSetCmd", ctrl.sendSetCmd)
	g.POST("/sendSetCmdSyn", ctrl.sendSetCmdSyn)
	g.POST("/sendSetCmdSynDetail", ctrl.sendSetCmdSynDetail)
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
	if !checkControlAuth(c, &req.ReqInfo) {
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

	if err := ctrl.controlService.SendYkCmd(req); err != nil {
		response.FailWithMessage(c, 500, err.Error())
		return
	}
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
	if !checkControlAuth(c, &req.ReqInfo) {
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

	if err := ctrl.controlService.SendPwYkCmd(c, req); err != nil {
		response.FailWithMessage(c, 500, err.Error())
		return
	}
	response.WriteYfkResponse(c, nil, "发送配网遥控请求命令成功！")
}

// sendPwYkCmdSyn 发送配网遥控请求命令（同步执行）
// @Summary 发送配网遥控请求命令（同步执行）
// @Description 发送配网遥控请求命令并等待执行结果返回
// @Tags 遥控控制
// @Accept json
// @Produce json
// @Param request body model.CtrlReqInfo true "遥控请求参数"
// @Success 200 {object} response.ApiResult{data=bool} "执行结果 true=成功 false=失败"
// @Router /config/gxjc/control/sendPwYkCmdSyn [post]
func (ctrl *RemoteControlController) sendPwYkCmdSyn(c *gin.Context) {
	var req model.CtrlReqInfo
	if err := c.ShouldBindJSON(&req); err != nil {
		response.FailWithMessage(c, 400, "请求参数错误: "+err.Error())
		return
	}
	if !checkControlAuth(c, &req.ReqInfo) {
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

	result := ctrl.controlService.SendPwYkCmdSyn(c, req)
	response.WriteYfkResponse(c, nil, result)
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
	if !checkControlAuth(c, &req.ReqInfo) {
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

	operDesc, err := ctrl.controlService.SendPWCallCmd(req)
	if err != nil {
		response.FailWithMessage(c, 400, err.Error())
		return
	}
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
	if !checkControlAuth(c, &req.ReqInfo) {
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

	operDesc, err := ctrl.controlService.SendPWParamCmd(req)
	if err != nil {
		response.FailWithMessage(c, 400, err.Error())
		return
	}
	response.WriteYfkResponse(c, nil, fmt.Sprintf("发送【配网%s】请求命令成功！", operDesc))
}

// sendPWParamCmdSyn 发送配网参数相关请求命令（同步执行）
// @Summary 发送配网参数相关请求命令（同步执行）
// @Description 发送配网参数请求命令并等待执行结果返回
// @Tags 遥控控制
// @Accept json
// @Produce json
// @Param request body model.PWParamReqInfo true "参数请求参数"
// @Success 200 {object} response.ApiResult{data=model.PwCmdResult} "执行结果"
// @Router /config/gxjc/control/sendPWParamCmdSyn [post]
func (ctrl *RemoteControlController) sendPWParamCmdSyn(c *gin.Context) {
	var req model.PWParamReqInfo
	if err := c.ShouldBindJSON(&req); err != nil {
		response.FailWithMessage(c, 400, "请求参数错误: "+err.Error())
		return
	}
	if !checkControlAuth(c, &req.ReqInfo) {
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

	result := ctrl.controlService.SendPWParamCmdSyn(req)
	response.WriteYfkResponse(c, nil, result)
}

// sendSetCmdSyn 发送设置点请求命令（同步执行）
// @Summary 发送设置点请求命令（同步执行）
// @Description 发送设点请求命令并等待执行结果返回
// @Tags 遥控控制
// @Accept json
// @Produce json
// @Param request body model.SetpointReqInfo true "设置点请求参数"
// @Success 200 {object} response.ApiResult{data=model.SyncCmdResult} "执行结果"
// @Router /config/gxjc/control/sendSetCmdSyn [post]
func (ctrl *RemoteControlController) sendSetCmdSyn(c *gin.Context) {
	var req model.SetpointReqInfo
	if err := c.ShouldBindJSON(&req); err != nil {
		response.FailWithMessage(c, 400, "请求参数错误: "+err.Error())
		return
	}
	if !checkControlAuth(c, &req.ReqInfo) {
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
		response.FailWithMessage(c, 400, "设置点数据不能为空")
		return
	}

	for _, data := range req.Data {
		if data.MRID == "" {
			response.FailWithMessage(c, 400, "传入的具体设置点信息(data)中设置点唯一标识(mrid)为空！")
			return
		}
	}

	result := ctrl.controlService.SendSetCmdSyn(req)
	response.WriteYfkResponse(c, nil, result)
}

// sendSetCmdSynDetail 发送设置点请求命令（同步执行，返回逐点明细）
// @Summary 发送设置点请求命令（同步执行，返回逐点明细）
// @Description 发送设点请求命令并等待执行结果返回，返回每个点的详细结果
// @Tags 遥控控制
// @Accept json
// @Produce json
// @Param request body model.SetpointReqInfo true "设置点请求参数"
// @Success 200 {object} response.ApiResult{data=[]model.TmpControlResult} "执行结果"
// @Router /config/gxjc/control/sendSetCmdSynDetail [post]
func (ctrl *RemoteControlController) sendSetCmdSynDetail(c *gin.Context) {
	var req model.SetpointReqInfo
	if err := c.ShouldBindJSON(&req); err != nil {
		response.FailWithMessage(c, 400, "请求参数错误: "+err.Error())
		return
	}
	if !checkControlAuth(c, &req.ReqInfo) {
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
		response.FailWithMessage(c, 400, "设置点数据不能为空")
		return
	}

	for _, data := range req.Data {
		if data.MRID == "" {
			response.FailWithMessage(c, 400, "传入的具体设置点信息(data)中设置点唯一标识(mrid)为空！")
			return
		}
	}

	result, err := ctrl.controlService.SendSetCmdSynDetail(req)
	if err != nil {
		response.FailWithMessage(c, 500, err.Error())
		return
	}
	response.WriteYfkResponse(c, nil, result)
}

// sendSetCmd 发送设置点请求命令
// @Summary 发送设置点请求命令
// @Description 接收设置点请求参数并下发设点指令
// @Tags 遥控控制
// @Accept json
// @Produce json
// @Param request body model.SetpointReqInfo true "设置点请求参数"
// @Success 200 {object} response.ApiResult "请求成功"
// @Router /config/gxjc/control/sendSetCmd [post]
func (ctrl *RemoteControlController) sendSetCmd(c *gin.Context) {
	var req model.SetpointReqInfo
	if err := c.ShouldBindJSON(&req); err != nil {
		response.FailWithMessage(c, 400, "请求参数错误: "+err.Error())
		return
	}
	if !checkControlAuth(c, &req.ReqInfo) {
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
		response.FailWithMessage(c, 400, "设置点数据不能为空")
		return
	}

	for _, data := range req.Data {
		if data.MRID == "" {
			response.FailWithMessage(c, 400, "传入的具体设置点信息(data)中设置点唯一标识(mrid)为空！")
			return
		}
	}

	if err := ctrl.controlService.SendSetCmd(req); err != nil {
		response.FailWithMessage(c, 500, err.Error())
		return
	}
	response.WriteYfkResponse(c, nil, "发送设置请求命令成功！")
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

	resultList, err := ctrl.controlService.GetPWCmdResult(uuid, mrids)
	if err != nil {
		response.FailWithMessage(c, 500, err.Error())
		return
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

	resultList, err := ctrl.controlService.GetYkCmdResult(uuid, mrids)
	if err != nil {
		response.FailWithMessage(c, 500, err.Error())
		return
	}
	response.WriteYfkResponse(c, nil, resultList)
}

// checkControlAuth HTTP 入口校验身份
//
// F2/F6 修复后增加 env 开关(部署控制,不改代码):
//   - DAS_GO_CONTROL_AUTH_MODE=strict(默认):HMAC + TaskID+Nonce 都必填
//   - DAS_GO_CONTROL_AUTH_MODE=legacy :不强制 HMAC + TaskID+Nonce(业务方改造期临时用)
//   - DAS_GO_CONTROL_AUTH_MODE=off    :全跳(仅本地调试,严禁生产)
func checkControlAuth(c *gin.Context, reqInfo *model.ReqInfo) bool {
	// off 模式:全跳(便于本地调试)
	if util2.GetAuthMode() == util2.AuthModeOff {
		return true
	}
	isSystem := util2.NewYKCommonUtil().SkipUserCheck(reqInfo.Operator)
	if isSystem {
		// strict 模式:HMAC 必带;legacy 模式:不强制
		if util2.IsHmacCheckEnabled() {
			if reqInfo.SignTs == 0 || reqInfo.Signature == "" {
				response.FailWithMessage(c, 401, "系统身份消息必须携带 signTs + signature(HTTP 客户端必须自签)")
				return false
			}
		}
		// strict 模式:TaskID+Nonce 必带;legacy 模式:不强制
		if util2.IsNonceCheckEnabled() {
			if reqInfo.TaskID == "" || reqInfo.Nonce == "" {
				response.FailWithMessage(c, 401, "系统身份消息必须携带 TaskID + Nonce(HTTP 客户端必须自填,接收方做幂等去重)")
				return false
			}
		}
	} else {
		if reqInfo.Token == "" {
			response.FailWithMessage(c, 401, "操作人 token 不能为空")
			return false
		}
	}
	return true
}

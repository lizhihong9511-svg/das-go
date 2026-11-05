package controller

import (
	"git.utapp.cn/das-go/internal/das-dispatch-server/api"
	"git.utapp.cn/das-go/internal/das-dispatch-server/enums"
	"git.utapp.cn/das-go/internal/das-dispatch-server/service"
	"git.utapp.cn/das-go/internal/pkg/response"
	"github.com/gin-gonic/gin"
)

// InstallBalanceConfigRouter 路由注册函数：在 router.go 中被调用，注册该模块的所有路由
// 入参：router *gin.Engine Gin 引擎实例，HTTP 服务器的核心，负责路由分发
func InstallBalanceConfigRouter(router *gin.Engine) {
	//路由分组，创建 /balanceConfig 前缀的路由组，所有接口路径都会带上此前缀
	g := router.Group("/balance")
	//service.NewService() Service工厂，创建 Service层实例（包含所有业务服务）
	//BalanceConfigService() 获取具体服务，从 Service 工厂中获取 BalanceConfigService 实例
	balanceConfigCtrl := newBalanceConfigController(
		service.NewService().BalanceConfigService(),
		service.NewService().LineBalanceService(),
	)

	//注册 GET 路由，将 URL /balanceConfig/getConfigByAreaId 映射到 GetBalanceConfig 方法
	g.GET("/getConfigByAreaId", balanceConfigCtrl.GetConfigByAreaId)

	//注册 POST 路由，保存控制参数配置
	g.POST("/saveConfig", balanceConfigCtrl.SaveConfig)

	//注册 GET 路由，查询台区最新主动平衡参数
	g.GET("/getLastParam", balanceConfigCtrl.GetLastParam)

	//注册 GET 路由，查询微电网最新主动平衡参数
	g.GET("/getLastNetParam", balanceConfigCtrl.GetLastNetParam)

	//注册 GET 路由，查询电压合格信息
	g.GET("/getVoltageInfo", balanceConfigCtrl.GetVoltageInfo)

	//注册 POST 路由，模拟主动平衡-电压
	g.POST("/mockBalanceVol", balanceConfigCtrl.MockBalanceVol)

	//注册 GET 路由，查询配变负载信息
	g.GET("/getTransformerInfo", balanceConfigCtrl.GetTransformerInfo)

	//注册 POST 路由，模拟主动平衡-电流
	g.POST("/mockBalance", balanceConfigCtrl.MockBalance)

	//注册 GET 路由，查询设备列表
	g.GET("/getControlList", balanceConfigCtrl.GetControlList)

	//注册 POST 路由，下发调节命令值
	g.POST("/sendControlValue", balanceConfigCtrl.SendControlValue)

	//注册 GET 路由，查询馈线最新的主动平衡参数
	g.GET("/getHistoryLineParam", balanceConfigCtrl.GetHistoryLineParam)

}

// BalanceConfigController 主动平衡配置相关接口
// Controller 结构体，封装该模块的所有 HTTP 处理方法
type BalanceConfigController struct {
	// Service 层接口,通过依赖注入的方式持有 Service 实例，Controller 通过它调用业务逻辑
	balanceConfigService service.BalanceConfigService
	lineBalanceService   service.LineBalanceService
}

// Controller 构造函数，创建 Controller 实例，注入 Service 依赖
// 入参：Service 接口
// 返回值：Controller 实例
func newBalanceConfigController(balanceConfigService service.BalanceConfigService, lineBalanceService service.LineBalanceService) *BalanceConfigController {
	return &BalanceConfigController{
		balanceConfigService: balanceConfigService,
		lineBalanceService:   lineBalanceService,
	}
}

// GetConfigByAreaId godoc
// @Summary     获取平衡配置
// @Description 根据区域ID获取平衡配置信息
// @Tags        平衡配置管理
// @Accept      json
// @Produce     json
// @Param       AreaId header string true "区域ID"
// @Success     200 {object} response.ApiResult "查询成功"
// @Router      /balance/getConfigByAreaId [get]
func (c *BalanceConfigController) GetConfigByAreaId(ctx *gin.Context) {
	areaId := ctx.Query("areaId")
	list, err := c.balanceConfigService.GetConfigByAreaId(ctx, areaId)
	if err != nil {
		response.Fail(ctx, err)
		return
	}
	response.OkWithData(ctx, list)
}

// SaveConfig godoc
// @Summary     保存控制参数
// @Description 保存控制参数配置列表
// @Tags        平衡配置管理
// @Accept      json
// @Produce     json
// @Param       configs body []api.BalanceConfig true "配置列表"
// @Success     200 {object} response.ApiResult "保存成功"
// @Router      /balance/saveConfig [post]
func (c *BalanceConfigController) SaveConfig(ctx *gin.Context) {
	var configs []*api.BalanceConfig
	if err := ctx.ShouldBindJSON(&configs); err != nil {
		response.Fail(ctx, err)
		return
	}
	// 从请求头或上下文中获取 regionId
	regionId := ctx.GetHeader("region")
	err := c.balanceConfigService.SaveConfig(ctx, configs, regionId)
	if err != nil {
		response.Fail(ctx, err)
		return
	}
	response.OkWithData(ctx, true)
}

// GetLastParam godoc
// @Summary     获取台区最新主动平衡参数
// @Description 根据台区ID查询最新的主动平衡参数
// @Tags        台区平衡管理
// @Accept      json
// @Produce     json
// @Param       areaId query string true "台区ID"
// @Success     200 {object} response.ApiResult{data=api.BalanceParamVo} "查询成功"
// @Router      /balance/getLastParam [get]
func (c *BalanceConfigController) GetLastParam(ctx *gin.Context) {
	courtsId := ctx.Query("areaId")
	if courtsId == "" {
		response.FailWithMessage(ctx, 400, "台区ID不能为空")
		return
	}

	result, err := c.balanceConfigService.GetCourtsLastParam(ctx, courtsId)
	if err != nil {
		response.Fail(ctx, err)
		return
	}
	response.OkWithData(ctx, result)
}

// GetLastNetParam godoc
// @Summary     获取微电网最新主动平衡参数
// @Description 根据区域ID和区域类型查询微电网最新的主动平衡参数
// @Tags        微电网平衡管理
// @Accept      json
// @Produce     json
// @Param       areaId query string true "区域ID"
// @Param       areaType query string true "区域类型(NETWORK/MINI_NETWORK)"
// @Success     200 {object} response.ApiResult{data=api.NetWorkBalanceParamVo} "查询成功"
// @Router      /balance/getLastNetParam [get]
func (c *BalanceConfigController) GetLastNetParam(ctx *gin.Context) {
	areaId := ctx.Query("areaId")
	if areaId == "" {
		response.FailWithMessage(ctx, 400, "区域ID不能为空")
		return
	}

	areaTypeStr := ctx.Query("areaType")
	if areaTypeStr == "" {
		response.FailWithMessage(ctx, 400, "区域类型不能为空")
		return
	}

	var areaType enums.AreaTypeEnum
	if err := areaType.UnmarshalJSON([]byte(`"` + areaTypeStr + `"`)); err != nil {
		response.FailWithMessage(ctx, 400, "无效的区域类型: "+areaTypeStr)
		return
	}

	result, err := c.balanceConfigService.GetLastNetParam(ctx, areaId, areaType)
	if err != nil {
		response.Fail(ctx, err)
		return
	}
	response.OkWithData(ctx, result)
}

// GetVoltageInfo godoc
// @Summary     查询电压合格信息
// @Description 根据区域ID查询电压合格信息
// @Tags        电压管理
// @Accept      json
// @Produce     json
// @Param       areaId query string true "区域id"
// @Success     200 {object} response.ApiResult{data=api.VoltageInfoVo} "查询成功"
// @Router      /balance/getVoltageInfo [get]
func (c *BalanceConfigController) GetVoltageInfo(ctx *gin.Context) {
	areaId := ctx.Query("areaId")
	if areaId == "" {
		response.FailWithMessage(ctx, 400, "区域id不能为空")
		return
	}

	// 从请求上下文中获取 token
	token := ctx.GetHeader("Authorization")
	if token == "" {
		token = ctx.GetHeader("token")
	}

	result, err := c.balanceConfigService.GetVoltageInfo(ctx, areaId, token)
	if err != nil {
		response.Fail(ctx, err)
		return
	}
	response.OkWithData(ctx, result)
}

// MockBalanceVol godoc
// @Summary     模拟主动平衡-电压
// @Description 模拟主动平衡电压计算
// @Tags        电压管理
// @Accept      json
// @Produce     json
// @Param       loadInfoVo body api.VoltageInfoVo true "电压信息"
// @Success     200 {object} response.ApiResult{data=api.BalanceDto} "计算成功"
// @Router      /balance/mockBalanceVol [post]
func (c *BalanceConfigController) MockBalanceVol(ctx *gin.Context) {
	var loadInfoVo api.VoltageInfoVo
	if err := ctx.ShouldBindJSON(&loadInfoVo); err != nil {
		response.Fail(ctx, err)
		return
	}

	// 从请求头获取 region
	regionId := ctx.GetHeader("region")

	result, err := c.balanceConfigService.MockBalanceVol(ctx, &loadInfoVo, regionId)
	if err != nil {
		response.Fail(ctx, err)
		return
	}
	response.OkWithData(ctx, result)
}

// GetTransformerInfo godoc
// @Summary     查询配变负载信息
// @Description 根据区域ID查询配变负载信息
// @Tags        电压管理
// @Accept      json
// @Produce     json
// @Param       areaId query string true "区域id"
// @Success     200 {object} response.ApiResult{data=api.LoadInfoVo} "查询成功"
// @Router      /balance/getTransformerInfo [get]
func (c *BalanceConfigController) GetTransformerInfo(ctx *gin.Context) {
	areaId := ctx.Query("areaId")
	if areaId == "" {
		response.FailWithMessage(ctx, 400, "区域id不能为空")
		return
	}

	// 从请求头获取 token
	token := ctx.GetHeader("Authorization")
	if token == "" {
		token = ctx.GetHeader("token")
	}

	result, err := c.balanceConfigService.GetTransformerInfo(ctx, areaId, token)
	if err != nil {
		response.Fail(ctx, err)
		return
	}
	response.OkWithData(ctx, result)
}

// MockBalance godoc
// @Summary     模拟主动平衡-电流
// @Description 模拟主动平衡电流计算
// @Tags        电流管理
// @Accept      json
// @Produce     json
// @Param       loadInfoVo body api.LoadInfoVo true "负载信息"
// @Success     200 {object} response.ApiResult{data=api.BalanceDto} "计算成功"
// @Router      /balance/mockBalance [post]
func (c *BalanceConfigController) MockBalance(ctx *gin.Context) {
	var loadInfoVo api.LoadInfoVo
	if err := ctx.ShouldBindJSON(&loadInfoVo); err != nil {
		response.Fail(ctx, err)
		return
	}

	// 从请求头获取 region
	regionId := ctx.GetHeader("region")

	result, err := c.balanceConfigService.MockBalance(ctx, &loadInfoVo, regionId)
	if err != nil {
		response.Fail(ctx, err)
		return
	}
	response.OkWithData(ctx, result)
}

// GetControlList godoc
// @Summary     查询设备列表
// @Description 根据区域ID查询设备列表
// @Tags        设备管理
// @Accept      json
// @Produce     json
// @Param       areaId query string true "区域id"
// @Success     200 {object} response.ApiResult{data=[]api.ControlAreaVo} "查询成功"
// @Router      /balance/getControlList [get]
func (c *BalanceConfigController) GetControlList(ctx *gin.Context) {
	areaId := ctx.Query("areaId")
	if areaId == "" {
		response.FailWithMessage(ctx, 400, "区域id不能为空")
		return
	}

	// 从请求头获取 region
	regionId := ctx.GetHeader("region")

	result, err := c.balanceConfigService.GetControlList(ctx, areaId, regionId)
	if err != nil {
		response.Fail(ctx, err)
		return
	}
	response.OkWithData(ctx, result)
}

// SendControlValue godoc
// @Summary     下发调节命令值
// @Description 手动下发调节命令值，逐台直接控制设备本体（储能/光伏/充电桩），并落控制日志、进入回执闭环
// @Tags        设备管理
// @Accept      json
// @Produce     json
// @Param       list body []api.ControlAreaVo true "控制区域列表（ctlActivePower 为设备目标有功功率，单位kW）"
// @Success     200 {object} response.ApiResult{data=api.ManualControlResultVo} "下发结果"
// @Router      /balance/sendControlValue [post]
func (c *BalanceConfigController) SendControlValue(ctx *gin.Context) {
	var list []*api.ControlAreaVo
	if err := ctx.ShouldBindJSON(&list); err != nil {
		response.Fail(ctx, err)
		return
	}

	// 从请求头获取 token
	token := ctx.GetHeader("Authorization")
	if token == "" {
		token = ctx.GetHeader("token")
	}

	// 从请求头获取 region
	regionId := ctx.GetHeader("region")

	result, err := c.balanceConfigService.SendControlValue(ctx, list, regionId, token)
	if err != nil {
		response.Fail(ctx, err)
		return
	}
	response.OkWithData(ctx, result)
}

// GetHistoryLineParam godoc
// @Summary     查询馈线最新的主动平衡参数
// @Description 根据管理ID查询馈线历史的主动平衡参数
// @Tags        平衡配置管理
// @Accept      json
// @Produce     json
// @Param       manageId query string true "管理ID"
// @Success     200 {object} response.ApiResult{data=api.LineBalanceParamVo} "查询成功"
// @Router      /balance/getHistoryLineParam [get]
func (c *BalanceConfigController) GetHistoryLineParam(ctx *gin.Context) {
	manageId := ctx.Query("manageId")
	if manageId == "" {
		response.FailWithMessage(ctx, 400, "管理ID不能为空")
		return
	}

	result, err := c.lineBalanceService.GetHistoryLineParam(ctx, manageId)
	if err != nil {
		response.Fail(ctx, err)
		return
	}

	response.OkWithData(ctx, result)
}

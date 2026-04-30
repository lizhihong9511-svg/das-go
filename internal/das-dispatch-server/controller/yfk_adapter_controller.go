package controller

import (
	"git.utapp.cn/das-go/internal/das-dispatch-server/service"
	"git.utapp.cn/das-go/internal/pkg/response"
	"github.com/gin-gonic/gin"
)

// InstallYfkAdapterRouter 路由注册函数：注册云辅控适配器测试接口
// 入参：router *gin.Engine Gin 引擎实例，HTTP 服务器的核心，负责路由分发
func InstallYfkAdapterRouter(router *gin.Engine) {
	// 路由分组，创建 /yfkAdapter 前缀的路由组
	g := router.Group("/yfkAdapter")

	// 创建 Controller 实例，注入 IYfkAdapterService 服务
	yfkAdapterCtrl := newYfkAdapterController(service.NewYfkAdapterService())

	// 注册 GET 路由：查询历史遥测数据
	g.GET("/listHistoryYc", yfkAdapterCtrl.ListHistoryYc)
	// 注册 GET 路由：查询馈线下配变功率曲线
	g.GET("/transformerPowerLine", yfkAdapterCtrl.TransformerPowerLine)
}

// YfkAdapterController 云辅控适配器测试接口
// Controller 结构体，封装该模块的所有 HTTP 处理方法
type YfkAdapterController struct {
	// Service 层接口，通过依赖注入的方式持有 Service 实例
	// 方法作用：调用云辅控适配器服务的业务逻辑
	// 必要性：解耦 Controller 和 Service，便于单元测试和替换实现
	yfkAdapterService service.IYfkAdapterService
}

// newYfkAdapterController Controller 构造函数
// 入参：yfkAdapterService IYfkAdapterService 服务接口
// 返回值：*YfkAdapterController Controller 实例
func newYfkAdapterController(yfkAdapterService service.IYfkAdapterService) *YfkAdapterController {
	return &YfkAdapterController{yfkAdapterService: yfkAdapterService}
}

// TransformerPowerLineRequest 配变功率曲线查询请求参数
type TransformerPowerLineRequest struct {
	// BeginTime 开始时间，格式：2006-01-02 15:04:05
	BeginTime string `form:"beginTime" binding:"required"`

	// EndTime 结束时间，格式：2006-01-02 15:04:05
	EndTime string `form:"endTime" binding:"required"`

	// LineId 馈线ID
	LineId string `form:"lineId" binding:"required"`
}

// ListHistoryYcRequest 查询历史遥测数据请求参数
type ListHistoryYcRequest struct {
	// TerminalIds 终端ID列表，多个ID用逗号分隔
	// 示例："mrid1,mrid2,mrid3"
	TerminalIds string `form:"terminalIds" binding:"required"`

	// PropertyName 属性名
	// 示例："Ua/Uab1"（电压）、"Ia1"（电流）
	PropertyName string `form:"propertyName" binding:"required"`

	// StartTime 开始时间，格式：2006-01-02 15:04:05
	// 示例："2024-01-01 00:00:00"
	StartTime string `form:"startTime" binding:"required"`

	// EndTime 结束时间，格式：2006-01-02 15:04:05
	// 示例："2024-01-01 23:59:59"
	EndTime string `form:"endTime" binding:"required"`
}

// ListHistoryYc godoc
// @Summary     查询历史遥测数据
// @Description 根据终端ID列表、属性名、时间范围查询历史遥测数据
// @Tags        云辅控适配器测试
// @Accept      json
// @Produce     json
// @Param       terminalIds  query string true "终端ID列表，逗号分隔"
// @Param       propertyName query string true "属性名，如：Ua/Uab1, Ia1"
// @Param       startTime    query string true "开始时间，格式：2006-01-02 15:04:05"
// @Param       endTime      query string true "结束时间，格式：2006-01-02 15:04:05"
// @Success     200 {object} response.ApiResult "查询成功"
// @Router      /yfkAdapter/listHistoryYc [get]
func (c *YfkAdapterController) ListHistoryYc(ctx *gin.Context) {
	var req ListHistoryYcRequest
	if err := ctx.ShouldBindQuery(&req); err != nil {
		response.FailWithMessage(ctx, 400, "请求参数错误："+err.Error())
		return
	}

	// 将逗号分隔的终端ID字符串转换为切片
	terminalIds := splitTerminalIds(req.TerminalIds)
	if len(terminalIds) == 0 {
		response.FailWithMessage(ctx, 400, "终端ID列表不能为空")
		return
	}

	// 调用 Service 层查询历史遥测数据
	result, err := c.yfkAdapterService.ListHistoryYc(ctx, terminalIds, req.PropertyName, req.StartTime, req.EndTime)
	if err != nil {
		response.Fail(ctx, err)
		return
	}

	response.OkWithData(ctx, result)
}

// TransformerPowerLine godoc
// @Summary     配变功率曲线查询-配网
// @Description 根据馈线ID和时间范围查询配变功率曲线
// @Tags        云辅控适配器测试
// @Accept      json
// @Produce     json
// @Param       beginTime query string true "开始时间，格式：2006-01-02 15:04:05"
// @Param       endTime   query string true "结束时间，格式：2006-01-02 15:04:05"
// @Param       lineId    query string true "馈线id"
// @Success     200 {object} response.ApiResult "查询成功"
// @Router      /yfkAdapter/transformerPowerLine [get]
func (c *YfkAdapterController) TransformerPowerLine(ctx *gin.Context) {
	var req TransformerPowerLineRequest
	if err := ctx.ShouldBindQuery(&req); err != nil {
		response.FailWithMessage(ctx, 400, "请求参数错误："+err.Error())
		return
	}

	result, err := c.yfkAdapterService.TransformerPowerLine(ctx, req.LineId, req.BeginTime, req.EndTime)
	if err != nil {
		response.Fail(ctx, err)
		return
	}

	response.OkWithData(ctx, result)
}

// splitTerminalIds 将逗号分隔的终端ID字符串转换为切片
// 方法作用：解析请求参数中的终端ID列表
// 必要性：HTTP query参数传递数组的常见方式是用逗号分隔
func splitTerminalIds(terminalIdsStr string) []string {
	if terminalIdsStr == "" {
		return []string{}
	}

	// 按逗号分割
	ids := make([]string, 0)
	start := 0
	for i := 0; i < len(terminalIdsStr); i++ {
		if terminalIdsStr[i] == ',' {
			if i > start {
				ids = append(ids, terminalIdsStr[start:i])
			}
			start = i + 1
		}
	}
	// 添加最后一个元素
	if start < len(terminalIdsStr) {
		ids = append(ids, terminalIdsStr[start:])
	}

	return ids
}

package controller

/**
 * @author liuweihao
 * @version 1.0
 * Create by 2026/09/23
 * @description: 历史操作记录控制器
 */

import (
	"git.utapp.cn/das-go/internal/das-basic-server/api"
	"git.utapp.cn/das-go/internal/das-basic-server/service"
	"git.utapp.cn/das-go/internal/pkg/response"
	"github.com/gin-gonic/gin"
)

type HistoryController struct {
	historyService service.HistoryOperateService
}

func newHistoryController(historyService service.HistoryOperateService) *HistoryController {
	return &HistoryController{historyService: historyService}
}

func InstallHistoryRouter(router *gin.Engine) {
	g := router.Group("/hisOperation")
	historyCtrl := newHistoryController(service.NewService().HistoryOperateService())
	g.POST("/getHisOperateData", historyCtrl.getHisOperateData)
	g.POST("/getHisOperateList", historyCtrl.getHisOperateList)
	g.GET("/getHisOperateById", historyCtrl.getHisOperateById)
}

// getHisOperateData 操作记录数据查询接口(分页)
// @Summary     操作记录数据查询接口(分页)
// @Description 根据条件分页查询历史操作记录
// @Tags        历史操作记录管理
// @Accept      json
// @Produce     json
// @Param       X-Token header string false "认证Token"
// @Param       Status header string false "状态"
// @Param       body body api.HistoryOperateQueryDTO true "查询参数"
// @Success     200 {object} response.ApiResult
// @Router      /hisOperation/getHisOperateData [post]
func (c *HistoryController) getHisOperateData(ctx *gin.Context) {
	var dto api.HistoryOperateQueryDTO
	if err := ctx.ShouldBindJSON(&dto); err != nil {
		response.FailWithMessage(ctx, 400, err.Error())
		return
	}

	token, status := extractTokenAndStatus(ctx)

	result, err := c.historyService.GetHistoryOperatePage(ctx, token, status, &dto)
	if err != nil {
		response.WriteApiResult(ctx, err, nil)
		return
	}
	response.WriteApiResult(ctx, nil, result)
}

// getHisOperateList 操作记录数据查询接口(列表)
// @Summary     操作记录数据查询接口(列表)
// @Description 根据条件查询历史操作记录列表
// @Tags        历史操作记录管理
// @Accept      json
// @Produce     json
// @Param       X-Token header string false "认证Token"
// @Param       Status header string false "状态"
// @Param       body body api.HistoryOperateQueryDTO true "查询参数"
// @Success     200 {object} response.ApiResult
// @Router      /hisOperation/getHisOperateList [post]
func (c *HistoryController) getHisOperateList(ctx *gin.Context) {
	var dto api.HistoryOperateQueryDTO
	if err := ctx.ShouldBindJSON(&dto); err != nil {
		response.FailWithMessage(ctx, 400, err.Error())
		return
	}

	token, status := extractTokenAndStatus(ctx)

	result, err := c.historyService.GetHistoryOperateList(ctx, token, status, &dto)
	if err != nil {
		response.WriteApiResult(ctx, err, nil)
		return
	}
	response.WriteApiResult(ctx, nil, result)
}

// getHisOperateById 根据ID获取操作记录详情
// @Summary     根据ID获取操作记录详情
// @Description 根据记录ID查询单条历史操作记录
// @Tags        历史操作记录管理
// @Accept      json
// @Produce     json
// @Param       X-Token header string false "认证Token"
// @Param       Status header string false "状态"
// @Param       id query string true "记录ID"
// @Success     200 {object} response.ApiResult
// @Router      /hisOperation/getHisOperateById [get]
func (c *HistoryController) getHisOperateById(ctx *gin.Context) {
	id := ctx.Query("id")
	if id == "" {
		response.FailWithMessage(ctx, 400, "ID不能为空")
		return
	}

	token, status := extractTokenAndStatus(ctx)

	result, err := c.historyService.GetHistoryOperateById(ctx, token, status, id)
	if err != nil {
		response.WriteApiResult(ctx, err, nil)
		return
	}
	response.WriteApiResult(ctx, nil, result)
}

func extractTokenAndStatus(c *gin.Context) (token, status string) {
	if v, exists := c.Get("tokenId"); exists {
		if s, ok := v.(string); ok {
			token = s
		}
	}
	if v, exists := c.Get("status"); exists {
		if s, ok := v.(string); ok {
			status = s
		}
	}
	if token == "" {
		token = c.GetHeader("X-Token")
	}
	if status == "" {
		status = c.GetHeader("Status")
	}
	return
}

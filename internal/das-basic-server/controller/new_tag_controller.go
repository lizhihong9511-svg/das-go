package controller

import (
	"git.utapp.cn/das-go/internal/das-basic-server/api"
	"git.utapp.cn/das-go/internal/das-basic-server/service"
	"git.utapp.cn/das-go/internal/pkg/response"
	"github.com/gin-gonic/gin"
)

type NewTagController struct {
	newTagService service.NewTagService
}

func newNewTagController(newTagService service.NewTagService) *NewTagController {
	return &NewTagController{newTagService: newTagService}
}

func InstallNewTagRouter(router *gin.Engine) {
	g := router.Group("/newTag")
	newTagCtrl := newNewTagController(service.NewService().NewTagService())
	g.POST("/addTag", newTagCtrl.addTag)
	g.POST("/removeTag", newTagCtrl.removeTag)
	g.GET("/queryTagsByGraphId", newTagCtrl.queryTagsByGraphId)
	g.GET("/queryTagsByDeviceId", newTagCtrl.queryTagsByDeviceId)
	g.POST("/queryTagsByDeviceIds", newTagCtrl.queryTagsByDeviceIds)
}

// addTag 挂牌
// @Summary     挂牌
// @Description 设备挂牌操作
// @Tags        挂牌操作(新版)
// @Accept      json
// @Produce     json
// @Param       X-Token header string false "认证Token"
// @Param       Status header string false "状态"
// @Param       body body api.TagHangReqDTO true "挂牌参数"
// @Success     200 {object} response.ApiResult
// @Router      /newTag/addTag [post]
func (c *NewTagController) addTag(ctx *gin.Context) {
	var dto api.TagHangReqDTO
	if err := ctx.ShouldBindJSON(&dto); err != nil {
		response.FailWithMessage(ctx, 400, err.Error())
		return
	}

	token, status := extractTokenAndStatus(ctx)

	ch, err := c.newTagService.AddTag(ctx, token, status, &dto)
	if err != nil {
		response.WriteApiResult(ctx, err, nil)
		return
	}

	_ = ch
	response.WriteApiResult(ctx, nil, true)
}

// removeTag 摘牌
// @Summary     摘牌
// @Description 设备摘牌操作
// @Tags        挂牌操作(新版)
// @Accept      json
// @Produce     json
// @Param       X-Token header string false "认证Token"
// @Param       Status header string false "状态"
// @Param       body body api.TagDeleteReqDTO true "摘牌参数"
// @Success     200 {object} response.ApiResult
// @Router      /newTag/removeTag [post]
func (c *NewTagController) removeTag(ctx *gin.Context) {
	var dto api.TagDeleteReqDTO
	if err := ctx.ShouldBindJSON(&dto); err != nil {
		response.FailWithMessage(ctx, 400, err.Error())
		return
	}

	token, status := extractTokenAndStatus(ctx)

	ch, err := c.newTagService.RemoveTag(ctx, token, status, &dto)
	if err != nil {
		response.WriteApiResult(ctx, err, nil)
		return
	}

	_ = ch
	response.WriteApiResult(ctx, nil, true)
}

// queryTagsByGraphId 查询图上的挂牌信息
// @Summary     查询图上的挂牌信息
// @Description 根据监视图ID查询图上所有设备的挂牌信息
// @Tags        挂牌操作(新版)
// @Accept      json
// @Produce     json
// @Param       X-Token header string false "认证Token"
// @Param       Status header string false "状态"
// @Param       graphId query string true "监视图ID"
// @Success     200 {object} response.ApiResult{data=[]api.BaseTagDeviceDTO}
// @Router      /newTag/queryTagsByGraphId [get]
func (c *NewTagController) queryTagsByGraphId(ctx *gin.Context) {
	graphId := ctx.Query("graphId")
	if graphId == "" {
		response.FailWithMessage(ctx, 400, "graphId不能为空")
		return
	}

	_, status := extractTokenAndStatus(ctx)

	tags, err := c.newTagService.QueryTagsByGraphId(ctx, status, graphId)
	if err != nil {
		response.WriteApiResult(ctx, err, nil)
		return
	}

	response.WriteApiResult(ctx, nil, tags)
}

// queryTagsByDeviceId 查询设备的挂牌信息
// @Summary     查询设备的挂牌信息
// @Description 根据设备ID查询设备的所有挂牌信息
// @Tags        挂牌操作(新版)
// @Accept      json
// @Produce     json
// @Param       X-Token header string false "认证Token"
// @Param       Status header string false "状态"
// @Param       deviceId query string true "设备ID"
// @Success     200 {object} response.ApiResult{data=[]api.TagDTO}
// @Router      /newTag/queryTagsByDeviceId [get]
func (c *NewTagController) queryTagsByDeviceId(ctx *gin.Context) {
	deviceId := ctx.Query("deviceId")
	if deviceId == "" {
		response.FailWithMessage(ctx, 400, "deviceId不能为空")
		return
	}

	_, status := extractTokenAndStatus(ctx)

	tags, err := c.newTagService.QueryTagsByDeviceId(ctx, status, deviceId)
	if err != nil {
		response.WriteApiResult(ctx, err, nil)
		return
	}

	response.WriteApiResult(ctx, nil, tags)
}

// queryTagsByDeviceIds 批量查询设备的挂牌信息
// @Summary     批量查询设备的挂牌信息
// @Description 根据设备ID列表批量查询设备的挂牌信息
// @Tags        挂牌操作(新版)
// @Accept      json
// @Produce     json
// @Param       X-Token header string false "认证Token"
// @Param       Status header string false "状态"
// @Param       body body api.TagBatchQueryReqDTO true "设备ID列表"
// @Success     200 {object} response.ApiResult{data=[]api.BaseTagDeviceDTO}
// @Router      /newTag/queryTagsByDeviceIds [post]
func (c *NewTagController) queryTagsByDeviceIds(ctx *gin.Context) {
	var dto api.TagBatchQueryReqDTO
	if err := ctx.ShouldBindJSON(&dto); err != nil {
		response.FailWithMessage(ctx, 400, err.Error())
		return
	}
	if len(dto.DeviceIds) == 0 {
		response.FailWithMessage(ctx, 400, "deviceIds不能为空")
		return
	}

	_, status := extractTokenAndStatus(ctx)

	tags, err := c.newTagService.QueryTagsByDeviceIds(ctx, status, dto.DeviceIds)
	if err != nil {
		response.WriteApiResult(ctx, err, nil)
		return
	}

	response.WriteApiResult(ctx, nil, tags)
}

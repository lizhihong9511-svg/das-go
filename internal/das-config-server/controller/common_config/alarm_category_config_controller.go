package common_config

import (
	"git.utapp.cn/das-go/internal/das-config-server/api/common_config"
	"git.utapp.cn/das-go/internal/das-config-server/service"
	"git.utapp.cn/das-go/internal/das-config-server/service/srv_interface"
	"git.utapp.cn/das-go/internal/pkg/response"
	"github.com/gin-gonic/gin"
)

type alarmCategoryConfigController struct {
	//注入服务
	alarmCategoryConfigService srv_interface.AlarmCategoryConfigService
}

func newAlarmCategoryConfigController(srv srv_interface.AlarmCategoryConfigService) *alarmCategoryConfigController {
	return &alarmCategoryConfigController{
		alarmCategoryConfigService: srv,
	}
}

func InstallAlarmCategoryConfigRouter(router *gin.Engine) {
	g := router.Group("/config/base/alarmCategory")
	alarmCategoryConfigCtrl := newAlarmCategoryConfigController(service.NewService().AlarmCategoryConfigService())
	g.GET("list", alarmCategoryConfigCtrl.List)
	g.POST("save", alarmCategoryConfigCtrl.Save)
	g.GET("delete", alarmCategoryConfigCtrl.Delete)
	g.GET("listAlarmCategoryById", alarmCategoryConfigCtrl.ListAlarmCategoryById)
	g.GET("listAlarmCategoryByCategory", alarmCategoryConfigCtrl.ListAlarmCategoryByCategory)
	g.PATCH("updateWebUseFlag", alarmCategoryConfigCtrl.UpdateWebUseFlag)
	g.PATCH("updateCUseFlag", alarmCategoryConfigCtrl.UpdateCUseFlag)
}

func (c alarmCategoryConfigController) List(context *gin.Context) {
	res, err := c.alarmCategoryConfigService.List(context)
	if err != nil {
		response.WriteYfkResponse(context, err, nil)
		return
	}
	response.WriteYfkResponse(context, nil, res)
}

func (c alarmCategoryConfigController) Save(context *gin.Context) {
	var alarmCategoryConfigDTO common_config.AlarmCategoryDTO
	if err := context.ShouldBindBodyWithJSON(&alarmCategoryConfigDTO); err != nil {
		response.WriteYfkResponse(context, err, nil)
		return
	}
	res, err := c.alarmCategoryConfigService.Save(context, alarmCategoryConfigDTO)
	if err != nil {
		response.WriteYfkResponse(context, err, nil)
		return
	}
	response.WriteYfkResponse(context, nil, res)
}

func (c alarmCategoryConfigController) Delete(context *gin.Context) {
	id := context.Query("id")
	category := context.Query("category")
	res, err := c.alarmCategoryConfigService.Delete(context, id, category)
	if err != nil {
		response.WriteYfkResponse(context, err, nil)
		return
	}
	response.WriteYfkResponse(context, nil, res)
}

func (c alarmCategoryConfigController) ListAlarmCategoryById(context *gin.Context) {
	id := context.Query("id")
	res, err := c.alarmCategoryConfigService.ListAlarmCategoryById(context, id)
	if err != nil {
		response.WriteYfkResponse(context, err, nil)
		return
	}
	response.WriteYfkResponse(context, nil, res)
}

func (c alarmCategoryConfigController) ListAlarmCategoryByCategory(context *gin.Context) {
	category := context.Query("category")
	res, err := c.alarmCategoryConfigService.ListAlarmCategoryByCategory(context, category)

	if err != nil {
		response.WriteYfkResponse(context, err, nil)
		return
	}
	response.WriteYfkResponse(context, nil, res)
}

func (c alarmCategoryConfigController) UpdateWebUseFlag(context *gin.Context) {
	var updateAlarmCategoryWebUserFlagDTO common_config.UpdateAlarmCategoryWebUserFlagDTO
	if err := context.ShouldBindQuery(&updateAlarmCategoryWebUserFlagDTO); err != nil {
		response.WriteYfkResponse(context, err, nil)
		return
	}
	res, err := c.alarmCategoryConfigService.UpdateWebUseFlag(context, updateAlarmCategoryWebUserFlagDTO)
	if err != nil {
		response.WriteYfkResponse(context, err, nil)
		return
	}
	response.WriteYfkResponse(context, nil, res)
}

func (c alarmCategoryConfigController) UpdateCUseFlag(context *gin.Context) {
	var updateAlarmCategoryClientUserFlagDTO common_config.UpdateAlarmCategoryClientUserFlagDTO
	if err := context.ShouldBindQuery(&updateAlarmCategoryClientUserFlagDTO); err != nil {
		response.WriteYfkResponse(context, err, nil)
		return
	}
	res, err := c.alarmCategoryConfigService.UpdateCUseFlag(context, updateAlarmCategoryClientUserFlagDTO)
	if err != nil {
		response.WriteYfkResponse(context, err, nil)
		return
	}
	response.WriteYfkResponse(context, nil, res)
}

package common_config

import (
	"git.utapp.cn/das-go/internal/das-config-server/api/common_config"
	configerr "git.utapp.cn/das-go/internal/das-config-server/errcode"
	"git.utapp.cn/das-go/internal/das-config-server/service"
	"git.utapp.cn/das-go/internal/das-config-server/service/srv_interface"
	"git.utapp.cn/das-go/internal/pkg/bizerr"
	"git.utapp.cn/das-go/internal/pkg/code"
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

// List godoc
// @Summary      列出所有告警等级
// @Description  列出所有告警等级
// @Tags         台区类型管理
// @Accept       json
// @Produce      json
// @Param        dto body common_config.AlarmCategoryDTO true "dto"
// @Success      200 {object} int
// @Router       /config/base/alarmCategory/list [get]
func (c alarmCategoryConfigController) List(context *gin.Context) {
	res, err := c.alarmCategoryConfigService.List(context)
	if err != nil {
		response.WriteYfkResponse(context, err, nil)
		return
	}
	response.WriteYfkResponse(context, nil, res)
}

// Save godoc
// @Summary      保存告警等级
// @Description  保存告警等级
// @Tags         告警等级管理
// @Accept       json
// @Produce      json
// @Param        dto body common_config.AlarmCategoryDTO true "dto"
// @Success      200 {object} int
// @Router       /config/base/alarmCategory/save [post]
func (c alarmCategoryConfigController) Save(context *gin.Context) {
	var alarmCategoryConfigDTO common_config.AlarmCategoryDTO
	if err := context.ShouldBindBodyWithJSON(&alarmCategoryConfigDTO); err != nil {
		response.WriteYfkResponse(context, configerr.Wrap(err, code.ErrBind, bizerr.ResponsePolicy{HTTPStatus: 500, Success: true}), nil)
		return
	}
	res, err := c.alarmCategoryConfigService.Save(context, alarmCategoryConfigDTO)
	if err != nil {
		response.WriteYfkResponse(context, err, nil)
		return
	}
	response.WriteYfkResponse(context, nil, res)
}

// Delete godoc
// @Summary      删除告警等级
// @Description  删除告警等级
// @Tags         告警等级管理
// @Accept       json
// @Produce      json
// @Param        id query string true "id"
// @Param        category query string true "category"
// @Success      200 {object} int
// @Router       /config/base/alarmCategory/delete [get]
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

// ListAlarmCategoryById godoc
// @Summary      列出告警等级ById
// @Description  列出告警等级ById
// @Tags         告警等级管理
// @Accept       json
// @Produce      json
// @Param        id query string true "id"
// @Success      200 {object} int
// @Router       /config/base/alarmCategory/listAlarmCategoryById [get]
func (c alarmCategoryConfigController) ListAlarmCategoryById(context *gin.Context) {
	id := context.Query("id")
	res, err := c.alarmCategoryConfigService.ListAlarmCategoryById(context, id)
	if err != nil {
		response.WriteYfkResponse(context, err, nil)
		return
	}
	response.WriteYfkResponse(context, nil, res)
}

// ListAlarmCategoryByCategory godoc
// @Summary      列出告警等级ByCategory
// @Description  列出告警等级ByCategory
// @Tags         告警等级管理
// @Accept       json
// @Produce      json
// @Param        category query string true "category"
// @Success      200 {object} int
// @Router       /config/base/alarmCategory/listAlarmCategoryByCategory [get]
func (c alarmCategoryConfigController) ListAlarmCategoryByCategory(context *gin.Context) {
	category := context.Query("category")
	res, err := c.alarmCategoryConfigService.ListAlarmCategoryByCategory(context, category)

	if err != nil {
		response.WriteYfkResponse(context, err, nil)
		return
	}
	response.WriteYfkResponse(context, nil, res)
}

// UpdateWebUseFlag godoc
// @Summary      更新告警等级WebUseFlag
// @Description  更新告警等级WebUseFlag
// @Tags         告警等级管理
// @Accept       json
// @Produce      json
// @Param        dto body common_config.UpdateAlarmCategoryWebUserFlagDTO true "dto"
// @Success      200 {object} int
// @Router       /config/base/alarmCategory/updateWebUseFlag [patch]
func (c alarmCategoryConfigController) UpdateWebUseFlag(context *gin.Context) {
	var updateAlarmCategoryWebUserFlagDTO common_config.UpdateAlarmCategoryWebUserFlagDTO
	if err := context.ShouldBindQuery(&updateAlarmCategoryWebUserFlagDTO); err != nil {
		response.WriteYfkResponse(context, configerr.Wrap(err, code.ErrBind, bizerr.ResponsePolicy{HTTPStatus: 500, Success: true}), nil)
		return
	}
	res, err := c.alarmCategoryConfigService.UpdateWebUseFlag(context, updateAlarmCategoryWebUserFlagDTO)
	if err != nil {
		response.WriteYfkResponse(context, err, nil)
		return
	}
	response.WriteYfkResponse(context, nil, res)
}

// UpdateCUseFlag godoc
// @Summary      更新告警等级CUseFlag
// @Description  更新告警等级CUseFlag
// @Tags         告警等级管理
// @Accept       json
// @Produce      json
// @Param        dto body common_config.UpdateAlarmCategoryClientUserFlagDTO true "dto"
// @Success      200 {object} int
// @Router       /config/base/alarmCategory/updateCUseFlag [patch]
func (c alarmCategoryConfigController) UpdateCUseFlag(context *gin.Context) {
	var updateAlarmCategoryClientUserFlagDTO common_config.UpdateAlarmCategoryClientUserFlagDTO
	if err := context.ShouldBindQuery(&updateAlarmCategoryClientUserFlagDTO); err != nil {
		response.WriteYfkResponse(context, configerr.Wrap(err, code.ErrBind, bizerr.ResponsePolicy{HTTPStatus: 500, Success: true}), nil)
		return
	}
	res, err := c.alarmCategoryConfigService.UpdateCUseFlag(context, updateAlarmCategoryClientUserFlagDTO)
	if err != nil {
		response.WriteYfkResponse(context, err, nil)
		return
	}
	response.WriteYfkResponse(context, nil, res)
}

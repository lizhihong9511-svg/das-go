package common_config

import (
	"git.utapp.cn/das-go/internal/das-config-server/api/common_config"
	"git.utapp.cn/das-go/internal/das-config-server/model/das-yfk/tsyssetting"
	"git.utapp.cn/das-go/internal/das-config-server/service"
	"git.utapp.cn/das-go/internal/das-config-server/service/srv_interface"
	"git.utapp.cn/das-go/internal/pkg/response"
	"github.com/gin-gonic/gin"
)

type sysSettingConfigController struct {
	//注入服务
	sysSettingConfigService srv_interface.SysSettingConfigService
}

func newSysSettingConfigController(srv srv_interface.SysSettingConfigService) *sysSettingConfigController {
	return &sysSettingConfigController{
		sysSettingConfigService: srv,
	}
}

func InstallSysSettingConfigRouter(router *gin.Engine) {
	g := router.Group("/config/sys/setting")
	sysSettingConfigCtrl := newSysSettingConfigController(service.NewService().SysSettingConfigService())
	g.POST("add", sysSettingConfigCtrl.Add)
	g.PATCH("update", sysSettingConfigCtrl.Update)
	g.POST("delete", sysSettingConfigCtrl.Delete)
	g.POST("batchDelete", sysSettingConfigCtrl.BatchDelete)
	g.GET("page", sysSettingConfigCtrl.Page)
	g.GET("listGroups", sysSettingConfigCtrl.ListGroups)
}

func (c sysSettingConfigController) Add(context *gin.Context) {
	var setting tsyssetting.TSysSetting
	if err := context.ShouldBindBodyWithJSON(&setting); err != nil {
		response.WriteYfkResponse(context, err, nil)
		return
	}
	res, err := c.sysSettingConfigService.Add(context, setting)
	if err != nil {
		response.WriteYfkResponse(context, err, nil)
		return
	}
	response.WriteYfkResponse(context, err, res)
}

func (c sysSettingConfigController) Update(context *gin.Context) {
	var setting tsyssetting.TSysSetting
	if err := context.ShouldBindBodyWithJSON(&setting); err != nil {
		response.WriteYfkResponse(context, err, nil)
		return
	}
	res, err := c.sysSettingConfigService.Update(context, setting)
	if err != nil {
		response.WriteYfkResponse(context, err, nil)
		return
	}
	response.WriteYfkResponse(context, err, res)
}

func (c sysSettingConfigController) Delete(context *gin.Context) {
	var deleteByIdDTO common_config.SettingDeleteByIdDTO
	if err := context.ShouldBindBodyWithJSON(&deleteByIdDTO); err != nil {
		response.WriteYfkResponse(context, err, nil)
		return
	}
	res, err := c.sysSettingConfigService.Delete(context, deleteByIdDTO)
	if err != nil {
		response.WriteYfkResponse(context, err, nil)
		return
	}
	response.WriteYfkResponse(context, err, res)
}

func (c sysSettingConfigController) BatchDelete(context *gin.Context) {
	var deleteByIdDTO common_config.SettingDeleteByIdDTO
	if err := context.ShouldBindBodyWithJSON(&deleteByIdDTO); err != nil {
		response.WriteYfkResponse(context, err, nil)
		return
	}
	res, err := c.sysSettingConfigService.BatchDelete(context, deleteByIdDTO)
	if err != nil {
		response.WriteYfkResponse(context, err, nil)
		return
	}
	response.WriteYfkResponse(context, err, res)
}

func (c sysSettingConfigController) Page(context *gin.Context) {
	var pageDTO common_config.SettingPageDTO
	if err := context.ShouldBindQuery(&pageDTO); err != nil {
		response.WriteYfkResponse(context, err, nil)
		return
	}
	res, total, err := c.sysSettingConfigService.Page(context, pageDTO)
	if err != nil {
		response.WriteYfkResponse(context, err, nil)
		return
	}
	response.WriteYfkResponse(context, err, res, response.WithYfkResponsePage(int(*pageDTO.Rows), total))
}

func (c sysSettingConfigController) ListGroups(context *gin.Context) {
	res, err := c.sysSettingConfigService.ListGroups(context)
	if err != nil {
		response.WriteYfkResponse(context, err, nil)
		return
	}
	response.WriteYfkResponse(context, err, res)
}

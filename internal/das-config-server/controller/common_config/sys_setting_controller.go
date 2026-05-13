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

// Add godoc
// @Summary      添加系统配置信息
// @Description  添加系统配置信息
// @Tags         系统配置管理
// @Accept       json
// @Produce      json
// @Param        dto body common_config.SysSettingDTO true "sysSettingDTO"
// @Success      200 {object} int
// @Router       /config/sys/setting/add [post]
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

// Update godoc
// @Summary      更新系统配置信息
// @Description  更新系统配置信息
// @Tags         系统配置管理
// @Accept       json
// @Produce      json
// @Param        dto body common_config.SysSettingDTO true "sysSettingDTO"
// @Success      200 {object} int
// @Router       /config/sys/setting/update [patch]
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

// Delete godoc
// @Summary      删除系统配置信息
// @Description  删除系统配置信息
// @Tags         系统配置管理
// @Accept       json
// @Produce      json
// @Param        dto body common_config.SettingDeleteByIdDTO true "settingDeleteByIdDTO"
// @Success      200 {object} int
// @Router       /config/sys/setting/delete [post]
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

// BatchDelete godoc
// @Summary      批量删除系统配置信息
// @Description  批量删除系统配置信息
// @Tags         系统配置管理
// @Accept       json
// @Produce      json
// @Param        dto body common_config.SettingDeleteByIdDTO true "settingDeleteByIdDTO"
// @Success      200 {object} int
// @Router       /config/sys/setting/batchDelete [post]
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

// Page godoc
// @Summary      分页查询系统配置信息
// @Description  分页查询系统配置信息
// @Tags         系统配置管理
// @Accept       json
// @Produce      json
// @Param        dto query common_config.SettingPageDTO true "settingPageDTO"
// @Success      200 {object} []common_config.SysSettingDTO
// @Router       /config/sys/setting/page [get]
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

// ListGroups godoc
// @Summary      列出系统配置信息分组
// @Description  列出系统配置信息分组
// @Tags         系统配置管理
// @Accept       json
// @Produce      json
// @Success      200 {object} []common_config.SysSettingGroupDTO
// @Router       /config/sys/setting/listGroups [get]
func (c sysSettingConfigController) ListGroups(context *gin.Context) {
	res, err := c.sysSettingConfigService.ListGroups(context)
	if err != nil {
		response.WriteYfkResponse(context, err, nil)
		return
	}
	response.WriteYfkResponse(context, err, res)
}

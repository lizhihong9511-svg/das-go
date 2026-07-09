package common_config

import (
	"git.utapp.cn/das-go/internal/das-config-server/api"
	"git.utapp.cn/das-go/internal/das-config-server/api/acq"
	"git.utapp.cn/das-go/internal/das-config-server/service"
	"git.utapp.cn/das-go/internal/das-config-server/service/srv_interface"
	"git.utapp.cn/das-go/internal/pkg/response"
	"github.com/gin-gonic/gin"
)

type sysTableConfigController struct {
	//注入服务
	sysTableConfigService srv_interface.SysTableConfigService
}

func newSysTableConfigController(srv srv_interface.SysTableConfigService) *sysTableConfigController {
	return &sysTableConfigController{
		sysTableConfigService: srv,
	}
}

func InstallSysTableConfigRouter(router *gin.Engine) {
	g := router.Group("/config/sys/sysTable")
	sysTableConfigCtrl := newSysTableConfigController(service.NewService().SysTableConfigService())
	g.PATCH("release", sysTableConfigCtrl.Release)
	g.GET("page", sysTableConfigCtrl.Page)
	g.POST("assignRelease", sysTableConfigCtrl.AssignRelease)
}

// Release godoc
// @Summary      发布系统配置信息
// @Description  发布系统配置信息
// @Tags         系统表配置管理
// @Accept       json
// @Produce      json
// @Success      200 {object}
// @Router       /config/sys/sysTable/release [post]
func (ctrl sysTableConfigController) Release(context *gin.Context) {
	res, err := ctrl.sysTableConfigService.Release(context)
	if err != nil {
		response.WriteYfkResponse(context, err, nil)
		return
	}
	response.WriteYfkResponse(context, err, res)
}

// Page godoc
// @Summary      分页查询系统配置信息
// @Description  分页查询系统配置信息
// @Tags         系统表配置管理
// @Accept       json
// @Produce      json
// @Success      200 {object}
// @Router       /config/sys/sysTable/page [get]
func (ctrl sysTableConfigController) Page(context *gin.Context) {
	var pageDTO api.PageQueryDTO
	if err := context.ShouldBindQuery(&pageDTO); err != nil {
		response.WriteYfkResponse(context, err, nil)
		return
	}
	res, total, err := ctrl.sysTableConfigService.Page(context, pageDTO)
	if err != nil {
		response.WriteYfkResponse(context, err, nil)
		return
	}
	response.WriteYfkResponse(context, err, res, response.WithYfkResponsePage(int(*pageDTO.Rows), total))
}

// AssignRelease godoc
// @Summary      指定发布
// @Description  指定发布
// @Tags         系统表配置管理
// @Accept       json
// @Produce      json
// @Param        body  acq.UpdateSysTableDTO  true  "指定发布"
// @Success      200 {object}
// @Router       /config/sys/sysTable/assignRelease [post]
func (ctrl sysTableConfigController) AssignRelease(context *gin.Context) {
	var assignReleaseDTO acq.UpdateSysTableDTO
	if err := context.ShouldBindBodyWithJSON(&assignReleaseDTO); err != nil {
		response.WriteYfkResponse(context, err, nil)
		return
	}
	res, err := ctrl.sysTableConfigService.AssignRelease(context, assignReleaseDTO)
	if err != nil {
		response.WriteYfkResponse(context, err, nil)
		return
	}
	response.WriteYfkResponse(context, err, res)
}

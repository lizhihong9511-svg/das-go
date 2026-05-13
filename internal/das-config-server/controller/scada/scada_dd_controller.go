package scada

import (
	"git.utapp.cn/das-go/internal/das-config-server/api"
	"git.utapp.cn/das-go/internal/das-config-server/api/scada_api"
	"git.utapp.cn/das-go/internal/das-config-server/model/das-yfk/tscadadd"
	"git.utapp.cn/das-go/internal/das-config-server/service"
	"git.utapp.cn/das-go/internal/das-config-server/service/srv_interface"
	"git.utapp.cn/das-go/internal/pkg/response"
	"github.com/gin-gonic/gin"
)

type scadaDdController struct {
	//注入服务
	scadaDdService srv_interface.ScadaDdService
}

func newScadaDdController(srv srv_interface.ScadaDdService) *scadaDdController {
	return &scadaDdController{
		scadaDdService: srv,
	}
}

func InstallScadaDdRouter(router *gin.Engine) {
	g := router.Group("/config/scada/dd")
	scadaDdCtrl := newScadaDdController(service.NewService().ScadaDdService())
	g.POST("add", scadaDdCtrl.Add)
	g.PATCH("update", scadaDdCtrl.Update)
	g.PATCH("updatePrefix", scadaDdCtrl.UpdatePrefix)
	g.POST("batchReplacePrefixAndName", scadaDdCtrl.BatchReplacePrefixAndName)
	g.POST("batchUpdate", scadaDdCtrl.BatchUpdate)
	g.POST("delete", scadaDdCtrl.Delete)
	g.POST("batchDelete", scadaDdCtrl.BatchDelete)
	g.GET("page", scadaDdCtrl.Page)
	g.POST("findByMrid", scadaDdCtrl.FindByMrid)
}

// Add godoc
// @Summary      新增电度配置信息
// @Description  新增电度配置信息
// @Tags         set点管理
// @Accept       json
// @Produce      json
// @Param        dd body tscadadd.TScadaDd true "dd"
// @Success      200 {object}
// @Router       /config/scada/dd/add [post]
func (ctrl scadaDdController) Add(context *gin.Context) {
	var dd tscadadd.TScadaDd
	if err := context.ShouldBindBodyWithJSON(&dd); err != nil {
		response.WriteYfkResponse(context, err, nil)
		return
	}
	res, err := ctrl.scadaDdService.Add(context, dd)
	if err != nil {
		response.WriteYfkResponse(context, err, nil)
		return
	}
	response.WriteYfkResponse(context, nil, res)
}

// Update godoc
// @Summary      更新电度配置信息
// @Description  更新电度配置信息
// @Tags         set点管理
// @Accept       json
// @Produce      json
// @Param        dd body tscadadd.TScadaDd true "dd"
// @Success      200 {object}
// @Router       /config/scada/dd/update [patch]
func (ctrl scadaDdController) Update(context *gin.Context) {
	var dd tscadadd.TScadaDd
	if err := context.ShouldBindBodyWithJSON(&dd); err != nil {
		response.WriteYfkResponse(context, err, nil)
		return
	}
	res, err := ctrl.scadaDdService.Update(context, dd)
	if err != nil {
		response.WriteYfkResponse(context, err, nil)
		return
	}
	response.WriteYfkResponse(context, nil, res)
}

func (ctrl scadaDdController) UpdatePrefix(context *gin.Context) {

}

func (ctrl scadaDdController) BatchReplacePrefixAndName(context *gin.Context) {

}

func (ctrl scadaDdController) BatchUpdate(context *gin.Context) {

}

// Delete godoc
// @Summary      删除电度配置信息
// @Description  删除电度配置信息
// @Tags         set点管理
// @Accept       json
// @Produce      json
// @Param        idDTO body api.BatchDeleteMridsDTO true "idDTO"
// @Success      200 {object}
// @Router       /config/scada/dd/delete [post]
func (ctrl scadaDdController) Delete(context *gin.Context) {
	var idDTO api.BatchDeleteMridsDTO
	if err := context.ShouldBindBodyWithJSON(&idDTO); err != nil {
		response.WriteYfkResponse(context, err, nil)
		return
	}
	res, err := ctrl.scadaDdService.Delete(context, idDTO.Mrid)
	if err != nil {
		response.WriteYfkResponse(context, err, nil)
		return
	}
	response.WriteYfkResponse(context, nil, res)
}

// BatchDelete godoc
// @Summary      批量删除电度配置信息
// @Description  批量删除电度配置信息
// @Tags         set点管理
// @Accept       json
// @Produce      json
// @Param        idDTO body api.BatchDeleteMridsDTO true "idDTO"
// @Success      200 {object}
// @Router       /config/scada/dd/batchDelete [post]
func (ctrl scadaDdController) BatchDelete(context *gin.Context) {
	var idDTO api.BatchDeleteMridsDTO
	if err := context.ShouldBindBodyWithJSON(&idDTO); err != nil {
		response.WriteYfkResponse(context, err, nil)
		return
	}
	res, err := ctrl.scadaDdService.BatchDelete(context, idDTO.Mrids)
	if err != nil {
		response.WriteYfkResponse(context, err, nil)
		return
	}
	response.WriteYfkResponse(context, nil, res)
}

// Page godoc
// @Summary      分页查询电度配置信息
// @Description  分页查询电度配置信息
// @Tags         set点管理
// @Accept       json
// @Produce      json
// @Param        pageQueryDTO query scada_api.ScadaYkPageQueryDTO true "pageQueryDTO"
// @Success      200 {object}
// @Router       /config/scada/dd/page [get]
func (ctrl scadaDdController) Page(context *gin.Context) {
	var pageQueryDTO scada_api.ScadaYkPageQueryDTO
	if err := context.ShouldBindQuery(&pageQueryDTO); err != nil {
		response.WriteYfkResponse(context, err, nil)
		return
	}
	res, total, err := ctrl.scadaDdService.Page(context, pageQueryDTO)
	if err != nil {
		response.WriteYfkResponse(context, err, nil)
		return
	}
	response.WriteYfkResponse(context, err, res, response.WithYfkResponsePage(int(*pageQueryDTO.Rows), total))
}

// FindByMrid godoc
// @Summary      根据mrid查询电度配置信息
// @Description  根据mrid查询电度配置信息
// @Tags         set点管理
// @Accept       json
// @Produce      json
// @Param        idDTO body api.BatchDeleteMridsDTO true "idDTO"
// @Success      200 {object}
// @Router       /config/scada/dd/findByMrid [post]
func (ctrl scadaDdController) FindByMrid(context *gin.Context) {
	var idDTO api.BatchDeleteMridsDTO
	if err := context.ShouldBindBodyWithJSON(&idDTO); err != nil {
		response.WriteYfkResponse(context, err, nil)
		return
	}
	res, err := ctrl.scadaDdService.FindByMrid(context, idDTO.Mrid)
	if err != nil {
		response.WriteYfkResponse(context, err, nil)
		return
	}
	response.WriteYfkResponse(context, nil, res)
}

package scada

import (
	"git.utapp.cn/das-go/internal/das-config-server/api"
	"git.utapp.cn/das-go/internal/das-config-server/api/scada_api"
	"git.utapp.cn/das-go/internal/das-config-server/model/das-yfk/tscadaset"
	"git.utapp.cn/das-go/internal/das-config-server/service"
	"git.utapp.cn/das-go/internal/das-config-server/service/srv_interface"
	"git.utapp.cn/das-go/internal/pkg/response"
	"github.com/gin-gonic/gin"
)

type scadaSetController struct {
	//注入服务
	scadaSetService srv_interface.ScadaSetService
}

func newScadaSetController(srv srv_interface.ScadaSetService) *scadaSetController {
	return &scadaSetController{
		scadaSetService: srv,
	}
}

func InstallScadaSetRouter(router *gin.Engine) {
	g := router.Group("/config/scada/set")
	scadaSetCtrl := newScadaSetController(service.NewService().ScadaSetService())
	g.POST("add", scadaSetCtrl.Add)
	g.PATCH("update", scadaSetCtrl.Update)
	g.PATCH("batchUpdateDeploy", scadaSetCtrl.BatchUpdateDeploy)
	g.PATCH("updatePrefix", scadaSetCtrl.UpdatePrefix)
	g.POST("batchReplacePrefixAndName", scadaSetCtrl.BatchReplacePrefixAndName)
	g.POST("batchUpdate", scadaSetCtrl.BatchUpdate)
	g.POST("delete", scadaSetCtrl.Delete)
	g.POST("batchDelete", scadaSetCtrl.BatchDelete)
	g.GET("page", scadaSetCtrl.Page)
	g.POST("findByMrid", scadaSetCtrl.FindByMrid)
}

// Add godoc
// @Summary      新增设置点配置信息
// @Description  新增设置点配置信息
// @Tags         set点管理
// @Accept       json
// @Produce      json
// @Param        acqYc body tscadaset.TScadaSet true "set"
// @Success      200 {object}
// @Router       /config/scada/set/add [post]
func (c scadaSetController) Add(context *gin.Context) {
	var set tscadaset.TScadaSet
	if err := context.ShouldBindBodyWithJSON(&set); err != nil {
		response.WriteYfkResponse(context, err, nil)
		return
	}
	res, err := c.scadaSetService.Add(context, set)
	if err != nil {
		response.WriteYfkResponse(context, err, nil)
		return
	}
	response.WriteYfkResponse(context, nil, res)
}

// Update godoc
// @Summary      更新设置点配置信息
// @Description  更新设置点配置信息
// @Tags         set点管理
// @Accept       json
// @Produce      json
// @Param        acqYc body tscadaset.TScadaSet true "set"
// @Success      200 {object}
// @Router       /config/scada/set/update [patch]
func (c scadaSetController) Update(context *gin.Context) {
	var set tscadaset.TScadaSet
	if err := context.ShouldBindBodyWithJSON(&set); err != nil {
		response.WriteYfkResponse(context, err, nil)
		return
	}
	res, err := c.scadaSetService.Update(context, set)
	if err != nil {
		response.WriteYfkResponse(context, err, nil)
		return
	}
	response.WriteYfkResponse(context, nil, res)
}

// BatchUpdateDeploy godoc
// @Summary      批量修改更新设置点配置
// @Description  批量修改更新设置点配置
// @Tags         set点管理
// @Accept       json
// @Produce      json
// @Param        acqYc body scada_api.BatchUpdateSetDTO true "set"
// @Success      200 {object}
// @Router       /config/scada/set/batchUpdateDeploy [patch]
func (c scadaSetController) BatchUpdateDeploy(context *gin.Context) {
	var batchUpdateSetDTO scada_api.BatchUpdateSetDTO
	if err := context.ShouldBindBodyWithJSON(&batchUpdateSetDTO); err != nil {
		response.WriteYfkResponse(context, err, nil)
		return
	}
	res, err := c.scadaSetService.BatchUpdateDeploy(context, batchUpdateSetDTO)
	if err != nil {
		response.WriteYfkResponse(context, err, nil)
		return
	}
	response.WriteYfkResponse(context, err, res)
}

func (c scadaSetController) UpdatePrefix(context *gin.Context) {

}

func (c scadaSetController) BatchReplacePrefixAndName(context *gin.Context) {

}

func (c scadaSetController) BatchUpdate(context *gin.Context) {

}

// Delete godoc
// @Summary      删除设置点配置信息
// @Description  删除设置点配置信息
// @Tags         set点管理
// @Accept       json
// @Produce      json
// @Param        acqYc body api.BatchDeleteMridsDTO true "set"
// @Success      200 {object}
// @Router       /config/scada/set/delete [post]
func (c scadaSetController) Delete(context *gin.Context) {
	var idDTO api.BatchDeleteMridsDTO
	if err := context.ShouldBindBodyWithJSON(&idDTO); err != nil {
		response.WriteYfkResponse(context, err, nil)
		return
	}
	res, err := c.scadaSetService.Delete(context, idDTO.Mrid)
	if err != nil {
		response.WriteYfkResponse(context, err, nil)
		return
	}
	response.WriteYfkResponse(context, nil, res)
}

// BatchDelete godoc
// @Summary      批量删除设置点配置信息
// @Description  批量删除设置点配置信息
// @Tags         set点管理
// @Accept       json
// @Produce      json
// @Param        acqYc body api.BatchDeleteMridsDTO true "set"
// @Success      200 {object}
// @Router       /config/scada/set/batchDelete [post]
func (c scadaSetController) BatchDelete(context *gin.Context) {
	var idDTO api.BatchDeleteMridsDTO
	if err := context.ShouldBindBodyWithJSON(&idDTO); err != nil {
		response.WriteYfkResponse(context, err, nil)
		return
	}
	res, err := c.scadaSetService.BatchDelete(context, idDTO.Mrids)
	if err != nil {
		response.WriteYfkResponse(context, err, nil)
		return
	}
	response.WriteYfkResponse(context, nil, res)
}

// Page godoc
// @Summary      分页查询设置点配置信息
// @Description  分页查询设置点配置信息
// @Tags         set点管理
// @Accept       json
// @Produce      json
// @Param        acqYc query scada_api.ScadaYkPageQueryDTO true "set"
// @Success      200 {object}
// @Router       /config/scada/set/page [get]
func (c scadaSetController) Page(context *gin.Context) {
	var pageQueryDTO scada_api.ScadaYkPageQueryDTO
	if err := context.ShouldBindQuery(&pageQueryDTO); err != nil {
		response.WriteYfkResponse(context, err, nil)
		return
	}
	res, total, err := c.scadaSetService.Page(context, pageQueryDTO)
	if err != nil {
		response.WriteYfkResponse(context, err, nil)
		return
	}
	response.WriteYfkResponse(context, err, res, response.WithYfkResponsePage(int(*pageQueryDTO.Rows), total))
}

// FindByMrid godoc
// @Summary      根据mrid查询设置点配置信息
// @Description  根据mrid查询设置点配置信息
// @Tags         set点管理
// @Accept       json
// @Produce      json
// @Param        acqYc body api.BatchDeleteMridsDTO true "set"
// @Success      200 {object}
// @Router       /config/scada/set/findByMrid [post]
func (c scadaSetController) FindByMrid(context *gin.Context) {
	var idDTO api.BatchDeleteMridsDTO
	if err := context.ShouldBindBodyWithJSON(&idDTO); err != nil {
		response.WriteYfkResponse(context, err, nil)
		return
	}
	res, err := c.scadaSetService.FindByMrid(context, idDTO.Mrid)
	if err != nil {
		response.WriteYfkResponse(context, err, nil)
		return
	}
	response.WriteYfkResponse(context, nil, res)
}

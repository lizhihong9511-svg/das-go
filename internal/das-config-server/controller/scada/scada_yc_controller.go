package scada

import (
	"git.utapp.cn/das-go/internal/das-config-server/api"
	"git.utapp.cn/das-go/internal/das-config-server/api/scada_api"
	"git.utapp.cn/das-go/internal/das-config-server/model/das-yfk/tscadayc"
	"git.utapp.cn/das-go/internal/das-config-server/service"
	"git.utapp.cn/das-go/internal/das-config-server/service/srv_interface"
	"git.utapp.cn/das-go/internal/pkg/response"
	"github.com/gin-gonic/gin"
)

type scadaYcController struct {
	//注入服务
	scadaYcService srv_interface.ScadaYcService
}

func newScadaYcController(srv srv_interface.ScadaYcService) *scadaYcController {
	return &scadaYcController{
		scadaYcService: srv,
	}
}

func InstallScadaYcRouter(router *gin.Engine) {
	g := router.Group("/config/scada/yc")
	scadaYxCtrl := newScadaYcController(service.NewService().ScadaYcService())
	g.POST("add", scadaYxCtrl.Add)
	g.PATCH("update", scadaYxCtrl.Update)
	g.PATCH("batchUpdateDeploy", scadaYxCtrl.BatchUpdateDeploy)
	g.PATCH("updatePrefix", scadaYxCtrl.UpdatePrefix)
	g.POST("batchReplacePrefixAndName", scadaYxCtrl.BatchReplacePrefixAndName)
	g.PATCH("batchUpdate", scadaYxCtrl.BatchUpdate)
	g.POST("delete", scadaYxCtrl.Delete)
	g.POST("batchDelete", scadaYxCtrl.BatchDelete)
	g.GET("page", scadaYxCtrl.Page)
	g.POST("findByMrid", scadaYxCtrl.FindByMrid)
	g.POST("findByMridLists", scadaYxCtrl.FindByMridLists)

}

// Add godoc
// @Summary      新增遥测配置信息
// @Description  新增遥测配置信息
// @Tags         yc点管理
// @Accept       json
// @Produce      json
// @Param        acqYc body tscadayc.TScadaYc true "yc"
// @Success      200 {object}
// @Router       /config/scada/yc/add [post]
func (c scadaYcController) Add(context *gin.Context) {
	var yc tscadayc.TScadaYc
	if err := context.ShouldBindBodyWithJSON(&yc); err != nil {
		response.WriteYfkResponse(context, err, nil)
		return
	}
	res, err := c.scadaYcService.Add(context, yc)
	if err != nil {
		response.WriteYfkResponse(context, err, nil)
		return
	}
	response.WriteYfkResponse(context, nil, res)
}

// Update godoc
// @Summary      更新遥测配置信息
// @Description  更新遥测配置信息
// @Tags         yc点管理
// @Accept       json
// @Produce      json
// @Param        acqYc body tscadayc.TScadaYc true "yc"
// @Success      200 {object}
// @Router       /config/scada/yc/update [patch]
func (c scadaYcController) Update(context *gin.Context) {
	var yc tscadayc.TScadaYc
	if err := context.ShouldBindBodyWithJSON(&yc); err != nil {
		response.WriteYfkResponse(context, err, nil)
		return
	}
	res, err := c.scadaYcService.Update(context, yc)
	if err != nil {
		response.WriteYfkResponse(context, err, nil)
		return
	}
	response.WriteYfkResponse(context, nil, res)
}

// BatchUpdateDeploy godoc
// @Summary      批量更新遥测配置信息
// @Description  批量更新遥测配置信息
// @Tags         yc点管理
// @Accept       json
// @Produce      json
// @Param        batchUpdateYCDTO body scada_api.BatchUpdateYCDTO true "batchUpdateYCDTO"
// @Success      200 {object}
// @Router       /config/scada/yc/batchUpdateDeploy [patch]
func (c scadaYcController) BatchUpdateDeploy(context *gin.Context) {
	var batchUpdateYCDTO scada_api.BatchUpdateYCDTO
	if err := context.ShouldBindBodyWithJSON(&batchUpdateYCDTO); err != nil {
		response.WriteYfkResponse(context, err, nil)
		return
	}
	res, err := c.scadaYcService.BatchUpdateDeploy(context, batchUpdateYCDTO)
	if err != nil {
		response.WriteYfkResponse(context, err, nil)
		return
	}
	response.WriteYfkResponse(context, err, res)
}

func (c scadaYcController) UpdatePrefix(context *gin.Context) {
	//todo 暂时未发现使用
}

func (c scadaYcController) BatchReplacePrefixAndName(context *gin.Context) {
	//todo 暂时未发现使用
}

func (c scadaYcController) BatchUpdate(context *gin.Context) {
	var batchUpdateYcAttr scada_api.BatchUpdateYcAttr
	if err := context.ShouldBindBodyWithJSON(&batchUpdateYcAttr); err != nil {
		response.WriteYfkResponse(context, err, nil)
		return
	}
	res, err := c.scadaYcService.BatchUpdate(context, batchUpdateYcAttr)
	if err != nil {
		response.WriteYfkResponse(context, err, nil)
		return
	}
	response.WriteYfkResponse(context, nil, res)
}

// Delete godoc
// @Summary      删除遥测配置信息
// @Description  删除遥测配置信息
// @Tags         yc点管理
// @Accept       json
// @Produce      json
// @Param        idDTO body api.BatchDeleteMridsDTO true "idDTO"
// @Success      200 {object}
// @Router       /config/scada/yc/delete [post]
func (c scadaYcController) Delete(context *gin.Context) {
	var idDTO api.BatchDeleteMridsDTO
	if err := context.ShouldBindBodyWithJSON(&idDTO); err != nil {
		response.WriteYfkResponse(context, err, nil)
		return
	}
	res, err := c.scadaYcService.Delete(context, idDTO.Mrid)
	if err != nil {
		response.WriteYfkResponse(context, err, nil)
		return
	}
	response.WriteYfkResponse(context, nil, res)
}

// BatchDelete godoc
// @Summary      批量删除遥测配置信息
// @Description  批量删除遥测配置信息
// @Tags         yc点管理
// @Accept       json
// @Produce      json
// @Param        idDTO body api.BatchDeleteMridsDTO true "idDTO"
// @Success      200 {object}
// @Router       /config/scada/yc/batchDelete [post]
func (c scadaYcController) BatchDelete(context *gin.Context) {
	var idDTO api.BatchDeleteMridsDTO
	if err := context.ShouldBindBodyWithJSON(&idDTO); err != nil {
		response.WriteYfkResponse(context, err, nil)
		return
	}
	res, err := c.scadaYcService.BatchDelete(context, idDTO.Mrids)
	if err != nil {
		response.WriteYfkResponse(context, err, nil)
		return
	}
	response.WriteYfkResponse(context, nil, res)
}

// Page godoc
// @Summary      分页查询遥测配置信息
// @Description  分页查询遥测配置信息
// @Tags         yc点管理
// @Accept       json
// @Produce      json
// @Param        pageQueryDTO query scada_api.ScadaYxPageQueryDTO true "pageQueryDTO"
// @Success      200 {object}
// @Router       /config/scada/yc/page [get]
func (c scadaYcController) Page(context *gin.Context) {
	var pageQueryDTO scada_api.ScadaYxPageQueryDTO
	if err := context.ShouldBindQuery(&pageQueryDTO); err != nil {
		response.WriteYfkResponse(context, err, nil)
		return
	}
	res, total, err := c.scadaYcService.Page(context, pageQueryDTO)
	if err != nil {
		response.WriteYfkResponse(context, err, nil)
		return
	}
	response.WriteYfkResponse(context, err, res, response.WithYfkResponsePage(int(*pageQueryDTO.Rows), total))
}

// FindByMrid godoc
// @Summary      根据id查询遥测配置信息
// @Description  根据id查询遥测配置信息
// @Tags         yc点管理
// @Accept       json
// @Produce      json
// @Param        idDTO body api.BatchDeleteMridsDTO true "idDTO"
// @Success      200 {object}
// @Router       /config/scada/yc/findByMrid [post]
func (c scadaYcController) FindByMrid(context *gin.Context) {
	var idDTO api.BatchDeleteMridsDTO
	if err := context.ShouldBindBodyWithJSON(&idDTO); err != nil {
		response.WriteYfkResponse(context, err, nil)
		return
	}
	res, err := c.scadaYcService.FindByMrid(context, idDTO.Mrid)
	if err != nil {
		response.WriteYfkResponse(context, err, nil)
		return
	}
	response.WriteYfkResponse(context, nil, res)
}

// FindByMridLists godoc
// @Summary      根据id列表查询遥测配置信息
// @Description  根据id列表查询遥测配置信息
// @Tags         yc点管理
// @Accept       json
// @Produce      json
// @Param        idDTO body api.BatchDeleteMridsDTO true "idDTO"
// @Success      200 {object}
// @Router       /config/scada/yc/findByMridLists [post]
func (c scadaYcController) FindByMridLists(context *gin.Context) {
	var idDTO api.BatchDeleteMridsDTO
	if err := context.ShouldBindBodyWithJSON(&idDTO); err != nil {
		response.WriteYfkResponse(context, err, nil)
		return
	}
	res, err := c.scadaYcService.FindByMridLists(context, idDTO.Mrids)
	if err != nil {
		response.WriteYfkResponse(context, err, nil)
		return
	}
	response.WriteYfkResponse(context, nil, res)
}

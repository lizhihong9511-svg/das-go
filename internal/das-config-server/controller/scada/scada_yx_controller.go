package scada

import (
	"errors"
	"git.utapp.cn/das-go/internal/das-config-server/api"
	"git.utapp.cn/das-go/internal/das-config-server/api/scada_api"
	"git.utapp.cn/das-go/internal/das-config-server/model/das-yfk/tscadayx"
	"git.utapp.cn/das-go/internal/das-config-server/service"
	"git.utapp.cn/das-go/internal/das-config-server/service/srv_interface"
	"git.utapp.cn/das-go/internal/pkg/response"
	"github.com/gin-gonic/gin"
	"strconv"
)

type scadaYxController struct {
	//注入服务
	scadaYxService srv_interface.ScadaYxService
}

func newScadaYxController(srv srv_interface.ScadaYxService) *scadaYxController {
	return &scadaYxController{
		scadaYxService: srv,
	}
}

func InstallScadaYxRouter(router *gin.Engine) {
	g := router.Group("/config/scada/yx")
	scadaYxCtrl := newScadaYxController(service.NewService().ScadaYxService())
	g.POST("add", scadaYxCtrl.Add)
	g.PATCH("update", scadaYxCtrl.Update)
	g.PATCH("batchUpdateDeploy", scadaYxCtrl.BatchUpdateDeploy)
	g.PATCH("updatePrefix", scadaYxCtrl.UpdatePrefix)
	g.POST("batchReplacePrefixAndName", scadaYxCtrl.BatchReplacePrefixAndName)
	g.PATCH("batchUpdate", scadaYxCtrl.BatchUpdate)
	g.POST("delete", scadaYxCtrl.Delete)
	g.POST("batchDelete", scadaYxCtrl.BatchDelete)
	g.GET("page", scadaYxCtrl.Page)
	g.GET("excludeExistingPage", scadaYxCtrl.ExcludeExistingPage)
	g.POST("findByMrid", scadaYxCtrl.FindByMrid)
	g.GET("queryList", scadaYxCtrl.QueryList)
}

// Add godoc
// @Summary      新增遥信点配置信息
// @Description  新增遥信点配置信息
// @Tags         遥信点管理
// @Accept       json
// @Produce      json
// @Param        acqYx body tscadayx.TScadaYx true "yx"
// @Success      200 {object}
// @Router       /config/scada/yx/add [post]
func (c scadaYxController) Add(context *gin.Context) {
	var yx tscadayx.TScadaYx
	if err := context.ShouldBindBodyWithJSON(&yx); err != nil {
		response.WriteYfkResponse(context, err, nil)
		return
	}
	res, err := c.scadaYxService.Add(context, yx)
	if err != nil {
		response.WriteYfkResponse(context, err, nil)
		return
	}
	response.WriteYfkResponse(context, err, res)
}

// Update godoc
// @Summary      更新遥信点配置信息
// @Description  更新遥信点配置信息
// @Tags         遥信点管理
// @Accept       json
// @Produce      json
// @Param        acqYx body tscadayx.TScadaYx true "yx"
// @Success      200 {object}
// @Router       /config/scada/yx/update [patch]
func (c scadaYxController) Update(context *gin.Context) {
	var yx tscadayx.TScadaYx
	if err := context.ShouldBindBodyWithJSON(&yx); err != nil {
		response.WriteYfkResponse(context, err, nil)
		return
	}
	res, err := c.scadaYxService.Update(context, yx)
	if err != nil {
		response.WriteYfkResponse(context, err, nil)
		return
	}
	response.WriteYfkResponse(context, err, res)
}

// BatchUpdateDeploy godoc
// @Summary      批量更新遥信点配置信息
// @Description  批量更新遥信点配置信息
// @Tags         遥信点管理
// @Accept       json
// @Produce      json
// @Param        batchUpdateYXDTO body scada_api.BatchUpdateYXDTO true "batchUpdateYXDTO"
// @Success      200 {object}
// @Router       /config/scada/yx/batchUpdateDeploy [patch]
func (c scadaYxController) BatchUpdateDeploy(context *gin.Context) {
	var batchUpdateYXDTO scada_api.BatchUpdateYXDTO
	if err := context.ShouldBindBodyWithJSON(&batchUpdateYXDTO); err != nil {
		response.WriteYfkResponse(context, err, nil)
		return
	}
	res, err := c.scadaYxService.BatchUpdateDeploy(context, batchUpdateYXDTO)
	if err != nil {
		response.WriteYfkResponse(context, err, nil)
		return
	}
	response.WriteYfkResponse(context, err, res)
}

func (c scadaYxController) UpdatePrefix(context *gin.Context) {
	//todo 暂时无用
}

func (c scadaYxController) BatchReplacePrefixAndName(context *gin.Context) {
	//todo 暂时无用
}

func (c scadaYxController) BatchUpdate(context *gin.Context) {
	var batchUpdateYcAttr scada_api.BatchUpdateYcAttr
	if err := context.ShouldBindBodyWithJSON(&batchUpdateYcAttr); err != nil {
		response.WriteYfkResponse(context, err, nil)
		return
	}
	res, err := c.scadaYxService.BatchUpdate(context, batchUpdateYcAttr)
	if err != nil {
		response.WriteYfkResponse(context, err, nil)
		return
	}
	response.WriteYfkResponse(context, err, res)
}

// Delete godoc
// @Summary      删除遥信点配置信息
// @Description  删除遥信点配置信息
// @Tags         遥信点管理
// @Accept       json
// @Produce      json
// @Param        idDTO body api.BatchDeleteMridsDTO true "idDTO"
// @Success      200 {object}
// @Router       /config/scada/yx/delete [post]
func (c scadaYxController) Delete(context *gin.Context) {
	var idDTO api.BatchDeleteMridsDTO
	if err := context.ShouldBindBodyWithJSON(&idDTO); err != nil {
		response.WriteYfkResponse(context, err, nil)
		return
	}
	res, err := c.scadaYxService.Delete(context, idDTO.Mrids)
	if err != nil {
		response.WriteYfkResponse(context, err, nil)
		return
	}
	response.WriteYfkResponse(context, err, res)
}

// BatchDelete godoc
// @Summary      批量删除遥信点配置信息
// @Description  批量删除遥信点配置信息
// @Tags         遥信点管理
// @Accept       json
// @Produce      json
// @Param        idDTO body api.BatchDeleteMridsDTO true "idDTO"
// @Success      200 {object}
// @Router       /config/scada/yx/batchDelete [post]
func (c scadaYxController) BatchDelete(context *gin.Context) {
	var idDTO api.BatchDeleteMridsDTO
	if err := context.ShouldBindBodyWithJSON(&idDTO); err != nil {
		response.WriteYfkResponse(context, err, nil)
		return
	}
	res, err := c.scadaYxService.BatchDelete(context, idDTO.Mrids)
	if err != nil {
		response.WriteYfkResponse(context, err, nil)
		return
	}
	response.WriteYfkResponse(context, err, res)
}

// Page godoc
// @Summary      分页查询遥信点配置信息
// @Description  分页查询遥信点配置信息
// @Tags         遥信点管理
// @Accept       json
// @Produce      json
// @Param        pageQueryDTO body scada_api.ScadaYxPageQueryDTO true "pageQueryDTO"
// @Success      200 {object}
// @Router       /config/scada/yx/page [get]
func (c scadaYxController) Page(context *gin.Context) {
	var pageQueryDTO scada_api.ScadaYxPageQueryDTO
	if err := context.ShouldBindQuery(&pageQueryDTO); err != nil {
		response.WriteYfkResponse(context, err, nil)
		return
	}
	res, total, err := c.scadaYxService.Page(context, pageQueryDTO)
	if err != nil {
		response.WriteYfkResponse(context, err, nil)
		return
	}
	response.WriteYfkResponse(context, err, res, response.WithYfkResponsePage(int(*pageQueryDTO.Rows), total))
}

func (c scadaYxController) ExcludeExistingPage(context *gin.Context) {
	//todo 暂时无用
}

// FindByMrid godoc
// @Summary      根据ID查询遥信点配置信息
// @Description  根据ID查询遥信点配置信息
// @Tags         遥信点管理
// @Accept       json
// @Produce      json
// @Param        idDTO body api.BatchDeleteMridsDTO true "idDTO"
// @Success      200 {object}
// @Router       /config/scada/yx/findByMrid [post]
func (c scadaYxController) FindByMrid(context *gin.Context) {
	var idDTO api.BatchDeleteMridsDTO
	if err := context.ShouldBindBodyWithJSON(&idDTO); err != nil {
		response.WriteYfkResponse(context, err, nil)
		return
	}
	res, err := c.scadaYxService.FindByMrid(context, idDTO.Mrids)
	if err != nil {
		response.WriteYfkResponse(context, err, nil)
		return
	}
	response.WriteYfkResponse(context, err, res)
}

// QueryList godoc
// @Summary      根据设备ID查询遥信点配置信息
// @Description  根据设备ID查询遥信点配置信息
// @Tags         遥信点管理
// @Accept       json
// @Produce      json
// @Param        equipmentMrid query string true "设备ID"
// @Param        type query int true "类型"
// @Success      200 {object}
// @Router       /config/scada/yx/queryList [get]
func (c scadaYxController) QueryList(context *gin.Context) {
	equipmentMrid := context.Query("equipmentMrid")
	typeId := context.Query("type")
	if equipmentMrid == "" {
		response.WriteYfkResponse(context, errors.New("设备ID不能为空"), nil)
		return
	}
	var typeNew int64
	if typeId != "" {
		typeNew, _ = strconv.ParseInt(typeId, 10, 64)
	}
	res, err := c.scadaYxService.QueryList(context, equipmentMrid, typeNew)
	if err != nil {
		response.WriteYfkResponse(context, err, nil)
		return
	}
	response.WriteYfkResponse(context, err, res)
}

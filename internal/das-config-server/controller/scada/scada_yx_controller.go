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
	g.POST("batchUpdate", scadaYxCtrl.BatchUpdate)
	g.POST("delete", scadaYxCtrl.Delete)
	g.POST("batchDelete", scadaYxCtrl.BatchDelete)
	g.GET("page", scadaYxCtrl.Page)
	g.GET("excludeExistingPage", scadaYxCtrl.ExcludeExistingPage)
	g.POST("findByMrid", scadaYxCtrl.FindByMrid)
	g.GET("queryList", scadaYxCtrl.QueryList)
}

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
	//todo 暂时无用
}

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

package scada

import (
	"git.utapp.cn/das-go/internal/das-config-server/api"
	"git.utapp.cn/das-go/internal/das-config-server/api/scada_api"
	"git.utapp.cn/das-go/internal/das-config-server/model/das-yfk/tscadayk"
	"git.utapp.cn/das-go/internal/das-config-server/service"
	"git.utapp.cn/das-go/internal/das-config-server/service/srv_interface"
	"git.utapp.cn/das-go/internal/pkg/response"
	"github.com/gin-gonic/gin"
)

type scadaYkController struct {
	//注入服务
	scadaYkService srv_interface.ScadaYkService
}

func newScadaYkController(srv srv_interface.ScadaYkService) *scadaYkController {
	return &scadaYkController{
		scadaYkService: srv,
	}
}

func InstallScadaYkRouter(router *gin.Engine) {
	g := router.Group("/config/scada/yk")
	scadaYkCtrl := newScadaYkController(service.NewService().ScadaYkService())
	g.POST("add", scadaYkCtrl.Add)
	g.PATCH("update", scadaYkCtrl.Update)
	g.PATCH("batchUpdateDeploy", scadaYkCtrl.BatchUpdateDeploy)
	g.PATCH("updatePrefix", scadaYkCtrl.UpdatePrefix)
	g.POST("batchReplacePrefixAndName", scadaYkCtrl.BatchReplacePrefixAndName)
	g.POST("batchUpdate", scadaYkCtrl.BatchUpdate)
	g.POST("delete", scadaYkCtrl.Delete)
	g.POST("batchDelete", scadaYkCtrl.BatchDelete)
	g.GET("page", scadaYkCtrl.Page)
	g.POST("findByMrid", scadaYkCtrl.FindByMrid)
	g.GET("getOffOnAllowDesc", scadaYkCtrl.GetOffOnAllowDesc)
}

// Add godoc
// @Summary      新增遥控点配置信息
// @Description  新增遥控点配置信息
// @Tags         yk点管理
// @Accept       json
// @Produce      json
// @Param        acqYk body tscadayk.TScadaYk true "yk"
// @Success      200 {object}
// @Router       /config/scada/yk/add [post]
func (ctrl scadaYkController) Add(context *gin.Context) {
	var yk tscadayk.TScadaYk
	if err := context.ShouldBindBodyWithJSON(&yk); err != nil {
		response.WriteYfkResponse(context, err, nil)
		return
	}
	if result, err := ctrl.scadaYkService.Add(context, yk); err != nil {
		response.WriteYfkResponse(context, err, nil)
	} else {
		response.WriteYfkResponse(context, nil, result)
	}
}

// Update godoc
// @Summary      更新遥控点配置信息
// @Description  更新遥控点配置信息
// @Tags         yk点管理
// @Accept       json
// @Produce      json
// @Param        acqYk body tscadayk.TScadaYk true "yk"
// @Success      200 {object}
// @Router       /config/scada/yk/update [patch]
func (ctrl scadaYkController) Update(context *gin.Context) {
	var yk tscadayk.TScadaYk
	if err := context.ShouldBindBodyWithJSON(&yk); err != nil {
		response.WriteYfkResponse(context, err, nil)
		return
	}
	if result, err := ctrl.scadaYkService.Update(context, yk); err != nil {
		response.WriteYfkResponse(context, err, nil)
	} else {
		response.WriteYfkResponse(context, nil, result)
	}
}

// BatchUpdateDeploy godoc
// @Summary      批量更新遥控点配置信息
// @Description  批量更新遥控点配置信息
// @Tags         yk点管理
// @Accept       json
// @Produce      json
// @Param        batchUpdateYkDTO body scada_api.BatchUpdateYkDTO true "batchUpdateYkDTO"
// @Success      200 {object}
// @Router       /config/scada/yk/batchUpdateDeploy [patch]
func (ctrl scadaYkController) BatchUpdateDeploy(context *gin.Context) {
	var batchUpdateYkDTO scada_api.BatchUpdateYkDTO
	if err := context.ShouldBindBodyWithJSON(&batchUpdateYkDTO); err != nil {
		response.WriteYfkResponse(context, err, nil)
		return
	}
	if result, err := ctrl.scadaYkService.BatchUpdateDeploy(context, batchUpdateYkDTO); err != nil {
		response.WriteYfkResponse(context, err, nil)
	} else {
		response.WriteYfkResponse(context, nil, result)
	}
}

// UpdatePrefix godoc
// @Summary      更新遥控点配置信息前缀
// @Description  更新遥控点配置信息前缀
// @Tags         yk点管理
// @Accept       json
// @Produce      json
// @Param        acqYk body tscadayk.TScadaYk true "yk"
// @Success      200 {object}
// @Router       /config/scada/yk/updatePrefix [patch]
func (ctrl scadaYkController) UpdatePrefix(context *gin.Context) {
	//todo 暂时未发现使用
}

func (ctrl scadaYkController) BatchReplacePrefixAndName(context *gin.Context) {
	//todo 暂时未发现使用
}

func (ctrl scadaYkController) BatchUpdate(context *gin.Context) {
	//todo 暂时未发现使用
}

// Delete godoc
// @Summary      删除遥控点配置信息
// @Description  删除遥控点配置信息
// @Tags         yk点管理
// @Accept       json
// @Produce      json
// @Param        idDTO body api.BatchDeleteMridsDTO true "idDTO"
// @Success      200 {object}
// @Router       /config/scada/yk/delete [post]
func (ctrl scadaYkController) Delete(context *gin.Context) {
	var idDTO api.BatchDeleteMridsDTO
	if err := context.ShouldBindBodyWithJSON(&idDTO); err != nil {
		response.WriteYfkResponse(context, err, nil)
		return
	}
	if result, err := ctrl.scadaYkService.Delete(context, idDTO.Mrid); err != nil {
		response.WriteYfkResponse(context, err, nil)
	} else {
		response.WriteYfkResponse(context, nil, result)
	}
}

// BatchDelete godoc
// @Summary      批量删除遥控点配置信息
// @Description  批量删除遥控点配置信息
// @Tags         yk点管理
// @Accept       json
// @Produce      json
// @Param        idDTO body api.BatchDeleteMridsDTO true "idDTO"
// @Success      200 {object}
// @Router       /config/scada/yk/batchDelete [post]
func (ctrl scadaYkController) BatchDelete(context *gin.Context) {
	var idDTO api.BatchDeleteMridsDTO
	if err := context.ShouldBindBodyWithJSON(&idDTO); err != nil {
		response.WriteYfkResponse(context, err, nil)
		return
	}
	if result, err := ctrl.scadaYkService.BatchDelete(context, idDTO.Mrids); err != nil {
		response.WriteYfkResponse(context, err, nil)
	} else {
		response.WriteYfkResponse(context, nil, result)
	}
}

func (ctrl scadaYkController) RelationPoint(context *gin.Context) {

}

func (ctrl scadaYkController) FindUnRelationSwitchPage(context *gin.Context) {

}

// Page godoc
// @Summary      分页查询遥控点配置信息
// @Description  分页查询遥控点配置信息
// @Tags         yk点管理
// @Accept       json
// @Produce      json
// @Param        pageQueryDTO query scada_api.ScadaYkPageQueryDTO true "pageQueryDTO"
// @Success      200 {object}
// @Router       /config/scada/yk/page [get]
func (ctrl scadaYkController) Page(context *gin.Context) {
	var pageQueryDTO scada_api.ScadaYkPageQueryDTO
	if err := context.ShouldBindQuery(&pageQueryDTO); err != nil {
		response.WriteYfkResponse(context, err, nil)
		return
	}
	res, total, err := ctrl.scadaYkService.Page(context, pageQueryDTO)
	if err != nil {
		response.WriteYfkResponse(context, err, nil)
		return
	}
	response.WriteYfkResponse(context, err, res, response.WithYfkResponsePage(int(*pageQueryDTO.Rows), total))
}

// FindByMrid godoc
// @Summary      根据id查询遥控点配置信息
// @Description  根据id查询遥控点配置信息
// @Tags         yk点管理
// @Accept       json
// @Produce      json
// @Param        idDTO body api.BatchDeleteMridsDTO true "idDTO"
// @Success      200 {object}
// @Router       /config/scada/yk/findByMrid [post]
func (ctrl scadaYkController) FindByMrid(context *gin.Context) {
	var idDTO api.BatchDeleteMridsDTO
	if err := context.ShouldBindBodyWithJSON(&idDTO); err != nil {
		response.WriteYfkResponse(context, err, nil)
		return
	}
	if result, err := ctrl.scadaYkService.FindByMrid(context, idDTO.Mrid); err != nil {
		response.WriteYfkResponse(context, err, nil)
	} else {
		response.WriteYfkResponse(context, nil, result)
	}
}

// GetOffOnAllowDesc godoc
// @Summary      获取遥控点配置信息允许值描述
// @Description  获取遥控点配置信息允许值描述
// @Tags         yk点管理
// @Accept       json
// @Produce      json
// @Param        offAllow query string true "offAllow"
// @Param        onAllow query string true "onAllow"
// @Success      200 {object}
// @Router       /config/scada/yk/getOffOnAllowDesc [get]
func (ctrl scadaYkController) GetOffOnAllowDesc(context *gin.Context) {
	offAllow := context.Query("offAllow")
	onAllow := context.Query("onAllow")
	if result, err := ctrl.scadaYkService.GetOffOnAllowDesc(context, offAllow, onAllow); err != nil {
		response.WriteYfkResponse(context, err, nil)
		return
	} else {
		response.WriteYfkResponse(context, nil, result)
	}
}

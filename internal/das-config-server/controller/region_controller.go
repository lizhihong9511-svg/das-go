package controller

import (
	"git.utapp.cn/das-go/internal/das-config-server/api"
	"git.utapp.cn/das-go/internal/das-config-server/api/region"
	"git.utapp.cn/das-go/internal/das-config-server/model/das-yfk/tbaseregion"
	"git.utapp.cn/das-go/internal/das-config-server/service"
	"git.utapp.cn/das-go/internal/das-config-server/service/srv_interface"
	"git.utapp.cn/das-go/internal/pkg/code"
	"git.utapp.cn/das-go/internal/pkg/response"
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/errors"
	"github.com/gin-gonic/gin"
)

type RegionController struct {
	//注入服务
	regionService srv_interface.RegionService
}

func newRegionController(srv srv_interface.RegionService) *RegionController {
	return &RegionController{
		regionService: srv,
	}
}

func InstallRegionRouter(router *gin.Engine) {
	g := router.Group("/config/base/region")
	regionCtrl := newRegionController(service.NewService().RegionService())
	g.POST("/add", regionCtrl.Add)
	g.PATCH("/update", regionCtrl.Update)
	g.DELETE("/delete", regionCtrl.Delete)
	g.POST("/batchDelete", regionCtrl.BatchDelete)
	g.GET("/list", regionCtrl.List)
	g.GET("/page", regionCtrl.Page)
	g.POST("/listRegion", regionCtrl.ListRegion)
}

// Add godoc
// @Summary      新增区域
// @Description  新增区域
// @Tags         区域管理
// @Accept       json
// @Produce      json
// @Param        request body tbaseregion.TBaseRegion true "区域类"
// @Success      200 {object} "新增成功"
// @Router       /config/base/region/add [post]
func (ctrl RegionController) Add(context *gin.Context) {
	var regionEntity tbaseregion.TBaseRegion
	if err := context.ShouldBindBodyWithJSON(&regionEntity); err != nil {
		response.WriteYfkResponse(context, errors.WithCode(code.ErrBind, err.Error()), nil)
		return
	}
	res, err := ctrl.regionService.Add(context, &regionEntity)
	if err != nil {
		response.WriteYfkResponse(context, err, nil)
		return
	}
	response.WriteYfkResponse(context, err, res)
}

// Update godoc
// @Summary      更新区域
// @Description  更新区域
// @Tags         区域管理
// @Accept       json
// @Produce      json
// @Param        request body tbaseregion.TBaseRegion true "区域类"
// @Success      200 {object} "更新成功"
// @Router       /config/base/region/update [patch]
func (ctrl RegionController) Update(context *gin.Context) {
	var regionEntity tbaseregion.TBaseRegion
	if err := context.ShouldBindBodyWithJSON(&regionEntity); err != nil {
		response.WriteYfkResponse(context, errors.WithCode(code.ErrBind, err.Error()), nil)
		return
	}
	res, err := ctrl.regionService.Update(context, &regionEntity)
	if err != nil {
		response.WriteYfkResponse(context, err, nil)
		return
	}
	response.WriteYfkResponse(context, err, res)
}

// Delete godoc
// @Summary      删除区域
// @Description  删除区域
// @Tags         区域管理
// @Accept       json
// @Produce      json
// @Param        mrid query string true "查询条件"
// @Success      200 {object} "删除成功"
// @Router       /config/base/region/delete [delete]
func (ctrl RegionController) Delete(context *gin.Context) {
	id := context.Query("id")
	if id == "" {
		response.WriteYfkResponse(context, errors.WithCode(code.ErrBusinessCode, "mrid不能为空"), nil)
		return
	}
	res, err := ctrl.regionService.Delete(context, id)
	if err != nil {
		response.WriteYfkResponse(context, errors.WithCode(code.ErrDatabase, err.Error()), nil)
		return
	}
	response.WriteYfkResponse(context, err, res)
}

// BatchDelete godoc
// @Summary      批量删除区域
// @Description  批量删除区域
// @Tags         区域管理
// @Accept       json
// @Produce      json
// @Param        request body tbaseregion.TBaseRegion true "区域类"
// @Success      200 {object} "批量删除成功"
// @Router       /config/base/region/batchDelete [post]
func (ctrl RegionController) BatchDelete(context *gin.Context) {
	var batchDeleteMridsDTO api.BatchDeleteMridsDTO
	if err := context.ShouldBindBodyWithJSON(&batchDeleteMridsDTO); err != nil {
		response.WriteYfkResponse(context, errors.WithCode(code.ErrBind, err.Error()), nil)
		return
	}
	mrids := batchDeleteMridsDTO.Mrids
	if mrids == "" {
		response.WriteYfkResponse(context, errors.WithCode(code.ErrBusinessCode, "入参不能为空"), nil)
		return
	}
	res, err := ctrl.regionService.BatchDelete(context, mrids)
	if err != nil {
		response.WriteYfkResponse(context, err, nil)
		return
	}
	response.WriteYfkResponse(context, nil, res)
}

// List godoc
// @Summary      区域列表
// @Description  区域列表
// @Tags         区域管理
// @Accept       json
// @Produce      json
// @Param        name query string true "名称"
// @Param        aliasName query string true "别名"
// @Success      200 {object} "区域列表"
// @Router       /config/base/region/list [get]
func (ctrl RegionController) List(context *gin.Context) {
	name := context.Query("name")
	aliasName := context.Query("aliasName")
	res, err := ctrl.regionService.List(context, name, aliasName)
	if err != nil {
		response.WriteYfkResponse(context, err, nil)
		return
	}
	response.WriteYfkResponse(context, nil, res)
}

// Page godoc
// @Summary      区域分页列表
// @Description  区域分页列表
// @Tags         区域管理
// @Accept       json
// @Produce      json
// @Param        name query string true "名称"
// @Param        aliasName query string true "别名"
// @Param        pageNum query int true "页码"
// @Param        pageSize query int true "页大小"
// @Success      200 {object} "区域分页列表"
// @Router       /config/base/region/page [get]
func (ctrl RegionController) Page(context *gin.Context) {
	var regionQueryDTO region.RegionPageQueryDTO
	err := context.ShouldBindQuery(&regionQueryDTO)
	if err != nil {
		response.WriteYfkResponse(context, err, nil)
		return
	}
	res, total, err := ctrl.regionService.Page(context, regionQueryDTO)
	if err != nil {
		response.WriteYfkResponse(context, err, nil)
		return
	}
	response.WriteYfkResponse(context, nil, res, response.WithYfkResponsePage(int(*regionQueryDTO.Rows), int(total)))
}

// ListRegion godoc
// @Summary      区域列表
// @Description  区域列表
// @Tags         区域管理
// @Accept       json
// @Produce      json
// @Param        request body region.RegionPageQueryDTO true "区域分页查询类"
// @Success      200 {object} "区域列表"
// @Router       /config/base/region/listRegion [post]
func (ctrl RegionController) ListRegion(context *gin.Context) {
	var regionQueryDTO region.RegionPageQueryDTO
	if err := context.ShouldBindBodyWithJSON(&regionQueryDTO); err != nil {
		response.WriteYfkResponse(context, errors.WithCode(code.ErrBind, err.Error()), nil)
		return
	}
	res, err := ctrl.regionService.ListRegion(context, regionQueryDTO)
	if err != nil {
		response.WriteYfkResponse(context, err, res)
		return
	}
	response.WriteYfkResponse(context, nil, res)
}

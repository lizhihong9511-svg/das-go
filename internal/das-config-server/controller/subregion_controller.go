package controller

import (
	"git.utapp.cn/das-go/internal/das-config-server/api"
	"git.utapp.cn/das-go/internal/das-config-server/api/subregion"
	"git.utapp.cn/das-go/internal/das-config-server/model/das-yfk/tbasesubregion"
	"git.utapp.cn/das-go/internal/das-config-server/service"
	"git.utapp.cn/das-go/internal/das-config-server/service/srv_interface"
	"git.utapp.cn/das-go/internal/pkg/code"
	"git.utapp.cn/das-go/internal/pkg/response"
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/errors"
	"github.com/gin-gonic/gin"
	"strconv"
)

type SubregionController struct {
	//注入服务
	subregionService srv_interface.SubregionService
}

func newSubregionController(srv srv_interface.SubregionService) *SubregionController {
	return &SubregionController{
		subregionService: srv,
	}
}

func InstallSubregionRouter(router *gin.Engine) {
	g := router.Group("/config/base/subregion")
	subregionCtrl := newSubregionController(service.NewService().SubregionService())
	g.POST("/add", subregionCtrl.Add)
	g.PATCH("/update", subregionCtrl.Update)
	g.DELETE("/delete", subregionCtrl.Delete)
	g.POST("/batchDelete", subregionCtrl.BatchDelete)
	g.GET("/list", subregionCtrl.List)
	g.GET("/getSubregion", subregionCtrl.GetSubregion)
	g.GET("/page", subregionCtrl.Page)
	g.POST("/listSubregion", subregionCtrl.ListSubregion)
	g.GET("/getSubregionTree", subregionCtrl.GetSubregionTree)
	g.GET("/getSubregionTreeForZD", subregionCtrl.GetSubregionTreeForZD)
	g.POST("/addSubregionAreaChild", subregionCtrl.AddSubregionAreaChild)
	g.GET("/deleteSubregionAreaChild", subregionCtrl.DeleteSubregionAreaChild)
	g.POST("/updateSubregionAreaChild", subregionCtrl.UpdateSubregionAreaChild)
	g.GET("/listSubregionAreaChild", subregionCtrl.ListSubregionAreaChild)
	g.GET("/listSubregionAreaChildPage", subregionCtrl.ListSubregionAreaChildPage)
	g.GET("/getSubregionAreaChildList", subregionCtrl.GetSubregionAreaChildList)
	g.GET("/getSubregionAreaChildByStation", subregionCtrl.GetSubregionAreaChildByStation)
	g.GET("/getSubregionAreaTreeRPC", subregionCtrl.GetSubregionAreaTreeRPC)
	g.GET("/getSubregionCase", subregionCtrl.GetSubregionCase)
	g2 := router.Group("/config/tree/base")
	g2.GET("/getRouteByMrid", subregionCtrl.GetRouteByMrid)
	g2.POST("/getRouteByEquipmentMrid", subregionCtrl.GetRouteByEquipmentMrid)
	g2.GET("/getSubregionTreeForRZ", subregionCtrl.GetSubregionTreeForRZ)

}

// Add godoc
// @Summary      新增子区域
// @Description  新增子区域
// @Tags         区域管理
// @Accept       json
// @Produce      json
// @Param        request body tbasesubregion.TBaseSubregion true "子区域类"
// @Success      200 {object} "新增成功"
// @Router       /config/base/subregion/add [post]
func (ctrl SubregionController) Add(context *gin.Context) {
	var subregionEntity tbasesubregion.TBaseSubregion
	if err := context.ShouldBindBodyWithJSON(&subregionEntity); err != nil {
		response.WriteYfkResponse(context, errors.WithCode(code.ErrBind, err.Error()), nil)
		return
	}
	if subregionEntity.Mrid == "" {
		response.WriteYfkResponse(context, errors.WithCode(code.ErrBusinessCode, "mrid不能为空"), nil)
		return
	}
	res, err := ctrl.subregionService.Add(context, &subregionEntity)
	if err != nil {
		response.WriteYfkResponse(context, err, nil)
		return
	}
	response.WriteYfkResponse(context, nil, res)
}

// Update godoc
// @Summary      更新子区域
// @Description  更新子区域
// @Tags         区域管理
// @Accept       json
// @Produce      json
// @Param        request body tbasesubregion.TBaseSubregion true "子区域类"
// @Success      200 {object} "更新成功"
// @Router       /config/base/subregion/update [post]
func (ctrl SubregionController) Update(context *gin.Context) {
	var subregionEntity tbasesubregion.TBaseSubregion
	if err := context.ShouldBindBodyWithJSON(&subregionEntity); err != nil {
		response.WriteYfkResponse(context, errors.WithCode(code.ErrBind, err.Error()), nil)
		return
	}
	res, err := ctrl.subregionService.Update(context, &subregionEntity)
	if err != nil {
		response.WriteYfkResponse(context, err, nil)
		return
	}
	response.WriteYfkResponse(context, nil, res)
}

// Delete godoc
// @Summary      删除子区域
// @Description  删除子区域
// @Tags         区域管理
// @Param        mrid query int true "子区域ID"
// @Accept       json
// @Produce      json
// @Success      200 {object} "删除成功"
// @Router       /config/base/subregion/delete [get]
func (ctrl SubregionController) Delete(context *gin.Context) {
	mrid := context.Query("mrid")
	if mrid == "" {
		response.WriteYfkResponse(context, errors.WithCode(code.ErrBusinessCode, "参数错误"), nil)
		return
	}
	res, err := ctrl.subregionService.Delete(context, mrid)
	if err != nil {
		response.WriteYfkResponse(context, err, res)
		return
	}
	response.WriteYfkResponse(context, nil, res)
}

// BatchDelete godoc
// @Summary      批量删除子区域
// @Description  批量删除子区域
// @Tags         区域管理
// @Accept       json
// @Produce      json
// @Param        request body api.BatchDeleteMridsDTO true "批量删除子区域类"
// @Success      200 {object} "批量删除成功"
// @Router       /config/base/subregion/batchDelete [post]
func (ctrl SubregionController) BatchDelete(context *gin.Context) {
	var batchDeleteMridDTO api.BatchDeleteMridsDTO
	if err := context.ShouldBindBodyWithJSON(&batchDeleteMridDTO); err != nil {
		response.WriteYfkResponse(context, errors.WithCode(code.ErrBind, err.Error()), nil)
		return
	}
	mrids := batchDeleteMridDTO.Mrids
	if mrids == "" {
		response.WriteYfkResponse(context, errors.WithCode(code.ErrBusinessCode, "mrid入参不能为空"), nil)
		return
	}
	res, err := ctrl.subregionService.BatchDelete(context, mrids)
	if err != nil {
		response.WriteYfkResponse(context, err, res)
		return
	}
	response.WriteYfkResponse(context, nil, res)
}

// List godoc
// @Summary      根据条件查询子区域信息列表
// @Description  根据条件查询子区域信息列表
// @Tags         区域管理
// @Accept       json
// @Produce      json
// @Param        regionMrid query string true "区域ID"
// @Param        name query string true "子区域名称"
// @Param        aliasName query string true "子区域别名"
// @Success      200 {object} "获取成功"
// @Router       /config/base/subregion/list [get]
func (ctrl SubregionController) List(context *gin.Context) {
	regionMrid := context.Query("regionMrid")
	name := context.Query("name")
	aliasName := context.Query("aliasName")
	res, err := ctrl.subregionService.List(context, regionMrid, name, aliasName)
	if err != nil {
		response.WriteYfkResponse(context, err, nil)
		return
	}
	response.WriteYfkResponse(context, nil, res)
}

// GetSubregion godoc
// @Summary      根据Mrid查询子区域对象
// @Description  根据Mrid查询子区域对象
// @Tags         区域管理
// @Accept       json
// @Produce      json
// @Param        mrid query string true "子区域ID"
// @Success      200 {object} "获取成功"
// @Router       /config/base/subregion/getSubregion [get]
func (ctrl SubregionController) GetSubregion(context *gin.Context) {
	mrid := context.Query("mrid")
	res, err := ctrl.subregionService.GetSubregion(context, mrid)
	if err != nil {
		response.WriteYfkResponse(context, err, nil)
		return
	}
	response.WriteYfkResponse(context, nil, res)
}

// Page godoc
// @Summary      根据条件查询子区域信息分页列表
// @Description  根据条件查询子区域信息分页列表
// @Tags         区域管理
// @Accept       json
// @Produce      json
// @Param        regionMrid query string true "区域ID"
// @Param        name query string true "子区域名称"
// @Param        aliasName query string true "子区域别名"
// @Success      200 {object} "获取成功"
// @Router       /config/base/subregion/page [get]
func (ctrl SubregionController) Page(context *gin.Context) {
	var subregionDTO subregion.SubregionQueryDTO
	if err := context.ShouldBindQuery(&subregionDTO); err != nil {
		response.WriteYfkResponse(context, errors.WithCode(code.ErrBind, err.Error()), nil)
		return
	}
	res, total, err := ctrl.subregionService.Page(context, &subregionDTO)
	if err != nil {
		response.WriteYfkResponse(context, err, nil)
		return
	}
	response.WriteYfkResponse(context, err, res, response.WithYfkResponsePage(int(*subregionDTO.Rows), total))
}

// ListSubregion godoc
// @Summary      【配网】根据mrid列表查询所有子区域数据
// @Description  【配网】根据mrid列表查询所有子区域数据
// @Tags         区域管理
// @Accept       json
// @Produce      json
// @Param        request body subregion.SubregionQueryDTO true "子区域查询类"
// @Success      200 {object} "获取成功"
// @Router       /config/base/subregion/listSubregion [post]
func (ctrl SubregionController) ListSubregion(context *gin.Context) {
	var subregionDTO subregion.SubregionQueryDTO
	if err := context.ShouldBindBodyWithJSON(&subregionDTO); err != nil {
		response.WriteYfkResponse(context, errors.WithCode(code.ErrBind, err.Error()), nil)
		return
	}
	res, err := ctrl.subregionService.ListSubregion(context, &subregionDTO)
	if err != nil {
		response.WriteYfkResponse(context, err, nil)
		return
	}
	response.WriteYfkResponse(context, err, res)
}

// GetSubregionTree godoc
// @Summary      【配网】根据mrid获取导航树
// @Description  【配网】根据mrid获取导航树
// @Tags         区域管理
// @Accept       json
// @Produce      json
// @Param        mrid query string true "子区域ID"
// @Success      200 {object} "获取成功"
// @Router       /config/base/subregion/getSubregionTree [get]
func (ctrl SubregionController) GetSubregionTree(context *gin.Context) {
	mrid := context.Query("mrid")
	res, err := ctrl.subregionService.GetSubregionTree(context, mrid)
	if err != nil {
		response.WriteYfkResponse(context, err, nil)
		return
	}
	response.WriteYfkResponse(context, err, res)
}

// GetSubregionTreeForZD godoc
// @Summary      【配网】根据mrid获取导航树
// @Description  【配网】根据mrid获取导航树
// @Tags         区域管理
// @Accept       json
// @Produce      json
// @Param        mrid query string true "子区域ID"
// @Success      200 {object} "获取成功"
// @Router       /config/base/subregion/getSubregionTreeForZD [get]
func (ctrl SubregionController) GetSubregionTreeForZD(context *gin.Context) {
	mrid := context.Query("mrid")
	res, err := ctrl.subregionService.GetSubregionTreeForZD(context, mrid)
	if err != nil {
		response.WriteYfkResponse(context, err, nil)
		return
	}
	response.WriteYfkResponse(context, err, res)
}

// AddSubregionAreaChild godoc
// @Summary      【适配武汉】新增子区域的区域信息
// @Description  【适配武汉】新增子区域的区域信息
// @Tags         区域管理
// @Accept       json
// @Produce      json
// @Param        request body tbasesubregion.TBaseSubregion true "新增子区域类"
// @Success      200 {object} "获取成功"
// @Router       /config/base/subregion/addSubregionAreaChild [post]
func (ctrl SubregionController) AddSubregionAreaChild(context *gin.Context) {
	var subregionEntity tbasesubregion.TBaseSubregion
	if err := context.ShouldBindBodyWithJSON(&subregionEntity); err != nil {
		response.WriteYfkResponse(context, errors.WithCode(code.ErrBind, err.Error()), nil)
		return
	}
	res, err := ctrl.subregionService.AddSubregionAreaChild(context, &subregionEntity)
	if err != nil {
		response.WriteYfkResponse(context, err, nil)
		return
	}
	response.WriteYfkResponse(context, nil, res)
}

// DeleteSubregionAreaChild godoc
// @Summary      【适配武汉】删除子区域的区域信息
// @Description  【适配武汉】删除子区域的区域信息
// @Tags         区域管理
// @Accept       json
// @Produce      json
// @Param        mrid query string true "区域ID"
// @Success      200 {object} "获取成功"
// @Router       /config/base/subregion/deleteSubregionAreaChild [get]
func (ctrl SubregionController) DeleteSubregionAreaChild(context *gin.Context) {
	mrid := context.Query("mrid")
	res, err := ctrl.subregionService.Delete(context, mrid)
	if err != nil {
		response.WriteYfkResponse(context, err, nil)
		return
	}
	response.WriteYfkResponse(context, nil, res)
}

// UpdateSubregionAreaChild godoc
// @Summary      【适配武汉】修改子区域的区域信息
// @Description  【适配武汉】修改子区域的区域信息
// @Tags         区域管理
// @Accept       json
// @Produce      json
// @Param        request body tbasesubregion.TBaseSubregion true "修改子区域类"
// @Success      200 {object} "获取成功"
// @Router       /config/base/subregion/updateSubregionAreaChild [post]
func (ctrl SubregionController) UpdateSubregionAreaChild(context *gin.Context) {
	var subregionEntity tbasesubregion.TBaseSubregion
	if err := context.ShouldBindBodyWithJSON(&subregionEntity); err != nil {
		response.WriteYfkResponse(context, errors.WithCode(code.ErrBind, err.Error()), nil)
		return
	}
	res, err := ctrl.subregionService.Update(context, &subregionEntity)
	if err != nil {
		response.WriteYfkResponse(context, err, nil)
		return
	}
	response.WriteYfkResponse(context, nil, res)
}

// ListSubregionAreaChild godoc
// @Summary      【适配武汉】查询子区域的区域信息列表
// @Description  【适配武汉】查询子区域的区域信息列表
// @Tags         区域管理
// @Accept       json
// @Produce      json
// @Param        request body subregion.SubregionQueryDTO true "子区域查询类"
// @Success      200 {object} "获取成功"
// @Router       /config/base/subregion/listSubregionAreaChild [get]
func (ctrl SubregionController) ListSubregionAreaChild(context *gin.Context) {
	var subregionDTO subregion.SubregionQueryDTO
	if err := context.ShouldBindQuery(&subregionDTO); err != nil {
		response.WriteYfkResponse(context, errors.WithCode(code.ErrBind, err.Error()), nil)
		return
	}
	res, err := ctrl.subregionService.ListSubregionAreaChild(context, &subregionDTO)
	if err != nil {
		response.WriteYfkResponse(context, err, nil)
		return
	}
	response.WriteYfkResponse(context, err, res)
}

// ListSubregionAreaChildPage godoc
// @Summary      【适配武汉】查询子区域的区域信息列表分页
// @Description  【适配武汉】查询子区域的区域信息列表分页
// @Tags         区域管理
// @Accept       json
// @Produce      json
// @Param        request body subregion.SubregionQueryDTO true "子区域查询类"
// @Success      200 {object} "获取成功"
// @Router       /config/base/subregion/listSubregionAreaChildPage [get]
func (ctrl SubregionController) ListSubregionAreaChildPage(context *gin.Context) {
	var subregionDTO subregion.SubregionQueryDTO
	if err := context.ShouldBindQuery(&subregionDTO); err != nil {
		response.WriteYfkResponse(context, errors.WithCode(code.ErrBind, err.Error()), nil)
		return
	}
	res, total, err := ctrl.subregionService.ListSubregionAreaChildPage(context, &subregionDTO)
	if err != nil {
		response.WriteYfkResponse(context, err, nil)
		return
	}
	response.WriteYfkResponse(context, err, res, response.WithYfkResponsePage(int(*subregionDTO.Rows), total))
}

// GetSubregionAreaChildList godoc
// @Summary      【适配武汉】根据子区域mrid查询所有供区列表信息
// @Description  【适配武汉】根据子区域mrid查询所有供区列表信息
// @Tags         区域管理
// @Accept       json
// @Produce      json
// @Param        mrid query string true "子区域ID"
// @Success      200 {object} "获取成功"
// @Router       /config/base/subregion/getSubregionAreaChildList [get]
func (ctrl SubregionController) GetSubregionAreaChildList(context *gin.Context) {
	mrid := context.Query("mrid")
	res, err := ctrl.subregionService.GetSubregionAreaChildList(context, mrid)
	if err != nil {
		response.WriteYfkResponse(context, err, nil)
		return
	}
	response.WriteYfkResponse(context, err, res)
}

// GetSubregionAreaChildByStation godoc
// @Summary      【适配武汉】根据厂站mrid查询所有供区列表信息
// @Description  【适配武汉】根据厂站mrid查询所有供区列表信息
// @Tags         区域管理
// @Accept       json
// @Produce      json
// @Param        stationMrid query string true "厂站ID"
// @Success      200 {object} "获取成功"
// @Router       /config/base/subregion/getSubregionAreaChildByStation [get]
func (ctrl SubregionController) GetSubregionAreaChildByStation(context *gin.Context) {
	mrid := context.Query("stationMrid")
	res, err := ctrl.subregionService.GetSubregionAreaChildByStation(context, mrid)
	if err != nil {
		response.WriteYfkResponse(context, err, nil)
		return
	}
	response.WriteYfkResponse(context, err, res)
}

// GetSubregionAreaTreeRPC godoc
// @Summary      【排除内存泄露】根据子区域mrid或者供区获取树
// @Description  【排除内存泄露】根据子区域mrid或者供区获取树
// @Tags         区域管理
// @Accept       json
// @Produce      json
// @Param        type query string true "类型(SubregionArea子区域，subregionAreaChild供区)"
// @Param        subregionAreaMrid query string true "子区域ID"
// @Success      200 {object} "获取成功"
// @Router       /config/base/subregion/getSubregionAreaTreeRPC [get]
func (ctrl SubregionController) GetSubregionAreaTreeRPC(context *gin.Context) {
	tp := context.Query("type")
	mrid := context.Query("subregionAreaMrid")
	if mrid == "" {
		response.WriteYfkResponse(context, errors.WithCode(code.ErrBusinessCode, "子区域ID不能为空"), nil)
		return
	}
	flag := false
	if tp == "subregionAreaChild" {
		flag = true
	}
	res, err := ctrl.subregionService.GetSubregionAreaTreeRPC(context, mrid, flag)
	if err != nil {
		response.WriteYfkResponse(context, err, nil)
		return
	}
	response.WriteYfkResponse(context, err, res)
}

// GetRouteByMrid godoc
// @Summary      根据mrid查询全路径信息
// @Description  根据mrid查询全路径信息
// @Tags         区域管理
// @Accept       json
// @Produce      json
// @Param        type query string true "类型"
// @Param        mrid query string true "mrid"
// @Success      200 {object} "获取成功"
// @Router       /config/base/subregion/getRouteByMrid [get]
func (ctrl SubregionController) GetRouteByMrid(context *gin.Context) {
	typeTmp := context.Query("type")
	mrid := context.Query("mrid")
	if mrid == "" {
		response.WriteYfkResponse(context, errors.WithCode(code.ErrBusinessCode, "mrid不能为空"), nil)
		return
	}
	res, err := ctrl.subregionService.GetRouteByMrid(context, mrid, typeTmp)
	if err != nil {
		response.WriteYfkResponse(context, err, nil)
		return
	}
	response.WriteYfkResponse(context, err, res)
}

// GetRouteByEquipmentMrid godoc
// @Summary      根据设备mrid查询全路径信息
// @Description  根据设备mrid查询全路径信息
// @Tags         区域管理
// @Accept       json
// @Produce      json
// @Param        mrids body []string true "mrids"
// @Success      200 {object} "获取成功"
// @Router       /config/base/subregion/getRouteByEquipmentMrid [post]
func (ctrl SubregionController) GetRouteByEquipmentMrid(context *gin.Context) {
	var mrids []*string
	if err := context.ShouldBindBodyWithJSON(&mrids); err != nil {
		response.WriteYfkResponse(context, errors.WithCode(code.ErrBind, err.Error()), nil)
		return
	}
	res, err := ctrl.subregionService.GetRouteByEquipmentMrid(context, mrids)
	if err != nil {
		response.WriteYfkResponse(context, err, nil)
		return
	}
	response.WriteYfkResponse(context, err, res)
}

func (ctrl SubregionController) GetSubregionTreeForRZ(context *gin.Context) {
	typeTemp := context.Query("type")
	SubregionAreaMrid := context.Query("SubregionAreaMrid")
	if SubregionAreaMrid == "" {
		response.WriteYfkResponse(context, errors.WithCode(code.ErrBusinessCode, "子区域ID不能为空"), nil)
		return
	}
	var typeInt int
	if typeTemp != "" {
		typeInt, _ = strconv.Atoi(typeTemp)
	}
	res, err := ctrl.subregionService.GetSubregionTreeForRZ(context, typeInt, SubregionAreaMrid)
	if err != nil {
		response.WriteYfkResponse(context, err, nil)
		return
	}
	response.WriteYfkResponse(context, err, res)
}

func (ctrl SubregionController) GetSubregionCase(context *gin.Context) {
	mrid := context.Query("mrid")
	res, err := ctrl.subregionService.GetSubregionCase(context, mrid)
	if err != nil {
		response.WriteYfkResponse(context, err, nil)
		return
	}
	response.WriteYfkResponse(context, err, res)
}

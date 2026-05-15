package controller

import (
	"git.utapp.cn/das-go/internal/das-config-server/api"
	"git.utapp.cn/das-go/internal/das-config-server/model/das-yfk/tbaseequipment"
	"git.utapp.cn/das-go/internal/das-config-server/service"
	"git.utapp.cn/das-go/internal/das-config-server/service/srv_interface"
	"git.utapp.cn/das-go/internal/pkg/code"
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/core"
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/errors"
	v1 "git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/meta/v1"
	"github.com/gin-gonic/gin"
)

func InstallEquipmentRouter(router *gin.Engine) {
	g := router.Group("/equipment")
	equipmentCtrl := newEquipmentController(service.NewService().EquipmentService())
	g.POST("/add", equipmentCtrl.Add)
	g.GET("/delete", equipmentCtrl.Delete)
	g.GET("/batchDelete", equipmentCtrl.BatchDelete)
	g.POST("/updateEquipment", equipmentCtrl.UpdateEquipment)
	g.POST("/pageOne", equipmentCtrl.PageOne)
	g.POST("/pageSecond", equipmentCtrl.PageSecond)
	g.GET("/getChildren", equipmentCtrl.GetChildren)
}

type EquipmentController struct {
	equipmentService srv_interface.EquipmentService
}

func newEquipmentController(srv srv_interface.EquipmentService) *EquipmentController {
	return &EquipmentController{equipmentService: srv}
}

// PageOne godoc
// @Summary      一次设备分页查询
// @Description  根据条件分页查询一次设备
// @Tags         设备管理
// @Accept       json
// @Produce      json
// @Param        request body api.EquipmentReq true "查询条件"
// @Success      200 {object} core.Response{data=[]api.EquipmentVO,meta=v1.ListMeta} "查询成功"
// @Router       /equipment/pageOne [post]
func (ctrl *EquipmentController) PageOne(c *gin.Context) {
	var equipmentReq api.EquipmentReq
	if err := c.ShouldBindBodyWithJSON(&equipmentReq); err != nil {
		core.WriteResponse(c, errors.WithCode(code.ErrBind, err.Error()), nil)
		return
	}
	list, total, err := ctrl.equipmentService.PageOne(c, &equipmentReq)
	if err != nil {
		core.WriteResponse(c, err, nil)
		return
	}
	core.WriteResponse(c, nil, list, core.WithMeta(&v1.ListMeta{Total: total}))
}

// PageSecond godoc
// @Summary      二次设备分页查询
// @Description  根据条件分页查询二次设备
// @Tags         设备管理
// @Accept       json
// @Produce      json
// @Param        request body api.EquipmentReq true "查询条件"
// @Success      200 {object} core.Response{data=[]api.EquipmentVO,meta=v1.ListMeta} "查询成功"
// @Router       /equipment/pageSecond [post]
func (ctrl *EquipmentController) PageSecond(c *gin.Context) {
	var equipmentReq api.EquipmentReq
	if err := c.ShouldBindBodyWithJSON(&equipmentReq); err != nil {
		core.WriteResponse(c, errors.WithCode(code.ErrBind, err.Error()), nil)
		return
	}
	list, total, err := ctrl.equipmentService.PageSecond(c, &equipmentReq)
	if err != nil {
		core.WriteResponse(c, err, nil)
		return
	}
	core.WriteResponse(c, nil, list, core.WithMeta(&v1.ListMeta{Total: total}))
}

// Delete godoc
// @Summary      删除设备
// @Description  根据mrid删除设备
// @Tags         设备管理
// @Accept       json
// @Produce      json
// @param       mrid query    string  true  "mrid"
// @Success      200 {object} core.Response{data=object,meta=v1.ListMeta} "查询成功"
// @Router       /equipment/delete [get]
func (ctrl *EquipmentController) Delete(c *gin.Context) {
	mrid := c.Query("mrid")
	if mrid == "" {
		core.WriteResponse(c, errors.WithCode(code.ErrValidation, "入参不能为空"), nil)
		return
	}
	res, err := ctrl.equipmentService.Delete(c, mrid)
	if err != nil {
		core.WriteResponse(c, err, nil)
		return
	}
	core.WriteResponse(c, nil, res)
}

// BatchDelete godoc
// @Summary      删除设备
// @Description  根据mrid删除设备
// @Tags         设备管理
// @Accept       json
// @Produce      json
// @param       mrid query    string  true  "mrid"
// @Success      200 {object} core.Response{data=object,meta=v1.ListMeta} "查询成功"
// @Router       /equipment/batchDelete [post]
func (ctrl *EquipmentController) BatchDelete(c *gin.Context) {
	var batchDeleteMridsDTO api.BatchDeleteMridsDTO
	if err := c.ShouldBindBodyWithJSON(&batchDeleteMridsDTO); err != nil {
		core.WriteResponse(c, errors.WithCode(code.ErrBind, err.Error()), nil)
		return
	}
	mrids := batchDeleteMridsDTO.Mrids
	if mrids == "" {
		core.WriteResponse(c, errors.WithCode(code.ErrValidation, "入参不能为空"), nil)
		return
	}
	res, err := ctrl.equipmentService.BatchDelete(c, mrids)
	if err != nil {
		core.WriteResponse(c, err, nil)
	}
	core.WriteResponse(c, nil, res)
}

func (ctrl *EquipmentController) Add(c *gin.Context) {
	var equipment tbaseequipment.TBaseEquipment
	if err := c.ShouldBindJSON(&equipment); err != nil {
		core.WriteResponse(c, errors.WithCode(code.ErrBind, err.Error()), nil)
		return
	}
	res, err := ctrl.equipmentService.Add(c, &equipment)
	if err != nil {
		core.WriteResponse(c, err, nil)
	}
	core.WriteResponse(c, nil, res)
}

func (ctrl *EquipmentController) UpdateEquipment(c *gin.Context) {
	var equipment tbaseequipment.TBaseEquipment
	if err := c.ShouldBindJSON(&equipment); err != nil {
		core.WriteResponse(c, errors.WithCode(code.ErrBind, err.Error()), nil)
		return
	}
	res, err := ctrl.equipmentService.UpdateEquipment(c, &equipment)
	if err != nil {
		core.WriteResponse(c, err, nil)
	}
	core.WriteResponse(c, nil, res)
}

// GetChildren godoc
// @Summary      查询子设备列表
// @Description  根据父设备MRID和厂站MRID查询子设备列表（排除object_case和ledger_case字段）
// @Tags         设备管理
// @Accept       json
// @Produce      json
// @param       stationMrid query    string  true  "厂站MRID"
// @param       mrid query    string  true  "父设备MRID"
// @Success      200 {object} core.Response{data=[]tbaseequipment.TBaseEquipment} "查询成功"
// @Router       /equipment/getChildren [get]
func (ctrl *EquipmentController) GetChildren(c *gin.Context) {
	stationMrid := c.Query("stationMrid")
	mrid := c.Query("mrid")

	if stationMrid == "" || mrid == "" {
		core.WriteResponse(c, errors.WithCode(code.ErrValidation, "厂站MRID和父设备MRID不能为空"), nil)
		return
	}

	list, err := ctrl.equipmentService.GetChildren(c, stationMrid, mrid)
	if err != nil {
		core.WriteResponse(c, err, nil)
		return
	}
	core.WriteResponse(c, nil, list)
}

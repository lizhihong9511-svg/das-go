package controller

import (
	"fmt"
	"strconv"
	"strings"
	"time"

	"git.utapp.cn/das-go/internal/das-config-server/api"
	"git.utapp.cn/das-go/internal/das-config-server/api/equipment"
	"git.utapp.cn/das-go/internal/das-config-server/model/das-yfk/tbaseequipment"
	"git.utapp.cn/das-go/internal/das-config-server/service"
	"git.utapp.cn/das-go/internal/das-config-server/service/srv_interface"
	"git.utapp.cn/das-go/internal/das-config-server/utils"
	"git.utapp.cn/das-go/internal/pkg/code"
	"git.utapp.cn/das-go/internal/pkg/response"
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/core"
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/errors"
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/log"
	"github.com/gin-gonic/gin"
)

func InstallEquipmentRouter(router *gin.Engine) {
	g := router.Group("/config/base/equipment")
	equipmentCtrl := newEquipmentController(service.NewService().EquipmentService())
	g.POST("/add", equipmentCtrl.Add)
	g.POST("/addAndUpdateCase", equipmentCtrl.AddAndUpdateCase)
	g.POST("/addEquipmentAndCaseRPC", equipmentCtrl.AddEquipmentAndCaseRPC)
	g.POST("/addEquipmentAndCase", equipmentCtrl.AddEquipmentAndCase)
	g.POST("/addEquipmentAndCaseCipherRPC", equipmentCtrl.AddEquipmentAndCaseCipherRPC)
	g.POST("/addEquipmentAndCaseCipherNew", equipmentCtrl.AddEquipmentAndCaseCipherNew)
	g.GET("/getSimpleList", equipmentCtrl.GetSimpleList)
	g.GET("/getSimpleListByFileds", equipmentCtrl.GetSimpleListByFileds)
	g.GET("/listCaseByMrid", equipmentCtrl.ListCaseByMrid)
	g.POST("/updateEquipmentAndCase", equipmentCtrl.UpdateEquipmentAndCase)
	g.POST("/updateEquipmentRPC", equipmentCtrl.UpdateEquipmentRPC)
	g.PATCH("/batchUpdate", equipmentCtrl.BatchUpdate)
	g.DELETE("/delete", equipmentCtrl.Delete)
	g.POST("/batchDelete", equipmentCtrl.BatchDelete)
	g.GET("/list", equipmentCtrl.List)
	g.GET("/listNotModel", equipmentCtrl.ListNotModel)
	g.POST("/updateEquipment", equipmentCtrl.UpdateEquipment)
	g.GET("/page", equipmentCtrl.PageOneNew)
	g.GET("/pageOneNew", equipmentCtrl.PageOneNew)
	g.GET("/pageSecondNew", equipmentCtrl.PageSecondNew)
	g.GET("/clone", equipmentCtrl.Clone)
	g.GET("/listVo", equipmentCtrl.ListVo)
	g.POST("/listByMridList", equipmentCtrl.ListByMridList)
	g.POST("/listEquipmentByMrids", equipmentCtrl.ListEquipmentByMrids)
	g.POST("/importEquipment", equipmentCtrl.ImportEquipment)
	g.GET("/listCaseByEquipmentTypeId", equipmentCtrl.ListCaseByEquipmentTypeId)
	g.GET("/getChildren", equipmentCtrl.GetChildren)
	g.GET("/excelExportOne", equipmentCtrl.ExcelExportOne)
	g.GET("/excelExportSecond", equipmentCtrl.ExcelExportSecond)
	g.GET("/getBreakerByFeeders", equipmentCtrl.GetBreakerByFeeders)
	g.GET("/getListByTypes", equipmentCtrl.GetListByTypes)
	g.POST("/batchUpdateEquipmentLedgerCase", equipmentCtrl.BatchUpdateEquipmentLedgerCase)
	g.GET("/queryBoundEquipmentList", equipmentCtrl.QueryBoundEquipmentList)
	g.GET("/listByBays", equipmentCtrl.ListByBays)
	g.GET("/queryMainPTF", equipmentCtrl.QueryMainPTF)
	g.GET("/queryPTFList", equipmentCtrl.QueryPTFList)
	g.POST("/queryRadioAreaPTFList", equipmentCtrl.QueryRadioAreaPTFList)
	g.GET("/querySpecificPTFList", equipmentCtrl.QuerySpecificPTFList)
	g.POST("/queryEquipmentRatedCurrent", equipmentCtrl.QueryEquipmentRatedCurrent)
	g.GET("/listLedgerCaseByEquipmentMrid", equipmentCtrl.ListLedgerCaseByEquipmentMrid)
	g.GET("/updateEquipmentOperationStatus", equipmentCtrl.UpdateEquipmentOperationStatus)
	g.POST("/getSimpleListByFiledsNew", equipmentCtrl.GetSimpleListByFiledsNew)
}

type EquipmentController struct {
	equipmentService srv_interface.EquipmentService
}

func newEquipmentController(srv srv_interface.EquipmentService) *EquipmentController {
	return &EquipmentController{equipmentService: srv}
}

// Add godoc
// @Summary      添加设备
// @Description  添加设备
// @Tags         设备管理
// @Accept       json
// @Produce      json
// @Param        request body tbaseequipment.TBaseEquipment true "设备信息"
// @Success      200 {object}
// @Router       /config/base/equipment/add [post]
func (ctrl *EquipmentController) Add(context *gin.Context) {
	var equipmentEntity tbaseequipment.TBaseEquipment
	if err := context.ShouldBindBodyWithJSON(&equipmentEntity); err != nil {
		response.WriteYfkResponse(context, err, nil)
		return
	}
	res, err := ctrl.equipmentService.Add(context, &equipmentEntity)
	if err != nil {
		response.WriteYfkResponse(context, err, nil)
		return
	}
	response.WriteYfkResponse(context, nil, res)
}

// AddAndUpdateCase godoc
// @Summary      添加设备并更新用例
// @Description  添加设备并更新用例
// @Tags         设备管理
// @Accept       json
// @Produce      json
// @Param        request body equipment.BaseEquipmentCaseDTO true "设备信息"
// @Success      200 {object}
// @Router       /config/base	/equipment/addAndUpdateCase [post]
func (ctrl *EquipmentController) AddAndUpdateCase(context *gin.Context) {
	var baseEquipmentCaseDto equipment.BaseEquipmentCaseDTO
	if err := context.ShouldBindBodyWithJSON(&baseEquipmentCaseDto); err != nil {
		response.WriteYfkResponse(context, err, nil)
		return
	}
	res, err := ctrl.equipmentService.AddAndUpdateCase(context, &baseEquipmentCaseDto)
	if err != nil {
		response.WriteYfkResponse(context, err, nil)
		return
	}
	response.WriteYfkResponse(context, nil, res)
}

// UpdateEquipment godoc
// @Summary      更新设备
// @Description  更新设备
// @Tags         设备管理
// @Accept       json
// @Produce      json
// @Param        request body tbaseequipment.TBaseEquipment true "设备信息"
// @Success      200 {object}
// @Router       /config/base/equipment/updateEquipment [post]
func (ctrl *EquipmentController) UpdateEquipment(c *gin.Context) {
	var equipmentEntity tbaseequipment.TBaseEquipment
	if err := c.ShouldBindJSON(&equipmentEntity); err != nil {
		core.WriteResponse(c, errors.WithCode(code.ErrBind, err.Error()), nil)
		return
	}
	res, err := ctrl.equipmentService.UpdateEquipment(c, &equipmentEntity)
	if err != nil {
		core.WriteResponse(c, err, nil)
		return
	}
	core.WriteResponse(c, nil, res)
}

// AddEquipmentAndCaseRPC godoc
// @Summary      添加设备并更新用例提供给终端管理服务
// @Description  添加设备并更新用例提供给终端管理服务
// @Tags         设备管理
// @Accept       json
// @Produce      json
// @Param        request body equipment.AddEquipmentRpcDTO true "设备信息"
// @Success      200 {object}
// @Router       /config/base/equipment/addEquipmentAndCaseRPC [post]
func (ctrl *EquipmentController) AddEquipmentAndCaseRPC(context *gin.Context) {
	var addEquipmentRpcDTO equipment.AddEquipmentRpcDTO
	if err := context.ShouldBindBodyWithJSON(&addEquipmentRpcDTO); err != nil {
		response.WriteYfkResponse(context, err, nil)
		return
	}
	res, err := ctrl.equipmentService.AddEquipmentAndCaseRPC(context, &addEquipmentRpcDTO)
	if err != nil {
		response.WriteYfkResponse(context, err, nil)
		return
	}
	response.WriteYfkResponse(context, nil, res)
}

// AddEquipmentAndCase godoc
// @Summary      添加设备并更新用例
// @Description  添加设备并更新用例
// @Tags         设备管理
// @Accept       json
// @Produce      json
// @Param        request body equipment.AddEquipmentAndCase true "设备信息"
// @Success      200 {object}
// @Router       /config/base/equipment/addEquipmentAndCase [post]
func (ctrl *EquipmentController) AddEquipmentAndCase(context *gin.Context) {
	var addEquipmentAndCase equipment.AddEquipmentAndCase
	if err := context.ShouldBindBodyWithJSON(&addEquipmentAndCase); err != nil {
		response.WriteYfkResponse(context, err, nil)
		return
	}
	res, err := ctrl.equipmentService.AddEquipmentAndCase(context, &addEquipmentAndCase)
	if err != nil {
		response.WriteYfkResponse(context, err, nil)
		return
	}
	response.WriteYfkResponse(context, nil, res)
}

// AddEquipmentAndCaseCipherRPC godoc
// @Summary      【配网】新增设备实例【密文】-提供给终端管理rpc调用
// @Description  【配网】新增设备实例【密文】-提供给终端管理rpc调用
// @Tags         设备管理
// @Accept       json
// @Produce      json
// @Param        request body equipment.AddEquipmentRpcDTO true "设备信息"
// @Success      200 {object}
// @Router       /config/base/equipment/addEquipmentAndCaseCipherRPC [post]
func (ctrl *EquipmentController) AddEquipmentAndCaseCipherRPC(context *gin.Context) {
	var addEquipmentRpcDTO equipment.AddEquipmentRpcDTO
	if err := context.ShouldBindBodyWithJSON(&addEquipmentRpcDTO); err != nil {
		response.WriteYfkResponse(context, err, nil)
		return
	}
	res, err := ctrl.equipmentService.AddEquipmentAndCaseCipherRPC(context, &addEquipmentRpcDTO)
	if err != nil {
		response.WriteYfkResponse(context, err, nil)
		return
	}
	response.WriteYfkResponse(context, nil, res)
}

// AddEquipmentAndCaseCipherNew godoc
// @Summary      【配网】新增设备实例【密文】
// @Description  【配网】新增设备实例【密文】
// @Tags         设备管理
// @Accept       json
// @Produce      json
// @Param        request body equipment.AddEquipmentAndCase true "设备信息"
// @Success      200 {object}
// @Router       /config/base/equipment/addEquipmentAndCaseCipherNew [post]
func (ctrl *EquipmentController) AddEquipmentAndCaseCipherNew(context *gin.Context) {
	var addEquipmentAndCase equipment.AddEquipmentAndCase
	if err := context.ShouldBindBodyWithJSON(&addEquipmentAndCase); err != nil {
		response.WriteYfkResponse(context, err, nil)
		return
	}
	res, err := ctrl.equipmentService.AddEquipmentAndCaseCipherNew(context, &addEquipmentAndCase)
	if err != nil {
		response.WriteYfkResponse(context, err, nil)
		return
	}
	response.WriteYfkResponse(context, nil, res)
}

// ListCaseByMrid godoc
// @Summary      根据设备ID查询设备的模版实例和台账实例信息（必须配置小类）
// @Description  根据设备ID查询设备的模版实例和台账实例信息（必须配置小类）
// @Tags         设备管理
// @Accept       json
// @Produce      json
// @param       mrid query    string  true  "mrid"
// @Success      200 {object}
// @Router       /config/base/equipment/listCaseByMrid [get]
func (ctrl *EquipmentController) ListCaseByMrid(context *gin.Context) {
	mrid := context.Query("mrid")
	if mrid == "" {
		response.WriteYfkResponse(context, errors.WithCode(code.ErrBusinessCode, "入参不能为空"), nil)
		return
	}
	res, err := ctrl.equipmentService.ListCaseByMrid(context, mrid)
	if err != nil {
		response.WriteYfkResponse(context, err, nil)
		return
	}
	response.WriteYfkResponse(context, nil, res)
}

// GetSimpleList godoc
// @Summary      获取设备列表（简易）
// @Description  获取设备列表（简易）
// @Tags         设备管理
// @Accept       json
// @Produce      json
// @param       subRegionMrid query    string  true  "子区域ID"
// @param       name query    string  true  "设备名称"
// @param       returnMaxCount query    string  true  "返回最大数量"
// @Success      200 {object}
// @Router       /config/base/equipment/getSimpleList [get]
func (ctrl *EquipmentController) GetSimpleList(context *gin.Context) {
	subRegionMrid := context.Query("subRegionMrid")
	name := context.Query("name")
	returnMaxCount := context.Query("returnMaxCount")
	returnMaxCountInt64, _ := strconv.ParseInt(returnMaxCount, 10, 64)
	res, err := ctrl.equipmentService.GetSimpleList(context, subRegionMrid, name, returnMaxCountInt64)
	if err != nil {
		response.WriteYfkResponse(context, err, nil)
		return
	}
	response.WriteYfkResponse(context, nil, res)
}

// GetSimpleListByFileds godoc
// @Summary      获取设备列表（简易）根据字段查询
// @Description  获取设备列表（简易）根据字段查询
// @Tags         设备管理
// @Accept       json
// @Produce      json
// @Param        request body equipment.EquipmentSimpleQueryDTO true "设备信息"
// @Success      200 {object}
// @Router       /config/base/equipment/getSimpleListByFileds [get]
func (ctrl *EquipmentController) GetSimpleListByFileds(context *gin.Context) {
	var equipmentSimpleQueryDTO equipment.EquipmentSimpleQueryDTO
	if err := context.ShouldBindQuery(&equipmentSimpleQueryDTO); err != nil {
		response.WriteYfkResponse(context, err, nil)
		return
	}
	res, err := ctrl.equipmentService.GetSimpleListByFileds(context, &equipmentSimpleQueryDTO)
	if err != nil {
		response.WriteYfkResponse(context, err, nil)
		return
	}
	response.WriteYfkResponse(context, nil, res)
}

// UpdateEquipmentAndCase godoc
// @Summary      更新设备信息和用例
// @Description  更新设备信息和用例
// @Tags         设备管理
// @Accept       json
// @Produce      json
// @Param        request body equipment.UpdataEquipmentAndCase true "设备信息"
// @Success      200 {object}
// @Router       /config/base/equipment/updateEquipmentAndCase [post]
func (ctrl *EquipmentController) UpdateEquipmentAndCase(context *gin.Context) {
	var updataEquipmentAndCase equipment.UpdataEquipmentAndCase
	if err := context.ShouldBindBodyWithJSON(&updataEquipmentAndCase); err != nil {
		core.WriteResponse(context, errors.WithCode(code.ErrBind, err.Error()), nil)
		return
	}
	res, err := ctrl.equipmentService.UpdateEquipmentAndCase(context, &updataEquipmentAndCase)
	if err != nil {
		response.WriteYfkResponse(context, err, nil)
		return
	}
	response.WriteYfkResponse(context, nil, res)
}

// UpdateEquipmentRPC godoc
// @Summary      更新设备信息提供给终端管理rpc调用
// @Description  更新设备信息提供给终端管理rpc调用
// @Tags         设备管理
// @Accept       json
// @Produce      json
// @Param        request body equipment.UpdateEquipmentDTO true "设备信息"
// @Success      200 {object}
// @Router       /config/base/equipment/updateEquipmentRPC [post]
func (ctrl *EquipmentController) UpdateEquipmentRPC(context *gin.Context) {
	var UpdateEquipmentDTO equipment.UpdateEquipmentDTO
	if err := context.ShouldBindBodyWithJSON(&UpdateEquipmentDTO); err != nil {
		response.WriteYfkResponse(context, err, nil)
		return
	}
	// 打印入参
	log.Infof("/config/base/equipment/updateEquipmentRPC, 入参: %+v", UpdateEquipmentDTO)
	res, err := ctrl.equipmentService.UpdateEquipmentRPC(context, &UpdateEquipmentDTO)
	if err != nil {
		response.WriteYfkResponse(context, err, nil)
		return
	}
	response.WriteYfkResponse(context, nil, res)
}

// BatchUpdate godoc
// @Summary      批量更新设备信息
// @Description  批量更新设备信息
// @Tags         设备管理
// @Accept       json
// @Produce      json
// @Param        request body equipment.UpdateEquipmentAndStationDTO true "设备信息"
// @Success      200 {object}
// @Router       /config/base/equipment/batchUpdate [post]
func (ctrl *EquipmentController) BatchUpdate(context *gin.Context) {
	var equipmentAndUpdateStation equipment.UpdateEquipmentAndStationDTO
	if err := context.ShouldBindBodyWithJSON(&equipmentAndUpdateStation); err != nil {
		response.WriteYfkResponse(context, err, nil)
		return
	}
	res, err := ctrl.equipmentService.BatchUpdate(context, &equipmentAndUpdateStation)
	if err != nil {
		response.WriteYfkResponse(context, err, nil)
		return
	}
	response.WriteYfkResponse(context, nil, res)
}

// Delete godoc
// @Summary      删除设备
// @Description  根据mrid删除设备
// @Tags         设备管理
// @Accept       json
// @Produce      json
// @param       mrid query    string  true  "id"
// @Success      200 {object}
// @Router       /config/base/equipment/delete [delete]
func (ctrl *EquipmentController) Delete(context *gin.Context) {
	mrid := context.Query("id")
	if mrid == "" {
		response.WriteYfkResponse(context, errors.WithCode(code.ErrBusinessCode, "入参不能为空"), nil)
		return
	}
	res, err := ctrl.equipmentService.Delete(context, mrid)
	if err != nil {
		response.WriteYfkResponse(context, err, nil)
		return
	}
	response.WriteYfkResponse(context, nil, res)
}

// BatchDelete godoc
// @Summary      批量删除设备
// @Description  根据mrid批量删除设备
// @Tags         设备管理
// @Accept       json
// @Produce      json
// @Param        request body api.BatchDeleteMridsDTO true "设备信息"
// @Success      200 {object}
// @Router       /config/base/equipment/batchDelete [post]
func (ctrl *EquipmentController) BatchDelete(context *gin.Context) {
	var batchDeleteMridsDTO api.BatchDeleteMridsDTO
	if err := context.ShouldBindBodyWithJSON(&batchDeleteMridsDTO); err != nil {
		response.WriteYfkResponse(context, err, nil)
		return
	}
	mrids := batchDeleteMridsDTO.Mrids
	if mrids == "" {
		response.WriteYfkResponse(context, errors.WithCode(code.ErrBusinessCode, "入参不能为空"), nil)
		return
	}
	res, err := ctrl.equipmentService.BatchDelete(context, mrids)
	if err != nil {
		response.WriteYfkResponse(context, err, nil)
		return
	}
	response.WriteYfkResponse(context, nil, res)
}

// List godoc
// @Summary      获取设备列表
// @Description  获取设备列表
// @Tags         设备管理
// @Accept       json
// @Produce      json
// @Param        request body equipment.EquipmentQueryOneDTO true "设备信息"
// @Success      200 {object}
// @Router       /config/base/equipment/list [get]
func (ctrl *EquipmentController) List(context *gin.Context) {
	var equipmentQueryOneDTO equipment.EquipmentQueryOneDTO
	if err := context.ShouldBindQuery(&equipmentQueryOneDTO); err != nil {
		response.WriteYfkResponse(context, err, nil)
		return
	}
	res, err := ctrl.equipmentService.ListByQueryDTO(context, &equipmentQueryOneDTO)
	if err != nil {
		response.WriteYfkResponse(context, err, nil)
		return
	}
	response.WriteYfkResponse(context, nil, res)
}

// ListNotModel godoc
// @Summary      获取设备列表
// @Description  获取设备列表
// @Tags         设备管理
// @Accept       json
// @Produce      json
// @Param        request body equipment.EquipmentQueryOneDTO true "设备信息"
// @Success      200 {object}
// @Router       /config/base/equipment/list [get]
func (ctrl *EquipmentController) ListNotModel(context *gin.Context) {
	var equipmentQueryOneDTO equipment.EquipmentQueryOneDTO
	if err := context.ShouldBindQuery(&equipmentQueryOneDTO); err != nil {
		response.WriteYfkResponse(context, err, nil)
		return
	}
	res, err := ctrl.equipmentService.ListByQueryDTO(context, &equipmentQueryOneDTO)
	if err != nil {
		response.WriteYfkResponse(context, err, nil)
		return
	}
	response.WriteYfkResponse(context, nil, res)
}

// PageOneNew godoc
// @Summary      获取设备列表
// @Description  获取设备列表
// @Tags         设备管理
// @Accept       json
// @Produce      json
// @Param        request body equipment.EquipmentQueryNewDTO true "设备信息"
// @Success      200 {object}
// @Router       /config/base/equipment/pageOneNew [get]
func (ctrl *EquipmentController) PageOneNew(context *gin.Context) {
	var equipmentQueryDTO equipment.EquipmentQueryNewDTO
	if err := context.ShouldBindQuery(&equipmentQueryDTO); err != nil {
		response.WriteYfkResponse(context, err, nil)
		return
	}
	res, total, err := ctrl.equipmentService.PageOneNew(context, &equipmentQueryDTO)
	if err != nil {
		response.WriteYfkResponse(context, err, nil)
		return
	}
	response.WriteYfkResponse(context, err, res, response.WithYfkResponsePage(int(*equipmentQueryDTO.Rows), total))
}

// PageSecondNew godoc
// @Summary      获取设备列表
// @Description  获取设备列表
// @Tags         设备管理
// @Accept       json
// @Produce      json
// @Param        request body equipment.EquipmentQueryNewDTO true "设备信息"
// @Success      200 {object}
// @Router       /config/base/equipment/pageSecondNew [get]
func (ctrl *EquipmentController) PageSecondNew(context *gin.Context) {
	var equipmentQueryDTO equipment.EquipmentQueryNewDTO
	if err := context.ShouldBindQuery(&equipmentQueryDTO); err != nil {
		response.WriteYfkResponse(context, err, nil)
		return
	}
	res, total, err := ctrl.equipmentService.PageSecondNew(context, &equipmentQueryDTO)
	if err != nil {
		response.WriteYfkResponse(context, err, nil)
		return
	}
	response.WriteYfkResponse(context, err, res, response.WithYfkResponsePage(int(*equipmentQueryDTO.Rows), total))
}

// Clone godoc
// @Summary      克隆设备
// @Description  克隆设备
// @Tags         设备管理
// @Accept       json
// @Produce      json
// @param       mrid query    string  true  "mrid"
// @Success      200 {object}
// @Router       /config/base/equipment/clone [get]
func (ctrl *EquipmentController) Clone(context *gin.Context) {
	mrid := context.Query("mrid")
	if mrid == "" {
		response.WriteYfkResponse(context, errors.WithCode(code.ErrBusinessCode, "入参不能为空"), nil)
		return
	}
	res, err := ctrl.equipmentService.Clone(context, mrid)
	if err != nil {
		response.WriteYfkResponse(context, err, nil)
		return
	}
	response.WriteYfkResponse(context, nil, res)
}

// ListVo godoc
// @Summary      获取设备列表
// @Description  获取设备列表
// @Tags         设备管理
// @Accept       json
// @Produce      json
// @param       mrid query    string  true  "mrid"
// @Success      200 {object}
// @Router       /config/base/equipment/listVo [get]
func (ctrl *EquipmentController) ListVo(context *gin.Context) {
	mrid := context.Query("mrid")
	if mrid == "" {
		response.WriteYfkResponse(context, errors.WithCode(code.ErrBusinessCode, "入参不能为空"), nil)
		return
	}
	res, err := ctrl.equipmentService.ListVo(context, mrid)
	if err != nil {
		response.WriteYfkResponse(context, err, nil)
		return
	}
	response.WriteYfkResponse(context, nil, res)
}

// ListByMridList godoc
// @Summary      获取设备列表
// @Description  获取设备列表
// @Tags         设备管理
// @Accept       json
// @Produce      json
// @Param        request body equipment.EquipmentQueryDTO true "设备信息"
// @Success      200 {object}
// @Router       /config/base/equipment/listByMridList [post]
func (ctrl *EquipmentController) ListByMridList(context *gin.Context) {
	var dto equipment.EquipmentQueryDTO
	if err := context.ShouldBindBodyWithJSON(&dto); err != nil {
		response.WriteYfkResponse(context, err, nil)
		return
	}
	res, err := ctrl.equipmentService.ListByMridList(context, dto)
	if err != nil {
		response.WriteYfkResponse(context, err, nil)
		return
	}
	response.WriteYfkResponse(context, nil, res)
}

// ListEquipmentByMrids godoc
// @Summary      获取设备列表
// @Description  获取设备列表
// @Tags         设备管理
// @Accept       json
// @Produce      json
// @Param        request body []string true "设备信息"
// @Success      200 {object}
// @Router       /config/base/equipment/listEquipmentByMrids [post]
func (ctrl *EquipmentController) ListEquipmentByMrids(context *gin.Context) {
	var equipmentMirdSet []string
	if err := context.ShouldBindBodyWithJSON(&equipmentMirdSet); err != nil {
		response.WriteYfkResponse(context, err, nil)
		return
	}
	res, err := ctrl.equipmentService.ListEquipmentByMrids(context, equipmentMirdSet)
	if err != nil {
		response.WriteYfkResponse(context, err, nil)
		return
	}
	response.WriteYfkResponse(context, nil, res)
}

// ImportEquipment godoc
// @Summary      导入设备
// @Description  导入设备
// @Tags         设备管理
// @Accept       json
// @Produce      json
// @param       importEquipmentDto body    equipment.ImportEquipmentDTO  true  "导入设备DTO"
// @Success      200 {object}
// @Router       /config/base/equipment/importEquipment [post]
func (ctrl *EquipmentController) ImportEquipment(context *gin.Context) {
	var importEquipmentDto equipment.ImportEquipmentDTO
	if err := context.ShouldBindBodyWithJSON(&importEquipmentDto); err != nil {
		response.WriteYfkResponse(context, err, nil)
		return
	}
	res, err := ctrl.equipmentService.ImportEquipment(context, importEquipmentDto)
	if err != nil {
		response.WriteYfkResponse(context, err, nil)
		return
	}
	response.WriteYfkResponse(context, nil, res)
}

// ListCaseByEquipmentTypeId godoc
// @Summary      获取设备台账列表
// @Description  获取设备台账列表
// @Tags         设备管理
// @Accept       json
// @Produce      json
// @param       mrid query    string  true  "设备类型MRID"
// @Success      200 {object}
// @Router       /config/base/equipment/listCaseByEquipmentTypeId [get]
func (ctrl *EquipmentController) ListCaseByEquipmentTypeId(context *gin.Context) {
	mrid := context.Query("mrid")
	if mrid == "" {
		response.WriteYfkResponse(context, errors.WithCode(code.ErrBusinessCode, "入参不能为空"), nil)
		return
	}
	res, err := ctrl.equipmentService.ListCaseByEquipmentTypeId(context, mrid)
	if err != nil {
		response.WriteYfkResponse(context, err, nil)
		return
	}
	response.WriteYfkResponse(context, nil, res)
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
// @Router       /config/base/equipment/getChildren [get]
func (ctrl *EquipmentController) GetChildren(c *gin.Context) {
	stationMrid := c.Query("stationMrid")
	mrid := c.Query("mrid")

	if stationMrid == "" || mrid == "" {
		response.WriteCoreResponse(c, errors.WithCode(code.ErrBusinessCode, "厂站MRID和父设备MRID不能为空"), nil)
		return
	}

	list, err := ctrl.equipmentService.GetChildren(c, stationMrid, mrid)
	if err != nil {
		response.WriteCoreResponse(c, err, nil)
		return
	}
	response.WriteCoreResponse(c, nil, list)
}

// ExcelExportOne godoc
// @Summary      导出excel一次设备
// @Description  导出excel一次设备
// @Tags         设备管理
// @Accept       json
// @Produce      json
// @param       stationMrid query    string  true  "厂站MRID"
// @param       fileName query    string  false  "文件名"
// @param       fileType query    string  false  "文件类型"
// @Success      200 {object} core.Response{data=[]tbaseequipment.TBaseEquipment} "查询成功"
// @Router       /config/base/equipment/excelExportOne [get]

func (ctrl *EquipmentController) ExcelExportOne(context *gin.Context) {
	stationMrid := context.Query("stationMrid")
	fileName := context.Query("fileName")
	fileType := context.Query("fileType")
	list, err := ctrl.equipmentService.GetExcelExportList(context, 1, stationMrid)
	if err != nil {
		response.WriteYfkResponse(context, err, nil)
		return
	}
	log.Infof("导出设备数据%d条", len(list))
	// 配置 Excel
	config := &utils.ExcelConfig{
		SheetName:  "设备数据",
		AutoFilter: true,
		FreezePane: "A2",
		Headers: []utils.ExcelHeader{
			{Field: "Mrid", Title: "唯一标识", Width: 25},
			{Field: "Name", Title: "名称", Width: 20},
			{Field: "AliasName", Title: "别名", Width: 20},
			{Field: "Description", Title: "描述", Width: 30},
			{Field: "PathName", Title: "路径名", Width: 30},
			{Field: "PathAliasName", Title: "路径别名", Width: 30},
			{Field: "EquipmentType", Title: "设备类型", Width: 30},
			{Field: "EquipmentClass", Title: "设备大类", Width: 30},
			{Field: "EquipmentSmallType", Title: "设备小类类型", Width: 30},
			{Field: "Aggregate", Title: "是否为聚合体", Width: 30},
			{Field: "NormallyServiceFlag", Title: "是否正常运行", Width: 30},
			{Field: "Model", Title: "设备型号", Width: 20},
			{Field: "Manufacturer", Title: "生产厂家", Width: 25},
			{Field: "Madein", Title: "生产国家", Width: 20},
			{Field: "ProductionNum", Title: "出厂编号", Width: 20},
			{Field: "ProductionDate", Title: "出厂日期", Width: 20},
			{Field: "PhyassetId", Title: "实物ID", Width: 20},
			{Field: "PositionX", Title: "相对空间位置x", Width: 20},
			{Field: "PositionY", Title: "相对空间位置y", Width: 20},
			{Field: "StationMrid", Title: "所属变电站", Width: 30},
			{Field: "VoltageLevelMrid", Title: "所属电压等级", Width: 25},
			{Field: "BayMrid", Title: "所属间隔", Width: 20},
			{Field: "RegionMrid", Title: "所属区域", Width: 20},
			{Field: "SubregionMrid", Title: "所属子区域", Width: 25},
			{Field: "CabinetMrid", Title: "所属屏柜", Width: 20},
			{Field: "ProfessionType", Title: "所属业务类型id", Width: 25},
			{Field: "FwCheckFlag", Title: "防误校验标志", Width: 20},
			{Field: "ParentMrid", Title: "所属父设备", Width: 25},
			{Field: "SystemType", Title: "系统类型", Width: 20},
			{Field: "FwMrid", Title: "防误点唯一标识", Width: 25},
			{Field: "ParentNode", Title: "父节点（终端）", Width: 25},
			{Field: "AreaMrid", Title: "所属责任区", Width: 25},
			{Field: "VoltageBaseMrid", Title: "基准电压", Width: 20},
			{Field: "FeederMrid", Title: "所属馈线", Width: 25},
			{Field: "PowerAreaMrid", Title: "所属供区", Width: 20},
			{Field: "PowerGridMrid", Title: "所属网格", Width: 20},
			{Field: "PowerGridUnitMrid", Title: "所属网格单元", Width: 25},
			{Field: "RadioAreaMrid", Title: "所属台区", Width: 25},
			{Field: "ElectricityUserMrid", Title: "所属用户", Width: 25},
			{Field: "ObjectCaseFlag", Title: "模型模板变化标识", Width: 25},
			{Field: "LedgerCaseFlag", Title: "台账模板变化标识", Width: 25},
			{Field: "RtuMrid", Title: "关联RTU", Width: 25},
			{Field: "OperationStatus", Title: "投运状态", Width: 20},
			{Field: "Active", Title: "设备在线状态", Width: 25},
			{Field: "ConvergenceModel", Title: "汇聚模型", Width: 25},
			{Field: "OperationTime", Title: "投运时间", Width: 25},
			{Field: "DownTime", Title: "停运时间", Width: 20},
			{Field: "SnId", Title: "SN编号", Width: 20},
			{Field: "Esn", Title: "esn编号", Width: 20},
			{Field: "Ip", Title: "终端ip地址", Width: 20},
			{Field: "Master", Title: "主通道", Width: 20},
			{Field: "SuperiorUnitEquipId", Title: "上级单元设备Mrid", Width: 30},
			{Field: "DebugState", Title: "调试状态", Width: 20},
			{Field: "AssetId", Title: "资产id", Width: 20},
			{Field: "MainTransformerId", Title: "主变id", Width: 20},
			{Field: "CreatedAt", Title: "创建时间", Width: 25},
			{Field: "UpdatedAt", Title: "更新时间", Width: 25},
		},
	}

	// 导出
	excelUtil := utils.NewExcelUtil(config)
	if fileName == "" {
		fileName = fmt.Sprintf("一次设备_%s.xlsx", time.Now().Format("20060102"))
	} else {
		if fileType != "" {
			fileName = fileName + "." + fileType
		} else {
			fileName = fileName + ".xlsx" // 默认使用 xlsx 格式
		}
	}
	if err := excelUtil.Export(context, list, fileName); err != nil {
		response.WriteYfkResponse(context, errors.WithCode(500, err.Error()), nil)
		return
	}
	response.WriteYfkResponse(context, nil, true)
}

// ExcelExportSecond godoc
// @Summary      导出excel二次设备
// @Description  导出excel二次设备
// @Tags         设备管理
// @Accept       json
// @Produce      json
// @param       stationMrid query    string  true  "厂站MRID"
// @param       fileName query    string  false  "文件名"
// @param       fileType query    string  false  "文件类型"
// @Success      200 {object} core.Response{data=[]tbaseequipment.TBaseEquipment} "查询成功"
// @Router       /config/base/equipment/excelExportSecond [get]
func (ctrl *EquipmentController) ExcelExportSecond(context *gin.Context) {
	stationMrid := context.Query("stationMrid")
	fileName := context.Query("fileName")
	fileType := context.Query("fileType")
	list, err := ctrl.equipmentService.GetExcelExportList(context, 2, stationMrid)
	if err != nil {
		response.WriteYfkResponse(context, err, nil)
		return
	}
	log.Infof("导出设备数据%d条", len(list))
	// 配置 Excel
	config := &utils.ExcelConfig{
		SheetName:  "设备数据",
		AutoFilter: true,
		FreezePane: "A2",
		Headers: []utils.ExcelHeader{
			{Field: "Mrid", Title: "唯一标识", Width: 25},
			{Field: "Name", Title: "名称", Width: 20},
			{Field: "AliasName", Title: "别名", Width: 20},
			{Field: "Description", Title: "描述", Width: 30},
			{Field: "PathName", Title: "路径名", Width: 30},
			{Field: "PathAliasName", Title: "路径别名", Width: 30},
			{Field: "EquipmentType", Title: "设备类型", Width: 30},
			{Field: "EquipmentClass", Title: "设备大类", Width: 30},
			{Field: "EquipmentSmallType", Title: "设备小类类型", Width: 30},
			{Field: "Aggregate", Title: "是否为聚合体", Width: 30},
			{Field: "NormallyServiceFlag", Title: "是否正常运行", Width: 30},
			{Field: "Model", Title: "设备型号", Width: 20},
			{Field: "Manufacturer", Title: "生产厂家", Width: 25},
			{Field: "Madein", Title: "生产国家", Width: 20},
			{Field: "ProductionNum", Title: "出厂编号", Width: 20},
			{Field: "ProductionDate", Title: "出厂日期", Width: 20},
			{Field: "PhyassetId", Title: "实物ID", Width: 20},
			{Field: "PositionX", Title: "相对空间位置x", Width: 20},
			{Field: "PositionY", Title: "相对空间位置y", Width: 20},
			{Field: "StationMrid", Title: "所属变电站", Width: 30},
			{Field: "VoltageLevelMrid", Title: "所属电压等级", Width: 25},
			{Field: "BayMrid", Title: "所属间隔", Width: 20},
			{Field: "RegionMrid", Title: "所属区域", Width: 20},
			{Field: "SubregionMrid", Title: "所属子区域", Width: 25},
			{Field: "CabinetMrid", Title: "所属屏柜", Width: 20},
			{Field: "ProfessionType", Title: "所属业务类型id", Width: 25},
			{Field: "FwCheckFlag", Title: "防误校验标志", Width: 20},
			{Field: "ParentMrid", Title: "所属父设备", Width: 25},
			{Field: "SystemType", Title: "系统类型", Width: 20},
			{Field: "FwMrid", Title: "防误点唯一标识", Width: 25},
			{Field: "ParentNode", Title: "父节点（终端）", Width: 25},
			{Field: "AreaMrid", Title: "所属责任区", Width: 25},
			{Field: "VoltageBaseMrid", Title: "基准电压", Width: 20},
			{Field: "FeederMrid", Title: "所属馈线", Width: 25},
			{Field: "PowerAreaMrid", Title: "所属供区", Width: 20},
			{Field: "PowerGridMrid", Title: "所属网格", Width: 20},
			{Field: "PowerGridUnitMrid", Title: "所属网格单元", Width: 25},
			{Field: "RadioAreaMrid", Title: "所属台区", Width: 25},
			{Field: "ElectricityUserMrid", Title: "所属用户", Width: 25},
			{Field: "ObjectCaseFlag", Title: "模型模板变化标识", Width: 25},
			{Field: "LedgerCaseFlag", Title: "台账模板变化标识", Width: 25},
			{Field: "RtuMrid", Title: "关联RTU", Width: 25},
			{Field: "OperationStatus", Title: "投运状态", Width: 20},
			{Field: "Active", Title: "设备在线状态", Width: 25},
			{Field: "ConvergenceModel", Title: "汇聚模型", Width: 25},
			{Field: "OperationTime", Title: "投运时间", Width: 25},
			{Field: "DownTime", Title: "停运时间", Width: 20},
			{Field: "SnId", Title: "SN编号", Width: 20},
			{Field: "Esn", Title: "esn编号", Width: 20},
			{Field: "Ip", Title: "终端ip地址", Width: 20},
			{Field: "Master", Title: "主通道", Width: 20},
			{Field: "SuperiorUnitEquipId", Title: "上级单元设备Mrid", Width: 30},
			{Field: "DebugState", Title: "调试状态", Width: 20},
			{Field: "AssetId", Title: "资产id", Width: 20},
			{Field: "MainTransformerId", Title: "主变id", Width: 20},
			{Field: "CreatedAt", Title: "创建时间", Width: 25},
			{Field: "UpdatedAt", Title: "更新时间", Width: 25},
		},
	}

	// 导出
	excelUtil := utils.NewExcelUtil(config)
	if fileName == "" {
		fileName = fmt.Sprintf("二次设备_%s.xlsx", time.Now().Format("20060102"))
	} else {
		if fileType != "" {
			fileName = fileName + "." + fileType
		} else {
			fileName = fileName + ".xlsx" // 默认使用 xlsx 格式
		}
	}
	if err := excelUtil.Export(context, list, fileName); err != nil {
		response.WriteYfkResponse(context, errors.WithCode(500, err.Error()), nil)
		return
	}
	response.WriteYfkResponse(context, nil, true)
}

// GetBreakerByFeeders godoc
// @Summary      根据馈线获取断路器
// @Description  根据馈线获取断路器
// @Tags         设备管理
// @Accept       json
// @Produce      json
// @param        feeders body    []string  true  "馈线MRID列表"
// @Success      200 {object} core.Response{data=[]tbaseequipment.TBaseEquipment} "查询成功"
// @Router       /config/base/equipment/getBreakerByFeeders [post]
func (ctrl *EquipmentController) GetBreakerByFeeders(context *gin.Context) {
	var feeders []string
	if err := context.ShouldBind(&feeders); err != nil {
		response.WriteYfkResponse(context, errors.WithCode(500, err.Error()), nil)
		return
	}
	breakers, err := ctrl.equipmentService.GetBreakerByFeeders(context, feeders)
	if err != nil {
		response.WriteYfkResponse(context, nil, nil)
		return
	}
	response.WriteYfkResponse(context, nil, breakers)
}

// GetListByTypes godoc
// @Summary      根据类型获取设备列表
// @Description  根据类型获取设备列表
// @Tags         设备管理
// @Accept       json
// @Produce      json
// @param        types query    []string  true  "设备类型列表"
// @Success      200 {object} core.Response{data=[]tbaseequipment.TBaseEquipment} "查询成功"
// @Router       /config/base/equipment/getListByTypes [get]
func (ctrl *EquipmentController) GetListByTypes(context *gin.Context) {
	var getListDTO equipment.GetListByTypesDTO
	if err := context.ShouldBindQuery(&getListDTO); err != nil {
		response.WriteYfkResponse(context, errors.WithCode(500, err.Error()), nil)
		return
	}
	list, err := ctrl.equipmentService.GetListByTypes(context, getListDTO)
	if err != nil {
		response.WriteYfkResponse(context, nil, nil)
		return
	}
	response.WriteYfkResponse(context, nil, list)
}

// BatchUpdateEquipmentLedgerCase godoc
// @Summary      批量更新设备台账模板变化标识
// @Description  批量更新设备台账模板变化标识
// @Tags         设备管理
// @Accept       json
// @Produce      json
// @param        batchUpdateDTO body    tbaseequipment.BatchUpdateLedgerCaseDTO  true  "批量更新设备台账模板变化标识DTO"
// @Success      200 {object} core.Response{data=bool} "更新结果"
// @Router       /config/base/equipment/batchUpdateEquipmentLedgerCase [post]
func (ctrl *EquipmentController) BatchUpdateEquipmentLedgerCase(context *gin.Context) {
	var batchUpdateDTO equipment.BatchUpdateLedgerCaseDTO
	if err := context.ShouldBindBodyWithJSON(&batchUpdateDTO); err != nil {
		response.WriteYfkResponse(context, errors.WithCode(500, err.Error()), nil)
		return
	}
	res, err := ctrl.equipmentService.BatchUpdateEquipmentLedgerCase(context, batchUpdateDTO)
	if err != nil {
		response.WriteYfkResponse(context, nil, res)
		return
	}
	response.WriteYfkResponse(context, nil, res)
}

// QueryBoundEquipmentList godoc
// @Summary      适配终端管理查询绑定设备【RPC】
// @Description  适配终端管理查询绑定设备【RPC】
// @Tags         设备管理
// @Accept       json
// @Produce      json
// @param        queryBoundEquipmentListDTO query    tbaseequipment.QueryBoundEquipmentListDTO  true  "查询已绑定的设备列表DTO"
// @Success      200 {object}
// @Router       /config/base/equipment/queryBoundEquipmentList [get]
func (ctrl *EquipmentController) QueryBoundEquipmentList(context *gin.Context) {
	var queryBoundEquipmentListDTO equipment.QueryBoundEquipmentListDTO
	if err := context.ShouldBindQuery(&queryBoundEquipmentListDTO); err != nil {
		response.WriteYfkResponse(context, errors.WithCode(500, err.Error()), nil)
		return
	}
	list, total, err := ctrl.equipmentService.QueryBoundEquipmentList(context, queryBoundEquipmentListDTO)
	if err != nil {
		response.WriteYfkResponse(context, err, nil)
		return
	}
	response.WriteYfkResponse(context, err, list, response.WithYfkResponsePage(int(*queryBoundEquipmentListDTO.Rows), total))
}

// ListByBays godoc
// @Summary      根据间隔查询设备列表
// @Description  根据间隔查询设备列表
// @Tags         设备管理
// @Accept       json
// @Produce      json
// @param        queryDTO query    tbaseequipment.ListByBaysDTO  true  "查询设备列表DTO"
// @Success      200 {object} core.Response{data=[]tbaseequipment.TBaseEquipment} "查询成功"
// @Router       /config/base/equipment/listByBays [get]
func (ctrl *EquipmentController) ListByBays(context *gin.Context) {
	var queryDTO equipment.ListByBaysDTO
	if err := context.ShouldBindQuery(&queryDTO); err != nil {
		response.WriteYfkResponse(context, errors.WithCode(code.ErrBusinessCode, err.Error()), nil)
		return
	}
	list, err := ctrl.equipmentService.ListByBays(context, queryDTO)
	if err != nil {
		response.WriteYfkResponse(context, nil, nil)
		return
	}
	response.WriteYfkResponse(context, nil, list)
}

func (ctrl *EquipmentController) QueryMainPTF(context *gin.Context) {
	subregionMrid := context.Query("subregionMrid")
	stationMrid := context.Query("stationMrid")
	name := context.Query("name")
	returnMaxCount := context.Query("returnMaxCount")
	var maxCount int64
	if returnMaxCount == "" {
		maxCount = 200
	} else {
		maxCount, _ = strconv.ParseInt(returnMaxCount, 10, 64)
	}
	list, err := ctrl.equipmentService.QueryMainPTF(context, subregionMrid, stationMrid, name, maxCount)
	if err != nil {
		response.WriteYfkResponse(context, nil, nil)
		return
	}
	response.WriteYfkResponse(context, nil, list)
}

// QueryEquipmentRatedCurrent godoc
// @Summary      查询设备列表额定电流信息
// @Description  查询设备列表下面的额定电流信息
// @Tags         设备管理
// @Accept       json
// @Produce      json
// @Param        request body []string true "设备ID列表"
// @Success      200 {object} core.Response{data=[]equipment.EquipmentRatedCurrent} "查询成功"
// @Router       /config/base/equipment/queryEquipmentRatedCurrent [post]
func (ctrl *EquipmentController) QueryEquipmentRatedCurrent(context *gin.Context) {
	var equipmentIdList []string
	if err := context.ShouldBindBodyWithJSON(&equipmentIdList); err != nil {
		response.WriteYfkResponse(context, errors.WithCode(code.ErrBind, err.Error()), nil)
		return
	}
	if len(equipmentIdList) == 0 {
		response.WriteYfkResponse(context, errors.WithCode(code.ErrValidation, "设备id列表不能为空"), nil)
		return
	}
	list, err := ctrl.equipmentService.QueryEquipmentRatedCurrent(context, equipmentIdList)
	if err != nil {
		response.WriteYfkResponse(context, err, nil)
		return
	}
	response.WriteYfkResponse(context, nil, list)
}

// ListLedgerCaseByEquipmentMrid godoc
// @Summary      根据设备Mrid查询台账模板列表
// @Description  根据设备Mrid查询台账模板列表
// @Tags         设备管理
// @Accept       json
// @Produce      json
// @param        mrid query    string  true  "设备Mrid"
// @Success      200 {object} core.Response{data=[]tbaseequipment.TBaseEquipmentLedgerCase} "查询成功"
// @Router       /config/base/equipment/updateEquipmentOperationStatus [get]
func (ctrl *EquipmentController) ListLedgerCaseByEquipmentMrid(context *gin.Context) {
	mrid := context.Query("mrid")
	if mrid == "" {
		response.WriteYfkResponse(context, errors.WithCode(code.ErrBusinessCode, "mrid不能为空"), nil)
		return
	}
	list, err := ctrl.equipmentService.ListLedgerCaseByEquipmentMrid(context, mrid)
	if err != nil {
		response.WriteYfkResponse(context, nil, nil)
		return
	}
	response.WriteYfkResponse(context, nil, list)

}

func (ctrl *EquipmentController) UpdateEquipmentOperationStatus(context *gin.Context) {
	mrids := context.Query("mrids")
	operationStatus := context.Query("operationStatus")
	if mrids == "" {
		response.WriteYfkResponse(context, errors.WithCode(code.ErrBusinessCode, "mrids不能为空"), nil)
		return
	}
	idList := strings.Split(mrids, ",")
	res, err := ctrl.equipmentService.UpdateEquipmentOperationStatus(context, idList, operationStatus)
	if err != nil {
		response.WriteYfkResponse(context, err, nil)
		return
	}
	response.WriteYfkResponse(context, nil, res)
}

// QueryPTFList godoc
// @Summary      根据馈线Mrid查询PTF列表
// @Description  根据馈线Mrid查询PTF列表
// @Tags         设备管理
// @Accept       json
// @Produce      json
// @param        feederMrid query    string  true  "馈线Mrid"
// @Success      200 {object}  "查询成功"
// @Router       /config/base/equipment/queryPTFList [get]
func (ctrl *EquipmentController) QueryPTFList(context *gin.Context) {
	feederMrid := context.Query("feederMrid")
	if feederMrid == "" {
		response.WriteYfkResponse(context, errors.WithCode(code.ErrBusinessCode, "feederMrid不能为空"), nil)
		return
	}
	list, err := ctrl.equipmentService.QueryPTFList(context, feederMrid)
	if err != nil {
		response.WriteYfkResponse(context, nil, nil)
		return
	}
	response.WriteYfkResponse(context, nil, list)
}

// QueryRadioAreaPTFList godoc
// @Summary      获取已关联台区的变压器列表
// @Description  获取已关联台区的变压器列表
// @Tags         设备管理
// @Accept       json
// @Produce      json
// @param        feederMridList body []string true "馈线Mrid列表"
// @Success      200 {object} core.Response{data=[]equipment.SpecificPowerTransformer} "查询成功"
// @Router       /config/base/equipment/queryRadioAreaPTFList [post]
func (ctrl *EquipmentController) QueryRadioAreaPTFList(context *gin.Context) {
	var feederMridList []string
	if err := context.ShouldBindBodyWithJSON(&feederMridList); err != nil {
		response.WriteYfkResponse(context, errors.WithCode(code.ErrBind, err.Error()), nil)
		return
	}
	list, err := ctrl.equipmentService.QueryRadioAreaPTFList(context, feederMridList)
	if err != nil {
		response.WriteYfkResponse(context, err, nil)
		return
	}
	response.WriteYfkResponse(context, nil, list)
}

// QuerySpecificPTFList godoc
// @Summary      根据馈线获取具备上级单元设备的专变，以及专变下面的台区信息
// @Description  根据馈线获取具备上级单元设备的专变，以及专变下面的台区信息
// @Tags         设备管理
// @Accept       json
// @Produce      json
// @param        feederMrid query string false "馈线Mrid"
// @Success      200 {object} core.Response{data=[]equipment.SpecificPTFInfo} "查询成功"
// @Router       /config/base/equipment/querySpecificPTFList [get]
func (ctrl *EquipmentController) QuerySpecificPTFList(context *gin.Context) {
	feederMrid := context.Query("feederMrid")
	list, err := ctrl.equipmentService.QuerySpecificPTFList(context, feederMrid)
	if err != nil {
		response.WriteYfkResponse(context, err, nil)
		return
	}
	response.WriteYfkResponse(context, nil, list)
}

func (ctrl *EquipmentController) GetSimpleListByFiledsNew(context *gin.Context) {
	var queryDTO *equipment.EquipmentSimpleQueryDTO
	if err := context.ShouldBindBodyWithJSON(&queryDTO); err != nil {
		response.WriteYfkResponse(context, errors.WithCode(code.ErrBind, err.Error()), nil)
		return
	}
	list, err := ctrl.equipmentService.GetSimpleListByFiledsNew(context, queryDTO)
	if err != nil {
		response.WriteYfkResponse(context, nil, nil)
		return
	}
	response.WriteYfkResponse(context, nil, list)
}

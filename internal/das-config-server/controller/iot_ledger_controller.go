package controller

import (
	"git.utapp.cn/das-go/internal/das-config-server/api/equipment"
	"git.utapp.cn/das-go/internal/das-config-server/api/iot_api"
	"git.utapp.cn/das-go/internal/das-config-server/service"
	"git.utapp.cn/das-go/internal/das-config-server/service/srv_interface"
	"git.utapp.cn/das-go/internal/das-config-server/utils"
	"git.utapp.cn/das-go/internal/pkg/code"
	"git.utapp.cn/das-go/internal/pkg/response"
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/errors"
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/log"
	"github.com/gin-gonic/gin"
	"strings"
)

func InstallIotLedgerRouter(router *gin.Engine) {
	g := router.Group("/iot/ledger/")
	iotLedgerCtrl := newIotLedgerController(service.NewService().IotLedgerService())
	g.GET("/getSubregionTreeForZD", iotLedgerCtrl.GetSubregionTreeForZD)
	g.GET("/listEdgeEquipmentsByFilter", iotLedgerCtrl.ListEdgeEquipmentsByFilter)
	g.GET("/edgeEquipmentsByMrid", iotLedgerCtrl.EdgeEquipmentsByMrid)
	g.GET("/getEdgeEquipmentDetail", iotLedgerCtrl.GetEdgeEquipmentDetail)
	g.POST("/updateEquipmentInfo", iotLedgerCtrl.UpdateEquipmentInfo)
	g.POST("/putEquipmentIntoOperation", iotLedgerCtrl.PutEquipmentIntoOperation)
	g.GET("/getEdgeEquipmentConfig", iotLedgerCtrl.GetEdgeEquipmentConfig)
	g.GET("/terminalAccountExportExcel", iotLedgerCtrl.TerminalAccountExportExcel)
	g.GET("/batchDeleteEdgeEquipments", iotLedgerCtrl.BatchDeleteEdgeEquipments)
	g.GET("/getHomeFeederStatic", iotLedgerCtrl.GetHomeFeederStatic)
	g.POST("/updateEquipmentObjectModelLedger", iotLedgerCtrl.UpdateEquipmentObjectModelLedger)
	g.GET("/getEdgeRunInfo", iotLedgerCtrl.GetEdgeRunInfo)
	g.GET("/listTerminalEquipments", iotLedgerCtrl.ListTerminalEquipments)
	g.GET("/listPageEquipments", iotLedgerCtrl.ListPageEquipments)
	g.GET("/getEquipmentProperties", iotLedgerCtrl.GetEquipmentProperties)
	g.POST("/renameSecondaryDeviceUnitInterval", iotLedgerCtrl.RenameSecondaryDeviceUnitInterval)
	g2 := router.Group("/config/base/equipmentReport")
	g2.POST("/save", iotLedgerCtrl.SaveEquipmentReport)
}

type IotLedgerController struct {
	iotLedgerService srv_interface.IotLedgerService
}

func newIotLedgerController(srv srv_interface.IotLedgerService) *IotLedgerController {
	return &IotLedgerController{iotLedgerService: srv}
}

// ListEdgeEquipmentsByFilter godoc
// @Summary 通过二次设备获取其下挂载的边设备
// @Description 通过二次设备获取其下挂载的边设备
// @Tags         终端管理
// @Accept       json
// @Produce      json
// @Param        iot_api.ListEdgeEquipmentFilterDTO body iot_api.ListEdgeEquipmentFilterDTO true "查询条件"
// @Success      200 {object}
// @Router       /iot/ledger/listEdgeEquipmentsByFilter [get]

func (c IotLedgerController) ListEdgeEquipmentsByFilter(context *gin.Context) {
	var listEdgeEquipmentFilterDTO iot_api.ListEdgeEquipmentFilterDTO
	if err := context.ShouldBindQuery(&listEdgeEquipmentFilterDTO); err != nil {
		response.WriteYfkResponse(context, errors.WithCode(code.ErrBind, err.Error()), nil)
		return
	}
	result, err := c.iotLedgerService.ListEdgeEquipmentsByFilter(context, listEdgeEquipmentFilterDTO)
	if err != nil {
		response.WriteYfkResponse(context, err, nil)
		return
	}
	response.WriteYfkResponse(context, nil, result)
}

// EdgeEquipmentsByMrid godoc
// @Summary 通过二次设备ID获取其下挂载的边设备
// @Description 通过二次设备ID获取其下挂载的边设备
// @Tags         终端管理
// @Accept       json
// @Produce      json
// @Param        mrid query string true "二次设备ID"
// @Success      200 {object}
// @Router       /iot/ledger/edgeEquipmentsByMrid [get]
func (c IotLedgerController) EdgeEquipmentsByMrid(context *gin.Context) {
	mrid := context.Query("mrid")
	result, err := c.iotLedgerService.EdgeEquipmentsByMrid(context, mrid)
	if err != nil {
		response.WriteYfkResponse(context, err, nil)
		return
	}
	response.WriteYfkResponse(context, nil, result)
}

// UpdateEquipmentInfo godoc
// @Summary 更新设备信息
// @Description 更新设备信息
// @Tags         终端管理
// @Accept       json
// @Produce      json
// @Param        equipment.UpdateEquipmentDTO body equipment.UpdateEquipmentDTO true "设备信息"
// @Success      200 {object}
// @Router       /iot/ledger/updateEquipmentInfo [get]
func (c IotLedgerController) UpdateEquipmentInfo(context *gin.Context) {
	var updateEquipmentInfoDTO equipment.UpdateEquipmentDTO
	if err := context.ShouldBindBodyWithJSON(&updateEquipmentInfoDTO); err != nil {
		response.WriteYfkResponse(context, errors.WithCode(code.ErrBind, err.Error()), nil)
		return
	}
	result, err := c.iotLedgerService.UpdateEquipmentInfo(context, updateEquipmentInfoDTO)
	if err != nil {
		response.WriteYfkResponse(context, err, nil)
		return
	}
	response.WriteYfkResponse(context, nil, result)
}

// PutEquipmentIntoOperation godoc
// @Summary 设备手动投运
// @Description 设备手动投运
// @Tags         终端管理
// @Accept       json
// @Produce      json
// @Param        mrid query string true "设备ID"
// @Success      200 {object}
// @Router       /iot/ledger/putEquipmentIntoOperation [get]
func (c IotLedgerController) PutEquipmentIntoOperation(context *gin.Context) {
	mrid := context.Query("equipmentMrid")
	if mrid == "" {
		response.WriteYfkResponse(context, errors.WithCode(code.ErrBusinessCode, "mrid is empty"), nil)
		return
	}
	result, err := c.iotLedgerService.PutEquipmentIntoOperation(context, mrid)
	if err != nil {
		response.WriteYfkResponse(context, err, nil)
		return
	}
	response.WriteYfkResponse(context, nil, result)
}

// GetEdgeEquipmentConfig godoc
// @Summary 设备二维码信息获取
// @Description 设备二维码信息获取
// @Tags         终端管理
// @Accept       json
// @Produce      json
// @Param        mrid query string true "设备ID"
// @Success      200 {object}
// @Router       /iot/ledger/getEdgeEquipmentConfig [get]
func (c IotLedgerController) GetEdgeEquipmentConfig(context *gin.Context) {
	mrid := context.Query("mrid")
	if mrid == "" {
		response.WriteYfkResponse(context, errors.WithCode(code.ErrBusinessCode, "mrid is empty"), nil)
		return
	}
	result, err := c.iotLedgerService.GetEdgeEquipmentConfig(context, mrid)
	if err != nil {
		response.WriteYfkResponse(context, err, nil)
		return
	}
	response.WriteYfkResponse(context, nil, result)
}

// TerminalAccountExportExcel godoc
// @Summary 终端台账导出
// @Description 终端台账导出
// @Tags         终端管理
// @Accept       json
// @Produce      json
// @Param        iot_api.ListEdgeEquipmentFilterDTO body iot_api.ListEdgeEquipmentFilterDTO true "查询条件"
// @Success      200 {object}
// @Router       /iot/ledger/terminalAccountExportExcel [get]
func (c IotLedgerController) TerminalAccountExportExcel(context *gin.Context) {
	var listEdgeEquipmentFilterDTO iot_api.ListEdgeEquipmentFilterDTO
	if err := context.ShouldBindQuery(&listEdgeEquipmentFilterDTO); err != nil {
		response.WriteYfkResponse(context, errors.WithCode(code.ErrBind, err.Error()), nil)
		return
	}
	result, err := c.iotLedgerService.TerminalAccountExportExcel(context, listEdgeEquipmentFilterDTO)
	if err != nil {
		response.WriteYfkResponse(context, err, nil)
		return
	}
	log.Infof("导出终端数据%d条", len(result))
	// 配置 Excel
	config := &utils.ExcelConfig{
		SheetName:  "终端数据",
		AutoFilter: true,
		FreezePane: "A2",
		Headers: []utils.ExcelHeader{
			{Field: "Mrid", Title: "唯一标识", Width: 25},
			{Field: "Name", Title: "设备名称", Width: 20},
			{Field: "EquipmentTypeDescription", Title: "设备大类", Width: 20},
			{Field: "EquipmentSmallTypeDescription", Title: "设备小类", Width: 20},
			{Field: "SnId", Title: "设备sn", Width: 20},
			{Field: "ActiveDescription", Title: "在离线状态", Width: 20},
		},
	}

	// 导出
	fileName := utils.ResolveExportFileName(context, "台账导出.xlsx", "TerminalLedger.xlsx")
	excelUtil := utils.NewExcelUtil(config)
	if err := excelUtil.Export(context, result, fileName); err != nil {
		response.WriteYfkResponse(context, errors.WithCode(code.ErrBusinessCode, err.Error()), nil)
		return
	}
	response.WriteYfkResponse(context, nil, true)
}

// BatchDeleteEdgeEquipments godoc
// @Summary 批量删除边设备
// @Description 批量删除边设备
// @Tags         终端管理
// @Accept       json
// @Produce      json
// @Param        mrids query string true "设备ID列表"
// @Success      200 {object}
// @Router       /iot/ledger/batchDeleteEdgeEquipments [get]
func (c IotLedgerController) BatchDeleteEdgeEquipments(context *gin.Context) {
	mrids := context.Query("mrids")
	if mrids == "" {
		response.WriteYfkResponse(context, errors.WithCode(code.ErrBusinessCode, "mrids is empty"), nil)
		return
	}
	mridsList := strings.Split(mrids, ",")
	result, err := c.iotLedgerService.BatchDeleteEdgeEquipments(context, mridsList)
	if err != nil {
		response.WriteYfkResponse(context, err, nil)
		return
	}
	response.WriteYfkResponse(context, nil, result)
}

// GetHomeFeederStatic godoc
// @Summary 获取家庭台区静态信息
// @Description 获取家庭台区静态信息
// @Tags         终端管理
// @Accept       json
// @Produce      json
// @Param        feederMrid query string true "台区ID"
// @Param        stationMrid query string true "站ID"
// @Success      200 {object}
// @Router       /iot/ledger/getHomeFeederStatic [get]
func (c IotLedgerController) GetHomeFeederStatic(context *gin.Context) {
	feederMrid := context.Query("feederMrid")
	stationMrid := context.Query("stationMrid")
	result, err := c.iotLedgerService.GetHomeFeederStatic(context, feederMrid, stationMrid)
	if err != nil {
		response.WriteYfkResponse(context, err, nil)
		return
	}
	response.WriteYfkResponse(context, nil, result)
}

// UpdateEquipmentObjectModelLedger godoc
// @Summary 更新设备对象模型台账
// @Description 更新设备对象模型台账
// @Tags         终端管理
// @Accept       json
// @Produce      json
// @Param        iot_api.UpdateEquipmentObjectModelLedgerDTO body iot_api.UpdateEquipmentObjectModelLedgerDTO true "设备对象模型台账信息"
// @Success      200 {object}
// @Router       /iot/ledger/updateEquipmentObjectModelLedger [post]
func (c IotLedgerController) UpdateEquipmentObjectModelLedger(context *gin.Context) {
	var updateEquipmentObjectModelLedgerDTO iot_api.UpdateEquipmentObjectModelLedgerDTO
	if err := context.ShouldBindBodyWithJSON(&updateEquipmentObjectModelLedgerDTO); err != nil {
		response.WriteYfkResponse(context, errors.WithCode(code.ErrBusinessCode, err.Error()), nil)
		return
	}
	result, err := c.iotLedgerService.UpdateEquipmentObjectModelLedger(context, updateEquipmentObjectModelLedgerDTO)
	if err != nil {
		response.WriteYfkResponse(context, err, nil)
		return
	}
	response.WriteYfkResponse(context, nil, result)
}

// GetEdgeRunInfo godoc
// @Summary 查询终端下的控制终端数量
// @Description 查询终端下的控制终端数量
// @Tags         终端管理
// @Accept       json
// @Produce      json
// @Param        mrid query string true "设备ID"
// @Success      200 {object}
// @Router       /iot/ledger/getEdgeRunInfo [get]
func (c IotLedgerController) GetEdgeRunInfo(context *gin.Context) {
	mrid := context.Query("mrid")
	if mrid == "" {
		response.WriteYfkResponse(context, errors.WithCode(code.ErrBusinessCode, "mrid is empty"), nil)
		return
	}
	result, err := c.iotLedgerService.GetEdgeRunInfo(context, mrid)
	if err != nil {
		response.WriteYfkResponse(context, err, nil)
		return
	}
	response.WriteYfkResponse(context, nil, result)
}

// ListTerminalEquipments godoc
// @Summary 查询馈线下一次设备信息
// @Description 查询馈线下一次设备信息
// @Tags         终端管理
// @Accept       json
// @Produce      json
// @Param        iot_api.ListEdgeEquipmentFilterDTO body iot_api.ListEdgeEquipmentFilterDTO true "查询条件"
// @Success      200 {object}
// @Router       /iot/ledger/listTerminalEquipments [get]
func (c IotLedgerController) ListTerminalEquipments(context *gin.Context) {
	var listEdgeEquipmentFilterDTO iot_api.ListEdgeEquipmentFilterDTO
	if err := context.ShouldBindQuery(&listEdgeEquipmentFilterDTO); err != nil {
		response.WriteYfkResponse(context, errors.WithCode(code.ErrBind, err.Error()), nil)
		return
	}
	result, err := c.iotLedgerService.ListTerminalEquipments(context, listEdgeEquipmentFilterDTO)
	if err != nil {
		response.WriteYfkResponse(context, err, nil)
		return
	}
	response.WriteYfkResponse(context, nil, result)
}

// ListPageEquipments godoc
// @Summary 设备二次设备列表
// @Description 设备二次设备列表
// @Tags         终端管理
// @Accept       json
// @Produce      json
// @Param        iot_api.ListEdgeEquipmentFilterDTO body iot_api.ListEdgeEquipmentFilterDTO true "查询条件"
// @Success      200 {object}
// @Router       /iot/ledger/listPageEquipments [get]
func (c IotLedgerController) ListPageEquipments(context *gin.Context) {
	var listEdgeEquipmentFilterDTO iot_api.ListEdgeEquipmentFilterDTO
	if err := context.ShouldBindQuery(&listEdgeEquipmentFilterDTO); err != nil {
		response.WriteYfkResponse(context, errors.WithCode(code.ErrBind, err.Error()), nil)
		return
	}
	result, err := c.iotLedgerService.ListPageEquipments(context, listEdgeEquipmentFilterDTO)
	if err != nil {
		response.WriteYfkResponse(context, err, nil)
		return
	}
	response.WriteYfkResponse(context, nil, result)

}

// GetEquipmentProperties godoc
// @Summary 获取设备属性
// @Description 获取设备属性
// @Tags         终端管理
// @Accept       json
// @Produce      json
// @Param        equipmentId query string true "设备ID"
// @Param        controlType query string true "控制类型"
// @Success      200 {object}
// @Router       /iot/ledger/getEquipmentProperties [get]
func (c IotLedgerController) GetEquipmentProperties(context *gin.Context) {
	equipmentId := context.Query("equipmentId")
	controlType := context.Query("controlType")
	keyword := context.Query("keyword")
	if equipmentId == "" || controlType == "" {
		response.WriteYfkResponse(context, errors.WithCode(code.ErrBusinessCode, "equipmentId or controlType is empty"), nil)
		return
	}
	result, err := c.iotLedgerService.GetEquipmentProperties(context, equipmentId, controlType, keyword)
	if err != nil {
		response.WriteYfkResponse(context, err, nil)
		return
	}
	var dataRes struct {
		Data []*iot_api.IotEquipmentPropertiesVO `json:"data"`
	}
	dataRes.Data = result
	response.WriteYfkResponse(context, nil, dataRes)
}

// GetSubregionTreeForZD godoc
// @Summary 获取子区域树
// @Description 获取子区域树
// @Tags         终端管理
// @Accept       json
// @Produce      json
// @Param        mrid query string true "区域ID"
// @Success      200 {object}
// @Router       /iot/ledger/getSubregionTreeForZD [get]
func (c IotLedgerController) GetSubregionTreeForZD(context *gin.Context) {
	mrid := context.Query("mrid")
	if mrid == "" {
		response.WriteYfkResponse(context, errors.WithCode(code.ErrBusinessCode, "mrid is empty"), nil)
		return
	}
	result, err := c.iotLedgerService.GetSubregionTreeForZD(context, mrid)
	if err != nil {
		response.WriteYfkResponse(context, err, nil)
		return
	}
	response.WriteYfkResponse(context, nil, result)
}

func (c IotLedgerController) GetEdgeEquipmentDetail(context *gin.Context) {
	mrid := context.Query("mrid")
	if mrid == "" {
		response.WriteYfkResponse(context, errors.WithCode(code.ErrBusinessCode, "mrid is empty"), nil)
		return
	}
	result, err := c.iotLedgerService.GetEdgeEquipmentDetail(context, mrid)
	if err != nil {
		response.WriteYfkResponse(context, err, nil)
		return
	}
	response.WriteYfkResponse(context, nil, result)
}

func (c IotLedgerController) RenameSecondaryDeviceUnitInterval(context *gin.Context) {
	var r iot_api.RenameDTUUnitIntervalNameReqDto
	if err := context.ShouldBindBodyWithJSON(&r); err != nil {
		response.WriteYfkResponse(context, errors.WithCode(code.ErrBind, err.Error()), nil)
		return
	}
	result, err := c.iotLedgerService.RenameSecondaryDeviceUnitInterval(context, r)
	if err != nil {
		response.WriteYfkResponse(context, err, nil)
		return
	}
	response.WriteYfkResponse(context, nil, result)
}

func (c IotLedgerController) SaveEquipmentReport(context *gin.Context) {
	var req iot_api.CreateEquipmentReportRequest
	if err := context.ShouldBindBodyWithJSON(&req); err != nil {
		response.WriteYfkResponse(context, errors.WithCode(code.ErrBind, err.Error()), nil)
		return
	}
	result, err := c.iotLedgerService.SaveEquipmentReport(context, req)
	if err != nil {
		response.WriteYfkResponse(context, err, nil)
		return
	}
	response.WriteYfkResponse(context, nil, result)
}

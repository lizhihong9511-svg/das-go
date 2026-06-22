package controller

import (
	"git.utapp.cn/das-go/internal/das-config-server/api/equipment"
	"git.utapp.cn/das-go/internal/das-config-server/service"
	"git.utapp.cn/das-go/internal/das-config-server/service/srv_interface"
	"git.utapp.cn/das-go/internal/das-config-server/utils"
	"git.utapp.cn/das-go/internal/pkg/code"
	"git.utapp.cn/das-go/internal/pkg/response"
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/errors"
	"github.com/gin-gonic/gin"
	"reflect"
)

type EquipmentImportController struct {
	equipmentService srv_interface.EquipmentService
}

func newEquipmentImportController(srv srv_interface.EquipmentService) *EquipmentImportController {
	return &EquipmentImportController{equipmentService: srv}
}

func InstallEquipmentImportRouter(router *gin.Engine) {
	g := router.Group("/config/equipmentImport")
	equipmentCtrl := newEquipmentImportController(service.NewService().EquipmentService())
	//excel导入
	g.POST("/importRadioAssetFile", equipmentCtrl.ImportRadioAssetFile)
	g.GET("/exportRadioAssetFile", equipmentCtrl.ExportRadioAssetFile)
	//专变收资导入
	g.POST("/importPowerTransformerAssetFile", equipmentCtrl.ImportPowerTransformerAssetFile)
	g.GET("/exportPowerTransformerAssetFile", equipmentCtrl.ExportPowerTransformerAssetFile)

}

// ImportRadioAssetFile godoc
// @Summary 台区收资导入
// @Description 台区收资导入
// @Tags 台区收资导入
// @Accept multipart/form-data
// @Produce json
// @Param file formData file true "上传文件"
// @Success 200 {object} response.YfkResponse
// @Router /config/equipmentImport/importRadioAssetFile [post]
func (c EquipmentImportController) ImportRadioAssetFile(context *gin.Context) {
	// 获取上传的文件
	file, err := context.FormFile("file")
	if err != nil {
		response.WriteYfkResponse(context, errors.WithCode(400, "请上传文件"), nil)
		return
	}
	// 配置导入规则
	config := &utils.ExcelConfig{
		SheetName:    "台区收资数据",
		DataStartRow: 2,
		Headers: []utils.ExcelHeader{
			{Field: "Index", Title: "序号", Width: 25},
			{Field: "ParentIndex", Title: "拓扑上级序列号", Width: 20},
			{Field: "PowerTransformMrid", Title: "主站系统变压器MRID", Width: 20},
			{Field: "PowerTransformName", Title: "主站系统变压器名称", Width: 30},
			{Field: "EquipmentMrid", Title: "主站系统设备MRID", Width: 30},
			{Field: "Name", Title: "主站系统设备名称", Width: 20},
			{Field: "ElectricityUserType", Title: "用户类型", Width: 30},
			{Field: "ElectricityUserMRID", Title: "用电用户MRID", Width: 20},
			{Field: "ElectricityUserName", Title: "用电用户名称", Width: 15},
			{Field: "ElectricityUserTypeAliasName", Title: "用户类型别名", Width: 15},
			{Field: "EquipmentType", Title: "设备类型", Width: 15},
			{Field: "EquipmentTypeAliasName", Title: "设备类型别名", Width: 30},
			{Field: "Sn", Title: "SN号", Width: 30},
			{Field: "SolarPowerInstallCapacity", Title: "光伏装机容量(kW)", Width: 30},
			{Field: "SolarPowerRunCapacity", Title: "光伏运行容量(kW)", Width: 30},
			{Field: "Manufacturer", Title: "厂家", Width: 30},
			{Field: "DeviceModel", Title: "型号", Width: 30},
			{Field: "ChargingGunType", Title: "充电枪类型", Width: 30},
			{Field: "CommissioningTime", Title: "投运时间", Width: 30},
			{Field: "RatedPower", Title: "设备额定功率", Width: 15},
		},
	}
	// 导入
	excelUtil := utils.NewExcelUtil(config)
	result, err := excelUtil.Import(file, reflect.TypeOf(equipment.RadioAreaAsset{}))
	if err != nil {
		response.WriteYfkResponse(context, errors.WithCode(code.ErrBusinessCode, err.Error()), nil)
		return
	}
	radioAssets := result.([]equipment.RadioAreaAsset)
	res, err := c.equipmentService.ImportRadioAssetFile(context, radioAssets)
	if err != nil {
		response.WriteYfkResponse(context, err, nil)
		return
	}
	response.WriteYfkResponse(context, nil, res)
}

// ExportRadioAssetFile godoc
// @Summary 台区收资导出模板
// @Description 台区收资导出
// @Tags 台区收资导出
// @Accept json
// @Produce json
// @Success 200 {object} response.YfkResponse
// @Router /config/equipmentImport/exportRadioAssetFile [get]
func (c EquipmentImportController) ExportRadioAssetFile(context *gin.Context) {
	asset := make([]equipment.RadioAreaAsset, 0)
	// 配置 Excel
	config := &utils.ExcelConfig{
		SheetName:  "台区收资数据",
		AutoFilter: true,
		FreezePane: "A2",
		Headers: []utils.ExcelHeader{
			{Field: "Index", Title: "序号", Width: 25},
			{Field: "ParentIndex", Title: "拓扑上级序列号", Width: 20},
			{Field: "PowerTransformMrid", Title: "主站系统变压器MRID", Width: 20},
			{Field: "PowerTransformName", Title: "主站系统变压器名称", Width: 30},
			{Field: "EquipmentMrid", Title: "主站系统设备MRID", Width: 30},
			{Field: "Name", Title: "主站系统设备名称", Width: 20},
			{Field: "ElectricityUserType", Title: "用户类型", Width: 30},
			{Field: "ElectricityUserMRID", Title: "用电用户MRID", Width: 20},
			{Field: "ElectricityUserName", Title: "用电用户名称", Width: 15},
			{Field: "ElectricityUserTypeAliasName", Title: "用户类型别名", Width: 15},
			{Field: "EquipmentType", Title: "设备类型", Width: 15},
			{Field: "EquipmentTypeAliasName", Title: "设备类型别名", Width: 30},
			{Field: "Sn", Title: "SN号", Width: 30},
			{Field: "SolarPowerInstallCapacity", Title: "光伏装机容量(kW)", Width: 30},
			{Field: "SolarPowerRunCapacity", Title: "光伏运行容量(kW)", Width: 30},
			{Field: "Manufacturer", Title: "厂家", Width: 30},
			{Field: "DeviceModel", Title: "型号", Width: 30},
			{Field: "ChargingGunType", Title: "充电枪类型", Width: 30},
			{Field: "CommissioningTime", Title: "投运时间", Width: 30},
			{Field: "RatedPower", Title: "设备额定功率", Width: 15},
		},
	}
	// 导出
	fileName := "台区收资导入模板"
	fileType := "xlsx"
	excelUtil := utils.NewExcelUtil(config)
	fileName = fileName + "." + fileType
	if err := excelUtil.Export(context, asset, fileName); err != nil {
		response.WriteYfkResponse(context, errors.WithCode(code.ErrBusinessCode, err.Error()), nil)
		return
	}
	response.WriteYfkResponse(context, nil, true)
}

// ExportPowerTransformerAssetFile godoc
// @Summary 专变收资导出模板
// @Description 专变收资导出
// @Tags 专变收资导出
// @Accept json
// @Produce json
// @Success 200 {object} response.YfkResponse
// @Router /config/equipmentImport/exportPowerTransformerAssetFile [get]
func (c EquipmentImportController) ExportPowerTransformerAssetFile(context *gin.Context) {
	asset := make([]equipment.PowerTransformerAsset, 0)
	// 配置 Excel
	config := &utils.ExcelConfig{
		SheetName:  "专变收资数据",
		AutoFilter: true,
		FreezePane: "A2",
		Headers: []utils.ExcelHeader{
			{Field: "Index", Title: "序号", Width: 25},
			{Field: "StationMrid", Title: "系统变电站MRID", Width: 20},
			{Field: "StationName", Title: "系统变电站名称", Width: 30},
			{Field: "FeederMrid", Title: "系统馈线MRID", Width: 20},
			{Field: "FeederName", Title: "系统馈线名称", Width: 30},
			{Field: "SuperiorUnitEquipId", Title: "上级单元设备MRID", Width: 20},
			{Field: "SuperiorUnitEquipName", Title: "上级单元设备名称", Width: 30},
			{Field: "PowerTransformerMrid", Title: "主站系统变压器MRID", Width: 20},
			{Field: "PowerTransformerName", Title: "主站系统变压器名称", Width: 30},
			{Field: "EquipmentType", Title: "设备类型", Width: 15},
			{Field: "EquipmentTypeAliasName", Title: "设备类型别名", Width: 30},
			{Field: "PowerTransformerCapacity", Title: "变压器容量(kVA)", Width: 30},
		},
	}
	// 导出
	fileName := "专变收资导入模板"
	fileType := "xlsx"
	excelUtil := utils.NewExcelUtil(config)
	fileName = fileName + "." + fileType
	if err := excelUtil.Export(context, asset, fileName); err != nil {
		response.WriteYfkResponse(context, errors.WithCode(code.ErrBusinessCode, err.Error()), nil)
		return
	}
	response.WriteYfkResponse(context, nil, true)
}

func (c EquipmentImportController) ImportPowerTransformerAssetFile(context *gin.Context) {
	// 获取上传的文件
	file, err := context.FormFile("file")
	if err != nil {
		response.WriteYfkResponse(context, errors.WithCode(code.ErrBusinessCode, "请上传文件"), nil)
		return
	}
	// 配置导入规则
	config := &utils.ExcelConfig{
		SheetName:    "专变收资数据",
		DataStartRow: 2,
		Headers: []utils.ExcelHeader{
			{Field: "Index", Title: "序号", Width: 25},
			{Field: "StationMrid", Title: "系统变电站MRID", Width: 20},
			{Field: "StationName", Title: "系统变电站名称", Width: 30},
			{Field: "FeederMrid", Title: "系统馈线MRID", Width: 20},
			{Field: "FeederName", Title: "系统馈线名称", Width: 30},
			{Field: "SuperiorUnitEquipId", Title: "上级单元设备MRID", Width: 20},
			{Field: "SuperiorUnitEquipName", Title: "上级单元设备名称", Width: 30},
			{Field: "PowerTransformerMrid", Title: "主站系统变压器MRID", Width: 20},
			{Field: "PowerTransformerName", Title: "主站系统变压器名称", Width: 30},
			{Field: "EquipmentType", Title: "设备类型", Width: 15},
			{Field: "EquipmentTypeAliasName", Title: "设备类型别名", Width: 30},
			{Field: "PowerTransformerCapacity", Title: "变压器容量(kVA)", Width: 30},
		},
	}
	// 导入
	excelUtil := utils.NewExcelUtil(config)
	result, err := excelUtil.Import(file, reflect.TypeOf(equipment.PowerTransformerAsset{}))
	if err != nil {
		response.WriteYfkResponse(context, errors.WithCode(code.ErrBusinessCode, err.Error()), nil)
		return
	}
	powerTransformerAssets := result.([]equipment.PowerTransformerAsset)
	res, err := c.equipmentService.ImportPowerTransformerAssetFile(context, powerTransformerAssets)
	if err != nil {
		response.WriteYfkResponse(context, err, nil)
		return
	}
	response.WriteYfkResponse(context, nil, res)
}

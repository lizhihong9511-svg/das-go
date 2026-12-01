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
			{Field: "Index", Title: "*序号", Width: 25},
			{Field: "ParentIndex", Title: "拓扑上级序列号", Width: 20},
			{Field: "PowerTransformMrid", Title: "*主站系统变压器MRID", Width: 20},
			{Field: "PowerTransformName", Title: "*主站系统变压器名称", Width: 30},
			{Field: "EquipmentMrid", Title: "主站系统设备MRID", Width: 30},
			{Field: "Name", Title: "*主站系统设备名称", Width: 20},
			{Field: "ElectricityUserType", Title: "用户类型", Width: 30},
			{Field: "ElectricityUserMRID", Title: "用电用户MRID", Width: 20},
			{Field: "ElectricityUserName", Title: "用电用户名称", Width: 15},
			{Field: "ElectricityUserTypeAliasName", Title: "*用户类型别名", Width: 15},
			{Field: "EquipmentType", Title: "*设备类型", Width: 15},
			{Field: "EquipmentTypeAliasName", Title: "*设备类型别名", Width: 30},
			{Field: "Sn", Title: "*SN号", Width: 30},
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
	asset = exportConfig(asset)
	// 配置 Excel
	config := &utils.ExcelConfig{
		SheetName:  "台区收资数据",
		AutoFilter: true,
		FreezePane: "A2",
		Headers: []utils.ExcelHeader{
			{Field: "Index", Title: "*序号", Width: 25},
			{Field: "ParentIndex", Title: "拓扑上级序列号", Width: 20},
			{Field: "PowerTransformMrid", Title: "*主站系统变压器MRID", Width: 20},
			{Field: "PowerTransformName", Title: "*主站系统变压器名称", Width: 30},
			{Field: "EquipmentMrid", Title: "主站系统设备MRID", Width: 30},
			{Field: "Name", Title: "*主站系统设备名称", Width: 20},
			{Field: "ElectricityUserType", Title: "用户类型", Width: 30},
			{Field: "ElectricityUserMRID", Title: "用电用户MRID", Width: 20},
			{Field: "ElectricityUserName", Title: "用电用户名称", Width: 15},
			{Field: "ElectricityUserTypeAliasName", Title: "*用户类型别名", Width: 15},
			{Field: "EquipmentType", Title: "*设备类型", Width: 15},
			{Field: "EquipmentTypeAliasName", Title: "*设备类型别名", Width: 30},
			{Field: "Sn", Title: "*SN号", Width: 30},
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
	excelUtil := utils.NewExcelUtil(config)
	fileName := utils.ResolveExportFileName(context, "台区收资导入模板.xlsx", "RadioAreaDataCollectionTemplate.xlsx")
	if err := excelUtil.Export(context, asset, fileName); err != nil {
		response.WriteYfkResponse(context, errors.WithCode(code.ErrBusinessCode, err.Error()), nil)
		return
	}
	response.WriteYfkResponse(context, nil, true)
}

// ... existing code ...
func exportConfig(asset []equipment.RadioAreaAsset) []equipment.RadioAreaAsset {
	tempVar30 := 30.0
	tempVar50 := 50.0
	tempVar60 := 60.0
	type1 := 1
	type2 := 2
	type3 := 3
	asset = append(asset, equipment.RadioAreaAsset{
		Index:                        "1",
		ParentIndex:                  "",
		PowerTransformMrid:           "PD_11000000_1878600",
		PowerTransformName:           "牌坊村4#",
		EquipmentMrid:                "",
		Name:                         "牌坊村4#台区光伏1",
		ElectricityUserType:          "光伏用户",
		ElectricityUserMRID:          "",
		ElectricityUserName:          "牌坊村4#台区光伏",
		ElectricityUserTypeAliasName: "SolarPowerUser",
		EquipmentType:                "光伏",
		EquipmentTypeAliasName:       "SolarPower",
		Sn:                           "SCUXXXX0100120240608740105",
		SolarPowerInstallCapacity:    &tempVar30,
		SolarPowerRunCapacity:        &tempVar30,
		Manufacturer:                 "英威腾",
		DeviceModel:                  "iMars BG30KTR",
		CommissioningTime:            "2026-06-23",
		RatedPower:                   &tempVar50,
	})
	asset = append(asset, equipment.RadioAreaAsset{
		Index:                        "2",
		ParentIndex:                  "",
		PowerTransformMrid:           "PD_11000000_1879119",
		PowerTransformName:           "沙河一组6#",
		EquipmentMrid:                "",
		Name:                         "沙河一组6#台区储能1",
		ElectricityUserType:          "储能用户",
		ElectricityUserMRID:          "",
		ElectricityUserName:          "沙河一组6#台区储能",
		ElectricityUserTypeAliasName: "EnergyStorageUser",
		EquipmentType:                "储能",
		EquipmentTypeAliasName:       "EnergyStorage",
		Sn:                           "SCUXXXX010012024060885000000000001",
		SolarPowerInstallCapacity:    &tempVar50,
		SolarPowerRunCapacity:        &tempVar50,
		Manufacturer:                 "力源",
		DeviceModel:                  "方源芯力",
		CommissioningTime:            "2026-06-23",
		RatedPower:                   &tempVar50,
	})
	asset = append(asset, equipment.RadioAreaAsset{
		Index:                        "3",
		ParentIndex:                  "",
		PowerTransformMrid:           "PD_11000000_1886378",
		PowerTransformName:           "宜城服务区充电站箱变台区（西）",
		EquipmentMrid:                "",
		Name:                         "G55二广高速宜城服务区（广州方向）1#桩",
		ElectricityUserType:          "充电桩用户",
		ElectricityUserMRID:          "",
		ElectricityUserName:          "G55二广高速宜城服务区（广州方向）",
		ElectricityUserTypeAliasName: "ChargingGunUser",
		EquipmentType:                "充电桩",
		EquipmentTypeAliasName:       "ChargingGun",
		Sn:                           "SCUXXXX0100120240608608870101",
		SolarPowerInstallCapacity:    &tempVar60,
		SolarPowerRunCapacity:        &tempVar60,
		Manufacturer:                 "武汉合智数字能源技术",
		DeviceModel:                  "HE110A-060T4-80A750-01",
		ChargingGunType:              &type1,
		CommissioningTime:            "2026-06-23",
		RatedPower:                   &tempVar50,
	})
	asset = append(asset, equipment.RadioAreaAsset{
		Index:                        "4",
		ParentIndex:                  "",
		PowerTransformMrid:           "PD_11000000_1886380",
		PowerTransformName:           "一桩两枪1#桩类型二变压器",
		EquipmentMrid:                "",
		Name:                         "一桩两枪1#桩类型二（一个设备两个枪）",
		ElectricityUserType:          "充电桩用户",
		ElectricityUserMRID:          "",
		ElectricityUserName:          "一桩两枪1#桩类型二用户",
		ElectricityUserTypeAliasName: "ChargingGunUser",
		EquipmentType:                "充电桩",
		EquipmentTypeAliasName:       "ChargingGun",
		Sn:                           "SCUXXXX0100120240608870101",
		SolarPowerInstallCapacity:    &tempVar60,
		SolarPowerRunCapacity:        &tempVar60,
		Manufacturer:                 "武汉合智数字能源技术",
		DeviceModel:                  "HE110A-060T4-80A750-01",
		ChargingGunType:              &type2,
		CommissioningTime:            "2026-06-23",
		RatedPower:                   &tempVar50,
	})
	asset = append(asset, equipment.RadioAreaAsset{
		Index:                        "5",
		ParentIndex:                  "8",
		PowerTransformMrid:           "PD_11000000_1886381",
		PowerTransformName:           "一桩两枪类型3_1#桩（下划线_前面的表示桩名）",
		EquipmentMrid:                "",
		Name:                         "一桩两枪类型3_1#桩（下划线_前面的表示桩名）",
		ElectricityUserType:          "充电桩用户",
		ElectricityUserMRID:          "",
		ElectricityUserName:          "一桩两枪类型3用户",
		ElectricityUserTypeAliasName: "ChargingGunUser",
		EquipmentType:                "充电桩",
		EquipmentTypeAliasName:       "ChargingGun",
		Sn:                           "SCUXXXX0100120240608870101",
		SolarPowerInstallCapacity:    &tempVar60,
		SolarPowerRunCapacity:        &tempVar60,
		Manufacturer:                 "武汉合智数字能源技术",
		DeviceModel:                  "HE110A-060T4-80A750-01",
		ChargingGunType:              &type3,
		CommissioningTime:            "2026-06-23",
		RatedPower:                   &tempVar50,
	})
	asset = append(asset, equipment.RadioAreaAsset{
		Index:                        "6",
		ParentIndex:                  "8",
		PowerTransformMrid:           "PD_11000000_1886382",
		PowerTransformName:           "一桩两枪类型3_2#桩（下划线_前面的表示桩名）",
		EquipmentMrid:                "",
		Name:                         "一桩两枪类型3_2#桩（下划线_前面的表示桩名）",
		ElectricityUserType:          "充电桩用户",
		ElectricityUserMRID:          "",
		ElectricityUserName:          "一桩两枪类型3用户",
		ElectricityUserTypeAliasName: "ChargingGunUser",
		EquipmentType:                "充电桩",
		EquipmentTypeAliasName:       "ChargingGun",
		Sn:                           "SCUXXXX0100120240608870102",
		SolarPowerInstallCapacity:    &tempVar60,
		SolarPowerRunCapacity:        &tempVar60,
		Manufacturer:                 "武汉合智数字能源技术",
		DeviceModel:                  "HE110A-060T4-80A750-01",
		ChargingGunType:              &type3,
		CommissioningTime:            "2026-06-23",
		RatedPower:                   &tempVar50,
	})
	asset = append(asset, equipment.RadioAreaAsset{
		Index:                        "7",
		ParentIndex:                  "8(该序号为序号列序号，表示设备的层级关系，如果不写默认绑定在变压器下)",
		PowerTransformMrid:           "PD_11000000_1886383",
		PowerTransformName:           "天门塑壳断路器类型变压器",
		EquipmentMrid:                "",
		Name:                         "天门塑壳断路器1",
		ElectricityUserType:          "负荷用户",
		ElectricityUserMRID:          "",
		ElectricityUserName:          "王小军、王大军（如果写了用户名称才会建用户，不填就不会建用户）",
		ElectricityUserTypeAliasName: "EnergyConsumerUser",
		EquipmentType:                "塑壳断路器",
		EquipmentTypeAliasName:       "BreakerHY",
		Sn:                           "SCUXXXX0100120240608870103",
		SolarPowerInstallCapacity:    &tempVar60,
		SolarPowerRunCapacity:        &tempVar60,
		Manufacturer:                 "武汉合智数字能源技术",
		DeviceModel:                  "HE110A-060T4-80A750-01",
		CommissioningTime:            "2026-06-23",
		RatedPower:                   &tempVar50,
	})
	asset = append(asset, equipment.RadioAreaAsset{
		Index:                        "8",
		ParentIndex:                  "",
		PowerTransformMrid:           "PD_11000000_1886384",
		PowerTransformName:           "天门塑壳断路器类型变压器",
		EquipmentMrid:                "",
		Name:                         "天门塑壳断路器2",
		ElectricityUserType:          "",
		ElectricityUserMRID:          "",
		ElectricityUserName:          "",
		ElectricityUserTypeAliasName: "EnergyConsumerUser",
		EquipmentType:                "塑壳断路器",
		EquipmentTypeAliasName:       "BreakerHY",
		Sn:                           "SCUXXXX0100120240608870104",
		SolarPowerInstallCapacity:    &tempVar60,
		SolarPowerRunCapacity:        &tempVar60,
		Manufacturer:                 "武汉合智数字能源技术",
		DeviceModel:                  "HE110A-060T4-80A750-01",
		CommissioningTime:            "2026-06-23",
		RatedPower:                   &tempVar50,
	})
	return asset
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
	tmpVar := 500.0
	asset = append(asset, equipment.PowerTransformerAsset{
		Index:                    "",
		SubregionMrid:            "",
		SubregionName:            "",
		StationMrid:              "",
		StationName:              "",
		FeederMrid:               "PD_10000100_5170（新增专变时需要馈线来读取上层所有层级，需系统中已有的馈线）",
		FeederName:               "馈线name",
		SuperiorUnitEquipId:      "",
		SuperiorUnitEquipName:    "",
		PowerTransformerMrid:     "PD_30200002_1186828",
		PowerTransformerName:     "变压器名称（不可与系统中已存在的名称重复）",
		EquipmentType:            "变压器",
		EquipmentTypeAliasName:   "PowerTransformer",
		PowerTransformerCapacity: &tmpVar,
	})
	asset = append(asset, equipment.PowerTransformerAsset{
		Index:                    "",
		SubregionMrid:            "系统子区域MRID（新增变电站馈线时必填）",
		SubregionName:            "系统子区域名称",
		StationMrid:              "变电站Mrid",
		StationName:              "变电站Name",
		FeederMrid:               "馈线Mrid",
		FeederName:               "馈线Name",
		SuperiorUnitEquipId:      "",
		SuperiorUnitEquipName:    "",
		PowerTransformerMrid:     "(不填表示新增，如果填了一定是系统中存在的mrid表示更新)",
		PowerTransformerName:     "变压器名称（不可与系统中已存在的名称重复）",
		EquipmentType:            "变压器",
		EquipmentTypeAliasName:   "PowerTransformer",
		PowerTransformerCapacity: &tmpVar,
	})
	// 配置 Excel
	config := &utils.ExcelConfig{
		SheetName:  "专变收资数据",
		AutoFilter: true,
		FreezePane: "A2",
		Headers: []utils.ExcelHeader{
			{Field: "Index", Title: "序号", Width: 25},
			{Field: "SubregionMrid", Title: "系统子区域MRID", Width: 25},
			{Field: "SubregionName", Title: "系统子区域名称", Width: 25},
			{Field: "StationMrid", Title: "系统变电站MRID", Width: 20},
			{Field: "StationName", Title: "系统变电站名称", Width: 30},
			{Field: "FeederMrid", Title: "*系统馈线MRID", Width: 20},
			{Field: "FeederName", Title: "*系统馈线名称", Width: 30},
			{Field: "SuperiorUnitEquipId", Title: "上级单元设备MRID", Width: 20},
			{Field: "SuperiorUnitEquipName", Title: "上级单元设备名称", Width: 30},
			{Field: "PowerTransformerMrid", Title: "主站系统变压器MRID", Width: 20},
			{Field: "PowerTransformerName", Title: "*主站系统变压器名称", Width: 30},
			{Field: "EquipmentType", Title: "*设备类型", Width: 15},
			{Field: "EquipmentTypeAliasName", Title: "*设备类型别名", Width: 30},
			{Field: "PowerTransformerCapacity", Title: "变压器容量(kVA)", Width: 30},
		},
	}
	// 导出
	excelUtil := utils.NewExcelUtil(config)
	fileName := utils.ResolveExportFileName(context, "专变收资导入模板.xlsx", "PowerTransformerDataCollectionTemplate.xlsx")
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
			{Field: "SubregionMrid", Title: "系统子区域MRID", Width: 25},
			{Field: "SubregionName", Title: "系统子区域名称", Width: 25},
			{Field: "StationMrid", Title: "系统变电站MRID", Width: 20},
			{Field: "StationName", Title: "系统变电站名称", Width: 30},
			{Field: "FeederMrid", Title: "*系统馈线MRID", Width: 20},
			{Field: "FeederName", Title: "*系统馈线名称", Width: 30},
			{Field: "SuperiorUnitEquipId", Title: "上级单元设备MRID", Width: 20},
			{Field: "SuperiorUnitEquipName", Title: "上级单元设备名称", Width: 30},
			{Field: "PowerTransformerMrid", Title: "主站系统变压器MRID", Width: 20},
			{Field: "PowerTransformerName", Title: "*主站系统变压器名称", Width: 30},
			{Field: "EquipmentType", Title: "*设备类型", Width: 15},
			{Field: "EquipmentTypeAliasName", Title: "*设备类型别名", Width: 30},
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

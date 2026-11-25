package service

import (
	"sort"
	"strings"
)

/**
台区可控资源注册表（单一定义源）。

必要性：同一类资源的信息原本散落在 5 处（台账设备类型编码、实时功率遥测点、前端枚举别名、
手动下发展示顺序、中文展示名），新增一类资源（如油机）需要同时改 5 个 map/switch，
漏改不会编译报错，只会静默丢功能（如遥测采样被跳过、手动下发查不到设备）。
收敛为 courtsResourceSpecs 一张表后，新增资源只需追加一条 spec + 一个下发策略实现。

约定：
 1. 本文件只描述"资源是什么"（元信息），"怎么下发"由 courts_dispatch_strategy.go 的策略负责；
 2. 所有派生表都在 init 中按 spec 生成，禁止在其他文件再次字面量初始化。
*/

// courtsResourceSpec 单个可控资源的元信息
type courtsResourceSpec struct {
	// AreaType 可控区域类型（BalanceOutput.ControlAreaType 取值）
	AreaType string
	// DisplayName 中文展示名（前端卡片/控制记录/日志共用）
	DisplayName string
	// EquipmentType 云辅控台账设备类型编码
	// 必要性：查询台区设备清单（GetListByTypes）按该编码过滤
	EquipmentType string
	// PowerProp 实时功率遥测点后缀
	// 必要性：设备级分配、下发后遥测采样都按 t_dt_yc:<mrid>:<PowerProp> 取实时功率
	PowerProp string
	// Aliases 前端枚举别名（大写），解析入参时归一
	Aliases []string
	// DisplayOrder 前端设备清单的展示顺序（升序）
	DisplayOrder int
}

// courtsResourceSpecs 台区可控资源规格表
// 新增资源类型只需在此追加一条，派生表自动生效
var courtsResourceSpecs = []courtsResourceSpec{
	{
		AreaType:      courtsAreaStorage,
		DisplayName:   "储能",
		EquipmentType: "10014",
		PowerProp:     "TotW_SE",
		Aliases:       []string{"STORAGE", "ENERGYSTORAGE"},
		DisplayOrder:  10,
	},
	{
		AreaType:      courtsAreaPV,
		DisplayName:   "光伏",
		EquipmentType: "10012",
		PowerProp:     "TotW",
		Aliases:       []string{"PHOTOVOLTAIC", "SOLARPOWER"},
		DisplayOrder:  20,
	},
	{
		AreaType:      courtsAreaCharging,
		DisplayName:   "充电桩",
		EquipmentType: "10017",
		PowerProp:     "ChaW",
		Aliases:       []string{"CHARGING", "CHARGINGGUN"},
		DisplayOrder:  30,
	},
	{
		// 油机：台账模板尚未上线，编码/遥测点为临时约定，替换点见 courts_resource_diesel.go
		AreaType:      courtsAreaDiesel,
		DisplayName:   courtsDieselDisplayName,
		EquipmentType: courtsDieselTypeCodeTemp,
		PowerProp:     courtsDieselPowerPropTemp,
		Aliases:       []string{"DIESEL", "DIESELGENERATOR", "GENERATOR"},
		DisplayOrder:  40,
	},
}

// 以下派生表由 courtsResourceSpecs 生成，供各业务流程直接使用
var (
	// courtsEquipmentTypeLabel 设备类型 -> 云辅控台账设备类型编码
	courtsEquipmentTypeLabel = make(map[string]string, len(courtsResourceSpecs))
	// courtsDevicePowerProp 设备类型 -> 实时功率遥测点后缀
	courtsDevicePowerProp = make(map[string]string, len(courtsResourceSpecs))
	// courtsResourceDisplayName 设备类型 -> 中文展示名
	courtsResourceDisplayName = make(map[string]string, len(courtsResourceSpecs))
	// manualAreaTypeAlias 前端枚举别名（大写） -> 设备类型
	manualAreaTypeAlias = make(map[string]string, len(courtsResourceSpecs)*2)
	// manualControlAreaOrder 手动下发设备清单的类型展示顺序（按 DisplayOrder 升序）
	manualControlAreaOrder []string
)

func init() {
	specs := make([]courtsResourceSpec, len(courtsResourceSpecs))
	copy(specs, courtsResourceSpecs)
	sort.Slice(specs, func(i, j int) bool { return specs[i].DisplayOrder < specs[j].DisplayOrder })

	for _, spec := range specs {
		courtsEquipmentTypeLabel[spec.AreaType] = spec.EquipmentType
		courtsDevicePowerProp[spec.AreaType] = spec.PowerProp
		courtsResourceDisplayName[spec.AreaType] = spec.DisplayName
		manualControlAreaOrder = append(manualControlAreaOrder, spec.AreaType)
		for _, alias := range spec.Aliases {
			manualAreaTypeAlias[strings.ToUpper(strings.TrimSpace(alias))] = spec.AreaType
		}
	}
}

// ===== 资源启用开关 =====

// courtsDieselEnabled 油机是否参与调管，默认启用（已确认允许远程调功率）
// 必要性：油机属发电设备，现场调试/检修期需要一键摘除，避免自动流程误动
var courtsDieselEnabled = true

// SetCourtsDieselEnabled 设置油机是否参与调管
func SetCourtsDieselEnabled(v bool) {
	courtsDieselEnabled = v
}

// GetCourtsDieselEnabled 获取油机是否参与调管
func GetCourtsDieselEnabled() bool {
	return courtsDieselEnabled
}

// courtsResourceEnabled 判定该资源类型本轮是否参与调管
// 说明：仅用于"自动生成输出/设备清单"的入口，人工显式下发不受此限制
func courtsResourceEnabled(areaType string) bool {
	if areaType == courtsAreaDiesel {
		return courtsDieselEnabled
	}
	return true
}

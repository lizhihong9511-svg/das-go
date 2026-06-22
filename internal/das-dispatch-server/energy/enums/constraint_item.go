package enums

// ConstraintItem 约束条件枚举
type ConstraintItem string

const (
	ConstraintPowerBalance       ConstraintItem = "POWER_BALANCE"         // 电力平衡
	ConstraintSocLimit           ConstraintItem = "SOC_LIMIT"             // SOC递推约束
	ConstraintSocSmooth          ConstraintItem = "SOC_SMOOTH"            // SOC平滑约束
	ConstraintLoadDown           ConstraintItem = "LOAD_DOWN"             // 优先降低可控负荷
	ConstraintBuyLimit           ConstraintItem = "BUY_LIMIT"             // 购电约束
	ConstraintChargeDischargeMutex ConstraintItem = "CHARGE_DISCHARGE_MUTEX" // 充放电互斥
	ConstraintChargeSmooth       ConstraintItem = "CHARGE_SMOOTH"         // 充电平滑约束
	ConstraintZqAdjustable       ConstraintItem = "ZQ_ADJUSTABLE"         // 沼气发电可调节约束
	ConstraintChargeFix          ConstraintItem = "CHARGE_FIX"            // 充电恒定约束
	ConstraintDisableZq          ConstraintItem = "DISABLE_ZQ"            // 禁止沼气发电
	ConstraintSellLimit          ConstraintItem = "SELL_LIMIT"            // 售电容量限制
	ConstraintBuySellMutex       ConstraintItem = "BUY_SELL_MUTEX"        // 售电和购电互斥
	ConstraintDisableDischarge   ConstraintItem = "DISABLE_DISCHARGE"     // 禁止储能放电
	ConstraintLayeredDispatch    ConstraintItem = "LAYERED_DISPATCH"      // 分层调度约束
)

var constraintItems = map[string]ConstraintItem{
	"POWER_BALANCE":          ConstraintPowerBalance,
	"SOC_LIMIT":              ConstraintSocLimit,
	"SOC_SMOOTH":             ConstraintSocSmooth,
	"LOAD_DOWN":              ConstraintLoadDown,
	"BUY_LIMIT":              ConstraintBuyLimit,
	"CHARGE_DISCHARGE_MUTEX": ConstraintChargeDischargeMutex,
	"CHARGE_SMOOTH":          ConstraintChargeSmooth,
	"ZQ_ADJUSTABLE":          ConstraintZqAdjustable,
	"CHARGE_FIX":             ConstraintChargeFix,
	"DISABLE_ZQ":             ConstraintDisableZq,
	"SELL_LIMIT":             ConstraintSellLimit,
	"BUY_SELL_MUTEX":         ConstraintBuySellMutex,
	"DISABLE_DISCHARGE":      ConstraintDisableDischarge,
	"LAYERED_DISPATCH":       ConstraintLayeredDispatch,
}

// GetConstraintItem 根据名称获取约束项
func GetConstraintItem(name string) (ConstraintItem, bool) {
	item, ok := constraintItems[name]
	return item, ok
}

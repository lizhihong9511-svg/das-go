package enums

// ObjectiveItem 优化目标枚举
type ObjectiveItem struct {
	Description string // 描述
	Resource    string // 资源类型
	Target      string // 目标方向
}

var (
	// MinPkk 最小化可控负荷
	MinPkk = ObjectiveItem{Description: "最小化可控负荷", Resource: "SWITCH", Target: "DOWN"}
	// MaxPkk 最大化可控负荷
	MaxPkk = ObjectiveItem{Description: "最大化可控负荷", Resource: "SWITCH", Target: "UP"}
	// MaxPv 最大化光伏放电
	MaxPv = ObjectiveItem{Description: "最大化光伏放电", Resource: "PHOTOVOLTAIC", Target: "UP"}
	// MinZq 最小化沼气放电
	MinZq = ObjectiveItem{Description: "最小化沼气放电", Resource: "BIOMASS", Target: "DOWN"}
	// MaxZq 最大化沼气放电
	MaxZq = ObjectiveItem{Description: "最大化沼气放电", Resource: "BIOMASS", Target: "UP"}
	// MinDischarge 最小化储能放电
	MinDischarge = ObjectiveItem{Description: "最小化储能放电", Resource: "STORAGE", Target: "DISCHARGE"}
	// MinBuy 最小化购电
	MinBuy = ObjectiveItem{Description: "最小化购电", Resource: "ELECTRICITY", Target: "DOWN"}
	// MaxSoc 最大化SOC
	MaxSoc = ObjectiveItem{Description: "最大化SOC", Resource: "STORAGE", Target: "CHARGE"}
	// MinSell 最大化售电（实际是最小化售电的反向表述，代码中含义为最小化售电）
	MinSell = ObjectiveItem{Description: "最大化售电", Resource: "ELECTRICITY", Target: "UP"}
)

var objectiveItemSet = []ObjectiveItem{
	MinPkk, MaxPkk, MaxPv, MinZq, MaxZq, MinDischarge, MinBuy, MaxSoc, MinSell,
}

// GetObjectiveItem 根据资源和目标查找对应的优化目标项
func GetObjectiveItem(resource, target string) *ObjectiveItem {
	for _, item := range objectiveItemSet {
		if item.Resource == resource && item.Target == target {
			return &item
		}
	}
	return nil
}

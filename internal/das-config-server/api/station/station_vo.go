package station

type StationPageVO struct {
	Mrid               string  `json:"mrid" gorm:"column:mrid"`                               // 唯一标志
	Name               string  `json:"name" gorm:"column:name"`                               // 名称
	AliasName          string  `json:"aliasName" gorm:"column:alias_name"`                    // 别名
	Description        string  `json:"description" gorm:"column:description"`                 // 描述
	PathName           string  `json:"pathName" gorm:"column:path_name"`                      // 路径名,由名称组成的全路径
	PathAliasName      string  `json:"pathAliasName" gorm:"column:path_alias_name"`           // 路径别名,由别名组成的全路径
	StationType        int32   `json:"stationType" gorm:"column:station_type"`                // 变电站类型
	StationTypeName    string  `json:"stationTypeName" gorm:"column:station_type_name"`       // 变电站类型名称
	SubregionMrid      string  `json:"subregionMrid" gorm:"column:subregion_mrid"`            // 所属的子区域
	SubregionName      string  `json:"subregionName" gorm:"column:subregion_name"`            // 所属的子区域名称
	VoltageLevel       int64   `json:"voltageLevel" gorm:"column:voltage_level"`              // 电压等级
	VoltageLevelName   string  `json:"voltageLevelName" gorm:"column:voltage_level_name"`     // 电压等级名称
	SystemType         int64   `json:"systemType" gorm:"column:system_type"`                  // 系统类型:0:云辅控;1:二次系统
	SystemTypeName     string  `json:"systemTypeName" gorm:"column:system_type_name"`         // 系统类型名称
	Capacity           float64 `json:"capacity" gorm:"column:capacity"`                       // 变电容量(兆伏安)
	MainPicture        string  `json:"mainPicture" gorm:"column:main_picture"`                // 主接线图名称
	SubregionChildName string  `json:"subregionChildName" gorm:"column:subregion_child_name"` // 供区名称
	SubregionChildMrid string  `json:"subregionChildMrid" gorm:"column:subregion_child_mrid"` // 供区mrid
}

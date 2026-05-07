package scada_api

import "git.utapp.cn/das-go/internal/das-config-server/api/equipment"

type YxPageVO struct {
	Mrid                 string                     `json:"mrid" form:"mrid"`
	Prefix               string                     `json:"prefix" form:"prefix"`
	Name                 string                     `json:"name" form:"name"`
	ModelIndex           int                        `json:"modelIndex" form:"modelIndex"`
	ProAttr              string                     `json:"proAttr" form:"proAttr"`
	ProAttrName          string                     `json:"proAttrName" form:"proAttrName"`
	Description          string                     `json:"description" form:"description"`
	StationMrid          string                     `json:"stationMrid" form:"stationMrid"`
	StationName          string                     `json:"stationName" form:"stationName"`
	StationDescription   string                     `json:"stationDescription" form:"stationDescription"`
	EquipmentMrid        string                     `json:"equipmentMrid" form:"equipmentMrid"`
	EquipmentName        string                     `json:"equipmentName" form:"equipmentName"`
	EquipmentPrefix      string                     `json:"equipmentPrefix" form:"equipmentPrefix"`
	EquipmentDescription string                     `json:"equipmentDescription" form:"equipmentDescription"`
	Type                 int                        `json:"type" form:"type"`
	ManualFlag           int                        `json:"manualFlag" form:"manualFlag"`
	ComplementFlag       int                        `json:"complementFlag" form:"complementFlag"`
	TwoBitsFlag          int                        `json:"twoBitsFlag" form:"twoBitsFlag"`
	ControlFlag          int                        `json:"controlFlag" form:"controlFlag"`
	NormalValue          int                        `json:"normalValue" form:"normalValue"`
	Glossary             string                     `json:"glossary" form:"glossary"`
	SoeRecordFlag        int                        `json:"soeRecordFlag" form:"soeRecordFlag"`
	DataSource           string                     `json:"dataSource" form:"dataSource"`
	StatisticsFlag       int                        `json:"statisticsFlag" form:"statisticsFlag"`
	Extend               string                     `json:"extend" form:"extend"`
	SourceType           int                        `json:"sourceType" form:"sourceType"`
	EquipmentPageVO      *equipment.EquipmentPageVO `json:"equipmentPageVO" form:"equipmentPageVO" gorm:"-"`
}

type YcPageVO struct {
	Mrid                 string                     `json:"mrid"`                 // 唯一标识
	Prefix               string                     `json:"prefix"`               // 前缀
	Name                 string                     `json:"name"`                 // 点名
	ModelIndex           int                        `json:"modelIndex"`           // 顺序
	ProAttr              string                     `json:"proAttr"`              // 对应属性名
	ProAttrName          string                     `json:"proAttrName"`          // 对应属性名文本
	Description          string                     `json:"description"`          // 点描述
	StationMrid          string                     `json:"stationMrid"`          // 所属厂站号
	StationDescription   string                     `json:"stationDescription"`   // 所属厂站
	EquipmentMrid        string                     `json:"equipmentMrid"`        // 关联设备
	EquipmentName        string                     `json:"equipmentName"`        // 所属设备名称
	EquipmentPrefix      string                     `json:"equipmentPrefix"`      // 所属设备描述
	EquipmentDescription string                     `json:"equipmentDescription"` // 所属设备描述
	Type                 int                        `json:"type"`                 // 遥测类型,默认为0
	Unit                 int                        `json:"unit"`                 // 量程单位编号,默认为0
	UnitText             string                     `json:"unitText"`             // 单位
	Modulus              float64                    `json:"modulus"`              // 工程值转换系数,默认为1
	Offset               float64                    `json:"offset"`               // 工程值偏移量,默认为0
	AbsoluteFlag         int                        `json:"absoluteFlag"`         // 绝对值标识;是否取绝对值,0表示不取,1表示取,默认0
	Accuracy             int                        `json:"accuracy"`             // 小数位数,默认为2
	ManualFlag           int                        `json:"manualFlag"`           // 人工置数标志,默认为1
	ControlFlag          int                        `json:"controlFlag"`          // 是否控制点标志,默认为0
	MaxEnginerrunit      float64                    `json:"maxEnginerrunit"`      // 最大工程值
	MinEngineerunit      float64                    `json:"minEngineerunit"`      // 最小工程值
	DataSource           string                     `json:"dataSource"`           // 点值来源
	DacDband             float64                    `json:"dacDband"`             // 模拟量死区
	SavePeriod           int                        `json:"savePeriod"`           // 存盘间隔,间隔为0,表示不存盘,单位为分钟,默认0
	StatisticsFlag       int                        `json:"statisticsFlag"`       // 日统计存储标志
	Extend               string                     `json:"extend"`               // 扩展
	SourceType           int                        `json:"sourceType"`           // 来源类型:0采集;1非采集
	EquipmentPageVO      *equipment.EquipmentPageVO `json:"equipmentPageVO" form:"equipmentPageVO" gorm:"-"`
	FirstTag             string                     `json:"firstTag"`  // 一级标签
	SecondTag            string                     `json:"secondTag"` // 二级标签
}

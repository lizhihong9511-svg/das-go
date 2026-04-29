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

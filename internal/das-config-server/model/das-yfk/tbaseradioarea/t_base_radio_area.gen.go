package tbaseradioarea

import (
	"database/sql"
)

const TableNameTBaseRadioArea = "t_base_radio_area"

const (
	ColMrid              = "mrid"
	ColName              = "name"
	ColAliasName         = "alias_name"
	ColDescription       = "description"
	ColPrefix            = "prefix"
	ColStationMrid       = "station_mrid"
	ColFeederMrid        = "feeder_mrid"
	ColPowerAreaMrid     = "power_area_mrid"
	ColPowerGridMrid     = "power_grid_mrid"
	ColPowerGridUnitMrid = "power_grid_unit_mrid"
	ColArea              = "area"
	ColGraphMain         = "graph_main"
	ColGraphGf           = "graph_gf"
	ColGraphCn           = "graph_cn"
	ColGraphZq           = "graph_zq"
	ColGraphCd           = "graph_cd"
	ColGraphFh           = "graph_fh"
	ColRegionMrid        = "region_mrid"
	ColSubregionMrid     = "subregion_mrid"
	ColType              = "type"
	ColObjectCase        = "object_case"
	ColObjectCaseFlag    = "object_case_flag"
)

// TBaseRadioArea 供电台区表
type TBaseRadioArea struct {
	// 唯一标识
	Mrid string `gorm:"column:mrid;primaryKey;autoIncrement:false;comment:唯一标识" json:"mrid" valid:"mrid"`

	// 名称
	Name string `gorm:"column:name;not null;comment:名称" json:"name" valid:"name"`

	// 别名
	AliasName sql.NullString `gorm:"column:alias_name;comment:别名" json:"aliasName" valid:"aliasName"`

	// 描述
	Description sql.NullString `gorm:"column:description;comment:描述" json:"description" valid:"description"`

	// 前缀
	Prefix sql.NullString `gorm:"column:prefix;comment:前缀" json:"prefix" valid:"prefix"`

	// 所属厂站t_base_station(mrid)
	StationMrid sql.NullString `gorm:"column:station_mrid;comment:所属厂站t_base_station(mrid)" json:"stationMrid" valid:"stationMrid"`

	// 所属馈线t_base_feeder(mrid)
	FeederMrid sql.NullString `gorm:"column:feeder_mrid;comment:所属馈线t_base_feeder(mrid)" json:"feederMrid" valid:"feederMrid"`

	// 所属供区t_base_power_area(mrid)
	PowerAreaMrid sql.NullString `gorm:"column:power_area_mrid;comment:所属供区t_base_power_area(mrid)" json:"powerAreaMrid" valid:"powerAreaMrid"`

	// 所属网格t_base_power_grid(mrid)
	PowerGridMrid sql.NullString `gorm:"column:power_grid_mrid;comment:所属网格t_base_power_grid(mrid)" json:"powerGridMrid" valid:"powerGridMrid"`

	// 所属网格单元t_base_power_grid_unit(mrid)
	PowerGridUnitMrid sql.NullString `gorm:"column:power_grid_unit_mrid;comment:所属网格单元t_base_power_grid_unit(mrid)" json:"powerGridUnitMrid" valid:"powerGridUnitMrid"`

	// 供电范围(平方公里)
	Area sql.NullFloat64 `gorm:"column:area;comment:供电范围(平方公里)" json:"area" valid:"area"`

	// 台区总览图
	GraphMain sql.NullString `gorm:"column:graph_main;comment:台区总览图" json:"graphMain" valid:"graphMain"`

	// 光伏图
	GraphGf sql.NullString `gorm:"column:graph_gf;comment:光伏图" json:"graphGf" valid:"graphGf"`

	// 储能图
	GraphCn sql.NullString `gorm:"column:graph_cn;comment:储能图" json:"graphCn" valid:"graphCn"`

	// 沼气图
	GraphZq sql.NullString `gorm:"column:graph_zq;comment:沼气图" json:"graphZq" valid:"graphZq"`

	// 充电桩图
	GraphCd sql.NullString `gorm:"column:graph_cd;comment:充电桩图" json:"graphCd" valid:"graphCd"`

	// 常规负荷图
	GraphFh sql.NullString `gorm:"column:graph_fh;comment:常规负荷图" json:"graphFh" valid:"graphFh"`

	// 所属区域
	RegionMrid sql.NullString `gorm:"column:region_mrid;comment:所属区域" json:"regionMrid" valid:"regionMrid"`

	// 所属子区域
	SubregionMrid sql.NullString `gorm:"column:subregion_mrid;comment:所属子区域" json:"subregionMrid" valid:"subregionMrid"`

	// 类型
	Type sql.NullInt32 `gorm:"column:type;comment:类型" json:"type" valid:"type"`

	// 模型实例
	ObjectCase sql.NullString `gorm:"column:object_case;comment:模型实例" json:"objectCase" valid:"objectCase"`

	// 模型模板变化标识
	ObjectCaseFlag sql.NullInt32 `gorm:"column:object_case_flag;comment:模型模板变化标识" json:"objectCaseFlag" valid:"objectCaseFlag"`
}

// TableName TBaseRadioArea's table name
func (*TBaseRadioArea) TableName() string {
	return TableNameTBaseRadioArea
}

package subregion

import "git.utapp.cn/das-go/internal/das-config-server/common"

type SubregionVO struct {
	// 唯一标识
	// Required: true
	Mrid string `gorm:"column:mrid;primaryKey;autoIncrement:false;comment:唯一标识" json:"mrid" valid:"mrid"`
	// 名称
	// Required: true
	Name string `gorm:"column:name;not null;index:INDEX33580746,priority:1;comment:名称" json:"name" valid:"name"`
	// 别名
	AliasName string `gorm:"column:alias_name;comment:别名" json:"aliasName" valid:"aliasName"`
	// 描述
	// Required: true
	Description string `gorm:"column:description;not null;comment:描述" json:"description" valid:"description"`
	// 路径名,由名称组成的全路径
	PathName string `gorm:"column:path_name;comment:路径名,由名称组成的全路径" json:"pathName" valid:"pathName"`
	// 路径别名,由别名组成的全路径
	PathAliasName string `gorm:"column:path_alias_name;comment:路径别名,由别名组成的全路径" json:"pathAliasName" valid:"pathAliasName"`
	// 所属的地理区域
	// Required: true
	RegionMrid string `gorm:"column:region_mrid;not null;comment:所属的地理区域" json:"regionMrid" valid:"regionMrid"`
	// 子区域图
	GraphMain string `gorm:"column:graph_main;comment:子区域图" json:"graphMain" valid:"graphMain"`
	// 模型实例
	ObjectCase string `gorm:"column:object_case;comment:模型实例" json:"objectCase" valid:"objectCase"`
	// 区域类型 t_base_subregion_type)
	Type int64 `gorm:"column:type;comment:区域类型 t_base_subregion_type)" json:"type" valid:"type"`
	// 模型模板变化标识
	ObjectCaseFlag int64 `gorm:"column:object_case_flag;comment:模型模板变化标识" json:"objectCaseFlag" valid:"objectCaseFlag"`
	// 维度
	Latitude float64 `gorm:"column:latitude;comment:维度" json:"latitude" valid:"latitude"`
	// 经度
	Longitude float64 `gorm:"column:longitude;comment:经度" json:"longitude" valid:"longitude"`
	// 父节点
	ParentMrid string `gorm:"column:parent_mrid;comment:父节点" json:"parentMrid" valid:"parentMrid"`
	// 附图
	GraphContact string `gorm:"column:graph_contact;comment:附图" json:"graphContact" valid:"graphContact"`
	// 所属区域名称（关联查询）
	RegionName string `gorm:"column:region_name" json:"regionName"`
}

type BaseDataTreeNode struct {
	Children []*BaseDataTreeNode `json:"children"`

	Mrid string `json:"mrid"` // 节点id

	ParentMrid string `json:"parentMrid"` // 父节点id

	Name string `json:"name"` // 名称

	Type string `json:"type"` // 类型

	SubregionMrid string `json:"subregionMrid"` // 子区域mrid

	FeederMrid string `json:"feederMrid"` // 馈线mrid

	StationMrid string `json:"stationMrid"` // 厂站mrid

	PowerAreaMrid string `json:"powerAreaMrid"` // 供区mrid

	RadioAreaMrid string `json:"radioAreaMrid"` // 台区mrid

	GraphId string `json:"graphId"` // 接线图id

}

type BaseMonitorTreeNode struct {
	Children []*BaseMonitorTreeNode `json:"children"` // 子节点

	Mrid string `json:"mrid"` // 节点id

	ParentMrid string `json:"parentMrid"` // 父节点id

	Name string `json:"name"` // 名称

	Type string `json:"type"` // 类型

	GraphId string `json:"graphId"` // 接线图id

	GraphContact string `json:"graphContact"` // 联络图

	ActiveBalanceGraph string `json:"activeBalanceGraph"` // 主动平衡图
}

type SubregionChildVo struct {
	// 唯一标识
	Mrid string `json:"mrid"`
	// 名称
	Name string `json:"name"`
	// 别名
	AliasName string `json:"aliasName"`
	// 描述
	Description string `json:"description"`
	// 路径名,由名称组成的全路径
	PathName string `json:"pathName"`
	// 路径别名,由别名组成的全路径
	PathAliasName string `json:"pathAliasName"`
	// 所属区域（mrid）
	RegionMrid string `json:"regionMrid"`
	// 子区域图
	GraphMain string `json:"graphMain"`
	// 经度
	Longitude float64 `json:"longitude"`
	// 纬度
	Latitude float64 `json:"latitude"`
	// 类型
	Type int `json:"type"`
	// 模型实例
	ObjectCase string `json:"objectCase"`
	// 模型模板变化标识
	ObjectCaseFlag int `json:"objectCaseFlag"`
	// 父区域mrid
	ParentMrid string `json:"parentMrid"`
	// 联络图
	GraphContact string `json:"graphContact"`
	// 子区域对象列表
	Children []*SubregionChildVo `json:"children"`
}

type SubregionTypeVO struct {
	Id            int32  `json:"id" form:"id"`                       // ID
	Name          string `json:"name" form:"name"`                   // 名称
	AliasName     string `json:"aliasName" form:"aliasName"`         // 别名
	Description   string `json:"description" form:"description"`     // 描述
	PathName      string `json:"pathName" form:"pathName"`           // 路径名称
	PathAliasName string `json:"pathAliasName" form:"pathAliasName"` // 路径别名
	common.XmlTypeDto
}

type RouteVo struct {
	FeederMrid        string `json:"feederMrid" form:"feederMrid"`               // 馈线mrid
	FeederName        string `json:"feederName" form:"feederName"`               // 馈线名称
	ChildMrid         string `json:"childMrid" form:"childMrid"`                 // 供区mrid
	ChildName         string `json:"childName" form:"childName"`                 // 供区名称
	SubregionAreaMrid string `json:"subregionAreaMrid" form:"subregionAreaMrid"` // 子区域mrid
	SubregionAreaName string `json:"subregionAreaName" form:"subregionAreaName"` // 子区域名称
	RegionMrid        string `json:"regionMrid" form:"regionMrid"`               // 区域mrid
	RegionName        string `json:"regionName" form:"regionName"`               // 区域名称
	RadioAreaMrid     string `json:"radioAreaMrid" form:"radioAreaMrid"`         // 台区mrid
	RadioAreaName     string `json:"radioAreaName" form:"radioAreaName"`         // 台区名称
	PowerAreaMrid     string `json:"powerAreaMrid" form:"powerAreaMrid"`         // 微网mrid
	PowerAreaName     string `json:"powerAreaName" form:"powerAreaName"`         // 微网名称
	UserMrid          string `json:"userMrid" form:"userMrid"`                   // 用户mrid
	UserName          string `json:"userName" form:"userName"`                   // 用户名称
	StationMrid       string `json:"stationMrid" form:"stationMrid"`             // 厂站mrid
	StationName       string `json:"stationName" form:"stationName"`             // 厂站名称
}

type EquipmentRouteVO struct {
	FeederMrid    string `json:"feederMrid" form:"feederMrid"`       // 馈线mrid
	FeederName    string `json:"feederName" form:"feederName"`       // 馈线名称
	StationMrid   string `json:"stationMrid" form:"stationMrid"`     // 厂站mrid
	StationName   string `json:"stationName" form:"stationName"`     // 厂站名称
	ChildMrid     string `json:"childMrid" form:"childMrid"`         // 供区mrid
	ChildName     string `json:"childName" form:"childName"`         // 供区名称
	SubregionMrid string `json:"subregionMrid" form:"subregionMrid"` // 子区域mrid
	SubregionName string `json:"subregionName" form:"subregionName"` // 子区域名称
	RegionMrid    string `json:"regionMrid" form:"regionMrid"`       // 区域mrid
	RegionName    string `json:"regionName" form:"regionName"`       // 区域名称
	RadioAreaMrid string `json:"radioAreaMrid" form:"radioAreaMrid"` // 台区mrid
	RadioAreaName string `json:"radioAreaName" form:"radioAreaName"` // 台区名称
	UserMrid      string `json:"userMrid" form:"userMrid"`           // 用户mrid
	UserName      string `json:"userName" form:"userName"`           // 用户名称
	EquipmentMrid string `json:"equipmentMrid" form:"equipmentMrid"` // 设备mrid
	EquipmentName string `json:"equipmentName" form:"equipmentName"` // 设备名称
}

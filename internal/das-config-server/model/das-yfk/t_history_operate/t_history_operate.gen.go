package t_history_operate

const TableNameTHistoryOperate = "t_history_operate"

const (
	ColId                  = "id"
	ColMrid                = "mrid"
	ColName                = "name"
	ColType                = "type"
	ColTypeText            = "type_text"
	ColSmallType           = "small_type"
	ColValue               = "value"
	ColSmallTypeText       = "small_type_text"
	ColResult              = "result"
	ColParams              = "params"
	ColReason              = "reason"
	ColOperator            = "operator"
	ColTime                = "time"
	ColContent             = "content"
	ColEquipmentMrid       = "equipment_mrid"
	ColSubregionMrid       = "subregion_mrid"
	ColStationMrid         = "station_mrid"
	ColFeederMrid          = "feeder_mrid"
	ColPowerAreaMrid       = "power_area_mrid"
	ColRadioAreaMrid       = "radio_area_mrid"
	ColElectricityUserMrid = "electricity_user_mrid"
	ColGraphId             = "graph_id"
	ColGraphName           = "graph_name"
	ColEquipmentType       = "equipment_type"
	ColEquipmentSmallType  = "equipment_small_type"
)

// THistoryOperate mapped from table <t_history_operate>
type THistoryOperate struct {
	// 记录ID
	// Required: true
	Id int64 `gorm:"column:id;primaryKey;autoIncrement:false;type:bigint unsigned;not null;comment:记录ID" json:"id" valid:"id"`
	// 遥控点标识
	Mrid string `gorm:"column:mrid;size:255;type:varchar(255);comment:遥控点标识" json:"mrid" valid:"mrid"`
	// 遥控点名称
	Name string `gorm:"column:name;size:255;type:varchar(255);comment:遥控点名称" json:"name" valid:"name"`
	// 操作类型: 0遥控取消,1选控预置,2选控执行,3直控预置,4直控执行,5取消人工置数,6人工置数,7取消挂牌,8挂牌,9遥信封锁、10解除遥信封锁、11临时跳接、12解除临时跳接
	Type int `gorm:"column:type;type:int;comment:操作类型: 0遥控取消,1选控预置,2选控执行,3直控预置,4直控执行,5取消人工置数,6人工置数,7取消挂牌,8挂牌,9遥信封锁、10解除遥信封锁、11临时跳接、12解除临时跳接" json:"type" valid:"type"`
	// 操作大类文本值
	TypeText string `gorm:"column:type_text;size:255;type:varchar(255);comment:操作大类文本值" json:"typeText" valid:"typeText"`
	// 操作小类
	SmallType string `gorm:"column:small_type;size:255;type:varchar(255);comment:操作小类" json:"smallType" valid:"smallType"`
	// 动作/值
	Value string `gorm:"column:value;size:255;type:varchar(255);comment:动作/值" json:"value" valid:"value"`
	// 操作小类文本值
	SmallTypeText string `gorm:"column:small_type_text;size:255;type:varchar(255);comment:操作小类文本值" json:"smallTypeText" valid:"smallTypeText"`
	// 操作结果: -1请求,0失败,1成功,2超时
	Result int `gorm:"column:result;type:int;comment:操作结果: -1请求,0失败,1成功,2超时" json:"result" valid:"result"`
	// 参数
	Params string `gorm:"column:params;type:text;comment:参数" json:"params" valid:"params"`
	// 操作理由
	Reason string `gorm:"column:reason;size:255;type:varchar(255);comment:操作理由" json:"reason" valid:"reason"`
	// 操作人
	Operator string `gorm:"column:operator;size:255;type:varchar(255);comment:操作人" json:"operator" valid:"operator"`
	// 确认时间
	Time int64 `gorm:"column:time;type:bigint;comment:确认时间" json:"time" valid:"time"`
	// 操作内容
	Content string `gorm:"column:content;type:text;comment:操作内容" json:"content" valid:"content"`
	// 设备
	EquipmentMrid string `gorm:"column:equipment_mrid;size:255;type:varchar(255);comment:设备" json:"equipmentMrid" valid:"equipmentMrid"`
	// 所属子区域
	SubregionMrid string `gorm:"column:subregion_mrid;size:255;type:varchar(255);comment:所属子区域" json:"subregionMrid" valid:"subregionMrid"`
	// 所属厂站
	StationMrid string `gorm:"column:station_mrid;size:255;type:varchar(255);comment:所属厂站" json:"stationMrid" valid:"stationMrid"`
	// 所属馈线
	FeederMrid string `gorm:"column:feeder_mrid;size:255;type:varchar(255);comment:所属馈线" json:"feederMrid" valid:"feederMrid"`
	// 所属供区
	PowerAreaMrid string `gorm:"column:power_area_mrid;size:255;type:varchar(255);comment:所属供区" json:"powerAreaMrid" valid:"powerAreaMrid"`
	// 所属台区
	RadioAreaMrid string `gorm:"column:radio_area_mrid;size:255;type:varchar(255);comment:所属台区" json:"radioAreaMrid" valid:"radioAreaMrid"`
	// 所属用户
	ElectricityUserMrid string `gorm:"column:electricity_user_mrid;size:255;type:varchar(255);comment:所属用户" json:"electricityUserMrid" valid:"electricityUserMrid"`
	// 图id
	GraphId string `gorm:"column:graph_id;size:255;type:varchar(255);comment:图id" json:"graphId" valid:"graphId"`
	// 图名称
	GraphName string `gorm:"column:graph_name;size:255;type:varchar(255);comment:图名称" json:"graphName" valid:"graphName"`
	// 设备类型
	EquipmentType int `gorm:"column:equipment_type;type:int;comment:设备类型" json:"equipmentType" valid:"equipmentType"`
	// 设备小类
	EquipmentSmallType int `gorm:"column:equipment_small_type;type:int;comment:设备小类" json:"equipmentSmallType" valid:"equipmentSmallType"`
}

// TableName THistoryOperate's table name
func (*THistoryOperate) TableName() string {
	return TableNameTHistoryOperate
}

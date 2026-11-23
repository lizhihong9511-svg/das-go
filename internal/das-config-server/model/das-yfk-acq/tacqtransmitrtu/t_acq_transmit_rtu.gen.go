package tacqtransmitrtu

const TableNameTAcqTransmitRtu = "t_transmit_rtu"

const (
	ColMrid        = "mrid"
	ColName        = "name"
	ColDescription = "description"
	ColAddr        = "addr"
	ColYxCounts    = "yx_counts"
	ColYcCounts    = "yc_counts"
	ColYkCounts    = "yk_counts"
	ColDdCounts    = "dd_counts"
	ColSetCounts   = "set_counts"
	ColFwCounts    = "fw_counts"
	ColMaster      = "master"
	ColExtend      = "extend"
)

// TAcqTransmitRtu mapped from table <t_transmit_rtu>
type TAcqTransmitRtu struct {

	// 唯一编号
	// Required: true
	Mrid string `gorm:"column:mrid;primaryKey;autoIncrement:false;size:255;type:varchar(255);comment:唯一编号" json:"mrid" valid:"mrid"`
	// 节点名
	// Required: true
	Name string `gorm:"column:name;not null;size:128;type:varchar(128);comment:RTU名称" json:"name" valid:"name"`
	// RTU描述
	Description *string `gorm:"column:description;size:255;type:varchar(255);comment:RTU描述" json:"description" valid:"description"`
	// RTU地址
	Addr *int32 `gorm:"column:addr;type:INT;comment:RTU地址" json:"addr" valid:"addr"`
	// 遥信个数
	YxCounts *int32 `gorm:"column:yx_counts;type:INT;comment:遥信个数" json:"yxCounts" valid:"yxCounts"`
	// 遥测个数
	YcCounts *int32 `gorm:"column:yc_counts;type:INT;comment:遥测个数" json:"ycCounts" valid:"ycCounts"`
	// 遥控个数
	YkCounts *int32 `gorm:"column:yk_counts;type:INT;comment:遥控个数" json:"ykCounts" valid:"ykCounts"`
	// 电度个数
	DdCounts *int32 `gorm:"column:dd_counts;type:INT;comment:电度个数" json:"ddCounts" valid:"ddCounts"`
	// 设置点个数
	SetCounts *int32 `gorm:"column:set_counts;type:INT;comment:设置点个数" json:"setCounts" valid:"setCounts"`
	// 防误点个数
	FwCounts *int32 `gorm:"column:fw_counts;type:INT;comment:防误点个数" json:"fwCounts" valid:"fwCounts"`
	// 主通道
	Master *string `gorm:"column:master;size:255;type:varchar(255);comment:通道" json:"master" valid:"master"`
	// 扩展字段
	Extend *string `gorm:"column:extend;type:text;comment:扩展字段" json:"extend" valid:"extend"`
}

// TableName TacqNode's table name
func (*TAcqTransmitRtu) TableName() string {
	return TableNameTAcqTransmitRtu
}

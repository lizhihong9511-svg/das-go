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
	Mrid string `gorm:"column:mrid;primaryKey;autoIncrement:false;comment:唯一编号" json:"mrid" valid:"mrid"`

	// 节点名
	// Required: true
	Name string `gorm:"column:name;not null;comment:RTU名称" json:"name" valid:"name"`

	// 节点IP地址
	Description *string `gorm:"column:description;comment:RTU描述" json:"description" valid:"description"`

	Addr      *int `gorm:"column:addr;comment:RTU地址" json:"addr" valid:"addr"`
	YxCounts  *int `gorm:"column:yx_counts;comment:遥信个数" json:"yxCounts" valid:"yxCounts"`
	YcCounts  *int `gorm:"column:yc_counts;comment:遥测个数" json:"ycCounts" valid:"ycCounts"`
	YkCounts  *int `gorm:"column:yk_counts;comment:遥控个数" json:"ykCounts" valid:"ykCounts"`
	DdCounts  *int `gorm:"column:dd_counts;comment:电度个数" json:"ddCounts" valid:"ddCounts"`
	SetCounts *int `gorm:"column:set_counts;comment:设置点个数" json:"setCounts" valid:"setCounts"`
	FwCounts  *int `gorm:"column:fw_counts;comment:防误点个数" json:"fwCounts" valid:"fwCounts"`

	Master *string `gorm:"column:master;comment:通道" json:"master" valid:"master"`
	Extend *string `gorm:"column:extend;comment:扩展字段" json:"extend" valid:"extend"`
}

// TableName TacqNode's table name
func (*TAcqTransmitRtu) TableName() string {
	return TableNameTAcqTransmitRtu
}

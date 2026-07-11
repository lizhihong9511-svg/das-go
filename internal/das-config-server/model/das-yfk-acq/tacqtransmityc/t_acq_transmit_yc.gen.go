package tacqtransmityc

const TableNameTAcqTransmitYc = "t_transmit_yc"

const (
	ColMrid        = "mrid"
	ColName        = "name"
	ColDescription = "description"
)

// TAcqTransmitYc mapped from table <t_transmit_yc>
type TAcqTransmitYc struct {

	// 唯一编号
	// Required: true
	Mrid    string `gorm:"column:mrid;primaryKey;autoIncrement:false;comment:唯一编号" json:"mrid" valid:"mrid"`
	RtuMrid string `gorm:"column:rtu_mrid;comment:RTU唯一编号" json:"rtuMrid" valid:"rtuMrid"`
	PointNo int    `gorm:"column:point_no;comment:点序号" json:"pointNo" valid:"pointNo"`
}

// TableName TacqNode's table name
func (*TAcqTransmitYc) TableName() string {
	return TableNameTAcqTransmitYc
}

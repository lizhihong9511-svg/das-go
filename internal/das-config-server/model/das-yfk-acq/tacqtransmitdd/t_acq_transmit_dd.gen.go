package tacqtransmitdd

const TableNameTAcqTransmitDd = "t_transmit_dd"

const (
	ColMrid        = "mrid"
	ColName        = "name"
	ColDescription = "description"
)

// TAcqTransmitDd mapped from table <t_transmit_dd>
type TAcqTransmitDd struct {

	// 唯一编号
	// Required: true
	Mrid    string `gorm:"column:mrid;primaryKey;autoIncrement:false;comment:唯一编号" json:"mrid" valid:"mrid"`
	RtuMrid string `gorm:"column:rtu_mrid;comment:RTU唯一编号" json:"rtuMrid" valid:"rtuMrid"`
	PointNo int    `gorm:"column:point_no;comment:点序号" json:"pointNo" valid:"pointNo"`
}

// TableName TacqNode's table name
func (*TAcqTransmitDd) TableName() string {
	return TableNameTAcqTransmitDd
}

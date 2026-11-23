package tacqtransmitset

const TableNameTAcqTransmitSet = "t_transmit_set"

const (
	ColMrid        = "mrid"
	ColName        = "name"
	ColDescription = "description"
)

// TAcqTransmitSet mapped from table <t_transmit_set>
type TAcqTransmitSet struct {

	// 唯一编号
	// Required: true
	Mrid string `gorm:"column:mrid;primaryKey;autoIncrement:false;size:255;type:varchar(255);comment:唯一编号" json:"mrid" valid:"mrid"`
	// RTU唯一编号
	RtuMrid string `gorm:"column:rtu_mrid;not null;size:255;type:varchar(255);comment:RTU唯一编号" json:"rtuMrid" valid:"rtuMrid"`
	// 点序号
	PointNo int32 `gorm:"column:point_no;not null;type:INT;comment:点序号" json:"pointNo" valid:"pointNo"`
}

// TableName TacqNode's table name
func (*TAcqTransmitSet) TableName() string {
	return TableNameTAcqTransmitSet
}

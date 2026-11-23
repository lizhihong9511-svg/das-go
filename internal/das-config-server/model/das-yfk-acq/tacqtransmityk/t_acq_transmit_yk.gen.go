package tacqtransmityk

const TableNameTAcqTransmitYk = "t_transmit_yk"

const (
	ColMrid        = "mrid"
	ColName        = "name"
	ColDescription = "description"
)

// TAcqTransmitYk mapped from table <t_transmit_yk>
type TAcqTransmitYk struct {

	// 唯一编号
	// Required: true
	Mrid string `gorm:"column:mrid;primaryKey;autoIncrement:false;size:255;type:varchar(255);comment:唯一编号" json:"mrid" valid:"mrid"`
	// RTU唯一编号
	RtuMrid string `gorm:"column:rtu_mrid;not null;size:255;type:varchar(255);comment:RTU唯一编号" json:"rtuMrid" valid:"rtuMrid"`
	// 点序号
	PointNo int32 `gorm:"column:point_no;not null;type:INT;comment:点序号" json:"pointNo" valid:"pointNo"`
}

// TableName TacqNode's table name
func (*TAcqTransmitYk) TableName() string {
	return TableNameTAcqTransmitYk
}

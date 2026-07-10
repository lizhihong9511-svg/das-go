package tacqtransmitchannel

const TableNameTTransmitCch = "t_transmit_cch"

const (
	ColMrid          = "mrid"
	ColName          = "name"
	ColDescription   = "description"
	ColType          = "type"
	ColNodeMrid      = "node_mrid"
	ColLocalIp       = "local_ip"
	ColLocalPort     = "local_port"
	ColRemoteIp      = "remote_ip"
	ColRemotePort    = "remote_port"
	ColComParam      = "com_param"
	ColProtocolId    = "protocol_id"
	ColProtocolParam = "protocol_param"
	ColUseFlag       = "use_flag"
	ColExtend        = "extend"
)

// TTransmitCch mapped from table <t_transmit_cch>
type TTransmitCch struct {

	// 唯一编号
	// Required: true
	Mrid string `gorm:"column:mrid;primaryKey;comment:唯一编号" json:"mrid" valid:"mrid"`
	// 名称
	// Required: true
	Name          string  `gorm:"column:name;not null;comment:名称" json:"name" valid:"name"`
	Description   string  `gorm:"column:description;comment:描述" json:"description" valid:"description"`
	Type          int     `gorm:"column:type;comment:通道类型：0-TCP客户端；1-TCP服务端；2-UDP；3-串口；4-SDK" json:"type" valid:"type"`
	NodeMrid      string  `gorm:"column:node_mrid;comment:所属采集节点" json:"nodeMrid" valid:"nodeMrid"`
	LocalIp       *string `gorm:"column:local_ip;comment:本机IP,通道类型为2时才配置" json:"localIp" valid:"localIp"`
	LocalPort     *int    `gorm:"column:local_port;comment:本机监听端口,通道类型为0,2时才配置" json:"localPort" valid:"localPort"`
	RemoteIp      *string `gorm:"column:remote_ip;comment:远端设备IP,通道类型为1,2时才配置" json:"remoteIp" valid:"remoteIp"`
	RemotePort    *int    `gorm:"column:remote_port;comment:远端设备端口,通道类型为1,2时才配置" json:"remotePort" valid:"remotePort"`
	ComParam      *string `gorm:"column:com_param;comment:串口参数,当通道类型为:3时才有参数,为Json格式数据" json:"comParam" valid:"comParam"`
	ProtocolId    int     `gorm:"column:protocol_id;comment:规约ID" json:"protocolId" valid:"protocolId"`
	ProtocolParam string  `gorm:"column:protocol_param;comment:通道规约参数,Json字符串" json:"protocolParam" valid:"protocolParam"`
	UseFlag       int     `gorm:"column:use_flag;comment:启用标志：0-不启用；1-启用" json:"useFlag" valid:"useFlag"`
	Extend        string  `gorm:"column:extend;comment:扩展预留" json:"extend" valid:"extend"`
}

// TableName TacqNode's table name
func (*TTransmitCch) TableName() string {
	return TableNameTTransmitCch
}

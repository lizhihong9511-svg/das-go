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
	Mrid string `gorm:"column:mrid;primaryKey;autoIncrement:false;size:255;type:varchar(255);comment:唯一编号" json:"mrid" valid:"mrid"`
	// 名称
	// Required: true
	Name string `gorm:"column:name;not null;size:128;type:varchar(128);comment:名称" json:"name" valid:"name"`
	// 描述
	Description string `gorm:"column:description;size:255;type:varchar(255);comment:描述" json:"description" valid:"description"`
	// 通道类型：0-TCP客户端；1-TCP服务端；2-UDP；3-串口；4-SDK
	Type int32 `gorm:"column:type;type:INT;comment:通道类型：0-TCP客户端；1-TCP服务端；2-UDP；3-串口；4-SDK" json:"type" valid:"type"`
	// 所属采集节点
	NodeMrid string `gorm:"column:node_mrid;size:255;type:varchar(255);comment:所属采集节点" json:"nodeMrid" valid:"nodeMrid"`
	// 本机IP,通道类型为2时才配置
	LocalIp *string `gorm:"column:local_ip;size:64;type:varchar(64);comment:本机IP,通道类型为2时才配置" json:"localIp" valid:"localIp"`
	// 本机监听端口,通道类型为0,2时才配置
	LocalPort *int32 `gorm:"column:local_port;type:INT;comment:本机监听端口,通道类型为0,2时才配置" json:"localPort" valid:"localPort"`
	// 远端设备IP,通道类型为1,2时才配置
	RemoteIp *string `gorm:"column:remote_ip;size:64;type:varchar(64);comment:远端设备IP,通道类型为1,2时才配置" json:"remoteIp" valid:"remoteIp"`
	// 远端设备端口,通道类型为1,2时才配置
	RemotePort *int32 `gorm:"column:remote_port;type:INT;comment:远端设备端口,通道类型为1,2时才配置" json:"remotePort" valid:"remotePort"`
	// 串口参数,当通道类型为:3时才有参数,为Json格式数据
	ComParam *string `gorm:"column:com_param;type:text;comment:串口参数,当通道类型为:3时才有参数,为Json格式数据" json:"comParam" valid:"comParam"`
	// 规约ID
	ProtocolId int32 `gorm:"column:protocol_id;type:INT;comment:规约ID" json:"protocolId" valid:"protocolId"`
	// 通道规约参数,Json字符串
	ProtocolParam string `gorm:"column:protocol_param;type:text;comment:通道规约参数,Json字符串" json:"protocolParam" valid:"protocolParam"`
	// 启用标志：0-不启用；1-启用
	UseFlag int32 `gorm:"column:use_flag;type:INT;comment:启用标志：0-不启用；1-启用" json:"useFlag" valid:"useFlag"`
	// 扩展预留
	Extend string `gorm:"column:extend;type:text;comment:扩展预留" json:"extend" valid:"extend"`
}

// TableName TacqNode's table name
func (*TTransmitCch) TableName() string {
	return TableNameTTransmitCch
}

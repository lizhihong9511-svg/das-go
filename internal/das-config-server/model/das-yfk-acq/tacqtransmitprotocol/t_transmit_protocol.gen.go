package tacqtransmitprotocol

const TableNameTTransmitProtocol = "t_transmit_protocol"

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

// TTransmitProtocol mapped from table <t_transmit_protocol>
type TTransmitProtocol struct {

	// 唯一编号
	// Required: true
	Id          int     `gorm:"column:id;primaryKey;comment:自增主键" json:"id" valid:"id"`
	Name        string  `gorm:"column:name;comment:规约名称" json:"name" valid:"name"`
	Description string  `gorm:"column:description;comment:规约描述" json:"description" valid:"description"`
	PluginPath  *string `gorm:"column:plugin_path;comment:规约插件路径,规约插件(dll或so)路径" json:"pluginPath" valid:"pluginPath"`
	ParamModel  *string `gorm:"column:param_model;comment:规约参数模型,为Json数组" json:"paramModel" valid:"paramModel"`
	Extend      string  `gorm:"column:extend;comment:扩展预留" json:"extend" valid:"extend"`
	Remark      string  `gorm:"column:remark;comment:规约说明" json:"remark" valid:"remark"`
}

// TableName TacqNode's table name
func (*TTransmitProtocol) TableName() string {
	return TableNameTTransmitProtocol
}

package tacqtransmitprotocol

const TableNameTTransmitProtocol = "t_transmit_protocol"

// TTransmitProtocol mapped from table <t_transmit_protocol>
type TTransmitProtocol struct {

	// 唯一编号
	// Required: true
	Id int32 `gorm:"column:id;primaryKey;autoIncrement;type:INT;comment:自增主键" json:"id" valid:"id"`
	// 规约名称
	Name string `gorm:"column:name;not null;size:128;type:varchar(128);comment:规约名称" json:"name" valid:"name"`
	// 规约描述
	Description string `gorm:"column:description;size:255;type:varchar(255);comment:规约描述" json:"description" valid:"description"`
	// 规约插件路径,规约插件(dll或so)路径
	PluginPath *string `gorm:"column:plugin_path;size:512;type:varchar(512);comment:规约插件路径,规约插件(dll或so)路径" json:"pluginPath" valid:"pluginPath"`
	// 规约参数模型,为Json数组
	ParamModel *string `gorm:"column:param_model;type:text;comment:规约参数模型,为Json数组" json:"paramModel" valid:"paramModel"`
	// 扩展预留
	Extend string `gorm:"column:extend;type:text;comment:扩展预留" json:"extend" valid:"extend"`
	// 规约说明
	Remark string `gorm:"column:remark;size:512;type:varchar(512);comment:规约说明" json:"remark" valid:"remark"`
}

// TableName TacqNode's table name
func (*TTransmitProtocol) TableName() string {
	return TableNameTTransmitProtocol
}

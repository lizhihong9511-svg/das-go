package system_node_type_enum

// SystemNodeTypeEnum 系统工况节点类型枚举
type SystemNodeTypeEnum struct {
	Description string
}

// 预定义的系统工况节点类型枚举值
var (
	SERVER       = SystemNodeTypeEnum{Description: "服务器"}
	WORKSTATION  = SystemNodeTypeEnum{Description: "工作站"}
	DATA_CHANNEL = SystemNodeTypeEnum{Description: "数据通道"}
	DATABASE     = SystemNodeTypeEnum{Description: "数据库"}
)

package system_node_sub_type_eum

// SystemNodeSubTypeEum 系统工况节点子类型枚举
type SystemNodeSubTypeEum struct {
	Label       string
	Description string
}

// 预定义的系统工况节点子类型枚举值
var (
	FORWARD_ISOLATION = SystemNodeSubTypeEum{Label: "ForwardIsolation", Description: "正向隔离"} // 隔离通道类型
	REVERSE_ISOLATION = SystemNodeSubTypeEum{Label: "ReverseIsolation", Description: "反向隔离"}
	REDIS_SHAKE       = SystemNodeSubTypeEum{Label: "RedisShake", Description: "RedisShake"}
	REALTIME_DB       = SystemNodeSubTypeEum{Label: "cache", Description: "实时库"} // 数据库类型
	ASSOCIATED_DB     = SystemNodeSubTypeEum{Label: "relation", Description: "关系数据库"}
	UNKNOWN           = SystemNodeSubTypeEum{Label: "unknown", Description: ""}
)

// GetByLabel 根据标签获取系统工况节点子类型
func GetByLabel(label string) *SystemNodeSubTypeEum {
	if label == "" {
		return &UNKNOWN
	}
	if label == "ForwardIsolation" {
		return &FORWARD_ISOLATION
	} else if label == "ReverseIsolation" {
		return &REVERSE_ISOLATION
	} else if label == "RedisShake" {
		return &REDIS_SHAKE
	} else if label == "cache" {
		return &REALTIME_DB
	} else if label == "relation" {
		return &ASSOCIATED_DB
	}
	return &UNKNOWN
}

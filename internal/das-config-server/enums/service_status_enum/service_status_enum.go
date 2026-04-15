package service_status_enum

// ServiceStatusEnum 系统工况服务操作状态枚举
type ServiceStatusEnum struct {
	Value       int
	Description string
}

// 预定义的服务状态枚举值
var (
	STOPPED          = ServiceStatusEnum{Value: -1, Description: "未启动"}
	CREATED          = ServiceStatusEnum{Value: 0, Description: "已创建"}
	RUNNING          = ServiceStatusEnum{Value: 1, Description: "正在运行"}
	PAUSED           = ServiceStatusEnum{Value: 2, Description: "已暂停"}
	RESTARTING       = ServiceStatusEnum{Value: 3, Description: "重启中"}
	EXITED           = ServiceStatusEnum{Value: 4, Description: "已退出"}
	REMOVING         = ServiceStatusEnum{Value: 5, Description: "正在移除"}
	DEAD             = ServiceStatusEnum{Value: 6, Description: "已崩溃"}
	STARTING         = ServiceStatusEnum{Value: 7, Description: "正在启动"}
	STOPPING         = ServiceStatusEnum{Value: 8, Description: "正在停止"}
	UPDATING         = ServiceStatusEnum{Value: 9, Description: "正在更新"}
	RESTARTING_AGAIN = ServiceStatusEnum{Value: 10, Description: "正在重启"}
	UNKNOWN          = ServiceStatusEnum{Value: -99, Description: "未知"}
)

// FromValue 根据值获取服务状态
func FromValue(value int) *ServiceStatusEnum {
	switch value {
	case -1:
		return &STOPPED
	case 0:
		return &CREATED
	case 1:
		return &RUNNING
	case 2:
		return &PAUSED
	case 3:
		return &RESTARTING
	case 4:
		return &EXITED
	case 5:
		return &REMOVING
	case 6:
		return &DEAD
	case 7:
		return &STARTING
	case 8:
		return &STOPPING
	case 9:
		return &UPDATING
	case 10:
		return &RESTARTING_AGAIN
	case -99:
		return &UNKNOWN
	default:
		return &UNKNOWN
	}
}

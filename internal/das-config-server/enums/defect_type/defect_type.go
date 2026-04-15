package defect_type

// DefectType 缺陷小类枚举
type DefectType struct {
	Value int
	Desc  string
}

// 预定义的缺陷小类枚举值
var (
	DEVICE_MALFUNCTION_ERROR                   = DefectType{Value: 1, Desc: "装置故障"}         // 装置故障
	POWER_ERROR                                = DefectType{Value: 2, Desc: "电源故障"}         // 电源故障
	BATTERY_ERROR                              = DefectType{Value: 3, Desc: "蓄电池故障"}        // 蓄电池故障
	BOARD_ERROR                                = DefectType{Value: 4, Desc: "板卡故障"}         // 板卡故障
	YX_JITTER                                  = DefectType{Value: 5, Desc: "遥信抖动"}         // 遥信抖动
	PROTECT_ACTION_SIGNAL_ERROR                = DefectType{Value: 6, Desc: "保护动作信号异常"}     // 保护动作信号异常
	DATA_IMBALANCE_ERROR                       = DefectType{Value: 7, Desc: "数据不平衡"}        // 数据不平衡
	DATA_OMISSION_ERROR                        = DefectType{Value: 8, Desc: "数据缺漏异常"}       // 数据缺漏异常
	MAINSITE_CORE_DEVICE_SINGLE_RUN_ERROR      = DefectType{Value: 9, Desc: "主站核心设备单机运行"}   // 主站核心设备单机运行
	MAINSITE_CPU_LOAD_ERROR                    = DefectType{Value: 10, Desc: "主站CPU负载率异常"}  // 主站CPU负载率异常
	MAINSITE_DATABASE_REMAINING_CAPACITY_ERROR = DefectType{Value: 11, Desc: "主站数据库剩余容量异常"} // 主站数据库剩余容量异常
	POSITIVE_NEGATIVE_PHYSICAL_ISOLATION_ERROR = DefectType{Value: 12, Desc: "正反向物理隔离状态异常"} // 正反向物理隔离状态异常
	REMOTE_OPERATION_ERROR                     = DefectType{Value: 13, Desc: "遥控操作失败"}      // 遥控操作失败
	TERMINAL_DATA_CALL_ERROR                   = DefectType{Value: 14, Desc: "终端数据召测失败"}    // 终端数据召测失败
	TERMINAL_TIME_SYNC_ERROR                   = DefectType{Value: 15, Desc: "终端对时失败"}      // 终端对时失败
	EQUIPMENT_ERROR                            = DefectType{Value: 16, Desc: "设备异常"}        // 设备异常
	LONG_TIME_DISCONNECTION_ERROR              = DefectType{Value: 17, Desc: "长时间掉线"}       // 长时间掉线
	FREQUENT_COMMUNICATION_INTERRUPT_ERROR     = DefectType{Value: 18, Desc: "通信频繁中断"}      // 通信频繁中断
	WIRELESS_FLOW_EXCEEDED_ERROR               = DefectType{Value: 19, Desc: "无线流量超标"}      // 无线流量超标
	MAINSITE_MEMORY_USAGE_ERROR                = DefectType{Value: 20, Desc: "主站内存使用率异常"}   // 主站内存使用率异常
	MAINSITE_DISK_REMAINING_CAPACITY_ERROR     = DefectType{Value: 21, Desc: "主站磁盘使用率异常"}   // 主站磁盘剩余容量异常
)

// GetDescription 获取缺陷小类描述
func GetDescription(value int) string {
	switch value {
	case 1:
		return DEVICE_MALFUNCTION_ERROR.Desc
	case 2:
		return POWER_ERROR.Desc
	case 3:
		return BATTERY_ERROR.Desc
	case 4:
		return BOARD_ERROR.Desc
	case 5:
		return YX_JITTER.Desc
	case 6:
		return PROTECT_ACTION_SIGNAL_ERROR.Desc
	case 7:
		return DATA_IMBALANCE_ERROR.Desc
	case 8:
		return DATA_OMISSION_ERROR.Desc
	case 9:
		return MAINSITE_CORE_DEVICE_SINGLE_RUN_ERROR.Desc
	case 10:
		return MAINSITE_CPU_LOAD_ERROR.Desc
	case 11:
		return MAINSITE_DATABASE_REMAINING_CAPACITY_ERROR.Desc
	case 12:
		return POSITIVE_NEGATIVE_PHYSICAL_ISOLATION_ERROR.Desc
	case 13:
		return REMOTE_OPERATION_ERROR.Desc
	case 14:
		return TERMINAL_DATA_CALL_ERROR.Desc
	case 15:
		return TERMINAL_TIME_SYNC_ERROR.Desc
	case 16:
		return EQUIPMENT_ERROR.Desc
	case 17:
		return LONG_TIME_DISCONNECTION_ERROR.Desc
	case 18:
		return FREQUENT_COMMUNICATION_INTERRUPT_ERROR.Desc
	case 19:
		return WIRELESS_FLOW_EXCEEDED_ERROR.Desc
	case 20:
		return MAINSITE_MEMORY_USAGE_ERROR.Desc
	case 21:
		return MAINSITE_DISK_REMAINING_CAPACITY_ERROR.Desc
	default:
		return "Unknown"
	}
}

// FromJson 根据JSON值获取缺陷小类
func FromJson(value string) *DefectType {
	if value == "" {
		return nil
	}
	switch value {
	case "DEVICE_MALFUNCTION_ERROR":
		return &DEVICE_MALFUNCTION_ERROR
	case "POWER_ERROR":
		return &POWER_ERROR
	case "BATTERY_ERROR":
		return &BATTERY_ERROR
	case "BOARD_ERROR":
		return &BOARD_ERROR
	case "YX_JITTER":
		return &YX_JITTER
	case "PROTECT_ACTION_SIGNAL_ERROR":
		return &PROTECT_ACTION_SIGNAL_ERROR
	case "DATA_IMBALANCE_ERROR":
		return &DATA_IMBALANCE_ERROR
	case "DATA_OMISSION_ERROR":
		return &DATA_OMISSION_ERROR
	case "MAINSITE_CORE_DEVICE_SINGLE_RUN_ERROR":
		return &MAINSITE_CORE_DEVICE_SINGLE_RUN_ERROR
	case "MAINSITE_CPU_LOAD_ERROR":
		return &MAINSITE_CPU_LOAD_ERROR
	case "MAINSITE_DATABASE_REMAINING_CAPACITY_ERROR":
		return &MAINSITE_DATABASE_REMAINING_CAPACITY_ERROR
	case "POSITIVE_NEGATIVE_PHYSICAL_ISOLATION_ERROR":
		return &POSITIVE_NEGATIVE_PHYSICAL_ISOLATION_ERROR
	case "REMOTE_OPERATION_ERROR":
		return &REMOTE_OPERATION_ERROR
	case "TERMINAL_DATA_CALL_ERROR":
		return &TERMINAL_DATA_CALL_ERROR
	case "TERMINAL_TIME_SYNC_ERROR":
		return &TERMINAL_TIME_SYNC_ERROR
	case "EQUIPMENT_ERROR":
		return &EQUIPMENT_ERROR
	case "LONG_TIME_DISCONNECTION_ERROR":
		return &LONG_TIME_DISCONNECTION_ERROR
	case "FREQUENT_COMMUNICATION_INTERRUPT_ERROR":
		return &FREQUENT_COMMUNICATION_INTERRUPT_ERROR
	case "WIRELESS_FLOW_EXCEEDED_ERROR":
		return &WIRELESS_FLOW_EXCEEDED_ERROR
	case "MAINSITE_MEMORY_USAGE_ERROR":
		return &MAINSITE_MEMORY_USAGE_ERROR
	case "MAINSITE_DISK_REMAINING_CAPACITY_ERROR":
		return &MAINSITE_DISK_REMAINING_CAPACITY_ERROR
	default:
		return nil
	}
}

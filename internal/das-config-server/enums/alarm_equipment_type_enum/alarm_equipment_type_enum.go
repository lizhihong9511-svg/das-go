package alarm_equipment_type_enum

// AlarmEquipmentTypeEnum 告警设备类型枚举
type AlarmEquipmentTypeEnum struct {
	Label       int
	Name        string
	Description string
}

// 预定义的告警设备类型枚举值
var (
	FaultIndicator      = AlarmEquipmentTypeEnum{Label: 20001, Name: "故障指示器", Description: "故障指示器"}
	TerminalUnit        = AlarmEquipmentTypeEnum{Label: 20002, Name: "配电融合终端", Description: "SCU"}
	TerminalControlUnit = AlarmEquipmentTypeEnum{Label: 20003, Name: "配电控制终端", Description: "DTU-间隔单元"}
	FeederTerminal      = AlarmEquipmentTypeEnum{Label: 20004, Name: "智能馈线终端", Description: "FTU"}
	StationTerminal     = AlarmEquipmentTypeEnum{Label: 20005, Name: "配电所终端", Description: "DTU-公共单元"}
)

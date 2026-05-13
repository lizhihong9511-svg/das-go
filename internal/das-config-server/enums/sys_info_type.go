package enums

// SysInfoType 系统信息类型枚举
type SysInfoType string

const (
	// SYS 系统信息
	SYS SysInfoType = "sysInfo"

	// CPU CPU 信息
	CPU SysInfoType = "cpuInfo"

	// DISK 磁盘信息
	DISK SysInfoType = "diskInfoList"

	// JVM JVM 虚拟机信息（Go 中无意义）
	JVM SysInfoType = "jvmInfo"

	// MEMORY 内存信息
	MEMORY SysInfoType = "memoryInfo"

	// NET 网络带宽信息
	NET SysInfoType = "netBandwidthInfo"

	// DISK_USE 磁盘使用率
	DISK_USE SysInfoType = "allDiskUsePercent"

	// PROCESS 进程列表
	PROCESS SysInfoType = "processList"

	// CENTRAL_PROCESSOR 中央处理器信息
	CENTRAL_PROCESSOR SysInfoType = "centralProcessor"

	// HARDWARE 硬件抽象层信息
	HARDWARE SysInfoType = "hardwareAbstractionLayer"

	// SYSTEM_PROPERTIES 系统属性信息
	SYSTEM_PROPERTIES SysInfoType = "systemProperties"
)

// String 获取枚举值
func (s SysInfoType) String() string {
	return string(s)
}

// Description 获取描述信息
func (s SysInfoType) Description() string {
	descriptions := map[SysInfoType]string{
		SYS:               "系统信息",
		CPU:               "CPU 信息",
		DISK:              "磁盘信息",
		JVM:               "JVM 虚拟机信息",
		MEMORY:            "内存信息",
		NET:               "网络带宽信息",
		DISK_USE:          "磁盘使用率信息",
		PROCESS:           "系统前 10 个进程信息",
		CENTRAL_PROCESSOR: "中央处理器信息",
		HARDWARE:          "硬件抽象层信息",
		SYSTEM_PROPERTIES: "系统属性信息",
	}

	if desc, ok := descriptions[s]; ok {
		return desc
	}
	return "未知类型"
}

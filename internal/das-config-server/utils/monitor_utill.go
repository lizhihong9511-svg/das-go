package utils

import (
	"fmt"
	"math"
	"sort"

	"github.com/shirou/gopsutil/v3/cpu"
	"github.com/shirou/gopsutil/v3/disk"
	"github.com/shirou/gopsutil/v3/host"
	"github.com/shirou/gopsutil/v3/mem"
	"github.com/shirou/gopsutil/v3/net"
	"github.com/shirou/gopsutil/v3/process"
)

// MonitorUtil 系统信息工具类 (基于 gopsutil)
type MonitorUtil struct{}

// NewMonitorUtil 创建监控工具实例
func NewMonitorUtil() *MonitorUtil {
	return &MonitorUtil{}
}

// GetInfoByTypeList 根据类型列表批量获取信息
func (m *MonitorUtil) GetInfoByTypeList(infoTypeList []string) map[string]interface{} {
	oshiInfoMap := make(map[string]interface{})
	for _, infoType := range infoTypeList {
		m.setDataInMap(infoType, oshiInfoMap)
	}
	return oshiInfoMap
}

// GetInfo 根据类型获取信息
func (m *MonitorUtil) GetInfo(infoType string) map[string]interface{} {
	oshiInfoMap := make(map[string]interface{})
	m.setDataInMap(infoType, oshiInfoMap)
	return oshiInfoMap
}

// setAllDiskUsePercent 设置所有磁盘的使用率信息
func (m *MonitorUtil) setAllDiskUsePercent(infoType string, infoMap map[string]interface{}) {
	// 磁盘信息
	diskInfoList := m.getDiskInfos()
	if len(diskInfoList) > 0 {
		var usableSpace uint64 = 0
		var totalSpace uint64 = 0

		for _, diskInfo := range diskInfoList {
			if free, ok := diskInfo["free"].(uint64); ok {
				usableSpace += free
			}
			if total, ok := diskInfo["total"].(uint64); ok {
				totalSpace += total
			}
		}

		usedSize := float64(totalSpace - usableSpace)
		if totalSpace != 0 {
			infoMap[infoType] = m.formatDouble((usedSize / float64(totalSpace)) * 100)
		}
	}
}

// setProcessList 设置进程列表信息（按 CPU 使用率降序排序）
func (m *MonitorUtil) setProcessList(limitNumber int, infoType string, infoMap map[string]interface{}) {
	// 系统前 limitNumber 个进程（按 CPU 使用率降序排序）
	processList := m.getProcesses(limitNumber)
	var processMapList []map[string]interface{}
	for _, process := range processList {
		processMap := make(map[string]interface{}, 3)
		processMap["name"] = process["name"]
		processMap["pid"] = process["pid"]
		processMap["cpu"] = process["cpu"]
		processMapList = append(processMapList, processMap)
	}

	infoMap[infoType] = processMapList
}

// getProcesses 获取进程列表（按 CPU 使用率降序排序）
func (m *MonitorUtil) getProcesses(limitNumber int) []map[string]interface{} {
	allProcs, err := process.Processes()
	if err != nil {
		return []map[string]interface{}{}
	}

	type procData struct {
		name string
		pid  int32
		cpu  float64
	}

	var procDatas []procData
	for _, p := range allProcs {
		name, _ := p.Name()
		cpuPercent, _ := p.CPUPercent()

		procDatas = append(procDatas, procData{
			name: name,
			pid:  p.Pid,
			cpu:  cpuPercent,
		})
	}

	// 按 CPU 使用率降序排序（对应 Java 的 OperatingSystem.ProcessSorting.CPU_DESC）
	sort.Slice(procDatas, func(i, j int) bool {
		return procDatas[i].cpu > procDatas[j].cpu
	})

	// 取前 limitNumber 个
	var result []map[string]interface{}
	for i := 0; i < len(procDatas) && i < limitNumber; i++ {
		procMap := map[string]interface{}{
			"name": procDatas[i].name,
			"pid":  procDatas[i].pid,
			"cpu":  m.formatDouble(procDatas[i].cpu),
		}
		result = append(result, procMap)
	}

	return result
}

// setHardwareAbstractionLayer 设置硬件抽象层信息
func (m *MonitorUtil) setHardwareAbstractionLayer(infoType string, infoMap map[string]interface{}) {
	hardwareAbstractionLayerMap := make(map[string]interface{})

	memory, _ := mem.VirtualMemory()
	sensors, _ := host.SensorsTemperatures()

	hardwareAbstractionLayerMap["memory"] = memory
	hardwareAbstractionLayerMap["sensors"] = sensors
	hardwareAbstractionLayerMap["logicalVolumeGroups"] = []interface{}{}
	hardwareAbstractionLayerMap["soundCards"] = []interface{}{}
	hardwareAbstractionLayerMap["graphicsCards"] = []interface{}{}
	hardwareAbstractionLayerMap["displays"] = []interface{}{}
	hardwareAbstractionLayerMap["diskStores"] = []interface{}{}
	hardwareAbstractionLayerMap["powerSources"] = []interface{}{}
	hardwareAbstractionLayerMap["networkIFs"] = []interface{}{}

	infoMap[infoType] = hardwareAbstractionLayerMap
}

// setDataInMap 根据类型设置数据到 Map 中
func (m *MonitorUtil) setDataInMap(infoType string, oshiInfoMap map[string]interface{}) {
	switch infoType {
	// 系统信息
	case "sysInfo":
		data, _ := m.getSysInfo()
		oshiInfoMap[infoType] = data

	// CPU 信息
	case "cpuInfo":
		data, _ := m.getCpuInfo()
		oshiInfoMap[infoType] = data

	// 磁盘信息
	case "diskInfoList":
		data := m.getDiskInfos()
		oshiInfoMap[infoType] = data

	// JVM 虚拟机信息
	case "jvmInfo":
		data, _ := m.getJvmInfo()
		oshiInfoMap[infoType] = data

	// 内存信息
	case "memoryInfo":
		data, _ := m.getMemoryInfo()
		oshiInfoMap[infoType] = data

	// 网络带宽信息
	case "netBandwidthInfo":
		data, _ := m.getNetIoInfo()
		oshiInfoMap[infoType] = data

	// 所有磁盘的使用率信息
	case "allDiskUsePercent":
		m.setAllDiskUsePercent(infoType, oshiInfoMap)

	// 系统前 10 个进程信息
	case "processList":
		m.setProcessList(10, infoType, oshiInfoMap)

	// 计算机系统信息
	case "computerSystem":
		data, _ := m.getComputerSystem()
		oshiInfoMap[infoType] = data

	// 中央处理器信息
	case "centralProcessor":
		data, _ := m.getCentralProcessor()
		oshiInfoMap[infoType] = data

	// 硬件抽象层信息
	case "hardwareAbstractionLayer":
		m.setHardwareAbstractionLayer(infoType, oshiInfoMap)

	// 系统属性信息
	case "systemProperties":
		data, _ := m.getSystemProperties()
		oshiInfoMap[infoType] = data

	default:
		fmt.Printf("警告：输入的类型不正确：%s\n", infoType)
	}
}

// ===== 基础实现方法 =====

// getSysInfo 获取系统信息
func (m *MonitorUtil) getSysInfo() (map[string]interface{}, error) {
	info, err := host.Info()
	if err != nil {
		return nil, err
	}

	return map[string]interface{}{
		"hostname":        info.Hostname,
		"os":              info.OS,
		"platform":        info.Platform,
		"platformFamily":  info.PlatformFamily,
		"platformVersion": info.PlatformVersion,
		"kernelVersion":   info.KernelVersion,
		"kernelArch":      info.KernelArch,
		"virtualization":  info.VirtualizationSystem,
		"uptime":          info.Uptime,
		"bootTime":        info.BootTime,
		"procs":           info.Procs,
	}, nil
}

// getCpuInfo 获取 CPU 信息
func (m *MonitorUtil) getCpuInfo() (map[string]interface{}, error) {
	percent, err := cpu.Percent(0, false)
	if err != nil {
		return nil, err
	}

	info, err := cpu.Info()
	if err != nil {
		return nil, err
	}

	count, err := cpu.Counts(true)
	if err != nil {
		return nil, err
	}

	cpuInfo := map[string]interface{}{
		"usage": percent[0],
		"count": count,
	}

	if len(info) > 0 {
		cpuInfo["model"] = info[0].ModelName
		cpuInfo["cores"] = info[0].Cores
		cpuInfo["mhz"] = info[0].Mhz
	}

	return cpuInfo, nil
}

// getDiskInfos 获取磁盘信息
func (m *MonitorUtil) getDiskInfos() []map[string]interface{} {
	parts, err := disk.Partitions(false)
	if err != nil {
		return []map[string]interface{}{}
	}

	var diskList []map[string]interface{}
	for _, part := range parts {
		usage, err := disk.Usage(part.Mountpoint)
		if err != nil {
			continue
		}

		diskInfo := map[string]interface{}{
			"device":      part.Device,
			"mountpoint":  part.Mountpoint,
			"fstype":      part.Fstype,
			"total":       usage.Total,
			"free":        usage.Free,
			"used":        usage.Used,
			"usedPercent": usage.UsedPercent,
		}
		diskList = append(diskList, diskInfo)
	}

	return diskList
}

// getMemoryInfo 获取内存信息
func (m *MonitorUtil) getMemoryInfo() (map[string]interface{}, error) {
	vmStat, err := mem.VirtualMemory()
	if err != nil {
		return nil, err
	}

	return map[string]interface{}{
		"total":       vmStat.Total,
		"available":   vmStat.Available,
		"used":        vmStat.Used,
		"usedPercent": vmStat.UsedPercent,
		"free":        vmStat.Free,
	}, nil
}

// getNetIoInfo 获取网络 IO 信息
func (m *MonitorUtil) getNetIoInfo() (map[string]interface{}, error) {
	ioCounters, err := net.IOCounters(false)
	if err != nil {
		return nil, err
	}

	if len(ioCounters) == 0 {
		return nil, fmt.Errorf("未找到网络接口信息")
	}

	return map[string]interface{}{
		"bytesSent":   ioCounters[0].BytesSent,
		"bytesRecv":   ioCounters[0].BytesRecv,
		"packetsSent": ioCounters[0].PacketsSent,
		"packetsRecv": ioCounters[0].PacketsRecv,
		"errin":       ioCounters[0].Errin,
		"errout":      ioCounters[0].Errout,
		"dropin":      ioCounters[0].Dropin,
		"dropout":     ioCounters[0].Dropout,
	}, nil
}

// getJvmInfo 获取 JVM 信息
func (m *MonitorUtil) getJvmInfo() (map[string]interface{}, error) {
	return map[string]interface{}{
		"note": "Go runtime does not have JVM equivalent",
	}, nil
}

// getComputerSystem 获取计算机系统信息
func (m *MonitorUtil) getComputerSystem() (map[string]interface{}, error) {
	info, err := host.Info()
	if err != nil {
		return nil, err
	}

	return map[string]interface{}{
		"manufacturer": "",
		"product":      info.Platform,
		"version":      info.PlatformVersion,
		"serialNumber": "",
	}, nil
}

// getCentralProcessor 获取中央处理器详细信息
func (m *MonitorUtil) getCentralProcessor() (map[string]interface{}, error) {
	info, err := cpu.Info()
	if err != nil {
		return nil, err
	}

	times, err := cpu.Times(false)
	if err != nil {
		return nil, err
	}

	result := map[string]interface{}{
		"vendorId":   "",
		"family":     "",
		"model":      "",
		"stepping":   0,
		"physicalId": "",
		"coreId":     "",
		"cores":      0,
		"modelName":  "",
		"mhz":        0.0,
		"cacheSize":  0,
		"flags":      []string{},
		"microcode":  "",
		"cpuTimes":   times,
	}

	if len(info) > 0 {
		result["modelName"] = info[0].ModelName
		result["mhz"] = info[0].Mhz
		result["cores"] = info[0].Cores
		result["vendorId"] = info[0].VendorID
		result["family"] = info[0].Family
		result["model"] = info[0].Model
		result["stepping"] = int(info[0].Stepping)
		result["microcode"] = info[0].Microcode
	}

	return result, nil
}

// getSystemProperties 获取系统属性信息
func (m *MonitorUtil) getSystemProperties() (map[string]interface{}, error) {
	info, err := host.Info()
	if err != nil {
		return nil, err
	}

	return map[string]interface{}{
		"os":              info.OS,
		"platform":        info.Platform,
		"platformFamily":  info.PlatformFamily,
		"platformVersion": info.PlatformVersion,
		"kernelVersion":   info.KernelVersion,
		"kernelArch":      info.KernelArch,
	}, nil
}

// formatDouble 保留两位小数
func (m *MonitorUtil) formatDouble(val float64) float64 {
	return math.Round(val*100) / 100
}

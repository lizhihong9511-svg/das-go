package service

import (
	"log"
	"strings"
)

// 台区下发模式。
// SCU 模式：类型级目标整体下发给台区 SCU，由 SCU 内部再分配到具体设备（历史行为）；
// DEVICE 模式：类型级目标在组件侧二次分配到单台设备，逐台直接控制设备本体。
const (
	// CourtsDispatchModeScu 聚合下发：目标设备为台区 SCU
	CourtsDispatchModeScu = "SCU"
	// CourtsDispatchModeDevice 设备级下发：目标设备为单台储能/光伏/充电桩
	CourtsDispatchModeDevice = "DEVICE"
)

// courtsDispatchMode 当前台区下发模式，默认 SCU（与历史行为一致）
var courtsDispatchMode = CourtsDispatchModeScu

// SetCourtsDispatchMode 设置台区下发模式（配置文件读取，非法值回退 SCU）
func SetCourtsDispatchMode(mode string) {
	switch strings.ToUpper(strings.TrimSpace(mode)) {
	case CourtsDispatchModeDevice, "DEVICE_LEVEL":
		courtsDispatchMode = CourtsDispatchModeDevice
	case CourtsDispatchModeScu, "":
		courtsDispatchMode = CourtsDispatchModeScu
	default:
		log.Printf("未知的台区下发模式: %s，回退为 SCU 聚合下发", mode)
		courtsDispatchMode = CourtsDispatchModeScu
	}
}

// GetCourtsDispatchMode 获取台区下发模式
func GetCourtsDispatchMode() string {
	return courtsDispatchMode
}

// courtsDevicePropOverrides 设备级下发的属性名覆盖配置
// 必要性：设备本体的控制属性名与SCU聚合属性名可能不同（如SCU用 TotW_Set_StorageD，设备本体可能不同），
// 云辅控确认后可直接改配置，无需改代码
var courtsDevicePropOverrides = make(map[string]string)

// SetCourtsDeviceProps 设置设备级下发属性名覆盖，key 为可控区域类型（StorageDevice/PhotoVoltaicDevice/ChargingGun）
// 注意：viper 解码时会把嵌套 map 的 key 统一小写（StorageDevice -> storagedevice），
// 这里统一做小写归一，查找时同样小写，避免大小写不一致导致覆盖配置读不到
func SetCourtsDeviceProps(props map[string]string) {
	courtsDevicePropOverrides = make(map[string]string, len(props))
	for key, value := range props {
		key = strings.TrimSpace(key)
		value = strings.TrimSpace(value)
		if key == "" || value == "" {
			continue
		}
		courtsDevicePropOverrides[strings.ToLower(key)] = value
	}
}

// courtsDevicePropertyName 返回设备级下发使用的属性名，未配置覆盖时使用策略默认属性名
func courtsDevicePropertyName(controlAreaType, fallback string) string {
	// 大小写不敏感查找：配置侧被 viper 小写化，代码侧常量是首字母大写
	if prop, ok := courtsDevicePropOverrides[strings.ToLower(controlAreaType)]; ok && prop != "" {
		return prop
	}
	return fallback
}

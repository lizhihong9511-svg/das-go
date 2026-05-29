package enums

/**
 * @author lizhihong
 * @description 馈线自动化全自动处理相关枚举
 * @date 2023-10-21
 */

// IsolateFailStrategy 隔离失败策略
type IsolateFailStrategy string

const (
	IsolateFailStrategyAutoToManual       IsolateFailStrategy = "AUTO_TO_MANUAL"       // 转交互模式
	IsolateFailStrategyExpandIsolateRange IsolateFailStrategy = "EXPAND_ISOLATE_RANGE" // 扩大隔离
)

func (e IsolateFailStrategy) String() string {
	switch e {
	case IsolateFailStrategyAutoToManual:
		return "转交互模式"
	case IsolateFailStrategyExpandIsolateRange:
		return "扩大隔离"
	default:
		return "未知隔离失败策略"
	}
}

// TransferDeviceOpt 参与转供设备
type TransferDeviceOpt string

const (
	TransferDeviceOptAll        TransferDeviceOpt = "ALL"        // 全部
	TransferDeviceOptAutomation TransferDeviceOpt = "AUTOMATION" // 自动化
)

func (e TransferDeviceOpt) String() string {
	switch e {
	case TransferDeviceOptAll:
		return "全部"
	case TransferDeviceOptAutomation:
		return "自动化"
	default:
		return "未知参与转供设备"
	}
}

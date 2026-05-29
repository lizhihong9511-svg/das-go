package enums

/**
 * @author lizhihong
 * @description 负荷转供设置相关枚举
 * @date 2023-11-24
 */

// TransferLoadType 转供负荷类型
type TransferLoadType string

const (
	TransferLoadTypeRealtime TransferLoadType = "REALTIME_LOAD" // 实时负荷
	TransferLoadTypePredict  TransferLoadType = "PREDICT_LOAD"  // 预测负荷
)

func (e TransferLoadType) String() string {
	switch e {
	case TransferLoadTypeRealtime:
		return "实时负荷"
	case TransferLoadTypePredict:
		return "预测负荷"
	default:
		return "未知转供负荷类型"
	}
}

// TransferStrategy 转供策略
type TransferStrategy string

const (
	TransferStrategyPriority TransferStrategy = "PRIORITY" // 按优先级转供
	TransferStrategyBalanced TransferStrategy = "BALANCED" // 均衡转供
)

func (e TransferStrategy) String() string {
	switch e {
	case TransferStrategyPriority:
		return "按优先级转供"
	case TransferStrategyBalanced:
		return "均衡转供"
	default:
		return "未知转供策略"
	}
}

// LoadRejectStrategy 甩负荷策略
type LoadRejectStrategy string

const (
	LoadRejectStrategyMinLoadReject             LoadRejectStrategy = "MIN_LOAD_REJECT"              // 按最小甩负荷值
	LoadRejectStrategyImportantUserLevelReserve LoadRejectStrategy = "IMPORTANT_USER_LEVEL_RESERVE" // 按重要用户等级保留
)

func (e LoadRejectStrategy) String() string {
	switch e {
	case LoadRejectStrategyMinLoadReject:
		return "按最小甩负荷值"
	case LoadRejectStrategyImportantUserLevelReserve:
		return "按重要用户等级保留"
	default:
		return "未知甩负荷策略"
	}
}

// TransferFailStrategy 转供失败策略
type TransferFailStrategy string

const (
	TransferFailStrategyAutoToManual     TransferFailStrategy = "AUTO_TO_MANUAL"     // 转为交互模式
	TransferFailStrategyChooseOtherRoute TransferFailStrategy = "CHOOSE_OTHER_ROUTE" // 选择其他路径转供
)

func (e TransferFailStrategy) String() string {
	switch e {
	case TransferFailStrategyAutoToManual:
		return "转为交互模式"
	case TransferFailStrategyChooseOtherRoute:
		return "选择其他路径转供"
	default:
		return "未知转供失败策略"
	}
}

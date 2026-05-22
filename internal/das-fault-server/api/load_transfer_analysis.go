package api

/**
 * @author wangshuo1
 * @time 2026/5/22 15:32
 * @desc
 * @version 1.0
 */

// LoadTransferAnalysisDTO 转供方案分析DTO
type LoadTransferAnalysisDTO struct {
	// 序号
	SeqNo string `json:"seqNo"`
	// 待转区域
	PendingTransferArea string `json:"pendingTransferArea"`
	// 故障id
	FaultId string `json:"faultId"`
	// 变电站
	SubstationName string `json:"substationName"`
	// 配电线
	FeederName string `json:"feederName"`
	// 实际转代区域
	TransferArea string `json:"transferArea"`
	// 转出负荷(A)
	TransferLoad float32 `json:"transferLoad"`
	// 转供用户数
	TransferUserCount int `json:"transferUserCount"`
	// 转代线路
	ReplacementFeeder string `json:"replacementFeeder"`
	// 联络开关
	TieSwitch string `json:"tieSwitch"`
	// 当前负载(%)
	CurrentLoadRate float32 `json:"currentLoadRate"`
	// 转供后负载(%)
	AfterTransferLoadRate float32 `json:"afterTransferLoadRate"`
	// 是否允许环网
	AllowLoopNetwork bool `json:"allowLoopNetwork"`
	// 是否选择方案
	IsSelected bool `json:"isSelected"`
	// 转供区域方案号
	TransferAreaPlanNo string `json:"transferAreaPlanNo"`
	// 转供区域编号
	TransferAreaNo int `json:"transferAreaNo"`
	// 是否负荷拆分方案
	IsLoadSplitter bool `json:"isloadSplitter"`
}

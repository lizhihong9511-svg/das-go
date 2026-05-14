package api

// TmpPWResult 临时功率结果（Redis中存储的控制结果）
type TmpPWResult struct {
	// Result 结果标识：1-成功，其他-失败
	Result int `json:"result"`

	// Time 时间戳
	Time int64 `json:"time"`

	// Reason 失败原因
	Reason string `json:"reason"`
}

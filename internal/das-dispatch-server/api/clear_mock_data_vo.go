package api

// ClearMockDataVO 清除模拟数据请求参数
// 对应Java端的ClearMockDataVO
type ClearMockDataVO struct {
	// FeederIds 馈线ID列表
	FeederIds []string `json:"feederIds"`
	// ClearAllWhenFeederIdsEmpty 当feederIds为空时是否清除全部
	ClearAllWhenFeederIdsEmpty bool `json:"clearAllWhenFeederIdsEmpty"`
}

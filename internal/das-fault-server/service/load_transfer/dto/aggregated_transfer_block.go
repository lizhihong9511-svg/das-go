package dto

/**
 * @author wangshuo1
 * @time 2026/6/12 11:05
 * @desc
 * @version 1.0
 */

// AggregatedTransferBlock 聚合转供块
// 用于将多个最小转供块按供电路径聚合为一个逻辑块
type AggregatedTransferBlock struct {
	PathId            string
	PowerSideDeviceId string
	Devices           map[string]struct{}
	LoadSideDevices   map[string]struct{}
	InsEquipIds       map[string]struct{}
	CloseDevices      map[string]struct{}
	TotalLoad         float64
	UserCount         int
	MajorUserCount    int
	PublicPtNums      int // 公变数量
	PrivatePtNums     int // 专变数量
	SourceBlocks      []*MinTransferBlock
}

// NewAggregatedTransferBlock 创建聚合转供块并初始化集合字段
func NewAggregatedTransferBlock() *AggregatedTransferBlock {
	return &AggregatedTransferBlock{
		Devices:         make(map[string]struct{}),
		LoadSideDevices: make(map[string]struct{}),
		InsEquipIds:     make(map[string]struct{}),
		CloseDevices:    make(map[string]struct{}),
	}
}

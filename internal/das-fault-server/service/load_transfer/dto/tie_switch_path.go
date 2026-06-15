package dto

/**
 * @author wangshuo1
 * @time 2026/6/12 09:48
 * @desc 联络开关供电路径（三阶段负荷分配算法）
 * @version 1.0
 */

// TieSwitchPath 联络开关供电路径（三阶段负荷分配算法）
type TieSwitchPath struct {
	TieId             string
	Block             *MinTransferBlock
	TotalCapacity     float64
	RemainingCapacity float64
	InitialPathBlocks []*MinTransferBlock
	InitialLoad       float64
	AllocatedBlocks   []*MinTransferBlock
}

// NewTieSwitchPath 创建联络路径
func NewTieSwitchPath(tieId string, block *MinTransferBlock, capacity float64) *TieSwitchPath {
	return &TieSwitchPath{
		TieId:             tieId,
		Block:             block,
		TotalCapacity:     capacity,
		RemainingCapacity: capacity,
		InitialPathBlocks: make([]*MinTransferBlock, 0),
		AllocatedBlocks:   make([]*MinTransferBlock, 0),
	}
}

// GetUnallocatedInitialBlocks 获取初始路径中未分配的块
func (p *TieSwitchPath) GetUnallocatedInitialBlocks() []*MinTransferBlock {
	var result []*MinTransferBlock
	for _, b := range p.InitialPathBlocks {
		if !b.IsAllocated() {
			result = append(result, b)
		}
	}
	return result
}

// GetLoadRate 计算分配后负载率(%)
func (p *TieSwitchPath) GetLoadRate() float64 {
	if p.TotalCapacity <= 0 {
		return 0
	}
	used := p.TotalCapacity - p.RemainingCapacity
	return (used / p.TotalCapacity) * 100
}

// HasRemainingCapacity 是否还有剩余容量
func (p *TieSwitchPath) HasRemainingCapacity() bool {
	return p.RemainingCapacity > 0
}

// AllocateBlock 分配单个块
func (p *TieSwitchPath) AllocateBlock(block *MinTransferBlock) {
	if block == nil || block.IsAllocated() {
		return
	}
	p.AllocatedBlocks = append(p.AllocatedBlocks, block)
	block.AllocatedPathId = p.TieId
	p.RemainingCapacity -= block.BlockLoad
}

// CalculateInitialLoad 计算初始路径总负荷
func (p *TieSwitchPath) CalculateInitialLoad() {
	total := 0.0
	for _, b := range p.InitialPathBlocks {
		total += b.BlockLoad
	}
	p.InitialLoad = total
}

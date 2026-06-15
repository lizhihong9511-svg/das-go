package dto

import "sort"

/**
 * @author wangshuo1
 * @time 2026/6/12 09:45
 * @desc
 * @version 1.0
 */

// TopoGraphContext 拓扑图上下文（三阶段负荷分配算法）
type TopoGraphContext struct {
	// ========== 块管理 ==========
	// 按编号快速查找块 Map<blockNo, Block>
	BlockMap map[int]*MinTransferBlock
	// 根块
	RootBlock *MinTransferBlock

	// ========== 路径管理 ==========
	// 所有联络开关路径
	TiePathList []*TieSwitchPath

	// ========== 动态集合 ==========
	// 无联络且不在初始路径中的块集合
	NoInitialPathSet map[*MinTransferBlock]struct{}
}

// NewTopoGraphContext 构造函数，初始化所有容器（替代Java成员默认new）
func NewTopoGraphContext() *TopoGraphContext {
	return &TopoGraphContext{
		BlockMap:         make(map[int]*MinTransferBlock),
		TiePathList:      make([]*TieSwitchPath, 0),
		NoInitialPathSet: make(map[*MinTransferBlock]struct{}),
	}
}

func (c *TopoGraphContext) GetBlockMap() map[int]*MinTransferBlock {
	return c.BlockMap
}

func (c *TopoGraphContext) SetBlockMap(m map[int]*MinTransferBlock) {
	c.BlockMap = m
}

func (c *TopoGraphContext) GetRootBlock() *MinTransferBlock {
	return c.RootBlock
}

func (c *TopoGraphContext) SetRootBlock(b *MinTransferBlock) {
	c.RootBlock = b
}

func (c *TopoGraphContext) GetTiePathList() []*TieSwitchPath {
	return c.TiePathList
}

func (c *TopoGraphContext) SetTiePathList(list []*TieSwitchPath) {
	c.TiePathList = list
}

func (c *TopoGraphContext) GetNoInitialPathSet() map[*MinTransferBlock]struct{} {
	return c.NoInitialPathSet
}

func (c *TopoGraphContext) SetNoInitialPathSet(set map[*MinTransferBlock]struct{}) {
	c.NoInitialPathSet = set
}

// ========== 业务方法 ==========

func (c *TopoGraphContext) AddBlock(block *MinTransferBlock) {
	if block == nil {
		return
	}
	blockNo := block.BlockNo

	c.BlockMap[blockNo] = block
}

// AddTiePath 添加联络路径
func (c *TopoGraphContext) AddTiePath(tiePath *TieSwitchPath) {
	if tiePath != nil {
		c.TiePathList = append(c.TiePathList, tiePath)
	}
}

// GetBlock 根据块编号获取块
func (c *TopoGraphContext) GetBlock(blockNo int) *MinTransferBlock {
	return c.BlockMap[blockNo]
}

// GetUnallocatedBlocks 获取所有未分配的块
func (c *TopoGraphContext) GetUnallocatedBlocks() []*MinTransferBlock {
	var list []*MinTransferBlock
	for _, b := range c.BlockMap {
		if !b.IsAllocated() {
			list = append(list, b)
		}
	}
	return list
}

// GetAllocatedBlocks 获取所有已分配的块
func (c *TopoGraphContext) GetAllocatedBlocks() []*MinTransferBlock {
	var list []*MinTransferBlock
	for _, b := range c.BlockMap {
		if b.IsAllocated() {
			list = append(list, b)
		}
	}
	return list
}

// HasUnallocatedBlocks 检查是否还有未分配块
func (c *TopoGraphContext) HasUnallocatedBlocks() bool {
	for _, b := range c.BlockMap {
		if !b.IsAllocated() {
			return true
		}
	}
	return false
}

// GetExtendablePaths 获取有剩余容量的路径（按剩余容量升序，再初始负荷，再块编号）
func (c *TopoGraphContext) GetExtendablePaths() []*TieSwitchPath {
	// 1. 过滤有剩余容量
	var filterList []*TieSwitchPath
	for _, path := range c.TiePathList {
		if path.HasRemainingCapacity() {
			filterList = append(filterList, path)
		}
	}

	// 2. 多字段排序：剩余容量升序 → 初始负荷升序 → 块编号升序
	sort.Slice(filterList, func(i, j int) bool {
		a := filterList[i]
		b := filterList[j]

		remA := a.RemainingCapacity
		remB := b.RemainingCapacity
		if remA != remB {
			return remA < remB
		}

		loadA := a.InitialLoad
		loadB := b.InitialLoad
		if loadA != loadB {
			return loadA < loadB
		}

		blockA := a.Block
		blockB := b.Block
		noA := blockA.BlockNo
		noB := blockB.BlockNo
		return noA < noB
	})

	return filterList
}

// RemoveFromNoInitialPathSet 从无联络集合中移除块
func (c *TopoGraphContext) RemoveFromNoInitialPathSet(block *MinTransferBlock) {
	delete(c.NoInitialPathSet, block)
}

// AddToNoInitialPathSet 向无联络集合添加块
func (c *TopoGraphContext) AddToNoInitialPathSet(block *MinTransferBlock) {
	if block == nil {
		return
	}
	if block.IsAllocated() {
		return
	}
	c.NoInitialPathSet[block] = struct{}{}
}

// GetNoInitialPathSetSize 获取无联络集合大小
func (c *TopoGraphContext) GetNoInitialPathSetSize() int {
	return len(c.NoInitialPathSet)
}

func (c *TopoGraphContext) BuildParentChildRelations() {
	// 清空现有关系
	for _, block := range c.BlockMap {
		block.ParentBlock = nil
		block.ChildrenBlocks = block.ChildrenBlocks[:0]
	}

	// 建立父子关系
	for _, block := range c.BlockMap {
		// 通过 powerSourceDevice 找父块
		if block.PowerSourceDevice != "" {
			for _, potentialParent := range c.BlockMap {
				if len(potentialParent.LoadSideDevices) > 0 {
					if _, ok := potentialParent.LoadSideDevices[block.PowerSourceDevice]; ok {
						block.ParentBlock = potentialParent
						potentialParent.ChildrenBlocks = append(potentialParent.ChildrenBlocks, block)
						break
					}
				}
			}
		}

		// 兼容旧字段 prevBlock
		if block.PrevBlock != nil && block.ParentBlock == nil {
			parent := c.BlockMap[block.PrevBlock.BlockNo]
			if parent != nil {
				block.ParentBlock = parent
				if !containsBlock(parent.ChildrenBlocks, block) {
					parent.ChildrenBlocks = append(parent.ChildrenBlocks, block)
				}
			}
		}
	}

	// 识别根块（无父块）
	for _, block := range c.BlockMap {
		if block.ParentBlock == nil {
			c.RootBlock = block
			break
		}
	}

	// fallback
	if c.RootBlock == nil {
		for _, block := range c.BlockMap {
			if block.ParentBlock == nil {
				c.RootBlock = block
				break
			}
		}
	}
}

func containsBlock(blocks []*MinTransferBlock, target *MinTransferBlock) bool {
	for _, b := range blocks {
		if b == target {
			return true
		}
	}
	return false
}

// InitTieSwitchFlags 初始化联络开关标记
func (c *TopoGraphContext) InitTieSwitchFlags() {
	for _, tiePath := range c.TiePathList {
		block := tiePath.Block
		if block != nil {
			block.HasTieSwitch = true
			block.TieSwitchId = tiePath.TieId
		}
	}
}

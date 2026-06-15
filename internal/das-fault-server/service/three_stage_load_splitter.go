package service

import (
	"sort"

	dto2 "git.utapp.cn/das-go/internal/das-fault-server/service/load_transfer/dto"
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/log"
	"go.uber.org/zap"
)

/**
 * @author wangshuo1
 * @time 2026/6/12 09:41
 * @desc
 * @version 1.0
 */

// ThreeStageLoadSplitter 三阶段负荷分配算法实现
type ThreeStageLoadSplitter struct {
	topoContext *dto2.TopoGraphContext
}

// NewThreeStageLoadSplitter 创建分配器
func NewThreeStageLoadSplitter() *ThreeStageLoadSplitter {
	return &ThreeStageLoadSplitter{}
}

// Execute 执行三阶段负荷分配
func (s *ThreeStageLoadSplitter) Execute(context *dto2.TopoGraphContext) {
	s.topoContext = context
	log.Info("========== 三阶段负荷分配算法开始 ==========")
	log.Info("算法统计",
		zap.Int("总块数", len(context.BlockMap)),
		zap.Int("联络路径数", len(context.TiePathList)))

	context.BuildParentChildRelations()
	context.InitTieSwitchFlags()

	hasProgress := true
	for s.topoContext.HasUnallocatedBlocks() && hasProgress {
		var candidates []*dto2.TieSwitchPath
		for _, p := range s.topoContext.TiePathList {
			if p.HasRemainingCapacity() {
				candidates = append(candidates, p)
			}
		}
		if len(candidates) == 0 {
			break
		}

		unallocatedLoad := s.totalUnallocatedLoad()
		activePaths := s.preSelectPaths(candidates, unallocatedLoad)
		if len(activePaths) == 0 {
			break
		}

		log.Info("----- 新分配轮次 -----",
			zap.Float64("未分配负荷", unallocatedLoad),
			zap.Int("参与路径数", len(activePaths)))

		// 阶段一：初始联调路径构建
		s.buildInitialPaths(activePaths)

		// 阶段二：分配
		beforeAlloc := len(s.topoContext.GetAllocatedBlocks())
		s.secondStageAllocation(activePaths)
		afterAlloc := len(s.topoContext.GetAllocatedBlocks())

		hasProgress = afterAlloc > beforeAlloc
	}

	s.printAllocationResult()
	log.Info("========== 三阶段负荷分配算法结束 ==========")
}

func (s *ThreeStageLoadSplitter) totalLoad() float64 {
	total := 0.0
	for _, block := range s.topoContext.BlockMap {
		total += block.BlockLoad
	}
	return total
}

func (s *ThreeStageLoadSplitter) totalUnallocatedLoad() float64 {
	total := 0.0
	for _, block := range s.topoContext.GetUnallocatedBlocks() {
		total += block.BlockLoad
	}
	return total
}

// ----- 阶段零：最小容量覆盖预选 -----
func (s *ThreeStageLoadSplitter) preSelectPaths(candidates []*dto2.TieSwitchPath, requiredLoad float64) []*dto2.TieSwitchPath {
	sorted := make([]*dto2.TieSwitchPath, len(candidates))
	copy(sorted, candidates)
	sort.Slice(sorted, func(i, j int) bool {
		return sorted[i].RemainingCapacity > sorted[j].RemainingCapacity
	})

	selected := make([]*dto2.TieSwitchPath, 0)
	acc := 0.0
	for _, p := range sorted {
		selected = append(selected, p)
		acc += p.RemainingCapacity
		if acc >= requiredLoad {
			break
		}
	}
	log.Info("预选结果",
		zap.Int("候选数", len(candidates)),
		zap.Int("选中数", len(selected)),
		zap.Float64("累计剩余容量", acc))
	return selected
}

// ----- 阶段一：初始联调路径构建 -----
func (s *ThreeStageLoadSplitter) buildInitialPaths(activePaths []*dto2.TieSwitchPath) {
	sorted := make([]*dto2.TieSwitchPath, len(activePaths))
	copy(sorted, activePaths)
	sort.Slice(sorted, func(i, j int) bool {
		if sorted[i].RemainingCapacity != sorted[j].RemainingCapacity {
			return sorted[i].RemainingCapacity > sorted[j].RemainingCapacity
		}
		return sorted[i].Block.BlockNo < sorted[j].Block.BlockNo
	})

	for _, tiePath := range sorted {
		var path []*dto2.MinTransferBlock
		cur := tiePath.Block
		visitedInPath := make(map[*dto2.MinTransferBlock]struct{})

		for cur != nil {
			if _, exists := visitedInPath[cur]; exists {
				log.Error("循环引用块", zap.Int("blockNo", cur.BlockNo))
				break
			}
			if cur.IsAllocated() && cur != tiePath.Block {
				log.Debug("块已分配，停止初始路径追溯", zap.Int("blockNo", cur.BlockNo))
				break
			}
			if s.isBlockInOtherInitialPath(cur, tiePath, activePaths) {
				log.Debug("块已属其他初始路径，停止", zap.Int("blockNo", cur.BlockNo))
				break
			}
			path = append(path, cur)
			cur.AddInitialPathId(tiePath.TieId)
			if cur == s.topoContext.RootBlock {
				break
			}
			cur = cur.ParentBlock
		}
		tiePath.InitialPathBlocks = path
		tiePath.CalculateInitialLoad()
		log.Info("路径初始构建",
			zap.String("tieId", tiePath.TieId),
			zap.Int("块数", len(path)),
			zap.Float64("初始负荷", tiePath.InitialLoad))
	}

	if len(s.topoContext.NoInitialPathSet) == 0 {
		s.initNoInitialPathSet()
	}
}

func (s *ThreeStageLoadSplitter) isBlockInOtherInitialPath(block *dto2.MinTransferBlock, exclude *dto2.TieSwitchPath, activePaths []*dto2.TieSwitchPath) bool {
	for _, t := range activePaths {
		if t == exclude {
			continue
		}
		for _, b := range t.InitialPathBlocks {
			if b == block {
				return true
			}
		}
	}
	return false
}

func (s *ThreeStageLoadSplitter) initNoInitialPathSet() {
	for _, block := range s.topoContext.BlockMap {
		if !block.IsNoTieBlock() {
			continue
		}
		inAny := false
		for _, t := range s.topoContext.TiePathList {
			for _, b := range t.InitialPathBlocks {
				if b == block {
					inAny = true
					break
				}
			}
			if inAny {
				break
			}
		}
		if !inAny {
			s.topoContext.NoInitialPathSet[block] = struct{}{}
		}
	}
	log.Info("无联络集合初始化", zap.Int("块数量", len(s.topoContext.NoInitialPathSet)))
}

// ----- 阶段二：分配 -----
func (s *ThreeStageLoadSplitter) secondStageAllocation(activePaths []*dto2.TieSwitchPath) {
	sorted := make([]*dto2.TieSwitchPath, len(activePaths))
	copy(sorted, activePaths)
	sort.Slice(sorted, func(i, j int) bool {
		if sorted[i].RemainingCapacity != sorted[j].RemainingCapacity {
			return sorted[i].RemainingCapacity < sorted[j].RemainingCapacity
		}
		if sorted[i].InitialLoad != sorted[j].InitialLoad {
			return sorted[i].InitialLoad < sorted[j].InitialLoad
		}
		return sorted[i].Block.BlockNo < sorted[j].Block.BlockNo
	})

	for _, tiePath := range sorted {
		s.allocateFromTie(tiePath, false, activePaths)
		s.releaseUnallocatedBlocks(tiePath)
	}
}

func (s *ThreeStageLoadSplitter) releaseUnallocatedBlocks(tiePath *dto2.TieSwitchPath) {
	for _, block := range tiePath.InitialPathBlocks {
		if !block.IsAllocated() {
			s.topoContext.AddToNoInitialPathSet(block)
		}
	}
}

// ----- 核心分配方法 -----
func (s *ThreeStageLoadSplitter) allocateFromTie(tiePath *dto2.TieSwitchPath, isExtension bool, activePaths []*dto2.TieSwitchPath) {
	curBlock := tiePath.Block

	if !curBlock.IsAllocated() {
		if !isExtension && s.isBlockInOtherInitialPath(curBlock, tiePath, activePaths) {
			log.Debug("出发块属其他初始路径，停止", zap.Int("blockNo", curBlock.BlockNo))
			return
		}
		if tiePath.RemainingCapacity < curBlock.BlockLoad {
			log.Warn("路径容量不足以带出发块负荷",
				zap.String("tieId", tiePath.TieId),
				zap.Float64("剩余容量", tiePath.RemainingCapacity),
				zap.Int("blockNo", curBlock.BlockNo),
				zap.Float64("块负荷", curBlock.BlockLoad))
			return
		}
		s.allocateBlock(tiePath, curBlock)
	}

	activeTieIds := make(map[string]struct{})
	for _, p := range activePaths {
		activeTieIds[p.TieId] = struct{}{}
	}

	for tiePath.HasRemainingCapacity() {
		parent := curBlock.ParentBlock
		if parent == nil {
			break
		}

		if !isExtension {
			isOtherTieSwitch := parent.TieSwitchId != "" &&
				parent.TieSwitchId != tiePath.TieId &&
				func() bool { _, ok := activeTieIds[parent.TieSwitchId]; return ok }()

			if isOtherTieSwitch {
				regionLoad := s.calculateConnectedUnallocatedLoad(parent)
				if tiePath.RemainingCapacity < regionLoad {
					log.Info("路径在块处剩余容量不足以覆盖连通区域，停止",
						zap.String("tieId", tiePath.TieId),
						zap.Int("blockNo", parent.BlockNo),
						zap.Float64("剩余容量", tiePath.RemainingCapacity),
						zap.Float64("区域负荷", regionLoad))
					break
				}
				log.Debug("路径在块处剩余容量可覆盖区域，允许占用",
					zap.String("tieId", tiePath.TieId),
					zap.Int("blockNo", parent.BlockNo),
					zap.Float64("剩余容量", tiePath.RemainingCapacity),
					zap.Float64("区域负荷", regionLoad))
			} else {
				if s.isBlockInOtherInitialPath(parent, tiePath, activePaths) {
					log.Debug("第二阶段：块属于其他初始路径（非联络开关），直接停止",
						zap.Int("blockNo", parent.BlockNo))
					break
				}
			}
		}

		if parent.IsAllocated() {
			log.Debug("块已分配，停止", zap.Int("blockNo", parent.BlockNo))
			break
		}

		totalZone := make(map[*dto2.MinTransferBlock]struct{})
		totalZoneLoad := 0.0

		for _, child := range parent.ChildrenBlocks {
			isOtherActiveTie := child.TieSwitchId != "" &&
				child.TieSwitchId != tiePath.TieId &&
				func() bool { _, ok := activeTieIds[child.TieSwitchId]; return ok }()

			var zone []*dto2.MinTransferBlock
			if isOtherActiveTie {
				zone = s.collectDownstreamUnallocatedZone(child)
			} else {
				zone = s.collectUnallocatedNoInitialZone(child)
			}

			for _, zb := range zone {
				if _, exists := totalZone[zb]; !exists {
					totalZone[zb] = struct{}{}
					totalZoneLoad += zb.BlockLoad
				}
			}
		}

		if len(totalZone) > 0 {
			if tiePath.RemainingCapacity < totalZoneLoad {
				log.Info("路径剩余容量小于区域负荷，停止",
					zap.String("tieId", tiePath.TieId),
					zap.Float64("剩余容量", tiePath.RemainingCapacity),
					zap.Float64("区域负荷", totalZoneLoad))
				break
			}
			for zb := range totalZone {
				if !tiePath.HasRemainingCapacity() {
					break
				}
				s.allocateBlock(tiePath, zb)
			}
		}

		if tiePath.RemainingCapacity >= parent.BlockLoad {
			s.allocateBlock(tiePath, parent)
			curBlock = parent
		} else {
			break
		}
	}
}

// ----- 辅助方法 -----
func (s *ThreeStageLoadSplitter) collectDownstreamUnallocatedZone(startBlock *dto2.MinTransferBlock) []*dto2.MinTransferBlock {
	if startBlock == nil || startBlock.IsAllocated() {
		return nil
	}
	var zone []*dto2.MinTransferBlock
	stack := []*dto2.MinTransferBlock{startBlock}
	visited := make(map[*dto2.MinTransferBlock]struct{})

	for len(stack) > 0 {
		cur := stack[len(stack)-1]
		stack = stack[:len(stack)-1]

		if cur == nil || cur.IsAllocated() {
			continue
		}
		if _, exists := visited[cur]; exists {
			continue
		}
		visited[cur] = struct{}{}
		zone = append(zone, cur)

		for _, child := range cur.ChildrenBlocks {
			if child != nil && !child.IsAllocated() {
				stack = append(stack, child)
			}
		}
	}
	return zone
}

func (s *ThreeStageLoadSplitter) calculateConnectedUnallocatedLoad(startBlock *dto2.MinTransferBlock) float64 {
	if startBlock == nil || startBlock.IsAllocated() {
		return 0
	}
	total := 0.0
	stack := []*dto2.MinTransferBlock{startBlock}
	visited := make(map[*dto2.MinTransferBlock]struct{})

	for len(stack) > 0 {
		cur := stack[len(stack)-1]
		stack = stack[:len(stack)-1]

		if cur == nil || cur.IsAllocated() {
			continue
		}
		if _, exists := visited[cur]; exists {
			continue
		}
		visited[cur] = struct{}{}
		total += cur.BlockLoad

		if cur.ParentBlock != nil && !cur.ParentBlock.IsAllocated() {
			stack = append(stack, cur.ParentBlock)
		}
		for _, child := range cur.ChildrenBlocks {
			if child != nil && !child.IsAllocated() {
				stack = append(stack, child)
			}
		}
	}
	return total
}

func (s *ThreeStageLoadSplitter) collectUnallocatedNoInitialZone(start *dto2.MinTransferBlock) []*dto2.MinTransferBlock {
	if start == nil || start.IsAllocated() {
		return nil
	}
	var zone []*dto2.MinTransferBlock
	stack := []*dto2.MinTransferBlock{start}
	visited := make(map[*dto2.MinTransferBlock]struct{})

	for len(stack) > 0 {
		b := stack[len(stack)-1]
		stack = stack[:len(stack)-1]

		if b.IsAllocated() {
			continue
		}
		if _, exists := visited[b]; exists {
			continue
		}
		visited[b] = struct{}{}
		zone = append(zone, b)

		for _, child := range b.ChildrenBlocks {
			stack = append(stack, child)
		}
	}
	return zone
}

func (s *ThreeStageLoadSplitter) allocateBlock(tiePath *dto2.TieSwitchPath, block *dto2.MinTransferBlock) {
	if block == nil || block.IsAllocated() {
		return
	}
	tiePath.AllocateBlock(block)
	s.topoContext.RemoveFromNoInitialPathSet(block)
	log.Debug("路径分配块",
		zap.String("tieId", tiePath.TieId),
		zap.Int("blockNo", block.BlockNo),
		zap.Float64("块负荷", block.BlockLoad),
		zap.Float64("剩余容量", tiePath.RemainingCapacity))
}

func (s *ThreeStageLoadSplitter) printAllocationResult() {
	total := len(s.topoContext.BlockMap)
	allocated := len(s.topoContext.GetAllocatedBlocks())
	unalloc := total - allocated
	log.Info("分配结果统计",
		zap.Int("总块数", total),
		zap.Int("已分配", allocated),
		zap.Int("未分配", unalloc))

	for _, p := range s.topoContext.TiePathList {
		used := p.TotalCapacity - p.RemainingCapacity
		log.Info("路径分配详情",
			zap.String("tieId", p.TieId),
			zap.Int("分配块数", len(p.AllocatedBlocks)),
			zap.Float64("使用容量", used),
			zap.Float64("总容量", p.TotalCapacity))
	}

	if unalloc > 0 {
		ids := make([]int, 0, unalloc)
		for _, b := range s.topoContext.GetUnallocatedBlocks() {
			ids = append(ids, b.BlockNo)
		}
		sort.Ints(ids)
		log.Warn("未分配块列表", zap.Ints("blockNos", ids))
	}
}

// GetUnallocatedBlocks 获取未分配块列表
func (s *ThreeStageLoadSplitter) GetUnallocatedBlocks() []*dto2.MinTransferBlock {
	if s.topoContext == nil {
		return nil
	}
	return s.topoContext.GetUnallocatedBlocks()
}

// GetTopoContext 获取拓扑上下文
func (s *ThreeStageLoadSplitter) GetTopoContext() *dto2.TopoGraphContext {
	return s.topoContext
}

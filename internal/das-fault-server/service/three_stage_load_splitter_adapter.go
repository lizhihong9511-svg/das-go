package service

import (
	"git.utapp.cn/das-go/internal/das-fault-server/api"
	"git.utapp.cn/das-go/internal/das-fault-server/service/load_transfer/dto"
	graphapi "git.utapp.cn/das-go/internal/das-graph-server/api"
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/log"
	"go.uber.org/zap"
)

/**
 * @author wangshuo1
 * @time 2026/6/12 09:35
 * @desc
 * @version 1.0
 */

// ThreeStageLoadSplitterAdapter 三阶段负荷分配算法适配器
type ThreeStageLoadSplitterAdapter struct {
	splitter            *ThreeStageLoadSplitter
	routeAndBlock       *dto.RouteAndBlock
	allFeedSwitchDTOMap map[string]*graphapi.SwitchDTO
	faLoadTransferDto   *api.FaLoadTransferDTO
	transBlockNo        int
}

// NewThreeStageLoadSplitterAdapter 创建适配器
func NewThreeStageLoadSplitterAdapter() *ThreeStageLoadSplitterAdapter {
	return &ThreeStageLoadSplitterAdapter{
		splitter: NewThreeStageLoadSplitter(),
	}
}

// ExecuteLoadTransfer 执行负荷分配（适配现有数据结构）
func (a *ThreeStageLoadSplitterAdapter) ExecuteLoadTransfer(
	minTransferBlocks []*dto.MinTransferBlock,
	distinctPowerSourceMap map[string]*dto.RouteInfo,
	allFeedSwitchDTOMap map[string]*graphapi.SwitchDTO,
	routeAndBlock *dto.RouteAndBlock,
	faLoadTransferDto *api.FaLoadTransferDTO,
	transBlockNo int) {

	a.allFeedSwitchDTOMap = allFeedSwitchDTOMap
	a.routeAndBlock = routeAndBlock
	a.faLoadTransferDto = faLoadTransferDto
	a.transBlockNo = transBlockNo

	log.Info("========== 三阶段负荷分配适配器开始 ==========")

	context := a.buildTopoContext(minTransferBlocks, distinctPowerSourceMap)

	a.splitter.Execute(context)

	log.Info("========== 三阶段负荷分配适配器结束 ==========")
}

// buildTopoContext 构建拓扑上下文
func (a *ThreeStageLoadSplitterAdapter) buildTopoContext(
	minTransferBlocks []*dto.MinTransferBlock,
	distinctPowerSourceMap map[string]*dto.RouteInfo) *dto.TopoGraphContext {

	context := dto.NewTopoGraphContext()

	for _, block := range minTransferBlocks {
		context.AddBlock(block)
	}

	context.BuildParentChildRelations()

	if distinctPowerSourceMap != nil {
		for powerSourceId, routeInfo := range distinctPowerSourceMap {
			tiePath := a.createTieSwitchPath(powerSourceId, routeInfo, context)
			if tiePath != nil {
				context.AddTiePath(tiePath)
			}
		}
	}

	return context
}

// createTieSwitchPath 创建联络开关路径
func (a *ThreeStageLoadSplitterAdapter) createTieSwitchPath(
	powerSourceId string,
	routeInfo *dto.RouteInfo,
	context *dto.TopoGraphContext) *dto.TieSwitchPath {

	if routeInfo == nil {
		log.Warn("创建联络路径失败，RouteInfo为空", zap.String("powerSourceId", powerSourceId))
		return nil
	}

	tieSwitchId := routeInfo.StrRutDevId
	capacity := routeInfo.Ffdryb

	tieBlock := a.findTieSwitchBlockInContext(tieSwitchId, context)
	if tieBlock == nil {
		log.Warn("未找到联络开关所在块", zap.String("tieSwitchId", tieSwitchId))
		return nil
	}

	tiePath := dto.NewTieSwitchPath(tieSwitchId, tieBlock, capacity)
	tiePath.Block.TransferPathId = routeInfo.StrFeederId

	return tiePath
}

// findTieSwitchBlockInContext 在拓扑上下文中查找联络开关所在块
func (a *ThreeStageLoadSplitterAdapter) findTieSwitchBlockInContext(
	tieSwitchId string,
	context *dto.TopoGraphContext) *dto.MinTransferBlock {

	for _, block := range context.BlockMap {
		if len(block.BoundaryDevices) > 0 {
			if _, ok := block.BoundaryDevices[tieSwitchId]; ok {
				return block
			}
		}
		if len(block.Devices) > 0 {
			if _, ok := block.Devices[tieSwitchId]; ok {
				return block
			}
		}
	}
	return nil
}

// generateOperationTickets 生成操作票
func (a *ThreeStageLoadSplitterAdapter) generateOperationTickets(
	context *dto.TopoGraphContext,
	distinctPowerSourceMap map[string]*dto.RouteInfo) {

	log.Info("生成操作票...")

	for _, tiePath := range context.TiePathList {
		routeInfo := distinctPowerSourceMap[tiePath.TieId]
		if routeInfo == nil {
			continue
		}

		for _, block := range tiePath.AllocatedBlocks {
			a.generateMultiPathOperationTickets(
				block,
				routeInfo,
				a.routeAndBlock,
				a.allFeedSwitchDTOMap,
				a.faLoadTransferDto,
				a.transBlockNo,
				tiePath.TieId,
			)
		}

		totalAssignedLoad := 0.0
		for _, block := range tiePath.AllocatedBlocks {
			totalAssignedLoad += block.BlockLoad
		}
		routeInfo.Fcurfuk = routeInfo.Fcurfuk + totalAssignedLoad
		routeInfo.Ffdryb = routeInfo.FfdrMaxCur - routeInfo.Fcurfuk

		log.Info("路径处理完成",
			zap.String("tieId", tiePath.TieId),
			zap.Int("分配块数", len(tiePath.AllocatedBlocks)),
			zap.Float64("总负荷", totalAssignedLoad),
			zap.Float64("负载率", a.calculateLoadRate(routeInfo)))
	}
}

// calculateLoadRate 计算负载率
func (a *ThreeStageLoadSplitterAdapter) calculateLoadRate(routeInfo *dto.RouteInfo) float64 {
	if routeInfo.FfdrMaxCur <= 0 {
		return 0
	}
	return (routeInfo.Fcurfuk / routeInfo.FfdrMaxCur) * 100
}

// generateMultiPathOperationTickets 生成多路径操作票
func (a *ThreeStageLoadSplitterAdapter) generateMultiPathOperationTickets(block *dto.MinTransferBlock,
	routeInfo *dto.RouteInfo,
	routeAndBlock *dto.RouteAndBlock,
	allFeedSwitchDTOMap map[string]*graphapi.SwitchDTO,
	faLoadTransferDto *api.FaLoadTransferDTO,
	transBlockNo int,
	powerSourceId string) {

	// 调用原有的操作票生成逻辑
	// 这里需要根据实际情况实现或调用现有方法
	log.Debug("生成操作票",
		zap.Int("块编号", block.BlockNo),
		zap.String("powerSourceId", powerSourceId))
}

// GetUnallocatedBlocks 获取未分配块列表
func (a *ThreeStageLoadSplitterAdapter) GetUnallocatedBlocks() []*dto.MinTransferBlock {
	return a.splitter.GetUnallocatedBlocks()
}

// GetTopoContext 获取拓扑上下文
func (a *ThreeStageLoadSplitterAdapter) GetTopoContext() *dto.TopoGraphContext {
	return a.splitter.GetTopoContext()
}

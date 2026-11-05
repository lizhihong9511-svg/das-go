package service

import (
	"context"
	"fmt"

	"git.utapp.cn/das-go/internal/das-fault-server/store"
	"git.utapp.cn/das-go/internal/das-fault-server/utils"
	graphapi "git.utapp.cn/das-go/internal/das-graph-server/api"
	"git.utapp.cn/das-go/internal/pkg/code"
	"git.utapp.cn/das-go/internal/pkg/httpclient"
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/errors"
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/log"
	"github.com/redis/go-redis/v9"
	"go.uber.org/zap"
)

/**
 * @author wangshuo1
 * @time 2026/6/2 15:30
 * @desc
 * @version 1.0
 */

// FaultAreaColorService 故障区域着色接口
type FaultAreaColorService interface {
	GetAreaColor(ctx context.Context, faultId string, colorType int) ([]string, error)
}

type faultAreaColorService struct {
	faultRecoveryRecordService FaultRecoveryRecordService
	faultProcessRecordService  FaultProcessRecordService
	faultRecoveryRecordRepo    store.FaultRecoveryRecordRepository
	operationRepo              store.OperationRepository
	topoService                httpclient.TopoAnalysisService
	redisClientDB1             *redis.Client
	faBasicFunction            *FaBasicFunction
}

// newFaultAreaColorService 构造函数
func newFaultAreaColorService(
	faultRecoveryRecordService FaultRecoveryRecordService,
	faultProcessRecordService FaultProcessRecordService,
	faultRecoveryRecordRepo store.FaultRecoveryRecordRepository,
	operationRepo store.OperationRepository,
	topoService httpclient.TopoAnalysisService,
	faBasicFunction *FaBasicFunction) (*faultAreaColorService, error) {

	redisDB1, err := utils.RedisDB("DB1")
	if err != nil {
		return nil, fmt.Errorf("init redis db1 failed: %w", err)
	}

	return &faultAreaColorService{
		faultRecoveryRecordService: faultRecoveryRecordService,
		faultProcessRecordService:  faultProcessRecordService,
		faultRecoveryRecordRepo:    faultRecoveryRecordRepo,
		operationRepo:              operationRepo,
		topoService:                topoService,
		redisClientDB1:             redisDB1,
		faBasicFunction:            faBasicFunction,
	}, nil
}

const (
	FstDev          = "FstDev"
	CriticalDev     = "CriticalDev"
	FaultAreaAllDev = "faultAreaAllDEV"
	FaultLoadDev    = "faultLoadDEV"
)

func (s *faultAreaColorService) GetAreaColor(ctx context.Context,
	faultId string, colorType int) ([]string, error) {

	// ========== 1. 参数校验 ==========
	if faultId == "" || colorType == 0 {
		log.Error("入参不合法", zap.String("faultId", faultId), zap.Int("type", colorType))
		return nil, errors.WithCode(code.ErrBusinessCode, "入参不合法")
	}

	// ========== 2. 故障记录判空 ==========
	faultRecoveryRecord, err := s.faultRecoveryRecordRepo.GetFaultRecoveryRecordByFaultId(ctx, faultId)
	if err != nil || faultRecoveryRecord == nil {
		log.Error("查询故障记录失败", zap.String("faultId", faultId))
		return nil, errors.WithCode(code.ErrBusinessCode, "查询故障记录失败：%v", err)
	}

	feederId := faultRecoveryRecord.FeederId
	if feederId == "" {
		log.Error("feederId为空", zap.String("faultId", faultId))
		return nil, errors.WithCode(code.ErrBusinessCode, "feederId为空")
	}

	graphId := faultRecoveryRecord.GraphId
	if graphId == 0 {
		log.Error("graphId为空", zap.String("faultId", faultId))
		return nil, errors.WithCode(code.ErrBusinessCode, "graphId为空")
	}

	areaInfoMap, err := s.faBasicFunction.GetFaultAreaInfo(ctx, faultId)
	if err != nil {
		log.Error("Redis故障信息查询失败", zap.String("faultId", faultId), zap.Any("error", err))
		return nil, errors.WithCode(code.ErrBusinessCode, "Redis故障信息查询失败：%v", err)
	}

	firstDevSet := areaInfoMap[FstDev]
	criticalDevSet := areaInfoMap[CriticalDev]
	faultAreaAllDEV := areaInfoMap[FaultAreaAllDev]
	faultLoadDEV := areaInfoMap[FaultLoadDev]
	log.Infof("firstDevSet:%v, criticalDevSet:%v, faultAreaAllDEV:%v, faultLoadDEV:%v",
		firstDevSet, criticalDevSet, faultAreaAllDEV, faultLoadDEV)

	// ========== colorType == 1: 故障区间 ==========
	if colorType == 1 {
		return extractIds(faultAreaAllDEV), nil
	}

	// 查询出线开关
	outputSwitch, err := s.topoService.QueryOutputSwitchByFeederId(ctx, feederId)
	if err != nil {
		log.Error("获取出线开关异常", zap.Error(err))
		return nil, errors.WithCode(code.ErrBusinessCode, "获取出线开关异常：%v", err)
	}
	if outputSwitch == nil || outputSwitch.ID == "" {
		log.Error("出线开关不存在", zap.String("feederId", feederId))
		return nil, errors.WithCode(code.ErrBusinessCode, "出线开关不存在")
	}

	//  拓扑数据
	graphFaData, err := s.topoService.QueryOneFeedRelatedBySwitchId(ctx, feederId, outputSwitch.ID)
	if err != nil {
		log.Error("获取拓扑关系数据异常", zap.Error(err))
		return nil, errors.WithCode(code.ErrBusinessCode, "获取拓扑关系数据异常：%v", err)
	}
	if graphFaData == nil {
		log.Error("GraphFaData为空", zap.String("feederId", feederId))
		return nil, errors.WithCode(code.ErrBusinessCode, "GraphFaData为空")
	}
	parentMap := graphFaData.ParentMap
	adjacencyMap := graphFaData.AdjacencyMap
	nodeMap := graphFaData.Nodes

	// ========== colorType == 2: 故障上游 ==========
	if colorType == 2 {
		faultUpstreamEquipments := make([]*graphapi.SwitchDTO, 0, len(firstDevSet))
		for _, switchDTO := range firstDevSet {
			upstreamEquipments := utils.FindUpstreamEquipments(parentMap, nodeMap, switchDTO)
			if upstreamEquipments == nil {
				log.Error("上游设备遍历异常", zap.String("switchId", switchDTO.ID))
				return nil, errors.WithCode(code.ErrBusinessCode, "上游设备遍历异常：%v", err)
			}
			for _, equipment := range upstreamEquipments {
				if equipment != nil && equipment.ID != "" {
					faultUpstreamEquipments = append(faultUpstreamEquipments, equipment)
				}
			}
		}

		log.Info("上游设备数量", zap.Int("count", len(faultUpstreamEquipments)))
		return extractIds(faultUpstreamEquipments), nil
	}

	// ========== colorType == 3: 故障下游 ==========
	if colorType == 3 {
		tailDevSet := make(map[string]*graphapi.SwitchDTO)
		for _, sw := range criticalDevSet {
			if !utils.ContainsByFunc(firstDevSet, func(item *graphapi.SwitchDTO) bool {
				return item.ID == sw.ID
			}) {
				tailDevSet[sw.ID] = sw
			}
		}

		if len(tailDevSet) == 0 {
			for _, sw := range firstDevSet {
				tailDevSet[sw.ID] = sw
			}
		}

		// 遍历 tailDevSet，汇总下游设备（map 去重）
		faultDownstreamEquipments := make([]*graphapi.SwitchDTO, 0, len(tailDevSet))
		for _, switchDTO := range tailDevSet {
			downstreamEquipments := utils.FindDownstreamEquipments(adjacencyMap, nodeMap, switchDTO)
			if downstreamEquipments == nil {
				log.Error("下游设备遍历异常", zap.String("switchDTO.ID", switchDTO.ID))
				return nil, errors.WithCode(code.ErrBusinessCode, "下游设备遍历异常：%v", err)
			}
			for _, e := range downstreamEquipments {
				if e != nil && e.ID != "" {
					faultDownstreamEquipments = append(faultDownstreamEquipments, e)
				}
			}
		}

		log.Info("下游设备数量", zap.Int("count", len(faultDownstreamEquipments)))
		return extractIds(faultDownstreamEquipments), nil
	}

	// ========== colorType == 4: 故障负荷设备 ==========
	if colorType == 4 {
		faultLoadDEV := areaInfoMap[FaultLoadDev]
		log.Info("故障负荷设备数量", zap.Int("count", len(faultLoadDEV)))
		return extractIds(faultLoadDEV), nil
	}

	return nil, nil
}

func extractIds(switches []*graphapi.SwitchDTO) []string {
	ids := make([]string, 0, len(switches))
	for _, s := range switches {
		if s != nil {
			ids = append(ids, s.ID)
		}
	}
	return ids
}

package service

import (
	"context"
	"fmt"

	"git.utapp.cn/das-go/internal/das-fault-server/constant"
	"git.utapp.cn/das-go/internal/das-fault-server/store"
	"git.utapp.cn/das-go/internal/das-fault-server/utils"
	graphapi "git.utapp.cn/das-go/internal/das-graph-server/api"
	"git.utapp.cn/das-go/internal/pkg/httpclient"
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
}

// newFaultAreaColorService 构造函数（和你们项目风格完全一致）
func newFaultAreaColorService(
	faultRecoveryRecordService FaultRecoveryRecordService,
	faultProcessRecordService FaultProcessRecordService,
	faultRecoveryRecordRepo store.FaultRecoveryRecordRepository,
	operationRepo store.OperationRepository,
	topoService httpclient.TopoAnalysisService) (*faultAreaColorService, error) {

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
		return nil, nil
	}

	// ========== 2. 故障记录判空 ==========
	faultRecoveryRecord, err := s.faultRecoveryRecordRepo.GetFaultRecoveryRecordByFaultId(ctx, faultId)
	if err != nil || faultRecoveryRecord == nil {
		log.Error("故障记录不存在", zap.String("faultId", faultId))
		return nil, nil
	}

	feederId := faultRecoveryRecord.FeederId
	if feederId == "" {
		log.Error("feederId为空", zap.String("faultId", faultId))
		return nil, nil
	}

	graphId := faultRecoveryRecord.GraphId
	if graphId == 0 {
		log.Error("graphId为空", zap.String("faultId", faultId))
		return nil, nil
	}

	redisClient := s.redisClientDB1
	areaInfoMap, err := utils.GetFaultAreaInfo(ctx, faultId, redisClient)
	if err != nil {
		log.Error("Redis故障信息查询失败", zap.String("faultId", faultId), zap.Any("error", err))
		return nil, err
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
	outputSwitch, err := s.topoService.QueryOutputSwitchByFeederId(feederId)
	if err != nil {
		log.Error("获取出线开关异常", zap.Error(err))
		return nil, nil
	}
	if outputSwitch == nil || outputSwitch.ID == "" {
		log.Error("出线开关不存在", zap.String("feederId", feederId))
		return nil, nil
	}

	//  拓扑数据
	graphFaData, err := s.topoService.QueryOneFeedRelatedBySwitchId(feederId, outputSwitch.ID, constant.REAL_TIME_STATE)
	if err != nil {
		log.Error("获取拓扑关系数据异常", zap.Error(err))
		return nil, nil
	}
	if graphFaData == nil {
		log.Error("GraphFaData为空", zap.String("feederId", feederId))
		return nil, nil
	}

	// ========== colorType == 2: 故障上游 ==========
	if colorType == 2 {
		parentMap := graphFaData.ParentMap

		faultUpstreamEquipments := make([]*graphapi.SwitchDTO, 0, len(firstDevSet))
		for _, switchDTO := range firstDevSet {
			upstreamEquipments := utils.FindUpstreamEquipments(parentMap, switchDTO)
			if upstreamEquipments == nil {
				log.Error("上游设备遍历异常", zap.String("switchId", switchDTO.ID))
				return nil, nil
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
		adjacencyMap := graphFaData.AdjacencyMap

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
			downstreamEquipments := utils.FindDownstreamEquipments(adjacencyMap, switchDTO)
			if downstreamEquipments == nil {
				log.Error("下游设备遍历异常", zap.String("switchDTO.ID", switchDTO.ID))
				return nil, nil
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

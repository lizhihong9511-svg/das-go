package service

import (
	"context"
	"fmt"
	"math"
	"time"

	"git.utapp.cn/das-go/internal/das-fault-server/constant"
	"git.utapp.cn/das-go/internal/das-fault-server/store"
	"git.utapp.cn/das-go/internal/das-fault-server/utils"
	"git.utapp.cn/das-go/internal/pkg/code"
	"git.utapp.cn/das-go/internal/pkg/httpclient"
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/errors"
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/log"
	"github.com/redis/go-redis/v9"
)

/**
 * @author wangshuo1
 * @time 2026/6/22 09:48
 * @desc
 * @version 1.0
 */

// 重试配置常量
const (
	BaseRetryIntervalMs = 5000  // 基础重试间隔5秒
	MaxRetryIntervalMs  = 30000 // 最大重试间隔30秒
	MaxRetryCount       = 10    // 最大重试次数
)

// FaultDelayProcessService 故障延迟处理服务
type FaultDelayProcessService interface {
	DelayProcessRun(ctx context.Context) error
}

type faultDelayProcessService struct {
	faultProcessRecordService FaultProcessRecordService
	operationRepo             store.OperationRepository
	topoService               httpclient.TopoAnalysisService
	yfkHttpClient             httpclient.YfkHttpClient
	redisClientDB1            *redis.Client
}

func newFaultDelayProcessService(
	faultProcessRecordService FaultProcessRecordService,
	operationRepo store.OperationRepository,
	topoService httpclient.TopoAnalysisService,
	yfkHttpClient httpclient.YfkHttpClient) (*faultDelayProcessService, error) {

	redisDB1, err := utils.RedisDB("DB1")
	if err != nil {
		return nil, errors.WithCode(code.ErrBusinessCode, "init redis db1 failed: %v", err)
	}
	return &faultDelayProcessService{
		faultProcessRecordService: faultProcessRecordService,
		operationRepo:             operationRepo,
		topoService:               topoService,
		yfkHttpClient:             yfkHttpClient,
		redisClientDB1:            redisDB1,
	}, nil
}

func (s *faultDelayProcessService) DelayProcessRun(ctx context.Context) error {
	now := time.Now().UnixMilli()

	// 1. 获取 score <= 当前时间 的所有故障ID（按score升序，即时间早的优先）
	members, err := s.redisClientDB1.ZRangeByScore(ctx, constant.FA_LOAD_TRANSFER_DELAY_RETRY, &redis.ZRangeBy{
		Min:    "0",
		Max:    fmt.Sprintf("%d", now),
		Offset: 0,
		Count:  -1,
	}).Result()
	if err != nil {
		log.Errorf("查询延迟重试故障记录异常: %v", err)
		return errors.WithCode(code.ErrBusinessCode, "查询延迟重试故障记录异常: %v", err)
	}
	if len(members) == 0 {
		log.Warnf("查询延迟重试故障为空: %v", err)
		return nil
	}

	// 遍历处理每个就绪故障
	for _, faultId := range members {
		_ = s.handleSingleFault(ctx, faultId, now)
	}

	return nil
}

// handleSingleFault 单个故障重试处理
func (s *faultDelayProcessService) handleSingleFault(ctx context.Context, faultId string, now int64) error {
	defer func() {
		if err := recover(); err != nil {
			log.Errorf("故障[%s]处理发生panic: %v", faultId, err)
		}
	}()

	redisClient := s.redisClientDB1

	//faultRecord := utils.GetSingleFaultRecordTable(ctx, faultId, redisClient)

	//feederId := faultRecord.FeederID

	// 调用Dubbo查询邻接拓扑
	//_, err := s.topoService.QueryAdjacentFaGraphAndFeederTopology(feederId, constant.REAL_TIME_STATE)
	//if err != nil {
	//	log.Errorf("故障[%s]查询拓扑调用异常: %v", faultId, err)
	//	s.retryWithException(faultId, now)
	//	return errors.WithCode(code.ErrBusinessCode, "故障[%s]查询拓扑调用异常: %v", faultId, err)
	//}
	_ = s.faultProcessRecordService.LoadTransfer(ctx, faultId)

	// 查询正在执行的负荷转供、故障隔离操作
	opList, err := s.operationRepo.GetOperationListByFaultId(ctx, faultId)
	if err != nil {
		log.Errorf("故障[%s]查询操作记录异常: %v", faultId, err)
		_ = s.retryWithException(ctx, faultId, now)
		return errors.WithCode(code.ErrBusinessCode, "故障[%s]查询操作记录异常: %v", faultId, err)
	}
	anyLocked := len(opList) > 0

	if anyLocked {
		// 馈线占用，递进重试
		retryCount := s.incrementRetryCount(ctx, faultId)
		if retryCount > MaxRetryCount {
			log.Warnf("延迟故障[%s]重试次数超限(>%d次)，移出队列，需人工介入", faultId, MaxRetryCount)
			_ = redisClient.ZRem(ctx, constant.FA_LOAD_TRANSFER_DELAY_RETRY, faultId).Err()
			s.clearRetryCount(ctx, faultId)
		} else {
			delayMs := int64(math.Min(float64(BaseRetryIntervalMs*retryCount), float64(MaxRetryIntervalMs)))
			nextRetryTime := now + delayMs
			_ = redisClient.ZAdd(ctx, constant.FA_LOAD_TRANSFER_DELAY_RETRY, redis.Z{
				Score:  float64(nextRetryTime),
				Member: faultId,
			}).Err()
			log.Warnf("延迟故障[%s]仍被占用，第%d次重试，延后%dms，下次重试时间：%d",
				faultId, retryCount, delayMs, nextRetryTime)
		}
	} else {
		// 无锁定，执行负荷转供
		log.Warnf("延迟故障[%s]对侧馈线已释放，开始重新执行负荷转供", faultId)
		s.clearRetryCount(ctx, faultId)
		if err := s.faultProcessRecordService.LoadTransfer(ctx, faultId); err != nil {
			log.Errorf("故障[%s]执行负荷转供异常: %v", faultId, err)
			_ = s.retryWithException(ctx, faultId, now)
			return errors.WithCode(code.ErrBusinessCode, "故障[%s]执行负荷转供异常: %v", faultId, err)
		}
		if err, _ := s.faultProcessRecordService.ExecuteScheme(ctx, faultId, 2); err != nil {
			log.Errorf("故障[%s]执行恢复方案异常: %v", faultId, err)
			_ = s.retryWithException(ctx, faultId, now)
			return errors.WithCode(code.ErrBusinessCode, "故障[%s]执行恢复方案异常: %v", faultId, err)
		}
	}
	return nil
}

// retryWithException 异常场景重试：最大延迟60s
func (s *faultDelayProcessService) retryWithException(ctx context.Context, faultId string, now int64) error {
	retryCount := s.incrementRetryCount(ctx, faultId)
	maxExceptionDelay := int64(MaxRetryIntervalMs * 2)
	delayMs := int64(math.Min(float64(BaseRetryIntervalMs*retryCount), float64(maxExceptionDelay)))
	nextRetry := now + delayMs
	err := s.redisClientDB1.ZAdd(ctx, constant.FA_LOAD_TRANSFER_DELAY_RETRY, redis.Z{
		Score:  float64(nextRetry),
		Member: faultId,
	}).Err()
	if err != nil {
		log.Errorf("故障[%s]异常重试写入ZSet失败: %v", faultId, err)
		return errors.WithCode(code.ErrBusinessCode, "故障[%s]异常重试写入ZSet失败: %v", faultId, err)
	}
	log.Warnf("延迟故障[%s]处理异常，延后%dms重试", faultId, delayMs)
	return nil
}

// incrementRetryCount 自增重试次数（Redis Hash INCR 原子操作）
func (s *faultDelayProcessService) incrementRetryCount(ctx context.Context, faultId string) int {
	hashKey := FA_RECORD + faultId
	count, _ := s.redisClientDB1.HIncrBy(ctx, hashKey, "delayRetryCount", 1).Result()
	return int(count)
}

// clearRetryCount 清空当前故障重试次数
func (s *faultDelayProcessService) clearRetryCount(ctx context.Context, faultId string) {
	hashKey := FA_RECORD + faultId
	_ = s.redisClientDB1.HDel(ctx, hashKey, "delayRetryCount").Err()
}

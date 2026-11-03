package service

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"time"

	"git.utapp.cn/das-go/internal/das-dispatch-server/api"
	"git.utapp.cn/das-go/internal/das-dispatch-server/enums"
	"git.utapp.cn/das-go/internal/das-dispatch-server/store"
)

// BalanceControlLogService 平衡控制日志服务接口
type BalanceControlLogService interface {
	// UpdateLbControlStatus 更新控制状态（含Redis结果查询）
	UpdateLbControlStatus(ctx context.Context, id string) error

	// UpdateLbControlValue 更新控制值
	UpdateLbControlValue(ctx context.Context, uuid string) error
}

// balanceControlLogService 平衡控制日志服务实现
type balanceControlLogService struct {
	repo store.BalanceControlLogRepository
}

// newBalanceControlLogService 创建平衡控制日志服务
func newBalanceControlLogService(repo store.BalanceControlLogRepository) BalanceControlLogService {
	return &balanceControlLogService{repo: repo}
}

const ytLogResultTemplate = "YT:LOG:RESULT:%s:%s"

// UpdateLbControlStatus 更新控制状态
// 方法作用：根据Redis中的执行结果更新控制日志状态
// 必要性：完成控制指令的状态追踪和结果记录
func (s *balanceControlLogService) UpdateLbControlStatus(ctx context.Context, id string) error {
	// 1. 查询控制记录
	balanceControlLog, err := s.repo.GetByID(ctx, id)
	if err != nil {
		log.Printf("查询控制记录失败: %v", err)
		return nil
	}
	if balanceControlLog == nil {
		return nil
	}

	// 2. 只有运行中的状态才需要更新
	if balanceControlLog.ControlStatus != enums.ControlStatusRun {
		return s.repo.UpdateById(ctx, balanceControlLog)
	}

	// 3. 从Redis获取执行结果
	key := fmt.Sprintf(ytLogResultTemplate, balanceControlLog.ID, balanceControlLog.ControlID)
	resultStr, err := s.getRedisValue(ctx, key)
	if err != nil || resultStr == "" {
		// Redis中没有结果，设置为超时
		balanceControlLog.ControlStatus = enums.ControlStatusTimeOut
	} else {
		// 解析结果
		var tmpPWResult api.TmpPWResult
		if err := json.Unmarshal([]byte(resultStr), &tmpPWResult); err != nil {
			log.Printf("解析Redis结果失败: %v", err)
			balanceControlLog.ControlStatus = enums.ControlStatusTimeOut
		} else {
			if tmpPWResult.Result == 1 {
				// 成功
				balanceControlLog.ControlStatus = enums.ControlStatusSuccess
				receiveTime := time.Unix(tmpPWResult.Time, 0)
				balanceControlLog.ReceiveTime = &receiveTime
				// 更新控制值
				if err := s.UpdateLbControlValue(ctx, balanceControlLog.ID); err != nil {
					log.Printf("更新控制值失败: %v", err)
				}
			} else {
				// 失败
				balanceControlLog.ControlStatus = enums.ControlStatusFail
				receiveTime := time.Unix(tmpPWResult.Time, 0)
				balanceControlLog.ReceiveTime = &receiveTime
				balanceControlLog.Reason = tmpPWResult.Reason
			}
		}
	}

	// 4. 管理器闭环不在此处处理：
	// 台区/线路下发路径均由超时回调按 manager 下全部日志聚合（courtsBalanceService.aggregateCourtsManagerStatus、
	// SensitivityLineBalanceTask.aggregateLineManagerStatus），此处仅更新单条记录状态，避免重复回写管理器。

	// 5. 更新记录
	return s.repo.UpdateById(ctx, balanceControlLog)
}

// getRedisValue 从Redis获取值
func (s *balanceControlLogService) getRedisValue(ctx context.Context, key string) (string, error) {
	if globalRedisClient == nil || globalRedisClient.Client == nil {
		return "", fmt.Errorf("redis客户端未初始化")
	}
	return globalRedisClient.Client.Get(ctx, key).Result()
}

// UpdateLbControlValue 更新控制值（将控制值设为0）
func (s *balanceControlLogService) UpdateLbControlValue(ctx context.Context, uuid string) error {
	controlLog, err := s.repo.GetByID(ctx, uuid)
	if err != nil {
		return err
	}
	controlLog.ControlValue = 0
	return s.repo.UpdateById(ctx, controlLog)
}

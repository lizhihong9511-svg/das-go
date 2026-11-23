package service

import (
	"context"
	"log"
	"time"

	"git.utapp.cn/das-go/internal/das-dispatch-server/store"
	"git.utapp.cn/das-go/internal/das-dispatch-server/utils"
)

const (
	// controlResultTimeout 回执等待截止时间：到点仍未取到结果即判定超时
	controlResultTimeout = 3 * time.Minute
)

// controlResultCheckOffsets 回执检测时间点（相对下发时刻），前密后疏
// 必要性：
//  1. 设备正常 5~20s 就能回执，若只在 60s 检测一次，结果早已写入却要等到 60s 才闭环；
//  2. 配置服务的结果 key 只保留 120 秒（config.TmpResultExpireTime，SETEX 从"写入时刻"起算），
//     所以检测点必须不晚于"回执写入后 120 秒"，否则读到的永远是空；
//  3. 前密保证快回执快速闭环，后疏覆盖链路慢、数采同步等待超时等情况，最后一点与截止时间对齐。
var controlResultCheckOffsets = []time.Duration{
	10 * time.Second,
	20 * time.Second,
	30 * time.Second,
	45 * time.Second,
	60 * time.Second,
	90 * time.Second,
	120 * time.Second,
	150 * time.Second,
	controlResultTimeout, // 180s：与 deadline 对齐，此点必然判定超时并落终态
}

// scheduleControlResultCheck 注册一条控制记录的回执检测
// 方法作用：按前密后疏的检测点读取数采回执，读到即闭环，到截止时间仍未读到才判超时
// 必要性：原先"下发后固定等 3 分钟再读一次"读到的结果早已过期，必然误判超时
// taskID：调度任务ID，同一条记录的各检测点复用同一ID（重复注册会覆盖旧任务）
// logId：控制记录ID，同时作为数采回执的 execId
// onSettled：记录进入终态后的回调（如聚合管理器状态），可为 nil
func scheduleControlResultCheck(taskID string, logId string, repo store.BalanceControlLogRepository, onSettled func(ctx context.Context)) {
	start := time.Now()
	deadline := start.Add(controlResultTimeout)
	scheduleControlResultCheckStep(taskID, logId, repo, onSettled, start, deadline, 0)
}

// scheduleControlResultCheckStep 注册第 step 个检测点，未闭环时推进到下一个检测点
func scheduleControlResultCheckStep(taskID string, logId string, repo store.BalanceControlLogRepository,
	onSettled func(ctx context.Context), start time.Time, deadline time.Time, step int) {
	// 检测点按"相对下发时刻"的绝对偏移计算，避免链式重排导致的时间漂移
	delay := time.Until(deadline)
	if step < len(controlResultCheckOffsets) {
		delay = controlResultCheckOffsets[step] - time.Since(start)
		if delay < 0 {
			delay = 0
		}
	}

	utils.GetScheduler().Schedule(taskID, delay, func() {
		// 调度器为单协程顺序执行，检测涉及数据库与Redis的IO，放到独立协程避免阻塞其它定时任务
		go func() {
			ctx := context.Background()
			settled, err := repo.SyncControlResult(ctx, logId, deadline)
			if err != nil {
				// 单次检测的IO抖动不应让日志永久停留在进行中：推进到下一个检测点自愈
				log.Printf("控制回执检测失败(将继续后续检测点): %v, logId=%s", err, logId)
				nextStep := step + 1
				if nextStep < len(controlResultCheckOffsets) {
					scheduleControlResultCheckStep(taskID, logId, repo, onSettled, start, deadline, nextStep)
				}
				return
			}
			if settled {
				if onSettled != nil {
					onSettled(ctx)
				}
				return
			}

			nextStep := step + 1
			if nextStep < len(controlResultCheckOffsets) {
				scheduleControlResultCheckStep(taskID, logId, repo, onSettled, start, deadline, nextStep)
				return
			}

			// 检测点已用尽仍未闭环（配置服务侧结果始终缺失）：按截止时间强制收口，避免日志永久停留在进行中
			log.Printf("控制回执检测已用完预定检测点仍无结果，按超时收口: logId=%s", logId)
			if _, syncErr := repo.SyncControlResult(ctx, logId, time.Now()); syncErr != nil {
				log.Printf("控制回执超时收口失败: %v, logId=%s", syncErr, logId)
				return
			}
			if onSettled != nil {
				onSettled(ctx)
			}
		}()
	})
}

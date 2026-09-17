package service

import (
	"context"
	"strings"
	"time"

	"git.utapp.cn/das-go/internal/das-config-server/model/das-yfk/tbaseequipment"
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/log"
)

// 本文件实现"服务启动时按并网点状态自动恢复各微网服务"的功能。
//
// 设计目标：
//  1. 通过配置开关 AutoRecoverOnRestart 控制，运维显式开启
//  2. 基于并网点实时遥信(connected/reliable)决策目标模式
//  3. 不持久化运行模式，避免引入新的状态一致性问题
//  4. 完全异步，不阻塞服务初始化
//  5. panic-safe，单个微网恢复失败不影响整体
//
// 决策表（来自 checkGridConnection）：
//   connected=true,  reliable=true  → 已并网    → ModeGridSOCMaintenance
//   connected=false, reliable=true  → 离网      → ModeAutoBalance
//   reliable=false                  → 遥信不可用 → 跳过

// decideModeByGridStatus 根据并网点状态决定目标运行模式
// 参数:
//
//	connected - 并网点遥信合位(true=已并网)
//	reliable  - 遥信是否可信(false=设备查询失败/点表缺失等)
//
// 返回:
//
//	mode    - 目标模式(reliable=false 时返回 "")
//	action  - 决策动作描述("start_xxx" / "skip")
func decideModeByGridStatus(connected, reliable bool) (AutoBalanceMode, string) {
	if !reliable {
		return "", "skip_unreliable"
	}
	if connected {
		return ModeGridSOCMaintenance, "start_soc_maintainup"
	}
	return ModeAutoBalance, "start_auto_balance"
}

// collectRecoverCandidates 收集需要自动恢复的微网列表
// 来源: 扫描 PV 限功率中间态 Redis key 反推(避免引入新的持久化字段)
// 优点: 复用现有 PV 持久化,零额外状态
// 返回: 去重后的 microgridMrid 列表
func (s *autoBalanceService) collectRecoverCandidates(ctx context.Context) []string {
	seen := make(map[string]struct{})

	// 扫描两类 PV 中间态 key:限功率成功 / 开关已启用
	for _, prefix := range []string{PVLimitedHashKeyPrefix, PVSwitchEnabledHashKeyPrefix} {
		keys, err := s.scanRedisKeys(ctx, prefix+"*")
		if err != nil {
			log.Warnf("扫描%s前缀失败: %v,跳过该来源", prefix, err)
			continue
		}
		for _, key := range keys {
			mrid := strings.TrimPrefix(key, prefix)
			if mrid == "" || mrid == key {
				continue // 防御: 不应出现的前缀不匹配
			}
			seen[mrid] = struct{}{}
		}
	}

	candidates := make([]string, 0, len(seen))
	for mrid := range seen {
		candidates = append(candidates, mrid)
	}
	log.Infof("自动恢复候选微网: 共%d个 (来自PV中间态key反推)", len(candidates))
	return candidates
}

// recoverMicrogridsOnStartup 服务启动时自动恢复各微网服务(主入口)
//
// 流程:
//  1. 检查配置开关 AutoRecoverOnRestart
//  2. 等待 SCADA/并网点服务就绪 (recoverStartupDelay)
//  3. 收集候选微网
//  4. 串行评估(避免启动时对 SCADA 集中压力)
//  5. 单个失败不阻塞其他
//
// 必须使用 s.ctx(服务级上下文)，不接受外部 ctx
func (s *autoBalanceService) recoverMicrogridsOnStartup(ctx context.Context) {
	if !s.autoRecoverOnRestart {
		log.Info("AutoRecoverOnRestart 未开启,跳过服务启动时自动恢复")
		return
	}

	log.Infof("服务启动自动恢复已开启,延迟%v等待SCADA/并网点服务就绪", s.recoverStartupDelay)

	// 使用独立超时 ctx,避免 s.ctx 已被 cancel 但 goroutine 仍尝试运行
	timer := time.NewTimer(s.recoverStartupDelay)
	select {
	case <-timer.C:
		// 正常超时,继续
	case <-ctx.Done():
		timer.Stop()
		log.Info("自动恢复在延迟等待阶段被取消(服务已Shutdown),退出")
		return
	}

	// 收集候选(独立 ctx,避免 SCAN 超长时阻塞)
	collectCtx, collectCancel := context.WithTimeout(ctx, 10*time.Second)
	candidates := s.collectRecoverCandidates(collectCtx)
	collectCancel()

	if len(candidates) == 0 {
		log.Info("未找到需要自动恢复的微网,跳过")
		return
	}

	// 串行评估
	var started, skipped, errored int
	for _, mg := range candidates {
		if ctx.Err() != nil {
			log.Warnf("服务已Shutdown,停止自动恢复,已处理 %d/%d 个微网",
				started+skipped+errored, len(candidates))
			return
		}

		result := s.recoverOneMicrogrid(ctx, mg)
		switch result {
		case "started":
			started++
		case "skipped":
			skipped++
		default: // "errored"
			errored++
		}
	}

	log.Infof("服务启动自动恢复完成: 启动=%d 跳过=%d 失败=%d 总数=%d",
		started, skipped, errored, len(candidates))
}

// recoverOneMicrogrid 恢复单个微网服务
// 返回:
//
//	"started"  - 已启动
//	"skipped"  - 跳过(如遥信不可用)
//	"errored"  - 启动失败
func (s *autoBalanceService) recoverOneMicrogrid(ctx context.Context, mg string) string {
	// 每次调用独立超时,避免单个微网查询阻塞整体
	checkCtx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()

	connected, reliable, switchEntity := s.checkGridConnectionCtx(checkCtx, mg)

	targetMode, action := decideModeByGridStatus(connected, reliable)
	log.Infof("微网%s自动恢复评估: 并网点 connected=%v reliable=%v 开关=%v → 决策=%s 目标模式=%s",
		mg, connected, reliable, switchEntity != nil, action, targetMode)

	if targetMode == "" {
		// 遥信不可用,跳过
		return "skipped"
	}

	if err := s.startByMode(ctx, mg, targetMode); err != nil {
		log.Errorf("微网%s自动恢复失败: %v", mg, err)
		return "errored"
	}

	return "started"
}

// startByMode 按指定模式启动服务,分发到 Start 或 StartGridSOCMaintenance
func (s *autoBalanceService) startByMode(ctx context.Context, mg string, mode AutoBalanceMode) error {
	switch mode {
	case ModeAutoBalance:
		return s.Start(ctx, mg)
	case ModeGridSOCMaintenance:
		return s.StartGridSOCMaintenance(ctx, mg)
	default:
		return nil // 空模式视为不需要启动
	}
}

// checkGridConnectionCtx 是 checkGridConnection 的 ctx-aware 包装
// 用于自动恢复场景,在调用前后检查 ctx 取消,避免服务已 Shutdown 时仍执行阻塞 IO
// 原 checkGridConnection 内部不含 ctx,此处仅做"调用前后 ctx 检查 + 转发"
func (s *autoBalanceService) checkGridConnectionCtx(ctx context.Context, microgridMrid string) (connected, reliable bool, switchEntity *tbaseequipment.TBaseEquipment) {
	if err := ctx.Err(); err != nil {
		log.Warnf("微网%s并网点查询在调用前已取消: %v", microgridMrid, err)
		return false, false, nil
	}
	// 原方法不接受 ctx, 此处仅"调用前 ctx 检查 + 调用后 ctx 检查"
	connected, reliable, switchEntity = s.checkGridConnection(microgridMrid)
	if err := ctx.Err(); err != nil {
		log.Warnf("微网%s并网点查询完成后 ctx 已取消,结果可能不可靠: %v", microgridMrid, err)
	}
	return connected, reliable, switchEntity
}

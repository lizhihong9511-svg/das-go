package service

import (
	"context"
	"fmt"
	"time"

	"git.utapp.cn/das-go/internal/das-config-server/constant"
	"git.utapp.cn/das-go/internal/das-config-server/model/das-yfk/tautobalancehistory"
	"git.utapp.cn/das-go/internal/das-config-server/model/das-yfk/tbaseequipment"
	"git.utapp.cn/das-go/internal/das-config-server/model/das-yfk/tblackstartprocess"
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/log"
)

// 本文件实现"服务启动时按微网状态自动恢复各微网服务"的功能。
//
// 设计原则（v3: bs_state + 并网点兜底双驱动版本）：
//  1. 通过配置开关 AutoRecoverOnRestart 控制，运维显式开启
//  2. 恢复源决策链：
//     A. 黑启动状态机记录的稳态 (bs_state) - 最可信
//     B. 并网点实时遥信 - bs_state 缺失时的兜底
//  3. bs_state 与并网点矛盾时：warn 但不阻塞（执行中由 checkGridConnectionAndHandleExit 自动切换兜底）
//  4. 完全异步，不阻塞服务初始化
//  5. panic-safe，单个微网恢复失败不影响整体
//
// 决策表：
//   bs_state == "auto_balance"          → 调 Start()                      恢复自平衡
//   bs_state == "grid_soc_maintenance"  → 调 StartGridSOCMaintenance()     恢复 SOC 维护
//   bs_state == "" / 不存在 且 并网点可靠:
//     connected=true   → 调 StartGridSOCMaintenance()
//     connected=false  → 调 Start()
//   两者都不可用       → 跳过

const (
	// bsStateCollectTimeout SCAN 收集候选微网超时
	bsStateCollectTimeout = 10 * time.Second
	// bsStateCheckTimeout 单微网并网点遥信检查超时
	bsStateCheckTimeout = 10 * time.Second
	// restoreDBWindow L3 DB 启动恢复的查询时间窗。落库历史在 2 小时内有数据 →
	// 视作该段"最近还活着"→ 复用其 processMrid + sessionMrid,避免 service 重启后切到新段。
	// 自平衡段通常一次几小时,2 小时是经验值;若实际段长普遍 >2h 可放宽到 4h。
	restoreDBWindow = 2 * time.Hour
)

// collectRecoverCandidatesFromBSState 收集需要自动恢复的微网列表
// 来源: 扫描 bs_state:* 的 Redis key，过滤出处于稳态(auto_balance / grid_soc_maintenance)的微网
// 返回: 去重后的 microgridMrid 列表
func (s *autoBalanceService) collectRecoverCandidatesFromBSState(ctx context.Context) []string {
	keys, err := s.scanRedisKeys(ctx, BSStateKeyPrefix+"*")
	if err != nil {
		log.Warnf("扫描 %s 前缀失败: %v, 跳过本次自动恢复", BSStateKeyPrefix, err)
		return nil
	}

	collectCtx, cancelCollect := context.WithTimeout(ctx, bsStateCollectTimeout)
	defer cancelCollect()

	candidates := make([]string, 0, len(keys))
	for _, key := range keys {
		if err := collectCtx.Err(); err != nil {
			log.Warnf("收集候选微网阶段被取消: %v", err)
			break
		}

		mrid, ok := trimBSStateKey(key)
		if !ok {
			continue
		}

		// 读取稳态值,只保留已知稳态
		val, err := s.redisCli.Client.Get(collectCtx, key).Result()
		if err != nil {
			log.Warnf("读取 bs_state 失败 (key=%s, err=%v), 跳过该微网", key, err)
			continue
		}
		mode := AutoBalanceMode(val)
		if mode != ModeAutoBalance && mode != ModeGridSOCMaintenance {
			// 防御: 写入路径已校验,理论上不会出现
			log.Warnf("bs_state 值非法 (key=%s, val=%s), 跳过", key, val)
			continue
		}
		candidates = append(candidates, mrid)
	}

	log.Infof("自动恢复候选微网: 共%d个 (来自 bs_state)", len(candidates))
	return candidates
}

// trimBSStateKey 从完整 key 中剥离前缀，得到 microgridMrid
// 返回 ok=false 表示前缀不匹配(防御性,scanRedisKeys 不会产生这种情况)
func trimBSStateKey(key string) (string, bool) {
	if len(key) <= len(BSStateKeyPrefix) {
		return "", false
	}
	if key[:len(BSStateKeyPrefix)] != BSStateKeyPrefix {
		return "", false
	}
	mrid := key[len(BSStateKeyPrefix):]
	if mrid == "" {
		return "", false
	}
	return mrid, true
}

// recoverMicrogridsOnStartup 服务启动时自动恢复各微网服务(主入口)
//
// 流程:
//  1. 检查配置开关 AutoRecoverOnRestart
//  2. 等待 SCADA/并网点服务就绪 (recoverStartupDelay)
//  3. 收集候选微网(从 bs_state)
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

	candidates := s.collectRecoverCandidatesFromBSState(ctx)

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
// 决策链:
//  1. 读取 bs_state (主驱动,黑启动消息触发的稳态最可信)
//     - 有值 → 按 bs_state 启动 (矛盾时 warn 不阻塞,执行中由 checkGridConnectionAndHandleExit 兜底切换)
//  2. bs_state 缺失 (过渡态/未启用/曾跑过但未黑启动) → 按并网点遥信决策
//     - 并网点不可用 → 跳过
//     - 已并网 → 启动 SOC 维护
//     - 已离网 → 启动自平衡
//  3. 都无 → 跳过
//
// 返回:
//
//	"started"  - 已启动
//	"skipped"  - 跳过(如遥信不可用、bs_state+并网点都不可用)
//	"errored"  - 启动失败
func (s *autoBalanceService) recoverOneMicrogrid(ctx context.Context, mg string) string {
	checkCtx, cancel := context.WithTimeout(ctx, bsStateCheckTimeout)
	defer cancel()

	// 1. 读取 bs_state (优先)
	targetMode, ok := s.readBSStateWithCtx(checkCtx, mg)
	if !ok {
		return "skipped"
	}

	if targetMode != "" {
		// 路径 A: 有 bs_state, 按记录恢复, 并网点仅作矛盾告警
		connected, reliable, switchEntity := s.checkGridConnectionCtx(checkCtx, mg)
		log.Infof("微网%s自动恢复评估: 来源=bs_state=%s, 并网点 connected=%v reliable=%v 开关=%v",
			mg, targetMode, connected, reliable, switchEntity != nil)

		if !reliable {
			log.Warnf("微网%s并网点遥信不可靠,仍按 bs_state=%s 恢复(并网点状态可能瞬变,告警供运维参考)",
				mg, targetMode)
		} else {
			s.warnOnGridMismatch(mg, targetMode, connected)
		}
	} else {
		// 路径 B: bs_state 缺失,按并网点遥信决策
		connected, reliable, switchEntity := s.checkGridConnectionCtx(checkCtx, mg)
		log.Infof("微网%s自动恢复评估: 来源=并网点遥信 (bs_state缺失), connected=%v reliable=%v 开关=%v",
			mg, connected, reliable, switchEntity != nil)

		if !reliable {
			log.Warnf("微网%s bs_state 缺失且并网点遥信不可用,无可靠恢复源,跳过", mg)
			return "skipped"
		}

		if connected {
			targetMode = ModeGridSOCMaintenance
			log.Infof("微网%s按并网点(已并网)自动选 mode=grid_soc_maintenance", mg)
		} else {
			targetMode = ModeAutoBalance
			log.Infof("微网%s按并网点(已离网)自动选 mode=auto_balance", mg)
		}
	}

	// 按目标模式启动
	if err := s.startByMode(ctx, mg, targetMode); err != nil {
		log.Errorf("微网%s自动恢复失败: %v", mg, err)
		return "errored"
	}

	log.Infof("微网%s自动恢复成功: mode=%s", mg, targetMode)
	return "started"
}

// readBSStateWithCtx 从 Redis 读取 bs_state，带 ctx 感知
// 返回:
//
//	mode - 稳态值(空表示过渡态或不存在)
//	ok   - 是否成功读取(Redis 错误时 false)
func (s *autoBalanceService) readBSStateWithCtx(ctx context.Context, mg string) (AutoBalanceMode, bool) {
	if s.redisCli == nil || s.redisCli.Client == nil {
		log.Warnf("Redis 客户端为空,跳过读取 bs_state (mg=%s)", mg)
		return "", false
	}
	if err := ctx.Err(); err != nil {
		log.Warnf("读取 bs_state 前 ctx 已取消 (mg=%s, err=%v)", mg, err)
		return "", false
	}

	key := BSStateKeyPrefix + mg
	val, err := s.redisCli.Client.Get(ctx, key).Result()
	if err != nil {
		// key 不存在是 redis.Nil, 这时 mode="" 且 ok=true (让上层视为跳过)
		if err.Error() == "redis: nil" {
			return "", true
		}
		log.Warnf("读取 bs_state 失败 (mg=%s, err=%v)", mg, err)
		return "", false
	}

	mode := AutoBalanceMode(val)
	if mode != ModeAutoBalance && mode != ModeGridSOCMaintenance {
		// 防御: 写入路径已校验
		return "", true
	}
	return mode, true
}

// warnOnGridMismatch 当并网点与 bs_state 记录矛盾时告警(但不阻塞恢复)
//
// 期望映射:
//
//	bs_state=auto_balance (离网自平衡)         → connected=false
//	bs_state=grid_soc_maintenance (并网 SOC)  → connected=true
//
// 矛盾场景:
//   - 记录 SOC 维护但当前离网: 可能刚刚瞬时离网,记录比瞬时遥信更可信,继续按记录恢复
//   - 记录自平衡但当前并网: 可能刚刚瞬时并网,同上
func (s *autoBalanceService) warnOnGridMismatch(mg string, mode AutoBalanceMode, connected bool) {
	expectedOffGrid := mode == ModeAutoBalance
	actuallyOffGrid := !connected
	if expectedOffGrid != actuallyOffGrid {
		log.Warnf("微网%s bs_state=%s 与并网点遥信不一致 (connected=%v, 期望离网=%v), "+
			"按 bs_state 恢复(并网点遥信可能瞬变,告警供运维参考)",
			mg, mode, connected, expectedOffGrid)
	}
}

// startByMode 按指定模式启动服务,分发到 Start 或 StartGridSOCMaintenance 的 WithProcess 变体
// (恢复时去 t_black_start_process 查活跃流程,关联上 process_mrid,
//
//	否则恢复期产生的自平衡/SOC 维护历史 process_mrid 字段会全部留空,
//	无法按 process_mrid 串联查询这一轮流程下的全部调控记录)
//
// 注意:L3 sessionMrid 恢复已下沉到 StartWithProcess/StartGridSOCMaintenanceWithProcess 内部,
//
//	本函数不需要单独处理 L3——只要查到 processMrid 后调对应 *WithProcess 方法即可。
func (s *autoBalanceService) startByMode(ctx context.Context, mg string, mode AutoBalanceMode) error {
	// 查活跃黑启动流程的 mrid,关联上 process_mrid(为恢复期产生的历史做串联)
	processMrid := s.lookupActiveProcessMrid(ctx, mg)
	switch mode {
	case ModeAutoBalance:
		return s.StartWithProcess(ctx, mg, processMrid)
	case ModeGridSOCMaintenance:
		return s.StartGridSOCMaintenanceWithProcess(ctx, mg, processMrid)
	default:
		return fmt.Errorf("不支持的恢复模式: %s", mode)
	}
}

// restoreSessionMridFromDB L3 DB sessionMrid 状态持久化:从 t_auto_balance_history 查
//
//	指定微网在指定 processMrid 下、2h 窗内、session_mrid 非空的最后一条,
//	用于 service 重启后 StartWithProcess 续接同段。
//
// 关键:按 process_mrid 过滤 → 同 processMrid 续接;跨 processMrid 视为新流程,不命中 → 新生成。
// 排除: session_mrid=”(人工触发未带段ID的旧数据) + cycle_time 超出 2h 窗。
//
// 返回:
//
//	sessionMrid: 命中的非空值
//	found: true=命中,false=2h 窗内无数据 / processMrid 不匹配 / DB 错误
//
// 调用方处理: 命中复用;未命中由调用方决定是 GenerateSnowflakeIDStr 还是其他兜底。
func (s *autoBalanceService) restoreSessionMridFromDB(ctx context.Context, microgridMrid, processMrid string) (sessionMrid string, found bool) {
	if s.srv == nil || s.srv.Store() == nil {
		log.Warnf("L3 恢复: 微网%s store 不可用,跳过", microgridMrid)
		return "", false
	}
	threshold := time.Now().Add(-restoreDBWindow).Format("2006-01-02 15:04:05")
	var h tautobalancehistory.TAutoBalanceHistory
	// processMrid 过滤:同流程续接,跨流程视为新段
	err := s.srv.Store().GetGORMDB().WithContext(ctx).
		Model(&tautobalancehistory.TAutoBalanceHistory{}).
		Where("microgrid_mrid = ? AND process_mrid = ? AND session_mrid != '' AND cycle_time > ?",
			microgridMrid, processMrid, threshold).
		Order("cycle_time DESC").
		Limit(1).
		Find(&h).Error
	if err != nil {
		log.Warnf("L3 恢复: 查询微网%s历史失败: %v", microgridMrid, err)
		return "", false
	}
	if h.Mrid == "" {
		return "", false
	}
	return h.SessionMrid, true
}

// lookupActiveProcessMrid 查询指定微网当前仍在进行中的黑启动流程 mrid。
//
// 用途:服务启动恢复自平衡/SOC 维护时,把 saveHistory 的 process_mrid 关联回
// 触发它的黑启动流程,使恢复期产生的自平衡历史也能按 process_mrid 串联查询。
func (s *autoBalanceService) lookupActiveProcessMrid(ctx context.Context, microgridMrid string) string {
	var proc tblackstartprocess.TBlackStartProcess
	err := s.srv.Store().GetGORMDB().WithContext(ctx).
		Model(&tblackstartprocess.TBlackStartProcess{}).
		Where("microgrid_mrid = ? AND process_status = ?", microgridMrid, constant.DuringOffGrid).
		Order("record_start_time DESC").
		Limit(1).
		Find(&proc).Error
	if err != nil {
		log.Warnf("查询微网%s的活跃黑启动流程失败: %v (恢复时 process_mrid 将留空)", microgridMrid, err)
		return ""
	}
	if proc.Mrid == "" {
		// 查不到活跃流程(可能是人工触发的自平衡),留空 process_mrid 是正确的
		return ""
	}
	log.Infof("微网%s关联到活跃黑启动流程: mrid=%s", microgridMrid, proc.Mrid)
	return proc.Mrid
}

// checkGridConnectionCtx 是 checkGridConnection 的 ctx-aware 包装
// 用于自动恢复场景,在调用前后检查 ctx 取消,避免服务已 Shutdown 时仍执行阻塞 IO
// 原 checkGridConnection 内部不含 ctx,此处仅做"调用前后 ctx 检查 + 转发"
func (s *autoBalanceService) checkGridConnectionCtx(ctx context.Context, microgridMrid string) (connected, reliable bool, switchEntity *tbaseequipment.TBaseEquipment) {
	if err := ctx.Err(); err != nil {
		log.Warnf("微网%s并网点查询在调用前已取消: %v", microgridMrid, err)
		return false, false, nil
	}
	connected, reliable, switchEntity = s.checkGridConnection(microgridMrid)
	if err := ctx.Err(); err != nil {
		log.Warnf("微网%s并网点查询完成后 ctx 已取消,结果可能不可靠: %v", microgridMrid, err)
	}
	return connected, reliable, switchEntity
}

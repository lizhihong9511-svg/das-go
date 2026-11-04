// Package calc_task 实现逻辑点（t_calculation）定时计算任务。
//
// 职责：
//  1. 从 t_calculation 表加载所有启用的逻辑点配置（enable_flag=1, type=0 周期触发, eval_type=0 表达式）；
//  2. 按计算周期 period 分组，每组注册一个独立的 cron 定时器；
//  3. 每次触发时：从 Redis 读取表达式变量值 → 调用 utils/expr 求值 → 写回 Redis。
//
// Redis 输出 key：
//   - t_dt_calc:<mrid>     — 通用结果（value/quality/极值/电量/复归字段）
//   - t_dt_calc_yx:<mrid>  — 数字量（mrid_type=1）额外字段（变化计数/时长/告警）
//   - t_dt_calc_yc:<mrid>  — 模拟量（mrid_type=2）额外字段（日极值/均值/统计复归）
package calc_task

import (
	"context"
	"fmt"
	"strconv"
	"strings"
	"sync"
	"time"

	"git.utapp.cn/das-go/internal/das-config-server/model/das-yfk/tcalculation"
	"git.utapp.cn/das-go/internal/das-config-server/utils/expr"
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/log"
	"github.com/redis/go-redis/v9"
	"github.com/robfig/cron/v3"
	"gorm.io/gorm"
)

// 常量定义
const (
	// Redis key 前缀
	calcRedisPrefix   = "t_dt_calc:"
	calcYxRedisPrefix = "t_dt_calc_yx:"
	calcYcRedisPrefix = "t_dt_calc_yc:"

	// mrid_type 取值
	MridTypeDigital = 1 // 数字量
	MridTypeAnalog  = 2 // 模拟量

	// eval_type 取值
	EvalTypeExpression = 0 // 表达式

	// type 取值（触发方式）
	TypePeriod = 0 // 周期
)

// CalcEvalTaskConfig 任务配置
type CalcEvalTaskConfig struct {
	Enabled          bool // 是否启用
	MinPeriodSec     int  // 最小计算周期（秒），小于该值的 period 按此值处理
	MaxPeriodSec     int  // 最大计算周期（秒），超过该值告警并跳过
	DefaultPeriodSec int  // 默认周期（period<=0 时使用）
	ReloadInterval   int  // 配置重载间隔（秒），默认 300
}

// DefaultCalcEvalTaskConfig 返回默认配置
func DefaultCalcEvalTaskConfig() *CalcEvalTaskConfig {
	return &CalcEvalTaskConfig{
		Enabled:          true,
		MinPeriodSec:     1,
		MaxPeriodSec:     86400,
		DefaultPeriodSec: 60,
		ReloadInterval:   300,
	}
}

// CalcEvalTask 逻辑点定时计算任务
type CalcEvalTask struct {
	redisClient   *redis.Client
	db            *gorm.DB
	cronScheduler *cron.Cron
	config        *CalcEvalTaskConfig

	// mu 保护 cron 条目 map
	mu sync.Mutex
	// cronEntries 按 period 分组的 cron 条目 id
	cronEntries map[int32]cron.EntryID
	// stopCh 用于优雅关闭
	stopCh chan struct{}
	// stopped 防止重复 Stop
	stopped bool

	// alarmCfgCacheMu 保护告警配置缓存
	alarmCfgCacheMu sync.Mutex
	// alarmCfgCache 告警配置内存缓存（按 mrid 缓存，避免每次计算都查库）
	alarmCfgCache map[string]*alarmCfgCacheEntry
}

// NewCalcEvalTask 创建逻辑点定时计算任务
func NewCalcEvalTask(redisClient *redis.Client, db *gorm.DB, config *CalcEvalTaskConfig) *CalcEvalTask {
	if config == nil {
		config = DefaultCalcEvalTaskConfig()
	}
	return &CalcEvalTask{
		redisClient: redisClient,
		db:          db,
		config:      config,
		cronScheduler: cron.New(
			cron.WithSeconds(),
			cron.WithChain(
				cron.SkipIfStillRunning(cron.DefaultLogger),
			),
		),
		cronEntries:   make(map[int32]cron.EntryID),
		stopCh:        make(chan struct{}),
		alarmCfgCache: make(map[string]*alarmCfgCacheEntry),
	}
}

// Start 启动定时任务
func (t *CalcEvalTask) Start(ctx context.Context) error {
	if !t.config.Enabled {
		log.Info("calc_eval_task disabled")
		return nil
	}
	log.Info("calc_eval_task: 启动逻辑点定时计算任务")

	// 启动时加载一次配置并注册 cron
	t.reloadAndSchedule(ctx)

	// 启动 cron
	t.cronScheduler.Start()

	// 后台协程定期重新加载配置
	go t.configReloadLoop(ctx)

	return nil
}

// Stop 停止定时任务
func (t *CalcEvalTask) Stop() {
	if t.stopped {
		return
	}
	t.stopped = true
	close(t.stopCh)
	stopCtx := t.cronScheduler.Stop()
	<-stopCtx.Done()
	log.Info("calc_eval_task: 已停止")
}

// configReloadLoop 定期重新加载配置并调整 cron
func (t *CalcEvalTask) configReloadLoop(ctx context.Context) {
	interval := time.Duration(t.config.ReloadInterval) * time.Second
	if interval <= 0 {
		interval = 5 * time.Minute
	}
	ticker := time.NewTicker(interval)
	defer ticker.Stop()
	for {
		select {
		case <-t.stopCh:
			return
		case <-ctx.Done():
			return
		case <-ticker.C:
			t.reloadAndSchedule(ctx)
		}
	}
}

// reloadAndSchedule 重新加载 t_calculation 配置并按 period 分组注册 cron
func (t *CalcEvalTask) reloadAndSchedule(ctx context.Context) {
	rows, err := t.loadActiveCalcs(ctx)
	if err != nil {
		log.Errorf("calc_eval_task: 加载逻辑点配置失败: %v", err)
		return
	}
	if len(rows) == 0 {
		log.Warn("calc_eval_task: 无启用的逻辑点配置")
		return
	}

	// 按 period 分组
	groups := make(map[int32][]*tcalculation.TCalculation)
	for _, r := range rows {
		period := r.Period
		if period <= 0 {
			period = int32(t.config.DefaultPeriodSec)
		}
		if int(period) < t.config.MinPeriodSec {
			period = int32(t.config.MinPeriodSec)
		}
		if int(period) > t.config.MaxPeriodSec {
			log.Warnf("calc_eval_task: 逻辑点 %s 周期 %d 超过上限 %d，跳过", r.Mrid, period, t.config.MaxPeriodSec)
			continue
		}
		groups[period] = append(groups[period], r)
	}

	t.mu.Lock()
	defer t.mu.Unlock()

	// 移除不再存在的 period 的 cron 条目
	for period, entryID := range t.cronEntries {
		if _, ok := groups[period]; !ok {
			t.cronScheduler.Remove(entryID)
			delete(t.cronEntries, period)
			log.Infof("calc_eval_task: 移除 period=%d 的 cron 条目", period)
		}
	}

	// 注册/更新每个 period 组的 cron
	for period, calcs := range groups {
		calcs := calcs // capture
		cronSpec := fmt.Sprintf("@every %ds", period)
		if entryID, ok := t.cronEntries[period]; ok {
			// 已存在：先移除再重新添加（更新任务内容）
			t.cronScheduler.Remove(entryID)
			delete(t.cronEntries, period)
		}
		entryID, err := t.cronScheduler.AddFunc(cronSpec, func() {
			t.evalGroup(ctx, period, calcs)
		})
		if err != nil {
			log.Errorf("calc_eval_task: 注册 cron 失败 period=%d: %v", period, err)
			continue
		}
		t.cronEntries[period] = entryID
		log.Infof("calc_eval_task: 注册 period=%d cron=%s 逻辑点数=%d", period, cronSpec, len(calcs))
	}
}

// loadActiveCalcs 加载所有启用的周期触发表达式逻辑点
func (t *CalcEvalTask) loadActiveCalcs(ctx context.Context) ([]*tcalculation.TCalculation, error) {
	if t.db == nil {
		return nil, fmt.Errorf("db is nil")
	}
	var rows []*tcalculation.TCalculation
	err := t.db.WithContext(ctx).
		Where("enable_flag = ? AND type = ? AND eval_type = ?", 1, TypePeriod, EvalTypeExpression).
		Order("period asc").
		Find(&rows).Error
	if err != nil {
		return nil, err
	}
	return rows, nil
}

// evalGroup 计算一组同周期的逻辑点
func (t *CalcEvalTask) evalGroup(ctx context.Context, period int32, calcs []*tcalculation.TCalculation) {
	now := time.Now()
	log.Debugf("calc_eval_task: 开始计算 period=%d 逻辑点数=%d", period, len(calcs))

	for _, calc := range calcs {
		if err := t.evalOne(ctx, calc, now); err != nil {
			log.Warnf("calc_eval_task: 计算逻辑点 %s 失败: %v", calc.Mrid, err)
		}
	}
}

// evalOne 计算单个逻辑点并写入 Redis
func (t *CalcEvalTask) evalOne(ctx context.Context, calc *tcalculation.TCalculation, now time.Time) error {
	// 只处理表达式类型
	if calc.EvalType != EvalTypeExpression {
		return nil
	}

	// 收集表达式变量
	vars, err := expr.CollectVariables(calc.Expr)
	if err != nil {
		return fmt.Errorf("解析表达式失败: %w", err)
	}

	// 从 Redis 读取变量值
	env, quality := t.buildEnv(ctx, vars)

	// 求值
	value, err := expr.EvalExpression(calc.Expr, env)
	if err != nil {
		return fmt.Errorf("表达式求值失败: %w", err)
	}

	// 读取旧值（用于告警判断）
	oldValue := t.readOldValue(ctx, calc)

	// 写入 Redis
	if err := t.writeResult(ctx, calc, value, quality, now); err != nil {
		return err
	}

	// 告警流程：质量码无效（quality != 1）时不产生告警
	if quality == 1 {
		// 是否有告警配置决定是否走告警（配置记录存在即开启告警）
		t.processAlarm(ctx, calc, oldValue, value, now)
	}

	return nil
}

// readOldValue 读取当前逻辑点的旧值
func (t *CalcEvalTask) readOldValue(ctx context.Context, calc *tcalculation.TCalculation) float64 {
	val, err := t.redisClient.HGet(ctx, calcRedisPrefix+calc.Mrid, "value").Result()
	if err != nil {
		return 0
	}
	f, err := strconv.ParseFloat(val, 64)
	if err != nil {
		return 0
	}
	return f
}

// buildEnv 构建变量求值环境：从 Redis 读取各变量的 value 字段，并聚合质量码。
// 返回质量码：所有输入变量 quality=="1" 时为 1，否则为 0。
func (t *CalcEvalTask) buildEnv(ctx context.Context, vars []string) (expr.Env, int) {
	// 批量读取变量值
	varValues := make(map[string]float64, len(vars))
	quality := 1 // 默认有效
	for _, v := range vars {
		key := v // 变量名即 Redis key（如 t_dt_yc:PD_xxx:A_phsB）

		// 读取质量码，任何一个无效则整体无效
		if q, qErr := t.redisClient.HGet(ctx, key, "quality").Result(); qErr != nil || q != "1" {
			quality = 0
		}

		val, err := t.redisClient.HGet(ctx, key, "value").Result()
		if err != nil {
			// 变量不存在或读取失败，视为 0
			log.Debugf("calc_eval_task: 读取变量 %s 失败，按 0 处理: %v", v, err)
			varValues[v] = 0
			quality = 0
			continue
		}
		f, err := strconv.ParseFloat(val, 64)
		if err != nil {
			log.Warnf("calc_eval_task: 变量 %s 值 %q 解析失败，按 0 处理", v, val)
			varValues[v] = 0
			quality = 0
			continue
		}
		varValues[v] = f
	}

	env := func(name string) (float64, error) {
		if val, ok := varValues[name]; ok {
			return val, nil
		}
		return 0, fmt.Errorf("variable %s not found", name)
	}
	return env, quality
}

// writeResult 将计算结果写入 Redis
func (t *CalcEvalTask) writeResult(ctx context.Context, calc *tcalculation.TCalculation, value float64, quality int, now time.Time) error {
	ts := now.UnixMilli()
	tsStr := strconv.FormatInt(ts, 10)

	// 1. 通用结果 t_dt_calc:<mrid>
	commonFields := map[string]interface{}{
		"value":        formatFloat(value),
		"quality":      quality,
		"time_stamp":   tsStr,
		"extreme_flag": calc.ExtremeFlag,
	}
	if err := t.redisClient.HSet(ctx, calcRedisPrefix+calc.Mrid, commonFields).Err(); err != nil {
		return fmt.Errorf("写入 %s 失败: %w", calcRedisPrefix+calc.Mrid, err)
	}

	// 2. 按 mrid_type 写入扩展字段
	switch calc.MridType {
	case MridTypeDigital:
		return t.writeDigitalResult(ctx, calc, value, quality, tsStr)
	case MridTypeAnalog:
		return t.writeAnalogResult(ctx, calc, value, quality, tsStr)
	default:
		log.Warnf("calc_eval_task: 逻辑点 %s 未知 mrid_type=%d，仅写入通用字段", calc.Mrid, calc.MridType)
		return nil
	}
}

// writeDigitalResult 写入数字量扩展字段 t_dt_calc_yx:<mrid>
func (t *CalcEvalTask) writeDigitalResult(ctx context.Context, calc *tcalculation.TCalculation, value float64, quality int, tsStr string) error {
	key := calcYxRedisPrefix + calc.Mrid

	// 读取旧值以判断变化
	oldValStr, _ := t.redisClient.HGet(ctx, key, "value").Result()
	oldVal := 0.0
	if oldValStr != "" {
		oldVal, _ = strconv.ParseFloat(oldValStr, 64)
	}

	// 数字量值：0 或 1
	digVal := 0
	if value != 0 {
		digVal = 1
	}
	changed := int(oldVal) != digVal

	// 读取旧计数
	oldCount := t.getHashInt(ctx, key, "count")
	oldD0to1 := t.getHashInt(ctx, key, "d0to1_count")
	oldD1to0 := t.getHashInt(ctx, key, "d1to0_count")
	oldDigit0 := t.getHashInt(ctx, key, "digit0_count")
	oldDigit1 := t.getHashInt(ctx, key, "digit1_count")

	if changed {
		oldCount++
		if digVal == 1 {
			oldD0to1++
		} else {
			oldD1to0++
		}
	}

	// 累计时长：按计算周期估算（当前值在本周期内处于 digVal 状态）
	periodSec := calc.Period
	if periodSec <= 0 {
		periodSec = int32(t.config.DefaultPeriodSec)
	}
	if digVal == 0 {
		oldDigit0 += int64(periodSec)
	} else {
		oldDigit1 += int64(periodSec)
	}

	fields := map[string]interface{}{
		"value":        digVal,
		"quality":      quality,
		"time_stamp":   tsStr,
		"count":        oldCount,
		"d0to1_count":  oldD0to1,
		"d1to0_count":  oldD1to0,
		"digit0_count": oldDigit0,
		"digit1_count": oldDigit1,
		"status":       0,
		"alarm_level":  0,
		"alarm_value":  0,
	}
	if err := t.redisClient.HSet(ctx, key, fields).Err(); err != nil {
		return fmt.Errorf("写入 %s 失败: %w", key, err)
	}
	return nil
}

// writeAnalogResult 写入模拟量扩展字段 t_dt_calc_yc:<mrid>
func (t *CalcEvalTask) writeAnalogResult(ctx context.Context, calc *tcalculation.TCalculation, value float64, quality int, tsStr string) error {
	key := calcYcRedisPrefix + calc.Mrid

	// 读取旧极值
	oldMax := t.getHashFloat(ctx, key, "max_value_stat")
	oldMin := t.getHashFloat(ctx, key, "min_value_stat")
	oldResetFlag := t.getHashInt(ctx, key, "reset_flag_stat")

	// 日极值统计：如果 reset_flag_stat 标记为重置，则重新开始统计
	if oldResetFlag == 1 {
		oldMax = value
		oldMin = value
	} else {
		if value > oldMax {
			oldMax = value
		}
		if value < oldMin {
			oldMin = value
		}
	}
	avg := (oldMax + oldMin) / 2

	fields := map[string]interface{}{
		"value":              formatFloat(value),
		"quality":            quality,
		"time_stamp":         tsStr,
		"max_value_stat":     formatFloat(oldMax),
		"max_time_stat":      tsStr,
		"min_value_stat":     formatFloat(oldMin),
		"min_time_stat":      tsStr,
		"average_value_stat": formatFloat(avg),
		"reset_flag_stat":    0,
		"reset_time_stat":    0,
	}
	if err := t.redisClient.HSet(ctx, key, fields).Err(); err != nil {
		return fmt.Errorf("写入 %s 失败: %w", key, err)
	}
	return nil
}

// getHashInt 从 Redis Hash 读取 int64 字段
func (t *CalcEvalTask) getHashInt(ctx context.Context, key, field string) int64 {
	val, err := t.redisClient.HGet(ctx, key, field).Result()
	if err != nil {
		return 0
	}
	n, _ := strconv.ParseInt(val, 10, 64)
	return n
}

// getHashFloat 从 Redis Hash 读取 float64 字段
func (t *CalcEvalTask) getHashFloat(ctx context.Context, key, field string) float64 {
	val, err := t.redisClient.HGet(ctx, key, field).Result()
	if err != nil {
		return 0
	}
	f, _ := strconv.ParseFloat(val, 64)
	return f
}

// formatFloat 格式化浮点数（去掉多余小数位）
func formatFloat(f float64) string {
	if f == float64(int64(f)) {
		return strconv.FormatInt(int64(f), 10)
	}
	return strconv.FormatFloat(f, 'f', -1, 64)
}

// DebugDumpGroups 输出分组信息（调试用）
func DebugDumpGroups(groups map[int32][]*tcalculation.TCalculation) {
	keys := make([]int32, 0, len(groups))
	for k := range groups {
		keys = append(keys, k)
	}
	// 简单插入排序
	for i := 1; i < len(keys); i++ {
		for j := i; j > 0 && keys[j] < keys[j-1]; j-- {
			keys[j], keys[j-1] = keys[j-1], keys[j]
		}
	}
	for _, p := range keys {
		var names []string
		for _, c := range groups[p] {
			names = append(names, c.Mrid)
		}
		log.Debugf("calc_eval_task: period=%d calcs=[%s]", p, strings.Join(names, ", "))
	}
}

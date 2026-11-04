package calc_task

// calc_eval_alarm.go 实现逻辑点计算结果的告警流程。
//
// 主流程（processAlarm）：
//  1. NewValue == OldValue → 直接返回
//  2. 按 MridType 分支：数字量 → processDigitalAlarm，模拟量 → processAnalogAlarm
//  3. 判定结果构造 AlarmMessagePushInfo → NATS 发送 → 成功后回写状态
//
// 数字量告警配置来源：t_calculation_yx_alarm 表
// 模拟量告警配置来源：t_calculation_yc_alarm 表
// 告警状态存储：Redis Hash t_dt_calc_yx:<mrid> / t_dt_calc_yc:<mrid>

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"git.utapp.cn/das-go/internal/das-config-server/api/alarm_mq"
	"git.utapp.cn/das-go/internal/das-config-server/model/das-yfk/tcalculation"
	"git.utapp.cn/das-go/internal/das-config-server/model/das-yfk/tcalculationycalarm"
	"git.utapp.cn/das-go/internal/das-config-server/model/das-yfk/tcalculationyxalarm"
	"git.utapp.cn/das-go/internal/das-config-server/utils"
	"git.utapp.cn/das-go/internal/pkg/message"
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/log"
	"gorm.io/gorm"
)

// 告警相关常量
const (
	// alarmNatsSubject 告警消息 NATS 主题
	alarmNatsSubject = "ZNYFK_ALARMMESSAGE_REV.ALARM"

	// MridTypeCalc 逻辑点类型（告警消息 mridType 字段值）
	MridTypeCalc = 6

	// AlarmStateActive 告警激活状态
	AlarmStateActive = 1
	// AlarmStateReset 告警复归状态
	AlarmStateReset = 0

	// alarmCfgCacheTTL 告警配置内存缓存有效期（秒）
	alarmCfgCacheTTL = 60
)

// yxAlarmCfg 数字量告警配置 JSON 结构
// 对应 Redis Hash t_calculation_yx_alarm:<mrid> 的 d0to1_alarm_cfg / d1to0_alarm_cfg
type yxAlarmCfg struct {
	AlarmType         int `json:"alarmType"`
	AlarmLevel        int `json:"alarmLevel"`
	AlarmSoundFlag    int `json:"alarmSoundFlag"`
	AlarmSaveFlag     int `json:"alarmSaveFlag"`
	AlarmIntervalFlag int `json:"alarmIntervalFlag"`
}

// ycAlarmCfg 模拟量越限告警配置 JSON 结构
// 对应 Redis Hash t_calculation_yc_alarm:<mrid> 的 limitN_high_cfg / limitN_low_cfg
type ycAlarmCfg struct {
	LimitValue        float64 `json:"limitValue"`
	AlarmType         int     `json:"alarmType"`
	AlarmLevel        int     `json:"alarmLevel"`
	AlarmSoundFlag    int     `json:"alarmSoundFlag"`
	AlarmSaveFlag     int     `json:"alarmSaveFlag"`
	AlarmIntervalFlag int     `json:"alarmIntervalFlag"`
	AlarmRestore      float64 `json:"alarmRestore"` // 回差值
}

// alarmAction 告警动作（复归或告警某个级别）
type alarmAction struct {
	level   int  // 级别：+1..+3 越上限，-1..-3 越下限
	isReset bool // true=复归，false=告警
}

// yxAlarmConfig 数字量告警配置（来源于 t_calculation_yx_alarm 表）
type yxAlarmConfig struct {
	D0to1AlarmCfg *yxAlarmCfg // 0->1 变位告警配置
	D1to0AlarmCfg *yxAlarmCfg // 1->0 变位复归配置
	AlarmDelay    int         // 告警延时秒数（0 表示无延时）
	ForbitTime    int         // 抑制告警时长（首期只透传，不实现抑制逻辑）
	JoinFlag      int         // 联动触发标志
	Extend        string      // 拓展字段
}

// ycAlarmConfig 模拟量告警配置（来源于 t_calculation_yc_alarm 表）
type ycAlarmConfig struct {
	Cfgs       map[int]*ycAlarmCfg // 级别 → 越限配置
	AlarmDband float64             // 报警死区（默认回差）
	AlarmDelay int                 // 告警延时秒数
	ForbitTime int                 // 抑制告警时长（首期只透传，不实现抑制逻辑）
	JoinFlag   int                 // 联动触发标志
	Extend     string              // 拓展字段
}

// alarmCfgCacheEntry 告警配置缓存条目
type alarmCfgCacheEntry struct {
	yx       *yxAlarmConfig
	yc       *ycAlarmConfig
	expireAt time.Time
}

// processAlarm 告警主流程
func (t *CalcEvalTask) processAlarm(ctx context.Context, calc *tcalculation.TCalculation, oldValue, newValue float64, now time.Time) {
	// 1. 值未变化 → 直接返回
	if oldValue == newValue {
		return
	}

	// 2. 按 mrid_type 分支
	switch calc.MridType {
	case MridTypeDigital:
		t.processDigitalAlarm(ctx, calc, oldValue, newValue, now)
	case MridTypeAnalog:
		t.processAnalogAlarm(ctx, calc, oldValue, newValue, now)
	}
}

// processDigitalAlarm 数字量（遥信）变位告警
// 规则：
//   - OldValue==0 && NewValue==1 → 变位告警，用 d0to1_alarm_cfg，alarmState=1, alarmValue=1
//   - OldValue==1 && NewValue==0 → 变位复归，用 d1to0_alarm_cfg，alarmState=0, alarmValue=0
//   - 其他情况（0→0、1→1）不产生告警
//   - 该点没有告警配置（表中无记录）→ 不发送
func (t *CalcEvalTask) processDigitalAlarm(ctx context.Context, calc *tcalculation.TCalculation, oldValue, newValue float64, now time.Time) {
	// 从 t_calculation_yx_alarm 表读取告警配置
	cfg := t.loadYxAlarmConfig(ctx, calc.Mrid)
	if cfg == nil {
		return
	}

	oldDig := toDigital(oldValue)
	newDig := toDigital(newValue)

	var alarmCfg *yxAlarmCfg
	var alarmState, alarmValue int

	switch {
	case oldDig == 0 && newDig == 1:
		alarmCfg = cfg.D0to1AlarmCfg
		alarmState = AlarmStateActive
		alarmValue = 1
	case oldDig == 1 && newDig == 0:
		alarmCfg = cfg.D1to0AlarmCfg
		alarmState = AlarmStateReset
		alarmValue = 0
	default:
		return
	}

	if alarmCfg == nil {
		return
	}
	desc := "逻辑计算点："
	desc += calc.Name
	if alarmState == AlarmStateActive {
		desc += " 信号出现告警"
	} else {
		desc += " 信号复归"
	}

	msg := buildAlarmMessage(calc, now, alarmCfg.AlarmType, alarmCfg.AlarmLevel, alarmValue, alarmState,
		alarmCfg.AlarmSoundFlag, alarmCfg.AlarmSaveFlag, cfg.JoinFlag, cfg.Extend, desc)

	if sendAlarmMessage(msg) {
		// 发送成功后回写状态
		fields := map[string]interface{}{
			"alarm_level": alarmCfg.AlarmLevel,
			"alarm_value": alarmValue,
		}
		if err := t.redisClient.HSet(ctx, calcYxRedisPrefix+calc.Mrid, fields).Err(); err != nil {
			log.Warnf("calc_eval_task: 回写数字量告警状态失败 mrid=%s: %v", calc.Mrid, err)
		}
	}
	// TODO: alarm_delay 告警延时（首期未实现，需跨周期状态管理）
}

// processAnalogAlarm 模拟量（遥测）越限告警
// 4.1 越限级别判定：limit3Low → limit2Low → limit1Low → limit3High → limit2High → limit1High → 0
// 4.2 状态迁移：用 Redis 旧级别驱动，按迁移表发告警/复归
// 4.3 回差防抖：复归时校验回差，未过回差则维持原级别
func (t *CalcEvalTask) processAnalogAlarm(ctx context.Context, calc *tcalculation.TCalculation, oldValue, newValue float64, now time.Time) {
	// 从 t_calculation_yc_alarm 表读取告警配置
	cfg := t.loadYcAlarmConfig(ctx, calc.Mrid)
	if cfg == nil || len(cfg.Cfgs) == 0 {
		return
	}

	cfgs := cfg.Cfgs
	stateKey := calcYcRedisPrefix + calc.Mrid

	// 读取旧级别（首次为空按 0 处理）
	oldLevel := int(t.getHashInt(ctx, stateKey, "alarm_value"))

	// 4.1 越限级别判定（短路匹配）
	rawLevel := determineRawLevel(newValue, cfgs)

	// 4.3 回差：rawLevel==0 且旧级别非 0 时检查是否真正复归
	effectiveLevel := rawLevel
	if rawLevel == 0 && oldLevel != 0 {
		if !canResetLevel(newValue, oldLevel, cfgs, cfg.AlarmDband) {
			effectiveLevel = oldLevel // 维持旧级别
		}
	}

	if effectiveLevel == oldLevel {
		return
	}

	// 4.2 状态迁移
	actions := getTransitionActions(oldLevel, effectiveLevel)

	for _, action := range actions {
		level := action.level
		flagField := levelFlagField(level)
		if flagField == "" {
			continue
		}
		currentFlag := int(t.getHashInt(ctx, stateKey, flagField))

		if action.isReset {
			// 复归：检查回差
			if !canResetLevel(newValue, level, cfgs, cfg.AlarmDband) {
				continue
			}
			if currentFlag == 0 {
				continue // 未在告警中，无需复归
			}
			levelCfg := cfgs[level]
			if levelCfg == nil {
				continue
			}
			desc := fmt.Sprintf("逻辑计算点：%s %s%d级复归", calc.Name, levelDirection(level), absInt(level))
			msg := buildAlarmMessage(calc, now, levelCfg.AlarmType, levelCfg.AlarmLevel, level, AlarmStateReset,
				levelCfg.AlarmSoundFlag, levelCfg.AlarmSaveFlag, cfg.JoinFlag, cfg.Extend, desc)
			if sendAlarmMessage(msg) {
				t.redisClient.HSet(ctx, stateKey, flagField, 0)
			}
		} else {
			// 告警：检查标志避免重复发送
			if currentFlag == 1 {
				continue
			}
			levelCfg := cfgs[level]
			if levelCfg == nil {
				continue
			}
			desc := fmt.Sprintf("逻辑计算点：%s %s%d级告警", calc.Name, levelDirection(level), absInt(level))
			msg := buildAlarmMessage(calc, now, levelCfg.AlarmType, levelCfg.AlarmLevel, level, AlarmStateActive,
				levelCfg.AlarmSoundFlag, levelCfg.AlarmSaveFlag, cfg.JoinFlag, cfg.Extend, desc)
			if sendAlarmMessage(msg) {
				t.redisClient.HSet(ctx, stateKey, flagField, 1)
			}
		}
	}

	// 更新旧级别
	t.redisClient.HSet(ctx, stateKey, "alarm_value", effectiveLevel)
	// TODO: alarm_delay 告警延时（首期未实现）
}

// loadYxAlarmConfig 从 t_calculation_yx_alarm 表加载数字量告警配置（带内存缓存）
func (t *CalcEvalTask) loadYxAlarmConfig(ctx context.Context, mrid string) *yxAlarmConfig {
	entry := t.getAlarmCfgCacheEntry(mrid)
	if entry != nil {
		return entry.yx
	}

	if t.db == nil {
		return nil
	}

	var row tcalculationyxalarm.TCalculationYxAlarm
	if err := t.db.WithContext(ctx).Where("mrid = ?", mrid).Take(&row).Error; err != nil {
		if err != gorm.ErrRecordNotFound {
			log.Warnf("calc_eval_task: 查询 t_calculation_yx_alarm 失败 mrid=%s: %v", mrid, err)
		}
		return nil
	}

	cfg := &yxAlarmConfig{
		AlarmDelay: int(row.AlarmDelay),
		ForbitTime: int(row.ForbitTime),
		JoinFlag:   int(row.JoinFlag),
		Extend:     row.Extend,
	}
	cfg.D0to1AlarmCfg = parseYxAlarmCfg(row.D0to1AlarmCfg)
	cfg.D1to0AlarmCfg = parseYxAlarmCfg(row.D1to0AlarmCfg)

	t.setAlarmCfgCacheEntry(mrid, &alarmCfgCacheEntry{yx: cfg})
	return cfg
}

// loadYcAlarmConfig 从 t_calculation_yc_alarm 表加载模拟量告警配置（带内存缓存）
func (t *CalcEvalTask) loadYcAlarmConfig(ctx context.Context, mrid string) *ycAlarmConfig {
	entry := t.getAlarmCfgCacheEntry(mrid)
	if entry != nil {
		return entry.yc
	}

	if t.db == nil {
		return nil
	}

	var row tcalculationycalarm.TCalculationYcAlarm
	if err := t.db.WithContext(ctx).Where("mrid = ?", mrid).Take(&row).Error; err != nil {
		if err != gorm.ErrRecordNotFound {
			log.Warnf("calc_eval_task: 查询 t_calculation_yc_alarm 失败 mrid=%s: %v", mrid, err)
		}
		return nil
	}

	cfg := &ycAlarmConfig{
		Cfgs:       make(map[int]*ycAlarmCfg),
		AlarmDband: float64(row.AlarmDband),
		AlarmDelay: int(row.AlarmDelay),
		ForbitTime: int(row.ForbitTime),
		JoinFlag:   int(row.JoinFlag),
	}
	if row.Extend != nil {
		cfg.Extend = *row.Extend
	}

	limitFields := map[int]*string{
		3:  row.Limit3HighCfg,
		2:  row.Limit2HighCfg,
		1:  row.Limit1HighCfg,
		-1: row.Limit1LowCfg,
		-2: row.Limit2LowCfg,
		-3: row.Limit3LowCfg,
	}
	for level, field := range limitFields {
		if field == nil || *field == "" {
			continue
		}
		var c ycAlarmCfg
		if err := json.Unmarshal([]byte(*field), &c); err != nil {
			log.Warnf("calc_eval_task: 解析模拟量告警配置失败 mrid=%s level=%d: %v", mrid, level, err)
			continue
		}
		cfg.Cfgs[level] = &c
	}

	t.setAlarmCfgCacheEntry(mrid, &alarmCfgCacheEntry{yc: cfg})
	return cfg
}

// parseYxAlarmCfg 解析数字量告警配置 JSON
func parseYxAlarmCfg(raw string) *yxAlarmCfg {
	if raw == "" {
		return nil
	}
	var cfg yxAlarmCfg
	if err := json.Unmarshal([]byte(raw), &cfg); err != nil {
		log.Warnf("calc_eval_task: 解析数字量告警配置失败: %v", err)
		return nil
	}
	return &cfg
}

// getAlarmCfgCacheEntry 获取缓存条目（过期返回 nil）
func (t *CalcEvalTask) getAlarmCfgCacheEntry(mrid string) *alarmCfgCacheEntry {
	t.alarmCfgCacheMu.Lock()
	defer t.alarmCfgCacheMu.Unlock()
	entry, ok := t.alarmCfgCache[mrid]
	if !ok || time.Now().After(entry.expireAt) {
		return nil
	}
	return entry
}

// setAlarmCfgCacheEntry 写入缓存条目
func (t *CalcEvalTask) setAlarmCfgCacheEntry(mrid string, entry *alarmCfgCacheEntry) {
	entry.expireAt = time.Now().Add(time.Duration(alarmCfgCacheTTL) * time.Second)
	t.alarmCfgCacheMu.Lock()
	defer t.alarmCfgCacheMu.Unlock()
	if t.alarmCfgCache == nil {
		return
	}
	t.alarmCfgCache[mrid] = entry
}

// determineRawLevel 4.1 越限级别判定（严格按顺序短路匹配）
// limit3Low → limit2Low → limit1Low → limit3High → limit2High → limit1High → 0（复归）
func determineRawLevel(value float64, cfgs map[int]*ycAlarmCfg) int {
	if cfg := cfgs[-3]; cfg != nil && value < cfg.LimitValue {
		return -3
	}
	if cfg := cfgs[-2]; cfg != nil && value < cfg.LimitValue {
		return -2
	}
	if cfg := cfgs[-1]; cfg != nil && value < cfg.LimitValue {
		return -1
	}
	if cfg := cfgs[3]; cfg != nil && value > cfg.LimitValue {
		return 3
	}
	if cfg := cfgs[2]; cfg != nil && value > cfg.LimitValue {
		return 2
	}
	if cfg := cfgs[1]; cfg != nil && value > cfg.LimitValue {
		return 1
	}
	return 0
}

// canResetLevel 4.3 回差检查：判断级别 L 是否可复归
// 高限级别：value < limit_L - 回差 才能复归
// 低限级别：value > limit_L + 回差 才能复归
// 回差取值：该级别 cfg.alarmRestore；为 0 时用 alarm_dband；都没有则 0
func canResetLevel(value float64, level int, cfgs map[int]*ycAlarmCfg, alarmDband float64) bool {
	cfg := cfgs[level]
	if cfg == nil {
		return true
	}
	hyst := cfg.AlarmRestore
	if hyst == 0 {
		hyst = alarmDband
	}
	if level > 0 {
		return value < cfg.LimitValue-hyst
	}
	return value > cfg.LimitValue+hyst
}

// getTransitionActions 4.2 状态迁移规则（用旧级别驱动）
func getTransitionActions(oldLevel, newLevel int) []alarmAction {
	if oldLevel == newLevel {
		return nil
	}

	var actions []alarmAction

	switch {
	case oldLevel == 0:
		// 0 → +N：发 N 级越上限告警；0 → -N：发 N 级越下限告警
		actions = append(actions, alarmAction{level: newLevel, isReset: false})

	case newLevel == 0:
		// +M → 0：发 M 级复归；-M → 0：发 -M 级复归
		actions = append(actions, alarmAction{level: oldLevel, isReset: true})

	case oldLevel > 0 && newLevel > 0:
		// +M → +N
		if oldLevel > newLevel {
			// M > N：先发 M 级复归，再发 N 级告警
			actions = append(actions, alarmAction{level: oldLevel, isReset: true})
			actions = append(actions, alarmAction{level: newLevel, isReset: false})
		} else {
			// M < N（升级）：只发 N 级告警
			actions = append(actions, alarmAction{level: newLevel, isReset: false})
		}

	case oldLevel < 0 && newLevel < 0:
		// -M → -N
		if -oldLevel > -newLevel {
			// M > N（降级仍告警）：只发 N 级告警
			actions = append(actions, alarmAction{level: newLevel, isReset: false})
		} else {
			// M < N：先发 -M 级复归，再发 -N 级告警
			actions = append(actions, alarmAction{level: oldLevel, isReset: true})
			actions = append(actions, alarmAction{level: newLevel, isReset: false})
		}

	case oldLevel > 0 && newLevel < 0:
		// +M → -N：先发 M 级上限复归，再发 N 级下限告警
		actions = append(actions, alarmAction{level: oldLevel, isReset: true})
		actions = append(actions, alarmAction{level: newLevel, isReset: false})

	case oldLevel < 0 && newLevel > 0:
		// -M → +N：先发 -M 级下限复归，再发 N 级上限告警
		actions = append(actions, alarmAction{level: oldLevel, isReset: true})
		actions = append(actions, alarmAction{level: newLevel, isReset: false})
	}

	return actions
}

// buildAlarmMessage 构造告警消息（字段与 AlarmMessagePushInfo 逐字段一致）
func buildAlarmMessage(calc *tcalculation.TCalculation, now time.Time,
	alarmType, alarmLevel, alarmValue, alarmState int,
	voiceFlag, alarmSaveFlag, joinFlag int, extend, desc string) *alarm_mq.AlarmMessagePushInfo {

	msg := alarm_mq.NewAlarmMessagePushInfo()
	msg.Time = now.UnixMilli()
	msg.Source = "calcEval"

	equipMrid := ""
	stationMrid := ""
	if calc.EquipmentMrid != nil {
		equipMrid = *calc.EquipmentMrid
	}
	if calc.StationMrid != nil {
		stationMrid = *calc.StationMrid
	}
	msg.Data = &alarm_mq.AlarmData{
		StationMrid:    stationMrid,
		Mrid:           calc.Mrid,
		MridType:       MridTypeCalc,
		MeasureType:    int(calc.MeasureType),
		AlarmValue:     float64(alarmValue),
		Desc:           desc,
		AlarmType:      alarmType,
		AlarmLevel:     alarmLevel,
		Extend:         extend,
		JoinFlag:       joinFlag,
		VoiceFlag:      voiceFlag,
		SmsFlag:        0,
		AckFlag:        0,
		AckUser:        "",
		AckTime:        0,
		Time:           now.UnixMilli(),
		AlarmState:     alarmState,
		EquipmentMrid:  equipMrid,
		ProfessionType: 0,
		PublishFlag:    1,
		AlarmSaveFlag:  alarmSaveFlag,
	}
	return msg
}

// sendAlarmMessage 发送告警消息到 NATS，返回是否成功
func sendAlarmMessage(msg *alarm_mq.AlarmMessagePushInfo) bool {
	natsCli, err := message.GetNATSClient()
	if err != nil {
		log.Errorf("calc_eval_task: 获取NATS客户端失败: %v", err)
		return false
	}
	if !utils.NatsPublishJSON(natsCli, alarmNatsSubject, msg) {
		log.Errorf("calc_eval_task: 发送告警消息失败 mrid=%s desc=%s", msg.Data.Mrid, msg.Data.Desc)
		return false
	}
	log.Infof("calc_eval_task: 告警消息已发送 mrid=%s desc=%s alarmState=%d alarmLevel=%d",
		msg.Data.Mrid, msg.Data.Desc, msg.Data.AlarmState, msg.Data.AlarmLevel)
	return true
}

// levelFlagField 返回级别对应的 Redis 标志字段名
func levelFlagField(level int) string {
	switch level {
	case 3:
		return "alarm_high3_flag"
	case 2:
		return "alarm_high2_flag"
	case 1:
		return "alarm_high1_flag"
	case -1:
		return "alarm_low1_flag"
	case -2:
		return "alarm_low2_flag"
	case -3:
		return "alarm_low3_flag"
	}
	return ""
}

// levelDirection 返回级别方向描述
func levelDirection(level int) string {
	if level > 0 {
		return "越上限"
	}
	return "越下限"
}

// toDigital 将浮点值转换为数字量（0 或 1）
func toDigital(v float64) int {
	if v != 0 {
		return 1
	}
	return 0
}

// absInt 返回整数绝对值
func absInt(n int) int {
	if n < 0 {
		return -n
	}
	return n
}

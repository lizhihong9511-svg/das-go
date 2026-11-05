package service

import (
	"context"
	"log"
	"strconv"
	"strings"
	"sync"
	"time"

	"git.utapp.cn/das-go/internal/das-dispatch-server/api"
	"git.utapp.cn/das-go/internal/das-dispatch-server/utils"
)

/**
遥测响应采样（下发后回看设备实际出力）。

与回执检测的分工：
 1. 回执检测（scheduleControlResultCheck）回答"指令是否送达且被设备接受"，来源是配置服务的结果 key；
 2. 遥测采样回答"设备出力到底变成了多少"，来源是实时库 t_dt_yc 的实时功率点。

两者刻意解耦：
 1. 回执成功不等于设备已执行完（储能功率爬坡、光伏限功率生效都是分钟级）；
 2. 回执超时/失败的设备同样可能后来真的执行了，若只在"回执成功"时采样，这类设备永远拿不到响应值。

口径说明（重要）：
	采样得到的 ControlValue 是"实测有功功率(kW)"，而 PlanValue 对储能/充电桩是"调节量"、
	对光伏是"限功率百分比"，两者不能直接相减。故下发时已把绝对目标功率落到 TargetPower，
	调控偏差统一按 ControlValue - TargetPower 计算。
*/

// courtsPowerSampleOffsets 遥测采样时间点（相对指令下发时刻），前疏后补
// 必要性：
//  1. 遥测由外部实时库刷新，5s 内大概率还是下发前的老值，过早采样算出的偏差恒等于 -planValue；
//  2. 储能/光伏出力变化有分钟级惯性，太晚又错过稳定态，故取 30/60/120 三点；
//  3. 与回执截止时间（180s）错开，避免两套任务同时读写同一条记录。
var courtsPowerSampleOffsets = []time.Duration{
	30 * time.Second,
	60 * time.Second,
	120 * time.Second,
}

const (
	// courtsPowerSampleStableDelta 判定出力趋于稳定的功率变化阈值(kW)
	// 相邻两次采样变化小于该值即认为已到稳态，不必等到最后一个采样点
	courtsPowerSampleStableDelta float32 = 0.5

	// courtsPowerSampleReadTimeout 单次遥测读取超时
	courtsPowerSampleReadTimeout = 2 * time.Second

	// courtsPowerSampleDedupTTL 同一管理器"采样结果已推送"标记的保留时长
	// 必要性：多台设备的最后一个采样点可能同一时刻收口，需要去重；用过即删避免无限增长
	courtsPowerSampleDedupTTL = 10 * time.Minute

	// courtsPowerSampleSlack 采样总时限的额外余量
	// 必要性：调度器任务可能因重启丢失，若只靠"每台都回写"判断收口会永久卡住
	courtsPowerSampleSlack = 30 * time.Second
)

// courtsPowerSampleDeadline 单台设备采样流程的总时限 = 最后一个采样点 + 余量
// 遥测时间戳一直不更新时最晚在最后采样点收口（标记 STALE），此处兜底防止任务丢失导致永不收口
var courtsPowerSampleDeadline = courtsPowerSampleOffsets[len(courtsPowerSampleOffsets)-1] + courtsPowerSampleSlack

// 采样状态
const (
	// courtsSampleStatusSampled 已采到"下发后刷新过"的有效值
	courtsSampleStatusSampled = "SAMPLED"
	// courtsSampleStatusStale 遥测值未刷新（时间戳早于下发时刻或缺失），不能当作响应值
	courtsSampleStatusStale = "STALE"
	// courtsSampleStatusNoData 无遥测数据（key 不存在 / 质量位无效）
	courtsSampleStatusNoData = "NO_DATA"
)

// courtsPowerSampleTarget 单台设备的采样上下文
type courtsPowerSampleTarget struct {
	// ManagerID 本轮管理器ID（聚合推送的粒度）
	ManagerID string
	// LogID 控制记录ID（采样结果回写的目标）
	LogID string
	// ControlID 目标设备mrid（遥测key的第二个维度）
	ControlID string
	// ControlAreaType 设备类型，决定遥测点
	ControlAreaType string
	// SendTime 指令下发时刻，用于判定遥测是否已刷新
	SendTime time.Time
}

// courtsSamplePushed 记录已推送过采样结果的管理器，保证每轮只推一次
var courtsSamplePushed sync.Map

// courtsSamplePending 在途采样任务：logID -> 截止时间
// 必要性：判断"该管理器下是否还有设备在采样"不能只看 SampleTime——
// 设备类型无对应遥测点（或采样注册被跳过）时 SampleTime 永远为空，
// 会让整个管理器的结果推送被永久卡住。改为按"是否存在未结束的采样任务"判断，
// 同时带上截止时间，任务丢失（进程重启）后标记会自动失效，不会残留
var courtsSamplePending sync.Map

// courtsPowerSampleInFlight 判断该控制记录的采样流程是否仍在进行
// 判定条件：存在在途标记且未超时；已超时的标记视为失效并清理，避免永久阻塞聚合推送
func courtsPowerSampleInFlight(logID string) bool {
	value, ok := courtsSamplePending.Load(logID)
	if !ok {
		return false
	}
	deadline, ok := value.(time.Time)
	if !ok || time.Now().After(deadline) {
		courtsSamplePending.Delete(logID)
		return false
	}
	return true
}

// courtsPowerSampleTaskID 采样任务ID：按管理器+控制记录唯一，重复注册会覆盖旧任务
func courtsPowerSampleTaskID(managerID, logID string) string {
	return "courts_sample_" + managerID + "_" + logID
}

// scheduleCourtsPowerSample 为一条已成功发出的控制记录注册遥测采样
// 注册时机是"指令发送成功"而非"回执成功"，这样回执超时/失败的设备也能采到实际出力
func (s *courtsBalanceService) scheduleCourtsPowerSample(target *courtsPowerSampleTarget) {
	if target == nil || target.LogID == "" {
		return
	}
	if _, ok := courtsDevicePowerProp[target.ControlAreaType]; !ok {
		log.Printf("遥测采样：设备类型无对应功率遥测点，跳过: type=%s, logId=%s",
			target.ControlAreaType, target.LogID)
		return
	}

	start := target.SendTime
	if start.IsZero() {
		start = time.Now()
	}
	// 登记在途标记：聚合推送据此判断"还有设备在采"，超时后自动失效
	courtsSamplePending.Store(target.LogID, start.Add(courtsPowerSampleDeadline))
	s.scheduleCourtsPowerSampleStep(target, start, 0, 0, false)
}

// scheduleCourtsPowerSampleStep 注册第 step 个采样点，未稳定时推进到下一个采样点
func (s *courtsBalanceService) scheduleCourtsPowerSampleStep(target *courtsPowerSampleTarget,
	start time.Time, step int, prev float32, hasPrev bool) {

	if step < 0 || step >= len(courtsPowerSampleOffsets) {
		return
	}

	// 采样点按"相对下发时刻"的绝对偏移计算，避免链式重排导致的时间漂移
	delay := courtsPowerSampleOffsets[step] - time.Since(start)
	if delay < 0 {
		delay = 0
	}
	last := step == len(courtsPowerSampleOffsets)-1

	utils.GetScheduler().Schedule(courtsPowerSampleTaskID(target.ManagerID, target.LogID), delay, func() {
		// 调度器为单协程顺序执行，采样涉及 Redis 与数据库 IO，放到独立协程避免阻塞其它定时任务
		go func() {
			ctx := context.Background()
			value, status, fresh := readCourtsPowerSample(target.ControlID, target.ControlAreaType, target.SendTime)

			// 稳定性判定：两次都采到刷新后的有效值且变化小于阈值，视为出力已到稳态
			if fresh && hasPrev && absCourtsValue(value-prev) < courtsPowerSampleStableDelta {
				s.finishCourtsPowerSample(ctx, target, value, courtsSampleStatusSampled)
				return
			}

			if last {
				// 最后一个采样点：无论是否稳定都收口，避免记录永久停留在未采样状态
				switch {
				case fresh:
					s.finishCourtsPowerSample(ctx, target, value, courtsSampleStatusSampled)
				case hasPrev:
					// 本次读取失败但此前采到过有效值，沿用上一次的结果
					s.finishCourtsPowerSample(ctx, target, prev, courtsSampleStatusSampled)
				default:
					s.finishCourtsPowerSample(ctx, target, 0, status)
				}
				return
			}

			s.scheduleCourtsPowerSampleStep(target, start, step+1, value, fresh)
		}()
	})
}

// finishCourtsPowerSample 回写采样结果，并在该管理器下全部设备采样完成后触发推送
func (s *courtsBalanceService) finishCourtsPowerSample(ctx context.Context,
	target *courtsPowerSampleTarget, value float32, status string) {

	// 先解除在途标记：采样流程到此结束，无论回写是否成功都不能再阻塞聚合推送
	courtsSamplePending.Delete(target.LogID)

	// 只有采到有效值才覆盖控制值；未刷新/无数据时保留原值，仅标记采样已结束
	var sampled *float32
	if status == courtsSampleStatusSampled {
		v := roundCourtsValue(value)
		sampled = &v
	}

	if err := s.balanceControlLogRepo.UpdateControlSample(ctx, target.LogID, sampled, time.Now(), status); err != nil {
		log.Printf("遥测采样结果回写失败: %v, logId=%s, status=%s", err, target.LogID, status)
		return
	}
	log.Printf("遥测采样完成: logId=%s, controlId=%s, type=%s, value=%.2f, status=%s",
		target.LogID, target.ControlID, target.ControlAreaType, value, status)

	s.pushCourtsSampleWhenAllDone(ctx, target.ManagerID)
}

// pushCourtsSampleWhenAllDone 该管理器下所有已下发设备都采样完成后，统一推送一次调控结果
// 必要性：逐台推送会让前端刷屏，且前端需要的是"本轮全部设备"的完整视图
func (s *courtsBalanceService) pushCourtsSampleWhenAllDone(ctx context.Context, managerID string) {
	if managerID == "" {
		return
	}

	logs, err := s.balanceControlLogRepo.ListByManagerIds(ctx, []string{managerID})
	if err != nil {
		log.Printf("遥测采样聚合：查询控制日志失败: %v, managerId=%s", err, managerID)
		return
	}

	sentCount := 0
	for _, item := range logs {
		if item == nil || !item.HasSendYkCmd {
			continue
		}
		if courtsPowerSampleInFlight(item.ID) {
			// 仍有设备在采样中，等最后一台完成再统一推送
			return
		}
		sentCount++
	}
	if sentCount == 0 {
		return
	}

	// 幂等：多台设备的最后一个采样点可能同一时刻收口，只推一次
	if _, loaded := courtsSamplePushed.LoadOrStore(managerID, struct{}{}); loaded {
		return
	}
	time.AfterFunc(courtsPowerSampleDedupTTL, func() { courtsSamplePushed.Delete(managerID) })

	manager, err := s.balanceManagerRepo.GetByID(ctx, managerID)
	if err != nil || manager == nil {
		log.Printf("遥测采样聚合：管理器不存在: %s, err=%v", managerID, err)
		return
	}

	s.sendCourtsSampleMessage(ctx, manager, logs, buildCourtsSampleReason(logs))
}

// readCourtsPowerSample 读取单台设备"下发后刷新过"的实时功率
// 返回 (功率, 采样状态, 是否有效)；是否有效要求：质量位正常 + 时间戳不早于下发时刻
// 必要性：没有新鲜度校验时，采到的可能是下发前的老值，会让前端看到"设备完全没响应"
func readCourtsPowerSample(deviceID, controlAreaType string, sendTime time.Time) (float32, string, bool) {
	prop, exists := courtsDevicePowerProp[controlAreaType]
	if !exists {
		return 0, courtsSampleStatusNoData, false
	}
	if globalRedisClient == nil || globalRedisClient.Client == nil {
		return 0, courtsSampleStatusNoData, false
	}

	ctx, cancel := context.WithTimeout(context.Background(), courtsPowerSampleReadTimeout)
	defer cancel()

	key := "t_dt_yc:" + deviceID + ":" + prop
	fields, err := globalRedisClient.Client.HGetAll(ctx, key).Result()
	if err != nil || len(fields) == 0 {
		return 0, courtsSampleStatusNoData, false
	}

	// 质量位非 1 表示该点不可信，与仓库内其它遥测读取口径保持一致
	if quality := strings.TrimSpace(fields["quality"]); quality != "" && quality != "1" {
		return 0, courtsSampleStatusNoData, false
	}

	value, err := strconv.ParseFloat(strings.TrimSpace(fields["value"]), 64)
	if err != nil {
		return 0, courtsSampleStatusNoData, false
	}

	stamp, ok := parseCourtsSampleStamp(fields["time_stamp"])
	if !ok {
		// 无时间戳则无法证明已刷新，按"未刷新"处理，绝不当作有效响应值
		return 0, courtsSampleStatusStale, false
	}
	if stamp.Before(sendTime) {
		return 0, courtsSampleStatusStale, false
	}

	return roundCourtsValue(float32(value)), courtsSampleStatusSampled, true
}

// parseCourtsSampleStamp 解析遥测时间戳，兼容秒级与毫秒级
// 口径与 store/database.timeFromTimestamp 保持一致：>=1e12 视为毫秒
func parseCourtsSampleStamp(raw string) (time.Time, bool) {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return time.Time{}, false
	}
	f, err := strconv.ParseFloat(raw, 64)
	if err != nil || f <= 0 {
		return time.Time{}, false
	}
	ts := int64(f)
	if ts >= 1e12 {
		return time.UnixMilli(ts), true
	}
	return time.Unix(ts, 0), true
}

// fillCourtsControlDeviation 计算调控偏差：实测功率 - 目标功率
// 仅在采样有效时给值，未刷新的记录保持为空，避免把老值当作响应值误导前端
func fillCourtsControlDeviation(logs []*api.BalanceControlLog) {
	for _, item := range logs {
		if !courtsLogSampledWithTarget(item) {
			continue
		}
		deviation := roundCourtsValue(item.ControlValue - item.TargetPower)
		item.Deviation = &deviation
	}
}

// courtsLogSampledWithTarget 判定控制记录是否参与调控评价（调控偏差与控制精度共用）
// 必要条件：已下发 + 采样有效 + 有确定的目标功率。
// 必要性：控制精度与调控偏差必须建立在同一批记录上，否则两处口径会各自漂移；
// 且只有"下发后刷新过"的实测值才能代表设备响应，回执成功与否不影响该判定。
func courtsLogSampledWithTarget(item *api.BalanceControlLog) bool {
	if item == nil || !item.HasSendYkCmd {
		return false
	}
	// 未刷新/无遥测数据时 ControlValue 是下发前的旧值或初始值，不能参与评价
	if item.SampleStatus != courtsSampleStatusSampled {
		return false
	}
	// 光伏恢复满出力没有确定目标（实际出力受光照制约），target_power 落库为 0，
	// 直接用 0 当目标会算出一个恒为大幅负值的"偏差"，反而误导前端，故跳过
	if item.ControlAreaType == courtsAreaPV && item.PlanValue > 0 && isZero(item.TargetPower, 2) {
		return false
	}
	return true
}

// buildCourtsSampleReason 生成采样结果说明，供前端直接展示
func buildCourtsSampleReason(logs []*api.BalanceControlLog) string {
	sampled, stale, noData := 0, 0, 0
	for _, item := range logs {
		if item == nil || !item.HasSendYkCmd {
			continue
		}
		switch item.SampleStatus {
		case courtsSampleStatusSampled:
			sampled++
		case courtsSampleStatusStale:
			stale++
		default:
			noData++
		}
	}
	if stale == 0 && noData == 0 {
		return "遥测调控结果已采集"
	}
	return "遥测调控结果已采集：已采到" + strconv.Itoa(sampled) +
		"台，遥测未刷新" + strconv.Itoa(stale) + "台，无遥测数据" + strconv.Itoa(noData) + "台"
}

// absCourtsValue 浮点绝对值
func absCourtsValue(value float32) float32 {
	if value < 0 {
		return -value
	}
	return value
}

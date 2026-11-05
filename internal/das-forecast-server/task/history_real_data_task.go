// @File history_real_data_task.go
// @Description 每日 00:05:00 触发，对每个已 Apply 的预测模型拉取真实历史功率数据，
// @Description 落库到 history_real_data_YYYYMM（历史实时数据，按月分表）。
// @Description
// @Description 数据来源（按 model_type 分流）：
// @Description   - Load（负荷）        → GET  /monitor/radioArea/getHistroyUserList（台区历史负荷，NORMAL_LOAD 分组）
// @Description   - Photovoltaic（光伏）→ POST /common/dataquery/history/listHisYcByCondition
// @Description     采集点 mrid = 模型 mrid + "TotW"（与 das-config-server 光伏台区曲线口径一致）
// @Description
// @Description 回看窗口（按"该 mrid 是否已有历史数据"分流）：
// @Description   - 首次（近 3 个月子表均无该 mrid 数据）→ 过去 7 天；
// @Description   - 非首次                                → 过去 1 天（增量补齐）。
// @Description
// @Description 落库语义：BatchSave 按 (mrid, record_time) 子表内 UPSERT，重复执行幂等。

package task

import (
	"context"
	"fmt"
	"sync"
	"time"

	"git.utapp.cn/das-go/internal/das-forecast-server/httpclient"
	"git.utapp.cn/das-go/internal/das-forecast-server/model/forecast/historyrealdata"
	"git.utapp.cn/das-go/internal/das-forecast-server/model/forecast/tbaseforecastmodel"
	"git.utapp.cn/das-go/internal/das-forecast-server/service/srv_interface"
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/log"
	"github.com/gin-gonic/gin"
)

// HistoryRealDataTaskOptions 历史实时数据补数任务配置。
type HistoryRealDataTaskOptions struct {
	Enable bool   // 是否启用
	Cron   string // cron 表达式（6段式：秒 分 时 日 月 周）；默认 "0 5 0 * * *"
	// FirstLookbackDays 首次回看天数（该 mrid 无历史数据时回补的窗口），默认 7。
	FirstLookbackDays int
	// IncrementalLookbackDays 非首次回看天数（增量补齐窗口），默认 1。
	IncrementalLookbackDays int
	// FirstJudgeMonths 首次判断回查的月份数（近 N 个月子表有数据即视为非首次），默认 3。
	FirstJudgeMonths int
}

// defaultHistoryRealDataCron 每日 00:05:00（凌晨 0 点过 5 分）。
const defaultHistoryRealDataCron = "0 5 0 * * *"

// defaultFirstLookbackDays 首次回补 7 天。
const defaultFirstLookbackDays = 7

// defaultIncrementalLookbackDays 非首次增量回补 1 天。
const defaultIncrementalLookbackDays = 1

// defaultFirstJudgeMonths 首次判断回查近 3 个月子表。
const defaultFirstJudgeMonths = 3

// pvPointSuffix 光伏采集点 mrid 后缀：模型台账 mrid + 该后缀 = 实际功率采集点 mrid。
// 与 das-config-server statistics_ photovoltaic.go 的 mrid+":TotW" 口径一致（少一个冒号）。
const pvPointSuffix = ":TotW"

// HistoryRealDataTask 历史实时数据定时补数任务。
type HistoryRealDataTask struct {
	forecastDataService srv_interface.ForecastDataService
	historyRealService  srv_interface.HistoryRealDataService
	yfkClient           *httpclient.YfkDataQueryClient
	config              *HistoryRealDataTaskOptions

	timer *time.Timer
	stop  chan struct{}
	once  sync.Once
}

// NewHistoryRealDataTask 构造定时任务实例（yfkClient 为 nil 时用 httpclient.NewDefault... 兜底构造）。
func NewHistoryRealDataTask(
	forecastDataService srv_interface.ForecastDataService,
	historyRealService srv_interface.HistoryRealDataService,
	yfkClient *httpclient.YfkDataQueryClient,
	config *HistoryRealDataTaskOptions,
) *HistoryRealDataTask {
	if config == nil {
		config = &HistoryRealDataTaskOptions{Enable: true}
	}
	if config.Cron == "" {
		config.Cron = defaultHistoryRealDataCron
	}
	if config.FirstLookbackDays <= 0 {
		config.FirstLookbackDays = defaultFirstLookbackDays
	}
	if config.IncrementalLookbackDays <= 0 {
		config.IncrementalLookbackDays = defaultIncrementalLookbackDays
	}
	if config.FirstJudgeMonths <= 0 {
		config.FirstJudgeMonths = defaultFirstJudgeMonths
	}
	if yfkClient == nil {
		yfkClient = httpclient.NewYfkDataQueryClient()
	}
	return &HistoryRealDataTask{
		forecastDataService: forecastDataService,
		historyRealService:  historyRealService,
		yfkClient:           yfkClient,
		config:              config,
		stop:                make(chan struct{}),
	}
}

// Start 启动调度。
func (t *HistoryRealDataTask) Start() {
	if t.config == nil || !t.config.Enable {
		log.Info("history real data task disabled")
		return
	}
	log.Infof("启动历史实时数据定时任务, cron=%s, 首次回补=%d天, 增量回补=%d天",
		t.config.Cron, t.config.FirstLookbackDays, t.config.IncrementalLookbackDays)

	// 不在启动时立即执行：历史真实数据应等上游采集库稳定后再补，
	// 冷启动补数可手工调 POST /config/forecast/history-real-data/import 或重启触发。
	wait := nextRunDuration(time.Now(), t.config.Cron)
	t.timer = time.AfterFunc(wait, t.schedule)
}

// Stop 停止调度。
func (t *HistoryRealDataTask) Stop() {
	if t.timer != nil {
		t.timer.Stop()
	}
	t.once.Do(func() { close(t.stop) })
	log.Info("停止历史实时数据定时任务")
}

// schedule 周期性调度。
func (t *HistoryRealDataTask) schedule() {
	select {
	case <-t.stop:
		return
	default:
	}
	t.runOnce()
	wait := nextRunDuration(time.Now(), t.config.Cron)
	t.timer = time.AfterFunc(wait, t.schedule)
}

// runOnce 执行一次历史实时数据补数。
func (t *HistoryRealDataTask) runOnce() {
	defer func() {
		if r := recover(); r != nil {
			log.Errorf("history real data task panic: %v", r)
		}
	}()
	log.Info("执行历史实时数据补数任务")

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Minute)
	defer cancel()
	gc := newTaskGinContext(ctx)

	// 1. 取全部已启用模型（status='Apply'），按 (mrid, model_type, algorithm_type) 去重。
	models, err := t.forecastDataService.ListActiveMrids(gc)
	if err != nil {
		log.Errorf("history real data task: 拉取已应用模型列表失败: %v", err)
		return
	}
	if len(models) == 0 {
		log.Warn("history real data task skipped: 未找到 status='Apply' 的预测模型")
		return
	}
	deduped := dedupActiveModels(models)
	log.Infof("历史实时数据任务: 候选模型 %d 个，去重后 %d 个", len(models), len(deduped))

	// 2. 逐模型拉取真实历史并落库（单模型失败不影响其他模型）。
	totalSaved := 0
	for _, m := range deduped {
		saved, err := t.runOnceForModel(gc, m)
		if err != nil {
			log.Errorf("history real data task: mrid=%s model_type=%s 失败: %v", m.Mrid, m.ModelType, err)
			continue
		}
		totalSaved += saved
	}
	log.Infof("历史实时数据补数任务完成, 落库 %d 条", totalSaved)
}

// runOnceForModel 处理单个模型：判断首次 → 计算窗口 → 按类型拉取 → 落库。
func (t *HistoryRealDataTask) runOnceForModel(gc *gin.Context, m *tbaseforecastmodel.TBaseForecastModel) (int, error) {
	if m == nil || m.Mrid == "" {
		return 0, fmt.Errorf("模型元数据为空或 mrid 缺失")
	}

	// 0. model_type → 上游历史通道设备类型；只接入负荷 / 光伏，其余跳过。
	deviceType, err := resolveDeviceType(m.ModelType)
	if err != nil {
		return 0, fmt.Errorf("不接入历史补数通道, 跳过: %w", err)
	}
	if deviceType != "NORMAL_LOAD" && deviceType != "PHOTOVOLTAIC" {
		return 0, fmt.Errorf("model_type=%s 暂不接入历史补数通道, 跳过", m.ModelType)
	}

	// 1. 判断该 mrid 是否首次入库 → 决定回看窗口。
	days, err := t.resolveLookbackDays(gc, m.Mrid)
	if err != nil {
		return 0, fmt.Errorf("判断首次入库失败: %w", err)
	}

	// 2. 计算 [now-days, now] 拉取窗口。
	now := time.Now()
	endStr := now.Format("2006-01-02 15:04:05")
	startStr := now.AddDate(0, 0, -days).Format("2006-01-02 15:04:05")

	// 3. 按数据源拉取真实历史测点。
	var points []httpclient.YfkHistoryRecordData
	var monitorMrid string
	switch deviceType {
	case "NORMAL_LOAD":
		// 负荷：台区 mrid + NORMAL_LOAD 分组（与预测任务 ListHistoryLoad 口径一致）。
		points, err = t.yfkClient.GetRadioAreaHistoryUserList(gc, m.Mrid, startStr, endStr, "NORMAL_LOAD")
		monitorMrid = "" // 台区级负荷数据，无单点采集点
	case "PHOTOVOLTAIC":
		// 光伏：采集点 mrid = 模型 mrid + "TotW"，走通用遥测历史接口。
		monitorMrid = m.Mrid + pvPointSuffix
		points, err = t.yfkClient.GetYcHistoryByCondition(gc, []string{monitorMrid}, startStr, endStr)
	}
	if err != nil {
		return 0, fmt.Errorf("拉取真实历史失败(%s, 窗口 %s ~ %s): %w", deviceType, startStr, endStr, err)
	}
	if len(points) == 0 {
		log.Warnf("history real data task: mrid=%s 窗口 %s ~ %s 无真实历史数据, 跳过", m.Mrid, startStr, endStr)
		return 0, nil
	}

	// 4. 转换为历史实时数据行（时间归一化 + 审计时间）。
	rows := make([]*historyrealdata.HistoryRealData, 0, len(points))
	dropped := 0
	for _, p := range points {
		tPoint, err := normalizeUpstreamPointTime(p.TimeStr, p.Time)
		if err != nil {
			dropped++
			continue
		}
		rows = append(rows, &historyrealdata.HistoryRealData{
			RadioAreaMrid:   m.RadioAreaMrid,
			ModelType:       m.ModelType,
			Mrid:            m.Mrid,
			MonitorMrid:     monitorMrid,
			RecordTime:      tPoint.Format("2006-01-02 15:04:05"),
			RecordTimeStamp: tPoint.Unix(),
			Value:           p.Value,
			CreateTime:      time.Now().Format("2006-01-02 15:04:05"),
			CreateTimeStamp: time.Now().Unix(),
		})
	}
	if dropped > 0 {
		log.Warnf("history real data task: mrid=%s 跳过 %d 条时间无法归一化的测点", m.Mrid, dropped)
	}
	if len(rows) == 0 {
		return 0, nil
	}

	// 5. 落库（按月子表分组 UPSERT，重复执行幂等）。
	saved, err := t.historyRealService.BatchSave(gc, rows)
	if err != nil {
		return saved, fmt.Errorf("落库失败: %w", err)
	}
	log.Infof("history real data task: mrid=%s device_type=%s 窗口=%s~%s 拉取 %d 点, 落库 %d 条",
		m.Mrid, deviceType, startStr, endStr, len(points), saved)
	return saved, nil
}

// resolveLookbackDays 决定回看窗口天数：
//   - 该 mrid 在近 FirstJudgeMonths 个月子表均无数据（首次）→ FirstLookbackDays（默认 7）；
//   - 已有数据（非首次）→ IncrementalLookbackDays（默认 1）。
//
// 判断出错时按"首次"降级处理（宁可多拉，UPSERT 幂等保证重跑无副作用）。
func (t *HistoryRealDataTask) resolveLookbackDays(gc *gin.Context, mrid string) (int, error) {
	months := make([]string, 0, t.config.FirstJudgeMonths)
	now := time.Now()
	for i := 0; i < t.config.FirstJudgeMonths; i++ {
		months = append(months, now.AddDate(0, -i, 0).Format(historyrealdata.HistoryRealDataSubTableMonthLayout))
	}
	has, err := t.historyRealService.HasAnyData(gc, months, mrid)
	if err != nil {
		log.Warnf("history real data task: mrid=%s 首次判断出错, 按首次(回补 %d 天)处理: %v",
			mrid, t.config.FirstLookbackDays, err)
		return t.config.FirstLookbackDays, nil
	}
	if has {
		return t.config.IncrementalLookbackDays, nil
	}
	return t.config.FirstLookbackDays, nil
}

// normalizeUpstreamPointTime 归一化上游测点时间：
//   - TimeStr 非空 → 按 "2006-01-02 15:04:05" 解析（主路径）；
//   - 否则 Time（时间戳，自动兼容秒 / 毫秒两种上游形态）。
//
// 两路都失败返回 error，由调用方丢弃该点。
func normalizeUpstreamPointTime(timeStr string, ts int64) (time.Time, error) {
	if timeStr != "" {
		if t, err := time.ParseInLocation("2006-01-02 15:04:05", timeStr, time.Local); err == nil {
			return t, nil
		}
		// TimeStr 存在但格式异常时也允许落到时间戳兜底。
	}
	if ts > 0 {
		// 毫秒时间戳（Java System.currentTimeMillis 量级）→ 转秒；秒时间戳原样。
		if ts > 1e12 {
			ts = ts / 1000
		}
		return time.Unix(ts, 0), nil
	}
	return time.Time{}, fmt.Errorf("测点时间无法归一化: timeStr=%q, time=%d", timeStr, ts)
}

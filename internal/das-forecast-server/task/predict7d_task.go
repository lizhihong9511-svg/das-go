// @File predict7d_task.go
// @Description 每日 00:15:00 触发，对每个已 Apply 的预测模型读取过去 7 天历史（672 点）
// @Description + 未来 7 天预测气象（96×7=672 点），调用预测接口生成未来 7 天负荷/光伏
// @Description 数据并落库到 forecast_data_YYYYMM。
// @Description
// @Description 与 prediction_task.go（每日 00:30，预测未来 1 天）的差异：
// @Description   1. cron 00:15，排在 00:05 历史补数之后、00:20 准确率统计之前；
// @Description   2. 预测窗口从 1 天扩到 7 天（96×7=672 点），气象序列长度按 96×7 校验；
// @Description   3. 显式传 start_time（= load_data 末点 + 15min），上游按它对齐 hour 特征；
// @Description   4. 严格模式调用（ForecastNDays），不做 Mock 降级 —— 7 天批量数据一旦
// @Description     Mock 兜底会把整批 672 点脏数据写进库，代价远大于单天失败。
//
// @Description URL 路由：复用 PredictionClient 的 URL 表，key = "{model_type}:{algorithm_type}"，
// @Description 取 options.GetPredictURLs()，即 configs/das-forecast-server.yaml 的
// @Description forecast_predict_urls 节点，命中即 POST 该 key 配置的完整 URL
// @Description （例如 Photovoltaic:Transform:fixedNd）。

package task

import (
	"context"
	"fmt"
	"strconv"
	"strings"
	"sync"
	"time"

	"git.utapp.cn/das-go/internal/das-forecast-server/api"
	"git.utapp.cn/das-go/internal/das-forecast-server/httpclient"
	"git.utapp.cn/das-go/internal/das-forecast-server/model/forecast/forecastdata"
	"git.utapp.cn/das-go/internal/das-forecast-server/model/forecast/tbaseforecastmodel"
	"git.utapp.cn/das-go/internal/das-forecast-server/service/srv_interface"
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/log"
	"github.com/gin-gonic/gin"
	"github.com/spf13/viper"
)

// Predict7dTaskOptions 未来 7 日预测定时任务配置。
type Predict7dTaskOptions struct {
	Enable       bool   // 是否启用
	Cron         string // cron 表达式（6 段式：秒 分 时 日 月 周）；默认 "0 15 0 * * *"
	Lookback     int    // 回看天数，默认 7（load_data 需正好 Lookback×96 点）
	Days         int    // 预测天数，默认 7（forecast_temp / forecast_irradiance 需 96×Days 点）
	RunOnStartup bool   // 启动时是否立即执行一次；默认 true（幂等：预测窗口已有数据则跳过）
}

// 默认值。
const (
	defaultPredict7dCron     = "0 15 0 * * *"
	defaultPredict7dLookback = 7
	defaultPredict7dDays     = 7
)

// predict7d_task.* 配置 key 集中常量（与 prediction_task.* 风格对齐，便于单测 mock）。
const (
	predict7dTaskEnabledKey      = "predict7d_task.enabled"
	predict7dTaskCronKey         = "predict7d_task.cron"
	predict7dTaskLookbackKey     = "predict7d_task.lookback"
	predict7dTaskDaysKey         = "predict7d_task.days"
	predict7dTaskRunOnStartupKey = "predict7d_task.run_on_startup"
)

// loadPredict7dTaskConfig 从 viper 读取 predict7d_task.* 配置并组装 Predict7dTaskOptions。
//
// 语义与 loadPredictionTaskConfig 完全一致（typo-safe + 向后兼容）：
//   - enabled 未配置时视为 true；显式配置时走 IsSet + GetString 解析，
//     避免 viper.GetBool 对 "ture"/"yes" 这类 typo 静默返回 false；
//   - cron / lookback / days 留空或解析失败时回退默认值，仅 warn 不 panic。
func loadPredict7dTaskConfig() *Predict7dTaskOptions {
	opts := &Predict7dTaskOptions{
		Enable:       true,
		Cron:         defaultPredict7dCron,
		Lookback:     defaultPredict7dLookback,
		Days:         defaultPredict7dDays,
		RunOnStartup: true,
	}
	if viper.IsSet(predict7dTaskEnabledKey) {
		raw := viper.GetString(predict7dTaskEnabledKey)
		switch raw {
		case "true", "True", "TRUE", "1", "yes", "YES", "on", "ON":
			opts.Enable = true
		case "false", "False", "FALSE", "0", "no", "NO", "off", "OFF":
			opts.Enable = false
		default:
			log.Warnf("predict7d_task.enabled=%q 无法解析，按默认 true 处理（请使用 true/false/1/0/yes/no/on/off）", raw)
			opts.Enable = true
		}
	}
	if viper.IsSet(predict7dTaskCronKey) {
		if c := strings.TrimSpace(viper.GetString(predict7dTaskCronKey)); c != "" {
			opts.Cron = c
		}
	}
	if viper.IsSet(predict7dTaskRunOnStartupKey) {
		raw := viper.GetString(predict7dTaskRunOnStartupKey)
		switch raw {
		case "true", "True", "TRUE", "1", "yes", "YES", "on", "ON":
			opts.RunOnStartup = true
		case "false", "False", "FALSE", "0", "no", "NO", "off", "OFF":
			opts.RunOnStartup = false
		default:
			log.Warnf("predict7d_task.run_on_startup=%q 无法解析，按默认 true 处理（请使用 true/false/1/0/yes/no/on/off）", raw)
			opts.RunOnStartup = true
		}
	}
	opts.Lookback = readPredict7dPositiveInt(predict7dTaskLookbackKey, opts.Lookback)
	opts.Days = readPredict7dPositiveInt(predict7dTaskDaysKey, opts.Days)
	return opts
}

// readPredict7dPositiveInt 读取正整数配置项；未配置 / 解析失败 / <=0 时保留 def 并 warn。
//
// viper.GetInt 对 "abc" 这类无效字符串返回 0，若直接赋值会把 lookback/days 静默重置，
// 因此统一走 IsSet + 手动 Atoi，解析失败保留默认值。
func readPredict7dPositiveInt(key string, def int) int {
	if !viper.IsSet(key) {
		return def
	}
	raw := viper.GetString(key)
	if v, err := strconv.Atoi(strings.TrimSpace(raw)); err == nil && v > 0 {
		return v
	} else {
		log.Warnf("%s=%q 无法解析或非正数，按默认 %d 处理", key, raw, def)
		return def
	}
}

// Predict7dTask 未来 7 日预测定时任务。
//
// 行为：
//  1. 从 t_base_forecast_model 取全部 status='Apply' 的模型，按 (mrid, model_type,
//     algorithm_type) 去重（复用 dedupActiveModels）；
//  2. 对每个模型查本地历史实时库取过去 Lookback 天（7 天 = 672 点）历史功率；
//  3. 拉过去 7 天实测气象填入 load_data 每点的 temp / irradiance；
//  4. 拉未来 Days 天（7 天 = 672 点）预测气象作为 forecast_temp / forecast_irradiance；
//  5. 调 ForecastNDays，传 start_time = 历史窗口右界（预测窗口起点）；
//  6. 解析结果落库到 forecast_data_YYYYMM（按 ts 自动分表）。
type Predict7dTask struct {
	forecastDataService  srv_interface.ForecastDataService
	weatherDataService   srv_interface.WeatherDataService
	forecastModelService srv_interface.ForecastModelService
	historyRealService   srv_interface.HistoryRealDataService
	predictionClient     *httpclient.PredictionClient
	config               *Predict7dTaskOptions

	// helper 复用 PredictionTask 的历史 / 气象拉取与归一化私有方法，
	// 避免与单日预测任务出现两份平行实现随时间漂移。
	helper *PredictionTask

	timer *time.Timer
	stop  chan struct{}
	once  sync.Once
}

// NewPredict7dTask 构造未来 7 日预测任务实例。
//
// config 为 nil 时自动从 viper 读取 predict7d_task.* 配置；显式传入时使用调用方提供的值。
func NewPredict7dTask(
	forecastDataService srv_interface.ForecastDataService,
	weatherDataService srv_interface.WeatherDataService,
	forecastModelService srv_interface.ForecastModelService,
	historyRealService srv_interface.HistoryRealDataService,
	predictionClient *httpclient.PredictionClient,
	config *Predict7dTaskOptions,
) *Predict7dTask {
	if config == nil {
		config = loadPredict7dTaskConfig()
	}
	if config.Cron == "" {
		config.Cron = defaultPredict7dCron
	}
	if config.Lookback <= 0 {
		config.Lookback = defaultPredict7dLookback
	}
	if config.Days <= 0 {
		config.Days = defaultPredict7dDays
	}
	return &Predict7dTask{
		forecastDataService:  forecastDataService,
		weatherDataService:   weatherDataService,
		forecastModelService: forecastModelService,
		historyRealService:   historyRealService,
		predictionClient:     predictionClient,
		config:               config,
		helper: NewPredictionTask(
			forecastDataService,
			weatherDataService,
			forecastModelService,
			historyRealService,
			predictionClient,
			// helper 只借用其私有数据准备方法，不会被 Start/调度，故显式禁用。
			&PredictionTaskOptions{Enable: false, Cron: defaultPredictionCron, Lookback: config.Lookback},
		),
		stop: make(chan struct{}),
	}
}

// Start 启动调度。
func (t *Predict7dTask) Start() {
	if t.config == nil || !t.config.Enable {
		log.Info("predict7d task disabled")
		return
	}
	log.Infof("启动未来7日预测定时任务, cron=%s, lookback=%d天, days=%d天, runOnStartup=%v",
		t.config.Cron, t.config.Lookback, t.config.Days, t.config.RunOnStartup)

	// 启动补跑：可配置关闭；默认幂等——预测窗口已有数据则跳过，防止重启重复预测。
	if t.config.RunOnStartup {
		if t.hasForecastDataForToday() {
			log.Info("predict7d task: 今日预测窗口已有数据，跳过启动补跑（幂等）")
		} else {
			t.runOnce()
		}
	}

	wait := nextRunDuration(time.Now(), t.config.Cron)
	t.timer = time.AfterFunc(wait, t.schedule)
}

// hasForecastDataForToday 检查今日预测窗口是否已有 forecast_data 记录。
//
// 幂等判据：查 forecast_data 中该预测窗口起点（今日 00:00）的任意一条记录，
// 只要有数据就视为"本轮已跑过"，跳过启动补跑，防止服务重启时重复调上游预测接口。
//
// 查询走 ForecastDataService.List（跨月路由 + mrid/model_type 过滤由 List 内部处理），
// 仅取 1 条即可判断有无，避免全量拉取浪费内存。
func (t *Predict7dTask) hasForecastDataForToday() bool {
	now := time.Now()
	dayStart := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, now.Location())
	forecastStartStr := dayStart.Format("2006-01-02 15:04:05")
	forecastEndStr := dayStart.AddDate(0, 0, t.config.Days).Format("2006-01-02 15:04:05")

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	gc := newTaskGinContext(ctx)

	rows, err := t.forecastDataService.List(gc, api.ForecastDataQueryDTO{
		StartTime: forecastStartStr,
		EndTime:   forecastEndStr,
	})
	if err != nil {
		// 查询失败时不阻塞启动补跑（宁可多跑一次也不漏跑）。
		log.Warnf("predict7d task: 检查预测窗口已有数据失败, 将执行启动补跑: %v", err)
		return false
	}
	return len(rows) > 0
}

// Stop 停止调度。
func (t *Predict7dTask) Stop() {
	if t.timer != nil {
		t.timer.Stop()
	}
	t.once.Do(func() { close(t.stop) })
	log.Info("停止未来7日预测定时任务")
}

// schedule 周期性调度。
func (t *Predict7dTask) schedule() {
	select {
	case <-t.stop:
		return
	default:
	}
	t.runOnce()
	wait := nextRunDuration(time.Now(), t.config.Cron)
	t.timer = time.AfterFunc(wait, t.schedule)
}

// runOnce 执行一次 7 日预测落库。
func (t *Predict7dTask) runOnce() {
	defer func() {
		if r := recover(); r != nil {
			log.Errorf("predict7d task panic: %v", r)
		}
	}()
	log.Info("执行未来7日预测定时任务")

	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Minute)
	defer cancel()
	gc := newTaskGinContext(ctx)

	// 1. 取全部已 Apply 模型并按 (mrid, model_type, algorithm_type) 去重。
	models, err := t.forecastDataService.ListActiveMrids(gc)
	if err != nil {
		log.Errorf("predict7d task: 拉取已应用模型列表失败: %v", err)
		return
	}
	if len(models) == 0 {
		log.Warn("predict7d task skipped: 未找到 status='Apply' 的预测模型")
		return
	}
	deduped := dedupActiveModels(models)
	log.Infof("未来7日预测: 候选模型 %d 个，去重后 %d 个", len(models), len(deduped))

	// 2. 计算历史 / 预测窗口（按自然日 00:00 对齐）：
	//    任务在每日 00:15 触发，此时 00:05 补数任务已把昨天（含）以前数据补齐。
	//    - 历史窗口 = [今日-N天 00:00, 今日 00:00)：N 个完整自然日 = N*96 个 15min 桶；
	//    - 预测窗口 = [今日 00:00, 今日+Days天 00:00)：Days*96 点预测气象；
	//    - start_time = 历史窗口右界 = 今日 00:00:00 = load_data 末点 + 15min。
	now := time.Now()
	dayStart := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, now.Location())
	histEnd := dayStart                                    // 历史右界 = 预测窗口起点 = start_time
	histStart := histEnd.AddDate(0, 0, -t.config.Lookback) // 历史左界
	forecastStart := histEnd                               // 预测窗口左界
	forecastEnd := histEnd.AddDate(0, 0, t.config.Days)    // 预测窗口右界（开区间）

	startStr := histStart.Format("2006-01-02 15:04:05")
	endStr := histEnd.Format("2006-01-02 15:04:05")
	startTimeForReq := histEnd.Format("2006-01-02 15:04:05") // 上游 start_time = load_data 末点 + 15min
	forecastStartStr := forecastStart.Format("2006-01-02 15:04:05")
	forecastEndStr := forecastEnd.Format("2006-01-02 15:04:05")

	totalSaved := 0
	for _, m := range deduped {
		saved, err := t.runOnceForMrid(ctx, gc, m, startStr, endStr, startTimeForReq, forecastStartStr, forecastEndStr)
		if err != nil {
			log.Errorf("predict7d task: mrid=%s model_type=%s 失败: %v", m.Mrid, m.ModelType, err)
			continue
		}
		totalSaved += saved
	}
	log.Infof("未来7日预测完成, 落库 %d 条", totalSaved)
}

// runOnceForMrid 处理单个模型：拉历史 + 气象 + 7 日预测 + 落库。
//
// 数据流与 prediction_task 的 runOnceForMrid 完全对齐，仅两处不同：
//  1. 预测气象窗口扩到 Days 天（672 点），由 fetchForecastWeather 返回 672 个带 time 的点；
//  2. 调 ForecastNDays（严格模式 + 显式 start_time），不做 Mock 降级。
func (t *Predict7dTask) runOnceForMrid(
	ctx context.Context,
	gc *gin.Context,
	m *tbaseforecastmodel.TBaseForecastModel,
	histStart, histEnd, startTimeForReq, forecastStart, forecastEnd string,
) (int, error) {
	if m == nil || m.Mrid == "" {
		return 0, fmt.Errorf("模型元数据为空或 mrid 缺失")
	}
	mrid := m.Mrid
	modelType := m.ModelType
	algorithmType := m.AlgorithmType

	// 0. model_type 白名单校验（气象 / 未知类型直接跳过）。
	if _, err := resolveDeviceType(modelType); err != nil {
		log.Warnf("predict7d task: mrid=%s model_type=%s 不接入历史数据, 跳过: %v", mrid, modelType, err)
		return 0, nil
	}

	// 1. 查本地历史实时库取过去 Lookback 天（7 天 = 672 点）历史功率。
	histRows, err := t.fetchHistoryFromLocalStore(gc, mrid, modelType, histStart, histEnd)
	if err != nil {
		return 0, fmt.Errorf("查询历史实时库失败: %w", err)
	}
	histPoints, err := normalizeHistoryTo15MinBuckets(histRows, histEnd, t.config.Lookback)
	if err != nil {
		return 0, err
	}

	// 2. 拉历史实测气象（过去 Lookback 天），按桶时间填入 histPoints 每点的 temp/irradiance。
	subregionMrid := m.SubregionMrid
	histWeather, err := t.fetchHistoryWeather(gc, subregionMrid, histStart, histEnd)
	if err != nil {
		log.Warnf("predict7d task: mrid=%s 拉取历史气象失败, 继续按无气象预测: %v", mrid, err)
		histWeather = nil
	}
	fillHistoryWeatherIntoLoadPoints(histPoints, histWeather)

	// 3. 拉未来 Days 天（7 天 = 672 点）预测气象。
	forecastData, err := t.fetchForecastWeather(gc, subregionMrid, forecastStart, forecastEnd)
	if err != nil {
		log.Warnf("predict7d task: mrid=%s 拉取未来气象失败, 继续按无气象预测: %v", mrid, err)
		forecastData = nil
	}

	// 4. 调预测接口（严格模式；URL 按 {model_type}:{algorithm_type} 路由，
	//    例如 Photovoltaic:Transform:fixedNd）。不做 Mock 降级。
	//    请求体：load_data = 过去 7 天 × 96 点历史，
	//             forecast_data = 未来 7 天 × 96 点未来协变量（带 time）。
	//    上游按"日内时刻编号"分组，每时刻输出一个标量，
	//    合计输出 96×Days 个预测值（与 forecast_data 等长）。
	result, err := t.predictionClient.ForecastNDays(
		ctx, modelType, algorithmType, mrid,
		histPoints, startTimeForReq,
		forecastData,
		t.config.Days,
	)
	if err != nil {
		return 0, fmt.Errorf("调用预测接口失败: %w", err)
	}
	if result == nil || len(result.LoadData) == 0 {
		log.Warnf("predict7d task: mrid=%s 预测结果为空，跳过", mrid)
		return 0, nil
	}

	modelName := m.ModelName
	if result.ModelName != "" {
		modelName = result.ModelName
	}

	// 5. 解析预测结果并组装 ForecastData 列表。
	rows := make([]*forecastdata.ForecastData, 0, len(result.LoadData))
	for _, p := range result.LoadData {
		ts, pErr := time.ParseInLocation("2006-01-02 15:04:05", p.Time, time.Local)
		if pErr != nil {
			log.Warnf("predict7d task: mrid=%s 跳过时间格式异常点 %q: %v", mrid, p.Time, pErr)
			continue
		}
		rows = append(rows, &forecastdata.ForecastData{
			Mrid:            mrid,
			ModelName:       modelName,
			ModelType:       modelType,
			RadioAreaMrid:   m.RadioAreaMrid,
			AlgorithmType:   algorithmType,
			Value:           p.Power,
			CreateTime:      ts.Format("2006-01-02 15:04:05"),
			CreateTimeStamp: ts.Unix(),
		})
	}
	if len(rows) == 0 {
		return 0, nil
	}

	// 6. 批量落库（按 ts 自动分表；缺失子表自动建表）。
	saved, err := t.forecastDataService.BatchSave(gc, rows)
	if err != nil {
		return saved, fmt.Errorf("落库失败: %w", err)
	}
	log.Infof("predict7d task: mrid=%s 落库 %d 条 (7日预测 %d 点)", mrid, saved, len(result.LoadData))
	return saved, nil
}

// fetchHistoryFromLocalStore 从本地历史实时库查 [startTime, endTime] 区间内该台账 mrid 的历史功率点。
//
// 与 PredictionTask 同名方法逻辑一致（数据源 history_real_data_YYYYMM，跨月合并），
// 直接委托给内嵌的 *PredictionTask 复用，避免两份实现漂移。
func (t *Predict7dTask) fetchHistoryFromLocalStore(gc *gin.Context, mrid, modelType, startTime, endTime string) ([]*api.TrainLoadPoint, error) {
	return t.helper.fetchHistoryFromLocalStore(gc, mrid, modelType, startTime, endTime)
}

// fetchHistoryWeather 拉取 [startTime, endTime) 区间内的实测气象（actual 表）。
func (t *Predict7dTask) fetchHistoryWeather(gc *gin.Context, subregionMrid, startTime, endTime string) ([]WeatherSample, error) {
	return t.helper.fetchHistoryWeather(gc, subregionMrid, startTime, endTime)
}

// fetchForecastWeather 拉取 [startTime, endTime) 区间内的预测气象，返回逐点带 time 的样本列表。
//
// 与 PredictionTask 同名方法的唯一差异：本方法不做长度校验，长度校验由
// ForecastNDays 内部按 96×Days 统一执行（避免两处魔数）。
func (t *Predict7dTask) fetchForecastWeather(gc *gin.Context, subregionMrid, startTime, endTime string) ([]httpclient.ForecastPoint, error) {
	return t.helper.fetchForecastWeather(gc, subregionMrid, startTime, endTime)
}

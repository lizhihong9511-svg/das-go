// @File prediction_task.go
// @Description 每日 00:30:00 触发，对每个已 Apply 的预测模型读取过去 7 天历史 + 未来温度，
// @Description 调用预测接口生成未来 1 天 96 点负荷数据，并落库到 forecast_data_YYYYMM
// @Description
// @Description 历史数据来源：直接查本地历史实时库（history_real_data_YYYYMM，按台账 mrid
// @Description + 时间范围跨月合并），不再调上游 HTTP 历史接口；历史库数据由每日 00:05
// @Description 的历史实时数据补数任务落库。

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

// PredictionTaskOptions 预测定时任务配置。
type PredictionTaskOptions struct {
	Enable   bool   // 是否启用
	Cron     string // cron 表达式（6段式：秒 分 时 日 月 周）；默认 "0 30 0 * * *"（每日 00:30）
	Lookback int    // 回看天数，默认 7（取过去 7 天历史负荷作为预测入参）
}

// defaultPredictionCron 每日 00:30:00（凌晨 0 点半，排在 00:05 历史补数任务之后）。
const defaultPredictionCron = "0 30 0 * * *"

// defaultPredictionLookback 默认回看天数。
const defaultPredictionLookback = 7

// prediction_task.* 配置 key 集中常量（与 forecast_train.* 风格对齐，便于跨文件引用 + 单测 mock）。
const (
	predictionTaskEnabledKey  = "prediction_task.enabled"
	predictionTaskCronKey     = "prediction_task.cron"
	predictionTaskLookbackKey = "prediction_task.lookback"
)

// loadPredictionTaskConfig 从 viper 读取 prediction_task.* 配置并组装 PredictionTaskOptions。
//
// 语义：
//   - prediction_task.enabled 未配置时视为 true（向后兼容，避免升级后默认禁用预测任务）；
//   - prediction_task.enabled 已配置时走 IsSet + GetString 解析，
//     避免 viper.GetBool 对 "ture"/"yes" 这类 typo 静默返回 false 导致预测被误禁用；
//   - cron 留空时使用默认 "0 30 0 * * *"（每日 00:30）；
//   - lookback <= 0 / 未配置时使用默认 7；
//   - 解析失败会 warn 一次但不会让 NewPredictionTask panic，方便 ops 即时改正。
//
// 与 forecast_train.isTrainEnabled 风格一致：集中常量、typo-safe、向后兼容。
func loadPredictionTaskConfig() *PredictionTaskOptions {
	opts := &PredictionTaskOptions{
		Enable:   true,
		Cron:     defaultPredictionCron,
		Lookback: defaultPredictionLookback,
	}
	if viper.IsSet(predictionTaskEnabledKey) {
		raw := viper.GetString(predictionTaskEnabledKey)
		switch raw {
		case "true", "True", "TRUE", "1", "yes", "YES", "on", "ON":
			opts.Enable = true
		case "false", "False", "FALSE", "0", "no", "NO", "off", "OFF":
			opts.Enable = false
		default:
			log.Warnf("prediction_task.enabled=%q 无法解析，按默认 true 处理（请使用 true/false/1/0/yes/no/on/off）", raw)
			opts.Enable = true
		}
	}
	if viper.IsSet(predictionTaskCronKey) {
		if c := strings.TrimSpace(viper.GetString(predictionTaskCronKey)); c != "" {
			opts.Cron = c
		}
	}
	if viper.IsSet(predictionTaskLookbackKey) {
		// viper.GetInt 对 "abc" 这类无效字符串会返回 0；为避免静默重置 lookback，
		// 走 IsSet + 手动解析：解析失败保留 default。
		raw := viper.GetString(predictionTaskLookbackKey)
		if v, err := strconv.Atoi(strings.TrimSpace(raw)); err == nil && v > 0 {
			opts.Lookback = v
		} else {
			log.Warnf("prediction_task.lookback=%q 无法解析，按默认 %d 处理", raw, defaultPredictionLookback)
		}
	}
	return opts
}

// PredictionTask 预测定时任务。
//
// 行为：
//  1. 从 t_base_forecast_model 取全部 status='Apply' 的 Mrid；
//  2. 对每个 Mrid 直接查本地历史实时库（history_real_data_YYYYMM）取过去 N 天负荷，
//     不再调上游 HTTP 历史接口（数据由每日 00:05 补数任务提前落库）；
//  3. 从 forecast_weather_data 子表取对应时间段的温度序列；
//  4. 调用 PredictionClient.Forecast 预测未来 1 天 96 点；
//  5. 落库到 forecast_data_YYYYMM（按 ts 自动分表，缺失子表自动建表）。
type PredictionTask struct {
	forecastDataService  srv_interface.ForecastDataService
	weatherDataService   srv_interface.WeatherDataService
	forecastModelService srv_interface.ForecastModelService
	historyRealService   srv_interface.HistoryRealDataService
	predictionClient     *httpclient.PredictionClient
	config               *PredictionTaskOptions

	timer *time.Timer
	stop  chan struct{}
	once  sync.Once
}

// NewPredictionTask 构造定时任务实例。
//
// config 为 nil 时自动从 viper 读取 prediction_task.* 配置（typo-safe、向后兼容）；
// 调用方显式传入 config 时，使用调用方提供的值（用于单测 / 特殊部署）。
func NewPredictionTask(
	forecastDataService srv_interface.ForecastDataService,
	weatherDataService srv_interface.WeatherDataService,
	forecastModelService srv_interface.ForecastModelService,
	historyRealService srv_interface.HistoryRealDataService,
	predictionClient *httpclient.PredictionClient,
	config *PredictionTaskOptions,
) *PredictionTask {
	if config == nil {
		config = loadPredictionTaskConfig()
	}
	if config.Cron == "" {
		config.Cron = defaultPredictionCron
	}
	if config.Lookback <= 0 {
		config.Lookback = defaultPredictionLookback
	}
	return &PredictionTask{
		forecastDataService:  forecastDataService,
		weatherDataService:   weatherDataService,
		forecastModelService: forecastModelService,
		historyRealService:   historyRealService,
		predictionClient:     predictionClient,
		config:               config,
		stop:                 make(chan struct{}),
	}
}

// Start 启动调度。
func (t *PredictionTask) Start() {
	if t.config == nil || !t.config.Enable {
		log.Info("prediction task disabled")
		return
	}
	log.Infof("启动预测定时任务, cron=%s, lookback=%d天", t.config.Cron, t.config.Lookback)

	// 首次启动立即执行一次，便于冷启动补做昨日预测。
	t.runOnce()

	wait := nextRunDuration(time.Now(), t.config.Cron)
	t.timer = time.AfterFunc(wait, t.schedule)
}

// Stop 停止调度。
func (t *PredictionTask) Stop() {
	if t.timer != nil {
		t.timer.Stop()
	}
	t.once.Do(func() { close(t.stop) })
	log.Info("停止预测定时任务")
}

// schedule 周期性调度。
func (t *PredictionTask) schedule() {
	select {
	case <-t.stop:
		return
	default:
	}
	t.runOnce()
	wait := nextRunDuration(time.Now(), t.config.Cron)
	t.timer = time.AfterFunc(wait, t.schedule)
}

// runOnce 执行一次预测落库。
func (t *PredictionTask) runOnce() {
	defer func() {
		if r := recover(); r != nil {
			log.Errorf("prediction task panic: %v", r)
		}
	}()
	log.Info("执行预测定时任务")

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Minute)
	defer cancel()
	gc := newTaskGinContext(ctx)

	// 1. 取全部已启用 Mrid。ListActiveMrids 返回 []*TBaseForecastModel，
	//    这里按 model 分组（光伏 / 负荷 / ...）选不同的设备类型传参拉历史；
	//    同一 (mrid, model_type, algorithm_type) 的行允许 Apply 多份，
	//    为避免重复预测：对 (mrid, model_type, algorithm_type) 三元组去重，保留最早一条。
	models, err := t.forecastDataService.ListActiveMrids(gc)
	if err != nil {
		log.Errorf("prediction task: 拉取已应用模型列表失败: %v", err)
		return
	}
	if len(models) == 0 {
		log.Warn("prediction task skipped: 未找到 status='Apply' 的预测模型")
		return
	}
	deduped := dedupActiveModels(models)
	log.Infof("预测任务: 候选模型 %d 个，去重后 %d 个", len(models), len(deduped))

	// 2. 计算历史 / 预测时间窗口（按自然日 00:00 对齐）。
	//    任务在每日 00:30 触发，此时 00:05 补数任务已把昨天（含）以前的数据补齐：
	//    - 历史窗口 = [今日-N天 00:00, 今日 00:00)：N 个完整自然日，
	//      起止都落在 15min 整点上，归一化后恰好 N*96 个桶，边界不丢点，
	//      也不会把"今天尚未产生的数据"算进历史（原 23:55 口径的 23:45 右界在 00:30 触发时指向未来）；
	//    - endTime 同时作为历史右界与预测目标日起点，
	//      气象 / 预测窗口 = [今日 00:00, 明日 00:00)（未来 1 天 96 点）。
	now := time.Now()
	dayStart := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, now.Location())
	endTime := dayStart
	startTime := endTime.AddDate(0, 0, -t.config.Lookback)
	startStr := startTime.Format("2006-01-02 15:04:05")
	endStr := endTime.Format("2006-01-02 15:04:05")

	totalSaved := 0
	for _, m := range deduped {
		saved, err := t.runOnceForMrid(ctx, gc, m, startStr, endStr)
		if err != nil {
			log.Errorf("prediction task: mrid=%s model_type=%s 失败: %v", m.Mrid, m.ModelType, err)
			continue
		}
		totalSaved += saved
	}
	log.Infof("预测任务完成, 落库 %d 条", totalSaved)
}

// dedupActiveModels 对 ListActiveMrids 结果按 (mrid, model_type, algorithm_type) 去重。
//
// 背景：t_base_forecast_model 没有强联合唯一约束（AddWithExcel 是 service 层校验），
// 历史数据允许同一 mrid + model_type + algorithm_type 多行 status='Apply'。
// 同一三元组重复预测会产生完全相同的下游数据，落库重复键会冲突。
//
// 规则：同三元组保留 create_time 最早的一条（与 manual_predict 优先级一致）。
// 不引入额外 DB 查询，纯内存去重；ListActiveMrids 单次扫描 O(n) 完成。
func dedupActiveModels(models []*tbaseforecastmodel.TBaseForecastModel) []*tbaseforecastmodel.TBaseForecastModel {
	if len(models) <= 1 {
		return models
	}
	type key struct{ mrid, modelType, algoType string }
	order := make([]key, 0, len(models))
	best := make(map[key]*tbaseforecastmodel.TBaseForecastModel, len(models))
	for _, m := range models {
		if m == nil || m.Mrid == "" {
			continue
		}
		k := key{m.Mrid, m.ModelType, m.AlgorithmType}
		if existing, ok := best[k]; ok {
			if m.CreateTime != "" && (existing.CreateTime == "" || m.CreateTime < existing.CreateTime) {
				best[k] = m
			}
		} else {
			best[k] = m
			order = append(order, k)
		}
	}
	out := make([]*tbaseforecastmodel.TBaseForecastModel, 0, len(order))
	for _, k := range order {
		out = append(out, best[k])
	}
	return out
}

// runOnceForMrid 处理单个模型：拉历史 + 气象 + 预测 + 落库。
//
// 模型分组（resolveDeviceType 只做 model_type 白名单校验）：
//   - model_type='Load'         → 负荷预测
//   - model_type='Photovoltaic' → 光伏预测
//   - model_type='Storage' / 'Transformer' → 同样走本地历史库，留待扩展
//
// 数据流：
//  1. 按 mrid + 时间范围查本地历史实时库（history_real_data_YYYYMM，跨月合并），
//     归一化为 N*96 个 15min 整桶（不再调上游 HTTP 历史接口）；
//  2. 拉历史窗口内的实测气象（actual_weather_data_YYYYMM），按桶时间把 temp/irradiance 填入 histPoints；
//  3. 拉预测目标日的预测气象（forecast_weather_data_YYYYMM），得到 96 点 forecastData（带 time）；
//  4. 调预测接口，传 LoadData（含历史气象）+ ForecastData（未来协变量）；
//  5. 解析预测结果并落库，model_type 写入 forecast_data.model_type 用于查询 / 统计分组。
func (t *PredictionTask) runOnceForMrid(ctx context.Context, gc *gin.Context, m *tbaseforecastmodel.TBaseForecastModel, startTime, endTime string) (int, error) {
	if m == nil || m.Mrid == "" {
		return 0, fmt.Errorf("模型元数据为空或 mrid 缺失")
	}
	mrid := m.Mrid
	modelType := m.ModelType
	algorithmType := m.AlgorithmType

	// 0. model_type 白名单校验（气象 / 未知类型直接跳过该模型）。
	if _, err := resolveDeviceType(modelType); err != nil {
		log.Warnf("prediction task: mrid=%s model_type=%s 不接入历史数据, 跳过: %v",
			mrid, modelType, err)
		return 0, nil
	}

	// 1. 查本地历史实时库取过去 N 天历史功率（history_real_data_YYYYMM 跨月合并），
	//    数据由每日 00:05 历史补数任务 / 手动导入 提前落库。
	histRows, err := t.fetchHistoryFromLocalStore(gc, mrid, modelType, startTime, endTime)
	if err != nil {
		return 0, fmt.Errorf("查询历史实时库失败: %w", err)
	}
	histPoints, err := normalizeHistoryTo15MinBuckets(histRows, endTime, t.config.Lookback)
	if err != nil {
		return 0, err
	}

	// 2. 拉历史实测气象 + 预测目标日的预测气象。
	//    anchor = 历史窗口右界 endTime = 预测目标日起点（今日 00:00:00）：
	//    - 历史气象 [anchor-N天, anchor) 与 histPoints 的 N*96 个桶一一对齐；
	//    - 预测气象 [anchor, anchor+1d) 对齐预测目标日的 96 点。
	anchor, _ := time.ParseInLocation("2006-01-02 15:04:05", endTime, time.Local)
	historyWeatherStart := anchor.AddDate(0, 0, -t.config.Lookback)
	historyWeatherEnd := anchor
	forecastWeatherStart := anchor
	forecastWeatherEnd := anchor.AddDate(0, 0, 1)

	// subregionMrid 缺省时空气象拉取将由 queryWeather 返回空切片；
	// 这里不报错，便于"未配气象测点的模型"也能继续预测（按纯气象=0）。
	subregionMrid := m.SubregionMrid
	histWeather, err := t.fetchHistoryWeather(gc, subregionMrid,
		historyWeatherStart.Format("2006-01-02 15:04:05"),
		historyWeatherEnd.Format("2006-01-02 15:04:05"))
	if err != nil {
		log.Warnf("prediction task: mrid=%s 拉取历史气象失败, 继续按无气象预测: %v", mrid, err)
		histWeather = nil
	}
	// 3. 把历史气象按桶时间填入 histPoints（每点都带 Temp / Irradiance，缺失保持 0）。
	fillHistoryWeatherIntoLoadPoints(histPoints, histWeather)

	forecastData, err := t.fetchForecastWeather(gc, subregionMrid,
		forecastWeatherStart.Format("2006-01-02 15:04:05"),
		forecastWeatherEnd.Format("2006-01-02 15:04:05"),
	)
	if err != nil {
		log.Warnf("prediction task: mrid=%s 拉取未来气象失败, 继续按无气象预测: %v", mrid, err)
		forecastData = nil
	}

	// 4. 模型元数据已经在入参 m 中拿到（modelName / modelType / algorithmType），
	//    用于路由预测接口 + 落库字段填充；不再二次 GetByMrid 节省 DB 调用。
	modelName := m.ModelName
	modelTypeForSave := modelType
	algorithmTypeForSave := algorithmType

	// 5. 调预测接口（或 Mock）；按 (modelType, algorithmType) 查 URL 表。
	//    请求体：load_data = 过去 7 天 × 96 点历史（含 temp/irradiance），
	//             forecast_data = 预测目标日 96 点未来协变量（带 time）。
	//    上游按"日内时刻编号"分组：96 个时刻 id 各自取 7 天同钟点历史 + 1 个未来点，
	//    逐时刻输出一个标量，合计 96 个预测值。
	result, err := t.predictionClient.Forecast(ctx, modelType, algorithmType, mrid, histPoints, forecastData, anchor.Format("2006-01-02 15:04:05"))
	if err != nil {
		return 0, fmt.Errorf("调用预测接口失败: %w", err)
	}
	if result == nil || len(result.LoadData) == 0 {
		log.Warnf("prediction task: mrid=%s 预测结果为空，跳过", mrid)
		return 0, nil
	}
	if result.ModelName != "" {
		modelName = result.ModelName
	}

	// 5. 解析预测结果并组装 ForecastData 列表。
	rows := make([]*forecastdata.ForecastData, 0, len(result.LoadData))
	for _, p := range result.LoadData {
		t, pErr := time.ParseInLocation("2006-01-02 15:04:05", p.Time, time.Local)
		if pErr != nil {
			log.Warnf("prediction task: mrid=%s 跳过时间格式异常点 %q: %v", mrid, p.Time, pErr)
			continue
		}
		rows = append(rows, &forecastdata.ForecastData{
			Mrid:            mrid,
			ModelName:       modelName,
			ModelType:       modelTypeForSave,
			RadioAreaMrid:   m.RadioAreaMrid,
			AlgorithmType:   algorithmTypeForSave,
			Value:           p.Power,
			CreateTime:      t.Format("2006-01-02 15:04:05"),
			CreateTimeStamp: t.Unix(),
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
	log.Infof("prediction task: mrid=%s 落库 %d 条 (预测 %d 点)", mrid, saved, len(result.LoadData))
	return saved, nil
}

// fetchHistoryFromLocalStore 从本地历史实时库查 [startTime, endTime] 区间内该台账 mrid 的历史功率点。
//
// 数据源：history_real_data_YYYYMM（按 record_time 跨月子表合并，record_time asc）；
// 只按 mrid + 时间范围过滤，光伏 / 负荷共用同一条查询路径（补数任务已按模型分流写入）。
// 返回 []api.TrainLoadPoint 与原 HTTP 通道结构对齐，供 normalizeHistoryTo15MinBuckets 复用。
func (t *PredictionTask) fetchHistoryFromLocalStore(gc *gin.Context, mrid, modelType, startTime, endTime string) ([]*api.TrainLoadPoint, error) {
	if t.historyRealService == nil {
		return nil, fmt.Errorf("历史实时库服务未注入")
	}
	rows, err := t.historyRealService.List(gc, api.HistoryRealDataQueryDTO{
		Mrid:      mrid,
		ModelType: modelType,
		StartTime: startTime,
		EndTime:   endTime,
	})
	if err != nil {
		return nil, err
	}
	points := make([]*api.TrainLoadPoint, 0, len(rows))
	for _, r := range rows {
		if r == nil || r.RecordTime == "" {
			continue
		}
		points = append(points, &api.TrainLoadPoint{
			Time:  r.RecordTime,
			Power: r.Value,
		})
	}
	return points, nil
}

// WeatherSample 拉取到的单条气象测点（统一内部格式，避免 forecast/actual 两套 model 互引）。
type WeatherSample struct {
	Time       string  // 时刻字符串 "yyyy-MM-dd HH:mm:ss"
	Temp       float64 // 气温 ℃
	Irradiance float64 // 短波辐射 W/m²
}

// fetchHistoryWeather 拉取 [startTime, endTime) 区间内的实测气象（actual 表）。
//
// 数据源：actual_weather_data_YYYYMM（Open-Meteo Archive 拉取）；
// 查询时按 subregionMrid 过滤；按 data_time asc 返回。
// 无数据时返回空切片（不报错，调用方按"无气象"继续预测）。
func (t *PredictionTask) fetchHistoryWeather(gc *gin.Context, subregionMrid, startTime, endTime string) ([]WeatherSample, error) {
	if t.weatherDataService == nil {
		return nil, nil
	}
	return t.queryWeather(gc, subregionMrid, startTime, endTime, "archive")
}

// fetchForecastWeather 拉取 [startTime, endTime) 区间内的预测气象（forecast 表）。
//
// 数据源：forecast_weather_data_YYYYMM（Open-Meteo Forecast 或历史预测值）；
// 返回逐点带 time 的样本列表，与预测入参 ForecastData 对齐。
//
// 每点必须自带 time：上游按"日内时刻编号"分组建模 —— 同一个时刻 id
// （如都是 10:00）的未来协变量靠 time 定位，才能与同时刻的 7 天历史序列配对。
// 无数据时返回空切片，调用方按"无气象"继续预测。
func (t *PredictionTask) fetchForecastWeather(gc *gin.Context, subregionMrid, startTime, endTime string) ([]httpclient.ForecastPoint, error) {
	if t.weatherDataService == nil {
		return nil, nil
	}
	samples, err := t.queryWeather(gc, subregionMrid, startTime, endTime, "")
	if err != nil {
		return nil, err
	}
	out := make([]httpclient.ForecastPoint, 0, len(samples))
	for _, s := range samples {
		out = append(out, httpclient.ForecastPoint{
			Time:       s.Time,
			Temp:       s.Temp,
			Irradiance: s.Irradiance,
		})
	}
	return out, nil
}

// queryWeather 通用按时间区间拉取气象测点（按 source 区分实测/预测表）。
//
// 返回：[]WeatherSample，按 data_time asc；
// 错误语义：service 出错立即返回（数据库层错误），无数据时返回空切片（不报错）。
func (t *PredictionTask) queryWeather(gc *gin.Context, subregionMrid, startTime, endTime, source string) ([]WeatherSample, error) {
	dto := api.WeatherDataQueryDTO{
		SubregionMrid: subregionMrid,
		StartTime:     startTime,
		EndTime:       endTime,
		Source:        source,
	}
	rows, err := t.weatherDataService.List(gc, dto)
	if err != nil {
		return nil, err
	}
	if len(rows) == 0 {
		return nil, nil
	}
	out := make([]WeatherSample, 0, len(rows))
	for _, r := range rows {
		out = append(out, WeatherSample{
			Time:       r.DataTime,
			Temp:       r.Temp,
			Irradiance: r.Radiation,
		})
	}
	return out, nil
}

// fillHistoryWeatherIntoLoadPoints 把过去 7 天的实测气象按时刻精确填入 histPoints 每点的 Temp/Irradiance 字段。
//
// 实现：
//   - 用 time.Time Unix() 作为 map key 做 O(1) 查找；
//   - histPoints[i].Time 已是 15min 整倍数（normalizeHistoryTo15MinBuckets 保证了），遍历一遍 map 写入即可；
//   - 缺失的桶（上游没数据）保持 0（与历史功率缺失补 0 一致语义）。
func fillHistoryWeatherIntoLoadPoints(histPoints []httpclient.HistoryLoadPoint, samples []WeatherSample) {
	if len(histPoints) == 0 || len(samples) == 0 {
		return
	}
	sampleByTs := make(map[int64]WeatherSample, len(samples))
	for _, s := range samples {
		pt, err := time.ParseInLocation("2006-01-02 15:04:05", s.Time, time.Local)
		if err != nil {
			continue
		}
		sampleByTs[pt.Unix()] = s
	}
	for i := range histPoints {
		pt, err := time.ParseInLocation("2006-01-02 15:04:05", histPoints[i].Time, time.Local)
		if err != nil {
			continue
		}
		if s, ok := sampleByTs[pt.Unix()]; ok {
			histPoints[i].Temp = s.Temp
			histPoints[i].Irradiance = s.Irradiance
		}
	}
}

// forecastHistoryDayBuckets 每天 96 桶（24h × 4 个/小时）。
const forecastHistoryDayBuckets = 96

// resolveDeviceType 把 model_type 字符串规范化为上游 yfk-common-dataquery 的
// HistoryRecordVo.Mrid 取值（设备类型白名单）。
//
// 支持的形态（大小写不敏感，按 ToUpper 比较）：
//   - "Photovoltaic" / "photovoltaic" / "PHOTOVOLTAIC" / "PV" → "PHOTOVOLTAIC"
//   - "Load"         / "load"         / "NORMAL_LOAD"         → "NORMAL_LOAD"
//   - "Storage"      / "storage"      / "STORAGE"             → "STORAGE"
//   - "Transformer"  / "transformer"  / "TRANSFORMER"         → "TRANSFORMER"
//   - "Weather"      / "weather"      / "WEATHER"             → 返回 error，气象模型不接入历史通道
//   - 其它 / 空      → 返回 error，避免误拉到陌生 vo
//
// 设计要点：
//  1. 与 service/forecast_data_service.go resolveDeviceType 功能重叠但允许 task 层
//     本地调用，避免跨包 import；规则完全一致；
//  2. 返回 error 而非静默默认值，是为了避免新增的 model_type 字段拼写错误时拉不到
//     历史却被预测任务"静默继续"；建议运维核对台账命名后再启动预测。
func resolveDeviceType(modelType string) (string, error) {
	key := strings.ToUpper(strings.TrimSpace(modelType))
	switch key {
	case "PHOTOVOLTAIC", "PV":
		return "PHOTOVOLTAIC", nil
	case "LOAD", "NORMAL_LOAD":
		return "NORMAL_LOAD", nil
	case "STORAGE":
		return "STORAGE", nil
	case "TRANSFORMER":
		return "TRANSFORMER", nil
	case "WEATHER":
		return "", fmt.Errorf("气象模型不接入历史通道")
	case "":
		return "", fmt.Errorf("model_type 为空，无法决定上游历史通道")
	default:
		return "", fmt.Errorf("未知的 model_type=%q，无法映射到上游设备类型", modelType)
	}
}

// normalizeHistoryTo15MinBuckets 把历史点规整为 days*96 个 15min 整倍数点。
//
// 入参：
//   - histRows : fetchHistoryFromLocalStore 返回的原始点（来自本地历史实时库）；
//   - windowEnd: 历史窗口右界（"yyyy-MM-dd HH:mm:ss"，同时是预测目标日起点，如今日 00:00:00），
//     历史窗口 = [windowEnd - days, windowEnd)；
//   - days     : 回看天数（prediction_task.lookback），<=0 时按默认 7 处理。
//
// 行为：
//   - **整 15min 校验**：Time 解析后若 minute 不是 0/15/30/45 或 second/nanosecond != 0 → 剔除；
//   - **去重**：同一 15min 桶多个值只保留第一个；
//   - **缺失补 0**：从 windowStart 到 windowEnd 共 days*96 桶，缺失桶补 0（"合理补全"，由偶发漏采或补采但未到对齐边界引起）；
//   - **顺序**：返回的切片按 15min 升序，便于预测接口按序消费。
//
// 失败语义：
//   - windowEnd 解析失败 → 立即 error；
//   - histRows 完全为空（本地库 0 条数据） → 立即 error（提示先等 00:05 补数任务落库）。
func normalizeHistoryTo15MinBuckets(histRows []*api.TrainLoadPoint, windowEnd string, days int) ([]httpclient.HistoryLoadPoint, error) {
	anchor, err := time.ParseInLocation("2006-01-02 15:04:05", windowEnd, time.Local)
	if err != nil {
		return nil, fmt.Errorf("历史窗口右界时间格式错误(%q): %w", windowEnd, err)
	}
	if days <= 0 {
		days = defaultPredictionLookback
	}
	// 历史窗口 [anchor - days, anchor)，含左不含右；桶数 = days * 96。
	windowStart := anchor.AddDate(0, 0, -days)
	bucketCount := days * forecastHistoryDayBuckets

	if len(histRows) == 0 {
		return nil, fmt.Errorf("未查询到过去%d天的历史数据（本地历史实时库无该 mrid 数据，请确认 00:05 补数任务已落库），无法预测", days)
	}

	// 1. 过滤 15min 整倍数点 + 去重。
	bucketToPower := make(map[int64]float64, bucketCount)
	dropped := 0
	for _, r := range histRows {
		if r == nil || r.Time == "" {
			continue
		}
		pt, err := time.ParseInLocation("2006-01-02 15:04:05", r.Time, time.Local)
		if err != nil {
			dropped++
			continue
		}
		// 整 15min 边界：minute ∈ {0,15,30,45} 且秒/纳秒必须为 0。
		if pt.Nanosecond() != 0 || pt.Second() != 0 || pt.Minute()%15 != 0 {
			dropped++
			continue
		}
		// 桶外（早于 windowStart 或 晚于/等于 anchor）→ 丢弃。
		if pt.Before(windowStart) || !pt.Before(anchor) {
			dropped++
			continue
		}
		bucketKey := pt.Unix() // 整 15min 的秒级 ts 唯一
		if _, exists := bucketToPower[bucketKey]; exists {
			// 同一桶多次出现：保留首次，丢弃后续。
			dropped++
			continue
		}
		bucketToPower[bucketKey] = r.Power
	}
	if dropped > 0 {
		log.Warnf("normalizeHistoryTo15MinBuckets: 丢弃非整15min / 重复 / 桶外点 %d 条", dropped)
	}

	// 2. 缺失补 0：按 days*96 桶顺序输出。
	out := make([]httpclient.HistoryLoadPoint, 0, bucketCount)
	missing := 0
	for i := 0; i < bucketCount; i++ {
		ts := windowStart.Add(time.Duration(i) * 15 * time.Minute)
		key := ts.Unix()
		power, ok := bucketToPower[key]
		if !ok {
			missing++
			power = 0
		}
		out = append(out, httpclient.HistoryLoadPoint{
			Time:  ts.Format("2006-01-02 15:04:05"),
			Power: power,
		})
	}
	if missing > 0 {
		log.Warnf("normalizeHistoryTo15MinBuckets: 历史窗口内 %d/%d 桶缺失，已补 0 (设备存在漏采或补数任务未到 15min 边界)",
			missing, bucketCount)
	}
	return out, nil
}

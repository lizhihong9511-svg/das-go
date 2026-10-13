// @File prediction_task.go
// @Description 每日 23:55:00 触发，对每个已 Apply 的预测模型读取过去 7 天历史 + 未来温度，
// @Description 调用预测接口生成未来 1 天 96 点负荷数据，并落库到 forecast_data_YYYYMM

package task

import (
	"context"
	"fmt"
	"sync"
	"time"

	"git.utapp.cn/das-go/internal/das-forecast-server/api"
	"git.utapp.cn/das-go/internal/das-forecast-server/httpclient"
	"git.utapp.cn/das-go/internal/das-forecast-server/model/forecast/forecastdata"
	"git.utapp.cn/das-go/internal/das-forecast-server/model/forecast/tbaseforecastmodel"
	"git.utapp.cn/das-go/internal/das-forecast-server/service/srv_interface"
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/log"
	"github.com/gin-gonic/gin"
)

// PredictionTaskOptions 预测定时任务配置。
type PredictionTaskOptions struct {
	Enable   bool   // 是否启用
	Cron     string // cron 表达式（6段式：秒 分 时 日 月 周）；默认 "0 55 23 * * *"
	Lookback int    // 回看天数，默认 7（取过去 7 天历史负荷作为预测入参）
}

// defaultPredictionCron 每日 23:55:00。
const defaultPredictionCron = "0 55 23 * * *"

// defaultPredictionLookback 默认回看天数。
const defaultPredictionLookback = 7

// PredictionTask 预测定时任务。
//
// 行为：
//  1. 从 t_base_forecast_model 取全部 status='Apply' 的 Mrid；
//  2. 对每个 Mrid 调用 forecastDataService.ListHistoryLoad 拉取过去 N 天负荷；
//  3. 从 forecast_weather_data 子表取对应时间段的温度序列；
//  4. 调用 PredictionClient.Forecast 预测未来 1 天 96 点；
//  5. 落库到 forecast_data_YYYYMM（按 ts 自动分表，缺失子表自动建表）。
type PredictionTask struct {
	forecastDataService  srv_interface.ForecastDataService
	weatherDataService   srv_interface.WeatherDataService
	forecastModelService srv_interface.ForecastModelService
	predictionClient     *httpclient.PredictionClient
	config               *PredictionTaskOptions

	timer *time.Timer
	stop  chan struct{}
	once  sync.Once
}

// NewPredictionTask 构造定时任务实例。
func NewPredictionTask(
	forecastDataService srv_interface.ForecastDataService,
	weatherDataService srv_interface.WeatherDataService,
	forecastModelService srv_interface.ForecastModelService,
	predictionClient *httpclient.PredictionClient,
	config *PredictionTaskOptions,
) *PredictionTask {
	if config == nil {
		config = &PredictionTaskOptions{Enable: true, Cron: defaultPredictionCron, Lookback: defaultPredictionLookback}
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

	// 1. 取全部已启用 Mrid。
	mrids, err := t.forecastDataService.ListActiveMrids(gc)
	if err != nil {
		log.Errorf("prediction task: 拉取已应用模型列表失败: %v", err)
		return
	}
	if len(mrids) == 0 {
		log.Warn("prediction task skipped: 未找到 status='Apply' 的预测模型")
		return
	}
	log.Infof("预测任务: 待处理 Mrid=%d 个", len(mrids))

	// 2. 计算过去 N 天的起止时间（窗口对齐到 00:00 ~ 23:45，避免边界丢点）。
	now := time.Now()
	endTime := time.Date(now.Year(), now.Month(), now.Day(), 23, 45, 0, 0, now.Location())
	startTime := endTime.AddDate(0, 0, -t.config.Lookback)
	startStr := startTime.Format("2006-01-02 15:04:05")
	endStr := endTime.Format("2006-01-02 15:04:05")

	totalSaved := 0
	for _, mrid := range mrids {
		saved, err := t.runOnceForMrid(ctx, gc, mrid, startStr, endStr)
		if err != nil {
			log.Errorf("prediction task: mrid=%s 失败: %v", mrid, err)
			continue
		}
		totalSaved += saved
	}
	log.Infof("预测任务完成, 落库 %d 条", totalSaved)
}

// runOnceForMrid 处理单个 Mrid：拉历史 + 气象 + 预测 + 落库。
//
// 数据流：
//  1. 拉过去 7 天的历史负荷（yfk-common-dataquery），归一化为 672 个 15min 整桶；
//  2. 拉过去 7 天的实测气象（actual_weather_data_YYYYMM），按桶时间把 temp/irradiance 填入 histPoints；
//  3. 拉未来 1 天的预测气象（forecast_weather_data_YYYYMM），得到 96 点 forecastTemp/forecastIrradiance；
//  4. 调预测接口，传 LoadData（含历史气象）+ ForecastTemp/ForecastIrradiance；
//  5. 解析预测结果并落库。
func (t *PredictionTask) runOnceForMrid(ctx context.Context, gc *gin.Context, mrid, startTime, endTime string) (int, error) {
	// 1. 拉过去 N 天的历史负荷（HTTP 调 yfk-common-dataquery）。
	histRows, err := t.forecastDataService.ListHistoryLoad(gc, mrid, startTime, endTime)
	if err != nil {
		return 0, fmt.Errorf("拉取历史负荷失败: %w", err)
	}
	histPoints, err := normalizeHistoryTo15MinBuckets(histRows, startTime)
	if err != nil {
		return 0, err
	}

	// 2. 拉过去 7 天的实测气象 + 未来 1 天的预测气象。
	//    历史窗口 [startTime - 7d, startTime)，未来窗口 [startTime, endTime) — 但预测是按 1 天，所以按 startTime 起点 + 1d 算。
	anchor, _ := time.ParseInLocation("2006-01-02 15:04:05", startTime, time.Local)
	historyWeatherStart := anchor.AddDate(0, 0, -7)
	historyWeatherEnd := anchor
	forecastWeatherStart := anchor
	forecastWeatherEnd := anchor.AddDate(0, 0, 1)

	histWeather, err := t.fetchHistoryWeather(gc, mrid, historyWeatherStart.Format("2006-01-02 15:04:05"), historyWeatherEnd.Format("2006-01-02 15:04:05"))
	if err != nil {
		log.Warnf("prediction task: mrid=%s 拉取历史气象失败, 继续按无气象预测: %v", mrid, err)
		histWeather = nil
	}
	// 3. 把历史气象按桶时间填入 histPoints（每点都带 Temp / Irradiance，缺失保持 0）。
	fillHistoryWeatherIntoLoadPoints(histPoints, histWeather)

	forecastTemp, forecastIrradiance, err := t.fetchForecastWeather(gc, mrid,
		forecastWeatherStart.Format("2006-01-02 15:04:05"),
		forecastWeatherEnd.Format("2006-01-02 15:04:05"),
	)
	if err != nil {
		log.Warnf("prediction task: mrid=%s 拉取未来气象失败, 继续按无气象预测: %v", mrid, err)
		forecastTemp = nil
		forecastIrradiance = nil
	}

	// 4. 取模型元数据（model_type / algorithm_type），用于路由预测接口 + 落库字段填充。
	modelName := ""
	modelType := ""
	algorithmType := ""
	if t.forecastModelService != nil {
		if m, gErr := t.forecastModelService.GetByMrid(gc, mrid); gErr == nil && m != nil {
			modelName = m.ModelName
			modelType = m.ModelType
			algorithmType = m.AlgorithmType
		} else if gErr != nil {
			log.Warnf("prediction task: mrid=%s 取模型信息失败: %v", mrid, gErr)
		}
	}

	// 5. 调预测接口（或 Mock）；按 (modelType, algorithmType) 查 URL 表。
	result, err := t.predictionClient.Forecast(ctx, modelType, algorithmType, mrid, histPoints, forecastTemp, forecastIrradiance)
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
			ModelType:       modelType,
			AlgorithmType:   algorithmType,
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

// WeatherSample 拉取到的单条气象测点（统一内部格式，避免 forecast/actual 两套 model 互引）。
type WeatherSample struct {
	Time       string  // 时刻字符串 "yyyy-MM-dd HH:mm:ss"
	Temp       float64 // 气温 ℃
	Irradiance float64 // 短波辐射 W/m²
}

// fetchHistoryWeather 拉取 [startTime, endTime) 区间内的实测气象（actual 表）。
//
// 数据源：actual_weather_data_YYYYMM（Open-Meteo Archive 拉取）；
// 查询时按 model.SubregionMrid 过滤；按 data_time asc 返回。
// 无数据时返回空切片（不报错，调用方按"无气象"继续预测）。
func (t *PredictionTask) fetchHistoryWeather(gc *gin.Context, mrid, startTime, endTime string) ([]WeatherSample, error) {
	if t.weatherDataService == nil {
		return nil, nil
	}
	forecastModel, err := t.getModelInfo(gc, mrid)
	if err != nil || forecastModel == nil {
		return nil, err
	}
	return t.queryWeather(gc, forecastModel.SubregionMrid, startTime, endTime, "archive")
}

// fetchForecastWeather 拉取 [startTime, endTime) 区间内的预测气象（forecast 表）。
//
// 数据源：forecast_weather_data_YYYYMM（Open-Meteo Forecast 或历史预测值）；
// 返回两个等长切片：temps[0..95]、irradiance[0..95]，与预测入参 ForecastTemp/ForecastIrradiance 对齐。
// 无数据时返回空切片，调用方按"无气象"继续预测。
func (t *PredictionTask) fetchForecastWeather(gc *gin.Context, mrid, startTime, endTime string) ([]float64, []float64, error) {
	if t.weatherDataService == nil {
		return nil, nil, nil
	}
	forecastModel, err := t.getModelInfo(gc, mrid)
	if err != nil || forecastModel == nil {
		return nil, nil, err
	}
	samples, err := t.queryWeather(gc, forecastModel.SubregionMrid, startTime, endTime, "")
	if err != nil {
		return nil, nil, err
	}
	temps := make([]float64, 0, len(samples))
	irrs := make([]float64, 0, len(samples))
	for _, s := range samples {
		temps = append(temps, s.Temp)
		irrs = append(irrs, s.Irradiance)
	}
	return temps, irrs, nil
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

// getModelInfo 取 Mrid 对应的模型元数据（仅读，便于获取 model_type / algorithm_type）。
//
// 该方法保留为可选实现：forecastModelService 注入为 nil 时跳过。
func (t *PredictionTask) getModelInfo(gc *gin.Context, mrid string) (*tbaseforecastmodel.TBaseForecastModel, error) {
	if t.forecastModelService == nil {
		return nil, nil
	}
	return t.forecastModelService.GetByMrid(gc, mrid)
}

// forecastHistoryBuckets 预测入参要求 7 天 × 96 桶 = 672 个 15min 采样点。
const forecastHistoryBuckets = 96 * 7

// forecastHistoryDayBuckets 每天 96 桶（24h × 4 个/小时）。
const forecastHistoryDayBuckets = 96

// normalizeHistoryTo15MinBuckets 把上游拉到的历史点规整为 672 个 15min 整倍数点。
//
// 入参：
//   - histRows : ListHistoryLoad 返回的原始点（来自 yfk-common-dataquery）；
//   - startTime: 预测窗口起点（字符串 "yyyy-MM-dd HH:mm:ss"），历史窗口 = [startTime - 7days, startTime)。
//
// 行为：
//   - **整 15min 校验**：Time 解析后若 minute 不是 0/15/30/45 或 second/nanosecond != 0 → 剔除；
//   - **去重**：同一 15min 桶多个值只保留第一个；
//   - **缺失补 0**：从 windowStart 到 startTime 共 672 桶，缺失桶补 0（"合理补全"，由上游偶发漏采或补采但未到对齐边界引起）；
//   - **顺序**：返回的切片按 15min 升序，便于预测接口按序消费。
//
// 失败语义：
//   - startTime 解析失败 → 立即 error；
//   - histRows 完全为空（上游 0 条数据） → 立即 error（"未查询到过去7天的历史数据"）。
func normalizeHistoryTo15MinBuckets(histRows []*api.TrainLoadPoint, startTime string) ([]httpclient.HistoryLoadPoint, error) {
	anchor, err := time.ParseInLocation("2006-01-02 15:04:05", startTime, time.Local)
	if err != nil {
		return nil, fmt.Errorf("start_time格式错误: %w", err)
	}
	// 历史窗口 [anchor - 7days, anchor)，含左不含右。
	windowStart := anchor.AddDate(0, 0, -7)

	if len(histRows) == 0 {
		return nil, fmt.Errorf("未查询到过去7天的历史数据（mrid对应设备无任何测点），无法预测")
	}

	// 1. 过滤 15min 整倍数点 + 去重。
	bucketToPower := make(map[int64]float64, forecastHistoryBuckets)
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

	// 2. 缺失补 0：按 672 桶顺序输出。
	out := make([]httpclient.HistoryLoadPoint, 0, forecastHistoryBuckets)
	missing := 0
	for i := 0; i < forecastHistoryBuckets; i++ {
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
		log.Warnf("normalizeHistoryTo15MinBuckets: 历史窗口内 %d/%d 桶缺失，已补 0 (mrid 设备存在漏采或上游未到 15min 边界)",
			missing, forecastHistoryBuckets)
	}
	return out, nil
}

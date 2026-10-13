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

// runOnceForMrid 处理单个 Mrid：拉历史 + 温度 + 预测 + 落库。
func (t *PredictionTask) runOnceForMrid(ctx context.Context, gc *gin.Context, mrid, startTime, endTime string) (int, error) {
	// 1. 拉过去 N 天的历史负荷（本地 forecast_data_YYYYMM）。
	histRows, err := t.forecastDataService.ListHistoryLoad(gc, mrid, startTime, endTime)
	if err != nil {
		return 0, fmt.Errorf("拉取历史负荷失败: %w", err)
	}
	histPoints := make([]httpclient.HistoryLoadPoint, 0, len(histRows))
	for _, r := range histRows {
		if r.CreateTime == "" {
			continue
		}
		histPoints = append(histPoints, httpclient.HistoryLoadPoint{
			Time:  r.CreateTime,
			Power: r.Value,
		})
	}
	if len(histPoints) == 0 {
		log.Warnf("prediction task: mrid=%s 过去 %s ~ %s 无历史数据，跳过", mrid, startTime, endTime)
		return 0, nil
	}

	// 2. 拉对应时间段的温度序列（forecast_weather_data_YYYYMM）。
	//    当前简化实现：拉任意一个 region 的温度序列；无气象数据时降级为 nil。
	temps, err := t.fetchTemperatureSeries(gc, startTime, endTime)
	if err != nil {
		log.Warnf("prediction task: mrid=%s 拉取温度失败, 继续按无温度预测: %v", mrid, err)
		temps = nil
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

	// 3. 调预测接口（或 Mock）；按 (modelType, algorithmType) 查 URL 表。
	result, err := t.predictionClient.Forecast(ctx, modelType, algorithmType, mrid, histPoints, temps)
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

// fetchTemperatureSeries 拉取 startTime~endTime 区间内的温度序列。
//
// 数据源：forecast_weather_data_YYYYMM。简化策略：取任意 region 的温度序列，
// 按 data_time_stamp asc 拼接成 []float64；无数据时返回 nil。
func (t *PredictionTask) fetchTemperatureSeries(gc *gin.Context, startTime, endTime string) ([]float64, error) {
	if t.weatherDataService == nil {
		return nil, nil
	}
	dto := api.WeatherDataQueryDTO{
		StartTime: startTime,
		EndTime:   endTime,
	}
	rows, err := t.weatherDataService.List(gc, dto)
	if err != nil {
		return nil, err
	}
	if len(rows) == 0 {
		return nil, nil
	}
	out := make([]float64, 0, len(rows))
	for _, r := range rows {
		out = append(out, r.Temp)
	}
	return out, nil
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

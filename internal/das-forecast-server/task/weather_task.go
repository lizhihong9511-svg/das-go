// @File weather_task.go
// @Description 每日 23:45:00 触发，通过 Open-Meteo 拉取明日气象（96 点）并落库

package task

import (
	"context"
	"sync"
	"time"

	"git.utapp.cn/das-go/internal/das-forecast-server/api"
	"git.utapp.cn/das-go/internal/das-forecast-server/service/srv_interface"
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/log"
)

// WeatherTaskOptions 气象任务配置。
type WeatherTaskOptions struct {
	Enable  bool                   // 是否启用
	Cron    string                 // cron 表达式（6段式）；默认 "0 45 23 * * *"
	Regions []api.WeatherRegionDTO // 待查询地区列表
}

// defaultWeatherCron 每日 23:45:00。
const defaultWeatherCron = "0 45 23 * * *"

// WeatherTask 气象数据定时任务。
type WeatherTask struct {
	weatherService srv_interface.WeatherDataService
	config         *WeatherTaskOptions

	timer *time.Timer
	stop  chan struct{}
	once  sync.Once
}

// NewWeatherTask 构造气象任务实例。
func NewWeatherTask(weatherService srv_interface.WeatherDataService, config *WeatherTaskOptions) *WeatherTask {
	if config == nil {
		config = &WeatherTaskOptions{Enable: true, Cron: defaultWeatherCron}
	}
	if config.Cron == "" {
		config.Cron = defaultWeatherCron
	}
	return &WeatherTask{
		weatherService: weatherService,
		config:         config,
		stop:           make(chan struct{}),
	}
}

// Start 启动调度。
func (t *WeatherTask) Start() {
	if t.config == nil || !t.config.Enable {
		log.Info("weather task disabled")
		return
	}
	log.Infof("启动气象定时任务, cron=%s, regions=%d", t.config.Cron, len(t.config.Regions))

	t.runOnce()

	wait := nextRunDuration(time.Now(), t.config.Cron)
	t.timer = time.AfterFunc(wait, t.schedule)
}

// Stop 停止调度。
func (t *WeatherTask) Stop() {
	if t.timer != nil {
		t.timer.Stop()
	}
	t.once.Do(func() { close(t.stop) })
	log.Info("停止气象定时任务")
}

// schedule 周期性调度。
func (t *WeatherTask) schedule() {
	select {
	case <-t.stop:
		return
	default:
	}
	t.runOnce()
	wait := nextRunDuration(time.Now(), t.config.Cron)
	t.timer = time.AfterFunc(wait, t.schedule)
}

// runOnce 执行一次气象拉取。
//
// 行为顺序：
//  1. 拉明日预测（Open-Meteo Forecast API → source=openmeteo）；
//  2. 补录昨日实测（Open-Meteo Archive API → source=archive）。
//
// 两步互不影响：预测落库失败不会阻断实况补录，反之亦然。
func (t *WeatherTask) runOnce() {
	defer func() {
		if r := recover(); r != nil {
			log.Errorf("weather task panic: %v", r)
		}
	}()
	if len(t.config.Regions) == 0 {
		log.Warn("weather task skipped: regions is empty")
		return
	}
	log.Infof("执行气象数据拉取, regions=%d", len(t.config.Regions))
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Minute)
	defer cancel()

	// 1. 明日预测（已有的预测落盘逻辑）。
	if _, err := t.weatherService.FetchAndSaveTomorrow(ctx, t.config.Regions); err != nil {
		log.Errorf("weather task: 明日预测拉取失败: %v", err)
	}

	// 2. 昨日实测补录（按需求补的实况历史落盘逻辑）。
	//    date 留空 → service 内部默认取昨日（time.Now().AddDate(0,0,-1)）。
	if _, err := t.weatherService.FetchAndSaveYesterday(ctx, t.config.Regions, ""); err != nil {
		log.Errorf("weather task: 昨日实况补录失败: %v", err)
	}
}

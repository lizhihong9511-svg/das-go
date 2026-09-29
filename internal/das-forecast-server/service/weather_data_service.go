package service

import (
	"context"
	"fmt"
	"strings"
	"time"

	"git.utapp.cn/das-go/internal/das-forecast-server/api"
	"git.utapp.cn/das-go/internal/das-forecast-server/httpclient"
	"git.utapp.cn/das-go/internal/das-forecast-server/model/forecast/actualweatherdata"
	"git.utapp.cn/das-go/internal/das-forecast-server/model/forecast/forecastweatherdata"
	"git.utapp.cn/das-go/internal/das-forecast-server/service/srv_interface"
	"git.utapp.cn/das-go/internal/das-forecast-server/utils"
	"git.utapp.cn/das-go/internal/pkg/code"
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/errors"
	"github.com/gin-gonic/gin"
)

type weatherDataService struct {
	srv              srv_interface.Server
	openMeteoHTTP    *httpclient.OpenMeteoClient
	openMeteoArchive *httpclient.OpenMeteoClient
}

func newWeatherDataService(srv srv_interface.Server) srv_interface.WeatherDataService {
	return &weatherDataService{
		srv:              srv,
		openMeteoHTTP:    httpclient.NewOpenMeteoClient(),
		openMeteoArchive: httpclient.NewOpenMeteoArchiveClient(),
	}
}

// FetchAndSaveTomorrow 拉取明日气象并按 96 点落库。
//
// 流程：
//  1. 对每个 region 调用 Open-Meteo 拉明日 24h 小时级数据；
//  2. 把每个整点数值扩展为 4 个 15min 点（值不变，落库时间不同）；
//  3. 通过 GORM 自动调 TableName() 写到 forecast_weather_data_YYYYMM 子表。
func (s *weatherDataService) FetchAndSaveTomorrow(ctx context.Context, regions []api.WeatherRegionDTO) ([]*forecastweatherdata.ForecastWeatherData, error) {
	if len(regions) == 0 {
		return nil, nil
	}

	out := make([]*forecastweatherdata.ForecastWeatherData, 0)
	for _, r := range regions {
		cctx, cancel := context.WithTimeout(ctx, 15*time.Second)
		samples, err := s.openMeteoHTTP.QueryTomorrowHourly(cctx, r.Latitude, r.Longitude)
		cancel()
		if err != nil {
			fmt.Printf("[weather] openmeteo fetch failed, region=%s: %v\n", r.SubregionMrid, err)
			continue
		}
		rows := expandTo96Points(samples, r)
		if err := s.srv.Store().GetGORMDB().WithContext(ctx).Create(&rows).Error; err != nil {
			fmt.Printf("[weather] batch insert failed, region=%s: %v\n", r.SubregionMrid, err)
			continue
		}
		out = append(out, rows...)
	}
	return out, nil
}

// FetchAndSaveYesterday 拉取指定日期（默认昨日）的实测气象并按 96 点落库到实测表。
//
// 与 FetchAndSaveTomorrow 区别：
//   - 数据源：Open-Meteo Archive API（archive-api.open-meteo.com）而非 Forecast API；
//   - 数据性质：实测而非预测；
//   - 物理表：actual_weather_data_YYYYMM（与预测表分离，互不覆盖）。
//
// 流程与 FetchAndSaveTomorrow 一致：每个 region 一份 24h 小时级实测 → 扩成 96 点 → 写入
// actual_weather_data_YYYYMM。子表缺失时按 BatchSave 兜底建表逻辑处理。
func (s *weatherDataService) FetchAndSaveYesterday(ctx context.Context, regions []api.WeatherRegionDTO, date string) ([]*actualweatherdata.ActualWeatherData, error) {
	if len(regions) == 0 {
		return nil, nil
	}
	if date == "" {
		date = time.Now().AddDate(0, 0, -1).Format("2006-01-02")
	}

	out := make([]*actualweatherdata.ActualWeatherData, 0)
	for _, r := range regions {
		cctx, cancel := context.WithTimeout(ctx, 15*time.Second)
		samples, err := s.openMeteoArchive.QueryYesterdayHourly(cctx, r.Latitude, r.Longitude, date)
		cancel()
		if err != nil {
			fmt.Printf("[weather-archive] openmeteo archive fetch failed, region=%s, date=%s: %v\n", r.SubregionMrid, date, err)
			continue
		}
		rows := expandActualTo96Points(samples, r)
		if err := s.saveActualWeatherRowsWithAutoMigrate(ctx, rows); err != nil {
			fmt.Printf("[weather-archive] batch insert failed, region=%s, date=%s: %v\n", r.SubregionMrid, date, err)
			continue
		}
		out = append(out, rows...)
	}
	return out, nil
}

// saveActualWeatherRowsWithAutoMigrate 按月份分组落库到 actual_weather_data_YYYYMM，
// 子表缺失时 AutoMigrate 兜底建表。
//
// 与 saveWeatherRowsWithAutoMigrate（预测表）保持对称：分表策略 / 兜底建表逻辑完全一致，
// 仅表前缀不同。实测/预测物理隔离，便于上层独立展示与对比。
func (s *weatherDataService) saveActualWeatherRowsWithAutoMigrate(ctx context.Context, rows []*actualweatherdata.ActualWeatherData) error {
	if len(rows) == 0 {
		return nil
	}
	groups := make(map[string][]*actualweatherdata.ActualWeatherData, 2)
	for _, r := range rows {
		if r.DataTimeStamp <= 0 {
			continue
		}
		month := time.Unix(r.DataTimeStamp, 0).Format(actualweatherdata.ActualWeatherSubTableMonthLayout)
		groups[month] = append(groups[month], r)
	}
	for month, group := range groups {
		tableName := actualweatherdata.TableNameByMonth(month)
		db := s.srv.Store().GetGORMDB().WithContext(ctx)
		if err := db.Table(tableName).AutoMigrate(&actualweatherdata.ActualWeatherData{}); err != nil {
			return fmt.Errorf("建表 %s 失败: %w", tableName, err)
		}
		if err := db.Table(tableName).Create(&group).Error; err != nil {
			return fmt.Errorf("写入 %s 失败: %w", month, err)
		}
	}
	return nil
}

// expandActualTo96Points 把每个小时级样本扩展为 4 个 15min 点，写入 actual_weather_data_YYYYMM。
func expandActualTo96Points(samples []httpclient.WeatherSample, r api.WeatherRegionDTO) []*actualweatherdata.ActualWeatherData {
	if len(samples) == 0 {
		return nil
	}
	now := time.Now()
	createStr := now.Format("2006-01-02 15:04:05")
	createStamp := now.Unix()

	out := make([]*actualweatherdata.ActualWeatherData, 0, 96)
	for _, s := range samples {
		base := time.Unix(s.DataTimeStamp, 0).UTC()
		for k := 0; k < 4; k++ {
			ts := base.Add(time.Duration(k) * 15 * time.Minute).Unix()
			tStr := base.Add(time.Duration(k) * 15 * time.Minute).Format("2006-01-02 15:04:05")
			rec := &actualweatherdata.ActualWeatherData{
				ID:              utils.GenerateID(),
				SubregionMrid:   r.SubregionMrid,
				Latitude:        r.Latitude,
				Longitude:       r.Longitude,
				DataTime:        tStr,
				DataTimeStamp:   ts,
				Radiation:       s.Radiation,
				Temp:            s.Temp,
				Source:          "archive",
				CreateTime:      createStr,
				CreateTimeStamp: createStamp,
			}
			out = append(out, rec)
		}
	}
	return out
}

// expandTo96Points 把每个小时级样本扩展为 4 个 15min 点。
//
// 96 个 15min 点对应：00:00 / 00:15 / 00:30 / 00:45 / 01:00 / ... / 23:45。
// 在每个小时内取相同的辐射/温度值；时间按 15min 步长递增。
func expandTo96Points(samples []httpclient.WeatherSample, r api.WeatherRegionDTO) []*forecastweatherdata.ForecastWeatherData {
	if len(samples) == 0 {
		return nil
	}
	now := time.Now()
	createStr := now.Format("2006-01-02 15:04:05")
	createStamp := now.Unix()

	out := make([]*forecastweatherdata.ForecastWeatherData, 0, 96)
	for _, s := range samples {
		base := time.Unix(s.DataTimeStamp, 0).UTC()
		for k := 0; k < 4; k++ {
			ts := base.Add(time.Duration(k) * 15 * time.Minute).Unix()
			tStr := base.Add(time.Duration(k) * 15 * time.Minute).Format("2006-01-02 15:04:05")
			rec := &forecastweatherdata.ForecastWeatherData{
				ID:              utils.GenerateID(),
				SubregionMrid:   r.SubregionMrid,
				Latitude:        r.Latitude,
				Longitude:       r.Longitude,
				DataTime:        tStr,
				DataTimeStamp:   ts,
				Radiation:       s.Radiation,
				Temp:            s.Temp,
				Source:          "openmeteo",
				CreateTime:      createStr,
				CreateTimeStamp: createStamp,
			}
			out = append(out, rec)
		}
	}
	return out
}

// List 按时间范围 + region 查询气象数据（跨月合并）。
//
// 根据 dto.Source 选择物理表：
//   - "archive"：actual_weather_data_YYYYMM（实测表）；
//   - 其他 / 空：forecast_weather_data_YYYYMM（预测表，默认）。
func (s *weatherDataService) List(context *gin.Context, dto api.WeatherDataQueryDTO) ([]*forecastweatherdata.ForecastWeatherData, error) {
	months, err := weatherResolveQueryMonths(dto)
	if err != nil {
		return nil, err
	}
	if len(months) == 0 {
		return []*forecastweatherdata.ForecastWeatherData{}, nil
	}

	// 实况表查询时返回 ActualWeatherData，再转换为 ForecastWeatherData 形态
	// （字段完全一致），以保持 controller / api 调用方零感知。
	if isActualSource(dto.Source) {
		var out []*forecastweatherdata.ForecastWeatherData
		for _, m := range months {
			q := s.srv.Store().GetGORMDB().WithContext(context).
				Table(actualweatherdata.TableNameByMonth(m))
			if dto.SubregionMrid != "" {
				q = q.Where("subregion_mrid = ?", dto.SubregionMrid)
			}
			if dto.StartTime != "" {
				q = q.Where("data_time >= ?", dto.StartTime)
			}
			if dto.EndTime != "" {
				q = q.Where("data_time <= ?", dto.EndTime)
			}
			var sub []*actualweatherdata.ActualWeatherData
			if err := q.Order("data_time_stamp asc, subregion_mrid asc").Find(&sub).Error; err != nil {
				return nil, fmt.Errorf("查询 %s 失败: %w", m, err)
			}
			for _, a := range sub {
				out = append(out, actualToForecast(a))
			}
		}
		return out, nil
	}

	var out []*forecastweatherdata.ForecastWeatherData
	for _, m := range months {
		q := s.srv.Store().GetGORMDB().WithContext(context).
			Table(forecastweatherdata.TableNameByMonth(m))
		if dto.SubregionMrid != "" {
			q = q.Where("subregion_mrid = ?", dto.SubregionMrid)
		}
		if dto.StartTime != "" {
			q = q.Where("data_time >= ?", dto.StartTime)
		}
		if dto.EndTime != "" {
			q = q.Where("data_time <= ?", dto.EndTime)
		}
		var sub []*forecastweatherdata.ForecastWeatherData
		if err := q.Order("data_time_stamp asc, subregion_mrid asc").Find(&sub).Error; err != nil {
			return nil, fmt.Errorf("查询 %s 失败: %w", m, err)
		}
		out = append(out, sub...)
	}
	return out, nil
}

// isActualSource 判断 dto.Source 是否指向实测表。
func isActualSource(src string) bool {
	return strings.EqualFold(strings.TrimSpace(src), "archive")
}

// actualToForecast ActualWeatherData → ForecastWeatherData（字段同构，直接拷贝）。
// 用于 List 接口返回 ForecastWeatherData 切片，调用方零感知。
func actualToForecast(a *actualweatherdata.ActualWeatherData) *forecastweatherdata.ForecastWeatherData {
	if a == nil {
		return nil
	}
	return &forecastweatherdata.ForecastWeatherData{
		ID:              a.ID,
		SubregionMrid:   a.SubregionMrid,
		Latitude:        a.Latitude,
		Longitude:       a.Longitude,
		DataTime:        a.DataTime,
		DataTimeStamp:   a.DataTimeStamp,
		Radiation:       a.Radiation,
		Temp:            a.Temp,
		Source:          a.Source,
		CreateTime:      a.CreateTime,
		CreateTimeStamp: a.CreateTimeStamp,
	}
}

// BatchSave 接收 controller 通过 utils.ExcelUtil.Import 解析后的结构化数据，
// 按 DataTimeStamp 自动分表批量落库。
//
// 与 ImportFromExcel 的区别：
//   - ImportFromExcel 是"老解析路径"（直接调 utils.ParseWeatherDataFile）；
//   - BatchSave 接收已结构化的 []*ForecastWeatherData，由 controller 通过
//     utils.ExcelUtil.Import(file, reflect.TypeOf(...)) 完成反射映射后传入。
func (s *weatherDataService) BatchSave(context *gin.Context, rows []*forecastweatherdata.ForecastWeatherData) (int, error) {
	if len(rows) == 0 {
		return 0, nil
	}
	now := time.Now()
	createStr := now.Format("2006-01-02 15:04:05")
	createStamp := now.Unix()

	// 补齐 ID / DataTime / CreateTime / Source。
	for _, r := range rows {
		if r.ID == "" {
			r.ID = utils.GenerateID()
		}
		if r.DataTime == "" && r.DataTimeStamp > 0 {
			r.DataTime = time.Unix(r.DataTimeStamp, 0).Format("2006-01-02 15:04:05")
		}
		if r.Source == "" {
			r.Source = "excel"
		}
		if r.CreateTime == "" {
			r.CreateTime = createStr
		}
		if r.CreateTimeStamp == 0 {
			r.CreateTimeStamp = createStamp
		}
	}

	// 按月份分组批量插入（每张子表一次 Create）。
	groups := make(map[string][]*forecastweatherdata.ForecastWeatherData)
	for _, r := range rows {
		if r.DataTimeStamp <= 0 {
			continue
		}
		month := time.Unix(r.DataTimeStamp, 0).Format(forecastweatherdata.ForecastWeatherSubTableMonthLayout)
		groups[month] = append(groups[month], r)
	}
	saved := 0
	for month, group := range groups {
		tableName := forecastweatherdata.TableNameByMonth(month)
		db := s.srv.Store().GetGORMDB().WithContext(context)
		// 兜底：若目标月份子表未在启动时建表（AutoMigrate 仅预热当前月 ±1 月），
		// 在写入前按需 AutoMigrate。Excel 兜底导入 / Open-Meteo 定时拉取等都可能落数据
		// 到任意月份的子表，这里保证"用得到时才建"。
		// AutoMigrate 幂等，表已存在时不会破坏数据。
		// AutoMigrate(dst...) 直接返回 error，无需再 .Error。
		if err := db.Table(tableName).AutoMigrate(&forecastweatherdata.ForecastWeatherData{}); err != nil {
			return saved, fmt.Errorf("建表 %s 失败: %w", tableName, err)
		}
		if err := db.Table(tableName).Create(&group).Error; err != nil {
			return saved, fmt.Errorf("写入 %s 失败: %w", month, err)
		}
		saved += len(group)
	}
	return saved, nil
}

func (s *weatherDataService) BatchSaveActual(context *gin.Context, rows []*actualweatherdata.ActualWeatherData) (int, error) {
	if len(rows) == 0 {
		return 0, nil
	}
	now := time.Now()
	createStr := now.Format("2006-01-02 15:04:05")
	createStamp := now.Unix()

	// 补齐 ID / DataTime / CreateTime / Source。
	for _, r := range rows {
		if r.ID == "" {
			r.ID = utils.GenerateID()
		}
		if r.DataTime == "" && r.DataTimeStamp > 0 {
			r.DataTime = time.Unix(r.DataTimeStamp, 0).Format("2006-01-02 15:04:05")
		}
		if r.Source == "" {
			r.Source = "excel"
		}
		if r.CreateTime == "" {
			r.CreateTime = createStr
		}
		if r.CreateTimeStamp == 0 {
			r.CreateTimeStamp = createStamp
		}
	}

	// 按月份分组批量插入（每张子表一次 Create）。
	groups := make(map[string][]*actualweatherdata.ActualWeatherData)
	for _, r := range rows {
		if r.DataTimeStamp <= 0 {
			continue
		}
		month := time.Unix(r.DataTimeStamp, 0).Format(actualweatherdata.ActualWeatherSubTableMonthLayout)
		groups[month] = append(groups[month], r)
	}
	saved := 0
	for month, group := range groups {
		tableName := actualweatherdata.TableNameByMonth(month)
		db := s.srv.Store().GetGORMDB().WithContext(context)
		// 兜底：若目标月份子表未在启动时建表（AutoMigrate 仅预热当前月 ±1 月），
		// 在写入前按需 AutoMigrate。Excel 兜底导入 / Open-Meteo 定时拉取等都可能落数据
		// 到任意月份的子表，这里保证"用得到时才建"。
		// AutoMigrate 幂等，表已存在时不会破坏数据。
		// AutoMigrate(dst...) 直接返回 error，无需再 .Error。
		if err := db.Table(tableName).AutoMigrate(&actualweatherdata.ActualWeatherData{}); err != nil {
			return saved, fmt.Errorf("建表 %s 失败: %w", tableName, err)
		}
		if err := db.Table(tableName).Create(&group).Error; err != nil {
			return saved, fmt.Errorf("写入 %s 失败: %w", month, err)
		}
		saved += len(group)
	}
	return saved, nil
}

// weatherResolveQueryMonths 解析 DTO 得到要扫描的月份集合。
func weatherResolveQueryMonths(dto api.WeatherDataQueryDTO) ([]string, error) {
	if dto.StartTime == "" && dto.EndTime == "" {
		return nil, errors.WithCode(code.ErrBusinessCode, "请传入 start_time/end_time")
	}
	now := time.Now()
	startStr := dto.StartTime
	endStr := dto.EndTime
	if startStr == "" {
		startStr = now.AddDate(0, -1, 0).Format("2006-01-02 15:04:05")
	}
	if endStr == "" {
		endStr = now.Format("2006-01-02 15:04:05")
	}
	tStart, err := time.ParseInLocation("2006-01-02 15:04:05", startStr, time.Local)
	if err != nil {
		return nil, errors.WithCode(code.ErrBusinessCode, "start_time格式错误，应为YYYY-MM-DD HH:mm:ss")
	}
	tEnd, err := time.ParseInLocation("2006-01-02 15:04:05", endStr, time.Local)
	if err != nil {
		return nil, errors.WithCode(code.ErrBusinessCode, "end_time格式错误，应为YYYY-MM-DD HH:mm:ss")
	}
	if tEnd.Before(tStart) {
		return nil, errors.WithCode(code.ErrBusinessCode, "end_time不能早于start_time")
	}
	startMonth := tStart.Format(forecastweatherdata.ForecastWeatherSubTableMonthLayout)
	endMonth := tEnd.Format(forecastweatherdata.ForecastWeatherSubTableMonthLayout)
	return enumerateMonthsGeneric(startMonth, endMonth, forecastweatherdata.ForecastWeatherSubTableMonthLayout), nil
}

// enumerateMonthsGeneric 通用月份枚举（避免引入 forecastdata 包循环依赖）。
func enumerateMonthsGeneric(start, end string, layout string) []string {
	s, err := time.Parse(layout, start)
	if err != nil {
		return nil
	}
	e, err := time.Parse(layout, end)
	if err != nil {
		return nil
	}
	if e.Before(s) {
		return nil
	}
	out := make([]string, 0, 8)
	for !e.Before(s) {
		out = append(out, s.Format(layout))
		s = s.AddDate(0, 1, 0)
	}
	return out
}

// 复用 forecastdata 的月份枚举（避免重复实现）。
// 这里通过 import 防止 strings 之类的冲突；保留以下空函数占位给上层。
var _ = strings.TrimSpace

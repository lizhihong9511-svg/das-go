package service

import (
	"context"
	"fmt"
	"sort"
	"strings"
	"time"

	"git.utapp.cn/das-go/internal/pkg/common"

	"git.utapp.cn/das-go/internal/das-forecast-server/api"
	"git.utapp.cn/das-go/internal/das-forecast-server/httpclient"
	"git.utapp.cn/das-go/internal/das-forecast-server/model/forecast/actualweatherdata"
	"git.utapp.cn/das-go/internal/das-forecast-server/model/forecast/forecastweatherdata"
	"git.utapp.cn/das-go/internal/das-forecast-server/service/srv_interface"
	"git.utapp.cn/das-go/internal/pkg/code"
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/errors"
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/log"
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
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
		// 手动建唯一索引（按月命名，避开 GORM hardcoded uniqueIndex tag 跨月表同名冲突）。
		// ON CONFLICT 兜底依赖这个索引。
		if err := actualweatherdata.EnsureUniqueIndex(db, month); err != nil {
			return fmt.Errorf("建唯一索引 %s 失败: %w", tableName, err)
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
				ID:              common.GenerateID(),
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
				ID:              common.GenerateID(),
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
				q = q.Where("data_time < ?", dto.EndTime)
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
			q = q.Where("data_time < ?", dto.EndTime)
		}
		var sub []*forecastweatherdata.ForecastWeatherData
		if err := q.Order("data_time_stamp asc, subregion_mrid asc").Find(&sub).Error; err != nil {
			return nil, fmt.Errorf("查询 %s 失败: %w", m, err)
		}
		out = append(out, sub...)
	}
	return out, nil
}

// Page 分页查询气象数据（按时间范围 + region 跨月合并 + count + limit/offset）。
//
// 与 List 的区别：
//   - List 是"全量 + 不分页"（返回命中行集全部）；
//   - Page 是"分页 + total"，给前端 PageInfo 组件算总页数 / 翻页。
//
// 实现策略：
//   - 复用 List 的"按 Source 路由物理表 + 按月分表"查询逻辑（archive → actual_weather_data_YYYYMM；
//     其他 → forecast_weather_data_YYYYMM），保持两接口查询语义一致；
//   - 跨月时各月分别取全量，**在内存里按 (data_time_stamp asc, subregion_mrid asc) 稳定排序**，
//     满足过滤条件的总行数即为 total；再按 dto.page/dto.rows 在排序结果上做切片。
//   - 为什么不在 DB 层做 count+limit+offset：跨月分页要求"按全局稳定顺序截取",
//     而不同月份子表是独立物理表，单条 SQL 无法跨表 OFFSET；
//     折中方案是"全量回 + 内存分页"，适用数据量级为：单次查询覆盖的月份数 ×
//     (地区数 × 96 点/天 × 30 天/月) ≈ 1w~10w 行，O(N log N) 排序 + 切片完全可接受；
//     若未来覆盖范围扩大（如多年 / 全地区），再考虑给每张子表加 (subregion_mrid, data_time_stamp)
//     复合索引 + "按月分段 offset"的策略（接口签名保持不变）。
//
// 分页兜底：
//   - page/rows 留空时按 page=1/rows=20 处理；
//   - rows<=0 或 >5000 时按 20 兜底，避免前端"全量"查询打爆内存。
func (s *weatherDataService) Page(c *gin.Context, dto api.WeatherDataQueryDTO) ([]*forecastweatherdata.ForecastWeatherData, int64, error) {
	page, rows := normalizeWeatherPageParams(dto.Page, dto.Rows)

	months, err := weatherResolveQueryMonths(dto)
	if err != nil {
		return nil, 0, err
	}
	if len(months) == 0 {
		return []*forecastweatherdata.ForecastWeatherData{}, 0, nil
	}

	var all []*forecastweatherdata.ForecastWeatherData

	// 实测表查询：与 List 保持一致，先按月份取 ActualWeatherData，再转换为 ForecastWeatherData 形态。
	if isActualSource(dto.Source) {
		for _, m := range months {
			q := s.srv.Store().GetGORMDB().WithContext(c).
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
				return nil, 0, fmt.Errorf("分页查询 %s 失败: %w", m, err)
			}
			for _, a := range sub {
				all = append(all, actualToForecast(a))
			}
		}
	} else {
		for _, m := range months {
			q := s.srv.Store().GetGORMDB().WithContext(c).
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
				return nil, 0, fmt.Errorf("分页查询 %s 失败: %w", m, err)
			}
			all = append(all, sub...)
		}
	}

	total := int64(len(all))
	if total == 0 {
		return []*forecastweatherdata.ForecastWeatherData{}, 0, nil
	}

	// 跨月合并时各月份子表已分别 Order by，append 顺序天然满足"按月升序拼接"，
	// 但当月份表之间时间戳交错（如跨月查 1 月 25 日 ~ 2 月 5 日）需再次稳定排序，
	// 保证翻页时同一 (data_time, subregion) 不会跨页移动。
	sort.SliceStable(all, func(i, j int) bool {
		if all[i].DataTimeStamp != all[j].DataTimeStamp {
			return all[i].DataTimeStamp < all[j].DataTimeStamp
		}
		return all[i].SubregionMrid < all[j].SubregionMrid
	})

	start, end := pageOffset(page, rows, total)
	return all[start:end], total, nil
}

// normalizeWeatherPageParams 兜底 page/rows，语义与 forecastModelService.Page
// （gormutil.GetLimitAndOffset）保持一致：缺省按 page=1/rows=20。
func normalizeWeatherPageParams(page, rows *int64) (int, int) {
	const (
		defaultPage = 1
		defaultRows = 20
		maxRows     = 5000 // 防止前端"传 rows=0 取全量"导致内存爆
	)
	p := defaultPage
	r := defaultRows
	if page != nil {
		if v := int(*page); v > 0 {
			p = v
		}
	}
	if rows != nil {
		switch {
		case *rows <= 0:
			r = defaultRows
		case int(*rows) > maxRows:
			r = maxRows
		default:
			r = int(*rows)
		}
	}
	return p, r
}

// pageOffset 算半开区间 [start, end)，最后一页不足 rows 时 end 收敛到 total。
func pageOffset(page, rows int, total int64) (int, int) {
	start := (page - 1) * rows
	if start < 0 {
		start = 0
	}
	if int64(start) >= total {
		return 0, 0
	}
	end := start + rows
	if int64(end) > total {
		end = int(total)
	}
	return start, end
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
		SubregionName:   a.SubregionName,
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
//
// 唯一性保证（同子区域同观测时刻只能一条记录，新值覆盖旧值）：
//  1. 模型层：ForecastWeatherData 的 (subregion_mrid, data_time_stamp) 字段
//     联合挂 uniqueIndex:uk_subregion_data_time，AutoMigrate 会建唯一索引。
//  2. 应用层：BatchSave 入口对入参 rows 按 (subregion_mrid, data_time_stamp) 在内存内
//     去重（保留最后一条），削减不必要的 DB 写。
//  3. DB 层"先删后插"：按 (subregion_mrid, data_time_stamp) 在同一事务内
//     先 DELETE 既有行、再 INSERT 新行（见 DeleteBySubregionAndStamps）。
//     不使用 ON CONFLICT / UPSERT —— 该语法依赖方言支持与列匹配，在目标数据库上
//     可能静默失效；delete + insert 跨 SQLite / MySQL 行为一致。
//     DB 唯一索引作为并发竞态兜底——两个请求同时写同一 (subregion, time) 时，
//     后到的会覆盖前到的（最后一个写者赢）。
func (s *weatherDataService) BatchSave(context *gin.Context, rows []*forecastweatherdata.ForecastWeatherData) (int, error) {
	if len(rows) == 0 {
		return 0, nil
	}
	now := time.Now()
	createStr := now.Format("2006-01-02 15:04:05")
	createStamp := now.Unix()

	// 1. 补齐 ID / DataTime / DataTimeStamp / CreateTime / Source。
	//    DataTime 与 DataTimeStamp 互为冗余：传一个即可，另一个由这里补齐。
	for _, r := range rows {
		if r.ID == "" {
			r.ID = common.GenerateID()
		}
		if r.DataTime == "" && r.DataTimeStamp > 0 {
			r.DataTime = time.Unix(r.DataTimeStamp, 0).Format("2006-01-02 15:04:05")
		}
		if r.DataTimeStamp == 0 && r.DataTime != "" {
			// 优先按秒级时间戳解析（Open-Meteo 字段）；失败再回退到 "2006-01-02 15:04:05"。
			if t, parseErr := time.Parse(time.DateTime, r.DataTime); parseErr == nil {
				r.DataTimeStamp = t.Unix()
			} else if t, parseErr := time.ParseInLocation("2006-01-02 15:04:05", r.DataTime, time.Local); parseErr == nil {
				r.DataTimeStamp = t.Unix()
			} else {
				log.Warnf("BatchSave 解析 DataTime 失败, id=%s, DataTime=%q: %v", r.ID, r.DataTime, parseErr)
			}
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

	// 2. 应用层去重：按 (subregion_mrid, data_time_stamp) 保留最后一条。
	//    - 关键：保留"后写覆盖前写"语义，与"先删后插"写入行为一致；
	//    - 顺序遍历后用 map 覆盖天然实现"最后一条胜出"；
	//    - SubregionMrid 为空的"无归属数据"按 "" 归并（业务上不应出现，但兜底）。
	uniq := make(map[string]*forecastweatherdata.ForecastWeatherData, len(rows))
	for _, r := range rows {
		if r.DataTimeStamp <= 0 {
			// 时间戳异常的脏数据直接丢弃，避免污染 DB
			log.Warnf("BatchSave 丢弃时间戳异常行: id=%s, subregion=%s", r.ID, r.SubregionMrid)
			continue
		}
		key := r.SubregionMrid + "|" + fmt.Sprintf("%d", r.DataTimeStamp)
		uniq[key] = r
	}
	if len(uniq) == 0 {
		return 0, nil
	}
	deduped := make([]*forecastweatherdata.ForecastWeatherData, 0, len(uniq))
	for _, r := range uniq {
		deduped = append(deduped, r)
	}

	// 3. 按月份分组（每张子表一次"先删后插"覆盖写入）。
	groups := make(map[string][]*forecastweatherdata.ForecastWeatherData)
	for _, r := range deduped {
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
		// 手动建唯一索引（按月命名，避开 GORM hardcoded uniqueIndex tag 跨月表同名冲突）。
		// 该索引同时作为"先删后插"的 DB 层兜底，防止应用层判断被绕过时产生重复脏数据。
		if err := forecastweatherdata.EnsureUniqueIndex(db, month); err != nil {
			return saved, fmt.Errorf("建唯一索引 %s 失败: %w", tableName, err)
		}
		// 4. 覆盖写入：按 (subregion_mrid, data_time_stamp) 唯一键先删除既有行、再插入本次数据，
		//    "后导入者为准"。
		//
		// 为什么不用 ON CONFLICT / UPSERT：该语法依赖方言支持与列匹配，
		// 在目标数据库上可能静默失效（表现为重复插入或报唯一键冲突），不易排查；
		// delete + insert 语义直白，跨 SQLite / MySQL 行为一致。
		//
		// 删除与插入同处一个事务：插入失败则一并回滚，不会出现"删成功、插失败"的
		// 数据丢失窗口。DDL（AutoMigrate / CREATE INDEX）在部分方言会隐式提交，
		// 故放在事务之前、仅用外层句柄执行。
		//
		// 注：批内已在步骤2 按同一唯一键去重（uniq map），不存在跨批重复，
		// 因此删除可与本月的插入在同一次循环内成对完成。
		inserted := 0
		if err := db.Transaction(func(tx *gorm.DB) error {
			deleted, delErr := forecastweatherdata.DeleteBySubregionAndStamps(tx, month, group)
			if delErr != nil {
				return fmt.Errorf("清理 %s 旧数据失败: %w", tableName, delErr)
			}
			if deleted > 0 {
				log.Infof("forecast_weather_data %s 覆盖写入: 已删除 %d 条 (subregion_mrid, data_time_stamp) 重复的旧数据",
					tableName, deleted)
			}
			if cErr := tx.Table(tableName).Create(&group).Error; cErr != nil {
				return fmt.Errorf("写入 %s 失败: %w", tableName, cErr)
			}
			inserted = len(group)
			return nil
		}); err != nil {
			return saved, err
		}
		saved += inserted
	}
	return saved, nil
}

// BatchSaveActual 接收实测气象数据（来自 Open-Meteo Archive API 或 Excel 实测补录），
// 按 DataTimeStamp 自动分表批量落库到 actual_weather_data_YYYYMM 月表。
//
// 与 BatchSave 行为对齐：同子区域同观测时刻唯一，"先删后插"覆盖语义（新值覆盖旧值）。
// 三重防护：内存去重 → 先删后插 → DB 唯一索引兜底。
func (s *weatherDataService) BatchSaveActual(context *gin.Context, rows []*actualweatherdata.ActualWeatherData) (int, error) {
	if len(rows) == 0 {
		return 0, nil
	}
	now := time.Now()
	createStr := now.Format("2006-01-02 15:04:05")
	createStamp := now.Unix()

	// 1. 补齐 ID / DataTime / DataTimeStamp / CreateTime / Source。
	//    DataTime 与 DataTimeStamp 互为冗余：传一个即可，另一个由这里补齐。
	for _, r := range rows {
		if r.ID == "" {
			r.ID = common.GenerateID()
		}
		if r.DataTime == "" && r.DataTimeStamp > 0 {
			r.DataTime = time.Unix(r.DataTimeStamp, 0).Format("2006-01-02 15:04:05")
		}
		if r.DataTimeStamp == 0 && r.DataTime != "" {
			// 优先按秒级时间戳解析；失败再回退到 "2006-01-02 15:04:05" 本地时区。
			if t, parseErr := time.Parse(time.DateTime, r.DataTime); parseErr == nil {
				r.DataTimeStamp = t.Unix()
			} else if t, parseErr := time.ParseInLocation("2006-01-02 15:04:05", r.DataTime, time.Local); parseErr == nil {
				r.DataTimeStamp = t.Unix()
			} else {
				log.Warnf("BatchSaveActual 解析 DataTime 失败, id=%s, DataTime=%q: %v", r.ID, r.DataTime, parseErr)
			}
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

	// 2. 应用层去重：按 (subregion_mrid, data_time_stamp) 保留最后一条。
	uniq := make(map[string]*actualweatherdata.ActualWeatherData, len(rows))
	for _, r := range rows {
		if r.DataTimeStamp <= 0 {
			log.Warnf("BatchSaveActual 丢弃时间戳异常行: id=%s, subregion=%s", r.ID, r.SubregionMrid)
			continue
		}
		key := r.SubregionMrid + "|" + fmt.Sprintf("%d", r.DataTimeStamp)
		uniq[key] = r
	}
	if len(uniq) == 0 {
		return 0, nil
	}
	deduped := make([]*actualweatherdata.ActualWeatherData, 0, len(uniq))
	for _, r := range uniq {
		deduped = append(deduped, r)
	}

	// 3. 按月份分组（每张子表一次"先删后插"覆盖写入）。
	groups := make(map[string][]*actualweatherdata.ActualWeatherData)
	for _, r := range deduped {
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
		// 手动建唯一索引（按月命名，避开 GORM hardcoded uniqueIndex tag 跨月表同名冲突）。
		// 该索引同时作为"先删后插"的 DB 层兜底，防止应用层判断被绕过时产生重复脏数据。
		if err := actualweatherdata.EnsureUniqueIndex(db, month); err != nil {
			return saved, fmt.Errorf("建唯一索引 %s 失败: %w", tableName, err)
		}
		// 4. 覆盖写入：按 (subregion_mrid, data_time_stamp) 唯一键先删除既有行、再插入本次数据，
		//    "后导入者为准"。语义与 BatchSave 完全对齐。
		//
		// 删除与插入同处一个事务：插入失败则一并回滚，不会出现"删成功、插失败"的
		// 数据丢失窗口。DDL（AutoMigrate / CREATE INDEX）在部分方言会隐式提交，
		// 故放在事务之前、仅用外层句柄执行。
		inserted := 0
		if err := db.Transaction(func(tx *gorm.DB) error {
			deleted, delErr := actualweatherdata.DeleteBySubregionAndStamps(tx, month, group)
			if delErr != nil {
				return fmt.Errorf("清理 %s 旧数据失败: %w", tableName, delErr)
			}
			if deleted > 0 {
				log.Infof("actual_weather_data %s 覆盖写入: 已删除 %d 条 (subregion_mrid, data_time_stamp) 重复的旧数据",
					tableName, deleted)
			}
			if cErr := tx.Table(tableName).Create(&group).Error; cErr != nil {
				return fmt.Errorf("写入 %s 失败: %w", tableName, cErr)
			}
			inserted = len(group)
			return nil
		}); err != nil {
			return saved, err
		}
		saved += inserted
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

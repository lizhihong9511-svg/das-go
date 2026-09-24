package service

import (
	"fmt"
	"math"
	"strings"
	"time"

	"git.utapp.cn/das-go/internal/das-forecast-server/api"
	"git.utapp.cn/das-go/internal/das-forecast-server/model/forecast/forecastdata"
	"git.utapp.cn/das-go/internal/das-forecast-server/model/forecast/tbaseforecastmodel"
	"git.utapp.cn/das-go/internal/das-forecast-server/service/srv_interface"
	"git.utapp.cn/das-go/internal/das-forecast-server/utils"
	"git.utapp.cn/das-go/internal/pkg/code"
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/errors"
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type forecastDataService struct {
	srv srv_interface.Server
}

func newForecastDataService(srv srv_interface.Server) srv_interface.ForecastDataService {
	return &forecastDataService{
		srv: srv,
	}
}

// ensureMonthTimestamp 兜底：当 CreateTimeStamp 未传入时，用 CreateTime 解析；
// 解析失败则用当前时间，避免出现非法子表名。
func ensureMonthTimestamp(d *forecastdata.ForecastData) int64 {
	if d.CreateTimeStamp > 0 {
		return d.CreateTimeStamp
	}
	if d.CreateTime != "" {
		if t, err := time.ParseInLocation("2006-01-02 15:04:05", d.CreateTime, time.Local); err == nil {
			return t.Unix()
		}
	}
	return time.Now().Unix()
}

// Add 写入预测数据，按月份自动落到 forecast_data_YYYYMM 子表。
func (f forecastDataService) Add(context *gin.Context, d *forecastdata.ForecastData) (bool, error) {
	if d == nil {
		return false, errors.WithCode(code.ErrBusinessCode, "数据不能为空")
	}
	d.ID = utils.GenerateID()
	d.CreateTimeStamp = ensureMonthTimestamp(d)
	if d.CreateTime == "" {
		d.CreateTime = time.Unix(d.CreateTimeStamp, 0).Format("2006-01-02 15:04:05")
	}
	// 兜底建表：启动时仅预热当前月 ±1 月，Add 路径可能落到任意月份子表，
	// 这里显式按 d.TableName() 选子表后先 AutoMigrate，再 Create。
	tableName := d.TableName()
	db := f.srv.Store().GetGORMDB().WithContext(context)
	// AutoMigrate(dst...) 直接返回 error，无需再 .Error。
	if err := db.Table(tableName).AutoMigrate(&forecastdata.ForecastData{}); err != nil {
		return false, fmt.Errorf("建表 %s 失败: %w", tableName, err)
	}
	if err := db.Table(tableName).Create(d).Error; err != nil {
		return false, err
	}
	return true, nil
}

// BatchSave 批量写入预测数据，按 CreateTimeStamp 分组路由到对应 forecast_data_YYYYMM 子表。
//
// 行为：
//   1. 按月份分组（同一月份合并为一次 Insert，节省连接）；
//   2. 每个目标子表写入前先 AutoMigrate 兜底建表（启动时仅预热 ±1 月）；
//   3. 任意分组失败立即返回已成功条数 + error。
//   4. 入参 rows 中每条若 ID 为空会自动生成。
func (f forecastDataService) BatchSave(context *gin.Context, rows []*forecastdata.ForecastData) (int, error) {
	if len(rows) == 0 {
		return 0, nil
	}
	now := time.Now()
	defaultStr := now.Format("2006-01-02 15:04:05")
	defaultStamp := now.Unix()

	// 1. 兜底每条数据的 ID / 时间字段。
	cleaned := make([]*forecastdata.ForecastData, 0, len(rows))
	for _, d := range rows {
		if d == nil {
			continue
		}
		if d.ID == "" {
			d.ID = utils.GenerateID()
		}
		d.CreateTimeStamp = ensureMonthTimestamp(d)
		if d.CreateTime == "" {
			d.CreateTime = time.Unix(d.CreateTimeStamp, 0).Format("2006-01-02 15:04:05")
		}
		// 兜底：极个别场景 EnsureMonth 解析失败回退到当前时间。
		if d.CreateTimeStamp <= 0 {
			d.CreateTimeStamp = defaultStamp
			d.CreateTime = defaultStr
		}
		cleaned = append(cleaned, d)
	}
	if len(cleaned) == 0 {
		return 0, nil
	}

	// 2. 按月份分组。
	groups := make(map[string][]*forecastdata.ForecastData, 4)
	for _, d := range cleaned {
		month := time.Unix(d.CreateTimeStamp, 0).Format(forecastdata.ForecastDataSubTableMonthLayout)
		groups[month] = append(groups[month], d)
	}

	db := f.srv.Store().GetGORMDB().WithContext(context)
	saved := 0
	for month, group := range groups {
		tableName := forecastdata.TableNameByMonth(month)
		// 兜底建表：AutoMigrate 幂等，表已存在时不会破坏数据。
		if err := db.Table(tableName).AutoMigrate(&forecastdata.ForecastData{}); err != nil {
			return saved, fmt.Errorf("建表 %s 失败: %w", tableName, err)
		}
		if err := db.Table(tableName).Create(&group).Error; err != nil {
			return saved, fmt.Errorf("写入 %s 失败: %w", month, err)
		}
		saved += len(group)
	}
	return saved, nil
}

// ListActiveMrids 返回 status='Apply' 的全部预测模型 Mrid（去重）。
//
// 数据源：本地 t_base_forecast_model；后续若需要走 HTTP 调用，
// 切到 httpclient.PredictionClient.ListActiveMrids 即可。
func (f forecastDataService) ListActiveMrids(context *gin.Context) ([]string, error) {
	var models []*tbaseforecastmodel.TBaseForecastModel
	if err := f.srv.Store().GetGORMDB().WithContext(context).
		Table(tbaseforecastmodel.TableNameTBaseForecastModel).
		Where("status = ?", "Apply").
		Find(&models).Error; err != nil {
		return nil, err
	}
	seen := make(map[string]struct{}, len(models))
	out := make([]string, 0, len(models))
	for _, m := range models {
		if m.Mrid == "" {
			continue
		}
		if _, ok := seen[m.Mrid]; ok {
			continue
		}
		seen[m.Mrid] = struct{}{}
		out = append(out, m.Mrid)
	}
	return out, nil
}

// ListHistoryLoad 按 mrid + 时间范围跨月枚举 forecast_data_YYYYMM 子表，
// 返回 Value 字段作为负荷序列（按 create_time_stamp asc）。
//
// 用途：预测定时任务组装过去 7 天入参（load_data）。
func (f forecastDataService) ListHistoryLoad(context *gin.Context, mrid, startTime, endTime string) ([]*forecastdata.ForecastData, error) {
	if mrid == "" {
		return nil, errors.WithCode(code.ErrBusinessCode, "mrid不能为空")
	}
	if startTime == "" || endTime == "" {
		return nil, errors.WithCode(code.ErrBusinessCode, "请传入 start_time/end_time")
	}
	tStart, err := time.ParseInLocation("2006-01-02 15:04:05", startTime, time.Local)
	if err != nil {
		return nil, errors.WithCode(code.ErrBusinessCode, "start_time格式错误")
	}
	tEnd, err := time.ParseInLocation("2006-01-02 15:04:05", endTime, time.Local)
	if err != nil {
		return nil, errors.WithCode(code.ErrBusinessCode, "end_time格式错误")
	}
	if tEnd.Before(tStart) {
		return nil, errors.WithCode(code.ErrBusinessCode, "end_time不能早于start_time")
	}
	months := enumerateMonths(
		tStart.Format(forecastdata.ForecastDataSubTableMonthLayout),
		tEnd.Format(forecastdata.ForecastDataSubTableMonthLayout),
	)
	if len(months) == 0 {
		return nil, nil
	}
	var out []*forecastdata.ForecastData
	for _, m := range months {
		var sub []*forecastdata.ForecastData
		q := f.srv.Store().GetGORMDB().WithContext(context).
			Table(forecastdata.TableNameByMonth(m)).
			Where("mrid = ?", mrid).
			Where("create_time >= ?", tStart.Format("2006-01-02 15:04:05")).
			Where("create_time <= ?", tEnd.Format("2006-01-02 15:04:05")).
			Order("create_time_stamp asc, id asc")
		if err := q.Find(&sub).Error; err != nil {
			return nil, fmt.Errorf("查询 %s 失败: %w", m, err)
		}
		out = append(out, sub...)
	}
	return out, nil
}

// Delete 按 ID + 月份物理删除。
// 因为 ID 是随机串，可能跨月重复；必须结合 YYYYMM 定位子表。
func (f forecastDataService) Delete(context *gin.Context, id string, yyyymm string) (bool, error) {
	if id == "" {
		return false, errors.WithCode(code.ErrBusinessCode, "id不能为空")
	}
	if yyyymm == "" {
		return false, errors.WithCode(code.ErrBusinessCode, "月份不能为空")
	}
	if !forecastdata.IsValidMonthSuffix(yyyymm) {
		return false, errors.WithCode(code.ErrBusinessCode, "月份格式错误，应为YYYYMM")
	}
	if err := f.srv.Store().GetGORMDB().WithContext(context).
		Table(forecastdata.TableNameByMonth(yyyymm)).
		Where("id = ?", id).
		Delete(&forecastdata.ForecastData{}).Error; err != nil {
		return false, err
	}
	return true, nil
}

// Update 按 ID + 月份更新预测数据字段。
// 需要通过 CreateTimeStamp 或 CreateTime 定位子表，避免跨表 UPDATE。
func (f forecastDataService) Update(context *gin.Context, d *forecastdata.ForecastData) (bool, error) {
	if d == nil || d.ID == "" {
		return false, errors.WithCode(code.ErrBusinessCode, "id不能为空")
	}
	ts := d.CreateTimeStamp
	if ts <= 0 && d.CreateTime != "" {
		if t, err := time.ParseInLocation("2006-01-02 15:04:05", d.CreateTime, time.Local); err == nil {
			ts = t.Unix()
		}
	}
	if ts <= 0 {
		return false, errors.WithCode(code.ErrBusinessCode, "更新预测数据需要携带时间信息")
	}
	month := time.Unix(ts, 0).Format(forecastdata.ForecastDataSubTableMonthLayout)
	db := f.srv.Store().GetGORMDB().WithContext(context).
		Table(forecastdata.TableNameByMonth(month))

	var existing forecastdata.ForecastData
	if err := db.Where("id = ?", d.ID).First(&existing).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return false, errors.WithCode(code.ErrBusinessCode, "预测数据不存在")
		}
		return false, err
	}
	// 只覆盖可更新字段，避免传入 id 覆盖主键。
	existing.ModelName = d.ModelName
	existing.Mrid = d.Mrid
	existing.ModelType = d.ModelType
	existing.AlgorithmType = d.AlgorithmType
	existing.Value = d.Value
	if err := db.Save(&existing).Error; err != nil {
		return false, err
	}
	return true, nil
}

// Get 按 ID + 月份查询单条预测数据。
func (f forecastDataService) Get(context *gin.Context, id string, yyyymm string) (*forecastdata.ForecastData, error) {
	if id == "" {
		return nil, errors.WithCode(code.ErrBusinessCode, "id不能为空")
	}
	if yyyymm == "" {
		return nil, errors.WithCode(code.ErrBusinessCode, "月份不能为空")
	}
	if !forecastdata.IsValidMonthSuffix(yyyymm) {
		return nil, errors.WithCode(code.ErrBusinessCode, "月份格式错误，应为YYYYMM")
	}
	var out forecastdata.ForecastData
	err := f.srv.Store().GetGORMDB().WithContext(context).
		Table(forecastdata.TableNameByMonth(yyyymm)).
		Where("id = ?", id).
		First(&out).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}
	return &out, nil
}

// List 按时间范围查询预测数据列表，跨月合并所有命中的子表（不分页）。
//
// 行为：
//   - 按 StartTime/EndTime 枚举覆盖的 YYYYMM 子表；
//   - 在每个子表上应用相同条件，结果合并返回；
//   - 按 create_time_stamp desc, id desc 排序。
//   - 不分页：数据量过大时请在调用方做时间范围收敛，或迁移到专门分析库。
func (f forecastDataService) List(context *gin.Context, dto api.ForecastDataQueryDTO) ([]*forecastdata.ForecastData, error) {
	months, err := resolveQueryMonths(dto)
	if err != nil {
		return nil, err
	}
	if len(months) == 0 {
		return []*forecastdata.ForecastData{}, nil
	}

	whereSQL, whereArgs := forecastDataWhere(dto)

	var out []*forecastdata.ForecastData
	for _, m := range months {
		var sub []*forecastdata.ForecastData
		q := f.srv.Store().GetGORMDB().WithContext(context).
			Table(forecastdata.TableNameByMonth(m))
		if whereSQL != "" {
			q = q.Where(whereSQL, whereArgs...)
		}
		if err := q.Order("create_time_stamp desc, id desc").Find(&sub).Error; err != nil {
			return nil, fmt.Errorf("查询 %s 失败: %w", m, err)
		}
		out = append(out, sub...)
	}
	return out, nil
}

// Statistics 按时间范围统计预测值最大/最小/平均/条数，
// 并按 mrid/model_type/algorithm_type 在 t_base_forecast_model 中匹配训练数据量与质量。
//
// 实现要点：
//   - 跨月子表分别 SELECT MAX(value)/MIN(value)/AVG(value)/COUNT(*)，再合并；
//   - AVG 采用 "按子表 count 加权平均" 的方式聚合，避免简单拼接导致偏差；
//   - 模型信息走 t_base_forecast_model 表按三个 key 联查，取最早一条作为代表。
func (f forecastDataService) Statistics(context *gin.Context, dto api.ForecastDataStatisticsDTO) (*api.ForecastDataStatisticsVO, error) {
	months, err := resolveQueryMonths(api.ForecastDataQueryDTO{
		Mrid:          dto.Mrid,
		ModelType:     dto.ModelType,
		AlgorithmType: dto.AlgorithmType,
		StartTime:     dto.StartTime,
		EndTime:       dto.EndTime,
	})
	if err != nil {
		return nil, err
	}

	whereSQL, whereArgs := forecastDataWhere(api.ForecastDataQueryDTO{
		Mrid:          dto.Mrid,
		ModelType:     dto.ModelType,
		AlgorithmType: dto.AlgorithmType,
		StartTime:     dto.StartTime,
		EndTime:       dto.EndTime,
	})

	vo := &api.ForecastDataStatisticsVO{
		ValueMax: math.Inf(-1),
		ValueMin: math.Inf(1),
	}
	var totalCount int64
	var weightedSum float64

	for _, m := range months {
		row := struct {
			ValueMax *float64 `gorm:"column:vmax"`
			ValueMin *float64 `gorm:"column:vmin"`
			ValueAvg *float64 `gorm:"column:vavg"`
			DataCnt  int64    `gorm:"column:cnt"`
		}{}
		q := f.srv.Store().GetGORMDB().WithContext(context).
			Table(forecastdata.TableNameByMonth(m)).
			Select("MAX(value) AS vmax, MIN(value) AS vmin, AVG(value) AS vavg, COUNT(*) AS cnt")
		if whereSQL != "" {
			q = q.Where(whereSQL, whereArgs...)
		}
		if err := q.Scan(&row).Error; err != nil {
			return nil, fmt.Errorf("统计 %s 失败: %w", m, err)
		}

		if row.DataCnt <= 0 {
			continue
		}
		totalCount += row.DataCnt
		if row.ValueMax != nil && *row.ValueMax > vo.ValueMax {
			vo.ValueMax = *row.ValueMax
		}
		if row.ValueMin != nil && *row.ValueMin < vo.ValueMin {
			vo.ValueMin = *row.ValueMin
		}
		if row.ValueAvg != nil {
			weightedSum += *row.ValueAvg * float64(row.DataCnt)
		}
	}

	vo.DataCount = totalCount
	if totalCount > 0 {
		vo.ValueAvg = weightedSum / float64(totalCount)
	} else {
		// 无数据时给出零值，方便前端展示；并显式把 max/min 收敛回 0。
		vo.ValueMax = 0
		vo.ValueMin = 0
		vo.ValueAvg = 0
	}

	// 关联 t_base_forecast_model 取训练数据量与质量。
	var modelRow tbaseforecastmodel.TBaseForecastModel
	mdb := f.srv.Store().GetGORMDB().WithContext(context).
		Table(tbaseforecastmodel.TableNameTBaseForecastModel)
	if dto.Mrid != "" {
		mdb = mdb.Where("Mrid = ?", dto.Mrid)
	}
	if dto.ModelType != "" {
		mdb = mdb.Where("model_type = ?", dto.ModelType)
	}
	if dto.AlgorithmType != "" {
		mdb = mdb.Where("algorithm_type = ?", dto.AlgorithmType)
	}
	if err := mdb.Order("create_time asc").Limit(1).Find(&modelRow).Error; err != nil {
		return nil, fmt.Errorf("查询模型失败: %w", err)
	}
	// GORM Find 没找到时会返回空结构体，不会返回 error；通过主键判空不可靠
	// （这里 ModelName 与 ID 同时为空才视为未命中）。
	if modelRow.ID != "" || modelRow.ModelName != "" {
		vo.ModelMatched = true
		vo.TrainingDataSize = modelRow.TrainingDataSize
		vo.TrainingDataQuality = modelRow.TrainingDataQuality
	}
	return vo, nil
}

// forecastDataWhere 把 DTO 条件拼成 (whereSQL, args)，
// 调用方通过 db.Where(whereSQL, args...) 应用到目标表。
func forecastDataWhere(dto api.ForecastDataQueryDTO) (string, []interface{}) {
	var conds []string
	var args []interface{}

	if dto.Mrid != "" {
		conds = append(conds, "mrid = ?")
		args = append(args, dto.Mrid)
	}
	if dto.ModelType != "" {
		conds = append(conds, "model_type = ?")
		args = append(args, dto.ModelType)
	}
	if dto.AlgorithmType != "" {
		conds = append(conds, "algorithm_type = ?")
		args = append(args, dto.AlgorithmType)
	}
	if dto.StartTime != "" {
		conds = append(conds, "create_time >= ?")
		args = append(args, dto.StartTime)
	}
	if dto.EndTime != "" {
		conds = append(conds, "create_time <= ?")
		args = append(args, dto.EndTime)
	}

	if len(conds) == 0 {
		return "", nil
	}
	return strings.Join(conds, " AND "), args
}

// resolveQueryMonths 根据 DTO 决定需要扫描的月份集合（YYYYMM）。
//
// 决策顺序：
//   1) StartTime/EndTime 至少传一个 → 枚举覆盖月份；
//   2) 都没有 → 返回业务错误，避免全表扫描。
func resolveQueryMonths(dto api.ForecastDataQueryDTO) ([]string, error) {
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

	startMonth := tStart.Format(forecastdata.ForecastDataSubTableMonthLayout)
	endMonth := tEnd.Format(forecastdata.ForecastDataSubTableMonthLayout)
	return enumerateMonths(startMonth, endMonth), nil
}

// enumerateMonths 给定起止 YYYYMM，返回闭区间内所有 YYYYMM（含两端）。
func enumerateMonths(start, end string) []string {
	s, err := time.Parse(forecastdata.ForecastDataSubTableMonthLayout, start)
	if err != nil {
		return nil
	}
	e, err := time.Parse(forecastdata.ForecastDataSubTableMonthLayout, end)
	if err != nil {
		return nil
	}
	if e.Before(s) {
		return nil
	}
	out := make([]string, 0, 8)
	for !e.Before(s) {
		out = append(out, s.Format(forecastdata.ForecastDataSubTableMonthLayout))
		s = s.AddDate(0, 1, 0)
	}
	return out
}
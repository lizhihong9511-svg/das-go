package service

import (
	"fmt"
	"git.utapp.cn/das-go/internal/pkg/common"
	"math"
	"sort"
	"strings"
	"time"

	"git.utapp.cn/das-go/internal/das-forecast-server/api"
	"git.utapp.cn/das-go/internal/das-forecast-server/httpclient"
	"git.utapp.cn/das-go/internal/das-forecast-server/model/forecast/forecastdata"
	"git.utapp.cn/das-go/internal/das-forecast-server/model/forecast/tbaseforecastmodel"
	"git.utapp.cn/das-go/internal/das-forecast-server/service/srv_interface"
	"git.utapp.cn/das-go/internal/pkg/code"
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/errors"
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/log"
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
	d.ID = common.GenerateID()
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
//  1. 按月份分组（同一月份合并为一次 Insert，节省连接）；
//  2. 每个目标子表写入前先 AutoMigrate 兜底建表（启动时仅预热 ±1 月）；
//  3. 任意分组失败立即返回已成功条数 + error。
//  4. 入参 rows 中每条若 ID 为空会自动生成。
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
			d.ID = common.GenerateID()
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

		// 覆盖语义：同一张月度子表内，若 (model_name, create_time) 已存在旧行，
		// 则先按这两个键删除旧行再插入新行（实现"重复值覆盖更新"）。
		// 之所以不依赖 DB 唯一索引：
		//   1. 子表是月度自动建表，跨月重建时不会自动创建复合唯一索引；
		//   2. create_time 是 varchar 字符串，跨月唯一索引的合并键无意义；
		//   3. 跨月不会互相影响（不同物理表，互不影响）。
		// 使用 In + 仅 model_name+create_time 两列定位，索引需求由这两个字段的现有 B-Tree 索引承担，
		// 单月内单模型通常 ≤ 2976 行（31×96），delete 代价可忽略。
		if deleted, err := deleteByModelNameAndCreateTime(db, tableName, group); err != nil {
			return saved, fmt.Errorf("清理 %s 旧预测数据失败: %w", tableName, err)
		} else if deleted > 0 {
			log.Infof("BatchSave: %s 已清理 %d 条 (model_name, create_time) 重复的旧预测数据", tableName, deleted)
		}

		if err := db.Table(tableName).Create(&group).Error; err != nil {
			return saved, fmt.Errorf("写入 %s 失败: %w", month, err)
		}
		saved += len(group)
	}
	return saved, nil
}

// deleteByModelNameAndCreateTime 删除子表中与入参 rows 重复的 (model_name, create_time) 行。
//
// 实现要点：
//   - 拼接成 (model_name, create_time) 元组用 IN 子句匹配，避免 N 次单点删除的连接开销；
//   - 同一 model_name + create_time 组合在本批内可能多次出现（理论不会，但兜底去重），
//     也可能在不同 model_name 之间共享 create_time，因此严格按两列同时命中；
//   - 单月内单模型 96×31≈2976 行上限，单次 delete 影响面可控；
//   - model_name / create_time 在表中已是常规字段（非主键），现有索引足够支撑。
func deleteByModelNameAndCreateTime(db *gorm.DB, tableName string, rows []*forecastdata.ForecastData) (int64, error) {
	// 1. 构造 (model_name, create_time) 维度唯一集，去掉本批内部重复。
	type mtKey struct{ model, t string }
	seen := make(map[mtKey]struct{}, len(rows))
	for _, r := range rows {
		if r == nil || r.ModelName == "" || r.CreateTime == "" {
			continue
		}
		seen[mtKey{r.ModelName, r.CreateTime}] = struct{}{}
	}
	if len(seen) == 0 {
		return 0, nil
	}

	// 2. 按 model_name 聚合，把同一 model_name 的多个 create_time 合并为一条 IN，
	//    既降低 SQL 复杂度，又便于命中 (model_name) 上的索引。
	byModel := make(map[string][]string, len(seen))
	for k := range seen {
		byModel[k.model] = append(byModel[k.model], k.t)
	}

	totalDeleted := int64(0)
	for modelName, times := range byModel {
		// 同 model_name + 同 create_time 在去重后已唯一，但 IN 仍按值集合展开，幂等。
		res := db.Table(tableName).
			Where(forecastdata.ColModelName+" = ? AND "+forecastdata.ColCreateTime+" IN ?", modelName, times).
			Delete(&forecastdata.ForecastData{})
		if res.Error != nil {
			return totalDeleted, res.Error
		}
		totalDeleted += res.RowsAffected
	}
	return totalDeleted, nil
}

// ListActiveMrids 返回 status='Apply' 的全部预测模型 Mrid（去重）。
//
// 数据源：本地 t_base_forecast_model；后续若需要走 HTTP 调用，
// 切到 httpclient.PredictionClient.ListActiveMrids 即可。
func (f forecastDataService) ListActiveMrids(context *gin.Context) ([]*tbaseforecastmodel.TBaseForecastModel, error) {
	var models []*tbaseforecastmodel.TBaseForecastModel
	if err := f.srv.Store().GetGORMDB().WithContext(context).
		Table(tbaseforecastmodel.TableNameTBaseForecastModel).
		Where("status = ?", "Apply").
		Find(&models).Error; err != nil {
		return nil, err
	}
	return models, nil
}

// ListHistoryLoad 按 mrid + 时间范围通过 yfk-common-dataquery HTTP 接口
// 拉取真实历史测量点，转换成 forecastdata.ForecastData 切片返回。
//
// 用途：
//   - 预测定时任务组装过去 7 天入参（load_data）；
//   - DecomposeLoadCurve 典型日算法拉取过去 7 天历史窗口。
//
// 数据源：das-config-server 的 radioAreaMonitor 子模块
//   - GET <base-path>/monitor/radioArea/getHistroyUserList?beginTime=...&endTime=...&mrid=...
//   - 注意 upstream 路径 "Histroy" 是拼写错误，必须原样保留；
//   - 响应是 YfkResponse 信封 + []HistoryRecordVo 列表。
//
// 字段映射（上游 → 本服务 ForecastData）：
//   - Mrid          = HistoryRecordData.Mrid（设备 mrid）
//   - CreateTime    = HistoryRecordData.TimeStr（"yyyy-MM-dd HH:mm:ss"）
//   - CreateTimeStamp = HistoryRecordData.Time / 1000（上游是毫秒，ForecastData 是秒，downstream time.Unix 依赖秒级）
//   - Value         = HistoryRecordData.Value
//
// 失败语义（与 RealDataClient 一致）：
//   - mrid/startTime/endTime 缺失或解析失败 → 业务错误；
//   - HTTP 调用 / YfkResponse code != 200 → 错误原样抛回；
//   - 数据为空 → 返回空切片（不报错），由调用方自行判定"历史不足"。

// resolveDeviceType 把 model_type 字符串规范化为上游 yfk-common-dataquery 接受的
// 设备类型白名单（HistoryRecordVo.Mrid 取值）。
//
// 支持的形态：
//   - "Photovoltaic" / "photovoltaic" / "PHOTOVOLTAIC" → "PHOTOVOLTAIC"
//   - "Load"         / "load"         / "NORMAL_LOAD" → "NORMAL_LOAD"
//   - "Storage"      / "storage"      / "STORAGE"      → "STORAGE"
//   - "Transformer"  / "transformer"  / "TRANSFORMER"  → "TRANSFORMER"
//   - "Weather"      / "weather"      / "WEATHER"      → 无（暂未启用）
//   - 空串 / 未知    → "PHOTOVOLTAIC"（保持旧行为，向后兼容）
//
// 返回：上游可接受的设备类型字符串切片（与 YfkDataQueryClient.GetRadioAreaHistoryUserList
// 的 variadic deviceTypes 对齐），任意一张表匹配即返数据；多值时上游按并集去重。
//
// 说明：设备类型属于上游约定常量（case-insensitive 接受），这里统一 ToUpper 输出
// 与 yfk_dataquery_client.go 中的白名单 / 日志一致；约定变更需同步 update。
func resolveDeviceType(modelType string) ([]string, error) {
	key := strings.ToUpper(strings.TrimSpace(modelType))
	switch key {
	case "", "PHOTOVOLTAIC", "PV":
		return []string{"PHOTOVOLTAIC"}, nil
	case "LOAD", "NORMAL_LOAD":
		return []string{"NORMAL_LOAD"}, nil
	case "STORAGE":
		return []string{"STORAGE"}, nil
	case "TRANSFORMER":
		return []string{"TRANSFORMER"}, nil
	case "WEATHER":
		return nil, errors.WithCode(code.ErrBusinessCode, "气象模型不接入负荷历史通道: model_type=Weather")
	default:
		// 未知类型不静默猜，避免误拉到陌生表：
		//   显式报错让 controller 在 4xx 时把字段值回传前端，便于核对台账命名规范。
		return nil, errors.WithCode(code.ErrBusinessCode,
			"未知的 model_type，无法映射到上游设备类型: %q（应为 Photovoltaic / Load / Storage / Transformer）",
			modelType)
	}
}
func (f forecastDataService) ListHistoryLoad(context *gin.Context, mrid, startTime, endTime, deviceType string) ([]*api.TrainLoadPoint, error) {
	if mrid == "" {
		return nil, errors.WithCode(code.ErrBusinessCode, "mrid不能为空")
	}
	if startTime == "" || endTime == "" {
		return nil, errors.WithCode(code.ErrBusinessCode, "请传入 start_time/end_time")
	}
	if _, err := time.ParseInLocation("2006-01-02 15:04:05", startTime, time.Local); err != nil {
		return nil, errors.WithCode(code.ErrBusinessCode, "start_time格式错误")
	}
	if _, err := time.ParseInLocation("2006-01-02 15:04:05", endTime, time.Local); err != nil {
		return nil, errors.WithCode(code.ErrBusinessCode, "end_time格式错误")
	}

	// deviceType 由调用方按 model_type 派生（PV/Load/...），service 层不再硬编码。
	// 解析 → 校验 → 兜底，避免空串把上游白名单覆盖成无过滤。
	allowedDeviceTypes, err := resolveDeviceType(deviceType)
	if err != nil {
		return nil, err
	}

	client := httpclient.NewYfkDataQueryClient()
	// 上游按设备类型分组（TRANSFORMER/PHOTOVOLTAIC/STORAGE/NORMAL_LOAD），
	// vo.Mrid 取值是 upstream 约定字符串常量；resolved 列表由调用方按 model_type 派生，
	// 派生规则见 prediction_task.go:resolveDeviceType。
	pts, err := client.GetRadioAreaHistoryUserList(
		context.Request.Context(),
		mrid, startTime, endTime,
		allowedDeviceTypes...,
	)
	if err != nil {
		return nil, fmt.Errorf("拉取真实历史负荷失败: %w", err)
	}
	if len(pts) == 0 {
		return nil, nil
	}

	out := make([]*api.TrainLoadPoint, 0, len(pts))
	for _, p := range pts {
		out = append(out, &api.TrainLoadPoint{
			Time:  p.TimeStr,
			Power: p.Value,
		})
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
// 入口分流（与 Statistics 同一套语义）：
//   - Photovoltaic（model_type = PV/Photovoltaic）→ listPhotovoltaic：
//     处理"台区聚合 / 设备级"两种模式下的多设备同时刻聚合；
//   - Load（model_type = Load）→ listLoad：
//     forecast_data.mrid 即台区 mrid，按 mrid/radio_area_mrid 过滤后返回原始明细；
//   - 其他 / 未指定 model_type：兜底走 Load 分支（语义最接近，避免无谓报错）。
//
// 行为：
//   - 按 StartTime/EndTime 枚举覆盖的 YYYYMM 子表；
//   - 在每个子表上应用相同条件，结果合并返回；
//   - 按 create_time asc 排序；
//   - 不分页：数据量过大时请在调用方做时间范围收敛，或迁移到专门分析库。
func (f forecastDataService) List(context *gin.Context, dto api.ForecastDataQueryDTO) ([]*forecastdata.ForecastData, error) {
	if isPhotovoltaicModel(dto.ModelType) {
		return f.listPhotovoltaic(context, dto)
	}
	return f.listLoad(context, dto)
}

// listLoad 负荷预测数据列表：按条件过滤后返回原始明细（不做任何聚合）。
func (f forecastDataService) listLoad(context *gin.Context, dto api.ForecastDataQueryDTO) ([]*forecastdata.ForecastData, error) {
	return f.listRaw(context, dto, false)
}

// listPhotovoltaic 光伏预测数据列表。
//
// 查询模式（与 statisticsPhotovoltaic 一致，由 dto.Mrid 是否提供决定）：
//   - 台区聚合（dto.Mrid == ""）：forecast_data.mrid 是设备 mrid，同一 create_time
//     下多设备的预测值在应用层按 create_time 聚合成"台区×时刻"单点后再返回，
//     实现见 aggregateForecastByCreateTime。
//   - 设备级（dto.Mrid != ""）：按 mrid 过滤，直接返回原始明细。
func (f forecastDataService) listPhotovoltaic(context *gin.Context, dto api.ForecastDataQueryDTO) ([]*forecastdata.ForecastData, error) {
	return f.listRaw(context, dto, dto.Mrid == "")
}

// listRaw List 的公共实现：枚举月份子表 → 应用相同条件 → 合并返回。
//
// 参数 aggregateByCreateTime：
//   - true（光伏台区聚合）：跨月合并明细后，在应用层按 create_time 分组 SUM(value)，
//     得到"台区×时刻"聚合点（见 aggregateForecastByCreateTime）；
//   - false（负荷 / 光伏设备级）：直接返回原始明细。
//
// 排序：月份按升序枚举、子表内 create_time asc，合并结果天然有序；
// 同一 create_time 精确到秒且不会跨月重复，跨月无需二次排序。
func (f forecastDataService) listRaw(context *gin.Context, dto api.ForecastDataQueryDTO, aggregateByCreateTime bool) ([]*forecastdata.ForecastData, error) {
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
		if err := q.Order("create_time asc").Find(&sub).Error; err != nil {
			return nil, fmt.Errorf("查询 %s 失败: %w", m, err)
		}
		out = append(out, sub...)
	}
	if !aggregateByCreateTime {
		return out, nil
	}
	return aggregateForecastByCreateTime(out, dto.Mrid), nil
}

// aggregateForecastByCreateTime 在应用层按 create_time 聚合多设备预测点。
//
// 语义：光伏场景下 forecast_data.mrid 是设备 mrid，同一 create_time 下有多个设备的
// 预测值，需要 SUM 聚合成"台区×时刻"单点。与 statisticsPhotovoltaic /
// computeEnergyInRange 的台区聚合口径保持一致。
//
// 为什么在应用层聚合而不是 SQL GROUP BY：
//  1. ForecastData 实现了自定义 TableName()（按 CreateTimeStamp 推导月分表），
//     GORM 的 Find 在 struct scan 路径会调用它；若同时用 SQL 聚合，
//     结果行的 CreateTimeStamp 在扫描前为 0，该方法会回退到 time.Now()，
//     与显式指定的月表冲突，导致 Value 等字段静默置 0
//     （表现为"明细有值、聚合全 0"，且不报错，极难排查）。
//  2. 明细行自带真实 CreateTimeStamp，Find 扫描路径稳定，不会有上述问题；
//     现有非聚合分支（listLoad）一直正常也印证了这一点。
//  3. 分组键直接复用已解析好的 create_time 字符串，无需在 SQL 与 Go 之间
//     反复对齐时间戳与时间字符串，减少一层口径不一致的隐患。
//
// 代价：需要把明细行全部拉进内存。光伏单台区设备数有限、查询已限定时间范围，
// 量级可控（详见 listPhotovoltaic 的入口分流说明）。
//
// 分组内字段取值：
//   - value            → SUM（台区总功率）
//   - model_name/type/algorithm_type/radio_area_mrid → 首个非空值
//     （同组语义一致，取首个即可；不照搬 SQL 的 MAX，避免"字典序最大"这类无意义语义）
//   - create_time_stamp → MIN（同组时间戳一致，取最小值语义明确）
//   - mrid             → 入参 dto.Mrid（聚合行无单一设备含义）
//
// 跨月合并后再聚合：create_time 是绝对时间字符串，跨月子表的同一时刻能被正确归到同一组。
func aggregateForecastByCreateTime(rows []*forecastdata.ForecastData, mrid string) []*forecastdata.ForecastData {
	if len(rows) == 0 {
		return rows
	}

	// 按 create_time 分组，组内保序累加，保证结果按 create_time asc 稳定输出。
	groupOrder := make([]string, 0, len(rows))
	grouped := make(map[string]*forecastdata.ForecastData, len(rows))
	for _, r := range rows {
		if r == nil {
			continue
		}
		g, ok := grouped[r.CreateTime]
		if !ok {
			groupOrder = append(groupOrder, r.CreateTime)
			g = &forecastdata.ForecastData{
				Mrid:            mrid,
				RadioAreaMrid:   r.RadioAreaMrid,
				ModelName:       r.ModelName,
				ModelType:       r.ModelType,
				AlgorithmType:   r.AlgorithmType,
				Value:           0,
				CreateTime:      r.CreateTime,
				CreateTimeStamp: r.CreateTimeStamp,
			}
			grouped[r.CreateTime] = g
		}
		// value 累加。
		g.Value += r.Value
		// 描述性字段取首个非空值（组内语义一致，非空兜底防个别行字段缺失）。
		if g.RadioAreaMrid == "" {
			g.RadioAreaMrid = r.RadioAreaMrid
		}
		if g.ModelName == "" {
			g.ModelName = r.ModelName
		}
		if g.ModelType == "" {
			g.ModelType = r.ModelType
		}
		if g.AlgorithmType == "" {
			g.AlgorithmType = r.AlgorithmType
		}
		// create_time_stamp 取组内最小值（同组应一致，取最小语义明确）。
		if r.CreateTimeStamp > 0 && (g.CreateTimeStamp == 0 || r.CreateTimeStamp < g.CreateTimeStamp) {
			g.CreateTimeStamp = r.CreateTimeStamp
		}
	}

	out := make([]*forecastdata.ForecastData, 0, len(groupOrder))
	for _, ct := range groupOrder {
		out = append(out, grouped[ct])
	}
	// 查询阶段已按 create_time asc 排序，groupOrder 天然有序；此处兜底排序，
	// 防止上游查询实现变化（如未来改为并发查多表）导致返回乱序。
	sort.SliceStable(out, func(i, j int) bool {
		return out[i].CreateTime < out[j].CreateTime
	})
	return out
}

// Statistics 按时间范围统计预测值最大/最小/平均/条数，
// 并按 mrid/model_type/algorithm_type 在 t_base_forecast_model 中匹配训练数据量与质量。
//
// 入口分流：
//   - Photovoltaic（model_type = PV/Photovoltaic）→ statisticsPhotovoltaic：
//     处理"台区聚合 / 设备级"两种模式下的多设备同时刻 SUM(value) 聚合；
//   - Load（model_type = Load）→ statisticsLoad：
//     forecast_data.mrid 即台区 mrid，按 mrid/radio_area_mrid 过滤后对原始明细统计；
//   - 其他 / 未指定 model_type：兜底走 Load 分支（语义最接近，避免无谓报错）。
func (f forecastDataService) Statistics(context *gin.Context, dto api.ForecastDataStatisticsDTO) (*api.ForecastDataStatisticsVO, error) {
	if isPhotovoltaicModel(dto.ModelType) {
		return f.statisticsPhotovoltaic(context, dto)
	}
	return f.statisticsLoad(context, dto)
}

// statisticsPhotovoltaic 光伏预测值统计。
//
// 查询模式（由 dto.RadioAreaMrid 是否提供决定）：
//   - 台区聚合（dto.RadioAreaMrid != ""）：
//     forecast_data.mrid 是设备 mrid，需要按 radio_area_mrid 过滤并把同一 create_time
//     下多设备的预测值先 SUM 后再算 MAX/MIN/AVG/CNT（台区聚合语义）。
//   - 设备级（dto.RadioAreaMrid == "" 且 dto.Mrid != ""）：
//     按 mrid 过滤（某一台光伏设备），MAX/MIN/AVG 直接打在原始明细上。
//
// 关联 t_base_forecast_model：
//   - 台账 Mrid = 单台设备 mrid；因此 dto.RadioAreaMrid != ""（台区聚合场景）时按
//     radio_area_mrid 反查，否则按 Mrid 反查。
//
// 其他细节（跨月加权 AVG、MAX/MIN 2 位小数、时段电量等）见 populateValueAggregate
// / populateModelMatched / computeEnergyInRange。
func (f forecastDataService) statisticsPhotovoltaic(context *gin.Context, dto api.ForecastDataStatisticsDTO) (*api.ForecastDataStatisticsVO, error) {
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
		RadioAreaMrid: dto.RadioAreaMrid,
		Mrid:          dto.Mrid,
		ModelType:     dto.ModelType,
		AlgorithmType: dto.AlgorithmType,
		StartTime:     dto.StartTime,
		EndTime:       dto.EndTime,
	})

	// 光伏：台区聚合场景下需要按 create_time 维度先 SUM(value) 聚合多设备点。
	aggregateByRadioArea := dto.Mrid == ""

	vo, err := f.populateValueAggregate(context, months, whereSQL, whereArgs, aggregateByRadioArea)
	if err != nil {
		return nil, err
	}
	if err := f.populateModelMatched(context, vo, dto); err != nil {
		return nil, err
	}
	vo.TodayForecastEnergy = f.computeEnergyInRange(context, dto)
	return vo, nil
}

// statisticsLoad 负荷预测值统计。
//
// 查询模式（由 dto.RadioAreaMrid 是否提供决定）：
//   - dto.RadioAreaMrid != ""：按 radio_area_mrid 过滤（与 dto.Mrid 同义，forecast_data.mrid
//     即台区 mrid，行为一致）；
//   - dto.Mrid != ""：按 mrid 过滤。
//
// 关联 t_base_forecast_model：台账 Mrid = 台区 mrid，因此始终可以按 Mrid 反查
// （即便 dto.RadioAreaMrid 提供，模型台账里也按台区 mrid 维护）。
//
// 其他细节见 populateValueAggregate / populateModelMatched / computeEnergyInRange。
func (f forecastDataService) statisticsLoad(context *gin.Context, dto api.ForecastDataStatisticsDTO) (*api.ForecastDataStatisticsVO, error) {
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
		RadioAreaMrid: dto.RadioAreaMrid,
		Mrid:          dto.Mrid,
		ModelType:     dto.ModelType,
		AlgorithmType: dto.AlgorithmType,
		StartTime:     dto.StartTime,
		EndTime:       dto.EndTime,
	})

	// 负荷：始终对原始明细做 MAX/MIN/AVG/COUNT（不需 SUM 同时刻多设备）。
	vo, err := f.populateValueAggregate(context, months, whereSQL, whereArgs, false)
	if err != nil {
		return nil, err
	}
	if err := f.populateModelMatched(context, vo, dto); err != nil {
		return nil, err
	}
	vo.TodayForecastEnergy = f.computeEnergyInRange(context, dto)
	return vo, nil
}

// populateValueAggregate 跨月份子表做 MAX/MIN/AVG/COUNT 聚合，并把结果写入 vo。
//
// 参数 aggregateByRadioArea：
//   - true：先按 create_time 维度 SUM(value)（聚合多设备同时刻点），
//     再在子查询结果上做 MAX/MIN/AVG/COUNT；用于光伏台区聚合场景。
//   - false：直接对原始明细 MAX/MIN/AVG/COUNT。
//
// 兜底逻辑（无数据 / totalCount==0）：vo.ValueMax / ValueMin / ValueAvg 收敛回 0；
// 有数据：AVG 按子表 count 加权平均，MAX/MIN 2 位小数四舍五入。
func (f forecastDataService) populateValueAggregate(
	context *gin.Context,
	months []string,
	whereSQL string,
	whereArgs []interface{},
	aggregateByRadioArea bool,
) (*api.ForecastDataStatisticsVO, error) {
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

		if aggregateByRadioArea {
			// 先按 create_time 维度 SUM(value)，得到 "台区×时刻" 的聚合功率，
			// 再在该子查询结果上取 MAX/MIN/AVG/CNT。
			sub := f.srv.Store().GetGORMDB().WithContext(context).
				Table(forecastdata.TableNameByMonth(m)).
				Select("create_time, SUM(value) AS v").
				Group("create_time")
			if whereSQL != "" {
				sub = sub.Where(whereSQL, whereArgs...)
			}
			agg := f.srv.Store().GetGORMDB().WithContext(context).
				Table("(?) AS t", sub).
				Select("MAX(v) AS vmax, MIN(v) AS vmin, AVG(v) AS vavg, COUNT(*) AS cnt")
			if err := agg.Scan(&row).Error; err != nil {
				return nil, fmt.Errorf("统计 %s 失败: %w", m, err)
			}
		} else {
			q := f.srv.Store().GetGORMDB().WithContext(context).
				Table(forecastdata.TableNameByMonth(m)).
				Select("MAX(value) AS vmax, MIN(value) AS vmin, AVG(value) AS vavg, COUNT(*) AS cnt")
			if whereSQL != "" {
				q = q.Where(whereSQL, whereArgs...)
			}
			if err := q.Scan(&row).Error; err != nil {
				return nil, fmt.Errorf("统计 %s 失败: %w", m, err)
			}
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
		// 最大/最小值保留 2 位小数（四舍五入），避免浮点尾巴透出到前端。
		vo.ValueMax = roundToDecimals(vo.ValueMax, 2)
		vo.ValueMin = roundToDecimals(vo.ValueMin, 2)
	} else {
		// 无数据时给出零值，方便前端展示；并显式把 max/min 收敛回 0。
		vo.ValueMax = 0
		vo.ValueMin = 0
		vo.ValueAvg = 0
	}
	return vo, nil
}

// populateModelMatched 关联 t_base_forecast_model 取训练数据量与质量并写入 vo。
//
// 反查键策略：
//   - Photovoltaic（dto.ModelType 为光伏）：
//     dto.RadioAreaMrid != ""（台区聚合）→ 按 radio_area_mrid 反查；
//     否则按 Mrid 反查（设备级，台账 Mrid 即设备 mrid）。
//   - 其他（Load 等）：按 Mrid / radio_area_mrid 反查（台账 Mrid 即台区 mrid，
//     行为与 dto.Mrid 语义一致）。
//
// 兜底：GORM Find 没找到时返回空结构体，通过 ID+ModelName 同时为空判未命中。
func (f forecastDataService) populateModelMatched(
	context *gin.Context,
	vo *api.ForecastDataStatisticsVO,
	dto api.ForecastDataStatisticsDTO,
) error {
	var modelRow tbaseforecastmodel.TBaseForecastModel
	mdb := f.srv.Store().GetGORMDB().WithContext(context).
		Table(tbaseforecastmodel.TableNameTBaseForecastModel)
	if isPhotovoltaicModel(dto.ModelType) {
		if dto.RadioAreaMrid != "" {
			mdb = mdb.Where("radio_area_mrid = ?", dto.RadioAreaMrid)
		} else if dto.Mrid != "" {
			mdb = mdb.Where("Mrid = ?", dto.Mrid)
		}
	} else {
		if dto.Mrid != "" {
			mdb = mdb.Where("Mrid = ?", dto.Mrid)
		}
		if dto.RadioAreaMrid != "" {
			mdb = mdb.Where("radio_area_mrid = ?", dto.RadioAreaMrid)
		}
	}
	if dto.ModelType != "" {
		mdb = mdb.Where("model_type = ?", dto.ModelType)
	}
	if dto.AlgorithmType != "" {
		mdb = mdb.Where("algorithm_type = ?", dto.AlgorithmType)
	}
	if err := mdb.Order("create_time asc").Limit(1).Find(&modelRow).Error; err != nil {
		return fmt.Errorf("查询模型失败: %w", err)
	}
	if modelRow.ID != "" || modelRow.ModelName != "" {
		vo.ModelMatched = true
		vo.TrainingDataSize = modelRow.TrainingDataSize
		vo.TrainingDataMonths = trainingSizeToMonths(modelRow.TrainingDataSize)
		vo.TrainingDataQuality = modelRow.TrainingDataQuality
	}
	return nil
}

// computeEnergyInRange 计算 dto.StartTime ~ dto.EndTime 时间段内的预测电量（kWh）。
//
// 算法：
//  1. 复用主聚合循环里"枚举月份子表" + "dto.StartTime/EndTime"过滤，
//     对每个月份子表执行 SELECT SUM(value), COUNT(*)，过滤条件与 Statistics 一致；
//  2. 累加 Σ(value)；最后乘以 0.25h（每点 15min）换算得到 kWh；
//  3. 若区间内无任何点（COUNT = 0），返回 0（前端展示为 0）。
//
// 模式分支：
//   - "台区聚合 + 光伏"（isPV && dto.RadioAreaMrid != ""）：底层 forecast_data.mrid
//     是设备 mrid，需要先按 create_time 维度 SUM(value) 聚合多设备，再 SUM 累计；
//   - 其他场景：按原始明细 SUM(value)。
//
// 注：方法命名沿用 TodayForecastEnergy 语义（对应 VO 字段），但实际计算的是
// 调用方传入的时间区间，不限于"今日"。
func (f forecastDataService) computeEnergyInRange(context *gin.Context, dto api.ForecastDataStatisticsDTO) float64 {
	const intervalHours = 0.25 // 15min = 0.25h

	// 时间区间解析：与 forecastDataWhere 内部一致（YYYY-MM-DD HH:mm:ss）。
	var tStart, tEnd time.Time
	if dto.StartTime != "" {
		tStart, _ = time.ParseInLocation("2006-01-02 15:04:05", dto.StartTime, time.Local)
	}
	if dto.EndTime != "" {
		tEnd, _ = time.ParseInLocation("2006-01-02 15:04:05", dto.EndTime, time.Local)
	}
	if tStart.IsZero() || tEnd.IsZero() || tEnd.Before(tStart) {
		// 区间不合法时直接返回 0，避免产生误导数据。
		return 0
	}

	// 枚举涉及的月份（与主聚合循环共享同样的月份范围）。
	months := enumerateMonths(
		tStart.Format(forecastdata.ForecastDataSubTableMonthLayout),
		tEnd.Format(forecastdata.ForecastDataSubTableMonthLayout),
	)
	if len(months) == 0 {
		return 0
	}

	// 与主统计共用 forecastDataWhere 拼 SQL：mrid/model_type/algorithm_type + start/end。
	whereSQL, whereArgs := forecastDataWhere(api.ForecastDataQueryDTO{
		RadioAreaMrid: dto.RadioAreaMrid,
		Mrid:          dto.Mrid,
		ModelType:     dto.ModelType,
		AlgorithmType: dto.AlgorithmType,
		StartTime:     dto.StartTime,
		EndTime:       dto.EndTime,
	})

	type sumRow struct {
		TotalValue *float64 `gorm:"column:total_value"`
		DataCnt    int64    `gorm:"column:cnt"`
	}

	aggregateByRadioArea := isPhotovoltaicModel(dto.ModelType) && dto.RadioAreaMrid != ""
	total := 0.0
	for _, m := range months {
		tableName := forecastdata.TableNameByMonth(m)
		var row sumRow
		if aggregateByRadioArea {
			// 光伏台区聚合：先 create_time 维度 SUM(value)，得到台区×时刻功率，
			// 再对台区×时刻点 SUM() 累计得到区间总能量。
			sub := f.srv.Store().GetGORMDB().WithContext(context).
				Table(tableName).
				Select("create_time, SUM(value) AS v").
				Group("create_time")
			if whereSQL != "" {
				sub = sub.Where(whereSQL, whereArgs...)
			}
			q := f.srv.Store().GetGORMDB().WithContext(context).
				Table("(?) AS t", sub).
				Select("SUM(v) AS total_value, COUNT(*) AS cnt").
				Where("create_time >= ?", dto.StartTime).
				Where("create_time <= ?", dto.EndTime)
			if err := q.Scan(&row).Error; err != nil {
				log.Warnf("computeEnergyInRange(PV) 扫描 %s 失败: %v", tableName, err)
				continue
			}
		} else {
			q := f.srv.Store().GetGORMDB().WithContext(context).
				Table(tableName).
				Select("SUM(value) AS total_value, COUNT(*) AS cnt").
				Where("create_time >= ?", dto.StartTime).
				Where("create_time <= ?", dto.EndTime)
			if whereSQL != "" {
				q = q.Where(whereSQL, whereArgs...)
			}
			if err := q.Scan(&row).Error; err != nil {
				log.Warnf("computeEnergyInRange 扫描 %s 失败: %v", tableName, err)
				continue
			}
		}
		if row.TotalValue != nil {
			total += *row.TotalValue
		}
	}
	if total == 0 {
		return 0
	}
	return roundToDecimals(total*intervalHours, 2)
}

// isPhotovoltaicModel 判断 model_type 是否为光伏场景（大小写不敏感）。
//
// 这里独立做一份判断而不复用 resolveDeviceType，是因为 resolveDeviceType 会把
// 空字符串也判为 PV（历史通道默认 PV），与 Statistics / List 的语义不一致；
// 本函数仅在调用方显式传了 PV/PHOTOVOLTAIC 时返回 true。
//
// 注意：这只是判断 model_type 是否为光伏，并不判断查询模式；具体的"是否
// 按台区聚合"还要看 dto.RadioAreaMrid 是否提供，见 Statistics /
// computeEnergyInRange / forecastDataWhere 内的注释。
func isPhotovoltaicModel(modelType string) bool {
	key := strings.ToUpper(strings.TrimSpace(modelType))
	return key == "PHOTOVOLTAIC" || key == "PV"
}

// forecastDataWhere 把 DTO 条件拼成 (whereSQL, args)，
// 调用方通过 db.Where(whereSQL, args...) 应用到目标表。
//
// Mrid 过滤字段：
//   - dto.Mrid != ""（设备级）：直接按 mrid 过滤。
//     dto.RadioAreaMrid 即便有值也不再参与本表过滤（避免在同一查询里把
//     "设备"和"台区"两个语义混用），由上游按需再叠条件。
//   - dto.Mrid == "" 且 dto.RadioAreaMrid != ""（台区聚合）：
//     按 radio_area_mrid 过滤。
//
// 注：统计/列表层是否需要再按 create_time 维度 SUM(value)（多设备同时刻聚合），
// 见 Statistics / List / computeEnergyInRange 内的判定。
func forecastDataWhere(dto api.ForecastDataQueryDTO) (string, []interface{}) {
	var conds []string
	var args []interface{}

	if dto.Mrid != "" {
		conds = append(conds, "mrid = ?")
		args = append(args, dto.Mrid)
	} else if dto.RadioAreaMrid != "" {
		conds = append(conds, "radio_area_mrid = ?")
		args = append(args, dto.RadioAreaMrid)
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
//  1. StartTime/EndTime 至少传一个 → 枚举覆盖月份；
//  2. 都没有 → 返回业务错误，避免全表扫描。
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

// 典型日基准算法：取过去 7 天同时刻预测的中位数。
// 严格要求历史样本覆盖满 7 天，否则不进行分解。
const forecastTypicalDayHistoryDays = 7

// DecomposeLoadCurve 拉取预测曲线并分解为"基础负荷 + 气象预测"。
//
// 算法：典型日（同时刻中位数）
//   - 拉取预测起点往前 7 天的历史预测（同 mrid）；
//   - 对每个 15min 时刻（00:00, 00:15, …, 23:45），取过去 7 天同时刻预测的中位数作为基础负荷；
//   - 基础负荷曲线呈现日内峰谷（白天高/夜间低），物理含义为"历史同时刻的常态水平"；
//   - WeatherLoad_i = Power_i - BaseLoad_i（不允许为负）；
//   - 返回每点的原始功率 / 基础负荷 / 气象预测（全部 kW），不返回任何汇总字段。
//
// 前置条件：
//   - 预测区间起止时间必须齐全；
//   - 历史窗口必须能拉满 7 天数据（每天 96 点），否则直接返回业务错误，
//     不进行任何降级 / 估算。
func (f forecastDataService) DecomposeLoadCurve(context *gin.Context, dto api.DecomposeLoadCurveRequest) (*api.DecomposeLoadCurveVO, error) {
	// 1. 复用 List 拉取区间内的预测点（与统计/列表查询完全一致的条件）。
	points, err := f.List(context, api.ForecastDataQueryDTO{
		Mrid:          dto.Mrid,
		ModelType:     dto.ModelType,
		AlgorithmType: dto.AlgorithmType,
		StartTime:     dto.StartTime,
		EndTime:       dto.EndTime,
	})
	if err != nil {
		return nil, fmt.Errorf("查询预测曲线失败: %w", err)
	}
	if len(points) == 0 {
		log.Infof("预测区间内没有可用数据，无法分解")
		return nil, nil
	}

	// 2. 升序排序：跨月合并后顺序不可控，必须按时间戳再排一次。
	sort.SliceStable(points, func(i, j int) bool {
		return points[i].CreateTimeStamp < points[j].CreateTimeStamp
	})

	// 3. 区间起止时间必须齐全，否则直接报错（典型日算法依赖固定窗口）。
	if dto.StartTime == "" || dto.EndTime == "" {
		return nil, errors.WithCode(code.ErrBusinessCode, "请传入 start_time/end_time")
	}
	tStart, errS := time.ParseInLocation("2006-01-02 15:04:05", dto.StartTime, time.Local)
	tEnd, errE := time.ParseInLocation("2006-01-02 15:04:05", dto.EndTime, time.Local)
	if errS != nil || errE != nil {
		return nil, errors.WithCode(code.ErrBusinessCode, "start_time/end_time格式错误，应为YYYY-MM-DD HH:mm:ss")
	}
	if tEnd.Before(tStart) {
		return nil, errors.WithCode(code.ErrBusinessCode, "end_time不能早于start_time")
	}

	// 4. 拉取过去 7 天历史窗口：histStart ~ tStart（前开后闭，避免重复预测起点）。
	//
	//    数据源为本地 history_real_data 月分表（由每日 00:05 历史补数任务写入），
	//    不再走上游 HTTP 接口：
	//      1. 避免每次分解都依赖外部服务，接口可用性与延迟不受上游影响；
	//      2. 本地表与预测数据同源同为本地存储，口径一致；
	//      3. 定时任务与手动预测链路均已改为读本地历史库，保持全系统口径统一。
	//
	//    区间语义对齐 ListHistoryLoad：起止均含（DTO 注释为"含"），
	//    而 buildTypicalDayBase 只取 tStart 之前的样本，tStart 当刻不影响基准曲线。
	histStart := tStart.AddDate(0, 0, -forecastTypicalDayHistoryDays)
	histEnd := tStart
	histRows, err := f.listHistoryLoadFromLocal(context, dto.Mrid, dto.ModelType,
		histStart.Format("2006-01-02 15:04:05"),
		histEnd.Format("2006-01-02 15:04:05"),
	)
	if err != nil {
		return nil, fmt.Errorf("拉取历史负荷失败: %w", err)
	}

	// 5. 构建基准曲线（典型日 96 桶中位数，与预测区间长度无关）。
	//    典型日基准只覆盖"一天 96 个 15min 时刻"，预测区间可能为多天/非整天，
	//    因此逐点按时刻映射到典型日桶（每天同一时刻复用同一基准值），
	//    不做 len(bases) == len(points) 的等长校验。
	bases, err := buildTypicalDayBase(histRows, tStart)
	if err != nil {
		return nil, err
	}

	// 6. 组装 Points：base_i = bases[bucketOfDay(point_i)]，weather_i = power_i - base_i（不允许为负）。
	out := make([]api.DecomposedLoadPoint, 0, len(points))
	for _, p := range points {
		// 按预测点时间定位典型日 15min 桶（0..95）。
		// 未对齐 15min 的脏数据按就近取整到最近桶，保证不丢点。
		bucket, ok := typicalDayBucket(p.CreateTimeStamp, tStart.Location())
		if !ok {
			log.Warnf("DecomposeLoadCurve: 预测点时间无法定位 15min 桶，跳过: mrid=%s time=%q", dto.Mrid, p.CreateTime)
			continue
		}
		base := bases[bucket]
		weather := p.Value - base
		if weather < 0 {
			weather = 0
		}
		out = append(out, api.DecomposedLoadPoint{
			CreateTime:  p.CreateTime,
			Power:       p.Value,
			BaseLoad:    base,
			WeatherLoad: weather,
		})
	}

	return &api.DecomposeLoadCurveVO{
		Points: out,
	}, nil
}

// listHistoryLoadFromLocal 从本地 history_real_data 月分表查历史负荷点，
// 供典型日分解（DecomposeLoadCurve）使用。
//
// 与 ListHistoryLoad 的差异：
//   - 数据源：本地 history_real_data 表，而非上游 yfk-data-query HTTP 接口；
//   - 过滤：按 mrid + model_type + 时间区间（不再按设备类型白名单派生）。
//
// 返回 api.TrainLoadPoint（Time / Power）以保持与 buildTypicalDayBase 的入参契约一致，
// 使调用方无需感知数据源变化。
//
// 时间区间按 record_time 精确匹配字符串，与 history_real_data 的存储格式一致
// （该列由 List/BatchSave 统一以 "2006-01-02 15:04:05" 写入）。
// 跨月：按起止时间枚举月份子表逐月查询后合并，月份升序保证结果整体时间有序。
func (f forecastDataService) listHistoryLoadFromLocal(
	context *gin.Context,
	mrid, modelType, startTime, endTime string,
) ([]*api.TrainLoadPoint, error) {
	if mrid == "" {
		return nil, errors.WithCode(code.ErrBusinessCode, "mrid不能为空")
	}
	if startTime == "" || endTime == "" {
		return nil, errors.WithCode(code.ErrBusinessCode, "请传入 start_time/end_time")
	}
	// 仅用于校验格式与区间顺序，实际查询按原始字符串下发（与该表存储格式一致）。
	start, err := time.ParseInLocation("2006-01-02 15:04:05", startTime, time.Local)
	if err != nil {
		return nil, errors.WithCode(code.ErrBusinessCode, "start_time格式错误")
	}
	end, err := time.ParseInLocation("2006-01-02 15:04:05", endTime, time.Local)
	if err != nil {
		return nil, errors.WithCode(code.ErrBusinessCode, "end_time格式错误")
	}
	if end.Before(start) {
		return nil, errors.WithCode(code.ErrBusinessCode, "end_time不能早于start_time")
	}

	svc := f.srv.HistoryRealDataService()
	if svc == nil {
		return nil, errors.WithCode(code.ErrBusinessCode, "历史实时数据服务未初始化")
	}

	rows, err := svc.List(context, api.HistoryRealDataQueryDTO{
		Mrid:      mrid,
		ModelType: modelType,
		StartTime: startTime,
		EndTime:   endTime,
	})
	if err != nil {
		return nil, fmt.Errorf("查询 history_real_data 失败: %w", err)
	}

	out := make([]*api.TrainLoadPoint, 0, len(rows))
	for _, r := range rows {
		if r == nil || r.RecordTime == "" {
			continue
		}
		out = append(out, &api.TrainLoadPoint{
			Time:  r.RecordTime,
			Power: r.Value,
		})
	}
	return out, nil
}

// buildTypicalDayBase 用过去 7 天同时刻的历史实测值中位数作为基础负荷基准曲线。
//
// 严格要求：
//  1. 历史数据必须覆盖满 7 天 × 96 个 15min 桶（至少 7 × 96 = 672 个有效样本）；
//     任何一天或任何 15min 桶缺失都直接返回错误。
//  2. 不做降级 / 估算 / 部分填充。
//
// 输入：histRows 为 listHistoryLoadFromLocal 返回的历史实测负荷点
// （数据源 history_real_data 月分表）；
//
//	tStart 为预测区间起点（用于确定"同时刻"= 同 15min 桶）。
//
// 输出：bases 长度固定为 96（覆盖一整天 00:00..23:45 的基准曲线）。
// typicalDayBucket 把任意时刻映射到典型日 15min 桶（0..95）。
//
// 规则：取该时刻在**当天**内的秒数 / 900 向下取整，得到 0..95 的桶号。
// 未对齐 15min 的脏数据（如 07:03:20）按向下取整到最近桶，保证不丢点。
//
// 返回 (bucket, true)；ts 非法时返回 (0, false)。
func typicalDayBucket(ts int64, loc *time.Location) (int, bool) {
	t := time.Unix(ts, 0).In(loc)
	secOfDay := t.Hour()*3600 + t.Minute()*60 + t.Second()
	if secOfDay < 0 || secOfDay >= 86400 {
		return 0, false
	}
	return secOfDay / 900, true
}

func buildTypicalDayBase(histRows []*api.TrainLoadPoint, tStart time.Time) ([]float64, error) {
	// 锚点 = tStart 当天 00:00:00；"同时刻"= 任何一天的同一 15min 时刻。
	anchorStart := time.Date(tStart.Year(), tStart.Month(), tStart.Day(), 0, 0, 0, 0, tStart.Location())

	// 1. 按 dayBucket（0..95）汇总每个 15min 桶的样本值。
	//    dayBucket = (ts - anchorStart) / 15min，跨天时为负值。
	bucketToSamples := make(map[int][]float64, forecastTypicalDayHistoryDays*96)

	// 跟踪"距离锚点向前第几天"的样本覆盖情况（dayOffset: -7..-1）。
	coveredDays := make(map[int]struct{}, forecastTypicalDayHistoryDays)
	coveredBucketsByDay := make(map[int]map[int]struct{}, forecastTypicalDayHistoryDays) // dayOffset → set{bucket0..95}

	for _, h := range histRows {
		if h.Time == "" {
			continue
		}
		// 用 TimeStr（"yyyy-MM-dd HH:mm:ss"）解析得到 time.Time，
		//   与history_real_data.record_time 存储格式 1:1 对应，无时区/精度二次转换。
		ht, err := time.ParseInLocation("2006-01-02 15:04:05", h.Time, time.Local)
		if err != nil {
			continue
		}
		// 仅保留 [anchorStart-7d, anchorStart) 窗口内的数据（防上游多查冗余数据）。
		if ht.Before(anchorStart.AddDate(0, 0, -forecastTypicalDayHistoryDays)) || !ht.Before(anchorStart) {
			continue
		}
		// 定位"第几天 / 当天第几个 15min 桶"，全部用整型时间差计算。
		//
		// 不能用 anchorStart.Sub(ht).Hours()/24.0 这类浮点写法：
		//   跨天时结果是 -143.9999999 而非 -144，int() 截断会让 dayOffset 偏一天，
		//   进而 dayBucket 越界被 continue 丢弃，表现为"某天只有 1/96 个桶"。
		// 改用 Unix 秒整除 + 向下取整，与本地时区的自然日边界严格对齐。
		deltaSec := anchorStart.Unix() - ht.Unix() // > 0
		if deltaSec <= 0 {
			continue
		}
		// dayOffset: 距离锚点向前第几天，取值区间 [-7, -1]。
		//
		// 向上取整（+86399 再整除 86400）保证 ht 当天 00:00:00 归到"1 天前"而不是"2 天前"：
		//   deltaSec=86400（昨天 00:00）→ dayOffset=-1
		//   deltaSec=43200（昨天 12:00）→ dayOffset=-1
		//   deltaSec=604800（7 天前 00:00）→ dayOffset=-7
		dayOffset := -int((deltaSec + 86399) / 86400)
		// 仅保留 [-7, -1]：超出 7 天的窗口外数据，或刚好落在锚点当天的数据，都丢弃。
		// 注意不能写成 `dayOffset > -7`：那样会把 -1..-6 全部误杀，
		// 只剩 -7 一天，表现为"672 行数据却只识别出 1 天"。
		if dayOffset > -1 || dayOffset < -forecastTypicalDayHistoryDays {
			continue
		}
		// dayBucket: 该天内的 15min 序号（0..95）= 距当天 00:00 的分钟数 / 15。
		// 同样不能用 .Minutes()/15.0（浮点）：跨天差值可能出现 14.999999999，
		// int() 截断后桶号偏一。这里继续用 Unix 秒整除，保证桶号精确。
		dayBase := anchorStart.AddDate(0, 0, dayOffset)
		secOfDay := ht.Unix() - dayBase.Unix() // 0 .. 86399
		if secOfDay < 0 || secOfDay >= 86400 {
			continue
		}
		minuteOfDay := int(secOfDay / 900) // 0..95
		if minuteOfDay < 0 || minuteOfDay >= 96 {
			continue
		}
		// 二次校验：桶起点必须与 ht 落在同一个自然日 15min 整点上，
		//   排除 15min 整倍数之外的时间点（如上游脏数据的 07:03:20）。
		bucketStart := dayBase.Add(time.Duration(minuteOfDay) * 15 * time.Minute)
		if !bucketStart.Equal(ht) {
			continue
		}

		bucketToSamples[minuteOfDay] = append(bucketToSamples[minuteOfDay], h.Power)
		coveredDays[dayOffset] = struct{}{}
		if _, ok := coveredBucketsByDay[dayOffset]; !ok {
			coveredBucketsByDay[dayOffset] = make(map[int]struct{}, 96)
		}
		coveredBucketsByDay[dayOffset][minuteOfDay] = struct{}{}
	}

	// 2. 严格要求：必须覆盖满 7 天 × 96 桶 = 672 个样本。
	//    任一天缺桶即报错，避免用残缺样本算出偏差的基准曲线。
	if len(coveredDays) < forecastTypicalDayHistoryDays {
		return nil, errors.WithCode(code.ErrBusinessCode,
			"历史样本不足%d天（实际=%d天，窗口=[%s, %s)），无法进行典型日分解",
			forecastTypicalDayHistoryDays, len(coveredDays),
			anchorStart.AddDate(0, 0, -forecastTypicalDayHistoryDays).Format("2006-01-02 15:04:05"),
			anchorStart.Format("2006-01-02 15:04:05"))
	}
	for dayOffset, buckets := range coveredBucketsByDay {
		if len(buckets) < 96 {
			// 列出缺失的桶序号，便于直接定位是哪个时段没数据
			// （常见原因：历史补数任务漏跑、某时段设备离线、上游未上报）。
			missing := make([]int, 0, 96-len(buckets))
			for b := 0; b < 96; b++ {
				if _, ok := buckets[b]; !ok {
					missing = append(missing, b)
				}
			}
			return nil, errors.WithCode(code.ErrBusinessCode,
				"历史第%d天（%s）15min 桶不完整（%d/96），缺失桶序号=%v，无法进行典型日分解",
				-dayOffset,
				anchorStart.AddDate(0, 0, dayOffset).Format("2006-01-02"),
				len(buckets), missing)
		}
	}

	// 3. 计算每个 15min 桶的中位数。
	bases := make([]float64, 96)
	for k := 0; k < 96; k++ {
		samples, ok := bucketToSamples[k]
		if !ok || len(samples) == 0 {
			return nil, errors.WithCode(code.ErrBusinessCode,
				"历史 15min 桶 %d 缺样本，无法进行典型日分解", k)
		}
		bases[k] = medianOf(samples)
	}
	return bases, nil
}

// trainingSizeToMonths 把模型训练数据量换算成月数（保留 1 位小数）。
//
// 换算规则：1 个月 = 30 天；
// 注：训练数据量的真实单位（样本数 / 行数 / 点数）由模型训练模块定义，
// 这里按"30 单位/月"做口径一致的换算；如需按 96 点/天精确换算，调整除数即可。
func trainingSizeToMonths(size int) float64 {
	if size <= 0 {
		return 0
	}
	raw := float64(size) / 96 / 30.0
	// 四舍五入到 1 位小数，避免浮点尾巴（2879 → 95.97 这种）。
	return math.Round(raw*10) / 10
}

// roundToDecimals 把 v 四舍五入到指定小数位（digits 为小数位数，如 2 表示保留 2 位小数）。
// 用于收敛浮点运算产生的尾巴（如 95.969999999 → 95.97）。
func roundToDecimals(v float64, digits int) float64 {
	if math.IsNaN(v) || math.IsInf(v, 0) {
		return v
	}
	shift := math.Pow(10, float64(digits))
	return math.Round(v*shift) / shift
}

// medianOf 返回样本的中位数（拷贝后排序，不修改入参）。
func medianOf(samples []float64) float64 {
	if len(samples) == 0 {
		return 0
	}
	cp := make([]float64, len(samples))
	copy(cp, samples)
	sort.Float64s(cp)
	mid := len(cp) / 2
	if len(cp)%2 == 1 {
		return cp[mid]
	}
	return (cp[mid-1] + cp[mid]) / 2.0
}

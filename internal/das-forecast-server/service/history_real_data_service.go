package service

import (
	"strings"
	"time"

	"git.utapp.cn/das-go/internal/das-forecast-server/api"
	"git.utapp.cn/das-go/internal/das-forecast-server/model/forecast/historyrealdata"
	"git.utapp.cn/das-go/internal/das-forecast-server/service/srv_interface"
	"git.utapp.cn/das-go/internal/das-forecast-server/utils"
	"git.utapp.cn/das-go/internal/pkg/code"
	"git.utapp.cn/das-go/internal/pkg/common"
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/errors"
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/log"
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type historyRealDataService struct {
	srv srv_interface.Server
}

func newHistoryRealDataService(srv srv_interface.Server) srv_interface.HistoryRealDataService {
	return &historyRealDataService{srv: srv}
}

// monthOf 秒级时间戳 → YYYYMM 月份子表后缀（本地时区）。
func monthOf(ts int64) string {
	return time.Unix(ts, 0).Format(historyrealdata.HistoryRealDataSubTableMonthLayout)
}

// normalizeRecordTime 归一化记录时间：RecordTime / RecordTimeStamp 互补回填。
//
//   - RecordTime 非空：utils.ParseTimeString 兼容多种 Excel 时间形态，
//     归一化为 "2006-01-02 15:04:05" 并推导秒级时间戳；
//   - 否则 RecordTimeStamp > 0：按秒级时间戳回退推导 RecordTime；
//   - 两者都缺失：报业务错误。
//
// 归一化后 RecordTimeStamp 必然 > 0，是后续月份子表路由（monthOf）的依据。
func normalizeRecordTime(d *historyrealdata.HistoryRealData) error {
	if d.RecordTime != "" {
		t, normalized, err := utils.ParseTimeString(d.RecordTime)
		if err != nil {
			return errors.WithCode(code.ErrBusinessCode, "记录时间格式无法解析: %s", d.RecordTime)
		}
		d.RecordTime = normalized
		d.RecordTimeStamp = t.Unix()
		return nil
	}
	if d.RecordTimeStamp > 0 {
		d.RecordTime = time.Unix(d.RecordTimeStamp, 0).Format("2006-01-02 15:04:05")
		return nil
	}
	return errors.WithCode(code.ErrBusinessCode, "记录时间不能为空")
}

// ensureTable 兜底建表 + 唯一索引（幂等）。
//
// 分表后写入路径（Add / BatchSave）对历史月首次写入前必须先建子表，
// 否则会命中 SQLite "no such table"。AutoMigrate 按实体全字段建表，幂等；
// EnsureUniqueIndex 保证 (mrid, record_time) 唯一约束，索引名按月动态命名。
func (h historyRealDataService) ensureTable(context *gin.Context, yyyymm string) error {
	if !historyrealdata.IsValidMonthSuffix(yyyymm) {
		return errors.WithCode(code.ErrBusinessCode, "月份格式错误，应为YYYYMM: %s", yyyymm)
	}
	tableName := historyrealdata.TableNameByMonth(yyyymm)
	db := h.srv.Store().GetGORMDB().WithContext(context)
	if err := db.Table(tableName).AutoMigrate(&historyrealdata.HistoryRealData{}); err != nil {
		return errors.WithCode(code.ErrBusinessCode, "建表 %s 失败: %v", tableName, err)
	}
	if err := historyrealdata.EnsureUniqueIndex(db, yyyymm); err != nil {
		return errors.WithCode(code.ErrBusinessCode, "建唯一索引失败(%s): %v", yyyymm, err)
	}
	return nil
}

// Add 手动新增一条历史实时数据（按 RecordTimeStamp 路由到 history_real_data_YYYYMM 子表）。
//
// 行为：
//   - mrid / record_time 必填（record_time 可由 record_time_stamp 回退推导）；
//   - 服务端生成雪花 ID + 审计时间；
//   - 子表不存在时兜底建表；
//   - (mrid, record_time) 命中子表内唯一索引时返回友好业务错误（不覆盖已有数据）。
func (h historyRealDataService) Add(context *gin.Context, d *historyrealdata.HistoryRealData) (bool, error) {
	if d == nil || strings.TrimSpace(d.Mrid) == "" {
		return false, errors.WithCode(code.ErrBusinessCode, "设备台账mrid不能为空")
	}
	if err := normalizeRecordTime(d); err != nil {
		return false, err
	}
	month := monthOf(d.RecordTimeStamp)
	if err := h.ensureTable(context, month); err != nil {
		return false, err
	}

	// 子表内唯一冲突预检：把数据库层报错转成友好业务提示。
	// （COUNT 与写入分开全链构建，避免 GORM Statement 复用导致条件污染。）
	var cnt int64
	if err := h.srv.Store().GetGORMDB().WithContext(context).
		Table(historyrealdata.TableNameByMonth(month)).
		Where("mrid = ? AND record_time = ?", d.Mrid, d.RecordTime).
		Count(&cnt).Error; err != nil {
		return false, errors.WithCode(code.ErrBusinessCode, "查询失败: %v", err)
	}
	if cnt > 0 {
		return false, errors.WithCode(code.ErrBusinessCode, "该设备台账在记录时间 %s 已存在数据", d.RecordTime)
	}

	now := time.Now()
	d.ID = common.GenerateID()
	d.CreateTime = now.Format("2006-01-02 15:04:05")
	d.CreateTimeStamp = now.Unix()
	if err := h.srv.Store().GetGORMDB().WithContext(context).
		Table(historyrealdata.TableNameByMonth(month)).
		Create(d).Error; err != nil {
		return false, errors.WithCode(code.ErrBusinessCode, "写入失败: %v", err)
	}
	return true, nil
}

// BatchSave 批量导入（Excel）：按 (mrid, record_time) 子表内 UPSERT，冲突时覆盖旧值。
//
// 分表行为：
//   - 按月份分组（monthOf(RecordTimeStamp)），每个子表独立兜底建表 + UPSERT；
//   - 一批数据覆盖多个月时可能"部分子表成功、部分失败"（与 forecast_data 分批一致），
//     返回已成功条数与错误，调用方按需重试。
//
// 行为：
//   - mrid 为空 / 时间无法归一化的行 warn 跳过；
//   - 组内先按 (mrid, record_time) 去重（后值覆盖前值）；
//   - 服务端补齐 ID / 审计时间（调用方已填的不覆盖）；
//   - 每个子表每 500 条一批执行 ON CONFLICT DO UPDATE，返回成功条数。
func (h historyRealDataService) BatchSave(context *gin.Context, rows []*historyrealdata.HistoryRealData) (int, error) {
	if len(rows) == 0 {
		return 0, nil
	}

	// 先归一化 + 过滤脏行。
	valid := make([]*historyrealdata.HistoryRealData, 0, len(rows))
	for _, d := range rows {
		if d == nil || strings.TrimSpace(d.Mrid) == "" {
			continue
		}
		if err := normalizeRecordTime(d); err != nil {
			log.Warnf("历史实时数据导入跳过一行: %v", err)
			continue
		}
		if d.ID == "" {
			d.ID = common.GenerateID()
		}
		if d.CreateTime == "" {
			now := time.Now()
			d.CreateTime = now.Format("2006-01-02 15:04:05")
			d.CreateTimeStamp = now.Unix()
		}
		valid = append(valid, d)
	}
	if len(valid) == 0 {
		return 0, nil
	}

	// 按月份分组（UPSERT 冲突目标是子表内唯一索引，必须按子表分批）。
	byMonth := make(map[string][]*historyrealdata.HistoryRealData)
	for _, d := range valid {
		m := monthOf(d.RecordTimeStamp)
		byMonth[m] = append(byMonth[m], d)
	}

	// 月内去重（后值覆盖前值）后分批 UPSERT。
	months := make([]string, 0, len(byMonth))
	for m := range byMonth {
		months = append(months, m)
	}
	sortStrings(months)

	saved := 0
	var firstErr error
	for _, m := range months {
		dedup := make(map[string]*historyrealdata.HistoryRealData, len(byMonth[m]))
		for _, d := range byMonth[m] {
			dedup[d.Mrid+"|"+d.RecordTime] = d
		}
		list := make([]*historyrealdata.HistoryRealData, 0, len(dedup))
		for _, d := range dedup {
			list = append(list, d)
		}

		if err := h.ensureTable(context, m); err != nil {
			if firstErr == nil {
				firstErr = err
			}
			continue
		}

		// 覆盖写入：按 (mrid, record_time) 复合唯一键先删除既有行、再插入本次数据，
		// "后导入者为准"，避免手动维护整批导入因个别重复行失败。
		//
		// 为什么不用 ON CONFLICT / UPSERT：该语法依赖方言支持与列匹配，
		// 在目标数据库上可能静默失效（表现为重复插入或报唯一键冲突），不易排查；
		// delete + insert 语义直白，跨 SQLite / MySQL 行为一致。
		//
		// 删除针对整月 list 一次性完成（在分批插入之前），不能放到批循环内：
		// 同一 (mrid, record_time) 若跨批重复，分批删除只删掉第一批的旧行，
		// 后续批次仍会撞唯一键。且删除与插入同处一个事务，插入失败则一并回滚，
		// 不会出现"删成功、插失败"的历史数据丢失窗口。
		err := h.srv.Store().GetGORMDB().WithContext(context).
			Transaction(func(tx *gorm.DB) error {
				deleted, delErr := historyrealdata.DeleteByMridAndRecordTimes(tx, m, list)
				if delErr != nil {
					return errors.WithCode(code.ErrBusinessCode, "清理 %s 旧数据失败: %v", m, delErr)
				}
				if deleted > 0 {
					log.Infof("history_real_data %s 覆盖写入: 已删除 %d 条 (mrid, record_time) 重复的旧数据", m, deleted)
				}

				const batchSize = 500
				for i := 0; i < len(list); i += batchSize {
					end := i + batchSize
					if end > len(list) {
						end = len(list)
					}
					if cErr := tx.Table(historyrealdata.TableNameByMonth(m)).
						Create(list[i:end]).Error; cErr != nil {
						return errors.WithCode(code.ErrBusinessCode, "批量写入 %s 失败: %v", m, cErr)
					}
					saved += end - i
				}
				return nil
			})
		if err != nil {
			if firstErr == nil {
				firstErr = err
			}
			continue
		}
	}
	return saved, firstErr
}

// HasAnyData 判断台账 mrid 在给定月份子表列表中是否已有历史数据（首次入库判断）。
//
// 语义（供定时任务决定回看窗口）：
//   - yyyymmList 任一子表中该 mrid 的记录数 > 0 → true（非首次，只需增量拉过去 1 天）；
//   - 全部子表都无该 mrid 数据 → false（首次，需要回补过去 7 天）；
//   - 子表不存在（冷启动早期月份未建表）→ 视为无数据，继续检查下一个，不视为错误；
//   - 其他数据库错误 → 直接返回 error，由调用方决定是否按"首次"降级处理。
func (h historyRealDataService) HasAnyData(context *gin.Context, yyyymmList []string, mrid string) (bool, error) {
	if mrid == "" {
		return false, errors.WithCode(code.ErrBusinessCode, "mrid不能为空")
	}
	db := h.srv.Store().GetGORMDB().WithContext(context)
	for _, yyyymm := range yyyymmList {
		if !historyrealdata.IsValidMonthSuffix(yyyymm) {
			continue
		}
		var cnt int64
		err := db.Table(historyrealdata.TableNameByMonth(yyyymm)).
			Where("mrid = ?", mrid).
			Limit(1).
			Count(&cnt).Error
		if err != nil {
			// 子表尚未创建（no such table）视为无数据；其他错误上报。
			if isMissingSubTableErr(err) {
				continue
			}
			return false, errors.WithCode(code.ErrBusinessCode, "查询 %s 失败: %w", yyyymm, err)
		}
		if cnt > 0 {
			return true, nil
		}
	}
	return false, nil
}

// isMissingSubTableErr 判断错误是否为"子表尚未创建"（分表冷启动常见场景，不视为失败）。
// 覆盖 SQLite（no such table）与 MySQL（Table doesn't exist）两种报错形态。
func isMissingSubTableErr(err error) bool {
	if err == nil {
		return false
	}
	msg := err.Error()
	return strings.Contains(msg, "no such table") || strings.Contains(msg, "doesn't exist")
}

// sortStrings 简单升序（YYYYMM 字符串序即时间序）。
func sortStrings(s []string) {
	for i := 1; i < len(s); i++ {
		for j := i; j > 0 && s[j] < s[j-1]; j-- {
			s[j], s[j-1] = s[j-1], s[j]
		}
	}
}

// Delete 按 ID 物理删除历史实时数据（需指定月份子表后缀 YYYYMM 定位物理表）。
func (h historyRealDataService) Delete(context *gin.Context, id, yyyymm string) (bool, error) {
	if id == "" {
		return false, errors.WithCode(code.ErrBusinessCode, "id不能为空")
	}
	if !historyrealdata.IsValidMonthSuffix(yyyymm) {
		return false, errors.WithCode(code.ErrBusinessCode, "月份格式错误，应为YYYYMM: %s", yyyymm)
	}
	res := h.srv.Store().GetGORMDB().WithContext(context).
		Table(historyrealdata.TableNameByMonth(yyyymm)).
		Where("id = ?", id).
		Delete(&historyrealdata.HistoryRealData{})
	if res.Error != nil {
		return false, errors.WithCode(code.ErrBusinessCode, "删除失败: %v", res.Error)
	}
	if res.RowsAffected == 0 {
		return false, errors.WithCode(code.ErrBusinessCode, "记录不存在或已删除")
	}
	return true, nil
}

// Update 按 ID 更新（按新 record_time 定位子表，允许修改 mrid / record_time）。
//
// 注意：不支持"跨月修改记录时间"——若原记录存放在其他月份子表，
// 本子表内按 id 找不到该行会返回"记录不存在"，请删除后重新新增。
// （与 forecast_data 的 Update 语义一致：子表内按 id 定位。）
//
// (mrid, record_time) 命中子表内唯一索引（且非本行）时报业务错误。
func (h historyRealDataService) Update(context *gin.Context, d *historyrealdata.HistoryRealData) (bool, error) {
	if d == nil || d.ID == "" {
		return false, errors.WithCode(code.ErrBusinessCode, "id不能为空")
	}
	if strings.TrimSpace(d.Mrid) == "" {
		return false, errors.WithCode(code.ErrBusinessCode, "设备台账mrid不能为空")
	}
	if err := normalizeRecordTime(d); err != nil {
		return false, err
	}
	month := monthOf(d.RecordTimeStamp)

	// 子表内唯一冲突预检：(mrid, record_time) 已被其他 id 占用时给出友好提示。
	// （COUNT 与更新分开全链构建，避免 GORM Statement 复用导致条件污染。）
	var cnt int64
	if err := h.srv.Store().GetGORMDB().WithContext(context).
		Table(historyrealdata.TableNameByMonth(month)).
		Where("mrid = ? AND record_time = ? AND id <> ?", d.Mrid, d.RecordTime, d.ID).
		Count(&cnt).Error; err != nil {
		return false, errors.WithCode(code.ErrBusinessCode, "更新失败: %v", err)
	}
	if cnt > 0 {
		return false, errors.WithCode(code.ErrBusinessCode, "该设备台账在记录时间 %s 已存在数据", d.RecordTime)
	}

	res := h.srv.Store().GetGORMDB().WithContext(context).
		Table(historyrealdata.TableNameByMonth(month)).
		Where("id = ?", d.ID).Updates(map[string]interface{}{
		"radio_area_mrid":   d.RadioAreaMrid,
		"mrid":              d.Mrid,
		"monitor_mrid":      d.MonitorMrid,
		"record_time":       d.RecordTime,
		"record_time_stamp": d.RecordTimeStamp,
		"value":             d.Value,
	})
	if res.Error != nil {
		return false, errors.WithCode(code.ErrBusinessCode, "更新失败: %v", res.Error)
	}
	if res.RowsAffected == 0 {
		return false, errors.WithCode(code.ErrBusinessCode, "记录不存在（若修改了记录时间且跨月，请删除后重新新增）")
	}
	return true, nil
}

// Get 按 ID 查询单条历史实时数据（需指定月份子表后缀 YYYYMM 定位物理表）。
func (h historyRealDataService) Get(context *gin.Context, id, yyyymm string) (*historyrealdata.HistoryRealData, error) {
	if id == "" {
		return nil, errors.WithCode(code.ErrBusinessCode, "id不能为空")
	}
	if !historyrealdata.IsValidMonthSuffix(yyyymm) {
		return nil, errors.WithCode(code.ErrBusinessCode, "月份格式错误，应为YYYYMM: %s", yyyymm)
	}
	var out historyrealdata.HistoryRealData
	err := h.srv.Store().GetGORMDB().WithContext(context).
		Table(historyrealdata.TableNameByMonth(yyyymm)).
		Where("id = ?", id).
		First(&out).Error
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, errors.WithCode(code.ErrBusinessCode, "记录不存在")
		}
		return nil, errors.WithCode(code.ErrBusinessCode, "查询失败: %v", err)
	}
	return &out, nil
}

// resolveHistoryRealQueryMonths 由 StartTime/EndTime 枚举覆盖的月份子表后缀列表（升序）。
//
//   - 都不传：报错（分表后没有"全表"概念，也无子表注册清单，无法全量扫描）；
//   - 只传一端：另一端用该端点日期兜底（查单点即该日所在月）；
//   - EndTime 早于 StartTime：报错。
func resolveHistoryRealQueryMonths(dto api.HistoryRealDataQueryDTO) ([]string, error) {
	if dto.StartTime == "" && dto.EndTime == "" {
		return nil, errors.WithCode(code.ErrBusinessCode, "请传入 startTime/endTime 时间范围（按记录时间过滤，YYYY-MM-DD 或完整日期时间均可）")
	}
	startStr := dto.StartTime
	if startStr == "" {
		startStr = dto.EndTime
	}
	endStr := dto.EndTime
	if endStr == "" {
		endStr = startStr
	}
	tStart, _, err := utils.ParseTimeString(startStr)
	if err != nil {
		return nil, errors.WithCode(code.ErrBusinessCode, "startTime格式无法解析: %s", startStr)
	}
	tEnd, _, err := utils.ParseTimeString(endStr)
	if err != nil {
		return nil, errors.WithCode(code.ErrBusinessCode, "endTime格式无法解析: %s", endStr)
	}
	if tEnd.Before(tStart) {
		return nil, errors.WithCode(code.ErrBusinessCode, "endTime不能早于startTime")
	}

	startMonth := tStart.Format(historyrealdata.HistoryRealDataSubTableMonthLayout)
	endMonth := tEnd.Format(historyrealdata.HistoryRealDataSubTableMonthLayout)
	return enumerateHistoryRealMonths(startMonth, endMonth), nil
}

// enumerateHistoryRealMonths 由两个 YYYYMM 枚举闭区间月份列表（升序）。
func enumerateHistoryRealMonths(start, end string) []string {
	s, err := time.Parse(historyrealdata.HistoryRealDataSubTableMonthLayout, start)
	if err != nil {
		return []string{start}
	}
	e, err := time.Parse(historyrealdata.HistoryRealDataSubTableMonthLayout, end)
	if err != nil {
		return []string{start}
	}
	if e.Before(s) {
		return []string{start}
	}
	out := make([]string, 0, 12)
	for cur := s; !cur.After(e); cur = cur.AddDate(0, 1, 0) {
		out = append(out, cur.Format(historyrealdata.HistoryRealDataSubTableMonthLayout))
	}
	return out
}

// buildWhere 按查询 DTO 构建过滤条件子句（不含分页与排序；分表路由由调用方负责）。
// 时间范围按秒级时间戳过滤（record_time_stamp 与 record_time 严格同步）。
func (h historyRealDataService) buildWhere(dto api.HistoryRealDataQueryDTO) (string, []interface{}, error) {
	var conds []string
	var args []interface{}
	if dto.RadioAreaMrid != "" {
		conds = append(conds, "radio_area_mrid = ?")
		args = append(args, dto.RadioAreaMrid)
	}
	if dto.Mrid != "" {
		conds = append(conds, "mrid = ?")
		args = append(args, dto.Mrid)
	}
	if dto.ModelType != "" {
		conds = append(conds, "model_type = ?")
		args = append(args, dto.ModelType)
	}
	if dto.MonitorMrid != "" {
		conds = append(conds, "monitor_mrid = ?")
		args = append(args, dto.MonitorMrid)
	}
	if dto.StartTime != "" {
		t, _, err := utils.ParseTimeString(dto.StartTime)
		if err != nil {
			return "", nil, errors.WithCode(code.ErrBusinessCode, "startTime格式无法解析: %s", dto.StartTime)
		}
		conds = append(conds, "record_time_stamp >= ?")
		args = append(args, t.Unix())
	}
	if dto.EndTime != "" {
		t, _, err := utils.ParseTimeString(dto.EndTime)
		if err != nil {
			return "", nil, errors.WithCode(code.ErrBusinessCode, "endTime格式无法解析: %s", dto.EndTime)
		}
		conds = append(conds, "record_time_stamp < ?")
		args = append(args, t.Unix())
	}
	if len(conds) == 0 {
		return "", nil, nil
	}
	return strings.Join(conds, " AND "), args, nil
}

// applyWhere 应用过滤子句（空条件时跳过，避免空 Where 干扰 GORM Statement）。
func (h historyRealDataService) applyWhere(q *gorm.DB, whereSQL string, whereArgs []interface{}) *gorm.DB {
	if whereSQL == "" {
		return q
	}
	return q.Where(whereSQL, whereArgs...)
}

// List 按时间范围查询历史实时数据列表，跨月合并所有命中的子表（不分页）。
//
// 行为（与 ForecastDataService.List 同模式）：
//   - 按 StartTime/EndTime 枚举覆盖的 history_real_data_YYYYMM 子表；
//   - 在每个子表上应用相同条件，结果合并返回；
//   - 按 record_time asc 排序：月份升序枚举 + 月内 asc，跨月天然有序
//     （record_time 精确到秒，不会跨月重复）；
//   - 不分页：数据量过大时请在调用方做时间范围收敛。
func (h historyRealDataService) List(context *gin.Context, dto api.HistoryRealDataQueryDTO) ([]*historyrealdata.HistoryRealData, error) {
	months, err := resolveHistoryRealQueryMonths(dto)
	if err != nil {
		return nil, err
	}
	whereSQL, whereArgs, err := h.buildWhere(dto)
	if err != nil {
		return nil, err
	}

	var out []*historyrealdata.HistoryRealData
	for _, m := range months {
		var sub []*historyrealdata.HistoryRealData
		// 每月从连接池全链重新构建，避免 GORM Statement 复用导致条件累积。
		q := h.applyWhere(h.srv.Store().GetGORMDB().WithContext(context).
			Table(historyrealdata.TableNameByMonth(m)), whereSQL, whereArgs)
		if err := q.Order("record_time asc").Find(&sub).Error; err != nil {
			return nil, errors.WithCode(code.ErrBusinessCode, "查询 %s 失败: %w", m, err)
		}
		out = append(out, sub...)
	}
	return out, nil
}

// Page 分页查询；Page/Rows 为空或非法时按 1/20 兜底（与 WeatherDataService.Page 一致）。
//
// 跨月分页（无页内排序键溢出问题，两阶段足够）：
//  1. 先对每个月份子表 COUNT 求和得 total；
//  2. 再按月升序消费 offset/limit：当月剩余不足以抵扣 skip 时跳过整月，
//     否则当月 LIMIT 取够后溢出到下一个月继续，直到取满 rows 或月表耗尽。
func (h historyRealDataService) Page(context *gin.Context, dto api.HistoryRealDataQueryDTO) ([]*historyrealdata.HistoryRealData, int64, error) {
	page, rows := int64(1), int64(20)
	if dto.Page != nil && *dto.Page > 0 {
		page = *dto.Page
	}
	if dto.Rows != nil && *dto.Rows > 0 {
		rows = *dto.Rows
	}

	months, err := resolveHistoryRealQueryMonths(dto)
	if err != nil {
		return nil, 0, err
	}
	whereSQL, whereArgs, err := h.buildWhere(dto)
	if err != nil {
		return nil, 0, err
	}
	// 1) 跨月 COUNT 求和（每月从连接池全链重新构建，避免 Statement 复用污染）。
	monthCounts := make([]int64, len(months))
	var total int64
	for i, m := range months {
		q := h.applyWhere(h.srv.Store().GetGORMDB().WithContext(context).
			Table(historyrealdata.TableNameByMonth(m)), whereSQL, whereArgs)
		if err := q.Count(&monthCounts[i]).Error; err != nil {
			return nil, 0, errors.WithCode(code.ErrBusinessCode, "查询 %s 失败: %w", m, err)
		}
		total += monthCounts[i]
	}

	// 2) 按月升序消费 offset/limit（复用第 1 步各月计数，不再重复 COUNT）。
	var out []*historyrealdata.HistoryRealData
	skip := (page - 1) * rows
	need := rows
	for i, m := range months {
		if need <= 0 {
			break
		}
		if skip >= monthCounts[i] { // 整月被 offset 覆盖，跳到下一个月。
			skip -= monthCounts[i]
			continue
		}
		dq := h.applyWhere(h.srv.Store().GetGORMDB().WithContext(context).
			Table(historyrealdata.TableNameByMonth(m)), whereSQL, whereArgs).
			Order("record_time asc").
			Offset(int(skip)).
			Limit(int(need))
		var sub []*historyrealdata.HistoryRealData
		if err := dq.Find(&sub).Error; err != nil {
			return nil, 0, errors.WithCode(code.ErrBusinessCode, "查询 %s 失败: %w", m, err)
		}
		out = append(out, sub...)
		need -= int64(len(sub))
		skip = 0
	}
	return out, total, nil
}

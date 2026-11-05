package database

import (
	"context"
	"errors"
	"fmt"
	"time"

	"git.utapp.cn/das-go/internal/das-config-server/api/history"
	thistoryoperate "git.utapp.cn/das-go/internal/das-config-server/model/das-yfk/t_history_operate"
	"git.utapp.cn/das-go/internal/das-config-server/store"
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type historyOperateRepository struct {
	db *gorm.DB
}

func NewHistoryOperateRepository(ds *datastore) store.HistoryOperateRepository {
	return &historyOperateRepository{
		db: ds.db,
	}
}

// GetById 根据ID获取遥控历史记录
func (r *historyOperateRepository) GetById(c *gin.Context, id int64) (*thistoryoperate.THistoryOperate, error) {
	var historyOperate thistoryoperate.THistoryOperate
	err := r.db.WithContext(c).Where("id = ?", id).First(&historyOperate).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}
	return &historyOperate, nil
}

// SaveOrUpdate 保存或更新遥控历史记录
func (r *historyOperateRepository) SaveOrUpdate(c *gin.Context, historyOperate *thistoryoperate.THistoryOperate) (bool, error) {
	var existing thistoryoperate.THistoryOperate
	result := r.db.WithContext(c).Where("id = ?", historyOperate.Id).First(&existing)

	// 如果记录不存在，则创建新记录
	if errors.Is(result.Error, gorm.ErrRecordNotFound) {
		err := r.db.WithContext(c).Create(historyOperate).Error
		if err != nil {
			return false, err
		}
		return true, nil
	} else if result.Error != nil {
		// 其他错误情况
		return false, result.Error
	}

	// 如果记录存在，则更新记录
	err := r.db.WithContext(c).Model(&existing).Updates(historyOperate).Error
	if err != nil {
		return false, err
	}
	return true, nil
}

// SaveBatch 批量保存遥控历史记录
func (r *historyOperateRepository) SaveBatch(c *gin.Context, historyOperates []*thistoryoperate.THistoryOperate) (bool, error) {
	if len(historyOperates) == 0 {
		return true, nil
	}

	err := r.db.WithContext(c).CreateInBatches(historyOperates, 100).Error
	if err != nil {
		return false, err
	}
	return true, nil
}

// PageByCondition 按条件分页查询历史操作记录（SOE 统一历史全量预取用）。
//
// 与 GetHisOperateData（普通分页查询）的关键差异：
//   - 时间过滤用 parseSOETimeMs 精确到**秒**，而不是 utils.DateToDayTimestamp 的整天对齐。
//     Java 版用 Timestamp.valueOf(beginTime).getTime()，语义精确到秒；
//     若沿用整天对齐，会把查询窗口放大到整天，导致 SOE 预取打满上限。
//   - 返回 total 供上层监控截断使用。
func (r *historyOperateRepository) PageByCondition(
	ctx *gin.Context,
	dto history.OperationHistoryDTO,
) ([]*thistoryoperate.THistoryOperate, int64, error) {
	query := r.db.WithContext(ctx).Model(&thistoryoperate.THistoryOperate{})

	// 时间范围（精确到秒，与 Java Timestamp.valueOf 对齐）
	if beginMs, ok := parseSOETimeMs(dto.BeginTime); ok {
		query = query.Where(thistoryoperate.ColTime+" >= ?", beginMs)
	}
	if endMs, ok := parseSOETimeMs(dto.EndTime); ok {
		query = query.Where(thistoryoperate.ColTime+" <= ?", endMs)
	}

	// 维度过滤（空值不过滤，与 Java StringUtils.isNotBlank 语义一致）
	if dto.EquipmentMrids != "" {
		query = query.Where(thistoryoperate.ColEquipmentMrid+" = ?", dto.EquipmentMrids)
	}
	if dto.SubregionMrid != "" {
		query = query.Where(thistoryoperate.ColSubregionMrid+" = ?", dto.SubregionMrid)
	}
	if dto.FeederMrid != "" {
		query = query.Where(thistoryoperate.ColFeederMrid+" = ?", dto.FeederMrid)
	}
	if dto.StationMrid != "" {
		query = query.Where(thistoryoperate.ColStationMrid+" = ?", dto.StationMrid)
	}

	var total int64
	if err := query.Count(&total).Error; err != nil {
		return nil, 0, fmt.Errorf("PageByCondition count 失败: %w", err)
	}

	page := int64(1)
	rows := int64(10)
	if dto.Page != nil && *dto.Page > 0 {
		page = *dto.Page
	}
	if dto.Rows != nil && *dto.Rows > 0 {
		rows = *dto.Rows
	}

	var records []*thistoryoperate.THistoryOperate
	if err := query.
		Order(thistoryoperate.ColTime + " desc").
		Limit(int(rows)).
		Offset(int((page - 1) * rows)).
		Find(&records).Error; err != nil {
		return nil, 0, fmt.Errorf("PageByCondition find 失败: %w", err)
	}
	return records, total, nil
}

// parseSOETimeMs 解析 "yyyy-MM-dd HH:mm:ss" 为毫秒时间戳。
// 空串或格式非法时返回 ok=false（调用方据此**不过滤该维度**，与 Java 的
// StringUtils.isNotBlank 保护语义一致）。
func parseSOETimeMs(v string) (int64, bool) {
	if v == "" {
		return 0, false
	}
	t, err := time.ParseInLocation("2006-01-02 15:04:05", v, time.Local)
	if err != nil {
		return 0, false
	}
	return t.UnixMilli(), true
}

// GetByCondition 根据条件查询历史操作记录
func (r *historyOperateRepository) GetByCondition(
	ctx *gin.Context,
	req *history.OperationReqDTO,
) ([]*thistoryoperate.THistoryOperate, error) {
	// 1. 构建查询
	query := r.db.WithContext(ctx).Model(&thistoryoperate.THistoryOperate{})

	// 2. 动态添加条件
	if req.DeviceId != nil && *req.DeviceId != "" {
		query = query.Where("equipment_mrid = ?", *req.DeviceId)
	}

	if req.Uuid != nil && *req.Uuid != "" {
		query = query.Where("task_id = ?", *req.Uuid)
	}

	// 3. 执行查询
	var records []*thistoryoperate.THistoryOperate
	err := query.Find(&records).Error

	return records, err
}

// DeleteByTimeRange 根据时间范围删除历史操作记录
func (r *historyOperateRepository) DeleteByTimeRange(ctx context.Context, beginTime, endTime int64) (int64, error) {
	var count int64
	err := r.db.WithContext(ctx).Model(&thistoryoperate.THistoryOperate{}).
		Where("time >= ? AND time <= ?", beginTime, endTime).
		Count(&count).Error

	if err != nil {
		return 0, err
	}

	if count > 0 {
		err = r.db.WithContext(ctx).
			Where("time >= ? AND time <= ?", beginTime, endTime).
			Delete(&thistoryoperate.THistoryOperate{}).Error

		if err != nil {
			return 0, err
		}
	}

	return count, nil
}

// CountByTimeRange 根据时间范围统计历史操作记录数量
func (r *historyOperateRepository) CountByTimeRange(ctx context.Context, beginTime, endTime int64) (int64, error) {
	var count int64
	err := r.db.WithContext(ctx).Model(&thistoryoperate.THistoryOperate{}).
		Where("time >= ? AND time <= ?", beginTime, endTime).
		Count(&count).Error

	return count, err
}

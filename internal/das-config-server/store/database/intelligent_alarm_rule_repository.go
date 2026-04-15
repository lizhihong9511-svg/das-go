package database

import (
	"fmt"

	"git.utapp.cn/das-go/internal/das-config-server/model/das-yfk/t_intelligent_alarm_rule"
	"git.utapp.cn/das-go/internal/das-config-server/store"
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/gormutil"
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type intelligentAlarmRuleRepository struct {
	db *gorm.DB
}

func NewIntelligentAlarmRuleRepository(ds *datastore) store.IntelligentAlarmRuleRepository {
	return &intelligentAlarmRuleRepository{
		db: ds.db,
	}
}

// Page 分页查询智能告警规则
func (r *intelligentAlarmRuleRepository) Page(c *gin.Context, page, rows int64) ([]*t_intelligent_alarm_rule.TIntelligentAlarmRule, int64, error) {
	var total int64
	query := r.db.WithContext(c).Model(&t_intelligent_alarm_rule.TIntelligentAlarmRule{})

	// 获取总数
	if err := query.Count(&total).Error; err != nil {
		return nil, 0, fmt.Errorf("查询总数失败: %w", err)
	}

	// 分页查询数据
	var records []*t_intelligent_alarm_rule.TIntelligentAlarmRule
	pagePtr := page
	rowsPtr := rows
	pageConf := gormutil.GetLimitAndOffset(&pagePtr, &rowsPtr)
	if err := query.
		Limit(pageConf.Limit).
		Offset(pageConf.Offset).
		Order("id desc").
		Find(&records).Error; err != nil {
		return nil, 0, fmt.Errorf("查询数据失败: %w", err)
	}

	return records, total, nil
}

// GetByID 根据ID查询规则
func (r *intelligentAlarmRuleRepository) GetByID(c *gin.Context, id string) (*t_intelligent_alarm_rule.TIntelligentAlarmRule, error) {
	var rule t_intelligent_alarm_rule.TIntelligentAlarmRule
	if err := r.db.WithContext(c).Where("id = ?", id).First(&rule).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, nil
		}
		return nil, fmt.Errorf("查询规则失败: %w", err)
	}
	return &rule, nil
}

// ListByAlarmTypeAndDeviceType 根据告警类型和设备类型查询规则列表
func (r *intelligentAlarmRuleRepository) ListByAlarmTypeAndDeviceType(c *gin.Context, alarmType string, deviceType int) ([]*t_intelligent_alarm_rule.TIntelligentAlarmRule, error) {
	var rules []*t_intelligent_alarm_rule.TIntelligentAlarmRule
	if err := r.db.WithContext(c).
		Where("related_point_alarm_type = ? AND related_device_type = ?", alarmType, deviceType).
		Find(&rules).Error; err != nil {
		return nil, fmt.Errorf("查询规则列表失败: %w", err)
	}
	return rules, nil
}

// Create 创建规则
func (r *intelligentAlarmRuleRepository) Create(c *gin.Context, rule *t_intelligent_alarm_rule.TIntelligentAlarmRule) error {
	// 达梦数据库自增列处理：排除ID字段，让数据库自动生成
	if err := r.db.WithContext(c).Omit("id").Create(rule).Error; err != nil {
		return fmt.Errorf("创建规则失败: %w", err)
	}
	return nil
}

// Update 更新规则
func (r *intelligentAlarmRuleRepository) Update(c *gin.Context, rule *t_intelligent_alarm_rule.TIntelligentAlarmRule) error {
	if err := r.db.WithContext(c).Save(rule).Error; err != nil {
		return fmt.Errorf("更新规则失败: %w", err)
	}
	return nil
}

// SaveOrUpdate 保存或更新规则
func (r *intelligentAlarmRuleRepository) SaveOrUpdate(c *gin.Context, rule *t_intelligent_alarm_rule.TIntelligentAlarmRule) error {
	if err := r.db.WithContext(c).Save(rule).Error; err != nil {
		return fmt.Errorf("保存或更新规则失败: %w", err)
	}
	return nil
}

// Delete 删除规则
func (r *intelligentAlarmRuleRepository) Delete(c *gin.Context, id string) error {
	if err := r.db.WithContext(c).Where("id = ?", id).Delete(&t_intelligent_alarm_rule.TIntelligentAlarmRule{}).Error; err != nil {
		return fmt.Errorf("删除规则失败: %w", err)
	}
	return nil
}

// BatchDelete 批量删除规则
func (r *intelligentAlarmRuleRepository) BatchDelete(c *gin.Context, ids []string) error {
	if len(ids) == 0 {
		return nil
	}
	if err := r.db.WithContext(c).Where("id IN ?", ids).Delete(&t_intelligent_alarm_rule.TIntelligentAlarmRule{}).Error; err != nil {
		return fmt.Errorf("批量删除规则失败: %w", err)
	}
	return nil
}

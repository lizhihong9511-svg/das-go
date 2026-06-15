package database

import (
	"git.utapp.cn/das-go/internal/das-fault-server/api"
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/log"
	"go.uber.org/zap"
	"gorm.io/gorm"
)

/**
 * @author wangshuo1
 * @time 2026/6/11 14:28
 * @desc
 * @version 1.0
 */

type LoadStatisticsRepository struct {
	db *gorm.DB
}

// NewLoadStatisticsRepository 创建实例
func NewLoadStatisticsRepository(ds *datastore) *LoadStatisticsRepository {
	return &LoadStatisticsRepository{
		db: ds.db,
	}
}

// SelectLatestValuesByEquipmentMridsAndTime 查询指定设备列表在当前时刻的最新负荷统计值
func (r *LoadStatisticsRepository) SelectLatestValuesByEquipmentMridsAndTime(equipmentMrids []string, currentTime string) ([]*api.LoadStatistics, error) {
	if len(equipmentMrids) == 0 {
		return []*api.LoadStatistics{}, nil
	}

	var records []*api.LoadStatistics
	err := r.db.Where("time = ? AND mrid IN ?", currentTime, equipmentMrids).Find(&records).Error
	if err != nil {
		log.Error("查询指定设备最新负荷统计值失败", zap.Error(err), zap.String("currentTime", currentTime), zap.Int("mridsCount", len(equipmentMrids)))
		return nil, err
	}
	return records, nil
}

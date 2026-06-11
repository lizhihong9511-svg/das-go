package database

/**
* @author yangzhao
* @version 1.0
* Create by 2026/5/25 15:07
* @description:  故障模拟产生的故障记录
 */

import (
	"context"

	"git.utapp.cn/das-go/internal/das-fault-server/api"
	"gorm.io/gorm"
)

type FaultSimulationRecordRepository struct {
	db *gorm.DB
}

func NewFaultSimulationRecordRepository(ds *datastore) *FaultSimulationRecordRepository {
	return &FaultSimulationRecordRepository{db: ds.db}
}

func (r *FaultSimulationRecordRepository) ListByGraphId(ctx context.Context, graphId string) ([]*api.FaultSimulationRecord, error) {
	var list []*api.FaultSimulationRecord
	err := r.db.WithContext(ctx).Where("graph_id = ?", graphId).Find(&list).Error
	if err != nil {
		return nil, err
	}
	return list, nil
}

func (r *FaultSimulationRecordRepository) SaveBatch(ctx context.Context, records []*api.FaultSimulationRecord) error {
	if len(records) == 0 {
		return nil
	}
	return r.db.WithContext(ctx).CreateInBatches(records, 100).Error
}

func (r *FaultSimulationRecordRepository) GetByFaultId(ctx context.Context, faultId string) (*api.FaultSimulationRecord, error) {
	var record api.FaultSimulationRecord
	err := r.db.WithContext(ctx).Where("fault_id = ?", faultId).First(&record).Error
	if err != nil {
		return nil, err
	}
	return &record, nil
}

func (r *FaultSimulationRecordRepository) Update(ctx context.Context, record *api.FaultSimulationRecord) error {
	return r.db.WithContext(ctx).Save(record).Error
}

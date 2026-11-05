package database

/**
* @author wangshuo1
* @version 1.0
* @description: 断面记录/断面数据/遥测遥信/挂牌/遥控封锁 仓储实现
 */

import (
	"context"

	"git.utapp.cn/das-go/internal/das-fault-server/api"
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/errors"
	"gorm.io/gorm"
)

// SectionRecordRepositoryImpl 断面记录表仓储
type SectionRecordRepositoryImpl struct {
	db *gorm.DB
}

func NewSectionRecordRepository(ds *datastore) *SectionRecordRepositoryImpl {
	return &SectionRecordRepositoryImpl{db: ds.db}
}

func (r *SectionRecordRepositoryImpl) Save(ctx context.Context, record *api.SectionRecord) error {
	return r.db.WithContext(ctx).Create(record).Error
}

func (r *SectionRecordRepositoryImpl) UpdateDataType(ctx context.Context, sectionId, dataType string) error {
	return r.db.WithContext(ctx).Model(&api.SectionRecord{}).
		Where("section_id = ?", sectionId).
		Update("data_type", dataType).Error
}

func (r *SectionRecordRepositoryImpl) GetBySectionId(ctx context.Context, sectionId string) (*api.SectionRecord, error) {
	var record api.SectionRecord
	err := r.db.WithContext(ctx).Where("section_id = ?", sectionId).First(&record).Error
	if err != nil {
		return nil, err
	}
	return &record, nil
}

func (r *SectionRecordRepositoryImpl) DeleteBySectionId(ctx context.Context, sectionId string) error {
	return r.db.WithContext(ctx).
		Where("section_id = ?", sectionId).
		Delete(&api.SectionRecord{}).Error
}

// SectionDataRepositoryImpl 断面数据记录表仓储
type SectionDataRepositoryImpl struct {
	db *gorm.DB
}

func NewSectionDataRepository(ds *datastore) *SectionDataRepositoryImpl {
	return &SectionDataRepositoryImpl{db: ds.db}
}

func (r *SectionDataRepositoryImpl) SaveBatch(ctx context.Context, dataList []*api.SectionData) error {
	if len(dataList) == 0 {
		return nil
	}
	return r.db.WithContext(ctx).CreateInBatches(dataList, 100).Error
}

func (r *SectionDataRepositoryImpl) UpdateOperationBySectionId(ctx context.Context, sectionId, operation string) error {
	return r.db.WithContext(ctx).Model(&api.SectionData{}).
		Where("section_id = ?", sectionId).
		Update("operation", operation).Error
}

func (r *SectionDataRepositoryImpl) GetOperationBySectionId(ctx context.Context, sectionId, dataType string) (string, error) {
	var record api.SectionData
	err := r.db.WithContext(ctx).
		Select("operation").
		Where("section_id = ? AND data_type = ?", sectionId, dataType).
		First(&record).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return "", nil
		}
		return "", err
	}
	return record.Operation, nil
}

func (r *SectionDataRepositoryImpl) DeleteBySectionId(ctx context.Context, sectionId string) error {
	return r.db.WithContext(ctx).
		Where("section_id = ?", sectionId).
		Delete(&api.SectionData{}).Error
}

// SectionYcDataRepositoryImpl 断面遥测数据表仓储
type SectionYcDataRepositoryImpl struct {
	db *gorm.DB
}

func NewSectionYcDataRepository(ds *datastore) *SectionYcDataRepositoryImpl {
	return &SectionYcDataRepositoryImpl{db: ds.db}
}

func (r *SectionYcDataRepositoryImpl) SaveBatch(ctx context.Context, dataList []*api.SectionYcData) error {
	if len(dataList) == 0 {
		return nil
	}
	return r.db.WithContext(ctx).CreateInBatches(dataList, 100).Error
}

func (r *SectionYcDataRepositoryImpl) GetBySectionId(ctx context.Context, sectionId string) ([]*api.SectionYcData, error) {
	var list []*api.SectionYcData
	err := r.db.WithContext(ctx).
		Where("section_id = ?", sectionId).
		Find(&list).Error
	return list, err
}

func (r *SectionYcDataRepositoryImpl) DeleteBySectionId(ctx context.Context, sectionId string) error {
	return r.db.WithContext(ctx).
		Where("section_id = ?", sectionId).
		Delete(&api.SectionYcData{}).Error
}

// SectionYxDataRepositoryImpl 断面遥信数据表仓储
type SectionYxDataRepositoryImpl struct {
	db *gorm.DB
}

func NewSectionYxDataRepository(ds *datastore) *SectionYxDataRepositoryImpl {
	return &SectionYxDataRepositoryImpl{db: ds.db}
}

func (r *SectionYxDataRepositoryImpl) SaveBatch(ctx context.Context, dataList []*api.SectionYxData) error {
	if len(dataList) == 0 {
		return nil
	}
	return r.db.WithContext(ctx).CreateInBatches(dataList, 100).Error
}

func (r *SectionYxDataRepositoryImpl) GetSwitchPosBySectionId(ctx context.Context, sectionId string) ([]*api.SectionYxData, error) {
	var list []*api.SectionYxData
	err := r.db.WithContext(ctx).
		Select("mrid", "value").
		Where("section_id = ? AND mrid LIKE ?", sectionId, "%:SwitchPos%").
		Find(&list).Error
	return list, err
}

func (r *SectionYxDataRepositoryImpl) DeleteBySectionId(ctx context.Context, sectionId string) error {
	return r.db.WithContext(ctx).
		Where("section_id = ?", sectionId).
		Delete(&api.SectionYxData{}).Error
}

// SectionDeviceHangTagRepositoryImpl 断面挂牌数据表仓储
type SectionDeviceHangTagRepositoryImpl struct {
	db *gorm.DB
}

func NewSectionDeviceHangTagRepository(ds *datastore) *SectionDeviceHangTagRepositoryImpl {
	return &SectionDeviceHangTagRepositoryImpl{db: ds.db}
}

func (r *SectionDeviceHangTagRepositoryImpl) SaveBatch(ctx context.Context, tagList []*api.SectionDeviceHangTag) error {
	if len(tagList) == 0 {
		return nil
	}
	return r.db.WithContext(ctx).CreateInBatches(tagList, 100).Error
}

func (r *SectionDeviceHangTagRepositoryImpl) DeleteBySectionId(ctx context.Context, sectionId string) error {
	return r.db.WithContext(ctx).
		Where("section_id = ?", sectionId).
		Delete(&api.SectionDeviceHangTag{}).Error
}

// SectionRemoteCtlRepositoryImpl 断面遥控封锁记录表仓储
type SectionRemoteCtlRepositoryImpl struct {
	db *gorm.DB
}

func NewSectionRemoteCtlRepository(ds *datastore) *SectionRemoteCtlRepositoryImpl {
	return &SectionRemoteCtlRepositoryImpl{db: ds.db}
}

func (r *SectionRemoteCtlRepositoryImpl) SaveBatch(ctx context.Context, ctlList []*api.SectionRemoteCtl) error {
	if len(ctlList) == 0 {
		return nil
	}
	return r.db.WithContext(ctx).CreateInBatches(ctlList, 100).Error
}

func (r *SectionRemoteCtlRepositoryImpl) DeleteBySectionId(ctx context.Context, sectionId string) error {
	return r.db.WithContext(ctx).
		Where("section_id = ?", sectionId).
		Delete(&api.SectionRemoteCtl{}).Error
}

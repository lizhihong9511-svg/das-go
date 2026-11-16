package database

/**
* @author wangshuo1
* @version 1.0
* @description: 断面记录/断面数据/遥测遥信/挂牌/遥控封锁 仓储实现
 */

import (
	"context"
	"strings"
	"time"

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

// ListByCondition 按条件查询断面遥信数据（对齐Java SectionYxDataServiceImpl.buildQueryWrapper）
func (r *SectionYxDataRepositoryImpl) ListByCondition(ctx context.Context, dto *api.SectionYxDataDTO) ([]*api.SectionYxData, error) {
	db, err := applySectionYxQueryCondition(r.db.WithContext(ctx), dto)
	if err != nil {
		return nil, err
	}
	var list []*api.SectionYxData
	if err := db.Find(&list).Error; err != nil {
		return nil, err
	}
	return list, nil
}

// UpdateValueAndQuality 按断面id+测点mrid更新遥信值/质量码（仅更新非nil字段，对齐Java LambdaUpdateWrapper）
func (r *SectionYxDataRepositoryImpl) UpdateValueAndQuality(ctx context.Context, sectionId, mrid string, value *float64, qualityCode *string) (bool, error) {
	updates := make(map[string]interface{})
	if value != nil {
		updates["value"] = *value
	}
	if qualityCode != nil {
		updates["quality_code"] = *qualityCode
	}
	if len(updates) == 0 {
		return false, nil
	}
	result := r.db.WithContext(ctx).Model(&api.SectionYxData{}).
		Where("section_id = ? AND mrid = ?", sectionId, mrid).
		Updates(updates)
	if result.Error != nil {
		return false, result.Error
	}
	// 对齐Java this.update返回值：影响行数>=1为true
	return result.RowsAffected > 0, nil
}

// applySectionYxQueryCondition 构建遥信断面查询条件（对齐Java buildQueryWrapper：
// equipmentId模糊匹配mrid、equipmentName/mridName模糊匹配、sectionId/mrid精确匹配、时间范围按time_str）
func applySectionYxQueryCondition(db *gorm.DB, dto *api.SectionYxDataDTO) (*gorm.DB, error) {
	if strings.TrimSpace(dto.EquipmentId) != "" {
		db = db.Where("mrid LIKE ?", "%"+dto.EquipmentId+"%")
	}
	if strings.TrimSpace(dto.EquipmentName) != "" {
		db = db.Where("equipment_name LIKE ?", "%"+dto.EquipmentName+"%")
	}
	if strings.TrimSpace(dto.MridName) != "" {
		db = db.Where("mrid_name LIKE ?", "%"+dto.MridName+"%")
	}
	if strings.TrimSpace(dto.SectionId) != "" {
		db = db.Where("section_id = ?", dto.SectionId)
	}
	if strings.TrimSpace(dto.Mrid) != "" {
		db = db.Where("mrid = ?", dto.Mrid)
	}
	if strings.TrimSpace(dto.BeginTime) != "" {
		beginTime, err := time.ParseInLocation("2006-01-02 15:04:05", dto.BeginTime, time.Local)
		if err != nil {
			return nil, err
		}
		db = db.Where("time_str >= ?", beginTime)
	}
	if strings.TrimSpace(dto.EndTime) != "" {
		endTime, err := time.ParseInLocation("2006-01-02 15:04:05", dto.EndTime, time.Local)
		if err != nil {
			return nil, err
		}
		db = db.Where("time_str <= ?", endTime)
	}
	return db, nil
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

// GetBySectionIdAndEquipmentMrid 按断面id+设备mrid查询挂牌数据（对齐Java getSectionDeviceHangTagList查询条件）
func (r *SectionDeviceHangTagRepositoryImpl) GetBySectionIdAndEquipmentMrid(ctx context.Context, sectionId, equipmentMrid string) ([]*api.SectionDeviceHangTag, error) {
	var list []*api.SectionDeviceHangTag
	err := r.db.WithContext(ctx).
		Where("section_id = ? AND equipment_mrid = ?", sectionId, equipmentMrid).
		Find(&list).Error
	return list, err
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

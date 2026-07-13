package database

import (
	"git.utapp.cn/das-go/internal/das-config-server/api/scada_api"
	"git.utapp.cn/das-go/internal/das-config-server/model/das-yfk/tscadaset"
	"git.utapp.cn/das-go/internal/das-config-server/model/das-yfk/tscadayc"
	"git.utapp.cn/das-go/internal/das-config-server/model/das-yfk/tscadayk"
	"git.utapp.cn/das-go/internal/das-config-server/store"
	"git.utapp.cn/das-go/internal/pkg/code"
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/errors"
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type scadaYcRepository struct {
	db *gorm.DB
}

func NewScadaYcRepository(ds *datastore) store.ScadaYcRepository {
	return &scadaYcRepository{
		db: ds.db,
	}
}

func (r *scadaYcRepository) UpdatePointStation(c *gin.Context, mrid string, station string) (bool, error) {
	res := r.db.WithContext(c).Model(&tscadayc.TScadaYc{}).Where("equipment_mrid = ?", mrid).Update("station_mrid", station)
	if res.Error != nil {
		return false, res.Error
	}
	return true, nil
}

func (r *scadaYcRepository) Add(c *gin.Context, yc tscadayc.TScadaYc) (bool, error) {
	var count int64
	if err := r.db.WithContext(c).Model(&tscadayc.TScadaYc{}).Where("mrid = ?", yc.Mrid).Count(&count).Error; err != nil {
		return false, err
	}
	if count > 0 {
		return false, errors.WithCode(code.ErrBusinessCode, "mrid重复！")
	}
	if err := r.db.WithContext(c).Create(&yc).Error; err != nil {
		return false, err
	}
	return true, nil
}

func (r *scadaYcRepository) Update(c *gin.Context, yc tscadayc.TScadaYc) (bool, error) {
	res := r.db.WithContext(c).Model(&tscadayc.TScadaYc{}).Where("mrid = ?", yc.Mrid).Updates(yc)
	if res.Error != nil {
		return false, res.Error
	}
	return true, nil
}

func (r *scadaYcRepository) UpdateByMrids(c *gin.Context, ycdto scada_api.BatchUpdateYCDTO) (bool, error) {
	if len(ycdto.MridList) == 0 || ycdto.Yc == nil || ycdto.BatchUpdateMarkYCDTO == nil {
		return false, errors.WithCode(code.ErrBusinessCode, "参数不完整")
	}
	yc := ycdto.Yc
	mark := ycdto.BatchUpdateMarkYCDTO

	// 开始构建 GORM 更新
	db := r.db.WithContext(c).Table("t_scada_yc").Where("mrid IN (?)", ycdto.MridList)

	// 动态 eq 条件
	if ycdto.StationMrid != "" {
		db = db.Where("station_mrid = ?", ycdto.StationMrid)
	}

	// 用于判断是否有需要更新的字段
	hasUpdate := false

	// 动态 set （根据 mark 标记）
	if mark.MarkPrefix {
		db = db.Update("prefix", yc.Prefix)
		hasUpdate = true
	}
	if mark.MarkStationMrid {
		db = db.Update("station_mrid", yc.StationMrid)
		hasUpdate = true
	}
	if mark.MarkEquipmentMrid {
		db = db.Update("equipment_mrid", yc.EquipmentMrid)
		hasUpdate = true
	}
	if mark.MarkType {
		db = db.Update("type", yc.Type)
		hasUpdate = true
	}
	if mark.MarkManualFlag {
		db = db.Update("manual_flag", yc.ManualFlag)
		hasUpdate = true
	}
	if mark.MarkControlFlag {
		db = db.Update("control_flag", yc.ControlFlag)
		hasUpdate = true
	}
	if mark.MarkAccuracy {
		db = db.Update("accuracy", yc.Accuracy)
		hasUpdate = true
	}
	if mark.MarkMaxEnginerrunit {
		db = db.Update("max_enginerrunit", yc.MaxEnginerrunit)
		hasUpdate = true
	}
	if mark.MarkMinEngineerunit {
		db = db.Update("min_engineerunit", yc.MinEngineerunit)
		hasUpdate = true
	}
	if mark.MarkStatisticsFlag {
		db = db.Update("statistics_flag", yc.StatisticsFlag)
		hasUpdate = true
	}
	if mark.MarkModulus {
		db = db.Update("modulus", yc.Modulus)
		hasUpdate = true
	}
	if mark.MarkSavePeriod {
		db = db.Update("save_period", yc.SavePeriod)
		hasUpdate = true
	}
	if mark.MarkUnit {
		db = db.Update("unit", yc.Unit)
		hasUpdate = true
	}

	// 没有需要更新的字段，直接返回（等价Java判空）
	if !hasUpdate {
		return true, nil
	}

	// 执行更新
	result := db.UpdateColumns(nil) // 这里必须用 Updates 才会批量生效
	if result.Error != nil {
		return false, result.Error
	}

	return true, nil
}

func (r *scadaYcRepository) Delete(c *gin.Context, mrid string) (bool, error) {
	var count int64
	if err := r.db.WithContext(c).Model(&tscadayk.TScadaYk{}).Where("associate_mrid = ?", mrid).Where("associate_mrid_type = ?", scada_api.POINT_YC.GetCode()).Count(&count).Error; err != nil {
		return false, err
	}
	if count > 0 {
		return false, errors.WithCode(code.ErrBusinessCode, "存在关联【遥控点】数据")
	}
	if err := r.db.WithContext(c).Model(&tscadaset.TScadaSet{}).Where("associate_mrid = ?", mrid).Where("associate_mrid_type = ?", scada_api.POINT_YC.GetCode()).Count(&count).Error; err != nil {
		return false, err
	}
	if count > 0 {
		return false, errors.WithCode(code.ErrBusinessCode, "存在关联【设置点】数据")
	}
	result := r.db.WithContext(c).Model(&tscadayc.TScadaYc{}).Where("mrid = ?", mrid).Delete(&tscadayc.TScadaYc{})
	if result.Error != nil {
		return false, result.Error
	}
	return true, nil
}

func (r *scadaYcRepository) BatchDelete(c *gin.Context, list []string) (bool, error) {
	var count int64
	if err := r.db.WithContext(c).Model(&tscadayk.TScadaYk{}).Where("associate_mrid IN (?)", list).Where("associate_mrid_type = ?", scada_api.POINT_YC.GetCode()).Count(&count).Error; err != nil {
		return false, err
	}
	if count > 0 {
		return false, errors.WithCode(code.ErrBusinessCode, "存在关联【遥控点】数据")
	}
	if err := r.db.WithContext(c).Model(&tscadaset.TScadaSet{}).Where("associate_mrid IN (?)", list).Where("associate_mrid_type = ?", scada_api.POINT_YC.GetCode()).Count(&count).Error; err != nil {
		return false, err
	}
	if count > 0 {
		return false, errors.WithCode(code.ErrBusinessCode, "存在关联【设置点】数据")
	}
	result := r.db.WithContext(c).Model(&tscadayc.TScadaYc{}).Where("mrid IN (?)", list).Delete(&tscadayc.TScadaYc{})
	if result.Error != nil {
		return false, result.Error
	}
	return true, nil
}

func (r *scadaYcRepository) Page(c *gin.Context, dto scada_api.ScadaYxPageQueryDTO) ([]*scada_api.YcPageVO, int, error) {
	db := r.db.WithContext(c).Table("t_scada_yc AS yc").
		Select("yc.*, equipment.name AS equipment_name").
		Joins("LEFT JOIN t_base_equipment AS equipment ON yc.equipment_mrid = equipment.mrid")

	if dto.StationMrid != "" {
		db = db.Where("yc.station_mrid = ?", dto.StationMrid)
	}
	if dto.EquipmentMrid != "" {
		db = db.Where("yc.equipment_mrid = ?", dto.EquipmentMrid)
	}
	if dto.Type != nil && *dto.Type != 0 {
		db = db.Where("yc.type = ?", *dto.Type)
	}
	if dto.Keyword != "" {
		keyword := "%" + dto.Keyword + "%"
		db = db.Where("yc.mrid LIKE ? OR yc.name LIKE ?", keyword, keyword)
	}

	var total int64
	if err := db.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	page := int64(1)
	rows := int64(10)
	if dto.Page != nil && *dto.Page > 0 {
		page = *dto.Page
	}
	if dto.Rows != nil && *dto.Rows > 0 {
		rows = *dto.Rows
	}
	offset := (page - 1) * rows

	var results []*scada_api.YcPageVO
	if err := db.Order("yc.mrid DESC").
		Limit(int(rows)).
		Offset(int(offset)).
		Scan(&results).Error; err != nil {
		return nil, 0, err
	}
	if results == nil {
		results = make([]*scada_api.YcPageVO, 0)
	}
	return results, int(total), nil
}

func (r *scadaYcRepository) FindByMrid(c *gin.Context, mrid string) (*scada_api.YcPageVO, error) {
	var vo scada_api.YcPageVO

	// 完全对应你写的 SQL，1:1 实现
	err := r.db.WithContext(c).
		Table("t_scada_yc yc").
		Select(`
			yc.*,
			equipment.prefix      AS equipment_prefix,
			equipment.name        AS equipment_name,
			equipment.description AS equipment_description,
			station.description   AS station_description
		`).
		Joins("LEFT JOIN t_base_station station ON yc.station_mrid = station.mrid").
		Joins("LEFT JOIN t_base_equipment equipment ON yc.equipment_mrid = equipment.mrid").
		Where("yc.mrid = ?", mrid).
		Scan(&vo).Error

	if err != nil {
		return nil, err
	}

	return &vo, nil
}
func (r *scadaYcRepository) FindByMridLists(c *gin.Context, list []string) ([]*tscadayc.TScadaYc, error) {
	var results []*tscadayc.TScadaYc
	if err := r.db.WithContext(c).Model(&tscadayc.TScadaYc{}).Where("mrid IN (?)", list).Find(&results).Error; err != nil {
		return nil, err
	}
	return results, nil
}
func (r *scadaYcRepository) GetOneById(c *gin.Context, mrid string) (*tscadayc.TScadaYc, error) {
	var result tscadayc.TScadaYc
	if err := r.db.WithContext(c).Model(&tscadayc.TScadaYc{}).Where("mrid = ?", mrid).First(&result).Error; err != nil {
		return nil, err
	}
	return &result, nil
}
func (r *scadaYcRepository) ListLeftJoin(c *gin.Context, mrid string) ([]string, error) {
	var result []string
	if err := r.db.WithContext(c).Table("t_scada_yc").Where("mrid like ?", mrid+":%").Pluck("mrid", &result).Error; err != nil {
		return nil, err
	}
	return result, nil
}
func (r *scadaYcRepository) SaveOrUpdateBatch(c *gin.Context, ycs []*tscadayc.TScadaYc) (bool, error) {
	if len(ycs) == 0 {
		return true, nil
	}

	tx := r.db.WithContext(c).Begin()
	defer func() {
		if r := recover(); r != nil {
			tx.Rollback()
		}
	}()

	for _, item := range ycs {
		var existing tscadayc.TScadaYc
		result := tx.Where("mrid = ?", item.Mrid).First(&existing)

		if result.Error != nil {
			if errors.Is(result.Error, gorm.ErrRecordNotFound) {
				// Record doesn't exist, create new
				if err := tx.Create(item).Error; err != nil {
					tx.Rollback()
					return false, err
				}
			} else {
				// Other error occurred
				tx.Rollback()
				return false, result.Error
			}
		} else {
			// Record exists, update it
			if err := tx.Model(&existing).Updates(item).Error; err != nil {
				tx.Rollback()
				return false, err
			}
		}
	}

	if err := tx.Commit().Error; err != nil {
		return false, err
	}

	return true, nil
}

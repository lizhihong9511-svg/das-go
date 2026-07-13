package database

import (
	"git.utapp.cn/das-go/internal/das-config-server/api/scada_api"
	"git.utapp.cn/das-go/internal/das-config-server/model/das-yfk/tscadaset"
	"git.utapp.cn/das-go/internal/das-config-server/store"
	"git.utapp.cn/das-go/internal/pkg/code"
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/errors"
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type scadaSetRepository struct {
	db *gorm.DB
}

func NewScadaSetRepository(ds *datastore) store.ScadaSetRepository {
	return &scadaSetRepository{
		db: ds.db,
	}
}

func (r scadaSetRepository) UpdatePointStation(c *gin.Context, mrid string, station string) (bool, error) {
	result := r.db.WithContext(c).Model(&tscadaset.TScadaSet{}).Where("equipment_mrid = ?", mrid).Update("station_mrid", station)
	if result.Error != nil {
		return false, result.Error
	}
	return true, nil
}

func (r scadaSetRepository) Add(c *gin.Context, set tscadaset.TScadaSet) (bool, error) {
	var count int64
	if err := r.db.WithContext(c).Model(&tscadaset.TScadaSet{}).Where("mrid = ?", set.Mrid).Count(&count).Error; err != nil {
		return false, err
	}
	if count > 0 {
		return false, errors.WithCode(code.ErrBusinessCode, "mrid重复！")
	}
	if err := r.db.WithContext(c).Create(&set).Error; err != nil {
		return false, err
	}
	return true, nil
}

func (r scadaSetRepository) Update(c *gin.Context, set tscadaset.TScadaSet) (bool, error) {
	res := r.db.WithContext(c).Model(&tscadaset.TScadaSet{}).Where("mrid = ?", set.Mrid).Updates(set)
	if res.Error != nil {
		return false, res.Error
	}
	return true, nil
}

func (r scadaSetRepository) UpdateByMrids(c *gin.Context, dto scada_api.BatchUpdateSetDTO) (bool, error) {
	if len(dto.MridList) == 0 || dto.Set == nil || dto.BatchUpdateMarkSetDto == nil {
		return false, errors.WithCode(code.ErrBusinessCode, "参数不完整")
	}
	set := dto.Set
	mark := dto.BatchUpdateMarkSetDto

	// 开始构建 GORM 更新
	db := r.db.WithContext(c).Table("t_scada_set").Where("mrid IN (?)", dto.MridList)

	// 动态 eq 条件
	if dto.StationMrid != "" {
		db = db.Where("station_mrid = ?", dto.StationMrid)
	}

	// 用于判断是否有需要更新的字段
	hasUpdate := false

	// 动态 set （根据 mark 标记）
	if mark.MarkPrefix {
		db = db.Update("prefix", set.Prefix)
		hasUpdate = true
	}
	if mark.MarkStationMrid {
		db = db.Update("station_mrid", set.StationMrid)
		hasUpdate = true
	}
	if mark.MarkEquipmentMrid {
		db = db.Update("equipment_mrid", set.EquipmentMrid)
		hasUpdate = true
	}
	//dm可能无法识别`
	if mark.MarkType {
		//db = db.Update("\"type\"", yk.Type)
		db = db.Update("type", set.Type)
		hasUpdate = true
	}
	if mark.MarkManualFlag {
		db = db.Update("manual_flag", set.ManualFlag)
		hasUpdate = true
	}
	if mark.MarkAbsoluteFlag {
		db = db.Update("absolute_flag", set.AbsoluteFlag)
		hasUpdate = true
	}
	if mark.MarkAccuracy {
		db = db.Update("accuracy", set.Accuracy)
		hasUpdate = true
	}
	if mark.MarkAbsoluteFlag {
		db = db.Update("absolute_flag", set.AbsoluteFlag)
		hasUpdate = true
	}
	if mark.MarkOffset {
		db = db.Update("offset", set.Offset)
		hasUpdate = true
	}
	if mark.MarkModulus {
		db = db.Update("modulus", set.Modulus)
		hasUpdate = true
	}
	if mark.MarkSavePeriod {
		db = db.Update("save_period", set.SavePeriod)
		hasUpdate = true
	}
	if mark.MarkUnit {
		db = db.Update("unit", set.Unit)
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

func (r scadaSetRepository) Delete(c *gin.Context, mrid string) (bool, error) {
	result := r.db.WithContext(c).Where("mrid = ?", mrid).Delete(&tscadaset.TScadaSet{})
	if result.Error != nil {
		return false, result.Error
	}
	return true, nil
}

func (r scadaSetRepository) BatchDelete(c *gin.Context, list []string) (bool, error) {
	result := r.db.WithContext(c).Where("mrid IN (?)", list).Delete(&tscadaset.TScadaSet{})
	if result.Error != nil {
		return false, result.Error
	}
	return true, nil
}

func (r scadaSetRepository) Page(c *gin.Context, dto scada_api.ScadaYkPageQueryDTO) ([]*scada_api.SetPageVo, int, error) {
	db := r.db.WithContext(c)

	query := db.Table("t_scada_set AS scadaSet").
		Select("scadaSet.*, equipment.name AS equipment_name").
		Joins("LEFT JOIN t_base_equipment AS equipment ON scadaSet.equipment_mrid = equipment.mrid")

	// 根据 DTO 添加过滤条件
	if dto.StationMrid != "" {
		query = query.Where("scadaSet.station_mrid = ?", dto.StationMrid)
	}

	if dto.EquipmentMrid != "" {
		query = query.Where("scadaSet.equipment_mrid = ?", dto.EquipmentMrid)
	}

	if dto.Type != nil {
		query = query.Where("scadaSet.type = ?", dto.Type)
	}

	if dto.Keyword != "" {
		keyword := "%" + dto.Keyword + "%"
		query = query.Where("(scadaSet.mrid LIKE ?  OR scadaSet.name LIKE ? )", keyword, keyword)
	}

	if dto.MridList != nil && len(dto.MridList) > 0 {
		var mrids []string
		for _, mrid := range dto.MridList {
			if mrid != nil {
				mrids = append(mrids, *mrid)
			}
		}
		if len(mrids) > 0 {
			query = query.Where("scadaSet.mrid IN (?)", mrids)
		}
	}

	// 获取总数
	var total int64
	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	// 分页查询
	page := int64(1)
	rows := int64(10)
	if dto.Page != nil && *dto.Page > 0 {
		page = *dto.Page
	}
	if dto.Rows != nil && *dto.Rows > 0 {
		rows = *dto.Rows
	}
	offset := (page - 1) * rows

	var results []*scada_api.SetPageVo
	if err := query.Order("scadaSet.mrid DESC").
		Limit(int(rows)).
		Offset(int(offset)).
		Scan(&results).Error; err != nil {
		return nil, 0, err
	}
	if results == nil {
		results = []*scada_api.SetPageVo{}
	}
	return results, int(total), nil
}
func (r scadaSetRepository) FindByMrid(c *gin.Context, mrid string) (*scada_api.SetPageVo, error) {
	db := r.db.WithContext(c)

	var set scada_api.SetPageVo
	err := db.Table("t_scada_set AS scadaSet").
		Select(`scadaSet.*,
			equipment.prefix AS equipmentPrefix,
			equipment.name AS equipmentName,
			equipment.description AS equipmentDescription,
			station.description AS stationDescription`).
		Joins("LEFT JOIN t_base_station AS station ON scadaSet.station_mrid = station.mrid").
		Joins("LEFT JOIN t_base_equipment AS equipment ON scadaSet.equipment_mrid = equipment.mrid").
		Where("scadaSet.mrid = ?", mrid).
		Scan(&set)
	if err != nil {
		if errors.Is(err.Error, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err.Error
	}
	return &set, nil
}
func (r scadaSetRepository) ListLeftJoin(c *gin.Context, mrid string) ([]string, error) {
	var result []string
	if err := r.db.WithContext(c).Table("t_scada_set").Where("mrid like ?", mrid+":%").Pluck("mrid", &result).Error; err != nil {
		return nil, err
	}
	return result, nil
}
func (r scadaSetRepository) SaveOrUpdateBatch(c *gin.Context, sets []*tscadaset.TScadaSet) (bool, error) {
	if len(sets) == 0 {
		return true, nil
	}

	tx := r.db.WithContext(c).Begin()
	defer func() {
		if r := recover(); r != nil {
			tx.Rollback()
		}
	}()

	for _, item := range sets {
		var existing tscadaset.TScadaSet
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

package database

import (
	"context"

	"git.utapp.cn/das-go/internal/das-config-server/api/scada_api"
	"git.utapp.cn/das-go/internal/das-config-server/model/das-yfk/tscadayk"
	"git.utapp.cn/das-go/internal/das-config-server/store"
	"git.utapp.cn/das-go/internal/pkg/code"
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/errors"
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type scadaYkRepository struct {
	db *gorm.DB
}

func NewScadaYkRepository(ds *datastore) store.ScadaYkRepository {
	return &scadaYkRepository{
		db: ds.db,
	}
}

func (r scadaYkRepository) UpdatePointStation(c *gin.Context, mrid string, station string) (bool, error) {
	result := r.db.WithContext(c).Model(&tscadayk.TScadaYk{}).Where("equipment_mrid = ?", mrid).Update("station_mrid", station)
	if result.Error != nil {
		return false, result.Error
	}
	return true, nil
}

func (r scadaYkRepository) Add(c *gin.Context, yk tscadayk.TScadaYk) (bool, error) {
	var count int64
	r.db.Where("mrid = ?", yk.Mrid).Model(&tscadayk.TScadaYk{}).Count(&count)
	if count > 0 {
		return false, errors.WithCode(code.ErrBusinessCode, "mrid数据重复")
	}
	if err := r.db.WithContext(c).Create(&yk).Error; err != nil {
		return false, err
	}
	return true, nil
}

func (r scadaYkRepository) Update(c *gin.Context, yk tscadayk.TScadaYk) (bool, error) {
	res := r.db.WithContext(c).Model(&tscadayk.TScadaYk{}).Where("mrid = ?", yk.Mrid).Updates(yk)
	if res.Error != nil {
		return false, res.Error
	}
	return true, nil
}

func (r scadaYkRepository) UpdateByMrids(c *gin.Context, dto scada_api.BatchUpdateYkDTO) (bool, error) {
	if len(dto.MridList) == 0 || dto.Yk == nil || dto.BatchUpdateMarkYkDTO == nil {
		return false, errors.WithCode(code.ErrBusinessCode, "参数不完整")
	}
	yk := dto.Yk
	mark := dto.BatchUpdateMarkYkDTO

	// 开始构建 GORM 更新
	db := r.db.WithContext(c).Table("t_scada_yk").Where("mrid IN (?)", dto.MridList)

	// 动态 eq 条件
	if dto.StationMrid != "" {
		db = db.Where("station_mrid = ?", dto.StationMrid)
	}

	// 用于判断是否有需要更新的字段
	hasUpdate := false

	// 动态 set （根据 mark 标记）
	if mark.MarkPrefix {
		db = db.Update("prefix", yk.Prefix)
		hasUpdate = true
	}
	if mark.MarkStationMrid {
		db = db.Update("station_mrid", yk.StationMrid)
		hasUpdate = true
	}
	if mark.MarkEquipmentMrid {
		db = db.Update("equipment_mrid", yk.EquipmentMrid)
		hasUpdate = true
	}
	//dm可能无法识别`
	if mark.MarkType {
		//db = db.Update("\"type\"", yk.Type)
		db = db.Update("type", yk.Type)
		hasUpdate = true
	}
	if mark.MarkCheckFlag {
		db = db.Update("check_flag", yk.CheckFlag)
		hasUpdate = true
	}
	if mark.MarkJoinFlag {
		db = db.Update("join_flag", yk.JoinFlag)
		hasUpdate = true
	}
	if mark.MarkModel {
		//db = db.Update("\"model\"", yk.Model)
		db = db.Update("model", yk.Model)
		hasUpdate = true
	}
	if mark.MarkStatisticsFlag {
		db = db.Update("statistics_flag", yk.StatisticsFlag)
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

func (r scadaYkRepository) Delete(c *gin.Context, mrid string) (bool, error) {
	result := r.db.WithContext(c).Where("mrid = ?", mrid).Delete(&tscadayk.TScadaYk{})
	if result.Error != nil {
		return false, result.Error
	}
	return true, nil
}

func (r scadaYkRepository) BatchDelete(c *gin.Context, list []string) (bool, error) {
	result := r.db.WithContext(c).Where("mrid IN (?)", list).Delete(&tscadayk.TScadaYk{})
	if result.Error != nil {
		return false, result.Error
	}
	return true, nil
}

func (r scadaYkRepository) Page(c *gin.Context, dto scada_api.ScadaYkPageQueryDTO) ([]*scada_api.YkPageVO, int, error) {
	db := r.db.WithContext(c).Table("t_scada_yk AS yk").
		Select("yk.*, equipment.name AS equipment_name").
		Joins("LEFT JOIN t_base_equipment AS equipment ON yk.equipment_mrid = equipment.mrid")

	if dto.StationMrid != "" {
		db = db.Where("yk.station_mrid = ?", dto.StationMrid)
	}
	if dto.EquipmentMrid != "" {
		db = db.Where("yk.equipment_mrid = ?", dto.EquipmentMrid)
	}
	if dto.Type != nil && *dto.Type != 0 {
		db = db.Where("yk.type = ?", *dto.Type)
	}
	if dto.Keyword != "" {
		keyword := "%" + dto.Keyword + "%"
		db = db.Where("(yk.mrid LIKE ? OR yk.name LIKE ?)", keyword, keyword)
	}
	if dto.MridList != nil && len(dto.MridList) > 0 {
		var mrids []string
		for _, mrid := range dto.MridList {
			if mrid != nil {
				mrids = append(mrids, *mrid)
			}
		}
		if len(mrids) > 0 {
			db = db.Where("yk.mrid IN (?)", mrids)
		}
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

	results := make([]*scada_api.YkPageVO, 0)
	if err := db.Order("yk.mrid DESC").
		Limit(int(rows)).
		Offset(int(offset)).
		Scan(&results).Error; err != nil {
		return nil, 0, err
	}
	return results, int(total), nil
}

// PageQueryByEquipment 按设备分页查询遥控配
// PageQueryByEquipment 按设备分页查询遥控配置
// 对应 Java: getDtYkPageStatus 中 ykService.getPage(page, equipmentMrid, keyword)
func (r scadaYkRepository) PageQueryByEquipment(ctx context.Context, page int, rows int, equipmentMrid string, keyword string) ([]*scada_api.YkPageVO, int, error) {
	query := r.db.WithContext(ctx).Table("t_scada_yk AS yk").
		Select("yk.*, equipment.name AS equipment_name").
		Joins("LEFT JOIN t_base_equipment AS equipment ON yk.equipment_mrid = equipment.mrid")

	if equipmentMrid != "" {
		query = query.Where("yk.equipment_mrid = ?", equipmentMrid)
	}

	if keyword != "" {
		// 括号包裹 OR 条件，避免与其他条件相互拆散
		kw := "%" + keyword + "%"
		query = query.Where("(yk.name LIKE ? ESCAPE '\\' OR yk.mrid LIKE ? ESCAPE '\\')", kw, kw)
	}

	var total int64
	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	if page <= 0 {
		page = 1
	}
	if rows <= 0 {
		rows = 10
	}
	offset := (page - 1) * rows

	results := make([]*scada_api.YkPageVO, 0)
	if err := query.Order("yk.mrid ASC").Offset(offset).Limit(rows).Scan(&results).Error; err != nil {
		return nil, 0, err
	}
	return results, int(total), nil
}

func (r scadaYkRepository) FindByMrid(c *gin.Context, mrid string) (*scada_api.YkPageVO, error) {
	var result scada_api.YkPageVO
	err := r.db.WithContext(c).Table("t_scada_yk AS yk").
		Select("yk.*, equipment.prefix AS equipmentPrefix, equipment.name AS equipmentName, equipment.description AS equipmentDescription, station.description AS stationDescription").
		Joins("LEFT JOIN t_base_station AS station ON yk.station_mrid = station.mrid").
		Joins("LEFT JOIN t_base_equipment AS equipment ON yk.equipment_mrid = equipment.mrid").
		Where("yk.mrid = ?", mrid).
		First(&result).Error

	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, nil
		}
		return nil, err
	}

	return &result, nil
}
func (r scadaYkRepository) ListLeftJoin(c *gin.Context, mrid string) ([]string, error) {
	var result []string
	if err := r.db.WithContext(c).Table("t_scada_yk").Where("mrid like ?", mrid+":%").Pluck("mrid", &result).Error; err != nil {
		return nil, err
	}
	return result, nil
}
func (r scadaYkRepository) SaveOrUpdateBatch(c *gin.Context, yks []*tscadayk.TScadaYk) (bool, error) {
	if len(yks) == 0 {
		return true, nil
	}

	tx := r.db.WithContext(c).Begin()
	defer func() {
		if r := recover(); r != nil {
			tx.Rollback()
		}
	}()

	for _, item := range yks {
		var existing tscadayk.TScadaYk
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

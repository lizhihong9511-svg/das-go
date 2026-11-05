package database

import (
	"context"
	"git.utapp.cn/das-go/internal/das-config-server/api/dataquery_api"
	"git.utapp.cn/das-go/internal/das-config-server/api/scada_api"
	"git.utapp.cn/das-go/internal/das-config-server/model/das-yfk/tscadaset"
	"git.utapp.cn/das-go/internal/das-config-server/model/das-yfk/tscadayk"
	"git.utapp.cn/das-go/internal/das-config-server/model/das-yfk/tscadayx"
	"git.utapp.cn/das-go/internal/das-config-server/store"
	"git.utapp.cn/das-go/internal/pkg/code"
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/errors"
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type scadaYxRepository struct {
	db *gorm.DB
}

func NewScadaYxRepository(ds *datastore) store.ScadaYxRepository {
	return &scadaYxRepository{
		db: ds.db,
	}
}

func (r *scadaYxRepository) UpdatePointStation(c *gin.Context, mrid string, station string) (bool, error) {
	res := r.db.WithContext(c).Model(&tscadayx.TScadaYx{}).Where("equipment_mrid = ?", mrid).Update("station_mrid", station)
	if res.Error != nil {
		return false, res.Error
	}
	return true, nil
}

func (r *scadaYxRepository) RemoveBatchByIds(c *gin.Context, list []string) (bool, error) {
	res := r.db.WithContext(c).Model(&tscadayx.TScadaYx{}).Where("mrid IN (?)", list).Delete(&tscadayx.TScadaYx{})
	if res.Error != nil {
		return false, res.Error
	}
	return true, nil
}

func (r *scadaYxRepository) Add(c *gin.Context, yx tscadayx.TScadaYx) (bool, error) {
	var count int64
	if err := r.db.WithContext(c).Model(&tscadayx.TScadaYx{}).Where("mrid = ?", yx.Mrid).Count(&count).Error; err != nil {
		return false, err
	}
	if count > 0 {
		return false, errors.WithCode(code.ErrBusinessCode, "mrid重复！")
	}
	if err := r.db.WithContext(c).Create(&yx).Error; err != nil {
		return false, err
	}
	return true, nil
}

func (r *scadaYxRepository) Update(c *gin.Context, yx tscadayx.TScadaYx) (bool, error) {
	res := r.db.WithContext(c).Model(&tscadayx.TScadaYx{}).Where("mrid = ?", yx.Mrid).Updates(yx)
	if res.Error != nil {
		return false, res.Error
	}
	return true, nil
}

func (r *scadaYxRepository) UpdateByMrids(c *gin.Context, yxdto scada_api.BatchUpdateYXDTO) (bool, error) {
	if len(yxdto.MridList) == 0 || yxdto.Yx == nil || yxdto.BatchUpdateMarkYXDTO == nil {
		return false, errors.WithCode(code.ErrBusinessCode, "参数不完整")
	}
	yx := yxdto.Yx
	mark := yxdto.BatchUpdateMarkYXDTO

	// 开始构建 GORM 更新
	db := r.db.WithContext(c).Table("t_scada_yx").Where("mrid IN (?)", yxdto.MridList)

	// 动态 eq 条件
	if yxdto.StationMrid != "" {
		db = db.Where("station_mrid = ?", yxdto.StationMrid)
	}

	// 用于判断是否有需要更新的字段
	hasUpdate := false

	// 动态 set （根据 mark 标记）
	if mark.MarkPrefix {
		db = db.Update("prefix", yx.Prefix)
		hasUpdate = true
	}
	if mark.MarkStationMrid {
		db = db.Update("station_mrid", yx.StationMrid)
		hasUpdate = true
	}
	if mark.MarkEquipmentMrid {
		db = db.Update("equipment_mrid", yx.EquipmentMrid)
		hasUpdate = true
	}
	if mark.MarkType {
		db = db.Update("type", yx.Type)
		hasUpdate = true
	}
	if mark.MarkComplementFlag {
		db = db.Update("complement_flag", yx.ComplementFlag)
		hasUpdate = true
	}
	if mark.MarkControlFlag {
		db = db.Update("control_flag", yx.ControlFlag)
		hasUpdate = true
	}
	if mark.MarkStatisticsFlag {
		db = db.Update("statistics_flag", yx.StatisticsFlag)
		hasUpdate = true
	}
	if mark.MarkManualFlag {
		db = db.Update("manual_flag", yx.ManualFlag)
		hasUpdate = true
	}
	if mark.MarkSoeRecordFlag {
		db = db.Update("soe_record_flag", yx.SoeRecordFlag)
		hasUpdate = true
	}
	if mark.MarkNormalValue {
		db = db.Update("normal_value", yx.NormalValue)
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

func (r *scadaYxRepository) Delete(c *gin.Context, mrids string) (bool, error) {
	var count int64
	if err := r.db.WithContext(c).Model(&tscadayk.TScadaYk{}).Where("associate_mrid = ?", mrids).Where("associate_mrid_type = ?", scada_api.POINT_YX.GetCode()).Count(&count).Error; err != nil {
		return false, err
	}
	if count > 0 {
		return false, errors.WithCode(code.ErrBusinessCode, "存在关联【遥控点】数据")
	}
	if err := r.db.WithContext(c).Model(&tscadaset.TScadaSet{}).Where("associate_mrid = ?", mrids).Where("associate_mrid_type = ?", scada_api.POINT_YX.GetCode()).Count(&count).Error; err != nil {
		return false, err
	}
	if count > 0 {
		return false, errors.WithCode(code.ErrBusinessCode, "存在关联【设置点】数据")
	}
	result := r.db.WithContext(c).Model(&tscadayx.TScadaYx{}).Where("mrid = ?", mrids).Delete(&tscadayx.TScadaYx{})
	if result.Error != nil {
		return false, result.Error
	}
	return true, nil
}

func (r *scadaYxRepository) BatchDelete(c *gin.Context, list []string) (bool, error) {
	var count int64
	if err := r.db.WithContext(c).Model(&tscadayk.TScadaYk{}).Where("associate_mrid IN ?", list).Where("associate_mrid_type = ?", scada_api.POINT_YX.GetCode()).Count(&count).Error; err != nil {
		return false, err
	}
	if count > 0 {
		return false, errors.WithCode(code.ErrBusinessCode, "存在关联【遥控点】数据")
	}
	if err := r.db.WithContext(c).Model(&tscadaset.TScadaSet{}).Where("associate_mrid IN ?", list).Where("associate_mrid_type = ?", scada_api.POINT_YX.GetCode()).Count(&count).Error; err != nil {
		return false, err
	}
	if count > 0 {
		return false, errors.WithCode(code.ErrBusinessCode, "存在关联【设置点】数据")
	}
	result := r.db.WithContext(c).Model(&tscadayx.TScadaYx{}).Where("mrid IN ?", list).Delete(&tscadayx.TScadaYx{})
	if result.Error != nil {
		return false, result.Error
	}
	return true, nil
}

func (r *scadaYxRepository) Page(c *gin.Context, dto scada_api.ScadaYxPageQueryDTO) ([]*scada_api.YxPageVO, int, error) {
	db := r.db.WithContext(c).Table("t_scada_yx AS yx").
		Select("yx.*, equipment.name AS equipment_name").
		Joins("LEFT JOIN t_base_equipment AS equipment ON yx.equipment_mrid = equipment.mrid")

	if dto.StationMrid != "" {
		db = db.Where("yx.station_mrid = ?", dto.StationMrid)
	}
	if dto.EquipmentMrid != "" {
		db = db.Where("yx.equipment_mrid = ?", dto.EquipmentMrid)
	}
	if dto.Type != nil && *dto.Type != 0 {
		db = db.Where("yx.type = ?", *dto.Type)
	}
	if dto.Keyword != "" {
		keyword := "%" + dto.Keyword + "%"
		db = db.Where("yx.mrid LIKE ? OR yx.name LIKE ?", keyword, keyword)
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

	results := make([]*scada_api.YxPageVO, 0)
	if err := db.Order("yx.mrid DESC").
		Limit(int(rows)).
		Offset(int(offset)).
		Scan(&results).Error; err != nil {
		return nil, 0, err
	}

	return results, int(total), nil
}

func (r *scadaYxRepository) FindByMrid(c *gin.Context, mrids string) (*scada_api.YxPageVO, error) {
	var result scada_api.YxPageVO
	if err := r.db.WithContext(c).Table("t_scada_yx AS yx").
		Select("yx.*, equipment.prefix AS equipment_prefix, equipment.name AS equipment_name, equipment.description AS equipment_description, station.description AS station_description, station.name AS station_name").
		Joins("LEFT JOIN t_base_station AS station ON yx.station_mrid = station.mrid").
		Joins("LEFT JOIN t_base_equipment AS equipment ON yx.equipment_mrid = equipment.mrid").
		Where("yx.mrid = ?", mrids).
		Scan(&result).Error; err != nil {
		return nil, err
	}
	return &result, nil
}

func (r *scadaYxRepository) QueryList(c *gin.Context, mrid string, typeNew int64) ([]*scada_api.YxPageVO, error) {
	var results []*scada_api.YxPageVO
	query := r.db.WithContext(c).Table("t_scada_yx")
	if mrid != "" {
		query = query.Where("mrid = ?", mrid)
	}
	if typeNew != 0 {
		query = query.Where("type = ?", typeNew)
	}
	if err := query.Find(&results).Error; err != nil {
		return nil, err
	}
	return results, nil
}

func (r *scadaYxRepository) ListQuery(ctx context.Context, stationMrid string, equipmentMrids []string, types []string, keyword string, sourceType int) ([]*dataquery_api.YxPageVo, error) {
	db := r.db.WithContext(ctx)

	query := db.Table("t_scada_yx AS yx").
		Select("yx.*, " +
			"equipment.name AS equipment_name, " +
			"equipment.description AS equipment_description, " +
			"station.name AS station_name, " +
			"station.description AS station_description").
		Joins("LEFT JOIN t_base_station AS station ON yx.station_mrid = station.mrid").
		Joins("LEFT JOIN t_base_equipment AS equipment ON yx.equipment_mrid = equipment.mrid").
		Order("yx.mrid asc")

	if stationMrid != "" {
		query = query.Where("yx.station_mrid = ?", stationMrid)
	}

	if len(equipmentMrids) != 0 {
		query = query.Where("yx.equipment_mrid IN ?", equipmentMrids)
	}

	if len(types) != 0 {
		query = query.Where("yx.type IN ?", types)
	}

	if keyword != "" {
		kw := "%" + keyword + "%"
		query = query.Where("(yx.name LIKE ? ESCAPE '\\' OR yx.mrid LIKE ? ESCAPE '\\')", kw, kw)
	}
	query = query.Where("source_type = ?", sourceType)
	var yxPageVos []*dataquery_api.YxPageVo
	query.Order("yx.mrid ASC").Find(&yxPageVos)

	return yxPageVos, nil
}

func (r *scadaYxRepository) PageQuery(ctx context.Context, page int, rows int, stationMrid string, equipmentMrids []string, types []string, keyword string, sourceType int) ([]*dataquery_api.YxPageVo, int, error) {
	db := r.db.WithContext(ctx)

	query := db.Table("t_scada_yx AS yx").
		Select("yx.*, " +
			"equipment.name AS equipment_name, " +
			"equipment.description AS equipment_description, " +
			"station.name AS station_name, " +
			"station.description AS station_description").
		Joins("LEFT JOIN t_base_station AS station ON yx.station_mrid = station.mrid").
		Joins("LEFT JOIN t_base_equipment AS equipment ON yx.equipment_mrid = equipment.mrid").
		Order("yx.mrid asc")

	if stationMrid != "" {
		query = query.Where("yx.station_mrid = ?", stationMrid)
	}

	if len(equipmentMrids) != 0 {
		query = query.Where("yx.equipment_mrid IN ?", equipmentMrids)
	}

	if len(types) != 0 {
		query = query.Where("yx.type IN ?", types)
	}

	if keyword != "" {
		kw := keyword + "%"
		query = query.Where("(yx.name LIKE ? ESCAPE '\\' OR yx.mrid LIKE ? ESCAPE '\\')", kw, kw)
	}
	query = query.Where("source_type = ?", sourceType)
	var total int64
	query.Count(&total)

	yxPageVos := make([]*dataquery_api.YxPageVo, 0)
	offset := (page - 1) * rows
	query.Offset(offset).Limit(rows).Find(&yxPageVos)

	return yxPageVos, int(total), nil
}

// PageQueryByEquipment 按设备分页查询遥信配置
// 对应 Java: getDtYxPageStatus 中 LambdaQueryWrapper.eq(equipmentMrid) + and(like name or like mrid)
func (r *scadaYxRepository) PageQueryByEquipment(ctx context.Context, page int, rows int, equipmentMrid string, keyword string) ([]*dataquery_api.YxPageVo, int, error) {
	query := r.db.WithContext(ctx).Table("t_scada_yx AS yx").
		Select("yx.*, " +
			"equipment.name AS equipment_name, " +
			"equipment.description AS equipment_description, " +
			"station.name AS station_name, " +
			"station.description AS station_description").
		Joins("LEFT JOIN t_base_station AS station ON yx.station_mrid = station.mrid").
		Joins("LEFT JOIN t_base_equipment AS equipment ON yx.equipment_mrid = equipment.mrid")

	if equipmentMrid != "" {
		query = query.Where("yx.equipment_mrid = ?", equipmentMrid)
	}

	if keyword != "" {
		// 括号包裹 OR 条件，避免与上面的等值条件相互拆散
		kw := "%" + keyword + "%"
		query = query.Where("(yx.name LIKE ? ESCAPE '\\' OR yx.mrid LIKE ? ESCAPE '\\')", kw, kw)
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

	yxPageVos := make([]*dataquery_api.YxPageVo, 0)
	if err := query.Order("yx.mrid ASC").Offset(offset).Limit(rows).Find(&yxPageVos).Error; err != nil {
		return nil, 0, err
	}

	return yxPageVos, int(total), nil
}

func (r *scadaYxRepository) GetOneById(c *gin.Context, mrid string) (*tscadayx.TScadaYx, error) {
	var result *tscadayx.TScadaYx
	if err := r.db.WithContext(c).Table("t_scada_yx").Where("mrid = ?", mrid).Find(&result).Error; err != nil {
		return result, err
	}
	return result, nil
}

func (r *scadaYxRepository) ListByIds(c *gin.Context, list []string) ([]*tscadayx.TScadaYx, error) {
	var result []*tscadayx.TScadaYx
	if err := r.db.WithContext(c).Table("t_scada_yx").Where("mrid IN ?", list).Find(&result).Error; err != nil {
		return result, err
	}
	return result, nil
}
func (r *scadaYxRepository) ListLeftJoin(c *gin.Context, mrid string) ([]string, error) {
	var result []string
	if err := r.db.WithContext(c).Table("t_scada_yx").Select("mrid").Where("mrid like ?", mrid+":%").Find(&result).Error; err != nil {
		return result, err
	}
	return result, nil
}
func (r *scadaYxRepository) SaveOrUpdateBatch(c *gin.Context, yxs []*tscadayx.TScadaYx) (bool, error) {
	if len(yxs) == 0 {
		return true, nil
	}

	tx := r.db.WithContext(c).Begin()
	defer func() {
		if r := recover(); r != nil {
			tx.Rollback()
		}
	}()

	for _, yx := range yxs {
		var existing tscadayx.TScadaYx
		result := tx.Where("mrid = ?", yx.Mrid).First(&existing)

		if result.Error != nil {
			if errors.Is(result.Error, gorm.ErrRecordNotFound) {
				// Record doesn't exist, create new
				if err := tx.Create(yx).Error; err != nil {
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
			if err := tx.Model(&existing).Updates(yx).Error; err != nil {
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

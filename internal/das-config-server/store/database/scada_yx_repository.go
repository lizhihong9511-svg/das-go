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
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/log"
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

const (
	// defaultScadaYxType 遥信类型默认值（t_scada_yx_type.id=1 信号状态）
	defaultScadaYxType = 1
	// scadaYxBatchSize 批量入库的单批条数
	scadaYxBatchSize = 200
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
	res := r.db.WithContext(c).Model(&tscadayx.TScadaYx{}).Where("mrid = ?", yx.Mrid).Save(yx)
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

// SaveOrUpdateBatch 批量保存或更新遥信
// SaveOrUpdateBatch 批量保存或更新遥信点
//
// 重写说明（原"先 SELECT 再 INSERT/UPDATE"的实现会让遥信点插不进去）：
//  1. 并发竞态：逐条"先查后写"，两个请求同时判定"不存在"时后一条 INSERT 会撞主键唯一索引，
//     整批回滚 -> 所有遥信点都插不进去；
//  2. 一条脏数据出错即整批回滚，且错误被上层 service 吞掉（无任何日志），
//     现场表现为"遥信点没有插入成功"却查不到原因；
//  3. defer 里的 recover 只回滚不抛出，panic 时函数会静默返回 (false, nil)，同样表现为没插进去；
//  4. Updates(struct) 会跳过零值字段，更新结果与预期不一致。
//
// 新实现：
//   - 用 MySQL 的 INSERT ... ON DUPLICATE KEY UPDATE（clause.OnConflict）一次完成插入/更新，
//     不需要先查，天然幂等，不存在竞态，也不会因为主键重复而失败；
//   - CreateInBatches 分批下发，一条 SQL 处理多条，比逐条 SELECT + UPDATE 快很多；
//   - 冲突时只刷新"模型描述类"字段（name/description/所属设备/type/手动标志/模型序号），
//     不覆盖用户在界面上配置的属性（prefix、告警、正常值等）；
//   - type 字段做兜底：模型未配置 measType 时为 0，而 type 是指向 t_scada_yx_type(id) 的外键，
//     0 在字典中不存在会直接导致整批插入失败，这里兜底为默认类型 1（信号状态）；
//   - 非法数据（mrid 为空）跳过并打印日志，不再让整批数据一起回滚；
//   - 错误正常向上返回，由上层打印日志，不再被静默吞掉。
func (r *scadaYxRepository) SaveOrUpdateBatch(c *gin.Context, yxs []*tscadayx.TScadaYx) (bool, error) {
	if len(yxs) == 0 {
		return true, nil
	}

	// 数据预处理：过滤非法数据 + type 兜底
	valid := make([]*tscadayx.TScadaYx, 0, len(yxs))
	for i, yx := range yxs {
		if yx == nil {
			log.Errorf("批量保存遥信点: 第%d条数据为空，已跳过", i+1)
			continue
		}
		if yx.Mrid == "" {
			log.Errorf("批量保存遥信点: 第%d条数据mrid为空，已跳过", i+1)
			continue
		}
		// type 为外键，指向 t_scada_yx_type(id)，0 不存在会直接导致插入失败，兜底成默认类型 1
		if yx.Type == nil || *yx.Type <= 0 {
			log.Warnf("批量保存遥信点: mrid=%s 的type无效, 兜底为默认类型%d", yx.Mrid, defaultScadaYxType)
			defType := int64(defaultScadaYxType)
			yx.Type = &defType
		}
		valid = append(valid, yx)
	}
	if len(valid) == 0 {
		return false, errors.WithCode(code.ErrBusinessCode, "批量保存遥信点失败: 无有效数据")
	}

	tx := r.db.WithContext(c).Begin()
	if tx.Error != nil {
		return false, tx.Error
	}
	// panic 时回滚并继续抛出，避免静默失败（原来只回滚不抛，函数会返回 (false, nil)）
	defer func() {
		if rec := recover(); rec != nil {
			tx.Rollback()
			panic(rec)
		}
	}()

	err := tx.Clauses(clause.OnConflict{
		Columns: []clause.Column{{Name: tscadayx.ColMrid}},
		DoUpdates: clause.AssignmentColumns([]string{
			tscadayx.ColName,
			tscadayx.ColDescription,
			tscadayx.ColStationMrid,
			tscadayx.ColEquipmentMrid,
			tscadayx.ColType,
			tscadayx.ColManualFlag,
			tscadayx.ColControlFlag,
			tscadayx.ColModelIndex,
		}),
	}).CreateInBatches(valid, scadaYxBatchSize).Error
	if err != nil {
		tx.Rollback()
		return false, err
	}

	if err := tx.Commit().Error; err != nil {
		return false, err
	}

	return true, nil
}

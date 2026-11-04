package database

import (
	"context"
	"fmt"
	"git.utapp.cn/das-go/internal/das-config-server/api/dataquery_api"
	"git.utapp.cn/das-go/internal/das-config-server/api/scada_api"
	"git.utapp.cn/das-go/internal/das-config-server/model/das-yfk/tcalculation"
	"git.utapp.cn/das-go/internal/das-config-server/store"
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/errors"
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/gormutil"
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

type calculationRepository struct {
	db *gorm.DB
}

func NewCalculationRepository(ds *datastore) store.CalculationRepository {
	return &calculationRepository{db: ds.db}
}

func (r *calculationRepository) GetByMrids(set []string) ([]*tcalculation.TCalculation, error) {
	var calculations []*tcalculation.TCalculation
	if err := r.db.Where("mrid IN ?", set).Find(&calculations).Error; err != nil {
		return nil, err
	}
	return calculations, nil
}

func (r *calculationRepository) SaveOrUpdateBatch(list []*tcalculation.TCalculation) (bool, error) {
	if len(list) == 0 {
		return false, nil
	}
	// 使用 ON CONFLICT 实现批量插入或更新
	err := r.db.Clauses(clause.OnConflict{
		Columns: []clause.Column{{Name: "mrid"}}, // 根据 MRID 判断冲突
		DoUpdates: clause.AssignmentColumns([]string{
			"name", "alarm_dband", "description", "expr",
			"mrid_type", "eval_type", "type", "period",
			"station_mrid", "equipment_mrid", "enable_flag", "save_period", "delay",
			"reset", "extreme_flag",
		}),
	}).CreateInBatches(list, 200).Error // 每批 200 条

	if err != nil {
		return false, fmt.Errorf("批量保存计算点失败: %w", err)
	}

	return true, nil
}

func (r *calculationRepository) List(c context.Context, keyword string, stationMrid string, equipmentMrid string) ([]*tcalculation.TCalculation, error) {
	//TODO implement me
	panic("implement me")
}

func (r *calculationRepository) PageQuery(c context.Context, page *int64, rows *int64, keyword string, stationMrid string, equipmentMrids []string, evalTypes []int32) ([]*dataquery_api.CalcPageVO, int, error) {
	query := r.db.WithContext(c).Table("t_calculation AS calc").
		Select("calc.*, " +
			"equipment.name AS equipment_name, " +
			"equipment.description AS equipment_description, " +
			"station.name AS station_name, " +
			"station.description AS station_description").
		Joins("LEFT JOIN t_base_station AS station ON calc.station_mrid = station.mrid").
		Joins("LEFT JOIN t_base_equipment AS equipment ON calc.equipment_mrid = equipment.mrid").
		Order("calc.mrid asc")

	if stationMrid != "" {
		query = query.Where("calc.station_mrid = ?", stationMrid)
	}

	if len(equipmentMrids) > 0 {
		query = query.Where("calc.equipment_mrid IN ?", equipmentMrids)
	}

	if len(evalTypes) > 0 {
		query = query.Where("calc.eval_type IN ?", evalTypes)
	}

	if keyword != "" {
		kw := "%" + keyword + "%"
		query = query.Where("(calc.name LIKE ? ESCAPE '\\' OR calc.mrid LIKE ? ESCAPE '\\')", kw, kw)
	}

	var total int64
	countQuery := r.db.WithContext(c).Table("t_calculation AS calc").
		Joins("LEFT JOIN t_base_station AS station ON calc.station_mrid = station.mrid").
		Joins("LEFT JOIN t_base_equipment AS equipment ON calc.equipment_mrid = equipment.mrid")

	if stationMrid != "" {
		countQuery = countQuery.Where("calc.station_mrid = ?", stationMrid)
	}
	if len(equipmentMrids) > 0 {
		countQuery = countQuery.Where("calc.equipment_mrid IN ?", equipmentMrids)
	}
	if len(evalTypes) > 0 {
		countQuery = countQuery.Where("calc.eval_type IN ?", evalTypes)
	}
	if keyword != "" {
		kw := "%" + keyword + "%"
		countQuery = countQuery.Where("(calc.name LIKE ? ESCAPE '\\' OR calc.mrid LIKE ? ESCAPE '\\')", kw, kw)
	}
	countQuery.Count(&total)

	var calculations []*dataquery_api.CalcPageVO
	pageConf := gormutil.GetLimitAndOffset(page, rows)
	if err := query.Limit(pageConf.Limit).Offset(pageConf.Offset).Order("calc.mrid ASC").Find(&calculations).Error; err != nil {
		return nil, 0, fmt.Errorf("查询数据失败: %w", err)
	}
	if calculations == nil {
		calculations = []*dataquery_api.CalcPageVO{}
	}
	return calculations, int(total), nil
}
func (r *calculationRepository) SelectDigitalPage(c *gin.Context, dto scada_api.CalculationPageDTO) ([]*scada_api.CalculationPageVO, int, error) {
	db := r.db.WithContext(c).Table("t_calculation AS calculation").
		Select("calculation.*, equipment.prefix AS equipment_prefix, equipment.name AS equipment_name, equipment.description AS equipment_description").
		Joins("LEFT JOIN t_base_equipment AS equipment ON calculation.equipment_mrid = equipment.mrid")

	if dto.StationMrid != "" {
		db = db.Where("calculation.station_mrid = ?", dto.StationMrid)
	}
	if dto.EvalTypes != nil && len(dto.EvalTypes) > 0 {
		var evalTypes []int32
		for _, evalType := range dto.EvalTypes {
			if evalType != nil {
				evalTypes = append(evalTypes, *evalType)
			}
		}
		if len(evalTypes) > 0 {
			db = db.Where("calculation.eval_type IN ?", evalTypes)
		}
	}
	if dto.Keyword != "" {
		keyword := "%" + dto.Keyword + "%"
		db = db.Where("(calculation.name LIKE ?  OR calculation.description LIKE ? )", keyword, keyword)
	}
	if dto.EquipmentMridList != nil && len(dto.EquipmentMridList) > 0 {
		db = db.Where("equipment.mrid IN ?", dto.EquipmentMridList)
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

	var results []*scada_api.CalculationPageVO
	if err := db.Order("calculation.mrid ASC").
		Limit(int(rows)).
		Offset(int(offset)).
		Scan(&results).Error; err != nil {
		return nil, 0, err
	}
	if results == nil {
		results = []*scada_api.CalculationPageVO{}
	}
	return results, int(total), nil
}

func (r *calculationRepository) GetOneById(c *gin.Context, mrid string) (*tcalculation.TCalculation, error) {
	var calculation *tcalculation.TCalculation
	if err := r.db.WithContext(c).First(&calculation, "mrid = ?", mrid).Error; err != nil {
		return nil, err
	}
	return calculation, nil
}
func (r *calculationRepository) Add(c *gin.Context, calculation tcalculation.TCalculation) (bool, error) {
	result := r.db.WithContext(c).Create(&calculation)
	if result.Error != nil {
		return false, result.Error
	}
	return true, nil
}

func (r *calculationRepository) Update(c *gin.Context, calculation tcalculation.TCalculation) (bool, error) {
	// 使用 Select 显式指定列，避免 GORM 跳过零值字段（如 enable_flag=0、period=0 等）
	result := r.db.WithContext(c).Model(&tcalculation.TCalculation{}).
		Where("mrid = ?", calculation.Mrid).
		Select("name", "description", "expr",
			"mrid_type", "eval_type", "type", "period",
			"station_mrid", "equipment_mrid", "enable_flag", "save_period", "delay",
			"reset", "extreme_flag", "measure_type").
		Updates(&calculation)
	if result.Error != nil {
		return false, result.Error
	}
	return true, nil
}
func (r *calculationRepository) Delete(c *gin.Context, mrid string) (bool, error) {
	result := r.db.WithContext(c).Delete(&tcalculation.TCalculation{}, "mrid = ?", mrid)
	if result.Error != nil {
		return false, result.Error
	}
	return true, nil
}
func (r *calculationRepository) BatchDelete(c *gin.Context, list []string) (bool, error) {
	result := r.db.WithContext(c).Delete(&tcalculation.TCalculation{}, "mrid IN ?", list)
	if result.Error != nil {
		return false, result.Error
	}
	return true, nil
}
func (r *calculationRepository) Page(c *gin.Context, dto scada_api.CalculationPageQueryDTO) ([]*scada_api.CalculationPageVO, int, error) {
	db := r.db.WithContext(c).Table("t_calculation AS calculation").
		Select("calculation.*, " +
			"equipment.prefix AS equipment_prefix, " +
			"equipment.name AS equipment_name, " +
			"equipment.description AS equipment_description").
		Joins("LEFT JOIN t_base_equipment AS equipment ON calculation.equipment_mrid = equipment.mrid")

	// 根据 DTO 添加过滤条件
	if dto.StationMrid != "" {
		db = db.Where("calculation.station_mrid = ?", dto.StationMrid)
	}
	if dto.MridType != "" {
		db = db.Where("calculation.mrid_type = ?", dto.MridType)
	}

	if dto.EvalTypes != nil && len(dto.EvalTypes) > 0 {
		db = db.Where("calculation.eval_type IN ?", dto.EvalTypes)
	}

	if dto.EnabledFlag != nil {
		db = db.Where("calculation.enable_flag = ?", *dto.EnabledFlag)
	}

	if dto.Keyword != "" {
		keyword := "%" + dto.Keyword + "%"
		db = db.Where("(calculation.name LIKE ?  OR calculation.description LIKE ?)", keyword, keyword)
	}

	// 处理设备编号列表
	if dto.EquipmentMridList != nil && len(dto.EquipmentMridList) > 0 {
		db = db.Where("equipment.mrid IN ?", dto.EquipmentMridList)
	}

	if dto.FeederMrid != "" {
		db = db.Where("equipment.feeder_mrid = ?", dto.FeederMrid)
	}

	if dto.RadioAreaMrid != "" {
		db = db.Where("equipment.radio_area_mrid = ?", dto.RadioAreaMrid)
	}

	// 获取总数
	var total int64
	if err := db.Count(&total).Error; err != nil {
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

	var results []*scada_api.CalculationPageVO
	if err := db.Order("calculation.mrid ASC").
		Limit(int(rows)).
		Offset(int(offset)).
		Scan(&results).Error; err != nil {
		return nil, 0, err
	}
	if results == nil {
		results = []*scada_api.CalculationPageVO{}
	}
	return results, int(total), nil
}
func (r *calculationRepository) FindByMrid(c *gin.Context, mrid string) (*scada_api.CalculationPageVO, error) {
	var calculation *scada_api.CalculationPageVO
	query := r.db.WithContext(c).Table("t_calculation AS calculation").
		Select("calculation.*, "+
			"equipment.prefix AS equipment_prefix, "+
			"equipment.name AS equipment_name, "+
			"equipment.description AS equipment_description").
		Joins("LEFT JOIN t_base_equipment AS equipment ON calculation.equipment_mrid = equipment.mrid").
		Where("calculation.mrid = ?", mrid)

	if err := query.First(&calculation).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}
	return calculation, nil
}

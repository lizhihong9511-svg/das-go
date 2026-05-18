package database

import (
	"context"
	"fmt"
	"strings"
	"time"

	"git.utapp.cn/das-go/internal/das-config-server/api"
	"git.utapp.cn/das-go/internal/das-config-server/api/electricity_user"
	"git.utapp.cn/das-go/internal/das-config-server/api/equipment"
	"git.utapp.cn/das-go/internal/das-config-server/model/das-yfk/tbaseequipment"
	"git.utapp.cn/das-go/internal/das-config-server/store"
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/gormutil"
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type equipmentRepository struct {
	db *gorm.DB
}

func NewEquipmentRepository(ds *datastore) store.EquipmentRepository {
	return &equipmentRepository{
		db: ds.db,
	}
}

func (r *equipmentRepository) PageOne(ctx context.Context, filter *api.EquipmentReq) ([]*api.EquipmentVO, int64, error) {
	query := r.db.WithContext(ctx).
		Table("t_base_equipment as equipment").
		Joins("LEFT JOIN t_base_equipment AS ep ON equipment.parent_mrid = ep.mrid " +
			"LEFT JOIN t_base_equipment_type et on equipment.equipment_type = et.id")
	query = query.Select("equipment.mrid,equipment.name,equipment.alias_name,equipment.description,equipment.path_name,equipment.path_alias_name,equipment.equipment_type,equipment.aggregate,equipment.normally_service_flag,equipment.model,equipment.manufacturer,equipment.madein,equipment.production_num,equipment.production_date,equipment.phyasset_id," +
		"equipment.position_x,equipment.position_y,equipment.station_mrid,equipment.voltage_level_mrid,equipment.bay_mrid,equipment.region_mrid,equipment.cabinet_mrid,equipment.profession_type,equipment.subregion_mrid,equipment.fw_check_flag,equipment.prefix,equipment.parent_mrid,equipment.system_type,equipment.fw_mrid,equipment.area_mrid," +
		"equipment.equipment_smalltype,equipment.feeder_mrid,equipment.power_area_mrid,equipment.power_grid_mrid,equipment.power_grid_unit_mrid,equipment.radio_area_mrid,equipment.electricity_user_mrid,equipment.voltage_base_mrid,equipment.rtu_mrid,equipment.operation_status,equipment.convergence_model,equipment.operation_time,equipment.down_time," +
		"equipment.object_case_flag,equipment.ledger_case_flag,equipment.master,equipment.ip,equipment.mainboard_manufacturer,equipment.manage_unit,equipment.chip_serial_num,equipment.sn_id,equipment.active,equipment.esn,equipment.created_at,equipment.updated_at,equipment.debug_state,equipment.parent_node,equipment.superior_unit_equip_id,equipment.main_transformer_id,equipment.asset_id," +
		"ep.name as parent_name, et.name as equipment_type_description")
	if filter.Keyword != nil && *filter.Keyword != "" {
		keyword := "%" + *filter.Keyword + "%"
		query = query.Where("equipment.name LIKE ? OR equipment.mrid LIKE ? OR equipment.description LIKE ? OR equipment.prefix LIKE ?",
			keyword, keyword, keyword, keyword)
	}
	if filter.EquipmentTypes != nil && len(filter.EquipmentTypes) > 0 {
		query = query.Where("equipment.equipment_type IN (?)", filter.EquipmentTypes)
	}
	if filter.StationMrid != nil && *filter.StationMrid != "" {
		query = query.Where("equipment.station_mrid = ?", filter.StationMrid)
	}
	if filter.SubregionMrid != nil && *filter.SubregionMrid != "" {
		query = query.Where("equipment.subregion_mrid = ?", filter.SubregionMrid)
	}
	if filter.RadioAreaMrid != nil && *filter.RadioAreaMrid != "" {
		query = query.Where("equipment.radio_area_mrid = ?", filter.RadioAreaMrid)
	}
	if filter.FeederMrid != nil && *filter.FeederMrid != "" {
		query = query.Where("equipment.feeder_mrid = ?", filter.FeederMrid)
	}
	if filter.SnId != nil && *filter.SnId != "" {
		query = query.Where("equipment.sn_id = ?", filter.SnId)
	}
	if filter.EquipmentType != nil && *filter.EquipmentType != 0 {
		query = query.Where("equipment.equipment_type = ?", filter.EquipmentType)
	}
	if filter.EquipmentSmallType != nil && *filter.EquipmentSmallType != 0 {
		query = query.Where("equipment.equipment_small_type = ?", filter.EquipmentSmallType)
	}
	if filter.ParentMrid != nil && *filter.ParentMrid != "" {
		query = query.Where("equipment.parent_mrid = ?", filter.ParentMrid)
	}

	//获取总数
	var total int64
	if err := query.Count(&total).Error; err != nil {
		return nil, 0, fmt.Errorf("查询总数失败: %w", err)
	}
	//查询数据
	var records []*api.EquipmentVO
	pageConf := gormutil.GetLimitAndOffset(filter.PageNo, filter.PageSize)
	if err := query.
		Limit(pageConf.Limit).
		Offset(pageConf.Offset).
		Order("equipment.updated_at desc").
		Find(&records).Error; err != nil {
		return nil, 0, fmt.Errorf("查询数据失败: %w", err)
	}
	return records, total, nil
}

func (r *equipmentRepository) PageSecond(ctx *gin.Context, filter *api.EquipmentReq) ([]*api.EquipmentVO, int64, error) {
	query := r.db.WithContext(ctx).
		Table("t_base_equipment as equipment").
		Joins("LEFT JOIN t_base_equipment AS ep ON equipment.parent_mrid = ep.mrid " +
			"LEFT JOIN t_base_equipment_type et on equipment.equipment_type = et.id " +
			"LEFT JOIN t_base_profession_type AS pt ON equipment.profession_type = pt.id")
	query = query.Select("equipment.mrid,equipment.name,equipment.alias_name,equipment.description,equipment.path_name,equipment.path_alias_name,equipment.equipment_type,equipment.aggregate,equipment.normally_service_flag,equipment.model,equipment.manufacturer,equipment.madein,equipment.production_num,equipment.production_date,equipment.phyasset_id," +
		"equipment.position_x,equipment.position_y,equipment.station_mrid,equipment.voltage_level_mrid,equipment.bay_mrid,equipment.region_mrid,equipment.cabinet_mrid,equipment.profession_type,equipment.subregion_mrid,equipment.fw_check_flag,equipment.prefix,equipment.parent_mrid,equipment.system_type,equipment.fw_mrid,equipment.area_mrid," +
		"equipment.equipment_smalltype,equipment.feeder_mrid,equipment.power_area_mrid,equipment.power_grid_mrid,equipment.power_grid_unit_mrid,equipment.radio_area_mrid,equipment.electricity_user_mrid,equipment.voltage_base_mrid,equipment.rtu_mrid,equipment.operation_status,equipment.convergence_model,equipment.operation_time,equipment.down_time," +
		"equipment.object_case_flag,equipment.ledger_case_flag,equipment.master,equipment.ip,equipment.mainboard_manufacturer,equipment.manage_unit,equipment.chip_serial_num,equipment.sn_id,equipment.active,equipment.esn,equipment.created_at,equipment.updated_at,equipment.debug_state,equipment.parent_node,equipment.superior_unit_equip_id,equipment.main_transformer_id,equipment.asset_id," +
		"ep.name as parent_name, et.name as equipment_type_description,pt.description as profession_type_description")
	if filter.Keyword != nil && *filter.Keyword != "" {
		keyword := "%" + *filter.Keyword + "%"
		query = query.Where("equipment.name LIKE ? OR equipment.mrid LIKE ? OR equipment.description LIKE ? OR equipment.prefix LIKE ?",
			keyword, keyword, keyword, keyword)
	}
	if filter.EquipmentTypes != nil && len(filter.EquipmentTypes) > 0 {
		query = query.Where("equipment.equipment_type IN (?)", filter.EquipmentTypes)
	}
	if filter.StationMrid != nil && *filter.StationMrid != "" {
		query = query.Where("equipment.station_mrid = ?", filter.StationMrid)
	}
	if filter.SubregionMrid != nil && *filter.SubregionMrid != "" {
		query = query.Where("equipment.subregion_mrid = ?", filter.SubregionMrid)
	}
	if filter.RadioAreaMrid != nil && *filter.RadioAreaMrid != "" {
		query = query.Where("equipment.radio_area_mrid = ?", filter.RadioAreaMrid)
	}
	if filter.FeederMrid != nil && *filter.FeederMrid != "" {
		query = query.Where("equipment.feeder_mrid = ?", filter.FeederMrid)
	}
	if filter.SnId != nil && *filter.SnId != "" {
		query = query.Where("equipment.sn_id = ?", filter.SnId)
	}
	if filter.EquipmentType != nil && *filter.EquipmentType != 0 {
		query = query.Where("equipment.equipment_type = ?", filter.EquipmentType)
	}
	if filter.EquipmentSmallType != nil && *filter.EquipmentSmallType != 0 {
		query = query.Where("equipment.equipment_small_type = ?", filter.EquipmentSmallType)
	}
	if filter.ParentMrid != nil && *filter.ParentMrid != "" {
		query = query.Where("equipment.parent_mrid = ?", filter.ParentMrid)
	}

	//获取总数
	var total int64
	if err := query.Count(&total).Error; err != nil {
		return nil, 0, fmt.Errorf("查询总数失败: %w", err)
	}
	//查询数据
	var records []*api.EquipmentVO
	pageConf := gormutil.GetLimitAndOffset(filter.PageNo, filter.PageSize)
	if err := query.
		Limit(pageConf.Limit).
		Offset(pageConf.Offset).
		Order("equipment.updated_at desc").
		Find(&records).Error; err != nil {
		return nil, 0, fmt.Errorf("查询数据失败: %w", err)
	}
	return records, total, nil
}

func (r *equipmentRepository) Delete(c *gin.Context, mrid string) (bool, error) {
	// 1. 先检查记录是否存在
	var count int64
	if err := r.db.WithContext(c).
		Model(&tbaseequipment.TBaseEquipment{}).
		Where("mrid = ?", mrid).
		Count(&count).Error; err != nil {
		return false, err
	}
	if count == 0 {
		return false, fmt.Errorf("设备不存在")
	}
	// 2. 执行删除操作
	result := r.db.WithContext(c).
		Where("mrid = ?", mrid).
		Delete(&tbaseequipment.TBaseEquipment{})
	if result.Error != nil {
		return false, result.Error
	}
	return true, nil
}

func (r *equipmentRepository) BatchDelete(c *gin.Context, mrids []string) (bool, error) {
	// 1. 先检查记录是否存在
	var count int64
	if err := r.db.WithContext(c).
		Model(&tbaseequipment.TBaseEquipment{}).
		Where("mrid in (?)", mrids).
		Count(&count).Error; err != nil {
		return false, err
	}
	if count == 0 {
		return false, fmt.Errorf("设备不存在")
	}
	// 2. 执行删除操作
	result := r.db.WithContext(c).
		Where("mrid in (?)", mrids).
		Delete(&tbaseequipment.TBaseEquipment{})
	if result.Error != nil {
		return false, result.Error
	}
	return true, nil
}

func (r *equipmentRepository) Add(c *gin.Context, t *tbaseequipment.TBaseEquipment) (bool, error) {
	result := r.db.WithContext(c).Create(t)
	if result.Error != nil {
		return false, result.Error
	}
	return true, nil
}

func (r *equipmentRepository) UpdateEquipment(c *gin.Context, t *tbaseequipment.TBaseEquipment) (bool, error) {
	*t.UpdatedAt = time.Now().UnixMilli()
	result := r.db.WithContext(c).
		Model(&tbaseequipment.TBaseEquipment{}).
		Where("mrid = ?", t.Mrid).
		Updates(t)
	if result.Error != nil {
		return false, result.Error
	}
	return true, nil
}

func (r *equipmentRepository) GetById(c *gin.Context, mrid string) (*tbaseequipment.TBaseEquipment, error) {
	var record tbaseequipment.TBaseEquipment
	result := r.db.WithContext(c).
		Where("mrid = ?", mrid).
		First(&record)
	if result.Error != nil {
		return nil, result.Error
	}
	return &record, nil
}

func (r *equipmentRepository) GetOneByDTO(c *gin.Context, dto equipment.EquipmentQueryOneDTO) (*tbaseequipment.TBaseEquipment, error) {
	var record tbaseequipment.TBaseEquipment
	query := r.db.WithContext(c).Select("mrid,name,alias_name,description,path_name,path_alias_name,equipment_type,aggregate,normally_service_flag,model,manufacturer,madein,production_num,production_date,phyasset_id," +
		"position_x,position_y,station_mrid,voltage_level_mrid,bay_mrid,region_mrid,cabinet_mrid,profession_type,subregion_mrid,fw_check_flag,prefix,parent_mrid,system_type,fw_mrid,area_mrid," +
		"equipment_smalltype,feeder_mrid,power_area_mrid,power_grid_mrid,power_grid_unit_mrid,radio_area_mrid,electricity_user_mrid,voltage_base_mrid,rtu_mrid,operation_status,convergence_model,operation_time,down_time," +
		"object_case_flag,ledger_case_flag,master,ip,mainboard_manufacturer,manage_unit,chip_serial_num,sn_id,active,esn,created_at,updated_at,debug_state,parent_node,superior_unit_equip_id,main_transformer_id,asset_id")

	if dto.EquipmentType != 0 {
		query = query.Where("equipment_type = ?", dto.EquipmentType)
	}
	if dto.RadioAreaMrid != "" {
		query = query.Where("radio_area_mrid = ?", dto.RadioAreaMrid)
	}
	tx := query.First(&record)
	if tx.Error != nil {
		return nil, tx.Error
	}
	return &record, nil
}

func (r *equipmentRepository) GetListByDTO(c *gin.Context, dto equipment.EquipmentQueryOneDTO) ([]*tbaseequipment.TBaseEquipment, error) {
	var record []*tbaseequipment.TBaseEquipment
	query := r.db.WithContext(c).Select("mrid,name,alias_name,description,path_name,path_alias_name,equipment_type,aggregate,normally_service_flag,'model',manufacturer,madein,production_num,production_date,phyasset_id," +
		"position_x,position_y,station_mrid,voltage_level_mrid,bay_mrid,region_mrid,cabinet_mrid,profession_type,subregion_mrid,fw_check_flag,prefix,parent_mrid,system_type,fw_mrid,area_mrid," +
		"equipment_smalltype,feeder_mrid,power_area_mrid,power_grid_mrid,power_grid_unit_mrid,radio_area_mrid,electricity_user_mrid,voltage_base_mrid,rtu_mrid,operation_status,convergence_model,operation_time,down_time," +
		"object_case_flag,ledger_case_flag,master,ip,mainboard_manufacturer,manage_unit,chip_serial_num,sn_id,active,esn,created_at,updated_at,debug_state,parent_node,superior_unit_equip_id,main_transformer_id,asset_id")

	// 所属厂站
	if dto.StationMrid != "" {
		query = query.Where("station_mrid = ?", dto.StationMrid)
	}
	// 所属间隔
	if dto.BayMrid != "" {
		query = query.Where("bay_mrid = ?", dto.BayMrid)
	}
	// 设备类型
	if dto.EquipmentType != 0 {
		query = query.Where("equipment_type = ?", dto.EquipmentType)
	}
	// 设备小类型
	if dto.EquipmentSmallType != nil && *dto.EquipmentSmallType != 0 {
		query = query.Where("equipment_smalltype = ?", *dto.EquipmentSmallType)
	}
	// 所属基准电压
	if dto.VoltageBaseMrid != "" {
		query = query.Where("voltage_base_mrid = ?", dto.VoltageBaseMrid)
	}
	// 所属业务类型
	if dto.ProfessionType != nil && *dto.ProfessionType != 0 {
		query = query.Where("profession_type = ?", *dto.ProfessionType)
	}
	// 所属区域
	if dto.RegionMrid != "" {
		query = query.Where("region_mrid = ?", dto.RegionMrid)
	}
	// 所属子区域
	if dto.SubregionMrid != "" {
		query = query.Where("subregion_mrid = ?", dto.SubregionMrid)
	}
	// 所属馈线
	if dto.FeederMrid != "" {
		query = query.Where("feeder_mrid = ?", dto.FeederMrid)
	}
	// 所属供区
	if dto.AreaMrid != "" {
		query = query.Where("power_area_mrid = ?", dto.AreaMrid)
	}
	// 所属网格
	if dto.GridMrid != "" {
		query = query.Where("power_grid_mrid = ?", dto.GridMrid)
	}
	// 所属网格单元
	if dto.GridUnitMrid != "" {
		query = query.Where("power_grid_unit_mrid = ?", dto.GridUnitMrid)
	}
	// 所属台区
	if dto.RadioAreaMrid != "" {
		query = query.Where("radio_area_mrid = ?", dto.RadioAreaMrid)
	}
	// 所属用户
	if dto.ElectricityUserMrid != "" {
		query = query.Where("electricity_user_mrid = ?", dto.ElectricityUserMrid)
	}
	// 终端ip地址
	if dto.Ip != "" {
		query = query.Where("ip = ?", dto.Ip)
	}
	// 设备类型列表
	if dto.EquipmentTypeList != nil && len(dto.EquipmentTypeList) > 0 {
		query = query.Where("equipment_type IN (?)", dto.EquipmentTypeList)
	}
	// 设备小类型列表
	if dto.EquipmentSmallTypeList != nil && len(dto.EquipmentSmallTypeList) > 0 {
		query = query.Where("equipment_smalltype IN (?)", dto.EquipmentSmallTypeList)
	}
	// 关键字模糊查询
	if dto.Keyword != "" {
		keyword := "%" + dto.Keyword + "%"
		query = query.Where("(name LIKE ? OR prefix LIKE ? OR description LIKE ?)", keyword, keyword, keyword)
	}

	tx := query.Find(&record)
	if tx.Error != nil {
		return nil, tx.Error
	}
	return record, nil
}

func (r *equipmentRepository) GetEquipmentAndTypeList(c *gin.Context, mrid string) ([]*electricity_user.NewEnergyInfo, error) {
	var record []*electricity_user.NewEnergyInfo
	query := r.db.WithContext(c).
		Table("t_base_equipment as equipment").
		Select("equipment.mrid as new_energy_mrid, " +
			"equipment.name as new_energy_name, " +
			"equipment.equipment_type as new_energy_type_id, " +
			"equipmentType.name as new_energy_type_name, " +
			"equipment.electricity_user_mrid as user_id, " +
			"electricityUser.name as user_name").
		Joins("LEFT JOIN t_base_equipment_type equipmentType ON equipment.equipment_type = equipmentType.id").
		Joins("LEFT JOIN t_base_electricity_user electricityUser ON equipment.electricity_user_mrid = electricityUser.mrid")

	if mrid != "" {
		query = query.Where("equipment.radio_area_mrid = ?", mrid)
	}

	if err := query.Find(&record).Error; err != nil {
		return nil, fmt.Errorf("查询设备列表失败: %w", err)
	}
	return record, nil
}

func (r *equipmentRepository) GetListByType(c *gin.Context, equipmentType *int64, equipmentSmallType *int64) ([]*tbaseequipment.TBaseEquipment, error) {
	var record []*tbaseequipment.TBaseEquipment
	query := r.db.WithContext(c).Model(&tbaseequipment.TBaseEquipment{})
	if equipmentType != nil && *equipmentType != 0 {
		query = query.Where("equipment_type = ?", *equipmentType)
	}
	if equipmentSmallType != nil && *equipmentSmallType != 0 {
		query = query.Where("equipment_smalltype = ?", *equipmentSmallType)
	}
	result := query.Find(&record)
	if result.Error != nil {
		return nil, result.Error
	}
	return record, nil
}

func (r *equipmentRepository) ListVO(c *gin.Context, mrid string) (*equipment.EquipmentPageVO, error) {
	var result equipment.EquipmentPageVO
	db := r.db.WithContext(c).Table("t_base_equipment AS equipment").
		Select(`equipment.*,
			region.description AS regionDescription,
			subregion.description AS subregionDescription,
			bay.description AS bayDescription,
			voltage_level.description AS voltageLevelDescription,
			station.description AS stationDescription,
			profession_type.description AS professionTypeDescription,
			equipment_type.description AS equipmentTypeDescription,
			(select id from t_base_equipment_class where id = equipment_type.equipment_class) AS equipment_class,
			(select description from t_base_equipment_class where id = equipment_type.equipment_class) AS equipmentClassDescription,
			equipment_area.name AS areaName`).
		Joins("LEFT JOIN t_base_station AS station ON equipment.station_mrid = station.mrid").
		Joins("LEFT JOIN t_base_bay AS bay ON equipment.bay_mrid = bay.mrid").
		Joins("LEFT JOIN t_base_region AS region ON equipment.region_mrid = region.mrid").
		Joins("LEFT JOIN t_base_subregion AS subregion ON equipment.subregion_mrid = subregion.mrid").
		Joins("LEFT JOIN t_base_voltage_level AS voltage_level ON equipment.voltage_level_mrid = voltage_level.mrid").
		Joins("LEFT JOIN t_base_profession_type AS profession_type ON equipment.profession_type = profession_type.id").
		Joins("LEFT JOIN t_base_equipment_type AS equipment_type ON equipment.equipment_type = equipment_type.id").
		Joins("LEFT JOIN t_base_equipment_area AS equipment_area ON equipment.area_mrid = equipment_area.mrid")

	if mrid != "" {
		db = db.Where("equipment.mrid = ?", mrid)
	}

	if err := db.Scan(&result).Error; err != nil {
		return nil, err
	}
	return &result, nil
}

// ListEquipmentByMrids 根据MRID列表查询设备列表（排除object_case字段）
// 对应Java: listEquipmentByMrids
// Java中使用select排除object_case字段，这里也做同样处理
func (r *equipmentRepository) ListEquipmentByMrids(c *gin.Context, equipmentMridSet []string) ([]*tbaseequipment.TBaseEquipment, error) {
	// 如果MRID列表为空，返回空列表
	if len(equipmentMridSet) == 0 {
		return []*tbaseequipment.TBaseEquipment{}, nil
	}

	var equipments []*tbaseequipment.TBaseEquipment

	// 查询时排除object_case字段
	// 对应Java: .select(Equipment.class, field -> !"object_case".equals(field.getColumn()))
	if err := r.db.WithContext(c).
		Model(&tbaseequipment.TBaseEquipment{}).
		Select(r.getAllColumnsExcept("object_case")).
		Where("mrid IN ?", equipmentMridSet).
		Find(&equipments).Error; err != nil {
		return nil, fmt.Errorf("根据MRID列表查询设备失败: %w", err)
	}

	return equipments, nil
}

// getAllColumnsExcept 获取除了指定字段外的所有列名
func (r *equipmentRepository) getAllColumnsExcept(excludeColumn string) string {
	// TBaseEquipment的所有列名（除了object_case）
	columns := []string{
		"mrid", "name", "alias_name", "description", "path_name", "path_alias_name",
		"equipment_type", "aggregate", "normally_service_flag", "model", "manufacturer",
		"madein", "production_num", "production_date", "phyasset_id", "position_x",
		"position_y", "station_mrid", "voltage_level_mrid", "bay_mrid", "region_mrid",
		"cabinet_mrid", "profession_type", "subregion_mrid", "fw_check_flag", "prefix",
		"parent_mrid", "system_type", "fw_mrid", "area_mrid", "equipment_smalltype",
		"feeder_mrid", "power_area_mrid", "power_grid_mrid", "power_grid_unit_mrid",
		"radio_area_mrid", "electricity_user_mrid", "voltage_base_mrid", "rtu_mrid",
		"operation_status", "convergence_model", "operation_time", "down_time",
		"ledger_case", "object_case_flag", "ledger_case_flag", "master", "ip",
		"mainboard_manufacturer", "manage_unit", "chip_serial_num", "sn_id", "active",
		"esn", "created_at", "updated_at", "debug_state", "parent_node",
		"superior_unit_equip_id", "main_transformer_id", "asset_id",
	}

	return strings.Join(columns, ",")
}

// getEquipmentColumnsWithoutObjectCaseAndLedgerCase 获取排除object_case和ledger_case字段的所有列名
func getEquipmentColumnsWithoutObjectCaseAndLedgerCase() string {
	// TBaseEquipment的所有列名（排除object_case和ledger_case）
	columns := []string{
		"mrid", "name", "alias_name", "description", "path_name", "path_alias_name",
		"equipment_type", "aggregate", "normally_service_flag", "model", "manufacturer",
		"madein", "production_num", "production_date", "phyasset_id", "position_x",
		"position_y", "station_mrid", "voltage_level_mrid", "bay_mrid", "region_mrid",
		"cabinet_mrid", "profession_type", "subregion_mrid", "fw_check_flag", "prefix",
		"parent_mrid", "system_type", "fw_mrid", "area_mrid", "equipment_smalltype",
		"feeder_mrid", "power_area_mrid", "power_grid_mrid", "power_grid_unit_mrid",
		"radio_area_mrid", "electricity_user_mrid", "voltage_base_mrid", "rtu_mrid",
		"operation_status", "convergence_model", "operation_time", "down_time",
		"object_case_flag", "ledger_case_flag", "master", "ip",
		"mainboard_manufacturer", "manage_unit", "chip_serial_num", "sn_id", "active",
		"esn", "created_at", "updated_at", "debug_state", "parent_node",
		"superior_unit_equip_id", "main_transformer_id", "asset_id",
	}

	return strings.Join(columns, ",")
}

// GetChildren 根据父设备MRID和厂站MRID查询子设备列表（排除object_case和ledger_case字段）
// 对应Java: equipmentService.lambdaQuery().select(...).eq(...).eq(...).list()
func (r *equipmentRepository) GetChildren(c *gin.Context, stationMrid, mrid string) ([]*tbaseequipment.TBaseEquipment, error) {
	// 查询子设备列表，排除object_case和ledger_case字段
	var equipmentList []*tbaseequipment.TBaseEquipment

	err := r.db.WithContext(c).
		Select(getEquipmentColumnsWithoutObjectCaseAndLedgerCase()).
		Table("t_base_equipment").
		Where("parent_mrid = ?", mrid).
		Where("station_mrid = ?", stationMrid).
		Find(&equipmentList).Error

	if err != nil {
		return nil, fmt.Errorf("查询子设备失败: %w", err)
	}

	return equipmentList, nil
}

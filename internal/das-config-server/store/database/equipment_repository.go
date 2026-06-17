package database

import (
	"context"
	"fmt"
	"git.utapp.cn/das-go/internal/pkg/code"
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/errors"
	"gorm.io/gorm/clause"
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

func (r *equipmentRepository) QueryMainPTF(c *gin.Context, subregionMrid string, stationMrid string, name string, smallTypeIds []int64, count int64) ([]*tbaseequipment.TBaseEquipment, error) {
	db := r.db.WithContext(c)
	query := db.Model(&tbaseequipment.TBaseEquipment{}).Select("mrid, name")

	// 添加subregion条件
	if subregionMrid != "" {
		query = query.Where("subregion_mrid = ?", subregionMrid)
	}

	// 添加station条件
	if stationMrid != "" {
		query = query.Where("station_mrid = ?", stationMrid)
	}

	// 添加name模糊查询
	if name != "" {
		query = query.Where("name LIKE ?", "%"+name+"%")
	}

	// 添加smallTypeIds条件
	if len(smallTypeIds) > 0 {
		query = query.Where("equipment_small_type IN ?", smallTypeIds)
	}

	// 添加分页限制
	if count > 0 {
		query = query.Limit(int(count))
	}

	var equipments []*tbaseequipment.TBaseEquipment
	if err := query.Find(&equipments).Error; err != nil {
		return nil, err
	}
	return equipments, nil
}

func (r *equipmentRepository) QueryBoundEquipmentList(c *gin.Context, dto equipment.QueryBoundEquipmentListDTO, ids []int32) ([]*equipment.EquipmentPageVO, int, error) {
	db := r.db.WithContext(c).Table("t_base_equipment equipment").
		Select(`
			equipment.mrid, equipment.name, equipment.alias_name, equipment.description, equipment.path_name, equipment.path_alias_name,
			equipment.equipment_type, equipment.aggregate, equipment.normally_service_flag, equipment.model, equipment.manufacturer,
			equipment.madein, equipment.production_num, equipment.production_date, equipment.phyasset_id, equipment.position_x,
			equipment.position_y, equipment.station_mrid, equipment.voltage_level_mrid, equipment.bay_mrid, equipment.region_mrid,
			equipment.cabinet_mrid, equipment.profession_type, equipment.subregion_mrid, equipment.fw_check_flag, equipment.prefix,
			equipment.parent_mrid, equipment.system_type, equipment.fw_mrid, equipment.area_mrid, equipment.equipment_smalltype as equipment_small_type,
			equipment.feeder_mrid, equipment.power_area_mrid, equipment.power_grid_mrid, equipment.power_grid_unit_mrid,
			equipment.radio_area_mrid, equipment.electricity_user_mrid, equipment.voltage_base_mrid, equipment.rtu_mrid,
			equipment.operation_status, equipment.convergence_model, equipment.operation_time, equipment.down_time,
			equipment.object_case_flag, equipment.ledger_case_flag, equipment.master, equipment.ip, equipment.mainboard_manufacturer,
			equipment.manage_unit, equipment.chip_serial_num, equipment.sn_id, equipment.active, equipment.esn, equipment.created_at,
			equipment.updated_at, equipment.debug_state, equipment.parent_node, equipment.superior_unit_equip_id,
			equipment.main_transformer_id, equipment.asset_id,
			et.name as equipment_type_description
		`).
		Joins("LEFT JOIN t_base_equipment_type et ON equipment.equipment_type = et.id")

	// 1. 基础条件
	if dto.StationMrid != "" {
		db = db.Where("equipment.station_mrid = ?", dto.StationMrid)
	}
	if dto.FeederMrid != "" {
		db = db.Where("equipment.feeder_mrid = ?", dto.FeederMrid)
	}
	if dto.RadioAreaMrid != "" {
		db = db.Where("equipment.radio_area_mrid = ?", dto.RadioAreaMrid)
	}
	if dto.RtuMrid != "" {
		db = db.Where("equipment.rtu_mrid = ?", dto.RtuMrid)
	}
	// 2. 【关键】isBound 判断（对应 <choose><when>）
	if dto.IsBound != nil {
		if *dto.IsBound == 0 {
			db = db.Where("equipment.parent_mrid IS NULL OR equipment.parent_mrid = ?", "")
		} else if *dto.IsBound == 1 {
			db = db.Where("equipment.parent_mrid IS NOT NULL AND equipment.parent_mrid != ?", "")
		}
	}
	// 3. 关键词模糊
	if dto.Keyword != "" {
		db = db.Where("equipment.name LIKE ? OR equipment.mrid LIKE ?", dto.Keyword, dto.Keyword)
	}

	// 4. 设备类型
	if dto.EquipmentType != nil {
		db = db.Where("equipment.equipment_type = ?", *dto.EquipmentType)
	}

	// 5. 设备类型 IN
	if len(ids) > 0 {
		db = db.Where("equipment.equipment_type IN (?)", ids)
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

	var results []*equipment.EquipmentPageVO
	if err := db.Order("equipment.updated_at DESC").
		Limit(int(rows)).
		Offset(int(offset)).
		Scan(&results).Error; err != nil {
		return nil, 0, err
	}
	if results == nil {
		results = []*equipment.EquipmentPageVO{}
	}
	return results, int(total), nil
}

func (r *equipmentRepository) GetListByTypes(c *gin.Context, dto equipment.GetListByTypesDTO) ([]*tbaseequipment.TBaseEquipment, error) {
	var list []*tbaseequipment.TBaseEquipment
	db := r.db.WithContext(c).Model(&tbaseequipment.TBaseEquipment{}).Select("mrid", "name", "equipment_type", "equipment_smalltype as equipment_small_type", "station_mrid", "feeder_mrid", "radio_area_mrid")
	if len(dto.Types) > 0 {
		db = db.Where("equipment_type IN ?", dto.Types)
	}
	if dto.StationMrid != "" {
		db = db.Where("station_mrid = ?", dto.StationMrid)
	}
	if dto.FeederMrid != "" {
		db = db.Where("feeder_mrid = ?", dto.FeederMrid)
	}
	if dto.RadioAreaMrid != "" {
		db = db.Where("radio_area_mrid = ?", dto.RadioAreaMrid)
	}
	err := db.Find(&list).Error
	if err != nil {
		return nil, err
	}
	return list, err
}

func (r *equipmentRepository) GetBreakerByFeeders(c *gin.Context, feeders []string) ([]*tbaseequipment.TBaseEquipment, error) {
	var list []*tbaseequipment.TBaseEquipment
	db := r.db.WithContext(c).Model(&tbaseequipment.TBaseEquipment{}).Select("mrid", "name")
	db = db.Where("feeder_mrid IN ?", feeders)
	db = db.Where("equipment_type = ?", 10007)
	db = db.Where("parent_mrid IS NOT NULL and parent_mrid != ?", "")
	err := db.Find(&list).Error
	return list, err
}

func (r *equipmentRepository) GetExcelExportList(c *gin.Context, types []int64, stationMrid string) ([]*tbaseequipment.TBaseEquipment, error) {
	var list []*tbaseequipment.TBaseEquipment
	db := r.db.WithContext(c).Model(&tbaseequipment.TBaseEquipment{})
	if len(types) > 0 {
		db = db.Where("equipment_type IN ?", types)
	}
	if stationMrid != "" {
		db = db.Where("station_mrid = ?", stationMrid)
	}
	err := db.Find(&list).Error
	if err != nil {
		return nil, err
	}
	return list, err
}

func (r *equipmentRepository) QueryTerminalOneLedger(c *gin.Context, dto equipment.QueryEquipmentDTO, equipmentTypes []int64) ([]*equipment.TerminalSecondLedgerVO, error) {
	var res []*equipment.TerminalSecondLedgerVO

	db := r.db.WithContext(c).Table("t_base_equipment equipment").
		// 左连接父设备
		Joins("LEFT JOIN t_base_equipment AS equipment_parent ON equipment.parent_mrid = equipment_parent.mrid").
		// 所有查询字段 + 别名（严格对应 VO）
		Select(`
			equipment.mrid AS equipment_mrid,
			equipment.name AS equipment_name,
			equipment.equipment_type AS equipment_type,
			equipment.equipment_smalltype AS equipment_small_type,
			equipment.feeder_mrid AS feeder_mrid,
			equipment.radio_area_mrid AS radio_area_mrid,
			equipment.station_mrid AS station_mrid,
			equipment.subregion_mrid AS subregion_mrid,
			equipment_parent.debug_state AS debug_state,
			equipment_parent.operation_time AS operation_time,
			equipment.parent_mrid AS terminal_equipment_id,
			equipment_parent.name AS terminal_equipment_name,
			equipment_parent.equipment_type AS second_equipment_type,
			equipment_parent.equipment_smalltype AS second_equipment_small_type
		`).
		// 必选条件：parent_mrid 非空
		Where("equipment.parent_mrid IS NOT NULL AND equipment.parent_mrid != ?", "")

	// 动态条件
	if len(equipmentTypes) > 0 {
		db = db.Where("equipment.equipment_type IN (?)", equipmentTypes)
	}
	if dto.StationMrid != "" {
		db = db.Where("equipment.station_mrid = ?", dto.StationMrid)
	}
	if dto.SubregionMrid != "" {
		db = db.Where("equipment.subregion_mrid = ?", dto.SubregionMrid)
	}
	if dto.RadioAreaMrid != "" {
		db = db.Where("equipment.radio_area_mrid = ?", dto.RadioAreaMrid)
	}
	if dto.FeederMrid != "" {
		db = db.Where("equipment.feeder_mrid = ?", dto.FeederMrid)
	}

	// 查询并映射到 VO
	err := db.Find(&res).Error
	return res, err
}

func (r *equipmentRepository) QueryTerminalSecondLedger(c *gin.Context, dto equipment.QueryEquipmentDTO, equipmentTwoTypes []int64) ([]*equipment.EquipmentPageVO, error) {
	var list []*equipment.EquipmentPageVO

	// 构建完整查询
	db := r.db.WithContext(c).Table("t_base_equipment equipment").
		Select(`
			equipment.mrid, equipment.name, equipment.alias_name, equipment.description, equipment.path_name, equipment.path_alias_name,
			equipment.equipment_type, equipment.aggregate, equipment.normally_service_flag, equipment."model", equipment.manufacturer,
			equipment.madein, equipment.production_num, equipment.production_date, equipment.phyasset_id, equipment.position_x,
			equipment.position_y, equipment.station_mrid, equipment.voltage_level_mrid, equipment.bay_mrid, equipment.region_mrid,
			equipment.cabinet_mrid, equipment.profession_type, equipment.subregion_mrid, equipment.fw_check_flag, equipment.prefix,
			equipment.parent_mrid, equipment.system_type, equipment.fw_mrid, equipment.area_mrid, equipment.equipment_smalltype as equipment_small_type,
			equipment.feeder_mrid, equipment.power_area_mrid, equipment.power_grid_mrid, equipment.power_grid_unit_mrid,
			equipment.radio_area_mrid, equipment.electricity_user_mrid, equipment.voltage_base_mrid, equipment.rtu_mrid,
			equipment.operation_status, equipment.convergence_model, equipment.operation_time, equipment.down_time,
			equipment.object_case_flag, equipment.ledger_case_flag, equipment.master, equipment.ip, equipment.mainboard_manufacturer,
			equipment.manage_unit, equipment.chip_serial_num, equipment.sn_id, equipment.active, equipment.esn, equipment.created_at,
			equipment.updated_at, equipment.debug_state, equipment.parent_node, equipment.superior_unit_equip_id,
			equipment.main_transformer_id, equipment.asset_id,
			et.name as equipment_type_description,
			ets.name as equipment_small_type_description
		`).
		// 左连接 设备类型表
		Joins("LEFT JOIN t_base_equipment_type et ON equipment.equipment_type = et.id").
		// 左连接 设备小类表
		Joins("LEFT JOIN t_base_equipment_smalltype ets ON equipment.equipment_smalltype = ets.id")

	// 动态条件
	// 1. 设备类型 IN 查询
	if len(equipmentTwoTypes) > 0 {
		db = db.Where("equipment.equipment_type IN (?)", equipmentTwoTypes)
	}

	// 2. 变电站 mrid
	if dto.StationMrid != "" {
		db = db.Where("equipment.station_mrid = ?", dto.StationMrid)
	}

	// 3. 子区域 mrid
	if dto.SubregionMrid != "" {
		db = db.Where("equipment.subregion_mrid = ?", dto.SubregionMrid)
	}

	// 4. 台区 mrid
	if dto.RadioAreaMrid != "" {
		db = db.Where("equipment.radio_area_mrid = ?", dto.RadioAreaMrid)
	}

	// 5. 馈线 mrid
	if dto.FeederMrid != "" {
		db = db.Where("equipment.feeder_mrid = ?", dto.FeederMrid)
	}

	// 执行查询
	err := db.Find(&list).Error
	return list, err
}

func (r *equipmentRepository) UpdateObjectModel(c *gin.Context, model string, mrids []string) (bool, error) {
	if mrids == nil || len(mrids) == 0 {
		return false, errors.New("更新的ID列表为空")
	}
	db := r.db.WithContext(c).Model(&tbaseequipment.TBaseEquipment{}).Where("mrid IN ?", mrids).Update("object_model", model)
	if db.Error != nil {
		return false, db.Error
	}
	return true, nil
}

func (r *equipmentRepository) PageOneNoParent(c *gin.Context, dto equipment.QueryEquipmentDTO, equipmentTypes []int64) ([]*equipment.EquipmentPageVO, int, error) {
	// 主查询 + 关联表 + 所有字段
	db := r.db.WithContext(c).Table("t_base_equipment equipment").
		Select(`
			equipment.mrid, equipment.name, equipment.alias_name, equipment.description, equipment.path_name, equipment.path_alias_name,
			equipment.equipment_type, equipment.aggregate, equipment.normally_service_flag, equipment."model", equipment.manufacturer,
			equipment.madein, equipment.production_num, equipment.production_date, equipment.phyasset_id, equipment.position_x,
			equipment.position_y, equipment.station_mrid, equipment.voltage_level_mrid, equipment.bay_mrid, equipment.region_mrid,
			equipment.cabinet_mrid, equipment.profession_type, equipment.subregion_mrid, equipment.fw_check_flag, equipment.prefix,
			equipment.parent_mrid, equipment.system_type, equipment.fw_mrid, equipment.area_mrid, equipment.equipment_smalltype as equipment_small_type,
			equipment.feeder_mrid, equipment.power_area_mrid, equipment.power_grid_mrid, equipment.power_grid_unit_mrid,
			equipment.radio_area_mrid, equipment.electricity_user_mrid, equipment.voltage_base_mrid, equipment.rtu_mrid,
			equipment.operation_status, equipment.convergence_model, equipment.operation_time, equipment.down_time,
			equipment.object_case_flag, equipment.ledger_case_flag, equipment.master, equipment.ip, equipment.mainboard_manufacturer,
			equipment.manage_unit, equipment.chip_serial_num, equipment.sn_id, equipment.active, equipment.esn, equipment.created_at,
			equipment.updated_at, equipment.debug_state, equipment.parent_node, equipment.superior_unit_equip_id,
			equipment.main_transformer_id, equipment.asset_id,
			equipment_parent.name as parent_name,
			et.name as equipment_type_description
		`).
		// 左关联 父设备
		Joins("LEFT JOIN t_base_equipment AS equipment_parent ON equipment.parent_mrid = equipment_parent.mrid").
		// 左关联 设备类型
		Joins("LEFT JOIN t_base_equipment_type et ON equipment.equipment_type = et.id").
		// 核心条件：parent_mrid 为空
		Where("(equipment.parent_mrid IS NULL OR equipment.parent_mrid = '')")

	// 动态条件
	if len(equipmentTypes) > 0 {
		db = db.Where("equipment.equipment_type IN (?)", equipmentTypes)
	}
	if dto.StationMrid != "" {
		db = db.Where("equipment.station_mrid = ?", dto.StationMrid)
	}
	if dto.SubregionMrid != "" {
		db = db.Where("equipment.subregion_mrid = ?", dto.SubregionMrid)
	}
	if dto.RadioAreaMrid != "" {
		db = db.Where("equipment.radio_area_mrid = ?", dto.RadioAreaMrid)
	}
	if dto.FeederMrid != "" {
		db = db.Where("equipment.feeder_mrid = ?", dto.FeederMrid)
	}
	if dto.SnId != "" {
		db = db.Where("equipment.sn_id LIKE ?", dto.SnId)
	}
	if dto.EquipmentType != nil && *dto.EquipmentType != 0 {
		db = db.Where("equipment.equipment_type = ?", *dto.EquipmentType)
	}
	// 小类型为空 条件
	if dto.EquipmentType != nil && *dto.EquipmentType != 0 && dto.EquipmentSmallType == nil {
		db = db.Where("(equipment.equipment_smalltype IS NULL OR equipment.equipment_smalltype = ?)", "")
	}
	if dto.EquipmentSmallType != nil && *dto.EquipmentSmallType != 0 {
		db = db.Where("equipment.equipment_smalltype = ?", *dto.EquipmentSmallType)
	}
	if dto.ParentMrid != "" {
		db = db.Where("equipment.parent_mrid = ?", dto.ParentMrid)
	}
	// 关键词模糊查询
	if dto.Keyword != "" {
		keyword := "%" + dto.Keyword + "%"
		db = db.Where(`
			equipment.name LIKE ? 
			OR equipment.mrid LIKE ? 
			OR equipment.description LIKE ? 
			OR equipment.prefix LIKE ?
		`, keyword, keyword, keyword, keyword)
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

	var results []*equipment.EquipmentPageVO
	if err := db.Order("equipment.mrid DESC").
		Limit(int(rows)).
		Offset(int(offset)).
		Scan(&results).Error; err != nil {
		return nil, 0, err
	}
	if results == nil {
		results = []*equipment.EquipmentPageVO{}
	}
	return results, int(total), nil
}

func (r *equipmentRepository) QueryAllMicroSwitch(c *gin.Context, dto equipment.QueryEquipmentDTO) ([]*tbaseequipment.TBaseEquipment, error) {
	db := r.db.WithContext(c).Model(&tbaseequipment.TBaseEquipment{}).
		Select("mrid", "name")
	if dto.SubregionMrid != "" {
		db = db.Where("subregion_mrid = ?", dto.SubregionMrid)
	}
	if dto.StationMrid != "" {
		db = db.Where("station_mrid = ?", dto.StationMrid)
	}
	if dto.FeederMrid != "" {
		db = db.Where("feeder_mrid = ?", dto.FeederMrid)
	}
	if dto.EquipmentSmallType != nil && *dto.EquipmentSmallType != 0 {
		db = db.Where("equipment_small_type = ?", dto.EquipmentSmallType)
	}
	if dto.Keyword != "" {
		db = db.Where("name LIKE ? OR mrid LIKE ?", "%"+dto.Keyword+"%", "%"+dto.Keyword+"%")
	}
	var list []*tbaseequipment.TBaseEquipment
	err := db.Find(&list).Error
	return list, err
}

func (r *equipmentRepository) QuerySeconEquipmentHaveOne(c *gin.Context, dto equipment.QueryEquipmentDTO) ([]*tbaseequipment.TBaseEquipment, error) {
	var res []*tbaseequipment.TBaseEquipment

	// 1. 构建子查询：查询所有 parent_mrid（一次设备，class=1）
	subQuery := r.db.WithContext(c).
		Table("t_base_equipment p").
		Select("DISTINCT p.parent_mrid").
		Joins("JOIN t_base_equipment_type et1 ON p.equipment_type = et1.id").
		Where("et1.equipment_class = ?", 1).
		Where("p.parent_mrid IS NOT NULL AND p.parent_mrid != ?", "")

	// 2. 主查询：二次设备（class=2）
	db := r.db.WithContext(c).
		Table("t_base_equipment e").
		Select(`
			e.mrid,
			e.name,
			e.equipment_type,
			e.equipment_smalltype,
			e.description,
			e.station_mrid,
			e.feeder_mrid,
			e.radio_area_mrid,
			e.subregion_mrid,
			e.region_mrid,
			e.parent_mrid,
			e.rtu_mrid
		`).
		// 关联设备类型，二次设备 class=2
		Joins("JOIN t_base_equipment_type et2 ON e.equipment_type = et2.id").
		Where("et2.equipment_class = ?", 2).
		// 父ID在子查询中
		Where("e.mrid IN (?)", subQuery)

	// 3. 动态条件
	if dto.StationMrid != "" {
		db = db.Where("e.station_mrid = ?", dto.StationMrid)
	}
	if dto.FeederMrid != "" {
		db = db.Where("e.feeder_mrid = ?", dto.FeederMrid)
	}
	if dto.SubregionMrid != "" {
		db = db.Where("e.subregion_mrid = ?", dto.SubregionMrid)
	}
	if dto.RegionMrid != "" {
		db = db.Where("e.region_mrid = ?", dto.RegionMrid)
	}

	// 模糊查询 keyword
	if dto.Keyword != "" {
		db = db.Where("e.name LIKE ? OR e.mrid LIKE ?", "%"+dto.Keyword+"%", "%"+dto.Keyword+"%")
	}

	// 执行查询
	err := db.Find(&res).Error
	return res, err
}

func (r *equipmentRepository) ListAllBindSecondEquipment(c *gin.Context, feederMrids []string) ([]*tbaseequipment.TBaseEquipment, error) {
	var list []*tbaseequipment.TBaseEquipment

	db := r.db.WithContext(c).Table("t_base_equipment e1").
		// 关联条件 e1.rtu_mrid = e2.mrid
		Joins("JOIN t_base_equipment e2 ON e1.rtu_mrid = e2.mrid").
		// 查询字段
		Select("e1.mrid, e1.name, e1.rtu_mrid, e1.equipment_type, e1.equipment_smalltype, e1.object_case").
		// 条件：rtu_mrid != 自己 mrid
		Where("e1.rtu_mrid != e1.mrid")

	// 条件：feederMrids 不为空则 in 查询
	if len(feederMrids) > 0 {
		db = db.Where("e1.feeder_mrid IN (?)", feederMrids)
	}

	// 查询
	err := db.Find(&list).Error
	return list, err
}

func (r *equipmentRepository) QueryCourtsScuId(c *gin.Context, courtsId string, scuEquipmentTypeIds []int64, scuSmallTypeIds []int64) ([]*tbaseequipment.TBaseEquipment, error) {
	db := r.db.WithContext(c).Model(&tbaseequipment.TBaseEquipment{}).
		Select("mrid", "name")

	if courtsId != "" {
		db = db.Where("radio_area_mrid IN (?)", courtsId)
	}
	if len(scuEquipmentTypeIds) > 0 {
		db = db.Where("equipment_type IN (?)", scuEquipmentTypeIds)
	}
	if len(scuSmallTypeIds) > 0 {
		db = db.Where("equipment_small_type IN (?)", scuSmallTypeIds)
	}

	var list []*tbaseequipment.TBaseEquipment
	err := db.Find(&list).Error
	return list, err
}

func (r *equipmentRepository) ListSecondEquipment(c *gin.Context, parentOfOneMrids []string, switchTeminalEquipmentTypeIds []int64, switchSmallTypeIds []int64) ([]*tbaseequipment.TBaseEquipment, error) {
	db := r.db.WithContext(c).Model(&tbaseequipment.TBaseEquipment{}).
		Select("mrid", "name", "ledger_case", "active")

	if len(parentOfOneMrids) > 0 {
		db = db.Where("mrid IN (?)", parentOfOneMrids)
	}
	if len(switchTeminalEquipmentTypeIds) > 0 {
		db = db.Where("equipment_type IN (?)", switchTeminalEquipmentTypeIds)
	}
	if len(switchSmallTypeIds) > 0 {
		db = db.Where("equipment_small_type IN (?)", switchSmallTypeIds)
	}

	var list []*tbaseequipment.TBaseEquipment
	err := db.Find(&list).Error
	return list, err
}

func (r *equipmentRepository) ListOneEquipment(c *gin.Context, mrid string, specialType bool, isFilterSecondEmpty bool, equipmentType int) ([]*tbaseequipment.TBaseEquipment, error) {
	// 1. 构建基础查询（只查询需要的字段，和 Java 保持一致）
	db := r.db.WithContext(c).Model(&tbaseequipment.TBaseEquipment{}).
		Select("mrid", "name", "ledger_case", "parent_mrid", "radio_area_mrid", "station_mrid")

	// 2. 核心条件：根据是否特殊类型，匹配 馈线ID / 区域ID
	if !specialType {
		db = db.Where("feeder_mrid = ?", mrid)
	} else {
		db = db.Where("area_mrid = ?", mrid)
	}

	// 3. 过滤 parent_mrid 非空（Java：isNotNull + ne("")）
	// 注释：你 Java 里的 filterSecondEmpty 这里默认启用，如需做成参数告诉我
	if isFilterSecondEmpty {
		db = db.Where("parent_mrid IS NOT NULL AND parent_mrid != ?", "")
	}

	// 4. 设备类型 = 传入的 equipmentType
	if equipmentType != 0 {
		db = db.Where("equipment_type = ?", equipmentType)
	}

	// 5. 查询单条（Find 查列表，First 查第一条）
	var res []*tbaseequipment.TBaseEquipment
	err := db.Find(&res).Error
	if err != nil {
		return nil, err
	}

	return res, nil
}

func (r *equipmentRepository) BatchAdd(c *gin.Context, add []*tbaseequipment.TBaseEquipment) (bool, error) {
	res := r.db.WithContext(c).Create(add)
	return res.Error == nil, res.Error
}

func (r *equipmentRepository) BatchCreateOrUpdate(c *gin.Context, add []*tbaseequipment.TBaseEquipment) (bool, error) {
	// 1. 参数验证
	if len(add) == 0 {
		return false, errors.New("数据列表不能为空")
	}
	// 2. 验证必填字段
	for i, equipmentEntity := range add {
		if equipmentEntity.Mrid == "" {
			return false, fmt.Errorf("第%d条数据MRID不能为空", i+1)
		}
		if equipmentEntity.Name == "" {
			return false, fmt.Errorf("第%d条数据名称不能为空", i+1)
		}
	}
	// 3. 开启事务
	tx := r.db.WithContext(c).Begin()
	if tx.Error != nil {
		return false, fmt.Errorf("开启事务失败: %w", tx.Error)
	}
	// 确保事务回滚
	defer func() {
		if r := recover(); r != nil {
			tx.Rollback()
		}
	}()
	// 5. 批量 Upsert
	err := tx.Clauses(clause.OnConflict{
		Columns: []clause.Column{{Name: "mrid"}}, // 根据 MRID 判断冲突
		DoUpdates: clause.AssignmentColumns([]string{
			"name", "alias_name", "description", "path_name", "path_alias_name",
			"equipment_type", "aggregate", "normally_service_flag",
			"model", "manufacturer", "madein", "production_num", "production_date", "phyasset_id",
			"position_x", "position_y",
			"station_mrid", "voltage_level_mrid", "bay_mrid", "region_mrid", "cabinet_mrid",
			"profession_type", "subregion_mrid", "fw_check_flag", "prefix", "parent_mrid",
			"system_type", "fw_mrid", "area_mrid",
			"equipment_smalltype", "feeder_mrid", "power_area_mrid", "power_grid_mrid", "power_grid_unit_mrid",
			"radio_area_mrid", "electricity_user_mrid", "voltage_base_mrid", "rtu_mrid",
			"operation_status", "convergence_model", "operation_time", "down_time",
			"object_case_flag", "ledger_case_flag", "master", "ip",
			"mainboard_manufacturer", "manage_unit", "chip_serial_num", "sn_id",
			"active", "esn", "debug_state", "parent_node",
			"superior_unit_equip_id", "main_transformer_id", "asset_id",
		}),
	}).CreateInBatches(add, 200).Error // 每批200条
	if err != nil {
		tx.Rollback()
		return false, fmt.Errorf("批量保存失败: %w", err)
	}
	// 6. 提交事务
	if err := tx.Commit().Error; err != nil {
		return false, fmt.Errorf("提交事务失败: %w", err)
	}
	return true, nil
}

func (r *equipmentRepository) GetAllMrid(c *gin.Context) []*string {
	var result []*string
	r.db.WithContext(c).Model(&tbaseequipment.TBaseEquipment{}).Pluck("mrid", &result)
	return result
}

func (r *equipmentRepository) ListByMridList(c *gin.Context, dto equipment.EquipmentQueryDTO, list []int32) ([]*equipment.EquipmentVO, error) {
	// 1. 构建查询：排除 object_case、ledger_case 两个大字段
	table := r.db.WithContext(c).Model(&tbaseequipment.TBaseEquipment{}).
		Select("*").
		Omit("object_case", "ledger_case") // 关键：排除不查的大字段

	// 2. 动态条件 eq
	if dto.StationMrid != "" {
		table.Where("station_mrid = ?", dto.StationMrid)
	}
	if dto.BayMrid != "" {
		table.Where("bay_mrid = ?", dto.BayMrid)
	}
	if dto.EquipmentType != nil && *dto.EquipmentType != 0 {
		table.Where("equipment_type = ?", dto.EquipmentType)
	}
	if dto.EquipmentSmallType != nil && *dto.EquipmentSmallType != 0 {
		table.Where("equipment_small_type = ?", dto.EquipmentSmallType)
	}
	if dto.VoltageBaseMrid != "" {
		table.Where("voltage_base_mrid = ?", dto.VoltageBaseMrid)
	}
	if dto.ProfessionType != nil && *dto.ProfessionType != 0 {
		table.Where("profession_type = ?", dto.ProfessionType)
	}
	if dto.RegionMrid != "" {
		table.Where("region_mrid = ?", dto.RegionMrid)
	}
	if dto.SubregionMrid != "" {
		table.Where("subregion_mrid = ?", dto.SubregionMrid)
	}
	if dto.FeederMrid != "" {
		table.Where("feeder_mrid = ?", dto.FeederMrid)
	}
	if dto.AreaMrid != "" {
		table.Where("power_area_mrid = ?", dto.AreaMrid)
	}
	if dto.GridMrid != "" {
		table.Where("power_grid_mrid = ?", dto.GridMrid)
	}
	if dto.GridUnitMrid != "" {
		table.Where("power_grid_unit_mrid = ?", dto.GridUnitMrid)
	}
	if dto.RadioAreaMrid != "" {
		table.Where("radio_area_mrid = ?", dto.RadioAreaMrid)
	}
	if dto.ElectricityUserMrid != "" {
		table.Where("electricity_user_mrid = ?", dto.ElectricityUserMrid)
	}
	if dto.Ip != "" {
		table.Where("ip = ?", dto.Ip)
	}
	// 3. in 查询：equipmentClassList 非空才拼接
	if len(list) > 0 {
		table.Where("equipment_type IN (?)", list)
	}

	keyword := dto.Keyword
	if keyword != "" {
		like := "%" + keyword + "%"
		table.Where("name LIKE ? or prefix LIKE ? or description LIKE ?", like, like, like)
	}

	// 5. 执行查询并映射到 VO
	var result []*equipment.EquipmentVO
	err := table.Find(&result).Error
	if err != nil {
		return nil, err
	}
	return result, nil
}

func (r *equipmentRepository) PageVO(c *gin.Context, mrid string) (*equipment.EquipmentPageVO, error) {
	query := r.db.WithContext(c).
		Table("t_base_equipment AS equipment").
		Joins("LEFT JOIN t_base_station AS station ON equipment.station_mrid = station.mrid").
		Joins("LEFT JOIN t_base_region AS region ON equipment.region_mrid = region.mrid").
		Joins("LEFT JOIN t_base_subregion AS subregion ON equipment.subregion_mrid = subregion.mrid").
		Joins("LEFT JOIN t_base_voltage_level AS voltage_level ON equipment.voltage_level_mrid = voltage_level.mrid").
		Joins("LEFT JOIN t_base_profession_type AS profession_type ON equipment.profession_type = profession_type.id").
		Joins("LEFT JOIN t_base_equipment_type AS equipment_type ON equipment.equipment_type = equipment_type.id").
		Joins("LEFT JOIN t_base_equipment_area AS equipment_area ON equipment.area_mrid = equipment_area.mrid").
		Joins("LEFT JOIN t_base_feeder AS feeder ON equipment.feeder_mrid = feeder.mrid").
		Joins("LEFT JOIN t_base_radio_area AS baseRadioArea ON equipment.radio_area_mrid = baseRadioArea.mrid")

	// 完整 SELECT 字段（和XML完全一致）
	query = query.Select(`
		equipment.mrid,equipment.name,equipment.alias_name,equipment.description,equipment.path_name,equipment.path_alias_name,equipment.equipment_type,equipment.aggregate,
		equipment.normally_service_flag,equipment."model",equipment.manufacturer,equipment.madein,equipment.production_num,equipment.production_date,equipment.phyasset_id,
		equipment.position_x,equipment.position_y,equipment.station_mrid,equipment.voltage_level_mrid,equipment.bay_mrid,equipment.region_mrid,equipment.cabinet_mrid,
		equipment.profession_type,equipment.subregion_mrid,equipment.fw_check_flag,equipment.prefix,equipment.parent_mrid,equipment.system_type,equipment.fw_mrid,
		equipment.area_mrid,equipment.equipment_smalltype as equipment_small_type,equipment.feeder_mrid,equipment.power_area_mrid,equipment.power_grid_mrid,equipment.power_grid_unit_mrid,
		equipment.radio_area_mrid,equipment.electricity_user_mrid,equipment.voltage_base_mrid,equipment.rtu_mrid,equipment.operation_status,equipment.convergence_model,
		equipment.operation_time,equipment.down_time,equipment.object_case_flag,equipment.ledger_case_flag,equipment.master,equipment.ip,equipment.mainboard_manufacturer,equipment.manage_unit,
		equipment.chip_serial_num,equipment.sn_id,equipment.active,equipment.esn,equipment.created_at,equipment.updated_at,equipment.debug_state,equipment.parent_node,equipment.superior_unit_equip_id,equipment.main_transformer_id,equipment.asset_id,
		region.description AS region_description,
		subregion.description AS subregion_description,
		subregion.name AS subregion_name,
		voltage_level.description AS voltage_level_description,
		station.description AS station_description,
		station.name AS station_name,
		profession_type.description AS profession_type_description,
		equipment_type.description AS equipment_type_description,
		(select id from t_base_equipment_class where id=equipment_type.equipment_class) AS equipment_class,
		(select description from t_base_equipment_class where id=equipment_type.equipment_class) AS equipment_class_description,
		feeder.name AS feeder_name,
		baseRadioArea.name AS radio_area_name,
		equipment_area.name AS area_name
	`)

	// 条件：根据 mrid 查询
	if mrid != "" {
		query = query.Where("equipment.mrid = ?", mrid)
	}

	// 查询单条数据
	var vo equipment.EquipmentPageVO
	err := query.First(&vo).Error
	if err != nil {
		return nil, err
	}
	return &vo, nil
}

func (r *equipmentRepository) PageSecondNew(c *gin.Context, dto *equipment.EquipmentQueryNewDTO, list []int32) ([]*equipment.EquipmentPageVO, int, error) {
	query := r.db.WithContext(c).
		Table("t_base_equipment as equipment").
		Joins("LEFT JOIN t_base_equipment AS equipment_parent ON equipment.parent_mrid = equipment_parent.mrid " +
			"LEFT JOIN t_base_equipment_type et ON equipment.equipment_type = et.id " +
			"LEFT JOIN t_base_profession_type AS profession_type ON equipment.profession_type = profession_type.id")
	query = query.Select("equipment.mrid,equipment.name,equipment.alias_name,equipment.description,equipment.path_name,equipment.path_alias_name,equipment.equipment_type,equipment.aggregate,equipment.normally_service_flag,equipment.\"model\",equipment.manufacturer,equipment.madein,equipment.production_num,equipment.production_date,equipment.phyasset_id," +
		"equipment.position_x,equipment.position_y,equipment.station_mrid,equipment.voltage_level_mrid,equipment.bay_mrid,equipment.region_mrid,equipment.cabinet_mrid,equipment.profession_type,equipment.subregion_mrid,equipment.fw_check_flag,equipment.prefix,equipment.parent_mrid,equipment.system_type,equipment.fw_mrid,equipment.area_mrid," +
		"equipment.equipment_smalltype as equipment_small_type,equipment.feeder_mrid,equipment.power_area_mrid,equipment.power_grid_mrid,equipment.power_grid_unit_mrid,equipment.radio_area_mrid,equipment.electricity_user_mrid,equipment.voltage_base_mrid,equipment.rtu_mrid,equipment.operation_status,equipment.convergence_model,equipment.operation_time,equipment.down_time," +
		"equipment.object_case_flag,equipment.ledger_case_flag,equipment.master,equipment.ip,equipment.mainboard_manufacturer,equipment.manage_unit,equipment.chip_serial_num,equipment.sn_id,equipment.active,equipment.esn,equipment.created_at,equipment.updated_at,equipment.debug_state,equipment.parent_node,equipment.superior_unit_equip_id,equipment.main_transformer_id,equipment.asset_id," +
		"equipment_parent.name as parent_name, et.name as equipment_type_description, profession_type.description as profession_type_description")

	// ===================== 动态条件拼接（和XML完全一致） =====================
	// 设备类型列表 IN
	if len(list) > 0 {
		query = query.Where("equipment.equipment_type IN (?)", list)
	}
	// 站点
	if dto.StationMrid != "" {
		query = query.Where("equipment.station_mrid = ?", dto.StationMrid)
	}
	// 子区域
	if dto.SubregionMrid != "" {
		query = query.Where("equipment.subregion_mrid = ?", dto.SubregionMrid)
	}
	// 无线区域
	if dto.RadioAreaMrid != "" {
		query = query.Where("equipment.radio_area_mrid = ?", dto.RadioAreaMrid)
	}
	// 馈线
	if dto.FeederMrid != "" {
		query = query.Where("equipment.feeder_mrid = ?", dto.FeederMrid)
	}
	// 设备类型
	if dto.EquipmentType != nil && *dto.EquipmentType != 0 {
		query = query.Where("equipment.equipment_type = ?", dto.EquipmentType)
	}
	// 设备子类型
	if dto.EquipmentSmallType != nil && *dto.EquipmentSmallType != 0 {
		query = query.Where("equipment.equipment_smalltype = ?", dto.EquipmentSmallType)
	}
	// RTU
	if dto.RtuMrid != "" {
		query = query.Where("equipment.rtu_mrid = ?", dto.RtuMrid)
	}
	// 关键词多字段模糊查询
	if dto.Keyword != "" {
		kw := "%" + dto.Keyword + "%"
		query = query.Where("equipment.name LIKE ? OR equipment.mrid LIKE ?OR equipment.description LIKE ? OR equipment.prefix LIKE ? ", kw, kw, kw, kw)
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

	var results []*equipment.EquipmentPageVO
	if err := query.Order("equipment.mrid DESC").
		Limit(int(rows)).
		Offset(int(offset)).
		Scan(&results).Error; err != nil {
		return nil, 0, err
	}
	if results == nil {
		results = []*equipment.EquipmentPageVO{}
	}
	return results, int(total), nil
}

func (r *equipmentRepository) PageOneNew(c *gin.Context, dto *equipment.EquipmentQueryNewDTO, list []int32) ([]*equipment.EquipmentPageVO, int, error) {
	query := r.db.WithContext(c).
		Table("t_base_equipment as equipment").
		Joins("LEFT JOIN t_base_equipment AS ep ON equipment.parent_mrid = ep.mrid " +
			"LEFT JOIN t_base_equipment_type et on equipment.equipment_type = et.id")
	query = query.Select("equipment.mrid,equipment.name,equipment.alias_name,equipment.description,equipment.path_name,equipment.path_alias_name,equipment.equipment_type,equipment.aggregate,equipment.normally_service_flag,equipment.\"model\",equipment.manufacturer,equipment.madein,equipment.production_num,equipment.production_date,equipment.phyasset_id," +
		"equipment.position_x,equipment.position_y,equipment.station_mrid,equipment.voltage_level_mrid,equipment.bay_mrid,equipment.region_mrid,equipment.cabinet_mrid,equipment.profession_type,equipment.subregion_mrid,equipment.fw_check_flag,equipment.prefix,equipment.parent_mrid,equipment.system_type,equipment.fw_mrid,equipment.area_mrid," +
		"equipment.equipment_smalltype as equipment_small_type,equipment.feeder_mrid,equipment.power_area_mrid,equipment.power_grid_mrid,equipment.power_grid_unit_mrid,equipment.radio_area_mrid,equipment.electricity_user_mrid,equipment.voltage_base_mrid,equipment.rtu_mrid,equipment.operation_status,equipment.convergence_model,equipment.operation_time,equipment.down_time," +
		"equipment.object_case_flag,equipment.ledger_case_flag,equipment.master,equipment.ip,equipment.mainboard_manufacturer,equipment.manage_unit,equipment.chip_serial_num,equipment.sn_id,equipment.active,equipment.esn,equipment.created_at,equipment.updated_at,equipment.debug_state,equipment.parent_node,equipment.superior_unit_equip_id,equipment.main_transformer_id,equipment.asset_id," +
		"ep.name as parent_name, et.name as equipment_type_description")

	// ===================== 动态条件拼接（和XML完全一致） =====================
	// 设备类型列表 IN
	if len(list) > 0 {
		query = query.Where("equipment.equipment_type IN (?)", list)
	}
	// 站点
	if dto.StationMrid != "" {
		query = query.Where("equipment.station_mrid = ?", dto.StationMrid)
	}
	// 子区域
	if dto.SubregionMrid != "" {
		query = query.Where("equipment.subregion_mrid = ?", dto.SubregionMrid)
	}
	// 无线区域
	if dto.RadioAreaMrid != "" {
		query = query.Where("equipment.radio_area_mrid = ?", dto.RadioAreaMrid)
	}
	if dto.ElectricityUserMrid != "" {
		query = query.Where("equipment.electricity_user_mrid = ?", dto.ElectricityUserMrid)
	}
	// 馈线
	if dto.FeederMrid != "" {
		query = query.Where("equipment.feeder_mrid = ?", dto.FeederMrid)
	}
	// 序列号模糊查询
	if dto.SnId != "" {
		sn := "%" + dto.SnId + "%"
		query = query.Where("equipment.sn_id LIKE ? ", sn)
	}
	// 设备类型
	if dto.EquipmentType != nil && *dto.EquipmentType != 0 {
		query = query.Where("equipment.equipment_type = ?", dto.EquipmentType)
	}
	// 设备子类型
	if dto.EquipmentSmallType != nil && *dto.EquipmentSmallType != 0 {
		query = query.Where("equipment.equipment_smalltype = ?", dto.EquipmentSmallType)
	}
	// 父设备ID
	if dto.ParentMrid != "" {
		query = query.Where("equipment.parent_mrid = ?", dto.ParentMrid)
	}
	// 关键词多字段模糊查询
	if dto.Keyword != "" {
		kw := "%" + dto.Keyword + "%"
		query = query.Where(`(equipment.name LIKE ? 
			OR equipment.mrid LIKE ? 
			OR equipment.description LIKE ? 
			OR equipment.prefix LIKE ? )`, kw, kw, kw, kw)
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

	var results []*equipment.EquipmentPageVO
	if err := query.Order("equipment.mrid DESC").
		Limit(int(rows)).
		Offset(int(offset)).
		Scan(&results).Error; err != nil {
		return nil, 0, err
	}
	if results == nil {
		results = []*equipment.EquipmentPageVO{}
	}
	return results, int(total), nil
}

func (r *equipmentRepository) ListByQueryDTO(c *gin.Context, dto *equipment.EquipmentQueryOneDTO, list []int32) ([]*equipment.EquipmentVO, error) {
	// 1. 构建查询：排除 object_case、ledger_case 两个大字段
	table := r.db.WithContext(c).Model(&tbaseequipment.TBaseEquipment{}).
		Select("*").
		Omit("object_case", "ledger_case") // 关键：排除不查的大字段

	// 2. 动态条件 eq
	if dto.StationMrid != "" {
		table.Where("station_mrid = ?", dto.StationMrid)
	}
	if dto.BayMrid != "" {
		table.Where("bay_mrid = ?", dto.BayMrid)
	}
	if dto.EquipmentType != 0 {
		table.Where("equipment_type = ?", dto.EquipmentType)
	}
	if dto.EquipmentSmallType != nil && *dto.EquipmentSmallType != 0 {
		table.Where("equipment_small_type = ?", dto.EquipmentSmallType)
	}
	if dto.VoltageBaseMrid != "" {
		table.Where("voltage_base_mrid = ?", dto.VoltageBaseMrid)
	}
	if dto.ProfessionType != nil && *dto.ProfessionType != 0 {
		table.Where("profession_type = ?", dto.ProfessionType)
	}
	if dto.RegionMrid != "" {
		table.Where("region_mrid = ?", dto.RegionMrid)
	}
	if dto.SubregionMrid != "" {
		table.Where("subregion_mrid = ?", dto.SubregionMrid)
	}
	if dto.FeederMrid != "" {
		table.Where("feeder_mrid = ?", dto.FeederMrid)
	}
	if dto.AreaMrid != "" {
		table.Where("power_area_mrid = ?", dto.AreaMrid)
	}
	if dto.GridMrid != "" {
		table.Where("power_grid_mrid = ?", dto.GridMrid)
	}
	if dto.GridUnitMrid != "" {
		table.Where("power_grid_unit_mrid = ?", dto.GridUnitMrid)
	}
	if dto.RadioAreaMrid != "" {
		table.Where("radio_area_mrid = ?", dto.RadioAreaMrid)
	}
	if dto.ElectricityUserMrid != "" {
		table.Where("electricity_user_mrid = ?", dto.ElectricityUserMrid)
	}
	if dto.Ip != "" {
		table.Where("ip = ?", dto.Ip)
	}

	// 3. in 查询：equipmentClassList 非空才拼接
	if len(list) > 0 {
		table.Where("equipment_type IN (?)", list)
	}

	// 4. 嵌套模糊查询 nested or
	// name LIKE ? OR prefix LIKE ? OR description LIKE ?
	keyword := dto.Keyword
	if keyword != "" {
		like := "%" + keyword + "%"
		table.Where("name LIKE ? or prefix LIKE ? or description LIKE ?", like, like, like)
	}

	// 5. 执行查询并映射到 VO
	var result []*equipment.EquipmentVO
	err := table.Find(&result).Error
	if err != nil {
		return nil, err
	}
	return result, nil
}

func (r *equipmentRepository) BatchUpdate(c *gin.Context, entity tbaseequipment.TBaseEquipment, list []string, dto equipment.UpdateMarkEquipmentAndStationDTO) (bool, error) {
	// 2. 校验 mrid 列表不能为空
	if len(list) == 0 {
		return false, fmt.Errorf("mrid 列表不能为空")
	}

	// 3. 构建动态更新字段（完全对应 Java set 条件）
	updates := make(map[string]interface{})

	// ===================== 按 Java 逻辑 1:1 赋值 =====================
	// prefix
	if dto.MarkPrefix && entity.Prefix != nil && *entity.Prefix != "" {
		updates["prefix"] = entity.Prefix
	}
	// station_mrid
	if dto.MarkStationMrid && entity.StationMrid != "" {
		updates["station_mrid"] = entity.StationMrid
	}
	// subregion_mrid
	if dto.MarkStationMrid && entity.SubregionMrid != nil && *entity.SubregionMrid != "" {
		updates["subregion_mrid"] = entity.SubregionMrid
	}
	// region_mrid
	if dto.MarkStationMrid && entity.RegionMrid != nil && *entity.RegionMrid != "" {
		updates["region_mrid"] = entity.RegionMrid
	}
	// feeder_mrid
	if dto.MarkFeederMrid && entity.FeederMrid != nil && *entity.FeederMrid != "" {
		updates["feeder_mrid"] = entity.FeederMrid
	}
	// radio_area_mrid
	if dto.MarkRadioAreaMrid && entity.RadioAreaMrid != nil && *entity.RadioAreaMrid != "" {
		updates["radio_area_mrid"] = entity.RadioAreaMrid
	}
	// voltage_base_mrid
	if dto.NeedUpdateVoltageBaseMrid && entity.VoltageBaseMrid != nil && *entity.VoltageBaseMrid != 0 {
		updates["voltage_base_mrid"] = entity.VoltageBaseMrid
	}
	// aggregate
	if dto.MarkAggregate {
		updates["aggregate"] = entity.Aggregate
	}
	// normally_service_flag
	if dto.MarkNormallyServiceFlag {
		updates["normally_service_flag"] = entity.NormallyServiceFlag
	}
	// electricity_user_mrid
	if dto.MarkElectricityUserMrid && entity.ElectricityUserMrid != nil && *entity.ElectricityUserMrid != "" {
		updates["electricity_user_mrid"] = entity.ElectricityUserMrid
	}

	// 如果没有需要更新的字段，直接返回
	if len(updates) == 0 {
		return true, nil
	}

	// 4. 执行批量更新 WHERE mrid IN (?)
	result := r.db.
		Model(&tbaseequipment.TBaseEquipment{}).
		Where("mrid IN (?)", list). // 对应 lambdaUpdate().in(...)
		Updates(updates)

	if result.Error != nil {
		return false, result.Error
	}

	// 5. 返回是否成功
	return result.RowsAffected >= 0, nil
}

func (r *equipmentRepository) UpdateEquipmentRPC(c *gin.Context, equipmentNew tbaseequipment.TBaseEquipment) (bool, error) {
	// 1. 获取 DB 实例（按你项目实际获取方式）
	// 2. 构建更新条件：WHERE mrid = ?
	mrid := equipmentNew.Mrid
	if mrid == "" {
		return false, fmt.Errorf("mrid 不能为空")
	}

	// 3. 构建 Map 动态更新（只更新非空字段）
	updates := make(map[string]interface{})

	// ===================== 按 Java 代码 1:1 赋值 =====================
	// 字符串类型判空
	if equipmentNew.Prefix != nil && *equipmentNew.Prefix != "" {
		updates["prefix"] = equipmentNew.Prefix
	}
	if equipmentNew.ObjectCase != nil && *equipmentNew.ObjectCase != "" {
		updates["object_case"] = equipmentNew.ObjectCase
	}
	if equipmentNew.LedgerCase != nil && *equipmentNew.LedgerCase != "" {
		updates["ledger_case"] = equipmentNew.LedgerCase
	}
	if equipmentNew.LedgerCaseFlag != nil {
		updates["ledger_case_flag"] = equipmentNew.LedgerCaseFlag
	}
	if equipmentNew.EquipmentType != nil && *equipmentNew.EquipmentType != 0 {
		updates["equipment_type"] = equipmentNew.EquipmentType
	}

	// 非空指针类型
	if equipmentNew.ProfessionType != nil {
		updates["profession_type"] = equipmentNew.ProfessionType
	}
	if equipmentNew.Active != nil {
		updates["active"] = equipmentNew.Active
	}
	if equipmentNew.StationMrid != "" {
		updates["station_mrid"] = equipmentNew.StationMrid
	}

	// 更新时间（强制更新）
	updates["updated_at"] = time.Now().UnixMilli() // 对应 Java System.currentTimeMillis()

	// 继续其他字段
	if equipmentNew.Name != "" {
		updates["name"] = equipmentNew.Name
	}
	if equipmentNew.IP != nil && *equipmentNew.IP != "" {
		updates["ip"] = equipmentNew.IP
	}
	if equipmentNew.SnID != nil && *equipmentNew.SnID != "" {
		updates["sn_id"] = equipmentNew.SnID
	}
	if equipmentNew.Esn != nil && *equipmentNew.Esn != "" {
		updates["esn"] = equipmentNew.Esn
	}
	if equipmentNew.Model != nil && *equipmentNew.Model != "" {
		updates["\"model\""] = equipmentNew.Model
	}
	if equipmentNew.DebugState != nil {
		updates["debug_state"] = equipmentNew.DebugState
	}
	if equipmentNew.BayMrid != nil && *equipmentNew.BayMrid != "" {
		updates["bay_mrid"] = equipmentNew.BayMrid
	}
	if equipmentNew.VoltageBaseMrid != nil && *equipmentNew.VoltageBaseMrid != 0 {
		updates["voltage_base_mrid"] = equipmentNew.VoltageBaseMrid
	}
	// equipmentSmallType 非空 且 !=0
	if equipmentNew.EquipmentSmalltype != nil && *equipmentNew.EquipmentSmalltype != 0 {
		updates["equipment_small_type"] = equipmentNew.EquipmentSmalltype
	}
	if equipmentNew.RtuMrid != nil && *equipmentNew.RtuMrid != "" {
		updates["rtu_mrid"] = equipmentNew.RtuMrid
	}
	if equipmentNew.ParentMrid != nil && *equipmentNew.ParentMrid != "" {
		updates["parent_mrid"] = equipmentNew.ParentMrid
	}
	if equipmentNew.FeederMrid != nil && *equipmentNew.FeederMrid != "" {
		updates["feeder_mrid"] = equipmentNew.FeederMrid
	}
	if equipmentNew.PowerAreaMrid != nil && *equipmentNew.PowerAreaMrid != "" {
		updates["power_area_mrid"] = equipmentNew.PowerAreaMrid
	}
	if equipmentNew.PowerGridMrid != nil && *equipmentNew.PowerGridMrid != "" {
		updates["power_grid_mrid"] = equipmentNew.PowerGridMrid
	}
	if equipmentNew.PowerGridUnitMrid != nil && *equipmentNew.PowerGridUnitMrid != "" {
		updates["power_grid_unit_mrid"] = equipmentNew.PowerGridUnitMrid
	}
	if equipmentNew.RadioAreaMrid != nil && *equipmentNew.RadioAreaMrid != "" {
		updates["radio_area_mrid"] = equipmentNew.RadioAreaMrid
	}
	if equipmentNew.ParentNode != nil {
		updates["parent_node"] = equipmentNew.ParentNode
	}
	if equipmentNew.ElectricityUserMrid != nil && *equipmentNew.ElectricityUserMrid != "" {
		updates["electricity_user_mrid"] = equipmentNew.ElectricityUserMrid
	}

	// 4. 执行更新
	result := r.db.
		Model(&tbaseequipment.TBaseEquipment{}).
		Where("mrid = ?", mrid).
		Updates(updates)

	if result.Error != nil {
		return false, result.Error
	}
	return true, nil
}

func (r *equipmentRepository) GetSimpleListByFileds(c *gin.Context, dto *equipment.EquipmentSimpleQueryDTO) ([]equipment.EquipmentSimpleVO, error) {
	var results []equipment.EquipmentSimpleVO

	query := r.db.WithContext(c).
		Table("t_base_equipment as equipment").
		Select("equipment.mrid as equipment_mrid, equipment.name as equipment_name").
		Joins("LEFT JOIN t_base_equipment_type as equipment_type ON equipment.equipment_type = equipment_type.id")

	if dto.StationMrid != "" {
		query = query.Where("equipment.station_mrid = ?", dto.StationMrid)
	}

	if dto.FeederMrid != "" {
		query = query.Where("equipment.feeder_mrid = ?", dto.FeederMrid)
	}

	if dto.RadioAreaMrid != "" {
		query = query.Where("equipment.radio_area_mrid = ?", dto.RadioAreaMrid)
	}

	if dto.EquipmentClass != nil && *dto.EquipmentClass != 0 {
		query = query.Where("equipment_type.equipment_class = ?", *dto.EquipmentClass)
	}

	if dto.EquipmentName != "" {
		query = query.Where("equipment.name LIKE ?", "%"+dto.EquipmentName+"%")
	}

	if dto.ReturnMaxCount > 0 {
		query = query.Limit(int(dto.ReturnMaxCount))
	}

	err := query.Find(&results).Error
	if err != nil {
		return nil, err
	}

	return results, nil
}

func (r *equipmentRepository) GetSimpleList(c *gin.Context, mrid string, name string, countInt64 int64) ([]equipment.EquipmentSimpleVO, error) {
	var results []equipment.EquipmentSimpleVO
	query := r.db.WithContext(c).
		Table("t_base_equipment").
		Select("mrid as equipment_mrid, name as equipment_name")
	if mrid != "" {
		query = query.Where("subregion_mrid = ?", mrid)
	}
	if name != "" {
		query = query.Where("name LIKE ?", "%"+name+"%")
	}
	if countInt64 > 0 {
		query = query.Limit(int(countInt64))
	}
	err := query.Find(&results).Error
	if err != nil {
		return nil, err
	}
	return results, nil
}

func (r *equipmentRepository) AddAndUpdateCase(c *gin.Context, mrid string, objectCase string, ledgerCase string) (bool, error) {
	result := r.db.WithContext(c).
		Table("t_base_equipment").
		Where("mrid = ?", mrid).
		Updates(map[string]interface{}{
			"object_case": objectCase,
			"ledger_case": ledgerCase,
		})
	if result.Error != nil {
		return false, result.Error
	}
	return true, nil
}

func (r *equipmentRepository) PageOne(ctx context.Context, filter *api.EquipmentReq) ([]*api.EquipmentVO, int64, error) {
	query := r.db.WithContext(ctx).
		Table("t_base_equipment as equipment").
		Joins("LEFT JOIN t_base_equipment AS ep ON equipment.parent_mrid = ep.mrid " +
			"LEFT JOIN t_base_equipment_type et on equipment.equipment_type = et.id")
	query = query.Select("equipment.mrid,equipment.name,equipment.alias_name,equipment.description,equipment.path_name,equipment.path_alias_name,equipment.equipment_type,equipment.aggregate,equipment.normally_service_flag,equipment.\"model\",equipment.manufacturer,equipment.madein,equipment.production_num,equipment.production_date,equipment.phyasset_id," +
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
	query = query.Select("equipment.mrid,equipment.name,equipment.alias_name,equipment.description,equipment.path_name,equipment.path_alias_name,equipment.equipment_type,equipment.aggregate,equipment.normally_service_flag,equipment.\"model\",equipment.manufacturer,equipment.madein,equipment.production_num,equipment.production_date,equipment.phyasset_id," +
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
	resUp := r.db.WithContext(c).Model(&tbaseequipment.TBaseEquipment{}).Where("parent_mrid = ?", mrid).Update("parent_mrid", "")
	resDel := r.db.WithContext(c).Model(&tbaseequipment.TBaseEquipment{}).Where("mrid = ?", mrid).Delete(&tbaseequipment.TBaseEquipment{})
	if resUp.Error != nil || resDel.Error != nil {
		return false, resUp.Error
	}
	return true, nil
}

func (r *equipmentRepository) BatchDelete(c *gin.Context, mrids []string) (bool, error) {
	resUp := r.db.WithContext(c).Model(&tbaseequipment.TBaseEquipment{}).Where("parent_mrid IN ?", mrids).Update("parent_mrid", "")
	resDel := r.db.WithContext(c).Model(&tbaseequipment.TBaseEquipment{}).Where("mrid IN ?", mrids).Delete(&tbaseequipment.TBaseEquipment{})
	if resUp.Error != nil || resDel.Error != nil {
		return false, resUp.Error
	}
	return true, nil
}

func (r *equipmentRepository) Add(c *gin.Context, t *tbaseequipment.TBaseEquipment) (bool, error) {
	var countMrid int64
	var countName int64
	r.db.WithContext(c).Model(&tbaseequipment.TBaseEquipment{}).Where("mrid = ?", t.Mrid).Count(&countMrid)
	r.db.WithContext(c).Model(&tbaseequipment.TBaseEquipment{}).Where("name = ?", t.Name).Count(&countName)
	if countMrid > 0 || countName > 0 {
		return false, errors.WithCode(code.ErrBusinessCode, "mrid或名称已存在")
	}
	result := r.db.WithContext(c).Create(t)
	if result.Error != nil {
		return false, result.Error
	}
	return true, nil
}

func (r *equipmentRepository) UpdateEquipment(c *gin.Context, t *tbaseequipment.TBaseEquipment) (bool, error) {
	currentTime := time.Now().UnixMilli()
	if t.UpdatedAt == nil {
		t.UpdatedAt = &currentTime
	} else {
		*t.UpdatedAt = currentTime
	}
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
	query := r.db.WithContext(c).Select("mrid,name,alias_name,description,path_name,path_alias_name,equipment_type,aggregate,normally_service_flag,\"model\",manufacturer,madein,production_num,production_date,phyasset_id," +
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
		"equipment_type", "aggregate", "normally_service_flag", "\"model\"", "manufacturer",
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
	// 注意：达梦数据库保留字需要用双引号包裹（如 model）
	columns := []string{
		"mrid", "name", "alias_name", "description", "path_name", "path_alias_name",
		"equipment_type", "aggregate", "normally_service_flag", "\"model\"", "manufacturer",
		"madein", "production_num", "production_date", "phyasset_id", "position_x",
		"position_y", "station_mrid", "voltage_level_mrid", "bay_mrid", "region_mrid",
		"cabinet_mrid", "profession_type", "subregion_mrid", "fw_check_flag", "prefix",
		"parent_mrid", "system_type", "fw_mrid", "area_mrid", "equipment_smalltype",
		"feeder_mrid", "power_area_mrid", "power_grid_mrid", "power_grid_unit_mrid",
		"radio_area_mrid", "electricity_user_mrid", "voltage_base_mrid", "rtu_mrid",
		"operation_status", "convergence_model", "operation_time", "down_time",
		"object_case_flag", "ledger_case_flag", "\"master\"", "ip",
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

	// 使用 Omit 排除指定字段（和 Java 的 select(Equipment.class, field -> !"object_case".equals(field.getColumn())) 效果相同）
	err := r.db.WithContext(c).
		Omit("object_case", "ledger_case").
		Table("t_base_equipment").
		Where("parent_mrid = ?", mrid).
		Where("station_mrid = ?", stationMrid).
		Find(&equipmentList).Error

	if err != nil {
		return nil, fmt.Errorf("查询子设备失败: %w", err)
	}

	return equipmentList, nil
}

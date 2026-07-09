package database

import (
	"fmt"
	"git.utapp.cn/das-go/internal/das-config-server/api/station"
	"git.utapp.cn/das-go/internal/das-config-server/model/das-yfk/tbasestation"
	"git.utapp.cn/das-go/internal/das-config-server/store"
	"git.utapp.cn/das-go/internal/pkg/code"
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/errors"
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/gormutil"
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

type stationRepository struct {
	db *gorm.DB
}

func NewStationRepository(ds *datastore) store.StationRepository {
	return &stationRepository{
		db: ds.db,
	}
}

func (s *stationRepository) ListByRegion(c *gin.Context, regionMrid string, subregionMrid string) ([]*tbasestation.TBaseStation, error) {
	var stations []*tbasestation.TBaseStation
	if subregionMrid != "" {
		result := s.db.WithContext(c).Where("subregion_mrid = ?", subregionMrid).Find(&stations)
		if result.Error != nil {
			return nil, result.Error
		}
		return stations, nil
	} else if regionMrid != "" {
		var subregions []string
		result := s.db.WithContext(c).Table("t_base_subregion").Select("mrid").Where("region_mrid = ?", regionMrid).Find(&subregions)
		if result.Error != nil {
			return nil, result.Error
		}
		stationRes := s.db.WithContext(c).Where("subregion_mrid in (?)", subregions).Find(&stations)
		if stationRes.Error != nil {
			return nil, stationRes.Error
		}
		return stations, nil
	} else {
		res := s.db.WithContext(c).Find(&stations)
		if res.Error != nil {
			return nil, res.Error
		}
		return stations, nil
	}

}

func (s *stationRepository) GetByName(c *gin.Context, name string) (*tbasestation.TBaseStation, bool) {
	var stationRes *tbasestation.TBaseStation
	result := s.db.WithContext(c).Where("name = ?", name).First(&stationRes)
	if result.Error != nil {
		return nil, false
	}
	return stationRes, true
}

func (s *stationRepository) GetAllMrid(c *gin.Context) []*string {
	var mrids []*string
	result := s.db.WithContext(c).Model(&tbasestation.TBaseStation{}).Pluck("mrid", &mrids)
	if result.Error != nil {
		return nil
	}
	return mrids
}

func (s *stationRepository) Add(context *gin.Context, t *tbasestation.TBaseStation) (bool, error) {
	var countName int64
	var countMrid int64
	s.db.WithContext(context).Model(&tbasestation.TBaseStation{}).Where("name = ?", t.Name).Count(&countName)
	s.db.WithContext(context).Model(&tbasestation.TBaseStation{}).Where("mrid = ?", t.Mrid).Count(&countMrid)
	if countName > 0 || countMrid > 0 {
		return false, errors.WithCode(code.ErrBusinessCode, "名称或mrid已存在")
	}
	result := s.db.WithContext(context).Create(t)
	if result.Error != nil {
		return false, result.Error
	}
	return true, nil
}

func (s *stationRepository) Delete(context *gin.Context, id string) (bool, error) {
	// 1. 先检查记录是否存在
	var count int64
	if err := s.db.WithContext(context).
		Model(&tbasestation.TBaseStation{}).
		Where("mrid = ?", id).
		Count(&count).Error; err != nil {
		return false, err
	}
	if count == 0 {
		return false, errors.WithCode(code.ErrBusinessCode, "厂站不存在")
	}
	// 2. 执行删除操作
	result := s.db.WithContext(context).
		Where("mrid = ?", id).
		Delete(&tbasestation.TBaseStation{})
	if result.Error != nil {
		return false, result.Error
	}
	return true, nil
}

func (s *stationRepository) BatchDelete(context *gin.Context, mrids []string) (bool, error) {
	// 1. 先检查记录是否存在
	var count int64
	if err := s.db.WithContext(context).
		Model(&tbasestation.TBaseStation{}).
		Where("mrid in (?)", mrids).
		Count(&count).Error; err != nil {
		return false, err
	}
	if count == 0 {
		return false, errors.WithCode(code.ErrBusinessCode, "厂站不存在")
	}
	// 2. 执行删除操作
	result := s.db.WithContext(context).
		Where("mrid in (?)", mrids).
		Delete(&tbasestation.TBaseStation{})
	if result.Error != nil {
		return false, result.Error
	}
	return true, nil
}

func (s *stationRepository) List(context *gin.Context, subregionMrid string, level int, name string) ([]*tbasestation.TBaseStation, int64, error) {
	var stations []*tbasestation.TBaseStation
	var count int64
	// 构建基础查询
	query := s.db.WithContext(context).Model(&tbasestation.TBaseStation{})

	// 根据电压等级过滤
	if level != 0 {
		query = query.Where("voltage_level = ?", level)
	}
	// 根据子区域mrid
	if subregionMrid != "" {
		query = query.Where("subregion_mrid = ?", subregionMrid)
	}
	// 根据名称模糊查询
	if name != "" {
		name = "%" + name + "%"
		// 使用 LIKE 进行模糊查询
		query = query.Where("name LIKE ?", name)
	}
	//查询总数
	if err := query.Count(&count).Error; err != nil {
		return nil, 0, fmt.Errorf("查询总数失败: %w", err)
	}
	//查询数据
	if err := query.Order("mrid ASC").Find(&stations).Error; err != nil {
		return nil, 0, fmt.Errorf("查询变电站列表失败: %w", err)
	}
	return stations, count, nil
}

func (s *stationRepository) Page(context *gin.Context, dto *station.StationQueryDTO) ([]*station.StationPageVO, int64, error) {
	var total int64
	// 构建查询
	query := s.db.WithContext(context).
		Table("t_base_station AS station").
		Select("station.*, subregion.name AS subregion_name, type.name AS station_type_name, voltage_base.name AS voltage_level_name").
		Joins("LEFT JOIN t_base_subregion AS subregion ON station.subregion_mrid = subregion.mrid").
		Joins("LEFT JOIN t_base_station_type AS type ON station.station_type = type.id").
		Joins("LEFT JOIN t_base_voltage_base AS voltage_base ON station.voltage_level = voltage_base.id")
	if dto.SubregionMrid != nil && *dto.SubregionMrid != "" {
		query = query.Where("station.subregion_mrid = ?", *dto.SubregionMrid)
	}
	if dto.StationType != nil && *dto.StationType != 0 {
		query = query.Where("station.station_type = ?", *dto.StationType)
	}
	if dto.VoltageLevel != nil && *dto.VoltageLevel != 0 {
		query = query.Where("station.voltage_level = ?", *dto.VoltageLevel)
	}
	if dto.Name != nil && *dto.Name != "" {
		keyword := "%" + *dto.Keyword + "%"
		query = query.Where("station.name LIKE ? OR station.description LIKE ? OR station.alias_name LIKE ?", keyword, keyword, keyword)
	}
	//获取总数
	if err := query.Count(&total).Error; err != nil {
		return nil, 0, fmt.Errorf("查询总数失败: %w", err)
	}
	//查询数据
	var records []*station.StationPageVO
	pageConf := gormutil.GetLimitAndOffset(dto.PageNo, dto.PageSize)
	if err := query.
		Limit(pageConf.Limit).
		Offset(pageConf.Offset).
		Order("station.mrid desc").
		Find(&records).Error; err != nil {
		return nil, 0, fmt.Errorf("查询数据失败: %w", err)
	}
	return records, total, nil
}

func (s *stationRepository) GetStationList(context *gin.Context, dto *station.StationQueryDTO) ([]*station.StationPageVO, int64, error) {
	var total int64
	// 构建查询
	query := s.db.WithContext(context).
		Table("t_base_station AS station").
		Select("station.*, subregion.name AS subregion_name, subregion1.name AS subregion_child_name, type.name AS station_type_name, voltage_base.name AS voltage_level_name").
		Joins("LEFT JOIN t_base_subregion AS subregion ON station.subregion_mrid = subregion.mrid").
		Joins("LEFT JOIN t_base_subregion AS subregion1 ON station.subregion_child_mrid = subregion1.mrid").
		Joins("LEFT JOIN t_base_station_type AS type ON station.station_type = type.id").
		Joins("LEFT JOIN t_base_voltage_base AS voltage_base ON station.voltage_level = voltage_base.id")
	if dto.SubregionMrid != nil && *dto.SubregionMrid != "" {
		query = query.Where("station.subregion_mrid = ?", *dto.SubregionMrid)
	}
	if dto.SubregionChildMrid != nil && *dto.SubregionChildMrid != "" {
		query = query.Where("station.subregion_child_mrid = ?", *dto.SubregionChildMrid)
	}
	if dto.StationType != nil && *dto.StationType != 0 {
		query = query.Where("station.station_type = ?", *dto.StationType)
	}
	if dto.VoltageLevel != nil && *dto.VoltageLevel != 0 {
		query = query.Where("station.voltage_level = ?", *dto.VoltageLevel)
	}
	if dto.Name != nil && *dto.Name != "" {
		keyword := "%" + *dto.Keyword + "%"
		query = query.Where("station.name LIKE ? OR station.description LIKE ? OR station.alias_name LIKE ?", keyword, keyword, keyword)
	}
	//获取总数
	if err := query.Count(&total).Error; err != nil {
		return nil, 0, fmt.Errorf("查询总数失败: %w", err)
	}
	//查询数据
	var records []*station.StationPageVO
	pageConf := gormutil.GetLimitAndOffset(dto.PageNo, dto.PageSize)
	if err := query.
		Limit(pageConf.Limit).
		Offset(pageConf.Offset).
		Order("station.mrid desc").
		Find(&records).Error; err != nil {
		return nil, 0, fmt.Errorf("查询数据失败: %w", err)
	}
	return records, total, nil
}

func (s *stationRepository) BatchCreateOrUpdate(context *gin.Context, stations []tbasestation.TBaseStation) (bool, error) {
	// 1. 参数验证
	if len(stations) == 0 {
		return false, errors.WithCode(code.ErrBusinessCode, "参数不能为空")
	}

	// 2. 验证必填字段
	for i, stationEntity := range stations {
		if stationEntity.Mrid == "" {
			return false, errors.WithCode(code.ErrBusinessCode, fmt.Sprintf("第%d条数据MRID不能为空", i+1))
		}
		if stationEntity.Name == "" {
			return false, errors.WithCode(code.ErrBusinessCode, fmt.Sprintf("第%d条数据名称不能为空", i+1))
		}
	}
	// ===================== 【新增：不同MRID 同名判断】 =====================
	nameMap := make(map[string]string) // key=名称, value=mrid
	for _, s := range stations {
		name := s.Name
		mrid := s.Mrid

		// 检查名称是否已存在
		if existMrid, exists := nameMap[name]; exists {
			// 同名 != 同MRID → 报错
			if existMrid != mrid {
				return false, errors.WithCode(code.ErrBusinessCode, fmt.Sprintf("名称【%s】重复，不允许不同MRID使用相同名称", name))
			}
		} else {
			nameMap[name] = mrid
		}
	}

	// 可选：同时校验数据库中已存在的同名不同mrid
	var existCount int64
	nameList := make([]string, 0, len(stations))
	for _, s := range stations {
		nameList = append(nameList, s.Name)
	}
	txTemp := s.db.WithContext(context).Model(&tbasestation.TBaseStation{}).
		Where("name IN ?", nameList).
		Where("mrid NOT IN ?", func() []string {
			mrids := make([]string, 0, len(stations))
			for _, s := range stations {
				mrids = append(mrids, s.Mrid)
			}
			return mrids
		}()).Count(&existCount)

	if txTemp.Error == nil && existCount > 0 {
		return false, errors.WithCode(code.ErrBusinessCode, "数据库中已存在相同名称（不同MRID），请修改后重试")
	}
	// 3. 开启事务
	tx := s.db.WithContext(context).Begin()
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
			"name", "alias_name", "description",
			"path_name", "path_alias_name", "station_type",
			"subregion_mrid", "voltage_level", "system_type",
			"capacity", "main_picture", "source", "asset_id",
		}),
	}).CreateInBatches(stations, 200).Error // 每批200条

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

func (s *stationRepository) Update(context *gin.Context, t *tbasestation.TBaseStation) (bool, error) {
	result := s.db.WithContext(context).Save(t)
	if result.Error != nil {
		return false, result.Error
	}
	return true, nil
}

func (s *stationRepository) ListBySubregionChildMrid(c *gin.Context, subregionChildMrid string) ([]*tbasestation.TBaseStation, error) {
	var stations []*tbasestation.TBaseStation
	result := s.db.WithContext(c).Where("subregion_child_mrid = ?", subregionChildMrid).Find(&stations)
	if result.Error != nil {
		return nil, result.Error
	}
	return stations, nil
}

func (s *stationRepository) ListByMridList(c *gin.Context, mrids []string) ([]*tbasestation.TBaseStation, error) {
	var stations []*tbasestation.TBaseStation
	query := s.db.WithContext(c).Model(&tbasestation.TBaseStation{})

	if mrids != nil && len(mrids) > 0 {
		query = query.Where("mrid in (?)", mrids)
	}

	result := query.Find(&stations)
	if result.Error != nil {
		return nil, fmt.Errorf("查询数据失败: %w", result.Error)
	}
	return stations, nil
}

func (s *stationRepository) GetById(c *gin.Context, mrid string) (*tbasestation.TBaseStation, bool) {
	var station *tbasestation.TBaseStation
	result := s.db.WithContext(c).Where("mrid = ?", mrid).First(&station)
	if result.Error != nil {
		return nil, false
	}
	return station, true
}

package database

import (
	"fmt"
	"git.utapp.cn/das-go/internal/das-config-server/api/electricity_user"
	"git.utapp.cn/das-go/internal/das-config-server/api/subregion"
	"git.utapp.cn/das-go/internal/das-config-server/model/das-yfk/tbaseelectricityuser"
	"git.utapp.cn/das-go/internal/das-config-server/store"
	"git.utapp.cn/das-go/internal/pkg/code"
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/errors"
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/gormutil"
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type electricityUserRepository struct {
	db *gorm.DB
}

func NewElectricityUserRepository(ds *datastore) store.ElectricityUserRepository {
	return &electricityUserRepository{db: ds.db}
}

func (r *electricityUserRepository) GetRouteByMrid(c *gin.Context, mrid string) (subregion.RouteVo, error) {
	var routeVo subregion.RouteVo

	err := r.db.WithContext(c).
		Table("t_base_electricity_user AS A").
		Select(`
			A.mrid AS user_Mrid,
			A.name AS user_name,
			B.mrid AS radio_area_mrid,
			B.name AS radio_area_name,
			C.mrid AS feeder_mrid,
			C.name AS feeder_name,
			E.mrid AS child_mrid,
			E.name AS child_name,
			F.mrid AS subregion_area_mrid,
			F.name AS subregion_area_name,
			G.mrid AS region_mrid,
			G.name AS region_name,
			D.mrid AS station_mrid,
			D.name AS station_name`).
		Joins("LEFT JOIN t_base_radio_area AS B ON A.radio_area_mrid = B.mrid").
		Joins("LEFT JOIN t_base_feeder AS C ON A.feeder_mrid = C.mrid").
		Joins("LEFT JOIN t_base_station AS D ON A.station_mrid = D.mrid").
		Joins("LEFT JOIN t_base_subregion AS E ON D.subregion_child_mrid = E.mrid").
		Joins("LEFT JOIN t_base_subregion AS F ON D.subregion_mrid = F.mrid").
		Joins("LEFT JOIN t_base_region AS G ON A.region_mrid = G.mrid").
		Where("A.mrid = ?", mrid).
		Scan(&routeVo).Error

	if err != nil {
		return routeVo, err
	}

	return routeVo, nil
}

func (r *electricityUserRepository) Save(c *gin.Context, e tbaseelectricityuser.TBaseElectricityUser) (bool, error) {
	var countMrid int64
	var countName int64
	r.db.WithContext(c).Model(&tbaseelectricityuser.TBaseElectricityUser{}).Where("mrid = ?", e.Mrid).Count(&countMrid)
	r.db.WithContext(c).Model(&tbaseelectricityuser.TBaseElectricityUser{}).Where("name = ?", e.Name).Count(&countName)
	if countMrid > 0 || countName > 0 {
		return false, errors.WithCode(code.ErrBusinessCode, "MRID或名称已存在")
	}
	result := r.db.WithContext(c).Model(&tbaseelectricityuser.TBaseElectricityUser{}).Create(&e)
	if result.Error != nil {
		return false, result.Error
	}
	return true, nil
}

// Update 更新电力用户。
// 注意两点：
//  1. 必须用 Select 显式列出列，结构体 Updates 才会把零值（空字符串/0）也写进 SET，否则 GORM 会跳过零值字段，导致"清空"不生效；
//  2. Select 必须按变参/数组形式传列名，不能传逗号串 —— 逗号串会被 GORM 当成一个列名，导致一条字段都更新不到（RowsAffected=0）。
func (r *electricityUserRepository) Update(c *gin.Context, e tbaseelectricityuser.TBaseElectricityUser) (bool, error) {
	result := r.db.WithContext(c).Model(&tbaseelectricityuser.TBaseElectricityUser{}).Where("mrid = ?", e.Mrid).
		Select("mrid", "name", "alias_name", "description", "prefix", "feeder_mrid", "power_area_mrid",
			"power_grid_mrid", "power_grid_unit_mrid", "radio_area_mrid", "graph_main", "graph_gf", "graph_cn",
			"graph_zq", "graph_cd", "graph_fh", "graph_fd", "grade", "region_mrid", "subregion_mrid",
			"station_mrid", "type", "object_case", "object_case_flag", "meter_barcode").Updates(&e)
	if result.Error != nil {
		return false, result.Error
	}
	return true, nil
}

func (r *electricityUserRepository) Delete(c *gin.Context, mrid string) (bool, error) {
	result := r.db.WithContext(c).Model(&tbaseelectricityuser.TBaseElectricityUser{}).Where("mrid = ?", mrid).Delete(&tbaseelectricityuser.TBaseElectricityUser{})
	if result.Error != nil {
		return false, result.Error
	}
	return true, nil
}

func (r *electricityUserRepository) BatchDelete(c *gin.Context, list []string) (bool, error) {
	result := r.db.WithContext(c).Model(&tbaseelectricityuser.TBaseElectricityUser{}).Where("mrid in ?", list).Delete(&tbaseelectricityuser.TBaseElectricityUser{})
	if result.Error != nil {
		return false, result.Error
	}
	return true, nil
}

func (r *electricityUserRepository) List(c *gin.Context, dto electricity_user.BaseElectricityUserQueryDTO) ([]*tbaseelectricityuser.TBaseElectricityUser, error) {
	var list []*tbaseelectricityuser.TBaseElectricityUser
	query := r.db.WithContext(c).Model(&tbaseelectricityuser.TBaseElectricityUser{}).
		Select("mrid, name, alias_name, description, prefix, feeder_mrid, power_area_mrid," +
			"power_grid_unit_mrid, radio_area_mrid, graph_main, graph_gf, graph_cn, graph_zq, graph_cd, graph_fh," +
			"graph_fd, grade, region_mrid, subregion_mrid, station_mrid, \"type\", object_case_flag, meter_barcode")
	if dto.RegionMrid != "" {
		query = query.Where("region_mrid = ?", dto.RegionMrid)
	}
	if dto.SubregionMrid != "" {
		query = query.Where("subregion_mrid = ?", dto.SubregionMrid)
	}
	if dto.StationMrid != "" {
		query = query.Where("station_mrid = ?", dto.StationMrid)
	}
	if dto.FeederMrid != "" {
		query = query.Where("feeder_mrid = ?", dto.FeederMrid)
	}
	if dto.AreaMrid != "" {
		query = query.Where("area_mrid = ?", dto.AreaMrid)
	}
	if dto.RadioAreaMrid != "" {
		query = query.Where("radio_area_mrid = ?", dto.RadioAreaMrid)
	}
	if dto.Type != nil && *dto.Type != 0 {
		query = query.Where("\"type\" = ?", *dto.Type)
	}
	if dto.TypeList != nil && len(*dto.TypeList) > 0 {
		query = query.Where("\"type\" in ? ", *dto.TypeList)
	}
	if dto.MridSet != nil && len(*dto.MridSet) > 0 {
		query = query.Where("mrid in ? ", *dto.MridSet)
	}
	if dto.Keyword != "" {
		keyword := "%" + dto.Keyword + "%"
		query = query.Where("name LIKE ? OR alias_name LIKE ? OR description LIKE ? OR prefix LIKE ?", keyword, keyword, keyword, keyword)
	}
	result := query.Find(&list)
	if result.Error != nil {
		return nil, result.Error
	}
	return list, nil
}

func (r *electricityUserRepository) Page(c *gin.Context, dto electricity_user.BaseElectricityUserPageDTO) ([]*tbaseelectricityuser.TBaseElectricityUser, int, error) {
	var list []*tbaseelectricityuser.TBaseElectricityUser
	query := r.db.WithContext(c).Model(&tbaseelectricityuser.TBaseElectricityUser{}).
		Select("mrid, name, alias_name, description, prefix, feeder_mrid, power_area_mrid," +
			"power_grid_unit_mrid, radio_area_mrid, graph_main, graph_gf, graph_cn, graph_zq, graph_cd, graph_fh," +
			"graph_fd, grade, region_mrid, subregion_mrid, station_mrid, \"type\", object_case_flag, meter_barcode")
	if dto.RegionMrid != "" {
		query = query.Where("region_mrid = ?", dto.RegionMrid)
	}
	if dto.SubregionMrid != "" {
		query = query.Where("subregion_mrid = ?", dto.SubregionMrid)
	}
	if dto.StationMrid != "" {
		query = query.Where("station_mrid = ?", dto.StationMrid)
	}
	if dto.FeederMrid != "" {
		query = query.Where("feeder_mrid = ?", dto.FeederMrid)
	}
	if dto.AreaMrid != "" {
		query = query.Where("area_mrid = ?", dto.AreaMrid)
	}
	if dto.RadioAreaMrid != "" {
		query = query.Where("radio_area_mrid = ?", dto.RadioAreaMrid)
	}
	if dto.Type != nil && *dto.Type != 0 {
		query = query.Where("\"type\" = ?", dto.Type)
	}
	if dto.Keyword != "" {
		keyword := "%" + dto.Keyword + "%"
		query = query.Where("name LIKE ? OR alias_name LIKE ? OR description LIKE ? OR prefix LIKE ?", keyword, keyword, keyword, keyword)
	}
	var total int64
	if err := query.Count(&total).Error; err != nil {
		return nil, 0, fmt.Errorf("查询总数失败: %w", err)
	}
	//查询数据
	pageConf := gormutil.GetLimitAndOffset(dto.Page, dto.Rows)
	if err := query.
		Limit(pageConf.Limit).
		Offset(pageConf.Offset).
		Order("mrid desc").
		Find(&list).Error; err != nil {
		return nil, 0, fmt.Errorf("查询数据失败: %w", err)
	}
	return list, int(total), nil
}

func (r *electricityUserRepository) GetById(c *gin.Context, mrid string) (*tbaseelectricityuser.TBaseElectricityUser, error) {
	var e tbaseelectricityuser.TBaseElectricityUser
	result := r.db.WithContext(c).Model(&tbaseelectricityuser.TBaseElectricityUser{}).Where("mrid = ?", mrid).First(&e)
	if result.Error != nil {
		return nil, result.Error
	}
	return &e, nil
}

func (r *electricityUserRepository) BatchCreateOrUpdate(c *gin.Context, users []tbaseelectricityuser.TBaseElectricityUser) (bool, error) {
	// 1. 参数验证
	if len(users) == 0 {
		return false, errors.WithCode(code.ErrBusinessCode, "数据列表不能为空")
	}
	// 2. 验证必填字段
	for i, temp := range users {
		if temp.Mrid == "" {
			return false, errors.WithCode(code.ErrBusinessCode, fmt.Sprintf("第%d条数据MRID不能为空", i+1))
		}
		if temp.Name == "" {
			return false, errors.WithCode(code.ErrBusinessCode, fmt.Sprintf("第%d条数据名称不能为空", i+1))
		}
	}

	// ===================== 【新增：不同MRID 同名判断】 =====================
	nameMap := make(map[string]string) // key=名称, value=mrid
	for _, s := range users {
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
	nameList := make([]string, 0, len(users))
	for _, s := range users {
		nameList = append(nameList, s.Name)
	}
	txTemp := r.db.WithContext(c).Model(&tbaseelectricityuser.TBaseElectricityUser{}).
		Where("name IN (?)", nameList).
		Where("mrid NOT IN (?)", func() []string {
			mrids := make([]string, 0, len(users))
			for _, s := range users {
				mrids = append(mrids, s.Mrid)
			}
			return mrids
		}()).Count(&existCount)

	if txTemp.Error == nil && existCount > 0 {
		return false, errors.WithCode(code.ErrBusinessCode, "数据库中已存在相同名称（不同MRID），请修改后重试")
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
	// 4. 批量处理：先查询是否存在，再决定插入或更新
	for _, user := range users {
		var count int64
		if err := tx.Model(&tbaseelectricityuser.TBaseElectricityUser{}).
			Where("mrid = ?", user.Mrid).
			Count(&count).Error; err != nil {
			tx.Rollback()
			return false, fmt.Errorf("查询用户是否存在失败: %w", err)
		}

		if count > 0 {
			// 存在则更新
			if err := tx.Model(&tbaseelectricityuser.TBaseElectricityUser{}).
				Where("mrid = ?", user.Mrid).
				Updates(map[string]interface{}{
					"name":                 user.Name,
					"alias_name":           user.AliasName,
					"description":          user.Description,
					"prefix":               user.Prefix,
					"feeder_mrid":          user.FeederMrid,
					"power_area_mrid":      user.PowerAreaMrid,
					"power_grid_mrid":      user.PowerGridMrid,
					"power_grid_unit_mrid": user.PowerGridUnitMrid,
					"radio_area_mrid":      user.RadioAreaMrid,
					"graph_main":           user.GraphMain,
					"graph_gf":             user.GraphGf,
					"graph_cn":             user.GraphCn,
					"graph_zq":             user.GraphZq,
					"graph_cd":             user.GraphCd,
					"graph_fh":             user.GraphFh,
					"graph_fd":             user.GraphFd,
					"grade":                user.Grade,
					"region_mrid":          user.RegionMrid,
					"subregion_mrid":       user.SubregionMrid,
					"station_mrid":         user.StationMrid,
					"type":                 user.Type,
					"meter_barcode":        user.MeterBarcode,
				}).Error; err != nil {
				tx.Rollback()
				return false, fmt.Errorf("更新用户失败: %w", err)
			}
		} else {
			// 不存在则插入
			if err := tx.Create(&user).Error; err != nil {
				tx.Rollback()
				return false, fmt.Errorf("创建用户失败: %w", err)
			}
		}
	}
	// 6. 提交事务
	if err := tx.Commit().Error; err != nil {
		return false, fmt.Errorf("提交事务失败: %w", err)
	}
	return true, nil
}

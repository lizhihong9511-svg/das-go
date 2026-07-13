package database

import (
	"fmt"
	"git.utapp.cn/das-go/internal/das-config-server/model/das-yfk/tbasestationtype"
	"git.utapp.cn/das-go/internal/das-config-server/store"
	"git.utapp.cn/das-go/internal/pkg/code"
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/errors"
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/gormutil"
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

type stationTypeRepository struct {
	db *gorm.DB
}

func NewStationTypeRepository(ds *datastore) store.StationTypeRepository {
	return &stationTypeRepository{
		db: ds.db,
	}
}

func (r *stationTypeRepository) GetMaxId(c *gin.Context) (*tbasestationtype.TBaseStationType, error) {
	var stationType tbasestationtype.TBaseStationType
	result := r.db.WithContext(c).Order("id desc").First(&stationType)
	if result.Error != nil {
		return nil, result.Error
	}
	return &stationType, nil
}

func (r *stationTypeRepository) Add(c *gin.Context, t *tbasestationtype.TBaseStationType) (bool, error) {
	result := r.db.WithContext(c).Create(t)
	if result.Error != nil {
		return false, result.Error
	}
	return true, nil
}

func (r *stationTypeRepository) Update(c *gin.Context, t *tbasestationtype.TBaseStationType) (bool, error) {
	result := r.db.WithContext(c).Model(&tbasestationtype.TBaseStationType{}).Where("id = ?", t.ID).Updates(t)
	if result.Error != nil {
		return false, result.Error
	}
	return true, nil
}

func (r *stationTypeRepository) Delete(c *gin.Context, newid int64) (bool, error) {
	result := r.db.WithContext(c).Model(&tbasestationtype.TBaseStationType{}).Where("id = ?", newid).Delete(&tbasestationtype.TBaseStationType{})
	if result.Error != nil {
		return false, result.Error
	}
	return true, nil
}

func (r *stationTypeRepository) BatchDelete(c *gin.Context, list []string) (bool, error) {
	result := r.db.WithContext(c).Model(&tbasestationtype.TBaseStationType{}).Where("id in (?)", list).Delete(&tbasestationtype.TBaseStationType{})
	if result.Error != nil {
		return false, result.Error
	}
	return true, nil
}

func (r *stationTypeRepository) List(context *gin.Context, keyword string) ([]*tbasestationtype.TBaseStationType, error) {
	var stationTypeList []*tbasestationtype.TBaseStationType
	query := r.db.WithContext(context).Table("t_base_station_type")
	if keyword != "" {
		query.Where("name like ?", "%"+keyword+"%")
	}
	if err := query.Find(&stationTypeList).Error; err != nil {
		return nil, fmt.Errorf("查询数据失败: %w", err)
	}
	return stationTypeList, nil
}

func (r *stationTypeRepository) Page(context *gin.Context, page *int64, rows *int64, keyword string) ([]*tbasestationtype.TBaseStationType, int, error) {
	var stationType []*tbasestationtype.TBaseStationType
	query := r.db.WithContext(context).Model(&tbasestationtype.TBaseStationType{})
	if keyword != "" {
		query = query.Where("name LIKE ?", "%"+keyword+"%")
	}
	var total int64
	if err := query.Count(&total).Error; err != nil {
		return nil, 0, fmt.Errorf("查询总数失败: %w", err)
	}
	//查询数据
	pageConf := gormutil.GetLimitAndOffset(page, rows)
	if err := query.
		Limit(pageConf.Limit).
		Offset(pageConf.Offset).
		Order("id asc").
		Find(&stationType).Error; err != nil {
		return nil, 0, fmt.Errorf("查询数据失败: %w", err)
	}
	return stationType, int(total), nil
}

func (r *stationTypeRepository) BatchCreateOrUpdate(context *gin.Context, types []tbasestationtype.TBaseStationType) (bool, error) {
	// 1. 参数验证
	if len(types) == 0 {
		return false, errors.WithCode(code.ErrBusinessCode, "数据列表不能为空")
	}
	// 2. 验证必填字段
	for i, typeStation := range types {
		if typeStation.ID == 0 {
			return false, fmt.Errorf("第%d条数据ID不能为空", i+1)
		}
		if typeStation.Name == "" {
			return false, fmt.Errorf("第%d条数据名称不能为空", i+1)
		}
	}
	// 3. 开启事务
	tx := r.db.WithContext(context).Begin()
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
		Columns: []clause.Column{{Name: "id"}}, // 根据 ID 判断冲突
		DoUpdates: clause.AssignmentColumns([]string{
			"name", "description",
		}),
	}).CreateInBatches(types, 200).Error // 每批200条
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

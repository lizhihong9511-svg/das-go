package database

import (
	"fmt"
	"git.utapp.cn/das-go/internal/das-config-server/api/scada_api"
	"git.utapp.cn/das-go/internal/das-config-server/model/das-yfk/tscadayctype"
	"git.utapp.cn/das-go/internal/das-config-server/store"
	"git.utapp.cn/das-go/internal/pkg/code"
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/errors"
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/gormutil"
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type scadaYcTypeRepository struct {
	db *gorm.DB
}

func NewScadaYcTypeRepository(ds *datastore) store.ScadaYcTypeRepository {
	return &scadaYcTypeRepository{
		db: ds.db,
	}
}

func (r *scadaYcTypeRepository) Add(c *gin.Context, t *tscadayctype.TScadaYcType) (bool, error) {
	result := r.db.WithContext(c).Create(t)
	if result.Error != nil {
		return false, result.Error
	}
	return true, nil
}

func (r *scadaYcTypeRepository) GetMaxId(c *gin.Context) (*tscadayctype.TScadaYcType, error) {
	var scadaYcType tscadayctype.TScadaYcType
	result := r.db.WithContext(c).Order("id desc").First(&scadaYcType)
	if result.Error != nil {
		return nil, result.Error
	}
	return &scadaYcType, nil
}
func (r *scadaYcTypeRepository) Update(c *gin.Context, t *tscadayctype.TScadaYcType) (bool, error) {
	result := r.db.WithContext(c).Model(&tscadayctype.TScadaYcType{}).Where("id = ?", t.ID).Updates(t)
	if result.Error != nil {
		return false, result.Error
	}
	return true, nil
}

func (r *scadaYcTypeRepository) Delete(c *gin.Context, id int64) (bool, error) {
	result := r.db.WithContext(c).Model(&tscadayctype.TScadaYcType{}).Where("id = ?", id).Delete(&tscadayctype.TScadaYcType{})
	if result.Error != nil {
		return false, result.Error
	}
	return true, nil
}

func (r *scadaYcTypeRepository) BatchDelete(c *gin.Context, ids []int64) (bool, error) {
	result := r.db.WithContext(c).Model(&tscadayctype.TScadaYcType{}).Where("id in (?)", ids).Delete(&tscadayctype.TScadaYcType{})
	if result.Error != nil {
		return false, result.Error
	}
	return true, nil
}

func (r *scadaYcTypeRepository) List(c *gin.Context, keyword string) ([]*tscadayctype.TScadaYcType, error) {
	var scadaYcTypes []*tscadayctype.TScadaYcType
	query := r.db.WithContext(c).Model(&tscadayctype.TScadaYcType{})
	if keyword != "" {
		query = query.Where("name LIKE ?", "%"+keyword+"%")
	}
	result := query.Find(&scadaYcTypes)
	if result.Error != nil {
		return nil, result.Error
	}
	return scadaYcTypes, nil
}

func (r *scadaYcTypeRepository) Page(c *gin.Context, dto scada_api.ScadaYcTypePageDTO) ([]*tscadayctype.TScadaYcType, int, error) {
	var scadaYcTypes []*tscadayctype.TScadaYcType
	query := r.db.WithContext(c).Model(&tscadayctype.TScadaYcType{})
	if dto.Keyword != "" {
		query = query.Where("name LIKE ?", "%"+dto.Keyword+"%")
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
		Order("id asc").
		Find(&scadaYcTypes).Error; err != nil {
		return nil, 0, fmt.Errorf("查询数据失败: %w", err)
	}
	return scadaYcTypes, int(total), nil
}

func (r *scadaYcTypeRepository) ImportAndUpdate(c *gin.Context, list []*tscadayctype.TScadaYcType) (bool, error) {
	// 1. 参数验证
	if len(list) == 0 {
		return false, errors.WithCode(code.ErrBusinessCode, "数据列表不能为空")
	}
	// 2. 验证必填字段
	for i, temp := range list {
		if temp.ID < 10000 {
			return false, fmt.Errorf("第%d条数据ID不能小于10000", i+1)
		}
		if temp.Name == "" {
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
	// 4. 批量处理：先查询是否存在，再决定插入或更新
	for _, ycType := range list {
		var count int64
		if err := tx.Model(&tscadayctype.TScadaYcType{}).
			Where("id = ?", ycType.ID).
			Count(&count).Error; err != nil {
			tx.Rollback()
			return false, fmt.Errorf("查询用户是否存在失败: %w", err)
		}

		if count > 0 {
			// 存在则更新
			if err := tx.Model(&tscadayctype.TScadaYcType{}).
				Where("id = ?", ycType.ID).
				Updates(map[string]interface{}{
					"name":        ycType.Name,
					"description": ycType.Description,
				}).Error; err != nil {
				tx.Rollback()
				return false, fmt.Errorf("更新用户失败: %w", err)
			}
		} else {
			// 不存在则插入
			if err := tx.Create(&ycType).Error; err != nil {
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

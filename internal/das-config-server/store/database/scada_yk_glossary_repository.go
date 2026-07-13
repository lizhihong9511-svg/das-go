package database

import (
	"fmt"
	"git.utapp.cn/das-go/internal/das-config-server/model/das-yfk/tscadaykglossary"
	"git.utapp.cn/das-go/internal/das-config-server/store"
	"git.utapp.cn/das-go/internal/pkg/code"
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/errors"
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type scadaYkGlossaryRepository struct {
	db *gorm.DB
}

func NewScadaYkGlossaryRepository(ds *datastore) store.ScadaYkGlossaryRepository {
	return &scadaYkGlossaryRepository{
		db: ds.db,
	}
}

func (r *scadaYkGlossaryRepository) DeleteByType(c *gin.Context, id int32) (bool, error) {
	result := r.db.Where("type = ?", id).Delete(&tscadaykglossary.TScadaYkGlossary{})
	return result.RowsAffected > 0, result.Error
}

func (r *scadaYkGlossaryRepository) GetMaxId(c *gin.Context) (*tscadaykglossary.TScadaYkGlossary, error) {
	var scadaYkGlossary tscadaykglossary.TScadaYkGlossary
	result := r.db.Order("id desc").First(&scadaYkGlossary)
	if result.Error != nil {
		return nil, result.Error
	}
	return &scadaYkGlossary, nil
}

func (r *scadaYkGlossaryRepository) BatchSave(c *gin.Context, list []*tscadaykglossary.TScadaYkGlossary) (bool, error) {
	result := r.db.Create(list)
	return result.RowsAffected > 0, result.Error
}

func (r *scadaYkGlossaryRepository) ListByType(c *gin.Context, id int32) ([]*tscadaykglossary.TScadaYkGlossary, error) {
	var scadaYkGlossaryList []*tscadaykglossary.TScadaYkGlossary
	result := r.db.Where("type = ?", id).Find(&scadaYkGlossaryList).Order("value asc")
	if result.Error != nil {
		return nil, result.Error
	}
	return scadaYkGlossaryList, nil
}

func (r *scadaYkGlossaryRepository) BatchUpdate(c *gin.Context, list []*tscadaykglossary.TScadaYkGlossary) (bool, error) {
	if len(list) == 0 {
		return true, nil
	}
	// 使用事务批量更新
	err := r.db.WithContext(c).Transaction(func(tx *gorm.DB) error {
		for _, glossary := range list {
			if err := tx.Model(&tscadaykglossary.TScadaYkGlossary{}).
				Where("id = ?", glossary.ID).
				Update("term", glossary.Term).Error; err != nil {
				return err
			}
		}
		return nil
	})
	if err != nil {
		return false, err
	}
	return true, nil
}
func (r *scadaYkGlossaryRepository) DeleteByTypeBatch(c *gin.Context, ids []int64) (bool, error) {
	result := r.db.Where("type in ?", ids).Delete(&tscadaykglossary.TScadaYkGlossary{})
	return result.RowsAffected > 0, result.Error
}

func (r *scadaYkGlossaryRepository) ListByTypeBatch(c *gin.Context, ids []int64) ([]*tscadaykglossary.TScadaYkGlossary, error) {
	var scadaYkGlossaryList []*tscadaykglossary.TScadaYkGlossary
	result := r.db.Where("type in ?", ids).Find(&scadaYkGlossaryList).Order("value asc")
	if result.Error != nil {
		return nil, result.Error
	}
	return scadaYkGlossaryList, nil
}
func (r *scadaYkGlossaryRepository) ImportAndUpdateGlossary(c *gin.Context, list []*tscadaykglossary.TScadaYkGlossary) (bool, error) {
	// 1. 参数验证
	if len(list) == 0 {
		return false, errors.WithCode(code.ErrBusinessCode, "数据列表不能为空")
	}
	// 2. 验证必填字段
	for i, temp := range list {
		if temp.ID < 10000 {
			return false, fmt.Errorf("第%d条数据ID不能小于10000", i+1)
		}
		if temp.Type < 10000 {
			return false, fmt.Errorf("第%d条数据type不能小于10000", i+1)
		}
		if temp.Term == "" {
			return false, fmt.Errorf("第%d条数据Term不能为空", i+1)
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
	for _, ykType := range list {
		var count int64
		if err := tx.Model(&tscadaykglossary.TScadaYkGlossary{}).
			Where("id = ?", ykType.ID).
			Count(&count).Error; err != nil {
			tx.Rollback()
			return false, fmt.Errorf("查询用户是否存在失败: %w", err)
		}

		if count > 0 {
			// 存在则更新
			if err := tx.Model(&tscadaykglossary.TScadaYkGlossary{}).
				Where("id = ?", ykType.ID).
				Updates(map[string]interface{}{
					"type":  ykType.Type,
					"value": ykType.Value,
					"term":  ykType.Term,
				}).Error; err != nil {
				tx.Rollback()
				return false, fmt.Errorf("更新用户失败: %w", err)
			}
		} else {
			// 不存在则插入
			if err := tx.Create(&ykType).Error; err != nil {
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

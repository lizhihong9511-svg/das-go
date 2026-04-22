package database

import (
	"errors"
	"fmt"
	"git.utapp.cn/das-go/internal/das-config-server/model/das-yfk/tscadaycglossary"
	"git.utapp.cn/das-go/internal/das-config-server/store"
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type scadaYcGlossaryRepository struct {
	db *gorm.DB
}

func NewScadaYcGlossaryRepository(ds *datastore) store.ScadaYcGlossaryRepository {
	return &scadaYcGlossaryRepository{
		db: ds.db,
	}
}

func (r *scadaYcGlossaryRepository) Add(c *gin.Context, t *tscadaycglossary.TScadaYcGlossary) (bool, error) {
	result := r.db.Create(t)
	if result.Error != nil {
		return false, result.Error
	}
	return true, nil
}

func (r *scadaYcGlossaryRepository) Update(c *gin.Context, t *tscadaycglossary.TScadaYcGlossary) (bool, error) {
	result := r.db.Where("id = ?", t.ID).Updates(t)
	if result.Error != nil {
		return false, result.Error
	}
	return true, nil
}

func (r *scadaYcGlossaryRepository) Delete(c *gin.Context, id int64) (bool, error) {
	result := r.db.Where("id = ?", id).Delete(&tscadaycglossary.TScadaYcGlossary{})
	if result.Error != nil {
		return false, result.Error
	}
	return true, nil
}

func (r *scadaYcGlossaryRepository) DeleteByType(c *gin.Context, id int64) (bool, error) {
	result := r.db.Where("type = ?", id).Delete(&tscadaycglossary.TScadaYcGlossary{})
	if result.Error != nil {
		return false, result.Error
	}
	return true, nil
}

func (r *scadaYcGlossaryRepository) GetMaxId(c *gin.Context) (*tscadaycglossary.TScadaYcGlossary, error) {
	var scadaYcGlossary tscadaycglossary.TScadaYcGlossary
	result := r.db.Order("id desc").First(&scadaYcGlossary)
	if result.Error != nil {
		return nil, result.Error
	}
	return &scadaYcGlossary, nil
}

func (r *scadaYcGlossaryRepository) BatchSave(c *gin.Context, list []*tscadaycglossary.TScadaYcGlossary) (bool, error) {
	result := r.db.Create(list)
	if result.Error != nil {
		return false, result.Error
	}
	return true, nil
}

func (r *scadaYcGlossaryRepository) ListByType(c *gin.Context, id int64) ([]*tscadaycglossary.TScadaYcGlossary, error) {
	var scadaYcGlossaryList []*tscadaycglossary.TScadaYcGlossary
	result := r.db.Where("type = ?", id).Find(&scadaYcGlossaryList).Order("almtype asc")
	if result.Error != nil {
		return nil, result.Error
	}
	return scadaYcGlossaryList, nil
}

func (r *scadaYcGlossaryRepository) BatchUpdate(c *gin.Context, list []*tscadaycglossary.TScadaYcGlossary) (bool, error) {
	// 使用事务逐条更新
	tx := r.db.WithContext(c).Begin()
	if tx.Error != nil {
		return false, tx.Error
	}

	defer func() {
		if r := recover(); r != nil {
			tx.Rollback()
		}
	}()

	for _, item := range list {
		if err := tx.Model(&tscadaycglossary.TScadaYcGlossary{}).
			Where("id = ?", item.ID).
			Updates(map[string]interface{}{
				"term": item.Term,
			}).Error; err != nil {
			tx.Rollback()
			return false, err
		}
	}

	if err := tx.Commit().Error; err != nil {
		return false, err
	}

	return true, nil
}

func (r *scadaYcGlossaryRepository) DeleteByTypeBatch(context *gin.Context, ids []int64) (bool, error) {
	result := r.db.Where("type in ?", ids).Delete(&tscadaycglossary.TScadaYcGlossary{})
	if result.Error != nil {
		return false, result.Error
	}
	return true, nil
}

func (r *scadaYcGlossaryRepository) ListByTypeBatch(c *gin.Context, ids []int64) ([]*tscadaycglossary.TScadaYcGlossary, error) {
	var scadaYcGlossaryList []*tscadaycglossary.TScadaYcGlossary
	result := r.db.Where("type in ?", ids).Find(&scadaYcGlossaryList)
	if result.Error != nil {
		return nil, result.Error
	}
	return scadaYcGlossaryList, nil
}

func (r *scadaYcGlossaryRepository) ImportAndUpdateGlossary(c *gin.Context, list []*tscadaycglossary.TScadaYcGlossary) (bool, error) {
	// 1. 参数验证
	if len(list) == 0 {
		return false, errors.New("数据列表不能为空")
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
		if temp.Almtype < 10000 {
			return false, fmt.Errorf("第%d条数据Almtype不能小于10000", i+1)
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
		if err := tx.Model(&tscadaycglossary.TScadaYcGlossary{}).
			Where("id = ?", ycType.ID).
			Count(&count).Error; err != nil {
			tx.Rollback()
			return false, fmt.Errorf("查询数据是否存在失败: %w", err)
		}

		if count > 0 {
			// 存在则更新
			if err := tx.Model(&tscadaycglossary.TScadaYcGlossary{}).
				Where("id = ?", ycType.ID).
				Updates(map[string]interface{}{
					"type":    ycType.Type,
					"almtype": ycType.Almtype,
					"term":    ycType.Term,
				}).Error; err != nil {
				tx.Rollback()
				return false, fmt.Errorf("更新数据失败: %w", err)
			}
		} else {
			// 不存在则插入
			if err := tx.Create(&ycType).Error; err != nil {
				tx.Rollback()
				return false, fmt.Errorf("创建数据失败: %w", err)
			}
		}
	}
	// 6. 提交事务
	if err := tx.Commit().Error; err != nil {
		return false, fmt.Errorf("提交事务失败: %w", err)
	}
	return true, nil
}

package database

import (
	"fmt"
	"git.utapp.cn/das-go/internal/das-config-server/model/das-yfk/tscadayxglossary"
	"git.utapp.cn/das-go/internal/das-config-server/store"
	"git.utapp.cn/das-go/internal/pkg/code"
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/errors"
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type scadaYxGlossaryRepository struct {
	db *gorm.DB
}

func NewScadaYxGlossaryRepository(ds *datastore) store.ScadaYxGlossaryRepository {
	return &scadaYxGlossaryRepository{
		db: ds.db,
	}
}

func (r *scadaYxGlossaryRepository) DeleteByType(c *gin.Context, id int32) (bool, error) {
	result := r.db.Where("type = ?", id).Delete(&tscadayxglossary.TScadaYxGlossary{})
	if result.Error != nil {
		return false, result.Error
	}
	return true, nil
}

func (r *scadaYxGlossaryRepository) GetMaxId(c *gin.Context) (*tscadayxglossary.TScadaYxGlossary, error) {
	var scadaYxGlossary tscadayxglossary.TScadaYxGlossary
	result := r.db.Order("id desc").First(&scadaYxGlossary)
	if result.Error != nil {
		return nil, result.Error
	}
	return &scadaYxGlossary, nil
}

func (r *scadaYxGlossaryRepository) BatchSave(c *gin.Context, list []*tscadayxglossary.TScadaYxGlossary) (bool, error) {
	result := r.db.Create(list)
	if result.Error != nil {
		return false, result.Error
	}
	return true, nil
}

func (r *scadaYxGlossaryRepository) DeleteByTypeBatch(c *gin.Context, ids []int64) (bool, error) {
	result := r.db.Where("type in ?", ids).Delete(&tscadayxglossary.TScadaYxGlossary{})
	if result.Error != nil {
		return false, result.Error
	}
	return true, nil
}

func (r *scadaYxGlossaryRepository) ListByType(c *gin.Context, idInt int64) ([]*tscadayxglossary.TScadaYxGlossary, error) {
	var scadaYxGlossaryList []*tscadayxglossary.TScadaYxGlossary
	result := r.db.Where("type = ?", idInt).Find(&scadaYxGlossaryList)
	if result.Error != nil {
		return nil, result.Error
	}
	return scadaYxGlossaryList, nil
}

func (r *scadaYxGlossaryRepository) ListByTypeBatch(c *gin.Context, ids []int64) ([]*tscadayxglossary.TScadaYxGlossary, error) {
	var scadaYxGlossaryList []*tscadayxglossary.TScadaYxGlossary
	result := r.db.Where("type in ?", ids).Find(&scadaYxGlossaryList)
	if result.Error != nil {
		return nil, result.Error
	}
	return scadaYxGlossaryList, nil
}

func (r *scadaYxGlossaryRepository) ImportAndUpdateGlossary(c *gin.Context, list []*tscadayxglossary.TScadaYxGlossary) (bool, error) {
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
	for _, yxType := range list {
		var count int64
		if err := tx.Model(&tscadayxglossary.TScadaYxGlossary{}).
			Where("id = ?", yxType.ID).
			Count(&count).Error; err != nil {
			tx.Rollback()
			return false, fmt.Errorf("查询用户是否存在失败: %w", err)
		}

		if count > 0 {
			// 存在则更新
			if err := tx.Model(&tscadayxglossary.TScadaYxGlossary{}).
				Where("id = ?", yxType.ID).
				Updates(map[string]interface{}{
					"type":  yxType.Type,
					"value": yxType.Value,
					"term":  yxType.Term,
				}).Error; err != nil {
				tx.Rollback()
				return false, fmt.Errorf("更新用户失败: %w", err)
			}
		} else {
			// 不存在则插入
			if err := tx.Create(&yxType).Error; err != nil {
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

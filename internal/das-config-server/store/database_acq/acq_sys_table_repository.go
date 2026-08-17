package database_acq

import (
	"fmt"
	"git.utapp.cn/das-go/internal/das-config-server/api/acq"
	"git.utapp.cn/das-go/internal/das-config-server/model/das-yfk-acq/tacqsystable"
	"git.utapp.cn/das-go/internal/das-config-server/store"
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/gormutil"
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
	"time"
)

type acqSysTableRepository struct {
	db *gorm.DB
}

func NewAcqSysTableRepository(ds *datastore) store.AcqSysTableRepository {
	return &acqSysTableRepository{
		db: ds.db,
	}
}

func (a acqSysTableRepository) PublishAll(context *gin.Context) (bool, error) {
	times := time.Now().UnixMilli()
	updateMap := map[string]interface{}{
		"publish_flag": 1,
		"publish_time": times,
		"version":      gorm.Expr("version + 1"),
	}
	res := a.db.WithContext(context).Model(&tacqsystable.TSysTable{}).Where("1=1").
		Updates(updateMap)
	if res.Error != nil {
		return false, res.Error
	}
	return true, nil
}

func (a acqSysTableRepository) Page(context *gin.Context, dto acq.AcqCchPageDTO) ([]*tacqsystable.TSysTable, int64, error) {
	result := make([]*tacqsystable.TSysTable, 0)
	query := a.db.WithContext(context).Model(&tacqsystable.TSysTable{})

	if dto.Keyword != "" {
		keywordPattern := "%" + dto.Keyword + "%"
		query = query.Where("name LIKE ? or alias_name LIKE ?", keywordPattern, keywordPattern)
	}
	var total int64
	if err := query.Count(&total).Error; err != nil {
		return nil, 0, fmt.Errorf("查询总数失败: %w", err)
	}

	// 分页查询数据
	pageConf := gormutil.GetLimitAndOffset(dto.Page, dto.Rows)
	if err := query.
		Limit(pageConf.Limit).
		Offset(pageConf.Offset).
		Order("name").
		Scan(&result).Error; err != nil {
		return nil, 0, fmt.Errorf("查询数据失败: %w", err)
	}
	return result, total, nil
}

func (a acqSysTableRepository) AssignRelease(context *gin.Context, names []string) (bool, error) {
	times := time.Now().UnixMilli()
	updateMap := map[string]interface{}{
		"publish_flag": 1,
		"publish_time": times,
		"version":      gorm.Expr("version + 1"),
	}
	res := a.db.WithContext(context).Model(&tacqsystable.TSysTable{}).Where("name IN ?", names).Updates(updateMap)
	if res.Error != nil {
		return false, res.Error
	}
	return true, nil
}

func (a acqSysTableRepository) GetById(context *gin.Context, name string) (*tacqsystable.TSysTable, error) {
	var result tacqsystable.TSysTable
	res := a.db.WithContext(context).Model(&tacqsystable.TSysTable{}).First(&result, "name = ?", name)
	if res.Error != nil {
		return nil, res.Error
	}
	return &result, nil
}

func (a acqSysTableRepository) Publish(context *gin.Context, name string) error {
	times := time.Now().UnixMilli()
	updateMap := map[string]interface{}{
		"publish_flag": 1,
		"publish_time": times,
		"version":      gorm.Expr("version + 1"),
	}
	res := a.db.WithContext(context).Model(&tacqsystable.TSysTable{}).Where("name = ?", name).Updates(updateMap)
	if res.Error != nil {
		return res.Error
	}
	return nil
}

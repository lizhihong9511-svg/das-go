package database

import (
	"fmt"
	"git.utapp.cn/das-go/internal/das-config-server/api"
	"git.utapp.cn/das-go/internal/das-config-server/model/das-yfk-acq/tacqsystable"
	"git.utapp.cn/das-go/internal/das-config-server/model/das-yfk/tsystable"
	"git.utapp.cn/das-go/internal/das-config-server/store"
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/gormutil"
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
	"time"
)

type sysTableRepository struct {
	db *gorm.DB
}

func NewSysTableRepository(ds *datastore) store.SysTableRepository {
	return &sysTableRepository{
		db: ds.db,
	}
}

func (r *sysTableRepository) GetById(table string) (*tsystable.TSysTable, error) {
	var result tsystable.TSysTable
	res := r.db.Model(&tsystable.TSysTable{}).Where("name = ?", table).Take(&result)
	if res.Error != nil {
		return nil, res.Error
	}
	return &result, nil
}

func (r *sysTableRepository) Publish(table string) (bool, error) {
	var timestamp int64
	timestamp = time.Now().UnixMilli()
	result := r.db.Model(&tsystable.TSysTable{}).Where("name = ?", table).Updates(map[string]interface{}{
		"publish_flag": 1,
		"publish_time": timestamp,
	})
	if result.Error != nil {
		return false, result.Error
	}
	return true, nil

}

func (r *sysTableRepository) Release(c *gin.Context) (bool, error) {
	var timestamp int64
	timestamp = time.Now().UnixMilli()
	result := r.db.WithContext(c).Session(&gorm.Session{AllowGlobalUpdate: true}).Model(&tsystable.TSysTable{}).Updates(map[string]interface{}{
		"publish_flag": 1,
		"publish_time": timestamp,
	})
	if result.Error != nil {
		return false, result.Error
	}
	return true, nil
}

func (r *sysTableRepository) AssignRelease(c *gin.Context, names []string) (bool, error) {
	var timestamp int64
	timestamp = time.Now().UnixMilli()
	result := r.db.WithContext(c).Model(&tsystable.TSysTable{}).Where("name in (?)", names).Updates(map[string]interface{}{
		"publish_flag": 1,
		"publish_time": timestamp,
	})
	if result.Error != nil {
		return false, result.Error
	}
	return true, nil
}

func (r *sysTableRepository) Page(c *gin.Context, dto api.PageQueryDTO) ([]*tacqsystable.TSysTable, int, error) {
	var list []*tacqsystable.TSysTable
	var total int64
	query := r.db.WithContext(c).Model(&tacqsystable.TSysTable{})
	if dto.Keyword != "" {
		query = query.Where("name like ? or alias_name like ?", "%"+dto.Keyword+"%", "%"+dto.Keyword+"%")
	}
	if err := query.Count(&total).Error; err != nil {
		return nil, 0, fmt.Errorf("查询总数失败: %w", err)
	}
	//查询数据
	pageConf := gormutil.GetLimitAndOffset(dto.Page, dto.Rows)
	if err := query.
		Limit(pageConf.Limit).
		Offset(pageConf.Offset).
		Order("name asc").
		Find(&list).Error; err != nil {
		return nil, 0, fmt.Errorf("查询数据失败: %w", err)
	}
	return list, int(total), nil
}

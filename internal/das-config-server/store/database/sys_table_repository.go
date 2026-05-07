package database

import (
	"git.utapp.cn/das-go/internal/das-config-server/model/das-yfk/tsystable"
	"git.utapp.cn/das-go/internal/das-config-server/store"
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
	result := r.db.Model(&tsystable.TSysTable{}).Update("publish_flag", 1).Update("publish_time", timestamp).
		Where("name = ?", table)
	if result.Error != nil {
		return false, result.Error
	}
	return true, nil

}

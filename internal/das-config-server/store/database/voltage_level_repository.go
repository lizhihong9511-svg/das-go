package database

import (
	"git.utapp.cn/das-go/internal/das-config-server/store"
	"gorm.io/gorm"
)

type voltageLevelRepository struct {
	db *gorm.DB
}

func NewVoltageLevelRepository(ds *datastore) store.VoltageLevelRepository {
	return &voltageLevelRepository{
		db: ds.db,
	}
}

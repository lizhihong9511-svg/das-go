package database_acq

import (
	"git.utapp.cn/das-go/internal/das-config-server/store"
	"gorm.io/gorm"
)

type acqNodeRepository struct {
	db *gorm.DB
}

func NewAcqNodeRepository(ds *datastore) store.AcqNodeRepository {
	return &acqNodeRepository{
		db: ds.db,
	}
}

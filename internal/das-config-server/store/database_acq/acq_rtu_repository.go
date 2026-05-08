package database_acq

import (
	"git.utapp.cn/das-go/internal/das-config-server/model/das-yfk-acq/tacqrtu"
	"git.utapp.cn/das-go/internal/das-config-server/store"
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type acqRtuRepository struct {
	db *gorm.DB
}

func (a acqRtuRepository) ListExcept12(context *gin.Context, list []string, keyword string) ([]tacqrtu.TacqRtu, error) {
	var result []tacqrtu.TacqRtu
	query := a.db.WithContext(context).Model(&tacqrtu.TacqRtu{})
	if keyword != "" {
		query = query.Where("name LIKE ? or mrid LIKE ?", "%"+keyword+"%", "%"+keyword+"%")
	}
	if list != nil && len(list) > 0 {
		query = query.Where("mrid not in ?", list)
	}
	return result, query.Find(&result).Error
}

func (a acqRtuRepository) List(context *gin.Context) ([]*tacqrtu.TacqRtu, error) {
	var result []*tacqrtu.TacqRtu
	err := a.db.WithContext(context).Model(&tacqrtu.TacqRtu{}).Find(&result).Error
	if err != nil {
		return nil, err
	}
	return result, nil
}

func (a acqRtuRepository) GetOneById(context *gin.Context, mrid string) (*tacqrtu.TacqRtu, error) {
	var result tacqrtu.TacqRtu
	err := a.db.WithContext(context).Model(&tacqrtu.TacqRtu{}).Where("mrid = ?", mrid).First(&result).Error
	if err != nil {
		return nil, err
	}
	return &result, nil
}

func NewAcqRtuRepository(ds *datastore) store.AcqRtuRepository {
	return &acqRtuRepository{
		db: ds.db,
	}
}

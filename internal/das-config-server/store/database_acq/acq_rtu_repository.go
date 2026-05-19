package database_acq

import (
	"git.utapp.cn/das-go/internal/das-config-server/api/acq"
	"git.utapp.cn/das-go/internal/das-config-server/model/das-yfk-acq/tacqrtu"
	"git.utapp.cn/das-go/internal/das-config-server/store"
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type acqRtuRepository struct {
	db *gorm.DB
}

func (a acqRtuRepository) AddRtu(c *gin.Context, rtu *tacqrtu.TacqRtu) (bool, error) {
	result := a.db.WithContext(c).Model(&tacqrtu.TacqRtu{}).Create(rtu)
	if result.Error != nil {
		return false, result.Error
	}
	return true, nil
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

func (a acqRtuRepository) GetRTUGroup(context *gin.Context) ([]*acq.AcqGroupDTO, error) {
	var result []*acq.AcqGroupDTO
	err := a.db.WithContext(context).
		Table("t_acq_rtu as r").
		Select("r.*, COUNT(c.mrid) as child_rtu_count, cch.remote_ip as remote_ip, cch.remote_port as remote_port, cch.local_ip as local_ip, cch.local_port as local_port").
		Joins("LEFT JOIN t_acq_rtu c ON r.mrid = c.parent_rtu").
		Joins("LEFT JOIN t_acq_cch cch ON r.master = cch.mrid").
		Where("r.type = ?", 2).
		Group("r.mrid").
		Find(&result).Error

	if err != nil {
		return nil, err
	}
	return result, nil
}

func NewAcqRtuRepository(ds *datastore) store.AcqRtuRepository {
	return &acqRtuRepository{
		db: ds.db,
	}
}

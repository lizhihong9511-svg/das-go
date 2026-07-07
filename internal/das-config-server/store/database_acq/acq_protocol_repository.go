package database_acq

import (
	"fmt"
	"git.utapp.cn/das-go/internal/das-config-server/api/acq"
	"git.utapp.cn/das-go/internal/das-config-server/model/das-yfk-acq/tacqprotocol"
	"git.utapp.cn/das-go/internal/das-config-server/store"
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/gormutil"
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type acqProtocolRepository struct {
	db *gorm.DB
}

func NewAcqProtocolRepository(ds *datastore) store.AcqProtocolRepository {
	return &acqProtocolRepository{
		db: ds.db,
	}
}

func (r acqProtocolRepository) NextId(context *gin.Context) (int32, error) {
	var maxId int32

	// 查询最大ID，如果没有记录则返回1
	err := r.db.WithContext(context).
		Model(&tacqprotocol.TacqProtocol{}).
		Select("COALESCE(MAX(id), 1)").
		Scan(&maxId).Error

	if err != nil {
		return 0, err
	}
	if maxId <= 1000 {
		return 1001, nil
	} else {
		return maxId + 1, nil
	}
}

func (r acqProtocolRepository) Add(context *gin.Context, protocol *tacqprotocol.TacqProtocol) (bool, error) {
	err := r.db.WithContext(context).Create(protocol).Error
	if err != nil {
		return false, err
	}
	return true, nil
}

func (r acqProtocolRepository) Update(context *gin.Context, protocol *tacqprotocol.TacqProtocol) (bool, error) {
	err := r.db.WithContext(context).Save(protocol).Error
	if err != nil {
		return false, err
	}
	return true, nil
}

func (r acqProtocolRepository) Delete(context *gin.Context, id int32) (bool, error) {
	err := r.db.WithContext(context).Delete(&tacqprotocol.TacqProtocol{}, id).Error
	if err != nil {
		return false, err
	}
	return true, nil
}

func (r acqProtocolRepository) QueryById(context *gin.Context, id int32) (*tacqprotocol.TacqProtocol, error) {
	var result tacqprotocol.TacqProtocol
	err := r.db.WithContext(context).Where("id = ?", id).First(&result).Error
	if err != nil {
		return nil, err
	}
	return &result, nil
}

func (r acqProtocolRepository) List(context *gin.Context) ([]*tacqprotocol.TacqProtocol, error) {
	result := make([]*tacqprotocol.TacqProtocol, 0)
	err := r.db.WithContext(context).Find(&result).Error
	if err != nil {
		return nil, err
	}
	return result, nil
}

func (r acqProtocolRepository) Page(context *gin.Context, dto acq.AcqCchPageDTO) ([]*tacqprotocol.TacqProtocol, int64, error) {
	rtuList := make([]*tacqprotocol.TacqProtocol, 0)
	query := r.db.WithContext(context).Model(&tacqprotocol.TacqProtocol{})

	if dto.Keyword != "" {
		keyword := "%" + dto.Keyword + "%"
		query = query.Where("name LIKE ? or id LIKE ?", keyword, keyword)
	}

	var total int64
	if err := query.Count(&total).Error; err != nil {
		return nil, 0, fmt.Errorf("查询总数失败: %w", err)
	}

	// 查询数据
	pageConf := gormutil.GetLimitAndOffset(dto.Page, dto.Rows)
	if err := query.
		Limit(pageConf.Limit).
		Offset(pageConf.Offset).
		Order("id asc").
		Find(&rtuList).Error; err != nil {
		return nil, 0, fmt.Errorf("查询数据失败: %w", err)
	}

	return rtuList, total, nil
}

func (r acqProtocolRepository) GetOneById(c *gin.Context, temp string) (*tacqprotocol.TacqProtocol, error) {
	var result tacqprotocol.TacqProtocol
	if err := r.db.WithContext(c).First(&result, temp).Error; err != nil {
		return nil, err
	}
	return &result, nil
}

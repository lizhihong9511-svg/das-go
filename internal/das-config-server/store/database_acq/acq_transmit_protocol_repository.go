package database_acq

import (
	"fmt"
	"git.utapp.cn/das-go/internal/das-config-server/api/acq"
	"git.utapp.cn/das-go/internal/das-config-server/model/das-yfk-acq/tacqtransmitprotocol"
	"git.utapp.cn/das-go/internal/das-config-server/store"
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/gormutil"
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type acqTransmitProtocolRepository struct {
	db *gorm.DB
}

func NewAcqTransmitProtocolRepository(ds *datastore) store.AcqTransmitProtocolRepository {
	return &acqTransmitProtocolRepository{
		db: ds.db,
	}
}
func (a acqTransmitProtocolRepository) NextId(context *gin.Context) (int, error) {
	var protocol tacqtransmitprotocol.TTransmitProtocol
	result := a.db.WithContext(context).Where(protocol).Order("id desc").Limit(1).Find(&protocol)
	if result.Error != nil {
		return 0, result.Error
	}
	return protocol.Id, nil
}

func (a acqTransmitProtocolRepository) Add(context *gin.Context, protocol tacqtransmitprotocol.TTransmitProtocol) (bool, error) {
	result := a.db.WithContext(context).Create(&protocol)
	if result.Error != nil {
		return false, result.Error
	}
	return true, nil
}

func (a acqTransmitProtocolRepository) Update(context *gin.Context, protocol tacqtransmitprotocol.TTransmitProtocol) (bool, error) {
	result := a.db.WithContext(context).Updates(&protocol)
	if result.Error != nil {
		return false, result.Error
	}
	return true, nil
}

func (a acqTransmitProtocolRepository) Delete(context *gin.Context, idInt int) (bool, error) {
	result := a.db.WithContext(context).Where("id = ?", idInt).Delete(&tacqtransmitprotocol.TTransmitProtocol{})
	if result.Error != nil {
		return false, result.Error
	}
	return true, nil
}

func (a acqTransmitProtocolRepository) BatchDelete(context *gin.Context, listInt []int) (bool, error) {
	result := a.db.WithContext(context).Where("id in (?)", listInt).Delete(&tacqtransmitprotocol.TTransmitProtocol{})
	if result.Error != nil {
		return false, result.Error
	}
	return true, nil
}

func (a acqTransmitProtocolRepository) QueryById(context *gin.Context, idInt int) (*tacqtransmitprotocol.TTransmitProtocol, error) {
	var res *tacqtransmitprotocol.TTransmitProtocol
	result := a.db.WithContext(context).Where("id = ?", idInt).Find(&res)
	if result.Error != nil {
		return nil, result.Error
	}
	return res, nil
}

func (a acqTransmitProtocolRepository) List(context *gin.Context) ([]*tacqtransmitprotocol.TTransmitProtocol, error) {
	var res []*tacqtransmitprotocol.TTransmitProtocol
	result := a.db.WithContext(context).Find(&res)
	if result.Error != nil {
		return nil, result.Error
	}
	return res, nil
}

func (a acqTransmitProtocolRepository) Page(context *gin.Context, dto acq.AcqPointPageQueryDTO) ([]*tacqtransmitprotocol.TTransmitProtocol, int64, error) {
	var res []*tacqtransmitprotocol.TTransmitProtocol
	query := a.db.WithContext(context).Model(&tacqtransmitprotocol.TTransmitProtocol{})
	if dto.Keyword != "" {
		query = query.Where("name like ? or description like ?", "%"+dto.Keyword+"%", "%"+dto.Keyword+"%")
	}
	var total int64
	if err := query.Count(&total).Error; err != nil {
		return nil, 0, fmt.Errorf("查询总数失败: %w", err)
	}
	//查询数据
	pageConf := gormutil.GetLimitAndOffset(dto.Page, dto.Rows)
	if err := query.
		Limit(pageConf.Limit).
		Offset(pageConf.Offset).
		Find(&res).Error; err != nil {
		return nil, 0, fmt.Errorf("查询数据失败: %w", err)
	}
	return res, total, nil
}

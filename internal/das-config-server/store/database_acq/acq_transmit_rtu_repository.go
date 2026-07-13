package database_acq

import (
	"fmt"
	"git.utapp.cn/das-go/internal/das-config-server/api/acq"
	"git.utapp.cn/das-go/internal/das-config-server/model/das-yfk-acq/tacqtransmitrtu"
	"git.utapp.cn/das-go/internal/das-config-server/store"
	"git.utapp.cn/das-go/internal/pkg/code"
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/errors"
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/gormutil"
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type acqTransmitRtuRepository struct {
	db *gorm.DB
}

func NewAcqTransmitRtuRepository(ds *datastore) store.AcqTransmitRtuRepository {
	return &acqTransmitRtuRepository{
		db: ds.db,
	}
}

func (a acqTransmitRtuRepository) Delete(context *gin.Context, mrid string, master string) (bool, error) {
	res := a.db.WithContext(context).Where("mrid = ?", mrid).Where("master = ?", master).Delete(&tacqtransmitrtu.TAcqTransmitRtu{})
	return res.Error == nil, res.Error
}
func (a acqTransmitRtuRepository) Add(context *gin.Context, rtu tacqtransmitrtu.TAcqTransmitRtu) (bool, error) {
	var count int64
	a.db.WithContext(context).Model(&tacqtransmitrtu.TAcqTransmitRtu{}).Where("master = ?", rtu.Master).Count(&count)
	if count > 0 {
		return false, errors.WithCode(code.ErrBusinessCode, "通道重复！插入失败")
	}
	var countName int64
	a.db.WithContext(context).Model(&tacqtransmitrtu.TAcqTransmitRtu{}).Where("name = ?", rtu.Name).Count(&countName)
	if countName > 0 {
		return false, errors.WithCode(code.ErrBusinessCode, "名称重复！插入失败")
	}
	res := a.db.WithContext(context).Create(&rtu)
	return res.Error == nil, res.Error
}

func (a acqTransmitRtuRepository) Update(context *gin.Context, dto acq.UpdateTransmitRtuDTO) (bool, error) {
	var count int64
	a.db.WithContext(context).Model(&tacqtransmitrtu.TAcqTransmitRtu{}).Where("mrid != ?", dto.Mrid).Where("name = ?", dto.Name).Count(&count)
	if count > 0 {
		return false, errors.WithCode(code.ErrBusinessCode, "名称重复！更新失败")
	}
	var coutMaster int64
	a.db.WithContext(context).Model(&tacqtransmitrtu.TAcqTransmitRtu{}).Where("mrid != ?", dto.Mrid).Where("master = ?", dto.MasterAfter).Count(&coutMaster)
	if coutMaster > 0 {
		return false, errors.WithCode(code.ErrBusinessCode, "通道重复！更新失败")
	}
	var updateMap = make(map[string]interface{})
	if dto.Name != "" {
		updateMap["name"] = dto.Name
	}
	if dto.Description != "" {
		updateMap["description"] = dto.Description
	}
	if dto.MasterAfter != "" {
		updateMap["master"] = dto.MasterAfter
	}
	if dto.Addr != nil {
		updateMap["addr"] = dto.Addr
	}
	res := a.db.WithContext(context).Model(&tacqtransmitrtu.TAcqTransmitRtu{}).Where("mrid = ?", dto.Mrid).Where("master = ?", dto.MasterBefore).Updates(updateMap)
	return res.Error == nil, res.Error
}

func (a acqTransmitRtuRepository) List(context *gin.Context) ([]*tacqtransmitrtu.TAcqTransmitRtu, error) {
	var list []*tacqtransmitrtu.TAcqTransmitRtu
	a.db.WithContext(context).Find(&list)
	return list, nil
}

func (a acqTransmitRtuRepository) Count(context *gin.Context) (int64, error) {
	var count int64
	a.db.WithContext(context).Model(&tacqtransmitrtu.TAcqTransmitRtu{}).Count(&count)
	return count, nil
}

func (a acqTransmitRtuRepository) Page(context *gin.Context, dto acq.AcqRTUPageDTO) ([]*tacqtransmitrtu.TAcqTransmitRtu, int64, error) {
	var list []*tacqtransmitrtu.TAcqTransmitRtu
	query := a.db.WithContext(context).Model(&tacqtransmitrtu.TAcqTransmitRtu{})
	if dto.Mrid != "" {
		query = query.Where("mrid = ?", dto.Mrid)
	}
	if dto.Keyword != "" {
		keyword := "%" + dto.Keyword + "%"
		query = query.Where("name LIKE ? or description LIKE ?", keyword, keyword)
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
		Order("mrid desc").
		Find(&list).Error; err != nil {
		return nil, 0, fmt.Errorf("查询数据失败: %w", err)
	}
	return list, total, nil
}

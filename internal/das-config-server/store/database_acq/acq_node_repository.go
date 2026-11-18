package database_acq

import (
	"fmt"
	"git.utapp.cn/das-go/internal/das-config-server/api/acq"
	"git.utapp.cn/das-go/internal/das-config-server/model/das-yfk-acq/tacqcch"
	"git.utapp.cn/das-go/internal/das-config-server/model/das-yfk-acq/tacqnode"
	"git.utapp.cn/das-go/internal/das-config-server/store"
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/errors"
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/gormutil"
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/log"
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type acqNodeRepository struct {
	db *gorm.DB
}

// nodeUpdatableColumns 节点可更新字段列表（单条更新与批量更新共用）。
//
// 使用 Select 显式指定更新列的原因：
//  1. Updates 传结构体时 GORM 默认会跳过零值字段，导致 ip=""、online_flag=false 等
//     "被清零"的变更无法落库（Updates(struct) 只更新非零字段）；
//  2. 显式列表同时限定了可写范围，mrid（主键）不会被误更新。
var nodeUpdatableColumns = []string{
	tacqnode.ColName, tacqnode.ColIp, tacqnode.ColOnlineFlag, tacqnode.ColCjsrvCounts,
}

func NewAcqNodeRepository(ds *datastore) store.AcqNodeRepository {
	return &acqNodeRepository{
		db: ds.db,
	}
}

func (r acqNodeRepository) BatchCreateOrUpdate(context *gin.Context, list []tacqnode.TacqNode) (bool, error) {
	if len(list) == 0 {
		return true, nil
	}

	tx := r.db.WithContext(context).Begin()
	if tx.Error != nil {
		return false, tx.Error
	}
	defer func() {
		if r := recover(); r != nil {
			tx.Rollback()
		}
	}()

	for _, node := range list {
		var existing tacqnode.TacqNode
		result := tx.Where("mrid = ?", node.Mrid).First(&existing)

		if result.Error != nil {
			if errors.Is(result.Error, gorm.ErrRecordNotFound) {
				// 记录不存在，创建新记录
				if err := tx.Create(&node).Error; err != nil {
					tx.Rollback()
					return false, err
				}
			} else {
				tx.Rollback()
				return false, result.Error
			}
		} else {
			// 记录存在，更新记录
			// 使用 Select 指定需要更新的字段，保证零值字段也能被更新
			if err := tx.Model(&existing).Select(nodeUpdatableColumns).Updates(&node).Error; err != nil {
				tx.Rollback()
				return false, err
			}
		}
	}

	if err := tx.Commit().Error; err != nil {
		return false, err
	}
	return true, nil
}

func (r acqNodeRepository) Add(context *gin.Context, node tacqnode.TacqNode) (bool, error) {
	res := r.db.WithContext(context).Create(&node).Error
	if res != nil {
		return false, res
	}
	return true, nil
}

func (r acqNodeRepository) Update(context *gin.Context, node tacqnode.TacqNode) (bool, error) {
	// 使用 Select 指定需要更新的字段，保证零值字段（如 ip=""、online_flag=false、cjsrv_counts=0）也能被更新，
	// 同时限定可写范围，mrid（主键）不会被误更新
	res := r.db.WithContext(context).Model(&tacqnode.TacqNode{}).
		Where("mrid = ?", node.Mrid).
		Select(nodeUpdatableColumns).
		Updates(&node).Error
	if res != nil {
		return false, res
	}
	return true, nil
}

func (r acqNodeRepository) Delete(context *gin.Context, id string) (bool, error) {
	var count int64
	res := r.db.WithContext(context).Model(&tacqcch.TacqCch{}).Where("node_mrid = ?", id).Count(&count).Error
	if count > 0 {
		log.Info("存在关联通道数据")
		return false, nil
	}
	res = r.db.WithContext(context).Where("mrid = ?", id).Delete(&tacqnode.TacqNode{}).Error
	if res != nil {
		return false, res
	}
	return true, nil
}

func (r acqNodeRepository) BatchDelete(context *gin.Context, list []string) (bool, error) {
	var count int64
	res := r.db.WithContext(context).Model(&tacqcch.TacqCch{}).Where("node_mrid in (?)", list).Count(&count).Error
	if count > 0 {
		log.Info("存在关联通道数据")
		return false, nil
	}
	res = r.db.WithContext(context).Where("mrid in ?", list).Delete(&tacqnode.TacqNode{}).Error
	if res != nil {
		return false, res
	}
	return true, nil
}

func (r acqNodeRepository) List(context *gin.Context) ([]*tacqnode.TacqNode, error) {
	result := make([]*tacqnode.TacqNode, 0)
	res := r.db.WithContext(context).Find(&result).Error
	if res != nil {
		return nil, res
	}
	return result, nil
}

func (r acqNodeRepository) Page(context *gin.Context, dto acq.AcqPointPageQueryDTO) ([]*tacqnode.TacqNode, int64, error) {
	rtuList := make([]*tacqnode.TacqNode, 0)
	query := r.db.WithContext(context).Model(&tacqnode.TacqNode{})
	var total int64
	if err := query.Count(&total).Error; err != nil {
		return nil, 0, fmt.Errorf("查询总数失败: %w", err)
	}

	// 查询数据
	pageConf := gormutil.GetLimitAndOffset(dto.Page, dto.Rows)
	if err := query.
		Limit(pageConf.Limit).
		Offset(pageConf.Offset).
		Order("mrid desc").
		Find(&rtuList).Error; err != nil {
		return nil, 0, fmt.Errorf("查询数据失败: %w", err)
	}
	return rtuList, total, nil
}

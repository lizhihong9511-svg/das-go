package database_acq

import (
	"fmt"
	"git.utapp.cn/das-go/internal/das-config-server/api/acq"
	"git.utapp.cn/das-go/internal/das-config-server/model/das-yfk-acq/tacqrtu"
	"git.utapp.cn/das-go/internal/das-config-server/store"
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/errors"
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/gormutil"
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type acqRtuRepository struct {
	db *gorm.DB
}

// rtuUpdatableColumns RTU 可更新字段列表（批量新增/更新共用）。
//
// 使用 Select 显式指定更新列的原因：
//  1. Updates 传结构体时 GORM 默认会跳过零值字段，导致 type=0、child_rtu_flag=0 等
//     "被清零"的变更无法落库（Updates(struct) 只更新非零字段）；
//  2. 显式列表同时限定了可写范围，mrid（主键）不会被误更新。
//
// 注意：yx_counts/yc_counts/yk_counts/dd_counts/set_counts/fw_counts 为点表计数字段，
// RTU 的 Excel 导入模板不含这些列，若纳入更新范围会在导入时把已有计数覆盖成 NULL，
// 因此这里不列入更新列表（计数由 RTU 编辑接口单独维护）。
var rtuUpdatableColumns = []string{
	tacqrtu.ColName, tacqrtu.ColDescription, tacqrtu.ColAddr,
	tacqrtu.ColMaster, tacqrtu.ColSlave1, tacqrtu.ColSlave2, tacqrtu.ColSlave3,
	tacqrtu.ColSlave4, tacqrtu.ColSlave5, tacqrtu.ColExtend,
	tacqrtu.ColType, tacqrtu.ColChildRtuFlag, tacqrtu.ColParentRtu, tacqrtu.ColIdentifyCode,
}

func NewAcqRtuRepository(ds *datastore) store.AcqRtuRepository {
	return &acqRtuRepository{
		db: ds.db,
	}
}

func (a acqRtuRepository) CountByMaster(context *gin.Context, id string) (int64, error) {
	var count int64
	err := a.db.WithContext(context).Model(&tacqrtu.TacqRtu{}).
		Where("master = ? OR slave1 = ? OR slave2 = ? OR slave3 = ? OR slave4 = ? OR slave5 = ?", id, id, id, id, id, id).
		Count(&count).Error
	if err != nil {
		return 0, err
	}
	return count, nil
}

func (a acqRtuRepository) ListByParentIds(context *gin.Context, list []string) ([]*tacqrtu.TacqRtu, error) {
	var rtuList []*tacqrtu.TacqRtu
	err := a.db.WithContext(context).Model(&tacqrtu.TacqRtu{}).Where("parent_rtu in (?)", list).Find(&rtuList).Error
	if err != nil {
		return nil, err
	}
	return rtuList, nil
}

func (a acqRtuRepository) ListByIds(context *gin.Context, list []string) ([]*tacqrtu.TacqRtu, error) {
	var rtuList []*tacqrtu.TacqRtu
	res := a.db.WithContext(context).Model(&tacqrtu.TacqRtu{})
	if len(list) > 0 {
		res.Where("mrid in (?)", list)
	}
	res.Find(&rtuList)
	if res.Error != nil {
		return nil, res.Error
	}
	return rtuList, nil
}

func (a acqRtuRepository) ListByType(context *gin.Context, typeTmp int32) ([]*tacqrtu.TacqRtu, error) {
	var rtuList []*tacqrtu.TacqRtu
	err := a.db.WithContext(context).Model(&tacqrtu.TacqRtu{}).Where("type = ?", typeTmp).Find(&rtuList).Error
	if err != nil {
		return nil, err
	}
	return rtuList, nil
}

func (a acqRtuRepository) Page(context *gin.Context, dto acq.AcqRTUPageDTO) ([]*tacqrtu.TacqRtu, int64, error) {
	rtuList := make([]*tacqrtu.TacqRtu, 0)
	query := a.db.WithContext(context).Model(&tacqrtu.TacqRtu{})

	if dto.Mrid != "" {
		query = query.Where("mrid = ?", dto.Mrid)
	}
	if dto.Keyword != "" {
		keyword := "%" + dto.Keyword + "%"
		query = query.Where("name LIKE ? OR mrid LIKE ?", keyword, keyword)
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
		Order("mrid desc").
		Find(&rtuList).Error; err != nil {
		return nil, 0, fmt.Errorf("查询数据失败: %w", err)
	}

	return rtuList, total, nil
}

func (a acqRtuRepository) BatchCreateOrUpdate(context *gin.Context, list []tacqrtu.TacqRtu) (bool, error) {
	if len(list) == 0 {
		return true, nil
	}

	tx := a.db.WithContext(context).Begin()
	if tx.Error != nil {
		return false, tx.Error
	}
	defer func() {
		if r := recover(); r != nil {
			tx.Rollback()
		}
	}()

	for _, rtu := range list {
		var existing tacqrtu.TacqRtu
		result := tx.Where("mrid = ?", rtu.Mrid).First(&existing)

		if result.Error != nil {
			if errors.Is(result.Error, gorm.ErrRecordNotFound) {
				// 记录不存在，创建新记录
				if err := tx.Create(&rtu).Error; err != nil {
					tx.Rollback()
					return false, err
				}
			} else {
				tx.Rollback()
				return false, result.Error
			}
		} else {
			// 记录存在，更新记录
			// 使用 Select 指定需要更新的字段，保证零值字段（如 type=0、child_rtu_flag=0）也能被更新，
			// 同时限定可写范围，mrid（主键）不会被误更新
			if err := tx.Model(&existing).Select(rtuUpdatableColumns).Updates(&rtu).Error; err != nil {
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

func (a acqRtuRepository) Count(context *gin.Context) (int64, error) {
	var count int64
	err := a.db.WithContext(context).Model(&tacqrtu.TacqRtu{}).Where("type not in (?)", 1).Count(&count).Error
	if err != nil {
		return 0, err
	}
	return count, nil
}

func (a acqRtuRepository) ListExceptChildren(context *gin.Context, list []int32, keyword string) ([]*tacqrtu.TacqRtu, error) {
	var result []*tacqrtu.TacqRtu
	query := a.db.WithContext(context).Model(&tacqrtu.TacqRtu{})
	if keyword != "" {
		query = query.Where("name LIKE ? or mrid LIKE ?", "%"+keyword+"%", "%"+keyword+"%")
	}
	if list != nil && len(list) > 0 {
		query = query.Where("child_rtu_flag not in (?)", list)
	}
	return result, query.Find(&result).Error
}

func (a acqRtuRepository) RemoveById(context *gin.Context, id string) (bool, error) {
	result := a.db.WithContext(context).Model(&tacqrtu.TacqRtu{}).Where("mrid = ?", id).Delete(&tacqrtu.TacqRtu{})
	if result.Error != nil {
		return false, result.Error
	}
	return true, nil
}

func (a acqRtuRepository) UpdateRtu(context *gin.Context, t *tacqrtu.TacqRtu) (bool, error) {
	result := a.db.WithContext(context).Model(&tacqrtu.TacqRtu{}).Where("mrid = ?", t.Mrid).Select(rtuUpdatableColumns).Updates(t)
	if result.Error != nil {
		return false, result.Error
	}
	return true, nil
}

func (a acqRtuRepository) BatchAddRtu(context *gin.Context, rtus []*tacqrtu.TacqRtu) (bool, error) {
	result := a.db.WithContext(context).Model(&tacqrtu.TacqRtu{}).CreateInBatches(rtus, 100)
	if result.Error != nil {
		return false, result.Error
	}
	return true, nil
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
		query = query.Where("mrid not in (?)", list)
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

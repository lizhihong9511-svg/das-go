package database_acq

import (
	"errors"
	"fmt"
	"git.utapp.cn/das-go/internal/das-config-server/api/acq"
	"git.utapp.cn/das-go/internal/das-config-server/model/das-yfk-acq/tacqyx"
	"git.utapp.cn/das-go/internal/das-config-server/store"
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/gormutil"
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type acqYxRepository struct {
	db *gorm.DB
}

func (a acqYxRepository) Page(context *gin.Context, list []string, page *int64, rows *int64, keyword string) ([]tacqyx.TacqYx, int64, error) {
	var yxList []tacqyx.TacqYx
	query := a.db.WithContext(context).Model(&tacqyx.TacqYx{})
	if keyword != "" {
		query = query.Where("mrid like ?", "%"+keyword+"%")
	}
	if len(list) > 0 {
		query = query.Where("mrid in ?", list)
	}
	var total int64
	if err := query.Count(&total).Error; err != nil {
		return nil, 0, fmt.Errorf("查询总数失败: %w", err)
	}
	//查询数据
	pageConf := gormutil.GetLimitAndOffset(page, rows)
	if err := query.
		Limit(pageConf.Limit).
		Offset(pageConf.Offset).
		Order("mrid desc").
		Find(&yxList).Error; err != nil {
		return nil, 0, fmt.Errorf("查询数据失败: %w", err)
	}
	return yxList, total, nil
}

func (a acqYxRepository) GetListLeftLike(context *gin.Context, mrid string) ([]*tacqyx.TacqYx, error) {
	var yxList []*tacqyx.TacqYx
	if err := a.db.WithContext(context).Model(&tacqyx.TacqYx{}).Where("mrid like ?", mrid+":%").Find(&yxList).Error; err != nil {
		return nil, err
	}
	return yxList, nil
}

func (a acqYxRepository) BatchDeleteByIds(context *gin.Context, list []string) (bool, error) {
	result := a.db.WithContext(context).Model(&tacqyx.TacqYx{}).Where("mrid in ?", list).Delete(&tacqyx.TacqYx{})
	if result.Error != nil {
		return false, result.Error
	}
	return true, nil
}

func (a acqYxRepository) CascadeDelete(context *gin.Context, mrid string, no string) (bool, error) {
	result := a.db.WithContext(context).Model(&tacqyx.TacqYx{}).Where("mrid = ?", mrid).Where("point_no = ?", no).Delete(&tacqyx.TacqYx{})
	if result.Error != nil {
		return false, result.Error
	}
	return true, nil
}

func (a acqYxRepository) UpdatePrefix(context *gin.Context, list []tacqyx.TacqYx) (int, error) {
	// 空列表直接返回成功
	if len(list) == 0 {
		return 0, nil
	}

	// 开启数据库事务（保证全部成功或全部失败）
	tx := a.db.WithContext(context).Begin()
	defer func() {
		if r := recover(); r != nil {
			tx.Rollback()
		}
	}()

	// 循环根据 mrid 更新 prefix
	for _, point := range list {
		err := tx.Model(&tacqyx.TacqYx{}).
			Where("rtu_mrid = ?", point.RtuMrid).
			Where("point_no = ?", point.PointNo). // 等价 eq(AcqYx::getMrid, mrid)
			Update("prefix", point.Prefix).Error  // 等价 set(AcqYx::getPrefix, prefix)

		if err != nil {
			tx.Rollback()
			return 0, err
		}
	}

	// 提交事务
	if err := tx.Commit().Error; err != nil {
		return 0, err
	}

	return len(list), nil
}

func (a acqYxRepository) BatchUpdatePrefix(context *gin.Context, list []tacqyx.TacqYx) (bool, error) {
	// 空列表直接返回成功
	if len(list) == 0 {
		return true, nil
	}

	// 开启数据库事务（保证全部成功或全部失败）
	tx := a.db.WithContext(context).Begin()
	defer func() {
		if r := recover(); r != nil {
			tx.Rollback()
		}
	}()

	// 循环根据 mrid 更新 prefix
	for _, point := range list {
		err := tx.Model(&tacqyx.TacqYx{}).
			Where("mrid = ?", point.Mrid).       // 等价 eq(AcqYx::getMrid, mrid)
			Update("prefix", point.Prefix).Error // 等价 set(AcqYx::getPrefix, prefix)

		if err != nil {
			tx.Rollback()
			return false, err
		}
	}

	// 提交事务
	if err := tx.Commit().Error; err != nil {
		return false, err
	}

	return true, nil
}

func (a acqYxRepository) BatchUpdateListAcqPointPrefix(context *gin.Context, list []acq.AcqPoint) (bool, error) {
	// 空列表直接返回成功
	if len(list) == 0 {
		return true, nil
	}

	// 开启数据库事务（保证全部成功或全部失败）
	tx := a.db.WithContext(context).Begin()
	defer func() {
		if r := recover(); r != nil {
			tx.Rollback()
		}
	}()

	// 循环根据 mrid 更新 prefix
	for _, point := range list {
		err := tx.Model(&tacqyx.TacqYx{}).
			Where("mrid = ?", point.Mrid).       // 等价 eq(AcqYx::getMrid, mrid)
			Update("prefix", point.Prefix).Error // 等价 set(AcqYx::getPrefix, prefix)

		if err != nil {
			tx.Rollback()
			return false, err
		}
	}

	// 提交事务
	if err := tx.Commit().Error; err != nil {
		return false, err
	}

	return true, nil
}

func (a acqYxRepository) GetOneById(context *gin.Context, mrid string) (*tacqyx.TacqYx, error) {
	var yx tacqyx.TacqYx
	if err := a.db.WithContext(context).Model(&tacqyx.TacqYx{}).Where("mrid = ?", mrid).First(&yx).Error; err != nil {
		return nil, err
	}
	return &yx, nil
}

func (a acqYxRepository) BatchUpdate(context *gin.Context, batch []*tacqyx.TacqYx) (bool, error) {
	// 空数据直接返回
	if len(batch) == 0 {
		return true, nil
	}

	// 开启事务
	tx := a.db.WithContext(context).Begin()
	defer func() {
		if r := recover(); r != nil {
			tx.Rollback()
		}
	}()

	// 逐条更新（GORM 批量更新推荐方式）
	for _, item := range batch {
		if err := tx.Save(item).Error; err != nil {
			tx.Rollback()
			return false, err
		}
	}

	// 提交事务
	if err := tx.Commit().Error; err != nil {
		return false, err
	}

	return true, nil
}

func (a acqYxRepository) BatchAdd(context *gin.Context, batch []*tacqyx.TacqYx) (bool, error) {
	result := a.db.WithContext(context).Model(&tacqyx.TacqYx{}).Create(batch)
	return result.Error == nil, result.Error
}

func (a acqYxRepository) ListByMrids(context *gin.Context, list []string) ([]*tacqyx.TacqYx, error) {
	var yxList []*tacqyx.TacqYx
	if err := a.db.WithContext(context).Model(&tacqyx.TacqYx{}).Where("mrid in ?", list).Find(&yxList).Error; err != nil {
		return nil, err
	}
	return yxList, nil
}

func NewAcqYxRepository(ds *datastore) store.AcqYxRepository {
	return &acqYxRepository{
		db: ds.db,
	}
}

func (a acqYxRepository) NextPointNo(context *gin.Context, mrid string) (int32, error) {
	var maxPointNo int32
	if err := a.db.WithContext(context).Table("t_acq_yx").
		Select("IFNULL(MAX(point_no), 0)").
		Where("rtu_mrid = ?", mrid).
		Scan(&maxPointNo).Error; err != nil {
		return 0, err
	}
	return maxPointNo, nil
}

func (a acqYxRepository) Add(context *gin.Context, yx tacqyx.TacqYx) (bool, error) {
	var count int64
	if err := a.db.WithContext(context).Table("t_acq_yx").Where("rtu_mrid = ?", yx.RtuMrid).Where("point_no = ?", yx.PointNo).Count(&count).Error; err != nil {
		return false, err
	}
	if count > 0 {
		return false, errors.New("数据重复,RTU号:" + yx.RtuMrid + "点序号已经存在:" + string(yx.PointNo))
	}
	if err := a.db.WithContext(context).Model(&tacqyx.TacqYx{}).Create(&yx).Error; err != nil {
		return false, err
	}
	return true, nil
}

func (a acqYxRepository) Update(context *gin.Context, yx tacqyx.TacqYx) (bool, error) {
	result := a.db.WithContext(context).Model(&tacqyx.TacqYx{}).Where("mrid = ?", yx.Mrid).Updates(&yx)
	return result.Error == nil, result.Error
}

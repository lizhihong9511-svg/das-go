package database_acq

import (
	"fmt"
	"git.utapp.cn/das-go/internal/das-config-server/api/acq"
	"git.utapp.cn/das-go/internal/das-config-server/model/das-yfk-acq/tacqdd"
	"git.utapp.cn/das-go/internal/das-config-server/store"
	"git.utapp.cn/das-go/internal/pkg/code"
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/errors"
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/gormutil"
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
	"strings"
)

type acqDdRepository struct {
	db *gorm.DB
}

func NewAcqDdRepository(ds *datastore) store.AcqDdRepository {
	return &acqDdRepository{
		db: ds.db,
	}
}

func (r acqDdRepository) NoTransmitPage(context *gin.Context, dto acq.AcqPointPageQueryDTO) ([]tacqdd.TacqDd, int64, error) {
	var ddList []tacqdd.TacqDd
	var total int64
	var idList []string
	if dto.RtuMrids != "" {
		idList = strings.Split(dto.RtuMrids, ",")
	}
	db := r.db.WithContext(context)
	// 构造子查询 select mrid from t\_transmit\_yx
	subQuery := db.Table("t_transmit_dd").Select("mrid")
	if dto.TransmitRtuMrid != "" {
		subQuery = subQuery.Where("rtu_mrid = ?", dto.TransmitRtuMrid)
	}

	// 主查询
	tx := db.Model(&tacqdd.TacqDd{}).Where("mrid NOT IN (?)", subQuery)

	// rtu\_mrid in 条件
	if len(idList) > 0 {
		tx = tx.Where("rtu_mrid IN (?)", idList)
	}
	if keyword := dto.Keyword; keyword != "" {
		tx = tx.Where("mrid like ? or name like ?", "%"+keyword+"%", "%"+keyword+"%")
	}
	if err := tx.Count(&total).Error; err != nil {
		return nil, 0, fmt.Errorf("查询总数失败: %w", err)
	}
	//查询数据
	pageConf := gormutil.GetLimitAndOffset(dto.Page, dto.Rows)
	if err := tx.
		Limit(pageConf.Limit).
		Offset(pageConf.Offset).
		Order("rtu_mrid, point_no").
		Find(&ddList).Error; err != nil {
		return nil, 0, fmt.Errorf("查询数据失败: %w", err)
	}
	return ddList, total, nil
}

func (r acqDdRepository) Count(context *gin.Context) (int64, error) {
	var count int64
	if err := r.db.WithContext(context).Model(&tacqdd.TacqDd{}).Count(&count).Error; err != nil {
		return 0, err
	}
	return count, nil
}

func (r acqDdRepository) GetOneById(context *gin.Context, mrid string) (*tacqdd.TacqDd, error) {
	var dd tacqdd.TacqDd
	if err := r.db.WithContext(context).Model(&tacqdd.TacqDd{}).Where("mrid = ?", mrid).First(&dd).Error; err != nil {
		return nil, err
	}
	return &dd, nil
}

func (r acqDdRepository) Update(context *gin.Context, dd tacqdd.TacqDd) (bool, error) {
	result := r.db.WithContext(context).Model(&tacqdd.TacqDd{}).Where("mrid = ?", dd.Mrid).Updates(&dd)
	return result.RowsAffected > 0, result.Error
}

func (r acqDdRepository) BatchDeleteAcqDd(context *gin.Context, list []string) (bool, error) {
	if len(list) == 0 {
		return true, nil
	}
	result := r.db.WithContext(context).Model(&tacqdd.TacqDd{}).Where("mrid in (?)", list).Delete(&tacqdd.TacqDd{})
	if result.Error != nil {
		return false, result.Error
	}
	return true, nil
}

func (r acqDdRepository) ListByMrids(context *gin.Context, list []string) ([]*tacqdd.TacqDd, error) {
	var ddList []*tacqdd.TacqDd
	if err := r.db.WithContext(context).Model(&tacqdd.TacqDd{}).Where("mrid in (?)", list).Find(&ddList).Error; err != nil {
		return nil, err
	}
	return ddList, nil
}

func (r acqDdRepository) BatchAdd(context *gin.Context, batch []*tacqdd.TacqDd) (bool, error) {
	result := r.db.WithContext(context).Model(&tacqdd.TacqDd{}).Create(batch)
	return result.Error == nil, result.Error
}

func (r acqDdRepository) BatchUpdate(context *gin.Context, batch []*tacqdd.TacqDd) (bool, error) {
	// 空数据直接返回
	if len(batch) == 0 {
		return true, nil
	}

	// 开启事务
	tx := r.db.WithContext(context).Begin()
	defer func() {
		if r := recover(); r != nil {
			tx.Rollback()
		}
	}()

	// 逐条更新（只更新指定字段）
	// 1. 只允许更新 prefix/name/description 三个可编辑字段，
	//   point_no 属于点位基础信息，批量替换时不允许改动；
	// 2. 用 map 传值，保证 name/description 被替换为空串时也能落到库（struct 传值会跳过零值）；
	// 3. Update 不会像 Save 那样在记录不存在时插入新行。
	for _, item := range batch {
		updates := map[string]interface{}{
			tacqdd.ColPrefix:       item.Prefix,
			tacqdd.ColRtuMrid:      item.RtuMrid,
			tacqdd.ColTransmitFlag: item.TransmitFlag,
			tacqdd.ColName:         item.Name,
			tacqdd.ColDescription:  item.Description,
		}
		if err := tx.Model(&tacqdd.TacqDd{}).
			Where("mrid = ?", item.Mrid).
			Select(tacqdd.ColPrefix, tacqdd.ColName, tacqdd.ColDescription, tacqdd.ColRtuMrid, tacqdd.ColTransmitFlag).
			Updates(updates).Error; err != nil {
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

func (r acqDdRepository) Add(context *gin.Context, dd tacqdd.TacqDd) (bool, error) {
	result := r.db.WithContext(context).Model(&tacqdd.TacqDd{}).Create(&dd)
	return result.RowsAffected > 0, result.Error
}

func (r acqDdRepository) NextPointNo(context *gin.Context, mrid string) (int32, error) {
	var maxPointNo int32
	if err := r.db.WithContext(context).Table("t_acq_dd").
		Select("IFNULL(MAX(point_no), 0)").
		Where("rtu_mrid = ?", mrid).
		Scan(&maxPointNo).Error; err != nil {
		return 0, err
	}
	return maxPointNo, nil
}

func (r acqDdRepository) UpdatePrefix(context *gin.Context, list []tacqdd.TacqDd) (int, error) {
	// 空列表直接返回成功
	if len(list) == 0 {
		return 0, nil
	}

	// 开启数据库事务（保证全部成功或全部失败）
	tx := r.db.WithContext(context).Begin()
	defer func() {
		if r := recover(); r != nil {
			tx.Rollback()
		}
	}()

	// 循环根据 mrid 更新 prefix
	for _, point := range list {
		err := tx.Model(&tacqdd.TacqDd{}).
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
func (r acqDdRepository) BatchUpdatePrefix(context *gin.Context, list []tacqdd.TacqDd) (bool, error) {
	// 空列表直接返回成功
	if len(list) == 0 {
		return true, nil
	}

	// 开启数据库事务（保证全部成功或全部失败）
	tx := r.db.WithContext(context).Begin()
	defer func() {
		if r := recover(); r != nil {
			tx.Rollback()
		}
	}()

	// 循环根据 mrid 更新 prefix
	for _, point := range list {
		err := tx.Model(&tacqdd.TacqDd{}).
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

func (r acqDdRepository) CascadeDelete(context *gin.Context, mrid string, noInt32 int32) (bool, error) {
	result := r.db.WithContext(context).Model(&tacqdd.TacqDd{}).Where("rtu_mrid = ?", mrid).Where("point_no = ?", noInt32).Delete(&tacqdd.TacqDd{})
	if result.Error != nil {
		return false, result.Error
	}
	return true, nil
}

func (r acqDdRepository) GetListLeftLike(context *gin.Context, mrid string) ([]*tacqdd.TacqDd, error) {
	var ddList []*tacqdd.TacqDd
	if err := r.db.WithContext(context).Model(&tacqdd.TacqDd{}).Where("mrid LIKE ?", mrid+"%").Find(&ddList).Error; err != nil {
		return nil, err
	}
	return ddList, nil
}

func (r acqDdRepository) Page(context *gin.Context, list []*string, page *int64, rows *int64, keyword string) ([]tacqdd.TacqDd, int64, error) {
	var ddList []tacqdd.TacqDd
	query := r.db.WithContext(context).Model(&tacqdd.TacqDd{})
	if keyword != "" {
		query = query.Where("mrid like ? or name like ?", "%"+keyword+"%", "%"+keyword+"%")
	}
	if list != nil && len(list) > 0 {
		query = query.Where("rtu_mrid in (?)", list)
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
		Find(&ddList).Error; err != nil {
		return nil, 0, fmt.Errorf("查询数据失败: %w", err)
	}
	return ddList, total, nil
}

func (r acqDdRepository) ListByRtuIds(context *gin.Context, list []*string, keyword string) ([]tacqdd.TacqDd, error) {
	var ddList []tacqdd.TacqDd
	query := r.db.WithContext(context).Model(&tacqdd.TacqDd{})
	if list != nil && len(list) > 0 {
		query = query.Where("rtu_mrid in (?)", list)
	}
	if keyword != "" {
		query = query.Where("mrid like ? or name like ?", "%"+keyword+"%", "%"+keyword+"%")
	}
	if err := query.Find(&ddList).Error; err != nil {
		return nil, err
	}
	return ddList, nil
}

func (r acqDdRepository) BatchCreateOrUpdate(context *gin.Context, list []tacqdd.TacqDd) (string, error) {
	// 1. 参数验证
	if len(list) == 0 {
		return "数据列表不能为空", errors.WithCode(code.ErrBusinessCode, "数据列表不能为空")
	}
	// 2. 验证必填字段
	for i, set := range list {
		if set.Mrid == "" {
			return "数据MRID不能为空", fmt.Errorf("第%d条数据MRID不能为空", i+1)
		}
	}
	// 3. 开启事务
	tx := r.db.WithContext(context).Begin()
	if tx.Error != nil {
		return "开启事务失败", fmt.Errorf("开启事务失败: %w", tx.Error)
	}
	// 确保事务回滚
	defer func() {
		if r := recover(); r != nil {
			tx.Rollback()
		}
	}()
	// 5. 批量 Upsert
	err := tx.Clauses(clause.OnConflict{
		Columns: []clause.Column{{Name: "mrid"}}, // 根据 MRID 判断冲突
		DoUpdates: clause.AssignmentColumns([]string{
			"rtu_mrid", "point_no", "prefix",
			"name", "description",
		}),
	}).CreateInBatches(list, 200).Error // 每批200条
	if err != nil {
		tx.Rollback()
		return "批量保存失败", fmt.Errorf("批量保存失败: %w", err)
	}
	// 6. 提交事务
	if err := tx.Commit().Error; err != nil {
		return "提交事务失败", fmt.Errorf("提交事务失败: %w", err)
	}
	return "成功导入!", nil
}
func (r acqDdRepository) GetListByRtu(context *gin.Context, mrid string, noInt32 int32) ([]tacqdd.TacqDd, error) {
	var ddList []tacqdd.TacqDd
	if err := r.db.WithContext(context).Model(&tacqdd.TacqDd{}).Where("rtu_mrid = ?", mrid).Where("point_no = ?", noInt32).Find(&ddList).Error; err != nil {
		return nil, err
	}
	return ddList, nil
}

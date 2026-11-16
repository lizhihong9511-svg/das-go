package database_acq

import (
	"fmt"
	"git.utapp.cn/das-go/internal/das-config-server/api/acq"
	"git.utapp.cn/das-go/internal/das-config-server/model/das-yfk-acq/tacqyx"
	"git.utapp.cn/das-go/internal/das-config-server/store"
	"git.utapp.cn/das-go/internal/pkg/code"
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/errors"
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/gormutil"
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
	"strings"
)

type acqYxRepository struct {
	db *gorm.DB
}

func NewAcqYxRepository(ds *datastore) store.AcqYxRepository {
	return &acqYxRepository{
		db: ds.db,
	}
}

func (a acqYxRepository) NoTransmitPage(context *gin.Context, dto acq.AcqPointPageQueryDTO) ([]tacqyx.TacqYx, int64, error) {
	var yxList []tacqyx.TacqYx
	var total int64
	var idList []string
	if dto.RtuMrids != "" {
		idList = strings.Split(dto.RtuMrids, ",")
	}
	db := a.db.WithContext(context)
	// 构造子查询 select mrid from t\_transmit\_yx
	subQuery := db.Table("t_transmit_yx").Select("mrid")
	if dto.TransmitRtuMrid != "" {
		subQuery = subQuery.Where("rtu_mrid = ?", dto.TransmitRtuMrid)
	}

	// 主查询
	tx := db.Model(&tacqyx.TacqYx{}).Where("mrid NOT IN (?)", subQuery)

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
		Find(&yxList).Error; err != nil {
		return nil, 0, fmt.Errorf("查询数据失败: %w", err)
	}
	return yxList, total, nil
}

func (a acqYxRepository) Count(context *gin.Context) (int64, error) {
	var count int64
	if err := a.db.WithContext(context).Model(&tacqyx.TacqYx{}).Count(&count).Error; err != nil {
		return 0, fmt.Errorf("查询总数失败: %w", err)
	}
	return count, nil
}

func (a acqYxRepository) Page(context *gin.Context, list []*string, page *int64, rows *int64, keyword string) ([]tacqyx.TacqYx, int64, error) {
	var yxList []tacqyx.TacqYx
	query := a.db.WithContext(context).Model(&tacqyx.TacqYx{})
	if keyword != "" {
		query = query.Where("mrid like ? or name like ?", "%"+keyword+"%", "%"+keyword+"%")
	}
	if list != nil && len(list) > 0 {
		query = query.Where("rtu_mrid in ?", list)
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
	result := a.db.WithContext(context).Model(&tacqyx.TacqYx{}).Where("mrid in (?)", list).Delete(&tacqyx.TacqYx{})
	if result.Error != nil {
		return false, result.Error
	}
	return true, nil
}

func (a acqYxRepository) CascadeDelete(context *gin.Context, mrid string, no int32) (bool, error) {
	result := a.db.WithContext(context).Model(&tacqyx.TacqYx{}).Where("rtu_mrid = ?", mrid).Where("point_no = ?", no).Delete(&tacqyx.TacqYx{})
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

	// 逐条更新（只更新指定字段）
	// 1. 只允许更新 prefix/name/description 三个可编辑字段，
	//    rtu_mrid/point_no/transmit_flag 属于点位基础信息，批量替换时不允许改动；
	// 2. 用 map 传值，保证 name/description 被替换为空串时也能落到库（struct 传值会跳过零值）；
	// 3. Update 不会像 Save 那样在记录不存在时插入新行。
	for _, item := range batch {
		updates := map[string]interface{}{
			tacqyx.ColPrefix:       item.Prefix,
			tacqyx.ColRtuMrid:      item.RtuMrid,
			tacqyx.ColTransmitFlag: item.TransmitFlag,
			tacqyx.ColName:         item.Name,
			tacqyx.ColDescription:  item.Description,
		}
		if err := tx.Model(&tacqyx.TacqYx{}).
			Where("mrid = ?", item.Mrid).
			Select(tacqyx.ColPrefix, tacqyx.ColName, tacqyx.ColDescription, tacqyx.ColRtuMrid, tacqyx.ColTransmitFlag).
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

func (a acqYxRepository) BatchAdd(context *gin.Context, batch []*tacqyx.TacqYx) (bool, error) {
	result := a.db.WithContext(context).Model(&tacqyx.TacqYx{}).Create(batch)
	return result.Error == nil, result.Error
}

func (a acqYxRepository) ListByMrids(context *gin.Context, list []string) ([]*tacqyx.TacqYx, error) {
	var yxList []*tacqyx.TacqYx
	if err := a.db.WithContext(context).Model(&tacqyx.TacqYx{}).Where("mrid in (?)", list).Find(&yxList).Error; err != nil {
		return nil, err
	}
	return yxList, nil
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
		return false, errors.WithCode(code.ErrBusinessCode, "数据重复,RTU号:"+yx.RtuMrid+"点序号已经存在:"+string(yx.PointNo))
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

func (a acqYxRepository) ListByRtuId(context *gin.Context, mrid string) ([]tacqyx.TacqYx, error) {
	var yxList []tacqyx.TacqYx
	if err := a.db.WithContext(context).Model(&tacqyx.TacqYx{}).Where("rtu_mrid = ?", mrid).Order("point_no asc").Find(&yxList).Error; err != nil {
		return nil, err
	}
	return yxList, nil
}

func (a acqYxRepository) BatchCreateOrUpdate(context *gin.Context, list []tacqyx.TacqYx) (string, error) {
	// 1. 参数验证
	if len(list) == 0 {
		return "数据列表不能为空", errors.WithCode(code.ErrBusinessCode, "数据列表不能为空")
	}
	// 2. 验证必填字段
	for i, yx := range list {
		if yx.Mrid == "" {
			return "数据MRID不能为空", fmt.Errorf("第%d条数据MRID不能为空", i+1)
		}
	}
	// 3. 开启事务
	tx := a.db.WithContext(context).Begin()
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

func (a acqYxRepository) ListByRtuIds(context *gin.Context, list []string, keyword string) ([]tacqyx.TacqYx, error) {
	var yxList []tacqyx.TacqYx
	query := a.db.WithContext(context).Model(&tacqyx.TacqYx{})
	if keyword != "" {
		query = query.Where("mrid like ? or name like ?", "%"+keyword+"%", "%"+keyword+"%")
	}
	if len(list) > 0 {
		query = query.Where("rtu_mrid in (?)", list)
	}
	if err := query.Find(&yxList).Error; err != nil {
		return nil, err
	}
	return yxList, nil
}
func (a acqYxRepository) GetOneByRtu(context *gin.Context, rtuMrid string, point int32) (*tacqyx.TacqYx, error) {
	var yx tacqyx.TacqYx
	if err := a.db.WithContext(context).Model(&tacqyx.TacqYx{}).Where("rtu_mrid = ?", rtuMrid).Where("point_no = ?", point).First(&yx).Error; err != nil {
		return nil, err
	}
	return &yx, nil
}

func (a acqYxRepository) GetListByRtu(context *gin.Context, mrid string, no int32) ([]tacqyx.TacqYx, error) {
	var yxList []tacqyx.TacqYx
	if err := a.db.WithContext(context).Model(&tacqyx.TacqYx{}).Where("rtu_mrid = ?", mrid).Where("point_no = ?", no).Find(&yxList).Error; err != nil {
		return nil, err
	}
	return yxList, nil
}

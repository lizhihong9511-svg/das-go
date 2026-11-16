package database_acq

import (
	"fmt"
	"git.utapp.cn/das-go/internal/das-config-server/api/acq"
	"git.utapp.cn/das-go/internal/das-config-server/model/das-yfk-acq/tacqyc"
	"git.utapp.cn/das-go/internal/das-config-server/store"
	"git.utapp.cn/das-go/internal/pkg/code"
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/errors"
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/gormutil"
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
	"strings"
)

type acqYcRepository struct {
	db *gorm.DB
}

func NewAcqYcRepository(ds *datastore) store.AcqYcRepository {
	return &acqYcRepository{
		db: ds.db,
	}
}

func (a acqYcRepository) NoTransmitPage(context *gin.Context, dto acq.AcqPointPageQueryDTO) ([]tacqyc.TacqYc, int64, error) {
	var ycList []tacqyc.TacqYc
	var total int64
	var idList []string
	if dto.RtuMrids != "" {
		idList = strings.Split(dto.RtuMrids, ",")
	}
	db := a.db.WithContext(context)
	// 构造子查询 select mrid from t\_transmit\_yx
	subQuery := db.Table("t_transmit_yc").Select("mrid")
	if dto.TransmitRtuMrid != "" {
		subQuery = subQuery.Where("rtu_mrid = ?", dto.TransmitRtuMrid)
	}

	// 主查询
	tx := db.Model(&tacqyc.TacqYc{}).Where("mrid NOT IN (?)", subQuery)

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
		Find(&ycList).Error; err != nil {
		return nil, 0, fmt.Errorf("查询数据失败: %w", err)
	}
	return ycList, total, nil
}

func (a acqYcRepository) Count(context *gin.Context) (int64, error) {
	var count int64
	if err := a.db.WithContext(context).Table("t_acq_yc").Count(&count).Error; err != nil {
		return 0, err
	}
	return count, nil
}

func (a acqYcRepository) NextPointNo(context *gin.Context, mrid string) (int32, error) {
	var maxPointNo int32
	if err := a.db.WithContext(context).Table("t_acq_yc").
		Select("IFNULL(MAX(point_no), 0)").
		Where("rtu_mrid = ?", mrid).
		Scan(&maxPointNo).Error; err != nil {
		return 0, err
	}
	return maxPointNo, nil
}

func (a acqYcRepository) Add(context *gin.Context, yc tacqyc.TacqYc) (bool, error) {
	var count int64
	if err := a.db.WithContext(context).Table("t_acq_yc").Where("rtu_mrid = ?", yc.RtuMrid).Where("point_no = ?", yc.PointNo).Count(&count).Error; err != nil {
		return false, err
	}
	if count > 0 {
		return false, errors.WithCode(code.ErrBusinessCode, "数据重复,RTU号:"+yc.RtuMrid+"点序号已经存在:"+string(yc.PointNo))
	}
	if err := a.db.WithContext(context).Model(&tacqyc.TacqYc{}).Create(&yc).Error; err != nil {
		return false, err
	}
	return true, nil
}

func (a acqYcRepository) ListByMrids(context *gin.Context, list []string) ([]*tacqyc.TacqYc, error) {
	var ycList []*tacqyc.TacqYc
	if err := a.db.WithContext(context).Model(&tacqyc.TacqYc{}).Where("mrid in (?)", list).Find(&ycList).Error; err != nil {
		return nil, err
	}
	return ycList, nil
}

func (a acqYcRepository) BatchAdd(context *gin.Context, batch []*tacqyc.TacqYc) (bool, error) {
	result := a.db.WithContext(context).Model(&tacqyc.TacqYc{}).Create(batch)
	return result.Error == nil, result.Error
}

func (a acqYcRepository) BatchUpdate(context *gin.Context, batch []*tacqyc.TacqYc) (bool, error) {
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
	//   point_no 属于点位基础信息，批量替换时不允许改动；
	// 2. 用 map 传值，保证 name/description 被替换为空串时也能落到库（struct 传值会跳过零值）；
	// 3. Update 不会像 Save 那样在记录不存在时插入新行。
	for _, item := range batch {
		updates := map[string]interface{}{
			tacqyc.ColPrefix:       item.Prefix,
			tacqyc.ColRtuMrid:      item.RtuMrid,
			tacqyc.ColTransmitFlag: item.TransmitFlag,
			tacqyc.ColName:         item.Name,
			tacqyc.ColDescription:  item.Description,
		}
		if err := tx.Model(&tacqyc.TacqYc{}).
			Where("mrid = ?", item.Mrid).
			Select(tacqyc.ColPrefix, tacqyc.ColName, tacqyc.ColDescription, tacqyc.ColRtuMrid, tacqyc.ColTransmitFlag).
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

func (a acqYcRepository) Update(context *gin.Context, yc tacqyc.TacqYc) (bool, error) {
	result := a.db.WithContext(context).Model(&tacqyc.TacqYc{}).Where("mrid = ?", yc.Mrid).Updates(&yc)
	return result.Error == nil, result.Error
}

func (a acqYcRepository) GetOneById(context *gin.Context, mrid string) (*tacqyc.TacqYc, error) {
	var yc tacqyc.TacqYc
	if err := a.db.WithContext(context).Model(&tacqyc.TacqYc{}).Where("mrid = ?", mrid).First(&yc).Error; err != nil {
		return nil, err
	}
	return &yc, nil
}
func (a acqYcRepository) BatchUpdateListAcqPointPrefix(context *gin.Context, list []acq.AcqPoint) (bool, error) {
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
		err := tx.Model(&tacqyc.TacqYc{}).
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
func (a acqYcRepository) BatchUpdatePrefix(context *gin.Context, list []tacqyc.TacqYc) (bool, error) {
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
		err := tx.Model(&tacqyc.TacqYc{}).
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

func (a acqYcRepository) UpdatePrefix(context *gin.Context, list []tacqyc.TacqYc) (int, error) {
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
		err := tx.Model(&tacqyc.TacqYc{}).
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

func (a acqYcRepository) CascadeDelete(context *gin.Context, mrid string, no int32) (bool, error) {
	result := a.db.WithContext(context).Model(&tacqyc.TacqYc{}).Where("rtu_mrid = ?", mrid).Where("point_no = ?", no).Delete(&tacqyc.TacqYc{})
	if result.Error != nil {
		return false, result.Error
	}
	return true, nil
}
func (a acqYcRepository) BatchDeleteByIds(context *gin.Context, list []string) (bool, error) {
	result := a.db.WithContext(context).Model(&tacqyc.TacqYc{}).Where("mrid in (?)", list).Delete(&tacqyc.TacqYc{})
	if result.Error != nil {
		return false, result.Error
	}
	return true, nil
}
func (a acqYcRepository) GetListLeftLike(context *gin.Context, mrid string) ([]*tacqyc.TacqYc, error) {
	var ycList []*tacqyc.TacqYc
	if err := a.db.WithContext(context).Model(&tacqyc.TacqYc{}).Where("mrid like ?", mrid+":%").Find(&ycList).Error; err != nil {
		return nil, err
	}
	return ycList, nil
}

func (a acqYcRepository) Page(context *gin.Context, list []*string, page *int64, rows *int64, keyword string) ([]tacqyc.TacqYc, int64, error) {
	var ycList []tacqyc.TacqYc
	query := a.db.WithContext(context).Model(&tacqyc.TacqYc{})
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
		Find(&ycList).Error; err != nil {
		return nil, 0, fmt.Errorf("查询数据失败: %w", err)
	}
	return ycList, total, nil
}
func (a acqYcRepository) ListByRtuIds(context *gin.Context, mrid []*string, keyword string) ([]tacqyc.TacqYc, error) {
	var ycList []tacqyc.TacqYc
	query := a.db.WithContext(context).Model(&tacqyc.TacqYc{})
	if mrid != nil && len(mrid) > 0 {
		query = query.Where("rtu_mrid in (?)", mrid)
	}
	if keyword != "" {
		query = query.Where("mrid like ? or name like ?", "%"+keyword+"%", "%"+keyword+"%")
	}
	if err := query.Find(&ycList).Error; err != nil {
		return nil, err
	}
	return ycList, nil
}
func (a acqYcRepository) BatchCreateOrUpdate(context *gin.Context, list []tacqyc.TacqYc) (string, error) {
	// 1. 参数验证
	if len(list) == 0 {
		return "数据列表不能为空", errors.WithCode(code.ErrBusinessCode, "数据列表不能为空")
	}
	// 2. 验证必填字段
	for i, yc := range list {
		if yc.Mrid == "" {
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
func (a acqYcRepository) GetOneByRtu(context *gin.Context, mrid string, no int32) (*tacqyc.TacqYc, error) {
	var yc *tacqyc.TacqYc
	if err := a.db.WithContext(context).Model(&tacqyc.TacqYc{}).Where("rtu_mrid = ?", mrid).Where("point_no = ?", no).Find(&yc).Error; err != nil {
		return nil, err
	}
	return yc, nil
}
func (a acqYcRepository) GetListByRtu(context *gin.Context, mrid string, no int32) ([]tacqyc.TacqYc, error) {
	var ycList []tacqyc.TacqYc
	if err := a.db.WithContext(context).Model(&tacqyc.TacqYc{}).Where("rtu_mrid = ?", mrid).Where("point_no = ?", no).Find(&ycList).Error; err != nil {
		return nil, err
	}
	return ycList, nil
}

package database_acq

import (
	"fmt"
	"git.utapp.cn/das-go/internal/das-config-server/api/acq"
	"git.utapp.cn/das-go/internal/das-config-server/model/das-yfk-acq/tacqtransmityx"
	"git.utapp.cn/das-go/internal/das-config-server/store"
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/gormutil"
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
	"strings"
)

type acqTransmitYxRepository struct {
	db *gorm.DB
}

func NewAcqTransmitYxRepository(ds *datastore) store.AcqTransmitYxRepository {
	return &acqTransmitYxRepository{
		db: ds.db,
	}
}

func (a acqTransmitYxRepository) BatchInsertOrSave(context *gin.Context, list []*tacqtransmityx.TAcqTransmitYx) (bool, error) {
	res := a.db.WithContext(context).Save(list)
	return res.Error == nil, res.Error
}

func (a acqTransmitYxRepository) GetExportData(context *gin.Context, list []string) ([]*acq.TransmitExportVo, error) {
	var res []*acq.TransmitExportVo
	db := a.db.WithContext(context)
	// 子查询构造，对应内层JOIN
	subQuery := db.Table("t_transmit_yx yx").
		Select("yx.mrid, yx.rtu_mrid AS rtu_mrid, yx.point_no AS point_no, acqYx.name AS point_name, acqYx.prefix AS point_prefix, rtu.name AS rtu_name").
		Joins("INNER JOIN t_acq_yx acqYx ON yx.mrid = acqYx.mrid").
		Joins("LEFT JOIN t_transmit_rtu rtu ON yx.rtu_mrid = rtu.mrid")

	// 外层主查询 FROM (子查询) t
	mainQuery := db.Table("(?) t", subQuery)

	// 条件1：rtuList IN
	if len(list) > 0 {
		mainQuery = mainQuery.Where("t.rtu_mrid IN (?)", list)
	}

	//查询数据
	if err := mainQuery.
		Order("t.rtu_mrid, t.point_no").
		Find(&res).Error; err != nil {
		return nil, fmt.Errorf("查询数据失败: %w", err)
	}
	return res, nil
}
func (a acqTransmitYxRepository) BatchInsert(context *gin.Context, list []*tacqtransmityx.TAcqTransmitYx) (bool, error) {
	res := a.db.WithContext(context).Create(list)
	return res.Error == nil, res.Error
}

func (a acqTransmitYxRepository) Update(context *gin.Context, t *tacqtransmityx.TAcqTransmitYx) (bool, error) {
	res := a.db.WithContext(context).Save(t)
	return res.Error == nil, res.Error
}

func (a acqTransmitYxRepository) Delete(context *gin.Context, dto *acq.DeleteTransmitByIdDTO) (bool, error) {
	res := a.db.WithContext(context).Where("mrid = ?", dto.Mrid).Where("rtu_mrid = ?", dto.RtuMrid).Delete(&tacqtransmityx.TAcqTransmitYx{})
	return res.Error == nil, res.Error
}

func (a acqTransmitYxRepository) Page(context *gin.Context, dto *acq.TransmitPointPageDTO) ([]*acq.PointPageVo, int64, error) {
	var list []*acq.PointPageVo
	var total int64
	var rtuMrids []string
	if dto.RtuMrid != "" {
		rtuMrids = strings.Split(dto.RtuMrid, ",")
	}
	db := a.db.WithContext(context)
	// 子查询构造，对应内层JOIN
	subQuery := db.Table("t_transmit_yx yx").
		Select("yx.mrid, yx.rtu_mrid AS rtu_mrid, yx.point_no AS point_no, acqYx.name AS collect_name, acqYx.description AS collect_desc, acqYx.prefix AS prefix, rtu.name AS rtu_name").
		Joins("INNER JOIN t_acq_yx acqYx ON yx.mrid = acqYx.mrid").
		Joins("LEFT JOIN t_transmit_rtu rtu ON yx.rtu_mrid = rtu.mrid")

	// 外层主查询 FROM (子查询) t
	mainQuery := db.Table("(?) t", subQuery)

	// 条件1：rtuList IN
	if len(rtuMrids) > 0 {
		mainQuery = mainQuery.Where("t.rtu_mrid IN (?)", rtuMrids)
	}

	// 条件2：keyword 模糊搜索，转义反斜杠
	if dto.Keyword != "" {
		kw := "%" + dto.Keyword + "%"
		mainQuery = mainQuery.Where(
			"(t.mrid LIKE ? OR t.collect_name LIKE ? OR t.collect_desc LIKE ? OR t.rtu_name LIKE ?)",
			kw, kw, kw, kw,
		)
	}
	if err := mainQuery.Count(&total).Error; err != nil {
		return nil, 0, fmt.Errorf("查询总数失败: %w", err)
	}
	//查询数据
	pageConf := gormutil.GetLimitAndOffset(dto.Page, dto.Rows)
	if err := mainQuery.
		Limit(pageConf.Limit).
		Offset(pageConf.Offset).
		Order("t.rtu_mrid, t.point_no").
		Find(&list).Error; err != nil {
		return nil, 0, fmt.Errorf("查询数据失败: %w", err)
	}
	return list, total, nil
}

func (a acqTransmitYxRepository) GetMaxPointNoByRtuId(context *gin.Context, mrid string) (int, error) {
	var result tacqtransmityx.TAcqTransmitYx
	err := a.db.WithContext(context).Model(&tacqtransmityx.TAcqTransmitYx{}).
		Select("MAX(point_no) AS point_no").
		Where("rtu_mrid = ?", mrid).
		Find(&result).Error
	if err != nil {
		return 0, fmt.Errorf("查询最大点号失败: %w", err)
	}
	return int(result.PointNo), nil
}

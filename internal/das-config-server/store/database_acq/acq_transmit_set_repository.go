package database_acq

import (
	"fmt"
	"git.utapp.cn/das-go/internal/das-config-server/api/acq"
	"git.utapp.cn/das-go/internal/das-config-server/model/das-yfk-acq/tacqtransmitset"
	"git.utapp.cn/das-go/internal/das-config-server/store"
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/gormutil"
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
	"strings"
)

type acqTransmitSetRepository struct {
	db *gorm.DB
}

func NewAcqTransmitSetRepository(ds *datastore) store.AcqTransmitSetRepository {
	return &acqTransmitSetRepository{
		db: ds.db,
	}
}

func (a acqTransmitSetRepository) BatchInsertOrSave(context *gin.Context, list []*tacqtransmitset.TAcqTransmitSet) (bool, error) {
	res := a.db.WithContext(context).Save(list)
	return res.Error == nil, res.Error
}

func (a acqTransmitSetRepository) GetExportData(context *gin.Context, list []string) ([]*acq.TransmitExportVo, error) {
	var res []*acq.TransmitExportVo
	db := a.db.WithContext(context)
	// 子查询构造，对应内层JOIN
	subQuery := db.Table("t_transmit_set s").
		Select("s.mrid, s.rtu_mrid AS rtu_mrid, s.point_no AS point_no, acqSet.name AS point_name, acqSet.prefix AS point_prefix, rtu.name AS rtu_name").
		Joins("INNER JOIN t_acq_set acqSet ON s.mrid = acqSet.mrid").
		Joins("LEFT JOIN t_transmit_rtu rtu ON s.rtu_mrid = rtu.mrid")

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

func (a acqTransmitSetRepository) BatchInsert(context *gin.Context, list []*tacqtransmitset.TAcqTransmitSet) (bool, error) {
	res := a.db.WithContext(context).Create(list)
	return res.Error == nil, res.Error
}

func (a acqTransmitSetRepository) Update(context *gin.Context, t *tacqtransmitset.TAcqTransmitSet) (bool, error) {
	res := a.db.WithContext(context).Save(t)
	return res.Error == nil, res.Error
}

func (a acqTransmitSetRepository) Delete(context *gin.Context, dto *acq.DeleteTransmitByIdDTO) (bool, error) {
	res := a.db.WithContext(context).Where("mrid = ?", dto.Mrid).Where("rtu_mrid = ?", dto.RtuMrid).Delete(&tacqtransmitset.TAcqTransmitSet{})
	return res.Error == nil, res.Error
}

func (a acqTransmitSetRepository) Page(context *gin.Context, dto *acq.TransmitPointPageDTO) ([]*acq.PointPageVo, int64, error) {
	var list []*acq.PointPageVo
	var total int64
	var rtuMrids []string
	if dto.RtuMrid != "" {
		rtuMrids = strings.Split(dto.RtuMrid, ",")
	}
	db := a.db.WithContext(context)
	// 子查询构造，对应内层JOIN
	subQuery := db.Table("t_transmit_set s").
		Select("s.mrid, s.rtu_mrid AS rtu_mrid, s.point_no AS point_no, acqSet.name AS collect_name, acqSet.description AS collect_desc, acqSet.prefix AS prefix, rtu.name AS rtu_name").
		Joins("INNER JOIN t_acq_set acqSet ON s.mrid = acqSet.mrid").
		Joins("LEFT JOIN t_transmit_rtu rtu ON s.rtu_mrid = rtu.mrid")

	// 外层主查询 FROM (子查询) t
	mainQuery := db.Table("(?) t", subQuery)

	// 条件1：rtuList IN
	if len(rtuMrids) > 0 {
		mainQuery = mainQuery.Where("t.rtu_mrid IN ?", rtuMrids)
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

func (a acqTransmitSetRepository) GetMaxPointNoByRtuId(context *gin.Context, mrid string) (int, error) {
	var result tacqtransmitset.TAcqTransmitSet
	err := a.db.WithContext(context).Model(&tacqtransmitset.TAcqTransmitSet{}).
		Select("MAX(point_no) AS point_no").
		Where("rtu_mrid = ?", mrid).
		Find(&result).Error
	if err != nil {
		return 0, fmt.Errorf("查询最大点号失败: %w", err)
	}
	return int(result.PointNo), nil
}

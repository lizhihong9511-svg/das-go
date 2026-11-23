package database_acq

import (
	"fmt"
	"git.utapp.cn/das-go/internal/das-config-server/api/acq"
	"git.utapp.cn/das-go/internal/das-config-server/model/das-yfk-acq/tacqtransmityk"
	"git.utapp.cn/das-go/internal/das-config-server/store"
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/gormutil"
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
	"strings"
)

type acqTransmitYkRepository struct {
	db *gorm.DB
}

func NewAcqTransmitYKRepository(ds *datastore) store.AcqTransmitYkRepository {
	return &acqTransmitYkRepository{
		db: ds.db,
	}
}

func (a acqTransmitYkRepository) BatchInsertOrSave(context *gin.Context, list []*tacqtransmityk.TAcqTransmitYk) (bool, error) {
	res := a.db.WithContext(context).Save(list)
	return res.Error == nil, res.Error
}

func (a acqTransmitYkRepository) GetExportData(context *gin.Context, list []string) ([]*acq.TransmitExportVo, error) {
	var res []*acq.TransmitExportVo
	db := a.db.WithContext(context)
	// 子查询构造，对应内层JOIN
	subQuery := db.Table("t_transmit_yk yk").
		Select("yk.mrid, yk.rtu_mrid AS rtu_mrid, yk.point_no AS point_no, acqYk.name AS point_name, acqYk.prefix AS point_prefix, rtu.name AS rtu_name").
		Joins("INNER JOIN t_acq_yk acqYk ON yk.mrid = acqYk.mrid").
		Joins("LEFT JOIN t_transmit_rtu rtu ON yk.rtu_mrid = rtu.mrid")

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
func (a acqTransmitYkRepository) BatchInsert(context *gin.Context, list []*tacqtransmityk.TAcqTransmitYk) (bool, error) {
	res := a.db.WithContext(context).Create(list)
	return res.Error == nil, res.Error
}

func (a acqTransmitYkRepository) Update(context *gin.Context, t *tacqtransmityk.TAcqTransmitYk) (bool, error) {
	res := a.db.WithContext(context).Save(t)
	return res.Error == nil, res.Error
}

func (a acqTransmitYkRepository) Delete(context *gin.Context, dto *acq.DeleteTransmitByIdDTO) (bool, error) {
	res := a.db.WithContext(context).Where("mrid = ?", dto.Mrid).Where("rtu_mrid = ?", dto.RtuMrid).Delete(&tacqtransmityk.TAcqTransmitYk{})
	return res.Error == nil, res.Error
}

func (a acqTransmitYkRepository) Page(context *gin.Context, dto *acq.TransmitPointPageDTO) ([]*acq.PointPageVo, int64, error) {
	var list []*acq.PointPageVo
	var total int64
	var rtuMrids []string
	if dto.RtuMrid != "" {
		rtuMrids = strings.Split(dto.RtuMrid, ",")
	}
	db := a.db.WithContext(context)
	// 子查询构造，对应内层JOIN
	subQuery := db.Table("t_transmit_yk yk").
		Select("yk.mrid, yk.rtu_mrid AS rtu_mrid, yk.point_no AS point_no, acqYk.name AS collect_name, acqYk.description AS collect_desc, acqYk.prefix AS prefix, rtu.name AS rtu_name").
		Joins("INNER JOIN t_acq_yk acqYk ON yk.mrid = acqYk.mrid").
		Joins("LEFT JOIN t_transmit_rtu rtu ON yk.rtu_mrid = rtu.mrid")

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

func (a acqTransmitYkRepository) GetMaxPointNoByRtuId(context *gin.Context, mrid string) (int, error) {
	var result tacqtransmityk.TAcqTransmitYk
	err := a.db.WithContext(context).Model(&tacqtransmityk.TAcqTransmitYk{}).
		Select("MAX(point_no) AS point_no").
		Where("rtu_mrid = ?", mrid).
		Find(&result).Error
	if err != nil {
		return 0, fmt.Errorf("查询最大点号失败: %w", err)
	}
	return int(result.PointNo), nil
}

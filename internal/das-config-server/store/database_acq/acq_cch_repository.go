package database_acq

import (
	"fmt"
	"git.utapp.cn/das-go/internal/das-config-server/api/acq"
	"git.utapp.cn/das-go/internal/das-config-server/model/das-yfk-acq/tacqcch"
	"git.utapp.cn/das-go/internal/das-config-server/store"
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/errors"
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/gormutil"
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
	"strconv"
)

type acqCchRepository struct {
	db *gorm.DB
}

// cchUpdatableColumns 通道可更新字段列表（单条更新与批量更新共用）。
//
// 使用 Select 显式指定更新列的原因：
//  1. Updates 传结构体时，GORM 默认会跳过零值字段，导致 type=0、use_flag=0 等
//     "被清零"的变更无法落库（Updates(struct) 只更新非零字段）；
//  2. 显式列表同时限定了可写范围，mrid（主键）不会被误更新。
var cchUpdatableColumns = []string{
	tacqcch.ColName, tacqcch.ColDescription, tacqcch.ColType, tacqcch.ColNodeMrid,
	tacqcch.ColLocalIp, tacqcch.ColLocalPort, tacqcch.ColRemoteIp, tacqcch.ColRemotePort,
	tacqcch.ColComParam, tacqcch.ColProtocolId, tacqcch.ColProtocolParam,
	tacqcch.ColUseFlag, tacqcch.ColExtend, tacqcch.ColWlglFlag,
}

func NewAcqCchRepository(ds *datastore) store.AcqCchRepository {
	return &acqCchRepository{
		db: ds.db,
	}
}

func (r acqCchRepository) ListAll(context *gin.Context) ([]*tacqcch.TacqCch, error) {
	var result []*tacqcch.TacqCch
	query := r.db.WithContext(context).Model(&tacqcch.TacqCch{})
	query.Find(&result)
	if query.Error != nil {
		return nil, query.Error
	}
	return result, nil
}

func (r acqCchRepository) NoPageAcqInfo(context *gin.Context, dto acq.AcqDTO) ([]*acq.AcqOnlineVO, error) {
	var result []*acq.AcqOnlineVO
	query := r.db.WithContext(context).
		Table("t_acq_cch AS cch").
		Select(`cch.name AS cch_name,
				cch.mrid AS cch_id,
				node.name AS node_name,
				node.mrid AS node_mrid,
				rtu.name AS rtu_name,
				rtu.mrid AS rtu_id,
				cch.remote_ip AS remote_ip,
				cch.remote_port AS remote_port`).
		Joins("LEFT JOIN t_acq_node AS node ON cch.node_mrid = node.mrid").
		Joins("LEFT JOIN t_acq_rtu AS rtu ON (rtu.master = cch.mrid OR rtu.slave1 = cch.mrid "+
			"OR rtu.slave2 = cch.mrid OR rtu.slave3 = cch.mrid "+
			"OR rtu.slave4 = cch.mrid OR rtu.slave5 = cch.mrid)").
		Where("rtu.child_rtu_flag = ?", 0).
		Order("cch.mrid")

	// 根据dto中的条件进行动态查询
	if dto.NodeMrid != "" {
		query = query.Where("cch.node_mrid = ?", dto.NodeMrid)
	}

	if dto.RemoteIp != "" {
		query = query.Where("cch.remote_ip LIKE ? ", "%"+dto.RemoteIp+"%")
	}

	if dto.RemotePort != nil {
		query = query.Where("cch.remote_port LIKE ? ", "%"+strconv.Itoa(*dto.RemotePort)+"%")
	}

	if dto.CchName != "" {
		query = query.Where("cch.name LIKE ? ", "%"+dto.CchName+"%")
	}

	if dto.RtuName != "" {
		query = query.Where("rtu.name LIKE ? ", "%"+dto.RtuName+"%")
	}
	err := query.Find(&result).Error
	if err != nil {
		return nil, err
	}
	return result, nil
}

func (r acqCchRepository) BatchCreateOrUpdate(context *gin.Context, list []tacqcch.TacqCch) (bool, error) {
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

	for _, cch := range list {
		var existing tacqcch.TacqCch
		result := tx.Where("mrid = ?", cch.Mrid).First(&existing)

		if result.Error != nil {
			if errors.Is(result.Error, gorm.ErrRecordNotFound) {
				// 记录不存在，创建新记录
				if err := tx.Create(&cch).Error; err != nil {
					tx.Rollback()
					return false, err
				}
			} else {
				tx.Rollback()
				return false, result.Error
			}
		} else {
			// 记录存在，更新记录
			// 使用 Select 指定需要更新的字段，保证零值字段（如 type=0、use_flag=0）也能被更新
			if err := tx.Model(&existing).Select(cchUpdatableColumns).Updates(&cch).Error; err != nil {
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

func (r acqCchRepository) ListByIds(context *gin.Context, mrid []string) ([]*tacqcch.TacqCch, error) {
	var result []*tacqcch.TacqCch
	query := r.db.WithContext(context).Model(&tacqcch.TacqCch{})
	if len(mrid) > 0 {
		query = query.Where("mrid IN (?)", mrid)
	}
	query.Find(&result)
	if query.Error != nil {
		return nil, query.Error
	}
	return result, nil
}

func (r acqCchRepository) Page(context *gin.Context, dto acq.AcqCchPageDTO) ([]*acq.ChannelPageVo, int64, error) {
	result := make([]*acq.ChannelPageVo, 0)
	query := r.db.WithContext(context).
		Table("t_acq_cch AS cch").
		Select("cch.*, protocol.name AS protocol_name, node.name AS node_name").
		Joins("LEFT JOIN t_acq_protocol AS protocol ON cch.protocol_id = protocol.id").
		Joins("LEFT JOIN t_acq_node AS node ON cch.node_mrid = node.mrid")

	if dto.NodeMrid != "" {
		query = query.Where("cch.node_mrid = ?", dto.NodeMrid)
	}
	if dto.Ip != "" {
		ipPattern := "%" + dto.Ip + "%"
		query = query.Where("(cch.local_ip LIKE ? OR cch.remote_ip LIKE ?)", ipPattern, ipPattern)
	}
	if dto.Port != "" {
		portPattern := "%" + dto.Port + "%"
		query = query.Where("(cch.local_port LIKE ? OR cch.remote_port LIKE ?)", portPattern, portPattern)
	}
	if dto.Keyword != "" {
		keywordPattern := "%" + dto.Keyword + "%"
		query = query.Where("(cch.mrid LIKE ? OR cch.name LIKE ?)", keywordPattern, keywordPattern)
	}
	if dto.UseFlag != nil {
		query = query.Where("cch.use_flag = ?", dto.UseFlag)
	}

	var total int64
	if err := query.Count(&total).Error; err != nil {
		return nil, 0, fmt.Errorf("查询总数失败: %w", err)
	}

	// 分页查询数据
	pageConf := gormutil.GetLimitAndOffset(dto.Page, dto.Rows)
	if err := query.
		Limit(pageConf.Limit).
		Offset(pageConf.Offset).
		Order("cch.mrid").
		Scan(&result).Error; err != nil {
		return nil, 0, fmt.Errorf("查询数据失败: %w", err)
	}

	// 设置TypeName字段
	for _, item := range result {
		switch item.Type {
		case 0:
			item.TypeName = "TCP客户端"
		case 1:
			item.TypeName = "TCP服务端"
		case 2:
			item.TypeName = "UDP"
		case 3:
			item.TypeName = "串口"
		case 4:
			item.TypeName = "SDK"
		default:
			item.TypeName = "未知类型"
		}
	}
	return result, total, nil
}

func (r acqCchRepository) Count(context *gin.Context) (int64, error) {
	var count int64
	err := r.db.WithContext(context).Model(&tacqcch.TacqCch{}).Count(&count).Error
	if err != nil {
		return 0, err
	}
	return count, nil
}

func (r acqCchRepository) ListChannelView(context *gin.Context) ([]*acq.ChannelExcelVo, error) {
	var result []*acq.ChannelExcelVo

	err := r.db.WithContext(context).
		Table("t_acq_cch").
		Select(`t_acq_cch.mrid AS mrid,
				t_acq_cch.name AS name,
				t_acq_cch.description AS des,
				t_acq_cch.type AS type,
				t_acq_cch.node_mrid AS node_mrid,
				t_acq_cch.local_ip AS local_ip,
				t_acq_cch.local_port AS local_port,
				t_acq_cch.remote_ip AS remote_ip,
				t_acq_cch.remote_port AS remote_port,
				t_acq_cch.com_param AS com_param,
				t_acq_cch.protocol_id AS protocol_id,
				t_acq_cch.protocol_param AS protocol_param,
				t_acq_cch.use_flag AS use_flag,
				t_acq_cch.extend AS extend,
				t_acq_protocol.name AS protocol_name,
				t_acq_node.name AS node_name`).
		Joins("LEFT JOIN t_acq_protocol ON t_acq_cch.protocol_id = t_acq_protocol.id").
		Joins("LEFT JOIN t_acq_node ON t_acq_cch.node_mrid = t_acq_node.mrid").
		Scan(&result).Error

	if err != nil {
		return nil, err
	}

	// 由于SQL查询中没有返回TypeName字段，我们可以根据Type字段值设置TypeName
	for _, item := range result {
		switch item.Type {
		case "0":
			item.TypeName = "TCP客户端"
		case "1":
			item.TypeName = "TCP服务端"
		case "2":
			item.TypeName = "UDP"
		case "3":
			item.TypeName = "串口"
		case "4":
			item.TypeName = "SDK"
		default:
			item.TypeName = "未知类型"
		}
	}

	return result, nil
}

func (r acqCchRepository) Delete(context *gin.Context, id string) (bool, error) {
	if err := r.db.WithContext(context).Model(&tacqcch.TacqCch{}).Where("mrid = ?", id).Delete(&tacqcch.TacqCch{}).Error; err != nil {
		return false, err
	}
	return true, nil
}

func (r acqCchRepository) Update(context *gin.Context, channel tacqcch.TacqCch) (bool, error) {
	var count int64
	r.db.WithContext(context).Model(&tacqcch.TacqCch{}).Where("mrid != ?", channel.Mrid).Where("name = ?", channel.Name).Count(&count)
	if count > 0 {
		return false, nil
	}
	// 使用Select指定所有需要更新的字段，这样即使字段值为零值也会被更新
	if err := r.db.WithContext(context).Model(&tacqcch.TacqCch{}).Where("mrid = ?", channel.Mrid).
		Select(cchUpdatableColumns).
		Updates(&channel).Error; err != nil {
		return false, err
	}
	return true, nil
}

func (r acqCchRepository) Add(context *gin.Context, channel tacqcch.TacqCch) (bool, error) {
	var count int64
	var countMrid int64
	r.db.WithContext(context).Model(&tacqcch.TacqCch{}).Where("mrid = ?", channel.Mrid).Count(&countMrid)
	r.db.WithContext(context).Model(&tacqcch.TacqCch{}).Where("name = ?", channel.Name).Count(&count)
	if countMrid > 0 || count > 0 {
		return false, nil
	}
	if err := r.db.WithContext(context).Model(&tacqcch.TacqCch{}).Create(&channel).Error; err != nil {
		return false, err
	}
	return true, nil
}

func (r acqCchRepository) AddChannel(context *gin.Context, channel *tacqcch.TacqCch) (bool, error) {
	if err := r.db.WithContext(context).Model(&tacqcch.TacqCch{}).Create(&channel).Error; err != nil {
		return false, err
	}
	return true, nil
}

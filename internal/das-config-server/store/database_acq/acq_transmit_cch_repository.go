package database_acq

import (
	"fmt"
	"git.utapp.cn/das-go/internal/das-config-server/api/acq"
	"git.utapp.cn/das-go/internal/das-config-server/model/das-yfk-acq/tacqtransmitchannel"
	"git.utapp.cn/das-go/internal/das-config-server/model/das-yfk-acq/tacqtransmitrtu"
	"git.utapp.cn/das-go/internal/das-config-server/store"
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/gormutil"
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type acqTransmitCchRepository struct {
	db *gorm.DB
}

// transmitCchUpdatableColumns 透传通道可更新字段列表。
//
// 使用 Select 显式指定更新列的原因：
//  1. Updates 传结构体时 GORM 默认会跳过零值字段，导致 type=0、use_flag=0 等
//     "被清零"的变更无法落库（Updates(struct) 只更新非零字段）；
//  2. 显式列表同时限定了可写范围，mrid（主键）不会被误更新。
var transmitCchUpdatableColumns = []string{
	tacqtransmitchannel.ColName, tacqtransmitchannel.ColDescription, tacqtransmitchannel.ColType,
	tacqtransmitchannel.ColNodeMrid, tacqtransmitchannel.ColLocalIp, tacqtransmitchannel.ColLocalPort,
	tacqtransmitchannel.ColRemoteIp, tacqtransmitchannel.ColRemotePort, tacqtransmitchannel.ColComParam,
	tacqtransmitchannel.ColProtocolId, tacqtransmitchannel.ColProtocolParam,
	tacqtransmitchannel.ColUseFlag, tacqtransmitchannel.ColExtend,
}

func NewAcqTransmitCchRepository(ds *datastore) store.AcqTransmitCchRepository {
	return &acqTransmitCchRepository{
		db: ds.db,
	}
}

func (a acqTransmitCchRepository) Add(context *gin.Context, channel tacqtransmitchannel.TTransmitCch) (bool, error) {
	res := a.db.WithContext(context).Create(&channel)
	return res.Error == nil, res.Error
}

func (a acqTransmitCchRepository) Update(context *gin.Context, channel tacqtransmitchannel.TTransmitCch) (bool, error) {
	// 使用 Select 指定需要更新的字段，保证零值字段（如 type=0、use_flag=0）也能被更新，
	// 同时限定可写范围，mrid（主键）不会被误更新
	res := a.db.WithContext(context).Model(&tacqtransmitchannel.TTransmitCch{}).
		Where("mrid = ?", channel.Mrid).
		Select(transmitCchUpdatableColumns).
		Updates(&channel)
	return res.Error == nil, res.Error
}

func (a acqTransmitCchRepository) Delete(context *gin.Context, id string) (bool, error) {
	res := a.db.WithContext(context).Where("mrid = ?", id).Delete(&tacqtransmitchannel.TTransmitCch{})
	return res.Error == nil, res.Error
}

func (a acqTransmitCchRepository) BatchDelete(context *gin.Context, list []string) (bool, error) {
	res := a.db.WithContext(context).Where("mrid in (?)", list).Delete(&tacqtransmitchannel.TTransmitCch{})
	return res.Error == nil, res.Error
}

func (a acqTransmitCchRepository) FindByMrid(context *gin.Context, mrid string) (*tacqtransmitchannel.TTransmitCch, error) {
	var channel *tacqtransmitchannel.TTransmitCch
	res := a.db.WithContext(context).Where("mrid = ?", mrid).First(&channel)
	if res.Error != nil {
		return nil, res.Error
	}
	return channel, nil
}

func (a acqTransmitCchRepository) ListChannelView(context *gin.Context) ([]*acq.ChannelExcelVO, error) {
	var result []*acq.ChannelExcelVO
	db := a.db.WithContext(context).Table("t_transmit_cch cch").
		Select(`
			cch.mrid,cch.namee,cch.description AS des,cch.type,cch.node_mrid,cch.local_ip,cch.local_port,cch.remote_ip,cch.remote_port,
               cch.com_param,cch.protocol_id,cch.protocol_param,cch.use_flag,cch.extend,protocol.name AS protocol_name,node.name AS node_name
		`).
		Joins("LEFT JOIN t_transmit_protocol AS protocol ON cch.protocol_id = protocol.id").
		Joins("LEFT JOIN t_acq_node AS node ON cch.node_mrid = node.mrid")
	err := db.Find(&result).Error
	if err != nil {
		return nil, err
	}
	return result, nil
}

func (a acqTransmitCchRepository) Count(context *gin.Context) (int64, error) {
	var count int64
	err := a.db.WithContext(context).Model(&tacqtransmitchannel.TTransmitCch{}).Count(&count).Error
	if err != nil {
		return 0, err
	}
	return count, nil
}

func (a acqTransmitCchRepository) UnConnectList(context *gin.Context, mrid string, keyword string) ([]*tacqtransmitchannel.TTransmitCch, error) {
	var transmitRtuList []*tacqtransmitrtu.TAcqTransmitRtu
	res := a.db.WithContext(context).Model(&tacqtransmitrtu.TAcqTransmitRtu{}).Find(&transmitRtuList)
	if res.Error != nil {
		return nil, res.Error
	}
	var masterList []string
	for _, transmitRtu := range transmitRtuList {
		masterList = append(masterList, *transmitRtu.Master)
	}
	var channelList []*tacqtransmitchannel.TTransmitCch
	query := a.db.WithContext(context).Model(&tacqtransmitchannel.TTransmitCch{})
	if len(masterList) > 0 {
		query = query.Where("mrid NOT IN (?)", masterList)
	}
	if keyword != "" {
		query = query.Where("name LIKE ? or description LIKE ?", "%"+keyword+"%", "%"+keyword+"%")
	}
	err := query.Find(&channelList).Error
	if err != nil {
		return nil, err
	}
	return channelList, nil
}

func (a acqTransmitCchRepository) Page(context *gin.Context, dto acq.AcqCchPageDTO) ([]*acq.ChannelPageVo, int64, error) {
	var channelList []*acq.ChannelPageVo
	query := a.db.WithContext(context).Table("t_transmit_cch AS cch")
	query = query.Select("cch.* ,protocol.name AS protocol_name, node.name AS node_name")
	query = query.Joins("LEFT JOIN t_transmit_protocol AS protocol ON cch.protocol_id = protocol.id")
	query = query.Joins("LEFT JOIN t_acq_node AS node ON cch.node_mrid = node.mrid")
	if dto.NodeMrid != "" {
		query = query.Where("cch.node_mrid = ?", dto.NodeMrid)
	}
	if dto.Ip != "" {
		query = query.Where("cch.local_ip like ? or cch.remote_ip like ?", "%"+dto.Ip+"%", "%"+dto.Ip+"%")
	}
	if dto.Port != "" {
		query = query.Where("cch.local_port = ? or cch.remote_port = ?", dto.Port, dto.Port)
	}
	if dto.Keyword != "" {
		query = query.Where("cch.name LIKE ? or cch.description LIKE ?", "%"+dto.Keyword+"%", "%"+dto.Keyword+"%")
	}
	var total int64
	if err := query.Count(&total).Error; err != nil {
		return nil, 0, fmt.Errorf("查询总数失败: %w", err)
	}
	//查询数据
	pageConf := gormutil.GetLimitAndOffset(dto.Page, dto.Rows)
	if err := query.
		Limit(pageConf.Limit).
		Offset(pageConf.Offset).
		Order("cch.mrid desc").
		Find(&channelList).Error; err != nil {
		return nil, 0, fmt.Errorf("查询数据失败: %w", err)
	}
	return channelList, total, nil
}

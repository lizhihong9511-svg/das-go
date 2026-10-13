package service

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"git.utapp.cn/das-go/internal/das-basic-server/api"
	"git.utapp.cn/das-go/internal/das-basic-server/constants"
	"git.utapp.cn/das-go/internal/das-basic-server/enums"
	"git.utapp.cn/das-go/internal/das-basic-server/model"
	"git.utapp.cn/das-go/internal/das-basic-server/store"
	equipmentapi "git.utapp.cn/das-go/internal/das-config-server/api/equipment"
	"git.utapp.cn/das-go/internal/pkg/httpclient/yfkclient"
	"git.utapp.cn/das-go/internal/pkg/message"
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/log"
	"github.com/google/uuid"
)

// YxLockService 遥信封锁解锁服务接口
type YxLockService interface {
	YxLock(ctx context.Context, token, status string, dto *api.YxYcYkLockReqDTO) error
	YxUnlock(ctx context.Context, token, status string, dto *api.YxYcYkUnLockReqDTO) error
}

type yxLockService struct {
	repo store.HistoryOperateRepository
}

func newYxLockService(repo store.HistoryOperateRepository) YxLockService {
	return &yxLockService{repo: repo}
}

// YxLock 遥信封锁
func (s *yxLockService) YxLock(ctx context.Context, token, status string, dto *api.YxYcYkLockReqDTO) error {
	pointId, err := s.resolvePointId(ctx, dto.DeviceId, dto.Mrid)
	if err != nil {
		return err
	}

	recordId := uuid.New().String()

	// 构造 MQ 请求
	mqReq := &api.YxYcLockAndUnlockMQReqDTO{
		Operator: dto.Operator,
		Token:    token,
		Code:     "YxLockReq",
		Time:     time.Now().UnixMilli(),
		UUID:     recordId,
		Data: []api.YxYcLockMQReqItem{
			{
				Mrid:     pointId,
				MridType: 1,
				Type:     1,
			},
		},
	}

	// 保存待处理记录
	if err := s.createAndSavePendingRecord(ctx, dto, recordId, status, enums.YxLock); err != nil {
		return err
	}

	// 发送 NATS 消息
	if err := s.sendNatsMessage(ctx, constants.MQSubjectYxYcLockRequest, mqReq); err != nil {
		return fmt.Errorf("发送遥信封锁 NATS 消息失败: %w", err)
	}

	return nil
}

// YxUnlock 遥信解锁
func (s *yxLockService) YxUnlock(ctx context.Context, token, status string, dto *api.YxYcYkUnLockReqDTO) error {
	pointId, err := s.resolvePointId(ctx, dto.DeviceId, dto.Mrid)
	if err != nil {
		return err
	}

	recordId := uuid.New().String()

	// 构造 MQ 请求
	mqReq := &api.YxYcLockAndUnlockMQReqDTO{
		Operator: dto.Operator,
		Token:    token,
		Code:     "YxUnLockReq",
		Time:     time.Now().UnixMilli(),
		UUID:     recordId,
		Data: []api.YxYcLockMQReqItem{
			{
				Mrid:     pointId,
				MridType: 1,
				Type:     0,
			},
		},
	}

	// 保存待处理记录
	if err := s.createAndSavePendingRecordForUnlock(ctx, dto, recordId, status); err != nil {
		return err
	}

	// 发送 NATS 消息
	if err := s.sendNatsMessage(ctx, constants.MQSubjectYxYcLockRequest, mqReq); err != nil {
		return fmt.Errorf("发送遥信解锁 NATS 消息失败: %w", err)
	}

	return nil
}

// resolvePointId 解析采集点ID
func (s *yxLockService) resolvePointId(ctx context.Context, deviceId, mrid string) (string, error) {
	yfkClient := yfkclient.NewYfkHttpClient()

	// 查询一次设备（与Java pageOneNew对齐）
	page := int64(1)
	rows := int64(50)
	equipmentList, _, err := yfkClient.EquipmentService().PageOneNew(ctx, &equipmentapi.EquipmentQueryNewDTO{
		Page:    &page,
		Rows:    &rows,
		Keyword: deviceId,
	})
	if err != nil {
		log.Warnf("调用配置服务查询设备失败: %v", err)
		return "", fmt.Errorf("调用配置服务未查询到设备")
	}
	if len(equipmentList) == 0 {
		return "", fmt.Errorf("调用配置服务未查询到设备")
	}
	equipment := equipmentList[0]

	if equipment.ParentMrid == "" {
		return mrid, nil
	}

	// 查询父设备（与Java pageSecondNew对齐）
	parentEquipmentList, _, err := yfkClient.EquipmentService().PageSecondNew(ctx, &equipmentapi.EquipmentQueryNewDTO{
		Page:    &page,
		Rows:    &rows,
		Keyword: equipment.ParentMrid,
	})
	if err != nil {
		log.Warnf("调用配置服务查询设备%s的父设备失败: %v", deviceId, err)
		return "", fmt.Errorf("调用配置服务未查询到设备%s的父设备", deviceId)
	}
	if len(parentEquipmentList) == 0 {
		return "", fmt.Errorf("调用配置服务未查询到设备%s的父设备", deviceId)
	}
	parentEquipment := parentEquipmentList[0]

	// 20002 为 SCU
	if parentEquipment.EquipmentType != 20002 {
		pointId := parentEquipment.Mrid + ":" + strings.Split(mrid, ":")[1]
		// 验证遥信点是否存在
		yxPageVo, err := yfkClient.ScadaYxService().FindByMrid(ctx, pointId)
		if err != nil {
			log.Warnf("调用配置服务查询遥信点%s对应的实体异常: %v", pointId, err)
			return "", fmt.Errorf("调用配置服务查询遥信点%s对应的实体异常", mrid)
		}
		if yxPageVo == nil {
			log.Warnf("调用配置服务未查询到遥信点%s对应的实体", pointId)
			return "", fmt.Errorf("调用配置服务未查询到遥信点%s对应的实体，请检查设备%s关联的二次设备%s是否存在遥信点%s", mrid, deviceId, parentEquipment.Mrid, pointId)
		}
		return pointId, nil
	}

	return mrid, nil
}

// createAndSavePendingRecord 创建并保存遥信封锁待处理记录
func (s *yxLockService) createAndSavePendingRecord(ctx context.Context, dto *api.YxYcYkLockReqDTO, recordId, status string, opType *enums.OperateType) error {
	yfkClient := yfkclient.NewYfkHttpClient()

	// 查询一次设备信息（与Java pageOneNew对齐）
	page := int64(1)
	rows := int64(50)
	equipmentList, _, err := yfkClient.EquipmentService().PageOneNew(ctx, &equipmentapi.EquipmentQueryNewDTO{
		Page:    &page,
		Rows:    &rows,
		Keyword: dto.DeviceId,
	})
	if err != nil {
		log.Warnf("调用配置服务查询设备失败: %v", err)
	}

	var equipment *equipmentapi.EquipmentPageVO
	if len(equipmentList) > 0 {
		equipment = equipmentList[0]
	}

	var feeder *struct {
		Mrid         string
		Name         string
		MonitorGraph string
	}
	if equipment != nil && equipment.FeederMrid != "" {
		f, err := yfkClient.BaseFeederService().GetFeeder(ctx, equipment.FeederMrid)
		if err != nil {
			log.Warnf("调用配置服务查询设备%s所属馈线失败: %v", dto.DeviceId, err)
		} else if f != nil {
			feeder = &struct {
				Mrid         string
				Name         string
				MonitorGraph string
			}{
				Mrid:         f.Mrid,
				Name:         f.Name,
				MonitorGraph: f.MonitorGraph,
			}
		}
	}

	now := time.Now()
	historyOperate := &model.HistoryOperate{
		Id:                 recordId,
		Mrid:               dto.Mrid,
		Name:               dto.Name,
		Type:               opType.Value,
		Content:            opType.Desc + "-待处理",
		Value:              opType.Desc,
		Result:             -1,
		Operator:           dto.Operator,
		OperateTime:        &now,
		EquipmentMrid:      dto.DeviceId,
		EquipmentName:      "",
		StationMrid:        "",
		StationName:        "",
		FeederId:           "",
		FeederName:         "",
		GraphId:            dto.GraphId,
		GraphName:          "",
		Reason:             defaultReason(dto.Reason, "发起"+opType.Desc+"操作"),
		Status:             status,
		OperateStatus:      "PENDING",
		SubregionMrid:      "",
	}

	if equipment != nil {
		historyOperate.EquipmentName = equipment.Name
		historyOperate.StationMrid = equipment.StationMrid
		historyOperate.EquipmentType = equipment.EquipmentType
		historyOperate.EquipmentSmallType = equipment.EquipmentSmallType
		historyOperate.SubregionMrid = equipment.SubregionMrid
	}

	if feeder != nil {
		historyOperate.FeederId = feeder.Mrid
		historyOperate.FeederName = feeder.Name
	}

	if equipment != nil && equipment.StationMrid != "" {
		if station, err := yfkClient.BaseStationService().GetById(ctx, equipment.StationMrid); err != nil {
			log.Warnf("调用配置服务查询厂站失败: %v", err)
		} else if station != nil {
			historyOperate.StationName = station.Name
		}
	}

	if dto.GraphId != "" {
		if graph, err := yfkClient.TopoGraphService().GetGraphInfoByGraphId(ctx, dto.GraphId); err != nil {
			log.Warnf("调用图服务查询图形失败: %v", err)
		} else if graph != nil {
			historyOperate.GraphName = graph.GraphName
		}
	}

	return s.repo.Save(ctx, historyOperate)
}

// createAndSavePendingRecordForUnlock 创建并保存遥信解锁待处理记录
func (s *yxLockService) createAndSavePendingRecordForUnlock(ctx context.Context, dto *api.YxYcYkUnLockReqDTO, recordId, status string) error {
	yfkClient := yfkclient.NewYfkHttpClient()

	// 查询一次设备信息（与Java pageOneNew对齐）
	page := int64(1)
	rows := int64(50)
	equipmentList, _, err := yfkClient.EquipmentService().PageOneNew(ctx, &equipmentapi.EquipmentQueryNewDTO{
		Page:    &page,
		Rows:    &rows,
		Keyword: dto.DeviceId,
	})
	if err != nil {
		log.Warnf("调用配置服务查询设备失败: %v", err)
	}

	var equipment *equipmentapi.EquipmentPageVO
	if len(equipmentList) > 0 {
		equipment = equipmentList[0]
	}

	var feeder *struct {
		Mrid         string
		Name         string
		MonitorGraph string
	}
	if equipment != nil && equipment.FeederMrid != "" {
		f, err := yfkClient.BaseFeederService().GetFeeder(ctx, equipment.FeederMrid)
		if err != nil {
			log.Warnf("调用配置服务查询设备%s所属馈线失败: %v", dto.DeviceId, err)
		} else if f != nil {
			feeder = &struct {
				Mrid         string
				Name         string
				MonitorGraph string
			}{
				Mrid:         f.Mrid,
				Name:         f.Name,
				MonitorGraph: f.MonitorGraph,
			}
		}
	}

	now := time.Now()
	historyOperate := &model.HistoryOperate{
		Id:                 recordId,
		Mrid:               dto.Mrid,
		Name:               dto.Name,
		Type:               enums.YxUnlock.Value,
		Content:            enums.YxUnlock.Desc + "-待处理",
		Value:              "遥信解封",
		Result:             -1,
		Operator:           dto.Operator,
		OperateTime:        &now,
		EquipmentMrid:      "",
		EquipmentName:      "",
		StationMrid:        "",
		StationName:        "",
		FeederId:           "",
		FeederName:         "",
		GraphId:            dto.GraphId,
		GraphName:          "",
		Reason:             defaultReason(dto.Reason, "发起遥信解锁操作"),
		Status:             status,
		OperateStatus:      "PENDING",
		SubregionMrid:      "",
	}

	if equipment != nil {
		historyOperate.EquipmentMrid = equipment.Mrid
		historyOperate.EquipmentName = equipment.Name
		historyOperate.StationMrid = equipment.StationMrid
		historyOperate.EquipmentType = equipment.EquipmentType
		historyOperate.EquipmentSmallType = equipment.EquipmentSmallType
		historyOperate.SubregionMrid = equipment.SubregionMrid
	}

	if feeder != nil {
		historyOperate.FeederId = feeder.Mrid
		historyOperate.FeederName = feeder.Name
	}

	if equipment != nil && equipment.StationMrid != "" {
		if station, err := yfkClient.BaseStationService().GetById(ctx, equipment.StationMrid); err != nil {
			log.Warnf("调用配置服务查询厂站失败: %v", err)
		} else if station != nil {
			historyOperate.StationName = station.Name
		}
	}

	if dto.GraphId != "" {
		if graph, err := yfkClient.TopoGraphService().GetGraphInfoByGraphId(ctx, dto.GraphId); err != nil {
			log.Warnf("调用图服务查询图形失败: %v", err)
		} else if graph != nil {
			historyOperate.GraphName = graph.GraphName
		}
	}

	return s.repo.Save(ctx, historyOperate)
}

// sendNatsMessage 发送 NATS 消息
func (s *yxLockService) sendNatsMessage(ctx context.Context, subject string, data interface{}) error {
	natsClient, err := message.GetNATSClient()
	if err != nil {
		return fmt.Errorf("获取 NATS 客户端失败: %w", err)
	}
	if !natsClient.IsConnected() {
		return fmt.Errorf("NATS 未连接")
	}

	// 序列化请求信息用于日志记录（与Java JSON.toJSONString对齐）
	jsonData, _ := json.Marshal(data)
	log.Infof("将请求发送到[数据处理服务]：已发出！目标subject=%s, 请求信息=%s", subject, string(jsonData))

	if err := natsClient.PublishData(ctx, subject, data); err != nil {
		log.Errorf("<==将请求发送到[数据处理服务]: 失败！目标subject=%s, 请求信息:%s, 错误:%v", subject, string(jsonData), err)
		return err
	}

	log.Infof("<==将请求发送到[数据处理服务]: 成功！目标subject=%s, 请求信息:%s", subject, string(jsonData))
	return nil
}

func defaultReason(reason, defaultVal string) string {
	if reason != "" {
		return reason
	}
	return defaultVal
}

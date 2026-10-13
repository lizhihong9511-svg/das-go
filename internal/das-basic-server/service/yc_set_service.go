package service

import (
	"context"
	"encoding/json"
	"fmt"
	"strconv"
	"time"

	"git.utapp.cn/das-go/internal/das-basic-server/api"
	"git.utapp.cn/das-go/internal/das-basic-server/async"
	"git.utapp.cn/das-go/internal/das-basic-server/constants"
	"git.utapp.cn/das-go/internal/das-basic-server/enums"
	"git.utapp.cn/das-go/internal/das-basic-server/model"
	"git.utapp.cn/das-go/internal/das-basic-server/store"
	"git.utapp.cn/das-go/internal/das-basic-server/store/mqttclient"
	equipmentapi "git.utapp.cn/das-go/internal/das-config-server/api/equipment"
	"git.utapp.cn/das-go/internal/pkg/datasource"
	"git.utapp.cn/das-go/internal/pkg/httpclient/yfkclient"
	"git.utapp.cn/das-go/internal/pkg/message"
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/log"
	"github.com/google/uuid"
)

// YcSetService 遥测置数服务接口
type YcSetService interface {
	NewManualSetYc(ctx context.Context, token, status string, dto *api.YcSetReqDTO) (chan bool, error)
}

type ycSetService struct {
	repo store.HistoryOperateRepository
}

func newYcSetService(repo store.HistoryOperateRepository) YcSetService {
	return &ycSetService{repo: repo}
}

// NewManualSetYc 遥测置数
func (s *ycSetService) NewManualSetYc(ctx context.Context, token, status string, dto *api.YcSetReqDTO) (chan bool, error) {
	if dto.PointId == "" {
		return nil, fmt.Errorf("遥测点位ID为空")
	}
	if dto.Value == 0 && dto.PointId == "" {
		return nil, fmt.Errorf("遥测值为空")
	}

	recordId := uuid.New().String()

	if dto.PointType == "data_calc" {
		// 计算量直接修改Redis
		result, err := s.updateYcValue(ctx, dto.PointId, dto.Value, dto.PointType)
		if err != nil || result == nil || *result != dto.Value {
			if err != nil {
				log.Errorf("修改遥测值失败: %v", err)
			}
			s.createAndSaveFailedRecord(ctx, dto, recordId, status, "修改遥测值失败")
			ch := make(chan bool, 1)
			ch <- false
			return ch, nil
		}

		s.createAndSaveSuccessfulRecord(ctx, dto, recordId, status)
		s.sendSuccessMessages(ctx, dto, status)
		ch := make(chan bool, 1)
		ch <- true
		return ch, nil
	}

	// 非计算量走MQ异步流程
	log.Infof("%s修改遥测值", dto.PointId)
	if err := s.createAndSavePendingRecord(ctx, dto, recordId, status); err != nil {
		return nil, err
	}

	wrapper := &api.YcChangeWrapper3{
		Code: "MAN_SET_YC",
		UUID: recordId,
		Data: []api.YcChangeWrapper3Item{
			{
				Mrid:     dto.PointId,
				MridType: 2,
				Type:     1,
				Value:    dto.Value,
			},
		},
	}

	if err := s.sendNatsMessage(ctx, constants.MQSubjectYxYcSetValueRequest, wrapper); err != nil {
		return nil, fmt.Errorf("发送遥测置数 NATS 消息失败: %w", err)
	}

	ch := make(chan bool, 1)
	async.GetFutureManager().Put(recordId, ch)
	return ch, nil
}

func (s *ycSetService) updateYcValue(ctx context.Context, key string, value float64, pointType string) (*float64, error) {
	redisClient, err := datasource.GetRedisManager().GetDefaultClient()
	if err != nil {
		return nil, fmt.Errorf("获取Redis客户端失败: %w", err)
	}

	var redisKey string
	if pointType == "data_yc" {
		redisKey = "t_dt_yc:" + key
	} else if pointType == "data_calc" {
		redisKey = "t_dt_calc:" + key
	} else {
		return nil, fmt.Errorf("未知的点类型：%s", pointType)
	}

	// 修改quality为有效（1）
	currentQualityStr, err := redisClient.Client.HGet(ctx, redisKey, "quality").Result()
	if err != nil {
		currentQualityStr = "0"
	}
	currentQuality, _ := strconv.ParseInt(currentQualityStr, 10, 64)
	incrementQuality := 1 - currentQuality
	if _, err := redisClient.Client.HIncrBy(ctx, redisKey, "quality", incrementQuality).Result(); err != nil {
		return nil, fmt.Errorf("修改质量码失败: %w", err)
	}

	// 修改value
	currentValueStr, err := redisClient.Client.HGet(ctx, redisKey, "value").Result()
	if err != nil {
		currentValueStr = "0"
	}
	currentValue, _ := strconv.ParseFloat(currentValueStr, 64)
	incrementValue := value - currentValue
	result, err := redisClient.Client.HIncrByFloat(ctx, redisKey, "value", incrementValue).Result()
	if err != nil {
		return nil, fmt.Errorf("修改遥测值失败: %w", err)
	}

	// 为计算量添加索引
	if pointType == "data_calc" {
		if err := s.addCalculationIndex(ctx, redisKey); err != nil {
			log.Errorf("添加计算量索引失败: %v", err)
		}
	}

	return &result, nil
}

func (s *ycSetService) addCalculationIndex(ctx context.Context, fullKey string) error {
	redisClient, err := datasource.GetRedisManager().GetDefaultClient()
	if err != nil {
		return fmt.Errorf("获取Redis客户端失败: %w", err)
	}
	indexKey := "idx:yfk:manset_calc"
	return redisClient.Client.SAdd(ctx, indexKey, fullKey).Err()
}

func (s *ycSetService) removeCalculationIndex(ctx context.Context, fullKey string) error {
	redisClient, err := datasource.GetRedisManager().GetDefaultClient()
	if err != nil {
		return fmt.Errorf("获取Redis客户端失败: %w", err)
	}
	indexKey := "idx:yfk:manset_calc"
	return redisClient.Client.SRem(ctx, indexKey, fullKey).Err()
}

func (s *ycSetService) sendSuccessMessages(ctx context.Context, dto *api.YcSetReqDTO, status string) {
	// 发送MQTT消息到前端
	operationMQTTReqDTO := map[string]interface{}{
		"code":      enums.ManSetYc,
		"timestamp": time.Now().UnixMilli(),
		"data": map[string]interface{}{
			"deviceId": dto.DeviceId,
			"otherId":  dto.PointId,
			"operator": dto.Operator,
			"graphId":  dto.GraphId,
			"value":    fmt.Sprintf("%v", dto.Value),
		},
	}
	jsonData, _ := json.Marshal(operationMQTTReqDTO)

	if mqttclient.Cli.Client != nil {
		token := mqttclient.Cli.Client.Publish("ZNYFK_ACQ_YC", 1, false, jsonData)
		token.Wait()
		if token.Error() != nil {
			log.Errorf("发送MQTT消息失败: %v", token.Error())
		}
	}

	log.Infof("%s发送置数操作告警MQ", dto.Name)
}

func (s *ycSetService) createAndSavePendingRecord(ctx context.Context, dto *api.YcSetReqDTO, recordId, status string) error {
	yfkClient := yfkclient.NewYfkHttpClient()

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
		Id:            recordId,
		Mrid:          dto.PointId,
		Name:          dto.Name,
		Type:          enums.ManSetYc.Value,
		Content:       enums.ManSetYc.Desc + "-请求中",
		Value:         fmt.Sprintf("%v", dto.Value),
		Result:        0,
		Operator:      dto.Operator,
		OperateTime:   &now,
		EquipmentMrid: dto.DeviceId,
		EquipmentName: "",
		StationMrid:   "",
		StationName:   "",
		FeederId:      "",
		FeederName:    "",
		GraphId:       dto.GraphId,
		GraphName:     "",
		Reason:        defaultReason(dto.Reason, "发起人工置数操作"),
		Status:        status,
		OperateStatus: "PENDING",
		SubregionMrid: "",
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

func (s *ycSetService) createAndSaveFailedRecord(ctx context.Context, dto *api.YcSetReqDTO, recordId, status, failureReason string) error {
	yfkClient := yfkclient.NewYfkHttpClient()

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
		Id:            recordId,
		Mrid:          dto.PointId,
		Name:          dto.Name,
		Type:          enums.ManSetYc.Value,
		Content:       enums.ManSetYc.Desc + "-失败",
		Value:         fmt.Sprintf("%v", dto.Value),
		Result:        0,
		Operator:      dto.Operator,
		OperateTime:   &now,
		EquipmentMrid: dto.DeviceId,
		EquipmentName: "",
		StationMrid:   "",
		StationName:   "",
		FeederId:      "",
		FeederName:    "",
		GraphId:       dto.GraphId,
		GraphName:     "",
		Reason:        failureReason,
		Status:        status,
		OperateStatus: "COMPLETED",
		SubregionMrid: "",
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

func (s *ycSetService) createAndSaveSuccessfulRecord(ctx context.Context, dto *api.YcSetReqDTO, recordId, status string) error {
	yfkClient := yfkclient.NewYfkHttpClient()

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
		Id:            recordId,
		Mrid:          dto.PointId,
		Name:          dto.Name,
		Type:          enums.ManSetYc.Value,
		Content:       enums.ManSetYc.Desc + "-成功",
		Value:         fmt.Sprintf("%v", dto.Value),
		Result:        1,
		Operator:      dto.Operator,
		OperateTime:   &now,
		EquipmentMrid: dto.DeviceId,
		EquipmentName: "",
		StationMrid:   "",
		StationName:   "",
		FeederId:      "",
		FeederName:    "",
		GraphId:       dto.GraphId,
		GraphName:     "",
		Reason:        defaultReason(dto.Reason, "发起人工置数操作"),
		Status:        status,
		OperateStatus: "COMPLETED",
		SubregionMrid: "",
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

// sendNatsMessage 发送 NATS 消息
func (s *ycSetService) sendNatsMessage(ctx context.Context, subject string, data interface{}) error {
	natsClient, err := message.GetNATSClient()
	if err != nil {
		return fmt.Errorf("获取 NATS 客户端失败: %w", err)
	}
	if !natsClient.IsConnected() {
		return fmt.Errorf("NATS 未连接")
	}

	jsonData, _ := json.Marshal(data)
	log.Infof("将请求发送到[数据处理服务]：已发出！目标subject=%s, 请求信息=%s", subject, string(jsonData))

	if err := natsClient.PublishData(ctx, subject, data); err != nil {
		log.Errorf("<==将请求发送到[数据处理服务]: 失败！目标subject=%s, 请求信息:%s, 错误:%v", subject, string(jsonData), err)
		return err
	}

	log.Infof("<==将请求发送到[数据处理服务]: 成功！目标subject=%s, 请求信息:%s", subject, string(jsonData))
	return nil
}

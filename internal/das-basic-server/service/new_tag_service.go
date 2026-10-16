package service

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"git.utapp.cn/das-go/internal/das-basic-server/api"
	"git.utapp.cn/das-go/internal/das-basic-server/async"
	"git.utapp.cn/das-go/internal/das-basic-server/constants"
	"git.utapp.cn/das-go/internal/das-basic-server/enums"
	"git.utapp.cn/das-go/internal/das-basic-server/model"
	"git.utapp.cn/das-go/internal/das-basic-server/store"
	equipmentapi "git.utapp.cn/das-go/internal/das-config-server/api/equipment"
	"git.utapp.cn/das-go/internal/pkg/datasource"
	"git.utapp.cn/das-go/internal/pkg/httpclient/yfkclient"
	"git.utapp.cn/das-go/internal/pkg/message"
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/log"
	"github.com/google/uuid"
	"github.com/redis/go-redis/v9"
)

// NewTagService 挂牌服务接口
type NewTagService interface {
	AddTag(ctx context.Context, token, status string, dto *api.TagHangReqDTO) (chan bool, error)
	RemoveTag(ctx context.Context, token, status string, dto *api.TagDeleteReqDTO) (chan bool, error)
	QueryTagsByGraphId(ctx context.Context, status, graphId string) ([]*api.BaseTagDeviceDTO, error)
	QueryTagsByDeviceId(ctx context.Context, status, deviceId string) ([]*api.TagDTO, error)
	QueryTagsByDeviceIds(ctx context.Context, status string, deviceIds []string) ([]*api.BaseTagDeviceDTO, error)
}

type newTagService struct {
	repo           store.HistoryOperateRepository
	deviceHangRepo store.DeviceHangTagRepository
}

func newNewTagService(repo store.HistoryOperateRepository, deviceHangRepo store.DeviceHangTagRepository) NewTagService {
	return &newTagService{
		repo:           repo,
		deviceHangRepo: deviceHangRepo,
	}
}

// AddTag 挂牌
func (s *newTagService) AddTag(ctx context.Context, token, status string, dto *api.TagHangReqDTO) (chan bool, error) {
	// 校验该设备是否已经挂了相同类型的牌
	tags, err := s.QueryTagsByDeviceId(ctx, status, dto.DeviceId)
	if err != nil {
		return nil, err
	}
	for _, tag := range tags {
		if tag.Mrid == dto.TagTypeId {
			return nil, fmt.Errorf("设备[%s]已经挂了[%s]", dto.DeviceId, tag.TypeName)
		}
	}

	// 查询牌的属性
	yfkClient := yfkclient.NewYfkHttpClient()
	tag, err := yfkClient.BaseTagService().GetById(ctx, dto.TagTypeId)
	if err != nil {
		log.Errorf("挂牌过程中调用配置服务获取牌属性异常: %v", err)
		return nil, fmt.Errorf("挂牌过程中调用配置服务获取牌属性异常")
	}
	if tag == nil {
		return nil, fmt.Errorf("挂牌过程中获取到牌属性为空")
	}

	recordId := uuid.New().String()

	// 构造挂牌MQ请求
	hangtagReqDto := &api.HangtagReqDto{
		Operator: dto.Operator,
		UUID:     recordId,
		Token:    token,
		Status:   status,
		Data: []api.HangtagReqData{
			{
				Mrid:    dto.DeviceId,
				TagMrid: tag.Mrid,
				Type:    1, // 1 表示挂牌
				Value:   0,
			},
		},
	}

	// 创建并保存待处理记录
	if err := s.createAndSavePendingRecord(ctx, dto, tag, recordId, status); err != nil {
		return nil, err
	}

	// 发送MQ
	if err := s.sendNatsMessage(ctx, constants.MQSubjectHangtagRequest, hangtagReqDto); err != nil {
		return nil, fmt.Errorf("发送挂牌 NATS 消息失败: %w", err)
	}

	ch := make(chan bool, 1)
	async.GetFutureManager().Put(recordId, ch)
	return ch, nil
}

// RemoveTag 摘牌
func (s *newTagService) RemoveTag(ctx context.Context, token, status string, dto *api.TagDeleteReqDTO) (chan bool, error) {
	// 查询牌的属性
	yfkClient := yfkclient.NewYfkHttpClient()
	tag, err := yfkClient.BaseTagService().GetById(ctx, dto.TagTypeId)
	if err != nil {
		log.Errorf("取消挂牌过程中调用配置服务获取牌属性异常: %v", err)
		return nil, fmt.Errorf("取消挂牌过程中调用配置服务获取牌属性异常")
	}
	if tag == nil {
		return nil, fmt.Errorf("挂牌过程中获取到牌属性为空")
	}

	recordId := uuid.New().String()

	// 构造摘牌MQ请求
	hangtagReqDto := &api.HangtagReqDto{
		Operator: dto.Operator,
		UUID:     recordId,
		Token:    token,
		Status:   status,
		Data: []api.HangtagReqData{
			{
				Mrid:    dto.DeviceId,
				TagMrid: tag.Mrid,
				Type:    0, // 0 表示摘牌
				Value:   0,
			},
		},
	}

	// 创建并保存待处理记录
	if err := s.createAndSavePendingRecordForRemove(ctx, dto, tag, recordId, status); err != nil {
		return nil, err
	}

	// 发送MQ
	if err := s.sendNatsMessage(ctx, constants.MQSubjectHangtagRequest, hangtagReqDto); err != nil {
		return nil, fmt.Errorf("发送摘牌 NATS 消息失败: %w", err)
	}

	ch := make(chan bool, 1)
	async.GetFutureManager().Put(recordId, ch)
	return ch, nil
}

// QueryTagsByGraphId 查询图上的牌
func (s *newTagService) QueryTagsByGraphId(ctx context.Context, status, graphId string) ([]*api.BaseTagDeviceDTO, error) {
	yfkClient := yfkclient.NewYfkHttpClient()
	graph, err := yfkClient.TopoToolboxService().QueryGraphById(ctx, graphId, 1)
	if err != nil {
		log.Errorf("调用拓扑服务查询图形失败: %v", err)
		return nil, fmt.Errorf("调用拓扑服务查询图形失败")
	}
	if graph == nil || len(graph.GraphNodes) == 0 {
		return []*api.BaseTagDeviceDTO{}, nil
	}

	deviceIds := make([]string, 0, len(graph.GraphNodes))
	for id := range graph.GraphNodes {
		deviceIds = append(deviceIds, id)
	}

	return s.getDeviceTagsByDeviceIds(ctx, deviceIds, status, graphId)
}

// QueryTagsByDeviceId 查询设备的所有牌
func (s *newTagService) QueryTagsByDeviceId(ctx context.Context, status, deviceId string) ([]*api.TagDTO, error) {
	return s.getTagsByDeviceIds(ctx, []string{deviceId}, status)
}

// QueryTagsByDeviceIds 批量查询设备挂的牌
func (s *newTagService) QueryTagsByDeviceIds(ctx context.Context, status string, deviceIds []string) ([]*api.BaseTagDeviceDTO, error) {
	return s.getDeviceTagsByDeviceIds(ctx, deviceIds, status, "")
}

// getHangTagResult 从Redis获取设备挂牌结果（参考Java ControlResultCache）
func (s *newTagService) getHangTagResult(ctx context.Context, deviceIds []string, status string) ([]*api.HangTags, error) {
	redisManager, err := datasource.GetRedisManager().GetDefaultClient()
	if err != nil {
		return nil, fmt.Errorf("获取Redis客户端失败: %w", err)
	}

	keyPrefix := "t_dt_equipment:"
	if status == "red" { // 红图状态
		keyPrefix = "t_dt_equipment_red:"
	}

	redisKeys := make([]string, len(deviceIds))
	for i, id := range deviceIds {
		redisKeys[i] = keyPrefix + id
	}
	fields := []string{"mrid", "hang_flag"}

	// 使用pipeline批量查询
	pipe := redisManager.Client.Pipeline()
	cmds := make([]*redis.SliceCmd, len(redisKeys))
	for i, key := range redisKeys {
		cmds[i] = pipe.HMGet(ctx, key, fields...)
	}
	_, err = pipe.Exec(ctx)
	if err != nil {
		return nil, err
	}

	result := make([]*api.HangTags, 0)
	for i := range redisKeys {
		values, err := cmds[i].Result()
		if err != nil {
			continue
		}
		props := make(map[string]string)
		for j, field := range fields {
			if values[j] != nil {
				if strVal, ok := values[j].(string); ok && strVal != "" {
					props[field] = strVal
				}
			}
		}
		if props["mrid"] == "" {
			continue
		}
		hangTags := &api.HangTags{
			ID: props["mrid"],
		}
		if hangFlag := props["hang_flag"]; hangFlag != "" {
			hangTags.Tags = strings.Split(hangFlag, ",")
		}
		result = append(result, hangTags)
	}

	return result, nil
}

// getTagsByDeviceIds 根据设备ID列表获取设备挂的牌
func (s *newTagService) getTagsByDeviceIds(ctx context.Context, deviceIds []string, status string) ([]*api.TagDTO, error) {
	tagDTOList := make([]*api.TagDTO, 0)

	hangTagResult, err := s.getHangTagResult(ctx, deviceIds, status)
	if err != nil {
		log.Errorf("获取设备挂牌结果失败: %v", err)
		return nil, fmt.Errorf("获取设备挂牌结果失败")
	}
	if len(hangTagResult) == 0 {
		return tagDTOList, nil
	}

	yfkClient := yfkclient.NewYfkHttpClient()
	for _, deviceHangTagType := range hangTagResult {
		if len(deviceHangTagType.Tags) == 0 {
			continue
		}
		baseTagDTOList, err := yfkClient.BaseTagService().GetBatchByIds(ctx, deviceHangTagType.Tags)
		if err != nil {
			log.Errorf("调用配置服务获取牌属性失败: %v", err)
			return nil, fmt.Errorf("调用配置服务获取牌属性失败")
		}
		if len(baseTagDTOList) == 0 {
			continue
		}

		// 查询运行操作下的牌信息
		deviceHangTagList, _ := s.deviceHangRepo.ListByEquipmentId(ctx, deviceHangTagType.ID)
		hangTagMap := make(map[string]*model.DeviceHangTag)
		for _, h := range deviceHangTagList {
			hangTagMap[h.TagTypeId] = h
		}

		for _, baseTag := range baseTagDTOList {
			for _, tagTypeId := range deviceHangTagType.Tags {
				if tagTypeId == baseTag.Mrid {
					tagDTO := &api.TagDTO{}
					copyBaseTagToTagDTO(baseTag, tagDTO)
					if hangTag, ok := hangTagMap[tagTypeId]; ok {
						tagDTO.TagId = hangTag.Id
						tagDTO.TagName = hangTag.TagName
						tagDTO.Reason = hangTag.Reason
						tagDTO.Operator = hangTag.Operator
						tagDTO.OperateTime = hangTag.OperateTime
					} else {
						log.Warnf("redis中有数据，数据库中没数据。设备id：%s，牌类型id：%s", deviceHangTagType.ID, tagTypeId)
					}
					tagDTOList = append(tagDTOList, tagDTO)
				}
			}
		}
	}

	return tagDTOList, nil
}

// getDeviceTagsByDeviceIds 根据设备ID列表获取图上设备挂牌信息
func (s *newTagService) getDeviceTagsByDeviceIds(ctx context.Context, deviceIds []string, status, graphId string) ([]*api.BaseTagDeviceDTO, error) {
	baseTagDeviceDTOList := make([]*api.BaseTagDeviceDTO, 0)

	hangTagResult, err := s.getHangTagResult(ctx, deviceIds, status)
	if err != nil {
		log.Errorf("获取设备挂牌结果失败: %v", err)
		return nil, fmt.Errorf("获取设备挂牌结果失败")
	}
	if len(hangTagResult) == 0 {
		return baseTagDeviceDTOList, nil
	}

	yfkClient := yfkclient.NewYfkHttpClient()
	for _, deviceHangTagType := range hangTagResult {
		if len(deviceHangTagType.Tags) == 0 {
			continue
		}
		baseTagDTOList, err := yfkClient.BaseTagService().GetBatchByIds(ctx, deviceHangTagType.Tags)
		if err != nil {
			log.Errorf("调用配置服务获取牌属性失败: %v", err)
			return nil, fmt.Errorf("调用配置服务获取牌属性失败")
		}
		if len(baseTagDTOList) == 0 {
			continue
		}

		for _, baseTag := range baseTagDTOList {
			for _, tagTypeId := range deviceHangTagType.Tags {
				if tagTypeId == baseTag.Mrid {
					baseTagDeviceDTO := &api.BaseTagDeviceDTO{}
					copyBaseTagToTagDTO(baseTag, &baseTagDeviceDTO.TagDTO)

					deviceHangTagList, _ := s.deviceHangRepo.ListByEquipmentId(ctx, deviceHangTagType.ID)
					if len(deviceHangTagList) > 0 {
						// 查找匹配的记录
						for _, h := range deviceHangTagList {
							if h.TagTypeId == tagTypeId {
								baseTagDeviceDTO.TagId = h.Id
								baseTagDeviceDTO.TagName = h.TagName
								baseTagDeviceDTO.Reason = h.Reason
								baseTagDeviceDTO.Operator = h.Operator
								baseTagDeviceDTO.OperateTime = h.OperateTime
								baseTagDeviceDTO.DeviceName = h.EquipmentName
								break
							}
						}
					} else {
						log.Warnf("redis中有数据，数据库中没数据。设备id：%s，牌类型id：%s", deviceHangTagType.ID, tagTypeId)
					}

					baseTagDeviceDTO.DeviceId = deviceHangTagType.ID
					baseTagDeviceDTO.GraphId = graphId
					baseTagDeviceDTOList = append(baseTagDeviceDTOList, baseTagDeviceDTO)
				}
			}
		}
	}

	return baseTagDeviceDTOList, nil
}

func copyBaseTagToTagDTO(baseTag *api.BaseTagDTO, tagDTO *api.TagDTO) {
	tagDTO.Mrid = baseTag.Mrid
	tagDTO.TypeName = baseTag.TypeName
	tagDTO.TypeCode = baseTag.TypeCode
	tagDTO.Description = baseTag.Description
	tagDTO.LockRemoteControl = baseTag.LockRemoteControl
	tagDTO.LockClosing = baseTag.LockClosing
	tagDTO.LockOpening = baseTag.LockOpening
	tagDTO.SuppressAlarm = baseTag.SuppressAlarm
	tagDTO.EnableTestMode = baseTag.EnableTestMode
	tagDTO.StateGrounded = baseTag.StateGrounded
	tagDTO.ForceConfirm = baseTag.ForceConfirm
	tagDTO.FallbackCustomMsg = baseTag.FallbackCustomMsg
	tagDTO.CreateTime = baseTag.CreateTime
	tagDTO.CreateUser = baseTag.CreateUser
	tagDTO.BuiltIn = baseTag.BuiltIn
}

// createAndSavePendingRecord 创建挂牌操作的待处理记录
func (s *newTagService) createAndSavePendingRecord(ctx context.Context, dto *api.TagHangReqDTO, tag *api.BaseTagDTO, recordId, status string) error {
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
		Mrid:          dto.DeviceId,
		Name:          "-",
		Type:          enums.HangTag.Value,
		Content:       enums.HangTag.Desc + "-待处理",
		Value:         "挂牌",
		Result:        -1,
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
		Reason:        defaultReason(dto.Reason, "发起挂牌操作"),
		Status:        status,
		OperateStatus: "PENDING",
		SubregionMrid: "",
		TagName:       dto.TagName,
		TagTypeId:     tag.Mrid,
		TagTypeName:   tag.TypeName,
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

	// 保存设备挂牌记录
	deviceHangTag := &model.DeviceHangTag{
		Id:            uuid.New().String(),
		EquipmentMrid: dto.DeviceId,
		EquipmentName: "",
		TagTypeId:     tag.Mrid,
		TagName:       dto.TagName,
		Reason:        defaultReason(dto.Reason, "发起挂牌操作"),
		Operator:      dto.Operator,
		OperateTime:   &now,
	}
	if equipment != nil {
		deviceHangTag.EquipmentName = equipment.Name
		historyOperate.EquipmentName = equipment.Name
	}
	if err := s.deviceHangRepo.Save(ctx, deviceHangTag); err != nil {
		log.Errorf("保存设备挂牌记录失败: %v", err)
		return fmt.Errorf("保存设备挂牌记录失败")
	}
	historyOperate.TagId = deviceHangTag.Id

	return s.repo.Save(ctx, historyOperate)
}

// createAndSavePendingRecordForRemove 创建摘牌操作的待处理记录
func (s *newTagService) createAndSavePendingRecordForRemove(ctx context.Context, dto *api.TagDeleteReqDTO, tag *api.BaseTagDTO, recordId, status string) error {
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
		Mrid:          dto.DeviceId,
		Name:          "-",
		Type:          enums.DelTag.Value,
		Content:       enums.DelTag.Desc + "-待处理",
		Value:         "摘牌",
		Result:        -1,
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
		Reason:        defaultReason(dto.Reason, "发起摘牌操作"),
		Status:        status,
		OperateStatus: "PENDING",
		SubregionMrid: "",
		TagName:       dto.TagName,
		TagTypeId:     tag.Mrid,
		TagTypeName:   tag.TypeName,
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

	// 查询该设备该牌的记录，设置 tagId
	tagDTOList, err := s.QueryTagsByDeviceId(ctx, status, dto.DeviceId)
	if err != nil {
		log.Warnf("查询设备挂牌信息失败: %v", err)
	}
	var deviceHangTag *api.TagDTO
	for _, t := range tagDTOList {
		if t.Mrid == tag.Mrid {
			deviceHangTag = t
			break
		}
	}
	if deviceHangTag == nil {
		log.Warnf("未查询到设备%s挂的牌", dto.DeviceId)
		return fmt.Errorf("未查询到设备%s挂的牌", dto.DeviceId)
	}
	historyOperate.TagId = deviceHangTag.TagId

	return s.repo.Save(ctx, historyOperate)
}

// sendNatsMessage 发送 NATS 消息
func (s *newTagService) sendNatsMessage(ctx context.Context, subject string, data interface{}) error {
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

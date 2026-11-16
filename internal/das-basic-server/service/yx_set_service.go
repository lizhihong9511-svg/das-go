package service

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"git.utapp.cn/das-go/internal/das-basic-server/api"
	"git.utapp.cn/das-go/internal/das-basic-server/async"
	"git.utapp.cn/das-go/internal/das-basic-server/constants"
	"git.utapp.cn/das-go/internal/das-basic-server/enums"
	"git.utapp.cn/das-go/internal/das-basic-server/model"
	"git.utapp.cn/das-go/internal/das-basic-server/store"
	faultapi "git.utapp.cn/das-go/internal/das-fault-server/api"
	equipmentapi "git.utapp.cn/das-go/internal/das-config-server/api/equipment"
	"git.utapp.cn/das-go/internal/pkg/httpclient"
	"git.utapp.cn/das-go/internal/pkg/httpclient/yfkclient"
	"git.utapp.cn/das-go/internal/pkg/message"
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/log"
	"github.com/google/uuid"
)

// YxSetService 遥信置位服务接口
type YxSetService interface {
	NewManualSetYx(ctx context.Context, token, status string, dto *api.YxSetReqDTO) (chan bool, error)
	BatchManualSetYx(ctx context.Context, token, status string, list []*api.YxSetReqDTO) (chan bool, error)
	// SimulateControlWithSnap 断面遥信置位（对齐Java YxServiceImpl#simulateControlWithSnap，同步语义）
	SimulateControlWithSnap(ctx context.Context, status string, dto *api.YxSetWithSnapDTO) (bool, error)
}

type yxSetService struct {
	repo store.HistoryOperateRepository
}

func newYxSetService(repo store.HistoryOperateRepository) YxSetService {
	return &yxSetService{repo: repo}
}

// NewManualSetYx 单条遥信置位
func (s *yxSetService) NewManualSetYx(ctx context.Context, token, status string, dto *api.YxSetReqDTO) (chan bool, error) {
	if err := s.validateSingle(dto); err != nil {
		return nil, err
	}

	recordId := uuid.New().String()

	if err := s.checkTagsForSingleSet(ctx, dto, recordId, status); err != nil {
		return nil, err
	}

	if err := s.createAndSavePendingRecord(ctx, dto, recordId, status); err != nil {
		return nil, err
	}

	wrapper := &api.YxChangeWrapper3{
		Code: "MAN_SET_YX",
		UUID: recordId,
		Data: []api.YxChangeWrapper3Item{
			{
				Mrid:     dto.PointId,
				MridType: 1,
				Type:     1,
				Value:    dto.Value,
			},
		},
	}

	if err := s.sendNatsMessage(ctx, constants.MQSubjectYxYcSetValueRequest, wrapper); err != nil {
		return nil, fmt.Errorf("发送遥信置位 NATS 消息失败: %w", err)
	}

	ch := make(chan bool, 1)
	async.GetFutureManager().Put(recordId, ch)
	return ch, nil
}

// BatchManualSetYx 批量遥信置位
func (s *yxSetService) BatchManualSetYx(ctx context.Context, token, status string, list []*api.YxSetReqDTO) (chan bool, error) {
	if len(list) == 0 {
		return nil, fmt.Errorf("批量置位列表为空")
	}

	// 1. 前置校验
	for _, dto := range list {
		if err := s.validateSingle(dto); err != nil {
			return nil, err
		}
	}

	// 2. 为每个点预生成 recordId，进行挂牌检查
	dtoToRecordId := make(map[*api.YxSetReqDTO]string)
	for _, dto := range list {
		recordId := uuid.New().String()
		if err := s.checkTagsForSingleSet(ctx, dto, recordId, status); err != nil {
			return nil, err
		}
		dtoToRecordId[dto] = recordId
	}

	// 3. 创建 pending 记录并收集 MQ DataItem
	batchId := uuid.New().String()
	mridToRecordIdMap := make(map[string]string)
	dataItems := make([]api.YxChangeWrapper3Item, 0, len(list))

	for dto, recordId := range dtoToRecordId {
		if err := s.createAndSavePendingRecord(ctx, dto, recordId, status); err != nil {
			return nil, err
		}
		mridToRecordIdMap[dto.PointId] = recordId
		dataItems = append(dataItems, api.YxChangeWrapper3Item{
			Mrid:     dto.PointId,
			MridType: 1,
			Type:     1,
			Value:    dto.Value,
		})
	}

	// 4. 保存批次映射
	async.GetFutureManager().PutBatch(batchId, mridToRecordIdMap)

	// 5. 发送批量 MQ
	wrapper := &api.YxChangeWrapper3{
		Code: "MAN_SET_YX",
		UUID: batchId,
		Data: dataItems,
	}
	if err := s.sendNatsMessage(ctx, constants.MQSubjectYxYcSetValueRequest, wrapper); err != nil {
		return nil, fmt.Errorf("发送批量遥信置位 NATS 消息失败: %w", err)
	}

	// 6. 注册 Future
	ch := make(chan bool, 1)
	async.GetFutureManager().Put(batchId, ch)
	return ch, nil
}

func (s *yxSetService) validateSingle(dto *api.YxSetReqDTO) error {
	if dto.DeviceId == "" {
		return fmt.Errorf("设备ID为空")
	}
	if dto.PointId == "" {
		return fmt.Errorf("点位ID为空")
	}
	if dto.Value != 0 && dto.Value != 1 {
		return fmt.Errorf("遥信值非法，必须为0或1")
	}
	return nil
}

func (s *yxSetService) checkTagsForSingleSet(ctx context.Context, dto *api.YxSetReqDTO, recordId, status string) error {
	// TODO: 调用Tag服务查询设备挂牌信息，校验lockRemoteControl/lockClosing/lockOpening
	// 当前Go项目中暂无对应Tag服务实现，先跳过校验
	return nil
}

func (s *yxSetService) createAndSavePendingRecord(ctx context.Context, dto *api.YxSetReqDTO, recordId, status string) error {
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
		Type:          enums.ManSetYx.Value,
		Content:       enums.ManSetYx.Desc + "-请求中",
		Value:         map[bool]string{true: "合闸", false: "分闸"}[dto.Value == 1],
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
		Reason:        defaultReason(dto.Reason, "发起人工置位操作"),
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

func (s *yxSetService) createAndSaveFailedRecord(ctx context.Context, dto *api.YxSetReqDTO, recordId, status, failureReason string) error {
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
		Type:          enums.ManSetYx.Value,
		Content:       enums.ManSetYx.Desc + "-失败",
		Value:         map[bool]string{true: "合闸", false: "分闸"}[dto.Value == 1],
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

// sendNatsMessage 发送 NATS 消息
func (s *yxSetService) sendNatsMessage(ctx context.Context, subject string, data interface{}) error {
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

// SimulateControlWithSnap 断面遥信置位（对齐Java YxServiceImpl#simulateControlWithSnap）
// 校验→查断面遥信→断面挂牌禁止合/禁止分校验→修改断面遥信值，同步返回
func (s *yxSetService) SimulateControlWithSnap(ctx context.Context, status string, dto *api.YxSetWithSnapDTO) (bool, error) {
	if dto.SectionId == "" {
		return false, fmt.Errorf("断面ID为空")
	}
	if dto.DeviceId == "" {
		return false, fmt.Errorf("设备ID为空")
	}
	if dto.Value == nil {
		return false, fmt.Errorf("遥控值为空")
	}
	if dto.PointId == "" {
		return false, fmt.Errorf("点位ID为空")
	}

	faultClient := httpclient.NewFaultClient()

	// 1. 查询断面遥信点数据（对应Java sectionYxDataDubbo.getYxData）
	sectionYxData, err := faultClient.SectionSnapService().GetYxData(ctx, &faultapi.SectionYxDataDTO{
		SectionId: dto.SectionId,
		Mrid:      dto.PointId,
	})
	if err != nil {
		log.Warnf("调用反演服务查询遥信点%s数据异常！: %v", dto.PointId, err)
		return false, fmt.Errorf("调用反演服务查询遥信点%s数据异常", dto.PointId)
	}
	if sectionYxData == nil {
		log.Warnf("调用反演服务未查询到遥信点%s数据！", dto.PointId)
		return false, fmt.Errorf("调用反演服务未查询到遥信点%s数据！", dto.PointId)
	}

	// 2. 获取设备挂牌信息，判断是否挂有禁止分或禁止合属性的牌
	tagDTOS, err := s.queryTagsByDeviceIdForSnap(ctx, dto.SectionId, dto.DeviceId)
	if err != nil {
		return false, err
	}
	if len(tagDTOS) > 0 {
		if *dto.Value == 1 {
			for _, tagDTO := range tagDTOS {
				if tagDTO.LockClosing == 1 {
					return false, fmt.Errorf("%s设备挂有禁止合属性的牌", dto.DeviceName)
				}
			}
		} else if *dto.Value == 0 {
			for _, tagDTO := range tagDTOS {
				if tagDTO.LockOpening == 1 {
					return false, fmt.Errorf("%s设备挂有禁止分属性的牌", dto.DeviceName)
				}
			}
		}
	}

	// 3. 修改断面遥信值（对应Java sectionYxDataDubbo.updateYxData）
	log.Infof("%s修改断面遥信值", dto.DeviceName)
	value := float64(*dto.Value)
	updated, err := faultClient.SectionSnapService().UpdateYxData(ctx, &faultapi.SectionYxDataDTO{
		SectionId: dto.SectionId,
		Mrid:      dto.PointId,
		Value:     &value,
	})
	if err != nil || !updated {
		return false, fmt.Errorf("%s修改断面遥信值失败", dto.DeviceName)
	}

	return true, nil
}

// queryTagsByDeviceIdForSnap 查询断面态设备挂牌信息并组装牌属性
// （对齐Java TewTagServiceImpl#queryTagsByDeviceIdForSnap：牌属性 + 断面挂牌记录 → TagDTO）
func (s *yxSetService) queryTagsByDeviceIdForSnap(ctx context.Context, sectionId, deviceId string) ([]*api.TagDTO, error) {
	tagDTOList := make([]*api.TagDTO, 0)

	// 1. 设备挂牌表中获取设备下挂的牌
	hangTagList, err := httpclient.NewFaultClient().SectionSnapService().GetSectionDeviceHangTagList(ctx, &faultapi.DeviceHangTagDTO{
		SectionId:     sectionId,
		EquipmentMrid: deviceId,
	})
	if err != nil {
		log.Warnf("调用反演服务查询断面上设备挂牌异常: %v", err)
		return nil, fmt.Errorf("调用反演服务查询断面上设备挂牌异常")
	}
	if len(hangTagList) == 0 {
		return tagDTOList, nil
	}

	// 2. 根据牌类型id获取牌属性
	tagTypeIdList := make([]string, 0, len(hangTagList))
	for _, hangTag := range hangTagList {
		if hangTag != nil && hangTag.TagTypeId != "" {
			tagTypeIdList = append(tagTypeIdList, hangTag.TagTypeId)
		}
	}
	if len(tagTypeIdList) == 0 {
		return tagDTOList, nil
	}
	baseTagList, err := yfkclient.NewYfkHttpClient().BaseTagService().GetBatchByIds(ctx, tagTypeIdList)
	if err != nil {
		log.Warnf("调用配置服务获取设备绑定的牌类型实体异常: %v", err)
		return nil, fmt.Errorf("调用配置服务获取设备绑定的牌类型实体异常")
	}
	if len(baseTagList) == 0 {
		return tagDTOList, nil
	}

	// 3. 牌信息和牌属性信息组合为TagDTO
	for _, baseTag := range baseTagList {
		if baseTag == nil {
			continue
		}
		for _, hangTag := range hangTagList {
			if hangTag != nil && hangTag.TagTypeId != "" && hangTag.TagTypeId == baseTag.Mrid {
				tagDTO := &api.TagDTO{
					BaseTagDTO: *baseTag,
					TagId:      hangTag.Id,
					TagName:    hangTag.TagName,
					Reason:     hangTag.Reason,
					Operator:   hangTag.Operator,
					SectionId:  hangTag.SectionId,
				}
				tagDTOList = append(tagDTOList, tagDTO)
			}
		}
	}
	return tagDTOList, nil
}

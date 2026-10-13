package service

import (
	"context"
	"fmt"
	"time"

	"git.utapp.cn/das-go/internal/das-basic-server/api"
	"git.utapp.cn/das-go/internal/das-basic-server/async"
	"git.utapp.cn/das-go/internal/das-basic-server/enums"
	"git.utapp.cn/das-go/internal/das-basic-server/model"
	"git.utapp.cn/das-go/internal/das-basic-server/store"
	ctrlmodel "git.utapp.cn/das-go/internal/das-config-server/go-control/model"
	equipmentapi "git.utapp.cn/das-go/internal/das-config-server/api/equipment"
	"git.utapp.cn/das-go/internal/pkg/httpclient/yfkclient"
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/log"
)

// YkService 遥控服务接口
type YkService interface {
	YkCancelControl(ctx context.Context, token, status string, dto *api.YkReqDTO) error
	YkPreControl(ctx context.Context, token, status string, dto *api.YkReqDTO) error
	YkExecuteControl(ctx context.Context, token, status string, dto *api.YkReqDTO) error
	GetYkFailReason(uuid string) string
}

type ykService struct {
	repo store.HistoryOperateRepository
}

func newYkService(repo store.HistoryOperateRepository) YkService {
	return &ykService{repo: repo}
}

// YkCancelControl 遥控取消
func (s *ykService) YkCancelControl(ctx context.Context, token, status string, dto *api.YkReqDTO) error {
	// 遥控类型：0-遥控取消,1-遥控选择,2-遥控执行
	return s.executeYkOperation(ctx, token, status, dto, 0)
}

// YkPreControl 遥控预置
func (s *ykService) YkPreControl(ctx context.Context, token, status string, dto *api.YkReqDTO) error {
	// 遥控类型：0-遥控取消,1-遥控选择,2-遥控执行
	return s.executeYkOperation(ctx, token, status, dto, 1)
}

// YkExecuteControl 遥控执行
func (s *ykService) YkExecuteControl(ctx context.Context, token, status string, dto *api.YkReqDTO) error {
	// 遥控类型：0-遥控取消,1-遥控选择,2-遥控执行
	return s.executeYkOperation(ctx, token, status, dto, 2)
}

// GetYkFailReason 获取遥控失败原因
func (s *ykService) GetYkFailReason(uuid string) string {
	return async.GetFutureManager().GetFailReason(uuid)
}

// executeYkOperation 执行遥控操作的核心逻辑
func (s *ykService) executeYkOperation(ctx context.Context, token, status string, dto *api.YkReqDTO, controlType int) error {
	// 先执行验证
	if err := s.validateYkPrerequisites(ctx, status, dto, ""); err != nil {
		return err
	}

	recordId := dto.UUID

	// 构造遥控请求体
	ctrlReqInfo := &ctrlmodel.CtrlReqInfo{
		ReqInfo: ctrlmodel.ReqInfo{
			Operator: dto.Operator,
			UUID:     recordId,
			Token:    token,
		},
		Data: []ctrlmodel.CtrlReqData{
			{
				MRID:  dto.MRID,
				Value: dto.Value,
				Type:  controlType,
			},
		},
	}

	// 创建并保存临时操作记录
	if err := s.createAndSavePendingRecord(ctx, dto, recordId, status, controlType); err != nil {
		return fmt.Errorf("创建遥控操作记录失败: %w", err)
	}

	// 发送遥控命令
	yfkClient := yfkclient.NewYfkHttpClient()
	_, err := yfkClient.RemoteControlService().SendPwYkCmd(ctx, ctrlReqInfo)
	if err != nil {
		log.Errorf("调用配置服务发送遥控命令异常,遥控点：%s, 错误: %v", dto.MRID, err)
		return fmt.Errorf("调用配置服务发送遥控命令异常！遥控点：%s", dto.MRID)
	}

	return nil
}

// validateYkPrerequisites 执行遥控前的通用验证
func (s *ykService) validateYkPrerequisites(ctx context.Context, status string, dto *api.YkReqDTO, sectionId string) error {
	// TODO: Tag 挂牌校验（lockRemoteControl/lockClosing/lockOpening）
	// TODO: 关联点位存在校验（调用配置服务查 YkPageVo 及 associateMrid）
	// TODO: 关联点位封锁校验和点位状态同方向校验（查实时数据/Redis 闭锁集合）
	// 当前 Go 侧 HTTP client 尚未完全覆盖上述依赖，先保留框架不阻断
	return nil
}

// createAndSavePendingRecord 创建遥控操作的待处理记录
func (s *ykService) createAndSavePendingRecord(ctx context.Context, dto *api.YkReqDTO, recordId, status string, controlType int) error {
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
		Id:            recordId + "-" + fmt.Sprintf("%d", controlType),
		Mrid:          dto.MRID,
		Name:          dto.Name,
		Result:        -1, // -1 表示待处理
		Value:         map[bool]string{true: "合闸", false: "分闸"}[dto.Value == 1],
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
		Status:        status,
		OperateStatus: "PENDING",
		SubregionMrid: "",
	}

	if controlType == 0 {
		historyOperate.Type = enums.YkCancelControl.Value
		historyOperate.Content = enums.YkCancelControl.Desc + "-待处理"
		historyOperate.Reason = defaultReason(dto.Reason, "发起遥控取消操作")
	} else if controlType == 1 {
		historyOperate.Type = enums.YkPreControl.Value
		historyOperate.Content = enums.YkPreControl.Desc + "-待处理"
		historyOperate.Reason = defaultReason(dto.Reason, "发起遥控预置操作")
	} else if controlType == 2 {
		historyOperate.Type = enums.YkExecuteControl.Value
		historyOperate.Content = enums.YkExecuteControl.Desc + "-待处理"
		historyOperate.Reason = defaultReason(dto.Reason, "发起遥控执行操作")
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

package service

/**
* @author yangzhao
* @version 1.0
* Create by 2026/5/26 13:42
* @description:  创建故障模拟记录服务
 */

import (
	"context"
	"strings"
	"time"

	"git.utapp.cn/das-go/internal/das-fault-server/api"
	"git.utapp.cn/das-go/internal/pkg/code"
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/errors"
	"github.com/bytedance/gopkg/util/logger"
	"github.com/google/uuid"

	"git.utapp.cn/das-go/internal/das-fault-server/constant"
	"git.utapp.cn/das-go/internal/das-fault-server/enums"
	"git.utapp.cn/das-go/internal/das-fault-server/store"
	graphapi "git.utapp.cn/das-go/internal/das-graph-server/api"
	"git.utapp.cn/das-go/internal/pkg/httpclient"
)

type FaultSimulationRecordService interface {
	SaveFaultSimulationScheme(ctx context.Context, graphInfoVO *api.GraphInfoVO) ([]*api.FaultSimulationRecord, error)
	UpdateFaultSimulationScheme(ctx context.Context, operationInfoVO *api.OperationInfoVO) (bool, error)
}

type faultSimulationRecordService struct {
	faultSimulationRecordRepo store.FaultSimulationRecordRepository
	topoService               httpclient.TopoAnalysisService
	equipmentService          httpclient.EquipmentService
}

func newFaultSimulationRecordService(
	faultSimulationRecordRepo store.FaultSimulationRecordRepository,
	topoService httpclient.TopoAnalysisService,
	equipmentService httpclient.EquipmentService,
) *faultSimulationRecordService {
	return &faultSimulationRecordService{
		faultSimulationRecordRepo: faultSimulationRecordRepo,
		topoService:               topoService,
		equipmentService:          equipmentService,
	}
}

func (s *faultSimulationRecordService) SaveFaultSimulationScheme(ctx context.Context, graphInfoVO *api.GraphInfoVO) ([]*api.FaultSimulationRecord, error) {
	if strings.TrimSpace(graphInfoVO.GraphId) == "" {
		return nil, errors.WithCode(code.ErrBusinessCode, "graphId为空")
	}

	// 先检查是否已存在记录
	existingRecords, err := s.faultSimulationRecordRepo.ListByGraphId(ctx, graphInfoVO.GraphId)
	if err != nil {
		return nil, errors.WithCode(code.ErrBusinessCode, "查询故障模拟记录失败: %v", err)
	}
	if len(existingRecords) > 0 {
		return existingRecords, nil
	}

	// 取出馈线上所有的开关
	idPropertyMap, err := s.topoService.QueryBreakerByGraphId(ctx, graphInfoVO.GraphId)
	if err != nil {
		return nil, errors.WithCode(code.ErrBusinessCode, "查询馈线开关失败: %v", err)
	}
	logger.Infof("saveFaultSimulationScheme:00 idPropertyMap=%+v", idPropertyMap)

	// 获取馈线上全部的联络开关
	linkGateIds := make(map[string]struct{})
	for _, props := range idPropertyMap {
		if props["type"] == "Breaker" && props["normalOpen"] == "true" {
			linkGateIds[props["id"]] = struct{}{}
		}
	}
	logger.Infof("saveFaultSimulationScheme:00 linkGateIds=%+v", linkGateIds)

	// 获取故障区间，不包括馈线末梢
	relationships, err := s.topoService.QueryRelationshipOfSwitchByGraphId(ctx, graphInfoVO.GraphId)
	if err != nil {
		return nil, errors.WithCode(code.ErrBusinessCode, "查询开关关系失败: %v", err)
	}
	logger.Infof("saveFaultSimulationScheme:00 relationships=%+v", relationships)

	// 找到所有的馈线末梢
	parentIds := make(map[string]struct{})
	for _, r := range relationships {
		parentIds[r.Parent.ID] = struct{}{}
	}

	terminalSwitch := make(map[string]*graphapi.NodeDTO)
	for _, r := range relationships {
		for _, child := range r.Children {
			if _, exists := parentIds[child.ID]; !exists {
				if _, isLink := linkGateIds[child.ID]; !isLink {
					terminalSwitch[child.ID] = child
				}
			}
		}
	}
	logger.Infof("saveFaultSimulationScheme:00 terminalSwitch=%+v", terminalSwitch)

	// 将馈线末梢故障情况放入 relationships
	for _, node := range terminalSwitch {
		relationships = append(relationships, &graphapi.SwitchRelationship{
			Parent:   node,
			Children: nil,
		})
	}

	var faultSimulationRecordList []*api.FaultSimulationRecord
	for _, r := range relationships {
		key := r.Parent
		value := r.Children

		faultUpstreamSwitchList, err := s.topoService.SearchFaultUpstreamBreakerById(ctx, graphInfoVO.GraphId, key.ID)
		if err != nil {
			logger.Errorf("查询故障上游开关失败: %v", err)
			continue
		}
		if len(faultUpstreamSwitchList) == 0 {
			continue
		}

		// 设置故障区间描述
		var faultInterval string
		if len(value) == 0 {
			faultInterval = key.Name + "以下"
		} else {
			var childNames []string
			for _, child := range value {
				childNames = append(childNames, child.Name)
			}
			faultInterval = key.Name + "与" + strings.Join(childNames, "、") + "之间"
		}

		tripSwitchDTO := &graphapi.SwitchDTO{}
		isBreak := false
		for i := 0; i < len(faultUpstreamSwitchList); i++ {
			if isBreak {
				break
			}
			switchDTO := faultUpstreamSwitchList[i]
			baseEquipmentSmalltypeDto, err := s.equipmentService.ListLedgerCaseByEquipmentMrid(ctx, switchDTO.ID, nil)
			if err != nil {
				logger.Errorf("查询设备台账失败: %v", err)
				continue
			}

			objectModelLedger := baseEquipmentSmalltypeDto.ObjectModelLedger
			logger.Infof("faultSimulation %s: %v", switchDTO.ID, objectModelLedger)
			for _, modelXML := range objectModelLedger {
				if constant.PTOC_Op_I_Putoperation == modelXML.Name {
					if modelXML.Mrid == "1" {
						tripSwitchDTO = switchDTO
						isBreak = true
						break
					}
				}
			}
		}

		if !isBreak {
			if len(faultUpstreamSwitchList) != 1 {
				tripSwitchDTO = faultUpstreamSwitchList[len(faultUpstreamSwitchList)-1]
			} else {
				tripSwitchDTO = faultUpstreamSwitchList[0]
			}
		}

		// 独立供电
		lowVoltageSwitches, err := s.topoService.QueryLowVoltageSwitchByFaultAreaSwitchId(ctx, key.ID, graphInfoVO.GraphId)
		if err != nil {
			logger.Errorf("查询低压开关失败: %v", err)
		}

		var lowVoltageSwitchNames []string
		if len(lowVoltageSwitches) > 0 {
			for _, sw := range lowVoltageSwitches {
				lowVoltageSwitchNames = append(lowVoltageSwitchNames, sw.Name)
			}
		}

		var independentSupplyDesc string
		if len(lowVoltageSwitchNames) > 0 {
			independentSupplyDesc = strings.Join(lowVoltageSwitchNames, "、")
		}

		now := time.Now()
		record := &api.FaultSimulationRecord{
			FaultId:               uuid.New().String(),
			CreateTime:            now,
			FaultAreaDesc:         faultInterval,
			GraphId:               graphInfoVO.GraphId,
			GraphName:             graphInfoVO.GraphName,
			FeederId:              graphInfoVO.FeederId,
			TripGateId:            tripSwitchDTO.ID,
			TripGateName:          tripSwitchDTO.Name,
			FaultUpGateId:         key.ID,
			FaultUpGateName:       key.Name,
			FaultTypeEnum:         enums.FaultTypeSimulate,
			RegionId:              graphInfoVO.RegionId,
			IsTest:                enums.CheckEnumNo,
			IsDriving:             enums.CheckEnumNo,
			CreateUserName:        "管理员",
			IndependentSupplyDesc: independentSupplyDesc,
		}

		faultSimulationRecordList = append(faultSimulationRecordList, record)
	}

	if err := s.faultSimulationRecordRepo.SaveBatch(ctx, faultSimulationRecordList); err != nil {
		return nil, errors.WithCode(code.ErrBusinessCode, "批量保存故障模拟记录失败: %v", err)
	}

	return faultSimulationRecordList, nil
}

func (s *faultSimulationRecordService) UpdateFaultSimulationScheme(ctx context.Context, operationInfoVO *api.OperationInfoVO) (bool, error) {
	if strings.TrimSpace(operationInfoVO.FaultId) == "" {
		return false, errors.WithCode(code.ErrBusinessCode, "故障id不能为空")
	}

	record, err := s.faultSimulationRecordRepo.GetByFaultId(ctx, operationInfoVO.FaultId)
	if err != nil {
		return false, errors.WithCode(code.ErrBusinessCode, "查询故障模拟记录失败: %v", err)
	}
	if record == nil {
		return false, errors.WithCode(code.ErrBusinessCode, "未找到对应的故障记录，对应的故障id为：%s", operationInfoVO.FaultId)
	}

	now := time.Now()

	switch operationInfoVO.CheckTypeEnum {
	case enums.CheckTypeEnumTest:
		if operationInfoVO.CheckStage == 0 {
			record.TestUserId = operationInfoVO.CheckUserId
			record.TestUserName = operationInfoVO.CheckUserName
			record.TestTime = &now
			record.ChargeUserId = operationInfoVO.ChargeUserId
			record.ChargeUserName = operationInfoVO.ChargeUserName
			record.TestStartTime = &now
		} else if operationInfoVO.CheckStage == 1 {
			record.IsTest = enums.CheckEnumYes
			record.TestEndTime = &now
			record.ApproveTime = &now
		}
	case enums.CheckTypeEnumDriving:
		if operationInfoVO.CheckStage == 0 {
			record.DrivingStartTime = &now
		} else if operationInfoVO.CheckStage == 1 {
			record.IsDriving = enums.CheckEnumYes
			record.DrivingEndTime = &now
		}
	}

	if err := s.faultSimulationRecordRepo.Update(ctx, record); err != nil {
		return false, errors.WithCode(code.ErrBusinessCode, "更新故障模拟记录失败: %v", err)
	}

	return true, nil
}

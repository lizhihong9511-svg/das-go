package service

import (
	"context"

	graphapi "git.utapp.cn/das-go/internal/das-graph-server/api"
	"git.utapp.cn/das-go/internal/pkg/code"
	"git.utapp.cn/das-go/internal/pkg/httpclient"
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/errors"
)

/**
* @author yangzhao
* @version 1.0
* Create by 2026/10/26
* @description: 故障处理服务（对应Java FaultService）
 */

// FaultService 故障处理服务接口
type FaultService interface {
	// FaultYKCmd 故障处理——下发遥控命令
	FaultYKCmd(ctx context.Context, faultID, faultStepType string) (bool, error)
	// GetAllFaAreaColour 实时获取故障区间所有设备实时着色
	GetAllFaAreaColour(ctx context.Context) (interface{}, error)
	// GetAllFaDevColour 根据设备ID列表查询实时着色结果
	GetAllFaDevColour(ctx context.Context, devlist []string) interface{}
	// GetDownstreamTerminalByDeviceId 根据设备ID查询其下游终端（交流线段）。
	GetDownstreamTerminalByDeviceId(ctx context.Context, deviceId, graphId string) (*graphapi.NodeDTO, error)
}

type faultServiceImpl struct {
	faultYKService  FaultYKService
	faBasicFunction *FaBasicFunction
	topoService     httpclient.TopoAnalysisService
}

func newFaultService(faultYKService FaultYKService, faBasicFunction *FaBasicFunction, topoService httpclient.TopoAnalysisService) FaultService {
	return &faultServiceImpl{
		faultYKService:  faultYKService,
		faBasicFunction: faBasicFunction,
		topoService:     topoService,
	}
}

// FaultYKCmd 故障处理——下发遥控命令
func (s *faultServiceImpl) FaultYKCmd(ctx context.Context, faultID, faultStepType string) (bool, error) {
	if s.faultYKService == nil {
		return false, errors.WithCode(code.ErrValidation, "故障遥控服务未初始化")
	}
	return s.faultYKService.FaultYKCmd(ctx, faultID, faultStepType)
}

// GetAllFaAreaColour 实时获取故障区间所有设备实时着色
func (s *faultServiceImpl) GetAllFaAreaColour(ctx context.Context) (interface{}, error) {
	if s.faBasicFunction == nil {
		return nil, errors.WithCode(code.ErrValidation, "故障基础功能未初始化")
	}
	return s.faBasicFunction.GetLsColour()
}

// GetAllFaDevColour 根据设备ID列表查询实时着色结果
func (s *faultServiceImpl) GetAllFaDevColour(ctx context.Context, devlist []string) interface{} {
	if s.faBasicFunction == nil {
		return nil
	}
	return s.faBasicFunction.GetDevColour(ctx, devlist)
}

// GetDownstreamTerminalByDeviceId 根据设备ID查询下游终端（交流线段）
func (s *faultServiceImpl) GetDownstreamTerminalByDeviceId(ctx context.Context, deviceId, graphId string) (*graphapi.NodeDTO, error) {
	if deviceId == "" {
		return nil, errors.WithCode(code.ErrValidation, "设备ID不能为空")
	}
	if graphId == "" {
		// 缺省图ID时，通过图形服务按设备ID反查所属图
		node, err := s.topoService.QuerySingleNode(ctx, deviceId)
		if err != nil {
			return nil, err
		}
		if node == nil || node.GraphID == "" {
			return nil, errors.WithCode(code.ErrValidation, "无法定位设备所属图，请显式传入graphId")
		}
		graphId = node.GraphID
	}
	return s.topoService.QueryDownStreamACLineSegmentBySwitchId(ctx, graphId, deviceId)
}

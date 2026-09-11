package service

/**
 * @author yangdingming
 * @version 1.0
 * Create by 2026/5/26
 * @description: 馈线自动化服务
 */

import (
	"context"
	"fmt"
	"strings"

	"git.utapp.cn/das-go/internal/das-fault-server/api"
	"git.utapp.cn/das-go/internal/das-fault-server/enums"
	graphapi "git.utapp.cn/das-go/internal/das-graph-server/api"
	"git.utapp.cn/das-go/internal/pkg/code"
	"git.utapp.cn/das-go/internal/pkg/httpclient"
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/errors"
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/log"
)

// FeederAutomationService 馈线自动化服务接口
type FeederAutomationService interface {
	FaultSimulation(ctx context.Context, graphId, deviceId string) (*api.SimulationRespDTO, error)
}

type feederAutomationService struct {
	topoService   httpclient.TopoAnalysisService
	ykfHttpClient httpclient.YfkHttpClient
}

func newFeederAutomationService(
	topoService httpclient.TopoAnalysisService,
	ykfHttpClient httpclient.YfkHttpClient,
) *feederAutomationService {
	return &feederAutomationService{
		topoService:   topoService,
		ykfHttpClient: ykfHttpClient,
	}
}

// FaultSimulation 故障模拟
func (s *feederAutomationService) FaultSimulation(ctx context.Context, graphId, deviceId string) (*api.SimulationRespDTO, error) {
	// 获取故障开关信息
	faultAreaNodeDTO, err := s.topoService.QuerySingleNode(ctx, deviceId)
	if err != nil {
		return nil, errors.WithCode(code.ErrBusinessCode, "查询故障节点失败: %v", err)
	}
	if faultAreaNodeDTO == nil {
		return nil, errors.WithCode(code.ErrBusinessCode, fmt.Sprintf("未找到故障节点: %s", deviceId))
	}

	// 获取故障上游开关，只包含断路器
	faultUpstreamSwitchList, err := s.topoService.SearchFaultUpstreamBreakerById(ctx, graphId, deviceId)
	if err != nil {
		return nil, errors.WithCode(code.ErrBusinessCode, "查询故障上游断路器失败: %v", err)
	}
	log.Infof("faultSimulation faultUpstreamSwitchList: %+v", faultUpstreamSwitchList)

	// 查找跳闸开关
	tripSwitchDTO := &graphapi.SwitchDTO{}
	isBreak := false
	for i := 0; i < len(faultUpstreamSwitchList); i++ {
		if isBreak {
			break
		}
		switchDTO := faultUpstreamSwitchList[i]
		baseEquipmentSmalltypeDto, err := s.ykfHttpClient.EquipmentService().ListLedgerCaseByEquipmentMrid(ctx, switchDTO.ID, nil)
		if err != nil {
			log.Warnf("查询设备台账失败: %v", err)
			continue
		}
		objectModelLedger := baseEquipmentSmalltypeDto.ObjectModelLedger
		log.Infof("faultSimulation %s: %v", switchDTO.ID, objectModelLedger)
		for _, modelXML := range objectModelLedger {
			if modelXML.Name == "PTOC_Op_I_Putoperation" {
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

	// 整合故障上游的提示信息（过流信号和跳闸信号）
	faultUpstreamSwitchItemDTOList := make([]*api.SimulationRespItemDTO, 0, len(faultUpstreamSwitchList))
	for _, s := range faultUpstreamSwitchList {
		faultUpstreamSwitchItemDTOList = append(faultUpstreamSwitchItemDTOList, &api.SimulationRespItemDTO{
			ID:   s.ID,
			Desc: s.Name + "保护动作",
		})
	}
	if len(faultUpstreamSwitchList) > 0 {
		brokenSwitchDTO := tripSwitchDTO
		brokenSwitchDTO.IsOpen = true
		faultUpstreamSwitchItemDTOList = append(faultUpstreamSwitchItemDTOList, &api.SimulationRespItemDTO{
			ID:     brokenSwitchDTO.ID,
			Desc:   brokenSwitchDTO.Name + "跳闸",
			Status: enums.OperateContentOpen.Value(),
		})
		// 反转列表
		for i, j := 0, len(faultUpstreamSwitchItemDTOList)-1; i < j; i, j = i+1, j-1 {
			faultUpstreamSwitchItemDTOList[i], faultUpstreamSwitchItemDTOList[j] = faultUpstreamSwitchItemDTOList[j], faultUpstreamSwitchItemDTOList[i]
		}
	}
	tripSwitchDTONow := tripSwitchDTO

	// 故障区域隔离
	faultAreaNodeDTOList, err := s.topoService.SearchFaultAreaSwitchBySwitchId(ctx, graphId, deviceId)
	if err != nil {
		return nil, fmt.Errorf("查询故障区域开关失败: %w", err)
	}
	faultAreaIds := make([]string, 0, len(faultAreaNodeDTOList))
	faultAreaNames := make([]string, 0, len(faultAreaNodeDTOList))
	for _, n := range faultAreaNodeDTOList {
		faultAreaIds = append(faultAreaIds, n.ID)
		faultAreaNames = append(faultAreaNames, n.Name)
	}
	desc := strings.Join(faultAreaNames, "、")
	if len(faultAreaNodeDTOList) > 1 {
		desc += "之间"
	} else {
		desc += "以下"
	}

	// 故障发生阶段信息
	faultOccur := &api.SimulationRespItemDTO{
		ID:           faultAreaNodeDTO.ID,
		Desc:         "故障区域判定为：" + desc,
		Children:     faultUpstreamSwitchItemDTOList,
		FaultAreaIDs: faultAreaIds,
	}

	// 获取馈线上所有联络开关
	faultDownstreamNodeDTOList, err := s.topoService.SearchFaultDownstreamLinkSwitchById(ctx, graphId, deviceId)
	if err != nil {
		return nil, errors.WithCode(code.ErrBusinessCode, "查询故障下游联络开关失败: %v", err)
	}

	// 获取故障下游各个分支的联络开关
	branchContactSwitches := make(map[string][]*graphapi.SwitchDTO)
	branchContactSwitchMap := make(map[string]*graphapi.SwitchDTO)
	for _, switchDTO := range faultAreaNodeDTOList {
		if switchDTO.ID != faultAreaNodeDTO.ID && !containsSwitch(faultDownstreamNodeDTOList, switchDTO) {
			branchLinkSwitches, err := s.topoService.SearchFaultDownstreamLinkSwitchById(ctx, graphId, switchDTO.ID)
			if err != nil {
				log.Warnf("查询分支联络开关失败: %v", err)
				continue
			}
			if len(branchLinkSwitches) > 0 {
				branchContactSwitches[switchDTO.ID] = branchLinkSwitches
				branchContactSwitchMap[switchDTO.ID] = switchDTO
			}
		}
	}

	// 记录不同隔离方案对应的不同转供路径
	allSchema := make([]*api.IsolationAndLoadShiftDTO, 0)
	allSwitches := make([]*graphapi.SwitchDTO, len(faultAreaNodeDTOList))
	copy(allSwitches, faultAreaNodeDTOList)

	for _, switchDTO := range allSwitches {
		// 如果当前开关就是联络开关，则从各个分支的联络开关中跳过
		if containsSwitch(faultDownstreamNodeDTOList, switchDTO) {
			continue
		}

		isolationAndLoadShiftDTO := &api.IsolationAndLoadShiftDTO{}
		faultAreaList, err := s.topoService.SearchFaultAreaSwitchBySwitchId(ctx, graphId, switchDTO.ID)
		if err != nil {
			log.Warnf("查询故障区域开关失败: %v", err)
			continue
		}

		// 记录当前区域和联络开关的交集
		intersectionSwitches := filterContains(faultAreaList, faultDownstreamNodeDTOList)

		// 获取当前拒动分支的联络开关
		nowLinkSwitches, err := s.topoService.SearchFaultDownstreamLinkSwitchById(ctx, graphId, switchDTO.ID)
		if err != nil {
			log.Warnf("查询下游联络开关失败: %v", err)
			continue
		}
		nowLinkSwitches = removeSwitches(nowLinkSwitches, intersectionSwitches)

		branchSwitches := copyBranchMap(branchContactSwitches)
		removeDuplicateSwitches(branchSwitches, nowLinkSwitches)
		if len(branchSwitches[switchDTO.ID]) > 0 {
			branchSwitches[switchDTO.ID] = removeSwitches(branchSwitches[switchDTO.ID], intersectionSwitches)
		}

		// 整合当前隔离方案需要操作的开关
		allSwitchSet := make(map[string]*graphapi.SwitchDTO)
		for _, s := range faultAreaNodeDTOList {
			allSwitchSet[s.ID] = s
		}
		for _, s := range faultAreaList {
			allSwitchSet[s.ID] = s
		}
		// 移除不需要的开关
		for id := range allSwitchSet {
			if id == faultAreaNodeDTO.ID || id == switchDTO.ID || containsSwitchID(faultDownstreamNodeDTOList, id) {
				delete(allSwitchSet, id)
			}
		}

		if len(allSwitchSet) > 0 {
			allSwitchList := make([]graphapi.SwitchDTO, 0, len(allSwitchSet))
			for _, s := range allSwitchSet {
				allSwitchList = append(allSwitchList, *s)
			}
			switchDTOListMap, err := s.topoService.SearchFaultDownstreamLinkSwitchMapBySwitchDTOList(ctx, graphId, allSwitchList)
			if err != nil {
				log.Warnf("查询下游联络开关映射失败: %v", err)
			} else {
				for k, v := range switchDTOListMap {
					branchSwitches[k.ID] = v
				}
			}
		}

		if deviceId != tripSwitchDTONow.ID {
			allSwitchSet = make(map[string]*graphapi.SwitchDTO)
			for _, s := range faultAreaNodeDTOList {
				allSwitchSet[s.ID] = s
			}
		}

		ids := make([]string, 0, len(allSwitchSet))
		for id := range allSwitchSet {
			ids = append(ids, id)
		}
		testValue := make([]*api.SimulationRespItemDTO, 0)
		for _, s := range allSwitchSet {
			if !s.IsOpen {
				testValue = append(testValue, &api.SimulationRespItemDTO{
					ID:     s.ID,
					Desc:   s.Name + "闭锁",
					Status: enums.OperateContentShut.Value(),
					Children: []*api.SimulationRespItemDTO{
						{ID: s.ID, Desc: s.Name + "分闸", Status: enums.OperateContentOpen.Value()},
					},
				})
			}
		}

		build := &api.SimulationRespItemDTO{
			Desc:         "完成故障区域隔离" + ternary(switchDTO.ID == faultAreaNodeDTO.ID, "", "("+switchDTO.Name+"遥控失败)"),
			ID:           ternary(switchDTO.ID == faultAreaNodeDTO.ID, "", switchDTO.ID),
			FaultAreaIDs: ids,
			Children:     testValue,
		}

		// 遍历并收集所有非空的 List<SwitchDTO>
		nonNullValues := make([][]*graphapi.SwitchDTO, 0)
		for _, v := range branchSwitches {
			if len(v) > 0 {
				nonNullValues = append(nonNullValues, v)
			}
		}

		// combinations用于存放所有可行的转供路径
		combinations := make([][]*graphapi.SwitchDTO, 0)
		current := make([]*graphapi.SwitchDTO, 0)
		getCombinations(nonNullValues, 0, current, &combinations)

		allLoadShift := make([]*api.SimulationRespItemDTO, 0)
		for _, switchList := range combinations {
			loadShiftPath := &api.SimulationRespItemDTO{Desc: "完成负荷转供", Children: make([]*api.SimulationRespItemDTO, 0)}
			faultupstreamLinkSwitchItemDTO := &api.SimulationRespItemDTO{Desc: "完成故障上游复电", Children: make([]*api.SimulationRespItemDTO, 0)}
			faultdownstreamLinkSwitchItemDTO := &api.SimulationRespItemDTO{Desc: "完成故障下游复电", Children: make([]*api.SimulationRespItemDTO, 0)}

			faultupstreamLinkSwitchItemDTOlist := []*api.SimulationRespItemDTO{
				{
					ID:     tripSwitchDTONow.ID,
					Desc:   tripSwitchDTONow.Name + "闭锁",
					Status: enums.OperateContentShut.Value(),
					Children: []*api.SimulationRespItemDTO{
						{ID: tripSwitchDTONow.ID, Desc: tripSwitchDTONow.Name + "合闸", Status: enums.OperateContentClose.Value()},
					},
				},
			}
			faultupstreamLinkSwitchItemDTO.Children = faultupstreamLinkSwitchItemDTOlist

			faultDownstreamLinkSwitchItemDTO := make([]*api.SimulationRespItemDTO, 0)
			if len(switchList) > 0 {
				for _, s := range switchList {
					faultDownstreamLinkSwitchItemDTO = append(faultDownstreamLinkSwitchItemDTO, &api.SimulationRespItemDTO{
						ID:     s.ID,
						Desc:   s.Name + "闭锁",
						Status: enums.OperateContentShut.Value(),
						Children: []*api.SimulationRespItemDTO{
							{ID: s.ID, Desc: s.Name + "合闸", Status: enums.OperateContentClose.Value()},
						},
					})
				}
				faultdownstreamLinkSwitchItemDTO.Children = faultDownstreamLinkSwitchItemDTO

				faultallstreamLinkSwitchItemDTOlist := make([]*api.SimulationRespItemDTO, 0)
				if deviceId != tripSwitchDTONow.ID {
					faultallstreamLinkSwitchItemDTOlist = append(faultallstreamLinkSwitchItemDTOlist, faultupstreamLinkSwitchItemDTO)
				}
				faultallstreamLinkSwitchItemDTOlist = append(faultallstreamLinkSwitchItemDTOlist, faultdownstreamLinkSwitchItemDTO)
				loadShiftPath.Children = faultallstreamLinkSwitchItemDTOlist
			} else {
				faultallstreamLinkSwitchItemDTOlist := make([]*api.SimulationRespItemDTO, 0)
				if deviceId != tripSwitchDTONow.ID {
					faultallstreamLinkSwitchItemDTOlist = append(faultallstreamLinkSwitchItemDTOlist, faultupstreamLinkSwitchItemDTO)
				}
				loadShiftPath.Children = faultallstreamLinkSwitchItemDTOlist
			}
			if len(loadShiftPath.Children) > 0 {
				allLoadShift = append(allLoadShift, loadShiftPath)
			}
		}

		if build != nil && len(build.Children) > 0 {
			isolationAndLoadShiftDTO.IsolationSchema = build
		}
		if len(allLoadShift) > 0 {
			isolationAndLoadShiftDTO.LoadShiftSchema = allLoadShift
		}
		if isolationAndLoadShiftDTO.IsolationSchema != nil && len(isolationAndLoadShiftDTO.IsolationSchema.Children) > 0 {
			allSchema = append(allSchema, isolationAndLoadShiftDTO)
		}
	}

	// 获取低压侧独立供电台区
	lowVoltageSwitches, err := s.topoService.QueryLowVoltageSwitchByFaultAreaSwitchId(ctx, deviceId, graphId)
	if err != nil {
		log.Warnf("查询低压开关失败: %v", err)
	}
	lowVoltageSwitch := &api.SimulationRespItemDTO{}
	if len(lowVoltageSwitches) > 0 {
		children := make([]*api.SimulationRespItemDTO, 0, len(lowVoltageSwitches))
		for _, n := range lowVoltageSwitches {
			children = append(children, &api.SimulationRespItemDTO{ID: n.ID, Desc: n.Name})
		}
		lowVoltageSwitch.Children = children
	}

	return &api.SimulationRespDTO{
		IndependentPowerSupplyList: lowVoltageSwitch,
		FaultOccur:                 faultOccur,
		IsolationAndLoadShift:      allSchema,
	}, nil
}

// containsSwitch 判断 switchDTOs 中是否包含指定开关（按ID比较）
func containsSwitch(switchDTOs []*graphapi.SwitchDTO, target *graphapi.SwitchDTO) bool {
	for _, s := range switchDTOs {
		if s.ID == target.ID {
			return true
		}
	}
	return false
}

// containsSwitchID 判断 switchDTOs 中是否包含指定ID的开关
func containsSwitchID(switchDTOs []*graphapi.SwitchDTO, id string) bool {
	for _, s := range switchDTOs {
		if s.ID == id {
			return true
		}
	}
	return false
}

// filterContains 返回 src 中同时存在于 target 中的元素
func filterContains(src, target []*graphapi.SwitchDTO) []*graphapi.SwitchDTO {
	result := make([]*graphapi.SwitchDTO, 0)
	targetSet := make(map[string]struct{}, len(target))
	for _, t := range target {
		targetSet[t.ID] = struct{}{}
	}
	for _, s := range src {
		if _, ok := targetSet[s.ID]; ok {
			result = append(result, s)
		}
	}
	return result
}

// removeSwitches 从 src 中移除存在于 removeList 中的元素（按ID比较）
func removeSwitches(src, removeList []*graphapi.SwitchDTO) []*graphapi.SwitchDTO {
	removeSet := make(map[string]struct{}, len(removeList))
	for _, r := range removeList {
		removeSet[r.ID] = struct{}{}
	}
	result := make([]*graphapi.SwitchDTO, 0, len(src))
	for _, s := range src {
		if _, ok := removeSet[s.ID]; !ok {
			result = append(result, s)
		}
	}
	return result
}

// copyBranchMap 深拷贝分支开关映射
func copyBranchMap(src map[string][]*graphapi.SwitchDTO) map[string][]*graphapi.SwitchDTO {
	dst := make(map[string][]*graphapi.SwitchDTO, len(src))
	for k, v := range src {
		copied := make([]*graphapi.SwitchDTO, len(v))
		copy(copied, v)
		dst[k] = copied
	}
	return dst
}

// removeDuplicateSwitches 从 branchSwitches 的每个 value 中移除与 nowLinkSwitches 重复的元素
func removeDuplicateSwitches(branchSwitches map[string][]*graphapi.SwitchDTO, nowLinkSwitches []*graphapi.SwitchDTO) {
	nowLinkSet := make(map[string]struct{}, len(nowLinkSwitches))
	for _, s := range nowLinkSwitches {
		nowLinkSet[s.ID] = struct{}{}
	}
	for key, list := range branchSwitches {
		filtered := make([]*graphapi.SwitchDTO, 0, len(list))
		for _, s := range list {
			if _, ok := nowLinkSet[s.ID]; !ok {
				filtered = append(filtered, s)
			}
		}
		branchSwitches[key] = filtered
	}
}

// getCombinations 获取所有组合的递归方法
func getCombinations(lists [][]*graphapi.SwitchDTO, index int, current []*graphapi.SwitchDTO, combinations *[][]*graphapi.SwitchDTO) {
	if index == len(lists) {
		copied := make([]*graphapi.SwitchDTO, len(current))
		copy(copied, current)
		*combinations = append(*combinations, copied)
		return
	}
	list := lists[index]
	for _, switchDTO := range list {
		current = append(current, switchDTO)
		getCombinations(lists, index+1, current, combinations)
		current = current[:len(current)-1]
	}
}

// ternary 三元运算辅助函数
func ternary(cond bool, trueVal, falseVal string) string {
	if cond {
		return trueVal
	}
	return falseVal
}

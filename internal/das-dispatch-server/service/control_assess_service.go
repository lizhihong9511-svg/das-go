package service

import (
	"context"
	"math"
	"time"

	"git.utapp.cn/das-go/internal/das-dispatch-server/api"
	"git.utapp.cn/das-go/internal/das-dispatch-server/enums"
	"git.utapp.cn/das-go/internal/das-dispatch-server/store"
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/log"
)

// ControlAssessService 控制评价相关服务接口
type ControlAssessService interface {
	GetActiveControlAssess(ctx context.Context, id string, assessType enums.AssessTypeEnum) (*api.ControlAssess, error)
	GetReactiveControlAssess(ctx context.Context, id string, assessType enums.AssessTypeEnum) (*api.ControlAssess, error)
}

// controlAssessService 控制评价相关服务实现
type controlAssessService struct {
	store      store.BalanceControlLogRepository
	yfkAdapter IYfkAdapterService
}

// NewControlAssessService 创建控制评价服务,用于创建 controlAssessService 实例并注入依赖
func newControlAssessService(repo store.BalanceControlLogRepository) ControlAssessService {
	return &controlAssessService{
		store:      repo,
		yfkAdapter: NewYfkAdapterService(),
	}
}

// GetActiveControlAssess 实现 ControlAssessService 接口
// 根据区域ID获取有功控制评价数据，包括日控制次数、响应率、延迟时间、控制精度等
func (s *controlAssessService) GetActiveControlAssess(ctx context.Context, id string, assessType enums.AssessTypeEnum) (*api.ControlAssess, error) {
	apiResult, err := s.yfkAdapter.GetZoneByLine(ctx, "", id)
	if err != nil {
		return nil, err
	}
	if len(apiResult) == 0 {
		return nil, nil
	}

	idLists := make([]string, 0, len(apiResult))
	mapArea := make(map[string]string)
	for _, zone := range apiResult {
		idLists = append(idLists, zone.Mrid)
		mapArea[zone.Mrid] = zone.Name
	}

	log.Infof("Zone ids: %v, mapArea: %v", idLists, mapArea)

	// 1、查询有功控制记录数据（AssessTypeEnum = ACTIVE）
	logs, err := s.store.GetByAreaId(ctx, idLists, assessType)
	if err != nil {
		return nil, err
	}
	if len(logs) == 0 {
		return nil, nil
	}

	// 2、组装数据
	vo := &api.ControlAssess{
		ID:   id,
		Name: logs[0].AreaName,
	}

	// 3、计算日控制次数
	vo.Counts = s.calculateDailyCounts(logs)

	// 4、计算其他统计指标（响应率、延迟时间、精度等）
	s.calculateStatics(logs, vo)

	return vo, nil
}

// GetReactiveControlAssess 实现 ControlAssessService 接口
// 根据区域ID获取有功控制评价数据，包括日控制次数、响应率、延迟时间、控制精度等
func (s *controlAssessService) GetReactiveControlAssess(ctx context.Context, id string, assessType enums.AssessTypeEnum) (*api.ControlAssess, error) {
	apiResult, err := s.yfkAdapter.GetZoneByLine(ctx, "", id)
	if err != nil {
		return nil, err
	}
	if len(apiResult) == 0 {
		return nil, nil
	}

	idLists := make([]string, 0, len(apiResult))
	mapArea := make(map[string]string)
	for _, zone := range apiResult {
		idLists = append(idLists, zone.Mrid)
		mapArea[zone.Mrid] = zone.Name
	}

	log.Infof("Zone ids: %v, mapArea: %v", idLists, mapArea)
	// 1、查询有功控制记录数据（AssessTypeEnum = ACTIVE）
	logs, err := s.store.GetByAreaId(ctx, idLists, assessType)
	if err != nil {
		return nil, err
	}
	if len(logs) == 0 {
		return nil, nil
	}

	// 2、组装数据
	vo := &api.ControlAssess{
		ID:   id,
		Name: logs[0].AreaName,
	}

	// 3、计算日控制次数
	vo.Counts = s.calculateDailyCounts(logs)

	// 4、计算其他统计指标（响应率、延迟时间、精度等）
	s.calculateStatics(logs, vo)

	return vo, nil
}

// calculateDailyCounts 计算日控制次数
// 根据最早和最晚发送时间的天数差，计算平均每日控制次数
func (s *controlAssessService) calculateDailyCounts(logs []*api.BalanceControlLog) int64 {
	if len(logs) == 0 {
		return 0
	}

	// 过滤出发送时间不为空的记录
	var validLogs []*api.BalanceControlLog
	for _, controlLog := range logs {
		if controlLog.SendTime != nil {
			validLogs = append(validLogs, controlLog)
		}
	}

	if len(validLogs) == 0 {
		return 0
	}

	// 找出最早和最晚的发送时间
	var minTime, maxTime *time.Time
	for _, controlLog := range validLogs {
		if minTime == nil || controlLog.SendTime.Before(*minTime) {
			minTime = controlLog.SendTime
		}
		if maxTime == nil || controlLog.SendTime.After(*maxTime) {
			maxTime = controlLog.SendTime
		}
	}

	// 计算天数差
	if minTime != nil && maxTime != nil {
		days := maxTime.Sub(*minTime).Hours() / 24
		if days > 0 {
			// 向上取整：总次数 / 天数
			return int64(math.Ceil(float64(len(logs)) / days))
		}
	}

	// 如果只有一天或无法计算天数，返回总次数
	return int64(len(logs))
}

// calculateStatics 计算统计指标（响应率、延迟时间、控制精度等）
// 根据控制记录统计：
// 1. 准确响应率 = 成功响应次数 / 控制总次数 * 100%
// 2. 响应延迟时间 = 平均(控制结果反馈时间 - 控制命令下发时间)
// 3. 控制精度 = 平均(调控后的实际值 / 目标值) * 100%
func (s *controlAssessService) calculateStatics(logs []*api.BalanceControlLog, vo *api.ControlAssess) {
	if len(logs) == 0 {
		return
	}

	var noResponses int64 // 未响应次数
	var delayTime int64   // 延迟时间总和（秒）
	var accuracy float32  // 控制精度总和

	for _, controlLog := range logs {
		// 判断控制状态是否为成功
		if controlLog.ControlStatus != enums.ControlStatusSuccess {
			noResponses++
		} else {
			// 计算延迟时间：接收时间 - 发送时间
			if controlLog.SendTime != nil && controlLog.ReceiveTime != nil {
				delay := controlLog.ReceiveTime.Sub(*controlLog.SendTime).Seconds()
				delayTime += int64(delay)
			}
			// 计算控制精度：控制值 / 计划值
			if controlLog.PlanValue != 0 {
				accuracy += controlLog.ControlValue / controlLog.PlanValue
			}
		}
	}

	// 成功的次数
	success := int64(len(logs)) - noResponses

	// 准确响应率 = 成功响应次数 / 控制总次数 * 100%
	vo.ResponseRate = float32(success) * 100.0 / float32(len(logs))

	if success == 0 {
		// 没有成功记录时，延迟时间和精度为0
		vo.DelayTime = 0
		vo.Accuracy = 0
	} else {
		// 响应延迟时间 = 总延迟时间 / 成功次数
		vo.DelayTime = delayTime / success
		// 控制精度 = 精度总和 / 成功次数 * 100%
		vo.Accuracy = (accuracy / float32(success)) * 100.0
	}

	// TODO: 投入率和在线率需要根据业务逻辑计算，目前暂设为0
	vo.InvestRate = 0
	vo.OnlineRate = 0

	log.Infof("ControlAssess: %+v", vo)
}

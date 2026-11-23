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
	GetActiveControlAssess(ctx context.Context, id string, assessType enums.AssessTypeEnum) ([]*api.ControlAssess, error)
	GetReactiveControlAssess(ctx context.Context, id string, assessType enums.AssessTypeEnum) ([]*api.ControlAssess, error)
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
func (s *controlAssessService) GetActiveControlAssess(ctx context.Context, id string, assessType enums.AssessTypeEnum) ([]*api.ControlAssess, error) {
	return s.getAssessLogPlus(ctx, id, assessType)
}

// GetReactiveControlAssess 实现 ControlAssessService 接口
// 根据区域ID获取无功控制评价数据，包括日控制次数、响应率、延迟时间、控制精度等
func (s *controlAssessService) GetReactiveControlAssess(ctx context.Context, id string, assessType enums.AssessTypeEnum) ([]*api.ControlAssess, error) {
	return s.getAssessLogPlus(ctx, id, assessType)
}

// getAssessLogPlus 按台区分组统计控制评价数据
func (s *controlAssessService) getAssessLogPlus(ctx context.Context, regionId string, assessType enums.AssessTypeEnum) ([]*api.ControlAssess, error) {
	apiResult, err := s.yfkAdapter.GetZoneByLine(ctx, "", regionId)
	if err != nil {
		return nil, err
	}
	if len(apiResult) == 0 {
		return []*api.ControlAssess{}, nil
	}

	idLists := make([]string, 0, len(apiResult))
	mapArea := make(map[string]string)
	for _, zone := range apiResult {
		idLists = append(idLists, zone.Mrid)
		mapArea[zone.Mrid] = zone.Name
	}

	log.Infof("Zone ids: %v, mapArea: %v", idLists, mapArea)

	// 1、查询控制记录数据
	logs, err := s.store.GetByAreaId(ctx, idLists, assessType)
	if err != nil {
		return nil, err
	}
	if len(logs) == 0 {
		return []*api.ControlAssess{}, nil
	}

	// 2、按 areaId 分组
	logMap := make(map[string][]*api.BalanceControlLog)
	for _, l := range logs {
		logMap[l.AreaID] = append(logMap[l.AreaID], l)
	}

	// 3、每个台区单独计算
	var result []*api.ControlAssess
	for areaId, areaLogs := range logMap {
		vo := &api.ControlAssess{
			ID:   areaId,
			Name: mapArea[areaId],
		}
		vo.Counts = s.calculateDailyCounts(areaLogs)
		s.calculateStatics(areaLogs, vo)
		result = append(result, vo)
	}

	return result, nil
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
		if days > 1 {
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
// 3. 控制精度 = (1 - 平均相对偏差率) * 100%，相对偏差率 = |实测功率 - 目标功率| / |目标功率|
//
// 控制精度说明（重要）：
//  1. ControlValue 是实测有功功率(kW)，而 PlanValue 对储能/充电桩是调节量、对光伏是限功率百分比，
//     两者口径不同，不能相除；只有下发时落库的 TargetPower（绝对目标功率）才是同量纲基准。
//  2. 参与统计的记录与 fillCourtsControlDeviation 共用 courtsLogSampledWithTarget 判定，
//     保证"调控偏差"与"控制精度"始终基于同一批记录，避免采样无效的初始值被当作响应值。
//  3. 分母是参与统计的记录数而非 success，否则目标为 0 或采样失败的记录会被算进分母稀释精度。
func (s *controlAssessService) calculateStatics(logs []*api.BalanceControlLog, vo *api.ControlAssess) {
	if len(logs) == 0 {
		return
	}

	var noResponses int64 // 未响应次数
	var delayTime int64   // 延迟时间总和（秒）

	var accuracyCount int64      // 参与控制精度统计的记录数
	var accuracyRatioSum float64 // 相对偏差率之和

	for _, controlLog := range logs {
		if controlLog == nil {
			noResponses++
			continue
		}

		// 判断控制状态是否为成功
		if controlLog.ControlStatus != enums.ControlStatusSuccess {
			noResponses++
		} else if controlLog.SendTime != nil && controlLog.ReceiveTime != nil {
			// 计算延迟时间：接收时间 - 发送时间
			delayTime += int64(controlLog.ReceiveTime.Sub(*controlLog.SendTime).Seconds())
		}

		// 控制精度：与调控偏差共用同一套有效记录判定
		if !courtsLogSampledWithTarget(controlLog) {
			continue
		}
		// 目标功率接近 0 时相对偏差率会被放大到无意义，故不计入统计
		if isZero(controlLog.TargetPower, 2) {
			continue
		}
		// 用已取整的偏差参与计算，保证与前端展示的 deviation 自洽
		deviation := roundCourtsValue(controlLog.ControlValue - controlLog.TargetPower)
		accuracyRatioSum += math.Abs(float64(deviation)) / math.Abs(float64(controlLog.TargetPower))
		accuracyCount++
	}

	// 成功的次数
	success := int64(len(logs)) - noResponses

	// 准确响应率 = 成功响应次数 / 控制总次数 * 100%
	vo.ResponseRate = float32(success) * 100.0 / float32(len(logs))

	if success == 0 {
		// 没有成功记录时，延迟时间置 0
		vo.DelayTime = 0
	} else {
		// 响应延迟时间 = 总延迟时间 / 成功次数
		vo.DelayTime = delayTime / success
	}

	// 控制精度 = (1 - 平均相对偏差率) * 100%，限定在 [0, 100]
	if accuracyCount == 0 {
		vo.Accuracy = 0
	} else {
		accuracy := (1 - accuracyRatioSum/float64(accuracyCount)) * 100.0
		if accuracy < 0 {
			accuracy = 0
		}
		if accuracy > 100 {
			accuracy = 100
		}
		vo.Accuracy = float32(accuracy)
	}

	// TODO: 投入率和在线率需要根据业务逻辑计算，目前暂设为0
	vo.InvestRate = 0
	vo.OnlineRate = 0

	log.Infof("ControlAssess: counts=%d, success=%d, accuracyCount=%d, %+v",
		len(logs), success, accuracyCount, vo)
}

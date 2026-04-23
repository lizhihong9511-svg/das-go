// @File service.go
// @Description 定义服务层接口
// @Author  wuhanqin
// @Create  2023/2/11 18:15

package service

import (
	"context"
	"git.utapp.cn/das-go/internal/das-dispatch-server/api"
	"git.utapp.cn/das-go/internal/das-dispatch-server/store"
	"git.utapp.cn/das-go/internal/das-dispatch-server/store/database"
	"git.utapp.cn/das-go/internal/das-dispatch-server/store/rocketmqclient"
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/redis"
)

type Service struct {
	store       store.Factory
	mqClient    *rocketmqclient.Client // 消息队列客户端
	redisClient *redis.Redis           // Redis客户端
	// 需要的依赖可以继续添加
	// ...
}

func NewService() *Service {
	storeIns, _ := database.GetRDSFactory(nil)
	mq, _ := rocketmqclient.GetClientIns(nil)
	return &Service{
		store:       storeIns,
		mqClient:    mq,
		redisClient: nil, // Redis客户端在initRedis中初始化，需要通过其他方式获取
	}
}

// BalanceConfigService Service工厂的方法，用于创建并返回 BalanceConfigService 实例
func (s *Service) BalanceConfigService() BalanceConfigService {
	return newBalanceConfigService(
		s.store.BalanceConfigRepository(),
		s.store.BalanceInputRepository(),
		s.store.BalanceOutputRepository(),
		s.store.BalanceManagerRepository(),
	)
}

func (s *Service) ControlAssessService() ControlAssessService {
	return newControlAssessService(s.store.BalanceControlLogRepository())
}

// ReactivePowerControlService 创建无功控制服务
func (s *Service) ReactivePowerControlService() ReactivePowerControlService {
	return newReactivePowerControlService()
}

// RunSchemeService 创建线路运行方案服务
func (s *Service) RunSchemeService() RunSchemeService {
	return newRunSchemeService()
}

// LineBalanceService 创建馈线主动平衡服务
func (s *Service) LineBalanceService() LineBalanceService {
	return newLineBalanceService(
		s.store.BalanceManagerRepository(),
		s.store.BalanceConfigRepository(),
		s.store.BalanceInputRepository(),
		s.SensitivityLineBalanceTask(),
		NewYfkAdapterService(),
		s.redisClient,
	)
}

// SensitivityLineBalanceTask 创建敏感线路平衡任务
func (s *Service) SensitivityLineBalanceTask() LineBalanceTask {
	return NewSensitivityLineBalanceTask(
		s.store.BalanceInputRepository(),
		s.store.BalanceOutputRepository(),
		s.store.BalanceManagerRepository(),
		s.store.BalanceControlLogRepository(),
		s.BalanceConfigService(),
		nil,
		NewYfkAdapterService(),
		nil,
		s.SwitchEquipmentStatusService(),
		s.SensitivityService(),
		s.BalanceService(),
	)
}

// SensitivityService 创建灵敏度服务
func (s *Service) SensitivityService() SensitivityService {
	return NewSensitivityServiceImpl(
		nil, // faultService 需要实现
		nil, // feederImpedanceRepo 需要实现
		nil, // deductionDataService 需要实现
	)
}

type BalanceService interface {
	// QueryRelatedSwitchByTransformerId 根据变压器ID查询关联的开关
	QueryRelatedSwitchByTransformerId(ctx context.Context, transformerId string) (*api.SwitchDTO, error)
}

// BalanceService 创建平衡服务
func (s *Service) BalanceService() BalanceService {
	// TODO: 实现BalanceService的具体实现类
	return nil
}

// CourtsBalanceService 创建台区平衡服务
func (s *Service) CourtsBalanceService() CourtsBalanceService {
	return newCourtsBalanceService(
		s.store.BalanceManagerRepository(),
		s.store.BalanceConfigRepository(),
		s.store.BalanceInputRepository(),
		s.store.BalanceOutputRepository(),
		NewActiveBalanceService(),
	)
}

// SwitchEquipmentStatusService 创建开关设备状态服务
func (s *Service) SwitchEquipmentStatusService() SwitchEquipmentStatusService {
	return NewSwitchEquipmentStatusService(s.store.SwitchEquipmentStatusRepository())
}

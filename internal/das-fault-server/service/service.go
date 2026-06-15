// @File service.go
// @Description 定义服务层接口
// @Author  wuhanqin
// @Create  2023/2/11 18:15

package service

import (
	"git.utapp.cn/das-go/internal/das-fault-server/store"
	"git.utapp.cn/das-go/internal/das-fault-server/store/database"
	"git.utapp.cn/das-go/internal/das-fault-server/store/rocketmqclient"
	"git.utapp.cn/das-go/internal/pkg/httpclient"
	"git.utapp.cn/das-go/internal/pkg/httpclient/dasclient"
	"git.utapp.cn/das-go/internal/pkg/httpclient/yfkclient"
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/redis"
)

var globalRedisClient *redis.Redis

// SetGlobalRedisClient 设置全局Redis客户端（由app.go的initRedis调用）
func SetGlobalRedisClient(cli *redis.Redis) {
	globalRedisClient = cli
}

// GlobalRedisClient 获取全局Redis客户端
func GlobalRedisClient() *redis.Redis {
	return globalRedisClient
}

type Service struct {
	faultRecoveryStepService    FaultRecoveryStepService
	faultProcessService         FaultProcessService
	faultLineConfigService      FaultLineConfigService
	faultSectionJudgeService    FaultSectionJudgeService
	faultRecoveryRecordService  FaultRecoveryRecordService
	faLoadTransferService       FaLoadTransferService
	faultProcessRecordService   FaultProcessRecordService
	faultRecoveryProcessService FaultRecoveryProcessService
	store                       store.Factory
	faRepo                      store.FaultRepository
	mqClient                    *rocketmqclient.Client // 消息队列客户端
	redisClient                 *redis.Redis           // Redis客户端
	topoClient                  httpclient.DasGraphClient
	yfkHttpClient               httpclient.YfkHttpClient
	// 需要的依赖可以继续添加
	// ...
}

func NewService() *Service {
	storeIns, _ := database.GetRDSFactory(nil)
	mq, _ := rocketmqclient.GetClientIns(nil)

	s := &Service{
		store:         storeIns,
		mqClient:      mq,
		topoClient:    dasclient.NewDasGraphHttpClient(),
		yfkHttpClient: yfkclient.NewYfkHttpClient(),
		redisClient:   globalRedisClient,
	}
	return s
}

// OperationService 创建操作票服务
func (s *Service) OperationService() OperationService {
	return newOperationService(s.store.OperationRepository())
}

// FaultProcessRecordService 创建故障处理记录服务
func (s *Service) FaultProcessRecordService() FaultProcessRecordService {
	svc, err := newFaultProcessRecordService(
		s.faultRecoveryStepService,
		s.faultProcessService,
		s.faultLineConfigService,
		s.faultSectionJudgeService,
		s.faultRecoveryRecordService,
		s.faLoadTransferService,
		s.store.FaultRecoveryRecordRepository(),
		s.store.OperationRepository(),
		s.topoClient.TopoAnalysisService(),
	)
	if err != nil {
		panic("初始化 FaultProcessRecordService 失败: " + err.Error())
	}
	return svc
}

// FaultSimulationRecordService 创建故障模拟记录服务
func (s *Service) FaultSimulationRecordService() FaultSimulationRecordService {
	return newFaultSimulationRecordService(
		s.store.FaultSimulationRecordRepository(),
		s.topoClient.TopoAnalysisService(),
		s.yfkHttpClient.EquipmentService(),
	)
}

// FaultLineConfigService 创建故障线路配置服务
func (s *Service) FaultLineConfigService() FaultLineConfigService {
	return newFaultLineConfigService(
		s.store.FaultConfigRepository(),
		nil, // deviceFeignService 待对接
		nil, // treeBaseDubbo 待对接
		nil, // baseFeederDubbo 待对接
		nil, // faultTopologyService 待对接
	)
}

// FeederAutomationService 创建馈线自动化服务
func (s *Service) FeederAutomationService() FeederAutomationService {
	return newFeederAutomationService(
		s.topoClient.TopoAnalysisService(),
		s.yfkHttpClient.EquipmentService(),
	)
}

// FaultRecoveryRecordService 创建故障自愈记录服务
func (s *Service) FaultRecoveryRecordService() FaultRecoveryRecordService {
	return newFaultRecoveryRecordService(
		s.store.FaultRecoveryRecordRepository(),
	)
}

func (s *Service) FaultAreaColorService() FaultAreaColorService {
	svc, err := newFaultAreaColorService(
		s.FaultRecoveryRecordService(),
		s.FaultProcessRecordService(),
		s.store.FaultRecoveryRecordRepository(),
		s.store.OperationRepository(),
		s.topoClient.TopoAnalysisService(),
	)

	if err != nil {
		panic("初始化 FaultAreaColorService 失败: " + err.Error())
	}
	return svc
}

// FaBasicFunction 创建故障基础功能工具类实例
func (s *Service) FaBasicFunction() *FaBasicFunction {
	return NewFaBasicFunction(s.redisClient, nil, s.OperationService())
}

// FaultProcessService 创建故障处理过程服务
func (s *Service) FaultProcessService() FaultProcessService {
	return newFaultProcessService(s.redisClient.Client)
}

// FaultSectionJudgeService 创建故障区间判断服务
func (s *Service) FaultSectionJudgeService() FaultSectionJudgeService {
	return newFaultSectionJudgeService(
		s.redisClient.Client,
		s.FaBasicFunction(),
		s.topoClient.TopoAnalysisService(),
		s.store.FaultRecoveryRecordRepository(),
		s.store.BaseEquipmentRepository(),
		s.FaultProcessService(),
		nil, // mqttService 待对接
	)
}

// FaultYKService 创建故障遥控命令服务
func (s *Service) FaultYKService() FaultYKService {
	return newFaultYKService(
		s.store.OperationRepository(),
		s.FaBasicFunction(),
	)
}

// RemoteControlResultService 创建遥控结果处理服务
func (s *Service) RemoteControlResultService() RemoteControlResultService {
	return newRemoteControlResultService(
		s.redisClient.Client,
		s.store.OperationRepository(),
		s.store.FaultRecoveryRecordRepository(),
		s.FaBasicFunction(),
		s.topoClient.TopoAnalysisService(),
		s.FaultLineConfigService(),
		s.FaultProcessRecordService(),
		s.FaultAreaColorService(),
	)
}

func (s *Service) FaultRecoveryStepService() FaultRecoveryStepService {
	svc, err := newFaultRecoveryStepService(
		s.store.OperationRepository(),
		s.topoClient.TopoAnalysisService(),
		s.yfkHttpClient.BaseFeederService(),
		s.yfkHttpClient.EquipmentService(),
	)

	if err != nil {
		panic("初始化 FaultRecoveryStepService 失败: " + err.Error())
	}
	return svc
}

func (s *Service) FaultRecoveryProcessService() FaultRecoveryProcessService {
	svc, err := newFaultRecoveryProcessService(s.faLoadTransferService,
		s.faultProcessRecordService,
		s.faultLineConfigService,
		s.faultProcessService,
		s.faultRecoveryRecordService,
		s.faultSectionJudgeService,
		s.faRepo,
	)

	if err != nil {
		panic("初始化 FaultRecoveryProcessService 失败: " + err.Error())
	}
	return svc
}

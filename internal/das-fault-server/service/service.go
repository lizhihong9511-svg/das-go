// @File service.go
// @Description 定义服务层接口
// @Author  wuhanqin
// @Create  2023/2/11 18:15

package service

import (
	"git.utapp.cn/das-go/internal/das-fault-server/store"
	"git.utapp.cn/das-go/internal/das-fault-server/store/database"
	"git.utapp.cn/das-go/internal/das-fault-server/store/mqttclient"
	"git.utapp.cn/das-go/internal/das-fault-server/store/rocketmqclient"
	"git.utapp.cn/das-go/internal/pkg/httpclient"
	"git.utapp.cn/das-go/internal/pkg/httpclient/dasclient"
	"git.utapp.cn/das-go/internal/pkg/httpclient/yfkclient"
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/log"
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/redis"
)

type Service struct {
	faultRecoveryStepService     FaultRecoveryStepService
	faultSimulationRecordService FaultSimulationRecordService
	faultProcessService          FaultProcessService
	faultLineConfigService       FaultLineConfigService
	feederAutomationService      FeederAutomationService
	faultSectionJudgeService     FaultSectionJudgeService
	faultRecoveryRecordService   FaultRecoveryRecordService
	faLoadTransferService        FaLoadTransferService
	faultProcessRecordService    FaultProcessRecordService
	faultRecoveryProcessService  FaultRecoveryProcessService
	faultDelayProcessService     FaultDelayProcessService
	faBasicFunction              *FaBasicFunction
	faultYKService               FaultYKService
	loadStatisticsService        LoadStatisticsService
	remoteControlResultService   RemoteControlResultService
	sectionRecordService         SectionRecordService
	store                        store.Factory
	mqClient                     *rocketmqclient.Client // 消息队列客户端
	redisClient                  *redis.Redis           // Redis客户端
	topoClient                   httpclient.DasGraphClient
	yfkHttpClient                httpclient.YfkHttpClient
	// 需要的依赖可以继续添加
	// ...
}

func NewService() *Service {
	storeIns, _ := database.GetRDSFactory()
	mq, _ := rocketmqclient.GetClientIns(nil)
	redisClient, _ := redis.GetClient(nil)
	s := &Service{
		store:         storeIns,
		mqClient:      mq,
		topoClient:    dasclient.NewDasGraphHttpClient(),
		yfkHttpClient: yfkclient.NewYfkHttpClient(),
		redisClient:   redisClient,
	}
	return s
}

// TopoAnalysisService 获取图形服务拓扑分析HTTP客户端
func (s *Service) TopoAnalysisService() httpclient.TopoAnalysisService {
	return s.topoClient.TopoAnalysisService()
}

// FaultService 创建故障处理服务（对应Java FaultService），内部聚合遥控与基础功能能力
func (s *Service) FaultService() FaultService {
	return newFaultService(s.FaultYKService(), s.FaBasicFunction(), s.topoClient.TopoAnalysisService())
}

// SectionRecordService 创建断面记录服务
func (s *Service) SectionRecordService() SectionRecordService {
	svc, err := newSectionRecordService(s.store, s.yfkHttpClient, s.topoClient)
	if err != nil {
		log.Errorf("初始化 SectionRecordService 失败: %v ", err)
	}
	return svc
}

// OperationService 创建操作票服务
func (s *Service) OperationService() OperationService {
	return newOperationService(s.store.OperationRepository())
}

// FaultProcessRecordService 创建故障处理记录服务
func (s *Service) FaultProcessRecordService() FaultProcessRecordService {
	svc, err := newFaultProcessRecordService(
		s.FaultRecoveryStepService(),
		s.FaultProcessService(),
		s.FaultLineConfigService(),
		s.FaultSectionJudgeService(),
		s.FaultRecoveryRecordService(),
		s.FaLoadTransferService(),
		s.FaBasicFunction(),
		s.store.FaultRecoveryRecordRepository(),
		s.store.OperationRepository(),
		s.topoClient.TopoAnalysisService(),
	)
	if err != nil {
		log.Errorf("初始化 FaultProcessRecordService 失败:%v ", err)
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
		s.topoClient.TopoAnalysisService(),
		s.yfkHttpClient,
	)
}

// FeederAutomationService 创建馈线自动化服务
func (s *Service) FeederAutomationService() FeederAutomationService {
	svc, err := newFeederAutomationService(
		s.topoClient.TopoAnalysisService(),
		s.yfkHttpClient,
		s.store.FaultRecoveryRecordRepository(),
		s.store.FaultSimulationRecordRepository(),
		s.store.OperationRepository(),
		s.FaBasicFunction(),
	)
	if err != nil {
		log.Errorf("创建馈线自动化服务失败: %v", err)
		return nil
	}
	return svc
}

// FaultRecoveryRecordService 创建故障自愈记录服务
func (s *Service) FaultRecoveryRecordService() FaultRecoveryRecordService {
	return newFaultRecoveryRecordService(
		s.store.FaultRecoveryRecordRepository(),
		s.FaBasicFunction(),
	)
}

func (s *Service) FaultAreaColorService() FaultAreaColorService {
	svc, err := newFaultAreaColorService(
		s.FaultRecoveryRecordService(),
		s.FaultProcessRecordService(),
		s.store.FaultRecoveryRecordRepository(),
		s.store.OperationRepository(),
		s.topoClient.TopoAnalysisService(),
		s.FaBasicFunction(),
	)

	if err != nil {
		log.Errorf("初始化 FaultAreaColorService 失败: %v ", err)
	}
	return svc
}

// FaBasicFunction 创建故障基础功能工具类实例
func (s *Service) FaBasicFunction() *FaBasicFunction {
	return NewFaBasicFunction(
		s.OperationService(),
		s.yfkHttpClient,
		s.topoClient.TopoAnalysisService(),
	)
}

// FaultProcessService 创建故障处理过程服务
func (s *Service) FaultProcessService() FaultProcessService {
	return newFaultProcessService()
}

// FaultSectionJudgeService 创建故障区间判断服务
func (s *Service) FaultSectionJudgeService() FaultSectionJudgeService {
	return newFaultSectionJudgeService(
		s.FaBasicFunction(),
		s.topoClient.TopoAnalysisService(),
		s.yfkHttpClient,
		s.store.FaultRecoveryRecordRepository(),
		s.FaultProcessService(),
		mqttclient.Cli.Client,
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
		s.FaBasicFunction(),
	)

	if err != nil {
		log.Errorf("初始化 FaultRecoveryStepService 失败: %v ", err)
	}
	return svc
}

func (s *Service) FaultRecoveryProcessService() FaultRecoveryProcessService {
	svc, err := newFaultRecoveryProcessService(
		s.FaLoadTransferService(),
		s.FaultProcessRecordService(),
		s.FaultLineConfigService(),
		s.FaultProcessService(),
		s.FaultRecoveryRecordService(),
		s.FaultSectionJudgeService(),
		s.store.FaultRecoveryRecordRepository(),
		s.store.OperationRepository(),
		s.FaBasicFunction(),
	)

	if err != nil {
		log.Errorf("初始化 FaultRecoveryProcessService 失败: %v ", err)
	}
	return svc
}

func (s *Service) LoadStatisticsService() LoadStatisticsService {
	svc := newLoadStatisticsService(
		s.store.LoadStatisticsStatusRepository(),
		s.store.LoadStatisticsRepository(),
	)
	return svc

}

func (s *Service) FaLoadTransferService() FaLoadTransferService {
	svc, err := newFaLoadTransferService(
		s.FaultLineConfigService(),
		s.LoadStatisticsService(),
		s.store.FaultRecoveryRecordRepository(),
		s.store.OperationRepository(),
		s.store.TransferLinePriorityRepository(),
		s.topoClient.TopoAnalysisService(),
		s.yfkHttpClient,
	)
	if err != nil {
		log.Errorf("初始化 FaLoadTransferService 失败: %v ", err)
	}
	return svc

}

// FaultDirtyDataCleanService 创建故障脏数据清理服务
func (s *Service) FaultDirtyDataCleanService() FaultDirtyDataCleanService {
	svc, err := newFaultDirtyDataCleanService(
		s.store.FaultRecoveryRecordRepository(),
		s.store.OperationRepository(),
	)
	if err != nil {
		log.Errorf("初始化 FaultDirtyDataCleanService 失败: %v ", err)
	}
	return svc
}

// FaultDelayProcessService 创建故障模拟记录服务
func (s *Service) FaultDelayProcessService() FaultDelayProcessService {
	svc, err := newFaultDelayProcessService(
		s.FaultProcessRecordService(),
		s.store.OperationRepository(),
		s.topoClient.TopoAnalysisService(),
		s.yfkHttpClient,
	)
	if err != nil {
		log.Errorf("初始化 FaultDelayProcessService 失败: %v ", err)
	}
	return svc
}

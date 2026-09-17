// @File service.go
// @Description 定义服务层接口
// @Author  wuhanqin
// @Create  2023/2/11 18:15

package service

import (
	"git.utapp.cn/das-go/internal/das-graph-server/config"
	"git.utapp.cn/das-go/internal/das-graph-server/store"
	"git.utapp.cn/das-go/internal/das-graph-server/store/database"
	"git.utapp.cn/das-go/internal/das-graph-server/store/graphdatabase"
	"git.utapp.cn/das-go/internal/das-graph-server/store/mqttclient"
	"git.utapp.cn/das-go/internal/das-graph-server/store/rocketmqclient"
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/redis"
	"github.com/FalkorDB/falkordb-go/v2"
)

// 获取本地存储目录
// S1-3 整改：不再直接读 viper，改用 GraphConfig.LocalDirectory
// 保留函数以保持向后兼容（仍返回字符串），但内部走注入的 graphCfg
func getLocalDirectory() string {
	return defaultGraphCfg().LocalDirectory
}

// defaultGraphCfg 兜底配置（无 DI 上下文时使用，避免 panic）
func defaultGraphCfg() *config.GraphConfig {
	return config.LoadGraphConfig()
}

type Service struct {
	store    store.Factory
	mqClient *rocketmqclient.Client // 消息队列客户端
	graphdb  *falkordb.FalkorDB
	redisIns *redis.Redis
	// P1-5: 图核心业务配置注入（之前硬编码在 topo_toolbox.go 等处）
	graphCfg *config.GraphConfig
	// S1-2 整改：MQTT 发布器注入，消除对 mqttclient 全局函数的依赖
	publisher MqttPublisher
	// 需要的依赖可以继续添加
	// ...
}

func NewService() *Service {
	storeIns, _ := database.GetRDSFactory()
	mq, _ := rocketmqclient.GetClientIns(nil)
	redisIns, _ := redis.GetClient(nil)
	// S1-2 整改：从 mqttclient 包构造 Publisher 实例，注入容器
	mqttCli, _ := mqttclient.GetClientIns(nil, nil, nil, nil)
	return &Service{
		store:     storeIns,
		mqClient:  mq,
		graphdb:   graphdatabase.GetGraphDB(),
		redisIns:  redisIns,
		// S1-3 整改：从 LoadGraphConfig 加载，集中所有 viper 调用
		graphCfg: config.LoadGraphConfig(),
		// S1-2 整改：注入 publisher；若 MQTT 未启用则用 noop 兜底
		publisher: mqttPublisherOrNoop(mqttCli),
	}
}

// mqttPublisherOrNoop MQTT 不可用时降级为 noop，避免 panic
func mqttPublisherOrNoop(cli *mqttclient.Client) MqttPublisher {
	if cli == nil || cli.Client == nil {
		return noopPublisher{}
	}
	return cli
}

// noopPublisher 空实现，MQTT 不可用时的兜底
type noopPublisher struct{}

func (noopPublisher) SendMessage(topic string, payload interface{}) {
	// no-op
}

func (s *Service) TopoGraphService() TopoGraphService {
	return newTopoGraphService(s)
}

func (s *Service) GraphModelService() GraphModelService {
	return newGraphModelService(s.graphdb)
}

func (s *Service) FileDirectoryService() FileDirectoryService {
	return newFileDirectoryService(s.store, s.store.FileDirectoryRepository())
}

func (s *Service) TopoFileService() TopoFileService {
	return newTopoFileService(s)
}

func (s *Service) TopoAnalysisService() TopoAnalysisService {
	return newTopoAnalysisService(s)
}
func (s *Service) TopoToolbox() TopoToolbox {
	return newTopoToolbox(s)
}
func (s *Service) BalanceService() BalanceService {
	return newBalanceService(s)
}

func (s *Service) FaultRecoveryService() FaultRecoveryService {
	return NewFaultRecoveryService(s)
}

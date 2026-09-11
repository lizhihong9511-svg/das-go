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
	"git.utapp.cn/das-go/internal/das-graph-server/store/rocketmqclient"
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/redis"
	"github.com/FalkorDB/falkordb-go/v2"
	"github.com/spf13/viper"
)

// 获取本地存储目录
func getLocalDirectory() string {
	dir := viper.GetString("file-sync.local-directory")
	if dir == "" {
		dir = "/graphData"
	}
	return dir
}

type Service struct {
	store    store.Factory
	mqClient *rocketmqclient.Client // 消息队列客户端
	graphdb  *falkordb.FalkorDB
	redisIns *redis.Redis
	// P1-5: 图核心业务配置注入（之前硬编码在 topo_toolbox.go 等处）
	graphCfg *config.GraphConfig
	// 需要的依赖可以继续添加
	// ...
}

func NewService() *Service {
	storeIns, _ := database.GetRDSFactory()
	mq, _ := rocketmqclient.GetClientIns(nil)
	redisIns, _ := redis.GetClient(nil)
	return &Service{
		store:    storeIns,
		mqClient: mq,
		graphdb:  graphdatabase.GetGraphDB(),
		redisIns: redisIns,
		graphCfg: config.NewGraphConfig(),
	}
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

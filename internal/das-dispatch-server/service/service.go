// @File service.go
// @Description 定义服务层接口
// @Author  wuhanqin
// @Create  2023/2/11 18:15

package service

import (
	"git.utapp.cn/das-go/internal/das-dispatch-server/store"
	"git.utapp.cn/das-go/internal/das-dispatch-server/store/database"
	"git.utapp.cn/das-go/internal/das-dispatch-server/store/rocketmqclient"
)

type Service struct {
	store    store.Factory
	mqClient *rocketmqclient.Client // 消息队列客户端
	// 需要的依赖可以继续添加
	// ...
}

func NewService() *Service {
	storeIns, _ := database.GetRDSFactory(nil)
	mq, _ := rocketmqclient.GetClientIns(nil)
	return &Service{
		store:    storeIns,
		mqClient: mq,
	}
}

func (s *Service) TopoGraphService() TopoGraphService {
	return newTopoGraphService(s.store.TopoGraphRepository())
}

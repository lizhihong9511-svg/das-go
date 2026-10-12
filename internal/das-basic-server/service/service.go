// @File service.go
// @Description 定义服务层接口
// @Author  liuweihao
// @Create  2026/09/23

package service

import (
	"git.utapp.cn/das-go/internal/das-basic-server/store"
	"git.utapp.cn/das-go/internal/das-basic-server/store/database"
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/log"
)

type Service struct {
	historyOperateService HistoryOperateService
	yxLockService         YxLockService
	yxSetService          YxSetService
	ycSetService          YcSetService
	ykService             YkService
	newTagService         NewTagService
	store                 store.Factory
}

func NewService() *Service {
	storeIns, err := database.GetRDSFactory()
	if err != nil {
		log.Errorf("初始化数据库失败: %v", err)
	}
	s := &Service{
		store: storeIns,
	}
	return s
}

// HistoryOperateService 创建历史操作记录服务
func (s *Service) HistoryOperateService() HistoryOperateService {
	if s.historyOperateService == nil {
		s.historyOperateService = newHistoryOperateService(s.store.HistoryOperateRepository())
	}
	return s.historyOperateService
}

// YxLockService 创建遥信封锁解锁服务
func (s *Service) YxLockService() YxLockService {
	if s.yxLockService == nil {
		s.yxLockService = newYxLockService(s.store.HistoryOperateRepository())
	}
	return s.yxLockService
}

// YxSetService 创建遥信置位服务
func (s *Service) YxSetService() YxSetService {
	if s.yxSetService == nil {
		s.yxSetService = newYxSetService(s.store.HistoryOperateRepository())
	}
	return s.yxSetService
}

// YcSetService 创建遥测置数服务
func (s *Service) YcSetService() YcSetService {
	if s.ycSetService == nil {
		s.ycSetService = newYcSetService(s.store.HistoryOperateRepository())
	}
	return s.ycSetService
}

// YkService 创建遥控服务
func (s *Service) YkService() YkService {
	if s.ykService == nil {
		s.ykService = newYkService(s.store.HistoryOperateRepository())
	}
	return s.ykService
}

// NewTagService 创建挂牌服务
func (s *Service) NewTagService() NewTagService {
	if s.newTagService == nil {
		s.newTagService = newNewTagService(s.store.HistoryOperateRepository(), s.store.DeviceHangTagRepository())
	}
	return s.newTagService
}

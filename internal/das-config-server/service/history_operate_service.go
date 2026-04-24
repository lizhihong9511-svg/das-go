package service

import (
	"git.utapp.cn/das-go/internal/das-config-server/model/das-yfk/t_history_operate"
	"git.utapp.cn/das-go/internal/das-config-server/service/srv_interface"
	"git.utapp.cn/das-go/internal/das-config-server/store"
	"github.com/gin-gonic/gin"
)

type historyOperateService struct {
	repository store.HistoryOperateRepository
}

func NewHistoryOperateService(srv srv_interface.Service) srv_interface.HistoryOperateService {
	return &historyOperateService{
		repository: srv.Store().HistoryOperateRepository(),
	}
}

// GetById 根据ID获取遥控历史记录
func (s *historyOperateService) GetById(c *gin.Context, id int64) (*t_history_operate.THistoryOperate, error) {
	return s.repository.GetById(c, id)
}

// SaveOrUpdate 保存或更新遥控历史记录
func (s *historyOperateService) SaveOrUpdate(c *gin.Context, historyOperate *t_history_operate.THistoryOperate) (bool, error) {
	return s.repository.SaveOrUpdate(c, historyOperate)
}

// SaveBatch 批量保存遥控历史记录
func (s *historyOperateService) SaveBatch(c *gin.Context, historyOperates []*t_history_operate.THistoryOperate) (bool, error) {
	return s.repository.SaveBatch(c, historyOperates)
}

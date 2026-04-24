package service

import (
	"git.utapp.cn/das-go/internal/das-config-server/model/das-yfk/t_message_history"
	"git.utapp.cn/das-go/internal/das-config-server/service/srv_interface"
	"git.utapp.cn/das-go/internal/das-config-server/store"
	"github.com/gin-gonic/gin"
)

type messageHistoryService struct {
	repository store.MessageHistoryRepository
}

func NewMessageHistoryService(srv srv_interface.Service) srv_interface.MessageHistoryService {
	return &messageHistoryService{
		repository: srv.Store().MessageHistoryRepository(),
	}
}

// GetById 根据ID获取消息历史
func (s *messageHistoryService) GetById(c *gin.Context, id string) (*t_message_history.TMessageHistory, error) {
	return s.repository.GetById(c, id)
}

// SaveOrUpdate 保存或更新消息历史
func (s *messageHistoryService) SaveOrUpdate(c *gin.Context, messageHistory *t_message_history.TMessageHistory) (bool, error) {
	return s.repository.SaveOrUpdate(c, messageHistory)
}

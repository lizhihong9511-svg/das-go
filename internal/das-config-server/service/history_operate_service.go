package service

import (
	"context"

	"git.utapp.cn/das-go/internal/das-config-server/api/history"
	"git.utapp.cn/das-go/internal/das-config-server/model/das-yfk/t_history_operate"
	"git.utapp.cn/das-go/internal/das-config-server/service/srv_interface"
	"git.utapp.cn/das-go/internal/das-config-server/store"
	"github.com/gin-gonic/gin"
)

type historyOperateService struct {
	repo store.HistoryOperateRepository
}

func NewHistoryOperateService(srv srv_interface.Service) srv_interface.HistoryOperateService {
	return &historyOperateService{
		repo: srv.Store().HistoryOperateRepository(),
	}
}

// GetByCondition 根据条件查询历史操作记录（Controller 使用）
func (s *historyOperateService) GetByCondition(ctx *gin.Context, req *history.OperationReqDTO) ([]*t_history_operate.THistoryOperate, error) {
	return s.repo.GetByCondition(ctx, req)
}

// DeleteByTimeRange 根据时间范围删除历史操作记录（定时任务使用）
func (s *historyOperateService) DeleteByTimeRange(ctx context.Context, beginTime, endTime int64) (int64, error) {
	return s.repo.DeleteByTimeRange(ctx, beginTime, endTime)
}

// CountByTimeRange 根据时间范围统计历史操作记录数量（定时任务使用）
func (s *historyOperateService) CountByTimeRange(ctx context.Context, beginTime, endTime int64) (int64, error) {
	return s.repo.CountByTimeRange(ctx, beginTime, endTime)
}

// GetById 根据ID获取遥控历史记录
func (s *historyOperateService) GetById(c *gin.Context, id int64) (*t_history_operate.THistoryOperate, error) {
	return s.repo.GetById(c, id)
}

// SaveOrUpdate 保存或更新遥控历史记录
func (s *historyOperateService) SaveOrUpdate(c *gin.Context, historyOperate *t_history_operate.THistoryOperate) (bool, error) {
	return s.repo.SaveOrUpdate(c, historyOperate)
}

// SaveBatch 批量保存遥控历史记录
func (s *historyOperateService) SaveBatch(c *gin.Context, historyOperates []*t_history_operate.THistoryOperate) (bool, error) {
	return s.repo.SaveBatch(c, historyOperates)
}

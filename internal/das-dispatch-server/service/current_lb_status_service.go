package service

import (
	"context"
	"git.utapp.cn/das-go/internal/das-dispatch-server/api"
	"git.utapp.cn/das-go/internal/das-dispatch-server/enums"
	"git.utapp.cn/das-go/internal/das-dispatch-server/store"
)

// CurrentLbStatusService 当前平衡状态服务接口
type CurrentLbStatusService interface {
	// GetByID 根据ID查询
	GetByID(ctx context.Context, id string) (*api.CurrentLbStatus, error)

	// GetByFeederIDAndType 根据馈线ID和类型查询
	GetByFeederIDAndType(ctx context.Context, feederID string, identifyType enums.IdentifyTypeEnum) (*api.CurrentLbStatus, error)

	// Save 保存
	Save(ctx context.Context, status *api.CurrentLbStatus) error

	// SaveOrUpdate 保存或更新
	SaveOrUpdate(ctx context.Context, status *api.CurrentLbStatus) error

	// DeleteByID 根据ID删除
	DeleteByID(ctx context.Context, id string) error

	// ListByFeederID 根据馈线ID查询列表
	ListByFeederID(ctx context.Context, feederID string) ([]*api.CurrentLbStatus, error)

	// SaveOrUpdateCommon 通用保存或更新
	// response 应为 *api.CalculateResponse 类型
	SaveOrUpdateCommon(ctx context.Context, currentValue float64, feederID string, response *api.CalculateResponse) error
}

// currentLbStatusService 当前平衡状态服务实现
type currentLbStatusService struct {
	repo store.CurrentLbStatusRepository
}

// NewCurrentLbStatusService 创建当前平衡状态服务实例
func NewCurrentLbStatusService(repo store.CurrentLbStatusRepository) CurrentLbStatusService {
	return &currentLbStatusService{
		repo: repo,
	}
}

// GetByID 根据ID查询
func (s *currentLbStatusService) GetByID(ctx context.Context, id string) (*api.CurrentLbStatus, error) {
	return s.repo.GetByID(ctx, id)
}

// GetByFeederIDAndType 根据馈线ID和类型查询
func (s *currentLbStatusService) GetByFeederIDAndType(ctx context.Context, feederID string, identifyType enums.IdentifyTypeEnum) (*api.CurrentLbStatus, error) {
	return s.repo.GetByFeederIDAndType(ctx, feederID, identifyType)
}

// Save 保存
func (s *currentLbStatusService) Save(ctx context.Context, status *api.CurrentLbStatus) error {
	return s.repo.Save(ctx, status)
}

// SaveOrUpdate 保存或更新
func (s *currentLbStatusService) SaveOrUpdate(ctx context.Context, status *api.CurrentLbStatus) error {
	return s.repo.SaveOrUpdate(ctx, status)
}

// DeleteByID 根据ID删除
func (s *currentLbStatusService) DeleteByID(ctx context.Context, id string) error {
	return s.repo.DeleteByID(ctx, id)
}

// ListByFeederID 根据馈线ID查询列表
func (s *currentLbStatusService) ListByFeederID(ctx context.Context, feederID string) ([]*api.CurrentLbStatus, error) {
	return s.repo.ListByFeederID(ctx, feederID)
}

// SaveOrUpdateCommon 通用保存或更新
// response 应为 *api.CalculateResponse 类型
func (s *currentLbStatusService) SaveOrUpdateCommon(ctx context.Context, currentValue float64, feederID string, response *api.CalculateResponse) error {
	return s.repo.SaveOrUpdateCommon(ctx, currentValue, feederID, response)
}

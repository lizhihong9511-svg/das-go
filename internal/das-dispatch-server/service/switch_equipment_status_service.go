package service

import (
	"context"
	"git.utapp.cn/das-go/internal/das-dispatch-server/api"
	"git.utapp.cn/das-go/internal/das-dispatch-server/store"
)

// SwitchEquipmentStatusService 开关设备状态服务接口
type SwitchEquipmentStatusService interface {
	// GetByID 根据ID查询
	GetByID(ctx context.Context, id string) (*api.SwitchEquipmentStatus, error)

	// GetByManageId 根据管理ID查询
	GetByManageId(ctx context.Context, manageId string) ([]*api.SwitchEquipmentStatus, error)

	// Save 保存
	Save(ctx context.Context, status *api.SwitchEquipmentStatus) error

	// SaveOrUpdateBatch 批量保存
	SaveOrUpdateBatch(ctx context.Context, statuses []*api.SwitchEquipmentStatus) error

	// Update 更新
	Update(ctx context.Context, status *api.SwitchEquipmentStatus) error

	// DeleteByID 根据ID删除
	DeleteByID(ctx context.Context, id string) error

	// DeleteByManageId 根据管理ID删除
	DeleteByManageId(ctx context.Context, manageId string) error

	// List 查询列表
	List(ctx context.Context, conditions map[string]interface{}) ([]*api.SwitchEquipmentStatus, error)

	// RemoveByManageId 根据管理ID删除（别名，与Java代码保持一致）
	RemoveByManageId(ctx context.Context, manageId string) error

	// PageLineBalanceLog 分页查询馈线主动平衡日志
	PageLineBalanceLog(ctx context.Context, query *api.LineBalanceLogQuery) (*api.LineBalanceLogPageResult, error)

	// GetSwitchEquipmentStatus 获取开关设备状态列表
	GetSwitchEquipmentStatus(ctx context.Context, query *api.SwitchEquipmentStatusQueryVO) ([]*api.SwitchEquipmentStatus, error)
}

// switchEquipmentStatusService 开关设备状态服务实现
type switchEquipmentStatusService struct {
	repo               store.SwitchEquipmentStatusRepository
	lineBalanceLogRepo store.LineBalanceLogRepository
	balanceManagerRepo store.BalanceManagerRepository
}

// NewSwitchEquipmentStatusService 创建开关设备状态服务实例
func NewSwitchEquipmentStatusService(repo store.SwitchEquipmentStatusRepository, lineBalanceLogRepo store.LineBalanceLogRepository, balanceManagerRepo store.BalanceManagerRepository) SwitchEquipmentStatusService {
	return &switchEquipmentStatusService{
		repo:               repo,
		lineBalanceLogRepo: lineBalanceLogRepo,
		balanceManagerRepo: balanceManagerRepo,
	}
}

// GetByID 根据ID查询
func (s *switchEquipmentStatusService) GetByID(ctx context.Context, id string) (*api.SwitchEquipmentStatus, error) {
	return s.repo.GetByID(ctx, id)
}

// GetByManageId 根据管理ID查询
func (s *switchEquipmentStatusService) GetByManageId(ctx context.Context, manageId string) ([]*api.SwitchEquipmentStatus, error) {
	return s.repo.GetByManageId(ctx, manageId)
}

// Save 保存
func (s *switchEquipmentStatusService) Save(ctx context.Context, status *api.SwitchEquipmentStatus) error {
	return s.repo.Save(ctx, status)
}

// SaveOrUpdateBatch 批量保存
func (s *switchEquipmentStatusService) SaveOrUpdateBatch(ctx context.Context, statuses []*api.SwitchEquipmentStatus) error {
	return s.repo.SaveOrUpdateBatch(ctx, statuses)
}

// Update 更新
func (s *switchEquipmentStatusService) Update(ctx context.Context, status *api.SwitchEquipmentStatus) error {
	return s.repo.Update(ctx, status)
}

// DeleteByID 根据ID删除
func (s *switchEquipmentStatusService) DeleteByID(ctx context.Context, id string) error {
	return s.repo.DeleteByID(ctx, id)
}

// DeleteByManageId 根据管理ID删除
func (s *switchEquipmentStatusService) DeleteByManageId(ctx context.Context, manageId string) error {
	return s.repo.DeleteByManageId(ctx, manageId)
}

// List 查询列表
func (s *switchEquipmentStatusService) List(ctx context.Context, conditions map[string]interface{}) ([]*api.SwitchEquipmentStatus, error) {
	return s.repo.List(ctx, conditions)
}

// RemoveByManageId 根据管理ID删除（与Java代码保持一致的方法名）
func (s *switchEquipmentStatusService) RemoveByManageId(ctx context.Context, manageId string) error {
	return s.repo.DeleteByManageId(ctx, manageId)
}

// PageLineBalanceLog 分页查询馈线主动平衡日志
func (s *switchEquipmentStatusService) PageLineBalanceLog(ctx context.Context, query *api.LineBalanceLogQuery) (*api.LineBalanceLogPageResult, error) {
	managers, total, err := s.lineBalanceLogRepo.PageLineBalanceLog(ctx, query)
	if err != nil {
		return nil, err
	}

	// 构建分页结果
	res := &api.LineBalanceLogPageResult{
		PageSize:  query.PageSize,
		Total:     total,
		PageIndex: query.PageIndex,
	}

	// 计算总页数
	if total > 0 {
		res.PageCount = int((total + int64(query.PageSize) - 1) / int64(query.PageSize))
	}

	// 如果没有记录，直接返回
	if len(managers) == 0 {
		res.Rows = make([]*api.LineBalanceLog, 0)
		return res, nil
	}

	// 将 BalanceManager 转换为 LineBalanceLog
	logs := make([]*api.LineBalanceLog, 0, len(managers))
	for _, manager := range managers {
		log := &api.LineBalanceLog{
			ManageId:                 manager.ID,
			CreateTime:               manager.CreateTime,
			BalanceDispatchType:      manager.BalanceDispatchType,
			SumCalculateBalanceValue: manager.SumCalculateBalanceValue,
		}
		logs = append(logs, log)
	}

	res.Rows = logs
	return res, nil
}

// GetSwitchEquipmentStatus 获取开关设备状态列表
func (s *switchEquipmentStatusService) GetSwitchEquipmentStatus(ctx context.Context, query *api.SwitchEquipmentStatusQueryVO) ([]*api.SwitchEquipmentStatus, error) {
	manageId := query.ManageId
	if manageId == "" {
		// manageId为空说明是平衡或者是历史数据，直接返回空列表
		return make([]*api.SwitchEquipmentStatus, 0), nil
	}

	manager, err := s.balanceManagerRepo.GetByID(ctx, manageId)
	if err != nil {
		return nil, err
	}
	if manager == nil {
		return make([]*api.SwitchEquipmentStatus, 0), nil
	}

	return s.repo.ListByConditions(ctx, query)
}

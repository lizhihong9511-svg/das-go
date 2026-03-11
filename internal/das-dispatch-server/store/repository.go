package store

import (
	"context"
	"git.utapp.cn/das-go/internal/das-dispatch-server/api"
	"git.utapp.cn/das-go/internal/das-dispatch-server/enums"
)

//定义Repository 接口, BalanceConfigRepository 等接口，规定表操作的方法

// BalanceConfigRepository 主动平衡配置表
type BalanceConfigRepository interface {
	FindByAreaId(ctx context.Context, areaId string) ([]*api.BalanceConfig, error)
	SaveConfig(ctx context.Context, config []*api.BalanceConfig) error
	// GetBalanceConfig 根据区域ID和运行状态查询配置
	GetBalanceConfig(ctx context.Context, areaId string, runStatus string) ([]*api.BalanceConfig, error)
	// ListByAreaIdAndType 根据区域ID、区域类型和运行状态查询配置（用于台区平衡）
	ListByAreaIdAndType(ctx context.Context, areaId string, areaType enums.AreaTypeEnum, runStatus enums.StatusTypeEnum) ([]*api.BalanceConfig, error)
	// ListByRunStatus 根据运行状态查询所有配置（用于定时任务）
	ListByRunStatus(ctx context.Context, runStatus enums.StatusTypeEnum) ([]*api.BalanceConfig, error)
}

// BalanceControlLogRepository 主动平衡控制记录表
type BalanceControlLogRepository interface {
	// GetByAreaId 根据区域ID和控制类型查询控制记录
	// assessType: ACTIVE-有功控制, REACTIVE-无功控制
	GetByAreaId(ctx context.Context, areaId string, assessType enums.AssessTypeEnum) ([]*api.BalanceControlLog, error)
}

// BalanceInputRepository 控制设定输入表
type BalanceInputRepository interface {
	// FindByAreaId 根据区域ID查询输入记录
	FindByAreaId(ctx context.Context, areaId string) ([]*api.BalanceInput, error)
	// Save 保存输入记录
	Save(ctx context.Context, input *api.BalanceInput) error
	// GetLatestBalanceInput 查询最新的输入记录
	GetLatestBalanceInput(ctx context.Context, areaId string, identifier string) (*api.BalanceInput, error)
	// ListByControlManageId 根据控制管理ID查询输入记录（用于台区平衡）
	ListByControlManageId(ctx context.Context, controlManageId string) ([]*api.BalanceInput, error)
	// BatchSave 批量保存输入记录（用于台区平衡）
	BatchSave(ctx context.Context, inputs []*api.BalanceInput) error
}

// BalanceOutputRepository 控制设定输出表
type BalanceOutputRepository interface {
	// FindByAreaId 根据区域ID查询输出记录
	FindByAreaId(ctx context.Context, areaId string) ([]*api.BalanceOutput, error)
	// Save 保存输出记录
	Save(ctx context.Context, output *api.BalanceOutput) error
	// GetBalanceOutputs 根据区域ID和控制管理ID查询输出记录
	GetBalanceOutputs(ctx context.Context, areaId string, controlManageId string) ([]*api.BalanceOutput, error)
	// ListByControlManageId 根据控制管理ID查询输出记录（用于台区平衡）
	ListByControlManageId(ctx context.Context, controlManageId string) ([]*api.BalanceOutput, error)
	// BatchSave 批量保存输出记录（用于台区平衡）
	BatchSave(ctx context.Context, outputs []*api.BalanceOutput) error
}

// BalanceManagerRepository 平衡管理 Repository 接口
type BalanceManagerRepository interface {
	// GetByID 根据ID查询
	GetByID(ctx context.Context, id string) (*api.BalanceManager, error)

	// GetByFeederID 根据馈线ID查询
	GetByFeederID(ctx context.Context, feederID string) ([]*api.BalanceManager, error)

	// Save 保存
	Save(ctx context.Context, entity *api.BalanceManager) error

	// Update 更新
	Update(ctx context.Context, entity *api.BalanceManager) error

	// Delete 删除
	Delete(ctx context.Context, id string) error

	// List 查询列表
	List(ctx context.Context, conditions map[string]interface{}) ([]*api.BalanceManager, error)

	// QueryLastManager 查询最新的管理记录（用于台区平衡）
	QueryLastManager(ctx context.Context, areaID string) (*api.BalanceManager, error)

	// SaveBalanceManager 保存平衡管理记录（用于台区平衡）
	SaveBalanceManager(ctx context.Context, entity *api.BalanceManager) error

	// UpdateBalanceManager 更新平衡管理记录（用于台区平衡）
	UpdateBalanceManager(ctx context.Context, entity *api.BalanceManager) error

	// ClearBalanceManager 清除平衡管理记录（用于台区平衡）
	ClearBalanceManager(ctx context.Context, id string) error
}

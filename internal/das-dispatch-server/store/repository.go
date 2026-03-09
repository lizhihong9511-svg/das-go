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
}

// BalanceOutputRepository 控制设定输出表
type BalanceOutputRepository interface {
	// FindByAreaId 根据区域ID查询输出记录
	FindByAreaId(ctx context.Context, areaId string) ([]*api.BalanceOutput, error)
	// Save 保存输出记录
	Save(ctx context.Context, output *api.BalanceOutput) error
	// GetBalanceOutputs 根据区域ID和控制管理ID查询输出记录
	GetBalanceOutputs(ctx context.Context, areaId string, controlManageId string) ([]*api.BalanceOutput, error)
}

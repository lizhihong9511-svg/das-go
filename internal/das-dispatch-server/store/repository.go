package store

import (
	"context"
	"git.utapp.cn/das-go/internal/das-dispatch-server/api"
	"git.utapp.cn/das-go/internal/das-dispatch-server/enums"
	"time"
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
	// ListRunLineIds 查询所有运行状态的线路ID列表
	ListRunLineIds(ctx context.Context) ([]string, error)
}

// BalanceControlLogRepository 主动平衡控制记录表
type BalanceControlLogRepository interface {
	// GetByID 根据ID查询控制记录
	GetByID(ctx context.Context, id string) (*api.BalanceControlLog, error)

	// GetByAreaId 根据区域ID和控制类型查询控制记录
	// assessType: ACTIVE-有功控制, REACTIVE-无功控制
	GetByAreaId(ctx context.Context, areaIds []string, assessType enums.AssessTypeEnum) ([]*api.BalanceControlLog, error)

	// ListByManagerIds 根据管理ID集合查询控制记录
	ListByManagerIds(ctx context.Context, managerIds []string) ([]*api.BalanceControlLog, error)

	// ListByFeederIdAndManageId 根据馈线ID和管理ID查询控制记录
	ListByFeederIdAndManageId(ctx context.Context, feederId string, manageId string) ([]*api.BalanceControlLog, error)

	// SaveOrUpdateBatch 批量保存或更新控制记录
	SaveOrUpdateBatch(ctx context.Context, logs []*api.BalanceControlLog) error

	// UpdateControlStatus 更新控制状态（立即判超时版本，等价于 deadline=now 的 SyncControlResult）
	UpdateControlStatus(ctx context.Context, logId string) error

	// SyncControlResult 同步一次数采回执
	// 取到结果：按 result 落 SUCCESS/FAIL/TIME_OUT 并写 ReceiveTime、Reason；
	// 未取到结果且未到 deadline：返回 settled=false，不落库，由调用方稍后重试（避免把"尚未回执"误判为超时）；
	// 未取到结果且已过 deadline：落 TIME_OUT 并写明原因，返回 settled=true。
	// settled=true 表示该记录已进入终态，调用方可以继续做管理器状态聚合
	SyncControlResult(ctx context.Context, logId string, deadline time.Time) (settled bool, err error)

	// UpdateById 根据ID更新控制记录
	UpdateById(ctx context.Context, log *api.BalanceControlLog) error

	// UpdateControlSample 回写一次遥测采样结果
	// value 为 nil 表示本次未采到有效值（遥测未刷新/无数据），此时只更新采样时间与状态，保留原有控制值
	// 必要性：采样与回执检测并发进行，只更新采样相关的列，避免整行 Save 覆盖对方刚写入的状态
	UpdateControlSample(ctx context.Context, logId string, value *float32, sampleTime time.Time, status string) error

	// DeleteByManageIds 根据管理ID集合删除控制记录
	DeleteByManageIds(ctx context.Context, manageIds []string) error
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
	// SaveOrUpdateBatch 批量保存或更新输入记录
	SaveOrUpdateBatch(ctx context.Context, inputs []*api.BalanceInput) error

	// DeleteByManageIds 根据管理ID集合删除输入记录
	DeleteByManageIds(ctx context.Context, manageIds []string) error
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
	// SaveOrUpdateBatch 批量保存或更新输出记录
	SaveOrUpdateBatch(ctx context.Context, outputs []*api.BalanceOutput) error

	// DeleteByManageIds 根据管理ID集合删除输出记录
	DeleteByManageIds(ctx context.Context, manageIds []string) error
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

	// ListLastNotBalance 查询最近不平衡的管理记录
	// 根据馈线ID查询状态为未平衡且处理状态为已完成或进行中的记录
	ListLastNotBalance(ctx context.Context, lineId string, startTime time.Time) ([]*api.BalanceManager, error)
}

// SwitchEquipmentStatusRepository 开关设备状态 Repository 接口
type SwitchEquipmentStatusRepository interface {
	// GetByID 根据ID查询
	GetByID(ctx context.Context, id string) (*api.SwitchEquipmentStatus, error)

	// GetByManageId 根据管理ID查询
	GetByManageId(ctx context.Context, manageId string) ([]*api.SwitchEquipmentStatus, error)

	// Save 保存
	Save(ctx context.Context, status *api.SwitchEquipmentStatus) error

	// SaveOrUpdateBatch 批量保存或更新
	SaveOrUpdateBatch(ctx context.Context, statuses []*api.SwitchEquipmentStatus) error

	// Update 更新
	Update(ctx context.Context, status *api.SwitchEquipmentStatus) error

	// DeleteByID 根据ID删除
	DeleteByID(ctx context.Context, id string) error

	// DeleteByManageId 根据管理ID删除
	DeleteByManageId(ctx context.Context, manageId string) error

	// List 查询列表
	List(ctx context.Context, conditions map[string]interface{}) ([]*api.SwitchEquipmentStatus, error)

	// ListByConditions 根据条件查询列表（支持更多查询条件）
	ListByConditions(ctx context.Context, query *api.SwitchEquipmentStatusQueryVO) ([]*api.SwitchEquipmentStatus, error)
}

// CurrentLbStatusRepository 当前平衡状态 Repository 接口
type CurrentLbStatusRepository interface {
	// GetByID 根据ID查询
	GetByID(ctx context.Context, id string) (*api.CurrentLbStatus, error)

	// GetByFeederIDAndType 根据馈线ID和类型查询
	GetByFeederIDAndType(ctx context.Context, feederID string, identifyType enums.IdentifyTypeEnum) (*api.CurrentLbStatus, error)

	// Save 保存（插入或更新）
	Save(ctx context.Context, status *api.CurrentLbStatus) error

	// SaveOrUpdate 保存或更新
	SaveOrUpdate(ctx context.Context, status *api.CurrentLbStatus) error

	// DeleteByID 根据ID删除
	DeleteByID(ctx context.Context, id string) error

	// ListByFeederID 根据馈线ID查询列表
	ListByFeederID(ctx context.Context, feederID string) ([]*api.CurrentLbStatus, error)

	// SaveOrUpdateCommon 通用保存或更新
	SaveOrUpdateCommon(ctx context.Context, currentValue float64, feederID string, response *api.CalculateResponse) error
}

// DeductionDataRepository 推演数据 Repository 接口
type DeductionDataRepository interface {
	// SelectLatestDataByEquipmentIds 根据设备ID列表查询最新实时数据
	SelectLatestDataByEquipmentIds(ctx context.Context, equipmentIds []string) ([]*api.DeductionData, error)
}

// SimulationLogRepository 仿真日志 Repository 接口
type SimulationLogRepository interface {
	// SaveBatch 批量保存仿真日志
	SaveBatch(ctx context.Context, logs []*api.SimulationLog) error

	// GetByFeederIdAndMockId 根据馈线ID和模拟ID查询仿真日志列表
	GetByFeederIdAndMockId(ctx context.Context, feederId string, mockId string) ([]*api.SimulationLog, error)

	// QuerySimulationLogPage 分页查询仿真日志
	QuerySimulationLogPage(ctx context.Context, pageIndex int, pageSize int, feederId string, mockId string, simulateTime string, equipmentName string, mockType enums.MockTypeEnum) ([]*api.SimulationLog, int64, error)

	// QuerySimulationAssessPage 分页查询仿真评估
	QuerySimulationAssessPage(ctx context.Context, pageIndex int, pageSize int, feederId string, mockId string, simulateTime string, equipmentName string, mockType enums.MockTypeEnum) ([]*api.SimulationLog, int64, error)

	// QueryStatisticsLog 查询统计日志列表（用于Service层统计）
	QueryStatisticsLog(ctx context.Context, feederId string, mockId string, simulateTime string, mockType enums.MockTypeEnum) ([]*api.SimulationLog, error)

	// GetLastLog 查询指定馈线的最新仿真日志
	GetLastLog(ctx context.Context, feederId string) (*api.SimulationLog, error)

	// GetSimulationLogList 根据条件查询仿真日志列表
	GetSimulationLogList(ctx context.Context, feederId string, simulateTime string, mockType enums.MockTypeEnum) ([]*api.SimulationLog, error)
}

// FeederImpedanceRepository 馈线阻抗 Repository 接口
type FeederImpedanceRepository interface {
	// SelectAll 查询所有馈线阻抗
	SelectAll(ctx context.Context) ([]*api.FeederImpedance, error)

	// FindByFeederType 根据馈线型号查询阻抗信息
	FindByFeederType(ctx context.Context, feederType string) (*api.FeederImpedance, error)
}

// LineBalanceLogRepository 馈线主动平衡日志 Repository 接口
type LineBalanceLogRepository interface {
	// PageLineBalanceLog 分页查询馈线主动平衡日志（从BalanceManager表查询）
	PageLineBalanceLog(ctx context.Context, query *api.LineBalanceLogQuery) ([]*api.BalanceManager, int64, error)
}

// CourtsPvLimitRepository 台区光伏限功率状态 Repository 接口
// 必要性：光伏只能按百分比限功率，且限功率是跨轮次黏性状态，需要持久化才能在调控结束后恢复
type CourtsPvLimitRepository interface {
	// GetByCourtsID 根据台区id查询光伏限功率状态
	GetByCourtsID(ctx context.Context, courtsId string) (*api.CourtsPvLimit, error)

	// Save 保存光伏限功率状态（不存在则新增，存在则更新）
	Save(ctx context.Context, limit *api.CourtsPvLimit) error

	// ListLimited 查询所有处于限功率状态的记录（用于超时兜底恢复）
	ListLimited(ctx context.Context) ([]*api.CourtsPvLimit, error)
}

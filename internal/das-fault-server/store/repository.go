package store

import (
	"context"
	"time"

	"git.utapp.cn/das-go/internal/das-fault-server/api"
	"git.utapp.cn/das-go/internal/das-fault-server/enums"
	"gorm.io/gorm"
)

//定义Repository 接口, OperationRepository 等接口，规定表操作的方法

type FaultRepository struct {
	OperationRepository             OperationRepository
	FaultRecoveryRecordRepository   FaultRecoveryRecordRepository
	FaultSimulationRecordRepository FaultSimulationRecordRepository
	BaseEquipmentRepository         BaseEquipmentRepository
	FaultConfigRepository           FaultConfigRepository
	LoadStatisticsStatusRepository  LoadStatisticsStatusRepository
	LoadStatisticsRepository        LoadStatisticsRepository
	TransferLinePriorityRepository  TransferLinePriorityRepository
}

// OperationRepository  操作票表
type OperationRepository interface {
	GetOperationListByFaultId(ctx context.Context, faultId string) ([]*api.Operation, error)
	UpdateOperationList(ctx context.Context, operations []*api.Operation) error
	GetMaxOperationVersion(ctx context.Context, faultId string, processType enums.ProcessTypeEnum) (int, error)
	Save(ctx context.Context, operation *api.Operation) error
	SaveBatch(ctx context.Context, operations []*api.Operation) error
	DeleteUnexecutedRecoveryOperations(ctx context.Context, faultId string) error
	DeleteOperationByIds(ctx context.Context, operationIds []string) error
	SaveFaultOperation(ctx context.Context, faultId string, deviceId string,
		devName string, actionTime time.Time, operateContent enums.OperateContentEnum, processType enums.ProcessTypeEnum) error
	// GetByOperationID 根据操作项ID查询操作票
	GetByOperationID(ctx context.Context, operationId string) (*api.Operation, error)
}

type FaultRecoveryRecordRepository interface {
	GetFaultRecoveryRecordByFaultId(ctx context.Context, faultId string) (*api.FaultRecoveryRecord, error)
	// Page 分页查询故障自愈记录
	Page(ctx context.Context, pageIndex, pageSize int, conds ...func(*gorm.DB) *gorm.DB) ([]*api.FaultRecoveryRecord, int64, error)
	// ListExecuting 查询执行中的自愈记录（自动模式+真实故障+指定区域）
	ListExecuting(ctx context.Context, region string) ([]*api.FaultRecoveryRecord, error)
	ListExecutingRecords(ctx context.Context) ([]*api.FaultRecoveryRecord, error)
	UpdateExecutingRecordByFeederId(ctx context.Context, feederId string) error
	// UpdateFaultAreaDesc 更新故障区域描述
	UpdateFaultAreaDesc(ctx context.Context, faultId, faultAreaDesc, updateBy string) error
	// Update 更新故障自愈记录
	Update(ctx context.Context, record *api.FaultRecoveryRecord) error
	CreateFaultRecoveryRecord(ctx context.Context, faultRecoveryRecord *api.FaultRecoveryRecord) error
}

type FaultSimulationRecordRepository interface {
	ListByGraphId(ctx context.Context, graphId string) ([]*api.FaultSimulationRecord, error)
	SaveBatch(ctx context.Context, records []*api.FaultSimulationRecord) error
	// GetByFaultId 根据故障ID查询故障模拟记录
	GetByFaultId(ctx context.Context, faultId string) (*api.FaultSimulationRecord, error)
	// Update 更新故障模拟记录
	Update(ctx context.Context, record *api.FaultSimulationRecord) error
}

// BaseEquipmentRepository 基础设备查询
type BaseEquipmentRepository interface {
	GetById(ctx context.Context, mrid string) (*api.BaseEquipment, error)
}

// FaultConfigRepository 故障线路配置表
type FaultConfigRepository interface {
	// Save 保存配置
	Save(ctx context.Context, cfg *api.FaultConfig) error
	// Update 更新配置
	Update(ctx context.Context, cfg *api.FaultConfig) error
	// GetByID 根据主键id获取配置
	GetByID(ctx context.Context, id string) (*api.FaultConfig, error)
	// GetByLineID 根据线路id获取配置
	GetByLineID(ctx context.Context, lineID string) (*api.FaultConfig, error)
	// GetByLineName 根据线路名称获取配置
	GetByLineName(ctx context.Context, lineName string) (*api.FaultConfig, error)
	// CountByLineID 根据线路id统计已存在的配置数量
	CountByLineID(ctx context.Context, lineID string) (int64, error)
	// Page 分页查询配置列表
	Page(ctx context.Context, pageIndex, pageSize int, conds ...func(*gorm.DB) *gorm.DB) ([]*api.FaultConfig, int64, error)
	// ListLineIDs 获取所有已配置线路id列表
	ListLineIDs(ctx context.Context) ([]string, error)
	// Delete 逻辑删除配置
	Delete(ctx context.Context, id string) error
	UpdateByLineId(ctx context.Context, id string, updates map[string]interface{}) error
}

type LoadStatisticsStatusRepository interface {
	SelectLatestCompletedDataTime() (time.Time, error)
	SelectByDataTimeRange(startTime, endTime time.Time) (*api.LoadStatisticsStatus, error)
	SelectLastCompletedRecord() (*api.LoadStatisticsStatus, error)
}

type LoadStatisticsRepository interface {
	SelectLatestValuesByEquipmentMridsAndTime(equipmentMrids []string, currentTime string) ([]*api.LoadStatistics, error)
}

type TransferLinePriorityRepository interface {
	List() ([]*api.TransferLinePriority, error)
}

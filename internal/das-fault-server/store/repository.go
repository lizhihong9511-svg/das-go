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
	// ListDistinctFaultIds 查询操作票表中所有去重的故障ID（用于脏数据比对）
	ListDistinctFaultIds(ctx context.Context) ([]string, error)
	// DeleteByFaultIds 按故障ID批量删除操作票，返回删除行数
	DeleteByFaultIds(ctx context.Context, faultIds []string) (int64, error)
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
	// ListAllFaultIds 查询故障记录表中全部故障ID（脏数据清理的有效基准集合）
	ListAllFaultIds(ctx context.Context) ([]string, error)
}

type FaultSimulationRecordRepository interface {
	ListByGraphId(ctx context.Context, graphId string) ([]*api.FaultSimulationRecord, error)
	SaveBatch(ctx context.Context, records []*api.FaultSimulationRecord) error
	// GetByFaultId 根据故障ID查询故障模拟记录
	GetByFaultId(ctx context.Context, faultId string) (*api.FaultSimulationRecord, error)
	// Update 更新故障模拟记录
	Update(ctx context.Context, record *api.FaultSimulationRecord) error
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

// SectionRecordRepository 断面记录表
type SectionRecordRepository interface {
	Save(ctx context.Context, record *api.SectionRecord) error
	// UpdateDataType 更新断面数据类型说明（遥测/遥信/挂牌/遥控封锁/拓扑 斜杠拼接）
	UpdateDataType(ctx context.Context, sectionId, dataType string) error
	// GetBySectionId 根据断面id查询断面记录
	GetBySectionId(ctx context.Context, sectionId string) (*api.SectionRecord, error)
	// DeleteBySectionId 按断面id删除主表记录
	DeleteBySectionId(ctx context.Context, sectionId string) error
}

// SectionDataRepository 断面数据记录表
type SectionDataRepository interface {
	SaveBatch(ctx context.Context, dataList []*api.SectionData) error
	// UpdateOperationBySectionId 按断面id更新数据操作（保存拓扑快照名）
	UpdateOperationBySectionId(ctx context.Context, sectionId, operation string) error
	// GetOperationBySectionId 按断面id与数据类型查询数据操作（拓扑快照名），无记录返回空串
	GetOperationBySectionId(ctx context.Context, sectionId, dataType string) (string, error)
	// DeleteBySectionId 按断面id删除
	DeleteBySectionId(ctx context.Context, sectionId string) error
}

// SectionYcDataRepository 断面遥测数据表
type SectionYcDataRepository interface {
	SaveBatch(ctx context.Context, dataList []*api.SectionYcData) error
	// GetBySectionId 按断面id查询全部遥测数据
	GetBySectionId(ctx context.Context, sectionId string) ([]*api.SectionYcData, error)
	// DeleteBySectionId 按断面id删除
	DeleteBySectionId(ctx context.Context, sectionId string) error
}

// SectionYxDataRepository 断面遥信数据表
type SectionYxDataRepository interface {
	SaveBatch(ctx context.Context, dataList []*api.SectionYxData) error
	// GetSwitchPosBySectionId 按断面id查询开关位置遥信（mrid含:SwitchPos后缀）
	GetSwitchPosBySectionId(ctx context.Context, sectionId string) ([]*api.SectionYxData, error)
	// ListByCondition 按条件查询断面遥信数据（对齐Java buildQueryWrapper）
	ListByCondition(ctx context.Context, dto *api.SectionYxDataDTO) ([]*api.SectionYxData, error)
	// UpdateValueAndQuality 按断面id+测点mrid更新遥信值/质量码（仅更新非nil字段），返回是否有记录被更新
	UpdateValueAndQuality(ctx context.Context, sectionId, mrid string, value *float64, qualityCode *string) (bool, error)
	// DeleteBySectionId 按断面id删除
	DeleteBySectionId(ctx context.Context, sectionId string) error
}

// SectionDeviceHangTagRepository 断面挂牌数据表
type SectionDeviceHangTagRepository interface {
	SaveBatch(ctx context.Context, tagList []*api.SectionDeviceHangTag) error
	// GetBySectionIdAndEquipmentMrid 按断面id+设备mrid查询挂牌数据
	GetBySectionIdAndEquipmentMrid(ctx context.Context, sectionId, equipmentMrid string) ([]*api.SectionDeviceHangTag, error)
	// DeleteBySectionId 按断面id删除
	DeleteBySectionId(ctx context.Context, sectionId string) error
}

// SectionRemoteCtlRepository 断面遥控封锁记录表
type SectionRemoteCtlRepository interface {
	SaveBatch(ctx context.Context, ctlList []*api.SectionRemoteCtl) error
	// DeleteBySectionId 按断面id删除
	DeleteBySectionId(ctx context.Context, sectionId string) error
}

package store

import (
	"gorm.io/gorm"
)

var client Factory

// Factory defines 定义仓库层接口，定义抽象工厂接口（Factory 接口），规定工厂能创建哪些 Repository
type Factory interface {
	Close() error
	GetGORMDB() *gorm.DB
	WithTransaction(func(Factory) error) error
	FaultRecoveryRecordRepository() FaultRecoveryRecordRepository
	OperationRepository() OperationRepository
	FaultSimulationRecordRepository() FaultSimulationRecordRepository
	FaultConfigRepository() FaultConfigRepository
	LoadStatisticsStatusRepository() LoadStatisticsStatusRepository
	LoadStatisticsRepository() LoadStatisticsRepository
	TransferLinePriorityRepository() TransferLinePriorityRepository
	SectionRecordRepository() SectionRecordRepository
	SectionDataRepository() SectionDataRepository
	SectionYcDataRepository() SectionYcDataRepository
	SectionYxDataRepository() SectionYxDataRepository
	SectionDeviceHangTagRepository() SectionDeviceHangTagRepository
	SectionRemoteCtlRepository() SectionRemoteCtlRepository
}

// Client 返回仓库层实例
func Client() Factory {
	return client
}

// SetClient 设置仓库层实例
func SetClient(factory Factory) {
	client = factory
}

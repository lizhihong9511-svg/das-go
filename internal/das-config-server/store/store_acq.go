package store

import (
	"gorm.io/gorm"
)

var clientAcq Factory

// Factory defines 定义仓库层接口
type AcqFactory interface {
	Close() error
	AutoMigrate() error
	GetGORMDB() *gorm.DB
	WithTransaction(func(AcqFactory) error) error
	AcqYxRepository() AcqYxRepository
	AcqYcRepository() AcqYcRepository
	AcqYkRepository() AcqYkRepository
	AcqSetRepository() AcqSetRepository
	AcqDdRepository() AcqDdRepository
	AcqProtocolRepository() AcqProtocolRepository
	AcqNodeRepository() AcqNodeRepository
	AcqCchRepository() AcqCchRepository
	AcqRtuRepository() AcqRtuRepository
	AcqSysTableRepository() AcqSysTableRepository
	AcqTransmitRtuRepository() AcqTransmitRtuRepository
	AcqTransmitCchRepository() AcqTransmitCchRepository
	AcqTransmitProtocolRepository() AcqTransmitProtocolRepository
	AcqTransmitYxRepository() AcqTransmitYxRepository
	AcqTransmitYcRepository() AcqTransmitYcRepository
	AcqTransmitYkRepository() AcqTransmitYkRepository
	AcqTransmitSetRepository() AcqTransmitSetRepository
	AcqTransmitDdRepository() AcqTransmitDdRepository
}

// Client 返回仓库层实例
func ClientAcq() Factory {
	return client
}

// SetClient 设置仓库层实例
func SetClientAcq(factory Factory) {
	clientAcq = factory
}

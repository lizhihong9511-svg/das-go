package store

import (
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/redis"
	"gorm.io/gorm"
)

var client Factory

// Factory defines 定义仓库层接口，定义抽象工厂接口（Factory 接口），规定工厂能创建哪些 Repository
type Factory interface {
	Close() error
	GetGORMDB() *gorm.DB
	WithTransaction(func(Factory) error) error
	SetRedisClient(client *redis.Redis)
	BalanceConfigRepository() BalanceConfigRepository
	BalanceControlLogRepository() BalanceControlLogRepository
	BalanceInputRepository() BalanceInputRepository
	BalanceOutputRepository() BalanceOutputRepository
	BalanceManagerRepository() BalanceManagerRepository
	SwitchEquipmentStatusRepository() SwitchEquipmentStatusRepository
	CurrentLbStatusRepository() CurrentLbStatusRepository
	DeductionDataRepository() DeductionDataRepository
	SimulationLogRepository() SimulationLogRepository
	FeederImpedanceRepository() FeederImpedanceRepository
	LineBalanceLogRepository() LineBalanceLogRepository
	CourtsPvLimitRepository() CourtsPvLimitRepository
}

// Client 返回仓库层实例
func Client() Factory {
	return client
}

// SetClient 设置仓库层实例
func SetClient(factory Factory) {
	client = factory
}

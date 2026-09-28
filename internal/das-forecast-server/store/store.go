// @File store.go
// @Description forecast-server 的 Factory 聚合入口
// @Author  wuhanqin

package store

import (
	"gorm.io/gorm"
)

// Factory 定义 forecast-server 仓库层接口
type Factory interface {
	Close() error
	AutoMigrate() error
	GetGORMDB() *gorm.DB
	WithTransaction(func(Factory) error) error

	DeviceForecastRepository() DeviceForecastRepository
}

var client Factory

// Client 返回仓库层实例
func Client() Factory {
	return client
}

// SetClient 设置仓库层实例
func SetClient(factory Factory) {
	client = factory
}
package store

import (
	"gorm.io/gorm"
)

var client Factory

// Factory defines 定义仓库层接口
type Factory interface {
	Close() error
	GetGORMDB() *gorm.DB
	WithTransaction(func(Factory) error) error
	TopoGraphRepository() TopoGraphRepository
	TopoFileRepository() TopoFileRepository
	FileDirectoryRepository() FileDirectoryRepository
}

// Client 返回仓库层实例
func Client() Factory {
	return client
}

// SetClient 设置仓库层实例
func SetClient(factory Factory) {
	client = factory
}

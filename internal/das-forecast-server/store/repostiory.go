// @File repostiory.go
// @Description forecast-server 的 repository 接口声明
// @Author  wuhanqin

package store

import (
	"context"
)

// DeviceForecastRepository 预测任务仓储接口（占位最小集合）
// 后续接入业务时按需扩展。
type DeviceForecastRepository interface {
	// Save 保存一条预测任务
	Save(ctx context.Context, task interface{}) error
	// Ping 健康检查：返回 nil 表示可读写
	Ping(ctx context.Context) error
}
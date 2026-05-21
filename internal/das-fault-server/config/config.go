// @File config.go
// @Description 配置
// @Author  wangshuo1
// @Create  2026/05/21 09:35

package config

import (
	"git.utapp.cn/das-go/internal/das-fault-server/options"
)

type Config struct {
	*options.Options
}

func CreateConfigFromOptions(opts *options.Options) (*Config, error) {
	return &Config{opts}, nil
}

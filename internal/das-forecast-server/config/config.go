// @File config.go
// @Description 配置
// @Author  wuhanqin

package config

import (
	"git.utapp.cn/das-go/internal/das-forecast-server/options"
)

type Config struct {
	*options.Options
}

func CreateConfigFromOptions(opts *options.Options) (*Config, error) {
	return &Config{opts}, nil
}

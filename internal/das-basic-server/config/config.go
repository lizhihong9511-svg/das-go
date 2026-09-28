// @File config.go
// @Description 配置
// @Author  liuweihao
// @Create  2026/09/23

package config

import (
	"git.utapp.cn/das-go/internal/das-basic-server/options"
)

type Config struct {
	*options.Options
}

func CreateConfigFromOptions(opts *options.Options) (*Config, error) {
	return &Config{opts}, nil
}

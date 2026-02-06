// @File config.go
// @Description 配置
// @Author  wuhanqin
// @Create  2023/2/9 16:58

package config

import (
	"git.utapp.cn/das-go/internal/das-dispatch-server/options"
)

type Config struct {
	*options.Options
}

func CreateConfigFromOptions(opts *options.Options) (*Config, error) {
	return &Config{opts}, nil
}

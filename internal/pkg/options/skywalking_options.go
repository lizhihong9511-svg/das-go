// @File skywalking_options.go
// @Description
// @Author  wuhanqin
// @Create  2023/2/16 9:18

package options

import "git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/sky"

type SkywalkingOptions struct {
	EnableType sky.EnableType `json:"enable_type,omitempty" mapstructure:"enable-type"`
	Addr       string         `json:"Addr,omitempty" mapstructure:"addr"`
}

func NewSkywalkingOptions() *SkywalkingOptions {
	return &SkywalkingOptions{
		EnableType: 0,
		Addr:       "127.0.0.1:11800",
	}
}

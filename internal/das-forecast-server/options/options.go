// @File options.go
// @Description
// @Author  wuhanqin

// Package options contains flags and options for initializing an das-forecast-server
package options

import (
	genericoptions "git.utapp.cn/das-go/internal/pkg/options"
	"git.utapp.cn/das-go/internal/pkg/server/genericapiserver"
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/json"
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/log"
)

// Options das-forecast-server 所需要的配置
// 仅保留 数据库、Redis、MQTT 三项能力所需的最小配置字段。
type Options struct {
	GenericServerRunOptions *genericoptions.ServerRunOptions       `json:"server"   mapstructure:"server"`
	InsecureServing         *genericoptions.InsecureServingOptions `json:"insecure" mapstructure:"insecure"`
	Log                     *log.Options                           `json:"log"      mapstructure:"log"`
	FeatureOptions          *genericoptions.FeatureOptions         `json:"feature"  mapstructure:"feature"`
	SkywalkingOptions       *genericoptions.SkywalkingOptions      `json:"skywalking" mapstructure:"skywalking"`
	DatabaseOptions         *genericoptions.MySQLOptions           `json:"database"    mapstructure:"database"`
	MQTTOptions             *genericoptions.MQTTOptions            `json:"mqtt" mapstructure:"mqtt"`

	// 预测接口 base URL（可选）。留空时 PredictionClient 自动走 Mock 占位分支。
	PredictionBaseURL string `json:"prediction_base_url" mapstructure:"prediction_base_url"`
}

// NewOptions creates a new Options object with default parameters.
func NewOptions() *Options {
	return &Options{
		GenericServerRunOptions: genericoptions.NewServerRunOptions(),
		InsecureServing:         genericoptions.NewInsecureServingOptions(),
		Log:                     log.NewOptions(),
		FeatureOptions:          genericoptions.NewFeatureOptions(),
		SkywalkingOptions:       genericoptions.NewSkywalkingOptions(),
		DatabaseOptions:         genericoptions.NewMySQLOptions(),
		MQTTOptions:             genericoptions.NewMQTTOptions(),
	}
}

// ApplyTo 应用选项到 genericapiserver.Config
// 当前 forecast-server 不向 genericConfig 注入额外选项，保留为空实现。
func (o *Options) ApplyTo(c *genericapiserver.Config) error {
	return nil
}

func (o *Options) String() string {
	data, _ := json.Marshal(o)

	return string(data)
}

// Complete 对选项进行补全
// 比如在某些值缺失的情况下补充默认值
func (o *Options) Complete() error {
	return nil
}
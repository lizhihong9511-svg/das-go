// @File options.go
// @Description
// @Author  wangshuo1
// @Create  2026/05/20 16:58

// Package options contains flags and options for initializing an das-fault-server
package options

import (
	genericoptions "git.utapp.cn/das-go/internal/pkg/options"
	"git.utapp.cn/das-go/internal/pkg/server/genericapiserver"
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/json"
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/log"
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/queue/rocketmqx"
)

// Options bds server所需要的配置
type Options struct {
	GenericServerRunOptions *genericoptions.ServerRunOptions       `json:"server"           mapstructure:"server"`
	GRPCOptions             *genericoptions.GRPCOptions            `json:"grpc"             mapstructure:"grpc"`
	InsecureServing         *genericoptions.InsecureServingOptions `json:"insecure"         mapstructure:"insecure"`
	DatabaseOptions         *genericoptions.MySQLOptions           `json:"database"         mapstructure:"database"`
	Log                     *log.Options                           `json:"log"              mapstructure:"log"`
	FeatureOptions          *genericoptions.FeatureOptions         `json:"feature"          mapstructure:"feature"`
	SkywalkingOptions       *genericoptions.SkywalkingOptions      `json:"skywalking"       mapstructure:"skywalking"`
	RocketMQOptions         *rocketmqx.RocketMQOptions             `json:"rocketmq"         mapstructure:"rocketmq"`
	MQTTOptions             *genericoptions.MQTTOptions            `json:"mqtt"             mapstructure:"mqtt"`
	SimulationIsDB          bool                                   `json:"simulation-is-db" mapstructure:"simulation-is-db"`
}

// NewOptions creates a new Options object with default parameters.
func NewOptions() *Options {
	o := Options{
		GenericServerRunOptions: genericoptions.NewServerRunOptions(),
		GRPCOptions:             genericoptions.NewGRPCOptions(),
		InsecureServing:         genericoptions.NewInsecureServingOptions(),
		DatabaseOptions:         genericoptions.NewMySQLOptions(),
		Log:                     log.NewOptions(),
		FeatureOptions:          genericoptions.NewFeatureOptions(),
		RocketMQOptions:         rocketmqx.NewRocketMQOptions(),
		MQTTOptions:             genericoptions.NewMQTTOptions(),
		SkywalkingOptions:       genericoptions.NewSkywalkingOptions(),
	}

	return &o
}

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

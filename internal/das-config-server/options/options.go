// @File options.go
// @Description
// @Author  wuhanqin
// @Create  2023/2/9 16:58

// Package options contains flags and options for initializing an dasclient-server-server
package options

import (
	genericoptions "git.utapp.cn/das-go/internal/pkg/options"
	"git.utapp.cn/das-go/internal/pkg/server/genericapiserver"
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/json"
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/log"
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/queue/rocketmqx"
)

// Options bds server 所需要的配置
type Options struct {
	GenericServerRunOptions *genericoptions.ServerRunOptions       `json:"server"   mapstructure:"server"`
	GRPCOptions             *genericoptions.GRPCOptions            `json:"grpc"     mapstructure:"grpc"`
	InsecureServing         *genericoptions.InsecureServingOptions `json:"insecure" mapstructure:"insecure"`
	DatabaseOptions         *genericoptions.MySQLOptions           `json:"database"    mapstructure:"database"`
	DatabaseAcqOptions      *genericoptions.MySQLOptions           `json:"database_acq"    mapstructure:"database_acq"`
	Log                     *log.Options                           `json:"log"      mapstructure:"log"`
	FeatureOptions          *genericoptions.FeatureOptions         `json:"feature"  mapstructure:"feature"`
	SkywalkingOptions       *genericoptions.SkywalkingOptions      `json:"skywalking" mapstructure:"skywalking"`
	RocketMQOptions         *rocketmqx.RocketMQOptions             `json:"rocketmq" mapstructure:"rocketmq"`
	MQTTOptions             *genericoptions.MQTTOptions            `json:"mqtt" mapstructure:"mqtt"`
	ScheduledTasks          *ScheduledTaskConfig                   `json:"scheduled-tasks" mapstructure:"scheduled-tasks"`
	HistoryStorage          *HistoryStorageConfig                  `json:"history-storage" mapstructure:"history-storage"`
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
		SkywalkingOptions:       genericoptions.NewSkywalkingOptions(),
		RocketMQOptions:         rocketmqx.NewRocketMQOptions(),
		MQTTOptions:             genericoptions.NewMQTTOptions(),
		ScheduledTasks:          NewScheduledTaskConfig(),
		HistoryStorage:          &HistoryStorageConfig{},
	}
	o.HistoryStorage.FillDefaults()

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
	if o.HistoryStorage == nil {
		o.HistoryStorage = &HistoryStorageConfig{}
	}
	o.HistoryStorage.FillDefaults()
	return nil
}

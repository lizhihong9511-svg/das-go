// @File options.go
// @Description
// @Author  wangshuo1
// @Create  2026/05/20 16:58

// Package options contains flags and options for initializing a das-fault-server
package options

import (
	genericoptions "git.utapp.cn/das-go/internal/pkg/options"
	"git.utapp.cn/das-go/internal/pkg/server/genericapiserver"
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/json"
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/log"
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/queue/rocketmqx"
)

// ScheduledTaskOptions 定时任务配置
type ScheduledTaskOptions struct {
	Enable                bool   `json:"enable"                        mapstructure:"enable"`
	DelayProcessFaultCron string `json:"delay-process-fault-cron"      mapstructure:"delay-process-fault-cron"`
	// FaultDirtyDataCleanCron 故障脏数据清理任务 cron 表达式（秒 分 时 日 月 周），默认每日凌晨3点
	FaultDirtyDataCleanCron string `json:"fault-dirty-data-clean-cron" mapstructure:"fault-dirty-data-clean-cron"`
}

// NewScheduledTaskOptions 创建默认的定时任务配置
func NewScheduledTaskOptions() *ScheduledTaskOptions {
	return &ScheduledTaskOptions{
		Enable:                  true,
		DelayProcessFaultCron:   "0 */30 * * * *", // 默认 每30分钟
		FaultDirtyDataCleanCron: "0 0 3 * * *",    // 默认 每日凌晨3点
	}
}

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
	NATSOptions             *genericoptions.NATSOptions            `json:"nats"             mapstructure:"nats"`
	ScheduledTaskOptions    *ScheduledTaskOptions                  `json:"scheduled-task"   mapstructure:"scheduled-task"`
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
		NATSOptions:             genericoptions.NewNATSOptions(),
		SkywalkingOptions:       genericoptions.NewSkywalkingOptions(),
		ScheduledTaskOptions:    NewScheduledTaskOptions(),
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

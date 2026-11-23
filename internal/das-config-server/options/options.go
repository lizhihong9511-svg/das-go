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

// MQType 业务消费链消息中间件类型
//
// F10 修复:用配置开关表达消息中间件类型,避免 RocketMQ 消费链"代码保留但实际停用"
// 造成的认知偏差。
//   - "nats"      : 走 NATS(默认,当前生产用)
//   - "rocketmq"  : 走 RocketMQ(代码保留,切换即用)
//
// 注意:NATS 与 RocketMQ 互斥,只初始化其中一个;切换 mq.type 即可在两种
// 消费链之间切换,不必改代码。
const (
	MQTypeNATS     = "nats"
	MQTypeRocketMQ = "rocketmq"
	MQTypeDefault  = MQTypeNATS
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
	// MQType 业务消费链消息中间件类型(取值: nats / rocketmq, 默认 nats)
	// 详见 MQType 常量说明。
	//
	// mapstructure 用点路径 "mq.type" 读取 yaml 嵌套结构(mq: { type: nats }),
	// 避免与 yaml map 段冲突。json tag 保持 "mq" 以便 o.String() 输出可读。
	MQType          string                      `json:"mq" mapstructure:"mq.type"`
	RocketMQOptions *rocketmqx.RocketMQOptions  `json:"rocketmq" mapstructure:"rocketmq"`
	MQTTOptions     *genericoptions.MQTTOptions `json:"mqtt" mapstructure:"mqtt"`
	ScheduledTasks  *ScheduledTaskConfig        `json:"scheduled-tasks" mapstructure:"scheduled-tasks"`
	HistoryStorage  *HistoryStorageConfig       `json:"history-storage" mapstructure:"history-storage"`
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
		MQType:                  MQTypeDefault, // F10: 默认 nats(与当前生产行为一致)
		RocketMQOptions:         rocketmqx.NewRocketMQOptions(),
		MQTTOptions:             genericoptions.NewMQTTOptions(),
		ScheduledTasks:          NewScheduledTaskConfig(),
		HistoryStorage:          &HistoryStorageConfig{},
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
	if o.HistoryStorage == nil {
		o.HistoryStorage = &HistoryStorageConfig{}
	}
	if o.ScheduledTasks != nil {
		o.HistoryStorage.ApplyLegacyMySQLConfig(o.ScheduledTasks.CreateShardTableJob)
	}
	o.HistoryStorage.FillDefaults()
	// F10: mq.type 缺省时默认 nats(兜底,保证行为可预期)
	if o.MQType == "" {
		o.MQType = MQTypeDefault
	}
	return nil
}

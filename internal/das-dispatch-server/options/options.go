// @File options.go
// @Description
// @Author  wuhanqin
// @Create  2023/2/9 16:58

// Package options contains flags and options for initializing an das-dispatch-server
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
	Enable               bool   `json:"enable"                 mapstructure:"enable"`
	LineBalanceCron      string `json:"line-balance-cron"      mapstructure:"line-balance-cron"`
	CourtsBalanceCron    string `json:"courts-balance-cron"    mapstructure:"courts-balance-cron"`
	BalanceCron          string `json:"balance-cron"           mapstructure:"balance-cron"`
	StorageDischargeCron string `json:"storage-discharge-cron" mapstructure:"storage-discharge-cron"`
	StorageChargeCron    string `json:"storage-charge-cron"    mapstructure:"storage-charge-cron"`
	ClearCacheCron       string `json:"clear-cache-cron"       mapstructure:"clear-cache-cron"`
	EnergyRegulateCron   string `json:"energy-regulate-cron"   mapstructure:"energy-regulate-cron"`
}

// NewScheduledTaskOptions 创建默认的定时任务配置
func NewScheduledTaskOptions() *ScheduledTaskOptions {
	return &ScheduledTaskOptions{
		Enable:               true,
		LineBalanceCron:      "0 */5 * * * *",  // 每5分钟
		CourtsBalanceCron:    "0 */5 * * * *",  // 每5分钟
		BalanceCron:          "0 */15 * * * *", // 每15分钟
		StorageDischargeCron: "0 0 22 * * *",   // 每天22:00
		StorageChargeCron:    "0 0 16 * * *",   // 每天16:00
		ClearCacheCron:       "0 0 2 * * *",    // 每天02:00
		EnergyRegulateCron:   "0 */5 * * * *",  // 每5分钟
	}
}

// Options bds server所需要的配置
type Options struct {
	GenericServerRunOptions *genericoptions.ServerRunOptions       `json:"server"   mapstructure:"server"`
	GRPCOptions             *genericoptions.GRPCOptions            `json:"grpc"     mapstructure:"grpc"`
	InsecureServing         *genericoptions.InsecureServingOptions `json:"insecure" mapstructure:"insecure"`
	DatabaseOptions         *genericoptions.MySQLOptions           `json:"database"    mapstructure:"database"`
	RedisOptions            *genericoptions.RedisOptions           `json:"redis"    mapstructure:"redis"`
	Log                     *log.Options                           `json:"log"      mapstructure:"log"`
	FeatureOptions          *genericoptions.FeatureOptions         `json:"feature"  mapstructure:"feature"`
	SkywalkingOptions       *genericoptions.SkywalkingOptions      `json:"skywalking" mapstructure:"skywalking"`
	RocketMQOptions         *rocketmqx.RocketMQOptions             `json:"rocketmq" mapstructure:"rocketmq"`
	MQTTOptions             *genericoptions.MQTTOptions            `json:"mqtt" mapstructure:"mqtt"`
	ScheduledTaskOptions    *ScheduledTaskOptions                  `json:"scheduled-task" mapstructure:"scheduled-task"`
	// SimulationIsDB 模拟数据来源：true=DB, false=Redis
	SimulationIsDB bool `json:"simulation-is-db" mapstructure:"simulation-is-db"`
	// OnlyStorageEnable 是否仅启用储能进行主动平衡
	OnlyStorageEnable bool `json:"balance-line-only-storage-enable" mapstructure:"balance-line-only-storage-enable"`
	// CalcUrl 潮流计算服务地址
	CalcUrl string `json:"calc-url" mapstructure:"calc-url"`
}

// NewOptions creates a new Options object with default parameters.
func NewOptions() *Options {
	o := Options{
		GenericServerRunOptions: genericoptions.NewServerRunOptions(),
		GRPCOptions:             genericoptions.NewGRPCOptions(),
		InsecureServing:         genericoptions.NewInsecureServingOptions(),
		DatabaseOptions:         genericoptions.NewMySQLOptions(),
		RedisOptions:            genericoptions.NewRedisOptions(),
		Log:                     log.NewOptions(),
		FeatureOptions:          genericoptions.NewFeatureOptions(),
		SkywalkingOptions:       genericoptions.NewSkywalkingOptions(),
		RocketMQOptions:         rocketmqx.NewRocketMQOptions(),
		MQTTOptions:             genericoptions.NewMQTTOptions(),
		ScheduledTaskOptions:    NewScheduledTaskOptions(),
		OnlyStorageEnable:       true,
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

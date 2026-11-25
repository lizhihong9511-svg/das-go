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
)

// BalanceLineOptions 线路平衡配置
type BalanceLineOptions struct {
	CalculateLbIntervalMinutes    int               `json:"calculate-lb-interval-minutes" mapstructure:"calculateLbIntervalMinutes"`                 // 主动平衡计算计算间隔（分钟）
	UpdateControlValueDelayMin    int               `json:"update-control-value-delay-minutes" mapstructure:"updateControlValueDelayMinutes"`        // 延迟更新控制值（分钟）
	BalanceNodeNum                int               `json:"balance-node-num" mapstructure:"balanceNodeNum"`                                          // 需要几个台区进行馈线平衡
	QueryVoltageProp              string            `json:"query-voltage-prop" mapstructure:"queryVoltageProp"`                                      // 电压查询表达式
	QueryElectricityProp          string            `json:"query-electricity-prop" mapstructure:"queryElectricityProp"`                              // 电流查询表达式
	CalcOverLoadedMinutes         int               `json:"calc-over-loaded-minutes" mapstructure:"calcOverLoadedMinutes"`                           // 过载计算时间范围（分钟）
	AutoSendYk                    bool              `json:"auto-send-yk" mapstructure:"autoSendYk"`                                                  // 线路（馈线）自动发送遥控指令：控制线路平衡自动下发与馈线手动下发（SendLbYkCmd）
	CourtsAutoSendYk              bool              `json:"courts-auto-send-yk" mapstructure:"courtsAutoSendYk"`                                     // 台区自动发送遥控指令：仅控制台区平衡定时任务的下发，与线路开关相互独立
	ManualSendYk                  bool              `json:"manual-send-yk" mapstructure:"manualSendYk"`                                              // 是否允许台区手动下发遥控指令（仅作用于台区 SendManualControl，馈线手动下发仍受 autoSendYk 控制）
	ToCloseStorageTag             bool              `json:"to-close-storage-tag" mapstructure:"toCloseStorageTag"`                                   // 是否关闭储能标志
	ToCloseStorageAfterMinutes    int               `json:"to-close-storage-after-minutes" mapstructure:"toCloseStorageAfterMinutes"`                // 关闭储能的延迟时间（分钟）
	QueryToCloseStorageManagerMin int               `json:"query-to-close-storage-manager-minutes" mapstructure:"queryToCloseStorageManagerMinutes"` // 查询关闭储能管理器的时间范围（分钟）
	AdjustablePowFactor           float64           `json:"adjustable-pow-factor" mapstructure:"adjustablePowFactor"`                                // 可调范围的因子
	CourtsDispatchMode            string            `json:"courts-dispatch-mode" mapstructure:"courtsDispatchMode"`                                  // 台区下发模式：SCU=聚合下发到台区SCU，DEVICE=分配到单台设备直接控制
	CourtsDeviceProps             map[string]string `json:"courts-device-props" mapstructure:"courtsDeviceProps"`                                    // 设备级下发属性名覆盖（key：StorageDevice/PhotoVoltaicDevice/ChargingGun）
	CourtsPvPercentProp           string            `json:"courts-pv-percent-prop" mapstructure:"courtsPvPercentProp"`                               // 光伏限功率百分比控制属性名（云辅控确认后配置）
	CourtsPvRestorePercent        float64           `json:"courts-pv-restore-percent" mapstructure:"courtsPvRestorePercent"`                         // 光伏恢复限功率时下发的百分比（100=满出力）
	CourtsPvLimitMaxMinutes       int               `json:"courts-pv-limit-max-minutes" mapstructure:"courtsPvLimitMaxMinutes"`                      // 光伏限功率最长保持分钟数（超时兜底恢复，0=不启用）
	// 油机是否参与调管（默认启用，已确认允许远程调功率）
	// 必要性：油机属发电设备，检修/验收期需要一键摘除，避免自动流程误动；
	// 用指针区分"未配置"与"显式配置为 false"
	CourtsDieselEnabled *bool `json:"courts-diesel-enabled" mapstructure:"courtsDieselEnabled"`
}

// BalanceScheduledTaskOptions 定时任务配置
type BalanceScheduledTaskOptions struct {
	Enable               bool   `json:"enable" mapstructure:"enable"`                               // 是否启用定时任务
	LbCron               string `json:"lb-cron" mapstructure:"lbCron"`                              // 线路平衡计算cron表达式
	CourtsBalanceCron    string `json:"courts-balance-cron" mapstructure:"courtsBalanceCron"`       // 台区平衡计算cron表达式
	StorageDischargeCron string `json:"storage-discharge-cron" mapstructure:"storageDischargeCron"` // 夜间储能放电cron表达式
	StorageChargeCron    string `json:"storage-charge-cron" mapstructure:"storageChargeCron"`       // 白天储能充电cron表达式
	ClearCacheCron       string `json:"clear-cache-cron" mapstructure:"clearCacheCron"`             // 清除缓存cron表达式
	EnergyRegulateCron   string `json:"energy-regulate-cron" mapstructure:"energyRegulateCron"`     // 能源调控cron表达式
}

// BalanceOptions 主动平衡配置
type BalanceOptions struct {
	Line          BalanceLineOptions          `json:"line" mapstructure:"line"`
	ScheduledTask BalanceScheduledTaskOptions `json:"scheduled-task" mapstructure:"scheduled-task"`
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
	NATSOptions             *genericoptions.NATSOptions            `json:"nats" mapstructure:"nats"`
	MQTTOptions             *genericoptions.MQTTOptions            `json:"mqtt" mapstructure:"mqtt"`
	// SimulationIsDB 模拟数据来源：true=DB, false=Redis
	SimulationIsDB bool `json:"simulation-is-db" mapstructure:"simulation-is-db"`
	// OnlyStorageEnable 是否仅启用储能进行主动平衡
	OnlyStorageEnable bool `json:"balance-line-only-storage-enable" mapstructure:"balance-line-only-storage-enable"`
	// CalcUrl 潮流计算服务地址
	CalcUrl string `json:"calc-url" mapstructure:"calc-url"`
	// BalanceOptions 主动平衡配置
	BalanceOptions *BalanceOptions `json:"balance" mapstructure:"balance"`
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
		NATSOptions:             genericoptions.NewNATSOptions(),
		MQTTOptions:             genericoptions.NewMQTTOptions(),
		OnlyStorageEnable:       true,
		BalanceOptions: &BalanceOptions{
			Line: BalanceLineOptions{
				CalculateLbIntervalMinutes:    5,
				UpdateControlValueDelayMin:    1,
				BalanceNodeNum:                3,
				QueryVoltageProp:              "Ua/Uab1",
				QueryElectricityProp:          "Ia1",
				CalcOverLoadedMinutes:         2,
				AutoSendYk:                    false,
				CourtsAutoSendYk:              false,
				ManualSendYk:                  false,
				ToCloseStorageTag:             false,
				ToCloseStorageAfterMinutes:    15,
				QueryToCloseStorageManagerMin: 45,
				AdjustablePowFactor:           0.8,
				CourtsDispatchMode:            "SCU",
				CourtsPvPercentProp:           "targetPower",
				CourtsPvRestorePercent:        100,
				CourtsPvLimitMaxMinutes:       30,
			},
			ScheduledTask: BalanceScheduledTaskOptions{
				Enable:               true,
				LbCron:               "0 */5 * * * *", // 每5分钟
				CourtsBalanceCron:    "0 */5 * * * *", // 每5分钟
				StorageDischargeCron: "0 0 22 * * *",  // 每天22:00
				StorageChargeCron:    "0 0 16 * * *",  // 每天16:00
				ClearCacheCron:       "0 0 2 * * *",   // 每天02:00
				EnergyRegulateCron:   "0 */5 * * * *", // 每5分钟
			},
		},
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

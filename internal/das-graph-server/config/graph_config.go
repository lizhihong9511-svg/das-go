package config

import (
	"time"

	"github.com/spf13/viper"
)

// GraphConfig 图核心模块业务配置（P1-5 配置中心化）。
//
// 设计原则：
//  1. 所有默认值与原硬编码常量保持一致，迁移后业务行为完全等价。
//  2. 仅作为可读性提升 + 未来可注入式替换（viper / 配置中心）。
//  3. 不在本次 PR 中接入 viper；仅用结构体 + 字面量默认值。
type GraphConfig struct {
	// PowerSourcePrefix 站内电源点 / 出线开关 / 母线 EquipmentContainer 前缀。
	// 原值："PD_30000000_"
	PowerSourcePrefix string

	// CacheTTL 图节点缓存 TTL。
	// 原值：1 * time.Minute
	CacheTTL time.Duration

	// CacheNumCounters ristretto LRU 频率表大小。
	// 原值：10000
	CacheNumCounters int64

	// CacheMaxCost ristretto 最大内存成本（字节）。
	// 原值：20 << 20 (20MB)
	CacheMaxCost int64

	// CacheBufferItems ristretto buffer 数量。
	// 原值：4
	CacheBufferItems int64

	// SubstationPrefix 变电站前缀（用于子站类型转换）。
	// 原值："PD_zf01_"
	SubstationPrefix string

	// SubstationReplacement SubstationPrefix 替换为 PowerSourcePrefix。
	// 与 SubstationPrefix 配对使用。
	SubstationReplacement string

	// S1-3 整改：吸收 viper 散落调用。来源 keys:
	//   file-sync.local-directory → LocalDirectory
	//   yt.dontMergeCombineSwitch → YtDontMergeCombineSwitch
	//   yt.skipShapeName          → YtSkipShapeName
	//   yt.priorityOrder          → YtPriorityOrder
	//   usf.energyConsumerPsrType → UsfEnergyConsumerPsrType
	//   graph.default_depth       → GraphDefaultDepth
	LocalDirectory           string
	YtDontMergeCombineSwitch bool
	YtSkipShapeName          string
	YtPriorityOrder          string
	UsfEnergyConsumerPsrType string
	GraphDefaultDepth        int

	// SnapDirectory 断面（快照）文件存储目录。
	// 对应 Java ${graph.snap-directory:/data/snap}。
	// 断面以 gzip 压缩的 JSON 文件落盘，文件名 {snapName}.bat。
	SnapDirectory string

	// SnapFileSuffix 断面文件扩展名（对应 Java 的 .bat）。
	SnapFileSuffix string
}

// NewGraphConfig 返回带默认值的配置，行为与原硬编码完全一致。
func NewGraphConfig() *GraphConfig {
	return &GraphConfig{
		PowerSourcePrefix:        "PD_30000000_",
		CacheTTL:                 1 * time.Minute,
		CacheNumCounters:         10000,
		CacheMaxCost:             20 << 20,
		CacheBufferItems:         4,
		SubstationPrefix:         "PD_zf01_",
		SubstationReplacement:    "PD_30000000_",
		LocalDirectory:           "/graphData",
		YtDontMergeCombineSwitch: false,
		YtSkipShapeName:          "",
		YtPriorityOrder:          "",
		UsfEnergyConsumerPsrType: "",
		GraphDefaultDepth:        3,
		SnapDirectory:            "/data/snap",
		SnapFileSuffix:           ".bat",
	}
}

// LoadGraphConfig 从 viper 加载配置（覆盖默认值）。集中所有 viper 调用的入口。
func LoadGraphConfig() *GraphConfig {
	c := NewGraphConfig()
	c.LocalDirectory = viper.GetString("file-sync.local-directory")
	if c.LocalDirectory == "" {
		c.LocalDirectory = "/graphData"
	}
	c.YtDontMergeCombineSwitch = viper.GetBool("yt.dontMergeCombineSwitch")
	c.YtSkipShapeName = viper.GetString("yt.skipShapeName")
	c.YtPriorityOrder = viper.GetString("yt.priorityOrder")
	c.UsfEnergyConsumerPsrType = viper.GetString("usf.energyConsumerPsrType")
	c.GraphDefaultDepth = viper.GetInt("graph.default_depth")
	if c.GraphDefaultDepth == 0 {
		c.GraphDefaultDepth = 3
	}
	// 断面目录：对应 Java ${graph.snap-directory:/data/snap}
	c.SnapDirectory = viper.GetString("graph.snap-directory")
	if c.SnapDirectory == "" {
		c.SnapDirectory = "/data/snap"
	}
	c.SnapFileSuffix = viper.GetString("graph.snap-file-suffix")
	if c.SnapFileSuffix == "" {
		c.SnapFileSuffix = ".bat"
	}
	return c
}

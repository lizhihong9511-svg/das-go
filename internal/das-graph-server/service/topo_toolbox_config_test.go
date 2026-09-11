package service

import (
	"strings"
	"testing"
	"time"

	"git.utapp.cn/das-go/internal/das-graph-server/config"
)

// TestGraphConfig_Defaults 与原硬编码常量严格等价——配置中心化不能改业务行为。
func TestGraphConfig_Defaults(t *testing.T) {
	cfg := config.NewGraphConfig()

	if cfg.PowerSourcePrefix != "PD_30000000_" {
		t.Fatalf("PowerSourcePrefix = %q, want %q", cfg.PowerSourcePrefix, "PD_30000000_")
	}
	if cfg.SubstationPrefix != "PD_zf01_" {
		t.Fatalf("SubstationPrefix = %q, want %q", cfg.SubstationPrefix, "PD_zf01_")
	}
	if cfg.SubstationReplacement != "PD_30000000_" {
		t.Fatalf("SubstationReplacement = %q, want %q", cfg.SubstationReplacement, "PD_30000000_")
	}
	if cfg.CacheTTL != 1*time.Minute {
		t.Fatalf("CacheTTL = %v, want 1m", cfg.CacheTTL)
	}
	if cfg.CacheNumCounters != 10000 {
		t.Fatalf("CacheNumCounters = %d, want 10000", cfg.CacheNumCounters)
	}
	if cfg.CacheMaxCost != 20<<20 {
		t.Fatalf("CacheMaxCost = %d, want %d", cfg.CacheMaxCost, 20<<20)
	}
	if cfg.CacheBufferItems != 4 {
		t.Fatalf("CacheBufferItems = %d, want 4", cfg.CacheBufferItems)
	}
}

// TestNewTopoToolbox_NilServiceSafe
// P1-5: 兼容旧调用形式 newTopoToolbox(nil) / newTopoToolbox(&Service{})，
// 不会因 graphCfg 为 nil 而 panic。
func TestNewTopoToolbox_NilServiceSafe(t *testing.T) {
	// nil service：内部 cfg 走 NewGraphConfig 兜底
	srv := newTopoToolbox(nil)
	if srv == nil {
		t.Fatalf("newTopoToolbox(nil) should return a non-nil toolbox")
	}

	// service 但 graphCfg 未注入：兜底
	s := &Service{}
	srv2 := newTopoToolbox(s)
	if srv2 == nil {
		t.Fatalf("newTopoToolbox(&Service{}) should return a non-nil toolbox")
	}
}

// TestConfigConstants_NoPD30000000Hardcode
// P1-5: 保证 topo_toolbox.go 内的 Cypher 不再硬编码 'PD_30000000_'，
// 改用 $powerSourcePrefix 参数（由 cfg 注入）。
func TestConfigConstants_NoPD30000000Hardcode(t *testing.T) {
	src := topoToolboxSource(t)
	if src == nil {
		return
	}
	body := strings.Join(src, "\n")

	// 不允许再出现字面量 'PD_30000000_'（去除注释例外：仍允许注释中说明）
	// 这里做严格扫描：任何位置都不能出现
	if strings.Contains(body, "'PD_30000000_'") {
		t.Fatalf("[P1-5 回归] topo_toolbox.go 仍硬编码 'PD_30000000_'，应改用 $powerSourcePrefix 参数")
	}

	// 必须出现 $powerSourcePrefix
	if !strings.Contains(body, "$powerSourcePrefix") {
		t.Fatalf("[P1-5 回归] topo_toolbox.go 未使用 $powerSourcePrefix 参数")
	}
}

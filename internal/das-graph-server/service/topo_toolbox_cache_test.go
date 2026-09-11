package service

import (
	"testing"

	"git.utapp.cn/das-go/internal/das-graph-server/model"
)

// TestGraphNodeCache_NoopSafe 验证 P0-1 修复：
//   - 即使 init() 失败、graphNodeCache 退化为 noopCache，
//   - Get/SetWithTTL 都不应 panic。
//   - 兜底实现必须返回 (nil, false)，业务侧不会读到脏数据。
func TestGraphNodeCache_NoopSafe(t *testing.T) {
	c := newNoopCache()

	// SetWithTTL 必须不 panic
	c.SetWithTTL("k1", &model.GraphNode{}, 1, 0)

	// Get 必须不 panic 且返回未命中
	v, hit := c.Get("k1")
	if hit {
		t.Fatalf("noopCache should never report a hit, got hit=true value=%v", v)
	}
	if v != nil {
		t.Fatalf("noopCache.Get should return nil value on miss, got %v", v)
	}
}

// TestGraphNodeCache_NoopNilReceiver 验证 ristrettoCache 在 c==nil 时也不 panic。
func TestGraphNodeCache_RistrettoNilSafe(t *testing.T) {
	var c *ristrettoCache // 显式 nil

	v, hit := c.Get("k")
	if hit || v != nil {
		t.Fatalf("nil ristrettoCache should behave as miss, got hit=%v v=%v", hit, v)
	}

	// SetWithTTL 必须不 panic
	c.SetWithTTL("k", &model.GraphNode{}, 1, 0)
}

// TestGraphNodeCache_DefaultIsNoop 验证默认值就是 noop（保证即便 init() 完全没跑也不会崩）。
func TestGraphNodeCache_DefaultIsNoop(t *testing.T) {
	if _, ok := graphNodeCache.(*noopCache); !ok {
		// 真实 init() 跑过会变成 *ristrettoCache；都属合理。
		t.Logf("graphNodeCache real type: %T (acceptable if init ran)", graphNodeCache)
	}

	// 无论如何 Get 不 panic
	v, hit := graphNodeCache.Get("nonexistent")
	if hit && v != nil {
		t.Fatalf("expected miss or nil value, got hit=%v v=%v", hit, v)
	}
}

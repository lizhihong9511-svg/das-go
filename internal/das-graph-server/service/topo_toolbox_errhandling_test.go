package service

import (
	"strings"
	"testing"
)

// TestErrorHandling_NoSilentSwallow
// ----------------------------------------------------------------
// 静态回归：保证关键服务函数不再静默吞错（P0-3 / P0-5 / P0-6）。
//
// 通过源码扫描：目标函数体中不能再出现 `_ = s.batchQueryDeviceYxData(...)`
// 或 `_ := s.GetGraphNodeByIds(...)` 这种丢弃错误的调用形式。
// ----------------------------------------------------------------

func TestErrorHandling_NoSilentSwallow(t *testing.T) {
	src := topoToolboxSource(t)
	if src == nil {
		return
	}
	targets := []string{
		"QueryFeederConnectionTopology",
		"QueryAllFeederConnectionTopology",
	}
	for _, name := range targets {
		t.Run(name, func(t *testing.T) {
			start, end := findFuncLines(src, name)
			body := strings.Join(src[start:end], "\n")

			// 模式 1: _, _ := s.xxx(...)  形式（连续下划线吞错）
			if strings.Contains(body, "_, _ := s.batchQueryDeviceYxData") {
				t.Fatalf("[P0-5 回归] %s 仍吞掉 batchQueryDeviceYxData 的错误", name)
			}
			if strings.Contains(body, "_, _ := s.GetGraphNodeByIds") {
				t.Fatalf("[P0-6 回归] %s 仍吞掉 GetGraphNodeByIds 的错误", name)
			}
		})
	}
}

// TestRedisBatchGet_UsesCtx
// ----------------------------------------------------------------
// P0-4 回归：batchGetRedisHashFields 必须使用传入 ctx 而非
// 硬编码 context.Background()。
// ----------------------------------------------------------------

func TestRedisBatchGet_UsesCtx(t *testing.T) {
	src := topoToolboxSource(t)
	if src == nil {
		return
	}
	// 函数签名必须含 ctx
	sigFound := false
	bodyStart, bodyEnd := -1, -1
	for i, line := range src {
		if strings.Contains(line, "func") && strings.Contains(line, "batchGetRedisHashFields(") {
			sigFound = strings.Contains(line, "ctx context.Context")
			bodyStart = i
			continue
		}
		if bodyStart != -1 && i > bodyStart {
			if strings.HasPrefix(src[i], "func ") {
				bodyEnd = i
				break
			}
		}
	}
	if bodyEnd == -1 {
		bodyEnd = len(src)
	}
	if !sigFound {
		t.Fatalf("[P0-4 回归] batchGetRedisHashFields 签名缺少 ctx 参数")
	}

	// 函数体内不能再出现 context.Background()
	body := strings.Join(src[bodyStart:bodyEnd], "\n")
	if strings.Contains(body, "context.Background()") {
		t.Fatalf("[P0-4 回归] batchGetRedisHashFields 仍含 context.Background()，未改用 ctx")
	}
}

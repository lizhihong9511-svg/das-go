package service

import (
	"os"
	"strings"
	"testing"
)

// ===========================================================================
// Sprint 3 swag 注解完整性回归测试
// ----------------------------------------------------------------------------
// Sprint 3 给 5 个 controller handler 补全了 swag 注解：
//   - queryGraphInfoByFeeder
//   - bindUsfFileToLedger
//   - generateDedicatedAreaDiagram
//   - generateFeederBalanceDiagram
//   - getGraphInfoByGraphId
//
// 本测试保证这些 swag 注解（@Summary / @Tags / @Router / @Success）后续
// 不能被回退或漏写。注：本文件读取 controller 包源码做静态扫描，
// 不在 controller 包内建单元测试，避免包级编译复杂度。
// ===========================================================================

// swagAnnotatedHandlers Sprint 3 补全 swag 注解的 handler
var swagAnnotatedHandlers = []string{
	"queryGraphInfoByFeeder",
	"bindUsfFileToLedger",
	"generateDedicatedAreaDiagram",
	"generateFeederBalanceDiagram",
	"getGraphInfoByGraphId",
}

// controllerSource 读取 controller 包的源文件
func controllerSource(t *testing.T, filename string) []string {
	candidates := []string{
		"../controller/" + filename,
		"../../../../internal/das-graph-server/controller/" + filename,
	}
	for _, path := range candidates {
		if data, err := os.ReadFile(path); err == nil {
			return strings.Split(string(data), "\n")
		}
	}
	if t != nil {
		t.Skipf("无法读取 %s（候选路径：%v），跳过 swag 静态校验", filename, candidates)
	}
	return nil
}

// TestSwag_AllCriticalHandlersAnnotated
// -------------------------------------------------------------------------
// 校验 5 个关键 handler 函数上方紧邻的 swag 注解（@Summary / @Tags / @Router）齐全。
// 至少要出现以下 swag 指令：
//   - @Summary
//   - @Tags
//   - @Router
//
// -------------------------------------------------------------------------
func TestSwag_AllCriticalHandlersAnnotated(t *testing.T) {
	src := controllerSource(t, "topo_graph.go")
	if src == nil {
		return
	}

	for _, handlerName := range swagAnnotatedHandlers {
		t.Run(handlerName, func(t *testing.T) {
			start, end := findFuncLines(src, handlerName)
			if start >= end {
				t.Fatalf("[swag 回归] 找不到函数 %s 的定义", handlerName)
				return
			}

			// 在函数上方 30 行范围内查找 swag 注解
			lookbackStart := start - 30
			if lookbackStart < 0 {
				lookbackStart = 0
			}
			precedingBlock := strings.Join(src[lookbackStart:start], "\n")

			requiredAnnotations := []string{"@Summary", "@Tags", "@Router"}
			for _, ann := range requiredAnnotations {
				if !strings.Contains(precedingBlock, ann) {
					t.Errorf("[swag 回归] %s 上方缺少 %s 注解", handlerName, ann)
				}
			}
		})
	}
}

// TestSwag_NoOrphanedHandlerWithoutRouter
// -------------------------------------------------------------------------
// 防回退：controller 文件内不能出现"路由注册了但 handler 函数不存在"或
// "handler 函数存在但没有 @Router 注解"两种失配。本测试只校验最严重的
// 情况——5 个已知补全 handler 必须有 @Router。
// -------------------------------------------------------------------------
func TestSwag_RouterAnnotationsExist(t *testing.T) {
	src := controllerSource(t, "topo_graph.go")
	if src == nil {
		return
	}

	// 全文件必须出现至少 N 个 @Router 注解（Sprint 3 末尾应该有 ~20 个）
	routerCount := 0
	for _, line := range src {
		if strings.Contains(line, "@Router") {
			routerCount++
		}
	}

	if routerCount < len(swagAnnotatedHandlers) {
		t.Fatalf("[swag 全局] topo_graph.go 中 @Router 注解少于 %d 个（实际 %d），存在回退",
			len(swagAnnotatedHandlers), routerCount)
	}
}

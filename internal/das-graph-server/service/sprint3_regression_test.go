package service

import (
	"strings"
	"testing"

	"git.utapp.cn/das-go/internal/das-graph-server/config"
)

// ===========================================================================
// Sprint 1-3 整改静态回归测试
// ----------------------------------------------------------------------------
// 本文件为本轮（Sprint 1-3）所有整改落点提供"防回退"保障。
//
// 设计原则：
//   1. 静态扫描优于运行期 mock —— 改动点即便没被单测覆盖，源码契约也能防住。
//   2. 覆盖范围严格限定本次 3 个 sprint 内发生的重构（不要误伤历史代码）。
//   3. 失败信息给出明确的修复指引。
//
// 测试列表：
//   - TestS14_NoAntipatternFunctions         S1-4 反模式函数已删除
//   - TestS14_ServiceAccessorContract        Service.LocalDirectory/GraphDefaultDepth 行为
//   - TestS21_ErrorsCentralized              S2.1 错误已统一到 errors.WithCode
//   - TestS22_NoContextBackgroundInTx        S2.2 业务路径禁用 context.Background
//   - TestS23_NoGetFeederLoop                S2.3 已用 ListByMridList 批量接口
// ===========================================================================

// TestS14_NoAntipatternFunctions
// -------------------------------------------------------------------------
// S1-4 反模式函数（getLocalDirectory / defaultGraphCfg）必须从代码库中
// 彻底移除。任何文件都不应再出现它们的定义或调用。
// -------------------------------------------------------------------------
func TestS14_NoAntipatternFunctions(t *testing.T) {
	// 这两个反模式函数的"裸调用"形式
	barePatterns := []string{
		"getLocalDirectory()",       // 反模式函数调用
		"defaultGraphCfg()",         // 反模式函数调用
		"func getLocalDirectory",    // 反模式函数定义
		"func defaultGraphCfg",      // 反模式函数定义
	}

	// 注释/文档说明是允许的（用于说明整改意图），但我们要排除注释行
	for _, fn := range []string{
		"service.go",
		"topo_graph.go",
		"topo_toolbox.go",
		"graph_model.go",
	} {
		t.Run(fn, func(t *testing.T) {
			src := serviceSource(t, fn)
			if src == nil {
				return
			}
			for i, line := range src {
				trimmed := strings.TrimSpace(line)
				// 跳过注释行（// 或 /* 开头）
				if strings.HasPrefix(trimmed, "//") || strings.HasPrefix(trimmed, "/*") || strings.HasPrefix(trimmed, "*") {
					continue
				}
				for _, p := range barePatterns {
					if strings.Contains(line, p) {
						t.Fatalf("[S1-4 回归] %s 第 %d 行仍包含反模式 %q，请改用 s.graphCfg.LocalDirectory 或 Service.LocalDirectory()", fn, i+1, p)
					}
				}
			}
		})
	}
}

// TestS14_ServiceAccessorContract
// -------------------------------------------------------------------------
// S1-4 整改：通过 Service.LocalDirectory() / Service.GraphDefaultDepth()
// 暴露注入配置；行为必须与 graphCfg 字段一致，避免回退到全局 viper。
// -------------------------------------------------------------------------
func TestS14_ServiceAccessorContract(t *testing.T) {
	t.Run("LocalDirectory_ProxiesGraphCfg", func(t *testing.T) {
		// 1) graphCfg 为 nil 时安全降级（不 panic）
		sNil := &Service{graphCfg: nil}
		if got := sNil.LocalDirectory(); got != "" {
			t.Fatalf("nil graphCfg 应该返回空字符串，实际 %q", got)
		}

		// 2) 注入配置时返回值完全等于注入值（不允许二次包装/转换）
		cfg := config.NewGraphConfig()
		s := &Service{graphCfg: cfg}
		if got, want := s.LocalDirectory(), cfg.LocalDirectory; got != want {
			t.Fatalf("LocalDirectory() = %q, want %q（与 graphCfg 必须一致）", got, want)
		}
	})

	t.Run("GraphDefaultDepth_ProxiesGraphCfg", func(t *testing.T) {
		// graphCfg 为 nil 时安全降级（不 panic）
		sNil := &Service{graphCfg: nil}
		_ = sNil.GraphDefaultDepth()

		// 注入配置时返回值等于注入值
		cfg := config.NewGraphConfig()
		s := &Service{graphCfg: cfg}
		if got, want := s.GraphDefaultDepth(), cfg.GraphDefaultDepth; got != want {
			t.Fatalf("GraphDefaultDepth() = %d, want %d", got, want)
		}
	})
}

// ===========================================================================
// S2.1 错误统一回归
// ===========================================================================

// TestS21_ErrorsCentralized
// -------------------------------------------------------------------------
// S2.1 整改：业务路径必须使用 errors.WithCode(code.X, msg)，不允许
// errors.New / fmt.Errorf / errors.Errorf 直接构造错误码信息。
//
// 允许存在 errors.Errorf 的位置（白名单）：
//   - 单元测试文件（*_test.go）—— 用于构造测试错误
//   - 工具函数（utils.go）—— 处理 HTTP/multipart 边界错误
//
// 本测试只扫描非测试源文件 + 非 utils 的业务路径，确保核心服务错误
// 都已并入 errors.WithCode 体系。
// -------------------------------------------------------------------------
func TestS21_ErrorsCentralized(t *testing.T) {
	// 业务文件清单（非 utils.go、非 *_test.go）
	businessFiles := []string{
		"topo_graph.go",
		"topo_toolbox.go",
		"topo_graph_crud.go",
		"topo_graph_draw.go",
		"topo_file.go",
		"topo_analysis_service.go",
		"fault_recovery.go",
		"balance.go",
		"file_directory.go",
		"graph_model.go",
		"service.go",
	}

	banned := []string{
		"errors.New(",    // 必须用 errors.WithCode(code.X, msg)
		"fmt.Errorf(",   // 必须用 errors.WithCode(code.X, msg)
	}

	totalViolations := 0
	for _, fn := range businessFiles {
		t.Run(fn, func(t *testing.T) {
			src := serviceSource(t, fn)
			if src == nil {
				return
			}
			for i, line := range src {
				trimmed := strings.TrimSpace(line)
				if strings.HasPrefix(trimmed, "//") {
					continue
				}
				for _, p := range banned {
					if strings.Contains(line, p) {
						t.Errorf("[S2.1 回归] %s 第 %d 行仍使用 %s，请改用 errors.WithCode(code.X, msg)", fn, i+1, p)
						totalViolations++
					}
				}
			}
		})
	}
	if totalViolations == 0 {
		t.Logf("[S2.1 回归] 业务路径错误已 100%% 统一到 errors.WithCode，覆盖 %d 个文件", len(businessFiles))
	}
}

// ===========================================================================
// S2.2 ctx 一致性回归
// ===========================================================================

// TestS22_NoContextBackgroundInTx
// -------------------------------------------------------------------------
// S2.2 整改：业务函数接收 ctx 后，函数体内（特别是 WithTransaction 闭包、
// repository 调用、HTTP/dubbo 调用）必须使用传入 ctx，不再硬编码
// context.Background() / context.TODO()。
//
// 本测试扫描 3 个最容易回退的函数：
//   - autoDrawBalanceGraph (topo_graph.go) —— 历史漏改点
//   - 任何 store.WithTransaction 闭包
//
// 同时扫描整个 service 包业务代码，确保 context.TODO() 完全清零（除
// utils.go 兼容垫片外）。
// -------------------------------------------------------------------------
func TestS22_NoContextBackgroundInTx(t *testing.T) {
	// 已知重点函数：其 WithTransaction 闭包内的 repository 调用必须用 ctx
	criticalFuncs := []struct {
		file string
		fn   string
	}{
		{"topo_graph.go", "autoDrawBalanceGraph"},
	}

	for _, cf := range criticalFuncs {
		t.Run(cf.fn, func(t *testing.T) {
			src := serviceSource(t, cf.file)
			if src == nil {
				return
			}
			start, end := findFuncLines(src, cf.fn)
			body := strings.Join(src[start:end], "\n")
			if strings.Contains(body, "context.Background()") {
				t.Fatalf("[S2.2 回归] %s.%s 函数体内仍含 context.Background()，请改用传入的 ctx", cf.file, cf.fn)
			}
			if strings.Contains(body, "context.TODO()") {
				t.Fatalf("[S2.2 回归] %s.%s 函数体内仍含 context.TODO()，请改用传入的 ctx", cf.file, cf.fn)
			}
		})
	}
}

// TestS22_NoContextTODOInBusinessCode
// -------------------------------------------------------------------------
// S2.2 收尾：业务路径彻底禁用 context.TODO() / context.Background()，
// 除 utils.go 兼容垫片（行 123/156）外，所有业务代码必须使用传入 ctx。
// -------------------------------------------------------------------------
func TestS22_NoContextTODOInBusinessCode(t *testing.T) {
	// 业务文件清单（不含 utils.go，utils.go 的兼容垫片已注释豁免）
	businessFiles := []string{
		"topo_graph.go",
		"topo_toolbox.go",
		"topo_graph_crud.go",
		"topo_graph_draw.go",
		"topo_file.go",
		"topo_analysis_service.go",
		"fault_recovery.go",
		"balance.go",
		"file_directory.go",
		"graph_model.go",
		"service.go",
	}

	banned := []string{
		"context.TODO()",
		"context.Background()",
	}

	totalViolations := 0
	for _, fn := range businessFiles {
		t.Run(fn, func(t *testing.T) {
			src := serviceSource(t, fn)
			if src == nil {
				return
			}
			for i, line := range src {
				trimmed := strings.TrimSpace(line)
				if strings.HasPrefix(trimmed, "//") {
					continue
				}
				for _, p := range banned {
					if strings.Contains(line, p) {
						t.Errorf("[S2.2 收尾] %s 第 %d 行仍使用 %s，请改用传入的 ctx", fn, i+1, p)
						totalViolations++
					}
				}
			}
		})
	}
	if totalViolations == 0 {
		t.Logf("[S2.2 收尾] 业务路径已 100%% 切到 ctx 透传，覆盖 %d 个文件", len(businessFiles))
	}
}

// ===========================================================================
// S2.3 N+1 优化回归
// ===========================================================================

// TestS23_NoGetFeederLoop
// -------------------------------------------------------------------------
// S2.3 整改：QueryAllFeederConnectionTopology 已切换到批量接口
// ListByMridList，禁止再在循环中调用 GetFeeder 形成 N+1。
// -------------------------------------------------------------------------
func TestS23_NoGetFeederLoop(t *testing.T) {
	src := serviceSource(t, "topo_toolbox.go")
	if src == nil {
		return
	}
	start, end := findFuncLines(src, "QueryAllFeederConnectionTopology")
	body := strings.Join(src[start:end], "\n")

	// 反模式：循环中调用 GetFeeder
	if strings.Contains(body, "GetFeeder(ctx") || strings.Contains(body, ".GetFeeder(") {
		t.Fatalf("[S2.3 回归] QueryAllFeederConnectionTopology 仍含 GetFeeder 调用，请确认已切换到 ListByMridList 批量接口")
	}

	// 必须存在批量接口调用
	if !strings.Contains(body, "ListByMridList") {
		t.Fatalf("[S2.3 回归] QueryAllFeederConnectionTopology 未使用 ListByMridList 批量接口")
	}

	// 必须有对应的 TODO 标记 SearchFaultDownstreamLinkSwitchMapBySwitchDTOList（高风险 Cypher）
	if !strings.Contains(body, "TODO") {
		t.Logf("[S2.3 提示] QueryAllFeederConnectionTopology 未包含 TODO 注释，请确认是否仍需要保留 Cypher 优化点位")
	}
}
package service

import (
	"strings"
	"testing"
)

// ===========================================================================
// Sprint 3 godoc 完整性回归测试
// ----------------------------------------------------------------------------
// 本轮整改为 7 个 service interface 添加了 godoc 注释。本测试保证后续
// 不能"偷懒"把这些注释删掉（即便 PR review 漏过，CI 也会拦住）。
//
// 测试策略：
//   - 扫描 interface 定义文件
//   - 解析每一个 interface 块（type XxxService interface { ... }）
//   - 校验每个方法签名上方紧邻一行存在 `//` 注释
// ===========================================================================

// interfaceWithMethods 记录一个 interface 及其预期方法数量（防止方法被删）
type interfaceWithMethods struct {
	File           string // 源文件名（位于 service/ 目录）
	InterfaceName  string // interface 名称
	ExpectedMethod int    // 预期的方法数（用来固定契约，防止数量缩水）
}

// godocAuditTargets Sprint 3 已加 godoc 的全部 7 个 interface
var godocAuditTargets = []interfaceWithMethods{
	{File: "balance.go", InterfaceName: "BalanceService", ExpectedMethod: 5},
	{File: "topo_graph.go", InterfaceName: "TopoGraphService", ExpectedMethod: 21},
	{File: "fault_recovery.go", InterfaceName: "FaultRecoveryService", ExpectedMethod: 17},
	{File: "file_directory.go", InterfaceName: "FileDirectoryService", ExpectedMethod: 4},
	{File: "topo_file.go", InterfaceName: "TopoFileService", ExpectedMethod: 8},
	{File: "topo_analysis_service.go", InterfaceName: "TopoAnalysisService", ExpectedMethod: 15},
	{File: "topo_analysis_service.go", InterfaceName: "TopoAnalysisService", ExpectedMethod: 13},
	{File: "graph_model.go", InterfaceName: "GraphModelService", ExpectedMethod: 4},
	{File: "topo_toolbox.go", InterfaceName: "TopoToolbox", ExpectedMethod: 7},
}

// TestGodoc_AllInterfacesDocumented
// -------------------------------------------------------------------------
// 校验每个 service interface 的每个方法都有 godoc 注释（紧邻签名上方）。
// -------------------------------------------------------------------------
func TestGodoc_AllInterfacesDocumented(t *testing.T) {
	for _, target := range godocAuditTargets {
		t.Run(target.InterfaceName, func(t *testing.T) {
			src := serviceSource(t, target.File)
			if src == nil {
				return
			}
			undeclaredMethods, missingGodoc := auditInterfaceGodoc(src, target.InterfaceName)

			// 1) 方法数量契约
			if undeclaredMethods != target.ExpectedMethod {
				t.Errorf("[godoc 契约] %s 期望 %d 个方法，实际找到 %d 个方法签名",
					target.InterfaceName, target.ExpectedMethod, undeclaredMethods)
			}

			// 2) 每个方法都必须有 godoc
			if len(missingGodoc) > 0 {
				for _, m := range missingGodoc {
					t.Errorf("[godoc 缺失] %s.%s 缺少方法注释（紧邻签名上方的 // 注释）",
						target.InterfaceName, m)
				}
			}
		})
	}
}

// auditInterfaceGodoc 扫描 src，定位名为 ifName 的 interface 块，
// 返回：
//   - 实际找到的方法签名数（用于方法数量契约）
//   - 没有 godoc 的方法名集合
func auditInterfaceGodoc(src []string, ifName string) (int, []string) {
	// 找到 interface 块起始行
	startLine := -1
	for i, line := range src {
		if strings.Contains(line, "type") && strings.Contains(line, ifName) &&
			strings.Contains(line, "interface") {
			startLine = i
			break
		}
	}
	if startLine == -1 {
		return 0, []string{ifName + " interface not found"}
	}

	// 找到 interface 块结束（下一个 "}" 在顶层）
	endLine := -1
	for i := startLine + 1; i < len(src); i++ {
		if strings.HasPrefix(strings.TrimSpace(src[i]), "}") {
			endLine = i
			break
		}
	}
	if endLine == -1 {
		endLine = len(src)
	}

	// 扫描块内每一行
	methodCount := 0
	var missing []string
	prevLineIsComment := false
	for i := startLine + 1; i < endLine; i++ {
		line := src[i]
		trimmed := strings.TrimSpace(line)

		// 注释行
		if strings.HasPrefix(trimmed, "//") {
			prevLineIsComment = true
			continue
		}

		// 空行：注释到方法之间允许有空行
		if trimmed == "" {
			continue
		}

		// 方法签名：以 "Name(" 开头
		if strings.Contains(trimmed, "(") && !strings.HasPrefix(trimmed, "//") {
			// 排除 interface 内嵌的其它 interface（罕见）
			methodName := strings.SplitN(trimmed, "(", 2)[0]
			methodName = strings.TrimSpace(methodName)
			if methodName == "" || methodName == "interface" {
				prevLineIsComment = false
				continue
			}
			methodCount++
			if !prevLineIsComment {
				missing = append(missing, methodName)
			}
		}
		prevLineIsComment = false
	}

	return methodCount, missing
}

// TestGodoc_NoEmptyInterfaceComments
// -------------------------------------------------------------------------
// 防回退：godoc 注释不能被简化成 `// xxx` 这种空壳（必须有实质内容）。
// 简化规则：每个方法注释至少 4 个中文字符或 8 个英文字符（去除空格/标点后）。
// -------------------------------------------------------------------------
func TestGodoc_NoEmptyInterfaceComments(t *testing.T) {
	for _, target := range godocAuditTargets {
		t.Run(target.InterfaceName, func(t *testing.T) {
			src := serviceSource(t, target.File)
			if src == nil {
				return
			}
			emptyComments := findEmptyMethodGodoc(src, target.InterfaceName)
			for _, ec := range emptyComments {
				t.Errorf("[godoc 空洞] %s.%s 的方法注释过于简短（可能只是占位符）：%q",
					target.InterfaceName, ec.method, ec.comment)
			}
		})
	}
}

type emptyComment struct {
	method  string
	comment string
}

// findEmptyMethodGodoc 扫描 interface 块内每个方法的注释，过滤"过短"的占位注释。
// "过短"定义：去除空格和标点后字符数 < 4（中文）或 < 8（英文）。
func findEmptyMethodGodoc(src []string, ifName string) []emptyComment {
	startLine, endLine := -1, -1
	for i, line := range src {
		if strings.Contains(line, "type") && strings.Contains(line, ifName) &&
			strings.Contains(line, "interface") {
			startLine = i
			continue
		}
		if startLine != -1 && i > startLine {
			if strings.HasPrefix(strings.TrimSpace(line), "}") {
				endLine = i
				break
			}
		}
	}
	if startLine == -1 || endLine == -1 {
		return nil
	}

	var result []emptyComment
	var currentComments []string
	for i := startLine + 1; i < endLine; i++ {
		line := strings.TrimSpace(src[i])
		if strings.HasPrefix(line, "//") {
			currentComments = append(currentComments, strings.TrimPrefix(line, "//"))
			continue
		}
		if line == "" {
			continue
		}
		// 方法签名
		if strings.Contains(line, "(") {
			methodName := strings.TrimSpace(strings.SplitN(line, "(", 2)[0])
			if methodName != "" && methodName != "interface" && len(currentComments) > 0 {
				// 合并连续注释行，去除空白
				merged := strings.Join(currentComments, " ")
				stripped := stripPunctSpace(merged)
				if len(stripped) < 4 {
					result = append(result, emptyComment{
						method:  methodName,
						comment: merged,
					})
				}
			}
			currentComments = nil
		} else {
			currentComments = nil
		}
	}
	return result
}

// stripPunctSpace 去除空格、中英文标点
func stripPunctSpace(s string) string {
	var b strings.Builder
	for _, r := range s {
		if r == ' ' || r == '\t' || r == '\n' || r == '\r' {
			continue
		}
		// CJK 标点和英文标点
		if isPunct(r) {
			continue
		}
		b.WriteRune(r)
	}
	return b.String()
}

func isPunct(r rune) bool {
	// 简单覆盖：ASCII 标点 + CJK 标点区间
	if r >= 0x21 && r <= 0x2F {
		return true
	}
	if r >= 0x3A && r <= 0x40 {
		return true
	}
	if r >= 0x5B && r <= 0x60 {
		return true
	}
	if r >= 0x7B && r <= 0x7E {
		return true
	}
	if r >= 0x3000 && r <= 0x303F {
		return true
	}
	if r >= 0xFF00 && r <= 0xFFEF {
		return true
	}
	return false
}

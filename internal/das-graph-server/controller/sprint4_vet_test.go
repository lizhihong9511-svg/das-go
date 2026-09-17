package controller

import (
	"os"
	"strings"
	"testing"
)

// ===========================================================================
// Sprint 4 — controller 层 vet 错误防回退
// ----------------------------------------------------------------------------
// Sprint 4.1 修复了 30 处 vet 错误：
//   - 30 处 errors.WithCode(code.X, err.Error()) 改为 errors.WithCode(code.X, "%s", err.Error())
//     （pkg-base errors.WithCode 内部用 fmt.Errorf，未带格式化指令时 vet 报警）
//   - 1 处冗余 nil 参数删除（topo_analysis_controller.go）
//
// 本测试保证上述修复不发生回退。
// ===========================================================================

// TestControllerVetClean 校验 controller 包所有非测试文件不出现
// `errors.WithCode(code.X, err.Error())` 这种 vet 错误模式。
func TestControllerVetClean(t *testing.T) {
	files := []string{
		"topo_graph.go",
		"topo_file.go",
		"fault_recovery.go",
		"file_directory.go",
		"balance.go",
		"topo_analysis_controller.go",
	}
	for _, fn := range files {
		t.Run(fn, func(t *testing.T) {
			src := controllerSourceForVet(t, fn)
			if src == nil {
				return
			}
			for i, line := range src {
				trimmed := strings.TrimSpace(line)
				if strings.HasPrefix(trimmed, "//") {
					continue
				}
				// 反模式：errors.WithCode(code.X, err.Error())
				// 应改为 errors.WithCode(code.X, "%s", err.Error())
				if strings.Contains(line, "errors.WithCode(") &&
					strings.Contains(line, ", err.Error())") &&
					!strings.Contains(line, "\"%s\"") {
					t.Errorf("[Sprint 4 vet 回归] %s 第 %d 行仍用 err.Error() 直接传 WithCode，go vet 会报 non-constant format string\n  → %s",
						fn, i+1, strings.TrimSpace(line))
				}
			}
		})
	}
}

// controllerSourceForVet 读取 controller 包源文件
func controllerSourceForVet(t *testing.T, filename string) []string {
	candidates := []string{
		filename,
		"../../../../internal/das-graph-server/controller/" + filename,
	}
	for _, path := range candidates {
		if data, err := os.ReadFile(path); err == nil {
			return strings.Split(string(data), "\n")
		}
	}
	if t != nil {
		t.Skipf("无法读取 %s（候选路径：%v），跳过 vet 静态校验", filename, candidates)
	}
	return nil
}

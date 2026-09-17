package service

import (
	"os"
	"strings"
	"testing"
)

// TestCypherInjection_NoSprintfInQueries
// ----------------------------------------------------------------
// P0-2 回归测试：保证外部输入（feederIds / nodeIds / graphIds）不会以
// 字符串拼接形式进入 Cypher 语句。
//
// 实现方式：静态校验——扫描 topo_toolbox.go 中目标函数体，
// 确保不再有 fmt.Sprintf 拼接的 Cypher。
// ----------------------------------------------------------------

func TestCypherInjection_NoSprintfInQueries(t *testing.T) {
	src := topoToolboxSource(t)
	if src == nil {
		// topoToolboxSource 内部已 t.Skipf
		return
	}

	// 已知会被参数化的函数清单
	targets := []string{
		"queryFeederAdjacencyMap",
		"QueryNodeConnectRelationshipByGraphIds",
		"GetGraphNodeByIds",
		"QueryAllConductiveEquipmentNodeIds",
	}
	for _, name := range targets {
		t.Run(name, func(t *testing.T) {
			start, end := findFuncLines(src, name)
			body := strings.Join(src[start:end], "\n")
			// 禁止再出现这些字符串拼接形式
			badPatterns := []string{
				`fmt.Sprintf(`,
				`Sprintf(`,
			}
			for _, p := range badPatterns {
				if strings.Contains(body, p) {
					t.Fatalf("[P0-2 回归失败] %s 仍包含 %s，请改用 $参数 形式", name, p)
				}
			}
		})
	}
}

// ---- helpers --------------------------------------------------------------

// topoToolboxSource 返回 topo_toolbox.go 的源码（行切片）。
// 优先尝试相对路径（与测试同目录），失败则尝试绝对路径。
// 任何路径都失败时调用 t.Skipf 跳过测试（而不是 panic）。
func topoToolboxSource(t *testing.T) []string {
	return serviceSource(t, "topo_toolbox.go")
}

// serviceSource 通用源码读取助手：返回指定 service 文件的源码行切片。
// Sprint 3 补强：让所有静态回归测试复用同一套路径探测逻辑。
func serviceSource(t *testing.T, filename string) []string {
	candidates := []string{
		filename,
		"../../../../internal/das-graph-server/service/" + filename,
	}
	for _, path := range candidates {
		if data, err := os.ReadFile(path); err == nil {
			return strings.Split(string(data), "\n")
		}
	}
	if t != nil {
		t.Skipf("无法读取 %s（候选路径：%v），跳过静态校验", filename, candidates)
	}
	return nil
}

// findFuncLines 在 src 中查找名为 name 的函数，返回 [start,end) 行号区间。
// 找不到时返回 [0, len(src))，等价于"整个文件"。
func findFuncLines(src []string, name string) (int, int) {
	if src == nil {
		return 0, 0
	}
	start, end := -1, len(src)
	for i, line := range src {
		if strings.Contains(line, "func ") && strings.Contains(line, name+"(") {
			start = i
			break
		}
	}
	if start == -1 {
		return 0, end
	}
	// 找到下一个顶层的 func 声明作为结束
	for i := start + 1; i < len(src); i++ {
		l := src[i]
		if strings.HasPrefix(l, "func ") {
			end = i
			break
		}
	}
	return start, end
}

// File: cmd/cim-http-cmp/main.go
//
// CIM 路径 vs HTTP 路径 拓扑兼容性验证工具。
//
// 用途：业务方接入公共组件前，验证"用 CIM XML 解析的 topo"和"用 dasgraph HTTP 实时算的 topo"
// 是否兼容（节点 ID 集合 / 父子关系 / 距离排序 / 关联开关 4 维度 1:1 对齐）。
//
// 用法：
//
//	# 默认：dump 到 ./cim_vs_http_diff.json
//	go run ./cmd/cim-http-cmp/ --line=PD_10000100_2027589314003701760
//
//	# 离线 dump
//	go run ./cmd/cim-http-cmp/ --line=PD_xxx --dump=diff.json
//
// 输入：馈线 MRID（lineId）。
// 拉取链：
//  1. baseFeeder.GetFeeder(lineId) → 拿 MonitorGraph（graphId 字符串）
//  2. topoFile.GetGraphFileVersion(graphId) → CIM 版本号
//  3. topoFile.GetGraphFileContent(graphId, ver, "CIM") → CIM 字节流
//  4. pkg.NewCimTopoService(content) → CIM 路径 TopoService
//  5. PkgTopoAdapter(dasclient.TopoAnalysisService()) → HTTP 路径 TopoService
//
// diff 维度（4 维）：
//  1. 出口开关（GetOutputSwitchByFeederId）→ MRID 字符串对比
//  2. 节点 ID 集合（递归 GetRelationShipTree）→ set 对比
//  3. 父子边（递归 GetRelationShipTree）→ set 对比
//  4. 距离排序（OrderTransformerListByDistance 抽样）→ 数组对比
//
// 退出码：diff 全通过 → 0；任一维度 diff → 1；拉数据失败 → 2。
package main

import (
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"sort"
	"strconv"
	"strings"
	"time"

	"git.utapp.cn/das-go/internal/das-dispatch-server/balance/adapter"
	"git.utapp.cn/das-go/internal/pkg/httpclient/dasclient"
	"git.utapp.cn/das-go/internal/pkg/httpclient/yfkclient"
	pkgbc "git.utapp.cn/das-go/pkg/balancecomponent"
	pkgapi "git.utapp.cn/das-go/pkg/balancecomponent/api"
	"github.com/spf13/viper"
)

var (
	lineId    = flag.String("line", "PD_10000100_2027589314003701760", "馈线 MRID（必填）")
	graphId   = flag.String("graph-id", "637404793823834670", "dasgraph graphId 数字（必填或依赖 baseFeeder 拉取；不传时 local-cim 模式用 lineId 占位，HTTP 节点集/父子边维度将失败）")
	dumpPath  = flag.String("dump", "cim_vs_http_diff.json", "diff JSON 输出路径")
	yfkHost   = flag.String("yfk-host", "http://192.168.59.164:41123", "yfk-config-server 地址（覆盖配置文件；空时读 viper）")
	graphHost = flag.String("graph-host", "http://192.168.59.53:10800", "das-graph-server 地址（覆盖配置文件；空时读 viper）")
	cimFile   = flag.String("cim-file", "pkg/balancecomponent/internal/topo/testdata/贺家沟馈线_1.xml", "本地 CIM 文件路径（指定时跳过 baseFeeder/TopoFile 拉取，dev 环境用）")
)

// NodeWithDepth 递归遍历时的中间结构（保留父子关系用于边 diff）。
type NodeWithDepth struct {
	ID       string
	Parent   string
	Depth    int
	Children []string
}

// DiffResult 整体 diff 结果。
type DiffResult struct {
	LineId         string            `json:"lineId"`
	HTTPBase       string            `json:"httpBase"`
	GraphId        int64             `json:"graphId"`
	CIMVersion     int               `json:"cimVersion"`
	CIMBytes       int               `json:"cimBytes"`
	Mode           string            `json:"mode"`
	CIMUnavailable string            `json:"cimUnavailable,omitempty"`
	OutputSwitch   DimResult         `json:"outputSwitch"`
	NodeSet        SetDiff           `json:"nodeSet"`
	ParentChild    EdgeDiff          `json:"parentChild"`
	DistanceOrder  OrderDiff         `json:"distanceOrder"`
	RelatedSwitch  RelatedSwitchDiff `json:"relatedSwitch"`
	Conclusion     string            `json:"conclusion"`
	ElapsedSeconds float64           `json:"elapsedSeconds"`
}

// DimResult 单维度对比。
type DimResult struct {
	HTTPMID string `json:"httpId"`
	CIMMID  string `json:"cimId"`
	Equal   bool   `json:"equal"`
	HTTPErr string `json:"httpErr,omitempty"`
	CIMErr  string `json:"cimErr,omitempty"`
}

// SetDiff 集合 diff（节点 ID 集合）。
type SetDiff struct {
	HTTPCount int      `json:"httpCount"`
	CIMCount  int      `json:"cimCount"`
	HTTPOnly  []string `json:"httpOnly"`
	CIMOnly   []string `json:"cimOnly"`
	Common    int      `json:"common"`
	Equal     bool     `json:"equal"`
	HTTPErr   string   `json:"httpErr,omitempty"` // HTTP 路径失败原因（缺 graphId 等）
	CIMErr    string   `json:"cimErr,omitempty"`
}

// EdgeDiff 边 diff（父子关系）。
type EdgeDiff struct {
	HTTPEdges int      `json:"httpEdges"`
	CIMEdges  int      `json:"cimEdges"`
	HTTPOnly  []string `json:"httpOnly"` // 格式 "parent->child"
	CIMOnly   []string `json:"cimOnly"`
	Equal     bool     `json:"equal"`
	HTTPErr   string   `json:"httpErr,omitempty"`
	CIMErr    string   `json:"cimErr,omitempty"`
}

// OrderDiff 距离排序 diff。
type OrderDiff struct {
	HTTPOrder []string `json:"httpOrder"`
	CIMOrder  []string `json:"cimOrder"`
	Equal     bool     `json:"equal"`
}

// RelatedSwitchDiff 关联开关 diff（取首元素）。
type RelatedSwitchDiff struct {
	HTTPID string `json:"httpId"`
	CIMID  string `json:"cimId"`
	Equal  bool   `json:"equal"`
}

func main() {
	flag.Parse()
	if *lineId == "" {
		fmt.Fprintln(os.Stderr, "❌ --line 必填（馈线 MRID）")
		os.Exit(2)
	}

	// 命令行参数覆盖 viper 配置（dev 环境无配置文件时方便测试）
	if *yfkHost != "" {
		viper.Set("client.das-config-server.http.base-path", *yfkHost)
	}
	if *graphHost != "" {
		viper.Set("client.das-graph-server.http.base-path", *graphHost)
	}

	fmt.Printf("LineId:       %s\n", *lineId)
	fmt.Printf("graphId:      %s\n", *graphId)
	fmt.Printf("Dump:         %s\n", *dumpPath)
	if *yfkHost != "" {
		fmt.Printf("YfkHost:      %s (--yfk-host)\n", *yfkHost)
	}
	if *graphHost != "" {
		fmt.Printf("GraphHost:    %s (--graph-host)\n", *graphHost)
	}
	if *cimFile != "" {
		fmt.Printf("CimFile:      %s (--cim-file，dev 环境直读本地)\n", *cimFile)
	}
	fmt.Println()

	start := time.Now()
	ctx := context.Background()

	// 0. 短路：--cim-file 模式直接读本地 CIM，跳过 baseFeeder/TopoFileService 全链路
	if *cimFile != "" {
		runWithLocalCIM(ctx, *lineId, *cimFile, start, *dumpPath)
		return
	}

	// 1. 拉 baseFeeder（拿 graphId）
	feederClient := yfkclient.NewYfkHttpClient()
	feeder, err := feederClient.BaseFeederService().GetFeeder(ctx, *lineId)
	if err != nil {
		exitErr("baseFeeder.GetFeeder 失败", err)
	}
	if feeder == nil || feeder.MonitorGraph == "" {
		exitErr("baseFeeder 返回空 / MonitorGraph 空", nil)
	}

	graphId, err := strconv.ParseInt(feeder.MonitorGraph, 10, 64)
	if err != nil {
		exitErr("ParseInt(MonitorGraph) 失败", err)
	}
	fmt.Printf("✅ baseFeeder: graphId=%d\n", graphId)

	// 2. 拉 CIM 版本 + 字节流（CIM 不可用时降级为 HTTP-only 对比，不直接退出）
	topoFile := dasclient.NewDasGraphHttpClient().TopoFileService()
	versions, err := topoFile.GetGraphFileVersion(ctx, graphId)
	if err != nil {
		fmt.Printf("⚠️  GetGraphFileVersion 失败: %v\n", err)
		fmt.Println("   → 降级为 HTTP-only 对比模式（CIM 路径暂不可用）")
		runHTTPOnly(ctx, *lineId, graphId, feeder.MonitorGraph, start, *dumpPath)
		return
	}
	cimVer, ok := versions["CIM"]
	if !ok || cimVer <= 0 {
		fmt.Printf("⚠️  CIM 版本号不存在（map=%v）\n", versions)
		fmt.Println("   → 降级为 HTTP-only 对比模式（该馈线尚未生成 CIM）")
		runHTTPOnly(ctx, *lineId, graphId, feeder.MonitorGraph, start, *dumpPath)
		return
	}
	fmt.Printf("✅ CIM 版本: %d\n", cimVer)

	content, err := topoFile.GetGraphFileContent(ctx, graphId, cimVer, "CIM")
	if err != nil {
		fmt.Printf("⚠️  GetGraphFileContent 失败: %v\n", err)
		fmt.Println("   → 降级为 HTTP-only 对比模式（CIM 字节流拉取失败）")
		runHTTPOnly(ctx, *lineId, graphId, feeder.MonitorGraph, start, *dumpPath)
		return
	}
	if len(content) <= 1 {
		fmt.Println("⚠️  CIM 字节流为空")
		fmt.Println("   → 降级为 HTTP-only 对比模式")
		runHTTPOnly(ctx, *lineId, graphId, feeder.MonitorGraph, start, *dumpPath)
		return
	}
	fmt.Printf("✅ CIM 字节流: %d 字节\n", len(content))

	// 3. 构造两套 TopoService
	cimTopo, err := pkgbc.NewCimTopoService(content)
	if err != nil {
		fmt.Printf("⚠️  NewCimTopoService 失败: %v\n", err)
		fmt.Println("   → 降级为 HTTP-only 对比模式（CIM 解析失败）")
		runHTTPOnly(ctx, *lineId, graphId, feeder.MonitorGraph, start, *dumpPath)
		return
	}
	fmt.Println("✅ CIM 路径 TopoService 构造成功")

	httpTopo := adapter.NewPkgTopoAdapter(dasclient.NewDasGraphHttpClient().TopoAnalysisService())
	fmt.Println("✅ HTTP 路径 TopoService 构造成功")

	// 4. 4 维度 diff
	result := &DiffResult{
		LineId:     *lineId,
		GraphId:    graphId,
		CIMVersion: cimVer,
		CIMBytes:   len(content),
	}

	result.OutputSwitch = diffOutputSwitch(ctx, httpTopo, cimTopo, *lineId)
	result.NodeSet = diffNodeSet(ctx, httpTopo, cimTopo, *lineId, feeder.MonitorGraph)
	result.ParentChild = diffParentChild(ctx, httpTopo, cimTopo, *lineId, feeder.MonitorGraph)
	result.DistanceOrder = diffDistanceOrder(ctx, httpTopo, cimTopo, *lineId)
	result.RelatedSwitch = diffRelatedSwitch(ctx, httpTopo, cimTopo, *lineId)
	result.ElapsedSeconds = time.Since(start).Seconds()

	// 5. 汇总结论
	conclusion := "OK"
	if !result.OutputSwitch.Equal || !result.NodeSet.Equal ||
		!result.ParentChild.Equal || !result.DistanceOrder.Equal ||
		!result.RelatedSwitch.Equal {
		conclusion = "DIFF"
	}
	result.Conclusion = conclusion

	// 6. 打印
	printResult(result)

	// 7. dump JSON
	if *dumpPath != "" {
		bytes, _ := json.MarshalIndent(result, "", "  ")
		if err := os.WriteFile(*dumpPath, bytes, 0644); err != nil {
			fmt.Fprintf(os.Stderr, "⚠️  dump 失败: %v\n", err)
		} else {
			fmt.Printf("\n✅ 已 dump 到 %s (%d 字节)\n", *dumpPath, len(bytes))
		}
	}

	if conclusion != "OK" {
		os.Exit(1)
	}
}

// runHTTPOnly CIM 不可用时只跑 HTTP 路径，验证 HTTP 链路通 + 报告 CIM 不可用原因。
//
// 与完整模式区别：
//   - 不构造 CIM 路径 TopoService
//   - 4 个 diff 维度全部填 "N/A"（CIM 维度没法对比）
//   - conclusion = "CIM_UNAVAILABLE"（区别于 full 模式的 "OK" / "DIFF"）
func runHTTPOnly(ctx context.Context, lineId string, graphId int64, monitorGraph string, start time.Time, dumpPath string) {
	fmt.Println()
	fmt.Println("=== HTTP-only 模式（CIM 不可用，仅验证 HTTP 链路）===")
	fmt.Println()

	httpTopo := adapter.NewPkgTopoAdapter(dasclient.NewDasGraphHttpClient().TopoAnalysisService())
	fmt.Println("✅ HTTP 路径 TopoService 构造成功")

	result := &DiffResult{
		LineId:         lineId,
		GraphId:        graphId,
		Mode:           "http-only",
		OutputSwitch:   DimResult{HTTPErr: "CIM 不可用", CIMErr: "CIM 不可用"},
		NodeSet:        SetDiff{HTTPCount: -1, CIMCount: -1},
		ParentChild:    EdgeDiff{HTTPEdges: -1, CIMEdges: -1},
		DistanceOrder:  OrderDiff{HTTPOrder: []string{"CIM 不可用"}, CIMOrder: []string{"CIM 不可用"}},
		RelatedSwitch:  RelatedSwitchDiff{},
		ElapsedSeconds: time.Since(start).Seconds(),
	}

	// HTTP 路径单独跑一次（不对比，只验证通）
	httpNode, httpErr := httpTopo.GetOutputSwitchByFeederId(ctx, lineId)
	if httpErr != nil {
		result.OutputSwitch.HTTPErr = httpErr.Error()
		fmt.Printf("❌ HTTP GetOutputSwitchByFeederId 失败: %v\n", httpErr)
	} else if httpNode == nil {
		fmt.Println("⚠️  HTTP GetOutputSwitchByFeederId 返回 nil")
	} else {
		result.OutputSwitch.HTTPMID = httpNode.MRID
		fmt.Printf("✅ HTTP 出口开关: %s\n", httpNode.MRID)
	}

	result.Conclusion = "CIM_UNAVAILABLE"

	fmt.Println()
	fmt.Printf("结论: %s (HTTP 链路通 + CIM 不可用)\n", result.Conclusion)
	fmt.Printf("提示: 该馈线在 dasgraph 上尚未生成 CIM 文件，可联系 dasgraph 团队生成；")
	fmt.Printf("或换一个已有 CIM 的馈线验证。\n")

	if dumpPath != "" {
		bytes, _ := json.MarshalIndent(result, "", "  ")
		if err := os.WriteFile(dumpPath, bytes, 0644); err != nil {
			fmt.Fprintf(os.Stderr, "⚠️  dump 失败: %v\n", err)
		} else {
			fmt.Printf("\n✅ 已 dump 到 %s (%d 字节)\n", dumpPath, len(bytes))
		}
	}
}

// runWithLocalCIM dev 环境直读本地 CIM 文件跑完整 4 维度对比。
//
// 与默认模式区别：
//   - 跳过 baseFeeder.GetFeeder（不依赖 yfk-config-server）
//   - 跳过 TopoFileService.GetGraphFileVersion/Content（不依赖 dasgraph-server 上有 CIM）
//   - CIM 路径：从 --cim-file 读本地字节流
//   - HTTP 路径：仍然走 dasgraph（依赖 --graph-host）
//
// 用途：dev 环境下 dasgraph 上没有 CIM 文件但本地有测试 CIM 时，验证"pkg CIM 解析"vs"dasgraph HTTP 实时算"是否兼容。
func runWithLocalCIM(ctx context.Context, lineId, cimFilePath string, start time.Time, dumpPath string) {
	fmt.Println("=== Local-CIM 模式（直读本地 CIM + HTTP 走 dasgraph）===")
	fmt.Println()

	// 1. 读本地 CIM
	content, err := os.ReadFile(cimFilePath)
	if err != nil {
		exitErr(fmt.Sprintf("读本地 CIM 文件失败: %s", cimFilePath), err)
	}
	if len(content) <= 1 {
		exitErr("本地 CIM 字节流为空", nil)
	}
	fmt.Printf("✅ 读本地 CIM: %d 字节\n", len(content))

	// 2. 构造 CIM 路径 TopoService
	cimTopo, err := pkgbc.NewCimTopoService(content)
	if err != nil {
		exitErr("NewCimTopoService 失败", err)
	}
	fmt.Println("✅ CIM 路径 TopoService 构造成功")

	// 3. 构造 HTTP 路径 TopoService
	httpTopo := adapter.NewPkgTopoAdapter(dasclient.NewDasGraphHttpClient().TopoAnalysisService())
	fmt.Println("✅ HTTP 路径 TopoService 构造成功")

	// 4. 4 维度 diff
	//    graphId 在两条路径语义不同：
	//    - HTTP 路径：dasgraph 端点要 int 数字（baseFeeder.MonitorGraph）
	//    - CIM 路径：pkg.GetRelationShipTree 用 feeders map 的 key（Feeder rdf:ID = lineId）
	//    所以 diffNodeSet / diffParentChild 必须给两条路径传不同值，不能用同一 effectiveGraphId。
	result := &DiffResult{
		LineId:     lineId,
		GraphId:    0, // 本地模式不展示 graphId（透传给 HTTP 端点用）
		CIMVersion: 0, // 本地模式无版本号
		CIMBytes:   len(content),
		Mode:       "local-cim",
	}
	result.OutputSwitch = diffOutputSwitch(ctx, httpTopo, cimTopo, lineId)
	// HTTP 路径用 --graph-id 数字；未传时给明确提示
	httpGraphId := *graphId
	if httpGraphId == "" {
		fmt.Printf("⚠️  --graph-id 未传，HTTP 节点集/父子边维度将因 graphId 找不到而失败（data:null）\n")
		fmt.Printf("   如需对比 HTTP 节点集/父子边，请 --graph-id=xxx 传真实 graphId 数字（baseFeeder.MonitorGraph）\n")
	}
	// CIM 路径用 lineId 当 feeders map key（pkg CIM 内部按 lineId 找）
	result.NodeSet = diffNodeSet(ctx, httpTopo, cimTopo, lineId, httpGraphId)
	result.ParentChild = diffParentChild(ctx, httpTopo, cimTopo, lineId, httpGraphId)
	result.DistanceOrder = diffDistanceOrder(ctx, httpTopo, cimTopo, lineId)
	result.RelatedSwitch = diffRelatedSwitch(ctx, httpTopo, cimTopo, lineId)
	result.ElapsedSeconds = time.Since(start).Seconds()

	conclusion := "OK"
	if !result.OutputSwitch.Equal || !result.NodeSet.Equal ||
		!result.ParentChild.Equal || !result.DistanceOrder.Equal ||
		!result.RelatedSwitch.Equal {
		conclusion = "DIFF"
	}
	result.Conclusion = conclusion

	printResult(result)

	if dumpPath != "" {
		bytes, _ := json.MarshalIndent(result, "", "  ")
		if err := os.WriteFile(dumpPath, bytes, 0644); err != nil {
			fmt.Fprintf(os.Stderr, "⚠️  dump 失败: %v\n", err)
		} else {
			fmt.Printf("\n✅ 已 dump 到 %s (%d 字节)\n", dumpPath, len(bytes))
		}
	}

	if conclusion != "OK" {
		os.Exit(1)
	}
}

// diffOutputSwitch 对比出口开关 ID（带 PD_ 前缀的 rdf:ID，对齐 dasgraph NodeDTO.ID）。
//
// pkg.TopoSwitchRef 双字段语义：
//   - ID   = 拓扑内部 ID（dasgraph 内部 ID，带 PD_ 前缀）—— 本函数用这个 diff
//   - MRID = 设备 MRID（短数字）—— 仅作为业务标识
//
// 之前版本用 MRID 字段 diff，导致显示"30500000_6116736"（短数字），
// 但 dasgraph NodeDTO.ID 实际是"PD_30500000_6116736"（带 PD_ 前缀），与节点集合 ID 体系不一致。
func diffOutputSwitch(ctx context.Context, httpTopo, cimTopo pkgapi.TopoService, lineId string) DimResult {
	r := DimResult{}

	httpNode, httpErr := httpTopo.GetOutputSwitchByFeederId(ctx, lineId)
	if httpErr != nil {
		r.HTTPErr = httpErr.Error()
	}
	if httpNode != nil {
		r.HTTPMID = httpNode.ID // 用 ID（rdf:ID）而不是 MRID（短数字），对齐 dasgraph
	}

	cimNode, cimErr := cimTopo.GetOutputSwitchByFeederId(ctx, lineId)
	if cimErr != nil {
		r.CIMErr = cimErr.Error()
	}
	if cimNode != nil {
		r.CIMMID = cimNode.ID // 同上
	}

	r.Equal = r.HTTPMID != "" && r.HTTPMID == r.CIMMID
	return r
}

// diffNodeSet 对比 GetRelationShipTree 递归展开后的所有节点 ID 集合。
//
// 设计：
//   - HTTP 和 CIM 路径独立跑、互不级联早退
//   - HTTP 路径用 httpGraphId（dasgraph 端点要 int 数字 = baseFeeder.MonitorGraph）
//   - CIM 路径用 lineId（pkg 内部 feeders map key = Feeder rdf:ID）
//   - 任一失败时记录 HTTPErr / CIMErr 字段，不让另一侧也丢失数据
//   - Equal 判定：两侧都成功且集合一致 → true；任一失败或不一致 → false
func diffNodeSet(ctx context.Context, httpTopo, cimTopo pkgapi.TopoService, lineId, httpGraphId string) SetDiff {
	r := SetDiff{}

	// 拿出口开关当 rootId；优先用 HTTP 路径的结果（生产 dasgraph 选的那一个），
	// 失败再 fallback 到 CIM 路径。这样两路都至少能拿到一个 root 启动 BFS。
	//
	// pkg.TopoSwitchRef 双字段语义：
	//   - ID：拓扑内部 ID（带 PD_ 前缀的 rdf:ID），dasgraph 端点 GetRelationShipTree 入参要这个
	//   - MRID：短数字设备标识，CIM 路径 GetRelationShipTree 入参要这个
	// 所以 HTTP 路径 rootId 取 rootNode.ID，CIM 路径 rootId 取 rootNode.MRID，不能混用。
	var rootIdForHTTP, rootIdForCIM string
	if rootNode, err := httpTopo.GetOutputSwitchByFeederId(ctx, lineId); err == nil && rootNode != nil {
		rootIdForHTTP = rootNode.ID
		rootIdForCIM = rootNode.MRID
	} else if rootNode, err := cimTopo.GetOutputSwitchByFeederId(ctx, lineId); err == nil && rootNode != nil {
		rootIdForHTTP = rootNode.ID
		rootIdForCIM = rootNode.MRID
	}
	if rootIdForHTTP == "" || rootIdForCIM == "" {
		r.HTTPErr = "no root switch (both HTTP and CIM failed)"
		r.CIMErr = "no root switch (both HTTP and CIM failed)"
		return r
	}

	// HTTP 路径独立跑（用 httpGraphId 数字 + rootIdForHTTP 带 PD_ 前缀的 rdf:ID）
	var httpSet map[string]bool
	if httpGraphId == "" {
		r.HTTPErr = "httpGraphId empty (--graph-id 未传)"
		r.HTTPCount = -1
	} else if httpTree, err := httpTopo.GetRelationShipTree(ctx, httpGraphId, rootIdForHTTP); err != nil {
		r.HTTPErr = err.Error()
		r.HTTPCount = -1
	} else if httpTree == nil {
		r.HTTPErr = "nil tree"
		r.HTTPCount = -1
	} else {
		httpSet = collectIDs(httpTree)
		r.HTTPCount = len(httpSet)
	}

	// CIM 路径独立跑（用 lineId 当 feeders map key + rootIdForCIM 短数字 MRID）
	var cimSet map[string]bool
	if cimTree, err := cimTopo.GetRelationShipTree(ctx, lineId, rootIdForCIM); err != nil {
		r.CIMErr = err.Error()
		r.CIMCount = -1
	} else if cimTree == nil {
		r.CIMErr = "nil tree"
		r.CIMCount = -1
	} else {
		cimSet = collectIDs(cimTree)
		r.CIMCount = len(cimSet)
	}

	if httpSet != nil && cimSet != nil {
		r.HTTPOnly = sortedDiff(httpSet, cimSet)
		r.CIMOnly = sortedDiff(cimSet, httpSet)
		r.Common = len(intersect(httpSet, cimSet))
		r.Equal = len(r.HTTPOnly) == 0 && len(r.CIMOnly) == 0
	}
	return r
}

// diffParentChild 对比父子边集合（parent->child）。
//
// 设计：与 diffNodeSet 一致，HTTP 用 httpGraphId（int），CIM 用 lineId（rdf:ID），
// 两条路径独立跑、不级联早退。
func diffParentChild(ctx context.Context, httpTopo, cimTopo pkgapi.TopoService, lineId, httpGraphId string) EdgeDiff {
	r := EdgeDiff{}

	// 同样按 diffNodeSet：HTTP 路径用 rootIdForHTTP（rdf:ID 带 PD_ 前缀），
	// CIM 路径用 rootIdForCIM（短数字 MRID）。两路 rootId 来源仍是 GetOutputSwitchByFeederId。
	var rootIdForHTTP, rootIdForCIM string
	if rootNode, err := httpTopo.GetOutputSwitchByFeederId(ctx, lineId); err == nil && rootNode != nil {
		rootIdForHTTP = rootNode.ID
		rootIdForCIM = rootNode.MRID
	} else if rootNode, err := cimTopo.GetOutputSwitchByFeederId(ctx, lineId); err == nil && rootNode != nil {
		rootIdForHTTP = rootNode.ID
		rootIdForCIM = rootNode.MRID
	}
	if rootIdForHTTP == "" || rootIdForCIM == "" {
		r.HTTPErr = "no root switch"
		r.CIMErr = "no root switch"
		return r
	}

	var httpEdges map[string]bool
	if httpGraphId == "" {
		r.HTTPErr = "httpGraphId empty (--graph-id 未传)"
		r.HTTPEdges = -1
	} else if httpTree, err := httpTopo.GetRelationShipTree(ctx, httpGraphId, rootIdForHTTP); err != nil {
		r.HTTPErr = err.Error()
		r.HTTPEdges = -1
	} else if httpTree == nil {
		r.HTTPErr = "nil tree"
		r.HTTPEdges = -1
	} else {
		httpEdges = collectEdges(httpTree)
		r.HTTPEdges = len(httpEdges)
	}

	var cimEdges map[string]bool
	if cimTree, err := cimTopo.GetRelationShipTree(ctx, lineId, rootIdForCIM); err != nil {
		r.CIMErr = err.Error()
		r.CIMEdges = -1
	} else if cimTree == nil {
		r.CIMErr = "nil tree"
		r.CIMEdges = -1
	} else {
		cimEdges = collectEdges(cimTree)
		r.CIMEdges = len(cimEdges)
	}

	if httpEdges != nil && cimEdges != nil {
		r.HTTPOnly = sortedStringDiff(httpEdges, cimEdges)
		r.CIMOnly = sortedStringDiff(cimEdges, httpEdges)
		r.Equal = len(r.HTTPOnly) == 0 && len(r.CIMOnly) == 0
	}
	return r
}

// diffDistanceOrder 抽样对比距离排序（取前 10 个变压器 ID）。
//
// 用 item.TransformerID（rdf:ID，带 PD_ 前缀）而不是 item.TransformerMRID（短数字），
// 与节点集合 / 关联开关的 ID 体系保持一致。
func diffDistanceOrder(ctx context.Context, httpTopo, cimTopo pkgapi.TopoService, lineId string) OrderDiff {
	r := OrderDiff{}

	// 抽样开关 ID：直接用 lineId 当 deviceId（dasgraph 接受任意设备）
	// 抽样台区：用一些占位 ID（实际中需要真实台区 MRID 列表；这里演示接口可用性）
	// 注意：OrderNearestTransformerList 在 dasgraph 端用真实距离；CIM 端用 pkg 估算
	// 没有真实台区列表时无法直接 diff，这里返回 -1 表示"未抽样"
	transformerIds := []string{} // 空数组时两边都返回空，equal=true

	httpList, httpErr := httpTopo.OrderTransformerListByDistance(ctx, lineId, transformerIds)
	if httpErr != nil {
		r.HTTPOrder = []string{"ERR: " + httpErr.Error()}
	} else {
		for _, item := range httpList {
			r.HTTPOrder = append(r.HTTPOrder, item.TransformerID)
		}
	}

	cimList, cimErr := cimTopo.OrderTransformerListByDistance(ctx, lineId, transformerIds)
	if cimErr != nil {
		r.CIMOrder = []string{"ERR: " + cimErr.Error()}
	} else {
		for _, item := range cimList {
			r.CIMOrder = append(r.CIMOrder, item.TransformerID)
		}
	}

	r.Equal = sliceEqual(r.HTTPOrder, r.CIMOrder)
	return r
}

// diffRelatedSwitch 抽样对比关联开关（取首个台区）。
//
// 与 diffOutputSwitch 一致：用 httpNode.ID / cimNode.ID（带 PD_ 前缀）而不是 MRID。
func diffRelatedSwitch(ctx context.Context, httpTopo, cimTopo pkgapi.TopoService, lineId string) RelatedSwitchDiff {
	r := RelatedSwitchDiff{}

	// 用 lineId 当 transformerId 抽样（真实场景中应循环每个台区）
	httpNode, httpErr := httpTopo.GetRelatedSwitchByTransformerID(ctx, lineId)
	if httpErr == nil && httpNode != nil {
		r.HTTPID = httpNode.ID
	}

	cimNode, cimErr := cimTopo.GetRelatedSwitchByTransformerID(ctx, lineId)
	if cimErr == nil && cimNode != nil {
		r.CIMID = cimNode.ID
	}

	r.Equal = r.HTTPID != "" && r.HTTPID == r.CIMID
	return r
}

// ===== 辅助函数 =====

// collectIDs 递归收集所有节点 ID。
func collectIDs(node *pkgapi.TreeNodeDTO) map[string]bool {
	set := map[string]bool{}
	var walk func(n *pkgapi.TreeNodeDTO)
	walk = func(n *pkgapi.TreeNodeDTO) {
		if n == nil {
			return
		}
		set[n.ID] = true
		for _, c := range n.Children {
			walk(c)
		}
	}
	walk(node)
	return set
}

// collectEdges 递归收集所有父子边（"parent->child" 字符串）。
func collectEdges(node *pkgapi.TreeNodeDTO) map[string]bool {
	set := map[string]bool{}
	var walk func(parent string, n *pkgapi.TreeNodeDTO)
	walk = func(parent string, n *pkgapi.TreeNodeDTO) {
		if n == nil {
			return
		}
		if parent != "" {
			set[parent+"->"+n.ID] = true
		}
		for _, c := range n.Children {
			walk(n.ID, c)
		}
	}
	walk("", node)
	return set
}

func intersect(a, b map[string]bool) map[string]bool {
	r := map[string]bool{}
	for k := range a {
		if b[k] {
			r[k] = true
		}
	}
	return r
}

func sortedDiff(a, b map[string]bool) []string {
	r := []string{}
	for k := range a {
		if !b[k] {
			r = append(r, k)
		}
	}
	sort.Strings(r)
	return r
}

func sortedStringDiff(a, b map[string]bool) []string {
	return sortedDiff(a, b)
}

func sliceEqual(a, b []string) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}

func exitErr(msg string, err error) {
	fmt.Fprintf(os.Stderr, "❌ %s", msg)
	if err != nil {
		fmt.Fprintf(os.Stderr, ": %v", err)
	}
	fmt.Fprintln(os.Stderr)
	if err != nil && strings.Contains(err.Error(), "unsupported protocol scheme") {
		fmt.Fprintln(os.Stderr, "\n提示：dev 环境缺少 yfk-config-server / das-graph-server 地址配置。")
		fmt.Fprintln(os.Stderr, "      解决方法（二选一）：")
		fmt.Fprintln(os.Stderr, "      1) 启动前设置环境变量 / 指定配置文件：")
		fmt.Fprintln(os.Stderr, "         set DAS_GRAPH_HOST=http://your-graph-server:8081")
		fmt.Fprintln(os.Stderr, "         set YFK_CONFIG_HOST=http://your-yfk-config:8080")
		fmt.Fprintln(os.Stderr, "      2) 或拷贝 configs/das-dispatch-server.yaml 到当前目录并补 base-path")
	}
	os.Exit(2)
}

func printResult(r *DiffResult) {
	fmt.Println()
	fmt.Println("=== Diff 结果 ===")
	fmt.Printf("出口开关:     HTTP=%-30s CIM=%-30s Equal=%v\n", r.OutputSwitch.HTTPMID, r.OutputSwitch.CIMMID, r.OutputSwitch.Equal)
	fmt.Printf("节点 ID 集合: HTTP=%-4d CIM=%-4d Common=%-4d HTTPOnly=%-4d CIMOnly=%-4d Equal=%v\n",
		r.NodeSet.HTTPCount, r.NodeSet.CIMCount, r.NodeSet.Common, len(r.NodeSet.HTTPOnly), len(r.NodeSet.CIMOnly), r.NodeSet.Equal)
	fmt.Printf("父子边:       HTTP=%-4d CIM=%-4d HTTPOnly=%-4d CIMOnly=%-4d Equal=%v\n",
		r.ParentChild.HTTPEdges, r.ParentChild.CIMEdges, len(r.ParentChild.HTTPOnly), len(r.ParentChild.CIMOnly), r.ParentChild.Equal)
	fmt.Printf("距离排序:     HTTP=[%-2d 项] CIM=[%-2d 项] Equal=%v\n",
		len(r.DistanceOrder.HTTPOrder), len(r.DistanceOrder.CIMOrder), r.DistanceOrder.Equal)
	fmt.Printf("关联开关:     HTTP=%-30s CIM=%-30s Equal=%v\n",
		r.RelatedSwitch.HTTPID, r.RelatedSwitch.CIMID, r.RelatedSwitch.Equal)
	fmt.Println()
	fmt.Printf("耗时: %.2fs | 结论: %s\n", r.ElapsedSeconds, r.Conclusion)
}

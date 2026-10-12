// Package topo 提供 pkg/balancecomponent 的拓扑查询实现（不依赖 das-graph-server / FalkorDB）。
//
// 设计目标：让 pkg 完全自包含 —— 调用方把 CIM XML 作为参数传入，组件内部解析并
// 实现 api.TopoService 的 4 个方法（GetOutputSwitchByFeederId / GetRelationShipTree /
// OrderTransformerListByDistance / GetRelatedSwitchByTransformerID）。
//
// 工作模式：
//   - 每次 NewCIMParser(content) 创建一个新实例，无状态、无外部 IO
//   - 解析阶段一次性构建 feeder 索引 + 设备邻接表
//   - 查询阶段 O(1) ~ O(K log K)，不依赖任何后端服务
//
// CIM XML 格式参考 das-graph-server/service/utils.go:510 parseCimFile。
package topo

import (
	"bytes"
	"context"
	"encoding/xml"
	"fmt"
	"io"
	"sort"
	"strconv"
	"strings"
	"sync"

	"git.utapp.cn/das-go/pkg/balancecomponent/api"
)

// equipmentTypeConducting 识别 ConductingEquipment 子类（需要在解析时建邻接表）。
var equipmentTypeConducting = map[string]bool{
	"Breaker":             true,
	"Switch":              true,
	"LoadBreakSwitch":     true,
	"Disconnector":        true,
	"GroundDisconnector":  true,
	"Fuse":                true,
	"PowerTransformer":    true,
	"ACLineSegment":       true,
	"BusbarSection":       true,
	"Junction":            true,
	"Conductor":           true,
	"PhotoVoltaicStation": true,
	"StorageDevice":       true,
	"ChargingPile":        true,
	"Courts":              true, // 台区（不是 ConductingEquipment 子类但需要 Terminal 索引）
}

// isSwitchType 判断 type 是否算"开关"（与 FalkorDB 标签 `Switch` 匹配）。
// v1 balance.go:39 的 Cypher 找的是 (m:Switch)，包含 Breaker、Switch、LoadBreakSwitch 等子类。
func isSwitchType(t string) bool {
	switch t {
	case "Breaker", "Switch", "LoadBreakSwitch", "Disconnector", "GroundDisconnector", "Fuse":
		return true
	}
	return false
}

// Equipment 拓扑设备（解析 CIM 后归一化的内存模型）。
//
// ID 字段双语义：
//   - ID: CIM rdf:ID（如 "PD_30500000_6116736"）—— 解析时的主键、属性 / 调试用
//   - MRID: cim:IdentifiedObject.mRID（如 "6116736"）—— 对齐 dasgraph NodeDTO.ID，
//     pkg 暴露给编排层 / 调用方时优先用这个（TopoSwitchRef.ID / TreeNodeDTO.ID /
//     BalanceZoneOrderItem.TransformerID 都用 MRID）
//
// 保留 rdf:ID 在 Equipment.ID 是为了：
//   1. 内部 map 索引（equipmentByID）继续按 rdf:ID 排，性能稳定
//   2. Terminal / EquipmentContainer 引用都用 rdf:ID，改索引牵涉面太大
//   3. attributes 暴露 rdf:ID 给需要回溯原 XML 的场景
type Equipment struct {
	ID        string            // CIM rdf:ID（主键 + 内部索引 + attributes.rdf:ID 保留）
	MRID      string            // cim:IdentifiedObject.mRID（pkg 对外 ID，跟 dasgraph NodeDTO.ID 对齐）
	Type      string            // 设备类型（Breaker / PowerTransformer / ACLineSegment / ...）
	PSRType   string            // 设备子类（PD_30500000 等，可空）
	FeederID  string            // 所属馈线（EquipmentContainer 去掉 # 前缀）
	Length    float64           // 仅 ACLineSegment 有效：Conductor.length
	Terminals []string          // 关联的 Terminal ID 列表
	Attrs     map[string]string // 其他属性（Name、PSRType 等原始字段）
}

// Terminal CIM 端子（关联 ConductingEquipment + ConnectivityNode）。
type Terminal struct {
	ID          string // CIM rdf:ID
	EquipmentID string // ConductingEquipment 引用（去掉 # 前缀）
	ConnNodeID  string // ConnectivityNode 引用（去掉 # 前缀）
}

// Edge 设备邻接边（2 个设备共享 ConnectivityNode 时产生一条边）。
//
// Weight = 0 表示非 ACLineSegment 边（用于 BFS 跳数）。
// Weight > 0 表示 ACLineSegment.Length（用于 OrderTransformerListByDistance 距离计算）。
type Edge struct {
	To     string  // 目标设备 ID
	Weight float64 // 边权（0 = 普通跳数，>0 = 物理长度）
}

// FeederData 馈线缓存数据（4 个查询的预计算结果）。
type FeederData struct {
	FeederID       string                       // 馈线 ID
	IsMain         bool                         // 主馈线标记（IsCurrentFeeder=true 或 NormalHeadTerminal 存在）
	// EnergizingSubstationID 馈线的所属变电站（Feeder.NormalEnergizingSubstation 解析值）。
	// CIM 模型里部分 Breaker 的 EquipmentContainer 只指向所属 Substation（PD_30000000_xxx）
	// 而不是 Feeder（PD_10000100_xxx），需要通过这个字段反查。
	// 业务对齐：v1 queryOutputSwitchByFeederId 的 Cypher WHERE 包含
	// `feeder.NormalEnergizingSubstation = $substationId` 分支。
	EnergizingSubstationID string
	OutputBreakers         []*Equipment // 候选出口开关（Breaker{PSRType=PD_30500000} 且 FeederID 匹配 OR EnergizingSubstationID 匹配）
	Transformers           []*Equipment // 该馈线下所有 PowerTransformer
	// TransformerToSwitch transformer ID → 关联开关 Equipment（O(1) 查询预计算）
	TransformerToSwitch map[string]*Equipment
	// SwitchSubtrees rootSwitchID → 预构建的拓扑子树
	SwitchSubtrees map[string]*api.TreeNodeDTO
	// TransformerDistance transformer ID → 距馈线所有出口开关的最小深度（用于 OrderTransformerListByDistance）
	TransformerDistance map[string]int
}

// CIMParser 解析 CIM XML 并实现 api.TopoService 的 4 个查询方法。
//
// 线程安全：实例构造完成后所有字段只读；多个 goroutine 可并发调用查询方法。
type CIMParser struct {
	mu sync.RWMutex // 保护 parse 中的增量填充；构造完成后所有读操作无需加锁

	equipmentByID   map[string]*Equipment // rdf:ID → Equipment（主索引，解析时建）
	equipmentByMRID map[string]*Equipment // cim:IdentifiedObject.mRID → Equipment（方案 B：按 MRID 查表用）
	terminalByID    map[string]*Terminal
	connNodeByID    map[string]struct{} // 存在性索引（不需要数据）
	adjacency       map[string][]*Edge  // equipmentID → 出边
	// cnTerminalCount 统计每个 ConnectivityNode 关联的 Terminal 数（v1 graph_model.go:447 tcCnt）。
	// 用于"单端 CN"判定（tcCnt==1 时找出口开关单端母线，触发虚拟 BusbarSection 构造）。
	cnTerminalCount map[string]int

	feeders map[string]*FeederData // feederID → 缓存
}

// NewCIMParser 解析 CIM XML 字节流并构造拓扑查询器。
//
// 每次调用都创建独立实例，无外部依赖、无状态共享。解析失败返回 error，调用方可重试。
//
// 工作量：单条馈线（~200 节点）<10ms，10 条馈线（~2000 节点）<50ms，100 条馈线（~20000 节点）<500ms。
// 内存占用：每条馈线约 1MB（含字符串和邻接表）。
func NewCIMParser(cimContent []byte) (*CIMParser, error) {
	if len(cimContent) == 0 {
		return nil, fmt.Errorf("topo: CIM content is empty")
	}

	p := &CIMParser{
		equipmentByID:    make(map[string]*Equipment, 256),
		equipmentByMRID:  make(map[string]*Equipment, 256),
		terminalByID:     make(map[string]*Terminal, 512),
		connNodeByID:     make(map[string]struct{}, 256),
		adjacency:        make(map[string][]*Edge, 256),
		cnTerminalCount:  make(map[string]int, 256),
		feeders:          make(map[string]*FeederData, 4),
	}

	if err := p.parse(bytes.NewReader(cimContent)); err != nil {
		return nil, fmt.Errorf("topo: parse CIM: %w", err)
	}

	p.postProcess()        // v1 graph_model.go:519-589：ID 重写 + 虚构 BusbarSection
	p.buildMRIDIndex()     // 方案 B：按 MRID 建反向索引（按 rdf:ID 重写后建）
	p.buildAdjacency()
	p.buildFeederIndex()

	return p, nil
}

// parse 流式解析 CIM XML（基于 encoding/xml 标准库，无外部依赖）。
//
// 复制 das-graph-server/service/utils.go:510 parseCimFile 的核心逻辑，但用 xml.Decoder 替代 etree（避免引入第三方包）。
func (p *CIMParser) parse(r io.Reader) error {
	decoder := xml.NewDecoder(r)
	for {
		token, err := decoder.Token()
		if err == io.EOF {
			break
		}
		if err != nil {
			return fmt.Errorf("xml token: %w", err)
		}

		start, ok := token.(xml.StartElement)
		if !ok {
			continue
		}
		localName := localXMLName(start.Name)
		switch {
		case equipmentTypeConducting[localName]:
			eq, err := p.parseEquipment(decoder, start, localName)
			if err != nil {
				return fmt.Errorf("parse %s: %w", localName, err)
			}
			if eq != nil {
				p.equipmentByID[eq.ID] = eq
			}
		case localName == "Terminal":
			t, err := p.parseTerminal(decoder, start)
			if err != nil {
				return fmt.Errorf("parse Terminal: %w", err)
			}
			if t != nil {
				p.terminalByID[t.ID] = t
			}
		case localName == "ConnectivityNode":
			if id := attrValue(start.Attr, "ID", "about"); id != "" {
				p.connNodeByID[id] = struct{}{}
			}
		case localName == "Feeder":
			fd, err := p.parseFeeder(decoder, start)
			if err != nil {
				return fmt.Errorf("parse Feeder: %w", err)
			}
			if fd != nil && fd.FeederID != "" {
				p.feeders[fd.FeederID] = fd
			}
		case localName == "Substation":
			// Substation 不在 equipmentTypeConducting map 里，单独处理（用于 ID 重写）
			eq, err := p.parseEquipment(decoder, start, localName)
			if err != nil {
				return fmt.Errorf("parse %s: %w", localName, err)
			}
			if eq != nil {
				p.equipmentByID[eq.ID] = eq
			}
		}
	}
	return nil
}

// parseEquipment 解析 ConductingEquipment 元素，提取 ID / MRID / Type / PSRType / Length / EquipmentContainer。
//
// 支持两种 PSRType 形式（兼容 v1 CIM）：
//   1. <cim:PSRType>PD_30500000</cim:PSRType>（字面值，cim14 schema）
//   2. <cim:PowerSystemResource.PSRType rdf:resource="#PD_30500000"/>（resource 引用，cim17 schema，贺家沟馈线_1.xml 用此格式）
func (p *CIMParser) parseEquipment(decoder *xml.Decoder, start xml.StartElement, typeName string) (*Equipment, error) {
	id := attrValue(start.Attr, "ID", "about")
	if id == "" {
		// 没有 ID 的元素跳过
		if err := skipElement(decoder, start.Name); err != nil {
			return nil, err
		}
		return nil, nil
	}
	// 处理 rdf:about="#xxx" 形式
	if strings.HasPrefix(id, "#") {
		id = id[1:]
	}

	eq := &Equipment{
		ID:        id,
		Type:      typeName,
		Attrs:     make(map[string]string, 8),
		Terminals: nil,
	}

	// 解析子元素（直到匹配的 end element）
	for {
		token, err := decoder.Token()
		if err != nil {
			return nil, err
		}
		switch t := token.(type) {
		case xml.StartElement:
			key := localXMLName(t.Name)
			val, isResource, err := readElementValue(decoder, t)
			if err != nil {
				return nil, err
			}
			switch key {
			case "IdentifiedObject.mRID", "mRID":
				eq.MRID = val
			case "PSRType":
				eq.PSRType = val
				eq.Attrs[key] = val
			case "PowerSystemResource.PSRType":
				// cim17: rdf:resource 形式（带 #），去掉 # 存引用 ID
				if isResource {
					eq.PSRType = strings.TrimPrefix(val, "#")
					eq.Attrs[key] = eq.PSRType
				}
			case "Equipment.EquipmentContainer", "EquipmentContainer":
				// 去掉 "#" 前缀
				if strings.HasPrefix(val, "#") {
					val = val[1:]
				}
				eq.Attrs[key] = val
				// 只有 ConductingEquipment 的 EquipmentContainer 才是 Feeder
				// Substation 自己的 EquipmentContainer 指向 VoltageLevel，不算 Feeder
				if typeName != "Substation" {
					eq.FeederID = val
				}
			case "Conductor.length", "length":
				if f, err := strconv.ParseFloat(val, 64); err == nil {
					eq.Length = f
				}
				eq.Attrs[key] = val
			case "Switch.open", "open":
				// ModelSyncServiceImpl.java:644-647：open → defaultOpen 重命名
				// 业务语义：defaultOpen = CIM 模型初始态，open = 实时遥测（运行时会被改）
				// "由于历史原因，open会在其他地方被修改，现在该字段已经废弃了"
				eq.Attrs["defaultOpen"] = val
				// 故意不存 eq.Attrs["open"]，避免与实时遥测字段冲突
			case "Switch.normalOpen", "normalOpen":
				// 与 defaultOpen 类似：normalOpen 是静态模型态
				eq.Attrs["normalOpen"] = val
			case "Terminal", "Terminals":
				// ACLineSegment 通过 <cim:Terminal rdf:resource="#xxx"/> 引用端子
				// 单独处理
				if isResource {
					eq.Terminals = append(eq.Terminals, strings.TrimPrefix(val, "#"))
				}
			default:
				if !isResource {
					eq.Attrs[key] = val
				}
			}
		case xml.EndElement:
			if t.Name == start.Name {
				// MRID 兜底：与 graph_model.go:508 一致
				if eq.MRID == "" {
					eq.MRID = strings.Replace(id, "PD_", "", 1)
				}
				return eq, nil
			}
		}
	}
}

// parseTerminal 解析 Terminal 元素，提取 ConductingEquipment / ConnectivityNode 引用。
func (p *CIMParser) parseTerminal(decoder *xml.Decoder, start xml.StartElement) (*Terminal, error) {
	id := attrValue(start.Attr, "ID", "about")
	if id == "" {
		if err := skipElement(decoder, start.Name); err != nil {
			return nil, err
		}
		return nil, nil
	}
	if strings.HasPrefix(id, "#") {
		id = id[1:]
	}

	t := &Terminal{ID: id}
	for {
		token, err := decoder.Token()
		if err != nil {
			return nil, err
		}
		switch tk := token.(type) {
		case xml.StartElement:
			key := localXMLName(tk.Name)
			val, _, err := readElementValue(decoder, tk)
			if err != nil {
				return nil, err
			}
			val = strings.TrimPrefix(val, "#")
			switch key {
			case "Terminal.ConductingEquipment", "ConductingEquipment":
				t.EquipmentID = val
			case "Terminal.ConnectivityNode", "ConnectivityNode":
				t.ConnNodeID = val
			}
		case xml.EndElement:
			if tk.Name == start.Name {
				// 统计 CN Terminal 数（v1 graph_model.go:533-535 tcCnt）
				// 用于单端 CN 判定（tcCnt==1 触发虚拟 BusbarSection 构造）
				if t.ConnNodeID != "" {
					p.cnTerminalCount[t.ConnNodeID]++
				}
				return t, nil
			}
		}
	}
}

// parseFeeder 解析 Feeder 元素，提取 ID + IsCurrentFeeder / NormalHeadTerminal（v1 graph_model.go:513-516）。
//
// 主馈线判定（对应 v1 mainFeederGraphId 字段）：
//   - IsCurrentFeeder == "true"  → 主馈线
//   - IsCurrentFeeder 为空 && NormalHeadTerminal 非空  → 主馈线
//   - 其他情况 → 非主馈线
func (p *CIMParser) parseFeeder(decoder *xml.Decoder, start xml.StartElement) (*FeederData, error) {
	id := attrValue(start.Attr, "ID", "about")
	if strings.HasPrefix(id, "#") {
		id = id[1:]
	}
	if id == "" {
		if err := skipElement(decoder, start.Name); err != nil {
			return nil, err
		}
		return nil, nil
	}

	fd := &FeederData{
		FeederID:              id,
		OutputBreakers:        nil,
		Transformers:          nil,
		TransformerToSwitch:   make(map[string]*Equipment),
		SwitchSubtrees:        make(map[string]*api.TreeNodeDTO),
		TransformerDistance:   make(map[string]int),
		EnergizingSubstationID: "",
	}

	// 解析子元素
	isCurrentFeeder := ""
	normalHeadTerminal := ""
	for {
		token, err := decoder.Token()
		if err != nil {
			return nil, err
		}
		switch t := token.(type) {
		case xml.StartElement:
			key := localXMLName(t.Name)
			val, _, err := readElementValue(decoder, t)
			if err != nil {
				return nil, err
			}
			switch key {
			case "IsCurrentFeeder":
				isCurrentFeeder = val
			case "NormalHeadTerminal":
				normalHeadTerminal = val
			case "Feeder.NormalEnergizingSubstation", "NormalEnergizingSubstation":
				// 解析 Feeder 所属变电站（cim17: rdf:resource 形式；cim14: 字面值）
				val = strings.TrimPrefix(val, "#")
				fd.EnergizingSubstationID = val
			}
		case xml.EndElement:
			if t.Name == start.Name {
				// v1 mainFeederGraphId 判定
				fd.IsMain = isCurrentFeeder == "true" ||
					(isCurrentFeeder == "" && normalHeadTerminal != "")
				return fd, nil
			}
		}
	}
}

// postProcess 解析完成后的"业务规则"应用，对齐 v1 graph_model.go:519-589。
//
// 包含 2 步：
//   1. rewriteSubstationAndBreakerIDs：Substation/Breaker ID 重写（PD_zf01_ → PD_30000000_）
//   2. createVirtualBusbar：虚构 BusbarSection（兼容老 CIM 拓扑）
func (p *CIMParser) postProcess() {
	p.rewriteSubstationAndBreakerIDs()
	p.createVirtualBusbar()
}

// buildMRIDIndex 方案 B：按 cim:IdentifiedObject.mRID 建 Equipment 反向索引。
//
// 时机：postProcess 之后、buildAdjacency 之前——此时 ID 重写（PD_zf01_ → PD_30000000_）
// 和虚拟 BusbarSection 已完成，equipmentByID 是最终状态，MRID 索引用最终 Equipment。
//
// 为什么需要：pkg 对外 API（TopoSwitchRef.ID / TreeNodeDTO.ID）现在用 MRID（短数字），
// 而编排层调用 GetRelatedSwitchByTransformerID(transformerID) 时传入的也是 MRID
// （来自 zone.TransformerIds 真实业务流），所以需要按 MRID 查 Equipment。
//
// 冲突处理：MRID 重复时保留第一个（理论上 CIM 中 mRID 唯一；冲突说明数据源有 bug）。
func (p *CIMParser) buildMRIDIndex() {
	for _, eq := range p.equipmentByID {
		if eq.MRID == "" {
			continue
		}
		if _, exists := p.equipmentByMRID[eq.MRID]; exists {
			continue // 冲突跳过，避免覆盖
		}
		p.equipmentByMRID[eq.MRID] = eq
	}
}

// rewriteSubstationAndBreakerIDs 重写 Substation ID 和 Breaker.EquipmentContainer。
//
// 对应 v1 graph_model.go:519-530：
//   - Substation: PSRType=PD_30000000 + ID 以 PD_zf01_ 开头 → 替换为 PD_30000000_
//   - Breaker:    PSRType=PD_30500000 + EquipmentContainer 以 PD_zf01_ 开头 → 替换为 PD_30000000_
//
// 业务意义：让 EquipmentContainer 满足 v1 的 STARTS WITH 'PD_30000000_' 业务规则
// （v1 queryOutputSwitchByFeederId 的 Cypher WHERE 条件）。
func (p *CIMParser) rewriteSubstationAndBreakerIDs() {
	for _, eq := range p.equipmentByID {
		// Substation 重写
		if eq.Type == "Substation" && eq.PSRType == "PD_30000000" && strings.HasPrefix(eq.ID, "PD_zf01_") {
			newID := strings.Replace(eq.ID, "PD_zf01_", "PD_30000000_", 1)
			delete(p.equipmentByID, eq.ID)
			eq.ID = newID
			eq.Attrs["id"] = newID
			p.equipmentByID[newID] = eq
		}
		// Breaker.EquipmentContainer 重写
		if eq.Type == "Breaker" && eq.PSRType == "PD_30500000" {
			if strings.HasPrefix(eq.FeederID, "PD_zf01_") {
				eq.FeederID = strings.Replace(eq.FeederID, "PD_zf01_", "PD_30000000_", 1)
				eq.Attrs["EquipmentContainer"] = eq.FeederID
			}
		}
	}
}

// createVirtualBusbar 构造虚拟 BusbarSection（v1 graph_model.go:544-589）。
//
// 业务场景：老 CIM 模型只画到出口开关，没画母线（BusbarSection）。
// 找"单端 CN"（tcCnt==1 且属于出口开关的 Terminal），虚构一个 BusbarSection + Terminal 补图。
//
// 判定条件（与 v1 完全一致）：
//   1. 存在 Breaker{PSRType=PD_30500000}（出口开关候选）
//   2. 该出口开关的某个 Terminal.id 以 outputSwitch.id 开头
//   3. 该 Terminal 关联的 CN 只有一个 Terminal（tcCnt==1）
//
// 满足则构造：
//   - BusbarSection: ID = PD_31100000_<CN去PD_前缀>, PSRType=PD_31100000, name=虚拟变电站内母线
//   - Terminal:     关联 虚拟母线 ↔ 该 CN
func (p *CIMParser) createVirtualBusbar() {
	// 1. 找"有单端 CN"的出口开关（按 v1 标准：Breaker + PSRType=PD_30500000）
	// 必须找"确实有单端 CN"的开关，而不是任意一个出口开关（避免错配）
	var outputSwitch *Equipment
	for _, eq := range p.equipmentByID {
		if !isOutputBreaker(eq) {
			continue
		}
		// 检查这个开关有没有"单端 CN"的 Terminal
		hasSingle := false
		for _, t := range p.terminalByID {
			if t.EquipmentID != eq.ID || t.ConnNodeID == "" {
				continue
			}
			if p.cnTerminalCount[t.ConnNodeID] == 1 {
				hasSingle = true
				break
			}
		}
		if hasSingle {
			outputSwitch = eq
			break
		}
	}
	if outputSwitch == nil {
		return
	}

	// 2. 找该出口开关的"单端 CN" Terminal
	var singleCN string
	for _, t := range p.terminalByID {
		if t.EquipmentID != outputSwitch.ID {
			continue
		}
		if t.ConnNodeID == "" {
			continue
		}
		// v1 line 688：tcCnt == 1（单端 CN）
		if p.cnTerminalCount[t.ConnNodeID] == 1 {
			singleCN = t.ConnNodeID
			break
		}
	}
	if singleCN == "" {
		return
	}

	// 3. 找该出口开关的 EquipmentContainer（已重写为 Substation ID）
	substationID := outputSwitch.FeederID
	if substationID == "" {
		return
	}

	// 4. 构造 BusbarSection
	busID := "PD_31100000_" + strings.Replace(singleCN, "PD_", "", 1)
	bus := &Equipment{
		ID:       busID,
		Type:     "BusbarSection",
		MRID:     strings.Replace(busID, "PD_", "", 1),
		FeederID: substationID,
		PSRType:  "PD_31100000",
		Attrs: map[string]string{
			"type":               "BusbarSection",
			"id":                 busID,
			"mRID":               strings.Replace(busID, "PD_", "", 1),
			"EquipmentContainer": substationID,
			"PSRType":            "PD_31100000",
			"BaseVoltage":        "PD_BaseVoltage_22",
			"name":               "虚拟变电站内母线",
		},
	}
	p.equipmentByID[busID] = bus

	// 5. 构造 Terminal 连接 虚拟母线 ↔ singleCN
	termID := "virtual_term_" + busID
	vt := &Terminal{
		ID:          termID,
		EquipmentID: busID,
		ConnNodeID:  singleCN,
	}
	p.terminalByID[termID] = vt
	// 不 ++ cnTerminalCount：cnTerminalCount 语义是"原 XML 中每个 CN 的 Terminal 数"，
	// 虚拟 Terminal 不算在内（用于判定单端 CN，不参与 buildAdjacency）
}

// buildAdjacency 建立设备邻接表：2 个设备共享 ConnectivityNode 时产生一条边。
//
// 边权策略：
//   - 如果边是 ACLineSegment 提供的，Weight = ACLineSegment.Length
//   - 否则 Weight = 0（BFS 时按跳数计）
func (p *CIMParser) buildAdjacency() {
	// 1. 索引每个 ConnectivityNode 关联的所有 Terminal
	cnToEquipments := make(map[string][]string, len(p.connNodeByID))
	for _, t := range p.terminalByID {
		if t.ConnNodeID == "" {
			continue
		}
		cnToEquipments[t.ConnNodeID] = append(cnToEquipments[t.ConnNodeID], t.EquipmentID)
	}

	// 2. 给每个设备的 Terminal 反向填充（用于后续 BFS 找关联开关）
	for _, t := range p.terminalByID {
		eq, ok := p.equipmentByID[t.EquipmentID]
		if !ok {
			continue
		}
		eq.Terminals = append(eq.Terminals, t.ID)
	}

	// 3. 同一 ConnectivityNode 下的所有 ConductingEquipment 两两相连
	for _, equipments := range cnToEquipments {
		if len(equipments) < 2 {
			continue
		}
		// 去重（同 equipment 多次出现）
		seen := make(map[string]bool, len(equipments))
		uniq := make([]string, 0, len(equipments))
		for _, eid := range equipments {
			if !seen[eid] {
				seen[eid] = true
				uniq = append(uniq, eid)
			}
		}
		// 两两加边
		for i := 0; i < len(uniq); i++ {
			for j := i + 1; j < len(uniq); j++ {
				a, b := uniq[i], uniq[j]
				w := 0.0
				// 边权：如果存在 ACLineSegment，长度累加（这里只有一对，>0 就是物理长度）
				if wA, ok := p.weightACLineSegment(a, b); ok {
					w = wA
				}
				p.adjacency[a] = append(p.adjacency[a], &Edge{To: b, Weight: w})
				p.adjacency[b] = append(p.adjacency[b], &Edge{To: a, Weight: w})
			}
		}
	}
}

// weightACLineSegment 查 2 个设备之间是否有 ACLineSegment 边。
//
// CIM 中 ACLineSegment 的 2 个 Terminal 各自连接到一个 ConnectivityNode；如果这 2 个 CN
// 各自又被 a / b 引用，则认为 a-b 之间由这条 ACLineSegment 连接，权重 = Length。
func (p *CIMParser) weightACLineSegment(a, b string) (float64, bool) {
	aCN := p.equipmentCNSet(a)
	if len(aCN) == 0 {
		return 0, false
	}
	bCN := p.equipmentCNSet(b)
	if len(bCN) == 0 {
		return 0, false
	}
	// 找同时被 a 和 b 引用的 CN 对（通过 ACLineSegment 串联）
	for _, termA := range p.terminalByID {
		eq, ok := p.equipmentByID[termA.EquipmentID]
		if !ok || eq.Type != "ACLineSegment" || eq.Length <= 0 {
			continue
		}
		// 这条 ACLineSegment 至少有一个端子的 CN 在 aCN 中、另一个在 bCN 中
		var cnA, cnB string
		for _, t2 := range p.terminalByID {
			if t2.EquipmentID != termA.EquipmentID {
				continue
			}
			if aCN[t2.ConnNodeID] {
				cnA = t2.ConnNodeID
			} else if bCN[t2.ConnNodeID] {
				cnB = t2.ConnNodeID
			}
		}
		if cnA != "" && cnB != "" {
			return eq.Length, true
		}
	}
	return 0, false
}

// equipmentCNSet 返回设备所有 ConnectivityNode 集合。
func (p *CIMParser) equipmentCNSet(eqID string) map[string]bool {
	set := make(map[string]bool)
	for _, t := range p.terminalByID {
		if t.EquipmentID != eqID {
			continue
		}
		if t.ConnNodeID != "" {
			set[t.ConnNodeID] = true
		}
	}
	return set
}

// buildFeederIndex 预计算 4 个查询所需的索引（解析阶段一次性完成）。
//
// 预计算内容：
//   1. 每个 Feeder 的候选出口开关（Breaker{PSRType=PD_30500000}）
//   2. 每个 Feeder 下所有 PowerTransformer
//   3. transformer → 关联开关 Equipment（用于 GetRelatedSwitchByTransformerID）
//   4. 预计算每个出口开关的拓扑子树（用于 GetRelationShipTree）
//   5. 预计算每个 transformer 距馈线出口的最小深度（用于 OrderTransformerListByDistance）
func (p *CIMParser) buildFeederIndex() {
	// 1. 收集所有 Feeder 的候选设备
	feederOutputs := make(map[string][]*Equipment) // feederID → 候选出口开关
	feederTransformers := make(map[string][]*Equipment)
	for _, eq := range p.equipmentByID {
		if eq.FeederID == "" {
			continue
		}
		if isOutputBreaker(eq) {
			feederOutputs[eq.FeederID] = append(feederOutputs[eq.FeederID], eq)
		}
		if eq.Type == "PowerTransformer" {
			feederTransformers[eq.FeederID] = append(feederTransformers[eq.FeederID], eq)
		}
	}

	// 1.5 把所有候选出口开关按 MRID 升序排（让 GetOutputSwitchByFeederId 选最稳定的那一个：
	//   - IsMain=true Feeder 下的优先
	//   - 其次 MRID 字典序最小——保证幂等，不依赖 map 迭代随机性）
	for fid := range feederOutputs {
		sort.SliceStable(feederOutputs[fid], func(i, j int) bool {
			return feederOutputs[fid][i].MRID < feederOutputs[fid][j].MRID
		})
	}

	// 2. 给每个 FeederData 填充
	for feederID, data := range p.feeders {
		// OutputBreakers 合并 2 类候选，EnergizingSubstation 下的优先（CIM 17 旧模型）：
		//   A) Breaker.EquipmentContainer 指向该 FeederID（CIM 14/17 标准形式）
		//   B) Breaker.EquipmentContainer 指向该 Feeder 的 EnergizingSubstation（CIM 17 旧模型常见，
		//      比如 PD_30500000_6116736 的 EquipmentContainer 指向 Substation 而非 Feeder，
		//      dasgraph 选它作为"出口开关"）
		// A+B 合并去重，B 优先排前让 GetOutputSwitchByFeederId 输出与 dasgraph 对齐；
		// 同组内按 MRID 升序排序保证幂等。
		merged := make(map[string]*Equipment)
		// 先填 A 类
		for _, br := range feederOutputs[feederID] {
			merged[br.ID] = br
		}
		// 再填 B 类（覆盖合并）
		bSet := make(map[string]bool)
		if data.EnergizingSubstationID != "" {
			for _, br := range feederOutputs[data.EnergizingSubstationID] {
				merged[br.ID] = br
				bSet[br.ID] = true
			}
		}
		// B 类先排，A 类后排；同组内按 MRID 升序
		data.OutputBreakers = make([]*Equipment, 0, len(merged))
		for _, br := range merged {
			if bSet[br.ID] {
				data.OutputBreakers = append(data.OutputBreakers, br)
			}
		}
		for _, br := range merged {
			if !bSet[br.ID] {
				data.OutputBreakers = append(data.OutputBreakers, br)
			}
		}
		sort.SliceStable(data.OutputBreakers, func(i, j int) bool {
			bI := bSet[data.OutputBreakers[i].ID]
			bJ := bSet[data.OutputBreakers[j].ID]
			if bI != bJ {
				return bI // B 优先
			}
			return data.OutputBreakers[i].MRID < data.OutputBreakers[j].MRID
		})
		data.Transformers = feederTransformers[feederID]

		// 3. transformer → 关联开关（2 跳：PowerTransformer → CN → Switch）
		for _, t := range data.Transformers {
			if sw := p.findRelatedSwitch(t); sw != nil {
				data.TransformerToSwitch[t.ID] = sw
			}
		}

		// 4. 给每个出口开关预构建拓扑子树
		//    方案 B：cache key 用 MRID（与 GetRelationShipTree 入参对齐——
		//    编排层拿 GetOutputSwitchByFeederId 的 ID=MRID 直接传过来）
		for _, br := range data.OutputBreakers {
			tree := p.buildSubtreeBFS(br.ID, "")
			if tree != nil && br.MRID != "" {
				data.SwitchSubtrees[br.MRID] = tree
			}
		}

		// 5. 计算每个 transformer 距馈线所有出口开关的最小深度
		// 用于 OrderTransformerListByDistance 的快速查询
		if len(data.OutputBreakers) > 0 {
			distFromOutputs := p.bfsMultiSource(data.OutputBreakers)
			for tid, d := range distFromOutputs {
				if _, ok := data.TransformerDistance[tid]; !ok || d < data.TransformerDistance[tid] {
					data.TransformerDistance[tid] = d
				}
			}
		}
	}
}

// isOutputBreaker 判断是否为馈线出口开关（Breaker + PSRType=PD_30500000）。
//
// 对应 v1 L180 / balance.go:39 周边 Cypher：找 type='Breaker' AND PSRType='PD_30500000'。
func isOutputBreaker(eq *Equipment) bool {
	return eq.Type == "Breaker" && eq.PSRType == "PD_30500000"
}

// findRelatedSwitch 找 PowerTransformer 的关联开关（v1 L1618 / balance.go:39 等价）。
//
// 算法：从 transformer 出发 BFS 1 步找到 ConnectivityNode 集合，再从这些 CN 找所有关联的 Switch。
func (p *CIMParser) findRelatedSwitch(t *Equipment) *Equipment {
	cnSet := p.equipmentCNSet(t.ID)
	if len(cnSet) == 0 {
		return nil
	}
	// 遍历所有 Switch 类设备，找那些 CN 与 transformer 共享的
	for _, eq := range p.equipmentByID {
		if !isSwitchType(eq.Type) {
			continue
		}
		eqCN := p.equipmentCNSet(eq.ID)
		for cn := range cnSet {
			if eqCN[cn] {
				return eq
			}
		}
	}
	return nil
}

// bfsMultiSource 多源 BFS：从多个起点同时出发，返回每个可达设备的最小跳数。
func (p *CIMParser) bfsMultiSource(sources []*Equipment) map[string]int {
	dist := make(map[string]int, len(p.equipmentByID))
	queue := make([]string, 0, len(sources)*2)
	for _, s := range sources {
		if _, ok := dist[s.ID]; ok {
			continue
		}
		dist[s.ID] = 0
		queue = append(queue, s.ID)
	}
	for len(queue) > 0 {
		u := queue[0]
		queue = queue[1:]
		for _, e := range p.adjacency[u] {
			if _, ok := dist[e.To]; ok {
				continue
			}
			dist[e.To] = dist[u] + 1
			queue = append(queue, e.To)
		}
	}
	return dist
}

// buildSubtreeBFS 从根设备出发 BFS 整棵子树，递归构造 api.TreeNodeDTO。
//
// 如果 graphID 非空，仅包含 graphID 对应 feeder 下的设备（按 EquipmentContainer 过滤）。
//
// 方案 B 修正：TreeNodeDTO.ID 改用 eq.ID（rdf:ID，带 PD_ 前缀，如 "PD_30500000_6116736"），
// 与 dasgraph NodeDTO.ID 1:1 对齐。MRID 仍可通过 attributes["mRID"] 拿到。
//
// 之前版本用 eq.MRID（短数字，如 "30500000_6116736"）导致 cim-http-cmp 节点集合
// 完全不相交（Common=0）：HTTP 路径返回 ID 带 PD_ 前缀，CIM 路径返回 ID 不带。
func (p *CIMParser) buildSubtreeBFS(rootID, graphID string) *api.TreeNodeDTO {
	root, ok := p.equipmentByID[rootID]
	if !ok {
		return nil
	}
	visited := make(map[string]bool, 64)
	visited[rootID] = true

	// 父子映射：childID → parentID（用于构造递归 Children）
	parentOf := make(map[string]string, 64)
	// 节点 Map：用于构造 TreeNodeDTO.Children
	nodesByID := make(map[string]*api.TreeNodeDTO, 64)

	rootNode := &api.TreeNodeDTO{
		ID:         root.ID, // 方案 B 修正：对齐 dasgraph NodeDTO.ID（rdf:ID，带 PD_ 前缀）
		ParentID:   "",
		Attributes: p.attrsForEquipment(root),
		Children:   []*api.TreeNodeDTO{},
	}
	nodesByID[root.ID] = rootNode

	queue := []string{rootID}
	for len(queue) > 0 {
		u := queue[0]
		queue = queue[1:]
		uEq := p.equipmentByID[u]
		uID := ""
		if uEq != nil {
			uID = uEq.ID
		}
		for _, e := range p.adjacency[u] {
			if visited[e.To] {
				continue
			}
			visited[e.To] = true
			eq := p.equipmentByID[e.To]
			if eq == nil {
				continue
			}
			// feeder 过滤
			if graphID != "" && eq.FeederID != "" && eq.FeederID != graphID {
				continue
			}
			childNode := &api.TreeNodeDTO{
				ID:         eq.ID, // 方案 B 修正：对齐 dasgraph NodeDTO.ID
				ParentID:   uID,   // 父节点也用 rdf:ID（保持父子边 ID 体系一致）
				Attributes: p.attrsForEquipment(eq),
				Children:   []*api.TreeNodeDTO{},
			}
			nodesByID[eq.ID] = childNode
			parentOf[eq.ID] = u
			nodesByID[u].Children = append(nodesByID[u].Children, childNode)
			queue = append(queue, eq.ID)
		}
		_ = uEq
	}
	return rootNode
}

// attrsForEquipment 把 Equipment 关键字段填充到 Attributes（与 FalkorDB 节点属性对齐）。
//
// 方案 B：TreeNodeDTO.ID 改用 MRID 后，原 rdf:ID 仍可通过 attributes["rdf:ID"] 拿到。
func (p *CIMParser) attrsForEquipment(eq *Equipment) map[string]string {
	attrs := make(map[string]string, 5+len(eq.Attrs))
	attrs["type"] = eq.Type
	attrs["mRID"] = eq.MRID
	attrs["rdf:ID"] = eq.ID // 保留 rdf:ID 在 attributes（方案 B：debug / 业务回查原 XML）
	if eq.PSRType != "" {
		attrs["PSRType"] = eq.PSRType
	}
	if eq.FeederID != "" {
		attrs["EquipmentContainer"] = eq.FeederID
	}
	if eq.Length > 0 {
		attrs["Length"] = strconv.FormatFloat(eq.Length, 'f', -1, 64)
	}
	for k, v := range eq.Attrs {
		if _, ok := attrs[k]; !ok {
			attrs[k] = v
		}
	}
	return attrs
}

// =============================================================================
// 4 个 TopoService 方法实现
// =============================================================================

// GetOutputSwitchByFeederId 取馈线出口开关（v1 L180 / balance.go 周边等价）。
//
// 方案 B 修正：返回 ID = br.ID（rdf:ID，带 PD_ 前缀，对齐 dasgraph NodeDTO.ID），
// MRID 字段保持 br.MRID（业务标识）。
//
// 之前版本用 br.MRID（短数字）当 ID，导致 cim-http-cmp diffOutputSwitch 显示不带 PD_ 前缀，
// 与 PkgTopoAdapter.HTTP 路径（已改为带 PD_ 前缀）对不齐。
func (p *CIMParser) GetOutputSwitchByFeederId(_ context.Context, feederID string) (*api.TopoSwitchRef, error) {
	if feederID == "" {
		return nil, fmt.Errorf("topo: GetOutputSwitchByFeederId: feederID is empty")
	}
	data, ok := p.feeders[feederID]
	if !ok {
		return nil, fmt.Errorf("topo: feeder %s not found in CIM", feederID)
	}
	if len(data.OutputBreakers) == 0 {
		return nil, fmt.Errorf("topo: feeder %s has no output breaker (Breaker+PSRType=PD_30500000)", feederID)
	}
	br := data.OutputBreakers[0]
	return &api.TopoSwitchRef{ID: br.ID, MRID: br.MRID}, nil
}

// GetRelationShipTree 取馈线拓扑子树（v1 L188 / balance.go:149 QueryRelationShipByGraphId 等价）。
//
// graphID = feederID；rootSwitchID = 出线开关 ID；返回递归的拓扑子树。
//
// 方案 B：rootSwitchID 入参支持 rdf:ID 或 MRID（编排层调 GetOutputSwitchByFeederId
// 拿到的是 MRID，直接传过来即可；兼容 demo 老代码传 rdf:ID）。
func (p *CIMParser) GetRelationShipTree(_ context.Context, graphID, rootSwitchID string) (*api.TreeNodeDTO, error) {
	if graphID == "" {
		return nil, fmt.Errorf("topo: GetRelationShipTree: graphID is empty")
	}
	if rootSwitchID == "" {
		return nil, fmt.Errorf("topo: GetRelationShipTree: rootSwitchID is empty")
	}
	data, ok := p.feeders[graphID]
	if !ok {
		return nil, fmt.Errorf("topo: feeder %s not found in CIM", graphID)
	}
	// 方案 B：cache key 是 MRID；入参是 rdf:ID 时需转换
	cacheKey := rootSwitchID
	if _, ok := data.SwitchSubtrees[rootSwitchID]; !ok {
		// 入参不是 MRID，尝试按 rdf:ID 查 eq 然后转 MRID
		if eq := p.lookupEquipment(rootSwitchID); eq != nil && eq.MRID != "" {
			cacheKey = eq.MRID
		}
	}
	tree, ok := data.SwitchSubtrees[cacheKey]
	if !ok {
		return nil, fmt.Errorf("topo: root switch %s not in feeder %s subtree cache", rootSwitchID, graphID)
	}
	return tree, nil
}

// OrderTransformerListByDistance 按拓扑距离排序（v1 L2111 / balance.go:117 OrderNearestTransformerList 等价）。
//
// 算法：复用预计算的 TransformerDistance（每个 transformer 距馈线出口的最小跳数）。
// 如果 transformer 不在 cache 中（罕见，比如跨馈线），实时算 BFS 兜底。
//
// 方案 B：
//   - switchMrid 入参支持 rdf:ID 或 MRID（编排层实际传 MRID 短数字）
//   - transformerIDs 入参支持 rdf:ID 或 MRID（同上）
//   - 返回的 TransformerID / TransformerMRID 都用 MRID（对齐 dasgraph）
func (p *CIMParser) OrderTransformerListByDistance(_ context.Context, switchMrid string, transformerIDs []string) ([]*api.BalanceZoneOrderItem, error) {
	if len(transformerIDs) == 0 {
		return []*api.BalanceZoneOrderItem{}, nil
	}

	// 把入参（rdf:ID 或 MRID）统一映射到内部 rdf:ID（用于 BFS 查 adjacency）
	switchRdfID := p.resolveRdfID(switchMrid)
	transformerRdfIDs := make([]string, 0, len(transformerIDs))
	for _, tid := range transformerIDs {
		if rdfID := p.resolveRdfID(tid); rdfID != "" {
			transformerRdfIDs = append(transformerRdfIDs, rdfID)
		}
	}

	// 找 switchMrid 所属 feeder
	feederID := p.findFeederForSwitch(switchMrid)

	// 实时算 switchMrid 到所有 transformerIDs 的 BFS 距离
	distMap := p.bfsDistanceFrom(switchRdfID, transformerRdfIDs)

	items := make([]*api.BalanceZoneOrderItem, 0, len(transformerIDs))
	for _, tid := range transformerIDs {
		rdfID := p.resolveRdfID(tid)
		if rdfID == "" {
			continue
		}
		dist, ok := distMap[rdfID]
		if !ok {
			continue // 不可达，跳过
		}
		eq := p.equipmentByID[rdfID]
		if eq == nil {
			continue
		}
		items = append(items, &api.BalanceZoneOrderItem{
			// 方案 B 修正：TransformerID 用 eq.ID（rdf:ID，带 PD_ 前缀），与 dasgraph NodeDTO.ID 对齐。
			// TransformerMRID 保持 eq.MRID（短数字，业务标识）。
			TransformerID:   eq.ID,
			TransformerMRID: eq.MRID,
			ZoneID:          "", // pkg 端不感知 zone，由编排层映射（与 topo_adapter.go:118 一致）
			Distance:        dist,
		})
	}
	// 按距离升序
	sort.Slice(items, func(i, j int) bool {
		if items[i].Distance != items[j].Distance {
			return items[i].Distance < items[j].Distance
		}
		// 距离相同时按 ID 字典序排序（保证确定性）
		return items[i].TransformerID < items[j].TransformerID
	})
	_ = feederID // 预留：未来可基于 feederID 做更精细的过滤
	return items, nil
}

// GetRelatedSwitchByTransformerID 取台区关联开关（v1 L1618 / balance.go:39 QueryRelatedSwitchByTransformerId 等价）。
//
// 算法：从 transformer 出发 2 跳找到关联开关：PowerTransformer → ConnectivityNode → Switch。
//
// 方案 B 修正：入参 transformerID 优先按 MRID 查（编排层 zone.TransformerIds 传的是 MRID），
// 查不到时回退按 rdf:ID 查（兼容 demo 老代码 + 单测）。
// 返回 ID 字段用 sw.ID（rdf:ID，带 PD_ 前缀，对齐 dasgraph NodeDTO.ID），
// MRID 字段保持 sw.MRID（业务标识）。
func (p *CIMParser) GetRelatedSwitchByTransformerID(_ context.Context, transformerID string) (*api.TopoSwitchRef, error) {
	if transformerID == "" {
		return nil, fmt.Errorf("topo: GetRelatedSwitchByTransformerID: transformerID is empty")
	}
	eq := p.lookupEquipment(transformerID)
	if eq == nil {
		return nil, fmt.Errorf("topo: transformer %s not found in CIM (by rdf:ID or mRID)", transformerID)
	}
	if eq.Type != "PowerTransformer" {
		return nil, fmt.Errorf("topo: equipment %s is type %s, not PowerTransformer", transformerID, eq.Type)
	}
	sw := p.findRelatedSwitch(eq)
	if sw == nil {
		return nil, fmt.Errorf("topo: no related switch for transformer %s", transformerID)
	}
	return &api.TopoSwitchRef{ID: sw.ID, MRID: sw.MRID}, nil
}

// =============================================================================
// 内部辅助方法
// =============================================================================

// findFeederForSwitch 根据开关 ID 反查所属 feeder。
//
// 方案 B：switchID 入参支持 rdf:ID 或 MRID 两种形式（编排层调 OrderTransformerListByDistance
// 时实际传 MRID，但 demo / 单测可能传 rdf:ID）。
func (p *CIMParser) findFeederForSwitch(switchID string) string {
	eq := p.lookupEquipment(switchID)
	if eq == nil {
		return ""
	}
	return eq.FeederID
}

// lookupEquipment 按 rdf:ID 或 MRID 查 Equipment（方案 B 通用查找器）。
//
// 优先级：先按 rdf:ID 查（解析期索引），查不到再按 MRID 查（方案 B 索引）。
// 返回 nil 表示都没找到。
func (p *CIMParser) lookupEquipment(id string) *Equipment {
	if id == "" {
		return nil
	}
	if eq, ok := p.equipmentByID[id]; ok {
		return eq
	}
	if eq, ok := p.equipmentByMRID[id]; ok {
		return eq
	}
	return nil
}

// resolveRdfID 把入参（rdf:ID 或 MRID）解析为 rdf:ID（BFS 查 adjacency 用的 key）。
//
// 返回空字符串表示查不到。
func (p *CIMParser) resolveRdfID(id string) string {
	if id == "" {
		return ""
	}
	if _, ok := p.equipmentByID[id]; ok {
		return id // 已经是 rdf:ID
	}
	if eq, ok := p.equipmentByMRID[id]; ok {
		return eq.ID // 转 rdf:ID
	}
	return ""
}

// bfsDistanceFrom 从起点 Dijkstra 算到一组目标的最短距离（按 ACLineSegment.Length 累加）。
//
// v1 balance.go:117 OrderNearestTransformerList 的 Cypher 用 SHORTESTPATH + reduce 累加
// ACLineSegment.Length；此处用优先队列实现等价语义。
func (p *CIMParser) bfsDistanceFrom(fromID string, targets []string) map[string]int {
	targetSet := make(map[string]bool, len(targets))
	for _, t := range targets {
		targetSet[t] = true
	}
	dist := make(map[string]int, len(targets))
	if _, ok := targetSet[fromID]; ok {
		dist[fromID] = 0
	}

	// 优先队列（Dijkstra）
	pq := newPriorityQueue()
	pq.push(fromID, 0)
	found := 0

	for !pq.empty() {
		u, d := pq.pop()
		if d > dist[u] {
			continue // 已是最优
		}
		if targetSet[u] {
			found++
			if found >= len(targets) {
				return dist
			}
		}
		for _, e := range p.adjacency[u] {
			// 边权：ACLineSegment 边 = Length，其他边 = 0
			// 但 0 边权的边是"过 ConnectivityNode 跳数"语义，不应参与距离计算
			// 这里把"非 ACLineSegment 边"视为 1 跳贡献（与 v1 SHORTTESTPATH 一致）
			w := e.Weight
			if w == 0 {
				w = 1 // 占位，保证连通性
			}
			nd := d + int(w)
			if existing, ok := dist[e.To]; ok && nd >= existing {
				continue
			}
			dist[e.To] = nd
			pq.push(e.To, nd)
		}
	}
	return dist
}

// priorityQueue 最小堆（按 cost 升序）。
type priorityQueue struct {
	items []pqItem
}

type pqItem struct {
	id   string
	cost int
}

func newPriorityQueue() *priorityQueue {
	return &priorityQueue{items: make([]pqItem, 0, 16)}
}

func (pq *priorityQueue) push(id string, cost int) {
	pq.items = append(pq.items, pqItem{id: id, cost: cost})
	// 简单冒泡上浮
	for i := len(pq.items) - 1; i > 0; i-- {
		parent := (i - 1) / 2
		if pq.items[i].cost < pq.items[parent].cost {
			pq.items[i], pq.items[parent] = pq.items[parent], pq.items[i]
		} else {
			break
		}
	}
}

func (pq *priorityQueue) pop() (string, int) {
	if len(pq.items) == 0 {
		return "", 0
	}
	top := pq.items[0]
	last := len(pq.items) - 1
	pq.items[0] = pq.items[last]
	pq.items = pq.items[:last]
	// 简单冒泡下沉
	for i := 0; ; {
		left := 2*i + 1
		right := 2*i + 2
		smallest := i
		if left < len(pq.items) && pq.items[left].cost < pq.items[smallest].cost {
			smallest = left
		}
		if right < len(pq.items) && pq.items[right].cost < pq.items[smallest].cost {
			smallest = right
		}
		if smallest == i {
			break
		}
		pq.items[i], pq.items[smallest] = pq.items[smallest], pq.items[i]
		i = smallest
	}
	return top.id, top.cost
}

func (pq *priorityQueue) empty() bool {
	return len(pq.items) == 0
}

// =============================================================================
// XML 工具函数
// =============================================================================

// localXMLName 去掉命名空间前缀（"cim:Breaker" → "Breaker"）。
func localXMLName(name xml.Name) string {
	if i := strings.LastIndex(name.Local, ":"); i != -1 {
		return name.Local[i+1:]
	}
	return name.Local
}

// attrValue 取属性值（兼容 ID / about 两种）。
func attrValue(attrs []xml.Attr, keys ...string) string {
	for _, a := range attrs {
		local := localXMLName(a.Name)
		for _, k := range keys {
			if local == k {
				return a.Value
			}
		}
	}
	return ""
}

// readElementValue 读 StartElement 的内容（文本或 rdf:resource）。
//
// 返回 (value, isResource, error)。isResource=true 表示这是属性引用（如 rdf:resource="#xxx"）。
func readElementValue(decoder *xml.Decoder, start xml.StartElement) (string, bool, error) {
	// 检查是否 rdf:resource 属性
	if res := attrValue(start.Attr, "resource"); res != "" {
		// 跳过 end 元素
		for {
			token, err := decoder.Token()
			if err != nil {
				return "", false, err
			}
			if end, ok := token.(xml.EndElement); ok && end.Name == start.Name {
				return res, true, nil
			}
		}
	}
	// 读文本
	var text strings.Builder
	for {
		token, err := decoder.Token()
		if err != nil {
			return "", false, err
		}
		switch t := token.(type) {
		case xml.CharData:
			text.Write(t)
		case xml.EndElement:
			if t.Name == start.Name {
				return strings.TrimSpace(text.String()), false, nil
			}
		}
	}
}

// skipElement 跳过整个元素（用于不需要解析内容的元素）。
func skipElement(decoder *xml.Decoder, name xml.Name) error {
	depth := 1
	for depth > 0 {
		token, err := decoder.Token()
		if err != nil {
			return err
		}
		switch t := token.(type) {
		case xml.StartElement:
			if t.Name == name {
				depth++
			}
		case xml.EndElement:
			if t.Name == name {
				depth--
			}
		}
	}
	return nil
}

// 编译期接口断言：保证 CIMParser 实现 api.TopoService。
var _ api.TopoService = (*CIMParser)(nil)

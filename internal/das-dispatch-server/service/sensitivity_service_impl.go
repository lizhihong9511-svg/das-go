package service

import (
	"container/list"
	"context"
	"git.utapp.cn/das-go/internal/das-dispatch-server/api"
	"git.utapp.cn/das-go/internal/das-dispatch-server/utils"
	"log"
	"strconv"
	"strings"
	"sync"
)

// SensitivityService 灵敏度服务接口
// 方法作用：提供电压和电流灵敏度矩阵计算能力
// 必要性：核心服务，用于线路平衡计算中的灵敏度分析
type SensitivityService interface {
	// GetSensitivityByGraphId 根据图形ID获取灵敏度（电压灵敏度）
	// 作用：获取指定图形的灵敏度系数矩阵（电压灵敏度）
	// 必要性：核心方法，用于线路平衡计算中的灵敏度分析
	GetSensitivityByGraphId(ctx context.Context, graphId, feederId string) (*api.SensitivityOut, error)

	// TestGetNode 测试获取节点（临时方法）
	// 作用：用于测试获取节点信息
	// 必要性：测试用途，生产环境可能不需要
	TestGetNode(ctx context.Context, graphId, feederId string) (interface{}, error)

	// GetSensitivityOfCurrent 获取电流灵敏度矩阵
	// 作用：获取电流相关的灵敏度系数矩阵（重过载场景）
	// 必要性：核心方法，用于重过载场景下的电流灵敏度计算
	GetSensitivityOfCurrent(ctx context.Context, graphId, feederId string) (*api.SensitivityOut, error)
}

// TreeNodeDTO 树节点DTO（对应Java的TreeNodeDTO）
type TreeNodeDTO struct {
	ID         string            `json:"id"`
	ParentID   string            `json:"parentId"`
	Attributes map[string]string `json:"attributes"`
	Children   []*TreeNodeDTO    `json:"children"`
}

// SwitchDTO 开关DTO（对应Java的SwitchDTO）
type SwitchDTO struct {
	ID     string `json:"id"`
	Name   string `json:"name"`
	ET     string `json:"et"`
	Type   string `json:"type"`
	Closed *bool  `json:"closed"`
}

// FeederImpedance 馈线阻抗实体
type FeederImpedance struct {
	FeederType  string  `json:"feederType"`  // 馈线型号
	Resistance  float64 `json:"resistance"`  // 单位长度电阻Ω/km
	Reactance   float64 `json:"reactance"`   // 单位长度电抗Ω/km
	Source      string  `json:"source"`      // 来源
	Name        string  `json:"name"`        // 名称
	CrossArea   float64 `json:"crossArea"`   // 横截面积
	Capacitance float64 `json:"capacitance"` // 电容
	MaxCurrent  float64 `json:"maxCurrent"`  // 最大电流
}

// FaultService 故障服务接口（Dubbo服务）
type FaultService interface {
	// QueryOutputSwitchByFeederId 根据馈线ID查询出线开关
	QueryOutputSwitchByFeederId(ctx context.Context, feederId string) (*SwitchDTO, error)
}

// BalanceService 平衡服务接口（Dubbo服务）
type BalanceService interface {
	// QueryRelationShipByGraphId 根据图形ID查询拓扑关系树
	QueryRelationShipByGraphId(ctx context.Context, graphId, switchId string) (*TreeNodeDTO, error)
	// QueryRelatedSwitchByTransformerId 根据变压器ID查询关联的开关
	QueryRelatedSwitchByTransformerId(ctx context.Context, transformerId string) (*SwitchDTO, error)
}

// FeederImpedanceRepository 馈线阻抗仓储接口
type FeederImpedanceRepository interface {
	// FindByFeederType 根据馈线型号查询阻抗信息
	FindByFeederType(ctx context.Context, feederType string) (*FeederImpedance, error)
}

// DeductionDataService 推演数据服务接口
type DeductionDataService interface {
	// DeductionHttp 调用推演平台HTTP接口
	DeductionHttp(ctx context.Context, dto *HttpDeductionDTO) ([]*ResponseDeductionDTO, error)
}

// DeductionDTO 推演DTO
type DeductionDTO struct {
	Mrid    string   `json:"mrid"`
	Analogs []string `json:"analogs"`
}

// HttpDeductionDTO HTTP推演请求DTO
type HttpDeductionDTO struct {
	Data        []*DeductionDTO `json:"data"`
	NeedQuality bool            `json:"needQuality"`
	TableName   string          `json:"tableName"`
}

// ResponseDeductionDTO 推演响应DTO
type ResponseDeductionDTO struct {
	Mrid    string     `json:"mrid"`
	Analogs []*Analogs `json:"analogs"`
}

// Analogs 模拟量数据
type Analogs struct {
	Value       *float64 `json:"value"`
	CalcValue   *float64 `json:"calcValue"`
	Quality     *int     `json:"quality"`
	ValueSource *int     `json:"valueSource"`
}

// SensitivityServiceImpl 灵敏度服务实现
type SensitivityServiceImpl struct {
	faultService         FaultService
	balanceService       BalanceService
	feederImpedanceRepo  FeederImpedanceRepository
	deductionDataService DeductionDataService
	impedanceCache       map[string]*FeederImpedance
	impedanceCacheMutex  sync.RWMutex
}

// NewSensitivityServiceImpl 创建灵敏度服务实现实例
func NewSensitivityServiceImpl(
	faultService FaultService,
	balanceService BalanceService,
	feederImpedanceRepo FeederImpedanceRepository,
	deductionDataService DeductionDataService,
) SensitivityService {
	return &SensitivityServiceImpl{
		faultService:         faultService,
		balanceService:       balanceService,
		feederImpedanceRepo:  feederImpedanceRepo,
		deductionDataService: deductionDataService,
		impedanceCache:       make(map[string]*FeederImpedance),
	}
}

// TestGetNode 测试获取节点
func (s *SensitivityServiceImpl) TestGetNode(ctx context.Context, graphId, feederId string) (interface{}, error) {
	// 从topo服务获取出线开关
	switchDTO, err := s.faultService.QueryOutputSwitchByFeederId(ctx, feederId)
	if err != nil || switchDTO == nil {
		log.Printf("馈线%s查询出线开关为空", feederId)
		return nil, err
	}
	switchId := switchDTO.ID

	// 从topo服务获取树
	treeNode, err := s.balanceService.QueryRelationShipByGraphId(ctx, graphId, switchId)
	if err != nil || treeNode == nil {
		log.Printf("馈线%s查询topo树为空", graphId)
		return nil, err
	}
	return treeNode, nil
}

// GetSensitivityOfCurrent 获取电流灵敏度矩阵（重过载场景）
func (s *SensitivityServiceImpl) GetSensitivityOfCurrent(ctx context.Context, graphId, feederId string) (*api.SensitivityOut, error) {
	// 从topo服务获取出线开关
	switchDTO, err := s.faultService.QueryOutputSwitchByFeederId(ctx, feederId)
	if err != nil || switchDTO == nil {
		log.Printf("馈线%s查询出线开关为空", feederId)
		return nil, err
	}
	switchId := switchDTO.ID

	// 从topo服务获取树
	treeNode, err := s.balanceService.QueryRelationShipByGraphId(ctx, graphId, switchId)
	if err != nil || treeNode == nil {
		return nil, err
	}

	// 处理树
	processedTree := s.processNode(treeNode, "", 0, 0, 0)
	if processedTree == nil {
		return nil, nil
	}

	idToNumber := make(map[string]int) // 原始 ID -> 数字节点
	numericTree := make(map[int][]int) // 数字节点树
	counter := 0                       // 数字计数器

	// 递归构建数字树
	s.buildNumericTree(processedTree, idToNumber, numericTree, &counter)

	// 生成0-n的数字序列
	nodes := make([]int, len(idToNumber))
	for i := range nodes {
		nodes[i] = i
	}

	sensitivityOut := utils.CalculateLoadSensitivityMatrix(numericTree, nodes)
	return sensitivityOut, nil
}

// GetSensitivityByGraphId 根据图形ID获取灵敏度（电压灵敏度）
func (s *SensitivityServiceImpl) GetSensitivityByGraphId(ctx context.Context, graphId, feederId string) (*api.SensitivityOut, error) {
	// 从topo服务获取出线开关
	switchDTO, err := s.faultService.QueryOutputSwitchByFeederId(ctx, feederId)
	if err != nil || switchDTO == nil {
		log.Printf("馈线%s查询出线开关为空", feederId)
		return nil, err
	}
	switchId := switchDTO.ID

	// 从topo服务获取树
	treeNode, err := s.balanceService.QueryRelationShipByGraphId(ctx, graphId, switchId)
	if err != nil || treeNode == nil {
		log.Printf("馈线%s查询topo树为空", graphId)
		return nil, err
	}

	// 处理树
	processedTree := s.processNode(treeNode, "", 0, 0, 0)
	if processedTree == nil {
		return nil, nil
	}

	idToNumber := make(map[string]int) // 原始 ID -> 数字节点
	numericTree := make(map[int][]int) // 数字节点树
	counter := 0                       // 数字计数器

	// 递归构建数字树
	s.buildNumericTree(processedTree, idToNumber, numericTree, &counter)

	nodeCount := len(idToNumber)
	resistance := make([]float64, nodeCount-1)
	impedance := make([]float64, nodeCount-1)
	voltage := make([]float64, nodeCount)

	// 暂时定为全部是标准电压10kv
	for i := range voltage {
		voltage[i] = 10.0
	}

	// 生成0-n的数字序列
	nodes := make([]int, nodeCount)
	for i := range nodes {
		nodes[i] = i
	}

	// 构建 impedance 和 resistance
	s.buildImpedanceList(processedTree, idToNumber, impedance, resistance)

	// 通过推演平台组装初始化电压
	success := s.initVoltageByDeduction(ctx, idToNumber, voltage)
	if !success {
		// 如果推演平台无法连接，则模拟压降
		s.calculateVoltages(numericTree, 0, voltage)
	}

	sensitivityOut := utils.CalculateSensitivityMatrix(numericTree, nodes, voltage, resistance, impedance)
	return sensitivityOut, nil
}

// processNode 处理树节点，返回处理后的节点（可能为nil如果被过滤）
func (s *SensitivityServiceImpl) processNode(node *TreeNodeDTO, parentId string, inheritedLength, inheritedResistance, inheritedImpedance float64) *TreeNodeDTO {
	if node == nil {
		return nil
	}

	nodeType := node.Attributes["type"]

	// 处理ACLineSegment节点
	if nodeType == "ACLineSegment" {
		currentLength := 0.0
		impedance := 0.0
		resistance := 0.0
		R := 0.0
		X := 0.0

		kind := node.Attributes["kind"]
		feederImpedance := s.getFeederImpedance(kind)
		if feederImpedance != nil {
			R = feederImpedance.Resistance
			X = feederImpedance.Reactance
		} else {
			log.Printf("未找到馈线型号%s的阻抗信息", kind)
		}

		lengthStr := node.Attributes["Length"]
		if lengthStr != "" {
			if length, err := strconv.ParseFloat(lengthStr, 64); err == nil {
				currentLength = length
				resistance = R * currentLength / 1000.0
				impedance = X * currentLength / 1000.0
			}
		}

		totalLength := inheritedLength + currentLength
		totalImpedance := inheritedImpedance + impedance
		totalResistance := inheritedResistance + resistance

		// ACLineSegment节点自身被过滤，只处理子节点
		if len(node.Children) == 0 {
			return nil // 没有子节点，整个分支被移除
		}

		// 递归处理子节点（继承累加的Length）
		var result *TreeNodeDTO
		for _, child := range node.Children {
			processed := s.processNode(child, parentId, totalLength, totalResistance, totalImpedance)
			if processed != nil {
				if result == nil {
					result = processed // 只保留第一个有效子节点
				} else {
					// 如果有多个子节点，合并它们的处理结果
					result.Children = append(result.Children, processed)
				}
			}
		}
		return result
	}

	// 处理非ACLineSegment节点
	newNode := &TreeNodeDTO{
		ID:         node.ID,
		ParentID:   parentId,
		Attributes: make(map[string]string),
		Children:   make([]*TreeNodeDTO, 0),
	}
	for k, v := range node.Attributes {
		newNode.Attributes[k] = v
	}

	// 如果有继承的Length值，添加到当前节点
	if inheritedLength > 0 {
		currentLength := 0.0
		if lengthStr, ok := newNode.Attributes["Length"]; ok {
			if length, err := strconv.ParseFloat(lengthStr, 64); err == nil {
				currentLength = length
			}
		}
		newNode.Attributes["Length"] = strconv.FormatFloat(currentLength+inheritedLength, 'f', -1, 64)
	}

	// 添加阻抗字段
	if inheritedResistance > 0 {
		currentResistance := 0.0
		if resistanceStr, ok := newNode.Attributes["Resistance"]; ok {
			if resistance, err := strconv.ParseFloat(resistanceStr, 64); err == nil {
				currentResistance = resistance
			}
		}
		newNode.Attributes["Resistance"] = strconv.FormatFloat(currentResistance+inheritedResistance, 'f', -1, 64)
	}

	// 添加电抗字段
	if inheritedImpedance > 0 {
		currentImpedance := 0.0
		if impedanceStr, ok := newNode.Attributes["Impedance"]; ok {
			if impedance, err := strconv.ParseFloat(impedanceStr, 64); err == nil {
				currentImpedance = impedance
			}
		}
		newNode.Attributes["Impedance"] = strconv.FormatFloat(currentImpedance+inheritedImpedance, 'f', -1, 64)
	}

	// 处理子节点（父节点ID设为当前节点ID）
	for _, child := range node.Children {
		processed := s.processNode(child, node.ID, 0, 0, 0) // 重置继承Length
		if processed != nil {
			newNode.Children = append(newNode.Children, processed)
		}
	}

	return newNode
}

// getFeederImpedance 获取馈线阻抗（带缓存）
func (s *SensitivityServiceImpl) getFeederImpedance(feederType string) *FeederImpedance {
	if feederType == "" || feederType == "null" {
		return nil
	}

	// 按空格分割字符串
	parts := strings.Fields(feederType)
	if len(parts) == 0 {
		return nil
	}

	// 取第一个元素
	firstPart := parts[0]

	// 将 * 替换为 ×
	result := strings.ReplaceAll(firstPart, "*", "×")

	// 先查缓存
	s.impedanceCacheMutex.RLock()
	if impedance, ok := s.impedanceCache[result]; ok {
		s.impedanceCacheMutex.RUnlock()
		return impedance
	}
	s.impedanceCacheMutex.RUnlock()

	// 查数据库
	ctx := context.Background()
	impedance, err := s.feederImpedanceRepo.FindByFeederType(ctx, result)
	if err != nil {
		log.Printf("查询馈线型号%s的阻抗信息失败: %v", result, err)
		return nil
	}

	if impedance != nil {
		s.impedanceCacheMutex.Lock()
		s.impedanceCache[result] = impedance
		s.impedanceCacheMutex.Unlock()
	} else {
		log.Printf("未找到馈线型号%s的阻抗信息,源type为：%s", result, feederType)
	}

	return impedance
}

// buildNumericTree 递归构建数字树
func (s *SensitivityServiceImpl) buildNumericTree(node *TreeNodeDTO, idToNumber map[string]int, numericTree map[int][]int, counter *int) {
	if node == nil {
		return
	}

	// 分配数字 ID
	numericId := *counter
	*counter++
	idToNumber[node.ID] = numericId

	// 初始化当前节点的子节点列表
	childrenIds := make([]int, 0)
	numericTree[numericId] = childrenIds

	// 递归处理子节点
	if len(node.Children) > 0 {
		for _, child := range node.Children {
			s.buildNumericTree(child, idToNumber, numericTree, counter)
			childrenIds = append(childrenIds, idToNumber[child.ID])
		}
		numericTree[numericId] = childrenIds
	}
}

// buildImpedanceList 构建阻抗列表
func (s *SensitivityServiceImpl) buildImpedanceList(tree *TreeNodeDTO, idToNumber map[string]int, impedance, resistance []float64) {
	if tree == nil {
		return
	}

	id := tree.ID
	if numericId, ok := idToNumber[id]; ok && numericId != 0 {
		impedanceStr := tree.Attributes["Impedance"]
		resistanceStr := tree.Attributes["Resistance"]

		if impedanceStr != "" {
			if val, err := strconv.ParseFloat(impedanceStr, 64); err == nil {
				impedance[numericId-1] = val
			}
		}
		if resistanceStr != "" {
			if val, err := strconv.ParseFloat(resistanceStr, 64); err == nil {
				resistance[numericId-1] = val
			}
		}
	}

	// 递归处理子节点
	for _, child := range tree.Children {
		s.buildImpedanceList(child, idToNumber, impedance, resistance)
	}
}

// initVoltageByDeduction 通过推演平台初始化电压
func (s *SensitivityServiceImpl) initVoltageByDeduction(ctx context.Context, idToNumber map[string]int, voltage []float64) bool {
	if len(idToNumber) == 0 {
		return false
	}

	data := make([]*DeductionDTO, 0, len(idToNumber))
	for id := range idToNumber {
		data = append(data, &DeductionDTO{
			Mrid:    id,
			Analogs: []string{"LinV_phsAB"},
		})
	}

	httpDTO := &HttpDeductionDTO{
		Data:        data,
		NeedQuality: true,
		TableName:   "data_device",
	}

	responseList, err := s.deductionDataService.DeductionHttp(ctx, httpDTO)
	if err != nil {
		log.Printf("推演平台数据异常: %v", err)
		return false
	}

	if len(responseList) == 0 {
		log.Println("推演平台无数据返回！")
		return false
	}

	responseMap := make(map[string]*ResponseDeductionDTO)
	for _, resp := range responseList {
		if resp != nil {
			responseMap[resp.Mrid] = resp
		}
	}

	for id, number := range idToNumber {
		if resp, ok := responseMap[id]; ok {
			if len(resp.Analogs) == 0 {
				voltage[number] = 9.95 // 缺失值补充默认值
			} else {
				analog := resp.Analogs[0]
				if analog.Quality != nil && *analog.Quality == 1 {
					if analog.ValueSource != nil {
						if *analog.ValueSource == 0 && analog.Value != nil {
							voltage[number] = *analog.Value
						} else if *analog.ValueSource == 1 && analog.CalcValue != nil {
							voltage[number] = *analog.CalcValue
						} else {
							voltage[number] = 9.95
						}
					} else {
						voltage[number] = 9.95
					}
				} else {
					voltage[number] = 9.95
				}
			}
		} else {
			voltage[number] = 9.95 // 缺失值补充默认值
		}
	}

	voltage[0] = 10.0 // 0节点补充默认值
	return true
}

// calculateVoltages 模拟电压降计算
func (s *SensitivityServiceImpl) calculateVoltages(numericTree map[int][]int, rootNode int, voltage []float64) {
	voltageMap := make(map[int]float64)
	queue := list.New()

	// 初始化根节点电压为10.0 kV
	voltageMap[rootNode] = 10.0
	queue.PushBack(rootNode)

	for queue.Len() > 0 {
		elem := queue.Front()
		parent := elem.Value.(int)
		queue.Remove(elem)

		parentVoltage := voltageMap[parent]

		// 遍历所有子节点
		children := numericTree[parent]
		for _, child := range children {
			voltageMap[child] = parentVoltage - 0.01 // 子节点比父节点低0.01
			queue.PushBack(child)
		}
	}

	for node, value := range voltageMap {
		if value < 9.7 {
			voltage[node] = 9.7
		} else {
			voltage[node] = value
		}
	}
}

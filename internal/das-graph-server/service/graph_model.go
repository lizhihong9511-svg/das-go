package service

import (
	"context"
	"fmt"
	"git.utapp.cn/das-go/internal/das-graph-server/model"
	"git.utapp.cn/das-go/internal/das-graph-server/store/graphdatabase"
	"git.utapp.cn/das-go/internal/pkg/code"
	"git.utapp.cn/das-go/internal/pkg/httpclient/api"
	"git.utapp.cn/das-go/internal/pkg/httpclient/yfkclient"
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/errors"
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/log"
	"github.com/FalkorDB/falkordb-go/v2"
	"github.com/beevik/etree"
	"github.com/google/uuid"
	"io"
	"os"
	"sort"
	"strings"
	"time"
	"unicode"
)

// GraphModelService 图模型服务接口。
//
// 负责 CIM 文件解析 → 图模型构建 → 图数据库导入的完整链路。
type GraphModelService interface {
	// genModel 根据 CIM 文件路径在图数据库中构建图模型（私有方法，不对外暴露）。
	genModel(ctx context.Context, graphId string, cimFilePath string) error

	// cleanModel 清理指定 graphId 在图数据库中的所有节点与关系。
	cleanModel(ctx context.Context, graphId string) error

	// generateLedgerAndPoint 根据图模型生成台账与量测点（设备/连接点/属性同步至业务库）。
	generateLedgerAndPoint(ctx context.Context, filePath string, graphId string, subregionId string) (*api.ImportEquipmentDto, error)

	// BuildGraphFromCIM 解析 CIM 文件字节内容，返回内存中的 Graph 对象（不入库）。
	BuildGraphFromCIM(ctx context.Context, graphId string, cimContent []byte) (*model.Graph, error)
}

func newGraphModelService(graphdb *falkordb.FalkorDB) GraphModelService {
	return &graphModelService{graphdb: graphdb}
}

type graphModelService struct {
	graphdb *falkordb.FalkorDB
}

func (s *graphModelService) BuildGraphFromCIM(ctx context.Context, graphId string, cimContent []byte) (*model.Graph, error) {
	_ = ctx

	// 步骤1: 解析CIM内容，提取所有设备节点和关系
	xmlNodes, err := parseCIMContent(graphId, cimContent)
	if err != nil {
		return nil, errors.Errorf("解析CIM内容失败: %v", err)
	}

	// 步骤2: 初始化图结构
	graph := &model.Graph{
		GraphID:       graphId,
		GraphNodes:    make(map[string]*model.GraphNode),    // 节点映射: 节点ID -> 节点对象
		AdjacencyList: make(map[string]map[string]struct{}), // 邻接表: 节点ID -> 邻居节点ID集合
	}

	// 步骤3: 获取区域信息（SubGeographicalRegion）
	// 同一张图的所有设备通常属于同一个区域
	regionId := ""
	for _, node := range xmlNodes {
		if node["type"] == "SubGeographicalRegion" {
			regionId = node["id"]
			break
		}
	}

	// 步骤4: 创建设备节点（过滤掉Terminal端子节点）
	// Terminal仅用于建立连接关系，不作为独立的设备节点
	nodeIds := make(map[string]bool)
	for id, node := range xmlNodes {
		if node["type"] == "Terminal" {
			continue
		}
		nodeIds[id] = true
	}

	// 步骤5: 为每个设备创建GraphNode对象
	for id := range nodeIds {
		node := xmlNodes[id]
		if node == nil {
			log.Warnf("%s-%s节点不存在:", graphId, id)
			continue
		}

		// 构建节点属性（过滤忽略的属性并去除空白字符）
		prop := make(map[string]string)
		for key, value := range node {
			if _, shouldIgnore := IgnoreProperties[key]; shouldIgnore {
				continue
			}
			cleanedValue := strings.ReplaceAll(value, " ", "")
			prop[key] = cleanedValue
		}

		// 添加区域信息到节点属性
		if regionId != "" {
			prop["region"] = regionId
		}

		// 获取多级标签（如 "Equipment:Switch"）
		label := getMultiLabel(node["type"])
		labels := make(map[string]bool)
		for _, l := range strings.Split(label, ":") {
			labels[l] = true
		}

		// 创建图节点并设置属性和标签
		gNode := model.NewGraphNode(id, node["name"], node["type"])
		gNode.Properties = prop
		gNode.Labels = labels

		graph.GraphNodes[id] = gNode
	}

	// 步骤6: 构建连接关系（通过Terminal建立设备间的连接）
	// Terminal的作用：将共享同一个ConnectivityNode的ConductingEquipment连接起来
	// 例如：Terminal1(CN_A -> Equip1), Terminal2(CN_A -> Equip2) => Equip1 <-> Equip2
	connectivityNodeMap := make(map[string][]string)
	for _, node := range xmlNodes {
		if node["type"] != "Terminal" {
			continue
		}

		connectivityNode := node["ConnectivityNode"]
		conductingEquipment := node["ConductingEquipment"]

		// 跳过无效的Terminal
		if connectivityNode == "" || conductingEquipment == "" {
			continue
		}

		// 确保导电设备存在于图中
		if _, exists := graph.GraphNodes[conductingEquipment]; !exists {
			continue
		}

		// 按ConnectivityNode分组，找到所有连接到同一个连接点的设备
		connectivityNodeMap[connectivityNode] = append(connectivityNodeMap[connectivityNode], conductingEquipment)
	}

	// 为每个ConnectivityNode下的所有ConductingEquipment建立双向连接
	for _, equipments := range connectivityNodeMap {
		if len(equipments) < 2 {
			continue
		}

		// 两两建立连接（完全图）
		for i := 0; i < len(equipments); i++ {
			for j := i + 1; j < len(equipments); j++ {
				fromId := equipments[i]
				toId := equipments[j]

				// 建立双向连接: A -> B 和 B -> A
				if graph.AdjacencyList[fromId] == nil {
					graph.AdjacencyList[fromId] = make(map[string]struct{})
				}
				graph.AdjacencyList[fromId][toId] = struct{}{}

				if graph.AdjacencyList[toId] == nil {
					graph.AdjacencyList[toId] = make(map[string]struct{})
				}
				graph.AdjacencyList[toId][fromId] = struct{}{}
			}
		}
	}

	log.Infof("图构建完成: graphId=%s, 节点数=%d, 连接关系数=%d",
		graphId, len(graph.GraphNodes), len(graph.AdjacencyList))

	return graph, nil
}

// GenModel 生成模型
func (s *graphModelService) genModel(ctx context.Context, graphId string, cimFilePath string) error {
	// 检查文件是否存在
	_, err := os.Stat(cimFilePath)
	if err != nil {
		if os.IsNotExist(err) {
			// 业务错误：文件不存在，暴露具体业务信息
			return errors.WithCode(code.ErrRecordNotFound, "拓扑模型文件不存在，请在图形管理重新设置！ graphId: [%s], cimFilePath: [%s]", graphId, cimFilePath)
		}
		return err
	}
	log.Infof("图数据库开始更新, fileName: [%s]", graphId)
	nodesMap, err := parseCimFile(graphId, cimFilePath)
	if err != nil {
		return err
	}
	err = s.cleanModel(ctx, graphId)
	if err != nil {
		return err
	}
	nodeStatementList := generateUpdateNodeCqlStatementList(nodesMap, graphId)
	relationStatementList := generateRelationCqlStatementList(nodesMap, graphId)
	log.Infof(
		"nodeStatementList.size: %d, relationStatementList.size: %d",
		len(nodeStatementList),
		len(relationStatementList))
	startTime := time.Now()
	pipe := s.graphdb.Conn.Pipeline()
	for _, stmt := range nodeStatementList {
		pipe.Do(ctx, "GRAPH.QUERY", graphdatabase.REAL_TIME_GRAPH, stmt)
	}
	_, err = pipe.Exec(ctx)
	if err != nil {
		log.Errorf("节点更新失败: %v", err)
		return err
	}
	nodeDuration := time.Since(startTime).Milliseconds()
	log.Infof("节点更新完毕, fileName: [%s], executeTime: [%d]ms", graphId, nodeDuration)

	startTime = time.Now()
	pipe = s.graphdb.Conn.Pipeline()
	for _, stmt := range relationStatementList {
		pipe.Do(ctx, "GRAPH.QUERY", graphdatabase.REAL_TIME_GRAPH, stmt)
	}
	_, err = pipe.Exec(ctx)
	if err != nil {
		log.Errorf("关系更新失败: %v", err)
		return err
	}
	relationDuration := time.Since(startTime).Milliseconds()
	log.Infof("关系更新完毕, fileName: [%s], executeTime: [%d]ms", graphId, relationDuration)

	log.Infof("图数据库更新完毕, fileName: [%s], nodeExecuteTime: [%d]ms, relationExecuteTime: [%d]ms, totalTime: [%d]ms",
		graphId, nodeDuration, relationDuration, nodeDuration+relationDuration)
	return err
}

// CleanModel 清理模型
// 注意: falkordb-go 没有对应的事务，这里并发一旦上来了，非常容易导致错误
// 这里使用了 TxPipeline 但这里是redis的事务管道不知道是否有效
func (s *graphModelService) cleanModel(ctx context.Context, graphId string) error {
	log.Infof("开始清理拓扑模型:[%s]", graphId)
	graph := s.graphdb.SelectGraph(graphdatabase.REAL_TIME_GRAPH)
	// 获取该图下的所有节点和不可删除节点
	query := "MATCH(f:FILE {id:'" + graphId + "'})<-[:FILE_TO]-(n:GRAPH_NODE) " +
		"RETURN COLLECT(n.id) as allIds, " +
		"COLLECT(CASE WHEN n.fileName CONTAINS '" + FileNameDelimiter + "' THEN n.id ELSE null END) as keepIds"
	result, err := graph.Query(query, nil, nil)
	if err != nil {
		return errors.Errorf("查询节点失败: %v", err)
	}

	var allIds, keepIds []string
	if result.Next() {
		record := result.Record()
		allIds = getStringSliceFromResult(record, "allIds")
		keepIds = getStringSliceFromResult(record, "keepIds")
	}

	// 计算需要删除的节点
	keepIdSet := make(map[string]struct{})
	for _, id := range keepIds {
		keepIdSet[id] = struct{}{}
	}

	var deleteIds []string
	for _, id := range allIds {
		if _, exists := keepIdSet[id]; !exists {
			deleteIds = append(deleteIds, id)
		}
	}
	pipe := s.graphdb.Conn.TxPipeline()

	// 删除可删除的节点
	const BatchSize = 2000
	for i := 0; i < len(deleteIds); i += BatchSize {
		end := i + BatchSize
		if end > len(deleteIds) {
			end = len(deleteIds)
		}
		batchDeleteList := deleteIds[i:end]

		idList := "'" + strings.Join(batchDeleteList, "','") + "'"
		query = "MATCH(n:GRAPH_NODE) WHERE n.id in [" + idList + "]\nDELETE n"
		pipe.Do(ctx, "GRAPH.QUERY", graphdatabase.REAL_TIME_GRAPH, query)
	}

	// 修改不可删除节点的 fileName
	if len(keepIds) > 0 {
		idList := "'" + strings.Join(keepIds, "','") + "'"
		query = "UNWIND [" + idList + "] as nodeId\n" +
			"MATCH (p:GRAPH_NODE {id: nodeId}) SET p.fileName = REPLACE(" +
			"REPLACE(p.fileName, '" + FileNameDelimiter + graphId + "', '')," +
			"'" + graphId + FileNameDelimiter + "','')"
		pipe.Do(ctx, "GRAPH.QUERY", graphdatabase.REAL_TIME_GRAPH, query)
	}

	query = "MATCH(:FILE {id:'" + graphId + "'})<-[:FILE_TO]-(:GRAPH_NODE)-[r {fileName: '" + graphId + "'}]->(:GRAPH_NODE)\n" +
		"DELETE r"

	pipe.Do(ctx, "GRAPH.QUERY", graphdatabase.REAL_TIME_GRAPH, query)

	// 修改不是由该图单独提供的关系
	query = "MATCH(:FILE {id:'" + graphId +
		"'})<-[:FILE_TO]-(:GRAPH_NODE)-[r]->(:GRAPH_NODE)\n" +
		"WHERE r.fileName CONTAINS '" + graphId + "'" +
		"SET r.fileName = REPLACE(REPLACE(r.fileName, '" + FileNameDelimiter + graphId +
		"', ''),'" + graphId + FileNameDelimiter + "','')"
	pipe.Do(ctx, "GRAPH.QUERY", graphdatabase.REAL_TIME_GRAPH, query)

	// 删除 FILE 节点
	query = "MATCH(currentFile:FILE {id:'" + graphId + "'}) DELETE currentFile"
	pipe.Do(ctx, "GRAPH.QUERY", graphdatabase.REAL_TIME_GRAPH, query)

	_, err = pipe.Exec(ctx)
	return err
}

func (s *graphModelService) generateLedgerAndPoint(ctx context.Context, filePath string, graphId string, subregionId string) (*api.ImportEquipmentDto, error) {
	_ = ctx
	fd, err := os.Open(filePath)
	if err != nil {
		return nil, errors.WithStack(err)
	}
	doc := etree.NewDocument()
	if _, err := doc.ReadFrom(fd); err != nil {
		return nil, err
	}

	root := doc.Root()
	idPropertiesMap := make(map[string]map[string]string)

	for _, element := range root.ChildElements() {
		m := make(map[string]string)
		m["fileName"] = graphId

		// 获取类型（去掉命名空间前缀）
		typeName := element.Tag
		if idx := strings.Index(typeName, ":"); idx != -1 {
			typeName = typeName[idx+1:]
		}
		m["type"] = typeName

		// 获取 id
		id := element.SelectAttrValue("rdf:ID", "")
		m["id"] = id

		// Terminal 特殊处理 sequenceNumber
		if typeName == "Terminal" {
			parts := strings.Split(id, "_")
			if len(parts) > 0 {
				m["sequenceNumber"] = parts[len(parts)-1]
			}
		}

		// 解析子元素
		for _, child := range element.ChildElements() {
			key := child.Tag
			if idx := strings.Index(key, "."); idx != -1 {
				key = key[idx+1:]
			}

			value := child.Text()
			if value == "" {
				value = child.SelectAttrValue("rdf:resource", "")
			}

			// 忽略指定属性
			if _, ok := IgnoreProperties[key]; ok {
				continue
			}

			// 处理大写开头且以 # 开头的值
			if len(key) > 0 && unicode.IsUpper(rune(key[0])) && len(value) > 0 && value[0] == '#' {
				m[key] = value[1:]
			} else {
				m[key] = value
			}
		}

		idPropertiesMap[id] = m
	}
	importEquipmentDto := &api.ImportEquipmentDto{
		SubregionId:  subregionId,
		GraphId:      graphId,
		EquipmentMap: idPropertiesMap,
	}

	err = yfkclient.NewYfkHttpClient().EquipmentService().ImportEquipment(ctx, importEquipmentDto)
	if err != nil {
		return nil, errors.Wrap(err, "调用设备导入Dubbo接口异常")
	}
	return importEquipmentDto, nil
}

func getStringSliceFromResult(record *falkordb.Record, key string) []string {
	val, ok := record.Get(key)
	if !ok || val == nil {
		return nil
	}

	ids, ok := val.([]interface{})
	if !ok {
		return nil
	}

	var result []string
	for _, id := range ids {
		if id != nil {
			result = append(result, id.(string))
		}
	}
	return result
}

func parseCimFile(fileName string, filePath string) (map[string]map[string]string, error) {
	file, err := os.Open(filePath)
	if err != nil {
		return nil, errors.Errorf("打开文件失败: %v", err)
	}
	defer func(file *os.File) {
		_ = file.Close()
	}(file)

	// 从输入流读取 XML
	data, err := io.ReadAll(file)
	if err != nil {
		return nil, errors.Errorf("读取输入流失败: %v", err)
	}
	return parseCIMContent(fileName, data)
}
func parseCIMContent(fileName string, data []byte) (map[string]map[string]string, error) {
	// 创建文档对象
	doc := etree.NewDocument()
	// 解析 XML
	if err := doc.ReadFromBytes(data); err != nil {
		return nil, errors.Errorf("解析XML失败: %v", err)
	}

	// 获取根元素
	root := doc.Root()
	if root == nil {
		return nil, errors.Errorf("XML文档没有根元素")
	}
	// 获取所有子节点
	idPropertiesMap := make(map[string]map[string]string)
	tcCnt := make(map[string]int)
	outputSwitchId := ""
	substationId := ""

	// 遍历根元素的子元素
	for _, node := range root.ChildElements() {
		// 创建属性映射
		nodeMap := make(map[string]string)
		nodeMap["fileName"] = fileName

		// 获取节点类型（去掉命名空间前缀）
		nodeName := node.Tag
		typeName := nodeName
		if idx := strings.Index(nodeName, ":"); idx != -1 {
			typeName = nodeName[idx+1:]
		}
		nodeMap["type"] = typeName

		// 获取 rdf:ID 属性
		id := node.SelectAttrValue("rdf:ID", "")
		if id == "" {
			continue
		}
		nodeMap["id"] = id

		// Terminal 特殊处理：提取 sequenceNumber
		if typeName == "Terminal" {
			parts := strings.Split(id, "_")
			if len(parts) > 0 {
				nodeMap["sequenceNumber"] = parts[len(parts)-1]
			}
		}

		// 遍历子元素
		for _, child := range node.ChildElements() {
			// 获取键名（去掉命名空间前缀）
			key := child.Tag
			if idx := strings.LastIndex(key, "."); idx != -1 {
				key = key[idx+1:]
			}
			if idx := strings.LastIndex(key, ":"); idx != -1 {
				key = key[idx+1:]
			}

			// 获取值
			value := strings.TrimSpace(child.Text())
			if value == "" {
				value = child.SelectAttrValue("rdf:resource", "")
			}

			// 处理属性
			if _, ok := IgnoreProperties[key]; !ok {
				// 如果键名首字母大写且值以 # 开头，去掉 #
				if len(key) > 0 && unicode.IsUpper(rune(key[0])) && len(value) > 0 && value[0] == '#' {
					nodeMap[key] = value[1:]
				} else {
					nodeMap[key] = value
				}
			}
		}

		if nodeMap["mRID"] == "" {
			nodeMap["mRID"] = strings.Replace(id, "PD_", "", 1)
		}

		// Feeder 特殊处理
		if typeName == "Feeder" && (nodeMap["IsCurrentFeeder"] == "true" ||
			(nodeMap["IsCurrentFeeder"] == "" && nodeMap["NormalHeadTerminal"] != "")) {
			nodeMap["mainFeederGraphId"] = fileName
		}

		// Substation 特殊处理
		if typeName == "Substation" && nodeMap["PSRType"] == "PD_30000000" && strings.HasPrefix(id, "PD_zf01_") {
			newId := strings.Replace(id, "PD_zf01_", "PD_30000000_", 1)
			nodeMap["id"] = newId
			substationId = newId
		}

		// Breaker 特殊处理
		if typeName == "Breaker" && nodeMap["PSRType"] == "PD_30500000" &&
			nodeMap["EquipmentContainer"] != "" && strings.HasPrefix(nodeMap["EquipmentContainer"], "PD_zf01_") {
			nodeMap["EquipmentContainer"] = strings.Replace(nodeMap["EquipmentContainer"], "PD_zf01_", "PD_30000000_", 1)
			outputSwitchId = id
		}

		// 统计 Terminal 的 ConnectivityNode
		if nodeMap["type"] == "Terminal" && nodeMap["ConnectivityNode"] != "" {
			tcCnt[nodeMap["ConnectivityNode"]]++
		}

		// 添加到映射
		idPropertiesMap[id] = nodeMap
	}

	// 这段逻辑是为了兼容襄阳电科院的需求
	// 不知道当时是出于什么样的背景实现的，单纯的把原来实现逻辑翻译过来
	// 补充连接关系 - 翻译 Java Stream 代码
	if outputSwitchId != "" {
		// 查找符合条件的 ConnectivityNode
		var targetConnectivityNode string
		for _, p := range idPropertiesMap {
			// filter: "Terminal".equals(p.get("type")) && p.get("id").startsWith(finalOutputSwitchId)
			if p["type"] == "Terminal" && strings.HasPrefix(p["id"], outputSwitchId) {
				connectivityNode := p["ConnectivityNode"]
				// filter: tcCnt.get(p.get("ConnectivityNode")) == 1
				if connectivityNode != "" && tcCnt[connectivityNode] == 1 {
					targetConnectivityNode = connectivityNode
					break // findFirst()
				}
			}
		}

		// ifPresent
		if targetConnectivityNode != "" {
			// 替换 PD_ 前缀
			busbarSectionId := "PD_31100000_" + strings.Replace(targetConnectivityNode, "PD_", "", 1)

			// 创建 BusbarSection 映射 - 对应 ImmutableMap.of
			busbarSectionMap := map[string]string{
				"id":                 busbarSectionId,
				"mRID":               strings.Replace(busbarSectionId, "PD_", "", 1),
				"type":               "BusbarSection",
				"EquipmentContainer": substationId,
				"PSRType":            "PD_31100000",
				"BaseVoltage":        "PD_BaseVoltage_22",
				"name":               "虚构变电站内母线",
				"fileName":           fileName,
			}

			// 创建 Terminal 映射 - 对应 ImmutableMap.of
			terminalMap := map[string]string{
				"type":                "Terminal",
				"ConnectivityNode":    targetConnectivityNode,
				"ConductingEquipment": busbarSectionId,
			}

			idPropertiesMap[busbarSectionId] = busbarSectionMap
			idPropertiesMap[uuid.New().String()] = terminalMap

			// 记录日志 - 对应 log.info
			log.Info(fmt.Sprintf("连接关系已补充, graphId: [%s], 母线: [%v], Terminal: [%v]\n", fileName, busbarSectionMap, terminalMap))
		}
	}

	return idPropertiesMap, nil
}

// generateUpdateNodeCqlStatementList 生成更新节点的 Cypher 语句列表
func generateUpdateNodeCqlStatementList(
	nodeMap map[string]map[string]string,
	fileName string,
) []string {
	nodeGroupMap := make(map[string][]map[string]string)
	nodeCount := 0

	// 不支持动态label,因此需要将节点根据标签进行分组，依次修改
	// 过滤掉 Terminal 类型的节点，并处理属性
	for _, m := range nodeMap {
		// filter: !"Terminal".equals(m.get("type"))
		if m["type"] == "Terminal" {
			continue
		}
		nodeCount++
		obj := make(map[string]string)
		for key, value := range m {
			// filter: !IGNORE_PROPERTIES.contains(e.getKey())
			if _, shouldIgnore := IgnoreProperties[key]; !shouldIgnore {
				// 去除空白字符
				//cleanedValue := regexp.MustCompile(`\s`).ReplaceAllString(value, "")
				obj[key] = value
			}
		}

		labelKey := getMultiLabel(m["type"])
		nodeGroupMap[labelKey] = append(nodeGroupMap[labelKey], obj)
	}
	var nodeStatementList []string
	// 先生成文件节点
	fileNodeStatement := "MERGE(f:FILE {id: '" + fileName + "'})\n" +
		" SET f.updateTime='" + time.Now().Format("2006-01-02 15:04:05") + "'"
	nodeStatementList = append(nodeStatementList, fileNodeStatement)
	const BatchSize = 2000
	for labelKey, groupNodes := range nodeGroupMap {
		// 同一个分组下的节点属性含有的key不一定都一样，这里需要先记录起来，然后需要给节点补上
		// 保证同一个分组下的key是相同的
		// 不然falkordb会崩溃，超级坑爹的玩意
		objKeySet := make(map[string]struct{})
		for _, obj := range groupNodes {
			for key := range obj {
				objKeySet[key] = struct{}{}
			}
		}

		// 这里需要对key做补齐
		// [{id:1,prop1:"xxx"},{id:2,prop2:"xxx"}] =>
		// [{id:1,prop1:"xxx",prop2:null},{id:2,prop1:null,prop2:"xxx"}]
		for _, obj := range groupNodes {
			for key := range objKeySet {
				if _, exists := obj[key]; !exists {
					obj[key] = "null"
				}
			}
		}

		// 过滤掉 id 为空的节点
		var nodeList []map[string]string
		for _, node := range groupNodes {
			if node["id"] != "" {
				nodeList = append(nodeList, node)
			}
		}

		// 分批处理
		for i := 0; i < len(nodeList); i += BatchSize {
			end := i + BatchSize
			if end > len(nodeList) {
				end = len(nodeList)
			}
			batchList := nodeList[i:end]

			// 构建节点数组字符串
			var nodeStrs []string
			for _, obj := range batchList {
				// 对 key 排序
				var keys []string
				for key := range obj {
					keys = append(keys, key)
				}
				sort.Strings(keys)

				var entries []string
				for _, key := range keys {
					value := obj[key]
					if value == "null" {
						entries = append(entries, fmt.Sprintf("%s:%s", key, value))
					} else {
						entries = append(entries, fmt.Sprintf("%s:'%s'", key, value))
					}
				}
				nodeStrs = append(nodeStrs, "{"+strings.Join(entries, ",")+"}")
			}
			nodeArrStr := "[" + strings.Join(nodeStrs, ",") + "]"

			// 生成 MERGE 语句（创建节点）
			templ1 := "UNWIND " + nodeArrStr + " as node\n" +
				"MERGE(n:GRAPH_NODE {id: node.id})\n" +
				"ON CREATE SET\n" +
				" n:GRAPH_NODE:" + labelKey + ",\n" +
				" n+=node,\n" +
				" n.fileName='" + fileName + "'"

			// 生成 SET 语句（修改节点属性）
			var setClauses []string
			for key := range objKeySet {
				if key != "fileName" {
					setClauses = append(setClauses,
						fmt.Sprintf("n.%s= CASE WHEN node.%s is NOT NULL THEN node.%s ELSE n.%s END",
							key, key, key, key),
					)
				}
			}

			templ2 := "UNWIND " + nodeArrStr + " as node\n" +
				"MATCH(n:GRAPH_NODE {id: node.id})\n" +
				"SET\n" +
				strings.Join(setClauses, ",\n") + ",\n" +
				" n.fileName = CASE WHEN n.fileName IS NULL THEN '" + fileName + "'\n" +
				" WHEN n.fileName CONTAINS '" + fileName + "' THEN n.fileName\n" +
				" ELSE n.fileName + '" + FileNameDelimiter + "' + '" + fileName + "' END"

			nodeStatementList = append(nodeStatementList, templ1)
			nodeStatementList = append(nodeStatementList, templ2)
		}
	}

	log.Infof("文件: %s,待更新的节点数量为: [%d]", fileName, nodeCount+1)
	return nodeStatementList
}

// generateRelationCqlStatementList 生成关系 Cypher 语句列表
func generateRelationCqlStatementList(
	nodeMap map[string]map[string]string,
	fileName string,
) []string {
	var statementList []string
	edgeCount := 0
	// 这个沙雕数据库，UNWIND 要走索引必须要求对象中的 key 在数据库中建有对应的索引
	// 不然会全表扫描的
	// 实际上GRAPH_NODE存储的时候只有id
	// 只是为了让UNWIND方式走索引，这里建立了 id,id1两种方式分别代表原来的 from -> to 节点
	// 构建 Terminal 关系列表
	var connectRels []string
	for _, m := range nodeMap {
		if m["type"] != "Terminal" {
			continue
		}
		connectivityNode := m["ConnectivityNode"]
		conductingEquipment := m["ConductingEquipment"]
		if connectivityNode != "" && conductingEquipment != "" {
			connectRels = append(connectRels,
				"{id:'"+conductingEquipment+"',id1:'"+connectivityNode+"'}",
			)
		}
	}

	if len(connectRels) > 0 {
		cql := strings.Join(connectRels, ", ")
		updateRelationshipStatement := "UNWIND [" + cql + "] AS rel\n" +
			"MATCH (from:GRAPH_NODE {id: rel.id}) WITH from as from,rel\n" +
			"MATCH (to:GRAPH_NODE {id: rel.id1}) WITH to as to,from\n" +
			// 建立from->to的关系
			"MERGE (from)-[r:Connect]->(to)\n" +
			"ON CREATE SET r.fileName = '" + fileName + "'\n" +
			"ON MATCH SET\n" +
			" r.fileName = CASE WHEN r.fileName IS NULL THEN '" + fileName + "'\n" +
			" WHEN r.fileName CONTAINS '" + fileName + "' THEN r.fileName\n" +
			" ELSE r.fileName + '" + FileNameDelimiter + "' + '" + fileName + "' END\n" +
			"WITH from, to\n" +
			// 建立to->from的关系
			"MERGE (to)-[r2:Connect]->(from)\n" +
			"ON CREATE SET r2.fileName = '" + fileName + "'\n" +
			"ON MATCH SET\n" +
			" r2.fileName = CASE WHEN r2.fileName IS NULL THEN '" + fileName + "'\n" +
			" WHEN r2.fileName CONTAINS '" + fileName + "' THEN r2.fileName\n" +
			" ELSE r2.fileName + '" + FileNameDelimiter + "' + '" + fileName + "' END"
		edgeCount += len(connectRels) * 2
		statementList = append(statementList, updateRelationshipStatement)
	}

	// 构建其他关系
	relationMap := make(map[string][]string)
	for _, m := range nodeMap {
		if m["type"] == "Terminal" {
			continue
		}
		for key, value := range m {
			// 检查 key 首字母是否大写且不是忽略的关系
			if len(key) > 0 && unicode.IsUpper(rune(key[0])) {
				if _, shouldIgnore := IgnoreRelations[key]; !shouldIgnore {
					// 检查目标节点是否存在
					if _, exists := nodeMap[value]; exists && nodeMap[value]["type"] != "Terminal" {
						relStr := "{id:'" + m["id"] + "',id1:'" + value + "'}"
						relationMap[key] = append(relationMap[key], relStr)
					}
				}
			}
		}
	}

	for relType, rels := range relationMap {
		if len(rels) > 0 {
			cql := strings.Join(rels, ",")
			updateOtherRelationshipStatement := "UNWIND [" + cql + "] AS rel\n" +
				"MATCH (n:GRAPH_NODE {id: rel.id}) WITH n as n,rel\n" +
				"MATCH (m:GRAPH_NODE {id: rel.id1}) WITH m as m,n\n" +
				"MERGE (n)-[r:" + relType + "]->(m)\n" +
				"ON CREATE SET r.fileName = '" + fileName + "'\n" +
				"ON MATCH SET\n" +
				" r.fileName = CASE WHEN r.fileName IS NULL THEN '" + fileName + "'\n" +
				" WHEN r.fileName CONTAINS '" + fileName + "' THEN r.fileName\n" +
				" ELSE r.fileName + '" + FileNameDelimiter + "' + '" + fileName + "' END"

			statementList = append(statementList, updateOtherRelationshipStatement)
			edgeCount += len(rels)
		}
	}

	// 构建 FILE_TO 关系
	var nodeIds []string
	for _, v := range nodeMap {
		if v["type"] != "Terminal" {
			nodeIds = append(nodeIds, v["id"])
		}
	}
	edgeCount += len(nodeIds)

	const BatchSize = 5000
	for i := 0; i < len(nodeIds); i += BatchSize {
		end := i + BatchSize
		if end > len(nodeIds) {
			end = len(nodeIds)
		}
		batchIds := nodeIds[i:end]

		var relStrs []string
		for _, id := range batchIds {
			relStrs = append(relStrs, "{id1:'"+id+"',id:'"+fileName+"'}")
		}

		fileToRelation := "UNWIND [" + strings.Join(relStrs, ",") + "] as rel\n" +
			"MATCH (n:GRAPH_NODE {id: rel.id1})\n" +
			"MATCH (f:FILE {id: rel.id})\n" +
			"MERGE (n)-[:FILE_TO]->(f)"
		statementList = append(statementList, fileToRelation)
	}

	log.Infof("文件: %s,待更新的边数量:%d", fileName, edgeCount)
	return statementList
}

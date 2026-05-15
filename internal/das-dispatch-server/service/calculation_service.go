package service

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"log"
	"net/http"
	"strconv"
	"strings"
	"time"

	"git.utapp.cn/das-go/internal/das-dispatch-server/api"
	"git.utapp.cn/das-go/internal/das-dispatch-server/store"
)

// CalculationService 潮流计算服务
// 提供潮流仿真计算和优化潮流计算能力
type CalculationService interface {
	// CalcPowerFlow 潮流仿真计算接口
	// calcReqDTO: 图形ID和变压器参数，变压器参数中有功功率单位为mW，正数为送电，负数为返送；无功功率为mVar
	// 返回变压器和开关的参数，其中：
	//   开关type为Switch，PQUI对应的name分别为：p_from_mw*1000, q_from_mvar*1000, vm_from_pu*10, i_ka*1000
	//   变压器type为PowerTransformer, PQUI对应的name分别为：p_lv_mw*1000, q_lv_mvar*1000, vm_lv_pu*0.4*1000, i_lv_ka*1000
	// mw意味兆瓦，1mvar=1000kvar，pu为标幺值换算为kV要乘10，ka意为千安
	CalcPowerFlow(ctx context.Context, calcReqDTO *api.CalcReqDTO) *api.CalcItemRespDTO

	// CalcOptPowerFlow 优化潮流计算接口
	CalcOptPowerFlow(ctx context.Context, calcReqDTO *api.CalcReqDTO) *api.CalcItemRespDTO
}

// calculationService CalculationService 实现
type calculationService struct {
	feederImpedanceRepo store.FeederImpedanceRepository
}

// NewCalculationService 创建潮流计算服务
func NewCalculationService(feederImpedanceRepo store.FeederImpedanceRepository) CalculationService {
	return &calculationService{
		feederImpedanceRepo: feederImpedanceRepo,
	}
}

// CalcPowerFlow 潮流仿真计算
// 根据图形ID和变压器参数，构建电网拓扑并进行潮流仿真计算
func (s *calculationService) CalcPowerFlow(ctx context.Context, calcReqDTO *api.CalcReqDTO) *api.CalcItemRespDTO {
	graphId := calcReqDTO.GraphId

	// TODO: loadTransferTopoService.queryRelationShipByGraphId
	nodeMap, adjMap := s.queryRelationShipByGraphId(ctx, graphId)

	// 找起始节点（变电站母线）
	var startNode map[string]string
	for _, node := range nodeMap {
		if node["type"] == "BusbarSection" && node["EquipmentContainer"] != "" && strings.HasPrefix(node["EquipmentContainer"], "PD_30000000_") {
			startNode = node
			break
		}
	}
	if startNode == nil {
		log.Println("图中无变电站母线")
		return &api.CalcItemRespDTO{Data: make([]*api.CalcItemDTO, 0)}
	}

	// TODO: balanceService.queryAssetKindMapByGraphId
	assetKindMap := make(map[string]string)

	// 查询所有馈线阻抗
	feederTypePropertyMap := make(map[string]*api.FeederImpedance)
	if s.feederImpedanceRepo != nil {
		impedanceList, err := s.feederImpedanceRepo.SelectAll(ctx)
		if err != nil {
			log.Printf("查询馈线阻抗失败: %v", err)
		} else {
			for _, fi := range impedanceList {
				if fi != nil {
					feederTypePropertyMap[fi.FeederType] = fi
				}
			}
		}
	}

	calculationReqDTO := &api.CalculationReqDTO{
		Property: &api.CalculationPropertyDTO{
			Grid:        make([]*api.CalculationGridDTO, 0),
			Bus:         make([]*api.CalculationBusDTO, 0),
			SwitchX:     make([]*api.CalculationSwitchDTO, 0),
			Line:        make([]*api.CalculationLineDTO, 0),
			Transformer: make([]*api.CalculationTransformerDTO, 0),
			Load:        make([]*api.CalculationLoadDTO, 0),
			Storage:     make([]*api.CalculationStorageDTO, 0),
		},
		Relation: make(map[string]*api.CalculationRelationDTO),
	}

	// 虚构ext_grid，以出线开关作为外部电源
	v := float32(10.9)
	// 从Redis查询出线开关电压
	for _, node := range nodeMap {
		if node["type"] == "Breaker" && node["EquipmentContainer"] != "" && strings.HasPrefix(node["EquipmentContainer"], "PD_30000000_") {
			if globalRedisClient != nil && globalRedisClient.Client != nil {
				key := "t_dt_yc:" + node["id"] + ":Ua/Uab1"
				val, err := globalRedisClient.Client.HGet(ctx, key, "value").Result()
				if err == nil && val != "" {
					if f, err := strconv.ParseFloat(val, 64); err == nil {
						v = float32(f)
					}
				}
			}
			break
		}
	}

	vmPu := float64(v)
	if vmPu == 0 {
		vmPu = 1.09
	} else {
		vmPu = vmPu * 0.1
	}

	gridDTO := &api.CalculationGridDTO{
		ID:       startNode["id"] + "_ext_grid",
		Name:     startNode["name"] + "_ext_grid",
		VmPu:     vmPu,
		VaDegree: 0,
	}
	calculationReqDTO.Property.Grid = append(calculationReqDTO.Property.Grid, gridDTO)
	calculationReqDTO.Relation[gridDTO.ID] = &api.CalculationRelationDTO{
		From: startNode["id"],
	}

	// BFS遍历
	visited := make(map[string]bool)
	queue := []map[string]string{startNode}
	visited[startNode["id"]] = true

	for len(queue) > 0 {
		currentNode := queue[0]
		queue = queue[1:]

		nodeType := currentNode["type"]

		switch nodeType {
		case "BusbarSection":
			vnKv := 10.0
			if currentNode["BaseVoltage"] == "PD_BaseVoltage_22" {
				vnKv = 10.0
			} else {
				vnKv = 0.4
			}
			busDTO := &api.CalculationBusDTO{
				ID:   currentNode["id"],
				Name: currentNode["name"],
				Type: "b",
				VnKv: vnKv,
			}
			calculationReqDTO.Property.Bus = append(calculationReqDTO.Property.Bus, busDTO)

		case "ConnectivityNode":
			neighbors := adjMap[currentNode["id"]]
			vnKv := 10.0
			if (len(neighbors) == 1 && neighbors[0]["type"] == "PowerTransformer") || strings.HasSuffix(currentNode["id"], "_ConnectivityNode") {
				vnKv = 0.4
			}
			busDTO := &api.CalculationBusDTO{
				ID:   currentNode["id"],
				Name: currentNode["name"],
				Type: "n",
				VnKv: vnKv,
			}
			calculationReqDTO.Property.Bus = append(calculationReqDTO.Property.Bus, busDTO)

			// 创建虚拟线路
			for _, n := range neighbors {
				if n["type"] == "BusbarSection" {
					lineDTO := &api.CalculationLineDTO{
						ID:        currentNode["id"] + "_" + n["id"],
						Name:      currentNode["name"] + "_" + n["name"],
						ROhmPerKm: 0.001,
						XOhmPerKm: 0.001,
						CNfPerKm:  0.0,
						MaxIKa:    999999.0,
						LengthKm:  0.001,
					}
					calculationReqDTO.Property.Line = append(calculationReqDTO.Property.Line, lineDTO)
					calculationReqDTO.Relation[lineDTO.ID] = &api.CalculationRelationDTO{
						From: n["id"],
						To:   currentNode["id"],
					}
				}
			}
		}

		// 含 open 属性
		if _, ok := currentNode["open"]; ok {
			if currentNode["open"] == "true" {
				switchType := mapSwitchType(currentNode["type"])
				switchDTO := &api.CalculationSwitchDTO{
					ID:     currentNode["id"],
					Name:   currentNode["name"],
					Type:   switchType,
					Et:     "b",
					Closed: currentNode["open"] == "false",
				}
				calculationReqDTO.Property.SwitchX = append(calculationReqDTO.Property.SwitchX, switchDTO)
			} else {
				lineDTO := &api.CalculationLineDTO{
					ID:        currentNode["id"],
					Name:      currentNode["name"],
					ROhmPerKm: 0.001,
					XOhmPerKm: 0.001,
					CNfPerKm:  0.0,
					MaxIKa:    999999.0,
					LengthKm:  0.001,
				}
				calculationReqDTO.Property.Line = append(calculationReqDTO.Property.Line, lineDTO)
			}
			maps := adjMap[currentNode["id"]]
			if len(maps) == 2 {
				calculationReqDTO.Relation[currentNode["id"]] = &api.CalculationRelationDTO{
					From: maps[0]["id"],
					To:   maps[1]["id"],
				}
			}
		}

		if nodeType == "ACLineSegment" {
			feederImpedance := &api.FeederImpedance{
				Resistance:  0.2376,
				Reactance:   0.323,
				Capacitance: 0.0,
				MaxCurrent:  999999.0,
			}
			if currentNode["Assets"] != "" {
				if ft, ok := assetKindMap[currentNode["Assets"]]; ok {
					if fi, ok := feederTypePropertyMap[ft]; ok {
						feederImpedance = fi
					}
				}
			}
			length := 1.0
			if currentNode["Length"] != "" {
				length, _ = strconv.ParseFloat(currentNode["Length"], 64)
			}
			length = length / 1000

			lineDTO := &api.CalculationLineDTO{
				ID:        currentNode["id"],
				Name:      currentNode["name"],
				ROhmPerKm: feederImpedance.Resistance,
				XOhmPerKm: feederImpedance.Reactance,
				CNfPerKm:  feederImpedance.Capacitance,
				MaxIKa:    feederImpedance.MaxCurrent,
				LengthKm:  length,
			}
			calculationReqDTO.Property.Line = append(calculationReqDTO.Property.Line, lineDTO)
			maps := adjMap[currentNode["id"]]
			if len(maps) == 2 {
				calculationReqDTO.Relation[lineDTO.ID] = &api.CalculationRelationDTO{
					From: maps[0]["id"],
					To:   maps[1]["id"],
				}
			}
		}

		if nodeType == "PowerTransformer" {
			ratedMVA := currentNode["ratedMVA"]
			snMva := 630.0
			if ratedMVA != "" {
				snMva, _ = strconv.ParseFloat(ratedMVA, 64)
			}
			snMva = snMva / 1000

			transformerDTO := &api.CalculationTransformerDTO{
				ID:          currentNode["id"],
				Name:        currentNode["name"],
				SnMva:       snMva,
				VnHvKv:      10.0,
				VnLvKv:      0.4,
				VkPercent:   4.01995,
				VkrPercent:  0.4,
				PfeKw:       0.0,
				I0Percent:   0.0,
				ShiftDegree: 0.0,
			}
			calculationReqDTO.Property.Transformer = append(calculationReqDTO.Property.Transformer, transformerDTO)

			maps := adjMap[currentNode["id"]]
			idItemMap := make(map[string]*api.TransformerItemDTO)
			for _, item := range calcReqDTO.TransformerList {
				if item != nil {
					idItemMap[item.ID] = item
				}
			}

			if len(maps) == 2 {
				// 调整顺序：如果maps[0]只有一个邻居或包含peiwangkaiguan，则交换
				if len(adjMap[maps[0]["id"]]) == 1 {
					maps[0], maps[1] = maps[1], maps[0]
				} else {
					for _, n := range adjMap[maps[0]["id"]] {
						if strings.HasPrefix(n["id"], "peiwangkaiguan-") {
							maps[0], maps[1] = maps[1], maps[0]
							break
						}
					}
				}
				calculationReqDTO.Relation[transformerDTO.ID] = &api.CalculationRelationDTO{
					From: maps[0]["id"],
					To:   maps[1]["id"],
				}
			}

			if _, ok := idItemMap[currentNode["id"]]; ok && len(maps) >= 2 {
				item := idItemMap[currentNode["id"]]
				pMw := 0.01
				if item.P != nil {
					pMw = *item.P
				}
				qMvar := 0.001
				if item.Q != nil {
					qMvar = *item.Q
				}

				storageDTO := &api.CalculationStorageDTO{
					Scaling: 1.0,
					ID:      currentNode["id"] + "_storage",
					Name:    currentNode["name"] + "_storage",
					MaxEMwh: 0.06,
					PMw:     pMw,
					QMvar:   qMvar,
				}
				calculationReqDTO.Property.Storage = append(calculationReqDTO.Property.Storage, storageDTO)
				calculationReqDTO.Relation[storageDTO.ID] = &api.CalculationRelationDTO{
					From: maps[1]["id"],
				}
			}
		}

		if neighbors, ok := adjMap[currentNode["id"]]; ok {
			for _, neighbor := range neighbors {
				if !visited[neighbor["id"]] {
					queue = append(queue, neighbor)
					visited[neighbor["id"]] = true
				}
			}
		}
	}

	// TODO: 调用实际潮流计算服务
	calcResp := s.calc(ctx, calculationReqDTO)

	// 筛选开关和变压器
	idTypeMap := make(map[string]map[string]string)
	for _, node := range nodeMap {
		idTypeMap[node["id"]] = node
	}

	var data []*api.CalcItemDTO
	for _, item := range calcResp.Data {
		if node, ok := idTypeMap[item.ID]; ok {
			if _, hasOpen := node["open"]; hasOpen {
				item.Type = 10007 // Switch / Breaker
			} else if node["type"] == "PowerTransformer" {
				item.Type = 10001 // Transformer
			} else {
				continue
			}
			data = append(data, item)
		}
	}
	calcResp.Data = data
	return calcResp
}

// CalcOptPowerFlow 优化潮流计算
// TODO: 对接实际优化潮流计算引擎
func (s *calculationService) CalcOptPowerFlow(ctx context.Context, calcReqDTO *api.CalcReqDTO) *api.CalcItemRespDTO {
	log.Printf("优化潮流计算请求: %+v", calcReqDTO)
	// TODO: 实现优化潮流计算逻辑
	return &api.CalcItemRespDTO{Data: make([]*api.CalcItemDTO, 0)}
}

// queryRelationShipByGraphId 查询图形拓扑关系
// TODO: 对接拓扑服务
func (s *calculationService) queryRelationShipByGraphId(ctx context.Context, graphId string) (map[string]map[string]string, map[string][]map[string]string) {
	// nodeMap: id -> node
	// adjMap: id -> neighbors
	return make(map[string]map[string]string), make(map[string][]map[string]string)
}

// calc 调用实际潮流计算服务
func (s *calculationService) calc(ctx context.Context, req *api.CalculationReqDTO) *api.CalcItemRespDTO {
	url := GetCalcUrl()
	if url == "" {
		log.Println("潮流计算服务地址未配置")
		return &api.CalcItemRespDTO{Data: make([]*api.CalcItemDTO, 0)}
	}

	jsonData, err := json.Marshal(req)
	if err != nil {
		log.Printf("序列化潮流计算请求失败: %v", err)
		return &api.CalcItemRespDTO{Data: make([]*api.CalcItemDTO, 0)}
	}

	httpReq, err := http.NewRequestWithContext(ctx, "POST", url, bytes.NewBuffer(jsonData))
	if err != nil {
		log.Printf("创建HTTP请求失败: %v", err)
		return &api.CalcItemRespDTO{Data: make([]*api.CalcItemDTO, 0)}
	}
	httpReq.Header.Set("Content-Type", "application/json")

	client := &http.Client{Timeout: 30 * time.Second}
	resp, err := client.Do(httpReq)
	if err != nil {
		log.Printf("调用潮流计算服务失败: %v", err)
		return &api.CalcItemRespDTO{Data: make([]*api.CalcItemDTO, 0)}
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		log.Printf("潮流计算服务返回非200状态码: %d", resp.StatusCode)
		return &api.CalcItemRespDTO{Data: make([]*api.CalcItemDTO, 0)}
	}

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		log.Printf("读取响应体失败: %v", err)
		return &api.CalcItemRespDTO{Data: make([]*api.CalcItemDTO, 0)}
	}

	var calcResp api.CalcItemRespDTO
	if err := json.Unmarshal(body, &calcResp); err != nil {
		log.Printf("解析潮流计算响应失败: %v", err)
		return &api.CalcItemRespDTO{Data: make([]*api.CalcItemDTO, 0)}
	}

	return &calcResp
}

// mapSwitchType 映射开关类型
func mapSwitchType(nodeType string) string {
	switch nodeType {
	case "Breaker":
		return "CB"
	case "Disconnector":
		return "DS"
	case "GroundDisconnector":
		return "LBS"
	default:
		return "CB"
	}
}

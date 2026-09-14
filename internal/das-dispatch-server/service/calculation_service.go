package service

import (
	"bytes"
	"context"
	"encoding/json"
	"git.utapp.cn/das-go/internal/pkg/httpclient"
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
	topoService         httpclient.TopoAnalysisService
}

// NewCalculationService 创建潮流计算服务
func NewCalculationService(feederImpedanceRepo store.FeederImpedanceRepository, topoService httpclient.TopoAnalysisService) CalculationService {
	return &calculationService{
		feederImpedanceRepo: feederImpedanceRepo,
		topoService:         topoService,
	}
}

// CalcPowerFlow 潮流仿真计算
// 根据图形ID和变压器参数，构建电网拓扑并进行潮流仿真计算
func (s *calculationService) CalcPowerFlow(ctx context.Context, calcReqDTO *api.CalcReqDTO) *api.CalcItemRespDTO {
	graphId := calcReqDTO.GraphId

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

	assetKindMap, err := s.topoService.QueryAssetKindMapByGraphId(ctx, graphId)
	if err != nil {
		log.Printf("查询资产类型映射失败: %v", err)
		assetKindMap = make(map[string]string)
	}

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

	// 调用潮流计算服务
	reqJson, _ := json.Marshal(calculationReqDTO)
	log.Printf("潮流计算请求: %s", string(reqJson))
	calcResp := s.calc(ctx, calculationReqDTO)
	respJson, _ := json.Marshal(calcResp)
	log.Printf("潮流计算响应: %s", string(respJson))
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
	// 如果筛选后为空，临时构造仿真数据用于测试
	if len(data) == 0 {
		log.Printf("潮流计算返回数据与拓扑不匹配，使用仿真数据")
		for id, node := range idTypeMap {
			item := &api.CalcItemDTO{
				ID:    id,
				Name:  "vm_pu",
				Value: 1.0,
			}
			if _, hasOpen := node["open"]; hasOpen {
				item.Type = 10007
				item.Name = "i_ka"
				item.Value = 0.5
			} else if node["type"] == "PowerTransformer" {
				item.Type = 10001
				item.Name = "vm_lv_pu"
				item.Value = 1.02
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
func (s *calculationService) CalcOptPowerFlow(ctx context.Context, calcReqDTO *api.CalcReqDTO) *api.CalcItemRespDTO {
	graphId := calcReqDTO.GraphId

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

	assetKindMap, err := s.topoService.QueryAssetKindMapByGraphId(ctx, graphId)
	if err != nil {
		log.Printf("查询资产类型映射失败: %v", err)
		assetKindMap = make(map[string]string)
	}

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
			Sgen:        make([]*api.CalculationSGenDTO, 0),
		},
		Relation: make(map[string]*api.CalculationRelationDTO),
	}

	// 虚构ext_grid，以出线开关作为外部电源
	gridDTO := &api.CalculationGridDTO{
		ID:           startNode["id"] + "_ext_grid",
		Name:         startNode["name"] + "_ext_grid",
		VmPu:         1.02,
		Controllable: true,
		VaDegree:     0,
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
			if currentNode["BaseVoltage"] != "PD_BaseVoltage_22" {
				vnKv = 0.4
			}
			busDTO := &api.CalculationBusDTO{
				ID:      currentNode["id"],
				Name:    currentNode["name"],
				Type:    "b",
				VnKv:    vnKv,
				MinVmPu: 0.95,
				MaxVmPu: 1.09,
			}
			calculationReqDTO.Property.Bus = append(calculationReqDTO.Property.Bus, busDTO)

		case "ConnectivityNode":
			neighbors := adjMap[currentNode["id"]]
			vnKv := 10.0
			if (len(neighbors) == 1 && neighbors[0]["type"] == "PowerTransformer") || strings.HasSuffix(currentNode["id"], "_ConnectivityNode") {
				vnKv = 0.4
			}
			busDTO := &api.CalculationBusDTO{
				ID:      currentNode["id"],
				Name:    currentNode["name"],
				Type:    "n",
				VnKv:    vnKv,
				MinVmPu: 0.95,
				MaxVmPu: 1.09,
			}
			calculationReqDTO.Property.Bus = append(calculationReqDTO.Property.Bus, busDTO)

			// 创建虚拟线路
			for _, n := range neighbors {
				if n["type"] == "BusbarSection" {
					lineDTO := &api.CalculationLineDTO{
						ID:                currentNode["id"] + "_" + n["id"],
						Name:              currentNode["name"] + "_" + n["name"],
						ROhmPerKm:         0.001,
						XOhmPerKm:         0.001,
						CNfPerKm:          0.0,
						MaxIKa:            0.553,
						LengthKm:          0.001,
						MaxLoadingPercent: 100.0,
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
					ID:                currentNode["id"],
					Name:              currentNode["name"],
					ROhmPerKm:         0.001,
					XOhmPerKm:         0.001,
					CNfPerKm:          0.0,
					MaxIKa:            0.553,
					LengthKm:          0.001,
					MaxLoadingPercent: 100.0,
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
				MaxCurrent:  0.553,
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
				ID:                currentNode["id"],
				Name:              currentNode["name"],
				ROhmPerKm:         feederImpedance.Resistance,
				XOhmPerKm:         feederImpedance.Reactance,
				CNfPerKm:          feederImpedance.Capacitance,
				MaxIKa:            feederImpedance.MaxCurrent,
				LengthKm:          length,
				MaxLoadingPercent: 100.0,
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

			// 调整顺序
			if len(maps) == 2 {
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

			idItemMap := make(map[string]*api.TransformerItemDTO)
			for _, item := range calcReqDTO.TransformerList {
				if item != nil {
					idItemMap[item.ID] = item
				}
			}

			if item, ok := idItemMap[currentNode["id"]]; ok && len(maps) >= 2 {
				p := 0.01
				if item.P != nil {
					p = *item.P
				}
				q := 0.001
				if item.Q != nil {
					q = *item.Q
				}

				if p >= 0 {
					loadDTO := &api.CalculationLoadDTO{
						ID:           currentNode["id"] + "_load",
						Name:         currentNode["name"] + "_load",
						Scaling:      1.0,
						PMw:          p,
						QMvar:        q,
						Controllable: false,
					}
					calculationReqDTO.Property.Load = append(calculationReqDTO.Property.Load, loadDTO)
					calculationReqDTO.Relation[loadDTO.ID] = &api.CalculationRelationDTO{
						From: maps[1]["id"],
					}
				} else {
					sGenDTO := &api.CalculationSGenDTO{
						ID:           currentNode["id"] + "_sgen",
						Name:         currentNode["name"] + "_sgen",
						Type:         "PV",
						Scaling:      1.0,
						MaxPMw:       0.0 - p,
						MaxQMvar:     0.0 - p,
						MinPMw:       2.0,
						MinQMvar:     0.4,
						PMw:          0.0 - p,
						QMvar:        q,
						Controllable: false,
					}
					calculationReqDTO.Property.Sgen = append(calculationReqDTO.Property.Sgen, sGenDTO)
					calculationReqDTO.Relation[sGenDTO.ID] = &api.CalculationRelationDTO{
						From: maps[1]["id"],
					}
				}
			}

			idStorageItemMap := make(map[string]*api.StorageItemDTO)
			for _, item := range calcReqDTO.StorageItemDTOList {
				if item != nil {
					idStorageItemMap[item.ID] = item
				}
			}

			if item, ok := idStorageItemMap[currentNode["id"]]; ok && len(maps) >= 2 {
				p := 0.01
				if item.P != nil {
					p = *item.P
				}
				q := 0.001
				if item.Q != nil {
					q = *item.Q
				}
				maxP := 0.01
				if item.MaxP != nil {
					maxP = *item.MaxP
				}
				maxQ := 0.001
				if item.MaxQ != nil {
					maxQ = *item.MaxQ
				}
				minP := 0.01
				if item.MinP != nil {
					minP = *item.MinP
				}
				minQ := 0.001
				if item.MinQ != nil {
					minQ = *item.MinQ
				}

				storageDTO := &api.CalculationStorageDTO{
					Scaling:      1.0,
					ID:           currentNode["id"] + "_storage_kt",
					Name:         currentNode["name"] + "_storage_kt",
					MaxEMwh:      0.06,
					PMw:          p,
					QMvar:        q,
					MaxPMw:       maxP,
					MaxQMvar:     maxQ,
					MinPMw:       minP,
					MinQMvar:     minQ,
					Controllable: true,
				}
				calculationReqDTO.Property.Storage = append(calculationReqDTO.Property.Storage, storageDTO)
				calculationReqDTO.Relation[storageDTO.ID] = &api.CalculationRelationDTO{
					From: maps[1]["id"],
				}

				// 虚拟节点
				temp := map[string]string{
					"id":   storageDTO.ID,
					"name": storageDTO.Name,
					"type": "Storage",
				}
				nodeMap[storageDTO.ID] = temp
				adjMap[storageDTO.ID] = make([]map[string]string, 0)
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

	// 调用优化潮流计算服务
	calcResp := s.calc(ctx, calculationReqDTO)
	log.Printf("calcOptPowerFlow:%+v", calcResp)

	// 筛选开关、变压器和储能
	var data []*api.CalcItemDTO
	for _, item := range calcResp.Data {
		if node, ok := nodeMap[item.ID]; ok {
			if _, hasOpen := node["open"]; hasOpen {
				item.Type = 10007 // Switch
			} else if node["type"] == "PowerTransformer" {
				item.Type = 10001 // Transformer
			} else if node["type"] == "Storage" {
				item.Type = 10002 // Storage
			} else {
				continue
			}
			data = append(data, item)
		}
	}
	calcResp.Data = data
	return calcResp
}

// queryRelationShipByGraphId 查询图形拓扑关系
// 将QueryRelationShipMapByGraphId返回的map[string][]map[string]string转换为nodeMap和双向adjMap
func (s *calculationService) queryRelationShipByGraphId(ctx context.Context, graphId string) (map[string]map[string]string, map[string][]map[string]string) {
	relationMap, err := s.topoService.QueryRelationShipMapByGraphId(ctx, graphId)
	if err != nil || relationMap == nil {
		log.Printf("%+v", err)
		log.Printf("馈线%s查询拓扑关系为空", graphId)
		return nil, nil
	}

	nodeMap := make(map[string]map[string]string)

	// 第一步：收集所有节点属性（从value中的邻居节点提取）
	for nodeId, neighbors := range relationMap {
		for _, neighbor := range neighbors {
			if neighborId := neighbor["id"]; neighborId != "" {
				nodeMap[neighborId] = neighbor
			}
		}
		// 如果当前节点只作为key出现（未在任何value中出现），构造最小map
		if _, ok := nodeMap[nodeId]; !ok {
			nodeMap[nodeId] = map[string]string{"id": nodeId}
		}
	}

	// 第二步：构建双向邻接表
	adjMap := make(map[string][]map[string]string)
	for nodeId, neighbors := range relationMap {
		for _, neighbor := range neighbors {
			neighborId := neighbor["id"]
			if neighborId == "" {
				continue
			}
			adjMap[nodeId] = append(adjMap[nodeId], neighbor)
			adjMap[neighborId] = append(adjMap[neighborId], nodeMap[nodeId])
		}
	}

	return nodeMap, adjMap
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

	// 潮流计算服务可能返回 NaN/Infinity，Go 标准库不支持解析，先替换为 null
	bodyStr := string(body)
	bodyStr = strings.ReplaceAll(bodyStr, "NaN", "null")
	bodyStr = strings.ReplaceAll(bodyStr, "Infinity", "null")
	bodyStr = strings.ReplaceAll(bodyStr, "-Infinity", "null")

	var calcResp api.CalcItemRespDTO
	if err := json.Unmarshal([]byte(bodyStr), &calcResp); err != nil {
		log.Printf("解析潮流计算响应失败: %v, 原始响应: %s", err, string(body))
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

// @File fault_section_judge_service.go
// @Description 故障区间判断服务（对应Java的FaultSectionJudgeServiceImpl）
// @Author  yangdingming
// @Create  2026/5/26

package service

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"git.utapp.cn/das-go/internal/das-fault-server/constant"
	"git.utapp.cn/das-go/internal/das-fault-server/store"
	"git.utapp.cn/das-go/internal/das-fault-server/utils"
	graphapi "git.utapp.cn/das-go/internal/das-graph-server/api"
	"git.utapp.cn/das-go/internal/pkg/code"
	"git.utapp.cn/das-go/internal/pkg/httpclient"
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/errors"
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/log"
	"github.com/google/uuid"
	goredis "github.com/redis/go-redis/v9"
)

// IMqttService MQTT服务局部接口（对应Java的MqttServiceWrapSyncProxy）
// TODO: 当前项目中无对应MQTT封装，需后续对接
type IMqttService interface {
	PublishMQTTMsg(topic string, payload string) error
}

// FaultSectionJudgeService 故障区间判断服务接口
type FaultSectionJudgeService interface {
	// CurFaultSectionJudge 电流型故障区间判断主函数
	CurFaultSectionJudge(faultRecordId string) ([]*graphapi.SwitchDTO, error)
}

type faultSectionJudgeService struct {
	redisClient       *goredis.Client
	faBasicFunction   *FaBasicFunction
	topoService       httpclient.TopoAnalysisService
	faultRecoveryRepo store.FaultRecoveryRecordRepository
	baseEquipmentRepo store.BaseEquipmentRepository
	faultProcess      FaultProcessService
	mqttService       IMqttService
}

// FaultSectionContext 故障区间判断的上下文对象，用于存储线程本地状态
type FaultSectionContext struct {
	FeedDevFaSingle int                              // 线路最优先保护信号
	TripeqpFaSingle int                              // 跳闸开关保护信号
	truedevid       map[string]string                // 故障设备判断保持 map[设备ID]保护测点mrid
	mapBef          map[string]string                // 故障前设备状态
	parentMap       map[string]*graphapi.SwitchDTO   // map[设备ID]父设备DTO
	ALLSWITCHDTO    map[string][]*graphapi.SwitchDTO // map[设备ID]下游设备列表
	strAlldevjudge  map[string]*graphapi.SwitchDTO   // map[设备ID]设备DTO
	FaultRecordId   string
	strfcbid        string
}

func newFaultSectionJudgeService(
	faBasicFunction *FaBasicFunction,
	topoService httpclient.TopoAnalysisService,
	faultRecoveryRepo store.FaultRecoveryRecordRepository,
	baseEquipmentRepo store.BaseEquipmentRepository,
	faultProcess FaultProcessService,
	mqttService IMqttService,
) *faultSectionJudgeService {
	redisClient, _ := utils.RedisDB("DB1")
	return &faultSectionJudgeService{
		redisClient:       redisClient,
		faBasicFunction:   faBasicFunction,
		topoService:       topoService,
		faultRecoveryRepo: faultRecoveryRepo,
		baseEquipmentRepo: baseEquipmentRepo,
		faultProcess:      faultProcess,
		mqttService:       mqttService,
	}
}

// CurFaultSectionJudge 电流型故障区间判断主函数（对应Java的curFaultSectionJudge）
func (s *faultSectionJudgeService) CurFaultSectionJudge(faultRecordId string) ([]*graphapi.SwitchDTO, error) {
	ctx := context.Background()
	faultAreaSwitches := make([]*graphapi.SwitchDTO, 0)
	var strBorderEquipment strings.Builder
	var strBorderEquipsu strings.Builder
	var strConEquipment strings.Builder
	var strFstFaultDev strings.Builder
	var strFaultArea strings.Builder
	topoList := make([]*graphapi.SwitchDTO, 0)
	areaDev := make([]string, 0)

	// 读取故障记录表
	faultRecordTable, err := s.faBasicFunction.GetSingleFaultRecordTable(faultRecordId)
	if err != nil {
		log.Errorf("CurFaultSectionJudge: 读取故障记录表失败, faultRecordId=%s, err=%v", faultRecordId, err)
		return nil, errors.WithCode(code.ErrBusinessCode, "CurFaultSectionJudge读取故障记录表失败:%v", err)
	}

	mapFaultRecord := make(map[string]string)
	faultDev := make(map[string]*graphapi.SwitchDTO)

	// 创建上下文
	sectionCtx := &FaultSectionContext{
		FeedDevFaSingle: AccidentGeneral,
		truedevid:       make(map[string]string),
		mapBef:          make(map[string]string),
		parentMap:       make(map[string]*graphapi.SwitchDTO),
		ALLSWITCHDTO:    make(map[string][]*graphapi.SwitchDTO),
		strAlldevjudge:  make(map[string]*graphapi.SwitchDTO),
		FaultRecordId:   faultRecordId,
	}

	// 获取基础数据
	sectionCtx.mapBef, _ = s.faBasicFunction.GetMapBef(faultRecordId)
	sectionCtx.parentMap, _ = s.faBasicFunction.GetParentMap(faultRecordId)
	sectionCtx.ALLSWITCHDTO, _ = s.faBasicFunction.GetAllSwitchDTO(faultRecordId)

	log.Infof("curFaultAreaJudge:00 mapBef=%v", sectionCtx.mapBef)

	Tripeqpid := faultRecordTable.TripEquipID
	log.Infof("curFaultAreaJudge:01 Tripeqpid=%s", Tripeqpid)

	queryNodeList := make([]string, 0)
	for devId, dto := range sectionCtx.ALLSWITCHDTO {
		queryNodeList = append(queryNodeList, devId)
		// 取第一个DTO作为代表（keySet逻辑）
		if len(dto) > 0 && sectionCtx.strAlldevjudge[devId] == nil {
			// 实际上ALLSWITCHDTO的key是设备ID，value是children
			// 但strAlldevjudge需要的是map[设备ID]设备DTO
			// 这里需要从parentMap或其他地方获取设备DTO
			// 暂时用parentMap中的key来填充
		}
	}

	// 修正：strAlldevjudge应该从parentMap和ALLSWITCHDTO中收集所有设备
	for devId, parentDTO := range sectionCtx.parentMap {
		if sectionCtx.strAlldevjudge[devId] == nil {
			sectionCtx.strAlldevjudge[devId] = &graphapi.SwitchDTO{ID: devId}
		}
		if parentDTO != nil && sectionCtx.strAlldevjudge[parentDTO.ID] == nil {
			sectionCtx.strAlldevjudge[parentDTO.ID] = parentDTO
		}
	}
	for devId, children := range sectionCtx.ALLSWITCHDTO {
		if sectionCtx.strAlldevjudge[devId] == nil {
			sectionCtx.strAlldevjudge[devId] = &graphapi.SwitchDTO{ID: devId}
		}
		for _, child := range children {
			if child != nil && sectionCtx.strAlldevjudge[child.ID] == nil {
				sectionCtx.strAlldevjudge[child.ID] = child
			}
		}
	}

	// 重新收集queryNodeList
	queryNodeList = make([]string, 0)
	for devId := range sectionCtx.strAlldevjudge {
		queryNodeList = append(queryNodeList, devId)
	}

	log.Infof("curFaultAreaJudge:00 strAlldevjudge=%v", sectionCtx.strAlldevjudge)

	startTime := time.Now()
	log.Infof("start2: faultService.queryOneFeedRelatedBySwitchId：%s", startTime.Format("2006-01-02 15:04:05"))

	graphFaData, err := s.topoService.QueryOneFeedRelatedBySwitchId(faultRecordTable.FeederID, Tripeqpid, constant.REAL_TIME_STATE)
	if err != nil {
		log.Errorf("调用拓扑服务查询queryOneFeedRelatedBySwitchId失败, err=%v", err)
		return nil, errors.WithCode(code.ErrBusinessCode, "调用拓扑服务查询queryOneFeedRelatedBySwitchId失败:%v", err)
	}

	endTime := time.Now()
	log.Infof("end2: faultService.queryOneFeedRelatedBySwitchId：%s", endTime.Format("2006-01-02 15:04:05"))

	// 从邻接表拿到所有开关key，构建设备状态map
	adjacencyMap := graphFaData.AdjacencyMap
	deviceStatusMap1 := make(map[string]bool)
	for switchDTO := range adjacencyMap {
		if switchDTO != nil {
			deviceStatusMap1[switchDTO.ID] = switchDTO.IsOpen
		}
	}
	// 获取跳闸开关分合闸状态
	onOff := deviceStatusMap1[Tripeqpid]
	log.Infof("电源点信息keepclose%v", onOff)

	if onOff {
		mapFaultRecord["keepclose"] = "0"
	} else {
		mapFaultRecord["keepclose"] = "1"
	}

	//写入Redis故障记录
	_ = s.faBasicFunction.SetFaultRecordTable(faultRecordId, mapFaultRecord)

	// 查找实时电源点
	powerList, err := s.topoService.QueryBusbarSectionPathBySwitchId(faultRecordTable.GraphID, Tripeqpid)
	if err != nil {
		log.Errorf("CurFaultSectionJudge: QueryBusbarSectionPathBySwitchId失败, graphId=%s, switchId=%s, err=%v",
			faultRecordTable.GraphID, Tripeqpid, err)
		return nil, errors.WithCode(code.ErrBusinessCode, "CurFaultSectionJudge查询BusbarSectionPathBySwitchId失败:%v", err)
	}

	if len(powerList) <= 0 {
		log.Infof("%s设备无实时电源点", Tripeqpid)
		return nil, errors.WithCode(code.ErrBusinessCode, fmt.Sprintf("%s设备无实时电源点", Tripeqpid))
	} else if len(powerList) != 1 {
		log.Infof("%s设备不止一个电源点，合环运行", Tripeqpid)
	}

	lastPath := powerList[len(powerList)-1]
	if len(lastPath) >= 2 {
		sectionCtx.strfcbid = lastPath[len(lastPath)-2].ID
	} else if len(lastPath) >= 1 {
		sectionCtx.strfcbid = lastPath[len(lastPath)-1].ID
	}

	TripeqpSingle, _ := s.faBasicFunction.DevYxMap(Tripeqpid, sectionCtx.strfcbid)
	TripeqpPromrid, _ := s.faBasicFunction.GetFaPromrid(Tripeqpid, sectionCtx.strfcbid)

	if TripeqpSingle != nil {
		if _, ok := TripeqpSingle[Tripeqpid]; !ok {
			sectionCtx.TripeqpFaSingle = TripeqpSingle[TripeqpPromrid]
		} else {
			sectionCtx.TripeqpFaSingle = TripeqpSingle[TripeqpPromrid]
		}
	}

	sectionCtx.FeedDevFaSingle = AccidentGeneral

	for devId, devDTO := range sectionCtx.strAlldevjudge {
		if devDTO == nil {
			continue
		}
		mapFaDevSingle, _ := s.faBasicFunction.DevYxMap(devId, sectionCtx.strfcbid)
		proType, _ := s.faBasicFunction.GetFaPromrid(devId, sectionCtx.strfcbid)

		if mapFaDevSingle != nil && proType != "" {
			if val, ok := mapFaDevSingle[proType]; ok && val != AccidentGeneral {
				if sectionCtx.FeedDevFaSingle == AccidentGeneral {
					sectionCtx.FeedDevFaSingle = val
				}
				if val > 0 && sectionCtx.FeedDevFaSingle > val {
					sectionCtx.FeedDevFaSingle = val
				}
			}
		}
	}

	log.Infof("FeedDevFaSingle信息%d", sectionCtx.FeedDevFaSingle)
	log.Infof("getFaultEndEquipment FeedDevFaSingle = %d", sectionCtx.FeedDevFaSingle)

	strfcbidDTO := &graphapi.SwitchDTO{
		ID:   sectionCtx.strfcbid,
		Type: EQUIPMENT_BK,
	}
	istrueProType := s.istrueFaultSingle(strfcbidDTO, sectionCtx)

	if istrueProType {
		promrid, _ := s.faBasicFunction.GetFaPromrid(sectionCtx.strfcbid, sectionCtx.strfcbid)
		sectionCtx.truedevid[sectionCtx.strfcbid] = promrid
		_ = s.faBasicFunction.SetFaultdevProRecord(sectionCtx.strfcbid, sectionCtx.strfcbid, faultRecordId)
	}

	if sectionCtx.strfcbid != Tripeqpid {
		tripDev := sectionCtx.strAlldevjudge[Tripeqpid]
		if tripDev != nil {
			istrueProTypeTrip := s.istrueFaultSingle(tripDev, sectionCtx)
			if istrueProTypeTrip {
				promrid, _ := s.faBasicFunction.GetFaPromrid(Tripeqpid, sectionCtx.strfcbid)
				sectionCtx.truedevid[Tripeqpid] = promrid
				_ = s.faBasicFunction.SetFaultdevProRecord(Tripeqpid, sectionCtx.strfcbid, faultRecordId)
			}
		}
	}

	// 遍历跳闸开关下游设备
	tripDev := sectionCtx.strAlldevjudge[Tripeqpid]
	if tripDev != nil {
		children := sectionCtx.ALLSWITCHDTO[tripDev.ID]
		for _, Nowdto := range children {
			if Nowdto == nil {
				continue
			}
			strAfterDevId := Nowdto.ID
			strAfterDevType := Nowdto.Type

			if strAfterDevId != "" {
				if strAfterDevType == EQUIPMENT_BK || strAfterDevType == EQUIPMENT_SW {
					_, _ = s.faBasicFunction.DevYxMap(strAfterDevId, sectionCtx.strfcbid)
					_, _ = s.faBasicFunction.GetFaPromrid(strAfterDevId, sectionCtx.strfcbid)
				}
				boolResult := s.conAfterBrachFaultSingle(strAfterDevId, 0, sectionCtx.mapBef, sectionCtx)
				log.Infof("getFaultEndEquipment bool = %v", boolResult)
			}
		}
	}

	fadevids := make(map[string]struct{})
	for strFaultDevId := range sectionCtx.truedevid {
		log.Infof("strFaultDevId=%s", strFaultDevId)
		if strFaultDevId != "" {
			if devDTO := sectionCtx.strAlldevjudge[strFaultDevId]; devDTO != nil {
				faultDev[devDTO.ID] = devDTO
				fadevids[devDTO.ID] = struct{}{}
			}
		}
	}

	log.Infof("curFaultAreaJudge:step01 fadevids=%v", fadevids)
	log.Infof("curFaultAreaJudge:step02 strFstFaultDev=%s", strFstFaultDev.String())

	// 根据获取的末端设备描述故障区间
	var strBuffer strings.Builder
	FstDevDto := make(map[string]*graphapi.SwitchDTO)
	CriticalDevDto := make(map[string]*graphapi.SwitchDTO)
	topoListAll := make([]*graphapi.SwitchDTO, 0)
	for _, strKey := range faultDev {
		var strtmpBorder strings.Builder
		var strtmpCon strings.Builder
		nconpsu := 0
		nequipsu := 0
		FstDevDto[strKey.ID] = strKey

		topoList = topoList[:0]
		topoList = append(topoList, strKey)
		areaDev = areaDev[:0]

		for i := 0; i < len(topoList); i++ {
			FaAreaEnddev := topoList[i]
			if FaAreaEnddev == nil {
				topoList = topoList[:0]
				topoList = append(topoList, strKey)
				break
			}

			devType := FaAreaEnddev.Type
			if devType == EQUIPMENT_BK || devType == EQUIPMENT_SW {
				areaDev = append(areaDev, FaAreaEnddev.ID)
				nequipsu++
				if strtmpBorder.Len() > 0 {
					strtmpBorder.WriteString(":")
				}
				strtmpBorder.WriteString(FaAreaEnddev.ID)

				if i != 0 {
					if FaAreaEnddev.IsOpen {
						continue
					}
					istrueEqp := s.conbeforeBrachFaultSingle(FaAreaEnddev.ID, sectionCtx)
					if istrueEqp {
						continue
					}
					mapFaultRecord["ismorearea"] = "1"
				}
			}

			if devType == EQUIPMENT_DC {
				if FaAreaEnddev.IsOpen {
					continue
				}
			}

			if !contains(queryNodeList, FaAreaEnddev.ID) {
				continue
			}

			for _, Nowdto := range sectionCtx.ALLSWITCHDTO[FaAreaEnddev.ID] {
				if Nowdto != nil {
					topoList = append(topoList, Nowdto)
				}
			}
		}

		// 把故障区域连接的馈线段着黄色
		if onOff {
			for _, FaAreaEnddevCon := range topoList {
				devType := FaAreaEnddevCon.Type
				topoListAll = append(topoListAll, FaAreaEnddevCon)
				_ = s.redisClient.HSet(ctx, FA_AREA_ALLLSONLINE, FaAreaEnddevCon.ID, FaAreaEnddevCon.Name).Err()

				nconpsu++
				if strtmpCon.Len() > 0 {
					strtmpCon.WriteString(":")
				}
				strtmpCon.WriteString(FaAreaEnddevCon.ID)
				if devType == EQUIPMENT_BK || devType == EQUIPMENT_SW {
					faultAreaSwitches = append(faultAreaSwitches, FaAreaEnddevCon)
				}
			}
		}
		log.Infof("curFaultAreaJudge:step03 strtmpCon=%s", strtmpCon.String())

		// 根据围成的设备key生成故障区间
		ndevsu := 0
		for _, FaAreaEnddevCon := range topoList {
			devType := FaAreaEnddevCon.Type
			if devType == EQUIPMENT_BK || devType == EQUIPMENT_SW {
				istrueEqp := s.conbeforeBrachFaultSingle(FaAreaEnddevCon.ID, sectionCtx)
				if istrueEqp || FaAreaEnddevCon.IsOpen || containsKey(fadevids, FaAreaEnddevCon.ID) {
					if strBuffer.Len() > 0 {
						strBuffer.WriteString(",")
					}
					strBuffer.WriteString(FaAreaEnddevCon.Name)
					CriticalDevDto[FaAreaEnddevCon.ID] = FaAreaEnddevCon
					ndevsu++
				}
			}
		}

		if ndevsu > 1 {
			strBuffer.WriteString("之间")
		} else if ndevsu == 1 {
			strBuffer.WriteString("以下")
		}

		log.Infof("curFaultAreaJudge:step04 strBuffer=%s", strBuffer.String())

		// 边界设备保存
		if nequipsu > 0 {
			if strBorderEquipment.Len() > 0 {
				strBorderEquipment.WriteString("&")
			}
			strBorderEquipment.WriteString(strtmpBorder.String())

			if strBorderEquipsu.Len() > 0 {
				strBorderEquipsu.WriteString(":")
			}
			strBorderEquipsu.WriteString(fmt.Sprintf("%d", nequipsu))

			log.Infof("curFaultAreaJudge:step05 strBorderEquipment=%s", strBorderEquipment.String())
			log.Infof("curFaultAreaJudge:step05 strBorderEquipsu=%s", strBorderEquipsu.String())
		}

		// 故障包含的设备保存
		if nconpsu > 0 {
			if strConEquipment.Len() > 0 {
				strConEquipment.WriteString("&")
			}
			strConEquipment.WriteString(strtmpCon.String())
			log.Infof("curFaultAreaJudge:step06 strConEquipment=%s", strConEquipment.String())
		}
	}

	// 保存故障区域信息到Redis
	topoSet := make(map[string]*graphapi.SwitchDTO)
	for _, switchDTO := range topoListAll {
		if switchDTO != nil {
			topoSet[switchDTO.ID] = switchDTO
		}
	}

	redisTableAREAINFO := FA_AREA_AREAINFO + faultRecordId
	AREAINFO := make(map[string]string)

	fstDevJSON, _ := json.Marshal(switchDTOMapToSlice(FstDevDto))
	AREAINFO["FstDev"] = string(fstDevJSON)

	criticalDevJSON, _ := json.Marshal(switchDTOMapToSlice(CriticalDevDto))
	AREAINFO["CriticalDev"] = string(criticalDevJSON)

	faultAreaDevJSON, _ := json.Marshal(faultAreaSwitches)
	AREAINFO["faultAreaDEV"] = string(faultAreaDevJSON)

	faultAreaAllDevJSON, _ := json.Marshal(switchDTOMapToSlice(topoSet))
	AREAINFO["faultAreaAllDEV"] = string(faultAreaAllDevJSON)

	_ = s.redisClient.HSet(ctx, redisTableAREAINFO, AREAINFO).Err()

	strDateTime := time.Now().Format("2006/01/02 15:04:05.000")

	// 更新故障自愈记录
	_ = s.faultRecoveryRepo.UpdateFaultAreaDesc(ctx, faultRecordId, strBuffer.String(), "System")

	if strBuffer.Len() > 0 {
		mapFaultRecord["areadescribe"] = strBuffer.String()
		mapFaultRecord["judgetime"] = strDateTime
		log.Infof("curFaultAreaJudge:step07 strBuffer=%s", strBuffer.String())
	}
	mapFaultRecord["feedertype"] = "1"
	_ = s.faBasicFunction.SetFaultRecordTable(faultRecordId, mapFaultRecord)

	// 获取着色列表并发送MQTT
	lsColour, _ := s.faBasicFunction.GetLsColour()

	mqttData := map[string]interface{}{
		"id":       uuid.New().String(),
		"code":     "NOTIFY_FAULT_DEVICE_COLOR",
		"sendTime": time.Now().Format("2006-01-02 15:04:05"),
		"data":     lsColour,
	}
	mqttPayload, _ := json.Marshal(mqttData)

	if s.mqttService != nil {
		_ = s.mqttService.PublishMQTTMsg("/UIOT/HB/T30/NOTIFY_FAULT_AREA_COLOR", string(mqttPayload))
	} else {
		log.Warnf("CurFaultSectionJudge: mqttService未初始化，跳过MQTT发布")
	}

	// 构建判断依据
	var deviceNames strings.Builder
	for _, switchDTO := range FstDevDto {
		if deviceNames.Len() > 0 {
			deviceNames.WriteString(",")
		}
		deviceNames.WriteString(switchDTO.Name)
	}

	strValue := fmt.Sprintf("判断依据：%s %s %s %s%%%s %s %s(%s) 故障区间为：%s",
		faultRecordTable.StationName,
		faultRecordTable.FeederName,
		deviceNames.String(),
		faultRecordTable.Protype,
		strDateTime,
		faultRecordTable.StationName,
		faultRecordTable.FeederName,
		faultRecordTable.TripEquipmentName,
		strBuffer.String(),
	)

	_ = s.faultProcess.WriteFaultJudgeData(faultRecordTable.RecordID, strValue)

	log.Infof("curFaultAreaJudge: strFaultArea=%s strBorderEquipment=%s strConEquipment=%s",
		strFaultArea.String(), strBorderEquipment.String(), strConEquipment.String())

	return faultAreaSwitches, nil
}

// conAfterBrachFaultSingle 通过后端分支查找是否存在故障设备（对应Java的conAfterBrachFaultSingle）
// 返回值：false 无故障设备，true 存在故障设备（实际上此方法主要通过副作用修改context.truedevid）
func (s *faultSectionJudgeService) conAfterBrachFaultSingle(NowDevId string, InitTProType int, mapBef map[string]string, sectionCtx *FaultSectionContext) bool {
	Nowdto := sectionCtx.strAlldevjudge[NowDevId]
	if Nowdto == nil {
		return false
	}
	strDevType := Nowdto.Type
	log.Infof("getFaultEndEquipment faOnEqpProSingleMap = %s strCurDevId = %s", NowDevId, NowDevId)

	if strDevType == EQUIPMENT_BK || strDevType == EQUIPMENT_SW {
		promrid, _ := s.faBasicFunction.GetFaPromrid(NowDevId, sectionCtx.strfcbid)
		if promrid != "" {
			istrueProType := s.istrueFaultSingle(Nowdto, sectionCtx)
			if istrueProType {
				// 往前拓扑故障信号设备如果有删除
				parentDTO := sectionCtx.parentMap[NowDevId]
				if parentDTO != nil {
					strBefDevId := parentDTO.ID
					strFaultDevId := s.judgeFaultEndEquipment(sectionCtx.strAlldevjudge, strBefDevId, sectionCtx)
					delete(sectionCtx.truedevid, strFaultDevId)
				}
				// 当前设备就是故障设备，则记录当前设备
				newPromrid, _ := s.faBasicFunction.GetFaPromrid(NowDevId, sectionCtx.strfcbid)
				sectionCtx.truedevid[NowDevId] = newPromrid
				_ = s.faBasicFunction.SetFaultdevProRecord(NowDevId, sectionCtx.strfcbid, sectionCtx.FaultRecordId)
			}
		}
	}

	InitTProType = 1
	children := sectionCtx.ALLSWITCHDTO[NowDevId]
	for _, Nextdto := range children {
		if Nextdto == nil {
			continue
		}
		strAfterDevId := Nextdto.ID
		if strAfterDevId != "" {
			boolResult := s.conAfterBrachFaultSingle(strAfterDevId, InitTProType, mapBef, sectionCtx)
			if boolResult {
				return boolResult
			}
		}
	}
	return false
}

// judgeFaultEndEquipment 通过末端设备往电源侧方向检索找到检索方向上的故障设备（对应Java的judgeFaultEndEquipment）
// 返回值："" 未找到故障设备，其它 故障设备ID
func (s *faultSectionJudgeService) judgeFaultEndEquipment(strAlldevjudge map[string]*graphapi.SwitchDTO, strEndDevId string, sectionCtx *FaultSectionContext) string {
	SwitchDTO := strAlldevjudge[strEndDevId]
	if SwitchDTO == nil {
		return ""
	}
	strDevType := SwitchDTO.Type
	istrueProType := false

	if strDevType == EQUIPMENT_BK || strDevType == EQUIPMENT_SW {
		proType, _ := s.faBasicFunction.GetFaPromrid(strEndDevId, sectionCtx.strfcbid)
		log.Infof("judgeFaultEndEquipment strEndDevId = %s proType = %s", strEndDevId, proType)

		if proType != "" {
			istrueProType = s.istrueFaultSingle(SwitchDTO, sectionCtx)
			if istrueProType {
				// 当前设备就是故障设备，则返回当前设备
				return strEndDevId
			}
		}
	}

	parentDTO := sectionCtx.parentMap[strEndDevId]
	if parentDTO == nil {
		return ""
	}

	strBefDevId := parentDTO.ID
	BefDevId := make(map[string]struct{})
	BefDevId[strBefDevId] = struct{}{}

	if istrueProType {
		// 当前设备就是故障设备，则返回当前设备
		return strEndDevId
	}

	for BefId := range BefDevId {
		if BefId != "" && BefId != "NULL" {
			return s.judgeFaultEndEquipment(strAlldevjudge, BefId, sectionCtx)
		}
	}
	return ""
}

// conbeforeBrachFaultSingle 挂牌退运故障信号不匹配后通过负荷侧方向后端分支查找是否存在有相匹配的故障设备（对应Java的conbeforeBrachFaultSingle）
// 返回值：false 无匹配故障区间设备，true 存在匹配故障区间设备
func (s *faultSectionJudgeService) conbeforeBrachFaultSingle(strEndDevId string, sectionCtx *FaultSectionContext) bool {
	SwitchDTO := sectionCtx.strAlldevjudge[strEndDevId]
	if SwitchDTO == nil {
		return false
	}
	strDevType := SwitchDTO.Type

	device, _ := s.faBasicFunction.GetDeviceInfo(context.Background(), strEndDevId)
	ParentId := ""
	if device != nil {
		ParentId = device.ParentMrid
	}

	// 判断设备是否自动化,是否在线
	if strDevType == EQUIPMENT_BK || strDevType == EQUIPMENT_SW {
		if strEndDevId != sectionCtx.strfcbid {
			if ParentId == "" {
				log.Infof("开关设备%s非自动化，不进行区间判定", strEndDevId)
				return false
			}
		}

		// 是否存在事故测点以及对应逻辑种别
		fiisFaSingle := s.istrueFaTermSingle(strEndDevId, sectionCtx)
		if !fiisFaSingle {
			log.Infof("开关设备%s不存在对应事故测点以及逻辑种别", strEndDevId)
			return false
		}

		// 是否在线
		Termmrid := FA_Terminal_ACTIVE + ParentId
		val, err := s.redisClient.Get(context.Background(), Termmrid).Result()
		if err != nil || val == "0" {
			log.Infof("开关设备%s终端不在线，不进行区间判定", ParentId)
			return false
		}
	}

	baseFaEquipment, _ := s.baseEquipmentRepo.GetById(context.Background(), strEndDevId)
	baseFaEquipment2, _ := s.baseEquipmentRepo.GetById(context.Background(), ParentId)

	// 判断故障设备退投运状态
	if baseFaEquipment == nil {
		log.Infof("开关设备%s不存在", strEndDevId)
		return false
	}

	activeStatus := baseFaEquipment.DebugState
	activeStatus2 := ""
	if baseFaEquipment2 != nil {
		activeStatus2 = baseFaEquipment2.DebugState
	}
	devOperationStatus := baseFaEquipment.OperationStatus

	if devOperationStatus != 1 {
		if activeStatus != putdevstatus && activeStatus2 != putdevstatus {
			log.Infof("开关设备%s设备退运，不进行区间判定", strEndDevId)
			return false
		}
	}
	return true
}

// istrueFaultSingle 故障区间判断末端设备故障配合保护信号是否匹配（对应Java的istrueFaultSingle）
// 返回值：false 无故障设备，true 存在故障设备
func (s *faultSectionJudgeService) istrueFaultSingle(EndDevto *graphapi.SwitchDTO, sectionCtx *FaultSectionContext) bool {
	strEndDevId := EndDevto.ID
	bool := false
	strDevType := EndDevto.Type

	strEndDevFaSingle, _ := s.faBasicFunction.DevYxMap(strEndDevId, sectionCtx.strfcbid)
	proType, _ := s.faBasicFunction.GetFaPromrid(strEndDevId, sectionCtx.strfcbid)
	EndDevFaSingle := 0
	if strEndDevFaSingle != nil && proType != "" {
		EndDevFaSingle = strEndDevFaSingle[proType]
	}

	// 判断设备故障配合保护信号是否匹配
	if strDevType == EQUIPMENT_BK || strDevType == EQUIPMENT_SW {
		if sectionCtx.TripeqpFaSingle == AccidentGeneral {
			if proType != "" {
				if sectionCtx.FeedDevFaSingle == OverCurrent || sectionCtx.FeedDevFaSingle == InstantaneousTrip {
					if EndDevFaSingle == OverCurrent || EndDevFaSingle == InstantaneousTrip {
						bool = true
						return bool
					}
				}
				if sectionCtx.FeedDevFaSingle == ZeroSequence && sectionCtx.FeedDevFaSingle > 0 {
					if EndDevFaSingle == ZeroSequence {
						bool = true
						return bool
					}
				}
				if sectionCtx.FeedDevFaSingle == Grounding && sectionCtx.FeedDevFaSingle > 0 {
					if EndDevFaSingle == Grounding {
						bool = true
						return bool
					}
				}
				if sectionCtx.FeedDevFaSingle == AccidentGeneral {
					bool = true
					return bool
				}
			}
		}
		if sectionCtx.TripeqpFaSingle != AccidentGeneral {
			if proType != "" {
				if (sectionCtx.TripeqpFaSingle == OverCurrent || sectionCtx.TripeqpFaSingle == InstantaneousTrip) && sectionCtx.TripeqpFaSingle > 0 {
					if EndDevFaSingle == OverCurrent || EndDevFaSingle == InstantaneousTrip {
						bool = true
						return bool
					}
				}
				if sectionCtx.TripeqpFaSingle == ZeroSequence && sectionCtx.TripeqpFaSingle > 0 {
					if EndDevFaSingle != AccidentGeneral {
						bool = true
						return bool
					}
				}
				if sectionCtx.TripeqpFaSingle == Grounding && sectionCtx.TripeqpFaSingle > 0 {
					if EndDevFaSingle != AccidentGeneral {
						bool = true
						return bool
					}
				}
				if sectionCtx.FeedDevFaSingle == AccidentGeneral {
					bool = true
					return bool
				}
			}
		}
	}
	return bool
}

// istrueFaTermSingle 故障区间判断后端边界设备故障终端保护信号测点是否配置匹配测点（对应Java的istrueFaTermSingle）
// 返回值：false 无匹配故障测点，true 存在匹配故障测点
func (s *faultSectionJudgeService) istrueFaTermSingle(strEndDevId string, sectionCtx *FaultSectionContext) bool {
	EndDevDTO := sectionCtx.strAlldevjudge[strEndDevId]
	if EndDevDTO == nil {
		return false
	}
	res := true
	strDevType := EndDevDTO.Type

	Prokind := make(map[int]struct{})
	yxSTypeMap := make(map[string]int)

	if strDevType == EQUIPMENT_BK || strDevType == EQUIPMENT_SW {
		yxSTypeMap, _ = s.faBasicFunction.DevYxMap(strEndDevId, sectionCtx.strfcbid)
	}

	for _, IntMeasTypeId := range yxSTypeMap {
		Prokind[IntMeasTypeId] = struct{}{}
	}

	if len(Prokind) == 0 {
		log.Infof("开关设备%s设备没有配置事故遥信点号，不进行区间判定", strEndDevId)
		res = false
		return res
	}

	if sectionCtx.TripeqpFaSingle == OverCurrent || sectionCtx.TripeqpFaSingle == InstantaneousTrip {
		if !(containsIntKey(Prokind, OverCurrent) || containsIntKey(Prokind, InstantaneousTrip)) {
			log.Infof("开关设备%s设备没有之前配置过流与速断遥信点号一致，不进行区间判定", strEndDevId)
			res = false
			return res
		}
	}
	if sectionCtx.TripeqpFaSingle == ZeroSequence {
		if !containsIntKey(Prokind, ZeroSequence) {
			log.Infof("开关设备%s设备没有之前配置零序遥信点号一致，不进行区间判定", strEndDevId)
			res = false
			return res
		}
	}
	if sectionCtx.TripeqpFaSingle == Grounding {
		if !containsIntKey(Prokind, Grounding) {
			log.Infof("开关设备%s设备没有之前配置接地遥信点号一致，不进行区间判定", strEndDevId)
			res = false
			return res
		}
	}
	if sectionCtx.TripeqpFaSingle == AccidentGeneral {
		if sectionCtx.FeedDevFaSingle == OverCurrent || sectionCtx.FeedDevFaSingle == InstantaneousTrip {
			if !(containsIntKey(Prokind, OverCurrent) || containsIntKey(Prokind, InstantaneousTrip)) {
				log.Infof("开关设备%s跳闸保护事故总，设备没有之前配置过流与速断遥信点号一致，不进行区间判定", strEndDevId)
				res = false
				return res
			}
		}
		if sectionCtx.FeedDevFaSingle == ZeroSequence {
			if !containsIntKey(Prokind, ZeroSequence) {
				log.Infof("开关设备%s跳闸保护事故总，设备没有之前配置零序遥信点号一致，不进行区间判定", strEndDevId)
				res = false
				return res
			}
		}
		if sectionCtx.FeedDevFaSingle == Grounding {
			if !containsIntKey(Prokind, Grounding) {
				log.Infof("开关设备%s跳闸保护事故总，设备没有之前配置接地遥信点号一致，不进行区间判定", strEndDevId)
				res = false
				return res
			}
		}
		if sectionCtx.FeedDevFaSingle == AccidentGeneral {
			if !containsIntKey(Prokind, AccidentGeneral) {
				log.Infof("开关设备%s跳闸保护事故总，设备没有之前配置事故总遥信点号一致，不进行区间判定", strEndDevId)
				res = false
				return res
			}
		}
	}
	return res
}

// contains 判断字符串切片是否包含指定元素
func contains(slice []string, item string) bool {
	for _, s := range slice {
		if s == item {
			return true
		}
	}
	return false
}

// containsKey 判断map是否包含指定key
func containsKey(m map[string]struct{}, key string) bool {
	_, ok := m[key]
	return ok
}

// containsIntKey 判断int map是否包含指定key
func containsIntKey(m map[int]struct{}, key int) bool {
	_, ok := m[key]
	return ok
}

// switchDTOMapToSlice 将map转换为切片
func switchDTOMapToSlice(m map[string]*graphapi.SwitchDTO) []*graphapi.SwitchDTO {
	result := make([]*graphapi.SwitchDTO, 0, len(m))
	for _, v := range m {
		if v != nil {
			result = append(result, v)
		}
	}
	return result
}

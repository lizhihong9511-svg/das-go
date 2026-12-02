package task

import (
	"context"
	"encoding/json"
	"fmt"
	"strconv"
	"strings"
	"time"

	"git.utapp.cn/das-go/internal/das-fault-server/api"
	"git.utapp.cn/das-go/internal/das-fault-server/constant"
	"git.utapp.cn/das-go/internal/das-fault-server/enums"
	"git.utapp.cn/das-go/internal/das-fault-server/service"
	"git.utapp.cn/das-go/internal/das-fault-server/store"
	graphapi "git.utapp.cn/das-go/internal/das-graph-server/api"
	"git.utapp.cn/das-go/internal/pkg/httpclient"
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/log"
	mqtt "github.com/eclipse/paho.mqtt.golang"
	"github.com/redis/go-redis/v9"
	"go.uber.org/zap"
)

/**
 * @author wangshuo1
 * @time 2026/6/4 09:42
 * @desc
 * @version 1.0
 */

const (
	ProtectTripTimeDefault           = 30
	TripProtectTimeDefault           = 5
	CurrentFaultIntervalJudgeDefault = 30
)

type TripTask struct {
	ctx                         context.Context
	equipmentMrid               string
	tripTime                    int64 // 毫秒时间戳
	faultRecoveryRecordService  service.FaultRecoveryRecordService
	faultLineConfigService      service.FaultLineConfigService
	faultRecoveryProcessService service.FaultRecoveryProcessService
	operationRepository         store.OperationRepository
	redisClient                 *redis.Client
	yfkHttpClient               httpclient.YfkHttpClient
	dasGraphClient              httpclient.DasGraphClient
	mqttClient                  mqtt.Client
	faBasic                     *service.FaBasicFunction
}

// NewTripTask 构造函数
func NewTripTask(ctx context.Context,
	equipmentMrid string,
	tripTime int64,
	faultRecoveryRecordService service.FaultRecoveryRecordService,
	faultLineConfigService service.FaultLineConfigService,
	faultRecoveryProcessService service.FaultRecoveryProcessService,
	operationRepository store.OperationRepository,
	redisClient *redis.Client,
	yfkHttpClient httpclient.YfkHttpClient,
	dasGraphClient httpclient.DasGraphClient,
	mqttClient mqtt.Client,
	faBasic *service.FaBasicFunction) *TripTask {

	return &TripTask{
		ctx:                         ctx,
		equipmentMrid:               equipmentMrid,
		tripTime:                    tripTime,
		faultRecoveryRecordService:  faultRecoveryRecordService,
		faultLineConfigService:      faultLineConfigService,
		faultRecoveryProcessService: faultRecoveryProcessService,
		operationRepository:         operationRepository,
		redisClient:                 redisClient,
		yfkHttpClient:               yfkHttpClient,
		dasGraphClient:              dasGraphClient,
		mqttClient:                  mqttClient,
		faBasic:                     faBasic,
	}
}

// Run 执行故障处理主逻辑
func (t *TripTask) Run() {
	log.Infof("故障跳闸任务已启动 Start: equipmentId=%s, tripTime=%d", t.equipmentMrid, t.tripTime)

	tripTime := t.tripTime
	equipmentMrid := t.equipmentMrid
	yfkHttpClient := t.yfkHttpClient
	dasGraphClient := t.dasGraphClient
	redisClient := t.redisClient
	operationRepo := t.operationRepository

	// 获取配置参数默认值
	protectTripTime := ProtectTripTimeDefault
	tripProtectTime := TripProtectTimeDefault
	currentFaultIntervalJudgeTime := CurrentFaultIntervalJudgeDefault
	strFaultRecordId := service.GetStrFaRecordId(t.tripTime, t.equipmentMrid)

	// 设备信息
	equipment, err := yfkHttpClient.EquipmentService().ListVo(t.ctx, equipmentMrid)
	if err != nil {
		log.Error("调用配置服务获取设备信息失败", zap.String("equipmentMrid", equipmentMrid), zap.Error(err))
	}
	feederMrid := ""
	stationName := ""
	stationMrid := ""
	equipmentName := ""
	parentMrid := ""
	if equipment != nil {
		log.Info("设备信息", zap.String("equipmentMrid", equipmentMrid), zap.String("equipmentName", equipment.Name))
		equipmentType := equipment.EquipmentType
		if equipmentType != constant.BreakerType {
			log.Error("设备类型不属于断路器", zap.String("equipmentMrid", equipmentMrid), zap.Int("equipmentType", equipmentType))
			return
		}
		feederMrid = equipment.FeederMrid
		stationName = equipment.StationName
		stationMrid = equipment.StationMrid
		equipmentName = equipment.Name
		parentMrid = equipment.ParentMrid
	}

	// 馈线信息
	if feederMrid == "" {
		feederDTO, err := dasGraphClient.TopoAnalysisService().QueryFeederByOutputSwitchId(t.ctx, equipmentMrid)
		if err != nil {
			log.Error("调用拓扑分析服务查询馈线信息失败", zap.Error(err), zap.String("equipmentMrid", equipmentMrid))
			return
		}
		feederMrid = feederDTO.ID
	}

	// 设备名兜底：ListVo 失败/设备为 nil 时 feederMrid 可能已从台账带出，上面分支不会执行，
	// equipmentName 会保持空串写入操作票。此处统一从拓扑服务补取。
	if equipmentName == "" {
		singleNode, err := dasGraphClient.TopoAnalysisService().QuerySingleNode(t.ctx, equipmentMrid)
		if err != nil {
			log.Error("调用拓扑分析服务查询单节点信息失败", zap.Error(err), zap.String("equipmentMrid", equipmentMrid))
			return
		}
		if singleNode != nil {
			equipmentName = singleNode.Name
		}
	}
	baseFeeder, err := yfkHttpClient.BaseFeederService().GetFeeder(t.ctx, feederMrid)
	if err != nil {
		log.Error("调用配置服务查询馈线信息失败", zap.Error(err), zap.String("equipmentMrid", equipmentMrid))
		return
	}
	log.Info("馈线信息",
		zap.String("equipmentMrid", equipmentMrid),
		zap.String("feederMrid", feederMrid),
		zap.String("feederName", baseFeeder.Name))

	// 图形信息
	graphId := baseFeeder.MonitorGraph
	intGraphId, err := strconv.ParseInt(graphId, 10, 64)
	if err != nil {
		log.Error("转换图ID失败", zap.Error(err), zap.String("graphId", graphId))
		return
	}

	subregionMrid := baseFeeder.SubregionMrid
	log.Info("graphId, subregionMrid信息",
		zap.String("graphId", graphId),
		zap.String("subregionMrid", subregionMrid))

	//查找实时电源点
	busbarSectionPaths, err := dasGraphClient.TopoAnalysisService().QueryBusbarSectionPathBySwitchId(t.ctx, graphId, equipmentMrid)
	if err != nil {
		log.Error("调用拓扑分析服务查询实时电源点失败", zap.Error(err), zap.String("equipmentMrid", equipmentMrid))
		return
	}

	//log.Info("电源点信息", zap.Any("busbarSectionPath", busbarSectionPaths))
	if len(busbarSectionPaths) <= 0 {
		log.Info("设备无实时电源点", zap.String("equipmentMrid", equipmentMrid))
		return
	}
	if len(busbarSectionPaths) > 1 {
		log.Info("设备所在馈线存在合环运行", zap.String("equipmentMrid", equipmentMrid))
		return
	}
	//获取故障前合分状态
	topoFaData, err := dasGraphClient.TopoAnalysisService().QueryOneFeedRelatedBySwitchId(t.ctx, feederMrid, equipmentMrid)
	if err != nil {
		log.Error("调用图形服务查询合分状态失败", zap.Error(err), zap.String("equipmentMrid", equipmentMrid))
		return
	}
	if topoFaData == nil {
		log.Error("查询合分状态失败", zap.String("equipmentMrid", equipmentMrid))
		return
	}

	nodes := topoFaData.Nodes
	adjacencyMap := topoFaData.AdjacencyMap
	parentMap := topoFaData.ParentMap

	// 5. 保存故障前状态到 Redis
	faultBeforeState := make(map[string]string)
	for dev := range adjacencyMap {
		if dev == "" {
			continue
		}
		// 获取设备类型
		strDevType := nodes[dev].Type
		// 只保留 母线(BK) / 开关(SW) 类型设备
		if strDevType != constant.EQUIPMENT_BK && strDevType != constant.EQUIPMENT_SW {
			continue
		}
		// 默认合闸 1，分闸 0
		onOff := 1
		if nodes[dev].IsOpen {
			onOff = 0
		}
		// 跳闸设备强制设置为 1（跳闸状态）
		if nodes[dev].ID == equipmentMrid {
			faultBeforeState[nodes[dev].ID] = "1"
		} else {
			faultBeforeState[nodes[dev].ID] = strconv.Itoa(onOff)
		}
	}

	faKeepBeore := constant.FA_KEEP_BEFORE + strFaultRecordId
	faDevAllSwitchDto := constant.FA_DEV_ALLSWITCHDTO + strFaultRecordId
	faDevParentMap := constant.FA_DEV_PARENTMAP + strFaultRecordId
	faNodes := constant.FA_DEV_NODES + strFaultRecordId
	err = redisClient.HSet(t.ctx, faKeepBeore, faultBeforeState).Err()
	if err != nil {
		log.Error("保存故障前状态到Redis失败", zap.Error(err), zap.Any("faultBeforeState", faultBeforeState))
		return
	}
	err = saveSwitchIdMapPutAll(t.ctx, redisClient, faDevAllSwitchDto, adjacencyMap)
	if err != nil {
		log.Error("保存设备总路径到Redis失败", zap.Error(err), zap.Any("adjacencyMap", adjacencyMap))
		return
	}
	err = redisClient.HSet(t.ctx, faDevParentMap, parentMap).Err()
	if err != nil {
		log.Error("设备父关系节点", zap.Error(err), zap.Any("parentMap", parentMap))
		return
	}
	err = saveNodesMapPutAll(t.ctx, redisClient, faNodes, nodes)
	if err != nil {
		log.Error("设备节点信息保存失败", zap.Error(err))
		return
	}

	powerPath := busbarSectionPaths[0]
	if len(powerPath) < 2 {
		log.Warn("电源点长度不足", zap.Any("powerPath", powerPath))
		return
	}
	fcbDev := powerPath[len(powerPath)-2]
	fcbDevId := fcbDev.ID

	faultInfoDto := &api.FaultInfoDTO{
		FaultID:   strFaultRecordId,
		FcbID:     fcbDevId,
		GraphID:   intGraphId,
		GraphName: graphId,
		RegionId:  subregionMrid,
		FeederID:  feederMrid,
	}

	// 检查是否挂牌（对齐 Java TripTask 5.4）：跳闸设备与出线开关，任一命中阻止性挂牌则不启动故障
	deviceIds := []string{equipmentMrid, fcbDevId}
	deviceTagsMap := t.faBasic.GetDeviceTagsByDeviceIds(t.ctx, deviceIds, constant.REAL_TIME_STATE)
	for _, devId := range deviceIds {
		devTagList := deviceTagsMap[devId]
		if len(devTagList) == 0 {
			continue
		}
		log.Info("设备挂牌信息", zap.String("devId", devId), zap.Any("tagList", devTagList))
		for _, tag := range devTagList {
			if tag == nil {
				continue
			}
			// 判断牌的属性是否阻止故障启动
			// enableTestMode=1: 启用试验模式; lockRemoteControl=1: 闭锁遥控; lockClosing=1: 禁止合; lockOpening=1: 禁止分
			if tag.EnableTestMode == 1 || tag.LockRemoteControl == 1 || tag.LockClosing == 1 || tag.LockOpening == 1 {
				log.Info("设备挂牌具有阻止故障属性(试验模式)，不启动故障",
					zap.String("devId", devId),
					zap.String("牌类型", tag.TypeName),
					zap.Int("试验模式", tag.EnableTestMode),
					zap.Int("闭锁遥控", tag.LockRemoteControl),
					zap.Int("禁止合", tag.LockClosing),
					zap.Int("禁止分", tag.LockOpening))
				return
			}
			// 检查是否在禁止列表中（检修牌、接地牌、禁止操作牌、试验牌、故障牌、警告牌、危险牌）
			if containsFaTag(tag.TypeName) {
				log.Info("设备挂牌在禁止列表中，不启动故障",
					zap.String("devId", devId), zap.String("牌类型", tag.TypeName))
				return
			}
		}
	}

	// 判定故障是否新故障记录

	// 判定故障是否具有保护信号
	log.Info("开始构造故障记录", zap.String("faultId", strFaultRecordId))

	if err := redisClient.SAdd(t.ctx, constant.FA_RECORD_LIST, constant.FA_RECORD+strFaultRecordId).Err(); err != nil {
		log.Error("在redis故障记录列表中增加故障记录失败", zap.Error(err), zap.String("faultId", strFaultRecordId))
		return
	}

	// 时间格式化 yyyy/MM/dd HH:mm:ss.SSS
	strFaHappenTime := time.UnixMilli(tripTime).Format("2006-01-02 15:04:05.000")

	// ptNums：跳闸开关下游所有节点中配电变压器(PT)的数量
	// publicPtNums/privatePtNums：按名称含"公变"/"专变"区分的公变/专变数量
	ptNums := 0
	publicPtNums := 0
	privatePtNums := 0
	for _, node := range topoFaData.Nodes {
		if node == nil || node.Type != constant.EQUIPMENT_PT {
			continue
		}
		ptNums++
		if strings.Contains(node.Name, "公变") {
			publicPtNums++
		} else if strings.Contains(node.Name, "专变") {
			privatePtNums++
		}
	}

	mapFaultRecord := make(map[string]interface{})
	mapFaultRecord["logintime"] = tripTime
	mapFaultRecord["recordid"] = strFaultRecordId
	mapFaultRecord["status"] = constant.FaRecordStateTemp
	mapFaultRecord["happentime"] = strFaHappenTime
	mapFaultRecord["feederid"] = feederMrid
	mapFaultRecord["tripequipid"] = equipmentMrid
	mapFaultRecord["graphId"] = graphId
	mapFaultRecord["expandIsolation"] = 0
	mapFaultRecord["isautos"] = 0
	mapFaultRecord["feedername"] = baseFeeder.Name
	mapFaultRecord["stationname"] = stationName
	mapFaultRecord["stationid"] = stationMrid
	mapFaultRecord["tripequipname"] = equipmentName
	mapFaultRecord["ziyusuccess"] = 0
	mapFaultRecord["ptNums"] = ptNums
	mapFaultRecord["publicPtNums"] = publicPtNums
	mapFaultRecord["privatePtNums"] = privatePtNums

	// 获取线路配置
	faultConfigParamDTO := &api.FaultConfigParamDTO{LineID: feederMrid}
	lineCfg, err := t.faultLineConfigService.GetLineCfg(t.ctx, faultConfigParamDTO)
	if err != nil {
		log.Error("获取线路配置失败",
			zap.Error(err),
			zap.String("feederMrid", feederMrid),
			zap.String("faultId", strFaultRecordId))
		return
	}
	log.Info("馈线故障处理设置信息", zap.String("feederMrid", feederMrid), zap.Any("lineCfg", lineCfg))

	if lineCfg == nil {
		log.Warn("线路配置为空", zap.String("feederMrid", feederMrid))
	} else {
		protectTripTime = lineCfg.FaStartDTO.ProtectTripTime
		tripProtectTime = lineCfg.FaStartDTO.TripProtectTime
		currentFaultIntervalJudgeTime = lineCfg.FaPositionDTO.CurrentFaultIntervalJudgeTime
		//faultStage = lineCfg.FaStage.String()
		if lineCfg.FaStage == enums.FaultStageClose {
			log.Info("线路配置为不启动FA，任务终止", zap.String("馈线", lineCfg.LineName), zap.String("faultId", strFaultRecordId))
			return
		}
	}
	queryDevId := equipmentMrid
	if equipmentMrid != fcbDevId {
		queryDevId = parentMrid
	}
	// 获取故障信号
	proTripMrid, err := t.faBasic.GetFaProTripMrid(t.ctx, tripTime, queryDevId, protectTripTime)
	if err != nil {
		log.Error("获取故障前跳闸设备失败", zap.Error(err), zap.String("faultId", strFaultRecordId))
		return
	}
	if proTripMrid == "" {
		if lineCfg != nil && lineCfg.FaStartDTO.IsFaultNoProJudge == 1 {
			log.Info("ProTripMrid信息start:getIsFaultNoProJudge", zap.String("faultId", strFaultRecordId))
			var startSwitch *graphapi.SwitchDTO
			for s := range adjacencyMap {
				if equipmentMrid == s {
					startSwitch = nodes[s]
					break
				}
			}
			if startSwitch == nil {
				log.Warn("邻接表中未找到跳闸设备，任务终止", zap.String("equipmentMrid", equipmentMrid), zap.String("faultId", strFaultRecordId))
				return
			}

			log.Info("startSwitch信息", zap.String("id", startSwitch.ID), zap.String("name", startSwitch.Name))
			signalCounts := countProtectionSignalTypes(t.ctx, startSwitch, adjacencyMap, nodes, tripTime, protectTripTime, t.faBasic)
			totalSignalCount := 0
			for _, count := range signalCounts {
				totalSignalCount += count
			}
			log.Info("totalSignalCount信息", zap.Int("count", totalSignalCount))

			if totalSignalCount > 1 {
				proTripMrid = strconv.Itoa(constant.OverCurrent)

				item := &api.YxItem{
					Quality:       1,
					Value:         1,
					StationMrid:   stationMrid,
					LastTime:      time.Now().UnixMilli(),
					Type:          constant.OverCurrent,
					Mrid:          equipmentMrid + ":PTOC_Op_I",
					EquipmentMrid: equipmentMrid,
				}

				key := constant.YX_DATA_PREFIX_KEY + item.Mrid
				log.Info("key信息", zap.String("key", key))
				log.Info("item信息", zap.Any("item", item))

				err := t.faBasic.SaveYxData(t.ctx, t.redisClient, key, item)
				if err != nil {
					log.Error("保存保护信号数据失败", zap.Error(err), zap.String("faultId", strFaultRecordId))
					return
				}
				log.Info("ProTripMrid信息end:getIsFaultNoProJudge", zap.String("ProTripMrid", proTripMrid))
			}

		}
	}

	// 对齐 Java：有保护信号走主流程正式分支；无保护信号走临时故障登录 + 延迟重判（delayLoginJudge）
	if proTripMrid != "" {
		log.Info("保护信号跳闸设备信息", zap.Any("proTripMrid", proTripMrid))
		// 判断保护信号是否为空，如果不为空，则登录故障件名
		//收到跳闸保护，登录永久故障记录
		intProTrip, err := strconv.Atoi(proTripMrid)
		if err != nil {
			log.Error("保护信号跳闸设备转换失败", zap.Error(err), zap.String("faultId", strFaultRecordId))
			return
		}

		yxMap, _ := t.faBasic.DevYxMap(t.ctx, equipmentMrid, fcbDevId)
		yxType := yxMap[proTripMrid]

		mapFaultRecord["status"] = constant.FaRecordStateJudge
		mapFaultRecord["protype"] = enums.ProtectionType(intProTrip).Desc()
		mapFaultRecord["protypemax"] = yxType
		mapFaultRecord["isformal"] = 1
		mapFaultRecord["subregionAreaMrid"] = subregionMrid

		faultInfoDto.FaultMsg = enums.FaultTypeTrip
		faultInfoDto.RegionId = subregionMrid

		var faultList []api.FaultListDTO
		faultListDTO := api.FaultListDTO{
			Datetime: strFaHappenTime,
			ErrMsg:   enums.SignalOverflowAction,
			Device:   equipmentMrid,
		}
		faultList = append(faultList, faultListDTO)
		faultInfoDto.FaultMsg = enums.FaultTypeTrip
		faultInfoDto.FaultList = faultList
		log.Info("故障信息", zap.Any("faultList", faultList))

		// 保存故障记录数据
		err = t.faBasic.SetFaultRecordTable(strFaultRecordId, mapFaultRecord)
		if err != nil {
			log.Error("保存故障记录数据失败", zap.Error(err), zap.Any("faultList", faultList))
			return
		}
		//写入跳闸合分操作记录
		//parseTime, _ := time.Parse("2006/01/02 15:04:05.000", strFaHappenTime)
		err = operationRepo.SaveFaultOperation(t.ctx, strFaultRecordId, equipmentMrid,
			equipmentName, time.UnixMilli(tripTime), enums.OperateContentOpen, enums.ProcessTypeFaultOverview)
		if err != nil {
			log.Error("保存故障跳闸操作票记录失败", zap.Error(err), zap.String("faultId", strFaultRecordId))
			return
		}

		// allDevIdSet 取事故前状态表（t_fa_keep_before）的 BK/SW 设备集合
		// 对齐 Java 主流程：querySwitchByGraphId 已被注释，改用 mapFaultBef.keySet()（TripTask.java:435-436）
		var allDevIdSet []string
		for devID := range faultBeforeState {
			allDevIdSet = append(allDevIdSet, devID)
		}

		// 创建故障自愈记录：优先使用真实信号时间的新方法，失败则兜底原方法（对应 Java createFaultRecoveryRecord2 + 兜底）
		recordCreated := false
		yxDataList, yxErr := t.faBasic.GetYxDataList(t.ctx, faultInfoDto.FcbID, allDevIdSet)
		if yxErr != nil {
			log.Error("获取设备保护信号信息失败", zap.Error(yxErr), zap.String("faultId", strFaultRecordId))
		} else {
			if err := t.faultRecoveryRecordService.CreateFaultRecoveryRecord2(t.ctx, graphId, equipmentMrid,
				faultInfoDto, yxDataList, enums.FaultRecoveryTypeReal); err != nil {
				log.Error("createFaultRecoveryRecord2失败，采用原方法兜底", zap.Error(err), zap.String("faultId", strFaultRecordId))
			} else {
				recordCreated = true
				log.Info("createFaultRecoveryRecord2:success", zap.String("faultId", strFaultRecordId))
			}
		}
		if !recordCreated {
			// 兜底：采用原方法创建
			proTripTypeDevs, err := t.faBasic.GetAllDevFaProTripType(t.ctx, faultInfoDto.FcbID, allDevIdSet)
			if err != nil {
				log.Error("获取保护设备列表失败", zap.Error(err), zap.String("faultId", strFaultRecordId))
				return
			}
			if err := t.faultRecoveryRecordService.CreateFaultRecoveryRecord(t.ctx, graphId, equipmentMrid,
				faultInfoDto, proTripTypeDevs, enums.FaultRecoveryTypeReal); err != nil {
				log.Error("创建故障恢复记录失败", zap.Error(err), zap.String("faultId", strFaultRecordId))
				return
			}
			log.Info("createFaultRecoveryRecord:success", zap.String("faultId", strFaultRecordId))
		}

		// 推送跳转监视界面（对应 Java /UIOT/JUMP_TO_PROCESS_MONITORING）
		t.publishMQTTMsg("/UIOT/JUMP_TO_PROCESS_MONITORING",
			fmt.Sprintf(`{"faultExecWaitTime":"0","subregionId":"%s"}`, subregionMrid))
		log.Info("推送前端成功", zap.String("faultId", strFaultRecordId))

		//-------------------------------------------------------
		// 故障区间判定时间
		time.Sleep(time.Duration(currentFaultIntervalJudgeTime) * time.Second)
		// 推送故障处理
		log.Info("事件推送至故障服务", zap.String("faultId", strFaultRecordId))
		result, err := t.faultRecoveryProcessService.FaultRecoveryProcessRun(t.ctx, faultInfoDto)
		if err != nil {
			log.Error("推送故障处理失败", zap.Error(err), zap.String("faultId", strFaultRecordId))
			return
		}
		log.Info("调用故障服务FaultRecoveryProcessRun结果:", zap.Bool("result", result))

		// 推送给前端刷新数据（对应 Java REFRESH_PROCESS_MONITORING）
		t.publishMQTTMsg("/UIOT/FAULT_RECOVERY/"+enums.MsgTypeRefreshProcessMonitoring.String(), "刷新故障监视界面")
		// 推送事故反演（对应 Java /UIOT/FAULT_RECOVERY）
		t.publishMQTTMsg("/UIOT/FAULT_RECOVERY", fmt.Sprintf(`{"faultId":"%s"}`, strFaultRecordId))
		log.Info("推送事故反演成功", zap.String("faultId", strFaultRecordId))

	} else {
		// 对齐 Java delayLoginJudge（新版）：
		// 1) 未收到保护，登录临时故障件名（TEMP 记录落 hash）
		// 2) sleep(tripProtectTime) 后重新获取保护信号
		// 3) 收到保护信号 → 登录正式故障并走完整流程：写跳闸操作记录、
		//    创建故障自愈记录（createFaultRecoveryRecord2 + 兜底），与主流程一致
		// 4) 仍未收到且 isformal != "1" → 删除临时故障记录
		if err := t.faBasic.SetFaultRecordTable(strFaultRecordId, mapFaultRecord); err != nil {
			log.Error("保存临时故障记录数据失败", zap.Error(err), zap.String("faultId", strFaultRecordId))
			return
		}
		log.Info("faultLogin:临时", zap.String("faultId", strFaultRecordId))

		log.Info("故障延迟判定,delayLoginJudge start",
			zap.String("faultId", strFaultRecordId),
			zap.String("跳闸设备", equipmentMrid),
			zap.Int("delay秒数", tripProtectTime))
		time.Sleep(time.Duration(tripProtectTime) * time.Second)
		retryProTripMrid, err := t.faBasic.GetFaProTripMrid(t.ctx, tripTime, queryDevId, protectTripTime)
		if err != nil {
			log.Error("获取故障前跳闸设备失败", zap.Error(err), zap.String("faultId", strFaultRecordId))
			return
		}
		log.Info("保护信号跳闸设备信息", zap.Any("proTripMrid", retryProTripMrid))

		if retryProTripMrid == "" {
			// 未收到保护，临时故障删除（对齐 Java isformal != "1" 判断）
			log.Info("faultLogin:临时故障删除", zap.String("faultId", strFaultRecordId))
			faultRecordTable, tblErr := t.faBasic.GetSingleFaultRecordTable(strFaultRecordId)
			if tblErr != nil {
				faultRecordTable = nil
			}
			if faultRecordTable != nil && faultRecordTable.IsFormal != "1" {
				if err := t.faBasic.DelFaultRecordId(t.ctx, strFaultRecordId); err != nil {
					log.Error("删除临时故障记录失败", zap.Error(err), zap.String("faultId", strFaultRecordId))
					return
				}
			}
			return
		}

		// 延迟重判收到保护信号，登录正式故障件名
		retryIntProTrip, err := strconv.Atoi(retryProTripMrid)
		if err != nil {
			log.Error("保护信号跳闸设备转换失败", zap.Error(err), zap.String("faultId", strFaultRecordId))
			return
		}
		yxMap, _ := t.faBasic.DevYxMap(t.ctx, equipmentMrid, fcbDevId)
		mapFaultRecord["status"] = constant.FaRecordStateJudge
		mapFaultRecord["protype"] = enums.ProtectionType(retryIntProTrip).Desc()
		mapFaultRecord["protypemax"] = yxMap[retryProTripMrid]
		mapFaultRecord["isformal"] = 1
		mapFaultRecord["subregionAreaMrid"] = subregionMrid

		faultInfoDto.FaultMsg = enums.FaultTypeTrip
		faultInfoDto.RegionId = subregionMrid
		faultInfoDto.FaultList = []api.FaultListDTO{{
			Datetime: strFaHappenTime, // 等价 Java faultRecordTable.getHappentime()（临时落表时即此值）
			ErrMsg:   enums.SignalOverflowAction,
			Device:   equipmentMrid,
		}}
		if err := t.faBasic.SetFaultRecordTable(strFaultRecordId, mapFaultRecord); err != nil {
			log.Error("保存故障记录数据失败", zap.Error(err), zap.String("faultId", strFaultRecordId))
			return
		}
		// 写入跳闸合分操作记录（对齐 Java delayLoginJudge setTripdevOperationRecord）
		err = operationRepo.SaveFaultOperation(t.ctx, strFaultRecordId, equipmentMrid,
			equipmentName, time.UnixMilli(tripTime), enums.OperateContentOpen, enums.ProcessTypeFaultOverview)
		if err != nil {
			log.Error("保存故障跳闸操作票记录失败", zap.Error(err), zap.String("faultId", strFaultRecordId))
			return
		}

		// 获取设备关系
		idPropertyMap, err := dasGraphClient.TopoAnalysisService().QuerySwitchByGraphId(t.ctx, graphId)
		if err != nil {
			log.Error("调用拓扑查询设备关系失败", zap.Error(err), zap.String("graphId", graphId))
			return
		}
		// 提取所有设备ID key集合
		var allDevIdSet []string
		for devID := range idPropertyMap {
			allDevIdSet = append(allDevIdSet, devID)
		}

		// 创建故障自愈记录：优先使用真实信号时间的新方法，失败则兜底原方法（对齐 Java createFaultRecoveryRecord2 + 兜底）
		recordCreated := false
		yxDataList, yxErr := t.faBasic.GetYxDataList(t.ctx, faultInfoDto.FcbID, allDevIdSet)
		if yxErr != nil {
			log.Error("获取设备保护信号信息失败", zap.Error(yxErr), zap.String("faultId", strFaultRecordId))
		} else {
			if err := t.faultRecoveryRecordService.CreateFaultRecoveryRecord2(t.ctx, graphId, equipmentMrid,
				faultInfoDto, yxDataList, enums.FaultRecoveryTypeReal); err != nil {
				log.Error("createFaultRecoveryRecord2失败，采用原方法兜底", zap.Error(err), zap.String("faultId", strFaultRecordId))
			} else {
				recordCreated = true
				log.Info("createFaultRecoveryRecord2:success", zap.String("faultId", strFaultRecordId))
			}
		}
		if !recordCreated {
			// 兜底：采用原方法创建
			proTripTypeDevs, err := t.faBasic.GetAllDevFaProTripType(t.ctx, faultInfoDto.FcbID, allDevIdSet)
			if err != nil {
				log.Error("获取保护设备列表失败", zap.Error(err), zap.String("faultId", strFaultRecordId))
				return
			}
			if err := t.faultRecoveryRecordService.CreateFaultRecoveryRecord(t.ctx, graphId, equipmentMrid,
				faultInfoDto, proTripTypeDevs, enums.FaultRecoveryTypeReal); err != nil {
				log.Error("创建故障恢复记录失败", zap.Error(err), zap.String("faultId", strFaultRecordId))
				return
			}
			log.Info("createFaultRecoveryRecord:success", zap.String("faultId", strFaultRecordId))
		}

		// 推送跳转监视界面（对齐 Java delayLoginJudge：sleep 之前推送，faultExecWaitTime 固定为 "0"）
		t.publishMQTTMsg("/UIOT/JUMP_TO_PROCESS_MONITORING",
			fmt.Sprintf(`{"faultExecWaitTime":"0","subregionId":"%s"}`, subregionMrid))
		log.Info("推送前端成功", zap.String("faultId", strFaultRecordId))

		// 故障区间判定时间
		time.Sleep(time.Duration(currentFaultIntervalJudgeTime) * time.Second)
		result, err := t.faultRecoveryProcessService.FaultRecoveryProcessRun(t.ctx, faultInfoDto)
		if err != nil {
			log.Error("推送故障处理失败", zap.Error(err), zap.String("faultId", strFaultRecordId))
			return
		}
		log.Info("调用故障服务FaultRecoveryProcessRun结果:", zap.Bool("result", result))
		t.publishMQTTMsg("/UIOT/FAULT_RECOVERY/"+enums.MsgTypeRefreshProcessMonitoring.String(), "刷新故障监视界面")
		// 推送事故反演（对应 Java /UIOT/FAULT_RECOVERY）
		t.publishMQTTMsg("/UIOT/FAULT_RECOVERY", fmt.Sprintf(`{"faultId":"%s"}`, strFaultRecordId))
		log.Info("推送事故反演成功", zap.String("faultId", strFaultRecordId))
	}

}

// containsFaTag 判断挂牌类型是否在禁止列表（对齐 Java taglist.contains）
func containsFaTag(typeName string) bool {
	for _, s := range constant.FaTagList {
		if s == typeName {
			return true
		}
	}
	return false
}

// publishMQTTMsg 发布MQTT消息（对应 Java mqttServiceWrapSyncProxy.publishMQTTMsg）
func (t *TripTask) publishMQTTMsg(topic, payload string) {
	if t.mqttClient == nil {
		log.Error("MQTT客户端未初始化，消息发送失败", zap.String("topic", topic))
		return
	}
	token := t.mqttClient.Publish(topic, 0, false, payload)
	if token.WaitTimeout(3*time.Second) && token.Error() != nil {
		log.Error("MQTT消息推送失败", zap.String("topic", topic), zap.String("payload", payload), zap.Error(token.Error()))
	}
}

func countProtectionSignalTypes(ctx context.Context, startSwitch *graphapi.SwitchDTO,
	adjacencyMap map[string]map[string]struct{},
	nodes map[string]*graphapi.SwitchDTO,
	triptime int64,
	protectTripTime int,
	faBasic *service.FaBasicFunction) map[string]int {

	typeCountMap := make(map[string]int)
	visited := make(map[string]struct{})
	countProtectionSignalTypesRecursive(ctx, startSwitch, adjacencyMap, nodes, triptime, protectTripTime, typeCountMap, visited, faBasic)
	return typeCountMap
}

func countProtectionSignalTypesRecursive(ctx context.Context, current *graphapi.SwitchDTO,
	adjacencyMap map[string]map[string]struct{},
	nodes map[string]*graphapi.SwitchDTO,
	tripTime int64,
	protectTripTime int,
	typeCountMap map[string]int,
	visited map[string]struct{},
	faBasic *service.FaBasicFunction) {

	downstreamSwitches, ok := adjacencyMap[current.ID]
	if !ok || len(downstreamSwitches) == 0 {
		return
	}

	log.Info("当前设备下游节点数",
		zap.Int("count", len(downstreamSwitches)),
		zap.String("id", current.ID),
		zap.String("name", current.Name))

	for downstreamSwitch := range downstreamSwitches {
		if _, exists := visited[downstreamSwitch]; exists {
			continue
		}
		visited[downstreamSwitch] = struct{}{}

		devType := nodes[downstreamSwitch].Type
		log.Info("下游设备类型", zap.String("type", devType), zap.String("id", downstreamSwitch))

		if devType == constant.EQUIPMENT_BK || devType == constant.EQUIPMENT_SW {
			proTripMrid, err := faBasic.GetFaProTripMrid(ctx, tripTime, downstreamSwitch, protectTripTime)
			if err != nil {
				log.Error("获取保护跳闸信息失败",
					zap.String("deviceId", downstreamSwitch),
					zap.Error(err))
			} else if proTripMrid != "" {
				proTripMridInt, err := strconv.Atoi(proTripMrid)
				if err != nil {
					log.Error("解析保护跳闸ID失败",
						zap.String("proTripMrid", proTripMrid),
						zap.Error(err))
				} else {
					typeName := enums.ProtectionType(proTripMridInt).Desc()
					typeCountMap[typeName]++
				}
			}
		}

		countProtectionSignalTypesRecursive(ctx, nodes[downstreamSwitch], adjacencyMap, nodes, tripTime, protectTripTime, typeCountMap, visited, faBasic)
	}
}

func saveSwitchIdMapPutAll(ctx context.Context, client *redis.Client, hashKey string, adjacencyMap map[string]map[string]struct{}) error {
	hashData := make(map[string]interface{}, len(adjacencyMap))

	for from, set := range adjacencyMap {
		valBytes, err := json.Marshal(set)
		if err != nil {
			zap.L().Error("序列化内层set失败", zap.String("from", from), zap.Error(err))
			continue
		}
		hashData[from] = valBytes
	}

	return client.HSet(ctx, hashKey, hashData).Err()
}
func saveNodesMapPutAll(ctx context.Context, client *redis.Client, hashKey string, nodes map[string]*graphapi.SwitchDTO) error {
	hashData := make(map[string]interface{}, len(nodes))
	for id, node := range nodes {
		valBytes, err := json.Marshal(node)
		if err != nil {
			zap.L().Error("序列化节点失败", zap.String("id", id), zap.Error(err))
			continue
		}
		hashData[id] = valBytes
	}
	return client.HSet(ctx, hashKey, hashData).Err()
}

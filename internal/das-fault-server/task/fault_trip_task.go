package task

import (
	"context"
	"fmt"
	"strconv"
	"time"

	"git.utapp.cn/das-go/internal/das-fault-server/api"
	"git.utapp.cn/das-go/internal/das-fault-server/constant"
	"git.utapp.cn/das-go/internal/das-fault-server/enums"
	"git.utapp.cn/das-go/internal/das-fault-server/service"
	"git.utapp.cn/das-go/internal/das-fault-server/store"
	"git.utapp.cn/das-go/internal/das-fault-server/utils"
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
	ctx                       context.Context
	equipmentMrid             string
	tripTime                  int64 // 毫秒时间戳
	faultProcessRecordService service.FaultProcessRecordService
	faultLineConfigService    service.FaultLineConfigService
	operationRepository       store.OperationRepository
	redisClient               *redis.Client
	yfkHttpClient             httpclient.YfkHttpClient
	dasGraphClient            httpclient.DasGraphClient
	mqttClient                mqtt.Client
}

// NewTripTask 构造函数
func NewTripTask(ctx context.Context,
	equipmentMrid string,
	tripTime int64,
	faultProcessRecordService service.FaultProcessRecordService,
	faultLineConfigService service.FaultLineConfigService,
	operationRepository store.OperationRepository,
	redisClient *redis.Client,
	yfkHttpClient httpclient.YfkHttpClient,
	dasGraphClient httpclient.DasGraphClient,
	mqttClient mqtt.Client) *TripTask {

	return &TripTask{
		ctx:                       ctx,
		equipmentMrid:             equipmentMrid,
		tripTime:                  tripTime,
		faultProcessRecordService: faultProcessRecordService,
		faultLineConfigService:    faultLineConfigService,
		operationRepository:       operationRepository,
		redisClient:               redisClient,
		yfkHttpClient:             yfkHttpClient,
		dasGraphClient:            dasGraphClient,
		mqttClient:                mqttClient,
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
	//faultStage := enums.FaultStageIsolateUpDownRecovery.String()
	strFaultRecordId := utils.GetStrFaRecordId(t.tripTime, t.equipmentMrid)

	// 设备信息
	equipment, err := yfkHttpClient.EquipmentService().ListVo(equipmentMrid)
	if err != nil {
		log.Error("调用配置服务获取设备信息失败", zap.String("equipmentMrid", equipmentMrid), zap.Error(err))
		return
	}
	if equipment == nil {
		log.Error("设备信息不存在", zap.String("equipmentMrid", equipmentMrid))
		return
	}
	log.Info("设备信息", zap.String("equipmentMrid", equipmentMrid))
	equipmentType := equipment.EquipmentType
	if equipmentType != constant.BreakerType {
		log.Error("设备类型不属于断路器", zap.String("equipmentMrid", equipmentMrid), zap.Int("equipmentType", equipmentType))
		return
	}

	// 变电站信息
	stationMrid := equipment.StationMrid
	baseStation, b := yfkHttpClient.BaseStationService().GetById(stationMrid)
	if !b {
		log.Error("调用配置服务获取变电站信息失败", zap.String("stationMrid", stationMrid))
		return
	}
	log.Info("变电站信息", zap.String("stationMrid", stationMrid), zap.String("stationName", baseStation.Name))

	// 馈线信息
	feederMrid := equipment.FeederMrid
	if feederMrid == "" {
		feederDTO, err := dasGraphClient.TopoAnalysisService().QueryFeederByOutputSwitchId(equipmentMrid)
		if err != nil {
			log.Error("调用拓扑分析服务查询馈线信息失败", zap.Error(err), zap.String("equipmentMrid", equipmentMrid))
			return
		}
		feederMrid = feederDTO.ID
	}
	baseFeeder, err := yfkHttpClient.BaseFeederService().GetFeeder(feederMrid)
	if err != nil {
		log.Error("调用配置服务查询馈线信息失败", zap.Error(err), zap.String("equipmentMrid", equipmentMrid))
		return
	}

	log.Info("馈线信息", zap.String("equipmentMrid", equipmentMrid), zap.String("feederMrid", feederMrid))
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
	busbarSectionPaths, err := dasGraphClient.TopoAnalysisService().QueryBusbarSectionPathBySwitchId(graphId, equipmentMrid)
	if err != nil {
		log.Error("调用拓扑分析服务查询实时电源点失败", zap.Error(err), zap.String("equipmentMrid", equipmentMrid))
		return
	}

	log.Info("电源点信息", zap.Any("busbarSectionPath", busbarSectionPaths))
	if len(busbarSectionPaths) <= 0 {
		log.Info("设备无实时电源点", zap.String("equipmentMrid", equipmentMrid))
		return
	}
	if len(busbarSectionPaths) > 1 {
		log.Info("设备所在馈线存在合环运行", zap.String("equipmentMrid", equipmentMrid))
		return
	}
	//获取故障前合分状态
	topoFaData, err := dasGraphClient.TopoAnalysisService().QueryOneFeedRelatedBySwitchId(feederMrid, equipmentMrid, constant.REAL_TIME_STATE)
	if err != nil {
		log.Error("调用图形服务查询合分状态失败", zap.Error(err), zap.String("equipmentMrid", equipmentMrid))
		return
	}

	adjacencyMap := topoFaData.AdjacencyMap
	parentMap := topoFaData.ParentMap

	// 5. 保存故障前状态到 Redis
	faultBeforeState := make(map[string]string)
	for dev := range adjacencyMap {
		if dev == nil {
			continue
		}
		// 获取设备类型
		strDevType := dev.Type
		// 只保留 母线(BK) / 开关(SW) 类型设备
		if strDevType != constant.EQUIPMENT_BK && strDevType != constant.EQUIPMENT_SW {
			continue
		}
		// 默认合闸 1，分闸 0
		onOff := 1
		if dev.IsOpen {
			onOff = 0
		}
		// 跳闸设备强制设置为 1（跳闸状态）
		if dev.ID == equipmentMrid {
			faultBeforeState[dev.ID] = "1"
		} else {
			faultBeforeState[dev.ID] = strconv.Itoa(onOff)
		}
	}

	faKeepBeore := constant.FA_KEEP_BEFORE + equipmentMrid
	faDevAllSwitchDto := constant.FA_DEV_ALLSWITCHDTO + equipmentMrid
	faDevParentMap := constant.FA_DEV_PARENTMAP + equipmentMrid
	err = redisClient.HSet(t.ctx, faKeepBeore, faultBeforeState).Err()
	if err != nil {
		log.Error("保存故障前状态到Redis失败", zap.Error(err), zap.Any("faultBeforeState", faultBeforeState))
		return
	}
	err = redisClient.HSet(t.ctx, faDevAllSwitchDto, adjacencyMap).Err()
	if err != nil {
		log.Error("保存设备总路径到Redis失败", zap.Error(err), zap.Any("adjacencyMap", adjacencyMap))
		return
	}
	err = redisClient.HSet(t.ctx, faDevParentMap, parentMap).Err()
	if err != nil {
		log.Error("设备父关系节点", zap.Error(err), zap.Any("parentMap", parentMap))
		return
	}
	log.Info("故障前状态,设备总路径,设备父关系节点",
		zap.Any("faultBeforeState", faultBeforeState),
		zap.Any("adjacencyMap", adjacencyMap),
		zap.Any("parentMap", parentMap))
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

	// todo 检查是否挂牌 - 使用fault_basic_func获取设备挂牌信息(跳闸设备和出线开关)
	//tagDeviceIds := []string{equipmentMrid, fcbDevId}

	// 判定故障是否新故障记录

	// 判定故障是否具有保护信号
	log.Info("开始构造故障记录", zap.String("faultId", strFaultRecordId))

	if err := redisClient.SAdd(t.ctx, constant.FA_RECORD_LIST, constant.FA_RECORD+strFaultRecordId).Err(); err != nil {
		log.Error("在redis故障记录列表中增加故障记录失败", zap.Error(err), zap.String("faultId", strFaultRecordId))
		return
	}

	// 时间格式化 yyyy/MM/dd HH:mm:ss.SSS
	strFaHappenTime := time.UnixMilli(tripTime).Format("2006/01/02 15:04:05.000")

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
	mapFaultRecord["stationname"] = baseStation.Name
	mapFaultRecord["stationid"] = baseStation.Mrid
	mapFaultRecord["tripequipname"] = equipment.Name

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

	if lineCfg != nil {
		protectTripTime = lineCfg.FaStartDTO.ProtectTripTime
		tripProtectTime = lineCfg.FaStartDTO.TripProtectTime
		currentFaultIntervalJudgeTime = lineCfg.FaPositionDTO.CurrentFaultIntervalJudgeTime
		//faultStage = lineCfg.FaStage.String()
	}

	queryDevId := equipmentMrid
	if equipmentMrid != fcbDevId {
		queryDevId = equipment.ParentMrid
	}
	proTripMrid, err := utils.GetFaProTripMrid(t.ctx, tripTime, queryDevId, protectTripTime, redisClient)
	if err != nil {
		log.Error("获取故障前跳闸设备失败", zap.Error(err), zap.String("faultId", strFaultRecordId))
		return
	}
	if proTripMrid == "" {
		log.Info("故障延迟判定,delayLoginJudge start",
			zap.String("faultId", strFaultRecordId),
			zap.String("跳闸设备", equipmentMrid),
			zap.Int("delay秒数", tripProtectTime))
		time.Sleep(time.Duration(tripProtectTime) * time.Second)
		proTripMrid, err := utils.GetFaProTripMrid(t.ctx, tripTime, queryDevId, protectTripTime, redisClient)
		if err != nil {
			log.Error("获取故障前跳闸设备失败", zap.Error(err), zap.String("faultId", strFaultRecordId))
			return
		}
		log.Info("保护信号跳闸设备信息", zap.Any("proTripMrid", proTripMrid))
	}
	if proTripMrid != "" {
		log.Info("保护信号跳闸设备信息", zap.Any("proTripMrid", proTripMrid))
		// 判断保护信号是否为空，如果不为空，则登录故障件名
		//收到跳闸保护，登录永久故障记录
		intProTrip, err := strconv.Atoi(proTripMrid)
		if err != nil {
			log.Error("保护信号跳闸设备转换失败", zap.Error(err), zap.String("faultId", strFaultRecordId))
			return
		}

		yxMap, _ := utils.DevYxMap(equipmentMrid, fcbDevId)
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
		err = utils.SetFaultRecordTable(t.ctx, strFaultRecordId, mapFaultRecord, redisClient)
		if err != nil {
			log.Error("保存故障记录数据失败", zap.Error(err), zap.Any("faultList", faultList))
			return
		}
		//写入跳闸合分操作记录
		//parseTime, _ := time.Parse("2006/01/02 15:04:05.000", strFaHappenTime)
		err = operationRepo.SaveFaultOperation(t.ctx, strFaultRecordId, equipmentMrid,
			equipment.Name, time.UnixMilli(tripTime), enums.OperateContentOpen, enums.ProcessTypeFaultOverview)
		if err != nil {
			log.Error("保存故障跳闸操作票记录失败", zap.Error(err), zap.String("faultId", strFaultRecordId))
			return
		}

		// 故障区间判定时间
		time.Sleep(time.Duration(currentFaultIntervalJudgeTime) * time.Second)
		// 推送故障处理
		log.Info("推送故障处理", zap.String("faultId", strFaultRecordId))
		//boolean result = faultRecoveryProcess.run(errorDTO, TenantContextHolder.getTenantId());

		log.Info("推送给前端刷新数据mq：/UIOT/FAULT_RECOVERY/" + enums.MsgTypeRefreshProcessMonitoring.String())
		t.mqttClient.Publish("/UIOT/FAULT_RECOVERY/"+enums.MsgTypeRefreshProcessMonitoring.String(), 0, false,
			"刷新故障监视界面")
		t.mqttClient.Publish("/UIOT/JUMP_TO_PROCESS_MONITORING", 0, false,
			fmt.Sprintf(`{"faultExecWaitTime":"%d","subregionId":"%s"}`, currentFaultIntervalJudgeTime, subregionMrid))
		log.Info("推送前端数据成功")

	}

}

//
//func (t *TripTask) delayLoginJudge(strFaultRecordID, tripEquipmentId, fcbDevId string,
//	tripProTime, protectTripTime, currentFaultIntervalJudgeTime int,
//	faultInfoDTO *api.FaultInfoDTO, mapFaultRecord map[string]interface{}) {
//
//	log.Info("故障延迟判定,delayLoginJudge start",
//		zap.String("faultRecordId", strFaultRecordID),
//		zap.String("tripEquipment", tripEquipmentId),
//		zap.Int("delaySec", tripProTime))
//
//	// 延时判断
//	time.Sleep(time.Duration(tripProTime) * time.Second)
//
//	equipmentInfo, err := t.yfkHttpClient.EquipmentService().ListVo(tripEquipmentId)
//	if err != nil {
//		log.Error("调用配置服务获取设备信息失败", zap.Error(err))
//		return
//	}
//
//	// 获取故障记录表
//	table := utils.GetSingleFaultRecordTable(t.ctx, strFaultRecordID, t.redisClient)
//	if table == nil {
//		log.Error("获取故障记录表失败", zap.String("faultRecordId", strFaultRecordID))
//		return
//	}
//
//	// 获取保护信号
//	proTripMrid := ""
//	queryDevId := tripEquipmentId
//	if queryDevId != fcbDevId {
//		queryDevId = equipmentInfo.ParentMrid
//	}
//	proTripMrid, err = utils.GetFaProTripMrid(t.ctx, t.tripTime, queryDevId, protectTripTime, t.redisClient)
//	if err != nil {
//		log.Error("获取故障前跳闸设备失败", zap.Error(err), zap.String("faultId", strFaultRecordID))
//		return
//	}
//	log.Info("保护信号跳闸设备信息", zap.Any("proTripMrid", proTripMrid))
//
//}

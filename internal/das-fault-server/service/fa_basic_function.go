// @File fa_basic_function.go
// @Description 故障基础功能工具类（对应Java的FaBaiscfunction）
// @Author  yangdingming
// @Create  2026/5/26

package service

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	dataqueryapi "git.utapp.cn/das-go/internal/das-config-server/api/dataquery_api"
	"git.utapp.cn/das-go/internal/das-config-server/api/equipment"
	"git.utapp.cn/das-go/internal/das-config-server/api/scada_api"
	"git.utapp.cn/das-go/internal/das-config-server/go-control/model"
	"git.utapp.cn/das-go/internal/das-fault-server/api"
	"git.utapp.cn/das-go/internal/das-fault-server/constant"
	"git.utapp.cn/das-go/internal/das-fault-server/enums"
	"git.utapp.cn/das-go/internal/das-fault-server/utils"
	graphapi "git.utapp.cn/das-go/internal/das-graph-server/api"
	"git.utapp.cn/das-go/internal/pkg/code"
	"git.utapp.cn/das-go/internal/pkg/httpclient"
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/errors"
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/log"
	goredis "github.com/redis/go-redis/v9"
	"go.uber.org/zap"
)

// ==================== 常量定义 ====================

const (
	AccidentGeneral   = 10006
	OverCurrent       = 10008
	InstantaneousTrip = 10009
	ZeroSequence      = 10010
	Grounding         = 10011
)

const (
	EQUIPMENT_BK = "Breaker"
	EQUIPMENT_SW = "LoadBreakSwitch"
	EQUIPMENT_DC = "Disconnector"
)

const (
	FA_AREA_AREAINFO               = "t_fa_Area_AreaInfo:"
	FA_DEV_ALLSWITCHDTO            = "t_fa_dev_allSwitchDTO:"
	FA_DEV_PARENTMAP               = "t_fa_dev_parentMap:"
	FA_KEEP_BEFORE                 = "t_fa_keep_before:"
	FA_AREA_ALLLSONLINE            = "t_fa_area_alllsonline:"
	FA_DEV_NODES                   = "t_fa_dev_nodes:"
	FA_Terminal_ACTIVE             = "iot:device:active:"
	FA_Isolation_LoadShiftINFO     = "t_fa_Isolation_LoadShiftInfo:"
	FA_Isolation_LoadShiftINFO_NOW = "t_fa_Isolation_LoadShiftInfo_Now:"
	FA_RECORD                      = "t_fa_recd:"
	putdevstatus                   = "DEBUGGED"

	// 故障处理过程Redis表名常量
	FA_PRO_LIST      = "FA_PRO_LIST"
	FA_PRO_STAGE     = "FA_PRO_STAGE"
	FA_PRO_OCCURE    = "FA_PRO_OCCURE"
	FA_PRO_JUDGE     = "FA_PRO_JUDGE"
	FA_PRO_INSULATE  = "FA_PRO_INSULATE"
	FA_PRO_UPRECOVER = "FA_PRO_UPRECOVER"
	FA_PRO_DORECOVER = "FA_PRO_DORECOVER"
	FA_PRO_ZIYU      = "FA_PRO_ZIYU"
)

// ==================== DTO定义 ====================

// FaAreaOnlineVO 区域在线着色VO（对应Java的FaAreaOnlineVO）
type FaAreaOnlineVO struct {
	Key   string `json:"key"`
	Value string `json:"value"`
}

// ==================== FaBasicFunction ====================

// FaBasicFunction 故障基础功能工具类
type FaBasicFunction struct {
	operationService OperationService
	redisClientDB1   *goredis.Client
	ykfHttpClient    httpclient.YfkHttpClient
	topoService      httpclient.TopoAnalysisService
}

// NewFaBasicFunction 创建故障基础功能工具类实例
func NewFaBasicFunction(operationService OperationService,
	ykfHttpClient httpclient.YfkHttpClient,
	topoService httpclient.TopoAnalysisService,

) *FaBasicFunction {
	redisClientDB1, err := utils.RedisDB("DB1")
	if err != nil {
		log.Error("init redis db1 failed", zap.Error(err))
		return nil
	}

	return &FaBasicFunction{
		operationService: operationService,
		redisClientDB1:   redisClientDB1,
		ykfHttpClient:    ykfHttpClient,
		topoService:      topoService,
	}
}

// GetMapBef 获取故障前设备状态映射（对应Java的getmapBef）
// 从Redis读取 FA_KEEP_BEFORE:faultRecordId 的hash数据
func (f *FaBasicFunction) GetMapBef(faultRecordId string) (map[string]string, error) {
	key := FA_KEEP_BEFORE + faultRecordId
	result := make(map[string]string)

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	rawMap, err := f.redisClientDB1.HGetAll(ctx, key).Result()
	if err != nil {
		log.Errorf("GetMapBef: 读取Redis失败, key=%s, err=%v", key, err)
		return result, nil
	}

	for k, v := range rawMap {
		result[k] = v
	}
	return result, nil
}

// GetParentMap 获取设备父子关系映射（对应Java的getparentMap）
// 从Redis读取 FA_DEV_PARENTMAP:faultRecordId 的hash数据
// 返回 map[设备ID]父设备DTO
//func (f *FaBasicFunction) GetParentMap(faultRecordId string) (map[string]string, error) {
//	key := FA_DEV_PARENTMAP + faultRecordId
//	result := make(map[string]string)
//
//	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
//	defer cancel()
//
//	rawMap, err := f.redisClientDB1.HGetAll(ctx, key).Result()
//	if err != nil {
//		log.Errorf("GetParentMap: 读取Redis失败, key=%s, err=%v", key, err)
//		return result, nil
//	}
//
//	for k, v := range rawMap {
//		var dto graphapi.SwitchDTO
//		if err := json.Unmarshal([]byte(k), &dto); err == nil {
//			var parent graphapi.SwitchDTO
//			if err := json.Unmarshal([]byte(v), &parent); err == nil {
//				result[dto.ID] = &parent
//			}
//		}
//	}
//	return result, nil
//}

// GetAllSwitchDTO 获取所有开关DTO拓扑关系（对应Java的getALLSWITCHDTO）
// 从Redis读取 FA_DEV_ALLSWITCHDTO:faultRecordId 的hash数据
// 返回 map[设备ID]下游设备列表
func (f *FaBasicFunction) GetAllSwitchDTO(faultRecordId string) (map[string]map[string]struct{}, error) {
	key := FA_DEV_ALLSWITCHDTO + faultRecordId
	result := make(map[string]map[string]struct{})

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	rawMap, err := f.redisClientDB1.HGetAll(ctx, key).Result()
	if err != nil {
		log.Errorf("GetSwitchIdMap: 读取Redis失败, key=%s, err=%v", key, err)
		return result, nil
	}

	for k, v := range rawMap {
		var childrenSet map[string]struct{}
		if err := json.Unmarshal([]byte(v), &childrenSet); err == nil {
			result[k] = childrenSet
		}
	}
	return result, nil
}

func (f *FaBasicFunction) GetNodes(faultRecordId string) (map[string]*graphapi.SwitchDTO, error) {
	key := FA_DEV_NODES + faultRecordId
	result := make(map[string]*graphapi.SwitchDTO)

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	rawMap, err := f.redisClientDB1.HGetAll(ctx, key).Result()
	if err != nil {
		log.Errorf("GetNodes: 读取Redis失败, key=%s, err=%v", key, err)
		return result, nil
	}

	for k, v := range rawMap {
		var dto graphapi.SwitchDTO
		if err := json.Unmarshal([]byte(v), &dto); err == nil {
			result[k] = &dto
		}
	}
	return result, nil
}

// GetLsColour 获取区域着色列表（对应Java的getlsColour）
// 从Redis读取 FA_AREA_ALLLSONLINE 的hash数据
func (f *FaBasicFunction) GetLsColour() ([]*FaAreaOnlineVO, error) {
	result := make([]*FaAreaOnlineVO, 0)

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	rawMap, err := f.redisClientDB1.HGetAll(ctx, FA_AREA_ALLLSONLINE).Result()
	if err != nil {
		log.Errorf("GetLsColour: 读取Redis失败, key=%s, err=%v", FA_AREA_ALLLSONLINE, err)
		return result, nil
	}

	for k, v := range rawMap {
		result = append(result, &FaAreaOnlineVO{
			Key:   k,
			Value: v,
		})
	}
	return result, nil
}

// DevYxMap 获取设备遥信保护信号类型映射（对应Java的DevYxMap）
// 返回 map[测点mrid]保护类型
func (f *FaBasicFunction) DevYxMap(ctx context.Context, equipmentId, fcbId string) (map[string]int, error) {
	result := make(map[string]int)

	if f.ykfHttpClient.EquipmentService() == nil {
		log.Warnf("DevYxMap: equipmentService，跳过外部调用, equipmentId=%s", equipmentId)
		return result, nil
	}

	// 获取设备信息，判断是否需要查询父设备遥信
	queryId := equipmentId
	if equipmentId != fcbId {
		device, _ := f.ykfHttpClient.EquipmentService().ListVo(ctx, equipmentId)
		if device != nil && device.ParentMrid != "" {
			queryId = device.ParentMrid
		}
	}

	var yxPageQueryDTO = dataqueryapi.YxPageQueryDTO{
		Page:           1,
		Rows:           100,
		EquipmentMrids: queryId,
	}

	yxList, err := f.ykfHttpClient.RealtimeDataQueryService().GetDtYxPage(ctx, yxPageQueryDTO)
	if err != nil {
		log.Warnf("DevYxMap: 查询遥信分页失败, queryId=%s, err=%v", queryId, err)
		return result, nil
	}

	for _, yx := range yxList {
		switch yx.Type {
		case AccidentGeneral:
			result[yx.Mrid] = AccidentGeneral
		case OverCurrent:
			result[yx.Mrid] = OverCurrent
		case InstantaneousTrip:
			result[yx.Mrid] = InstantaneousTrip
		case ZeroSequence:
			result[yx.Mrid] = ZeroSequence
		case Grounding:
			result[yx.Mrid] = Grounding
		}
	}
	return result, nil
}

// GetFaPromrid 获取设备保护信号测点MRID（对应Java的getFaPromrid）
// 返回保护类型最小的测点mrid（事故总优先排除后取最小）
func (f *FaBasicFunction) GetFaPromrid(ctx context.Context, equipmentId, fcbId string) (string, error) {
	if f.ykfHttpClient == nil {
		log.Warnf("GetFaPromrid: yfkAdapter未初始化，跳过外部调用, equipmentId=%s", equipmentId)
		return "", nil
	}
	redisClient := f.redisClientDB1

	queryId := equipmentId
	// 获取设备信息，判断是否需要查询父设备遥信
	if equipmentId != fcbId {
		device, _ := f.ykfHttpClient.EquipmentService().ListVo(ctx, equipmentId)
		if device != nil && device.ParentMrid != "" {
			queryId = device.ParentMrid
		}
	}

	yxList, err := f.QueryYxDataListById(ctx, redisClient, queryId)
	if err != nil {
		return "", nil
	}

	if len(yxList) == 0 {
		return "", nil
	}

	devPro := make(map[string]int)
	proYx := make([]int, 0)
	for _, item := range yxList {
		proYx = append(proYx, item.Type)
		devPro[item.Mrid] = item.Type
	}

	// 如果包含事故总且有多个保护信号，排除事故总后取最小
	minType := proYx[0]
	for _, t := range proYx {
		if t < minType {
			minType = t
		}
	}
	if minType == AccidentGeneral && len(proYx) > 1 {
		newMin := proYx[0]
		found := false
		for _, t := range proYx {
			if t != AccidentGeneral {
				if !found || t < newMin {
					newMin = t
					found = true
				}
			}
		}
		if found {
			minType = newMin
		}
	}

	for devId, t := range devPro {
		if t == minType {
			return devId, nil
		}
	}
	return "", nil
}

// SetFaultdevProRecord 记录故障设备保护信号到操作票（对应Java的setFaultdevProRecord）
func (f *FaBasicFunction) SetFaultdevProRecord(ctx context.Context, equipmentId, fcbId, faultId string) error {
	if f.ykfHttpClient == nil {
		log.Warnf("SetFaultdevProRecord: ykfHttpClient未初始化，跳过, equipmentId=%s", equipmentId)
		return nil
	}

	redisClient := f.redisClientDB1

	queryId := equipmentId

	var device *equipment.EquipmentPageVO
	deviceName := ""
	if equipmentId != fcbId {
		device, _ = f.ykfHttpClient.EquipmentService().ListVo(ctx, equipmentId)
		if device != nil && device.ParentMrid != "" {
			queryId = device.ParentMrid
			deviceName = device.Name
		}
		if device == nil {
			singleNode, _ := f.topoService.QuerySingleNode(ctx, equipmentId)
			if singleNode == nil {
				return errors.WithCode(code.ErrBusinessCode, "设备不存在")
			}
			deviceName = singleNode.Name
		}
	}

	// 查询遥信变化数据列表
	yxList, err := f.QueryYxDataListById(ctx, redisClient, queryId)
	if err != nil {
		log.Warnf("SetFaultdevProRecord: 查询遥信数据失败, queryId=%s, err=%v", queryId, err)
		return nil
	}

	log.Infof("SetFaultdevProRecord: 设备保护信号信息, equipmentId=%s, yxList=%+v", equipmentId, yxList)

	// 写入操作票记录
	for _, item := range yxList {
		if item.Type != 0 {
			dateTime := time.UnixMilli(item.LastTime).Format("2006/01/02 15:04:05.000")
			parseTime, _ := time.Parse("2006/01/02 15:04:05.000", dateTime)
			if f.operationService != nil {
				err := f.operationService.WriteOneOnOffRecord(ctx, faultId, equipmentId, deviceName, 1, parseTime, enums.OperateContentFaultPro, enums.ProcessTypeFaultOverview)
				if err != nil {
					log.Warnf("SetFaultdevProRecord: 写入操作票失败, faultId=%s, equipmentId=%s, err=%v", faultId, equipmentId, err)
				}
			} else {
				log.Warnf("SetFaultdevProRecord: operationService未初始化, 跳过写入操作票, faultId=%s, equipmentId=%s", faultId, equipmentId)
			}
		}
	}

	return nil
}

func (f *FaBasicFunction) QueryYxDataListById(ctx context.Context, rdb *goredis.Client, equipmentId string) ([]*api.YxItem, error) {
	// 拼接前缀
	prefix := constant.YX_DATA_PREFIX_KEY + equipmentId + ":"
	// 扫描所有key
	keys, err := scanKeysWithPrefix(ctx, rdb, prefix)
	if err != nil {
		return nil, err
	}

	// 遍历key → 获取数据
	var items []*api.YxItem
	for _, key := range keys {
		item := f.GetYxData(ctx, rdb, key)
		if item == nil {
			continue
		}
		items = append(items, item)
	}

	return items, nil
}

func scanKeysWithPrefix(ctx context.Context, rdb *goredis.Client, prefix string) ([]string, error) {
	var keys []string
	match := prefix + "*" // 前缀匹配

	// SCAN 游标迭代
	cursor := uint64(0)
	for {
		// 每次 scan 1000 条
		scanCmd := rdb.Scan(ctx, cursor, match, 1000)
		keysPage, nextCursor, err := scanCmd.Result()
		if err != nil {
			return nil, err
		}

		keys = append(keys, keysPage...)
		cursor = nextCursor

		// 游标=0 表示遍历结束
		if cursor == 0 {
			break
		}
	}

	return keys, nil
}

func (f *FaBasicFunction) GetYxData(ctx context.Context, rdb *goredis.Client, key string) *api.YxItem {
	data, _ := rdb.Get(ctx, key).Bytes()
	if data == nil {
		return nil
	}
	var item api.YxItem
	if err := json.Unmarshal(data, &item); err != nil {
		log.Errorf("GetYxData: 解析JSON失败, key=%s, err=%v", key, err)
		return nil
	}
	return &item
}

func (f *FaBasicFunction) SaveYxData(ctx context.Context, rdb *goredis.Client, key string, item *api.YxItem) error {
	data, err := json.Marshal(item)
	if err != nil {
		return err
	}
	// SET + EX
	return rdb.Set(ctx, key, data, 180*time.Second).Err()
}

// GetFaultTypeByCode 根据故障代码返回故障类型描述（对应Java的getFaultTypeByCode）
func GetFaultTypeByCode(faultCode int) string {
	switch faultCode {
	case AccidentGeneral:
		return "事故总"
	case OverCurrent:
		return "过流"
	case InstantaneousTrip:
		return "速断"
	case ZeroSequence:
		return "零序"
	case Grounding:
		return "接地"
	default:
		return ""
	}
}

// GetStrFaRecordId 生成故障记录ID（对应Java的getStrFaRecordId）
func GetStrFaRecordId(lCurTime int64, dev string) string {
	strDateTime := time.UnixMilli(lCurTime).Format("20060102150405")
	return fmt.Sprintf("%s:%s", strDateTime, dev)
}

// GetDeviceInfo 获取设备信息
func (f *FaBasicFunction) GetDeviceInfo(ctx context.Context, equipmentId string) (*equipment.EquipmentPageVO, error) {
	if f.ykfHttpClient == nil {
		return nil, nil
	}
	deviceInfo, err := f.ykfHttpClient.EquipmentService().ListVo(ctx, equipmentId)
	if err != nil {
		log.Warnf("GetDeviceInfo: 获取设备信息失败, equipmentId=%s, err=%v", equipmentId, err)
		return nil, nil
	}
	return deviceInfo, nil
}

// SendYKCmd 发送遥控命令（对应Java的FaBaiscfunction.sendYKCmd）
func (f *FaBasicFunction) SendYKCmd(ctx context.Context, switchDTO *graphapi.SwitchDTO, cmdType, value int, faultId, operationId string) error {
	log.Infof("SendYKCmd: 发送遥控命令, device=%s, cmdType=%d, value=%d, faultId=%s, operationId=%s",
		switchDTO.Name, cmdType, value, faultId, operationId)

	//type遥控类型：0-遥控取消,1-遥控选择,2-遥控执行,3-直接控制,14遥控审批
	//value 0是控分、1是控合。

	pageNum := int64(1)
	pageSize := int64(100)
	ykType := int64(4)
	var dto = &scada_api.ScadaYkPageQueryDTO{
		Page:          &pageNum,
		Rows:          &pageSize,
		Type:          &ykType,
		EquipmentMrid: switchDTO.MRID,
	}

	ykPage, _ := f.ykfHttpClient.ScadaYkService().Page(ctx, dto)
	if ykPage == nil {
		log.Error("获取遥控点信息失败", zap.String("equipmentId", switchDTO.ID))
		return errors.New("获取遥控点信息失败")
	}
	YkPageVo := ykPage[0]
	reMid := ""
	if YkPageVo != nil && YkPageVo.Mrid != "" {
		reMid = YkPageVo.Mrid
	}

	if reMid == "" {
		log.Error("获取不到设备ID的遥控点", zap.String("deviceId", switchDTO.ID))
		return errors.New("获取不到设备ID的遥控点")
	}

	ctrlReqData := model.CtrlReqData{
		MRID:  reMid,
		Type:  cmdType,
		Value: float64(value),
	}
	data := []model.CtrlReqData{ctrlReqData}

	ctrlReqInfo := &model.CtrlReqInfo{
		ReqInfo: model.ReqInfo{
			Operator: "@@FAULT@@",
			UUID:     operationId,
			FaultID:  faultId,
		},
		Data: data,
	}

	result, err := f.ykfHttpClient.RemoteControlService().SendPwYkCmd(ctx, ctrlReqInfo)
	if err != nil {
		log.Error("下发遥控命令失败", zap.String("deviceName", switchDTO.Name), zap.Error(err))
		return err
	}

	log.Info("result", zap.String("result", result))
	log.Info("下发设备遥控命令完成", zap.String("deviceName", switchDTO.Name))

	return nil
}

// GetSingleFaultRecordTable 从Redis获取单个故障记录表（对应Java的FaultRecord.getSingleFaultRecordTable）
func (f *FaBasicFunction) GetSingleFaultRecordTable(faultRecordId string) (*api.FaultRecordTable, error) {
	key := FA_RECORD + faultRecordId
	table := &api.FaultRecordTable{}

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	rawMap, err := f.redisClientDB1.HGetAll(ctx, key).Result()
	if err != nil {
		log.Errorf("GetSingleFaultRecordTable: 读取Redis失败, key=%s, err=%v", key, err)
		return table, nil
	}

	if len(rawMap) == 0 {
		return table, nil
	}

	table.RecordID = getStrData(rawMap["recordid"])
	table.Status = getIntData(rawMap["status"])
	table.LoginTime = getLongData(rawMap["logintime"])
	table.HappenTime = getStrData(rawMap["happentime"])
	table.JudgeTime = getStrData(rawMap["judgetime"])
	table.FailoverTime = getStrData(rawMap["failovertime"])
	table.RecoveryTime = getStrData(rawMap["recoverytime"])
	table.TripEquipID = getStrData(rawMap["tripequipid"])
	table.TripEquipmentName = getStrData(rawMap["tripequipname"])
	table.FeederType = getIntData(rawMap["feedertype"])
	table.ProtypeMax = getIntData(rawMap["protypemax"])
	table.FaultType = getIntData(rawMap["faulttype"])
	table.IsCon = getIntData(rawMap["iscon"])
	table.Protype = getStrData(rawMap["protype"])
	table.StationID = getStrData(rawMap["stationid"])
	table.StationName = getStrData(rawMap["stationname"])
	table.PowerTransferID = getStrData(rawMap["powertransferid"])
	table.PowerTransferName = getStrData(rawMap["powertransfername"])
	table.FeederID = getStrData(rawMap["feederid"])
	table.FeederName = getStrData(rawMap["feedername"])
	table.BreakerID = getStrData(rawMap["breakerid"])
	table.BreakerName = getStrData(rawMap["breakername"])
	table.JudgeSu = getIntData(rawMap["judgesu"])
	table.AreaDescribe = getStrData(rawMap["areadescribe"])
	table.AutoTransferSu = getStrData(rawMap["autotransfersu"])
	table.MainFailSu = getIntData(rawMap["mainfailsu"])
	table.LoadFailSu = getIntData(rawMap["loadfailsu"])
	table.BothFailSu = getIntData(rawMap["bothfailsu"])
	table.InsFailSu = getIntData(rawMap["insfailsu"])
	table.Dsptak = getIntData(rawMap["ndsptak"])
	table.FareMoveArea = getStrData(rawMap["faremovearea"])
	table.ZiyuTime = getStrData(rawMap["ziyutime"])
	table.RecoverTime = getStrData(rawMap["recovertime"])
	table.IsFormal = getStrData(rawMap["isformal"])
	table.IsAutos = getIntData(rawMap["isautos"])
	table.KeepClose = getIntData(rawMap["keepclose"])
	table.ZiyuSuccess = getIntData(rawMap["ziyusuccess"])
	table.GraphID = getStrData(rawMap["graphId"])
	table.SubregionAreaMrid = getStrData(rawMap["subregionAreaMrid"])
	table.ExpandIsolation = getIntData(rawMap["expandIsolation"])

	return table, nil
}

// SetFaultRecordTable 向Redis写入故障记录表字段（对应Java的FaultRecord.setFaultRecordTable）
func (f *FaBasicFunction) SetFaultRecordTable(faultRecordId string, data map[string]string) error {
	key := FA_RECORD + faultRecordId

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if len(data) == 0 {
		return nil
	}

	_, err := f.redisClientDB1.HSet(ctx, key, data).Result()
	if err != nil {
		log.Errorf("SetFaultRecordTable: 写入Redis失败, key=%s, err=%v", key, err)
		return err
	}
	return nil
}

// getStrData 获取字符串值（对应Java的getStrData）
func getStrData(data interface{}) string {
	if data == nil {
		return ""
	}
	switch v := data.(type) {
	case string:
		return v
	default:
		return fmt.Sprintf("%v", v)
	}
}

// getIntData 获取整数值（对应Java的getIntData）
func getIntData(data interface{}) int {
	if data == nil {
		return 0
	}
	switch v := data.(type) {
	case int:
		return v
	case int64:
		return int(v)
	case string:
		var result int
		fmt.Sscanf(v, "%d", &result)
		return result
	default:
		var result int
		fmt.Sscanf(fmt.Sprintf("%v", v), "%d", &result)
		return result
	}
}

// getLongData 获取长整数值（对应Java的getLongData）
func getLongData(data interface{}) int64 {
	if data == nil {
		return 0
	}
	switch v := data.(type) {
	case int64:
		return v
	case int:
		return int64(v)
	case string:
		var result int64
		fmt.Sscanf(v, "%d", &result)
		return result
	default:
		var result int64
		fmt.Sscanf(fmt.Sprintf("%v", v), "%d", &result)
		return result
	}
}

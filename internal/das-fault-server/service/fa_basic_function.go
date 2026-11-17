// @File fa_basic_function.go
// @Description 故障基础功能工具类（对应Java的FaBaiscfunction）
// @Author  yangdingming
// @Create  2026/5/26

package service

import (
	"context"
	"encoding/json"
	"fmt"
	"slices"
	"strconv"
	"strings"
	"time"

	dasbasicapi "git.utapp.cn/das-go/internal/das-basic-server/api"
	dataqueryapi "git.utapp.cn/das-go/internal/das-config-server/api/dataquery_api"
	"git.utapp.cn/das-go/internal/das-config-server/api/equipment"
	"git.utapp.cn/das-go/internal/das-config-server/api/scada_api"
	"git.utapp.cn/das-go/internal/das-config-server/go-control/model"
	"git.utapp.cn/das-go/internal/das-fault-server/api"
	"git.utapp.cn/das-go/internal/das-fault-server/constant"
	"git.utapp.cn/das-go/internal/das-fault-server/enums"
	"git.utapp.cn/das-go/internal/das-fault-server/store"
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
	redisClientDB0   *goredis.Client
	redisClientDB1   *goredis.Client
	ykfHttpClient    httpclient.YfkHttpClient
	topoService      httpclient.TopoAnalysisService
}

// OriginalList 遥信原始点号后缀列表（对应Java的OriginalListConfig.original-list）
var OriginalList = []string{
	"PTOC_Op_I",
	"PTOC_Op_II",
	"PTOC_Op_III",
	"Tot_ACC",
	"PTOC_Op_II_c0",
	"PTOC_Op_I_c0",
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
	redisClientDB0, err := utils.RedisDB("DB0")
	if err != nil {
		log.Error("init redis db0 failed", zap.Error(err))
		return nil
	}

	return &FaBasicFunction{
		operationService: operationService,
		redisClientDB0:   redisClientDB0,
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

// GetDeviceTagsByDeviceIds 根据设备id列表获取设备挂牌信息（对应Java的getDeviceTagsByDeviceIds）
// Java中该方法涉及两个远程调用（controlDubbo.getHangTagResult + baseTagDubbo.getBatchByIds），
// Go侧统一由 das-basic-server 的 QueryTagsByDeviceIds 一次调用完成（其内部已含getHangTagResult逻辑）
// 返回 map[设备ID]挂牌信息列表
func (f *FaBasicFunction) GetDeviceTagsByDeviceIds(ctx context.Context, deviceIds []string, status string) map[string][]*dasbasicapi.TagDTO {
	result := make(map[string][]*dasbasicapi.TagDTO)
	if f.ykfHttpClient == nil || len(deviceIds) == 0 {
		return result
	}

	tagList, err := f.ykfHttpClient.NewTagService().QueryTagsByDeviceIds(ctx, status, deviceIds)
	if err != nil {
		log.Errorf("GetDeviceTagsByDeviceIds: 调用配置服务获取设备挂牌信息异常, err=%v", err)
		return result
	}
	if len(tagList) == 0 {
		return result
	}

	for _, item := range tagList {
		if item == nil || item.DeviceId == "" {
			continue
		}
		tag := item.TagDTO
		result[item.DeviceId] = append(result[item.DeviceId], &tag)
	}
	return result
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

// GetDevColour 实时获取故障设备着色列表（对应Java的getDevColour）
// 先查实时遥信库 t_dt_yx:{devid}:{点号}（DB0），value=1且quality=1 认为带电；
// 未命中的再查故障缓存库 t_fa_yx_data:{devid}:{点号}（DB1），key存在即认为带电
func (f *FaBasicFunction) GetDevColour(ctx context.Context, devlist []string) []string {
	devColour := make([]string, 0)
	if len(devlist) == 0 {
		return devColour
	}

	exists := make(map[string]struct{})

	// 第一批：DB0 实时遥信 t_dt_yx:{devid}:{suffix}
	devAllMrid := make([]string, 0, len(devlist)*len(OriginalList))
	for _, devid := range devlist {
		for _, suffix := range OriginalList {
			devAllMrid = append(devAllMrid, "t_dt_yx:"+devid+":"+suffix)
		}
	}

	allHashData := batchGetHashData(ctx, f.redisClientDB0, devAllMrid)

	// 第二批：未命中的设备补充查询 DB1 故障缓存 t_fa_yx_data:{devid}:{suffix}
	devAllMridFa := make([]string, 0)
	for outerKey, innerMap := range allHashData {
		if len(innerMap) == 0 {
			continue
		}
		parts := strings.Split(outerKey, ":")
		if len(parts) < 3 {
			log.Warnf("GetDevColour: key分隔符不足, key=%s", outerKey)
			continue
		}
		middle := parts[1]
		if innerMap["value"] == "1" && innerMap["quality"] == "1" {
			if _, ok := exists[middle]; !ok {
				exists[middle] = struct{}{}
				devColour = append(devColour, middle)
			}
		} else {
			for _, suffix := range OriginalList {
				devAllMridFa = append(devAllMridFa, constant.YX_DATA_PREFIX_KEY+middle+":"+suffix)
			}
		}
	}

	if len(devAllMridFa) == 0 {
		return devColour
	}

	allHashDataFa := batchGetHashData(ctx, f.redisClientDB1, devAllMridFa)
	for outerKey := range allHashDataFa {
		parts := strings.Split(outerKey, ":")
		if len(parts) < 3 {
			log.Warnf("GetDevColour: fa key分隔符不足, key=%s", outerKey)
			continue
		}
		middle := parts[1]
		hasKey, err := f.redisClientDB1.Exists(ctx, outerKey).Result()
		if err != nil || hasKey == 0 {
			continue
		}
		if _, ok := exists[middle]; !ok {
			exists[middle] = struct{}{}
			devColour = append(devColour, middle)
		}
	}

	return devColour
}

// batchGetHashData 批量获取多个Hash表的字段和值（对应Java的RedisBatchService.batchGetHashData）
func batchGetHashData(ctx context.Context, rdb *goredis.Client, hashKeys []string) map[string]map[string]string {
	result := make(map[string]map[string]string, len(hashKeys))
	if rdb == nil || len(hashKeys) == 0 {
		return result
	}

	pipe := rdb.Pipeline()
	cmds := make([]*goredis.MapStringStringCmd, 0, len(hashKeys))
	for _, key := range hashKeys {
		cmds = append(cmds, pipe.HGetAll(ctx, key))
	}
	if _, err := pipe.Exec(ctx); err != nil {
		log.Errorf("batchGetHashData: pipeline执行失败, err=%v", err)
		return result
	}

	for i, cmd := range cmds {
		data, err := cmd.Result()
		if err != nil || len(data) == 0 {
			continue
		}
		result[hashKeys[i]] = data
	}
	return result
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

	// 对齐 Java：无条件查询设备信息（getDeviceInfo），deviceName 任何分支都要赋值，
	// 避免 FAULT_PRO 操作票设备名为空
	queryId := equipmentId
	deviceName := ""

	device, _ := f.ykfHttpClient.EquipmentService().ListVo(ctx, equipmentId)
	if device != nil {
		deviceName = device.Name
		if equipmentId != fcbId && device.ParentMrid != "" {
			queryId = device.ParentMrid
		}
	} else if equipmentId != fcbId {
		singleNode, _ := f.topoService.QuerySingleNode(ctx, equipmentId)
		if singleNode == nil {
			return errors.WithCode(code.ErrBusinessCode, "设备不存在")
		}
		deviceName = singleNode.Name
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
	log.Infof("SendYKCmd: 发送遥控命令, device=%s, deviceId=%s, cmdType=%d, value=%d, faultId=%s, operationId=%s",
		switchDTO.Name, switchDTO.ID, cmdType, value, faultId, operationId)

	//type遥控类型：0-遥控取消,1-遥控选择,2-遥控执行,3-直接控制,14遥控审批
	//value 0是控分、1是控合。

	pageNum := int64(1)
	pageSize := int64(100)
	ykType := int64(4)
	var dto = &scada_api.ScadaYkPageQueryDTO{
		Page:          &pageNum,
		Rows:          &pageSize,
		Type:          &ykType,
		EquipmentMrid: switchDTO.ID,
	}

	ykPage, _ := f.ykfHttpClient.ScadaYkService().Page(ctx, dto)
	if ykPage == nil {
		log.Error("获取遥控点信息失败", zap.String("equipmentId", switchDTO.ID))
		if f.operationService != nil {
			f.operationService.FailOperation(ctx, operationId, "获取遥控点信息失败, 设备ID: "+switchDTO.ID)
		}
		return errors.New("获取遥控点信息失败")
	}
	YkPageVo := ykPage[0]
	reMid := ""
	if YkPageVo != nil && YkPageVo.Mrid != "" {
		reMid = YkPageVo.Mrid
	}

	if reMid == "" {
		log.Error("获取不到设备ID的遥控点", zap.String("deviceId", switchDTO.ID))
		if f.operationService != nil {
			f.operationService.FailOperation(ctx, operationId, "获取不到设备ID的遥控点, 设备ID: "+switchDTO.ID)
		}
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
	log.Info("SendYKCmd: 发送遥控命令", zap.Any("ctrlReqInfo", ctrlReqInfo))

	// 通过config服务的sendYkCmd接口下发（mrid已换算为遥控点mrid）
	result, err := f.ykfHttpClient.RemoteControlService().SendPwYkCmd(ctx, ctrlReqInfo)
	if err != nil {
		log.Error("下发遥控命令失败", zap.String("deviceName", switchDTO.Name), zap.Error(err))
		if f.operationService != nil {
			f.operationService.FailOperation(ctx, operationId, "下发遥控命令失败, 设备: "+switchDTO.Name+", err: "+err.Error())
		}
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
	table.PtNums = getIntData(rawMap["ptNums"])
	table.PublicPtNums = getIntData(rawMap["publicPtNums"])
	table.PrivatePtNums = getIntData(rawMap["privatePtNums"])

	return table, nil
}

// SetFaultRecordTable 向Redis写入故障记录表字段（对应Java的FaultRecord.setFaultRecordTable）
func (f *FaBasicFunction) SetFaultRecordTable(faultRecordId string, data map[string]interface{}) error {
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

// GetFaultAreaInfo 获取故障区域信息（对应Java的getFaultAreaInfo）
// 读取 FA_AREA_AREAINFO:faultId 的hash数据，返回 map[区域字段]设备列表
func (f *FaBasicFunction) GetFaultAreaInfo(ctx context.Context, faultId string) (map[string][]*graphapi.SwitchDTO, error) {
	redisKey := FA_AREA_AREAINFO + faultId
	areaInfo := make(map[string][]*graphapi.SwitchDTO)

	rawMap, err := f.redisClientDB1.HGetAll(ctx, redisKey).Result()
	if err != nil {
		log.Errorf("GetFaultAreaInfo failed, faultId: %s, err: %v", faultId, err)
		return areaInfo, nil
	}

	for key, valStr := range rawMap {
		key = unwrapRedisString(key)
		var switches []*graphapi.SwitchDTO
		if err := json.Unmarshal([]byte(valStr), &switches); err != nil {
			log.Errorf("解析SwitchDTO失败 key: %s, err: %v", key, err)
			continue
		}
		areaInfo[key] = switches
	}

	return areaInfo, nil
}

// DelFaultRecordId 删除故障记录（对应Java FaultRecord.delFaultRecordId）
// 清理：FA_RECORD_LIST 成员、故障记录hash、事故前状态、设备总路径、父关系节点、FA_DEV_NODES节点信息
func (f *FaBasicFunction) DelFaultRecordId(ctx context.Context, faultId string) error {
	faultRecordKey := constant.FA_RECORD + faultId
	if err := f.redisClientDB1.SRem(ctx, constant.FA_RECORD_LIST, faultRecordKey).Err(); err != nil {
		log.Errorf("从故障记录列表删除成员失败", zap.String("faultId", faultId), zap.Error(err))
		return err
	}
	if err := f.redisClientDB1.Del(ctx,
		faultRecordKey,
		constant.FA_KEEP_BEFORE+faultId,
		constant.FA_DEV_ALLSWITCHDTO+faultId,
		constant.FA_DEV_PARENTMAP+faultId,
		constant.FA_DEV_NODES+faultId,
	).Err(); err != nil {
		log.Errorf("删除故障记录相关Redis键失败", zap.String("faultId", faultId), zap.Error(err))
		return err
	}
	return nil
}

// GetFaultBeforeStatus 获取故障前设备状态映射（读取 FA_KEEP_BEFORE:faultId）
func (f *FaBasicFunction) GetFaultBeforeStatus(ctx context.Context, faultId string) (map[string]string, error) {
	redisKey := FA_KEEP_BEFORE + faultId
	rawMap, err := f.redisClientDB1.HGetAll(ctx, redisKey).Result()
	if err != nil {
		log.Errorf("GetFaultBeforeStatus: 查询Redis失败, key=%s, err=%v", redisKey, err)
		return nil, err
	}
	return rawMap, nil
}

// GetNextOperationVersion 查询并返回下一个操作版本号（对应Java的getNextOperationVersion）
func (f *FaBasicFunction) GetNextOperationVersion(ctx context.Context, faultId string, processType enums.ProcessTypeEnum, op store.OperationRepository) (int, error) {
	if faultId == "" {
		log.Warn("GetNextOperationVersion: faultId为空")
		return 1, nil
	}

	maxIsolation, err := op.GetMaxOperationVersion(ctx, faultId, processType)
	if err != nil {
		log.Error("获取操作版本号失败", zap.Error(err))
		return 1, err
	}

	// 无数据时返回1
	if maxIsolation == 0 {
		log.Warnf("GetNextOperationVersion: 未查询到版本号，使用默认版本1, faultId:%s", faultId)
		return 1, nil
	}

	nextVersion := maxIsolation + 1
	log.Info("获取下一个操作版本号成功",
		zap.String("faultId", faultId),
		zap.Int("currentMaxVersion", maxIsolation),
		zap.Int("nextVersion", nextVersion))
	return nextVersion, nil
}

// GetFaProTripMrid 获取故障相关设备保护跳闸信号的点表信息mrid（对应Java的getFaProTripMrid）
func (f *FaBasicFunction) GetFaProTripMrid(ctx context.Context, tripTime int64,
	equipmentMrid string, protectTripTime int) (string, error) {
	proTripType := ""

	yxList, err := f.QueryYxDataListById(ctx, f.redisClientDB1, equipmentMrid)
	if err != nil {
		log.Errorf("查询设备遥信数据失败: %v", err)
		return proTripType, err
	}
	log.Info("设备保护信号信息", zap.Any("yx", yxList))

	var proYx []int
	allYx := make(map[string]int)

	for _, item := range yxList {
		if item == nil {
			continue
		}
		proTime := item.LastTime
		timeDiff := tripTime - proTime
		log.Info("tripTime", zap.Int64("tripTime", tripTime),
			zap.Int64("proTime", proTime), zap.Int64("timeDiff", timeDiff))

		if timeDiff <= int64(protectTripTime)*1000 {
			proYx = append(proYx, item.Type)
			allYx[item.Mrid] = item.Type
		} else {
			log.Info("时间差超过设置时间", zap.Any("item", item))
		}
	}

	if len(proYx) == 0 {
		log.Error("未收集到保护信号", zap.Any("保护信号", proYx))
		return proTripType, nil
	}

	// 如果最小值是事故总且数量>1，则移除事故总
	minVal := slices.Min(proYx)
	if minVal == enums.AccidentGeneral.Value() && len(proYx) > 1 {
		for i, v := range proYx {
			if v == enums.AccidentGeneral.Value() {
				proYx = append(proYx[:i], proYx[i+1:]...)
				break
			}
		}
	}
	if len(proYx) > 0 {
		proTripType = strconv.Itoa(minVal)
	}

	return proTripType, nil
}

// GetYxDataList 获取设备保护信号遥信列表（对应Java的getYxDataList）
// fcbId（出线开关）设备直接读取遥信；其余设备经父设备（终端）读取后，
// 将遥信 mrid 前缀替换为设备自身ID，保证记录中保护信号归属真实设备。
func (f *FaBasicFunction) GetYxDataList(ctx context.Context, fcbId string, allDevIds []string) ([]*api.YxItem, error) {
	yxList := make([]*api.YxItem, 0)

	for _, devId := range allDevIds {
		if devId == fcbId {
			items, err := f.QueryYxDataListById(ctx, f.redisClientDB1, devId)
			if err != nil {
				log.Error("查询设备遥信数据失败", zap.String("devId", devId), zap.Error(err))
				continue
			}
			yxList = append(yxList, items...)
			continue
		}

		equipment, err := f.ykfHttpClient.EquipmentService().ListVo(ctx, devId)
		if err != nil || equipment == nil || equipment.ParentMrid == "" {
			log.Warn("GetYxDataList: 获取设备基础信息失败，跳过", zap.String("devId", devId), zap.Error(err))
			continue
		}
		items, err := f.QueryYxDataListById(ctx, f.redisClientDB1, equipment.ParentMrid)
		if err != nil || len(items) == 0 {
			continue
		}
		for _, item := range items {
			if item == nil {
				continue
			}
			// mrid 形如 "终端ID:点号"，将前缀替换为设备自身ID
			pointSuffix := item.Mrid
			if parts := strings.Split(item.Mrid, ":"); len(parts) > 1 {
				pointSuffix = parts[1]
			}
			item.Mrid = devId + ":" + pointSuffix
			item.EquipmentMrid = devId
			yxList = append(yxList, item)
		}
	}
	return yxList, nil
}

// GetAllDevFaProTripType 获取有保护信号的设备ID（对应Java的getAllDevFaProTripType）
func (f *FaBasicFunction) GetAllDevFaProTripType(ctx context.Context, fcbId string, allDevId []string) ([]string, error) {
	var protectInfoDevices []string

	for _, devID := range allDevId {
		var yxList []*api.YxItem

		if devID == fcbId {
			// 是 fcbId，直接查
			yxList, _ = f.QueryYxDataListById(ctx, f.redisClientDB1, devID)
		} else {
			// 不是，获取设备信息 → 取父ID查询
			equipmentInfo, err := f.ykfHttpClient.EquipmentService().ListVo(ctx, devID)
			if err != nil {
				continue
			}
			yxList, _ = f.QueryYxDataListById(ctx, f.redisClientDB1, equipmentInfo.ParentMrid)
		}

		if len(yxList) > 0 {
			protectInfoDevices = append(protectInfoDevices, devID)
		}
	}

	return protectInfoDevices, nil
}

// JudgeBasisToJsonStr 判定依据列表转JSON字符串（对应Java的toJsonStr）
func JudgeBasisToJsonStr(list []*api.JudgeBasisItemDTO) (string, error) {
	data, err := json.Marshal(list)
	if err != nil {
		return "", err
	}
	return string(data), nil
}

// JsonToJudgeBasisList JSON字符串转判定依据列表（对应Java的toJudgeBasisItemDTOList）
func JsonToJudgeBasisList(jsonArray string) ([]*api.JudgeBasisItemDTO, error) {
	if jsonArray == "" {
		return nil, nil
	}
	var list []*api.JudgeBasisItemDTO
	err := json.Unmarshal([]byte(jsonArray), &list)
	return list, err
}

// unwrapRedisString 去掉Redis值外层多余引号
func unwrapRedisString(s string) string {
	if unquoted, err := strconv.Unquote(s); err == nil {
		return unquoted
	}
	return strings.Trim(s, `"`)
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

package utils

import (
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"slices"
	"strconv"
	"strings"
	"time"

	dataqueryapi "git.utapp.cn/das-go/internal/das-config-server/api/dataquery_api"
	"git.utapp.cn/das-go/internal/das-fault-server/api"
	"git.utapp.cn/das-go/internal/das-fault-server/constant"
	"git.utapp.cn/das-go/internal/das-fault-server/enums"
	"git.utapp.cn/das-go/internal/das-fault-server/store"
	graphapi "git.utapp.cn/das-go/internal/das-graph-server/api"
	"git.utapp.cn/das-go/internal/pkg/httpclient/yfkclient"
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/log"
	"github.com/redis/go-redis/v9"
	"go.uber.org/zap"
)

/**
 * @author wangshuo1
 * @time 2026/5/21 16:57
 * @desc
 * @version 1.0
 */

// FaultBasicFunc 故障记录工具类
type FaultBasicFunc struct{}

// GetSingleFaultRecordTable 从Redis获取单条故障记录
func GetSingleFaultRecordTable(ctx context.Context, faultId string, redisClient *redis.Client) *api.FaultRecordTable {
	redisKey := constant.FA_RECORD + faultId

	// 初始化返回对象
	faultRecordTable := &api.FaultRecordTable{}

	defer func() {
		if err := recover(); err != nil {
			log.Errorf("GetSingleFaultRecordTable panic: %v", err)

		}
	}()

	// ===================== 获取数据 =====================
	recordValue, err := redisClient.HGetAll(ctx, redisKey).Result()
	if err != nil {
		if !errors.Is(err, redis.Nil) {
			log.Errorf("redis hgetall failed, key: %s, err: %v", redisKey, err)

		}
		return faultRecordTable
	}

	// 类型转换工具函数
	// todo 处理Redis Key的引号
	getStrData := func(key string) string {
		return strings.Trim(recordValue[key], `"`)
	}
	getIntData := func(key string) int {
		val, _ := strconv.Atoi(recordValue[key])
		return val
	}
	getLongData := func(key string) int64 {
		val, _ := strconv.ParseInt(recordValue[key], 10, 64)
		return val
	}

	// ===================== 字段映射 =====================
	faultRecordTable.RecordID = getStrData("recordid")
	faultRecordTable.Status = getIntData("status")
	faultRecordTable.ProtypeMax = getIntData("protypemax")
	faultRecordTable.FeederType = getIntData("feedertype")
	faultRecordTable.LoginTime = getLongData("logintime")
	faultRecordTable.HappenTime = getStrData("happentime")
	faultRecordTable.JudgeTime = getStrData("judgetime")
	faultRecordTable.TripEquipID = getStrData("tripequipid")
	faultRecordTable.TripEquipmentName = getStrData("tripequipname")
	faultRecordTable.Protype = getStrData("protype")
	faultRecordTable.StationID = getStrData("stationid")
	faultRecordTable.StationName = getStrData("stationname")
	faultRecordTable.FeederID = getStrData("feederid")
	faultRecordTable.FeederName = getStrData("feedername")
	faultRecordTable.AreaDescribe = getStrData("areadescribe")
	faultRecordTable.FareMoveArea = getStrData("faremovearea")
	faultRecordTable.IsFormal = getStrData("isformal")
	faultRecordTable.IsAutos = getIntData("isautos")
	faultRecordTable.KeepClose = getIntData("keepclose")
	faultRecordTable.GraphID = getStrData("graphId")
	faultRecordTable.SubregionAreaMrid = getStrData("subregionAreaMrid")
	faultRecordTable.ExpandIsolation = getIntData("expandIsolation")

	return faultRecordTable
}

func GetFaultAreaInfo(ctx context.Context, faultId string, redisClient *redis.Client) (map[string][]*graphapi.SwitchDTO, error) {
	redisKey := constant.FA_AREA_AREAINFO + faultId
	// todo 处理Redis Key的引号
	redisKey = `"` + redisKey + `"`
	areaInfo := make(map[string][]*graphapi.SwitchDTO)

	rawMap, err := redisClient.HGetAll(ctx, redisKey).Result()
	if err != nil {
		log.Errorf("GetFaultAreaInfo failed, faultId: %s, err: %v", faultId, err)
		return areaInfo, nil
	}

	for key, valStr := range rawMap {
		key = UnwrapString(key)
		// 1. 先解析最外层数组 [类型字符串, 真实数据数组]
		var outerArr []json.RawMessage
		if err := json.Unmarshal([]byte(valStr), &outerArr); err != nil {
			log.Errorf("解析外层数组失败 key: %s, err: %v", key, err)
			continue
		}

		var switches []*graphapi.SwitchDTO

		// 必须有两个元素
		if len(outerArr) == 1 {
			if err := json.Unmarshal(outerArr[1], &switches); err != nil {
				log.Errorf("解析SwitchDTO失败 key: %s, err: %v", key, err)
				continue
			}
		} else if len(outerArr) == 2 {
			if err := json.Unmarshal(outerArr[1], &switches); err != nil {
				log.Errorf("解析SwitchDTO失败 key: %s, err: %v", key, err)
				continue
			}
		} else {
			log.Errorf("数据格式非法 key: %s", key)
			continue
		}

		areaInfo[key] = switches
	}

	return areaInfo, nil
}

func SetFaultRecordTable(ctx context.Context, faultId string, fields map[string]interface{}, redisClient *redis.Client) error {
	redisKey := constant.FA_RECORD + faultId
	if err := redisClient.HSet(ctx, redisKey, fields).Err(); err != nil {
		slog.ErrorContext(ctx, "setFaultRecordTable failed",
			slog.String("faultId", faultId),
			slog.Any("fields", fields),
			slog.Any("error", err),
		)
		return err
	}
	return nil
}

func GetFaultBeforeStatus(ctx context.Context, faultId string, redisClient *redis.Client) (map[string]string, error) {
	redisKey := constant.FA_KEEP_BEFORE + faultId
	rawMap, err := redisClient.HGetAll(ctx, redisKey).Result()
	if err != nil {
		slog.ErrorContext(ctx, "t_fa_keep_before：查询 Redis 失败",
			slog.String("key", redisKey),
			slog.Any("error", err))

		return nil, err
	}
	return rawMap, nil
}

// GetNextOperationVersion 查询并返回下一个操作版本号
func GetNextOperationVersion(ctx context.Context, faultId string, processType enums.ProcessTypeEnum, op store.OperationRepository) (int, error) {
	if faultId == "" {
		log.Warn("GetNextOperationVersion: faultId为空")
		return 1, nil
	}

	maxIsolation, err := op.GetMaxOperationVersion(ctx, faultId, processType)
	if err != nil {
		log.Error("获取操作版本号失败", zap.Error(err))
		return 1, err
	}

	// 3. 无数据时返回1
	if maxIsolation == 0 {
		log.Warnf("GetNextOperationVersion: 未查询到版本号，使用默认版本1,faultId:%s", faultId)
		return 1, nil
	}

	// 4. 版本号 +1 返回
	nextVersion := maxIsolation + 1
	log.Info("获取下一个操作版本号成功",
		zap.String("faultId", faultId),
		zap.Int("currentMaxVersion", maxIsolation),
		zap.Int("nextVersion", nextVersion))
	return nextVersion, nil
}

// GetStrFaRecordId 根据时间戳和设备号生成故障记录ID
// 逻辑：yyyyMMddHHmmss + : + dev
func GetStrFaRecordId(lCurTime int64, dev string) string {
	t := time.UnixMilli(lCurTime)

	// 格式化：yyyyMMddHHmmss（
	strDateTime := t.Format("20060102150405")

	// 拼接字符串
	var bufFaultRecordId strings.Builder
	bufFaultRecordId.WriteString(strDateTime)
	bufFaultRecordId.WriteString(":")
	bufFaultRecordId.WriteString(dev)

	result := bufFaultRecordId.String()

	log.Info("生成故障记录ID成功",
		zap.String("curTime", strconv.FormatInt(lCurTime, 10)),
		zap.String("dev", dev),
		zap.String("recordId", result))

	return result
}

// GetFaProTripMrid 获取故障相关设备保护跳闸信号的点表信息（mrid）
func GetFaProTripMrid(ctx context.Context, tripTime int64,
	equipmentMrid string, protectTripTime int, redisClient *redis.Client) (string, error) {
	proTripType := ""

	yxList, err := queryYxDataListById(ctx, redisClient, equipmentMrid)
	if err != nil {
		log.Errorf("查询设备遥信数据失败: %v", err)
		return proTripType, err
	}
	log.Info("设备保护信号信息", zap.Any("yx", yxList))

	// 2. 定义集合
	var proYx []int
	allYx := make(map[string]int)

	// 最大允许时间差（毫秒）
	maxDiffMs := int64(protectTripTime) * 1000

	// 3. 遍历过滤时间窗口内的数据
	for _, item := range yxList {
		proTime := item.LastTime
		timeDiff := proTime - tripTime

		log.Info("信号信息",
			zap.Any("proTime", proTime),
			zap.Any("tripTime", tripTime),
			zap.Any("protectTripTime", protectTripTime))

		// 时间差 <= 设定时间
		if timeDiff <= maxDiffMs {
			proYx = append(proYx, item.Type)
			allYx[item.Mrid] = item.Type
		} else {
			log.Info("时间差超过设置时间", zap.Any("item", item))
		}
	}

	// 4. 空判断
	if len(proYx) == 0 {
		log.Error("未收集到保护信号", zap.Any("保护信号", proYx))
		return proTripType, nil
	}

	// 5. 如果最小值是事故总且数量>1，则移除事故总
	minVal := slices.Min(proYx)
	if minVal == enums.AccidentGeneral.Value() && len(proYx) > 1 {
		// 移除第一个事故总
		for i, v := range proYx {
			if v == enums.AccidentGeneral.Value() {
				proYx = append(proYx[:i], proYx[i+1:]...)
				break
			}
		}
	}
	// 6. 取最小值并转字符串
	if len(proYx) > 0 {
		proTripType = strconv.Itoa(minVal)
	}

	return proTripType, nil
}

func queryYxDataListById(ctx context.Context, rdb *redis.Client, equipmentId string) ([]*api.YxItem, error) {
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
		item, err := getYxData(ctx, rdb, key)
		if err != nil {
			continue
		}
		items = append(items, item)
	}

	return items, nil
}

func scanKeysWithPrefix(ctx context.Context, rdb *redis.Client, prefix string) ([]string, error) {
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

// saveYxData 保存遥信数据到 Redis Hash + 设置180秒过期
func saveYxData(ctx context.Context, rdb *redis.Client, key string, item *api.YxItem) error {
	// 1. 结构体 转 map[string]string (Redis Hash 只接受字符串)
	itemBytes, _ := json.Marshal(item)
	var itemMap map[string]string
	_ = json.Unmarshal(itemBytes, &itemMap)

	// 2. 批量写入 Redis Hash
	err := rdb.HSet(ctx, key, itemMap).Err()
	if err != nil {
		return err
	}

	// 3. 设置过期时间 180s
	err = rdb.Expire(ctx, key, 180*time.Second).Err()
	if err != nil {
		return err
	}

	return nil
}

func getYxData(ctx context.Context, rdb *redis.Client, key string) (*api.YxItem, error) {
	data, err := rdb.Get(ctx, key).Bytes()
	if err != nil {
		return nil, err
	}

	var item api.YxItem
	if err := json.Unmarshal(data, &item); err != nil {
		return nil, err
	}

	return &item, nil
}

// DevYxMap 获取设备遥信保护信号类型映射
// 返回 map[测点mrid]保护类型
func DevYxMap(equipmentId, fcbId string) (map[string]int, error) {
	yfkHttpClient := yfkclient.NewYfkHttpClient()
	result := make(map[string]int)
	if equipmentId != fcbId {
		log.Info("设备ID与FCB ID不一致，查询父设备", zap.String("equipmentId", equipmentId), zap.String("fcbId", fcbId))
		equipment, err := yfkHttpClient.EquipmentService().ListVo(equipmentId)
		if err != nil {
			log.Error("调用配置服务查询设备信息失败", zap.String("equipmentId", equipmentId), zap.Error(err))
			return result, nil
		}
		equipmentId = equipment.ParentMrid
	}

	var yxPageQueryDTO = dataqueryapi.YxPageQueryDTO{
		EquipmentMrids: equipmentId,
	}

	yxList, err := yfkHttpClient.RealtimeDataQueryService().GetDtYxPage(yxPageQueryDTO)
	if err != nil {
		log.Error("调用配置服务查询实时遥信数据失败", zap.String("equipmentId", equipmentId), zap.Error(err))
		return result, nil
	}

	for _, yx := range yxList {
		switch yx.Type {
		case enums.AccidentGeneral.Value():
			result[yx.Mrid] = enums.AccidentGeneral.Value()
		case enums.OverCurrent.Value():
			result[yx.Mrid] = enums.OverCurrent.Value()
		case enums.InstantaneousTrip.Value():
			result[yx.Mrid] = enums.InstantaneousTrip.Value()
		case enums.ZeroSequence.Value():
			result[yx.Mrid] = enums.ZeroSequence.Value()
		case enums.Grounding.Value():
			result[yx.Mrid] = enums.Grounding.Value()
		}
	}
	return result, nil
}

// GetAllDevFaProTripType 获取有保护信号的设备ID
func GetAllDevFaProTripType(ctx context.Context, fcbId string, allDevId []string, rdb *redis.Client) ([]string, error) {
	var protectInfoDevices []string

	// 遍历所有设备ID
	for _, devID := range allDevId {
		var yxList []*api.YxItem

		if devID == fcbId {
			// 是 fcbId，直接查
			yxList, _ = queryYxDataListById(ctx, rdb, devID)
		} else {
			// 不是，获取设备信息 → 取父ID查询
			equipmentInfo, err := yfkclient.NewYfkHttpClient().EquipmentService().ListVo(devID)
			if err != nil {
				log.Error("调用配置服务查询设备信息失败", zap.String("equipmentId", devID), zap.Error(err))
				continue
			}
			yxList, _ = queryYxDataListById(ctx, rdb, equipmentInfo.ParentMrid)
		}

		// 有数据就加入结果
		if len(yxList) > 0 {
			protectInfoDevices = append(protectInfoDevices, devID)
		}
	}

	return protectInfoDevices, nil
}

// JudgeBasisToJsonStr 等价 Java toJsonStr
func JudgeBasisToJsonStr(list []*api.JudgeBasisItemDTO) (string, error) {
	data, err := json.Marshal(list)
	if err != nil {
		return "", err
	}
	return string(data), nil
}

// JsonToJudgeBasisList 等价 Java toJudgeBasisItemDTOList
func JsonToJudgeBasisList(jsonArray string) ([]*api.JudgeBasisItemDTO, error) {
	if jsonArray == "" {
		return nil, nil
	}
	var list []*api.JudgeBasisItemDTO
	err := json.Unmarshal([]byte(jsonArray), &list)
	return list, err
}

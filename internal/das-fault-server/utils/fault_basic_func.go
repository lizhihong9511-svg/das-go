package utils

import (
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"strconv"
	"strings"
	"time"

	"git.utapp.cn/das-go/internal/das-fault-server/api"
	"git.utapp.cn/das-go/internal/das-fault-server/constant"
	"git.utapp.cn/das-go/internal/das-fault-server/enums"
	"git.utapp.cn/das-go/internal/das-fault-server/store"
	graphapi "git.utapp.cn/das-go/internal/das-graph-server/api"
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
		slog.WarnContext(ctx, "GetNextOperationVersion: faultId为空")
		return 1, nil
	}

	maxIsolation, err := op.GetMaxOperationVersion(ctx, faultId, processType)
	if err != nil {
		slog.ErrorContext(ctx, "获取操作版本号失败", slog.Any("error", err))
		return 1, err
	}

	// 3. 无数据时返回1
	if maxIsolation == 0 {
		slog.DebugContext(ctx, "GetNextOperationVersion: 未查询到版本号，使用默认版本1",
			slog.String("faultId", faultId))
		return 1, nil
	}

	// 4. 版本号 +1 返回
	nextVersion := maxIsolation + 1
	slog.DebugContext(ctx, "获取下一个操作版本号成功",
		slog.String("faultId", faultId),
		slog.Int("currentMaxVersion", maxIsolation),
		slog.Int("nextVersion", nextVersion))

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

package utils

import (
	"context"
	"errors"
	"strconv"
	"strings"

	"git.utapp.cn/das-go/internal/das-fault-server/api"
	"github.com/redis/go-redis/v9"
	"go.uber.org/zap"
)

/**
 * @author wangshuo1
 * @time 2026/5/21 16:57
 * @desc
 * @version 1.0
 */

const FA_RECORD = "t_fa_recd:"

// FaultRecordUtils 故障记录工具类
type FaultRecordUtils struct{}

// 全局日志
var logger *zap.Logger

// GetSingleFaultRecordTable 从Redis获取单条故障记录
// 对应 Java static 方法
func GetSingleFaultRecordTable(ctx context.Context, faultId string, redisClient *redis.Client) *api.FaultRecordTable {
	redisKey := FA_RECORD + faultId

	// 初始化返回对象
	faultRecordTable := &api.FaultRecordTable{}

	defer func() {
		if err := recover(); err != nil {
			logger.Error("GetSingleFaultRecordTable panic",
				zap.Any("error", err),
				zap.Stack("stack"))
		}
	}()

	// ===================== 获取数据 =====================
	recordValue, err := redisClient.HGetAll(ctx, redisKey).Result()

	if err != nil {
		if !errors.Is(err, redis.Nil) {
			logger.Error("redis hgetall failed",
				zap.String("key", redisKey),
				zap.Error(err))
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
	faultRecordTable.RecordId = getStrData("recordid")
	faultRecordTable.Status = getIntData("status")
	faultRecordTable.ProtypeMax = getIntData("protypemax")
	faultRecordTable.FeederType = getIntData("feedertype")
	faultRecordTable.LoginTime = getLongData("logintime")
	faultRecordTable.HappenTime = getStrData("happentime")
	faultRecordTable.JudgeTime = getStrData("judgetime")
	faultRecordTable.TripEquipId = getStrData("tripequipid")
	faultRecordTable.TripEquipmentName = getStrData("tripequipname")
	faultRecordTable.Protype = getStrData("protype")
	faultRecordTable.StationId = getStrData("stationid")
	faultRecordTable.StationName = getStrData("stationname")
	faultRecordTable.FeederId = getStrData("feederid")
	faultRecordTable.FeederName = getStrData("feedername")
	faultRecordTable.AreaDescribe = getStrData("areadescribe")
	faultRecordTable.FareMoveArea = getStrData("faremovearea")
	faultRecordTable.IsFormal = getStrData("isformal")
	faultRecordTable.IsAutos = getIntData("isautos")
	faultRecordTable.KeepClose = getIntData("keepclose")
	faultRecordTable.GraphId = getStrData("graphId")
	faultRecordTable.SubregionAreaMrid = getStrData("subregionAreaMrid")
	faultRecordTable.ExpandIsolation = getIntData("expandIsolation")

	return faultRecordTable
}

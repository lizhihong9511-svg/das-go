package acq

import (
	"encoding/json"
	"git.utapp.cn/das-go/internal/das-config-server/api/scada_api"
	"git.utapp.cn/das-go/internal/das-config-server/service/redis_writer"
	"git.utapp.cn/das-go/internal/das-config-server/service/srv_interface"
	"git.utapp.cn/das-go/internal/pkg/datasource"
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/log"
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/redis"
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
	"strconv"
	"time"
)

type baseAcqService struct {
	dasConfigSrv srv_interface.Service
	redisCli     *redis.Redis
	redisCliDB4  *redis.Redis
}

func newBaseAcqService(srv srv_interface.Service) srv_interface.BaseAcqService {
	redisCli, _ := datasource.GetRedisManager().GetClient("DB5")
	redisCliDB4, _ := datasource.GetRedisManager().GetClient("DB4")
	return &baseAcqService{
		dasConfigSrv: srv,
		redisCli:     redisCli,
		redisCliDB4:  redisCliDB4,
	}
}

// TimeOut 设置Redis过期时间
const TimeOut = 12 * 60 * time.Second
const T_SYS_TABLE = "t_sys_table:"

func (b baseAcqService) SetSaveOrUpdateTmpRedis(cx *gin.Context, mrids []string, operation, key, tableName string) {
	if len(mrids) == 0 {
		return
	}
	//version := b.GetVersion(context, tableName)
	//timeTemp := time.Now().UnixMilli()
	//tmpRedis := scada_api.TmpRedisDTO{Type: operation, Version: int64(version), Time: timeTemp}
	//for _, mrid := range mrids {
	//	redisKey := key + mrid
	//	b.redisCli.Client.HSet(context, redisKey, tmpRedis)
	//}
	timeStamp := time.Now().UnixMilli()
	var updateRedisDTOs []*scada_api.UpdateRedisDTO
	var s string
	s = strconv.FormatInt(timeStamp, 10)
	redisKey := key + s
	for _, mrid := range mrids {
		var updateRedisDTO *scada_api.UpdateRedisDTO
		updateRedisDTO = &scada_api.UpdateRedisDTO{
			Mrid: mrid,
			Time: timeStamp,
			Type: operation,
		}
		updateRedisDTOs = append(updateRedisDTOs, updateRedisDTO)
	}
	if len(updateRedisDTOs) > 0 {
		var updateRedisVO scada_api.UpdateRedisVO
		updateRedisVO.Mrids = updateRedisDTOs
		updateJson, _ := json.MarshalIndent(updateRedisVO, "", "  ")
		b.redisCli.Client.Set(cx, redisKey, updateJson, TimeOut)
		//b.AutoIncrementVersion(cx, tableName)
		err := redis_writer.SyncAcqRealTimeRecords(cx, b.dasConfigSrv.AcqStore().GetGORMDB(), b.redisCliDB4, tableName, mrids)
		if err != nil {
			log.Errorf("Failed to sync real time records: %v", err)
		}
	}
}

func (b baseAcqService) SetDelTmpRedis(context *gin.Context, mrids []string, key, tableName string) {
	if len(mrids) == 0 {
		return
	}
	//version := b.GetVersion(context, tableName)
	//timeTemp := time.Now().UnixMilli()
	//tmpRedis := scada_api.TmpRedisDTO{Type: scada_api.DEL.GetOperation(), Version: int64(version), Time: timeTemp}
	//for _, mrid := range mrids {
	//	redisKey := key + mrid
	//	b.redisCli.Client.HSet(context, redisKey, tmpRedis)
	//}
	timeStamp := time.Now().UnixMilli()
	var updateRedisDTOs []*scada_api.UpdateRedisDTO
	var s string
	s = strconv.FormatInt(timeStamp, 10)
	redisKey := key + s
	// 循环写入Redis
	for _, mrid := range mrids {
		var updateRedisDTO *scada_api.UpdateRedisDTO
		updateRedisDTO = &scada_api.UpdateRedisDTO{
			Mrid: mrid,
			Time: timeStamp,
			Type: scada_api.DEL.GetOperation(),
		}
		updateRedisDTOs = append(updateRedisDTOs, updateRedisDTO)
	}
	if len(updateRedisDTOs) > 0 {
		var updateRedisVO scada_api.UpdateRedisVO
		updateRedisVO.Mrids = updateRedisDTOs
		updateJson, _ := json.MarshalIndent(updateRedisVO, "", "  ")
		b.redisCli.Client.Set(context, redisKey, updateJson, TimeOut)
		//b.AutoIncrementVersion(context, tableName)
		err := redis_writer.SyncAcqRealTimeRecords(context, b.dasConfigSrv.AcqStore().GetGORMDB(), b.redisCliDB4, tableName, mrids)
		if err != nil {
			log.Errorf("Failed to sync real time records: %v", err)
		}
	}
}

func (b baseAcqService) SetStringSaveOrUpdateTmpRedis(context *gin.Context, mrid, operation, key, tableName string) {
	if mrid == "" {
		return
	}
	//version := b.GetVersion(context, tableName)
	//timeTemp := time.Now().UnixMilli()
	//tmpRedis := scada_api.TmpRedisDTO{Type: operation, Version: int64(version), Time: timeTemp}
	//redisKey := key + mrid
	//b.redisCli.Client.HSet(context, redisKey, tmpRedis)
	timeStamp := time.Now().UnixMilli()
	var updateRedisDTOs []*scada_api.UpdateRedisDTO
	var s string
	s = strconv.FormatInt(timeStamp, 10)
	redisKey := key + s
	var updateRedisDTO *scada_api.UpdateRedisDTO
	updateRedisDTO = &scada_api.UpdateRedisDTO{
		Mrid: mrid,
		Time: timeStamp,
		Type: operation,
	}
	updateRedisDTOs = append(updateRedisDTOs, updateRedisDTO)
	if len(updateRedisDTOs) > 0 {
		var updateRedisVO scada_api.UpdateRedisVO
		updateRedisVO.Mrids = updateRedisDTOs
		updateJson, _ := json.MarshalIndent(updateRedisVO, "", "  ")
		b.redisCli.Client.Set(context, redisKey, updateJson, TimeOut)
		//b.AutoIncrementVersion(context, tableName)
		err := redis_writer.SyncAcqRealTimeRecords(context, b.dasConfigSrv.AcqStore().GetGORMDB(), b.redisCliDB4, tableName, []string{mrid})
		if err != nil {
			log.Errorf("Failed to sync real time records: %v", err)
		}
	}
}

func (b baseAcqService) SetStringDelTmpRedis(context *gin.Context, mrid, key, tableName string) {
	if mrid == "" {
		return
	}
	//redisKey := key + mrid
	//version := b.GetVersion(context, tableName)
	//timeTemp := time.Now().UnixMilli()
	//tmpRedis := scada_api.TmpRedisDTO{Type: scada_api.DEL.GetOperation(), Version: int64(version), Time: timeTemp}
	//b.redisCli.Client.HSet(context, redisKey, tmpRedis)
	timeStamp := time.Now().UnixMilli()
	var updateRedisDTOs []*scada_api.UpdateRedisDTO
	var s string
	s = strconv.FormatInt(timeStamp, 10)
	redisKey := key + s
	var updateRedisDTO *scada_api.UpdateRedisDTO
	updateRedisDTO = &scada_api.UpdateRedisDTO{
		Mrid: mrid,
		Time: timeStamp,
		Type: scada_api.DEL.GetOperation(),
	}
	updateRedisDTOs = append(updateRedisDTOs, updateRedisDTO)
	if len(updateRedisDTOs) > 0 {
		var updateRedisVO scada_api.UpdateRedisVO
		updateRedisVO.Mrids = updateRedisDTOs
		updateJson, _ := json.MarshalIndent(updateRedisVO, "", "  ")
		b.redisCli.Client.Set(context, redisKey, updateJson, TimeOut)
		//b.AutoIncrementVersion(context, tableName)
		err := redis_writer.SyncAcqRealTimeRecords(context, b.dasConfigSrv.AcqStore().GetGORMDB(), b.redisCliDB4, tableName, []string{mrid})
		if err != nil {
			log.Errorf("Failed to sync real time records: %v", err)
		}
	}
}

func (b baseAcqService) GetVersion(context *gin.Context, tableName string) int32 {
	res, err := b.dasConfigSrv.AcqStore().AcqSysTableRepository().GetById(context, tableName)
	if err != nil {
		return 0
	}
	return *res.Version
}

// AutoIncrementVersion 版本号自动加一
func (b baseAcqService) AutoIncrementVersion(context *gin.Context, tableName string) {
	res := b.dasConfigSrv.AcqStore().GetGORMDB().WithContext(context).Table(tableName).UpdateColumn("version", gorm.Expr("version + 1"))
	key := T_SYS_TABLE + tableName
	// 直接原子性加 1，无需先读后写
	_, err := b.redisCliDB4.Client.HIncrBy(context, key, "version", 1).Result()
	if err != nil {
		log.Errorf("Failed to incr version: %v", err)
		return
	}
	if res.Error != nil {
		return
	} else {
		log.Errorf("AutoIncrementVersion error: %v", res.Error)
	}
}

func (b baseAcqService) Publish(context *gin.Context, tableName string) error {
	return b.dasConfigSrv.AcqStore().AcqSysTableRepository().Publish(context, tableName)
}

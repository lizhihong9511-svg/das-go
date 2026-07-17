package scada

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

type baseScadaService struct {
	srv         srv_interface.Service
	redisCli    *redis.Redis
	redisCliDB0 *redis.Redis
}

func NewBaseScadaService(srv srv_interface.Service) srv_interface.BaseScadaService {
	redisCli, _ := datasource.GetRedisManager().GetClient("DB5")
	redisCliDB0, _ := datasource.GetRedisManager().GetClient("DB0")
	return &baseScadaService{
		srv:         srv,
		redisCli:    redisCli,
		redisCliDB0: redisCliDB0,
	}
}

// TimeOut 设置Redis过期时间
const TimeOut = 12 * 60 * time.Second
const T_SYS_TABLE = "t_sys_table:"

func (b baseScadaService) SetSaveOrUpdateTmpRedis(context *gin.Context, mrids []string, operation, key, tableName string) {
	if len(mrids) == 0 {
		return
	}
	//version := b.GetVersion(tableName)
	//tmpRedisDto := &scada_api.TmpRedisDTO{
	//	Time:    timeStamp,
	//	Version: version,
	//	Type:    operation,
	//}
	// 循环写入Redis
	//redisKey := key + mrid
	//b.redisCli.Client.HSet(context, redisKey, tmpRedisDto)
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
		b.redisCli.Client.Set(context, redisKey, updateJson, TimeOut)
		//b.AutoIncrementVersion(context, tableName)
		err := redis_writer.SyncRealTimeRecords(context, b.srv.Store().GetGORMDB(), b.redisCliDB0, tableName, mrids)
		if err != nil {
			log.Errorf("Failed to sync real time records: %v", err)
		}
	}
}

func (b baseScadaService) SetDelTmpRedis(context *gin.Context, mrids []string, key, tableName string) {
	if len(mrids) == 0 {
		return
	}
	//version := b.GetVersion(tableName)
	//timeStamp := time.Now().UnixMilli()
	//tmpRedisDto := &scada_api.TmpRedisDTO{
	//	Time:    timeStamp,
	//	Version: version,
	//	Type:    scada_api.DEL.GetOperation(),
	//}
	//for _, mrid := range mrids {
	//	redisKey := key + mrid
	//	b.redisCli.Client.HSet(context, redisKey, tmpRedisDto)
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
		err := redis_writer.SyncRealTimeRecords(context, b.srv.Store().GetGORMDB(), b.redisCliDB0, tableName, mrids)
		if err != nil {
			log.Errorf("Failed to sync real time records: %v", err)
		}
	}
}

func (b baseScadaService) SetStringSaveOrUpdateTmpRedis(context *gin.Context, mrid, operation, key, tableName string) {
	if mrid == "" {
		return
	}
	//version := b.GetVersion(tableName)
	//timeStamp := time.Now().UnixMilli()
	//tmpRedisDto := &scada_api.TmpRedisDTO{
	//	Time:    timeStamp,
	//	Version: version,
	//	Type:    operation,
	//}
	//redisKey := key + mrid
	//b.redisCli.Client.HSet(context, redisKey, tmpRedisDto)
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
		err := redis_writer.SyncRealTimeRecords(context, b.srv.Store().GetGORMDB(), b.redisCliDB0, tableName, []string{mrid})
		if err != nil {
			log.Errorf("Failed to sync real time records: %v", err)
		}
	}
}

func (b baseScadaService) SetStringDelTmpRedis(context *gin.Context, mrid, key, tableName string) {
	if mrid == "" {
		return
	}
	//version := b.GetVersion(tableName)
	//timeStamp := time.Now().UnixMilli()
	//tmpRedisDto := &scada_api.TmpRedisDTO{
	//	Time:    timeStamp,
	//	Version: version,
	//	Type:    scada_api.DEL.GetOperation(),
	//}
	//redisKey := key + mrid
	//b.redisCli.Client.HSet(context, redisKey, tmpRedisDto)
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
		err := redis_writer.SyncRealTimeRecords(context, b.srv.Store().GetGORMDB(), b.redisCliDB0, tableName, []string{mrid})
		if err != nil {
			log.Errorf("Failed to sync real time records: %v", err)
		}
	}
}

func (b baseScadaService) SetAlarmTmpRedis(context *gin.Context, mrids []string, operation, key, tableName string) {
	if len(mrids) == 0 {
		return
	}
	//version := b.GetVersion(tableName)
	//timeStamp := time.Now().UnixMilli()
	//tmpRedisDto := &scada_api.TmpRedisDTO{
	//	Time:    timeStamp,
	//	Version: version,
	//	Type:    operation,
	//}
	//for _, mrid := range mrids {
	//	redisKey := key + mrid
	//	b.redisCli.Client.HSet(context, redisKey, tmpRedisDto)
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
			Type: operation,
		}
		updateRedisDTOs = append(updateRedisDTOs, updateRedisDTO)
	}
	if len(updateRedisDTOs) > 0 {
		var updateRedisVO scada_api.UpdateRedisVO
		updateRedisVO.Mrids = updateRedisDTOs
		updateJson, _ := json.MarshalIndent(updateRedisVO, "", "  ")
		b.redisCli.Client.Set(context, redisKey, updateJson, TimeOut)
		//b.AutoIncrementVersion(context, tableName)
		err := redis_writer.SyncRealTimeRecords(context, b.srv.Store().GetGORMDB(), b.redisCliDB0, tableName, mrids)
		if err != nil {
			log.Errorf("Failed to sync real time records: %v", err)
		}
	}
}

func (b baseScadaService) Publish(tableName string) {
	_, err := b.srv.Store().SysTableRepository().Publish(tableName)
	if err != nil {
		return
	}
}

func (b baseScadaService) GetVersion(tableName string) int64 {
	version, err := b.srv.Store().SysTableRepository().GetById(tableName)
	if err != nil {
		return 0
	}
	return version.Version
}

// AutoIncrementVersion 版本号自动加一
func (b baseScadaService) AutoIncrementVersion(context *gin.Context, tableName string) {
	res := b.srv.Store().GetGORMDB().WithContext(context).Table(tableName).UpdateColumn("version", gorm.Expr("version + 1"))
	key := T_SYS_TABLE + tableName
	// 直接原子性加 1，无需先读后写
	_, err := b.redisCliDB0.Client.HIncrBy(context, key, "version", 1).Result()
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

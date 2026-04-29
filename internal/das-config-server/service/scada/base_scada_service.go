package scada

import (
	"git.utapp.cn/das-go/internal/das-config-server/api/scada_api"
	"git.utapp.cn/das-go/internal/das-config-server/service/srv_interface"
	"git.utapp.cn/das-go/internal/pkg/datasource"
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/redis"
	"github.com/gin-gonic/gin"
	"time"
)

type baseScadaService struct {
	srv      srv_interface.Service
	redisCli *redis.Redis
}

func NewBaseScadaService(srv srv_interface.Service) srv_interface.BaseScadaService {
	redisCli, _ := datasource.GetRedisManager().GetClient("DB4")
	return &baseScadaService{
		srv:      srv,
		redisCli: redisCli,
	}
}

func (b baseScadaService) SetSaveOrUpdateTmpRedis(context *gin.Context, mrids []string, operation, key, tableName string) {
	if len(mrids) == 0 {
		return
	}
	version := b.GetVersion(tableName)
	timeStamp := time.Now().UnixMilli()
	tmpRedisDto := &scada_api.TmpRedisDTO{
		Time:    timeStamp,
		Version: version,
		Type:    operation,
	}
	// 循环写入Redis
	for _, mrid := range mrids {
		redisKey := key + mrid
		b.redisCli.Client.HSet(context, redisKey, tmpRedisDto)
	}
}

func (b baseScadaService) SetDelTmpRedis(context *gin.Context, mrids []string, key, tableName string) {
	if len(mrids) == 0 {
		return
	}
	version := b.GetVersion(tableName)
	timeStamp := time.Now().UnixMilli()
	tmpRedisDto := &scada_api.TmpRedisDTO{
		Time:    timeStamp,
		Version: version,
		Type:    scada_api.DEL.GetOperation(),
	}
	for _, mrid := range mrids {
		redisKey := key + mrid
		b.redisCli.Client.HSet(context, redisKey, tmpRedisDto)
	}
}

func (b baseScadaService) SetStringSaveOrUpdateTmpRedis(context *gin.Context, mrid, operation, key, tableName string) {
	if operation == "" {
		return
	}
	version := b.GetVersion(tableName)
	timeStamp := time.Now().UnixMilli()
	tmpRedisDto := &scada_api.TmpRedisDTO{
		Time:    timeStamp,
		Version: version,
		Type:    operation,
	}
	redisKey := key + mrid
	b.redisCli.Client.HSet(context, redisKey, tmpRedisDto)
}

func (b baseScadaService) SetStringDelTmpRedis(context *gin.Context, mrid, key, tableName string) {
	if mrid == "" {
		return
	}
	version := b.GetVersion(tableName)
	timeStamp := time.Now().UnixMilli()
	tmpRedisDto := &scada_api.TmpRedisDTO{
		Time:    timeStamp,
		Version: version,
		Type:    scada_api.DEL.GetOperation(),
	}
	redisKey := key + mrid
	b.redisCli.Client.HSet(context, redisKey, tmpRedisDto)
}

func (b baseScadaService) SetAlarmTmpRedis(context *gin.Context, mrids []string, operation, key, tableName string) {
	if len(mrids) == 0 {
		return
	}
	version := b.GetVersion(tableName)
	timeStamp := time.Now().UnixMilli()
	tmpRedisDto := &scada_api.TmpRedisDTO{
		Time:    timeStamp,
		Version: version,
		Type:    operation,
	}
	for _, mrid := range mrids {
		redisKey := key + mrid
		b.redisCli.Client.HSet(context, redisKey, tmpRedisDto)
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

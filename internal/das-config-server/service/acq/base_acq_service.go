package acq

import (
	"git.utapp.cn/das-go/internal/das-config-server/api/scada_api"
	"git.utapp.cn/das-go/internal/das-config-server/service/srv_interface"
	"git.utapp.cn/das-go/internal/pkg/datasource"
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/redis"
	"github.com/gin-gonic/gin"
	"time"
)

type baseAcqService struct {
	dasConfigSrv srv_interface.Service
	redisCli     *redis.Redis
}

func newBaseAcqService(srv srv_interface.Service) srv_interface.BaseAcqService {
	redisCli, _ := datasource.GetRedisManager().GetClient("DB5")
	return &baseAcqService{
		dasConfigSrv: srv,
		redisCli:     redisCli,
	}
}
func (b baseAcqService) SetSaveOrUpdateTmpRedis(context *gin.Context, mrids []string, operation, key, tableName string) {
	if len(mrids) == 0 {
		return
	}
	version := b.GetVersion(context, tableName)
	timeTemp := time.Now().UnixMilli()
	tmpRedis := scada_api.TmpRedisDTO{Type: operation, Version: int64(version), Time: timeTemp}
	for _, mrid := range mrids {
		redisKey := key + mrid
		b.redisCli.Client.HSet(context, redisKey, tmpRedis)
	}

}

func (b baseAcqService) SetDelTmpRedis(context *gin.Context, mrids []string, key, tableName string) {
	if len(mrids) == 0 {
		return
	}
	version := b.GetVersion(context, tableName)
	timeTemp := time.Now().UnixMilli()
	tmpRedis := scada_api.TmpRedisDTO{Type: scada_api.DEL.GetOperation(), Version: int64(version), Time: timeTemp}
	for _, mrid := range mrids {
		redisKey := key + mrid
		b.redisCli.Client.HSet(context, redisKey, tmpRedis)
	}
}

func (b baseAcqService) SetStringSaveOrUpdateTmpRedis(context *gin.Context, mrid, operation, key, tableName string) {
	if mrid == "" {
		return
	}
	version := b.GetVersion(context, tableName)
	timeTemp := time.Now().UnixMilli()
	tmpRedis := scada_api.TmpRedisDTO{Type: operation, Version: int64(version), Time: timeTemp}
	redisKey := key + mrid
	b.redisCli.Client.HSet(context, redisKey, tmpRedis)
}

func (b baseAcqService) SetStringDelTmpRedis(context *gin.Context, mrid, key, tableName string) {
	if mrid == "" {
		return
	}
	redisKey := key + mrid
	version := b.GetVersion(context, tableName)
	timeTemp := time.Now().UnixMilli()
	tmpRedis := scada_api.TmpRedisDTO{Type: scada_api.DEL.GetOperation(), Version: int64(version), Time: timeTemp}
	b.redisCli.Client.HSet(context, redisKey, tmpRedis)
}

func (b baseAcqService) GetVersion(context *gin.Context, tableName string) int32 {
	res, err := b.dasConfigSrv.AcqStore().AcqSysTableRepository().GetById(context, tableName)
	if err != nil {
		return 0
	}
	return *res.Version
}

func (b baseAcqService) Publish(context *gin.Context, tableName string) error {
	return b.dasConfigSrv.AcqStore().AcqSysTableRepository().Publish(context, tableName)
}

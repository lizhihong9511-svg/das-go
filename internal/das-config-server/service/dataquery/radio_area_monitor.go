package dataquery

import (
	"context"
	"git.utapp.cn/das-go/internal/das-config-server/api/dataquery_api"
	"git.utapp.cn/das-go/internal/das-config-server/service/srv_interface"
	"git.utapp.cn/das-go/internal/pkg/datasource"
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/redis"
)

type radioAreaMonitorService struct {
	dasConfigSrv srv_interface.Service
	dataQuerySrv srv_interface.DataQueryService
	redisCli     *redis.Redis
}

func (r radioAreaMonitorService) GetHistoryBreakerList(ctx context.Context, beginTime, endTime, mrid string) ([]*dataquery_api.HistoryRecordVo, error) {
	//TODO implement me
	panic("implement me")
}

func (r radioAreaMonitorService) GetRadioResource(ctx context.Context, mrid string) (*dataquery_api.RadioResourceVO, error) {
	//TODO implement me
	panic("implement me")
}

func (r radioAreaMonitorService) GetRadioUserList(ctx context.Context, userIds []string) ([]*dataquery_api.RadioAreaUserVO, error) {
	//TODO implement me
	panic("implement me")
}

func (r radioAreaMonitorService) GetHistoryUserList(ctx context.Context, beginTime, endTime, mrid string) ([]*dataquery_api.HistoryRecordVo, error) {
	//TODO implement me
	panic("implement me")
}

func NewRadioAreaMonitorService(srv srv_interface.Service) srv_interface.RadioAreaMonitorService {
	redisCli, _ := datasource.GetRedisManager().GetClient("DB0")
	return &radioAreaMonitorService{
		dasConfigSrv: srv,
		dataQuerySrv: srv.DataQueryService(),
		redisCli:     redisCli,
	}
}

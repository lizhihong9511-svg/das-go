package yfkclient

import (
	"git.utapp.cn/das-go/internal/das-config-server/api/dataquery_api"
	"git.utapp.cn/das-go/internal/pkg/httpclient"
)

/**
 * @author wangshuo1
 * @time 2026/6/5 10:10
 * @desc
 * @version 1.0
 */

type realtimeDataQuery struct {
	*baseClient
	addr string
}

func newRealtimeDataQuery(c *baseClient) httpclient.RealtimeDataQueryService {
	return &realtimeDataQuery{
		baseClient: c,
		addr:       c.addr + "/common/dataquery/realtime",
	}
}

func (r realtimeDataQuery) GetDtYxPage(dto dataquery_api.YxPageQueryDTO) ([]*dataquery_api.YxPageVo, error) {
	//TODO implement me
	panic("implement me")
}

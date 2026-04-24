package dataquery

import (
	"context"
	"encoding/json"
	"git.utapp.cn/das-go/internal/das-config-server/api/dataquery_api"
	"git.utapp.cn/das-go/internal/das-config-server/service/srv_interface"
	"git.utapp.cn/das-go/internal/das-config-server/utils"
	"git.utapp.cn/das-go/internal/pkg/code"
	"git.utapp.cn/das-go/internal/pkg/datasource"
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/errors"
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/redis"
	"strings"
)

type realtimeDataQueryService struct {
	dataQuerySrv srv_interface.DataQueryService
	redisCli     *redis.Redis
}

func newRealTimDataQueryService(srv srv_interface.DataQueryService) srv_interface.RealtimeDataQueryService {
	redisCli, _ := datasource.GetRedisManager().GetClient("realtime")
	return &realtimeDataQueryService{
		dataQuerySrv: srv,
		redisCli:     redisCli,
	}
}
func (r *realtimeDataQueryService) GetRealTimeData(ctx context.Context, typeParam string, mridList string) (interface{}, error) {
	redisPrefixKey := getRedisPrefixKeyByType(typeParam)
	if redisPrefixKey == "" {
		return nil, errors.WithCode(code.ErrBusinessCode, "%s", "非法类型参数")
	}
	redisKeys := make([]string, 0)
	mRIDs := strings.Split(mridList, ",")
	for _, mRID := range mRIDs {
		redisKeys = append(redisKeys, redisPrefixKey+mRID)
	}
	dataMap, err := utils.HPipGetData2Map(ctx, r.redisCli.Client, redisKeys)
	if err != nil {
		return nil, err
	}
	// 将数据转换为RealTimeData结构
	realTimeDataList := make([]interface{}, 0, len(dataMap))
	for _, value := range dataMap {
		if value == nil {
			continue
		}
		// 将map转换为JSON再转回对象（对应Java的JSON.toJSONString和parseObject）
		jsonBytes, err := json.Marshal(value)
		if err != nil {
			continue
		}

		var dataObj interface{}
		if err := json.Unmarshal(jsonBytes, &dataObj); err != nil {
			continue
		}

		realTimeDataList = append(realTimeDataList, dataObj)
	}

	// 构建响应
	realTimeData := &dataquery_api.RealTimeData{
		// 删除后缀:
		Code: strings.TrimSuffix(redisPrefixKey, ":"),

		Total: len(realTimeDataList),
		Data:  realTimeDataList,
	}

	return realTimeData, nil
}

func (r *realtimeDataQueryService) GetStatisticsData(ctx context.Context, stationMrid string, feederMrid string, radioAreaMrid string) (*dataquery_api.StatisticsDataVO, error) {
	//TODO implement me
	panic("implement me")
}

func (r *realtimeDataQueryService) GetStatisticDataPlus(ctx context.Context, subregionMrid string, stationMrid string, feederMrid string, radioAreaMrid string) (*dataquery_api.StatisticsDataVO, error) {
	//TODO implement me
	panic("implement me")
}

func (r *realtimeDataQueryService) GetRangeData(ctx context.Context, stationMrid string, feederMrid string, radioAreaMrid string) (*dataquery_api.RangeDataVO, error) {
	//TODO implement me
	panic("implement me")
}

func (r *realtimeDataQueryService) GetRangeDataList(ctx context.Context, radioAreaMrids []string) ([]*dataquery_api.RangeDataVO, error) {
	//TODO implement me
	panic("implement me")
}

func (r *realtimeDataQueryService) GetRadioAreaByType(ctx context.Context, dto *dataquery_api.RadioAreaDTO) ([]*dataquery_api.RadioAreaAndTransformerVO, error) {
	//TODO implement me
	panic("implement me")
}

func (r *realtimeDataQueryService) GetRangeDataFromRedis(ctx context.Context, stationMrid string, feederMrid string, radioAreaMrid string) (*dataquery_api.RangeDataVO, error) {
	//TODO implement me
	panic("implement me")
}

func NewRealtimeDataQueryService() srv_interface.RealtimeDataQueryService {
	return &realtimeDataQueryService{}
}

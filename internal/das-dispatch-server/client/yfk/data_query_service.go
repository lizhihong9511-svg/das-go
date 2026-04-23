package yfk

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"

	"git.utapp.cn/das-go/internal/das-dispatch-server/api"
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/errors"
)

// dataQueryService 数据查询服务实现
type dataQueryService struct {
	httpClient *http.Client
	addr       string
}

// ListHistoryYc 查询历史遥测数据
func (s *dataQueryService) ListHistoryYc(terminalIds []string, propertyName string, startTime, endTime string) ([]*api.HistoryYcVo, error) {
	mridList := make([]string, 0, len(terminalIds))
	for _, terminalId := range terminalIds {
		mridList = append(mridList, terminalId+":"+propertyName)
	}

	reqBody := map[string]interface{}{
		"mridList":  mridList,
		"beginTime": startTime,
		"endTime":   endTime,
	}

	jsonData, err := json.Marshal(reqBody)
	if err != nil {
		return nil, errors.WithStack(err)
	}

	fullURL := fmt.Sprintf("%s/common/dataquery/history/listHisYcByCondition", s.addr)
	req, err := http.NewRequest("POST", fullURL, bytes.NewBuffer(jsonData))
	if err != nil {
		return nil, errors.WithStack(err)
	}
	req.Header.Set("Content-Type", "application/json")

	data, err := executeRequest[[]*api.HistoryYcVo](s.httpClient, req)
	if err != nil {
		return nil, errors.WithStack(err)
	}
	return data, nil
}

// GetRangeData 获取调节范围数据
func (s *dataQueryService) GetRangeData(tenantId, lineId, courtsId string) (*api.RangeDataVO, error) {
	params := url.Values{}
	params.Set("tenantId", tenantId)
	params.Set("lineId", lineId)
	params.Set("courtsId", courtsId)

	fullURL := fmt.Sprintf("%s/common/dataquery/realtime/getRangeData?%s", s.addr, params.Encode())
	req, err := http.NewRequest("GET", fullURL, nil)
	if err != nil {
		return nil, errors.WithStack(err)
	}

	data, err := executeRequest[*api.RangeDataVO](s.httpClient, req)
	if err != nil {
		return nil, errors.WithStack(err)
	}
	return data, nil
}

// GetVoltageOverTime 获取电压合格率
func (s *dataQueryService) GetVoltageOverTime(tokenId, deviceId string) (*float32, error) {
	deviceId = deviceId + ":PhVPassDay_phsA"
	value, err := s.GetDtYc(deviceId)
	if err != nil {
		return nil, err
	}
	return &value, nil
}

// GetDtYc 查询实时遥测数据
func (s *dataQueryService) GetDtYc(deviceId string) (float32, error) {
	params := url.Values{}
	if deviceId != "" {
		params.Set("keyword", deviceId)
	}

	fullURL := fmt.Sprintf("%s/common/dataquery/realtime/getDtYc?%s", s.addr, params.Encode())
	req, err := http.NewRequest("GET", fullURL, nil)
	if err != nil {
		return 0, errors.WithStack(err)
	}
	req.Header.Set("Content-Type", "application/json")

	data, err := executeRequest[[]api.YcPageVo](s.httpClient, req)
	if err != nil {
		return 0, errors.WithStack(err)
	}

	if len(data) > 0 && data[0].DtValue != "" {
		var value float64
		if _, err := fmt.Sscanf(data[0].DtValue, "%f", &value); err == nil {
			return float32(value), nil
		}
	}

	return 0, nil
}

// GetPowerById 根据ID获取功率信息
func (s *dataQueryService) GetPowerById(tokenId, stationMrid, feederMrid, radioAreaMrid string) (*api.PowerInfo, error) {
	// 构造请求参数
	params := url.Values{}
	params.Set("stationMrid", stationMrid)
	params.Set("feederMrid", feederMrid)
	params.Set("radioAreaMrid", radioAreaMrid)

	fullURL := fmt.Sprintf("%s/common/realtime/getStatisticData?%s", s.addr, params.Encode())
	req, err := http.NewRequest("GET", fullURL, nil)
	if err != nil {
		return nil, errors.WithStack(err)
	}

	// 解析响应为StatisticsDataVO
	data, err := executeRequest[*api.StatisticsDataVO](s.httpClient, req)
	if err != nil {
		return nil, errors.WithStack(err)
	}

	if data == nil {
		return &api.PowerInfo{}, nil
	}

	return &api.PowerInfo{
		TransformerPac:  &data.TransformerPac,
		StoragePac:      &data.StoragePac,
		PhotovoltaicPac: &data.PhotovoltaicPac,
		LoadPac:         &data.LoadPac,
	}, nil
}

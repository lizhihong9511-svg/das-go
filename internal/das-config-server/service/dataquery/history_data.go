package dataquery

import (
	"context"
	"fmt"
	"strconv"
	"strings"

	"git.utapp.cn/das-go/internal/das-config-server/api/dataquery_api"
	"git.utapp.cn/das-go/internal/das-config-server/service/srv_interface"
	historystore "git.utapp.cn/das-go/internal/das-config-server/store/history"
	"git.utapp.cn/das-go/internal/das-config-server/utils"
	"git.utapp.cn/das-go/internal/pkg/dbutil"
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/log"
	"github.com/gin-gonic/gin"
)

type historyService struct {
	dasConfigSrv srv_interface.Service
	historyStore historystore.Store
}

func (h *historyService) GetHisotryYcLine(c *gin.Context, count int64, mrid, beginTime, endTime string) ([]*dataquery_api.GwMetaHistoryRecord, error) {
	mrid = strings.TrimSpace(mrid)
	beginTime = strings.TrimSpace(beginTime)
	endTime = strings.TrimSpace(endTime)
	if count < 3 || count > 2000 {
		return nil, fmt.Errorf("最大点数量必须在3到2000之间")
	}
	if beginTime == "" || endTime == "" {
		return nil, fmt.Errorf("开始时间和结束时间不能为空")
	}
	beginTime += " 00:00:00"
	endTime += " 00:00:00"
	if utils.DateToDayTimestamp(beginTime) >= utils.DateToDayTimestamp(endTime) {
		return nil, fmt.Errorf("开始时间不能大于或等于结束时间")
	}
	historyData, err := h.GetHistoryRecordVoList(c, []string{mrid}, beginTime, endTime)
	if err != nil {
		return nil, err
	}
	if len(historyData) == 0 {
		return []*dataquery_api.GwMetaHistoryRecord{}, nil
	}
	result := make([]*dataquery_api.GwMetaHistoryRecord, 0, len(historyData[0].Data))
	for _, record := range historyData[0].Data {
		result = append(result, &dataquery_api.GwMetaHistoryRecord{
			Mrid: record.Mrid, Time: record.Time, TimeStr: record.TimeStr, Value: record.Value,
		})
	}
	return sampleHistoryLine(result, int(count)), nil
}

func sampleHistoryLine(records []*dataquery_api.GwMetaHistoryRecord, maxCount int) []*dataquery_api.GwMetaHistoryRecord {
	if maxCount <= 0 || len(records) <= maxCount {
		return records
	}
	result := make([]*dataquery_api.GwMetaHistoryRecord, maxCount)
	last := len(records) - 1
	for i := 0; i < maxCount; i++ {
		result[i] = records[i*last/(maxCount-1)]
	}
	return result
}

func (h *historyService) GetYxStatisticData(c *gin.Context, ids, cycle, beginTime, endTime string) (*dataquery_api.QueryRespThrift, error) {
	if beginTime == "" || endTime == "" {
		return nil, fmt.Errorf("开始时间和结束时间不能为空")
	}
	beginTime += " 00:00:00"
	endTime += " 23:59:59"
	start := utils.DateToDayTimestamp(beginTime)
	end := utils.DateToDayTimestamp(endTime)
	if start >= end {
		return nil, fmt.Errorf("开始时间不能大于或等于结束时间")
	}
	if ids == "" {
		return nil, fmt.Errorf("ID不能为空")
	}
	idsArray := strings.Split(ids, ",")
	var data []dataquery_api.StatisticsDigitalVO
	db := h.dasConfigSrv.Store().GetGORMDB().WithContext(c)
	// date 是 SQL 关键字，必须按方言加引号，否则 MySQL 会把它当成字符串常量 'date'。
	dateCol := dbutil.Quote(db, "date")
	query := db.
		Table("t_statistics_digital_day").
		Where(dateCol+" BETWEEN ? AND ?", start, end).
		Where("mrid IN ?", idsArray).
		Limit(10000).
		Order(dateCol + " ASC")
	if err := query.Find(&data).Error; err != nil {
		return nil, err
	}
	return &dataquery_api.QueryRespThrift{
		BeginTime: beginTime, EndTime: endTime, Reason: "success", Result: 1,
		Data: data, Total: int64(len(data)),
	}, nil
}

func (h *historyService) GetHistoryRecordVoList(ctx context.Context, mridList []string, beginTime, endTime string) ([]*dataquery_api.HistoryRecordVo, error) {
	if h.historyStore == nil {
		return nil, fmt.Errorf("history store未初始化")
	}
	mridList = normalizeHistoryMRIDs(mridList)
	if len(mridList) == 0 {
		return nil, fmt.Errorf("mridList不能为空")
	}
	beginTime = strings.TrimSpace(beginTime)
	endTime = strings.TrimSpace(endTime)
	start := utils.DateToDayTimestamp(beginTime)
	end := utils.DateToDayTimestamp(endTime)
	if start <= 0 || end <= 0 || start >= end {
		return nil, fmt.Errorf("历史查询时间范围无效")
	}
	records, err := h.historyStore.QueryRecords(ctx, mridList, start, end)
	if err != nil {
		return nil, err
	}
	grouped := make(map[string][]*dataquery_api.HistoryRecordData)
	for _, record := range records {
		value := float64(0)
		if record.Value != nil {
			value = *record.Value
		}
		data := &dataquery_api.HistoryRecordData{
			Mrid: record.No, Time: record.ReportTime, TimeStr: utils.DateFormatTimestamp(record.ReportTime), Value: value,
		}
		grouped[record.No] = append(grouped[record.No], data)
	}
	result := make([]*dataquery_api.HistoryRecordVo, 0, len(grouped))
	for _, mrid := range mridList {
		if data := grouped[mrid]; len(data) > 0 {
			result = append(result, &dataquery_api.HistoryRecordVo{Mrid: mrid, Total: len(data), Data: data})
		}
	}
	return result, nil
}

func (h *historyService) GetHistoryDataByCondition(ctx context.Context, mridList []string, start, end int64) ([]*dataquery_api.HistoryRecord, error) {
	if h.historyStore == nil {
		return nil, fmt.Errorf("history store未初始化")
	}
	mridList = normalizeHistoryMRIDs(mridList)
	if len(mridList) == 0 {
		return nil, fmt.Errorf("mridList不能为空")
	}
	if start <= 0 || end <= 0 || start > end {
		return nil, fmt.Errorf("历史查询时间范围无效")
	}
	records, err := h.historyStore.QueryRecords(ctx, mridList, start, end)
	if err != nil {
		return nil, err
	}
	result := make([]*dataquery_api.HistoryRecord, 0, len(records))
	for _, record := range records {
		value := float64(0)
		if record.Value != nil {
			value = *record.Value
		}
		result = append(result, &dataquery_api.HistoryRecord{
			RecordId: strconv.FormatInt(record.RecordID, 10), NO: record.No,
			Station: record.Station, Prop: record.Prop, ReportTime: record.ReportTime, Value: value,
		})
	}
	return result, nil
}

func (h *historyService) GetNoListByTime(ctx context.Context, startTime, endTime, prop string) ([]string, error) {
	if h.historyStore == nil {
		return nil, fmt.Errorf("history store未初始化")
	}
	start := utils.DateToDayTimestamp(strings.TrimSpace(startTime))
	end := utils.DateToDayTimestamp(strings.TrimSpace(endTime))
	if start <= 0 || end <= 0 || start >= end {
		return nil, fmt.Errorf("历史查询时间范围无效")
	}
	return h.historyStore.QueryDistinctNos(ctx, start, end, strings.TrimSpace(prop))
}

func normalizeHistoryMRIDs(mrids []string) []string {
	result := make([]string, 0, len(mrids))
	for _, mrid := range mrids {
		if mrid = strings.TrimSpace(mrid); mrid != "" {
			result = append(result, mrid)
		}
	}
	return result
}

func NewHistoryService(dasConfigSrv srv_interface.Service) srv_interface.HistoryService {
	store := historystore.Default()
	if store == nil {
		log.Error("创建HistoryService时history store尚未初始化")
	}
	return &historyService{dasConfigSrv: dasConfigSrv, historyStore: store}
}

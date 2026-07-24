package dataquery

import (
	"context"
	"git.utapp.cn/das-go/internal/das-config-server/api/dataquery_api"
	"git.utapp.cn/das-go/internal/das-config-server/service/srv_interface"
	"git.utapp.cn/das-go/internal/das-config-server/store/constant_cache"
	"git.utapp.cn/das-go/internal/das-config-server/utils"
	"git.utapp.cn/das-go/internal/pkg/datasource"
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/log"
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
	"strings"
)

type historyService struct {
	dasConfigSrv srv_interface.Service
	db           *gorm.DB
}

func (h *historyService) GetHisotryYcLine(c *gin.Context, count int64, mrid string, beginTime string, endTime string) ([]*dataquery_api.GwMetaHistoryRecord, error) {
	if count < 3 {
		log.Errorf("最大点数量不能小于3！")
		return nil, nil
	}
	if count > 2000 {
		log.Errorf("最大点数量不能大于2000！")
		return nil, nil
	}
	if beginTime == "" || endTime == "" {
		log.Errorf("开始时间和结束时间不能为空！")
		return nil, nil
	}
	beginTime = beginTime + " 00:00:00"
	endTime = endTime + " 00:00:00"
	// 3. 时间转换为时间戳
	startOfDayTimestamp := utils.DateToDayTimestamp(beginTime)
	endOfDayTimestamp := utils.DateToDayTimestamp(endTime)
	if startOfDayTimestamp >= endOfDayTimestamp {
		log.Errorf("开始时间不能大于结束时间！")
		return nil, nil
	}
	historyData, _ := h.GetHistoryRecordVoList(c, []string{mrid}, beginTime, endTime)
	var historyDataList []*dataquery_api.GwMetaHistoryRecord
	for _, v := range historyData[0].Data {
		dataGw := &dataquery_api.GwMetaHistoryRecord{
			Mrid:    v.Mrid,
			Time:    v.Time,
			TimeStr: v.TimeStr,
			Value:   v.Value,
		}
		historyDataList = append(historyDataList, dataGw)
	}
	return historyDataList, nil
}

func (h *historyService) GetYxStatisticData(c *gin.Context, ids string, cycle string, beginTime string, endTime string) (*dataquery_api.QueryRespThrift, error) {
	if beginTime == "" || endTime == "" {
		log.Errorf("开始时间和结束时间不能为空！")
		return nil, nil
	}
	beginTime = beginTime + " 00:00:00"
	endTime = endTime + " 23:59:59"
	// 3. 时间转换为时间戳
	startOfDayTimestamp := utils.DateToDayTimestamp(beginTime)
	endOfDayTimestamp := utils.DateToDayTimestamp(endTime)

	if startOfDayTimestamp >= endOfDayTimestamp {
		log.Errorf("开始时间不能大于结束时间！")
		return nil, nil
	}
	if ids == "" {
		log.Errorf("ID不能为空！")
		return nil, nil
	}
	idsArray := strings.Split(ids, ",")
	var statisticsDigitalDayVO []dataquery_api.StatisticsDigitalVO
	query := h.dasConfigSrv.Store().GetGORMDB().WithContext(c).Table("t_statistics_digital_day")

	// 添加时间范围条件
	query = query.Where("\"date\" BETWEEN ? AND ?", startOfDayTimestamp, endOfDayTimestamp)

	// 添加MRID列表条件
	if len(idsArray) > 0 {
		query = query.Where("mrid IN ?", idsArray)
	}
	query.Limit(10000)
	query.Order("date Asc")
	query.Find(&statisticsDigitalDayVO)
	var queryResp *dataquery_api.QueryRespThrift
	queryResp.BeginTime = beginTime
	queryResp.EndTime = endTime
	queryResp.Reason = "success"
	queryResp.Result = 1
	queryResp.Data = statisticsDigitalDayVO
	queryResp.Total = int64(len(statisticsDigitalDayVO))
	return queryResp, nil
}

// GetHistoryRecordVoList 获取历史数据记录列表
// 参数 mridList: MRID列表
// 参数 beginTime: 开始时间
// 参数 endTime: 结束时间
// 返回: 按mrid分组的历史数据VO列表
func (h *historyService) GetHistoryRecordVoList(ctx context.Context, mridList []string, beginTime, endTime string) ([]*dataquery_api.HistoryRecordVo, error) {
	// 1. 提取日期
	beginDay := utils.DateToDay(beginTime)
	endDay := utils.DateToDay(endTime)

	if beginDay == "" || endDay == "" {
		log.Errorf("开始时间和结束时间不能为空！")
		return []*dataquery_api.HistoryRecordVo{}, nil
	}

	// 2. 获取历史数据表缓存
	tableNameList := constant_cache.GetHistoryTableCache().GetTables()
	if len(tableNameList) == 0 {
		log.Errorf("历史数据表缓存为空，请检查配置！")
		return []*dataquery_api.HistoryRecordVo{}, nil
	}

	// 3. 时间转换为时间戳
	startOfDayTimestamp := utils.DateToDayTimestamp(beginTime)
	endOfDayTimestamp := utils.DateToDayTimestamp(endTime)

	if startOfDayTimestamp >= endOfDayTimestamp {
		log.Errorf("开始时间不能大于结束时间！")
		return []*dataquery_api.HistoryRecordVo{}, nil
	}

	// 4. 查找起始和结束日期对应的表日期
	rightDate := h.getRightDate(tableNameList, beginDay, 0)
	rightDateAfter := h.getRightDate(tableNameList, endDay, 0)

	// 检查是否超过了表格数量
	if rightDate == "" || rightDateAfter == "" {
		log.Errorf("数据库分表已经不足，请及时补充！日期范围：%s-%s", beginDay, endDay)
		return []*dataquery_api.HistoryRecordVo{}, nil
	}

	// 5. 循环查询每个分表的数据
	historyRecordDataList := make([]dataquery_api.HistoryRecordData, 0)

	for {
		// 查询当前日期的数据
		tableName := "record_" + rightDate
		historyRecordDataListTemp, err := h.getHistoryRecordDataList(ctx, tableName, mridList, startOfDayTimestamp, endOfDayTimestamp)
		if err != nil {
			log.Errorf("查询历史数据表%s失败: %v", tableName, err)
			// 继续查询下一个表
		}

		// 如果查询结果不为空，添加到结果列表
		if len(historyRecordDataListTemp) > 0 {
			historyRecordDataList = append(historyRecordDataList, historyRecordDataListTemp...)
		}

		// 如果当前日期等于结束日期，退出循环
		if rightDate == rightDateAfter {
			break
		}

		// 计算下一个表日期（加3天）
		rightDate = utils.AddDaysToDate(rightDate, 3)
	}

	if len(historyRecordDataList) == 0 {
		log.Warnf("未查询到历史数据！,点信息为：%v", mridList)
		return []*dataquery_api.HistoryRecordVo{}, nil
	}

	// 6. 按mrid分组
	mapByMrid := make(map[string][]*dataquery_api.HistoryRecordData)
	for idx, record := range historyRecordDataList {
		mapByMrid[record.Mrid] = append(mapByMrid[record.Mrid], &historyRecordDataList[idx])
	}

	// 7. 转换为HistoryYcVo列表
	historyRecordVoList := make([]*dataquery_api.HistoryRecordVo, 0, len(mapByMrid))
	for mrid, records := range mapByMrid {
		historyRecordVoList = append(historyRecordVoList, &dataquery_api.HistoryRecordVo{
			Mrid:  mrid,
			Total: len(records),
			Data:  records,
		})
	}

	return historyRecordVoList, nil
}

// getHistoryRecordDataList 查询单个历史数据表
func (h *historyService) getHistoryRecordDataList(ctx context.Context, tableName string, mridList []string, startTime, endTime int64) ([]dataquery_api.HistoryRecordData, error) {
	var records []dataquery_api.HistoryRecord

	query := h.db.WithContext(ctx).
		Table(tableName).
		Select("\"no\" ", "value", "report_time")

	// NO IN 条件
	if len(mridList) > 0 {
		query = query.Where("\"no\" IN ?", mridList)
	}

	// 时间范围条件
	if startTime > 0 && endTime > 0 {
		query = query.Where("report_time BETWEEN ? AND ?", startTime, endTime)
	}

	if err := query.Find(&records).Error; err != nil {
		return nil, err
	}

	// 转换为HistoryRecordData
	result := make([]dataquery_api.HistoryRecordData, 0, len(records))
	for _, record := range records {
		// 从NO字段提取mrid（格式：mrid:property）
		//parts := strings.Split(record.NO, ":")
		//mrid := parts[0]

		historyData := dataquery_api.HistoryRecordData{
			Mrid:  record.NO,
			Time:  record.ReportTime,
			Value: record.Value,
		}
		// 格式化时间字符串
		historyData.TimeStr = utils.DateFormatTimestamp(record.ReportTime)

		result = append(result, historyData)
	}

	return result, nil
}

// getRightDate 查找最接近目标日期的表日期
// 参数 tableNameList: 历史数据表名列表
// 参数 todayString: 目标日期（格式：YYYYMMDD）
// 参数 count: 递归计数器（防止无限递归）
// 返回: 匹配的表日期，如果找不到返回空字符串
func (h *historyService) getRightDate(tableNameList []string, todayString string, count int) string {
	// 递归超过3次，返回空
	if count > 3 {
		return ""
	}

	// 检查表名列表中是否存在 record_YYYYMMDD
	targetTableName := "record_" + todayString
	for _, tableName := range tableNameList {
		if tableName == targetTableName {
			return todayString
		}
	}

	// 未找到，递归查找昨天的日期
	count++
	yesterday := utils.GetYesterday(todayString)
	return h.getRightDate(tableNameList, yesterday, count)
}

func (h *historyService) GetHistoryDataByCondition(ctx context.Context, table string, mridList []string, startOfDayTimestamp int64, endOfDayTimestamp int64) ([]*dataquery_api.HistoryRecord, error) {
	var records []*dataquery_api.HistoryRecord

	query := h.db.WithContext(ctx).
		Table(table)

	// NO IN 条件
	if len(mridList) > 0 {
		query = query.Where("\"no\" IN (?)", mridList)
	}

	// 时间范围条件
	if endOfDayTimestamp > 0 && startOfDayTimestamp > 0 {
		query = query.Where("report_time BETWEEN ? AND ?", startOfDayTimestamp, endOfDayTimestamp)
	}

	// 执行查询
	err := query.Find(&records).Error
	if err != nil {
		return nil, err
	}

	return records, nil
}

func (h *historyService) GetNoListByTime(ctx context.Context, startTime, endTime string, prop string) ([]string, error) {
	beginDay := utils.DateToDay(startTime)
	endDay := utils.DateToDay(endTime)
	if beginDay == "" || endDay == "" {
		log.Errorf("开始时间和结束时间不能为空！")
		return []string{}, nil
	}

	historyRecordVoList := make([]string, 0)
	// 获取历史数据表缓存
	tableNameList := constant_cache.GetHistoryTableCache().GetTables()
	if len(tableNameList) == 0 {
		log.Errorf("历史数据表缓存为空，请检查配置！")
		return []string{}, nil
	}
	startOfDayTimestamp := utils.DateToDayTimestamp(startTime)
	endOfDayTimestamp := utils.DateToDayTimestamp(endTime)

	if startOfDayTimestamp >= endOfDayTimestamp {
		log.Errorf("开始时间不能大于结束时间！")
		return []string{}, nil
	}
	rightDate := h.getRightDate(tableNameList, beginDay, 0)
	rightDateAfter := h.getRightDate(tableNameList, endDay, 0)

	// 是否超过了表格数量
	if rightDate == "" || rightDateAfter == "" {
		log.Errorf("数据库分表已经不足，请及时补充！日期范围：%s-%s", beginDay, endDay)
		return []string{}, nil
	}

	for {
		// 查询当前日期的数据
		tableName := "record_" + rightDate
		list, err := h.getNoByTime(ctx, tableName, startOfDayTimestamp, endOfDayTimestamp, prop)
		if err != nil {
			log.Errorf("查询历史数据表%s失败: %+v", tableName, err)
			break
		}

		// 如果查询结果不为空，添加到结果列表
		if len(list) > 0 {
			historyRecordVoList = append(historyRecordVoList, list...)
		}

		// 如果当前日期等于结束日期，退出循环
		if rightDate == rightDateAfter {
			break
		}

		// 计算下一个表日期（加3天）
		rightDate = utils.AddDaysToDate(rightDate, 3)
	}

	if len(historyRecordVoList) == 0 {
		log.Errorf("未查询到历史数据！")
		return []string{}, nil
	}

	return historyRecordVoList, nil
}
func (h *historyService) getNoByTime(ctx context.Context, rightTableName string, startTime, endTime int64, prop string) ([]string, error) {
	var noList []string
	query := h.db.WithContext(ctx).
		Table(rightTableName).
		Select("\"no\"")

	// 时间范围条件
	if startTime > 0 && endTime > 0 {
		query = query.Where("report_time BETWEEN ? AND ?", startTime, endTime)
	}

	// 属性条件
	if prop != "" {
		query = query.Where("prop = ?", prop)
	}

	// 分组去重
	query = query.Group("\"no\" ")

	// 执行查询
	err := query.Pluck("\"no\"", &noList).Error
	if err != nil {
		return nil, err
	}

	return noList, nil
}

// NewHistoryService 创建服务实例
func NewHistoryService(dasConfigSrv srv_interface.Service) srv_interface.HistoryService {
	db, _ := datasource.GetDataSourceManager().GetInstance("history")
	return &historyService{
		dasConfigSrv: dasConfigSrv,
		db:           db,
	}
}

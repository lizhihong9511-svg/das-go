package dataquery

import (
	"context"
	"fmt"
	"strings"
	"time"

	"git.utapp.cn/das-go/internal/das-config-server/api/dataquery_api"
	"git.utapp.cn/das-go/internal/das-config-server/service/srv_interface"
	"git.utapp.cn/das-go/internal/das-config-server/utils"
	"git.utapp.cn/das-go/internal/pkg/datasource"
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/log"
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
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
	endTime = endTime + " 23:59:59"
	// 3. 时间转换为时间戳
	startOfDayTimestamp := utils.DateToDayTimestamp(beginTime)
	endOfDayTimestamp := utils.DateToDayTimestamp(endTime)
	if startOfDayTimestamp >= endOfDayTimestamp {
		log.Errorf("开始时间不能大于结束时间！")
		return nil, nil
	}
	historyData, err := h.GetHistoryRecordVoList(c, []string{mrid}, beginTime, endTime)
	if err != nil {
		log.Errorf("查询历史数据失败: %v", err)
		return nil, err
	}
	// 检查查询结果是否为空
	if len(historyData) == 0 || len(historyData[0].Data) == 0 {
		log.Warnf("未查询到历史数据: mrid=%s, 时间范围=%s ~ %s", mrid, beginTime, endTime)
		return []*dataquery_api.GwMetaHistoryRecord{}, nil
	}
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
	query = query.Where("`date` BETWEEN ? AND ?", startOfDayTimestamp, endOfDayTimestamp)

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
	// ========================================================================
	// ⚠️ 原有代码已注释（分表架构）
	// ========================================================================
	// // 1. 提取日期
	// beginDay := utils.DateToDay(beginTime)
	// endDay := utils.DateToDay(endTime)
	//
	// if beginDay == "" || endDay == "" {
	// 	log.Errorf("开始时间和结束时间不能为空！")
	// 	return []*dataquery_api.HistoryRecordVo{}, nil
	// }
	//
	// // 2. 获取历史数据表缓存
	// tableNameList := constant_cache.GetHistoryTableCache().GetTables()
	// if len(tableNameList) == 0 {
	// 	log.Errorf("历史数据表缓存为空，请检查配置！")
	// 	return []*dataquery_api.HistoryRecordVo{}, nil
	// }
	//
	// // 3. 时间转换为时间戳
	// startOfDayTimestamp := utils.DateToDayTimestamp(beginTime)
	// endOfDayTimestamp := utils.DateToDayTimestamp(endTime)
	//
	// if startOfDayTimestamp >= endOfDayTimestamp {
	// 	log.Errorf("开始时间不能大于结束时间！")
	// 	return []*dataquery_api.HistoryRecordVo{}, nil
	// }
	//
	// // 4. 查找起始和结束日期对应的表日期
	// rightDate := h.getRightDate(tableNameList, beginDay, 0)
	// rightDateAfter := h.getRightDate(tableNameList, endDay, 0)
	//
	// // 检查是否超过了表格数量
	// if rightDate == "" || rightDateAfter == "" {
	// 	log.Errorf("数据库分表已经不足，请及时补充！日期范围：%s-%s", beginDay, endDay)
	// 	return []*dataquery_api.HistoryRecordVo{}, nil
	// }
	//
	// // 5. 循环查询每个分表的数据
	// historyRecordDataList := make([]dataquery_api.HistoryRecordData, 0)
	//
	// for {
	// 	// 查询当前日期的数据
	// 	tableName := "record_" + rightDate
	// 	historyRecordDataListTemp, err := h.getHistoryRecordDataList(ctx, tableName, mridList, startOfDayTimestamp, endOfDayTimestamp)
	// 	if err != nil {
	// 		log.Errorf("查询历史数据表%s失败: %v", tableName, err)
	// 		// 继续查询下一个表
	// 	}
	//
	// 	// 如果查询结果不为空，添加到结果列表
	// 	if len(historyRecordDataListTemp) > 0 {
	// 		historyRecordDataList = append(historyRecordDataList, historyRecordDataListTemp...)
	// 	}
	//
	// 	// 如果当前日期等于结束日期，退出循环
	// 	if rightDate == rightDateAfter {
	// 		break
	// 	}
	//
	// 	// 计算下一个表日期（加3天）
	// 	rightDate = utils.AddDaysToDate(rightDate, 3)
	// }
	//
	// if len(historyRecordDataList) == 0 {
	// 	log.Warnf("未查询到历史数据！,点信息为：%v", mridList)
	// 	return []*dataquery_api.HistoryRecordVo{}, nil
	// }
	//
	// // 6. 按mrid分组
	// mapByMrid := make(map[string][]*dataquery_api.HistoryRecordData)
	// for idx, record := range historyRecordDataList {
	// 	mapByMrid[record.Mrid] = append(mapByMrid[record.Mrid], &historyRecordDataList[idx])
	// }
	//
	// // 7. 转换为HistoryYcVo列表
	// historyRecordVoList := make([]*dataquery_api.HistoryRecordVo, 0, len(mapByMrid))
	// for mrid, records := range mapByMrid {
	// 	historyRecordVoList = append(historyRecordVoList, &dataquery_api.HistoryRecordVo{
	// 		Mrid:  mrid,
	// 		Total: len(records),
	// 		Data:  records,
	// 	})
	// }
	//
	// return historyRecordVoList, nil
	// ========================================================================

	// ✅ 新增实现：使用季度DB管理器
	log.Infof("[季度DB查询] 开始查询历史数据: mrid数量=%d, 时间范围=%s ~ %s", len(mridList), beginTime, endTime)

	// 1. 解析时间（使用本地时区）
	loc := time.Local
	startTime, err := time.ParseInLocation("2006-01-02 15:04:05", beginTime, loc)
	if err != nil {
		log.Errorf("解析开始时间失败 %s: %v", beginTime, err)
		return []*dataquery_api.HistoryRecordVo{}, nil
	}

	endTimeParsed, err := time.ParseInLocation("2006-01-02 15:04:05", endTime, loc)
	if err != nil {
		log.Errorf("解析结束时间失败 %s: %v", endTime, err)
		return []*dataquery_api.HistoryRecordVo{}, nil
	}

	if startTime.After(endTimeParsed) {
		log.Errorf("开始时间不能大于结束时间！")
		return []*dataquery_api.HistoryRecordVo{}, nil
	}

	// 2. 获取季度DB管理器
	quarterlyDBManager := datasource.GetQuarterlyDBManager()
	if quarterlyDBManager == nil {
		log.Errorf("季度DB管理器未初始化")
		return []*dataquery_api.HistoryRecordVo{}, nil
	}

	// 3. 获取时间范围内的所有季度
	quarters := quarterlyDBManager.GetQuartersInRange(startTime, endTimeParsed)
	if len(quarters) == 0 {
		log.Warnf("时间范围内没有可用的季度: %s ~ %s", beginTime, endTime)
		return []*dataquery_api.HistoryRecordVo{}, nil
	}

	log.Infof("[季度DB查询] 涉及季度: %v", quarters)

	// 4. 遍历每个季度的DB查询数据
	historyRecordDataList := make([]dataquery_api.HistoryRecordData, 0)

	for _, quarterKey := range quarters {
		year, quarter := parseQuarterKey(quarterKey)

		// 获取该季度的DB实例
		db, err := quarterlyDBManager.GetDB(year, quarter)
		if err != nil {
			log.Errorf("获取季度DB失败 %s: %v", quarterKey, err)
			continue
		}

		// 查询该季度的数据（带30秒超时）
		queryCtx, cancel := context.WithTimeout(ctx, 30*time.Second)
		records, err := h.queryQuarterlyDB(queryCtx, db, mridList, startTime.UnixMilli(), endTimeParsed.UnixMilli())
		cancel()

		if err != nil {
			log.Errorf("查询季度DB失败 %s: %v", quarterKey, err)
			continue
		}

		if len(records) > 0 {
			log.Infof("[季度DB查询] %s: 查询到 %d 条记录", quarterKey, len(records))
			historyRecordDataList = append(historyRecordDataList, records...)
		}
	}

	if len(historyRecordDataList) == 0 {
		log.Warnf("未查询到历史数据！,点信息为：%v", mridList)
		return []*dataquery_api.HistoryRecordVo{}, nil
	}

	// 5. 按mrid分组
	mapByMrid := make(map[string][]*dataquery_api.HistoryRecordData)
	for idx, record := range historyRecordDataList {
		mapByMrid[record.Mrid] = append(mapByMrid[record.Mrid], &historyRecordDataList[idx])
	}

	// 6. 转换为HistoryRecordVo列表
	historyRecordVoList := make([]*dataquery_api.HistoryRecordVo, 0, len(mapByMrid))
	for mrid, records := range mapByMrid {
		historyRecordVoList = append(historyRecordVoList, &dataquery_api.HistoryRecordVo{
			Mrid:  mrid,
			Total: len(records),
			Data:  records,
		})
	}

	log.Infof("[季度DB查询] 查询完成: 总记录数=%d, mrid数量=%d", len(historyRecordDataList), len(mapByMrid))
	return historyRecordVoList, nil
}

// getHistoryRecordDataList 查询单个历史数据表
// ========================================================================
// ⚠️ 原有代码已注释（分表架构）
// ========================================================================
// func (h *historyService) getHistoryRecordDataList(ctx context.Context, tableName string, mridList []string, startTime, endTime int64) ([]dataquery_api.HistoryRecordData, error) {
// 	var records []dataquery_api.HistoryRecord
//
// 	query := h.db.WithContext(ctx).
// 		Table(tableName).
// 		Select("\"NO\"", "value", "report_time")
//
// 	// NO IN 条件
// 	if len(mridList) > 0 {
// 		query = query.Where("\"NO\" IN ?", mridList)
// 	}
//
// 	// 时间范围条件
// 	if startTime > 0 && endTime > 0 {
// 		query = query.Where("report_time BETWEEN ? AND ?", startTime, endTime)
// 	}
//
// 	if err := query.Find(&records).Error; err != nil {
// 		return nil, err
// 	}
//
// 	// 转换为HistoryRecordData
// 	result := make([]dataquery_api.HistoryRecordData, 0, len(records))
// 	for _, record := range records {
// 		// 从NO字段提取mrid（格式：mrid:property）
// 		//parts := strings.Split(record.NO, ":")
// 		//mrid := parts[0]
//
// 		historyData := dataquery_api.HistoryRecordData{
// 			Mrid:  record.NO,
// 			Time:  record.ReportTime,
// 			Value: record.Value,
// 		}
// 		// 格式化时间字符串
// 		historyData.TimeStr = utils.DateFormatTimestamp(record.ReportTime)
//
// 		result = append(result, historyData)
// 	}
//
// 	return result, nil
// }
// ========================================================================

// queryQuarterlyDB 查询季度DB中的数据（新增辅助方法）
func (h *historyService) queryQuarterlyDB(ctx context.Context, db *gorm.DB, mridList []string, startTime, endTime int64) ([]dataquery_api.HistoryRecordData, error) {
	var records []datasource.TRecord

	query := db.WithContext(ctx).
		Table("record").
		Where("report_time BETWEEN ? AND ?", startTime, endTime)

	// NO IN 条件
	if len(mridList) > 0 {
		query = query.Where("NO IN ?", mridList)
	}

	if err := query.Find(&records).Error; err != nil {
		return nil, err
	}

	// 转换为HistoryRecordData
	result := make([]dataquery_api.HistoryRecordData, 0, len(records))
	for _, record := range records {
		historyData := dataquery_api.HistoryRecordData{
			Mrid: record.No,
			Time: record.ReportTime,
		}

		// 安全获取Value
		if record.Value != nil {
			historyData.Value = *record.Value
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
// ========================================================================
// ⚠️ 原有代码已注释（分表架构，不再使用）
// ========================================================================
// func (h *historyService) getRightDate(tableNameList []string, todayString string, count int) string {
// 	// 递归超过3次，返回空
// 	if count > 3 {
// 		return ""
// 	}
//
// 	// 检查表名列表中是否存在 record_YYYYMMDD
// 	targetTableName := "record_" + todayString
// 	for _, tableName := range tableNameList {
// 		if tableName == targetTableName {
// 			return todayString
// 		}
// 	}
//
// 	// 未找到，递归查找昨天的日期
// 	count++
// 	yesterday := utils.GetYesterday(todayString)
// 	return h.getRightDate(tableNameList, yesterday, count)
// }
// ========================================================================

// parseQuarterKey 解析季度key（如"2026Q3"）为年份和季度
func parseQuarterKey(quarterKey string) (int, int) {
	var year, quarter int
	fmt.Sscanf(quarterKey, "%dQ%d", &year, &quarter)
	return year, quarter
}

func (h *historyService) GetHistoryDataByCondition(ctx context.Context, table string, mridList []string, startOfDayTimestamp int64, endOfDayTimestamp int64) ([]*dataquery_api.HistoryRecord, error) {
	// ========================================================================
	// ⚠️ 原有代码已注释（分表架构）
	// ========================================================================
	// var records []*dataquery_api.HistoryRecord
	//
	// query := h.db.WithContext(ctx).
	// 	Table(table)
	//
	// // NO IN 条件
	// if len(mridList) > 0 {
	// 	query = query.Where("`NO` IN ?", mridList)
	// }
	//
	// // 时间范围条件
	// if endOfDayTimestamp > 0 && startOfDayTimestamp > 0 {
	// 	query = query.Where("report_time BETWEEN ? AND ?", startOfDayTimestamp, endOfDayTimestamp)
	// }
	//
	// // 执行查询
	// err := query.Find(&records).Error
	// if err != nil {
	// 	return nil, err
	// }
	//
	// return records, nil
	// ========================================================================

	// ✅ 新增实现：使用季度DB管理器
	// 参数table改为quarterKey（如"2026Q3"）
	log.Infof("[季度DB查询] 查询条件数据: quarterKey=%s, mrid数量=%d", table, len(mridList))

	// 解析季度key
	year, quarter := parseQuarterKey(table)

	// 获取季度DB
	quarterlyDBManager := datasource.GetQuarterlyDBManager()
	if quarterlyDBManager == nil {
		return nil, fmt.Errorf("季度DB管理器未初始化")
	}

	db, err := quarterlyDBManager.GetDB(year, quarter)
	if err != nil {
		return nil, fmt.Errorf("获取季度DB失败 %s: %w", table, err)
	}

	var records []*dataquery_api.HistoryRecord

	query := db.WithContext(ctx).Table("record")

	if len(mridList) > 0 {
		query = query.Where("NO IN ?", mridList)
	}

	if startOfDayTimestamp > 0 && endOfDayTimestamp > 0 {
		query = query.Where("report_time BETWEEN ? AND ?", startOfDayTimestamp, endOfDayTimestamp)
	}

	err = query.Find(&records).Error
	return records, err
}

func (h *historyService) GetNoListByTime(ctx context.Context, startTime, endTime string, prop string) ([]string, error) {
	// ========================================================================
	// ⚠️ 原有代码已注释（分表架构）
	// ========================================================================
	// beginDay := utils.DateToDay(startTime)
	// endDay := utils.DateToDay(endTime)
	// if beginDay == "" || endDay == "" {
	// 	log.Errorf("开始时间和结束时间不能为空！")
	// 	return []string{}, nil
	// }
	//
	// historyRecordVoList := make([]string, 0)
	// // 获取历史数据表缓存
	// tableNameList := constant_cache.GetHistoryTableCache().GetTables()
	// if len(tableNameList) == 0 {
	// 	log.Errorf("历史数据表缓存为空，请检查配置！")
	// 	return []string{}, nil
	// }
	// startOfDayTimestamp := utils.DateToDayTimestamp(startTime)
	// endOfDayTimestamp := utils.DateToDayTimestamp(endTime)
	//
	// if startOfDayTimestamp >= endOfDayTimestamp {
	// 	log.Errorf("开始时间不能大于结束时间！")
	// 	return []string{}, nil
	// }
	// rightDate := h.getRightDate(tableNameList, beginDay, 0)
	// rightDateAfter := h.getRightDate(tableNameList, endDay, 0)
	//
	// // 是否超过了表格数量
	// if rightDate == "" || rightDateAfter == "" {
	// 	log.Errorf("数据库分表已经不足，请及时补充！日期范围：%s-%s", beginDay, endDay)
	// 	return []string{}, nil
	// }
	//
	// for {
	// 	// 查询当前日期的数据
	// 	tableName := "record_" + rightDate
	// 	list, err := h.getNoByTime(ctx, tableName, startOfDayTimestamp, endOfDayTimestamp, prop)
	// 	if err != nil {
	// 		log.Errorf("查询历史数据表%s失败: %+v", tableName, err)
	// 		break
	// 	}
	//
	// 	// 如果查询结果不为空，添加到结果列表
	// 	if len(list) > 0 {
	// 		historyRecordVoList = append(historyRecordVoList, list...)
	// 	}
	//
	// 	// 如果当前日期等于结束日期，退出循环
	// 	if rightDate == rightDateAfter {
	// 		break
	// 	}
	//
	// 	// 计算下一个表日期（加3天）
	// 	rightDate = utils.AddDaysToDate(rightDate, 3)
	// }
	//
	// if len(historyRecordVoList) == 0 {
	// 	log.Errorf("未查询到历史数据！")
	// 	return []string{}, nil
	// }
	//
	// return historyRecordVoList, nil
	// ========================================================================

	// ✅ 新增实现：使用季度DB管理器
	log.Infof("[季度DB查询] 开始查询NO列表: 时间范围=%s ~ %s, prop=%s", startTime, endTime, prop)

	// 1. 解析时间（使用本地时区）
	loc := time.Local
	start, err := time.ParseInLocation("2006-01-02 15:04:05", startTime, loc)
	if err != nil {
		log.Errorf("解析开始时间失败 %s: %v", startTime, err)
		return []string{}, nil
	}

	end, err := time.ParseInLocation("2006-01-02 15:04:05", endTime, loc)
	if err != nil {
		log.Errorf("解析结束时间失败 %s: %v", endTime, err)
		return []string{}, nil
	}

	if start.After(end) {
		log.Errorf("开始时间不能大于结束时间！")
		return []string{}, nil
	}

	// 2. 获取季度DB管理器
	quarterlyDBManager := datasource.GetQuarterlyDBManager()
	if quarterlyDBManager == nil {
		log.Errorf("季度DB管理器未初始化")
		return []string{}, nil
	}

	// 3. 获取时间范围内的所有季度
	quarters := quarterlyDBManager.GetQuartersInRange(start, end)
	if len(quarters) == 0 {
		log.Warnf("时间范围内没有可用的季度: %s ~ %s", startTime, endTime)
		return []string{}, nil
	}

	log.Infof("[季度DB查询] 涉及季度: %v", quarters)

	// 4. 遍历季度查询
	noList := make([]string, 0)

	for _, quarterKey := range quarters {
		year, quarter := parseQuarterKey(quarterKey)

		db, err := quarterlyDBManager.GetDB(year, quarter)
		if err != nil {
			log.Errorf("获取季度DB失败 %s: %v", quarterKey, err)
			continue
		}

		// 查询该季度的NO列表（带30秒超时）
		queryCtx, cancel := context.WithTimeout(ctx, 30*time.Second)
		nos, err := h.queryNoByTimeFromQuarterlyDB(queryCtx, db, start.UnixMilli(), end.UnixMilli(), prop)
		cancel()

		if err != nil {
			log.Errorf("查询季度DB失败 %s: %v", quarterKey, err)
			continue
		}

		if len(nos) > 0 {
			log.Infof("[季度DB查询] %s: 查询到 %d 个NO", quarterKey, len(nos))
			noList = append(noList, nos...)
		}
	}

	// 去重
	noMap := make(map[string]bool)
	uniqueNoList := make([]string, 0)
	for _, no := range noList {
		if !noMap[no] {
			noMap[no] = true
			uniqueNoList = append(uniqueNoList, no)
		}
	}

	log.Infof("[季度DB查询] 查询完成: 总NO数=%d (去重后=%d)", len(noList), len(uniqueNoList))
	return uniqueNoList, nil
}

// getNoByTime 查询单个历史数据表的NO列表
// ========================================================================
// ⚠️ 原有代码已注释（分表架构）
// ========================================================================
// func (h *historyService) getNoByTime(ctx context.Context, rightTableName string, startTime, endTime int64, prop string) ([]string, error) {
// 	var noList []string
// 	query := h.db.WithContext(ctx).
// 		Table(rightTableName).
// 		Select("\"NO\"")
//
// 	// 时间范围条件
// 	if startTime > 0 && endTime > 0 {
// 		query = query.Where("report_time BETWEEN ? AND ?", startTime, endTime)
// 	}
//
// 	// 属性条件
// 	if prop != "" {
// 		query = query.Where("prop = ?", prop)
// 	}
//
// 	// 分组去重
// 	query = query.Group("\"NO\"")
//
// 	// 执行查询
// 	err := query.Pluck("\"NO\"", &noList).Error
// 	if err != nil {
// 		return nil, err
// 	}
//
// 	return noList, nil
// }
// ========================================================================

// queryNoByTimeFromQuarterlyDB 查询季度DB中的NO列表（新增辅助方法）
func (h *historyService) queryNoByTimeFromQuarterlyDB(ctx context.Context, db *gorm.DB, startTime, endTime int64, prop string) ([]string, error) {
	var noList []string

	query := db.WithContext(ctx).
		Table("record").
		Select("NO").
		Where("report_time BETWEEN ? AND ?", startTime, endTime)

	if prop != "" {
		query = query.Where("prop = ?", prop)
	}

	query = query.Group("NO").Pluck("NO", &noList)

	return noList, query.Error
}

// NewHistoryService 创建服务实例
func NewHistoryService(dasConfigSrv srv_interface.Service) srv_interface.HistoryService {
	// ✅ 使用季度DB管理器，不再使用单一db实例
	// 查询时动态获取对应季度的DB
	return &historyService{
		dasConfigSrv: dasConfigSrv,
		db:           nil, // 改为nil，查询时动态获取季度DB
	}
}

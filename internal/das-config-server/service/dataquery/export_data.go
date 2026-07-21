package dataquery

import (
	"context"
	"fmt"
	"net/http"
	"strings"
	"sync"
	"time"

	"git.utapp.cn/das-go/internal/das-config-server/model/das-yfk/tbaseequipment"
	"git.utapp.cn/das-go/internal/das-config-server/service/srv_interface"
	"git.utapp.cn/das-go/internal/das-config-server/store/constant_cache"
	"git.utapp.cn/das-go/internal/das-config-server/utils"
	"git.utapp.cn/das-go/internal/pkg/datasource"
	"github.com/gin-gonic/gin"

	"git.utapp.cn/das-go/internal/das-config-server/api/dataquery_api"
	"git.utapp.cn/das-go/internal/das-config-server/common"
	"git.utapp.cn/das-go/internal/das-config-server/model/das-yfk/tbaseequipmentsmalltype"
	"git.utapp.cn/das-go/internal/das-config-server/model/das-yfk/tbaseequipmenttype"
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/log"
)

type exportDataService struct {
	dasConfigSrv   srv_interface.Service
	historyService srv_interface.HistoryService
}

// NewExportDataService 创建服务实例
func NewExportDataService(dasConfigSrv srv_interface.Service) srv_interface.ExportDataService {
	return &exportDataService{
		dasConfigSrv:   dasConfigSrv,
		historyService: dasConfigSrv.DataQueryService().HistoryService(),
	}
}

// GetPropsByType 查询指定设备类型的属性
func (s *exportDataService) GetPropsByType(ctx context.Context, equipmentType int, equipmentSmallType int) ([]*common.ModelXML, error) {
	res := make([]*common.ModelXML, 0)

	// 如果设备大类和设备小类都为空，返回空列表
	if equipmentType == 0 && equipmentSmallType == 0 {
		return res, nil
	}

	// 处理设备大类
	if equipmentSmallType == 0 {
		var baseEquipmentTypes []*tbaseequipmenttype.TBaseEquipmentType
		err := s.dasConfigSrv.Store().GetGORMDB().WithContext(ctx).
			Model(&tbaseequipmenttype.TBaseEquipmentType{}).
			Where("id = ?", equipmentType).
			Find(&baseEquipmentTypes).Error
		if err != nil {
			return nil, err
		}

		if len(baseEquipmentTypes) == 0 {
			return nil, fmt.Errorf("未查询到设备大类%d", equipmentType)
		}

		return s.parseEquipmentModel(baseEquipmentTypes[0].Name, baseEquipmentTypes[0].ObjectModel, baseEquipmentTypes[0].LedgerModel)
	} else {
		// 处理设备小类
		var baseEquipmentSmallTypes []*tbaseequipmentsmalltype.TBaseEquipmentSmalltype
		err := s.dasConfigSrv.Store().GetGORMDB().WithContext(ctx).
			Model(&tbaseequipmentsmalltype.TBaseEquipmentSmalltype{}).
			Where("id = ?", equipmentSmallType).
			Find(&baseEquipmentSmallTypes).Error
		if err != nil {
			return nil, err
		}

		if len(baseEquipmentSmallTypes) == 0 {
			return nil, fmt.Errorf("未查询到设备小类%d", equipmentSmallType)
		}

		return s.parseEquipmentModel(baseEquipmentSmallTypes[0].Name, &baseEquipmentSmallTypes[0].ObjectModel, &baseEquipmentSmallTypes[0].LedgerModel)
	}
}

// parseEquipmentModel 解析设备模型
func (s *exportDataService) parseEquipmentModel(name string, objectModel, ledgerModel *string) ([]*common.ModelXML, error) {
	xmlUtil := common.NewXmlModelUtil()
	xmlTypeDto := &common.XmlTypeDto{}

	// 解析对象模型
	if objectModel != nil && *objectModel != "" {
		if err := xmlUtil.ParseXMLToModel(*objectModel, xmlTypeDto); err != nil {
			log.Errorf("解析设备对象模型失败: %v", err)
		}
	}

	// 解析台账模型
	if ledgerModel != nil && *ledgerModel != "" {
		if err := xmlUtil.ParseXMLToModel(*ledgerModel, xmlTypeDto); err != nil {
			log.Errorf("解析设备台账模型失败: %v", err)
		}
	}

	// 获取模拟量模型列表
	res := make([]*common.ModelXML, 0)
	xmlList := xmlTypeDto.ObjectModelAnalog
	if len(xmlList) > 0 {
		for _, xml := range xmlList {
			if xml.SavePeriod != nil && *xml.SavePeriod > 0 {
				res = append(res, xml)
			}
		}

		if len(res) == 0 {
			return nil, fmt.Errorf("%s设备没有设置存盘的属性", name)
		}
	}

	return res, nil
}

// QueryHistoryListPage 分页查询历史数据
func (s *exportDataService) QueryHistoryListPage(ctx context.Context, exportDataDTO *dataquery_api.ExportDataDTO) (*dataquery_api.PaginateVO, error) {
	paginateVO := &dataquery_api.PaginateVO{
		Page:  exportDataDTO.PageIndex,
		Rows:  exportDataDTO.PageSize,
		Total: 0,
		Pages: 0,
		Data:  []*dataquery_api.HistoryRecordDataVO{},
	}
	list, err := s.queryHistoryList(ctx, exportDataDTO)
	if err != nil {
		return nil, err
	}
	// 设置分页数据
	paginateVO.Total = len(list)
	paginateVO.Pages = 0
	if exportDataDTO.PageSize > 0 {
		paginateVO.Pages = paginateVO.Total / exportDataDTO.PageSize
		if paginateVO.Total%exportDataDTO.PageSize > 0 {
			paginateVO.Pages++
		}
	}

	// 分页切片处理
	startIndex := (exportDataDTO.PageIndex - 1) * exportDataDTO.PageSize
	endIndex := startIndex + exportDataDTO.PageSize
	if startIndex >= len(list) {
		paginateVO.Data = []*dataquery_api.HistoryRecordDataVO{}
	} else {
		if endIndex > len(list) {
			endIndex = len(list)
		}

		paginateVO.Data = list[startIndex:endIndex]
	}

	return paginateVO, nil
}

func (s *exportDataService) queryHistoryList(ctx context.Context, exportDataDTO *dataquery_api.ExportDataDTO) ([]*dataquery_api.HistoryRecordDataVO, error) {
	// 先按照时间筛选NO
	noList, err := s.historyService.GetNoListByTime(ctx, exportDataDTO.BeginTime, exportDataDTO.EndTime, exportDataDTO.Prop)
	if err != nil {
		log.Errorf("查询历史数据NO列表失败: %v", err)
		return nil, err
	}

	if len(noList) == 0 {
		log.Infof("该时间段内无历史数据")
		return []*dataquery_api.HistoryRecordDataVO{}, nil
	}

	// 查询设备列表
	query := s.dasConfigSrv.Store().GetGORMDB().WithContext(ctx).
		Model(&tbaseequipment.TBaseEquipment{})

	// 按条件筛选
	if exportDataDTO.StationId != "" {
		query = query.Where("station_mrid = ?", exportDataDTO.StationId)
	}
	if exportDataDTO.FeederId != "" {
		query = query.Where("feeder_mrid = ?", exportDataDTO.FeederId)
	}
	if exportDataDTO.RadioAreaId != "" {
		query = query.Where("radio_area_mrid = ?", exportDataDTO.RadioAreaId)
	}

	// 如果查询条件中没有选择大类和小类，那么将设置存盘的设备类型记入查询条件
	if exportDataDTO.EquipmentType != 0 {
		query = query.Where("equipment_type = ?", exportDataDTO.EquipmentType)
	}
	if exportDataDTO.EquipmentSmallType != 0 {
		query = query.Where("equipment_smalltype = ?", exportDataDTO.EquipmentSmallType)
	}

	if exportDataDTO.EquipmentId != "" {
		query = query.Where("mrid = ?", exportDataDTO.EquipmentId)
	}

	// 只查询指定的字段
	query = query.Select("mrid", "name", "station_mrid", "feeder_mrid", "radio_area_mrid", "equipment_type")

	var equipmentList []*tbaseequipment.TBaseEquipment
	if err := query.Find(&equipmentList).Error; err != nil {
		return nil, err
	}

	if len(equipmentList) == 0 {
		log.Infof("查询设备列表为空")
		return []*dataquery_api.HistoryRecordDataVO{}, nil
	}

	// 筛选掉无效的设备 - 优化版本
	// 1. 预处理：将 noList 转换为 map，实现 O(1) 快速查找
	noSet := make(map[string]bool)
	for _, no := range noList {
		noSet[no] = true
	}

	// 2. 构建设备 MRID 到设备的映射
	equipmentMap := make(map[string]*tbaseequipment.TBaseEquipment)
	for _, equipment := range equipmentList {
		equipmentMap[equipment.Mrid] = equipment
	}

	// 3. 从 noList 中提取 MRID
	equipmentIds := make(map[string]bool)
	for no := range noSet {
		mrid := s.extractMridFromNo(no)
		equipmentIds[mrid] = true
	}

	// 4. 一次遍历完成筛选
	newEquipmentList := make([]*tbaseequipment.TBaseEquipment, 0)
	for _, equipment := range equipmentList {
		if equipmentIds[equipment.Mrid] {
			newEquipmentList = append(newEquipmentList, equipment)
		}
	}

	if len(newEquipmentList) == 0 {
		log.Infof("查询设备列表对应历史数据为空")
		return []*dataquery_api.HistoryRecordDataVO{}, nil
	}

	// 构建设备 MRID 到名称的映射
	stringMap := make(map[string]string)
	for _, equipment := range newEquipmentList {
		stringMap[equipment.Mrid] = equipment.Name
	}

	// 构建 MRID 列表
	mridList := make([]string, 0)
	if exportDataDTO.EquipmentPropId == "" {
		// 没有选择属性就按照设备查询
		for _, no := range noList {
			mrid := s.extractMridFromNo(no)
			if equipmentMap[mrid] != nil {
				mridList = append(mridList, no)
			}
		}
	} else {
		// 选择了属性就拼装ID - 构建属性组合的 map 提高查找效率
		propCombinations := make(map[string]bool)
		for _, equipment := range newEquipmentList {
			key := equipment.Mrid + ":" + exportDataDTO.EquipmentPropId
			propCombinations[key] = true
		}

		for _, no := range noList {
			if propCombinations[no] {
				mridList = append(mridList, no)
			}
		}
	}

	if len(mridList) == 0 {
		log.Infof("查询设备属性列表对应历史数据为空")
		return []*dataquery_api.HistoryRecordDataVO{}, nil
	}

	// 获取历史记录数据
	list := s.getHistoryRecordDataVOList(stringMap, mridList, exportDataDTO.BeginTime, exportDataDTO.EndTime)
	return list, nil
}

// extractMridFromNo 从NO中提取MRID
func (s *exportDataService) extractMridFromNo(no string) string {
	// 假设NO格式为 "mrid:prop" 或 "mrid"
	parts := strings.Split(no, ":")
	if len(parts) > 0 {
		return parts[0]
	}
	return no
}

// getHistoryRecordDataVOList 获取历史记录数据列表（改造后：使用季度DB）
func (s *exportDataService) getHistoryRecordDataVOList(stringMap map[string]string, mridList []string, beginTime, endTime string) []*dataquery_api.HistoryRecordDataVO {
	// 1. 解析时间（使用本地时区，保留时分秒）
	loc := time.Local
	startTime, err := time.ParseInLocation("2006-01-02 15:04:05", beginTime, loc)
	if err != nil {
		log.Errorf("解析开始时间失败 %s: %v", beginTime, err)
		return []*dataquery_api.HistoryRecordDataVO{}
	}

	endTimeParsed, err := time.ParseInLocation("2006-01-02 15:04:05", endTime, loc)
	if err != nil {
		log.Errorf("解析结束时间失败 %s: %v", endTime, err)
		return []*dataquery_api.HistoryRecordDataVO{}
	}

	if startTime.After(endTimeParsed) {
		log.Errorf("开始时间不能大于结束时间！")
		return []*dataquery_api.HistoryRecordDataVO{}
	}

	// 2. 获取季度DB管理器
	quarterlyDBManager := datasource.GetQuarterlyDBManager()
	if quarterlyDBManager == nil {
		log.Errorf("季度DB管理器未初始化")
		return []*dataquery_api.HistoryRecordDataVO{}
	}

	// 3. 获取时间范围内的所有季度
	quarters := quarterlyDBManager.GetQuartersInRange(startTime, endTimeParsed)
	if len(quarters) == 0 {
		log.Warnf("时间范围内没有可用的季度: %s ~ %s", beginTime, endTime)
		return []*dataquery_api.HistoryRecordDataVO{}
	}

	log.Infof("[导出查询] 开始查询历史数据: mrid数量=%d, 时间范围=%s ~ %s", len(mridList), beginTime, endTime)
	log.Infof("[导出查询] 涉及季度: %v", quarters)

	// 4. 使用并发通道收集结果
	type result struct {
		list []*dataquery_api.HistoryRecordDataVO
		err  error
	}

	resultChan := make(chan result, len(quarters))
	var wg sync.WaitGroup

	// 5. 并发查询每个季度
	for _, quarterKey := range quarters {
		wg.Add(1)
		go func(quarter string) {
			defer wg.Done()

			// 查询该季度的数据（带30秒超时）
			queryCtx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
			records, err := s.historyService.GetHistoryDataByCondition(
				queryCtx,
				quarter, // 传入季度Key（如"2026Q3"）
				mridList,
				startTime.UnixMilli(),
				endTimeParsed.UnixMilli(),
			)
			cancel()

			if err != nil {
				log.Errorf("查询季度DB失败 %s: %v", quarter, err)
				resultChan <- result{err: err}
				return
			}

			if len(records) == 0 {
				resultChan <- result{list: nil}
				return
			}

			log.Infof("[导出查询] %s: 查询到 %d 条记录", quarter, len(records))

			// 6. 转换为 VO
			batchList := make([]*dataquery_api.HistoryRecordDataVO, 0, len(records))
			for _, item := range records {
				parts := strings.Split(item.No, ":")
				if len(parts) <= 1 {
					continue
				}

				historyRecordData := &dataquery_api.HistoryRecordDataVO{
					EquipmentId:   parts[0],
					EquipmentName: stringMap[parts[0]],
					EquipmentProp: parts[1],
					TimeStr:       utils.DateFormatTimestamp(item.ReportTime),
				}
				if item.Value != nil {
					historyRecordData.Value = *item.Value
				}
				batchList = append(batchList, historyRecordData)
			}

			resultChan <- result{list: batchList}
		}(quarterKey)
	}

	// 7. 等待所有协程完成
	go func() {
		wg.Wait()
		close(resultChan)
	}()

	// 8. 收集结果
	historyRecordVoList := make([]*dataquery_api.HistoryRecordDataVO, 0)
	for res := range resultChan {
		if res.err != nil {
			continue
		}
		if res.list != nil {
			historyRecordVoList = append(historyRecordVoList, res.list...)
		}
	}

	log.Infof("[导出查询] 查询完成: 总记录数=%d", len(historyRecordVoList))
	return historyRecordVoList
}

// getTableNames 获取时间范围内的表名列表
func (s *exportDataService) getTableNames(beginTime, endTime string) []string {
	list := make([]string, 0)

	beginDay := utils.DateToDay(beginTime)
	endDay := utils.DateToDay(endTime)

	if beginDay == "" || endDay == "" {
		return list
	}

	// 获取历史数据表缓存
	tableNameList := constant_cache.GetHistoryTableCache().GetTables()
	if len(tableNameList) == 0 {
		log.Errorf("历史数据表缓存为空，请检查配置！")
		return list
	}

	startOfDayTimestamp := utils.DateToDayTimestamp(beginTime)
	endOfDayTimestamp := utils.DateToDayTimestamp(endTime)

	if startOfDayTimestamp >= endOfDayTimestamp {
		return list
	}

	rightDate := s.getRightDate(tableNameList, beginDay)
	rightDateAfter := s.getRightDate(tableNameList, endDay)

	// 是否超过了表格数量
	if rightDate == "" || rightDateAfter == "" {
		log.Errorf("数据库分表已经不足，请及时补充！日期范围：%s-%s", beginDay, endDay)
		return list
	}

	for {
		list = append(list, "record_"+rightDate)

		// 如果当前日期等于结束日期，退出循环
		if rightDate == rightDateAfter {
			break
		}

		// 计算下一个表日期（加3天）
		rightDate = utils.AddDaysToDate(rightDate, 3)
	}

	return list
}

// getRightDate 获取正确的表日期
// 递归查找小于等于 todayString 的最大表日期
func (s *exportDataService) getRightDate(tableNameList []string, todayString string) string {
	return s.getRightDateRecursive(tableNameList, todayString, 0)
}

// getRightDateRecursive 递归查找表日期
func (s *exportDataService) getRightDateRecursive(tableNameList []string, todayString string, count int) string {
	if count > 3 {
		return ""
	}

	// 构建表名
	tableName := "record_" + todayString

	// 检查表名是否存在
	for _, name := range tableNameList {
		if name == tableName {
			return todayString
		}
	}

	// 递归查找前一天的日期
	count++
	yesterday := utils.GetYesterday(todayString)
	return s.getRightDateRecursive(tableNameList, yesterday, count)
}

// ExportExcel 导出历史遥测数据到excel
func (s *exportDataService) ExportExcel(ctx context.Context, w http.ResponseWriter, exportDataDTO *dataquery_api.ExportDataDTO) error {
	// 获取数据
	s1 := time.Now().UnixMilli()
	recordDataVOList, err := s.queryHistoryList(ctx, exportDataDTO)
	if err != nil {
		log.Errorf("查询数据失败: %v", err)
		return err
	}
	s2 := time.Now().UnixMilli()
	log.Infof("获取数据耗时:%dms", s2-s1)

	total := int64(len(recordDataVOList))
	if total > 250000 {
		return fmt.Errorf("操作失败！原因：导出数据量过大，总数:%d，最大允许:%d", total, 250000)
	}
	// 构建文件名
	fileName := fmt.Sprintf("遥测点历史数据(%s至%s)", exportDataDTO.BeginTime, exportDataDTO.EndTime)
	// Windows 下文件不能有冒号，需要将冒号替换为下划线
	fileName = strings.ReplaceAll(fileName, ":", "_")
	excel := utils.NewExcelUtil(&utils.ExcelConfig{Headers: []utils.ExcelHeader{
		{Field: "EquipmentId", Title: "设备ID", Width: 50},
		{Field: "EquipmentName", Title: "设备名称", Width: 50},
		//{Field: "RadioAreaId", Title: "台区ID", Width: 50},
		//{Field: "RadioAreaName", Title: "台区名称", Width: 50},
		//{Field: "FeederId", Title: "馈线ID", Width: 50},
		//{Field: "FeederName", Title: "馈线名称", Width: 50},
		{Field: "EquipmentProp", Title: "设备属性", Width: 50},
		{Field: "TimeStr", Title: "时间", Width: 50},
		{Field: "Value", Title: "值", Width: 50},
	}})
	return excel.Export(ctx.(*gin.Context), recordDataVOList, fileName)
}

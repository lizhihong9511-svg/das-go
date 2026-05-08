package dataquery

import (
	"context"
	"git.utapp.cn/das-go/internal/das-config-server/api/dataquery_api"
	"git.utapp.cn/das-go/internal/das-config-server/service/srv_interface"
	"git.utapp.cn/das-go/internal/das-config-server/store/constant_cache"
	"git.utapp.cn/das-go/internal/das-config-server/utils"
	"git.utapp.cn/das-go/internal/pkg/datasource"
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/log"
	"gorm.io/gorm"
)

type historyService struct {
	dasConfigSrv srv_interface.Service
	db           *gorm.DB
}

func (h *historyService) GetHistoryDataByCondition(ctx context.Context, table string, mridList []string, startOfDayTimestamp int64, endOfDayTimestamp int64) ([]*dataquery_api.HistoryRecord, error) {
	var records []*dataquery_api.HistoryRecord

	query := h.db.WithContext(ctx).
		Table(table)

	// NO IN 条件
	if len(mridList) > 0 {
		query = query.Where("`NO` IN ?", mridList)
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
	rightDate := h.getRightDate(tableNameList, beginDay)
	rightDateAfter := h.getRightDate(tableNameList, endDay)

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
		Select("\"NO\"")

	// 时间范围条件
	if startTime > 0 && endTime > 0 {
		query = query.Where("report_time BETWEEN ? AND ?", startTime, endTime)
	}

	// 属性条件
	if prop != "" {
		query = query.Where("prop = ?", prop)
	}

	// 分组去重
	query = query.Group("\"NO\"")

	// 执行查询
	err := query.Pluck("\"NO\"", &noList).Error
	if err != nil {
		return nil, err
	}

	return noList, nil
}

// getRightDate 获取正确的表日期
// 递归查找小于等于 todayString 的最大表日期
func (h *historyService) getRightDate(tableNameList []string, todayString string) string {
	return h.getRightDateRecursive(tableNameList, todayString, 0)
}

// getRightDateRecursive 递归查找表日期
func (h *historyService) getRightDateRecursive(tableNameList []string, todayString string, count int) string {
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
	return h.getRightDateRecursive(tableNameList, yesterday, count)
}

// NewHistoryService 创建服务实例
func NewHistoryService(dasConfigSrv srv_interface.Service) srv_interface.HistoryService {
	db, _ := datasource.GetDataSourceManager().GetInstance("history")
	return &historyService{
		dasConfigSrv: dasConfigSrv,
		db:           db,
	}
}

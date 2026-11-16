package service

import (
	"context"
	"git.utapp.cn/das-go/internal/das-config-server/api"
	"git.utapp.cn/das-go/internal/das-config-server/api/alarm_mq"
	"git.utapp.cn/das-go/internal/das-config-server/api/alarm_rpc"
	"git.utapp.cn/das-go/internal/das-config-server/common"
	"git.utapp.cn/das-go/internal/das-config-server/enums/alarm_info_code"
	"git.utapp.cn/das-go/internal/das-config-server/model/das-yfk/t_history_alarm"
	"git.utapp.cn/das-go/internal/das-config-server/service/srv_interface"
	"git.utapp.cn/das-go/internal/das-config-server/store"
	"git.utapp.cn/das-go/internal/das-config-server/utils"
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/log"
	"github.com/gin-gonic/gin"
)

type historyAlarmService struct {
	repo        store.HistoryAlarmRepository
	srv         srv_interface.Service
	sendMQUtil  *utils.SendMQUtil
	idGenerator *utils.Snowflake53Generator
}

func newHistoryAlarmService(srv srv_interface.Service) srv_interface.HistoryAlarmService {
	return &historyAlarmService{
		repo:        srv.Store().HistoryAlarmRepository(),
		srv:         srv,
		sendMQUtil:  utils.NewSendMQUtil(),
		idGenerator: utils.NewSnowflake53Generator(1),
	}
}

// Page 根据时间范围和厂站ID分页查询历史告警
func (s *historyAlarmService) Page(c *gin.Context, stationMrid string, beginTimestamp, endTimestamp, page, rows int64) ([]*t_history_alarm.THistoryAlarm, int64, error) {
	res, total, err := s.repo.Page(c, stationMrid, beginTimestamp, endTimestamp, page, rows)
	if err != nil {
		return []*t_history_alarm.THistoryAlarm{}, 0, err
	}
	return res, total, nil
}

// PageByMrids 根据条件分页查询历史告警
func (s *historyAlarmService) PageByMrids(c *gin.Context, realAlarm *api.StatisticsDetailRealAlarmReqPage) ([]*t_history_alarm.THistoryAlarm, int64, error) {
	return s.repo.PageByMrids(c, realAlarm)
}

// GetRealTimeAlarmTotal 获取实时告警统计（批量查询）
func (s *historyAlarmService) GetRealTimeAlarmTotal(c *gin.Context, mridList []string, startOfDayTimestamp, endOfDayTimestamp, startOfWeekTimestamp, endOfWeekTimestamp, startOfMonthTimestamp, endOfMonthTimestamp, startOfYearTimestamp, endOfYearTimestamp int64) (*api.RealAlarmTotal, error) {
	return s.repo.GetRealTimeAlarmTotal(c, mridList, startOfDayTimestamp, endOfDayTimestamp, startOfWeekTimestamp, endOfWeekTimestamp, startOfMonthTimestamp, endOfMonthTimestamp, startOfYearTimestamp, endOfYearTimestamp)
}

// GetRealTimeAlarm 查询用户实时告警数据（分页）
func (s *historyAlarmService) GetRealTimeAlarm(c *gin.Context, mridList []string, page, rows int64) ([]*t_history_alarm.THistoryAlarm, int64, error) {
	if len(mridList) == 0 {
		return []*t_history_alarm.THistoryAlarm{}, 0, nil
	}
	return s.repo.GetRealTimeAlarm(c, mridList, page, rows)
}

// QueryHistoryAlarmByDeviceMrid 根据设备MRID列表分页查询历史告警
func (s *historyAlarmService) QueryHistoryAlarmByDeviceMrid(c *gin.Context, deviceMridList []string, page, rows int64) ([]*t_history_alarm.THistoryAlarm, int64, error) {
	return s.repo.QueryHistoryAlarmByDeviceMrid(c, deviceMridList, page, rows)
}

// QueryHistoryAlarmListByFeederId 根据馈线ID查询历史告警列表
func (s *historyAlarmService) QueryHistoryAlarmListByFeederId(c *gin.Context, feederId, beginTime, endTime string) ([]*t_history_alarm.THistoryAlarm, error) {
	return s.repo.QueryHistoryAlarmListByFeederId(c, feederId, beginTime, endTime)
}

func (s *historyAlarmService) QueryHistoryAlarm(c *gin.Context, page, size int64, startTime, endTime, subregionMrid, feederMrid, stationMrid string) ([]*t_history_alarm.THistoryAlarm, error) {
	return s.repo.QueryHistoryAlarm(c, page, size, startTime, endTime, subregionMrid, feederMrid, stationMrid)
}

// CountByEquipmentMridsAndState 根据设备MRID列表和状态统计告警数量
func (s *historyAlarmService) CountByEquipmentMridsAndState(c *gin.Context, equipmentMrids []string, state int) (int64, error) {
	return s.repo.CountByEquipmentMridsAndState(c, equipmentMrids, state)
}

// PageByEquipmentMridsAndState 根据设备MRID列表和状态分页查询告警
func (s *historyAlarmService) PageByEquipmentMridsAndState(c *gin.Context, equipmentMrids []string, state int, page, rows int64) ([]*t_history_alarm.THistoryAlarm, int64, error) {
	return s.repo.PageByEquipmentMridsAndState(c, equipmentMrids, state, page, rows)
}

// GetHistoryAlarm 根据条件查询历史告警

// GetHistoryAlarmByCondition 根据条件查询告警历史记录,告警分析页面专用
func (s *historyAlarmService) GetHistoryAlarmByCondition(c *gin.Context, historyAlarmCondition *api.HistoryAlarmCondition) ([]*t_history_alarm.THistoryAlarm, int64, error) {
	return s.repo.GetHistoryAlarmByCondition(c, historyAlarmCondition)
}

// GetHistoryAlarmByIds 根据id列表查询历史告警记录
func (s *historyAlarmService) GetHistoryAlarmByIds(c *gin.Context, ids []string, page, size int) ([]*t_history_alarm.THistoryAlarm, int64, error) {
	return s.repo.GetHistoryAlarmByIds(c, ids, page, size)
}

// GetHistoryAlarmByMrids 根据条件查询告警历史记录,统计告警明细页面专用
func (s *historyAlarmService) GetHistoryAlarmByMrids(c *gin.Context, statisticsDetailRealAlarmVO *api.StatisticsDetailRealAlarmVO, page, size int) ([]*t_history_alarm.THistoryAlarm, int64, error) {
	return s.repo.GetHistoryAlarmByMrids(c, statisticsDetailRealAlarmVO, page, size)
}

// GetStatistisc 根据统计点的mrid查询统计告警明细记录,C端要获取统计明细专用
func (s *historyAlarmService) GetStatistisc(c *gin.Context, detailDto *api.StatisticsDetailDto) ([]*api.HistoryAlarmVO, int64, error) {
	return s.repo.GetStatistisc(c, detailDto)
}

// QueryHistoryAlarmPage 分页查询历史告警-配网
func (s *historyAlarmService) QueryHistoryAlarmPage(c *gin.Context, alarmRequest *api.AlarmRequest) ([]*api.HistoryAlarmVO, int64, error) {
	return s.repo.QueryHistoryAlarmPage(c, alarmRequest)
}

// GetByConditionForSOE SOE 统一历史专用：固定 page=1，取前 limit 条。
//
// limit 由 unifiedHistoryService 按 need = pageIndex*pageSize 传入（已与
// SOEMergeLimitAlarm 取 min）。为什么不复用 QueryHistoryAlarmPage 让 caller 直接
// 传 pageSize？
//  1. 统一收口在此，防止其他业务误传超大 pageSize 把内存打爆；
//  2. 表达"这是给 SOE 聚合用的内部入口"的意图。
//
// 返回的 total 是过滤条件命中的真实总数（用于 SOE 汇总 total），不是拉取条数。
func (s *historyAlarmService) GetByConditionForSOE(c *gin.Context, src *api.AlarmRequest, limit int64) ([]*api.HistoryAlarmVO, int64, error) {
	if limit <= 0 {
		return []*api.HistoryAlarmVO{}, 0, nil
	}
	if limit > SOEMergeLimitAlarm {
		limit = SOEMergeLimitAlarm
	}
	// 拷贝一份，避免污染调用方
	req := *src
	req.PageIndex = 1
	req.PageSize = int(limit)
	return s.repo.QueryHistoryAlarmPage(c, &req)
}

// GetAlarmByPowerId 根据电源ID获取告警信息
func (s *historyAlarmService) GetAlarmByPowerId(c *gin.Context, pageIndex, pageSize int, id string) ([]*api.HistoryAlarmVO, int64, error) {
	return s.repo.GetAlarmByPowerId(c, pageIndex, pageSize, id)
}

// ConfirmAlarm 告警确认
func (s *historyAlarmService) ConfirmAlarm(c *gin.Context, alarmConfirmVO *api.AlarmConfirmVO) (bool, error) {
	return s.repo.ConfirmAlarm(c, alarmConfirmVO)
}

// GetRealTimeAlarmByMridList 用户侧设备实时告警列表
func (s *historyAlarmService) GetRealTimeAlarmByMridList(c *gin.Context, mridList []string) ([]*t_history_alarm.THistoryAlarm, error) {
	return s.repo.GetRealTimeAlarmByMridList(c, mridList)
}

// GetHistoryAlarm 根据条件查询历史告警
// 对应Java: getHistoryAlarm
func (s *historyAlarmService) GetHistoryAlarm(c *gin.Context, getHistoryAlarmInfo *api.GetHistoryAlarmInfo) *alarm_rpc.RcvHistoryAlarmInfo {
	rcvHistoryAlarmInfo := &alarm_rpc.RcvHistoryAlarmInfo{}

	// 查询结构体为空退出
	if getHistoryAlarmInfo == nil {
		log.Errorf("getHistoryAlarm param error: %+v", getHistoryAlarmInfo)
		return nil
	}

	// 查询条件为空退出
	conditionInfo := getHistoryAlarmInfo.Data
	if conditionInfo == nil {
		log.Errorf("getHistoryAlarm param error: %+v", getHistoryAlarmInfo)
		return nil
	}

	var allCount int64 = 0
	var historyAlarms []*t_history_alarm.THistoryAlarm

	// 从Repository查询数据
	historyAlarms, allCount, _ = s.GetHistoryAlarmFromRepo(c, getHistoryAlarmInfo)

	// 组合历史告警消息
	s.comboxHistoryAlarmMessage(historyAlarms, rcvHistoryAlarmInfo)

	// 设置返回数据
	if rcvHistoryAlarmInfo.Data != nil {
		if conditionInfo.Page != nil && conditionInfo.PageItem != nil {
			rcvHistoryAlarmInfo.Data.Page = conditionInfo.Page
			rcvHistoryAlarmInfo.Data.PageItem = conditionInfo.PageItem
		}
		rcvHistoryAlarmInfo.Data.AllCount = &allCount
		rcvHistoryAlarmInfo.Data.BeginTime = conditionInfo.BeginTime
		rcvHistoryAlarmInfo.Data.EndTime = conditionInfo.EndTime
		rcvHistoryAlarmInfo.Data.PointCombo = conditionInfo.PointCombo
		rcvHistoryAlarmInfo.Data.StationMridList = conditionInfo.StationMridList
	}

	// 设置返回消息头
	if getHistoryAlarmInfo.Code != nil {
		// 将string转换为AlarmInfoCode
		code := alarm_info_code.AlarmInfoCode{Code: *getHistoryAlarmInfo.Code}
		rcvHistoryAlarmInfo.Code = &code
	}
	rcvHistoryAlarmInfo.Result = common.SUCCEED

	now := utils.GetMillisecond()
	rcvHistoryAlarmInfo.Time = &now

	return rcvHistoryAlarmInfo
}

// GetHistoryAlarmFromRepo 从Repository查询历史告警（内部使用）
func (s *historyAlarmService) GetHistoryAlarmFromRepo(c *gin.Context, getHistoryAlarmInfo *api.GetHistoryAlarmInfo) ([]*t_history_alarm.THistoryAlarm, int64, error) {
	return s.repo.GetHistoryAlarm(c, getHistoryAlarmInfo)
}

// comboxHistoryAlarmMessage 组合历史告警消息
func (s *historyAlarmService) comboxHistoryAlarmMessage(list []*t_history_alarm.THistoryAlarm, rcvHistoryAlarmInfo *alarm_rpc.RcvHistoryAlarmInfo) {
	if rcvHistoryAlarmInfo == nil {
		log.Errorf("ComboxHistoryAlarmMessage param null: %+v", rcvHistoryAlarmInfo)
		return
	}

	if len(list) == 0 {
		returnData := &alarm_rpc.ReturnData{}
		rcvHistoryAlarmInfo.Data = returnData
		return
	}

	// 定义字段名列表
	filed := []*string{
		ptrString("id"),
		ptrString("stationMrid"),
		ptrString("mrid"),
		ptrString("mridType"),
		ptrString("time"),
		ptrString("value"),
		ptrString("state"),
		ptrString("type"),
		ptrString("level"),
		ptrString("content"),
		ptrString("ackFlag"),
		ptrString("ackTime"),
		ptrString("ackUser"),
		ptrString("extend"),
		ptrString("equipmentMrid"),
		ptrString("professionType"),
	}

	// 构建值列表
	arrayList := make([][]interface{}, 0, len(list))
	for _, alarmInfo := range list {
		objects := make([]interface{}, 16)

		objects[0] = alarmInfo.Id
		objects[1] = alarmInfo.StationMrid
		objects[2] = alarmInfo.Mrid
		objects[3] = alarmInfo.MridType
		objects[4] = alarmInfo.Time
		objects[5] = alarmInfo.Value
		objects[6] = alarmInfo.State
		objects[7] = alarmInfo.Type
		objects[8] = alarmInfo.Level
		objects[9] = alarmInfo.Content
		objects[10] = alarmInfo.AckFlag
		objects[11] = alarmInfo.AckTime
		objects[12] = alarmInfo.AckUser
		objects[13] = alarmInfo.Extend
		objects[14] = alarmInfo.EquipmentMrid
		objects[15] = alarmInfo.ProfessionType

		arrayList = append(arrayList, objects)
	}

	returnData := &alarm_rpc.ReturnData{
		Filed: filed,
		Value: arrayList,
	}
	rcvHistoryAlarmInfo.Data = returnData
}

// ptrString 字符串指针辅助函数
func ptrString(s string) *string {
	return &s
}

// getIntValue 安全获取int值
func getIntValue(ptr *int, defaultValue int) int {
	if ptr == nil {
		return defaultValue
	}
	return *ptr
}

// getInt64Value 安全获取int64值
func getInt64Value(ptr *int64, defaultValue int64) int64 {
	if ptr == nil {
		return defaultValue
	}
	return *ptr
}

// getStringValue 安全获取string值
func getStringValue(ptr *string, defaultValue string) string {
	if ptr == nil {
		return defaultValue
	}
	return *ptr
}

// QueryHistoryAlarmByDeviceMridEx 根据设备MRID列表分页查询历史告警(重载方法)
func (s *historyAlarmService) QueryHistoryAlarmByDeviceMridEx(c *gin.Context, objectPage interface{}, deviceMridList []string) ([]*t_history_alarm.THistoryAlarm, int64, error) {
	return s.repo.QueryHistoryAlarmByDeviceMridEx(c, objectPage, deviceMridList)
}

// SendSaveHistoryAlarm 发送历史告警消息
// 对应Java: sendSaveHistoryAlarm
func (s *historyAlarmService) SendSaveHistoryAlarm(alarmData *alarm_mq.AlarmData) {
	if alarmData == nil {
		log.Error("sendSaveHistoryAlarm param is null")
		return
	}

	// 将AlarmData转换为THistoryAlarm实体
	historyAlarm := &t_history_alarm.THistoryAlarm{
		Type:                alarmData.AlarmType,
		MridType:            alarmData.MridType,
		MeasureType:         alarmData.MeasureType,
		Mrid:                alarmData.Mrid,
		Time:                alarmData.Time,
		Content:             alarmData.Desc,
		AckFlag:             alarmData.AckFlag,
		AckUser:             alarmData.AckUser,
		AckTime:             alarmData.AckTime,
		Level:               alarmData.AlarmLevel,
		StationMrid:         alarmData.StationMrid,
		Value:               alarmData.AlarmValue,
		State:               alarmData.AlarmState,
		Extend:              alarmData.Extend,
		EquipmentMrid:       alarmData.EquipmentMrid,
		SecondEquipmentMrid: alarmData.SecondEquipmentMrid,
		ProfessionType:      alarmData.ProfessionType,
		// 20240620添加
		AreaMrid:      alarmData.AreaMrid,
		RegionMrid:    alarmData.RegionMrid,
		SubregionMrid: alarmData.SubregionMrid,
		// 20241021添加
		FeederMrid:    alarmData.FeederMrid,
		RadioAreaMrid: alarmData.RadioAreaMrid,
		EquipmentName: alarmData.EquipmentName,
		AlarmCategory: alarmData.AlarmCategory,
	}

	// 生成唯一ID
	id, err := s.idGenerator.NextID()
	if err != nil {
		log.Errorf("生成历史告警ID失败: %v", err)
		return
	}
	historyAlarm.Id = id

	// 如果SubregionMrid为空，根据EquipmentMrid查询设备信息获取SubregionMrid
	if historyAlarm.SubregionMrid == "" && historyAlarm.EquipmentMrid != "" {
		// 创建一个空的gin.Context用于查询
		ginCtx, _ := gin.CreateTestContext(nil)
		equipment, err := s.srv.Store().EquipmentRepository().GetById(ginCtx, historyAlarm.EquipmentMrid)
		if err != nil {
			log.Warnf("根据EquipmentMrid=%s查询设备信息失败: %v", historyAlarm.EquipmentMrid, err)
		} else if equipment != nil && equipment.SubregionMrid != nil {
			historyAlarm.SubregionMrid = *equipment.SubregionMrid
			log.Infof("从设备信息中获取SubregionMrid=%s (EquipmentMrid=%s)", historyAlarm.SubregionMrid, historyAlarm.EquipmentMrid)
		}
	}

	// 保存或更新历史告警
	ctx := context.Background()
	res, err := s.repo.SaveOrUpdate(ctx, historyAlarm)
	if err != nil || !res {
		log.Errorf("告警记录入库失败: %v", historyAlarm)
	}
}

// SendUpdateHistoryAlarmMqReqInfo 发送更新历史告警确认信息到MQ
// 对应Java: sendUpdateHistoryAlarmMqReqInfo
func (s *historyAlarmService) SendUpdateHistoryAlarmMqReqInfo(alarmMessageOperatorInfo *alarm_mq.AlarmMessageOperatorInfo) {
	if alarmMessageOperatorInfo == nil || alarmMessageOperatorInfo.Data == nil {
		log.Error("sendUpdateHistoryAlarmMqReqInfo param is null")
		return
	}

	// 安全获取操作时间和操作人
	operatTime := alarmMessageOperatorInfo.Data.Time
	operator := alarmMessageOperatorInfo.Data.Operator

	// 获取操作数据列表
	operatorDataList := alarmMessageOperatorInfo.Data.OperatorList
	if operatorDataList == nil {
		operatorDataList = []*alarm_mq.OperatorData{}
	}

	// 构建历史告警列表
	historyAlarmList := make([]*t_history_alarm.THistoryAlarm, 0, len(operatorDataList))
	for _, operatorData := range operatorDataList {
		if operatorData == nil {
			continue
		}
		temp := 1
		historyAlarm := &t_history_alarm.THistoryAlarm{
			AckFlag:       temp,
			AckUser:       operator,
			AckTime:       operatTime,
			Mrid:          operatorData.Mrid,
			MridType:      operatorData.MridType,
			Time:          operatorData.Time,
			RegionMrid:    operatorData.RegionMrid,
			SubregionMrid: operatorData.SubregionMrid,
		}
		historyAlarmList = append(historyAlarmList, historyAlarm)
	}

	// 构建MQ请求信息
	historyAlarmMqReqInfo := &alarm_mq.HistoryAlarmMqReqInfo{
		Code: common.CODE_UPDATE_HISTORY_ALARM_ACK,
		Data: historyAlarmList,
	}

	// 发送到MQ
	s.sendMQUtil.SendToMQ(historyAlarmMqReqInfo, common.HISTORY_ALARM, alarmMessageOperatorInfo)
}

// DeleteByTimeRange 根据时间范围删除历史告警记录
func (s *historyAlarmService) DeleteByTimeRange(ctx context.Context, beginTime, endTime int64) (int64, error) {
	return s.repo.DeleteByTimeRange(ctx, beginTime, endTime)
}

// CountByTimeRange 根据时间范围统计历史告警记录数量
func (s *historyAlarmService) CountByTimeRange(ctx context.Context, beginTime, endTime int64) (int64, error) {
	return s.repo.CountByTimeRange(ctx, beginTime, endTime)
}

// SaveOrUpdateBatch 批量保存或更新历史告警记录
// 对应Java: historyAlarmService.saveOrUpdateBatch(alarmDataList)
func (s *historyAlarmService) SaveOrUpdateBatch(ctx context.Context, alarmList []*t_history_alarm.THistoryAlarm) (bool, error) {
	if len(alarmList) == 0 {
		return true, nil
	}

	// 使用Repository的批量保存方法
	return s.repo.SaveOrUpdateBatch(ctx, alarmList)
}

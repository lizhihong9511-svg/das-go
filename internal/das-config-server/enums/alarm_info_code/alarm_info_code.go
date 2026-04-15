package alarm_info_code

// AlarmInfoCode 告警信息代码枚举
type AlarmInfoCode struct {
	Code string
}

// 预定义的告警信息代码枚举值
var (
	// 设置告警抑制
	SET_ALARM_INHIBITION    = AlarmInfoCode{Code: "AlarmInhibitionAdd"}
	CANCEL_ALARM_INHIBOTION = AlarmInfoCode{Code: "setAlarmInhibitionCancel"}
	SELECT_ALARM_INHIBITION = AlarmInfoCode{Code: "getInhibitionStatus"}
	// 告警抑制相关
	ALARM_INHIBITION_ADD    = AlarmInfoCode{Code: ""}
	ALARM_INHIBITION_DELETE = AlarmInfoCode{Code: "AlarmInhibitionDelete"}
	// 告警操作
	ALARM_OPERATOR_DELETE  = AlarmInfoCode{Code: "AlarmOperatorDelete"}
	ALARM_OPERATOR_CONFIRM = AlarmInfoCode{Code: "AlarmOperatorConfirm"}
	// 查询实时告警
	SELECT_REAL_ALARM = AlarmInfoCode{Code: "getRealAlarm"}
	// 分页查询实时告警-配网
	QUERY_REAL_ALARM_PAGE = AlarmInfoCode{Code: "queryRealAlarmPage"}
	// 分页查询历史告警-配网
	QUERY_HIS_ALARM_PAGE = AlarmInfoCode{Code: "queryHistoryAlarmPage"}
	// 查询统计告警-配网
	STATISTIC_ALARM = AlarmInfoCode{Code: "statisticAlarm"}
	// 根据条件查询统计告警-配网
	STATISTIC_ALARM_QUERY = AlarmInfoCode{Code: "statisticAlarmQuery"}
	// 告警确认-配网
	CONFIRM_ALARM = AlarmInfoCode{Code: "confirmAlarm"}
	// 查询台区异常数据-配网
	GET_ZONE_ERRORS = AlarmInfoCode{Code: "getZoneErrors"}
	// 获取某个设备的各种类型的点的最新的实时告警
	SELECT_REALT_ALARM_LASTONE_EQUIPMENT = AlarmInfoCode{Code: "getRealAlarmLastOneByEquipment"}
	// 单个告警确认
	SET_ALARM_ACK = AlarmInfoCode{Code: "setAlarmAck"}
	// 全部告警确认
	SET_All_ALARM_ACK = AlarmInfoCode{Code: "setAllAlarmAck"}
	// 单个告警清除
	SET_ALARM_DELETE = AlarmInfoCode{Code: "setAlarmDelete"}
	// 全部告警清除
	SET_All_ALARM_DELETE = AlarmInfoCode{Code: "setAllAlarmDelete"}

	// 历史告警
	SELECT_HIS_ALARM = AlarmInfoCode{Code: "getHistoryAlarm"}
	// 分页页面用,历史告警
	SELECT_HIS_ALARM_CONDITION = AlarmInfoCode{Code: "getHistoryAlarmByCondition"}
	// 获取历史告警根据mrid列表,用于告警明细
	SELECT_HIS_ALARM_BY_MRIDS = AlarmInfoCode{Code: "getHistoryAlarmByMrids"}
	// 获取历史告警根据id列表
	SELECT_HIS_ALARM_BY_IDS = AlarmInfoCode{Code: "getHistoryAlarmByIds"}
	// 告警规则
	SELECT_ALARM_RULE = AlarmInfoCode{Code: "getHistoryRule"}
	// 告警语音
	ALARM_VOICE = AlarmInfoCode{Code: "AlarmVoiceEvent"}
	// 告警短信
	ALARM_SMS = AlarmInfoCode{Code: "AlarmSmsEvent"}
	// 告警联动
	ALARM_JOIN_CTRL = AlarmInfoCode{Code: "AlmJoinCtrlEvent"}
	// 告警推送
	ALARM_PUSH = AlarmInfoCode{Code: "AlarmEvent"}
	// 获取告警统计明细
	SELECT_STATISTICS_DETAIL = AlarmInfoCode{Code: "getStatisticsDetail"}
	// 查询基础告警
	GET_PAGE_BASIC_ALARM = AlarmInfoCode{Code: "getPageBasicAlarm"}
)

// GetAlarmInfoCodeByCode 通过代码获取匹配的枚举
func GetAlarmInfoCodeByCode(code string) *AlarmInfoCode {
	enumValues := []AlarmInfoCode{
		SET_ALARM_INHIBITION,
		CANCEL_ALARM_INHIBOTION,
		SELECT_ALARM_INHIBITION,
		ALARM_INHIBITION_ADD,
		ALARM_INHIBITION_DELETE,
		ALARM_OPERATOR_DELETE,
		ALARM_OPERATOR_CONFIRM,
		SELECT_REAL_ALARM,
		QUERY_REAL_ALARM_PAGE,
		QUERY_HIS_ALARM_PAGE,
		STATISTIC_ALARM,
		STATISTIC_ALARM_QUERY,
		CONFIRM_ALARM,
		GET_ZONE_ERRORS,
		SELECT_REALT_ALARM_LASTONE_EQUIPMENT,
		SET_ALARM_ACK,
		SET_All_ALARM_ACK,
		SET_ALARM_DELETE,
		SET_All_ALARM_DELETE,
		SELECT_HIS_ALARM,
		SELECT_HIS_ALARM_CONDITION,
		SELECT_HIS_ALARM_BY_MRIDS,
		SELECT_HIS_ALARM_BY_IDS,
		SELECT_ALARM_RULE,
		ALARM_VOICE,
		ALARM_SMS,
		ALARM_JOIN_CTRL,
		ALARM_PUSH,
		SELECT_STATISTICS_DETAIL,
		GET_PAGE_BASIC_ALARM,
	}

	for _, s := range enumValues {
		if s.Code == code {
			return &s
		}
	}
	return nil
}

// GetCode 获取代码
func (e *AlarmInfoCode) GetCode() string {
	return e.Code
}

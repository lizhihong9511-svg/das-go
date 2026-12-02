package constant

/**
 * @author wangshuo1
 * @time 2026/5/22 15:39
 * @desc
 * @version 1.0
 */

const (
	REAL_TIME_STATE = "RealTimeState"
	FUTURE_STATE    = "FutureState"

	EQUIPMENT_BK  = "Breaker"
	EQUIPMENT_LS  = "ACLineSegment"
	EQUIPMENT_BS  = "BusbarSection"
	EQUIPMENT_SW  = "LoadBreakSwitch"
	EQUIPMENT_DC  = "Disconnector"
	EQUIPMENT_GDC = "GroundDisconnector"
	EQUIPMENT_PT  = "PowerTransformer"

	FA_TERMINAL_ACTIVE = "iot:device:active:"

	FA_RECORD                    = "t_fa_recd:"
	FA_RECORD_LIST               = "t_fa_recd:list"
	FA_AREA_AREAINFO             = "t_fa_Area_AreaInfo:"
	FA_AREA_ALLLSONLINE          = "t_fa_area_alllsonline"
	FA_CONTROL_FAILDEV           = "t_fa_control_faildev:"
	FA_CONTROL_FAILSUDEV         = "t_fa_control_failsudev:"
	FA_EXECUTE_TYPE              = "t_fa_execute_type:"
	FA_KEEP_BEFORE               = "t_fa_keep_before:"
	FA_LOCK_DEALFEEDS            = "t_fa_lock_dealfeeds"
	FA_DEV_ALLSWITCHDTO          = "t_fa_dev_allSwitchDTO:"
	FA_DEV_PARENTMAP             = "t_fa_dev_parentMap:"
	FA_DEV_NODES                 = "t_fa_dev_nodes:"
	YX_DATA_PREFIX_KEY           = "t_fa_yx_data:"
	FA_JUDGE_SIGNAL              = "t_fa_judge:"
	FA_LOAD_TRANSFER_DELAY_RETRY = "t_fa_load_transfer_delay_retry"
	FA_Isolation_LoadShiftINFO   = "t_fa_Isolation_LoadShiftInfo:"

	FA_PRO_OCCURE    = "FA_PRO_OCCURE"
	FA_PRO_JUDGE     = "FA_PRO_JUDGE"
	FA_PRO_INSULATE  = "FA_PRO_INSULATE"
	FA_PRO_UPRECOVER = "FA_PRO_UPRECOVER"
	FA_PRO_DORECOVER = "FA_PRO_DORECOVER"
	FA_PRO_ZIYU      = "FA_PRO_ZIYU"

	LOAD_SECTION_REDIS_KEY_PREFIX = "load:section:"

	BreakerType = 10007

	AccidentGeneral   = 10006 //量测类型（主站配置的）事故总
	OverCurrent       = 10008 //量测类型（主站配置的）过流
	InstantaneousTrip = 10009 //量测类型（主站配置的）速断
	ZeroSequence      = 10010 //量测类型（主站配置的）零序
	Grounding         = 10011 //量测类型（主站配置的）接地

	FaRecordStateTemp    = 1
	FaRecordStateJudge   = 2
	FaRecordStateAuto    = 3
	FaRecordStateRecover = 4
	FaRecordStateAll     = 5
	FaRecordStateEnd     = 6

	FA_LOAD_TRANSFER_SCHEME = "FA_LOAD_TRANSFER_SCHEME"

	FAULTOCCURE  = "FAULTOCCURE"
	FAULTJUDGE   = "FAULTJUDGE"
	DOINSULATE   = "DOINSULATE"
	UPRECOVER    = "UPRECOVER"
	DOWNRECOVER  = "DOWNRECOVER"
	ZIYUEND      = "ZIYUEND"
	UPINSULATE   = "UPINSULATE"
	FAULTRELEASE = "FAULTRELEASE"

	PTOC_Op_I_Putoperation = "PTOC_Op_I_Putoperation"

	YXConsumerGroup     = "FA_YX_CHANGE_CONSUMER_GROUP"   // 遥信变位消息监听消费者组
	YXConsumerGroupSave = "FA_YX_CHANGE_CONSUMER_GROUP_3" // 保存遥信变位消息内容

	FaultYxChangeTopic = "ZNYFK_DTCHG.YXCHG" // 遥信变位消息监听topic

)

// FaTagList 禁止故障启动/隔离的挂牌类型名称列表（对齐 Java FaConstants.taglist）
var FaTagList = []string{"检修牌", "接地牌", "禁止操作牌", "试验牌", "故障牌", "警告牌", "危险牌"}

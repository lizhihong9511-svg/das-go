package config

import (
	"github.com/spf13/viper"
)

// 任务提交器相关配置
const (
	// 默认任务队列大小与 worker 数量
	DefaultTaskQueueSize   = 100 // 任务队列缓冲容量
	DefaultTaskWorkerCount = 20  // 同时执行任务的 worker 数量
)

// GetTaskQueueSize 获取任务队列大小（支持通过 yaml 配置覆盖）
// 配置项：control.task-queue-size
func GetTaskQueueSize() int {
	if v := viper.GetInt("control.task-queue-size"); v > 0 {
		return v
	}
	return DefaultTaskQueueSize
}

// GetTaskWorkerCount 获取任务执行 worker 数量（支持通过 yaml 配置覆盖）
// 配置项：control.task-worker-count
func GetTaskWorkerCount() int {
	if v := viper.GetInt("control.task-worker-count"); v > 0 {
		return v
	}
	return DefaultTaskWorkerCount
}

// 控制常量定义
const (
	// 权限定义
	PermissionYfkControlYk       = "/yfk/control/yk"       // 遥控权限
	PermissionYfkControlYt       = "/yfk/control/yt"       // 遥调权限
	PermissionYfkControlManset   = "/yfk/control/manset"   // 人工置数权限
	PermissionYfkControlHangtag  = "/yfk/control/hangtag"  // 挂牌权限
	PermissionYfkControlSetpoint = "/yfk/control/setpoint" // 设点权限
	PermissionYfkControlAudit    = "/yfk/control/audit"    // 遥控审批权限

	// MQ主题定义
	MqTopicControlRequest  = "ZNYFK_CONTROL_REQUEST"     // 用于界面发送控制请求时的主题
	MqTopicControlRespond  = "ZNYFK_CONTROL_RESPOND"     // 用于控制服务发送控制回应给客户端时的主题
	MqTopicJoinCtrlRequest = "ZNYFK_JOINCTRL"            // 控制服务发消息给联动服务时的主题
	MqTopicDataProcRequest = "ZNYFK_DATASERVICE_REQUEST" // 控制服务发消息给数据处理服务时的主题
	MqTopicDataProcRespond = "ZNYFK_DATASERVICE_RESPOND" // 控制服务发消息给数据处理服务时的主题
	MqTopicHistoryRequest  = "ZNYFK_HISTORY"             // 控制服务发消息历史服务时的主题

	// MQ标签定义
	MqTagControl     = "CONTROL"
	MqTagSetpoint    = "SETPOINT" // 设点值
	MqTagManset      = "MANSET"   // 人工置数
	MqTagHangtag     = "HANGTAG"
	MqTagOperate     = "OPERATE"     // 操作记录
	MqTagFangwu      = "FANGWU"      // 防误
	MqTagBingkong    = "BINGKONG"    // 程并控
	MqTagPwcall      = "PWCALL"      // 配网总召
	MqTagPwparam     = "PWPARAM"     // 配网参数查询设置相关
	MqTagManualreset = "MANUALRESET" // 手动复归

	// MQTT主题定义
	MqttTopicZNYFKAcqYkReq   = "ZNYFK_ACQ_YKREQ"   // 前置采集网关与上层应用交互的遥控命令下发
	MqttTopicZNYFKAcqYkRsp   = "ZNYFK_ACQ_YKRSP"   // 前置采集网关与上层应用交互的遥控应答
	MqttTopicZNYFKAcqCallReq = "ZNYFK_ACQ_CALLREQ" // 总召请求命令下发到前置采集网关
	MqttTopicZNYFKAcqCallRsp = "ZNYFK_ACQ_CALLRSP" // 前置采集网关上送总召响应命令
	MqttTopicZNYFKAcqDown    = "ZNYFK_ACQ_DOWN"    // 前置采集网关与上层应用交互的命令下发
	MqttTopicZNYFKAcqUp      = "ZNYFK_ACQ_UP"      // 前置采集网关与上层应用交互的命令应答

	// 时间相关常量
	WaitResultEachSleepTimeMs = 100 // 等待操作结果时sleep时间间隔(毫秒)

	// 超时时间定义（秒）
	AcqYkTimeout        = 20                // 遥控预置超时时间(秒)
	AcqYkTimeoutSelect  = AcqYkTimeout      // 遥控预置超时时间(秒)
	AcqYkTimeoutExecute = AcqYkTimeout + 10 // 遥控执行超时时间(秒)，包括检查关联点状态值的超时时间
	AcqYkTimeoutCancel  = AcqYkTimeout      // 取消操作超时时间(秒)
	DataProcYKTimeout   = 10                // 下发到数据处理服务的操作超时时间(秒)
	YkTimeoutEachStep   = 3                 // 遥控操作每次递增增加的时间

	// 全流程遥控操作超时时间(秒)
	YKTimeoutSelect      = AcqYkTimeoutSelect + YkTimeoutEachStep  // 全流程遥控预置超时时间
	YKTimeoutExecute     = AcqYkTimeoutExecute + YkTimeoutEachStep // 全流程遥控执行超时时间
	YKTimeoutDirectCtrl  = YKTimeoutSelect + YKTimeoutExecute      // 全流程直接控制（预置+执行)超时时间
	YKTimeoutManset      = DataProcYKTimeout + YkTimeoutEachStep   // 全流程人工置数超时时间
	YKTimeoutCancel      = AcqYkTimeoutCancel + YkTimeoutEachStep  // 全流程取消操作超时时间
	YKTimeoutHangtag     = YKTimeoutManset                         // 全流程挂牌超时时间
	YKTimeoutSetpoint    = AcqYkTimeout + YkTimeoutEachStep        // 设置点超时时间
	YKTimeoutFw          = AcqYkTimeout + YkTimeoutEachStep        // 防误默认超时时间
	YKTimeoutManualreset = DataProcYKTimeout + YkTimeoutEachStep   // 全流程手动复归超时时间

	YkSelectNextStepMaxWaitTime = 30  // 遥控预置成功后,等待下一步遥控执行命令最大等待时间(秒)
	TimeoutRangeMin             = 5   // 遥控超时最小值(秒)
	TimeoutRangeMax             = 300 // 遥控超时最大值(秒)

	// 遥控命令码
	YkCodeYkReq              = "YKReq"       // 遥控请求(包含：取消, 预置(预置),执行,)
	YkCodeYkCon              = "YKCon"       // 遥控请求确认
	YkCodeYkRsp              = "YKRsp"       // 遥控响应
	YkCodeMansetReq          = "MansetReq"   // 人工置数请求
	YkCodeMansetRsp          = "MansetRsp"   // 人工置数响应
	YkCodeHangtagReq         = "HangTagReq"  // 挂牌请求
	YkCodeHangtagRsp         = "HangTagRsp"  // 挂牌响应
	YkCodeSetpointReq        = "SetpointReq" // 设点请求
	YkCodeSetpointRsp        = "SetpointRsp" // 设点响应
	YkCodeYtReq              = "YTReq"       // 遥调请求(包含：取消, 预置(预置),执行,)
	YkCodeYtRsp              = "YTRsp"       // 遥调响应
	YkCodeJoinCtrl           = "JoinCtrl"
	YkCodeFwReq              = "FWReq"               // 防误请求
	YkCodeFwRsp              = "FWRsp"               // 防误响应
	YkCodeBingkongReq        = "BingKongReq"         // 并控请求
	YkCodeBingkongRsp        = "BingKongRsp"         // 并控响应
	YkCodePwCallYxReq        = "PWCallYXReq"         // 配网遥信总召请求
	YkCodePwCallYxRsp        = "PWCallYXRsp"         // 配网遥信总召响应
	YkCodePwCallYcReq        = "PWCallYCReq"         // 配网遥测总召请求
	YkCodePwCallYcRsp        = "PWCallYCRsp"         // 配网遥测总召响应
	YkCodePwParamGetReq      = "PWParamGetReq"       // 配网【参数查询】请求
	YkCodePwParamGetRsp      = "PWParamGetRsp"       // 配网【参数查询】响应
	YkCodePwParamSetReq      = "PWParamSetReq"       // 配网【参数设置】请求
	YkCodePwParamSetRsp      = "PWParamSetRsp"       // 配网【参数设置】响应
	YkCodePwParamActivateReq = "PWParamActivateReq"  // 配网【参数激活】请求
	YkCodePwParamActivateRsp = "PWParamActivateRsp"  // 配网【参数激活】响应
	YkCodePwParamCancelReq   = "PWParamCancelReq"    // 配网【撤销参数设置】请求
	YkCodePwParamCancelRsp   = "PWParamCancelRsp"    // 配网【撤销参数设置】响应
	YkCodeManualresetReq     = "AlarmManualResetReq" // 告警手动复归请求
	YkCodeManualresetRsp     = "AlarmManualResetRsp" // 告警手动复归响应
	YkCodeGetHistoryOperate  = "getHistoryOperate"
	YkCodeSendDirectCtrl     = "sendDirectCtrlCmd"

	// 标记定义
	FlagUnuse   = 0  // 不启用标记
	FlagUse     = 1  // 启用标记
	InvalidData = -1 // 无效数据

	// Redis键定义
	RedisKeyYkLockInfo                     = "t_tmp_yk_lockinfo"                           // 遥控点锁信息
	RedisKeyTScadaYx                       = "t_scada_yx"                                  // 遥信配置信息
	RedisKeyTScadaYc                       = "t_scada_yc"                                  // 遥测配置信息
	RedisKeyTScadaYk                       = "t_scada_yk"                                  // 遥控配置信息
	RedisKeyTScadaTwoYk                    = "t_scada_two_yk"                              // 双遥控配置信息
	RedisKeyTScadaDd                       = "t_scada_dd"                                  // 电度配置信息
	RedisKeyTScadaCalculation              = "t_calculation"                               // 逻辑计算配置信息
	RedisKeyTScadaYkGlossary               = "t_scada_yk_glossary"                         // 遥控术语配置信息
	RedisKeyTScadaYxGlossary               = "t_scada_yx_glossary"                         // 遥信术语配置信息
	RedisKeyTScadaSet                      = "t_scada_set"                                 // 设点配置信息
	RedisKeyTScadaTag                      = "t_scada_tag"                                 // 挂牌配置信息
	RedisKeyTBaseEquipment                 = "t_base_equipment"                            // 设备信息
	RedisKeyTBaseStation                   = "t_base_station"                              // 厂站信息
	RedisKeyTBaseFeeder                    = "t_base_feeder"                               // 馈线信息
	RedisKeyYkAcqRspResult                 = "t_tmp_yk_acq_rsp_result"                     // 前置采集的遥控返回信息
	RedisKeyYkDataprocMansetRspResult      = "t_tmp_yk_dataproc_manset_rsp_result"         // 数据处理返回的人工置数信息
	RedisKeyYkDataprocHangtagRspResult     = "t_tmp_yk_dataproc_hangtag_rsp_result"        // 数据处理返回的挂牌信息
	RedisKeyFwAcqRspResult                 = "t_tmp_fw_acq_rsp_result"                     // 前置采集的防误返回信息
	RedisKeyYkDataprocManualresetRspResult = "t_tmp_yk_dataproc_manualreset_rsp_result"    // 数据处理返回的手动复归信息
	RedisKeyTmpPWResult                    = "t_tmp_peiwang_result"                        // 配网临时结果
	RedisKeyTmpControlResult               = "t_tmp_control_result"                        // 控制结果临时缓存
	RedisKeyPwcallAcqRspResult             = "t_tmp_pwcall_acq_rsp_result"                 // 前置采集的配网总召返回信息
	RedisKeyPwparamAcqRspResult            = "t_tmp_pwparam_acq_rsp_result"                // 前置采集的配网参数相关返回信息
	RedisKeyTmpPeiwangResult               = "t_tmp_peiwang_result"                        // 配网遥控结果临时缓存
	RedisKeyYxDt                           = "t_dt_yx"                                     // 遥信实时信息
	RedisKeyYcDt                           = "t_dt_yc"                                     // 遥测实时信息
	RedisKeyYkDt                           = "t_dt_yk"                                     // 遥控实时信息
	RedisKeySetDt                          = "t_dt_set"                                    // 设点实时信息
	RedisKeyDdDt                           = "t_dt_dd"                                     // 电度实时信息
	RedisKeyCalcDt                         = "t_dt_calc"                                   // 逻辑计算实时信息
	RedisKeyYkStatistics                   = "t_dt_statistics_yk"                          // 遥控实时统计表（总统计表）
	RedisKeyDtStatisticsStat               = "t_dt_statistics_stat"                        // 遥控实时统计表（总统计表）
	RedisKeyDtEquipment                    = "t_dt_equipment"                              // 实时设备信息
	RedisKeySysSettingYkExecuteTimeout     = "t_sys_setting:control_yk_execute_timeout"    // 系统设置表：遥控执行超时
	RedisKeySysSettingFwIsYjms             = "t_sys_setting:control_fw_is_yjms"            // 系统设置表：防误类型是否为应急模式
	RedisKeySysSettingChengBingkongFwFlag  = "t_sys_setting:control_chengbingkong_fw_flag" // 系统设置表：程并控防误校验标志

	// 任务相关常量
	MaxTaskExpireTime                = 3600 // 任务最大过期时间(秒)
	TmpResultExpireTime              = 120  // 临时结果在Redis中的过期时间(秒)，统一为两分钟
	YkAcqRspResultExpireTime         = 60   // 前置采集的遥控返回结果在内存库中过时时间(秒)
	YkDataprocessRspResultExpireTime = 60   // 数据处理服务的操作返回结果在内存库中过期时间(秒)
	FwAcqRspResultExpireTime         = 60   // 前置采集的防误返回结果在内存库中过期时间(秒)
	CallAcqRspResultExpireTime       = 60   // 前置采集的总召返回结果在内存库中过期时间(秒)

	// 其他常量
	SourceTypeCj           = 0 // 采集
	SourceTypeNotCj        = 1 // 非采集
	StatisticsStatFinish   = 1 // 统计服务已完成当天统计
	StatisticsStatNoFinish = 0 // 统计服务未完成当天统计

	// 遥控响应结果定义（与Java端保持一致）
	YKRspResultUnknown = -1 // 未知
	YKRspResultFailed  = 0  // 失败
	YKRspResultSuccess = 1  // 成功
	YKRspResultTimeout = 2  // 超时

	// MQ标签类型定义（别名）
	MQTagTypeControl     = MqTagControl
	MQTagTypeManset      = MqTagManset
	MQTagTypeHangtag     = MqTagHangtag
	MQTagTypeSetpoint    = MqTagSetpoint
	MQTagTypeFangwu      = MqTagFangwu
	MQTagTypePwcall      = MqTagPwcall
	MQTagTypePwparam     = MqTagPwparam
	MQTagTypeManualreset = MqTagManualreset
)

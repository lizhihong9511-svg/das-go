package util

import (
	"log"
	"os"
	"sync"

	conf "git.utapp.cn/das-go/internal/das-config-server/go-control/config"
	"git.utapp.cn/das-go/internal/das-config-server/go-control/model"
)

const (
	operatorJoinCtrl      = "@@JOINCTRL@@"
	operatorScheduledTask = "@@SCHEDULEDTASK@@"
	operatorDispatch      = "@@DISPATCH@@"
	operatorFault         = "@@FAULT@@"
	operatorTerminal      = "@@TERMINAL@@"
	operatorTopo          = "@@TOPO@@"
	operatorBlackStart    = "@@BLACK_START@@"
	operatorAutoBalance   = "@@AUTO_BALANCE@@"
)

// SystemOperatorPrefixes 系统操作者前缀白名单——全模块单一数据源(#7)。
// 此前 service/user_rpc_service.go 维护了第二份白名单且缺 @@BLACK_START@@,
// 两处口径不一致(黑启动系统消息会被误判);新增系统操作者只改本列表。
var SystemOperatorPrefixes = []string{
	operatorJoinCtrl,
	operatorScheduledTask,
	operatorDispatch,
	operatorFault,
	operatorTerminal,
	operatorTopo,
	operatorBlackStart,
	operatorAutoBalance,
}

// YKCommonUtil 遥控公共工具类
type YKCommonUtil struct {
	processID int // 缓存的进程ID
}

// CheckTwoYk 检测该点是否为双遥控点
func (u *YKCommonUtil) CheckTwoYk(ykCfg *model.TScadaYk, resultReason *model.YKResultReason) *model.TScadaYk {
	// TODO: 实现双遥控点检测逻辑
	// 检测遥控点是否为双遥控点，并返回相应的配置信息
	return ykCfg
}

// GetYkOperationDesc 根据遥控类型获取遥控操作描述
func (u *YKCommonUtil) GetYkOperationDesc(ykType int) string {
	switch model.YKReqType(ykType) {
	case model.Cancel:
		return "遥控取消"
	case model.Select:
		return "遥控预置"
	case model.Execute:
		return "遥控执行"
	case model.Directctrl:
		return "直接控制"
	case model.Manset:
		return "人工置数"
	case model.Hangtag:
		return "挂牌"
	case model.Setpoint:
		return "设点"
	case model.Fangwu:
		return "防误校验"
	case model.BingKong:
		return "并控"
	case model.ManualReset:
		return "手动复归"
	case model.PWCallYx:
		return "总召遥信"
	case model.PWCallYc:
		return "总召遥测"
	case model.PWParamGet:
		return "参数查询"
	case model.PWParamSet:
		return "参数设置"
	case model.PWParamActivate:
		return "参数激活"
	case model.PWParamCancel:
		return "撤销参数设置"
	default:
		return "未知遥控操作"
	}
}

// GetOperateTypeDesc 获取操作类型描述（与Java端OperateType枚举保持一致）
func (u *YKCommonUtil) GetOperateTypeDesc(operateType int) string {
	switch operateType {
	case 0:
		return "遥控取消"
	case 1:
		return "选控预置"
	case 2:
		return "选控执行"
	case 3:
		return "直控预置"
	case 4:
		return "直控执行"
	case 5:
		return "取消人工置数"
	case 6:
		return "人工置数"
	case 7:
		return "取消挂牌"
	case 8:
		return "挂牌"
	case 9:
		return "设点"
	case 10:
		return "遥调取消"
	case 11:
		return "选调预置"
	case 12:
		return "选调执行"
	case 13:
		return "直调预置"
	case 14:
		return "直调执行"
	case 15:
		return "防误校验"
	case 16:
		return "手动复归"
	case 17:
		return "总召"
	case 18:
		return "总召遥信"
	case 19:
		return "总召遥测"
	case 20:
		return "遥控审批"
	case 21:
		return "参数查询"
	case 22:
		return "参数设置"
	case 23:
		return "参数激活"
	case 24:
		return "撤销参数设置"
	default:
		return "未知操作"
	}
}

// ValidateCtrlData 验证遥控数据
func (u *YKCommonUtil) ValidateCtrlData(data *model.CtrlReqData) bool {
	// 验证遥控数据的有效性
	if data.MRID == "" {
		return false
	}

	// 根据不同类型验证数据
	switch data.Type {
	case 0, 1, 2, 3: // 遥控类型：取消、预置、执行、直接控制
		return true
	default:
		return false
	}
}

// CreateAcqCtrlReqInfo 创建采集遥控请求信息
func (u *YKCommonUtil) CreateAcqCtrlReqInfo(ykCfg *model.TScadaYk, taskInfo *model.YKTaskInfo) *model.AcqCtrlReqInfo {
	baseData := taskInfo.YKData
	if taskInfo.IsTwoYk {
		// 如果是双遥控，则使用双遥控数据
		baseData = taskInfo.TwoYkData
	}

	reqInfo := &model.AcqCtrlReqInfo{
		Code:   taskInfo.Code,
		Time:   taskInfo.Time,
		TaskID: taskInfo.TaskID,
		Data: []model.AcqYKReqData{
			{
				MRID:  ykCfg.MRID,
				Value: int(baseData.Value),
				Type:  baseData.Type,
			},
		},
	}

	return reqInfo
}

// GetYkLockKey 获取遥控锁定Key
func (u *YKCommonUtil) GetYkLockKey(mrid string) string {
	return conf.RedisKeyYkLockInfo + ":" + mrid
}

// SkipUserCheck 是否跳过用户校验
// (#7) 遍历单一数据源 SystemOperatorPrefixes,不再维护本函数私有名单——
// 此前 service 侧另有一份白名单且缺 @@BLACK_START@@,两处口径漂移导致系统消息被误判。
func (u *YKCommonUtil) SkipUserCheck(operator string) bool {
	for _, prefix := range SystemOperatorPrefixes {
		if operator == prefix {
			return true
		}
	}
	return false
}

// SkipAllUserCheck 是否跳过所有用户校验
//
// F2/F6 修复后增加 env 开关(部署控制,不改代码):
//   - DAS_GO_CONTROL_AUTH_MODE=strict(默认,生产用):所有校验全开
//   - DAS_GO_CONTROL_AUTH_MODE=legacy :关 HMAC + 关 Nonce 去重(业务方改造期临时用)
//   - DAS_GO_CONTROL_AUTH_MODE=off    :全跳(仅本地调试,严禁生产)
func (u *YKCommonUtil) SkipAllUserCheck() bool {
	return GetAuthMode() == AuthModeOff
}

// AuthMode 鉴权模式(env 开关)
const (
	AuthModeStrict = "strict" // 默认:HMAC + Nonce + 业务过期窗全开
	AuthModeLegacy = "legacy" // 业务过期窗开,关 HMAC + 关 Nonce(改造期临时)
	AuthModeOff    = "off"    // 全跳(仅本地调试)
)

// EnvAuthMode 鉴权模式 env 变量名
const EnvAuthMode = "DAS_GO_CONTROL_AUTH_MODE"

// authModeWarnOnce #8:降级鉴权模式只告警一次(sync.Once),避免每条消息刷屏
var authModeWarnOnce sync.Once

// GetAuthMode 读 env,默认 strict
func GetAuthMode() string {
	v := os.Getenv(EnvAuthMode)
	if v == "" {
		return AuthModeStrict
	}
	if v != AuthModeStrict {
		// (#8) 鉴权降级开关被打开必须有 ERROR 级告警:否则生产误配 legacy/off 后,
		// HMAC验签/幂等去重静默失效无人察觉。sync.Once 保证不刷屏,但日志必有记录。
		authModeWarnOnce.Do(func() {
			log.Printf("ERROR [AUTH-DOWNGRADED] 鉴权处于降级模式! %s=%q(非 strict)——HMAC验签/幂等去重等保护被关闭或部分关闭,仅限业务方改造期联调,生产环境必须移除该环境变量!", EnvAuthMode, v)
		})
	}
	return v
}

// IsHmacCheckEnabled strict 模式才开 HMAC 验签,legacy/off 关
func IsHmacCheckEnabled() bool {
	return GetAuthMode() == AuthModeStrict
}

// IsNonceCheckEnabled strict 模式才开 TaskID+Nonce 幂等去重,legacy/off 关
func IsNonceCheckEnabled() bool {
	return GetAuthMode() == AuthModeStrict
}

// NewYKCommonUtil 创建新的遥控公共工具实例
func NewYKCommonUtil() *YKCommonUtil {
	return &YKCommonUtil{}
}

// GetProcessId 获取当前进程ID
func (u *YKCommonUtil) GetProcessId() int {
	if u.processID <= 0 {
		u.processID = os.Getpid()
	}
	return u.processID
}

// GetOperator 处理特殊操作用户，将系统标识转换为可读名称
func (u *YKCommonUtil) GetOperator(operator string) string {
	switch operator {
	case operatorJoinCtrl:
		return "联动操作"
	case operatorScheduledTask:
		return "定时任务操作"
	case operatorDispatch:
		return "智能调度服务"
	case operatorFault:
		return "故障自愈服务"
	case operatorTerminal:
		return "终端管理服务"
	case operatorTopo:
		return "拓扑服务"
	case operatorAutoBalance:
		return "自平衡服务"
	case operatorBlackStart:
		return "黑启动服务"
	default:
		return operator
	}
}

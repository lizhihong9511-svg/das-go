package enums

import "encoding/json"

/**
 * @author wangshuo1
 * @time 2026/6/5 14:06
 * @desc
 * @version 1.0
 */

type SystemCode string

// 枚举常量定义
const (
	SystemCodeYuntu  SystemCode = "YUNTU"  // 云图平台
	SystemCodeYtpw   SystemCode = "YTPW"   // 云图配网
	SystemCodePdwzdh SystemCode = "PDWZDH" // 配电网自动化平台
)

// systemCodeMap 存储枚举值 => 前端展示名称（对标 @JsonValue / display）
var systemCodeMap = map[SystemCode]string{
	SystemCodeYuntu:  "云图平台",
	SystemCodeYtpw:   "云图配网",
	SystemCodePdwzdh: "配电网自动化平台",
}

// Display 获取前端展示值（对标 @Getter + @JsonValue）
func (s SystemCode) Display() string {
	return systemCodeMap[s]
}

// MarshalJSON 序列化时直接输出展示值（完全对标 @JsonValue 效果）
func (s SystemCode) MarshalJSON() ([]byte, error) {
	return json.Marshal(s.Display())
}

// String 字符串输出
func (s SystemCode) String() string {
	return string(s)
}

type MsgType string

// 枚举常量定义
const (
	MsgTypeRealEquipment            MsgType = "RealEquipment"
	MsgTypeSOE                      MsgType = "SOE"
	MsgTypeWarn                     MsgType = "Warn"
	MsgTypeEvent                    MsgType = "Event"
	MsgTypeRefreshRecoveryList      MsgType = "REFRESH_RECOVERY_LIST"
	MsgTypeJumpToProcessMonitoring  MsgType = "JUMP_TO_PROCESS_MONITORING"
	MsgTypeRefreshProcessMonitoring MsgType = "REFRESH_PROCESS_MONITORING"
	MsgTypeTurnToManual             MsgType = "TURN_TO_MANUAL"
	MsgTypeTransferOperation        MsgType = "TRANSFER_OPERATION"
	MsgTypeFaultSelfHealingFailure  MsgType = "FAULT_SELF_HEALING_FAILURE"
	MsgTypeFaultSelfHealingSuccess  MsgType = "FAULT_SELF_HEALING_SUCCESS"
	MsgTypeFaultRecoverySuccess     MsgType = "FAULT_RECOVERY_SUCCESS"
	MsgTypeFaultIsolationResult     MsgType = "FAULT_ISOLATION_RESULT"
)

// msgTypeMap 存储枚举值 => 前端展示名称
var msgTypeMap = map[MsgType]string{
	MsgTypeRealEquipment:            "实时设备信息",
	MsgTypeSOE:                      "SOE事件",
	MsgTypeWarn:                     "告警",
	MsgTypeEvent:                    "一般事件",
	MsgTypeRefreshRecoveryList:      "刷新故障自愈列表",
	MsgTypeJumpToProcessMonitoring:  "跳转到自愈过程监视页面",
	MsgTypeRefreshProcessMonitoring: "刷新自愈过程监视页面",
	MsgTypeTurnToManual:             "转人工操作",
	MsgTypeTransferOperation:        "转供操作执行结果",
	MsgTypeFaultSelfHealingFailure:  "故障自愈失败",
	MsgTypeFaultSelfHealingSuccess:  "故障自愈成功",
	MsgTypeFaultRecoverySuccess:     "故障恢复成功",
	MsgTypeFaultIsolationResult:     "故障隔离操作结果",
}

// Name 获取前端展示值
func (m MsgType) Name() string {
	return msgTypeMap[m]
}

// MarshalJSON 序列化时直接输出展示值
func (m MsgType) MarshalJSON() ([]byte, error) {
	return json.Marshal(m.Name())
}

// String 字符串输出
func (m MsgType) String() string {
	return string(m)
}

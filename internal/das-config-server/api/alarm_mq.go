package api

import (
	"crypto/sha256"
	"encoding/hex"
	"strconv"
	"strings"

	goCtrlUtil "git.utapp.cn/das-go/internal/das-config-server/go-control/util"
	"git.utapp.cn/das-go/internal/das-config-server/model/das-yfk/t_history_alarm"
	"git.utapp.cn/das-go/internal/das-config-server/model/das-yfk/t_history_operate"
)

// AlarmMessageCode 告警相关的信息头
type AlarmMessageCode struct {
	// 消息code
	Code *string `json:"code"`
	// 消息生成时间
	Time *int64 `json:"time"`
}

// AlarmMessageInhibitionInfo 告警抑制推送消息
type AlarmMessageInhibitionInfo struct {
	// 消息code
	Code *string `json:"code"`
	// 消息生成时间
	Time *int64 `json:"time"`
	// 告警抑制消息内容队列
	Data []*InhibitionData `json:"data"`
}

// InhibitionData 告警抑制数据
type InhibitionData struct {
	// 告警抑制点唯一索引号
	Mrid *string `json:"mrid"`
	// 告警抑制点类型
	MridType *int `json:"mridType"`
	// 厂站ID
	StationMrid *string `json:"stationMrid"`
}

// AlarmMessageJoinCtrlInfo 告警联动消息
type AlarmMessageJoinCtrlInfo struct {
	// 消息code
	Code *string `json:"code"`
	// 消息生成时间
	Time *int64 `json:"time"`
	// 联动数据实例
	Data *JoinData `json:"data"`
}

// JoinData 联动数据
type JoinData struct {
	// 厂站唯一ID
	StationMrid *string `json:"stationMrid"`
	// 设备ID
	EquipmentMrid *string `json:"equipmentMrid"`
	// 点类型
	MridType *int `json:"mridType"`
	// 点唯一ID
	Mrid *string `json:"mrid"`
	// 表码值
	AlarmState *int `json:"alarmState"`
	// 告警值：保留遥测小数。
	AlarmValue *float64 `json:"alarmValue"`
	// 告警时间,用于匹配历史记录
	Time *int64 `json:"time"`
	// 详情类型,0无,1图形文件svg,2照片
	DetailType *int `json:"detailType"`
	// 详情参数,svg时为图形文件名,无为空,照片为完整路径
	DetailContent *string `json:"detailContent"`
}

// AlarmMessagePushInfo 告警推送队列
type AlarmMessagePushInfo struct {
	// 消息code
	Code *string `json:"code"`
	// 消息生成时间
	Time *int64 `json:"time"`
	// 告警来源
	Source *string `json:"source"`
	// 告警推送消息
	Data *AlarmData `json:"data"`
}

// AlarmData 告警消息内容
type AlarmData struct {
	// 责任区
	AreaMrid *string `json:"areaMrid"`
	// 所属区域
	RegionMrid *string `json:"regionMrid"`
	// 所属子区域
	SubregionMrid *string `json:"subregionMrid"`
	// 厂站唯一标识
	StationMrid *string `json:"stationMrid"`
	// 馈线
	FeederMrid *string `json:"feederMrid"`
	// 台区
	RadioAreaMrid *string `json:"radioAreaMrid"`
	// 点唯一标识
	Mrid *string `json:"mrid"`
	// 点类型
	MridType *int `json:"mridType"`
	// 测量类型
	MeasureType *int `json:"measureType"`
	// 报警值：遥测允许小数，遥信使用 0/1。
	AlarmValue *float64 `json:"alarmValue"`
	// 告警描述
	Desc *string `json:"desc"`
	// 报警类型
	AlarmType *int `json:"alarmType"`
	// 报警级别
	AlarmLevel *int `json:"alarmLevel"`
	// 拓展信息,保留
	Extend *string `json:"extend"`
	// 告警联动 0 表示不支持 1 表示支持
	JoinFlag *int `json:"joinFlag"`
	// 语音告警 0 表示不支持 1 表示支持
	VoiceFlag *int `json:"voiceFlag"`
	// 短信告警 0 表示不支持 1 表示支持
	SmsFlag *int `json:"smsFlag"`
	// 确认标志 0 表示未确认 1 表示已确认
	AckFlag *int `json:"ackFlag"`
	// 确认人,未确认的时候为空
	AckUser *string `json:"ackUser"`
	// 确认时间
	AckTime *int64 `json:"ackTime"`
	// 告警生成时间
	Time *int64 `json:"time"`
	// 1 是告警 0是复归
	AlarmState *int `json:"alarmState"`
	// 设备mrid
	EquipmentMrid *string `json:"equipmentMrid"`
	// 设备名称
	EquipmentName *string `json:"equipmentName"`
	// 业务类型
	ProfessionType *int `json:"professionType"`
	// 是否推送
	PublishFlag *int `json:"publishFlag"`
	// 存盘标志
	AlarmSaveFlag *int `json:"alarmSaveFlag"`
	// 告警类别
	AlarmCategory *string `json:"alarmCategory"`
	// 详情类型,0无,1图形文件svg,2照片
	DetailType *int `json:"detailType"`
	// 详情参数,svg时为图形文件名,无为空,照片为空
	DetailContent *string `json:"detailContent"`
	// 设备小类
	EquipmentSmalltype *int `json:"equipmentSmalltype"`
	// 设备大类
	EquipmentType *int `json:"equipmentType"`
}

// AlarmMessageSmsInfo 短信告警消息
type AlarmMessageSmsInfo struct {
	// 消息code
	Code *string `json:"code"`
	// 消息生成时间
	Time *int64 `json:"time"`
	// 短信告警内容
	Data *SmsData `json:"data"`
}

// SmsData 告警消息实体
type SmsData struct {
	// 点类型
	MridType *int `json:"mridType"`
	// 告警消息唯一点值
	Mrid *string `json:"mrid"`
	// 告警级别
	AlarmLevel *int `json:"alarmLevel"`
	// 告警短信内容
	SmsContext *string `json:"smsContext"`
	// 厂站唯一ID
	StationMrid *string `json:"stationMrid"`
}

// AlarmMessageVoiceInfo 语音告警
type AlarmMessageVoiceInfo struct {
	// 消息code
	Code *string `json:"code"`
	// 消息生成时间
	Time *int64 `json:"time"`
	// 语音告警实体
	Data *VoiceData `json:"data"`
}

// VoiceData 语音告警内容
type VoiceData struct {
	// 点类型
	MridType *int `json:"mridType"`
	// 告警唯一点标识
	Mrid *string `json:"mrid"`
	// 厂站唯一ID
	StationMrid *string `json:"stationMrid"`
	// 告警级别
	AlarmLevel *int `json:"alarmLevel"`
	// 1为文字转语言,2位文件播报
	Type *int `json:"type"`
	// 语音播报内容
	Context *string `json:"context"`
}

// AlarmMessageOperatorInfo 告警操作消息
type AlarmMessageOperatorInfo struct {
	// 消息code
	Code *string `json:"code"`
	// 消息生成时间
	Time *int64 `json:"time"`
	// 操作数据
	Data *OperatorInfo `json:"data"`
}

// OperatorInfo 操作信息
type OperatorInfo struct {
	// 操作人
	Operator *string `json:"operator"`
	// 操作时间
	Time *int64 `json:"time"`
	// 操作点列表
	OperatorList []*OperatorData `json:"operatorList"`
}

// OperatorData 操作点信息
type OperatorData struct {
	// 点唯一ID
	Mrid *string `json:"mrid"`
	// 点类型
	MridType *int `json:"mridType"`
	// 厂站唯一ID
	StationMrid *string `json:"stationMrid"`
	// 告警时间
	Time *int64 `json:"time"`
	// 告警级别
	AlarmLevel *int `json:"alarmLevel"`
	// 所属区域
	RegionMrid *string `json:"regionMrid"`
	// 所属子区域
	SubregionMrid *string `json:"subregionMrid"`
}

// HistoryAlarmMqReqInfo 历史告警记录MQ请求消息
type HistoryAlarmMqReqInfo struct {
	// 命令码
	Code *string `json:"code"`
	// 时间戳(秒+毫秒,相对于UTC时间)
	Time *int64 `json:"time"`
	// 操作人
	Operator *string `json:"operator"`
	// 用于返回的唯一标识
	Uuid *string `json:"uuid"`
	// 操作用户token
	Token *string `json:"token"`
	// 数据列表
	Data []*t_history_alarm.THistoryAlarm `json:"data"`
}

// HistoryOperateMqReqInfo 历史操作MQ请求消息
// 对应Java: HistoryOperateMqReqInfo
type HistoryOperateMqReqInfo struct {
	// 命令码
	Code string `json:"code"`
	// 时间戳(毫秒)
	Time int64 `json:"time"`
	// 操作人
	Operator string `json:"operator"`
	// UUID
	UUID string `json:"uuid"`
	// 数据列表
	Data []*t_history_operate.THistoryOperate `json:"data"`
}

// YxChangeWrapper 遥信变位数据包装
type YxChangeWrapper struct {
	Code string  `json:"code"`
	Time int64   `json:"time"`
	Data []*Item `json:"data"`
}

type Item struct {
	Mrid          string `json:"mrid"`
	Value         int    `json:"value"`
	Quality       int    `json:"quality"`
	StationMrid   string `json:"stationMrid"`
	EquipmentMrid string `json:"equipmentMrid"`
	Type          int    `json:"type"`
}

// GridYkresq 遥信变位数据
//
// #2 签名字段(与 go-control ReqInfo 同名同义,复用 v2 HMAC 机制):
// 发方在 code="YKReq" 的原始消息上携带 Operator/UUID/SignTs/Signature(+TaskId/Nonce),
// 签名 canonical 与 Time、Code 一起参与 v2 摘要(见 GridYkDataDigest)。
type GridYkresq struct {
	NodeKey string     `json:"nodeKey"`
	Code    string     `json:"code"`
	Time    int64      `json:"time"`
	Data    []*ItemReq `json:"data"`
	// 签名四件套 + 业务标识(系统身份 @@XXX@@ 消息必填,见 util.SignRequest)
	Operator  string `json:"operator,omitempty"`
	UUID      string `json:"uuid,omitempty"`
	SignTs    int64  `json:"signTs,omitempty"`
	Signature string `json:"signature,omitempty"`
	TaskID    string `json:"taskId,omitempty"`
	Nonce     string `json:"nonce,omitempty"`
}

// GridYkDataDigest (#2) 并网控制消息载荷摘要
// 覆盖:kind | code | time | nodeKey | cchId | mrid | value | type | taskId
// 任一字段被改动(换 mrid、改 value、改 time 续期)都会让摘要变化 → 验签失败。
func (m *GridYkresq) GridYkDataDigest() string {
	b := newGridDigestBuilder().add("gridyk").add(m.Code).add(strconv.FormatInt(m.Time, 10)).add(m.NodeKey)
	b.add(strconv.Itoa(len(m.Data)))
	for _, it := range m.Data {
		if it == nil {
			b.add("")
			continue
		}
		b.add(it.CchId).
			add(it.Mrid).
			add(strconv.Itoa(it.Value)).
			add(strconv.Itoa(it.Type)).
			add(it.TaskId)
	}
	return "sha256:" + sha256HexGrid(b.String())
}

// VerifyHMAC (#2) 校验并网控制消息的 v2 HMAC 签名(来源校验)
//   - DAS_GO_CONTROL_AUTH_MODE=strict(默认):必须验签通过,否则拒绝
//   - legacy/off:跳过(与遥控入口口径一致,#8 已有 ERROR 告警),仅限联调/本地调试
//   - 密钥缺失(fail-closed):拒绝
//
// 返回:(是否放行, 失败原
// 返回:(是否放行, 失败原因)。
func (m *GridYkresq) VerifyHMAC() (bool, string) {
	if !goCtrlUtil.IsHmacCheckEnabled() {
		return true, ""
	}
	secret, ok := goCtrlUtil.SystemSecret()
	if !ok {
		return false, "共享密钥未配置(须设 env DAS_GO_CONTROL_SYSTEM_SECRET)"
	}
	if !goCtrlUtil.VerifyRequestHMAC(secret, goCtrlUtil.VerifyPayload{
		Operator:   m.Operator,
		UUID:       m.UUID,
		SignTs:     m.SignTs,
		TaskID:     m.TaskID,
		Nonce:      m.Nonce,
		Code:       m.Code,
		Time:       m.Time,
		DataDigest: m.GridYkDataDigest(),
		Signature:  m.Signature,
	}) {
		return false, "HMAC验签未通过"
	}
	return true, ""
}

// gridDigestBuilder 长度前缀拼装器(与 util.CanonicalV2 同编码规则,避免分隔符注入)
type gridDigestBuilder struct{ sb strings.Builder }

func newGridDigestBuilder() *gridDigestBuilder {
	return &gridDigestBuilder{sb: strings.Builder{}}
}

func (b *gridDigestBuilder) add(s string) *gridDigestBuilder {
	b.sb.WriteString(strconv.Itoa(len(s)))
	b.sb.WriteByte(':')
	b.sb.WriteString(s)
	b.sb.WriteByte('|')
	return b
}

func (b *gridDigestBuilder) String() string { return strings.TrimSuffix(b.sb.String(), "|") }

func sha256HexGrid(s string) string {
	sum := sha256.Sum256([]byte(s))
	return hex.EncodeToString(sum[:])
}

type ItemReq struct {
	CchId  string `json:"cchId"`
	Mrid   string `json:"mrid"`
	Value  int    `json:"value"`
	Type   int    `json:"type"`
	Result int    `json:"result" default:"1"`
	Reason string `json:"reason"`
	TaskId string `json:"taskId"`
}

type GridAcqMq struct {
	Code string     `json:"code"`
	Data []ItemData `json:"data"`
}

type ItemData struct {
	Mrid    string `json:"mrid"`
	Value   int    `json:"value"`
	Time    int64  `json:"time"`
	Quality int    `json:"quality"`
}

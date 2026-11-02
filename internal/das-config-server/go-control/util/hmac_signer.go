package util

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"math"
	"os"
	"strconv"
	"strings"
	"time"

	"git.utapp.cn/das-go/internal/das-config-server/go-control/model"
)

// HMAC 签名相关环境变量
const (
	// EnvSystemSecret 共享密钥(接收方/发方/中间件 必须一致)
	EnvSystemSecret = "DAS_GO_CONTROL_SYSTEM_SECRET"
	// EnvSignatureMaxSkewSec 签名时间戳最大允许偏差(秒)
	EnvSignatureMaxSkewSec = "DAS_GO_CONTROL_SIG_MAX_SKEW_SEC"
)

// 签名版本号
//
// 历史(务必保留这段说明,避免后人回退成 v1):
//
//	v1 的 canonical 只有 operator|uuid|signTs|body,而 MQ 路径的 body 恒为空,
//	  ⇒ taskId / nonce / code / time / 指令载荷(MRID、控制值、控制类型)全部不在
//	    签名覆盖范围内。攻击者截获任意一条合法系统消息后,改 Data 载荷、换
//	    taskId 与 nonce 原样重发,签名依旧有效,同时绕过 HMAC 验签与幂等去重。
//
//	v2 把上述要素全部纳入 canonical,并给签名加 "v2:" 前缀。
//	  服务端只接受 "v2:" 前缀,旧版裸 hex 签名无兼容通道(fail-closed)。
const (
	// SignatureV2Prefix 签名版本前缀(v2 起必带)
	SignatureV2Prefix = "v2:"

	// canonicalVersionTag canonical 首段固定的版本标记
	canonicalVersionTag = "v2"
)

// 默认配置
const (
	defaultSignatureMaxSkewSec = 300 // 5 分钟
)

// 载荷类别(参与摘要计算,防止跨指令类型替换)
const (
	dataKindCtrl     = "ctrl"
	dataKindSetpoint = "setpoint"
	dataKindPWCall   = "pwcall"
	dataKindPWParam  = "pwparam"
	dataKindNone     = "none"
)

// SignPayload 签名载荷(由发送方/中间件使用,统一签名字段)
//
// 注意:类型名与函数名 SignRequest 不再同名,避免 Go 同作用域冲突
type SignPayload struct {
	Operator   string // 系统操作人(必须是 @@XXX@@)
	UUID       string
	SignTs     int64 // 签名时间戳(unix 秒)
	TaskID     string
	Nonce      string
	Code       string
	Time       int64  // 业务时间(毫秒,防"续期重放")
	DataDigest string // 指令载荷摘要,见 ControlDataDigest 等
}

// VerifyPayload 验签载荷(由接收方/中间件使用)
type VerifyPayload struct {
	Operator   string
	UUID       string
	SignTs     int64
	TaskID     string
	Nonce      string
	Code       string
	Time       int64
	DataDigest string
	Signature  string
}

// SystemSecret 读取共享密钥
// 返回:密钥字节切片 + 是否已配置
// 注意:密钥缺失时调用方应 fail-fast
func SystemSecret() ([]byte, bool) {
	v := os.Getenv(EnvSystemSecret)
	if v == "" {
		return nil, false
	}
	return []byte(v), true
}

// SignatureMaxSkewSec 读取签名时间戳最大允许偏差
func SignatureMaxSkewSec() int64 {
	v := os.Getenv(EnvSignatureMaxSkewSec)
	if v == "" {
		return defaultSignatureMaxSkewSec
	}
	n, err := strconv.ParseInt(v, 10, 64)
	if err != nil || n <= 0 {
		return defaultSignatureMaxSkewSec
	}
	return n
}

// SignRequest 对系统消息生成 v2 HMAC 签名
// canonical 见 CanonicalV2
// 返回 "v2:" + hex 编码的签名(67 字符)
func SignRequest(secret []byte, payload SignPayload) string {
	if payload.SignTs == 0 {
		payload.SignTs = time.Now().Unix()
	}
	mac := hmac.New(sha256.New, secret)
	mac.Write([]byte(CanonicalV2(payload)))
	return SignatureV2Prefix + hex.EncodeToString(mac.Sum(nil))
}

// CanonicalV2 拼装 v2 待签名字符串
//
//	canonical = seg("v2") | seg(operator) | seg(uuid) | seg(signTs)
//	          | seg(taskId) | seg(nonce)  | seg(code) | seg(time) | seg(dataDigest)
//	seg(x)    = len(x) + ":" + x
//
// 采用"长度前缀 + |"的编码,而不是简单拼接:
// 简单拼接下 operator="a|b" 与 operator="a"、uuid="b|..." 可构造出相同待签串
// (分隔符注入),长度前缀从根上消除该歧义。
func CanonicalV2(p SignPayload) string {
	b := newCanonicalBuilder().
		add(canonicalVersionTag).
		add(p.Operator).
		add(p.UUID).
		add(strconv.FormatInt(p.SignTs, 10)).
		add(p.TaskID).
		add(p.Nonce).
		add(p.Code).
		add(strconv.FormatInt(p.Time, 10)).
		add(p.DataDigest)
	return b.String()
}

// VerifyRequestHMAC 验证 v2 HMAC 签名
//   - 签名为空 / 时间戳为空 → false
//   - 签名没有 "v2:" 前缀(旧版 v1 裸 hex)→ false,不提供兼容通道
//   - 时间戳偏差超过阈值 → false
//   - 签名错误 → false
//
// 用常数时间比较防止时序攻击
func VerifyRequestHMAC(secret []byte, req VerifyPayload) bool {
	if req.Signature == "" || req.SignTs == 0 {
		return false
	}
	// v1 裸 hex 一律拒绝:它不覆盖 taskId/nonce/载荷,接受它等于留下后门
	if !strings.HasPrefix(req.Signature, SignatureV2Prefix) {
		return false
	}
	// 时间戳偏差检查(防重放)
	now := time.Now().Unix()
	skew := int64(math.Abs(float64(now - req.SignTs)))
	if skew > SignatureMaxSkewSec() {
		return false
	}
	// 重算签名
	expected := SignRequest(secret, SignPayload{
		Operator:   req.Operator,
		UUID:       req.UUID,
		SignTs:     req.SignTs,
		TaskID:     req.TaskID,
		Nonce:      req.Nonce,
		Code:       req.Code,
		Time:       req.Time,
		DataDigest: req.DataDigest,
	})
	return hmac.Equal([]byte(req.Signature), []byte(expected))
}

// ControlDataDigest 遥控指令载荷摘要
//
// 覆盖字段(任一被改动都会让摘要变化 → 验签失败):
// mrid / value / type / outTime / checkFlag / associateMridType / associateMrid /
// beforeValue / afterValue / extend / name / equipmentMrid / batchGroupId
//
// 不含 BeforeYcDtValue(仅本进程运行时用,json:"-",不参与传输)。
func ControlDataDigest(items []model.CtrlReqData) string {
	b := newCanonicalBuilder().add(dataKindCtrl).add(strconv.Itoa(len(items)))
	for _, it := range items {
		b.add(it.MRID).
			add(formatFloat(it.Value)).
			add(strconv.Itoa(it.Type)).
			add(strconv.Itoa(it.OutTime)).
			add(strconv.Itoa(it.CheckFlag)).
			add(strconv.Itoa(it.AssociateMridType)).
			add(it.AssociateMrid).
			add(strconv.Itoa(it.BeforeValue)).
			add(strconv.Itoa(it.AfterValue)).
			add(it.Extend).
			add(it.Name).
			add(it.EquipmentMRID).
			add(it.BatchGroupID)
	}
	return digestFromBuilder(b)
}

// SetpointDataDigest 设点指令载荷摘要
//
// 覆盖字段:mrid / value / type / name / equipmentMrid / extend /
// decValue / intValue / floatValue / strValue / batchGroupId
//
// 注意:value 由接收方在 convertRequestInfoToTaskList 里按 type 从
// decValue/intValue/floatValue/strValue 归一得到,但那是"另建对象",不会改写
// 原始 req.Data,所以原始字段在验签时仍保持发方序列化后的值,收发两侧一致。
func SetpointDataDigest(items []model.SetpointReqData) string {
	b := newCanonicalBuilder().add(dataKindSetpoint).add(strconv.Itoa(len(items)))
	for _, it := range items {
		b.add(it.MRID).
			add(formatFloat(it.Value)).
			add(strconv.Itoa(it.Type)).
			add(it.Name).
			add(it.EquipmentMRID).
			add(it.Extend).
			add(formatFloat(it.DecValue)).
			add(strconv.Itoa(it.IntValue)).
			add(formatFloat(float64(it.FloatValue))).
			add(it.StrValue).
			add(it.BatchGroupID)
	}
	return digestFromBuilder(b)
}

// PWCallDataDigest 配网总召载荷摘要
func PWCallDataDigest(d model.PWCallReqData) string {
	b := newCanonicalBuilder().add(dataKindPWCall).
		add(d.DeviceId).
		add(jsonCompact(d.Paras)).
		add(strconv.Itoa(d.Type))
	return digestFromBuilder(b)
}

// PWParamDataDigest 配网参数载荷摘要
func PWParamDataDigest(d model.PWParamReqData) string {
	b := newCanonicalBuilder().add(dataKindPWParam).
		add(d.DeviceId).
		add(jsonCompact(d.Paras)).
		add(d.Area).
		add(strconv.Itoa(d.IsActivate)).
		add(strconv.Itoa(d.Type))
	return digestFromBuilder(b)
}

// NoDataDigest 未知/不支持的载荷类别占位摘要
// 接收方无法识别载荷时用它参与验签 → 摘要必然与发方不一致 → fail-closed 拒绝。
func NoDataDigest() string {
	return digestFromBuilder(newCanonicalBuilder().add(dataKindNone))
}

// canonicalBuilder 长度前缀编码拼装器
type canonicalBuilder struct {
	sb strings.Builder
}

func newCanonicalBuilder() *canonicalBuilder {
	b := &canonicalBuilder{}
	b.sb.Grow(256)
	return b
}

// add 追加一段 len:value|
func (b *canonicalBuilder) add(s string) *canonicalBuilder {
	b.sb.WriteString(strconv.Itoa(len(s)))
	b.sb.WriteByte(':')
	b.sb.WriteString(s)
	b.sb.WriteByte('|')
	return b
}

// String 去掉末尾分隔符
func (b *canonicalBuilder) String() string {
	return strings.TrimSuffix(b.sb.String(), "|")
}

// digestFromBuilder 对 canonical 串取 SHA-256
func digestFromBuilder(b *canonicalBuilder) string {
	return "sha256:" + sha256Hex(b.String())
}

// sha256Hex 计算 SHA-256 并返回小写 hex
func sha256Hex(s string) string {
	sum := sha256.Sum256([]byte(s))
	return hex.EncodeToString(sum[:])
}

// formatFloat 数值归一化
//
// 统一用"最短往返表示"(strconv 'g' -1),保证同一浮点值在收发两侧得到同一字符串。
// 跨语言实现请勿自行复现本摘要算法 —— 数值格式化细节极易产生偏差,
// 请直接调用 cmd/signcli 生成请求体(与服务端复用同一组函数)。
func formatFloat(v float64) string {
	return strconv.FormatFloat(v, 'g', -1, 64)
}

// jsonCompact 对 map 等结构做确定性序列化(encoding/json 对 map key 排序)
// 出错时返回固定串,保证摘要计算不因错误路径产生不确定结果。
func jsonCompact(v interface{}) string {
	b, err := json.Marshal(v)
	if err != nil {
		return "!json-error"
	}
	return string(b)
}

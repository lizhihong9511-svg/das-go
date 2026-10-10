package util

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"math"
	"os"
	"strconv"
	"time"
)

// HMAC 签名相关环境变量
const (
	// EnvSystemSecret 共享密钥(接收方/发方/中间件 必须一致)
	EnvSystemSecret = "DAS_GO_CONTROL_SYSTEM_SECRET"
	// EnvSignatureMaxSkewSec 签名时间戳最大允许偏差(秒)
	EnvSignatureMaxSkewSec = "DAS_GO_CONTROL_SIG_MAX_SKEW_SEC"
)

// 默认配置
const (
	defaultSignatureMaxSkewSec = 300 // 5 分钟
)

// SignPayload 签名载荷(由发送方/中间件使用,统一签名字段)
// 注意:类型名与函数名 SignRequest 不再同名,避免 Go 同作用域冲突
type SignPayload struct {
	Operator string // 系统操作人(必须是 @@XXX@@)
	UUID     string
	Body     string // 待签名的原始 body(HTTP 中间件);MQ 路径可为空
	SignTs   int64  // 签名时间戳(unix 秒)
}

// VerifyPayload 验签载荷(由接收方/中间件使用)
type VerifyPayload struct {
	Operator  string
	UUID      string
	Body      string // MQ 路径可为空
	SignTs    int64
	Signature string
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

// SignRequest 对系统消息生成 HMAC 签名
// canonical = operator|uuid|signTs|body
// 返回 hex 编码的签名(64 字符)
func SignRequest(secret []byte, payload SignPayload) string {
	if payload.SignTs == 0 {
		payload.SignTs = time.Now().Unix()
	}
	canonical := canonicalString(payload.Operator, payload.UUID, payload.SignTs, payload.Body)
	mac := hmac.New(sha256.New, secret)
	mac.Write([]byte(canonical))
	return hex.EncodeToString(mac.Sum(nil))
}

// VerifyRequestHMAC 验证 HMAC 签名
//   - 签名为空 / 时间戳为空 → false
//   - 时间戳偏差超过阈值 → false
//   - 签名错误 → false
//
// 用常数时间比较防止时序攻击
func VerifyRequestHMAC(secret []byte, req VerifyPayload) bool {
	if req.Signature == "" || req.SignTs == 0 {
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
		Operator: req.Operator,
		UUID:     req.UUID,
		Body:     req.Body,
		SignTs:   req.SignTs,
	})
	return hmac.Equal([]byte(req.Signature), []byte(expected))
}

// canonicalString 拼装待签名字符串
// operator|uuid|signTs|body
func canonicalString(operator, uuid string, signTs int64, body string) string {
	// 简单拼接,分隔符 |;body 中的 | 不转义(攻击者改 body 也会让签名失效)
	return operator + "|" + uuid + "|" + strconv.FormatInt(signTs, 10) + "|" + body
}

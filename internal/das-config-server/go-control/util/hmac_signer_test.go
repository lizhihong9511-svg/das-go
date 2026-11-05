package util

import (
	"encoding/json"
	"strings"
	"testing"
	"time"

	"git.utapp.cn/das-go/internal/das-config-server/go-control/model"
)

// 回归用例针对的安全缺陷(修复前 v1 签名):
//
//	v1 canonical = operator|uuid|signTs|body,MQ 路径 body 恒空
//	⇒ taskId / nonce / code / time / 指令载荷 全不在签名覆盖范围内。
//	  截获任意一条合法系统消息,改 Data(MRID/Value/Type) + 换 taskId + 换 nonce
//	  原样重发即可绕过 HMAC 验签与幂等去重,以系统身份下发任意遥控/设点指令。
//
// 修复后(v2):上述字段全部纳入 canonical,篡改任一字段验签必失败。

var testSecret = []byte("unit-test-secret-do-not-use-in-prod")

func newTestCtrlReq() *model.CtrlReqInfo {
	return &model.CtrlReqInfo{
		ReqInfo: model.ReqInfo{
			Code:     "YKReq",
			Time:     time.Now().UnixMilli(),
			Operator: "@@SCHEDULEDTASK@@",
			UUID:     "uuid-0001",
			SignTs:   time.Now().Unix(),
			TaskID:   "task-0001",
			Nonce:    "nonce-0001",
		},
		Data: []model.CtrlReqData{
			{
				MRID:          "DEV-001",
				Value:         1,
				Type:          2,
				OutTime:       30,
				Name:          "1号开关",
				EquipmentMRID: "EQ-001",
				BatchGroupID:  "grp-1",
			},
		},
	}
}

// signCtrl 按发送侧逻辑签名(与 ControlService.signSystemMsgIfNeeded 一致)
func signCtrl(req *model.CtrlReqInfo) {
	req.Signature = SignRequest(testSecret, SignPayload{
		Operator:   req.Operator,
		UUID:       req.UUID,
		SignTs:     req.SignTs,
		TaskID:     req.TaskID,
		Nonce:      req.Nonce,
		Code:       req.Code,
		Time:       req.Time,
		DataDigest: ControlDataDigest(req.Data),
	})
}

// verifyCtrl 按接收侧逻辑验签(与 MQMsgHandler.HandleMsg 一致)
func verifyCtrl(req *model.CtrlReqInfo) bool {
	return VerifyRequestHMAC(testSecret, VerifyPayload{
		Operator:   req.Operator,
		UUID:       req.UUID,
		SignTs:     req.SignTs,
		TaskID:     req.TaskID,
		Nonce:      req.Nonce,
		Code:       req.Code,
		Time:       req.Time,
		DataDigest: ControlDataDigest(req.Data),
		Signature:  req.Signature,
	})
}

// TestSignVerifyRoundTrip 未篡改的消息必须验签通过
func TestSignVerifyRoundTrip(t *testing.T) {
	req := newTestCtrlReq()
	signCtrl(req)
	if !verifyCtrl(req) {
		t.Fatalf("未篡改的消息验签失败，签名=%q", req.Signature)
	}
	if !strings.HasPrefix(req.Signature, SignatureV2Prefix) {
		t.Fatalf("签名缺少 %q 前缀，实际=%q", SignatureV2Prefix, req.Signature)
	}
}

// TestTamperRejected 篡改任一参与签名的字段都必须被拒
//
// 关键:攻击者没有密钥,只能原样复用截获到的 signature,所以这里只改动荷/字段,
// 不重新签名 —— 正是真实的攻击路径。
func TestTamperRejected(t *testing.T) {
	cases := []struct {
		name   string
		mutate func(*model.CtrlReqInfo)
	}{
		{"改 MRID(换测点)", func(r *model.CtrlReqInfo) { r.Data[0].MRID = "DEV-EVIL" }},
		{"改 Value(换控制值)", func(r *model.CtrlReqInfo) { r.Data[0].Value = 0 }},
		{"改 Type(换控制类型)", func(r *model.CtrlReqInfo) { r.Data[0].Type = 3 }},
		{"改 OutTime", func(r *model.CtrlReqInfo) { r.Data[0].OutTime = 999 }},
		{"改 EquipmentMRID", func(r *model.CtrlReqInfo) { r.Data[0].EquipmentMRID = "EQ-EVIL" }},
		{"改 BatchGroupID", func(r *model.CtrlReqInfo) { r.Data[0].BatchGroupID = "grp-evil" }},
		{"改 TaskID(绕幂等)", func(r *model.CtrlReqInfo) { r.TaskID = "task-forged" }},
		{"改 Nonce(绕幂等)", func(r *model.CtrlReqInfo) { r.Nonce = "nonce-forged" }},
		{"改 Code(换指令码)", func(r *model.CtrlReqInfo) { r.Code = "SetpointReq" }},
		{"改 Time(续期绕过期)", func(r *model.CtrlReqInfo) { r.Time++ }},
		{"改 Operator(换身份)", func(r *model.CtrlReqInfo) { r.Operator = "@@JOINCTRL@@" }},
		{"改 UUID", func(r *model.CtrlReqInfo) { r.UUID = "uuid-forged" }},
		{"清空载荷", func(r *model.CtrlReqInfo) { r.Data = nil }},
		{"追加一条载荷", func(r *model.CtrlReqInfo) {
			r.Data = append(r.Data, model.CtrlReqData{MRID: "DEV-EVIL"})
		}},
	}

	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			req := newTestCtrlReq()
			signCtrl(req)
			if !verifyCtrl(req) {
				t.Fatalf("基线消息应验签通过")
			}
			c.mutate(req)
			if verifyCtrl(req) {
				t.Fatalf("篡改后仍然验签通过：%s，这是签名覆盖不全的安全缺陷", c.name)
			}
		})
	}
}

// TestV1SignatureRejected 旧版 v1 裸 hex 签名不提供兼容通道
//
// v1 不覆盖 taskId/nonce/载荷,一旦兼容就等于留下后门。
func TestV1SignatureRejected(t *testing.T) {
	req := newTestCtrlReq()
	signCtrl(req)

	v1 := strings.TrimPrefix(req.Signature, SignatureV2Prefix)
	if v1 == req.Signature {
		t.Fatalf("前置条件不成立：签名没有 v2 前缀")
	}
	req.Signature = v1
	if verifyCtrl(req) {
		t.Fatalf("v1 裸 hex 签名被接受了，必须 fail-closed 拒绝")
	}
}

// TestSignatureExpiredRejected 超过时间窗的签名必须被拒
func TestSignatureExpiredRejected(t *testing.T) {
	req := newTestCtrlReq()
	req.SignTs = time.Now().Unix() - SignatureMaxSkewSec() - 60
	signCtrl(req)
	if verifyCtrl(req) {
		t.Fatalf("过期签名被接受了")
	}
}

// TestEmptySignatureRejected 空签名/空时间戳必须被拒
func TestEmptySignatureRejected(t *testing.T) {
	req := newTestCtrlReq()
	signCtrl(req)

	noSig := *req
	noSig.Signature = ""
	if verifyCtrl(&noSig) {
		t.Fatalf("空签名被接受了")
	}

	noTs := *req
	noTs.SignTs = 0
	if verifyCtrl(&noTs) {
		t.Fatalf("空 signTs 被接受了")
	}
}

// TestCanonicalV2NoDelimiterInjection 长度前缀必须消除分隔符注入歧义
//
// 简单拼接 "operator|uuid" 下 ("a|b","c") 与 ("a","b|c") 会产生同一个待签串,
// 攻击者可借此把一段内容"挪"到相邻字段。
func TestCanonicalV2NoDelimiterInjection(t *testing.T) {
	p1 := SignPayload{Operator: "a|b", UUID: "c", SignTs: 1, TaskID: "t", Nonce: "n", Code: "k", Time: 2, DataDigest: "d"}
	p2 := SignPayload{Operator: "a", UUID: "b|c", SignTs: 1, TaskID: "t", Nonce: "n", Code: "k", Time: 2, DataDigest: "d"}
	if CanonicalV2(p1) == CanonicalV2(p2) {
		t.Fatalf("存在分隔符注入歧义:\n p1=%q\n p2=%q", CanonicalV2(p1), CanonicalV2(p2))
	}
}

// TestCanonicalV2CoversAllFields canonical 必须随任一字段变化而变化
func TestCanonicalV2CoversAllFields(t *testing.T) {
	base := SignPayload{
		Operator: "@@SCHEDULEDTASK@@", UUID: "u", SignTs: 1712000000,
		TaskID: "t", Nonce: "n", Code: "YKReq", Time: 1712000000123, DataDigest: "sha256:aaa",
	}
	mutations := []struct {
		name   string
		mutate func(*SignPayload)
	}{
		{"Operator", func(p *SignPayload) { p.Operator = "@@JOINCTRL@@" }},
		{"UUID", func(p *SignPayload) { p.UUID = "u2" }},
		{"SignTs", func(p *SignPayload) { p.SignTs++ }},
		{"TaskID", func(p *SignPayload) { p.TaskID = "t2" }},
		{"Nonce", func(p *SignPayload) { p.Nonce = "n2" }},
		{"Code", func(p *SignPayload) { p.Code = "SetpointReq" }},
		{"Time", func(p *SignPayload) { p.Time++ }},
		{"DataDigest", func(p *SignPayload) { p.DataDigest = "sha256:bbb" }},
	}

	baseCanonical := CanonicalV2(base)
	for _, m := range mutations {
		p := base
		m.mutate(&p)
		if CanonicalV2(p) == baseCanonical {
			t.Fatalf("字段 %s 未参与 canonical，签名覆盖不全", m.name)
		}
	}
}

// TestDigestDiffersByKind 载荷类别之间摘要必须不同(防跨指令类型替换)
func TestDigestDiffersByKind(t *testing.T) {
	ctrl := ControlDataDigest(nil)
	setpoint := SetpointDataDigest(nil)
	none := NoDataDigest()

	if ctrl == setpoint || ctrl == none || setpoint == none {
		t.Fatalf("不同载荷类别产生了相同摘要: ctrl=%q setpoint=%q none=%q", ctrl, setpoint, none)
	}
}

// TestDigestStableAcrossJSONRoundTrip 摘要必须对 JSON 序列化/反序列化稳定
//
// MQ 链路上消息是 JSON,taskId 等字段经过一次 marshal+unmarshal,
// 若摘要对浮点/嵌套结构不敏感,收发两侧就会算出不同摘要,正常业务全被拒。
func TestDigestStableAcrossJSONRoundTrip(t *testing.T) {
	// 遥控
	ctrl := newTestCtrlReq()
	ctrl.Data[0].Value = 0.1
	ctrl.Data[0].BeforeValue = 1
	roundTrip(t, ctrl, func(v *model.CtrlReqInfo) string { return ControlDataDigest(v.Data) })

	// 设点(float32 与嵌套 BaseData)
	setpoint := &model.SetpointReqInfo{
		ReqInfo: model.ReqInfo{Code: "SetpointReq", Operator: "@@SCHEDULEDTASK@@", UUID: "u"},
		Data: []model.SetpointReqData{
			{
				BaseData:     model.BaseData{MRID: "DEV-002", Value: 12.5, Type: 2, Name: "设点", EquipmentMRID: "EQ-002"},
				DecValue:     12.5,
				FloatValue:   0.1,
				BatchGroupID: "grp-2",
			},
		},
	}
	roundTrip(t, setpoint, func(v *model.SetpointReqInfo) string { return SetpointDataDigest(v.Data) })

	// 总召(map[string]any 的 key 顺序必须确定)
	pwcall := &model.PWCallReqInfo{
		ReqInfo: model.ReqInfo{Code: "PWCallYXReq", Operator: "@@SCHEDULEDTASK@@", UUID: "u"},
		Data: model.PWCallReqData{
			PWBaseData: model.PWBaseData{DeviceId: "DEV-003", Paras: map[string]any{"b": 2, "a": "x", "c": 1.5}},
			Type:       0,
		},
	}
	roundTrip(t, pwcall, func(v *model.PWCallReqInfo) string { return PWCallDataDigest(v.Data) })

	// 参数
	pwparam := &model.PWParamReqInfo{
		ReqInfo: model.ReqInfo{Code: "PWParamSetReq", Operator: "@@SCHEDULEDTASK@@", UUID: "u"},
		Data: model.PWParamReqData{
			PWBaseData: model.PWBaseData{DeviceId: "DEV-004", Paras: map[string]any{"k": "v"}},
			Area:       "area-1",
			IsActivate: 1,
			Type:       1,
		},
	}
	roundTrip(t, pwparam, func(v *model.PWParamReqInfo) string { return PWParamDataDigest(v.Data) })

	// 参数:paras 值为带类型对象(沿用设点 type 语义,四字段全量输出)
	// 发送侧构造的 map 与接收侧反序列化出的 map 必须序列化出同一段 JSON,否则验签会失败
	pwparamTyped := &model.PWParamReqInfo{
		ReqInfo: model.ReqInfo{Code: "PWParamSetReq", Operator: "@@SCHEDULEDTASK@@", UUID: "u"},
		Data: model.PWParamReqData{
			PWBaseData: model.PWBaseData{DeviceId: "DEV-004", Paras: map[string]any{
				"TotW_Set_StorageD": model.NewPWParamValue(model.PWParamValueTypeDec, 100.5),
				"intPara":           model.NewPWParamValue(model.PWParamValueTypeInt, 5),
				"floatPara":         model.NewPWParamValue(model.PWParamValueTypeFloat, -0.1),
				"strPara":           model.NewPWParamValue(model.PWParamValueTypeStr, "abc"),
			}},
			Area:       "0",
			IsActivate: 1,
			Type:       1,
		},
	}
	roundTrip(t, pwparamTyped, func(v *model.PWParamReqInfo) string { return PWParamDataDigest(v.Data) })
}

// TestSignedMessageSurvivesJSONTransport 签名后再经 JSON 传输,验签仍须通过
//
// 这是 MQ 链路的真实形态:发送侧 json.Marshal 签好名的对象 → MQ → 接收侧
// json.Unmarshal 回同一类型。浮点(0.1)、int/float 混用、map 顺序都必须稳定,
// 否则正常业务会被误拒。
func TestSignedMessageSurvivesJSONTransport(t *testing.T) {
	// 遥控:value 用 0.1 触发浮点格式敏感点
	ctrl := newTestCtrlReq()
	ctrl.Data[0].Value = 0.1
	signCtrl(ctrl)
	var gotCtrl model.CtrlReqInfo
	transport(t, ctrl, &gotCtrl)
	if !verifyCtrl(&gotCtrl) {
		t.Fatalf("遥控消息经 JSON 传输后验签失败")
	}

	// 设点:float32 字段
	setpoint := &model.SetpointReqInfo{
		ReqInfo: model.ReqInfo{
			Code: "SetpointReq", Time: time.Now().UnixMilli(), Operator: "@@SCHEDULEDTASK@@",
			UUID: "u", SignTs: time.Now().Unix(), TaskID: "t", Nonce: "n",
		},
		Data: []model.SetpointReqData{
			{BaseData: model.BaseData{MRID: "DEV-002", Type: 2}, FloatValue: 0.1},
		},
	}
	setpoint.Signature = SignRequest(testSecret, SignPayload{
		Operator: setpoint.Operator, UUID: setpoint.UUID, SignTs: setpoint.SignTs,
		TaskID: setpoint.TaskID, Nonce: setpoint.Nonce, Code: setpoint.Code, Time: setpoint.Time,
		DataDigest: SetpointDataDigest(setpoint.Data),
	})
	var gotSetpoint model.SetpointReqInfo
	transport(t, setpoint, &gotSetpoint)
	if !VerifyRequestHMAC(testSecret, VerifyPayload{
		Operator: gotSetpoint.Operator, UUID: gotSetpoint.UUID, SignTs: gotSetpoint.SignTs,
		TaskID: gotSetpoint.TaskID, Nonce: gotSetpoint.Nonce, Code: gotSetpoint.Code,
		Time: gotSetpoint.Time, DataDigest: SetpointDataDigest(gotSetpoint.Data),
		Signature: gotSetpoint.Signature,
	}) {
		t.Fatalf("设点消息经 JSON 传输后验签失败")
	}

	// 总召:Paras 里混用 int / float / string / bool
	pwcall := &model.PWCallReqInfo{
		ReqInfo: model.ReqInfo{
			Code: "PWCallYXReq", Time: time.Now().UnixMilli(), Operator: "@@SCHEDULEDTASK@@",
			UUID: "u", SignTs: time.Now().Unix(), TaskID: "t", Nonce: "n",
		},
		Data: model.PWCallReqData{
			PWBaseData: model.PWBaseData{
				DeviceId: "DEV-003",
				Paras:    map[string]any{"intVal": 1, "floatVal": 1.5, "strVal": "x", "boolVal": true},
			},
			Type: 0,
		},
	}
	pwcall.Signature = SignRequest(testSecret, SignPayload{
		Operator: pwcall.Operator, UUID: pwcall.UUID, SignTs: pwcall.SignTs,
		TaskID: pwcall.TaskID, Nonce: pwcall.Nonce, Code: pwcall.Code, Time: pwcall.Time,
		DataDigest: PWCallDataDigest(pwcall.Data),
	})
	var gotPWCall model.PWCallReqInfo
	transport(t, pwcall, &gotPWCall)
	if !VerifyRequestHMAC(testSecret, VerifyPayload{
		Operator: gotPWCall.Operator, UUID: gotPWCall.UUID, SignTs: gotPWCall.SignTs,
		TaskID: gotPWCall.TaskID, Nonce: gotPWCall.Nonce, Code: gotPWCall.Code,
		Time: gotPWCall.Time, DataDigest: PWCallDataDigest(gotPWCall.Data),
		Signature: gotPWCall.Signature,
	}) {
		t.Fatalf("总召消息经 JSON 传输后验签失败(Paras 归一化不稳定)")
	}
}

// transport 模拟 MQ 传输:marshal 后再 unmarshal
func transport[T any](t *testing.T, src *T, dst *T) {
	t.Helper()
	b, err := json.Marshal(src)
	if err != nil {
		t.Fatalf("序列化失败: %v", err)
	}
	if err := json.Unmarshal(b, dst); err != nil {
		t.Fatalf("反序列化失败: %v, json=%s", err, string(b))
	}
}

// roundTrip 断言 JSON 往返前后摘要一致
func roundTrip[T any](t *testing.T, v *T, digest func(*T) string) {
	t.Helper()
	before := digest(v)
	b, err := json.Marshal(v)
	if err != nil {
		t.Fatalf("序列化失败: %v", err)
	}
	var back T
	if err := json.Unmarshal(b, &back); err != nil {
		t.Fatalf("反序列化失败: %v", err)
	}
	after := digest(&back)
	if before != after {
		t.Fatalf("JSON 往返后摘要变化:\n before=%q\n after =%q\n json  =%s", before, after, string(b))
	}
}

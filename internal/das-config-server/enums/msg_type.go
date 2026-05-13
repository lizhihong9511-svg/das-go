package enums

import (
	"encoding/json"
	"fmt"
)

// MsgType 消息类型枚举
type MsgType struct {
	value string
	desc  string
}

// 枚举值定义
var (
	MsgTypeSOE       = MsgType{value: "SOE", desc: "SOE 事件"}
	MsgTypeWarn      = MsgType{value: "WARN", desc: "告警"}
	MsgTypeRecord    = MsgType{value: "RECORD", desc: "记录"}
	MsgTypeRemoteReq = MsgType{value: "REMOTE_REQ", desc: "遥控请求"}
	MsgTypeRemoteCfm = MsgType{value: "REMOTE_CFM", desc: "遥控确认"}
	MsgTypeEvent     = MsgType{value: "EVENT", desc: "一般事件"}
)

// String 实现 fmt.Stringer 接口
func (m MsgType) String() string {
	return m.desc
}

// Value 获取枚举值
func (m MsgType) Value() string {
	return m.value
}

// MarshalJSON 实现 json.Marshaler 接口（序列化为字符串）
func (m MsgType) MarshalJSON() ([]byte, error) {
	return json.Marshal(m.value)
}

// UnmarshalJSON 实现 json.Unmarshaler 接口（反序列化）
func (m *MsgType) UnmarshalJSON(data []byte) error {
	var s string
	if err := json.Unmarshal(data, &s); err != nil {
		return err
	}

	// 根据字符串找到对应的枚举
	mappings := map[string]MsgType{
		"SOE":        MsgTypeSOE,
		"WARN":       MsgTypeWarn,
		"RECORD":     MsgTypeRecord,
		"REMOTE_REQ": MsgTypeRemoteReq,
		"REMOTE_CFM": MsgTypeRemoteCfm,
		"EVENT":      MsgTypeEvent,
	}

	if msgType, ok := mappings[s]; ok {
		*m = msgType
		return nil
	}

	return fmt.Errorf("未知的消息类型：%s", s)
}

package mqtt

import (
	"encoding/json"
	"time"

	"git.utapp.cn/das-go/internal/das-config-server/enums"
)

type UniversalMsg struct {
	Type         enums.MsgType `json:"type"`         // 消息类型
	Title        string        `json:"title"`        // 标题：简要的消息描述
	Entity       interface{}   `json:"entity"`       // 消息实体（业务数据）
	AnnounceTime string        `json:"announceTime"` // 发布时间
}

func Create(msgType enums.MsgType, title string, data interface{}) *UniversalMsg {
	return &UniversalMsg{
		Type:         msgType,
		Title:        title,
		Entity:       data,
		AnnounceTime: time.Now().Format("2006-01-02 15:04:05"),
	}
}

func (m *UniversalMsg) ToJSON() (string, error) {
	bytes, err := json.Marshal(m)
	if err != nil {
		return "", err
	}
	return string(bytes), nil
}

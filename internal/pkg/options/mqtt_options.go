package options

type MQTTOptions struct {
	Username string            `json:"username" mapstructure:"username"`
	Password string            `json:"password"    mapstructure:"password"`
	Url      string            `json:"url" mapstructure:"url"`
	Sender   Sender            `json:"sender" mapstructure:"sender"`
	Receiver Receiver          `json:"receiver" mapstructure:"receiver"`
	Topics   map[string]string `json:"topics" mapstructure:"topics"`
}

type Sender struct {
	ClientId string `json:"clientId" mapstructure:"clientId"`
}

type Receiver struct {
	ClientId string `json:"clientId" mapstructure:"clientId"`
}

// MQTT 业务订阅主题的配置 key
const (
	// MQTTTopicKeyRemoteControlResult 遥控结果应答主题（das-fault-server 使用）
	MQTTTopicKeyRemoteControlResult = "remote-control-result"
)

func NewMQTTOptions() *MQTTOptions {
	return &MQTTOptions{
		Username: "admin",
		Password: "public",
		Url:      "",
		Topics:   map[string]string{},
	}
}

// GetTopic 获取业务订阅主题；未配置时返回 def 的兜底值
func (o *MQTTOptions) GetTopic(key, def string) string {
	if o == nil || o.Topics == nil {
		return def
	}
	if v, ok := o.Topics[key]; ok && v != "" {
		return v
	}
	return def
}

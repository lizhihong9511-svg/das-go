package options

type MQTTOptions struct {
	Username string   `json:"username" mapstructure:"username"`
	Password string   `json:"password"    mapstructure:"password"`
	Url      string   `json:"url" mapstructure:"url"`
	Sender   Sender   `json:"sender" mapstructure:"sender"`
	Receiver Receiver `json:"receiver" mapstructure:"receiver"`
}

type Sender struct {
	ClientId string `json:"clientId" mapstructure:"clientId"`
}

type Receiver struct {
	ClientId string `json:"clientId" mapstructure:"clientId"`
}

func NewMQTTOptions() *MQTTOptions {
	return &MQTTOptions{
		Username: "admin",
		Password: "public",
		Url:      "",
	}
}

package options

/**
 * @author wangshuo1
 * @time 2026/7/8 11:52
 * @desc
 * @version 1.0
 */

type NATSOptions struct {
	Url        string `json:"url" mapstructure:"url"`
	Username   string `json:"username" mapstructure:"username"`
	Password   string `json:"password" mapstructure:"password"`
	ServerName string `json:"server-name" mapstructure:"server-name"`
	QueueGroup string `json:"queue-group" mapstructure:"queue-group"`
}

// NewNATSOptions 给默认值，和配置里默认参数保持一致
func NewNATSOptions() *NATSOptions {
	return &NATSOptions{
		Url:      "nats://127.0.0.1:4222",
		Username: "mqadmin",
		Password: "UrOc#39KhMUu3P@4",
	}
}

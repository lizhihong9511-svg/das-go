package mqttclient

type Model struct {
	Code string      `json:"code"`
	Data interface{} `json:"data"`
	Time int64       `json:"time"`
}

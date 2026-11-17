package mqtthandler

import (
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/log"
	mt "github.com/eclipse/paho.mqtt.golang"
)

type MqttConnectionLostHandler struct {
}

var ConnectLostHandler mt.ConnectionLostHandler = func(client mt.Client, err error) {
	log.Errorf("MQTT Connect lost: %+v", err)
	// 记录断线状态：断线次数、断线起始时间、最近一次错误，供健康检查端点与断线告警使用
	healthMonitor.recordDisconnected(err)
}

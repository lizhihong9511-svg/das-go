package mqtthandler

import (
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/log"
	mt "github.com/eclipse/paho.mqtt.golang"
)

type MqttConnectionLostHandler struct {
}

var ConnectLostHandler mt.ConnectionLostHandler = func(client mt.Client, err error) {
	log.Errorf("MQTT Connect lost: %+v", err)
}

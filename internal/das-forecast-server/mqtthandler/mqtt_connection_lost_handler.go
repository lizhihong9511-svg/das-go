// @File mqtt_connection_lost_handler.go
// @Description forecast-server MQTT 连接断开回调
// @Author  wuhanqin

package mqtthandler

import (
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/log"
	mt "github.com/eclipse/paho.mqtt.golang"
)

// ConnectLostHandler 连接断开处理器：仅打印日志，等待自动重连。
var ConnectLostHandler mt.ConnectionLostHandler = func(client mt.Client, err error) {
	log.Errorf("MQTT connection lost: %v", err)
}
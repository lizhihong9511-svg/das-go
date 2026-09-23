// @File mqtt_producer.go
// @Description forecast-server MQTT 发布封装
// @Author  wuhanqin

package mqtthandler

import (
	"encoding/json"
	"sync"

	"git.utapp.cn/das-go/internal/das-forecast-server/store/mqttclient"
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/log"
	mt "github.com/eclipse/paho.mqtt.golang"
)

// Publisher 简单的 MQTT 发布器封装
type Publisher struct {
	Cli *mqttclient.Client
}

var (
	publisherOnce sync.Once
	publisher   *Publisher
)

// GetPublisher 返回全局 Publisher 单例（懒初始化）
func GetPublisher() *Publisher {
	publisherOnce.Do(func() {
		publisher = &Publisher{Cli: mqttclient.Cli}
	})
	return publisher
}

// GetClient 返回底层 mt.Client，便于业务侧直接订阅/退订
func (p *Publisher) GetClient() mt.Client {
	if p == nil || p.Cli == nil {
		return nil
	}
	return p.Cli.Client
}

// PublishJSON 把对象序列化为 JSON 后发布到指定主题。
// 返回 true 表示已成功进入发送队列（token 等待成功）。
func (p *Publisher) PublishJSON(topic string, qos byte, retained bool, payload interface{}) bool {
	if p == nil || p.Cli == nil || p.Cli.Client == nil {
		log.Errorf("PublishJSON: mqtt client not initialized")
		return false
	}
	data, err := json.Marshal(payload)
	if err != nil {
		log.Errorf("PublishJSON: marshal payload failed, topic=%s err=%v", topic, err)
		return false
	}
	token := p.Cli.Client.Publish(topic, qos, retained, data)
	if !token.WaitTimeout(mqttclient.PublishTimeout) {
		log.Errorf("PublishJSON: publish timeout, topic=%s", topic)
		return false
	}
	if token.Error() != nil {
		log.Errorf("PublishJSON: publish error, topic=%s err=%v", topic, token.Error())
		return false
	}
	return true
}
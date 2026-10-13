// @File mqtt_message_handler.go
// @Description forecast-server 的 MQTT 默认消息处理器与训练结果订阅注册
// @Author  wuhanqin

package mqtthandler

import (
	"context"
	"sync"
	"time"

	"git.utapp.cn/das-go/internal/das-forecast-server/service/srv_interface"
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/log"
	mt "github.com/eclipse/paho.mqtt.golang"
)

// trainResultHandler 启动期由 SetTrainResultHandler 注入一次，
// 后续 mqtt Connect 回调里直接订阅，订阅时挂专属 message handler 即可。
var (
	trainResultHandlerMu sync.RWMutex
	trainResultHandler   *TrainResultHandler

	// defaultTrainResultTopic 训练结果订阅主题；
	// 启动期由 SetTrainResultHandler 从 opts.TrainResultTopic 注入；
	// 为空时 RegistrySubscribers 走兜底默认 "das/forecast/train/result"。
	defaultTrainResultTopic = "das/forecast/train/result"
)

// SetTrainResultHandler 注入训练结果处理器 + 训练结果订阅主题。
//
// 由 app.go 在 initMqtt 之后调用一次：
//   - srv：service 持有者（取 DB 用）；
//   - topic：要订阅的 MQTT 主题（例如 "das/forecast/train/result"），由配置注入。
//
// 这里只注入配置，真正的 Subscribe 在 MQTT ConnectHandler 内执行
// （paho 的 Subscribe 必须在 Client 已 Connect 之后调用）。
func SetTrainResultHandler(topic string, srv srv_interface.Server) {
	if topic == "" {
		topic = "das/forecast/train/result"
	}
	if srv == nil {
		log.Errorf("SetTrainResultHandler: srv 为 nil，训练结果消息将不会被处理")
		return
	}

	trainResultHandlerMu.Lock()
	trainResultHandler = NewTrainResultHandler(srv)
	defaultTrainResultTopic = topic
	trainResultHandlerMu.Unlock()

	log.Infof("训练结果 MQTT 订阅已配置, topic=%s", topic)
}

// getTrainResultHandler 返回已注入的 handler 与订阅主题（handler nil 表示未配置）。
func getTrainResultHandler() (*TrainResultHandler, string) {
	trainResultHandlerMu.RLock()
	defer trainResultHandlerMu.RUnlock()
	return trainResultHandler, defaultTrainResultTopic
}

// ConnectHandler 默认连接成功处理器：日志 + 触发订阅注册。
var ConnectHandler mt.OnConnectHandler = func(client mt.Client) {
	log.Info("MQTT Connected.")
	if err := RegistrySubscribers(context.Background(), client); err != nil {
		log.Errorf("MQTT 订阅主题失败: %+v", err)
	}
}

// MqttMessageHandler 占位消息处理器结构，后续业务侧可基于此扩展。
type MqttMessageHandler struct {
}

func NewMqttMessageHandler() *MqttMessageHandler {
	return &MqttMessageHandler{}
}

var (
	once   sync.Once
	client *MqttMessageHandler
)

// GetMqttMessageHandler 返回消息处理器单例
func GetMqttMessageHandler() *MqttMessageHandler {
	once.Do(func() {
		client = NewMqttMessageHandler()
	})
	return client
}

// DefaultMessageHandler 默认消息处理回调：仅打印日志，避免业务侧调试时无反馈。
//
// 注意：paho 的 SetDefaultPublishHandler 设置的 handler 仅在 Subscribe(topic, qos, nil)
// 即没有传 per-topic 回调时才会被调用。训练结果走专属回调，因此不会落在这里。
var DefaultMessageHandler mt.MessageHandler = func(client mt.Client, msg mt.Message) {
	log.Infof("默认消息处理器收到mqtt消息: %s from topic: %s\n", msg.Payload(), msg.Topic())
}

// trainResultMessageHandler 训练结果专属回调：拿到消息后调 TrainResultHandler.Handle。
//
// 业务失败仅记日志（MQTT 无原生 ManualAck 重试机制），handler 自身幂等保证重复处理安全。
var trainResultMessageHandler mt.MessageHandler = func(client mt.Client, msg mt.Message) {
	if msg == nil {
		return
	}
	h, _ := getTrainResultHandler()
	if h == nil {
		log.Warnf("MQTT 训练结果消息收到但 handler 未注入, topic=%s payload=%s", msg.Topic(), string(msg.Payload()))
		return
	}

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	if err := h.Handle(ctx, msg.Payload()); err != nil {
		log.Errorf("[MQ] 训练结果处理失败: %v, topic=%s, payload=%s", err, msg.Topic(), string(msg.Payload()))
		return
	}
}

// RegistrySubscribers 在 MQTT 连接成功后注册训练结果主题订阅。
//
// 当前 forecast-server 只挂训练结果一个订阅：
//   - topic 取自 SetTrainResultHandler 注入的 defaultTrainResultTopic；
//   - per-topic callback = trainResultMessageHandler，不走 DefaultMessageHandler；
//   - qos = 1（at-least-once 投递，业务幂等性已经保证重投安全）。
//
// client == nil → 跳过（保证启动期不报错）。
//
// 注意：即使 handler 尚未注入也照常订阅（不跳过）——
//   正常启动顺序下 SetTrainResultHandler 先于 initMqtt 执行，不会出现这种情况；
//   万一出现（启动顺序被改动等），订阅先建立，消息到达回调
//   trainResultMessageHandler 内部对 h==nil 有兜底日志，避免"订阅被静默跳过、
//   之后再也收不到消息"的隐性故障（OnConnect 仅重连时才再次触发）。
//   paho 重复 Subscribe 同一 topic 幂等（后订阅覆盖前订阅），重连后重放安全。
func RegistrySubscribers(ctx context.Context, client mt.Client) error {
	_ = ctx
	if client == nil {
		return nil
	}
	h, topic := getTrainResultHandler()
	if topic == "" {
		topic = "das/forecast/train/result"
	}
	if h == nil {
		log.Warnf("MQTT 训练结果 handler 未注入，仍先订阅 topic=%s（消息到达时若仍未注入将丢弃并打日志）", topic)
	}

	// paho 的 Subscribe 第三个参数是 per-topic 回调；传 nil 时才走 defaultPublishHandler。
	token := client.Subscribe(topic, 1, trainResultMessageHandler)
	if !token.WaitTimeout(5 * time.Second) {
		log.Warnf("MQTT 订阅训练结果主题超时, topic=%s", topic)
		return nil
	}
	if token.Error() != nil {
		return token.Error()
	}
	log.Infof("MQTT 订阅训练结果主题成功, topic=%s qos=1", topic)
	return nil
}
package mqtthandler

import (
	"context"
	"fmt"
	"sync"
	"time"

	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/log"
	mt "github.com/eclipse/paho.mqtt.golang"
)

const mqttSubscriptionRetryInterval = time.Second

// MqttConnectHandler keeps business initialization ahead of reconnect subscriptions.
type MqttConnectHandler struct {
	mu            sync.Mutex
	subscribeMu   sync.Mutex
	ready         bool
	stopped       bool
	ctx           context.Context
	retryCancel   context.CancelFunc
	workers       sync.WaitGroup
	retryInterval time.Duration
	subscribe     func(context.Context, mt.Client) error
}

var mqttConnectHandler = &MqttConnectHandler{subscribe: RegistrySubscribers}

var ConnectHandler mt.OnConnectHandler = mqttConnectHandler.onConnect

// StartSubscriptions installs initial subscriptions after ControlService is ready.
// Reconnect callbacks wait for this operation and then restore subscriptions.
func StartSubscriptions(ctx context.Context, client mt.Client) error {
	return mqttConnectHandler.startSubscriptions(ctx, client)
}

func (h *MqttConnectHandler) startSubscriptions(ctx context.Context, client mt.Client) error {
	h.mu.Lock()
	defer h.mu.Unlock()
	if h.stopped {
		return fmt.Errorf("MQTT订阅管理已停止")
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	if h.ready {
		return nil
	}
	if err := h.subscribe(ctx, client); err != nil {
		return err
	}
	h.ctx = ctx
	h.ready = true
	return nil
}

func (h *MqttConnectHandler) onConnect(client mt.Client) {
	log.Info("MQTT Connected.")
	// 记录连接成功状态（含本次断线时长、累计断开次数），供健康检查端点采集
	healthMonitor.recordConnected()
	h.mu.Lock()
	defer h.mu.Unlock()
	// The first connection precedes ControlService initialization. The app
	// installs subscriptions explicitly once its business dependencies are ready.
	if !h.ready || h.stopped || h.ctx.Err() != nil {
		return
	}
	if h.retryCancel != nil {
		h.retryCancel()
	}
	ctx, cancel := context.WithCancel(h.ctx)
	h.retryCancel = cancel
	h.workers.Add(1)
	go func() {
		defer h.workers.Done()
		defer cancel()
		// A new connection cancels the previous round before replacing it.
		// Serialize service initialization and subscription calls across rounds.
		h.subscribeMu.Lock()
		defer h.subscribeMu.Unlock()
		delay := h.retryInterval
		if delay <= 0 {
			delay = mqttSubscriptionRetryInterval
		}
		for ctx.Err() == nil {
			if err := h.subscribe(ctx, client); err == nil {
				return
			} else if ctx.Err() == nil {
				log.Errorf("MQTT订阅主题失败，%s后重试: %v", delay, err)
			}
			timer := time.NewTimer(delay)
			select {
			case <-ctx.Done():
				timer.Stop()
				return
			case <-timer.C:
			}
			if delay < 30*time.Second {
				delay = min(delay*2, 30*time.Second)
			}
		}
	}()
}

// StopSubscriptions cancels retries even while the broker is disconnected.
func StopSubscriptions(ctx context.Context) error {
	return mqttConnectHandler.stop(ctx)
}

func (h *MqttConnectHandler) stop(ctx context.Context) error {
	h.mu.Lock()
	h.stopped = true
	h.ready = false
	if h.retryCancel != nil {
		h.retryCancel()
	}
	h.mu.Unlock()
	done := make(chan struct{})
	go func() {
		h.workers.Wait()
		close(done)
	}()
	select {
	case <-done:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}

type MqttMessageHandler struct {
	//srrv1 *srvv1.Service
}

func NewMqttMessageHandler() *MqttMessageHandler {
	return &MqttMessageHandler{
		//srrv1: srvv1.NewService(),
	}
}

var (
	once   sync.Once
	client *MqttMessageHandler
)

var DefaultMessageHandler mt.MessageHandler = func(client mt.Client, msg mt.Message) {
	log.Infof("默认消息处理器收到mqtt消息: %s from topic: %s\n", msg.Payload(), msg.Topic())
}

func GetMessageHandler() *MqttMessageHandler {
	once.Do(func() {
		fmt.Printf("实例化MQTT消息处理器：\n")
		client = NewMqttMessageHandler()
	})
	return client
}

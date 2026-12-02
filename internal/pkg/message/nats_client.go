package message

import (
	"context"
	"encoding/json"
	"fmt"
	"github.com/spf13/viper"
	"sync"
	"time"

	"git.utapp.cn/das-go/internal/pkg/options"
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/errors"
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/log"
	"github.com/nats-io/nats.go"
)

// MessageHandler 消息处理器
type MessageHandler func(ctx context.Context, msg interface{}) error

// NATSClient 客户端
type NATSClient struct {
	conn   *nats.Conn
	js     nats.JetStreamContext
	opts   *options.NATSOptions
	mu     sync.RWMutex
	closed bool
}

var (
	natsInstance *NATSClient
	natsOnce     sync.Once
	natsInitErr  error
)

func InitAndRegisterNATSConsumer(registerFunc func(registry *NATSConsumerRegistry) error) (*NATSConsumerRegistry, error) {
	if err := initNATSFromViper(); err != nil {
		return nil, fmt.Errorf("初始化NATS失败: %w", err)
	}

	natsClientIns, err := GetNATSClient()
	if err != nil {
		return nil, fmt.Errorf("获取NATS客户端失败: %w", err)
	}

	if natsClientIns == nil {
		return nil, fmt.Errorf("NATS客户端实例为空")
	}

	registry := NewNATSConsumerRegistry(natsClientIns)

	if err := registerFunc(registry); err != nil {
		return nil, fmt.Errorf("注册NATS消费者失败: %w", err)
	}

	if err := registry.Start(context.Background()); err != nil {
		return nil, fmt.Errorf("启动NATS消费者失败: %w", err)
	}

	log.Info("✓ NATS消费者注册并启动完成")
	return registry, nil
}

// initNATSFromViper 通过 Viper 读取 NATS 配置并初始化
func initNATSFromViper() error {
	var natsOpts options.NATSOptions

	if err := viper.UnmarshalKey("nats", &natsOpts); err != nil {
		return fmt.Errorf("读取NATS配置失败: %w", err)
	}

	if natsOpts.Url == "" {
		return fmt.Errorf("NATS配置不完整: url未配置")
	}

	log.Infof("检测到NATS配置: url=%s, server=%s", natsOpts.Url, natsOpts.ServerName)

	if err := InitNATS(&natsOpts); err != nil {
		return err
	}

	log.Info("✓ NATS初始化完成")
	return nil
}

// InitNATS 初始化 NATS
func InitNATS(cfg *options.NATSOptions) error {
	if cfg == nil {
		return fmt.Errorf("NATS配置为空")
	}

	natsOnce.Do(func() {
		natsInstance = &NATSClient{opts: cfg}

		serverName := cfg.ServerName
		if serverName == "" {
			serverName = "das-nats-client"
		}

		optList := []nats.Option{
			nats.Name(serverName),
			nats.ReconnectWait(2 * time.Second),
			nats.MaxReconnects(-1),
			nats.Timeout(10 * time.Second),
			nats.PingInterval(30 * time.Second),
			nats.MaxPingsOutstanding(5),
			nats.DisconnectErrHandler(func(_ *nats.Conn, err error) {
				log.Errorf("[NATS] 连接断开: %v", err)
			}),
			nats.ReconnectHandler(func(nc *nats.Conn) {
				log.Infof("[NATS] 重连成功，服务地址: %s", nc.ConnectedUrl())
			}),
			nats.ClosedHandler(func(_ *nats.Conn) {
				log.Info("[NATS] 连接已关闭")
			}),
			nats.ErrorHandler(func(_ *nats.Conn, sub *nats.Subscription, err error) {
				if err != nil {
					log.Errorf("[NATS] 错误 - 主题: %s, 错误: %v", sub.Subject, err)
				}
			}),
		}

		if cfg.Username != "" && cfg.Password != "" {
			log.Infof("[NATS] 认证配置: username=%q, password=%q, passwordLen=%d, authEnabled=true", cfg.Username, cfg.Password, len(cfg.Password))
			optList = append(optList, nats.UserInfo(cfg.Username, cfg.Password))
		} else {
			log.Infof("[NATS] 认证配置: username=%q, password=%q, passwordLen=%d, authEnabled=false", cfg.Username, cfg.Password, len(cfg.Password))
		}

		// nats.Option 是 func 类型，只能打印出函数指针，无法看到具体参数值
		log.Infof("[NATS] optList 共 %d 项: %v", len(optList), optList)
		for i, opt := range optList {
			log.Infof("[NATS] optList[%d] = %p", i, opt)
		}

		var err error
		natsInstance.conn, err = nats.Connect(cfg.Url, optList...)
		if err != nil {
			natsInitErr = fmt.Errorf("连接NATS失败: %w", err)
			log.Errorf("%v", natsInitErr)
			return
		}

		natsInstance.js, err = natsInstance.conn.JetStream()
		if err != nil {
			log.Warnf("[NATS] JetStream初始化失败，将使用普通模式: %v", err)
		} else {
			log.Infof("[NATS] JetStream初始化成功")
		}

		log.Infof("[NATS] 初始化完成，服务名: %s, 连接地址: %s", serverName, natsInstance.conn.ConnectedUrl())
	})

	if natsInitErr != nil {
		return errors.Wrapf(natsInitErr, "初始化NATS客户端失败")
	}

	return nil
}

// GetNATSClient 获取 NATS 客户端
func GetNATSClient() (*NATSClient, error) {
	if natsInstance == nil {
		return nil, fmt.Errorf("NATS客户端未初始化，请先调用 InitNATS() 方法")
	}

	if natsInitErr != nil {
		return nil, errors.Wrapf(natsInitErr, "获取NATS客户端失败")
	}

	if natsInstance.conn == nil {
		return nil, fmt.Errorf("NATS实例未创建")
	}

	return natsInstance, nil
}

func (c *NATSClient) Conn() *nats.Conn {
	return c.conn
}

func (c *NATSClient) JetStream() nats.JetStreamContext {
	return c.js
}

func (c *NATSClient) Opts() *options.NATSOptions {
	return c.opts
}

func (c *NATSClient) IsConnected() bool {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return !c.closed && c.conn != nil && c.conn.Status() == nats.CONNECTED
}

func (c *NATSClient) Close() error {
	c.mu.Lock()
	defer c.mu.Unlock()

	if !c.closed && c.conn != nil {
		if err := c.conn.Drain(); err != nil {
			log.Warnf("[NATS] 排空连接失败，强制关闭: %v", err)
			c.conn.Close()
		}
		c.closed = true
		log.Info("[NATS] 客户端已关闭")
	}
	return nil
}

func (c *NATSClient) HealthCheck(ctx context.Context) error {
	if !c.IsConnected() {
		return fmt.Errorf("NATS未连接")
	}

	start := time.Now()
	err := c.conn.Flush()
	if err != nil {
		return fmt.Errorf("NATS健康检查失败: %w", err)
	}

	latency := time.Since(start)
	if latency > 100*time.Millisecond {
		log.Warnf("[NATS] 连接延迟较高: %v", latency)
	}

	return nil
}

func (c *NATSClient) GetStats() map[string]interface{} {
	if c.conn == nil {
		return nil
	}

	stats := c.conn.Stats()
	return map[string]interface{}{
		"connected":      c.IsConnected(),
		"status":         c.conn.Status().String(),
		"connected_url":  c.conn.ConnectedUrl(),
		"server_version": c.conn.ConnectedServerVersion(),
		"in_bytes":       stats.InBytes,
		"out_bytes":      stats.OutBytes,
		"in_msgs":        stats.InMsgs,
		"out_msgs":       stats.OutMsgs,
	}
}

func (c *NATSClient) Publish(ctx context.Context, subject string, data []byte) error {
	if !c.IsConnected() {
		return fmt.Errorf("NATS未连接")
	}
	return c.conn.Publish(subject, data)
}

func (c *NATSClient) PublishData(ctx context.Context, subject string, data interface{}) error {
	if !c.IsConnected() {
		return fmt.Errorf("NATS未连接")
	}

	var bytes []byte
	var err error

	switch v := data.(type) {
	case string:
		bytes = []byte(v)
	case []byte:
		bytes = v
	default:
		bytes, err = json.Marshal(v)
		if err != nil {
			return fmt.Errorf("序列化数据失败: %w", err)
		}
	}

	return c.conn.Publish(subject, bytes)
}

func (c *NATSClient) PublishJSON(ctx context.Context, subject string, data interface{}) error {
	if !c.IsConnected() {
		return fmt.Errorf("NATS未连接")
	}

	bytes, err := json.Marshal(data)
	if err != nil {
		return fmt.Errorf("JSON序列化失败: %w", err)
	}

	return c.conn.Publish(subject, bytes)
}

func (c *NATSClient) PublishString(ctx context.Context, subject string, data string) error {
	if !c.IsConnected() {
		return fmt.Errorf("NATS未连接")
	}

	return c.conn.Publish(subject, []byte(data))
}

func (c *NATSClient) PublishBytes(ctx context.Context, subject string, data []byte) error {
	if !c.IsConnected() {
		return fmt.Errorf("NATS未连接")
	}

	return c.conn.Publish(subject, data)
}
func (c *NATSClient) PublishJetStream(ctx context.Context, subject string, data []byte, opts ...nats.PubOpt) (*nats.PubAck, error) {
	if !c.IsConnected() {
		return nil, fmt.Errorf("NATS未连接")
	}

	js := c.JetStream()
	if js == nil {
		return nil, fmt.Errorf("JetStream未初始化")
	}

	return js.Publish(subject, data, opts...)
}

// ConsumerConfig 消费者配置
type ConsumerConfig struct {
	Subject      string
	QueueGroup   string
	Handler      nats.MsgHandler
	UseJetStream bool // 是否使用 JetStream 持久化模式
	ManualAck    bool // 是否手动 ACK（ManualAck=true 时 handler 必须显式 msg.Ack()/Nak()，否则消息会一直堆积直到 stream 删除）
	// StreamName 如果为非空且 UseJetStream=true，启动 consumer 前会自动创建/复用 stream，
	// 避免 server 端忘建 stream 导致 subscribe 失败。
	StreamName string
}

// NATSConsumerRegistry 消费者注册中心
type NATSConsumerRegistry struct {
	client  *NATSClient
	configs []ConsumerConfig
	mu      sync.RWMutex
	started bool
}

func NewNATSConsumerRegistry(client *NATSClient) *NATSConsumerRegistry {
	return &NATSConsumerRegistry{
		client:  client,
		configs: make([]ConsumerConfig, 0),
	}
}

// DefaultQueueGroup returns the queue-group prefix configured for this client.
func (r *NATSConsumerRegistry) DefaultQueueGroup() string {
	if r == nil || r.client == nil || r.client.Opts() == nil {
		return ""
	}
	return r.client.Opts().QueueGroup
}

func (r *NATSConsumerRegistry) Register(config ConsumerConfig) error {
	if config.Subject == "" {
		return fmt.Errorf("主题不能为空")
	}
	if config.Handler == nil {
		return fmt.Errorf("处理器不能为空")
	}

	r.mu.Lock()
	defer r.mu.Unlock()

	if r.started {
		return fmt.Errorf("消费者已启动，无法注册新主题")
	}

	if config.QueueGroup == "" {
		config.QueueGroup = r.client.Opts().QueueGroup
	}

	r.configs = append(r.configs, config)
	log.Infof("[NATS] 注册消费者 - 主题: %s, 队列组: %s, JetStream: %v",
		config.Subject, config.QueueGroup, config.UseJetStream)

	return nil
}

func (r *NATSConsumerRegistry) Start(ctx context.Context) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	if r.started {
		return fmt.Errorf("消费者已启动")
	}

	if !r.client.IsConnected() {
		return fmt.Errorf("NATS未连接")
	}

	js := r.client.JetStream()

	// 强制：如果任何一个 config 要求 JS 但 js 不可用，fail-fast
	// 避免 fallback 到 startCoreConsumer 让 ManualAck 失效（core 模式不支持 msg.Ack()），
	// 静默退化比显式报错更危险。
	for _, cfg := range r.configs {
		if cfg.UseJetStream && js == nil {
			return fmt.Errorf("消费者要求 JetStream 但 NATS 未启用 JetStream（subject=%s）。请检查 NATS server 配置", cfg.Subject)
		}
	}

	// 启动消费者
	for _, config := range r.configs {
		var err error
		if config.UseJetStream {
			err = r.startJetStreamConsumer(js, config)
		} else {
			err = r.startCoreConsumer(config)
		}

		if err != nil {
			return fmt.Errorf("启动消费者失败 - 主题: %s, 错误: %w", config.Subject, err)
		}
	}

	r.started = true
	log.Infof("[NATS] 所有消费者启动成功，共 %d 个", len(r.configs))

	return nil
}

// ensureJetStreamStream 确保 JetStream stream 存在，存在则复用，不存在则创建。
// 这是 JS subscribe 的前置条件；server 端忘建 stream 时客户端运行期会爆 "no stream" 错误。
// 该函数幂等，可以重复调用。
func ensureJetStreamStream(js nats.JetStreamContext, streamName string, subjects []string) error {
	if streamName == "" {
		return fmt.Errorf("stream 名不能为空")
	}
	info, err := js.StreamInfo(streamName)
	if err == nil && info != nil {
		// stream 已存在
		return nil
	}
	// 不存在则创建；存储类型选 File 保证持久化 + 高速写入；
	// MaxAge/AckPolicy 等由 caller 通过 opts 定制。
	_, err = js.AddStream(&nats.StreamConfig{
		Name:     streamName,
		Subjects: subjects,
		Storage:  nats.FileStorage,
	})
	if err != nil {
		return fmt.Errorf("创建 JetStream stream 失败: %w", err)
	}
	log.Infof("[NATS] JetStream stream 已创建: name=%s, subjects=%v", streamName, subjects)
	return nil
}

func (r *NATSConsumerRegistry) startJetStreamConsumer(js nats.JetStreamContext, config ConsumerConfig) error {
	// stream 存在性保证：jetStream.QueueSubscribe 没找到 stream 会立即报错。
	if config.StreamName != "" {
		if err := ensureJetStreamStream(js, config.StreamName, []string{config.Subject}); err != nil {
			return err
		}
	}

	var opts []nats.SubOpt
	if config.ManualAck {
		opts = append(opts, nats.ManualAck())
	}

	_, err := js.QueueSubscribe(config.Subject, config.QueueGroup, config.Handler, opts...)
	return err
}

func (r *NATSConsumerRegistry) startCoreConsumer(config ConsumerConfig) error {
	_, err := r.client.conn.QueueSubscribe(config.Subject, config.QueueGroup, config.Handler)
	return err
}

// 以下为扩展接口，未来如需支持其他中间件可实现此接口
// type MessageMiddleware interface {
//     Init(cfg interface{}) error
//     GetClient() (interface{}, error)
//     Publish(ctx context.Context, subject string, data []byte) error
//     Close() error
//     HealthCheck(ctx context.Context) error
// }

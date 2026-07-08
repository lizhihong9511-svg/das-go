package natsclient

import (
	"fmt"
	"sync"
	"time"

	"git.utapp.cn/das-go/internal/pkg/options"
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/errors"
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/log"
	"github.com/nats-io/nats.go"
)

/**
 * @author wangshuo1
 * @time 2026/7/8 12:01
 * @desc
 * @version 1.0
 */
var (
	globalNC *nats.Conn
	once     sync.Once
	initErr  error
)

// GetClientIns 获取单例NATS连接
func GetClientIns(cfg *options.NATSOptions) (*nats.Conn, error) {
	if cfg == nil {
		return nil, fmt.Errorf("NATS配置为空")
	}

	once.Do(func() {
		optList := []nats.Option{
			nats.Name("das-fault-server"),
			nats.ReconnectWait(2 * time.Second),
			nats.MaxReconnects(10),
			nats.DisconnectErrHandler(func(_ *nats.Conn, err error) {
				log.Errorf("NATS连接断开: %v", err)
			}),
			nats.ReconnectHandler(func(nc *nats.Conn) {
				log.Infof("NATS重连成功，服务地址: %s", nc.ConnectedUrl())
			}),
			nats.ClosedHandler(func(_ *nats.Conn) {
				log.Info("NATS连接已关闭")
			}),
		}

		if cfg.Username != "" && cfg.Password != "" {
			optList = append(optList, nats.UserInfo(cfg.Username, cfg.Password))
		}

		globalNC, initErr = nats.Connect(cfg.Url, optList...)
		if initErr != nil {
			initErr = fmt.Errorf("连接NATS失败: %w", initErr)
			log.Errorf("%v", initErr)
			return
		}

		log.Infof("NATS初始化完成，连接地址: %s", globalNC.ConnectedUrl())
	})

	if initErr != nil {
		return nil, errors.Wrapf(initErr, "获取NATS客户端失败")
	}

	if globalNC == nil {
		return nil, fmt.Errorf("创建NATS实例失败")
	}

	return globalNC, nil
}

// GetConn 对外获取连接
func GetConn() *nats.Conn {
	return globalNC
}

// QueueSubscribe 队列消费（集群多实例负载均衡，业务消费推荐）
func QueueSubscribe(subject, group string, handler nats.MsgHandler) (*nats.Subscription, error) {
	if globalNC == nil {
		return nil, fmt.Errorf("NATS客户端未初始化")
	}
	return globalNC.QueueSubscribe(subject, group, handler)
}

// Subscribe 广播订阅（全实例接收）
func Subscribe(subject string, handler nats.MsgHandler) (*nats.Subscription, error) {
	if globalNC == nil {
		return nil, fmt.Errorf("NATS客户端未初始化")
	}
	return globalNC.Subscribe(subject, handler)
}

// Publish 发送普通消息
func Publish(subject string, data []byte) error {
	if globalNC == nil {
		return fmt.Errorf("NATS客户端未初始化")
	}
	return globalNC.Publish(subject, data)
}

// DrainAndClose 优雅排空并关闭连接
func DrainAndClose() error {
	if globalNC == nil {
		return nil
	}
	if err := globalNC.Drain(); err != nil {
		globalNC.Close()
		return fmt.Errorf("NATS关闭失败: %w", err)
	}
	globalNC = nil
	return nil
}

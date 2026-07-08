package fault_device_yx_change_consumer

import (
	"encoding/json"
	"fmt"
	"sync"
	"testing"
	"time"

	"git.utapp.cn/das-go/internal/das-fault-server/api"
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/log"
	"github.com/nats-io/nats.go"
)

// 全局NATS客户端连接 + 单例锁，保证全局唯一连接
var (
	natsConn *nats.Conn
	once     sync.Once
	natsUrl  = "nats://192.168.59.164:4222"
)

// InitNatsClient 单例初始化NATS连接，只会执行一次
func InitNatsClient() {
	once.Do(func() {
		// 连接配置：重连、客户端名称、断线回调
		opts := []nats.Option{
			nats.Name("fault-yx-change-test-producer"),
			nats.MaxReconnects(15),              // 最大重连次数
			nats.ReconnectWait(2 * time.Second), // 重连间隔
			// 连接断开回调
			nats.DisconnectErrHandler(func(nc *nats.Conn, err error) {
				log.Errorf("NATS 连接断开: %v", err)
			}),
			// 重连成功回调
			nats.ReconnectHandler(func(nc *nats.Conn) {
				log.Info("NATS 重连成功")
			}),
			// 连接关闭回调
			nats.ClosedHandler(func(nc *nats.Conn) {
				log.Error("NATS 客户端连接已永久关闭")
			}),
		}

		conn, err := nats.Connect(natsUrl, opts...)
		if err != nil {
			log.Fatalf("初始化NATS连接失败: %v", err)
		}

		if !conn.IsConnected() {
			log.Fatal("NATS 未建立有效连接")
		}

		natsConn = conn
		log.Infof("NATS 连接成功，服务地址: %s", natsUrl)
	})
}

// CloseNats 手动关闭NATS连接，测试结束调用释放资源
func CloseNats() {
	if natsConn != nil {
		err := natsConn.Drain()
		if err != nil {
			return
		} // 先冲刷剩余消息再关闭
		natsConn.Close()
		log.Info("NATS 连接已正常关闭")
	}
}

// SendYxChangeMsg 封装通用遥信变位消息发送方法
// subject: nats主题  msg: 待发送结构体
func SendYxChangeMsg(subject string, msg api.YxChangeSignal) error {
	// 先确保连接初始化
	InitNatsClient()

	// 连接合法性校验
	if natsConn == nil || !natsConn.IsConnected() {
		return fmt.Errorf("nats连接不可用")
	}

	// JSON序列化
	body, err := json.Marshal(msg)
	if err != nil {
		return fmt.Errorf("json序列化失败: %w", err)
	}

	// 发送消息
	err = natsConn.Publish(subject, body)
	if err != nil {
		return fmt.Errorf("nats publish失败: %w", err)
	}

	// 强制刷缓冲区，保证消息立刻发出，不走缓存
	if err := natsConn.FlushTimeout(2 * time.Second); err != nil {
		return fmt.Errorf("flush消息超时: %w", err)
	}

	log.Infof("消息发送完成 | subject:%s | payload:%s", subject, string(body))
	return nil
}

// 单元测试用例
func TestSendYxChangeMessage(t *testing.T) {
	// 测试结束后关闭连接释放资源
	t.Cleanup(func() {
		CloseNats()
	})

	topic := "YXCHG"
	msgData := api.YxChangeSignal{
		Code: "YXCHG",
		Time: 1780648027000,
		Data: []api.YxItem{
			{
				Mrid:          "PD_2027670448031064064:SwitchPos2",
				Quality:       1,
				Value:         0,
				StationMrid:   "PD_2027589069609996288",
				EquipmentMrid: "PD_2027670448031064064",
				Type:          5,
				LastTime:      1780648027000,
			},
		},
	}

	// 调用封装好的发送函数
	err := SendYxChangeMsg(topic, msgData)
	if err != nil {
		t.Fatalf("发送遥信变位消息异常: %v", err)
	}

	t.Log("✅ NATS YX变位消息发送完毕")
	time.Sleep(3 * time.Second)
}

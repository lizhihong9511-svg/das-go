package faultdeviceyxchangeconsumer

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"testing"
	"time"

	"git.utapp.cn/das-go/internal/das-fault-server/api"
	"github.com/apache/rocketmq-client-go/v2"
	"github.com/apache/rocketmq-client-go/v2/primitive"
	"github.com/apache/rocketmq-client-go/v2/producer"
)

/**
 * @author wangshuo1
 * @time 2026/6/2 14:36
 * @desc
 * @version 1.0
 */

func TestSendYxChangeMessage(t *testing.T) {
	// 从环境变量获取配置，未设置时使用默认值
	nameServers := os.Getenv("ROCKETMQ_NAMESERVERS")
	if nameServers == "" {
		nameServers = "192.168.52.189:19876"
	}
	accessKey := os.Getenv("ROCKETMQ_ACCESS_KEY")
	if accessKey == "" {
		accessKey = "mqadmin"
	}
	secretKey := os.Getenv("ROCKETMQ_SECRET_KEY")
	if secretKey == "" {
		secretKey = "UrOc#39KhMUu3P@4"
	}

	// 创建生产者
	p, err := rocketmq.NewProducer(
		producer.WithNameServer([]string{nameServers}),
		producer.WithCredentials(primitive.Credentials{
			AccessKey: accessKey,
			SecretKey: secretKey,
		}),
	)
	if err != nil {
		t.Fatalf("创建生产者失败: %v", err)
	}

	if err := p.Start(); err != nil {
		t.Fatalf("启动生产者失败: %v", err)
	}
	defer func() {
		_ = p.Shutdown()
	}()

	// 构造消息体
	msgData := api.YxChangeSignal{
		Code: "YXCHG",
		Time: 1779522052000,
		Data: []api.YxItem{
			{
				Mrid:          "PD_1977740077962973184:SwitchPos",
				Quality:       1,
				Value:         0,
				StationMrid:   "PD_30000000_1977730158891192320",
				EquipmentMrid: "PD_1977740077962973184",
				Type:          5,
				LastTime:      1779522052000,
			},
		},
	}

	body, err := json.Marshal(msgData)
	if err != nil {
		t.Fatalf("序列化消息失败: %v", err)
	}

	// 创建消息并设置 Tag
	msg := primitive.NewMessage("ZNYFK_DTCHG", body)
	msg.WithTag("YXCHG")

	// 发送同步消息
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	res, err := p.SendSync(ctx, msg)
	if err != nil {
		t.Fatalf("发送消息失败: %v", err)
	}

	t.Logf("✅ 消息发送成功")
	t.Logf("   MessageId: %s", res.MsgID)
	t.Logf("   Topic: %s", "ZNYFK_DTCHG")
	t.Logf("   Tag: YXCHG")
	t.Logf("   Body: %s", string(body))

	fmt.Println("\n⏳ 等待消费者处理（约 3 秒）...")
	time.Sleep(3 * time.Second)
	fmt.Println("💡 请检查消费者日志，确认是否收到并正确处理了该条消息")
}

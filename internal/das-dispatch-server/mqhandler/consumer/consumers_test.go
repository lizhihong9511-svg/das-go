package consumer

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"testing"
	"time"

	"git.utapp.cn/das-go/internal/das-dispatch-server/api"
	"github.com/apache/rocketmq-client-go/v2"
	"github.com/apache/rocketmq-client-go/v2/primitive"
	"github.com/apache/rocketmq-client-go/v2/producer"
)

// TestSendMessageToConsumer 发送测试消息到消费者
func TestSendMessageToConsumer(t *testing.T) {
	// 从环境变量获取RocketMQ配置，如果未设置则使用默认值
	nameServers := os.Getenv("ROCKETMQ_NAMESERVERS")
	if nameServers == "" {
		nameServers = "192.168.59.161:19876" // 使用您之前的配置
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

	// 启动生产者
	err = p.Start()
	if err != nil {
		t.Fatalf("启动生产者失败: %v", err)
	}
	defer func() {
		err := p.Shutdown()
		if err != nil {
			t.Errorf("关闭生产者失败: %v", err)
		}
	}()
	/*
		{"code":"YXCHG","time":1776670059,"data":[{"mrid":"PD_2044612943516069888:SwitchPos","quality":1,"value":1}]}
	*/
	// 构造遥信变更消息数据
	messageData := api.YxChangeMessage{
		Code: "YXCHG",
		Time: 1776268799203,
		Data: []api.YxChangeItem{
			{
				Mrid: "PD_2027665168736116736:SwitchPos",
				//Mrid:          "PD_2044612943516069888:SwitchPos",
				Quality:       1,
				Value:         0,
				StationMrid:   "PD_2031622024219127808",
				EquipmentMrid: "PD_1977647594067300002",
				Type:          10009,
				LastTime:      1776268789202,
			},
		},
	}

	// 序列化消息
	jsonData, err := json.Marshal(messageData)
	if err != nil {
		t.Fatalf("序列化消息失败: %v", err)
	}

	// 创建消息对象
	msg := &primitive.Message{
		Topic: YxChgTopic, // 使用常量ZNYFK_DTCHG
		Body:  jsonData,
	}

	// 设置消息标签为YXCHG
	msg.WithTag("YXCHG")

	// 发送消息
	ctx := context.Background()
	res, err := p.SendSync(ctx, msg)
	if err != nil {
		t.Fatalf("发送消息失败: %v", err)
	}

	fmt.Printf("✅ 发送消息成功!\n")
	fmt.Printf("   MessageId: %s\n", res.MsgID)
	fmt.Printf("   Offset: %d\n", res.QueueOffset)
	fmt.Printf("   Topic: %s\n", YxChgTopic)
	fmt.Printf("   Tag: YXCHG\n")
	fmt.Printf("   Body: %s\n", string(jsonData))

	// 等待一会儿，让消息被消费者处理
	fmt.Println("\n⏳ 等待消费者处理消息...")
	time.Sleep(3 * time.Second)

	fmt.Println("\n💡 检查您的消费者日志，确认消息是否被正确处理")
	fmt.Println("   如果一切正常，您应该能在日志中看到类似 '收到遥信变位信息:...' 的消息")
}

package natsconsumer

import (
	"context"
	"encoding/json"
	"sync"
	"testing"
	"time"

	"git.utapp.cn/das-go/internal/pkg/message"
	"git.utapp.cn/das-go/internal/pkg/options"
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/log"
	"github.com/nats-io/nats.go"
	"github.com/stretchr/testify/assert"
)

func TestConsumerReceiveMessage(t *testing.T) {
	log.Init(log.NewOptions())

	cfg := &options.NATSOptions{
		Url:        "nats://192.168.59.164:4222",
		ServerName: "test-consumer",
		QueueGroup: "test-consumer-group",
	}

	err := message.InitNATS(cfg)
	assert.NoError(t, err, "初始化NATS失败")

	natsClient, err := message.GetNATSClient()
	assert.NoError(t, err, "获取NATS客户端失败")

	var mu sync.Mutex
	receivedMessages := make([]string, 0)

	handler := func(msg *nats.Msg) {
		mu.Lock()
		defer mu.Unlock()

		receivedMessages = append(receivedMessages, string(msg.Data))
		t.Logf("收到消息 [%s]: %s", msg.Subject, string(msg.Data))
	}

	subjects := []string{TopicA, TopicB}
	for _, subject := range subjects {
		_, err := natsClient.Conn().QueueSubscribe(subject, "test-consumer-group", handler)
		assert.NoError(t, err, "订阅主题 %s 失败", subject)
		t.Logf("成功订阅主题: %s", subject)
	}

	time.Sleep(500 * time.Millisecond)

	ctx := context.Background()
	testMessages := []struct {
		subject string
		data    map[string]interface{}
	}{
		{
			subject: TopicA,
			data: map[string]interface{}{
				"code":      "TEST",
				"message":   "测试消息A",
				"timestamp": time.Now().UnixMilli(),
			},
		},
		{
			subject: TopicB,
			data: map[string]interface{}{
				"code":      "TEST",
				"message":   "测试消息B",
				"timestamp": time.Now().UnixMilli(),
			},
		},
	}

	for _, tm := range testMessages {
		dataBytes, _ := json.Marshal(tm.data)
		err = natsClient.Publish(ctx, tm.subject, dataBytes)
		assert.NoError(t, err, "发送消息到 %s 失败", tm.subject)
	}

	time.Sleep(1 * time.Second)

	mu.Lock()
	defer mu.Unlock()

	assert.Equal(t, 2, len(receivedMessages), "应该收到2条消息")
	t.Logf("共收到 %d 条消息", len(receivedMessages))
}

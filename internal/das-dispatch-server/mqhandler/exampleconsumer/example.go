// @File example.go
// @Description
// @Author  wuhanqin
// @Create  2023/4/9 10:12

package exampleconsumer

import (
	"context"
	"fmt"
	"git.utapp.cn/das-go/internal/das-dispatch-server/store/rocketmqclient"
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/log"
	"github.com/apache/rocketmq-client-go/v2/consumer"
	"github.com/apache/rocketmq-client-go/v2/primitive"
)

var handler = func(ctx context.Context, msgs ...*primitive.MessageExt) (consumer.ConsumeResult, error) {
	for i := range msgs {
		fmt.Printf("消息主题>>>: %v \n", msgs[i].Topic)
		fmt.Printf("消息内容>>>: %v \n", string(msgs[i].Body))
	}

	return consumer.ConsumeSuccess, nil
}

func Consume(ctx context.Context, c *rocketmqclient.Client) error {
	log.Infof("监听主题: %s", rocketmqclient.ExampleTopic)
	err := c.Consumer(ctx, rocketmqclient.ExampleTopic, handler)
	if err != nil {
		return err
	}

	return nil
}

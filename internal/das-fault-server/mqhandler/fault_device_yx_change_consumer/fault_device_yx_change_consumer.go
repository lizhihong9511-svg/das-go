package fault_device_yx_change_consumer

import (
	"context"
	"encoding/json"

	"git.utapp.cn/das-go/internal/das-fault-server/api"
	"git.utapp.cn/das-go/internal/das-fault-server/constant"
	"git.utapp.cn/das-go/internal/das-fault-server/service"
	"git.utapp.cn/das-go/internal/das-fault-server/store/database"
	"git.utapp.cn/das-go/internal/das-fault-server/store/rocketmqclient"
	"git.utapp.cn/das-go/internal/das-fault-server/task"
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/log"
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/queue/rocketmqx"
	"github.com/apache/rocketmq-client-go/v2/consumer"
	"github.com/apache/rocketmq-client-go/v2/primitive"
	"go.uber.org/zap"
)

/**
 * @author wangshuo1
 * @time 2026/6/2 13:51
 * @desc
 * @version 1.0
 */

//对应：OnOffrRocketMQListener

var handler = func(ctx context.Context, msgs ...*primitive.MessageExt) (consumer.ConsumeResult, error) {
	for _, msg := range msgs {
		log.Info("收到故障相关消息", zap.Any("message", msg))
		var yxChangeSignal api.YxChangeSignal
		// 反序列化：msg.Body是JSON数组
		err := json.Unmarshal(msg.Body, &yxChangeSignal)
		if err != nil {
			log.Errorf("JSON 解析失败: %v, 原始消息: %s", err, string(msg.Body))
			// 解析失败返回失败，让 RocketMQ 重试（可选）
			return consumer.ConsumeRetryLater, err
		}

		srv := service.NewService()
		repo, _ := database.GetRDSFactory()
		srv.HandleYxChangeSignal(ctx, yxChangeSignal, repo, task.NewLaunchTripFunc(srv, repo))

	}

	return consumer.ConsumeSuccess, nil
}

func Consume(ctx context.Context, c *rocketmqclient.Client) error {

	topic := constant.FaultYxChangeTopic

	log.Infof("监听主题: %s", topic)
	err := c.Consumer(ctx, topic, handler,
		rocketmqx.WithConsumerGroupName(constant.YXConsumerGroup),
		rocketmqx.WithTagExpression("*"),
	)
	if err != nil {
		return err
	}

	c.StartConsumers()

	log.Infof("消费者启动成功，正在监听消息...")
	return nil
}

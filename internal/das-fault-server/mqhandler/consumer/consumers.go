// @File consumers.go
// @Description 消费者列表
// @Author  wuhanqin
// @Create  2023/4/8 22:12

package consumer

import (
	"context"

	"git.utapp.cn/das-go/internal/das-fault-server/mqhandler/fault_device_yx_change_consumer"
	"git.utapp.cn/das-go/internal/das-fault-server/store/rocketmqclient"
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/log"
)

const YxChgTopic = "ZNYFK_DTCHG"

// RegisterMQConsumers 注册所有的消费者(建议在程序启动的时候运行该方法)
func RegisterMQConsumers(ctx context.Context, cli *rocketmqclient.Client) {
	log.Info("开始注册RocketMQ消费者...")

	// 注册FA消息消费者
	log.Info("注册FA消息消费者...")
	if err := fault_device_yx_change_consumer.Consume(ctx, cli); err != nil {
		log.Errorf("注册FA消息消费者失败(服务将继续启动): %v", err)
		log.Warnf("请检查: 1) Topic是否已创建 2) ACL配置是否正确 3) RocketMQ服务是否可达")
	}
}

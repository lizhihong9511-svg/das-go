// @File consumers.go
// @Description 消费者列表
// @Author  wuhanqin
// @Create  2023/4/8 22:12

package consumer

import (
	"context"
	"git.utapp.cn/das-go/internal/das-config-server/mqhandler/alarmmessageconsumer"
	"git.utapp.cn/das-go/internal/das-config-server/mqhandler/basicalarmconsumer"
	"git.utapp.cn/das-go/internal/das-config-server/mqhandler/frequentalarmconsumer"
	"git.utapp.cn/das-go/internal/das-config-server/mqhandler/historyoperateconsumer"
	"git.utapp.cn/das-go/internal/das-config-server/service/srv_interface"
	"git.utapp.cn/das-go/internal/das-config-server/store/rocketmqclient"
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/log"
)

// RegisterMQConsumers 注册所有的消费者(建议在程序启动的时候运行该方法)
func RegisterMQConsumers(ctx context.Context, cli *rocketmqclient.Client, srv srv_interface.Service) {
	// 注册告警消息消费者
	if err := alarmmessageconsumer.Consume(ctx, cli, srv); err != nil {
		log.Errorf("注册告警消息消费者失败: %v", err)
	}

	// 注册基础告警消费者
	if err := basicalarmconsumer.Consume(ctx, cli, srv); err != nil {
		log.Errorf("注册基础告警消费者失败: %v", err)
	}

	// 注册频繁告警消费者
	if err := frequentalarmconsumer.Consume(ctx, cli, srv); err != nil {
		log.Errorf("注册频繁告警消费者失败: %v", err)
	}

	// 注册历史操作记录消费者
	if err := historyoperateconsumer.Consume(ctx, cli, srv); err != nil {
		log.Errorf("注册历史操作记录消费者失败: %v", err)
	}
}

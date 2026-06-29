// @File consumers.go
// @Description 消费者列表
// @Author  wuhanqin
// @Create  2023/4/8 22:12

package consumer

import (
	"context"
	"git.utapp.cn/das-go/internal/das-config-server/mqhandler/alarmmessageconsumer"
	"git.utapp.cn/das-go/internal/das-config-server/mqhandler/basicalarmconsumer"
	"git.utapp.cn/das-go/internal/das-config-server/mqhandler/black_start_consumer"
	"git.utapp.cn/das-go/internal/das-config-server/mqhandler/frequentalarmconsumer"
	"git.utapp.cn/das-go/internal/das-config-server/mqhandler/historyoperateconsumer"
	"git.utapp.cn/das-go/internal/das-config-server/service/srv_interface"
	"git.utapp.cn/das-go/internal/das-config-server/store/rocketmqclient"
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/log"
)

// RegisterMQConsumers 注册所有的消费者(建议在程序启动的时候运行该方法)
// 注意: 消费者注册失败不会阻塞服务启动,仅记录错误日志
func RegisterMQConsumers(ctx context.Context, cli *rocketmqclient.Client, srv srv_interface.Service) {
	log.Info("开始注册RocketMQ消费者...")

	// 注册告警消息消费者
	log.Info("注册告警消息消费者...")
	if err := alarmmessageconsumer.Consume(ctx, cli, srv); err != nil {
		log.Errorf("注册告警消息消费者失败(服务将继续启动): %v", err)
		log.Warnf("请检查: 1) Topic是否已创建 2) ACL配置是否正确 3) RocketMQ服务是否可达")
	}

	// 注册基础告警消费者
	log.Info("注册基础告警消费者...")
	if err := basicalarmconsumer.Consume(ctx, cli, srv); err != nil {
		log.Errorf("注册基础告警消费者失败(服务将继续启动): %v", err)
		log.Warnf("请检查: 1) Topic是否已创建 2) ACL配置是否正确 3) RocketMQ服务是否可达")
	}

	// 注册频繁告警消费者
	log.Info("注册频繁告警消费者...")
	if err := frequentalarmconsumer.Consume(ctx, cli, srv); err != nil {
		log.Errorf("注册频繁告警消费者失败(服务将继续启动): %v", err)
		log.Warnf("请检查: 1) Topic是否已创建 2) ACL配置是否正确 3) RocketMQ服务是否可达")
	}

	// 注册历史操作记录消费者
	log.Info("注册历史操作记录消费者...")
	if err := historyoperateconsumer.Consume(ctx, cli, srv); err != nil {
		log.Errorf("注册历史操作记录消费者失败(服务将继续启动): %v", err)
		log.Warnf("请检查: 1) Topic是否已创建 2) ACL配置是否正确 3) RocketMQ服务是否可达")
	}

	// 注册储能黑启动消费者
	log.Info("注册储能黑启动消费者...")
	if err := black_start_consumer.Consume(ctx, cli, srv); err != nil {
		log.Errorf("注册储能黑启动消费者失败(服务将继续启动): %v", err)
		log.Warnf("请检查: 1) Topic是否已创建 2) ACL配置是否正确 3) RocketMQ服务是否可达")
	}

	log.Info("RocketMQ消费者注册完成(部分消费者可能注册失败,请检查上方日志)")
}

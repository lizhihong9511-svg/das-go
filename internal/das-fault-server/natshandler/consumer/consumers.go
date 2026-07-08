// @File consumers.go
// @Description 消费者列表
// @Author  wuhanqin
// @Create  2023/4/8 22:12

package consumer

import (
	"git.utapp.cn/das-go/internal/das-fault-server/natshandler/fault_device_yx_change_consumer"
	genericoptions "git.utapp.cn/das-go/internal/pkg/options"
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/log"
)

// RegisterNATSConsumers 注册NATS消费者
func RegisterNATSConsumers(natsOpt *genericoptions.NATSOptions) error {
	log.Info("开始注册NATS消费者...")
	if err := fault_device_yx_change_consumer.RegisterNatsConsumers(natsOpt); err != nil {
		log.Errorf("注册NATS消费者失败(服务将继续启动): %v", err)
		return err
	}
	return nil
}

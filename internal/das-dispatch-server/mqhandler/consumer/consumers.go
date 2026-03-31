// @File consumers.go
// @Description 消费者列表
// @Author  wuhanqin
// @Create  2023/4/8 22:12

package consumer

import (
	//srvv1 "das-go/internal/das-graph-server-server/service/v1"
	"context"
	"git.utapp.cn/das-go/internal/das-dispatch-server/store/rocketmqclient"
)

// RegisterMQConsumers 注册所有的消费者(建议在程序启动的时候运行该方法)
func RegisterMQConsumers(ctx context.Context, cli *rocketmqclient.Client) {
	//srv := srvv1.NewService()
	//err := msfwCommClientNotificationTopic.Consume(ctx, cli, srv)
	//if err != nil {
	//	log.Error(err.Error())
	//}

}

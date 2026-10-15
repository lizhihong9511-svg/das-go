package natsconsumer

import (
	"context"
	"encoding/json"

	"git.utapp.cn/das-go/internal/das-fault-server/api"
	"git.utapp.cn/das-go/internal/das-fault-server/service"
	"git.utapp.cn/das-go/internal/das-fault-server/store/database"
	"git.utapp.cn/das-go/internal/das-fault-server/task"
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/log"
	"github.com/nats-io/nats.go"
)

// NATS消息监听---等价于---->OnOffrRocketMQListener
func handleYxChangeFault(msg *nats.Msg) {
	ctx := context.Background()
	handleFault(ctx, msg)

}

func handleFault(ctx context.Context, msg *nats.Msg) {
	log.Infof("收到遥信变位消息: %s", string(msg.Data))
	body := msg.Data
	var yxChangeSignal api.YxChangeSignal
	err := json.Unmarshal(body, &yxChangeSignal)
	if err != nil {
		log.Errorf("消息JSON反序列化失败: %v, 原始内容:%s", err, string(body))
		return
	}
	srv := service.NewService()
	repo, _ := database.GetRDSFactory()
	srv.HandleYxChangeSignal(ctx, yxChangeSignal, repo, task.NewLaunchTripFunc(srv, repo))
}

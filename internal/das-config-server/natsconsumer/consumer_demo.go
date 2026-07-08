package natsconsumer

import (
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/log"
	"github.com/nats-io/nats.go"
)

func handleBasicAlarm(msg *nats.Msg) {
	log.Infof("[基础告警] 收到消息 - Subject: %s, 内容: %s", msg.Subject, string(msg.Data))
}

func handleFrequentAlarm(msg *nats.Msg) {
	log.Infof("[频繁告警] 收到消息 - Subject: %s, 内容: %s", msg.Subject, string(msg.Data))
}

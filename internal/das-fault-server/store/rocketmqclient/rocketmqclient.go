// @File rocketmq.go
// @Description
// @Author  wuhanqin
// @Create  2023/4/7 9:02

package rocketmqclient

import (
	"fmt"
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/errors"
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/queue/rocketmqx"
	"sync"
)

type Client struct {
	*rocketmqx.RocketMQ
}

var (
	cli  *Client
	once sync.Once
	err  error
)

func GetClientIns(opts *rocketmqx.RocketMQOptions) (*Client, error) {
	if opts == nil && cli == nil {
		return nil, fmt.Errorf("获取RocketMQ客户端失败")
	}

	once.Do(func() {
		cli = &Client{}
		cli.RocketMQ, err = rocketmqx.NewRocketMQ(opts)
	})

	if err != nil {
		return nil, errors.Wrapf(err, "连接RocketMQ失败: %s", err.Error())
	}

	if cli == nil || cli.RocketMQ == nil {
		return nil, errors.Wrapf(err, "创建RocketMQ实例失败: %s", err.Error())
	}

	return cli, nil
}

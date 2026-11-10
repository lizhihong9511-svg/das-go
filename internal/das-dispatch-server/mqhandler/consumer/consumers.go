// @File consumers.go
// @Description 消费者列表
// @Author  wuhanqin
// @Create  2023/4/8 22:12

package consumer

import (
	"context"
	"encoding/json"
	"git.utapp.cn/das-go/internal/das-dispatch-server/api"
	"git.utapp.cn/das-go/internal/das-dispatch-server/store/mqttclient"
	"git.utapp.cn/das-go/internal/das-dispatch-server/store/rocketmqclient"
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/log"
	"github.com/apache/rocketmq-client-go/v2/consumer"
	"github.com/apache/rocketmq-client-go/v2/primitive"
)

const YxChgTopic = "ZNYFK_DTCHG"

// OperationWrapper 操作MQ包装类（与 Java OperationMQTTReqDTO 结构对齐）
type OperationWrapper struct {
	Code      string               `json:"code"`      // 类型代码
	Timestamp int64                `json:"timestamp"` // 时间戳(毫秒)
	Data      OperationWrapperData `json:"data"`      // 操作数据
}

// OperationWrapperData 操作数据体
type OperationWrapperData struct {
	DeviceId string `json:"deviceId"` // 设备ID
	OtherId  string `json:"otherId"`  // 牌ID, 遥测遥信点位ID, 跳接线ID
}

// RegisterMQConsumers 注册所有的消费者(建议在程序启动的时候运行该方法)
func RegisterMQConsumers(ctx context.Context, cli *rocketmqclient.Client) {
	// 创建消费者组
	err := cli.Consumer(ctx, YxChgTopic, func(ctx context.Context, msgList ...*primitive.MessageExt) (consumer.ConsumeResult, error) {
		for _, msg := range msgList {
			if msg.GetTags() == "YXCHG" {
				log.Infof("收到遥信变位信息:%s", string(msg.Body))
				if mqttclient.Cli == nil {
					return consumer.ConsumeRetryLater, nil
				}
				var yxChangeMessage api.YxChangeMessage
				if err := json.Unmarshal(msg.Body, &yxChangeMessage); err != nil {
					log.Errorf("json.Unmarshal error: %v", err)
					return consumer.ConsumeSuccess, nil
				}
				for _, item := range yxChangeMessage.Data {
					if item.Mrid == "" {
						continue
					}
					mqttMsg := OperationWrapper{
						Code:      "MANUAL_SET_YX",
						Timestamp: yxChangeMessage.Time,
						Data: OperationWrapperData{
							DeviceId: item.EquipmentMrid,
							OtherId:  item.Mrid,
						},
					}
					ms, _ := json.Marshal(mqttMsg)
					mqttclient.Cli.Publish("/UIOT/T30/OPERATION", 0, false, ms)
				}
			}
		}
		return consumer.ConsumeSuccess, nil
	})
	if err != nil {
		log.Fatalf("Rocketmq 订阅主题%s,失败: %v", YxChgTopic, err)
	}
}

package black_start_consumer

import (
	"context"
	"encoding/json"
	"git.utapp.cn/das-go/internal/das-config-server/api"
	"git.utapp.cn/das-go/internal/das-config-server/common"
	"git.utapp.cn/das-go/internal/das-config-server/model/das-yfk/tbaseequipment"
	"git.utapp.cn/das-go/internal/das-config-server/service/srv_interface"
	"git.utapp.cn/das-go/internal/das-config-server/store/rocketmqclient"
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/log"
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/queue/rocketmqx"
	"github.com/apache/rocketmq-client-go/v2/consumer"
	"github.com/apache/rocketmq-client-go/v2/primitive"
)

const (
	// ConsumerGroup 消费者组名称
	ConsumerGroup = common.BLACK_START_CONSUMERGROUP
	// Topic 消息主题
	Topic = common.BLACK_START_MESSAGE_YXCHG
	// TagExpression TAG表达式
	TagExpression = common.BLACK_START_TAG
)

var handler func(srv srv_interface.Service) func(ctx context.Context, msgs ...*primitive.MessageExt) (consumer.ConsumeResult, error)

func init() {
	handler = func(srv srv_interface.Service) func(ctx context.Context, msgs ...*primitive.MessageExt) (consumer.ConsumeResult, error) {
		return func(ctx context.Context, msgs ...*primitive.MessageExt) (consumer.ConsumeResult, error) {
			for _, msg := range msgs {
				if err := handleMessage(ctx, srv, msg); err != nil {
					log.Errorf("消费历史操作消息失败，跳过: %v, MsgId: %s", err, msg.MsgId)
					// 跳过失败消息，继续处理下一条
					continue
				}
			}
			// 所有消息都确认（包括失败的）
			return consumer.ConsumeSuccess, nil
		}
	}
}

// handleMessage 处理单条消息
func handleMessage(ctx context.Context, srv srv_interface.Service, msg *primitive.MessageExt) error {
	return HandleMessage(ctx, srv, msg.Body)
}

// HandleMessage processes a black-start payload from any message transport.
func HandleMessage(ctx context.Context, srv srv_interface.Service, body []byte) error {
	message := string(body)
	log.Infof("收到遥信变位数据！数据详情：: %s", message)
	return blackStartOffGrid(ctx, srv, message)
}

// blackStartOffGrid 黑启动离网数据处理
func blackStartOffGrid(ctx context.Context, srv srv_interface.Service, message string) error {
	// 解析消息
	var yxChangeWrapper *api.YxChangeWrapper
	if err := json.Unmarshal([]byte(message), &yxChangeWrapper); err != nil {
		log.Errorf("解析消息失败! 消息=%s, 错误=%v", message, err)
		return nil
	}
	if yxChangeWrapper != nil && len(yxChangeWrapper.Data) != 0 {
		if "YXCHG" == yxChangeWrapper.Code {
			var gridConnectedSwitchs []*tbaseequipment.TBaseEquipment
			//查询所有FTU，是否为聚合体来判断是否是并网开关
			srv.Store().GetGORMDB().WithContext(ctx).Model(&tbaseequipment.TBaseEquipment{}).Where("equipment_type = ?", 20004).Where("aggregate = ?", 1).Find(&gridConnectedSwitchs)
			if gridConnectedSwitchs == nil || len(gridConnectedSwitchs) == 0 {
				log.Errorf("没有找到并网FTU开关,无法进行储能黑启动！")
				return nil
			}
			haveGridConnectedSwitch := make(map[string]tbaseequipment.TBaseEquipment)
			var blackStartOffGridSwitch []string
			for _, gridConnectedSwitch := range gridConnectedSwitchs {
				haveGridConnectedSwitch[gridConnectedSwitch.Mrid] = *gridConnectedSwitch
			}
			for _, yxChange := range yxChangeWrapper.Data {
				//5是开关变位的遥信类型
				//判断质量码是否有效
				if yxChange == nil || yxChange.Type != 5 || yxChange.Quality != 1 || yxChange.Value != 0 {
					continue
				}
				pointMrid := yxChange.Mrid
				if pointMrid == "" {
					log.Errorf("遥信变位数据点Mrid为空, %s", message)
					continue
				}
				equipmentMrid := yxChange.EquipmentMrid
				if _, ok := haveGridConnectedSwitch[equipmentMrid]; !ok {
					log.Errorf("遥信变位数据点Mrid对应的设备不是并网FTU开关, %s", message)
					continue
				} else {
					blackStartOffGridSwitch = append(blackStartOffGridSwitch, equipmentMrid)
				}
			}
			if len(blackStartOffGridSwitch) != 0 {
				log.Infof("存在并网FTU开关变位数据: %v，开始进行黑启动离网流程判断", blackStartOffGridSwitch)
				// 进行黑启动离网流程判断

			}
		}
	}
	return nil
}

// Consume 注册历史操作记录消费者
func Consume(ctx context.Context, c *rocketmqclient.Client, srv srv_interface.Service) error {
	log.Infof("监听主题: %s, 消费者组: %s, TAG: %s", Topic, ConsumerGroup, TagExpression)

	// 使用自定义handler
	h := handler(srv)

	// 使用 rocketmqx.WithConsumerGroupName 指定消费者组
	// 使用 rocketmqx.WithTagExpression 指定标签表达式
	err := c.Consumer(ctx, Topic, h,
		rocketmqx.WithConsumerGroupName(ConsumerGroup),
		rocketmqx.WithTagExpression(TagExpression),
	)
	if err != nil {
		return err
	}

	return nil
}

package natsconsumer

import (
	"context"
	"encoding/json"
	"time"

	"git.utapp.cn/das-go/internal/das-fault-server/api"
	"git.utapp.cn/das-go/internal/das-fault-server/constant"
	"git.utapp.cn/das-go/internal/das-fault-server/service"
	"git.utapp.cn/das-go/internal/das-fault-server/store/mqttclient"
	"git.utapp.cn/das-go/internal/das-fault-server/utils"
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/log"
	"github.com/google/uuid"
	"github.com/nats-io/nats.go"
)

/**
 * @author wangshuo1
 * @time 2026/7/9 11:51
 * @desc
 * @version 1.0
 */

const (
	MqttTopicNotify = "/UIOT/HB/T30/NOTIFY_FAULT_DEVICE_COLOR"
)

// 故障类型白名单，等价原 FAULT_TYPE_SET
var faultTypeSet = map[int]struct{}{
	10006: {}, // 事故总
	10008: {}, // 过流
	10009: {}, // 速断
	10010: {}, // 零序
	10011: {}, // 接地
}

func saveYxChangeSignal(msg *nats.Msg) {
	log.Infof("[遥信变位] 收到消息 - Subject: %s, 内容: %s", msg.Subject, string(msg.Data))
	ctx := context.Background()
	srv := service.NewService()
	mqttClient := mqttclient.Cli.Client
	redisClient, _ := utils.RedisDB("DB1")
	body := msg.Data
	var yxChangeSignal *api.YxChangeSignal
	err := json.Unmarshal(body, &yxChangeSignal)
	if err != nil {
		log.Errorf("解析遥信消息失败: %v, 原始内容:%s", err, string(body))
		return
	}

	if yxChangeSignal == nil || yxChangeSignal.Code != "YXCHG" {
		return
	}

	for _, item := range yxChangeSignal.Data {
		if item == nil {
			continue
		}
		if item.Value == 0 {
			redisVal := srv.FaBasicFunction().GetYxData(ctx, redisClient, constant.YX_DATA_PREFIX_KEY+item.Mrid)
			if redisVal == nil {
				msg := map[string]interface{}{
					"id":       uuid.New().String(),
					"code":     "NOTIFY_FAULT_DEVICE_COLOR_CLEAR",
					"sendTime": time.Now().Format("2006-01-02 15:04:05.000"),
					"data":     item.Mrid,
				}
				data, err := json.Marshal(msg)
				if err != nil {
					log.Errorf("序列化清除着色消息失败: %v", err)
					continue
				}
				token := mqttClient.Publish(MqttTopicNotify, 1, false, data)
				if token.Wait() && token.Error() != nil {
					log.Errorf("MQTT发送清除着色消息失败: %v", token.Error())
				}
			}
		}
		if _, ok := faultTypeSet[item.Type]; !ok {
			continue
		}

		item.LastTime = yxChangeSignal.Time
		log.Info("遥信变化消息", log.Any("data", item))
		key := constant.YX_DATA_PREFIX_KEY + item.Mrid

		// 通知前端刷新故障着色
		existing := srv.FaBasicFunction().GetYxData(ctx, redisClient, key)
		if existing == nil || item.LastTime == existing.LastTime {
			msg := map[string]interface{}{
				"id":       uuid.New().String(),
				"code":     "NOTIFY_FAULT_DEVICE_COLOR",
				"sendTime": time.Now().Format("2006-01-02 15:04:05.000"),
				"data":     item.Mrid,
			}
			data, err := json.Marshal(msg)
			if err != nil {
				log.Errorf("序列化着色通知消息失败: %v", err)
			} else {
				token := mqttClient.Publish(MqttTopicNotify, 1, false, data)
				if token.Wait() && token.Error() != nil {
					log.Errorf("MQTT发送故障着色通知失败: %v", token.Error())
				}
			}
		}

		if err := srv.FaBasicFunction().SaveYxData(ctx, redisClient, key, item); err != nil {
			log.Errorf("保存遥信数据失败: %v, 原始内容:%s", err, string(body))
		}
	}

}

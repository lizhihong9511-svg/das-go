package mqhandler

import (
	"context"
	"encoding/json"
	"time"

	"git.utapp.cn/das-go/internal/das-basic-server/api"
	"git.utapp.cn/das-go/internal/das-basic-server/async"
	"git.utapp.cn/das-go/internal/das-basic-server/constants"
	"git.utapp.cn/das-go/internal/das-basic-server/enums"
	"git.utapp.cn/das-go/internal/das-basic-server/model"
	"git.utapp.cn/das-go/internal/das-basic-server/store"
	"git.utapp.cn/das-go/internal/das-basic-server/store/mqttclient"
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/log"
	"github.com/nats-io/nats.go"
)

const (
	// HangtagConsumerGroup 消费者组名称
	HangtagConsumerGroup = "ZNYFK_DATASERVICE_RESPOND_HANGTAG_GO"
	// HangtagTopic NATS subject
	HangtagTopic = constants.MQSubjectHangtagRespond
	// HangtagMQTTPublishTopic MQTT 默认发布主题（与 Java mqttConfig.getPublishTopic() 对齐）
	HangtagMQTTPublishTopic = "/UIOT/HB/T30/OPERATION"
)

// HangtagHandler 挂牌/摘牌响应消息处理器
type HangtagHandler struct {
	repo store.HistoryOperateRepository
}

// NewHangtagHandler 创建处理器
func NewHangtagHandler(repo store.HistoryOperateRepository) *HangtagHandler {
	return &HangtagHandler{repo: repo}
}

// operationMQTTReqDTO 运行操作MQTT请求消息体（与 Java OperationMQTTReqDTO 对齐）
type operationMQTTReqDTO struct {
	Code      string              `json:"code"`
	Timestamp int64               `json:"timestamp"`
	Data      operationMQTTReqData `json:"data"`
}

type operationMQTTReqData struct {
	DeviceId string `json:"deviceId"`
	OtherId  string `json:"otherId"`
	Operator string `json:"operator"`
	GraphId  string `json:"graphId"`
}

// Handle 处理 NATS 消息
func (h *HangtagHandler) Handle(msg *nats.Msg) {
	log.Infof("======> 收到 \"挂牌或摘牌\" 响应消息: %s", string(msg.Data))

	var rspInfo api.HangtagRspInfo
	if err := json.Unmarshal(msg.Data, &rspInfo); err != nil {
		log.Errorf("【挂牌或摘牌响应】解析消息失败! 消息=%s, 错误=%v", string(msg.Data), err)
		return
	}

	if rspInfo.UUID == "" {
		log.Warnf("【挂牌或摘牌响应】消息中的UUID为空！过滤掉！ 消息=%+v", rspInfo)
		return
	}
	if len(rspInfo.Data) == 0 {
		log.Warnf("【挂牌或摘牌响应】消息中的data为空！过滤掉！ 消息=%+v", rspInfo)
		return
	}

	ctx := context.Background()

	// 更新操作记录
	h.updateOperationRecord(ctx, &rspInfo)

	// 发送 MQTT 消息
	h.sendMqttMessage(ctx, &rspInfo)
}

func (h *HangtagHandler) updateOperationRecord(ctx context.Context, rspInfo *api.HangtagRspInfo) {
	for _, rspData := range rspInfo.Data {
		recordId := rspInfo.UUID

		record, err := h.repo.GetById(ctx, recordId)
		if err != nil {
			log.Errorf("根据uuid[%s]查询操作记录失败: %v", recordId, err)
			continue
		}
		if record == nil {
			log.Warnf("【挂牌或摘牌响应】未找到uuid[%s]对应的操作记录", recordId)
			continue
		}

		h.updateRecordFromResponse(record, &rspData)
		if err := h.repo.UpdateById(ctx, record); err != nil {
			log.Errorf("更新操作记录失败, uuid=%s: %v", recordId, err)
			continue
		}

		log.Infof("更新挂牌或摘牌操作记录成功, uuid=%s, type=%d, result=%d", recordId, rspData.Type, rspData.Result)
	}
}

func (h *HangtagHandler) updateRecordFromResponse(record *model.HistoryOperate, rspData *api.HangtagRspData) {
	resultDesc := "未知"
	switch rspData.Result {
	case 0:
		resultDesc = "失败"
	case 1:
		resultDesc = "成功"
	case 2:
		resultDesc = "超时"
	}

	var operateType *enums.OperateType
	if rspData.Type == 1 {
		operateType = enums.HangTag
	} else if rspData.Type == 0 {
		operateType = enums.DelTag
	}

	record.Result = rspData.Result
	if operateType != nil {
		record.Content = operateType.Desc + "-" + resultDesc
	}
	record.OperateStatus = "COMPLETED"

	// 更新异步任务结果
	async.GetFutureManager().Complete(record.Id, rspData.Result == 1)
}

func (h *HangtagHandler) sendMqttMessage(ctx context.Context, rspInfo *api.HangtagRspInfo) {
	for _, rspData := range rspInfo.Data {
		if rspData.Result != 1 {
			continue
		}

		recordId := rspInfo.UUID
		record, err := h.repo.GetById(ctx, recordId)
		if err != nil || record == nil {
			log.Warnf("【挂牌或摘牌响应】发送MQTT时未找到对应的操作记录!")
			continue
		}

		var code string
		if rspData.Type == 1 {
			code = enums.HangTag.Code
		} else if rspData.Type == 0 {
			code = enums.DelTag.Code
		} else {
			continue
		}

		mqttReq := &operationMQTTReqDTO{
			Code:      code,
			Timestamp: time.Now().UnixMilli(),
			Data: operationMQTTReqData{
				DeviceId: rspData.Mrid,
				OtherId:  rspData.TagMrid,
				Operator: rspInfo.Operator,
				GraphId:  record.GraphId,
			},
		}

		jsonData, _ := json.Marshal(mqttReq)
		if mqttclient.Cli.Client != nil {
			token := mqttclient.Cli.Client.Publish(HangtagMQTTPublishTopic, 1, false, jsonData)
			token.Wait()
			if token.Error() != nil {
				log.Errorf("【挂牌或摘牌响应】发送MQTT消息失败: %v", token.Error())
			} else {
				log.Infof("【挂牌或摘牌响应】发送MQTT消息成功! topic=%s, 消息=%s", HangtagMQTTPublishTopic, string(jsonData))
			}
		}
	}
}

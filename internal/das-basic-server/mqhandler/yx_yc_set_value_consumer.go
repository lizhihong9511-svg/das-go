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
	// YxYcSetValueConsumerGroup 消费者组名称
	YxYcSetValueConsumerGroup = "ZNYFK_DATASERVICE_RESPOND_YXYCSETVALUE_GO"
	// YxYcSetValueTopic NATS subject
	YxYcSetValueTopic = constants.MQSubjectYxYcSetValueRespond
)

// YxYcSetValueHandler 人工置数置位响应消息处理器
type YxYcSetValueHandler struct {
	repo store.HistoryOperateRepository
}

// NewYxYcSetValueHandler 创建处理器
func NewYxYcSetValueHandler(repo store.HistoryOperateRepository) *YxYcSetValueHandler {
	return &YxYcSetValueHandler{repo: repo}
}

// Handle 处理 NATS 消息
func (h *YxYcSetValueHandler) Handle(msg *nats.Msg) {
	log.Infof("======> 收到 \"人工置数置位\" 响应消息: %s", string(msg.Data))

	var rspInfo api.YxYcSetValueRspInfo
	if err := json.Unmarshal(msg.Data, &rspInfo); err != nil {
		log.Errorf("【人工置数置位响应】解析消息失败! 消息=%s, 错误=%v", string(msg.Data), err)
		return
	}

	if rspInfo.UUID == "" {
		log.Warnf("【人工置数置位响应】消息中的UUID为空！过滤掉！ 消息=%+v", rspInfo)
		return
	}
	if len(rspInfo.Data) == 0 {
		log.Warnf("【人工置数置位响应】消息中的data为空！过滤掉！ 消息=%+v", rspInfo)
		return
	}

	ctx := context.Background()

	// 批量响应处理
	batchMap := async.GetFutureManager().GetBatch(rspInfo.UUID)
	if batchMap != nil && len(batchMap) > 0 {
		h.handleBatchResponse(ctx, &rspInfo, batchMap)
		h.updatePendingFuture(&rspInfo)
		return
	}

	// 单条响应处理
	h.updateOperationRecord(ctx, &rspInfo)

	// 更新异步任务结果
	h.updatePendingFuture(&rspInfo)

	// 发送MQTT消息 - 只在成功时发送
	h.sendMqttOnSuccess(ctx, &rspInfo)
}

func (h *YxYcSetValueHandler) updateOperationRecord(ctx context.Context, rspInfo *api.YxYcSetValueRspInfo) {
	for _, rspData := range rspInfo.Data {
		record, err := h.repo.GetById(ctx, rspInfo.UUID)
		if err != nil {
			log.Errorf("根据uuid[%s]查询操作记录失败: %v", rspInfo.UUID, err)
			continue
		}
		if record == nil {
			log.Warnf("【人工置数置位响应】未找到uuid[%s]对应的操作记录", rspInfo.UUID)
			continue
		}

		h.updateRecordFromResponse(record, &rspData)
		if err := h.repo.UpdateById(ctx, record); err != nil {
			log.Errorf("更新操作记录失败: %v", err)
			continue
		}
		log.Infof("数据库记录更新完成，uuid=%s", rspInfo.UUID)
	}
}

func (h *YxYcSetValueHandler) updateRecordFromResponse(record *model.HistoryOperate, rspData *api.YxYcSetValueRspData) {
	resultDesc := "未知"
	switch rspData.Result {
	case 0:
		resultDesc = "失败"
	case 1:
		resultDesc = "成功"
	case 2:
		resultDesc = "超时"
	}

	opDesc := "未知操作类型"
	if rspData.MridType == 1 {
		if rspData.Type == 1 {
			opDesc = enums.ManSetYx.Desc
		}
	} else if rspData.MridType == 2 {
		if rspData.Type == 1 {
			opDesc = enums.ManSetYc.Desc
		}
	}

	record.Result = rspData.Result
	record.Content = opDesc + "-" + resultDesc
	record.OperateStatus = "COMPLETED"
}

func (h *YxYcSetValueHandler) handleBatchResponse(ctx context.Context, rspInfo *api.YxYcSetValueRspInfo, batchMap map[string]string) {
	successItems := make([]api.YxChangeWrapper2Item, 0)

	for _, rspData := range rspInfo.Data {
		recordId := batchMap[rspData.Mrid]
		if recordId == "" {
			log.Warnf("【人工置位响应】批次中未找到mrid对应的记录，mrid=%s", rspData.Mrid)
			continue
		}

		record, err := h.repo.GetById(ctx, recordId)
		if err != nil {
			log.Errorf("查询操作记录失败，recordId=%s: %v", recordId, err)
			continue
		}
		if record == nil {
			log.Warnf("【人工置位响应】未找到操作记录，recordId=%s", recordId)
			continue
		}

		h.updateRecordFromResponse(record, &rspData)
		if err := h.repo.UpdateById(ctx, record); err != nil {
			log.Errorf("更新操作记录失败，recordId=%s: %v", recordId, err)
			continue
		}

		// 收集成功的遥信置位点
		if rspData.Result == 1 && rspData.MridType == 1 && rspData.Type == 1 {
			successItems = append(successItems, api.YxChangeWrapper2Item{
				Mrid:    rspData.Mrid,
				Value:   int(rspData.Value),
				Quality: 1,
			})
		}
	}

	// 批量发送MQTT
	if len(successItems) > 0 {
		wrapper := &api.YxChangeWrapper2{
			Code:       "YXCHG",
			Time:       time.Now().UnixMilli(),
			ManSetFlag: "operation",
			Data:       successItems,
		}
		jsonData, _ := json.Marshal(wrapper)
		if mqttclient.Cli.Client != nil {
			token := mqttclient.Cli.Client.Publish("ZNYFK_ACQ_YX", 1, false, jsonData)
			token.Wait()
			if token.Error() != nil {
				log.Errorf("【人工置位响应】批量发送ZNYFK_ACQ_YX MQTT消息失败: %v", token.Error())
			} else {
				log.Infof("【人工置位响应】批量发送ZNYFK_ACQ_YX MQTT消息成功，共%d个点", len(successItems))
			}
		}
	}

	// 清理批次映射
	async.GetFutureManager().InvalidateBatch(rspInfo.UUID)
}

func (h *YxYcSetValueHandler) updatePendingFuture(rspInfo *api.YxYcSetValueRspInfo) {
	if rspInfo == nil || len(rspInfo.Data) == 0 {
		return
	}

	allSuccess := true
	for _, rspData := range rspInfo.Data {
		if rspData.Result != 1 {
			allSuccess = false
			break
		}
	}

	async.GetFutureManager().Complete(rspInfo.UUID, allSuccess)
	log.Infof("【人工置数置位响应】完成异步任务, uuid=%s, result=%v", rspInfo.UUID, allSuccess)
}

func (h *YxYcSetValueHandler) sendMqttOnSuccess(ctx context.Context, rspInfo *api.YxYcSetValueRspInfo) {
	for _, rspData := range rspInfo.Data {
		if rspData.Result != 1 {
			continue
		}

		// 只在遥信置位成功时发送MQTT
		if rspData.MridType == 1 && rspData.Type == 1 {
			record, err := h.repo.GetById(ctx, rspInfo.UUID)
			if err != nil || record == nil {
				log.Warnf("【人工置数置位响应】未找到对应的操作记录!")
				continue
			}

			wrapper := &api.YxChangeWrapper2{
				Code:       "YXCHG",
				Time:       time.Now().UnixMilli(),
				ManSetFlag: "operation",
				Data: []api.YxChangeWrapper2Item{
					{
						Mrid:    rspData.Mrid,
						Value:   int(rspData.Value),
						Quality: 1,
					},
				},
			}
			jsonData, _ := json.Marshal(wrapper)
			if mqttclient.Cli.Client != nil {
				token := mqttclient.Cli.Client.Publish("ZNYFK_ACQ_YX", 1, false, jsonData)
				token.Wait()
				if token.Error() != nil {
					log.Errorf("【人工置位响应】发送ZNYFK_ACQ_YX MQTT消息失败: %v", token.Error())
				} else {
					log.Infof("【人工置位响应】发送ZNYFK_ACQ_YX MQTT消息成功! 消息=%s", string(jsonData))
				}
			}
		}
	}
}

package mqhandler

import (
	"context"
	"encoding/json"
	"errors"

	"git.utapp.cn/das-go/internal/das-basic-server/async"
	"git.utapp.cn/das-go/internal/das-basic-server/enums"
	"git.utapp.cn/das-go/internal/das-basic-server/model"
	ctrlmodel "git.utapp.cn/das-go/internal/das-config-server/go-control/model"
	"git.utapp.cn/das-go/internal/das-basic-server/store"
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/log"
	"gorm.io/gorm"
)

// YkControlHandler 遥控响应消息处理器（MQTT）
type YkControlHandler struct {
	repo store.HistoryOperateRepository
}

// NewYkControlHandler 创建遥控响应处理器
func NewYkControlHandler(repo store.HistoryOperateRepository) *YkControlHandler {
	return &YkControlHandler{repo: repo}
}

// HandleMQTTMessage 处理 MQTT 消息
func (h *YkControlHandler) HandleMQTTMessage(payload []byte) {
	log.Infof("\n\n======> 收到 \"遥控\" 消息:%s", string(payload))

	var resultData ctrlmodel.ResultData
	if err := json.Unmarshal(payload, &resultData); err != nil {
		log.Errorf("【遥控响应】解析消息失败! 消息=%s, 错误=%v", string(payload), err)
		return
	}

	if !resultData.Success {
		log.Warnf("【遥控响应】消息表示未成功，过滤掉！ 消息=%+v", resultData)
		return
	}

	// 将 Data 反序列化为 []TmpControlResult
	dataBytes, err := json.Marshal(resultData.Data)
	if err != nil {
		log.Errorf("【遥控响应】序列化Data失败: %v", err)
		return
	}

	var tmpResults []ctrlmodel.TmpControlResult
	if err := json.Unmarshal(dataBytes, &tmpResults); err != nil {
		log.Errorf("【遥控响应】解析TmpControlResult列表失败: %v", err)
		return
	}

	if len(tmpResults) == 0 {
		log.Warnf("【遥控响应】消息中的data为空！过滤掉！ 消息=%+v", resultData)
		return
	}

	// 更新操作记录和Future状态
	h.updateOperationRecordOrStepStatus(tmpResults)
}

// updateOperationRecordOrStepStatus 根据遥控响应信息更新操作记录
func (h *YkControlHandler) updateOperationRecordOrStepStatus(tmpResults []ctrlmodel.TmpControlResult) {
	if len(tmpResults) == 0 {
		log.Warn("遥控响应信息或数据为空，无法更新操作记录")
		return
	}

	ctx := context.Background()

	for _, tmpResult := range tmpResults {
		resultDesc := "未知"
		switch tmpResult.Result {
		case 0:
			resultDesc = "失败"
		case 1:
			resultDesc = "成功"
		case 2:
			resultDesc = "超时"
		}

		// 先尝试完成 pendingRequests 中的 future（不依赖数据库查询，避免事务未提交导致无法完成）
		async.GetFutureManager().Complete(tmpResult.UUID, tmpResult.Result == 1)

		// 缓存失败原因，供调用方获取
		if tmpResult.Result != 1 {
			async.GetFutureManager().PutFailReason(tmpResult.UUID, tmpResult.Reason)
		}

		// 通过 tmpResult.UUID + tmpResult.Type 查找并更新数据库记录
		recordId := tmpResult.UUID + "-" + string(rune('0'+tmpResult.Type))

		// 查询数据库中对应的操作记录
		existingRecord, err := h.repo.GetById(ctx, recordId)
		if err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				// 只有本服务发出的遥控请求才会有操作记录，其他服务发出的消息查不到是正常的
				continue
			}
			log.Errorf("查询操作记录失败，recordId=%s: %v", recordId, err)
			continue
		}
		if existingRecord == nil {
			continue
		}

		// 更新记录状态和结果
		h.updateRecordFromResponse(existingRecord, &tmpResult, resultDesc)
		if err := h.repo.UpdateById(ctx, existingRecord); err != nil {
			log.Errorf("更新操作记录失败，recordId=%s: %v", recordId, err)
		}
	}
}

// updateRecordFromResponse 更新已存在的记录
func (h *YkControlHandler) updateRecordFromResponse(existingRecord *model.HistoryOperate, tmpResult *ctrlmodel.TmpControlResult, resultDesc string) {
	var operateType *enums.OperateType
	switch tmpResult.Type {
	case 0:
		operateType = enums.YkCancelControl
	case 1:
		operateType = enums.YkPreControl
	case 2:
		operateType = enums.YkExecuteControl
	case 3:
		operateType = enums.YkStraightControl
	default:
		log.Warnf("【遥控响应】未知遥控类型！type=%d", tmpResult.Type)
		return
	}

	existingRecord.Result = tmpResult.Result
	existingRecord.Content = operateType.Desc + "-" + resultDesc
	existingRecord.Reason = tmpResult.Reason
	existingRecord.OperateStatus = "COMPLETED"
}

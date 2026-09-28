package mqhandler

import (
	"context"
	"encoding/json"
	"fmt"

	"git.utapp.cn/das-go/internal/das-basic-server/api"
	"git.utapp.cn/das-go/internal/das-basic-server/constants"
	"git.utapp.cn/das-go/internal/das-basic-server/enums"
	"git.utapp.cn/das-go/internal/das-basic-server/store"
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/log"
	"github.com/nats-io/nats.go"
)

const (
	// YxYcLockConsumerGroup 消费者组名称
	YxYcLockConsumerGroup = "ZNYFK_DATASERVICE_RESPOND_YXYCLOCK_GO"
	// YxYcLockTopic NATS subject（使用常量定义，与Java MQTOPIC_ZNYFK_DATASERVICE_CONTROL_RESPOND对齐）
	YxYcLockTopic = constants.MQSubjectYxYcLockRespond
)

// YxYcLockHandler 遥信封锁解锁响应消息处理器
type YxYcLockHandler struct {
	repo store.HistoryOperateRepository
}

// NewYxYcLockHandler 创建处理器
func NewYxYcLockHandler(repo store.HistoryOperateRepository) *YxYcLockHandler {
	return &YxYcLockHandler{repo: repo}
}

// Handle 处理 NATS 消息
func (h *YxYcLockHandler) Handle(msg *nats.Msg) {
	ctx := context.Background()

	log.Infof("收到遥信封锁解锁响应消息: %s", string(msg.Data))

	var rspInfo api.YxYcLockRspInfo
	if err := json.Unmarshal(msg.Data, &rspInfo); err != nil {
		log.Errorf("解析遥信封锁解锁响应消息失败: %v, 原始消息: %s", err, string(msg.Data))
		return
	}

	if err := h.updateOperationRecord(ctx, &rspInfo); err != nil {
		log.Errorf("更新遥信封锁解锁操作记录失败: %v", err)
	}
}

// updateOperationRecord 根据响应更新操作记录
func (h *YxYcLockHandler) updateOperationRecord(ctx context.Context, rspInfo *api.YxYcLockRspInfo) error {
	if rspInfo.UUID == "" {
		log.Warnf("遥信遥测封锁或解锁响应消息中的UUID为空，过滤掉！消息=%+v", rspInfo)
		return nil
	}
	if len(rspInfo.Data) == 0 {
		log.Warnf("遥信遥测封锁或解锁响应消息中的data为空，过滤掉！消息=%+v", rspInfo)
		return nil
	}

	// 遍历所有响应数据项，与Java逻辑保持一致
	for _, rspData := range rspInfo.Data {
		// 每次循环重新查询记录（与Java getById行为对齐）
		record, err := h.repo.GetById(ctx, rspInfo.UUID)
		if err != nil {
			log.Errorf("根据uuid[%s]查询操作记录失败: %v", rspInfo.UUID, err)
			continue
		}
		if record == nil {
			log.Warnf("【遥信遥测封锁或解锁响应】未找到uuid[%s]对应的操作记录", rspInfo.UUID)
			continue
		}

		// 映射结果描述
		resultDesc := "未知"
		switch rspData.Result {
		case 0:
			resultDesc = "失败"
		case 1:
			resultDesc = "成功"
		case 2:
			resultDesc = "超时"
		}

		// 根据 mridType 和 type 确定操作类型描述（与Java YfkResult逻辑对齐）
		opDesc := "未知操作类型"
		if rspData.MridType == 1 {
			if rspData.Type == 1 {
				opDesc = enums.YxLock.Desc
			} else if rspData.Type == 0 {
				opDesc = enums.YxUnlock.Desc
			}
		} else if rspData.MridType == 2 {
			if rspData.Type == 1 {
				opDesc = enums.YcLock.Desc
			} else if rspData.Type == 0 {
				opDesc = enums.YcUnlock.Desc
			}
		}

		// 更新记录（与Java一致，不更新Reason字段）
		record.Result = rspData.Result
		record.Content = opDesc + "-" + resultDesc
		record.OperateStatus = "COMPLETED"

		if err := h.repo.UpdateById(ctx, record); err != nil {
			return fmt.Errorf("更新操作记录失败: %w", err)
		}

		log.Infof("更新遥信封锁解锁操作记录成功, uuid=%s, mridType=%d, type=%d, result=%d", rspInfo.UUID, rspData.MridType, rspData.Type, rspData.Result)
	}

	return nil
}

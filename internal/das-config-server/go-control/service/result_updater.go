package service

import (
	"git.utapp.cn/das-go/internal/das-config-server/go-control/model"
	"git.utapp.cn/das-go/internal/das-config-server/go-control/redis"
	"log"
	"time"
)

// ResultUpdater 遥控结果更新器
type ResultUpdater struct {
	redisUtil *redis.Client
}

// NewResultUpdater 创建新的结果更新器
func NewResultUpdater(redisUtil *redis.Client) *ResultUpdater {
	return &ResultUpdater{
		redisUtil: redisUtil,
	}
}

// UpdateYKResult 更新遥控结果
func (ru *ResultUpdater) UpdateYKResult(taskInfo *model.YKTaskInfo, resultReason *model.YKResultReason) error {
	// 生成历史操作记录
	historyRecord := ru.generateHistoryRecord(taskInfo, resultReason)

	// 保存操作结果到数据库
	// TODO: 实现数据库保存逻辑
	log.Printf("Saving operation result to database: %+v", historyRecord)

	return nil
}

// generateHistoryRecord 生成历史操作记录
func (ru *ResultUpdater) generateHistoryRecord(taskInfo *model.YKTaskInfo, resultReason *model.YKResultReason) *model.RspInfo {
	record := &model.RspInfo{
		Code:   taskInfo.Code,
		Time:   time.Now().UnixMilli(),
		UUID:   taskInfo.UUID,
		Result: resultReason.YKResult.Value(),
		Reason: resultReason.Reason,
	}

	log.Printf("Generated history record: %+v", record)
	return record
}

// SaveYKRecordInfo 保存遥控记录信息
func (ru *ResultUpdater) SaveYKRecordInfo(record *model.RspInfo) bool {
	// TODO: 实现数据库保存逻辑
	log.Printf("Saving YK record info: %+v", record)
	return true
}

// UpdateAcqResult 更新数采结果
func (ru *ResultUpdater) UpdateAcqResult(result *model.AcqCtrlRspResult) error {
	// 存储到Redis
	err := ru.redisUtil.SetYKAcqRspResult(result)
	if err != nil {
		log.Printf("Failed to store acquisition response result in Redis: %v", err)
		return err
	}

	log.Printf("Stored acquisition response result for MRID %s in Redis", result.MRID)
	return nil
}

// GetAcqResult 获取数采结果
func (ru *ResultUpdater) GetAcqResult(mrid string) (*model.AcqCtrlRspResult, error) {
	result, err := ru.redisUtil.GetYKAcqRspResult(mrid)
	if err != nil {
		log.Printf("Failed to get acquisition response result from Redis: %v", err)
		return nil, err
	}

	return result, nil
}

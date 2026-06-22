// @File fault_process_service.go
// @Description 故障处理过程服务（对应Java的FaultProcessService）
// @Author  yangdingming
// @Create  2026/5/26

package service

import (
	"context"
	"time"

	"git.utapp.cn/das-go/internal/das-fault-server/utils"
	"git.utapp.cn/das-go/internal/pkg/code"
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/errors"
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/log"
	goredis "github.com/redis/go-redis/v9"
)

// FaultProcessService 故障处理过程服务接口
type FaultProcessService interface {
	// WriteFaultJudgeData 写入故障判定数据（对应Java的writeFaultJudgeData）
	WriteFaultJudgeData(faultId, data string) error
	// WriteFaultOccurrenceData 写入故障发生数据
	WriteFaultOccurrenceData(ctx context.Context, faultId, data string) error
}

type faultProcessService struct {
	redisClient *goredis.Client
}

func newFaultProcessService() *faultProcessService {
	redisClient, _ := utils.RedisDB("DB1")
	return &faultProcessService{
		redisClient: redisClient,
	}
}

// WriteFaultJudgeData 写入故障判定数据到Redis
func (s *faultProcessService) WriteFaultJudgeData(faultId, data string) error {
	key := FA_PRO_JUDGE + ":" + faultId
	listKey := FA_PRO_LIST + ":" + FA_PRO_JUDGE

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	_, err := s.redisClient.Set(ctx, key, data, 0).Result()
	if err != nil {
		log.Errorf("WriteFaultJudgeData: 写入Redis失败, key=%s, err=%v", key, err)
		return errors.WithCode(code.ErrBusinessCode, "写入Redis失败", err)
	}

	_, err = s.redisClient.RPush(ctx, listKey, key).Result()
	if err != nil {
		log.Errorf("WriteFaultJudgeData: 写入列表失败, listKey=%s, err=%v", listKey, err)
		return errors.WithCode(code.ErrBusinessCode, "写入列表失败", err)
	}

	log.Infof("WriteFaultJudgeData: 写入故障判定数据成功, key=%s", key)
	return nil
}

func (s *faultProcessService) WriteFaultOccurrenceData(ctx context.Context, faultId, data string) error {
	key := FA_PRO_OCCURE + ":" + faultId
	redisClient, _ := utils.RedisDB("db1")
	result, err := redisClient.Set(ctx, key, data, 0).Result()
	if err != nil {
		log.Errorf("WriteFaultOccurrenceData:故障发生时刻数据写入redis失败: , key=%s, err=%v", key, err)
		return errors.WithCode(code.ErrBusinessCode, "故障发生时刻数据写入redis失败", err)
	}
	log.Infof("WriteFaultOccurrenceData: 故障发生数据写入redis成功, key=%s, result=%v", key, result)
	return nil
}

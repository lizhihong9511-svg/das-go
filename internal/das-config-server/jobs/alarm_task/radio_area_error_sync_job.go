package alarm_task

import (
	"context"
	"encoding/json"
	"time"

	"git.utapp.cn/das-go/internal/das-config-server/model/das-yfk/t_radio_area_error"
	"git.utapp.cn/das-go/internal/das-config-server/service/srv_interface"
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/log"
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/redis"
)

// RadioAreaErrorSyncJob 台区错误信息同步任务
// 对应Java: AlarmScheduler.scheduledTask()
type RadioAreaErrorSyncJob struct {
	service     srv_interface.RadioAreaErrorService
	redisClient *redis.Redis // DB0
}

// NewRadioAreaErrorSyncJob 创建台区错误信息同步任务
func NewRadioAreaErrorSyncJob(service srv_interface.RadioAreaErrorService, redisClient *redis.Redis) *RadioAreaErrorSyncJob {
	return &RadioAreaErrorSyncJob{
		service:     service,
		redisClient: redisClient,
	}
}

// Run 执行任务（实现cron.Job接口）
func (j *RadioAreaErrorSyncJob) Run() {
	// 设置 60 秒超时（调试场景下避免断点调试导致超时）
	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel() // 确保资源释放

	log.Info("开始执行台区错误信息同步任务")

	keyHis := "hb:device_warn_list"
	strs, err := j.redisClient.Client.LRange(ctx, keyHis, 0, -1).Result()
	if err != nil {
		log.Errorf("读取Redis List失败: %v", err)
		return
	}

	if len(strs) == 0 {
		return
	}

	log.Infof("从Redis读取到 %d 条台区错误信息", len(strs))

	// 解析JSON数据
	zoneAreaErrors := make([]*t_radio_area_error.TRadioAreaError, 0, len(strs))
	for _, s := range strs {
		var areaError t_radio_area_error.TRadioAreaError
		if err := json.Unmarshal([]byte(s), &areaError); err != nil {
			log.Warnf("解析台区错误信息JSON失败: %v, 数据: %s", err, s)
			continue
		}
		zoneAreaErrors = append(zoneAreaErrors, &areaError)
	}

	if len(zoneAreaErrors) == 0 {
		log.Warn("没有有效的台区错误信息")
		return
	}

	success, err := j.service.SaveOrUpdateBatch(ctx, zoneAreaErrors)
	if err != nil || !success {
		log.Errorf("批量保存台区错误信息失败: %v", err)
		return
	}

	log.Infof("成功保存 %d 条台区错误信息", len(zoneAreaErrors))

	for i := 0; i < len(strs); i++ {
		_, err := j.redisClient.Client.LRem(ctx, keyHis, 1, strs[i]).Result()
		if err != nil {
			log.Warnf("删除Redis List元素失败: %v", err)
		}
	}

	log.Infof("成功从Redis删除 %d 条已处理数据", len(strs))
	log.Info("台区错误信息同步任务完成")
}

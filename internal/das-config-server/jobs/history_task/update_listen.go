package history_task

import (
	"context"
	"fmt"

	"git.utapp.cn/das-go/internal/das-config-server/constant"
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/log"
	"github.com/redis/go-redis/v9"
)

// UpdateListen 监听 DB5 更新标记，并触发 DB0 存储配置全量同步。
type UpdateListen struct {
	redisDB5    *redis.Client
	storageTask *StorageTask
}

// NewUpdateListen 创建 UpdateListen 实例。
func NewUpdateListen(redisDB5 *redis.Client, storageTask *StorageTask) *UpdateListen {
	return &UpdateListen{
		redisDB5:    redisDB5,
		storageTask: storageTask,
	}
}

// ExecuteUpdateTask 扫描 DB5；检测到任意更新 key 后全量检查 DB0 存储配置。
func (ul *UpdateListen) ExecuteUpdateTask(ctx context.Context) error {
	if ul.redisDB5 == nil {
		return fmt.Errorf("DB5 Redis客户端为空")
	}
	if ul.storageTask == nil {
		return fmt.Errorf("存储任务为空")
	}

	log.Info("开始执行更新监听任务")
	keys, err := scanAllKeys(ctx, ul.redisDB5, constant.T_SCADA_YC_UPDATE_KEY)
	if err != nil {
		return fmt.Errorf("扫描DB5更新Key失败: %w", err)
	}
	if len(keys) == 0 {
		log.Debug("未检测到遥测点更新Key")
		return nil
	}

	log.Infof("检测到遥测点更新Key，共 %d 个，开始全量检查DB0存储配置", len(keys))
	if err := ul.storageTask.RestartTask(ctx); err != nil {
		return fmt.Errorf("全量同步存储配置失败: %w", err)
	}

	log.Info("遥测点更新处理完成")
	return nil
}

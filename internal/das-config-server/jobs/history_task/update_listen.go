package history_task

import (
	"context"
	"encoding/json"
	"time"

	"git.utapp.cn/das-go/internal/das-config-server/constant"
	"git.utapp.cn/das-go/internal/das-config-server/utils"
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/log"
	"github.com/redis/go-redis/v9"
)

// UpdateEntityDTO 遥测点更新实体
type UpdateEntityDTO struct {
	Version int          `json:"version"`
	Time    int64        `json:"time"`
	Mrids   []EntityData `json:"mrids"`
}

// EntityData 实体数据
type EntityData struct {
	Mrid string `json:"mrid"`
	Time int64  `json:"time"`
	Type string `json:"type"`
}

// UpdateListen 更新监听器
type UpdateListen struct {
	redisDB5    *redis.Client // DB5: 监听变化
	storageTask storageTaskRestarter
	scanKeys    func(context.Context, *redis.Client, string) ([]string, error)
}

type storageTaskRestarter interface {
	RestartTask(ctx context.Context) error
}

// NewUpdateListen 创建 UpdateListen 实例。
func NewUpdateListen(redisDB5 *redis.Client, storageTask *StorageTask) *UpdateListen {
	return &UpdateListen{
		redisDB5:    redisDB5,
		storageTask: storageTask,
		scanKeys:    scanAllKeys,
	}
}

/*
Java UpdateListen.java 中有两个定时任务：
1. executeTask() - 每10分钟执行（已注释废弃）
2. executeUpdateTask() - Java原实现每15分钟执行（启用）- 对应 Go 中的 ExecuteUpdateTask()（已实现）

废弃的 executeTask() 逻辑：
- 扫描 update_t_scada_yc:* 变化
- 收集 mrid 到 setUpdate
- 调用 cacheCfg(setUpdate) 加载配置到 savePeriodMap
- 调用 initTask() 注册定时任务
 Java 中已注释废弃，Go 中未实现上述方法，只保留 executeUpdateTask() 的核心逻辑：
- 扫描变化 → 直接调用 storageTask.restartTask() 重新加载配置
*/

// ExecuteUpdateTask 执行更新任务
// 执行周期由 scheduled-tasks.update-listen-job.cron 配置（当前为每10分钟），查询 DB5 中变化的遥测点
// 对应Java: UpdateListen.executeUpdateTask()
func (ul *UpdateListen) ExecuteUpdateTask(ctx context.Context) error {
	log.Info("开始执行更新监听任务")

	// 扫描 DB5 中变化的 Key（对应Java: scanAllKey("update_t_scada_yc:*")）
	matchKey := constant.T_SCADA_YC_UPDATE_KEY // "update_t_scada_yc:*"
	scanner := ul.scanKeys
	if scanner == nil {
		scanner = scanAllKeys
	}
	keys, err := scanner(ctx, ul.redisDB5, matchKey)
	if err != nil {
		return err
	}

	// 有变化的 Key 就直接重启任务
	if len(keys) > 0 {
		log.Infof("检查到遥测点变化，共 %d 个Key", len(keys))

		// 直接重启任务（Java原始逻辑）
		if err := ul.storageTask.RestartTask(ctx); err != nil {
			log.Errorf("重新加载配置失败: %v", err)
			return err
		}
	} else {
		log.Debug("未检测到遥测点变化")
	}

	log.Info("遥测点变化处理完成")
	return nil
}

/*
// 优化前：读取具体数据后只判断是否为空，数据本身未使用
func (ul *UpdateListen) ExecuteUpdateTaskOld(ctx context.Context) error {
	log.Info("开始执行更新监听任务")

	// 1. 扫描 DB5 中变化的 Key（update_t_scada_yc:*）
	matchKey := "update_t_scada_yc:*"
	keys, err := scanAllKeys(ctx, ul.redisDB5, matchKey)
	if err != nil {
		return err
	}

	if len(keys) == 0 {
		log.Debug("未检测到遥测点变化")
		return nil
	}

	// 2. 批量读取变化的 Key 的具体数据
	updateDataMap, err := ul.hPipGetData2Bean(ctx, keys)
	if err != nil {
		log.Errorf("批量读取变化数据失败: %v", err)
		return err
	}

	// 3. 判断是否有有效数据
	if len(updateDataMap) == 0 {
		log.Debug("遥测点变化数据为空，跳过重新加载")
		return nil
	}

	log.Infof("检查到遥测点变化，共 %d 个有效数据", len(updateDataMap))

	// 4. 重新加载配置
	if err := ul.storageTask.restartTask(ctx); err != nil {
		log.Errorf("重新加载配置失败: %v", err)
		return err
	}

	log.Info("遥测点变化处理完成")
	return nil
}
*/

// hPipGetData2Bean 批量读取变化的 Key 并解析成 JSON 对象
// 从 DB5 读取 update_t_scada_yc:* 的具体数据（GET 命令，不是 HGETALL）
func (ul *UpdateListen) hPipGetData2Bean(ctx context.Context, keys []string) (map[string]*UpdateEntityDTO, error) {
	if len(keys) == 0 {
		return make(map[string]*UpdateEntityDTO), nil
	}

	// 分批处理（每批 100 个）
	const batchSize = 100
	splitList := utils.BatchSlice(keys, batchSize)
	resultList := make([]interface{}, 0, len(splitList)*batchSize)

	// 分批 GET 数据
	for _, keyList := range splitList {
		list, err := hPipGetData(ctx, ul.redisDB5, keyList)
		if err != nil {
			return nil, err
		}
		resultList = append(resultList, list...)
		time.Sleep(1 * time.Millisecond) // 释放 CPU
	}

	// 反序列化 JSON
	resultMap := make(map[string]*UpdateEntityDTO)
	resultIndex := 0

	for _, keyList := range splitList {
		for _, key := range keyList {
			if resultIndex < len(resultList) {
				o := resultList[resultIndex]
				resultIndex++

				if o == nil {
					continue
				}

				// JSON 字符串反序列化
				if jsonStr, ok := o.(string); ok {
					var dto UpdateEntityDTO
					if err := json.Unmarshal([]byte(jsonStr), &dto); err != nil {
						log.Warnf("反序列化失败, key=%s, err=%v", key, err)
						continue
					}
					resultMap[key] = &dto
				} else {
					log.Warnf("从 Redis 获取的数据不是字符串类型, key=%s, type=%T", key, o)
				}
			}
		}
	}

	return resultMap, nil
}

// hPipGetData 使用 Pipeline 批量 GET 数据（单批）
func hPipGetData(ctx context.Context, client *redis.Client, keys []string) ([]interface{}, error) {
	if len(keys) == 0 {
		return []interface{}{}, nil
	}

	pipe := client.Pipeline()
	cmds := make([]*redis.StringCmd, len(keys))

	for i, key := range keys {
		cmds[i] = pipe.Get(ctx, key)
	}

	_, err := pipe.Exec(ctx)
	if err != nil && err != redis.Nil {
		return nil, err
	}

	results := make([]interface{}, len(keys))
	for i, cmd := range cmds {
		val, err := cmd.Result()
		if err == nil {
			results[i] = val
		}
	}

	return results, nil
}

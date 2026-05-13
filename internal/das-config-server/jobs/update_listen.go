package jobs

import (
	"context"
	"encoding/json"
	"fmt"
	"strconv"
	"time"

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
	redisDB5      *redis.Client // DB5: 监听变化
	redisDB0      *redis.Client // DB0: 读取配置
	storageTask   *StorageTask
	savePeriodMap map[int64]*StorageDataMap
	setUpdate     map[string]struct{}
}

// NewUpdateListen 创建 UpdateListen 实例（需要两个 Redis 客户端）
func NewUpdateListen(redisDB5, redisDB0 *redis.Client, storageTask *StorageTask) *UpdateListen {
	return &UpdateListen{
		redisDB5:      redisDB5,
		redisDB0:      redisDB0,
		storageTask:   storageTask,
		savePeriodMap: make(map[int64]*StorageDataMap),
		setUpdate:     make(map[string]struct{}),
	}
}

// ExecuteUpdateTask 执行更新任务
// 每 15 分钟执行一次，查询变化的点，筛选遥测点
func (ul *UpdateListen) ExecuteUpdateTask(ctx context.Context) error {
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

// initTask 初始化更新任务的定时调度
func (ul *UpdateListen) initTask(ctx context.Context) {
	log.Info("批量更新存储分钟级数据的定时任务")

	if len(ul.savePeriodMap) == 0 {
		log.Warn("savePeriodMapUpdate为空，跳过任务初始化")
		return
	}

	// TODO: 后续需要接入实际的 cron 调度器
	// 注册到 cron 调度器
	for saveTime, dataMap := range ul.savePeriodMap {
		if dataMap == nil || len(dataMap.YcList) == 0 {
			continue
		}

		cronExpr := ParseCronExpression(int(saveTime))
		if cronExpr == "" {
			continue
		}

		taskName := "save_period_update_task_" + fmt.Sprintf("%d", saveTime)

		log.Infof("注册更新任务: %s (cron: %s, 数据量: %d)", taskName, cronExpr, len(dataMap.YcList))

		// TODO: 注册到 cron 调度器
		// CronUtil.schedule(taskName, cronExpr, func() {
		//     ul.storageTask.doTask(ctx, dataMap.YcList, "YC", fmt.Sprintf("%d", saveTime))
		// })
	}

	log.Info("更新任务初始化完成")
}

// Clear 清空更新数据
func (ul *UpdateListen) Clear() {
	ul.setUpdate = make(map[string]struct{})
	ul.savePeriodMap = make(map[int64]*StorageDataMap)
}

// CacheCfg 缓存配置
// 从 DB0 读取配置数据（对应 Java redisUtil 操作 DB0）
func (ul *UpdateListen) CacheCfg(ctx context.Context, redisKeys map[string]struct{}) error {
	if len(redisKeys) == 0 {
		return nil
	}

	// 转换为切片
	keyList := make([]string, 0, len(redisKeys))
	for key := range redisKeys {
		keyList = append(keyList, key)
	}

	// 分批处理（每批 10000 个）
	const batchSize = 10000
	totalBatches := (len(keyList) + batchSize - 1) / batchSize

	for i := 0; i < totalBatches; i++ {
		startIndex := i * batchSize
		endIndex := startIndex + batchSize
		if endIndex > len(keyList) {
			endIndex = len(keyList)
		}

		batchKeys := keyList[startIndex:endIndex]
		if err := ul.processBatchCfg(ctx, batchKeys); err != nil {
			log.Errorf("处理配置批次 %d 失败: %v", i, err)
			continue
		}
	}

	return nil
}

// processBatchCfg 处理批次配置
func (ul *UpdateListen) processBatchCfg(ctx context.Context, batchKeys []string) error {
	fieldList := []string{"mrid", "save_period", "station_mrid"}

	// Pipeline 批量获取（从 DB0 读取配置）
	dataList, err := utils.HPipGetValueByFields(ctx, ul.redisDB0, batchKeys, fieldList)
	if err != nil {
		return err
	}

	for _, data := range dataList {
		if len(data) < 3 {
			continue
		}

		mrid := data[0]
		savePeriod := data[1]
		stationMrid := data[2]

		if mrid == "" || savePeriod == "" {
			continue
		}

		if stationMrid == "" {
			stationMrid = "-1"
		}

		// 解析保存周期
		saveTime, err := strconv.ParseInt(savePeriod, 10, 64)
		if err != nil || saveTime <= 0 {
			continue
		}

		storageData := &StorageData{
			Mrid:        mrid,
			StationMrid: stationMrid,
		}

		storageDataMap, exists := ul.savePeriodMap[saveTime]
		if !exists {
			storageDataMap = NewStorageDataMap()
			ul.savePeriodMap[saveTime] = storageDataMap
		}

		storageDataMap.YcList[mrid] = storageData
	}

	return nil
}

package redis_writer

import (
	"context"
	"fmt"

	"git.utapp.cn/das-go/internal/das-config-server/model/das-yfk/tscadadd"
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/log"
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/redis"
	"gorm.io/gorm"
)

// TScadaDdWriter 遥脉配置+遥脉实时数据Writer
type TScadaDdWriter struct {
	*RealTimeWriter
}

// NewTScadaDdWriter 创建遥脉Writer
func NewTScadaDdWriter(db *gorm.DB, redisCli *redis.Redis) *TScadaDdWriter {
	// 遥脉实时数据初始化字段(新增点)
	initFields := map[string]interface{}{
		"value":      0,
		"quality":    0,
		"time_stamp": 0,
	}

	// 已存在点需要补的字段(mrid和value)
	missingFields := map[string]interface{}{
		"mrid":  "",
		"value": 0,
	}

	cfg := RealTimeTableConfig{
		ConfigTableName:    "t_scada_dd",
		ConfigIndexKey:     "", // 无二级索引
		RealTimeTableName:  "t_dt_dd",
		RealTimeIndexKey:   "", // 无二级索引
		PrimaryKey:         "mrid",
		InitFields:         initFields,
		MissingFieldsCheck: missingFields,
	}

	return &TScadaDdWriter{
		RealTimeWriter: NewRealTimeWriter(db, redisCli, cfg, &tscadadd.TScadaDd{}),
	}
}

// TableName 获取表名
func (w *TScadaDdWriter) TableName() string {
	return "t_scada_dd"
}

// OverWrite 全量覆盖写入
func (w *TScadaDdWriter) OverWrite(ctx context.Context) error {
	log.Infof("========== 开始全量同步遥脉配置+实时数据: %s ==========", w.TableName())

	// 1. 删除旧配置数据
	if err := w.deleteConfigOldData(ctx); err != nil {
		return fmt.Errorf("删除旧遥脉配置数据失败: %w", err)
	}

	// 2. 全量写入新配置数据
	keys, err := w.writeConfigData(ctx)
	if err != nil {
		return fmt.Errorf("写入遥脉配置数据失败: %w", err)
	}

	log.Infof("遥脉配置表 %s 写入完成,共 %d 条数据", w.config.ConfigTableName, len(keys))

	// 3. 提取mrid
	cfgMrids := extractMrids(keys)

	// 4. 同步遥脉实时数据(t_dt_dd)
	if err := w.syncRealTimeDataDD(ctx, cfgMrids); err != nil {
		return fmt.Errorf("同步遥脉实时数据失败: %w", err)
	}

	log.Infof("========== 遥脉配置+实时数据全量同步完成: %s ==========", w.TableName())
	return nil
}

// syncRealTimeDataDD 同步遥脉实时数据(特殊逻辑)
func (w *TScadaDdWriter) syncRealTimeDataDD(ctx context.Context, cfgMrids map[string]bool) error {
	log.Infof("开始同步遥脉实时数据表 %s", w.config.RealTimeTableName)

	// 1. 获取现有实时数据的所有key(遥脉没有二级索引,使用keys扫描)
	pattern := w.config.RealTimeTableName + ":*"
	rtKeys, err := w.redisCli.Client.Keys(ctx, pattern).Result()
	if err != nil {
		return fmt.Errorf("查询遥脉实时数据keys失败: %w", err)
	}

	log.Infof("遥脉实时数据表 %s 现有 %d 条记录", w.config.RealTimeTableName, len(rtKeys))

	// 2. 遍历现有key,找出配置中不存在的(需要删除)
	var removeKeys []string
	var newKeys []string
	rtmrids := make(map[string]bool)

	for _, key := range rtKeys {
		mrid := extractMridFromKey(key)
		if mrid == "" {
			continue
		}

		if !cfgMrids[mrid] {
			log.Debugf("遥脉 %s 从配置中移除,删除实时数据", mrid)
			removeKeys = append(removeKeys, key)
		} else {
			rtmrids[mrid] = true
			newKeys = append(newKeys, key)
		}
	}

	log.Infof("遥脉实时数据需要删除 %d 条,新增/保留 %d 条", len(removeKeys), len(cfgMrids))

	// 3. 处理所有配置中的mrid
	// 遥脉特殊逻辑: 已存在的点只补缺失字段(mrid, value),不覆盖已有累计值
	setMap := make(map[string]map[string]interface{})
	writtenCount := 0

	for mrid := range cfgMrids {
		rtKey := fmt.Sprintf("%s:%s", w.config.RealTimeTableName, mrid)
		newKeys = append(newKeys, rtKey)

		if rtmrids[mrid] {
			// 已存在的点: 只补缺失字段
			missingFields := make(map[string]interface{})

			// 检查mrid字段是否存在
			exists, _ := w.redisCli.Client.HExists(ctx, rtKey, "mrid").Result()
			if !exists {
				missingFields["mrid"] = mrid
			}

			// 检查value字段是否存在
			exists, _ = w.redisCli.Client.HExists(ctx, rtKey, "value").Result()
			if !exists {
				missingFields["value"] = 0
			}

			if len(missingFields) > 0 {
				setMap[rtKey] = missingFields
				writtenCount++
			}
			continue
		}

		// 新增的点: 初始化完整数据结构
		initData := map[string]interface{}{
			"value":      0,
			"quality":    0,
			"mrid":       mrid,
			"time_stamp": 0,
		}
		setMap[rtKey] = initData
		writtenCount++

		// 达到批量大小,刷新
		if len(setMap) >= RtBatchSize {
			if err := w.flushRealTimeData(ctx, setMap); err != nil {
				return fmt.Errorf("批量写入遥脉实时数据失败: %w", err)
			}
			setMap = make(map[string]map[string]interface{})
			log.Infof("遥脉实时数据已处理 %d 条", writtenCount)
		}
	}

	// 写入剩余数据
	if len(setMap) > 0 {
		if err := w.flushRealTimeData(ctx, setMap); err != nil {
			return fmt.Errorf("写入剩余遥脉实时数据失败: %w", err)
		}
	}

	log.Infof("遥脉实时数据写入完成,共处理 %d 条", writtenCount)

	// 4. 删除残留数据
	if len(removeKeys) > 0 {
		log.Infof("删除遥脉实时数据残留 %d 条", len(removeKeys))
		if err := w.redisCli.Client.Del(ctx, removeKeys...).Err(); err != nil {
			log.Warnf("删除遥脉残留数据失败: %v", err)
		}
	}

	return nil
}

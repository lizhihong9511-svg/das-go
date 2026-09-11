package redis_writer

import (
	"context"
	"fmt"

	"git.utapp.cn/das-go/internal/das-config-server/model/das-yfk/tstatisticscfg"
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/redis"
	"gorm.io/gorm"
)

// TStatisticsCfgWriter 统计点配置+统计点实时数据Writer
type TStatisticsCfgWriter struct {
	*RealTimeWriter
}

// NewTStatisticsCfgWriter 创建统计点Writer
func NewTStatisticsCfgWriter(db *gorm.DB, redisCli *redis.Redis) *TStatisticsCfgWriter {
	// 统计点实时数据初始化字段
	initFields := map[string]interface{}{
		"value":      0,
		"quality":    0,
		"time_stamp": 0,
	}

	// InitFields之外，已存在点还需补充的字段。
	missingFields := map[string]interface{}{
		"value": 0,
	}

	cfg := RealTimeTableConfig{
		ConfigTableName:    "t_statistics_cfg",
		ConfigIndexKey:     "", // 无二级索引
		RealTimeTableName:  "t_dt_statistics",
		RealTimeIndexKey:   "", // 无二级索引
		PrimaryKey:         "mrid",
		InitFields:         initFields,
		MissingFieldsCheck: missingFields,
	}

	return &TStatisticsCfgWriter{
		RealTimeWriter: NewRealTimeWriter(db, redisCli, cfg, &tstatisticscfg.TStatisticsCfg{}),
	}
}

// TableName 获取表名
func (w *TStatisticsCfgWriter) TableName() string {
	return "t_statistics_cfg"
}

// OverWrite 全量覆盖写入
func (w *TStatisticsCfgWriter) OverWrite(ctx context.Context) error {
	loggerFromContext(ctx).Infof("========== 开始全量同步统计点配置+实时数据: %s ==========", w.TableName())

	// 1. 删除旧配置数据
	if err := w.deleteConfigOldData(ctx); err != nil {
		return fmt.Errorf("删除旧统计点配置数据失败: %w", err)
	}

	// 2. 全量写入新配置数据
	keys, err := w.writeConfigData(ctx)
	if err != nil {
		return fmt.Errorf("写入统计点配置数据失败: %w", err)
	}

	loggerFromContext(ctx).Infof("统计点配置表 %s 写入完成,共 %d 条数据", w.config.ConfigTableName, len(keys))

	// 3. 提取mrid
	cfgMrids := extractMrids(keys)

	// 4. 同步统计点实时数据(t_dt_statistics)
	if err := w.syncRealTimeDataStatistics(ctx, cfgMrids); err != nil {
		return fmt.Errorf("同步统计点实时数据失败: %w", err)
	}

	loggerFromContext(ctx).Infof("========== 统计点配置+实时数据全量同步完成: %s ==========", w.TableName())
	return nil
}

// syncRealTimeDataStatistics 同步统计点实时数据(特殊逻辑)
func (w *TStatisticsCfgWriter) syncRealTimeDataStatistics(ctx context.Context, cfgMrids map[string]bool) error {
	loggerFromContext(ctx).Infof("开始同步统计点实时数据表 %s", w.config.RealTimeTableName)

	// 1. 获取现有实时数据的所有key
	pattern := w.config.RealTimeTableName + ":*"
	rtKeys, err := w.scanKeys(ctx, pattern)
	if err != nil {
		return fmt.Errorf("查询统计点实时数据keys失败: %w", err)
	}

	loggerFromContext(ctx).Infof("统计点实时数据表 %s 现有 %d 条记录", w.config.RealTimeTableName, len(rtKeys))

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
			loggerFromContext(ctx).Debugf("统计点 %s 从配置中移除,删除实时数据", mrid)
			removeKeys = append(removeKeys, key)
		} else {
			rtmrids[mrid] = true
			newKeys = append(newKeys, key)
		}
	}

	loggerFromContext(ctx).Infof("统计点实时数据需要删除 %d 条,新增/保留 %d 条", len(removeKeys), len(cfgMrids))

	// 3. 处理所有配置中的统计点
	setMap := make(map[string]map[string]interface{})
	writtenCount := 0

	for mrid := range cfgMrids {
		rtKey := fmt.Sprintf("%s:%s", w.config.RealTimeTableName, mrid)
		newKeys = append(newKeys, rtKey)

		if rtmrids[mrid] {
			// 已存在的点: 只补缺失字段，不覆盖已有值。
			missingFields, err := w.getMissingFields(ctx, mrid)
			if err != nil {
				return err
			}

			if len(missingFields) > 0 {
				setMap[rtKey] = missingFields
				writtenCount++
			}
			continue
		}

		// 新增的点: 初始化完整数据结构
		setMap[rtKey] = w.getInitData(mrid)
		writtenCount++

		// 达到批量大小,刷新
		if len(setMap) >= RtBatchSize {
			if err := w.flushRealTimeData(ctx, setMap); err != nil {
				return fmt.Errorf("批量写入统计点实时数据失败: %w", err)
			}
			setMap = make(map[string]map[string]interface{})
			loggerFromContext(ctx).Infof("统计点实时数据已处理 %d 条", writtenCount)
		}
	}

	// 写入剩余数据
	if len(setMap) > 0 {
		if err := w.flushRealTimeData(ctx, setMap); err != nil {
			return fmt.Errorf("写入剩余统计点实时数据失败: %w", err)
		}
	}

	loggerFromContext(ctx).Infof("统计点实时数据写入完成,共处理 %d 条", writtenCount)

	// 4. 删除残留数据
	if len(removeKeys) > 0 {
		loggerFromContext(ctx).Infof("删除统计点实时数据残留 %d 条", len(removeKeys))
		if err := w.deleteRedisKeys(ctx, removeKeys); err != nil {
			return fmt.Errorf("删除统计点残留数据失败: %w", err)
		}
	}

	return nil
}

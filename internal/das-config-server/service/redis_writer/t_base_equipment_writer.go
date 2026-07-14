package redis_writer

import (
	"context"
	"fmt"

	"git.utapp.cn/das-go/internal/das-config-server/model/das-yfk/tbaseequipment"
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/log"
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/redis"
	"gorm.io/gorm"
)

// TBaseEquipmentWriter 设备配置+设备实时数据Writer
type TBaseEquipmentWriter struct {
	*RealTimeWriter
}

// NewTBaseEquipmentWriter 创建设备Writer
func NewTBaseEquipmentWriter(db *gorm.DB, redisCli *redis.Redis) *TBaseEquipmentWriter {
	// 设备实时数据初始化字段(新增设备)
	initFields := map[string]interface{}{
		"hang_flag":             "",
		"alarm_level1_count_yx": 0,
		"alarm_level2_count_yx": 0,
		"alarm_level3_count_yx": 0,
		"alarm_level4_count_yx": 0,
		"alarm_level5_count_yx": 0,
		"alarm_level1_count_yc": 0,
		"alarm_level2_count_yc": 0,
		"alarm_level3_count_yc": 0,
		"alarm_level4_count_yc": 0,
		"alarm_level5_count_yc": 0,
		"nomal_count":           0,
		"alarm_level1_count":    0,
		"alarm_level2_count":    0,
		"alarm_level3_count":    0,
		"alarm_level4_count":    0,
		"alarm_level5_count":    0,
		"status":                0,
		"alarm_level":           0,
	}

	// 已存在设备需要补的字段
	missingFields := map[string]interface{}{
		"hang_flag": "",
		"mrid":      "",
	}

	cfg := RealTimeTableConfig{
		ConfigTableName:    "t_base_equipment",
		ConfigIndexKey:     "keys_t_base_equipment",
		RealTimeTableName:  "t_dt_equipment",
		RealTimeIndexKey:   "keys_t_dt_equipment",
		PrimaryKey:         "mrid",
		InitFields:         initFields,
		MissingFieldsCheck: missingFields,
	}

	return &TBaseEquipmentWriter{
		RealTimeWriter: NewRealTimeWriter(db, redisCli, cfg, &tbaseequipment.TBaseEquipment{}),
	}
}

// TableName 获取表名
func (w *TBaseEquipmentWriter) TableName() string {
	return "t_base_equipment"
}

// OverWrite 全量覆盖写入
func (w *TBaseEquipmentWriter) OverWrite(ctx context.Context) error {
	log.Infof("========== 开始全量同步设备配置+实时数据: %s ==========", w.TableName())

	// 1. 删除旧配置数据(优先从二级索引获取)
	if err := w.deleteConfigOldData(ctx); err != nil {
		return fmt.Errorf("删除旧设备配置数据失败: %w", err)
	}

	// 2. 全量写入新配置数据
	keys, err := w.writeConfigData(ctx)
	if err != nil {
		return fmt.Errorf("写入设备配置数据失败: %w", err)
	}

	log.Infof("设备配置表 %s 写入完成,共 %d 条数据", w.config.ConfigTableName, len(keys))

	// 3. 提取mrid
	cfgMrids := extractMrids(keys)

	// 4. 更新配置表二级索引
	if err := w.updateSecondIndex(ctx, "keys_t_base_equipment", keys); err != nil {
		log.Warnf("更新设备配置二级索引失败: %v", err)
	}

	// 5. 同步设备实时数据(t_dt_equipment)
	if err := w.syncRealTimeDataEquipment(ctx, cfgMrids); err != nil {
		return fmt.Errorf("同步设备实时数据失败: %w", err)
	}

	log.Infof("========== 设备配置+实时数据全量同步完成: %s ==========", w.TableName())
	return nil
}

// syncRealTimeDataEquipment 同步设备实时数据(特殊逻辑)
func (w *TBaseEquipmentWriter) syncRealTimeDataEquipment(ctx context.Context, cfgMrids map[string]bool) error {
	log.Infof("开始同步设备实时数据表 %s", w.config.RealTimeTableName)

	// 1. 获取现有实时数据的所有key(优先从二级索引)
	var rtKeys []string
	var err error

	if w.config.RealTimeIndexKey != "" {
		rtKeys, err = w.querySecondIndex(ctx, w.config.RealTimeIndexKey)
		if err != nil {
			log.Warnf("查询设备实时数据二级索引失败: %v", err)
		}
	}

	if len(rtKeys) == 0 {
		pattern := w.config.RealTimeTableName + ":"
		rtKeys, err = w.redisCli.Client.Keys(ctx, pattern).Result()
		if err != nil {
			return fmt.Errorf("查询设备实时数据keys失败: %w", err)
		}
	}

	log.Infof("设备实时数据表 %s 现有 %d 条记录", w.config.RealTimeTableName, len(rtKeys))

	// 2. 遍历现有key,找出配置中不存在的(需要删除)
	var removeKeys []string
	var newKeys []string

	for _, key := range rtKeys {
		mrid := extractMridFromKey(key)
		if mrid == "" {
			continue
		}

		if !cfgMrids[mrid] {
			log.Debugf("设备 %s 从配置中移除,删除实时数据", mrid)
			removeKeys = append(removeKeys, key)
		}
	}

	log.Infof("设备实时数据需要删除 %d 条,新增/保留 %d 条", len(removeKeys), len(cfgMrids))

	// 3. 处理所有配置中的设备
	// 设备特殊逻辑: 20250723修改 - 新加设备时,cfgmrids包括新加的设备
	setMap := make(map[string]map[string]interface{})
	writtenCount := 0

	for mrid := range cfgMrids {
		rtKey := fmt.Sprintf("%s:%s", w.config.RealTimeTableName, mrid)
		newKeys = append(newKeys, rtKey)

		// 检查实时数据是否已存在
		exists, _ := w.checkRealTimeDataExists(ctx, mrid)

		if exists {
			// 已存在的设备: 只补缺失字段(hang_flag, mrid)
			missingFields := make(map[string]interface{})

			for fieldName, defaultValue := range w.config.MissingFieldsCheck {
				fieldExists, _ := w.redisCli.Client.HExists(ctx, rtKey, fieldName).Result()
				if !fieldExists {
					missingFields[fieldName] = defaultValue
				}
			}

			if len(missingFields) > 0 {
				setMap[rtKey] = missingFields
				writtenCount++
			}
			continue
		}

		// 新增的设备: 初始化完整实时数据结构
		initData := make(map[string]interface{})
		for k, v := range w.config.InitFields {
			initData[k] = v
		}
		initData["mrid"] = mrid

		setMap[rtKey] = initData
		writtenCount++

		// 达到批量大小,刷新
		if len(setMap) >= RtBatchSize {
			if err := w.flushRealTimeData(ctx, setMap); err != nil {
				return fmt.Errorf("批量写入设备实时数据失败: %w", err)
			}
			setMap = make(map[string]map[string]interface{})
			log.Infof("设备实时数据已处理 %d 条", writtenCount)
		}
	}

	// 写入剩余数据
	if len(setMap) > 0 {
		if err := w.flushRealTimeData(ctx, setMap); err != nil {
			return fmt.Errorf("写入剩余设备实时数据失败: %w", err)
		}
	}

	log.Infof("设备实时数据写入完成,共处理 %d 条", writtenCount)

	// 4. 删除残留数据
	if len(removeKeys) > 0 {
		log.Infof("删除设备实时数据残留 %d 条", len(removeKeys))
		if err := w.redisCli.Client.Del(ctx, removeKeys...).Err(); err != nil {
			log.Warnf("删除设备残留数据失败: %v", err)
		}
	}

	// 5. 更新实时数据二级索引
	if w.config.RealTimeIndexKey != "" {
		if err := w.updateSecondIndex(ctx, w.config.RealTimeIndexKey, newKeys); err != nil {
			log.Warnf("更新设备实时数据二级索引失败: %v", err)
		}
	}

	return nil
}

// CheckSecondIndex 检查二级索引
func (w *TBaseEquipmentWriter) CheckSecondIndex(ctx context.Context) bool {
	configKeys, err := w.querySecondIndex(ctx, "keys_t_base_equipment")
	if err != nil {
		log.Warnf("查询设备配置二级索引失败: %v", err)
		return false
	}

	rtKeys, err := w.querySecondIndex(ctx, "keys_t_dt_equipment")
	if err != nil {
		log.Warnf("查询设备实时数据二级索引失败: %v", err)
		return false
	}

	if len(configKeys) != len(rtKeys) {
		log.Warnf("设备二级索引不一致: 配置表=%d, 实时表=%d", len(configKeys), len(rtKeys))
		return false
	}

	log.Infof("设备二级索引检查通过: 配置表=%d, 实时表=%d", len(configKeys), len(rtKeys))
	return true
}

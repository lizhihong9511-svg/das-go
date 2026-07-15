package redis_writer

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/log"
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/redis"
	"gorm.io/gorm"
)

const (
	// RtBatchSize 实时数据批量写入大小
	RtBatchSize = 5000
)

// RealTimeTableConfig 实时数据表配置
type RealTimeTableConfig struct {
	ConfigTableName    string                 // 配置表名(如 t_scada_yc)
	ConfigIndexKey     string                 // 配置表二级索引(如 keys_t_scada_yc)
	RealTimeTableName  string                 // 实时数据表名(如 t_dt_yc)
	RealTimeIndexKey   string                 // 实时数据表二级索引(如 keys_t_dt_yc)
	PrimaryKey         string                 // 主键字段名
	InitFields         map[string]interface{} // 新增点的初始化字段值
	MissingFieldsCheck map[string]interface{} // 已存在点需要补的字段值
}

// RealTimeWriter 关联实时数据的Writer基类
type RealTimeWriter struct {
	*BaseWriter
	config      RealTimeTableConfig
	configModel interface{} // 配置表GORM模型
}

// NewRealTimeWriter 创建实时数据Writer
func NewRealTimeWriter(db *gorm.DB, redisCli *redis.Redis, cfg RealTimeTableConfig, configModel interface{}) *RealTimeWriter {
	return &RealTimeWriter{
		BaseWriter:  NewBaseWriter(db, redisCli),
		config:      cfg,
		configModel: configModel,
	}
}

// TableName returns the configured source table name.
func (r *RealTimeWriter) TableName() string {
	return r.config.ConfigTableName
}

// OverWrite 全量覆盖写入(配置表+实时数据表)
func (r *RealTimeWriter) OverWrite(ctx context.Context) error {
	log.Infof("========== 开始全量同步配置表+实时数据: %s ==========", r.config.ConfigTableName)

	// 1. 删除旧配置数据
	if err := r.deleteConfigOldData(ctx); err != nil {
		return fmt.Errorf("删除旧配置数据失败: %w", err)
	}

	// 2. 全量写入新配置数据,同时收集所有key
	keys, err := r.writeConfigData(ctx)
	if err != nil {
		return fmt.Errorf("写入配置数据失败: %w", err)
	}

	log.Infof("配置表 %s 写入完成,共 %d 条数据", r.config.ConfigTableName, len(keys))

	// 3. 提取mrid
	cfgMrids := extractMrids(keys)
	log.Infof("共 %d 个配置mrid", len(cfgMrids))

	// 4. 更新配置表二级索引
	if r.config.ConfigIndexKey != "" {
		if err := r.updateSecondIndex(ctx, r.config.ConfigIndexKey, keys); err != nil {
			log.Warnf("更新配置表二级索引失败: %v", err)
		}
	}

	// 5. 同步实时数据表
	if err := r.syncRealTimeData(ctx, cfgMrids); err != nil {
		return fmt.Errorf("同步实时数据失败: %w", err)
	}

	log.Infof("========== 配置表+实时数据全量同步完成: %s ==========", r.config.ConfigTableName)
	return nil
}

// deleteConfigOldData 删除旧配置数据
func (r *RealTimeWriter) deleteConfigOldData(ctx context.Context) error {
	// 优先从二级索引获取旧key列表
	var oldKeys []string
	var err error

	if r.config.ConfigIndexKey != "" {
		oldKeys, err = r.querySecondIndex(ctx, r.config.ConfigIndexKey)
		if err != nil {
			log.Warnf("查询二级索引失败: %v", err)
		}
	}

	// 没有索引或查询失败,使用keys扫描
	if len(oldKeys) == 0 {
		pattern := r.config.ConfigTableName + ":*"
		oldKeys, err = r.redisCli.Client.Keys(ctx, pattern).Result()
		if err != nil {
			return fmt.Errorf("查询旧keys失败: %w", err)
		}
	}

	if len(oldKeys) == 0 {
		log.Debugf("配置表 %s 无旧数据需要删除", r.config.ConfigTableName)
		return nil
	}

	log.Infof("配置表 %s 发现 %d 条旧数据,开始删除", r.config.ConfigTableName, len(oldKeys))

	// 分批删除
	err = r.redisCli.Client.Del(ctx, oldKeys...).Err()
	if err != nil {
		return fmt.Errorf("删除旧数据失败: %w", err)
	}

	return nil
}

// writeConfigData 写入配置数据,返回所有key
func (r *RealTimeWriter) writeConfigData(ctx context.Context) ([]string, error) {
	// 查询所有数据
	var results []map[string]interface{}
	err := r.db.WithContext(ctx).Table(r.config.ConfigTableName).Find(&results).Error
	if err != nil {
		return nil, fmt.Errorf("查询配置表 %s 失败: %w", r.config.ConfigTableName, err)
	}

	log.Infof("配置表 %s 从数据库读取到 %d 条数据", r.config.ConfigTableName, len(results))

	if len(results) == 0 {
		return []string{}, nil
	}

	// 批量写入Redis,同时收集所有key
	var allKeys []string
	batchData := make(map[string]interface{}, BatchSize)

	for i, item := range results {
		pkValue, ok := item[r.config.PrimaryKey]
		if !ok {
			log.Warnf("配置表 %s 第 %d 条数据缺少主键字段 %s", r.config.ConfigTableName, i, r.config.PrimaryKey)
			continue
		}

		pkValue = normalizeRedisValue(pkValue)
		redisKey := fmt.Sprintf("%s:%v", r.config.ConfigTableName, pkValue)
		allKeys = append(allKeys, redisKey)

		// 写入配置数据
		stringMap := make(map[string]interface{})
		for k, v := range item {
			stringMap[k] = normalizeRedisValue(v)
		}
		batchData[redisKey] = stringMap

		// 达到批量大小,刷新
		if len(batchData) >= BatchSize {
			if err := r.flushToRedis(ctx, batchData); err != nil {
				return nil, fmt.Errorf("批量写入配置数据失败: %w", err)
			}
			batchData = make(map[string]interface{}, BatchSize)
			log.Infof("配置表 %s 已写入 %d/%d 条数据", r.config.ConfigTableName, len(allKeys), len(results))
		}
	}

	// 写入剩余数据
	if len(batchData) > 0 {
		if err := r.flushToRedis(ctx, batchData); err != nil {
			return nil, fmt.Errorf("写入剩余配置数据失败: %w", err)
		}
	}

	return allKeys, nil
}

// syncRealTimeData 同步实时数据表
// SyncByMrid syncs one config record and its related real-time record by mrid.
func (r *RealTimeWriter) SyncByMrid(ctx context.Context, mrid string) error {
	return r.SyncByMrids(ctx, []string{mrid})
}

// SyncByMrids syncs multiple config records and related real-time records by mrid.
func (r *RealTimeWriter) SyncByMrids(ctx context.Context, mrids []string) error {
	normalizedMrids := normalizeMrids(mrids)
	if len(normalizedMrids) == 0 {
		return fmt.Errorf("mrids cannot be empty")
	}

	configRecords, err := r.syncConfigRecordsByMrids(ctx, normalizedMrids)
	if err != nil {
		return err
	}

	configAddKeys := make([]string, 0, len(configRecords))
	configRemoveKeys := make([]string, 0)
	rtAddKeys := make([]string, 0, len(configRecords))
	rtRemoveKeys := make([]string, 0)
	deleteKeys := make([]string, 0)
	existingMrids := make([]string, 0, len(configRecords))

	for _, mrid := range normalizedMrids {
		configKey := fmt.Sprintf("%s:%s", r.config.ConfigTableName, mrid)
		rtKey := fmt.Sprintf("%s:%s", r.config.RealTimeTableName, mrid)
		if _, ok := configRecords[mrid]; ok {
			configAddKeys = append(configAddKeys, configKey)
			rtAddKeys = append(rtAddKeys, rtKey)
			existingMrids = append(existingMrids, mrid)
			continue
		}

		deleteKeys = append(deleteKeys, configKey, rtKey)
		configRemoveKeys = append(configRemoveKeys, configKey)
		rtRemoveKeys = append(rtRemoveKeys, rtKey)
	}

	if len(deleteKeys) > 0 {
		if err := r.redisCli.Client.Del(ctx, deleteKeys...).Err(); err != nil {
			return fmt.Errorf("delete redis records failed [keys=%v]: %w", deleteKeys, err)
		}
	}

	if len(existingMrids) > 0 {
		if err := r.syncRealTimeRecordsByMrids(ctx, existingMrids); err != nil {
			return err
		}
	}

	if err := r.updateSecondIndexKeys(ctx, r.config.ConfigIndexKey, configAddKeys, configRemoveKeys); err != nil {
		return fmt.Errorf("update config second index failed [index=%s]: %w", r.config.ConfigIndexKey, err)
	}
	if err := r.updateSecondIndexKeys(ctx, r.config.RealTimeIndexKey, rtAddKeys, rtRemoveKeys); err != nil {
		return fmt.Errorf("update real-time second index failed [index=%s]: %w", r.config.RealTimeIndexKey, err)
	}

	log.Infof("batch record sync completed [table=%s, total=%d, synced=%d, deleted=%d]",
		r.config.ConfigTableName, len(normalizedMrids), len(existingMrids), len(configRemoveKeys))
	return nil
}

func normalizeMrids(mrids []string) []string {
	seen := make(map[string]bool, len(mrids))
	result := make([]string, 0, len(mrids))
	for _, mrid := range mrids {
		mrid = strings.TrimSpace(mrid)
		if mrid == "" || seen[mrid] {
			continue
		}
		seen[mrid] = true
		result = append(result, mrid)
	}
	return result
}

func (r *RealTimeWriter) syncConfigRecordsByMrids(ctx context.Context, mrids []string) (map[string]map[string]interface{}, error) {
	var results []map[string]interface{}
	err := r.db.WithContext(ctx).
		Table(r.config.ConfigTableName).
		Where(fmt.Sprintf("%s IN ?", r.config.PrimaryKey), mrids).
		Find(&results).Error
	if err != nil {
		return nil, fmt.Errorf("query config table failed [table=%s, count=%d]: %w", r.config.ConfigTableName, len(mrids), err)
	}

	records := make(map[string]map[string]interface{}, len(results))
	batchData := make(map[string]interface{}, len(results))
	configKeys := make([]string, 0, len(results))
	for _, result := range results {
		pkValue, ok := result[r.config.PrimaryKey]
		if !ok {
			continue
		}
		mrid := fmt.Sprintf("%v", normalizeRedisValue(pkValue))
		if mrid == "" {
			continue
		}

		stringMap := make(map[string]interface{}, len(result))
		for k, v := range result {
			stringMap[k] = normalizeRedisValue(v)
		}

		configKey := fmt.Sprintf("%s:%s", r.config.ConfigTableName, mrid)
		records[mrid] = stringMap
		batchData[configKey] = stringMap
		configKeys = append(configKeys, configKey)
	}

	if len(configKeys) > 0 {
		if err := r.redisCli.Client.Del(ctx, configKeys...).Err(); err != nil {
			return nil, fmt.Errorf("delete old config redis records failed [keys=%v]: %w", configKeys, err)
		}
	}
	if len(batchData) > 0 {
		if err := r.flushToRedis(ctx, batchData); err != nil {
			return nil, fmt.Errorf("write config redis records failed [count=%d]: %w", len(batchData), err)
		}
	}

	return records, nil
}

func (r *RealTimeWriter) syncRealTimeRecordsByMrids(ctx context.Context, mrids []string) error {
	setMap := make(map[string]map[string]interface{})
	for _, mrid := range mrids {
		rtKey := fmt.Sprintf("%s:%s", r.config.RealTimeTableName, mrid)

		exists, err := r.redisCli.Client.Exists(ctx, rtKey).Result()
		if err != nil {
			return fmt.Errorf("check real-time redis record failed [key=%s]: %w", rtKey, err)
		}

		fields := make(map[string]interface{})
		if exists > 0 {
			for fieldName, defaultValue := range r.config.MissingFieldsCheck {
				fieldExists, err := r.redisCli.Client.HExists(ctx, rtKey, fieldName).Result()
				if err != nil {
					return fmt.Errorf("check real-time redis field failed [key=%s, field=%s]: %w", rtKey, fieldName, err)
				}
				if !fieldExists {
					if fieldName == r.config.PrimaryKey {
						fields[fieldName] = mrid
					} else {
						fields[fieldName] = defaultValue
					}
				}
			}
		} else {
			for k, v := range r.config.InitFields {
				fields[k] = v
			}
			fields[r.config.PrimaryKey] = mrid
		}

		if len(fields) > 0 {
			setMap[rtKey] = fields
		}
	}

	if len(setMap) == 0 {
		return nil
	}
	if err := r.flushRealTimeData(ctx, setMap); err != nil {
		return fmt.Errorf("write real-time redis records failed [count=%d]: %w", len(setMap), err)
	}

	return nil
}

func (r *RealTimeWriter) syncByMrid(ctx context.Context, mrid string) error {
	mrid = strings.TrimSpace(mrid)
	if mrid == "" {
		return fmt.Errorf("mrid cannot be empty")
	}

	configExists, err := r.syncConfigRecordByMrid(ctx, mrid)
	if err != nil {
		return err
	}

	configKey := fmt.Sprintf("%s:%s", r.config.ConfigTableName, mrid)
	rtKey := fmt.Sprintf("%s:%s", r.config.RealTimeTableName, mrid)

	if !configExists {
		if err := r.redisCli.Client.Del(ctx, configKey, rtKey).Err(); err != nil {
			return fmt.Errorf("delete redis records failed [configKey=%s, rtKey=%s]: %w", configKey, rtKey, err)
		}
		if err := r.removeSecondIndexKey(ctx, r.config.ConfigIndexKey, configKey); err != nil {
			return fmt.Errorf("remove config second index failed [key=%s]: %w", configKey, err)
		}
		if err := r.removeSecondIndexKey(ctx, r.config.RealTimeIndexKey, rtKey); err != nil {
			return fmt.Errorf("remove real-time second index failed [key=%s]: %w", rtKey, err)
		}
		log.Infof("config record not found, deleted redis records [table=%s, mrid=%s]", r.config.ConfigTableName, mrid)
		return nil
	}

	if err := r.syncRealTimeRecordByMrid(ctx, mrid); err != nil {
		return err
	}
	if err := r.addSecondIndexKey(ctx, r.config.ConfigIndexKey, configKey); err != nil {
		return fmt.Errorf("update config second index failed [key=%s]: %w", configKey, err)
	}
	if err := r.addSecondIndexKey(ctx, r.config.RealTimeIndexKey, rtKey); err != nil {
		return fmt.Errorf("update real-time second index failed [key=%s]: %w", rtKey, err)
	}

	log.Infof("single record sync completed [table=%s, mrid=%s, configKey=%s, rtKey=%s]", r.config.ConfigTableName, mrid, configKey, rtKey)
	return nil
}

func (r *RealTimeWriter) syncConfigRecordByMrid(ctx context.Context, mrid string) (bool, error) {
	var result map[string]interface{}
	err := r.db.WithContext(ctx).
		Table(r.config.ConfigTableName).
		Where(fmt.Sprintf("%s = ?", r.config.PrimaryKey), mrid).
		Take(&result).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return false, nil
	}
	if err != nil {
		return false, fmt.Errorf("query config table failed [table=%s, mrid=%s]: %w", r.config.ConfigTableName, mrid, err)
	}
	if len(result) == 0 {
		return false, nil
	}

	stringMap := make(map[string]interface{}, len(result))
	for k, v := range result {
		stringMap[k] = normalizeRedisValue(v)
	}

	configKey := fmt.Sprintf("%s:%s", r.config.ConfigTableName, mrid)
	if err := r.redisCli.Client.Del(ctx, configKey).Err(); err != nil {
		return false, fmt.Errorf("delete old config redis record failed [key=%s]: %w", configKey, err)
	}
	if err := r.redisCli.Client.HSet(ctx, configKey, stringMap).Err(); err != nil {
		return false, fmt.Errorf("write config redis record failed [key=%s]: %w", configKey, err)
	}

	return true, nil
}

func (r *RealTimeWriter) syncRealTimeRecordByMrid(ctx context.Context, mrid string) error {
	rtKey := fmt.Sprintf("%s:%s", r.config.RealTimeTableName, mrid)

	exists, err := r.redisCli.Client.Exists(ctx, rtKey).Result()
	if err != nil {
		return fmt.Errorf("check real-time redis record failed [key=%s]: %w", rtKey, err)
	}

	fields := make(map[string]interface{})
	if exists > 0 {
		for fieldName, defaultValue := range r.config.MissingFieldsCheck {
			fieldExists, err := r.redisCli.Client.HExists(ctx, rtKey, fieldName).Result()
			if err != nil {
				return fmt.Errorf("check real-time redis field failed [key=%s, field=%s]: %w", rtKey, fieldName, err)
			}
			if !fieldExists {
				if fieldName == r.config.PrimaryKey {
					fields[fieldName] = mrid
				} else {
					fields[fieldName] = defaultValue
				}
			}
		}
	} else {
		for k, v := range r.config.InitFields {
			fields[k] = v
		}
		fields[r.config.PrimaryKey] = mrid
	}

	if len(fields) == 0 {
		return nil
	}
	if err := r.redisCli.Client.HSet(ctx, rtKey, fields).Err(); err != nil {
		return fmt.Errorf("write real-time redis record failed [key=%s]: %w", rtKey, err)
	}

	return nil
}

func (r *RealTimeWriter) syncRealTimeData(ctx context.Context, cfgMrids map[string]bool) error {
	log.Infof("开始同步实时数据表 %s", r.config.RealTimeTableName)

	// 1. 获取现有实时数据的所有key
	var rtKeys []string
	var err error

	if r.config.RealTimeIndexKey != "" {
		rtKeys, err = r.querySecondIndex(ctx, r.config.RealTimeIndexKey)
		if err != nil {
			log.Warnf("查询实时数据二级索引失败: %v", err)
		}
	}

	// 没有索引或查询失败,使用keys扫描
	if len(rtKeys) == 0 {
		pattern := r.config.RealTimeTableName + ":*"
		rtKeys, err = r.redisCli.Client.Keys(ctx, pattern).Result()
		if err != nil {
			return fmt.Errorf("查询实时数据keys失败: %w", err)
		}
	}

	log.Infof("实时数据表 %s 现有 %d 条记录", r.config.RealTimeTableName, len(rtKeys))

	// 2. 遍历现有key,找出配置中不存在的(需要删除)
	var removeKeys []string
	var newKeys []string

	for _, key := range rtKeys {
		mrid := extractMridFromKey(key)
		if mrid == "" {
			continue
		}

		if !cfgMrids[mrid] {
			// 配置中已不存在,标记删除
			log.Debugf("%s 从配置中移除,删除实时数据: %s", r.config.ConfigTableName, mrid)
			removeKeys = append(removeKeys, key)
		} else {
			// 配置中仍存在,保留
			newKeys = append(newKeys, key)
		}
	}

	log.Infof("实时数据表 %s 需要删除 %d 条,新增/保留 %d 条",
		r.config.RealTimeTableName, len(removeKeys), len(cfgMrids))

	// 3. 处理所有配置中的mrid(新增点初始化,已存在点补字段)
	setMap := make(map[string]map[string]interface{})
	writtenCount := 0

	for mrid := range cfgMrids {
		rtKey := fmt.Sprintf("%s:%s", r.config.RealTimeTableName, mrid)
		newKeys = append(newKeys, rtKey)

		// 检查实时数据是否已存在
		exists, err := r.checkRealTimeDataExists(ctx, mrid)
		if err != nil {
			log.Warnf("检查实时数据存在性失败: %v", err)
		}

		if exists {
			// 已存在的点: 只补缺失字段,不覆盖已有值
			missingFields := r.getMissingFields(ctx, mrid)
			if len(missingFields) > 0 {
				setMap[rtKey] = missingFields
				writtenCount++
			}
		} else {
			// 新增的点: 初始化完整数据结构
			initData := r.getInitData(mrid)
			setMap[rtKey] = initData
			writtenCount++
		}

		// 达到批量大小,刷新
		if len(setMap) >= RtBatchSize {
			if err := r.flushRealTimeData(ctx, setMap); err != nil {
				return fmt.Errorf("批量写入实时数据失败: %w", err)
			}
			setMap = make(map[string]map[string]interface{})
			log.Infof("实时数据表 %s 已处理 %d 条", r.config.RealTimeTableName, writtenCount)
		}
	}

	// 写入剩余数据
	if len(setMap) > 0 {
		if err := r.flushRealTimeData(ctx, setMap); err != nil {
			return fmt.Errorf("写入剩余实时数据失败: %w", err)
		}
	}

	log.Infof("实时数据表 %s 写入完成,共处理 %d 条", r.config.RealTimeTableName, writtenCount)

	// 4. 删除残留数据
	if len(removeKeys) > 0 {
		log.Infof("删除实时数据表 %s 残留数据 %d 条", r.config.RealTimeTableName, len(removeKeys))
		if err := r.redisCli.Client.Del(ctx, removeKeys...).Err(); err != nil {
			log.Warnf("删除残留数据失败: %v", err)
		}
	}

	// 5. 更新实时数据二级索引
	if r.config.RealTimeIndexKey != "" {
		if err := r.updateSecondIndex(ctx, r.config.RealTimeIndexKey, newKeys); err != nil {
			log.Warnf("更新实时数据二级索引失败: %v", err)
		}
	}

	return nil
}

// checkRealTimeDataExists 检查实时数据是否已存在
func (r *RealTimeWriter) checkRealTimeDataExists(ctx context.Context, mrid string) (bool, error) {
	rtKey := fmt.Sprintf("%s:%s", r.config.RealTimeTableName, mrid)
	exists, err := r.redisCli.Client.Exists(ctx, rtKey).Result()
	return exists > 0, err
}

// getMissingFields 获取已存在点需要补的字段
func (r *RealTimeWriter) getMissingFields(ctx context.Context, mrid string) map[string]interface{} {
	result := make(map[string]interface{})
	rtKey := fmt.Sprintf("%s:%s", r.config.RealTimeTableName, mrid)

	for fieldName, defaultValue := range r.config.MissingFieldsCheck {
		// 检查字段是否已存在
		exists, err := r.redisCli.Client.HExists(ctx, rtKey, fieldName).Result()
		if err != nil {
			log.Warnf("检查字段存在性失败 [key=%s, field=%s]: %v", rtKey, fieldName, err)
			continue
		}
		if !exists {
			result[fieldName] = defaultValue
		}
	}

	return result
}

// getInitData 获取新增点的初始化数据
func (r *RealTimeWriter) getInitData(mrid string) map[string]interface{} {
	result := make(map[string]interface{})

	// 复制所有初始化字段
	for k, v := range r.config.InitFields {
		result[k] = v
	}

	// 设置mrid
	result[r.config.PrimaryKey] = mrid

	return result
}

// flushRealTimeData 刷新实时数据到Redis(带重试)
func (r *RealTimeWriter) flushRealTimeData(ctx context.Context, data map[string]map[string]interface{}) error {
	for key, fields := range data {
		if len(fields) == 0 {
			continue
		}

		// 使用HSet写入,已有字段不会被覆盖
		var err error
		for retry := 0; retry < MaxRetryTimes; retry++ {
			err = r.redisCli.Client.HSet(ctx, key, fields).Err()
			if err == nil {
				break
			}
			log.Warnf("写入实时数据失败 [key=%s], 重试次数: %d, 错误: %v", key, retry+1, err)
			time.Sleep(time.Duration(RetryInterval) * time.Millisecond)
		}

		if err != nil {
			return fmt.Errorf("写入实时数据失败(已重试%d次) [key=%s]: %w", MaxRetryTimes, key, err)
		}
	}

	return nil
}

// extractMrids 从keys中提取mrid集合
func extractMrids(keys []string) map[string]bool {
	result := make(map[string]bool)
	for _, key := range keys {
		mrid := extractMridFromKey(key)
		if mrid != "" {
			result[mrid] = true
		}
	}
	return result
}

// extractMridFromKey 从Redis key中提取mrid
func extractMridFromKey(key string) string {
	idx := strings.LastIndex(key, ":")
	if idx == -1 {
		return ""
	}
	return key[idx+1:]
}

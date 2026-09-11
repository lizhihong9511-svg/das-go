package redis_writer

import (
	"context"
	"fmt"
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/redis"
	"gorm.io/gorm"
	"reflect"
	"strings"
)

// SimpleConfigWriter 简单配置表写入器
// 适用于: 没有关联实时点,全量先删后写入的表
type SimpleConfigWriter struct {
	*BaseWriter
	tableName  string      // 表名
	model      interface{} // 数据模型(用于GORM查询)
	primaryKey string      // 单点同步查询字段
	keyFields  []string    // Redis key字段, 支持组合key
}

// NewSimpleConfigWriter 创建简单配置表写入器
// tableName: 表名(如 "t_base_equipment")
// model: 数据模型实例(如 &tbaseequipment.TBaseEquipment{})
// primaryKey: 主键字段名(如 "mrid")
func NewSimpleConfigWriter(db *gorm.DB, redisCli *redis.Redis, tableName string, model interface{}, primaryKey string) *SimpleConfigWriter {
	return &SimpleConfigWriter{
		BaseWriter: NewBaseWriter(db, redisCli),
		tableName:  tableName,
		model:      model,
		primaryKey: primaryKey,
		keyFields:  []string{primaryKey},
	}
}

// NewSimpleConfigWriterWithKeyFields creates a writer with a lookup field and Redis key fields.
func NewSimpleConfigWriterWithKeyFields(db *gorm.DB, redisCli *redis.Redis, tableName string, model interface{}, primaryKey string, keyFields ...string) *SimpleConfigWriter {
	writer := NewSimpleConfigWriter(db, redisCli, tableName, model, primaryKey)
	if len(keyFields) > 0 {
		writer.keyFields = keyFields
	}
	return writer
}

// TableName 获取表名
func (s *SimpleConfigWriter) TableName() string {
	return s.tableName
}

// OverWrite 全量覆盖写入
// 逻辑:
// 1. 删除Redis旧数据
// 2. 从数据库全量读取数据
// 3. 批量写入Redis
func (s *SimpleConfigWriter) OverWrite(ctx context.Context) error {
	loggerFromContext(ctx).Infof("========== 开始全量同步表: %s ==========", s.tableName)

	// 1. 删除旧数据
	if err := s.deleteOldKeys(ctx, s.tableName); err != nil {
		return fmt.Errorf("删除旧数据失败: %w", err)
	}

	// 2. 从数据库读取所有数据
	data, err := s.loadAllFromDB(ctx)
	if err != nil {
		return fmt.Errorf("从数据库读取数据失败: %w", err)
	}

	loggerFromContext(ctx).Infof("表 %s 从数据库读取到 %d 条数据", s.tableName, len(data))

	// 3. 批量写入Redis
	if err := s.writeDataToRedisByKeyFields(ctx, s.tableName, data, s.keyFields); err != nil {
		return fmt.Errorf("写入Redis失败: %w", err)
	}

	loggerFromContext(ctx).Infof("========== 表 %s 全量同步完成 ==========", s.tableName)
	return nil
}

// loadAllFromDB 从数据库加载所有数据
// SyncByMrid syncs one simple config record by primary key.
func (s *SimpleConfigWriter) SyncByMrid(ctx context.Context, mrid string) error {
	return s.SyncByMrids(ctx, []string{mrid})
}

// SyncByMrids syncs simple config records by primary key.
func (s *SimpleConfigWriter) SyncByMrids(ctx context.Context, mrids []string) error {
	normalizedMrids := normalizeMrids(mrids)
	if len(normalizedMrids) == 0 {
		return fmt.Errorf("mrids cannot be empty")
	}

	var results []map[string]interface{}
	err := s.db.WithContext(ctx).
		Table(s.tableName).
		Where(fmt.Sprintf("%s IN ?", s.primaryKey), normalizedMrids).
		Find(&results).Error
	if err != nil {
		return fmt.Errorf("query simple config table failed [table=%s, count=%d]: %w", s.tableName, len(normalizedMrids), err)
	}

	foundKeys := make(map[string]bool, len(results))
	batchData := make(map[string]interface{}, len(results))
	deleteKeys := make([]string, 0)
	for _, result := range results {
		pkValue, ok := result[s.primaryKey]
		if !ok {
			continue
		}
		mrid := fmt.Sprintf("%v", normalizeRedisValue(pkValue))
		if mrid == "" {
			continue
		}

		redisKey, err := redisRecordKey(s.tableName, result, s.keyFields)
		if err != nil {
			return fmt.Errorf("build simple config redis key failed [table=%s]: %w", s.tableName, err)
		}
		stringMap := make(map[string]interface{}, len(result))
		for k, v := range result {
			stringMap[k] = normalizeRedisValue(v)
		}

		foundKeys[mrid] = true
		deleteKeys = append(deleteKeys, s.redisKeysForLookupValue(ctx, mrid)...)
		deleteKeys = append(deleteKeys, redisKey)
		batchData[redisKey] = stringMap
	}

	for _, mrid := range normalizedMrids {
		if !foundKeys[mrid] {
			deleteKeys = append(deleteKeys, s.redisKeysForLookupValue(ctx, mrid)...)
		}
	}

	if len(deleteKeys) > 0 {
		if err := s.redisCli.Client.Del(ctx, deleteKeys...).Err(); err != nil {
			return fmt.Errorf("delete simple config redis records failed [table=%s, keys=%v]: %w", s.tableName, deleteKeys, err)
		}
	}
	if len(batchData) > 0 {
		if err := s.flushToRedis(ctx, batchData); err != nil {
			return fmt.Errorf("write simple config redis records failed [table=%s, count=%d]: %w", s.tableName, len(batchData), err)
		}
	}

	loggerFromContext(ctx).Infof("simple config records sync completed [table=%s, total=%d, synced=%d, deleted=%d]",
		s.tableName, len(normalizedMrids), len(batchData), len(normalizedMrids)-len(foundKeys))
	return nil
}

func (s *SimpleConfigWriter) loadAllFromDB(ctx context.Context) ([]map[string]interface{}, error) {
	// 查询所有数据
	var results []map[string]interface{}

	err := s.db.WithContext(ctx).Table(s.tableName).Find(&results).Error
	if err != nil {
		return nil, fmt.Errorf("查询表 %s 失败: %w", s.tableName, err)
	}

	return results, nil
}

func (s *SimpleConfigWriter) redisKeysForLookupValue(ctx context.Context, value string) []string {
	if len(s.keyFields) == 1 && s.keyFields[0] == s.primaryKey {
		return []string{fmt.Sprintf("%s:%s", s.tableName, value)}
	}

	keys, err := s.redisCli.Client.Keys(ctx, fmt.Sprintf("%s:*:%s", s.tableName, value)).Result()
	if err != nil {
		loggerFromContext(ctx).Warnf("query old simple config redis keys failed [table=%s, value=%s]: %v", s.tableName, value, err)
		return nil
	}
	return keys
}

// convertToMapSlice 将结构体切片转换为map切片
func (s *SimpleConfigWriter) convertToMapSlice(data interface{}) ([]map[string]interface{}, error) {
	// 使用反射获取数据
	val := reflect.ValueOf(data)
	if val.Kind() != reflect.Slice {
		return nil, fmt.Errorf("期望slice类型,得到 %v", val.Kind())
	}

	result := make([]map[string]interface{}, val.Len())

	for i := 0; i < val.Len(); i++ {
		item := val.Index(i)
		if item.Kind() == reflect.Ptr {
			item = item.Elem()
		}

		if item.Kind() != reflect.Struct {
			return nil, fmt.Errorf("期望struct类型,得到 %v", item.Kind())
		}

		// 转换struct为map
		mapItem := make(map[string]interface{})
		for j := 0; j < item.NumField(); j++ {
			field := item.Type().Field(j)
			value := item.Field(j)

			// 跳过未导出的字段
			if !value.CanInterface() {
				continue
			}

			// 使用gorm column tag或字段名
			columnName := field.Name
			if tag, ok := field.Tag.Lookup("gorm"); ok {
				// 简单解析gorm tag获取column名
				// 这里简化处理,实际可能需要更复杂的解析
				if tag != "" {
					columnName = field.Name // 简化处理
				}
			}

			mapItem[columnName] = value.Interface()
		}

		result[i] = mapItem
	}

	return result, nil
}

// SimpleConfigWriterFactory 简单配置表写入器工厂
type SimpleConfigWriterFactory struct {
	db       *gorm.DB
	redisCli *redis.Redis
}

// NewSimpleConfigWriterFactory 创建工厂
func NewSimpleConfigWriterFactory(db *gorm.DB, redisCli *redis.Redis) *SimpleConfigWriterFactory {
	return &SimpleConfigWriterFactory{
		db:       db,
		redisCli: redisCli,
	}
}

// CreateWriter 创建指定表的Writer
func (f *SimpleConfigWriterFactory) CreateWriter(tableName string, model interface{}, primaryKey string) TableWriter {
	return NewSimpleConfigWriter(f.db, f.redisCli, tableName, model, primaryKey)
}

// CreateWriterWithKeyFields creates a simple writer that uses multiple Redis key fields.
func (f *SimpleConfigWriterFactory) CreateWriterWithKeyFields(tableName string, model interface{}, primaryKey string, keyFields ...string) TableWriter {
	return NewSimpleConfigWriterWithKeyFields(f.db, f.redisCli, tableName, model, primaryKey, keyFields...)
}

// WriterRegistry Writer注册表
type WriterRegistry struct {
	writers map[string]TableWriter
}

// ConfigRecordSyncer syncs config records by primary key.
type ConfigRecordSyncer interface {
	SyncByMrid(ctx context.Context, mrid string) error
	SyncByMrids(ctx context.Context, mrids []string) error
}

// NewWriterRegistry creates a writer registry.
func NewWriterRegistry() *WriterRegistry {
	return &WriterRegistry{
		writers: make(map[string]TableWriter),
	}
}

// Register 注册Writer
func (r *WriterRegistry) Register(writer TableWriter) {
	r.writers[writer.TableName()] = writer
}

// GetWriter 获取指定表的Writer
func (r *WriterRegistry) GetWriter(tableName string) (TableWriter, bool) {
	writer, ok := r.writers[tableName]
	return writer, ok
}

// SyncRealTimeRecord syncs one config record and its related real-time record.
func (r *WriterRegistry) SyncRealTimeRecord(ctx context.Context, configTableName string, mrid string) error {
	return r.SyncRealTimeRecords(ctx, configTableName, []string{mrid})
}

// SyncRealTimeRecords syncs config records and related real-time records.
func (r *WriterRegistry) SyncRealTimeRecords(ctx context.Context, configTableName string, mrids []string) error {
	configTableName = normalizeTableName(configTableName)
	writer, ok := r.GetWriter(configTableName)
	if !ok {
		return fmt.Errorf("writer is not registered [table=%s]", configTableName)
	}

	syncer, ok := writer.(ConfigRecordSyncer)
	if !ok {
		return fmt.Errorf("writer is not a config record syncer [table=%s]", configTableName)
	}

	return syncer.SyncByMrids(ctx, mrids)
}

func normalizeTableName(tableName string) string {
	return strings.ReplaceAll(strings.TrimSpace(tableName), " ", "_")
}

// ListTables returns all registered table names.
func (r *WriterRegistry) ListTables() []string {
	tables := make([]string, 0, len(r.writers))
	for tableName := range r.writers {
		tables = append(tables, tableName)
	}
	return tables
}

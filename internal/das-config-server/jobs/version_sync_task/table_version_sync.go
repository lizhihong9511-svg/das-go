package version_sync_task

import (
	"context"
	"encoding/json"
	"fmt"
	"strconv"
	"strings"
	"sync"
	"time"

	"git.utapp.cn/das-go/internal/das-config-server/model/das-yfk-acq/tacqsystable"
	"git.utapp.cn/das-go/internal/das-config-server/service/redis_writer"
	"git.utapp.cn/das-go/internal/das-config-server/store"
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/log"
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/redis"
	goredis "github.com/redis/go-redis/v9"
	"go.uber.org/zap"
	"gorm.io/gorm"
)

// TableVersionSyncTask 表版本同步任务
// 步骤一: 轮询检查t_sys_table表,对比数据库版本与Redis版本
type TableVersionSyncTask struct {
	redisCli       *redis.Redis
	db             *gorm.DB
	tableName      string                       // Redis key前缀: t_sys_table:${表名}
	writerRegistry *redis_writer.WriterRegistry // Writer注册表
	loadVersions   func(context.Context) ([]tableVersionInfo, error)
	updateFlag     func(context.Context, string, int64) error
	logDisabled    bool
	logInterval    time.Duration
	logMu          sync.Mutex
	lastFailureLog map[string]time.Time
}

type tableVersionInfo struct {
	Name          string
	Version       int64
	PublishFlag   int64
	MemCreateFlag int64
}

// RedisVersion Redis中存储的版本信息结构
type RedisVersion struct {
	Version int64 `json:"version"`
}

// NewTableVersionSyncTask 创建表版本同步任务
func NewTableVersionSyncTask(store store.Factory, redisCli *redis.Redis, tableName string, db *gorm.DB) *TableVersionSyncTask {
	// 初始化Writer注册表
	writerRegistry := redis_writer.InitSimpleConfigWriters(db, redisCli)
	log.Infof("已注册 %d 个表的Writer", len(writerRegistry.ListTables()))

	return &TableVersionSyncTask{
		redisCli:       redisCli,
		db:             db,
		tableName:      tableName,
		writerRegistry: writerRegistry,
		loadVersions: func(ctx context.Context) ([]tableVersionInfo, error) {
			sysTables, err := store.SysTableRepository().ListAll(ctx)
			if err != nil {
				return nil, err
			}
			versions := make([]tableVersionInfo, 0, len(sysTables))
			for _, sysTable := range sysTables {
				versions = append(versions, tableVersionInfo{
					Name:          sysTable.Name,
					Version:       sysTable.Version,
					PublishFlag:   sysTable.PublishFlag,
					MemCreateFlag: sysTable.MemCreateFlag,
				})
			}
			return versions, nil
		},
		updateFlag: func(ctx context.Context, tableName string, flag int64) error {
			return store.SysTableRepository().UpdatePublishFlag(ctx, tableName, flag)
		},
		logInterval: time.Minute,
	}
}

// NewAcqTableVersionSyncTask creates a version sync task for the acq data source.
func NewAcqTableVersionSyncTask(redisCli *redis.Redis, tableName string, db *gorm.DB) *TableVersionSyncTask {
	writerRegistry := redis_writer.InitAcqConfigWriters(db, redisCli)
	log.Infof("ACQ writers registered [tables=%d]", len(writerRegistry.ListTables()))

	return &TableVersionSyncTask{
		redisCli:       redisCli,
		db:             db,
		tableName:      tableName,
		writerRegistry: writerRegistry,
		loadVersions: func(ctx context.Context) ([]tableVersionInfo, error) {
			var sysTables []*tacqsystable.TSysTable
			if err := db.WithContext(ctx).Find(&sysTables).Error; err != nil {
				return nil, err
			}

			versions := make([]tableVersionInfo, 0, len(sysTables))
			for _, sysTable := range sysTables {
				if sysTable == nil {
					continue
				}
				versions = append(versions, tableVersionInfo{
					Name:          sysTable.Name,
					Version:       dereferenceInt32(sysTable.Version),
					PublishFlag:   boolToInt64(sysTable.PublishFlag),
					MemCreateFlag: boolToInt64(sysTable.MemCreateFlag),
				})
			}
			return versions, nil
		},
		updateFlag: func(ctx context.Context, name string, flag int64) error {
			return db.WithContext(ctx).
				Model(&tacqsystable.TSysTable{}).
				Where("name = ?", name).
				Update("publish_flag", flag != 0).Error
		},
		logInterval: time.Minute,
	}
}

// SetLogEnabled configures runtime logging before the task is scheduled.
// Disabling logs does not disable synchronization or change the global logger.
func (t *TableVersionSyncTask) SetLogEnabled(enabled bool) {
	t.logDisabled = !enabled
}

// SetLogIntervalSeconds limits repeated failure logs for each table.
func (t *TableVersionSyncTask) SetLogIntervalSeconds(seconds int) {
	if seconds > 0 {
		t.logInterval = time.Duration(seconds) * time.Second
	}
}

// Run 执行同步任务
func (t *TableVersionSyncTask) Run() {
	t.run(context.Background())
}

func (t *TableVersionSyncTask) run(ctx context.Context) {
	baseCtx := ctx
	if t.logDisabled {
		baseCtx = redis_writer.WithLogger(baseCtx, log.NewLogger(zap.NewNop()))
	} else {
		baseCtx = redis_writer.WithLogger(baseCtx, log.WithName("redis-writer"))
	}
	logger := log.FromContext(baseCtx)

	// 1. 读取t_sys_table表的所有数据
	sysTables, err := t.loadVersions(baseCtx)
	if err != nil {
		logger.Errorf("读取t_sys_table表失败: %v", err)
		return
	}

	//log.Infof("共读取到 %d 张表的版本信息", len(sysTables))

	// 2. 遍历所有表的版本信息
	syncCount := 0
	for _, sysTable := range sysTables {
		ctx = t.contextForTable(baseCtx, sysTable.Name)
		logger = log.FromContext(ctx)
		// 2.1 判断mem_create_flag是否等于1,等于1表示需要生成内存库
		if sysTable.MemCreateFlag != 1 {
			continue
		}

		// 2.2 排除系统表t_sys_table本身,避免key冲突
		// t_sys_table表的数据写入Redis时会生成key: t_sys_table:{表名},与版本同步key冲突
		//if sysTable.Name == t.tableName {
		//	log.Debugf("跳过系统表 %s, 避免与版本同步key冲突", sysTable.Name)
		//	continue
		//}

		// 2.2 构建Redis key: t_sys_table:${表名}
		redisKey := fmt.Sprintf("%s:%s", t.tableName, sysTable.Name)

		// 2.3 读取Redis中的版本信息
		redisVersion, err := t.getRedisVersionHash(redisKey)
		if err != nil {
			logger.Errorf("读取Redis版本失败 [key=%s]: %v", redisKey, err)
			continue
		}

		// 2.4 如果Redis中不存在该key,则创建初始版本并触发全量同步
		if redisVersion == nil {
			logger.Infof("表 %s 在Redis中不存在,开始首次初始化", sysTable.Name)

			// 首次创建,先执行全量同步(不检查publish_flag)
			logger.Infof("表 %s 首次初始化,开始全量同步配置数据", sysTable.Name)
			err = t.fullSyncTable(ctx, sysTable.Name)
			if err != nil {
				logger.Errorf("全量同步表 %s 失败: %v", sysTable.Name, err)
				continue
			}

			// 全量同步成功后,才写入版本信息
			err = t.setRedisVersionHash(redisKey, sysTable.Version)
			if err != nil {
				logger.Errorf("写入Redis初始版本失败 [key=%s]: %v", redisKey, err)
				continue
			}

			// 2.5 更新数据库publish_flag为0
			err = t.updatePublishFlag(ctx, sysTable.Name, 0)
			if err != nil {
				logger.Errorf("更新publish_flag失败 [table=%s]: %v", sysTable.Name, err)
				continue
			}

			syncCount++
			t.clearFailureLog(sysTable.Name)
			logger.Infof("✓ 表 %s 首次初始化完成,已同步到Redis (version=%d)", sysTable.Name, sysTable.Version)
			continue
		}

		// 2.5 对比Redis版本和数据库版本
		if redisVersion.Version != sysTable.Version {
			// 版本不一致,检查publish_flag是否>0
			if sysTable.PublishFlag > 0 {
				logger.Infof("表 %s 版本不一致: DB=%d, Redis=%d, publish_flag=%d, 触发全量同步",
					sysTable.Name, sysTable.Version, redisVersion.Version, sysTable.PublishFlag)

				// 步骤二: 全量覆盖该张表的所有数据(具体逻辑后续实现)
				err = t.fullSyncTable(ctx, sysTable.Name)
				if err != nil {
					logger.Errorf("全量同步表 %s 失败: %v", sysTable.Name, err)
					continue
				}

				// 2.6 更新Redis版本为数据库版本
				err = t.setRedisVersionHash(redisKey, sysTable.Version)
				if err != nil {
					logger.Errorf("更新Redis版本失败 [key=%s]: %v", redisKey, err)
					continue
				}

				// 2.7 更新数据库publish_flag为0
				err = t.updatePublishFlag(ctx, sysTable.Name, 0)
				if err != nil {
					logger.Errorf("更新publish_flag失败 [table=%s]: %v", sysTable.Name, err)
					continue
				}

				syncCount++
				t.clearFailureLog(sysTable.Name)
				logger.Infof("✓ 表 %s 全量同步完成,已更新版本为 %d", sysTable.Name, sysTable.Version)
			} else {
				logger.Debugf("表 %s 版本不一致但未发布(DB=%d, Redis=%d, publish_flag=%d),跳过同步",
					sysTable.Name, sysTable.Version, redisVersion.Version, sysTable.PublishFlag)
			}
		}
	}

	if syncCount > 0 {
		logger.Infof("表版本同步任务执行完成,共同步 %d 张表", syncCount)
	}
}

// getRedisVersion 从Redis获取版本信息
func (t *TableVersionSyncTask) getRedisVersion(key string) (*RedisVersion, error) {
	ctx := context.Background()

	value, err := t.redisCli.Client.Get(ctx, key).Result()
	if err != nil {
		// 如果key不存在,返回nil而不是错误
		if err.Error() == "redis: nil" {
			return nil, nil
		}
		return nil, fmt.Errorf("读取Redis失败: %w", err)
	}

	// 解析JSON
	var version RedisVersion
	err = json.Unmarshal([]byte(value), &version)
	if err != nil {
		return nil, fmt.Errorf("解析版本信息失败: %w", err)
	}

	return &version, nil
}

// setRedisVersion 设置Redis版本信息
func (t *TableVersionSyncTask) setRedisVersion(key string, version int64) error {
	ctx := context.Background()

	versionData := RedisVersion{
		Version: version,
	}

	jsonData, err := json.Marshal(versionData)
	if err != nil {
		return fmt.Errorf("序列化版本信息失败: %w", err)
	}

	// 写入Redis,不设置过期时间
	err = t.redisCli.Client.Set(ctx, key, jsonData, 0).Err()
	if err != nil {
		return fmt.Errorf("写入Redis失败: %w", err)
	}

	return nil
}

func (t *TableVersionSyncTask) getRedisVersionHash(key string) (*RedisVersion, error) {
	ctx := context.Background()

	keyType, err := t.redisCli.Client.Type(ctx, key).Result()
	if err != nil {
		return nil, fmt.Errorf("读取Redis key类型失败: %w", err)
	}

	switch keyType {
	case "none":
		return nil, nil
	case "hash":
		data, err := t.redisCli.Client.HGetAll(ctx, key).Result()
		if err != nil {
			return nil, fmt.Errorf("读取Redis版本Hash失败: %w", err)
		}
		versionText := data["version"]
		if versionText == "" {
			return nil, nil
		}
		version, err := strconv.ParseInt(versionText, 10, 64)
		if err != nil {
			return nil, fmt.Errorf("解析Redis版本Hash失败 [version=%s]: %w", versionText, err)
		}
		return &RedisVersion{Version: version}, nil
	case "string":
		version, err := t.getLegacyStringVersion(ctx, key)
		if err != nil {
			return nil, err
		}
		if err := t.setRedisVersionHash(key, version.Version); err != nil {
			return nil, fmt.Errorf("迁移Redis版本String到Hash失败: %w", err)
		}
		return version, nil
	default:
		return nil, fmt.Errorf("Redis版本key类型不支持 [key=%s, type=%s]", key, keyType)
	}
}

func (t *TableVersionSyncTask) getLegacyStringVersion(ctx context.Context, key string) (*RedisVersion, error) {
	value, err := t.redisCli.Client.Get(ctx, key).Result()
	if err != nil {
		if err == goredis.Nil {
			return nil, nil
		}
		return nil, fmt.Errorf("读取Redis版本String失败: %w", err)
	}

	var version RedisVersion
	if err := json.Unmarshal([]byte(value), &version); err == nil {
		return &version, nil
	}

	parsed, err := strconv.ParseInt(value, 10, 64)
	if err != nil {
		return nil, fmt.Errorf("解析Redis版本String失败 [value=%s]: %w", value, err)
	}
	return &RedisVersion{Version: parsed}, nil
}

func (t *TableVersionSyncTask) setRedisVersionHash(key string, version int64) error {
	ctx := context.Background()

	keyType, err := t.redisCli.Client.Type(ctx, key).Result()
	if err != nil {
		return fmt.Errorf("读取Redis key类型失败: %w", err)
	}
	if keyType != "none" && keyType != "hash" {
		if err := t.redisCli.Client.Del(ctx, key).Err(); err != nil {
			return fmt.Errorf("删除旧Redis版本key失败 [key=%s, type=%s]: %w", key, keyType, err)
		}
	}

	fields := map[string]interface{}{
		"version": version,
		"name":    tableNameFromVersionKey(key),
	}
	if err := t.redisCli.Client.HSet(ctx, key, fields).Err(); err != nil {
		return fmt.Errorf("写入Redis版本Hash失败: %w", err)
	}

	return nil
}

func tableNameFromVersionKey(key string) string {
	idx := strings.LastIndex(key, ":")
	if idx == -1 || idx == len(key)-1 {
		return key
	}
	return key[idx+1:]
}

// updatePublishFlag 更新数据库publish_flag字段
func (t *TableVersionSyncTask) updatePublishFlag(ctx context.Context, tableName string, flag int64) error {
	err := t.updateFlag(ctx, tableName, flag)
	if err != nil {
		return fmt.Errorf("更新publish_flag失败: %w", err)
	}

	return nil
}

func dereferenceInt32(value *int32) int64 {
	if value == nil {
		return 0
	}
	return int64(*value)
}

func boolToInt64(value *bool) int64 {
	if value != nil && *value {
		return 1
	}
	return 0
}

// fullSyncTable 全量同步表数据(步骤二实现)
func (t *TableVersionSyncTask) fullSyncTable(ctx context.Context, tableName string) error {
	logger := log.FromContext(ctx)
	logger.Infof("========== 开始全量同步表: %s ==========", tableName)

	// 1. 从Writer注册表中获取对应的Writer
	writer, found := t.writerRegistry.GetWriter(tableName)
	if !found {
		return fmt.Errorf("表 %s 未注册Writer,暂不支持全量同步", tableName)
	}

	// 2. 调用Writer的OverWrite方法执行全量同步
	if err := writer.OverWrite(ctx); err != nil {
		return fmt.Errorf("执行全量同步失败 [table=%s]: %w", tableName, err)
	}

	// 3. 检查二级索引(可选)
	if writer.CheckSecondIndex(ctx) {
		logger.Infof("表 %s 二级索引检查通过", tableName)
	}

	logger.Infof("========== 表 %s 全量同步完成 ==========", tableName)
	return nil
}

func (t *TableVersionSyncTask) contextForTable(ctx context.Context, tableName string) context.Context {
	if t.logDisabled || !t.shouldLogFailure(tableName) {
		return redis_writer.WithLogger(ctx, log.NewLogger(zap.NewNop()))
	}
	return ctx
}

func (t *TableVersionSyncTask) shouldLogFailure(tableName string) bool {
	t.logMu.Lock()
	defer t.logMu.Unlock()
	if t.lastFailureLog == nil {
		t.lastFailureLog = make(map[string]time.Time)
	}
	now := time.Now()
	last, ok := t.lastFailureLog[tableName]
	if ok && now.Sub(last) < t.logInterval {
		return false
	}
	t.lastFailureLog[tableName] = now
	return true
}

func (t *TableVersionSyncTask) clearFailureLog(tableName string) {
	t.logMu.Lock()
	delete(t.lastFailureLog, tableName)
	t.logMu.Unlock()
}

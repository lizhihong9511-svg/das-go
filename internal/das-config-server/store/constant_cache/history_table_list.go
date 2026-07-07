package constant_cache

import (
	"context"
	"sync"
	"time"

	"git.utapp.cn/das-go/internal/pkg/datasource"
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/log"
)

// historyTableCache 历史数据表缓存（单例）
// ⚠️ 已废弃：项目已从分表架构改为按季度分库架构（每个季度一个独立DB文件）
// 此缓存原本用于缓存 record_* 分表列表，现在已不再使用
// 保留此文件仅为避免编译错误，初始化时会直接返回
type historyTableCache struct {
	tables     []string
	mu         sync.RWMutex
	lastReload time.Time
}

const (
	// 默认刷新周期：30天
	defaultReloadDays = 30
)

var (
	historyTableCacheInstance *historyTableCache
	historyTableCacheOnce     sync.Once
)

// GetHistoryTableCache 获取历史数据表缓存单例
func GetHistoryTableCache() *historyTableCache {
	return historyTableCacheInstance
}

// InitHistoryTableCache 初始化历史数据表缓存（应用启动时调用一次）
// ⚠️ 已废弃：分表架构已改为分库架构，此缓存不再使用
func InitHistoryTableCache() {
	// 分表架构已改为分库架构，直接返回，不执行任何初始化
	// 历史数据查询已改为使用 datasource.GetQuarterlyDBManager() 按季度获取DB
	return

	// 以下为原初始化逻辑（已废弃，不再执行）
	historyTableCacheOnce.Do(func() {
		historyTableCacheInstance = &historyTableCache{
			tables: make([]string, 0),
		}

		// 启动定时刷新
		go historyTableCacheInstance.startAutoReload()
	})
}

// GetTables 获取历史数据表列表
func (h *historyTableCache) GetTables() []string {
	if h == nil {
		return []string{}
	}

	h.mu.RLock()
	defer h.mu.RUnlock()

	return h.tables
}

// Reload 重新加载缓存
func (h *historyTableCache) Reload(ctx context.Context) error {
	if h == nil {
		return nil
	}

	// 从数据库查询历史表名列表
	data, err := h.loadTablesFromDB(ctx)
	if err != nil {
		log.Errorf("重新加载历史数据表缓存失败: %v", err)
		return err
	}

	h.mu.Lock()
	h.tables = data
	h.lastReload = time.Now()
	h.mu.Unlock()

	log.Infof("历史数据表缓存刷新成功，共 %d 个表", len(data))
	return nil
}

// loadTablesFromDB 从数据库加载表列表
func (h *historyTableCache) loadTablesFromDB(ctx context.Context) ([]string, error) {
	// 获取数据库实例
	db, err := datasource.GetDataSourceManager().GetInstance("history")
	if err != nil {
		return nil, err
	}

	// 获取底层 sql.DB 以检测数据库类型
	sqlDB, err := db.DB()
	if err != nil {
		return nil, err
	}

	var tableNames []string

	// 先尝试使用 SQLite 的 sqlite_master 表查询
	err = db.WithContext(ctx).
		Raw("SELECT name FROM sqlite_master WHERE type='table' AND name LIKE ?", "record_%").
		Pluck("name", &tableNames).Error

	if err != nil {
		// SQLite 查询失败，说明可能是达梦/Oracle 数据库，尝试使用 USER_TABLES
		log.Debugf("sqlite_master 查询失败，尝试使用 USER_TABLES: %v", err)
		err = db.WithContext(ctx).
			Raw("SELECT TABLE_NAME FROM USER_TABLES WHERE TABLE_NAME LIKE 'record_%' ORDER BY TABLE_NAME").
			Pluck("TABLE_NAME", &tableNames).Error

		if err != nil {
			return nil, err
		}
	} else {
		log.Debug("使用 SQLite 元数据查询历史表")
	}

	// 检查数据库连接是否正常
	if err := sqlDB.PingContext(ctx); err != nil {
		log.Warnf("数据库连接检查失败: %v", err)
	}

	return tableNames, nil
}

// startAutoReload 启动定时刷新
func (h *historyTableCache) startAutoReload() {
	ctx := context.Background()

	// 立即执行一次
	if err := h.Reload(ctx); err != nil {
		log.Errorf("初始化历史数据表缓存失败: %v", err)
	}

	// 定时刷新（30天）
	ticker := time.NewTicker(defaultReloadDays * 24 * time.Hour)
	defer ticker.Stop()

	for range ticker.C {
		if err := h.Reload(ctx); err != nil {
			log.Errorf("定时刷新历史数据表缓存失败: %v", err)
		}
	}
}

// GetLastReloadTime 获取最后刷新时间
func (h *historyTableCache) GetLastReloadTime() time.Time {
	if h == nil {
		return time.Time{}
	}

	h.mu.RLock()
	defer h.mu.RUnlock()

	return h.lastReload
}

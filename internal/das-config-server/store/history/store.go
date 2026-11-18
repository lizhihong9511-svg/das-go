package history_store

import (
	"context"
	"fmt"
	"sync"
	"time"

	"git.utapp.cn/das-go/internal/das-config-server/options"
	"git.utapp.cn/das-go/internal/pkg/datasource"
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/log"
)

// Record is the database-independent history record shape.
type Record struct {
	RecordID   int64    `gorm:"column:record_id"`
	No         string   `gorm:"column:NO"`
	Station    string   `gorm:"column:station"`
	Prop       string   `gorm:"column:prop"`
	ReportTime int64    `gorm:"column:report_time"`
	Value      *float64 `gorm:"column:value"`
}

type Store interface {
	InsertBatch(ctx context.Context, records []Record, batchSize int) error
	QueryRecords(ctx context.Context, mrids []string, startTime, endTime int64) ([]Record, error)
	QueryDistinctNos(ctx context.Context, startTime, endTime int64, prop string) ([]string, error)
	EnsurePartitions(ctx context.Context, start, end time.Time) error
	Maintain(ctx context.Context, now time.Time) error
	Close(ctx context.Context) error
}

var defaultStore struct {
	sync.RWMutex
	store Store
}

func SetDefault(store Store) {
	defaultStore.Lock()
	defaultStore.store = store
	defaultStore.Unlock()
}

func Default() Store {
	defaultStore.RLock()
	defer defaultStore.RUnlock()
	return defaultStore.store
}

func CloseDefault(ctx context.Context) error {
	defaultStore.Lock()
	store := defaultStore.store
	defaultStore.store = nil
	defaultStore.Unlock()
	if store == nil {
		return nil
	}
	return store.Close(ctx)
}

func NewFromConfig(cfg *options.HistoryStorageConfig) (Store, error) {
	if cfg == nil {
		cfg = &options.HistoryStorageConfig{}
	}
	cfg.FillDefaults()
	if err := cfg.Retention.Validate(); err != nil {
		return nil, err
	}
	log.Infof("历史保留策略: datasource=%s, enabled=%t, months=%d (整分区清理，配置重启生效)",
		cfg.DatasourceName, cfg.Retention.Enabled, cfg.Retention.KeepMonths())

	dsCfg, err := datasource.GetDataSourceManager().GetOptions(cfg.DatasourceName)
	if err != nil {
		return nil, err
	}

	switch string(dsCfg.DatabaseType) {
	case "sqlite":
		return NewSQLiteStore(dsCfg, cfg.SQLite, cfg.Retention)
	case "mysql", "":
		db, err := datasource.GetDataSourceManager().GetInstance(cfg.DatasourceName)
		if err != nil {
			return nil, err
		}
		store, err := NewMySQLStore(db, dsCfg.Database, cfg.MySQL, cfg.Retention)
		if err != nil {
			return nil, err
		}
		ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
		defer cancel()
		if err := store.EnsurePartitions(ctx, time.Now(), time.Now()); err != nil {
			return nil, fmt.Errorf("确保当前MySQL历史分表失败: %w", err)
		}
		return store, nil
	case "dm8", "dm":
		db, err := datasource.GetDataSourceManager().GetInstance(cfg.DatasourceName)
		if err != nil {
			return nil, err
		}
		store, err := NewDMStore(db, dsCfg.Database, cfg.DM, cfg.Retention)
		if err != nil {
			return nil, err
		}
		ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
		defer cancel()
		store.(*dmStore).logCaseSensitivity(ctx)
		if err := store.EnsurePartitions(ctx, time.Now(), time.Now()); err != nil {
			return nil, fmt.Errorf("确保当前DM历史分表失败: %w", err)
		}
		return store, nil
	default:
		return nil, fmt.Errorf("history datasource %s 使用不支持的数据库类型 %q", cfg.DatasourceName, dsCfg.DatabaseType)
	}
}

func EnsureDefaultPartitions(ctx context.Context, start, end time.Time) error {
	store := Default()
	if store == nil {
		return fmt.Errorf("history store 未初始化")
	}
	if err := store.EnsurePartitions(ctx, start, end); err != nil {
		log.Errorf("确保历史分区失败: %v", err)
		return err
	}
	return nil
}

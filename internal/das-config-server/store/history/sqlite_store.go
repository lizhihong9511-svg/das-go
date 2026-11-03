package history_store

import (
	"context"
	"errors"
	"fmt"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"sync"
	"time"

	"git.utapp.cn/das-go/internal/das-config-server/options"
	genericoptions "git.utapp.cn/das-go/internal/pkg/options"
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/gormloggerx"
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/log"
	"github.com/glebarez/sqlite"
	"golang.org/x/sync/errgroup"
	"gorm.io/gorm"
)

type sqliteStore struct {
	// lifecycle covers the full duration of DB use, not just cache lookup.
	lifecycle   sync.RWMutex
	closed      bool
	maintainMu  sync.Mutex
	retention   retentionPolicy
	dir         string
	prefix      string
	pastYears   int
	futureYears int
	maxIdle     int
	maxOpen     int
	lifetime    time.Duration
	logLevel    int

	mu      sync.RWMutex
	openMu  sync.Mutex
	dbs     map[string]*gorm.DB
	writeMu sync.Mutex
}

func NewSQLiteStore(ds *genericoptions.MySQLOptions, cfg options.SQLiteHistoryStorageConfig, retention ...options.HistoryRetentionConfig) (Store, error) {
	if ds == nil {
		return nil, fmt.Errorf("SQLite history datasource为空")
	}
	var retentionCfg options.HistoryRetentionConfig
	if len(retention) > 0 {
		retentionCfg = retention[0]
	}
	policy, err := newRetentionPolicy(retentionCfg)
	if err != nil {
		return nil, err
	}
	s := &sqliteStore{
		retention:   policy,
		dir:         ds.Database,
		prefix:      cfg.DatabasePrefix,
		pastYears:   cfg.PastYears,
		futureYears: cfg.FutureYears,
		maxIdle:     ds.MaxIdleConnections,
		maxOpen:     ds.MaxOpenConnections,
		lifetime:    ds.MaxConnectionLifeTime,
		logLevel:    ds.LogLevel,
		dbs:         make(map[string]*gorm.DB),
	}
	if s.prefix == "" {
		s.prefix = "data_server"
	}
	if s.retention.enabled && (filepath.Base(s.prefix) != s.prefix || regexp.MustCompile(`[/\\]`).MatchString(s.prefix)) {
		return nil, fmt.Errorf("SQLite历史库前缀不能包含路径: %q", s.prefix)
	}
	if s.pastYears <= 0 {
		s.pastYears = 1
	}
	if s.futureYears <= 0 {
		s.futureYears = 1
	}
	if err := os.MkdirAll(s.dir, 0755); err != nil {
		return nil, fmt.Errorf("创建SQLite历史目录失败: %w", err)
	}
	if err := s.preloadAndPrecreate(); err != nil {
		_ = s.Close(context.Background())
		return nil, err
	}
	return s, nil
}

func (s *sqliteStore) preloadAndPrecreate() error {
	now := time.Now()
	start := time.Date(now.Year()-s.pastYears, 1, 1, 0, 0, 0, 0, now.Location())
	for q := quarterStart(start); !q.After(now); q = addQuarter(q) {
		path := s.dbPath(q)
		if _, err := os.Stat(path); err == nil {
			if _, err := s.openDB(q, false); err != nil {
				return err
			}
		} else if !os.IsNotExist(err) {
			return err
		}
	}
	end := time.Date(now.Year()+s.futureYears, 12, 31, 23, 59, 59, 0, now.Location())
	for q := quarterStart(now); !q.After(end); q = addQuarter(q) {
		if _, err := s.openDB(q, true); err != nil {
			return err
		}
	}
	return nil
}

func (s *sqliteStore) dbKey(t time.Time) string {
	return fmt.Sprintf("%dQ%d", t.Year(), (int(t.Month())-1)/3+1)
}

func (s *sqliteStore) dbPath(t time.Time) string {
	return filepath.Join(s.dir, fmt.Sprintf("%s%s.db", s.prefix, s.dbKey(t)))
}

func sqliteDSN(path string) string {
	params := url.Values{}
	params.Add("_pragma", "journal_mode(WAL)")
	params.Add("_pragma", "busy_timeout(10000)")
	params.Add("_pragma", "journal_size_limit(67108864)")
	params.Add("_pragma", "wal_autocheckpoint(1000)")
	return path + "?" + params.Encode()
}

func (s *sqliteStore) openDB(t time.Time, create bool) (*gorm.DB, error) {
	key := s.dbKey(t)
	s.mu.RLock()
	db := s.dbs[key]
	s.mu.RUnlock()
	if db != nil {
		return db, nil
	}

	// SQLite PRAGMA initialization changes connection state. Serialize cold opens
	// so concurrent queries cannot initialize the same quarterly file at once.
	s.openMu.Lock()
	defer s.openMu.Unlock()

	s.mu.RLock()
	db = s.dbs[key]
	s.mu.RUnlock()
	if db != nil {
		return db, nil
	}

	path := s.dbPath(t)
	if !create {
		if _, err := os.Stat(path); err != nil {
			if os.IsNotExist(err) {
				return nil, nil
			}
			return nil, err
		}
	}
	db, err := gorm.Open(sqlite.Open(sqliteDSN(path)), &gorm.Config{
		SkipDefaultTransaction: true,
		Logger:                 gormloggerx.New(s.logLevel),
	})
	if err != nil {
		return nil, fmt.Errorf("打开SQLite季度库%s失败: %w", path, err)
	}
	if sqlDB, err := db.DB(); err == nil {
		if s.maxIdle > 0 {
			sqlDB.SetMaxIdleConns(s.maxIdle)
		}
		if s.maxOpen > 0 {
			sqlDB.SetMaxOpenConns(s.maxOpen)
		}
		if s.lifetime > 0 {
			sqlDB.SetConnMaxLifetime(s.lifetime)
		}
	}
	if create {
		if err := ensureSQLiteRecordTable(db); err != nil {
			if sqlDB, closeErr := db.DB(); closeErr == nil {
				_ = sqlDB.Close()
			}
			return nil, err
		}
	} else if !db.Migrator().HasTable("record") {
		if sqlDB, closeErr := db.DB(); closeErr == nil {
			_ = sqlDB.Close()
		}
		return nil, nil
	}
	s.mu.Lock()
	if existing := s.dbs[key]; existing != nil {
		s.mu.Unlock()
		if sqlDB, closeErr := db.DB(); closeErr == nil {
			_ = sqlDB.Close()
		}
		return existing, nil
	}
	s.dbs[key] = db
	s.mu.Unlock()
	return db, nil
}

func ensureSQLiteRecordTable(db *gorm.DB) error {
	return db.Exec(`CREATE TABLE IF NOT EXISTS "record" (
        "record_id" INTEGER NOT NULL,
        "NO" TEXT NOT NULL,
        "station" TEXT,
        "prop" TEXT,
        "report_time" INTEGER NOT NULL,
        "value" REAL,
        PRIMARY KEY ("NO", "report_time")
    )`).Error
}

// These helpers require lifecycle to be held by the caller (except construction).
func (s *sqliteStore) dbForRead(t time.Time) (*gorm.DB, bool, error) {
	db, err := s.openDB(t, false)
	return db, db != nil, err
}

func (s *sqliteStore) dbForWrite(t time.Time) (*gorm.DB, error) {
	db, err := s.openDB(t, true)
	return db, err
}

func (s *sqliteStore) InsertBatch(ctx context.Context, records []Record, batchSize int) error {
	s.lifecycle.RLock()
	defer s.lifecycle.RUnlock()
	if s.closed {
		return ErrStoreClosed
	}
	cutoff := s.retention.cutoff(time.Now())
	// Validate the whole batch before writing any partition.
	for _, record := range records {
		if s.retention.enabled && !addQuarter(quarterStart(time.UnixMilli(record.ReportTime).In(time.Local))).After(cutoff) {
			return fmt.Errorf("%w: %s", ErrExpiredPartition, s.dbKey(time.UnixMilli(record.ReportTime).In(time.Local)))
		}
	}
	if len(records) == 0 {
		return nil
	}
	if batchSize <= 0 {
		batchSize = 300
	}
	grouped := make(map[string][]Record)
	for _, record := range records {
		t := time.UnixMilli(record.ReportTime).In(time.Local)
		grouped[s.dbKey(t)] = append(grouped[s.dbKey(t)], record)
	}
	keys := make([]string, 0, len(grouped))
	for key := range grouped {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	s.writeMu.Lock()
	defer s.writeMu.Unlock()
	for _, key := range keys {
		var year, quarter int
		if _, err := fmt.Sscanf(key, "%dQ%d", &year, &quarter); err != nil {
			return err
		}
		db, err := s.dbForWrite(time.Date(year, time.Month((quarter-1)*3+1), 1, 0, 0, 0, 0, time.Local))
		if err != nil {
			return err
		}
		if err := db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
			return tx.Session(&gorm.Session{SkipHooks: true, PrepareStmt: true}).Table("record").CreateInBatches(grouped[key], batchSize).Error
		}); err != nil {
			return fmt.Errorf("写入SQLite季度%s失败: %w", key, err)
		}
	}
	return nil
}

func (s *sqliteStore) QueryRecords(ctx context.Context, mrids []string, startTime, endTime int64) ([]Record, error) {
	s.lifecycle.RLock()
	defer s.lifecycle.RUnlock()
	if s.closed {
		return nil, ErrStoreClosed
	}
	var result []Record
	var resultMu sync.Mutex
	start, end := time.UnixMilli(startTime).In(time.Local), time.UnixMilli(endTime).In(time.Local)
	group, queryCtx := errgroup.WithContext(ctx)
	group.SetLimit(4)
	for q := quarterStart(start); !q.After(end); q = addQuarter(q) {
		quarter := q
		group.Go(func() error {
			db, exists, err := s.dbForRead(quarter)
			if err != nil || !exists {
				return err
			}
			query := db.WithContext(queryCtx).Table("record").Select("\"NO\"", "station", "prop", "value", "report_time", "record_id").Where("report_time BETWEEN ? AND ?", startTime, endTime)
			if len(mrids) > 0 {
				query = query.Where("\"NO\" IN ?", mrids)
			}
			var rows []Record
			if err := query.Find(&rows).Error; err != nil {
				return err
			}
			resultMu.Lock()
			result = append(result, rows...)
			resultMu.Unlock()
			return nil
		})
	}
	if err := group.Wait(); err != nil {
		return nil, err
	}
	sort.Slice(result, func(i, j int) bool {
		if result[i].ReportTime == result[j].ReportTime {
			return result[i].No < result[j].No
		}
		return result[i].ReportTime < result[j].ReportTime
	})
	return result, nil
}

func (s *sqliteStore) QueryDistinctNos(ctx context.Context, startTime, endTime int64, prop string) ([]string, error) {
	s.lifecycle.RLock()
	defer s.lifecycle.RUnlock()
	if s.closed {
		return nil, ErrStoreClosed
	}
	seen := make(map[string]struct{})
	var seenMu sync.Mutex
	start, end := time.UnixMilli(startTime).In(time.Local), time.UnixMilli(endTime).In(time.Local)
	group, queryCtx := errgroup.WithContext(ctx)
	group.SetLimit(4)
	for q := quarterStart(start); !q.After(end); q = addQuarter(q) {
		quarter := q
		group.Go(func() error {
			db, exists, err := s.dbForRead(quarter)
			if err != nil || !exists {
				return err
			}
			query := db.WithContext(queryCtx).Table("record").Select("\"NO\"").Where("report_time BETWEEN ? AND ?", startTime, endTime)
			if prop != "" {
				query = query.Where("prop = ?", prop)
			}
			var nos []string
			if err := query.Group("NO").Pluck("NO", &nos).Error; err != nil {
				return err
			}
			seenMu.Lock()
			for _, no := range nos {
				seen[no] = struct{}{}
			}
			seenMu.Unlock()
			return nil
		})
	}
	if err := group.Wait(); err != nil {
		return nil, err
	}
	result := make([]string, 0, len(seen))
	for no := range seen {
		result = append(result, no)
	}
	sort.Strings(result)
	return result, nil
}

func (s *sqliteStore) EnsurePartitions(ctx context.Context, start, end time.Time) error {
	s.lifecycle.RLock()
	defer s.lifecycle.RUnlock()
	if s.closed {
		return ErrStoreClosed
	}
	if end.Before(start) {
		return nil
	}
	if s.retention.enabled && !addQuarter(quarterStart(start)).After(s.retention.cutoff(time.Now())) {
		return fmt.Errorf("%w: %s", ErrExpiredPartition, s.dbKey(start))
	}
	for q := quarterStart(start); !q.After(end); q = addQuarter(q) {
		if err := ctx.Err(); err != nil {
			return err
		}
		if _, err := s.dbForWrite(q); err != nil {
			return err
		}
	}
	return nil
}

func (s *sqliteStore) Maintain(ctx context.Context, now time.Time) error {
	if !s.maintainMu.TryLock() {
		return nil
	}
	defer s.maintainMu.Unlock()
	end := time.Date(now.Year()+s.futureYears, 12, 31, 23, 59, 59, 0, now.Location())
	if err := s.EnsurePartitions(ctx, now, end); err != nil {
		return err
	}
	if !s.retention.enabled {
		return nil
	}
	return s.prune(ctx, s.retention.cutoff(now))
}

func (s *sqliteStore) Close(ctx context.Context) error {
	s.lifecycle.Lock()
	defer s.lifecycle.Unlock()
	if s.closed {
		return nil
	}
	s.closed = true
	s.mu.Lock()
	defer s.mu.Unlock()
	var errs []error
	for key, db := range s.dbs {
		if sqlDB, err := db.DB(); err == nil {
			if err := sqlDB.Close(); err != nil {
				errs = append(errs, err)
			}
		} else {
			errs = append(errs, err)
		}
		delete(s.dbs, key)
	}
	return errors.Join(errs...)
}

// prune scans disk rather than the connection cache: old quarters outside
// past-years are intentionally not preloaded. Orphan sidecars are retried too.
func (s *sqliteStore) prune(ctx context.Context, cutoff time.Time) error {
	entries, err := os.ReadDir(s.dir)
	if err != nil {
		return err
	}
	pattern := regexp.MustCompile(`^` + regexp.QuoteMeta(s.prefix) + `([0-9]{4}Q[1-4])\.db(?:-(?:wal|shm))?$`)
	candidates := make(map[string]time.Time)
	for _, entry := range entries {
		match := pattern.FindStringSubmatch(entry.Name())
		if match == nil || entry.Type()&os.ModeSymlink != 0 || entry.IsDir() {
			continue
		}
		var year, quarter int
		if _, err := fmt.Sscanf(match[1], "%dQ%d", &year, &quarter); err != nil || year < 1 {
			continue
		}
		start := time.Date(year, time.Month((quarter-1)*3+1), 1, 0, 0, 0, 0, cutoff.Location())
		if !addQuarter(start).After(cutoff) {
			candidates[match[1]] = start
		}
	}
	keys := make([]string, 0, len(candidates))
	for key := range candidates {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	var errs []error
	deleted := 0
	for _, key := range keys {
		if err := ctx.Err(); err != nil {
			errs = append(errs, err)
			break
		}
		if err := s.removeQuarter(ctx, candidates[key]); err != nil {
			log.Errorf("清理SQLite历史季度失败: quarter=%s, error=%v", key, err)
			errs = append(errs, err)
		} else {
			deleted++
			log.Infof("已清理SQLite历史季度: quarter=%s", key)
		}
	}
	log.Infof("SQLite历史清理完成: cutoff=%s, candidates=%d, deleted=%d, errors=%d", cutoff.Format(time.RFC3339), len(keys), deleted, len(errs))
	return errors.Join(errs...)
}

func (s *sqliteStore) removeQuarter(ctx context.Context, start time.Time) error {
	s.lifecycle.Lock()
	defer s.lifecycle.Unlock()
	if s.closed {
		return ErrStoreClosed
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	path := s.dbPath(start)
	// Check all owned paths before deleting anything; never follow symlinks.
	for _, suffix := range []string{"", "-wal", "-shm"} {
		info, err := os.Lstat(path + suffix)
		if os.IsNotExist(err) {
			continue
		}
		if err != nil {
			return err
		}
		if !info.Mode().IsRegular() {
			return fmt.Errorf("拒绝删除非普通历史文件: %s", path+suffix)
		}
	}
	key := s.dbKey(start)
	s.mu.Lock()
	db := s.dbs[key]
	delete(s.dbs, key)
	s.mu.Unlock()
	if db != nil {
		sqlDB, err := db.DB()
		if err != nil {
			return err
		}
		if err := sqlDB.Close(); err != nil {
			return fmt.Errorf("关闭历史季度库失败: %w", err)
		}
	}
	// Remove the main file first. If that fails, keep recovery files intact.
	for _, suffix := range []string{"", "-wal", "-shm"} {
		if err := os.Remove(path + suffix); err != nil && !os.IsNotExist(err) {
			return fmt.Errorf("删除历史文件%s失败: %w", path+suffix, err)
		}
	}
	return nil
}

func quarterStart(t time.Time) time.Time {
	return time.Date(t.Year(), time.Month(((int(t.Month())-1)/3)*3+1), 1, 0, 0, 0, 0, t.Location())
}

func addQuarter(t time.Time) time.Time { return t.AddDate(0, 3, 0) }

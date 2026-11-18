package history_store

import (
	"context"
	"errors"
	"fmt"
	"sort"
	"strings"
	"sync"
	"time"

	"git.utapp.cn/das-go/internal/das-config-server/options"
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/log"
	"golang.org/x/sync/errgroup"
	"gorm.io/gorm"
)

// mysqlStore keeps the existing record_YYYYMMDD tables in one MySQL database.
// The lifecycle lock excludes DROP TABLE from active queries and writes.
type mysqlStore struct {
	db          *gorm.DB
	database    string
	prefix      string
	startDate   time.Time
	interval    int
	precreate   int
	retention   retentionPolicy
	lifecycle   sync.RWMutex
	maintenance sync.Mutex
	closed      bool
	mu          sync.RWMutex
	exists      map[string]bool
	createLocks map[string]*sync.Mutex
}

func NewMySQLStore(db *gorm.DB, database string, cfg options.MySQLHistoryStorageConfig, retention ...options.HistoryRetentionConfig) (Store, error) {
	if db == nil {
		return nil, fmt.Errorf("MySQL history db为空")
	}
	if !identifierPattern.MatchString(database) || len(database) > 64 {
		return nil, fmt.Errorf("非法MySQL database: %q", database)
	}
	cfg.FillDefaults()
	if !identifierPattern.MatchString(cfg.TablePrefix) || len(cfg.TablePrefix)+8 > 64 {
		return nil, fmt.Errorf("非法MySQL历史表前缀: %q", cfg.TablePrefix)
	}
	start, err := cfg.Start()
	if err != nil || start.Year() < 1 {
		return nil, fmt.Errorf("非法MySQL分片起始日期: %q", cfg.StartDate)
	}
	var retentionCfg options.HistoryRetentionConfig
	if len(retention) > 0 {
		retentionCfg = retention[0]
	}
	policy, err := newRetentionPolicy(retentionCfg)
	if err != nil {
		return nil, err
	}
	return &mysqlStore{
		db: db, database: database, prefix: cfg.TablePrefix, startDate: start,
		interval: cfg.IntervalDays, precreate: cfg.PrecreateDays, retention: policy,
		exists: make(map[string]bool), createLocks: make(map[string]*sync.Mutex),
	}, nil
}

func (s *mysqlStore) partitionStart(t time.Time) time.Time {
	// Count calendar days in UTC so a daylight-saving transition cannot move a
	// local date into the preceding partition.
	t = t.In(s.startDate.Location())
	day := time.Date(t.Year(), t.Month(), t.Day(), 0, 0, 0, 0, time.UTC)
	base := time.Date(s.startDate.Year(), s.startDate.Month(), s.startDate.Day(), 0, 0, 0, 0, time.UTC)
	days := int(day.Sub(base).Hours() / 24)
	return s.startDate.AddDate(0, 0, floorDiv(days, s.interval)*s.interval)
}

func (s *mysqlStore) tableName(t time.Time) string {
	return s.prefix + s.partitionStart(t).Format("20060102")
}

func (s *mysqlStore) qualifiedTable(table string) string {
	return "`" + s.database + "`.`" + table + "`"
}

func (s *mysqlStore) lookupTable(ctx context.Context, table string) (bool, error) {
	var name string
	err := s.db.WithContext(ctx).Raw(
		"SELECT TABLE_NAME FROM INFORMATION_SCHEMA.TABLES WHERE TABLE_SCHEMA = ? AND TABLE_NAME = ? AND TABLE_TYPE = 'BASE TABLE'",
		s.database, table).Scan(&name).Error
	return name == table, err
}

func (s *mysqlStore) tableExists(ctx context.Context, table string) (bool, error) {
	s.mu.RLock()
	known := s.exists[table]
	s.mu.RUnlock()
	if known {
		return true, nil
	}
	exists, err := s.lookupTable(ctx, table)
	if err == nil && exists {
		s.mu.Lock()
		s.exists[table] = true
		s.mu.Unlock()
	}
	return exists, err
}

func buildMySQLCreateTableSQL(database, table string) (string, error) {
	if !identifierPattern.MatchString(database) || len(database) > 64 ||
		!identifierPattern.MatchString(table) || len(table) > 64 {
		return "", fmt.Errorf("非法MySQL database或表名: %q.%q", database, table)
	}
	return fmt.Sprintf("CREATE TABLE IF NOT EXISTS `%s`.`%s` (\n"+
		"  `record_id` BIGINT NOT NULL,\n"+
		"  `NO` VARCHAR(64) NOT NULL,\n"+
		"  `station` VARCHAR(64),\n"+
		"  `prop` VARCHAR(64),\n"+
		"  `report_time` BIGINT NOT NULL,\n"+
		"  `value` DOUBLE,\n"+
		"  PRIMARY KEY (`NO`, `report_time`),\n"+
		"  KEY `idx_report_time` (`report_time`)\n"+
		") ENGINE=InnoDB DEFAULT CHARSET=utf8mb4", database, table), nil
}

func (s *mysqlStore) ensureTable(ctx context.Context, table string) error {
	createSQL, err := buildMySQLCreateTableSQL(s.database, table)
	if err != nil {
		return err
	}
	if exists, err := s.tableExists(ctx, table); err != nil {
		return err
	} else if exists {
		return nil
	}
	s.mu.Lock()
	lock := s.createLocks[table]
	if lock == nil {
		lock = &sync.Mutex{}
		s.createLocks[table] = lock
	}
	s.mu.Unlock()
	lock.Lock()
	defer lock.Unlock()
	if exists, err := s.tableExists(ctx, table); err != nil {
		return err
	} else if exists {
		return nil
	}
	// IF NOT EXISTS also handles two service instances creating the same table.
	if err := s.db.WithContext(ctx).Exec(createSQL).Error; err != nil {
		return fmt.Errorf("创建MySQL历史表%s失败: %w", table, err)
	}
	s.mu.Lock()
	s.exists[table] = true
	s.mu.Unlock()
	log.Infof("创建MySQL历史表: %s.%s", s.database, table)
	return nil
}

func (s *mysqlStore) InsertBatch(ctx context.Context, records []Record, batchSize int) error {
	s.lifecycle.RLock()
	defer s.lifecycle.RUnlock()
	if s.closed {
		return ErrStoreClosed
	}
	if len(records) == 0 {
		return nil
	}
	if batchSize <= 0 {
		batchSize = 300
	}
	grouped := make(map[string][]Record)
	cutoff := s.retention.cutoff(time.Now().In(s.startDate.Location()))
	for _, record := range records {
		recordTime := time.UnixMilli(record.ReportTime).In(s.startDate.Location())
		if s.partitionExpired(recordTime, cutoff) {
			return fmt.Errorf("%w: MySQL历史分表%s", ErrExpiredPartition, s.tableName(recordTime))
		}
		table := s.tableName(recordTime)
		grouped[table] = append(grouped[table], record)
	}
	keys := make([]string, 0, len(grouped))
	for table := range grouped {
		keys = append(keys, table)
	}
	sort.Strings(keys)
	for _, table := range keys {
		if err := s.ensureTable(ctx, table); err != nil {
			return err
		}
		if err := s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
			return tx.Session(&gorm.Session{SkipHooks: true}).Table(s.qualifiedTable(table)).CreateInBatches(grouped[table], batchSize).Error
		}); err != nil {
			return fmt.Errorf("写入MySQL历史表%s失败: %w", table, err)
		}
	}
	return nil
}

func (s *mysqlStore) QueryRecords(ctx context.Context, mrids []string, startTime, endTime int64) ([]Record, error) {
	s.lifecycle.RLock()
	defer s.lifecycle.RUnlock()
	if s.closed {
		return nil, ErrStoreClosed
	}
	var result []Record
	var resultMu sync.Mutex
	start, end := time.UnixMilli(startTime).In(s.startDate.Location()), time.UnixMilli(endTime).In(s.startDate.Location())
	group, queryCtx := errgroup.WithContext(ctx)
	group.SetLimit(4)
	for t := s.partitionStart(start); !t.After(end); t = t.AddDate(0, 0, s.interval) {
		table := s.tableName(t)
		group.Go(func() error {
			exists, err := s.tableExists(queryCtx, table)
			if err != nil || !exists {
				return err
			}
			query := s.db.WithContext(queryCtx).Table(s.qualifiedTable(table)).
				Select("`NO`, station, prop, value, report_time, record_id").
				Where("report_time BETWEEN ? AND ?", startTime, endTime)
			if len(mrids) > 0 {
				query = query.Where("`NO` IN ?", mrids)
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

func (s *mysqlStore) QueryDistinctNos(ctx context.Context, startTime, endTime int64, prop string) ([]string, error) {
	s.lifecycle.RLock()
	defer s.lifecycle.RUnlock()
	if s.closed {
		return nil, ErrStoreClosed
	}
	seen := make(map[string]struct{})
	var seenMu sync.Mutex
	start, end := time.UnixMilli(startTime).In(s.startDate.Location()), time.UnixMilli(endTime).In(s.startDate.Location())
	group, queryCtx := errgroup.WithContext(ctx)
	group.SetLimit(4)
	for t := s.partitionStart(start); !t.After(end); t = t.AddDate(0, 0, s.interval) {
		table := s.tableName(t)
		group.Go(func() error {
			exists, err := s.tableExists(queryCtx, table)
			if err != nil || !exists {
				return err
			}
			query := s.db.WithContext(queryCtx).Table(s.qualifiedTable(table)).
				Where("report_time BETWEEN ? AND ?", startTime, endTime)
			if prop != "" {
				query = query.Where("prop = ?", prop)
			}
			var nos []string
			if err := query.Distinct("NO").Pluck("NO", &nos).Error; err != nil {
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

func (s *mysqlStore) EnsurePartitions(ctx context.Context, start, end time.Time) error {
	s.lifecycle.RLock()
	defer s.lifecycle.RUnlock()
	if s.closed {
		return ErrStoreClosed
	}
	if end.Before(start) {
		return nil
	}
	if s.partitionExpired(start, s.retention.cutoff(time.Now().In(s.startDate.Location()))) {
		return fmt.Errorf("%w: MySQL历史分表%s", ErrExpiredPartition, s.tableName(start))
	}
	for t := s.partitionStart(start); !t.After(end); t = t.AddDate(0, 0, s.interval) {
		if err := ctx.Err(); err != nil {
			return err
		}
		if err := s.ensureTable(ctx, s.tableName(t)); err != nil {
			return err
		}
	}
	return nil
}

func (s *mysqlStore) Maintain(ctx context.Context, now time.Time) error {
	if !s.maintenance.TryLock() {
		log.Warn("MySQL历史分区维护仍在运行，跳过本轮")
		return nil
	}
	defer s.maintenance.Unlock()
	now = now.In(s.startDate.Location())
	if err := s.EnsurePartitions(ctx, now, now.AddDate(0, 0, s.precreate)); err != nil {
		return err
	}
	if !s.retention.enabled {
		return nil
	}
	return s.cleanupExpired(ctx, s.retention.cutoff(now))
}

func (s *mysqlStore) partitionExpired(t, cutoff time.Time) bool {
	return s.retention.enabled && !s.partitionStart(t).AddDate(0, 0, s.interval).After(cutoff)
}

func (s *mysqlStore) expiredTable(table string, cutoff time.Time) bool {
	if !strings.HasPrefix(table, s.prefix) || len(table) != len(s.prefix)+8 {
		return false
	}
	start, err := time.ParseInLocation("20060102", strings.TrimPrefix(table, s.prefix), s.startDate.Location())
	return err == nil && start.Year() > 0 && s.tableName(start) == table && s.partitionExpired(start, cutoff)
}

func (s *mysqlStore) listHistoryTables(ctx context.Context) ([]string, error) {
	s.lifecycle.RLock()
	defer s.lifecycle.RUnlock()
	if s.closed {
		return nil, ErrStoreClosed
	}
	var names []string
	err := s.db.WithContext(ctx).Raw(
		"SELECT TABLE_NAME FROM INFORMATION_SCHEMA.TABLES WHERE TABLE_SCHEMA = ? AND TABLE_TYPE = 'BASE TABLE'", s.database).Scan(&names).Error
	return names, err
}

func (s *mysqlStore) cleanupExpired(ctx context.Context, cutoff time.Time) error {
	names, err := s.listHistoryTables(ctx)
	if err != nil {
		return fmt.Errorf("枚举MySQL历史分表失败: %w", err)
	}
	sort.Strings(names)
	var failures []error
	candidates, deleted := 0, 0
	for _, table := range names {
		if err := ctx.Err(); err != nil {
			failures = append(failures, err)
			break
		}
		if !s.expiredTable(table, cutoff) {
			continue
		}
		candidates++
		removed, err := s.dropExpiredTable(ctx, table, cutoff)
		if err != nil {
			log.Errorf("删除MySQL历史分表%s.%s失败: %v", s.database, table, err)
			failures = append(failures, err)
		} else if removed {
			deleted++
			log.Infof("已删除过期MySQL历史分表: %s.%s", s.database, table)
		}
	}
	log.Infof("MySQL历史清理完成: 截止时间=%s, 候选分表=%d, 已删除=%d, 错误=%d", cutoff.Format(time.RFC3339), candidates, deleted, len(failures))
	return errors.Join(failures...)
}

func (s *mysqlStore) forgetTable(table string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	delete(s.exists, table)
	delete(s.createLocks, table)
}

func (s *mysqlStore) dropExpiredTable(ctx context.Context, table string, cutoff time.Time) (bool, error) {
	s.lifecycle.Lock()
	defer s.lifecycle.Unlock()
	if s.closed {
		return false, ErrStoreClosed
	}
	if err := ctx.Err(); err != nil {
		return false, err
	}
	if !s.expiredTable(table, cutoff) {
		return false, fmt.Errorf("拒绝删除非过期MySQL历史分表: %s", table)
	}
	exists, err := s.lookupTable(ctx, table)
	if err != nil {
		return false, err
	}
	if !exists {
		s.forgetTable(table)
		return false, nil
	}
	dropErr := s.db.WithContext(ctx).Exec("DROP TABLE " + s.qualifiedTable(table)).Error
	// A timeout may arrive after MySQL committed the DDL; invalidate the cache
	// and consult the catalog before deciding whether retry is necessary.
	s.forgetTable(table)
	if dropErr != nil {
		if stillExists, checkErr := s.lookupTable(ctx, table); checkErr == nil && !stillExists {
			return true, nil
		}
		return false, fmt.Errorf("删除MySQL历史分表%s失败: %w", table, dropErr)
	}
	return true, nil
}

func (s *mysqlStore) Close(ctx context.Context) error {
	s.lifecycle.Lock()
	defer s.lifecycle.Unlock()
	if s.closed {
		return nil
	}
	sqlDB, err := s.db.DB()
	if err != nil {
		return err
	}
	s.closed = true
	return sqlDB.Close()
}

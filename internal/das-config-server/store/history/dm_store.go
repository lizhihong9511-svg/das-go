package history_store

import (
	"context"
	"fmt"
	"regexp"
	"sort"
	"strings"
	"sync"
	"time"

	"git.utapp.cn/das-go/internal/das-config-server/options"
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/log"
	"golang.org/x/sync/errgroup"
	"gorm.io/gorm"
)

var identifierPattern = regexp.MustCompile(`^[A-Za-z_][A-Za-z0-9_]*$`)

type dmStore struct {
	db          *gorm.DB
	schema      string
	prefix      string
	startDate   time.Time
	interval    int
	precreate   int
	mu          sync.RWMutex
	exists      map[string]bool
	createLocks map[string]*sync.Mutex
}

func NewDMStore(db *gorm.DB, schema string, cfg options.DMHistoryStorageConfig) (Store, error) {
	if db == nil {
		return nil, fmt.Errorf("DM history db为空")
	}
	if !identifierPattern.MatchString(schema) {
		return nil, fmt.Errorf("非法DM schema: %q", schema)
	}
	start, err := cfg.Start()
	if err != nil {
		return nil, fmt.Errorf("解析DM分片起始日期失败: %w", err)
	}
	if cfg.TablePrefix == "" {
		cfg.TablePrefix = "record_"
	}
	if cfg.IntervalDays <= 0 {
		cfg.IntervalDays = 3
	}
	if cfg.PrecreateDays <= 0 {
		cfg.PrecreateDays = 90
	}
	return &dmStore{
		db: db, schema: schema, prefix: cfg.TablePrefix, startDate: start,
		interval: cfg.IntervalDays, precreate: cfg.PrecreateDays,
		exists: make(map[string]bool), createLocks: make(map[string]*sync.Mutex),
	}, nil
}

func (s *dmStore) tableName(t time.Time) string {
	start := s.partitionStart(t)
	return fmt.Sprintf("%s%s", s.prefix, start.Format("20060102"))
}

func (s *dmStore) partitionStart(t time.Time) time.Time {
	t = time.Date(t.Year(), t.Month(), t.Day(), 0, 0, 0, 0, s.startDate.Location())
	days := int(t.Sub(s.startDate).Hours() / 24)
	period := floorDiv(days, s.interval)
	return s.startDate.AddDate(0, 0, period*s.interval)
}

func floorDiv(a, b int) int {
	q := a / b
	r := a % b
	if r != 0 && ((r < 0) != (b < 0)) {
		q--
	}
	return q
}

func (s *dmStore) tableExists(ctx context.Context, table string) (bool, error) {
	s.mu.RLock()
	known, ok := s.exists[table]
	s.mu.RUnlock()
	if ok {
		return known, nil
	}
	var name string
	err := s.db.WithContext(ctx).Raw("SELECT TABLE_NAME FROM USER_TABLES WHERE TABLE_NAME = ?", table).Scan(&name).Error
	if err != nil {
		return false, err
	}
	exists := strings.EqualFold(name, table)
	if exists {
		s.mu.Lock()
		s.exists[table] = true
		s.mu.Unlock()
	}
	return exists, nil
}

func (s *dmStore) logCaseSensitivity(ctx context.Context) {
	var caseSensitive int
	if err := s.db.WithContext(ctx).Raw("SELECT CASE_SENSITIVE()").Scan(&caseSensitive).Error; err != nil {
		log.Warnf("读取DM CASE_SENSITIVE失败: %v", err)
		return
	}
	if caseSensitive == 1 {
		log.Warn("DM CASE_SENSITIVE=1，当前历史字段使用大写 \"NO\" 查询，请确认现有表字段大小写")
	} else {
		log.Infof("DM CASE_SENSITIVE=%d", caseSensitive)
	}
}

func (s *dmStore) ensureTable(ctx context.Context, table string) error {
	if !identifierPattern.MatchString(table) {
		return fmt.Errorf("非法DM表名: %q", table)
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
	createSQL, err := buildDMCreateTableSQL(s.schema, table)
	if err != nil {
		return err
	}
	if err := s.db.WithContext(ctx).Exec(createSQL).Error; err != nil {
		return fmt.Errorf("创建DM历史表%s失败: %w", table, err)
	}
	s.mu.Lock()
	s.exists[table] = true
	s.mu.Unlock()
	log.Infof("创建DM历史表: %s", table)
	return nil
}

func buildDMCreateTableSQL(schema, table string) (string, error) {
	if !identifierPattern.MatchString(schema) || !identifierPattern.MatchString(table) {
		return "", fmt.Errorf("非法DM schema或表名: %q.%q", schema, table)
	}
	return fmt.Sprintf(`CREATE TABLE "%s"."%s"
(
    "record_id" NUMBER(20,0) NOT NULL,
    "no" VARCHAR2(64) NOT NULL,
    "station" VARCHAR2(64),
    "prop" VARCHAR2(64),
    "report_time" NUMBER(20,0) NOT NULL,
    "value" DOUBLE,
    NOT CLUSTER PRIMARY KEY ("no", "report_time")
) STORAGE(ON "MAIN", CLUSTERBTR)`, schema, table), nil
}

func (s *dmStore) InsertBatch(ctx context.Context, records []Record, batchSize int) error {
	if len(records) == 0 {
		return nil
	}
	if batchSize <= 0 {
		batchSize = 300
	}
	grouped := make(map[string][]Record)
	for _, record := range records {
		recordTime := time.UnixMilli(record.ReportTime).In(s.startDate.Location())
		table := s.tableName(recordTime)
		grouped[table] = append(grouped[table], record)
	}
	keys := make([]string, 0, len(grouped))
	for key := range grouped {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	for _, table := range keys {
		if err := s.ensureTable(ctx, table); err != nil {
			return err
		}
		if err := s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
			return tx.Session(&gorm.Session{SkipHooks: true, PrepareStmt: true}).Table(table).CreateInBatches(grouped[table], batchSize).Error
		}); err != nil {
			return fmt.Errorf("写入DM历史表%s失败: %w", table, err)
		}
	}
	return nil
}

func (s *dmStore) QueryRecords(ctx context.Context, mrids []string, startTime, endTime int64) ([]Record, error) {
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
			query := s.db.WithContext(queryCtx).Table(table).Select("\"NO\"", "station", "prop", "value", "report_time", "record_id").Where("report_time BETWEEN ? AND ?", startTime, endTime)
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

func (s *dmStore) QueryDistinctNos(ctx context.Context, startTime, endTime int64, prop string) ([]string, error) {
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
			query := s.db.WithContext(queryCtx).Table(table).Select("\"NO\"").Where("report_time BETWEEN ? AND ?", startTime, endTime)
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

func (s *dmStore) EnsurePartitions(ctx context.Context, start, end time.Time) error {
	if end.Before(start) {
		return nil
	}
	for t := s.partitionStart(start); !t.After(end); t = t.AddDate(0, 0, s.interval) {
		if err := s.ensureTable(ctx, s.tableName(t)); err != nil {
			return err
		}
	}
	return nil
}

func (s *dmStore) Maintain(ctx context.Context, now time.Time) error {
	return s.EnsurePartitions(ctx, now, now.AddDate(0, 0, s.precreate))
}

func (s *dmStore) Close(ctx context.Context) error {
	if sqlDB, err := s.db.DB(); err == nil {
		return sqlDB.Close()
	}
	return nil
}

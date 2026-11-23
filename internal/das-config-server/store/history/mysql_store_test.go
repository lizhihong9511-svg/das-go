package history_store

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"os"
	"reflect"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"git.utapp.cn/das-go/internal/das-config-server/options"
	"git.utapp.cn/das-go/internal/pkg/datasource"
	drivermysql "github.com/go-sql-driver/mysql"
	"github.com/spf13/viper"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

func mysqlHistoryConfig() options.MySQLHistoryStorageConfig {
	return options.MySQLHistoryStorageConfig{
		TablePrefix: "record_", StartDate: "2024-04-18", IntervalDays: 3, PrecreateDays: 3,
	}
}

func TestMySQLHistoryRejectsInvalidConfiguration(t *testing.T) {
	cfg := mysqlHistoryConfig()
	if _, err := NewMySQLStore(nil, "history_test", cfg); err == nil {
		t.Fatal("nil database accepted")
	}
	for _, database := range []string{"", "history_test`; DROP DATABASE other; --", "history_test.other"} {
		if _, err := NewMySQLStore(&gorm.DB{}, database, cfg); err == nil {
			t.Fatalf("unsafe database accepted: %q", database)
		}
	}
	cfg.TablePrefix = "record_; DROP TABLE other; --"
	if _, err := NewMySQLStore(&gorm.DB{}, "history_test", cfg); err == nil {
		t.Fatal("unsafe table prefix accepted")
	}
	cfg = mysqlHistoryConfig()
	cfg.StartDate = "not-a-date"
	if _, err := NewMySQLStore(&gorm.DB{}, "history_test", cfg); err == nil {
		t.Fatal("invalid partition epoch accepted")
	}
	zero := 0
	if _, err := NewMySQLStore(&gorm.DB{}, "history_test", mysqlHistoryConfig(), options.HistoryRetentionConfig{Months: &zero}); err == nil {
		t.Fatal("zero retention accepted")
	}
}

func TestMySQLHistoryPartitionBoundaries(t *testing.T) {
	store, err := NewMySQLStore(&gorm.DB{}, "history_test", mysqlHistoryConfig())
	if err != nil {
		t.Fatal(err)
	}
	s := store.(*mysqlStore)
	for _, tc := range []struct{ date, want string }{
		{"2024-04-17", "record_20240415"},
		{"2024-04-18", "record_20240418"},
		{"2024-04-20", "record_20240418"},
		{"2024-04-21", "record_20240421"},
	} {
		date, err := time.ParseInLocation("2006-01-02", tc.date, time.Local)
		if err != nil {
			t.Fatal(err)
		}
		if got := s.tableName(date); got != tc.want {
			t.Errorf("tableName(%s)=%s, want %s", tc.date, got, tc.want)
		}
	}
}

var mysqlTestDatabaseSequence atomic.Uint64

// Each integration test creates its own database. Only an explicitly supplied
// disposable server is used; deployment configuration is never read here.
func openMySQLHistoryTestDB(t *testing.T) (*gorm.DB, string) {
	t.Helper()
	dsn := os.Getenv("HISTORY_MYSQL_TEST_DSN")
	if dsn == "" {
		t.Skip("set HISTORY_MYSQL_TEST_DSN to a disposable MySQL server for integration tests")
	}
	cfg, err := drivermysql.ParseDSN(dsn)
	if err != nil {
		t.Fatal("invalid HISTORY_MYSQL_TEST_DSN")
	}
	admin, err := sql.Open("mysql", cfg.FormatDSN())
	if err != nil {
		t.Fatal(err)
	}
	database := fmt.Sprintf("history_store_test_%d_%d", time.Now().UnixNano(), mysqlTestDatabaseSequence.Add(1))
	if _, err := admin.Exec("CREATE DATABASE `" + database + "` CHARACTER SET utf8mb4"); err != nil {
		admin.Close()
		t.Fatal(err)
	}
	cfg.DBName = database
	db, err := gorm.Open(mysql.Open(cfg.FormatDSN()), &gorm.Config{Logger: logger.Default.LogMode(logger.Silent)})
	if err != nil {
		_, _ = admin.Exec("DROP DATABASE `" + database + "`")
		admin.Close()
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if sqlDB, err := db.DB(); err == nil {
			_ = sqlDB.Close()
		}
		if _, err := admin.Exec("DROP DATABASE `" + database + "`"); err != nil {
			t.Errorf("drop isolated test database: %v", err)
		}
		_ = admin.Close()
	})
	return db, database
}

func newMySQLHistoryTestStore(t *testing.T, retention options.HistoryRetentionConfig) (*mysqlStore, *gorm.DB, string) {
	t.Helper()
	db, database := openMySQLHistoryTestDB(t)
	store, err := NewMySQLStore(db, database, mysqlHistoryConfig(), retention)
	if err != nil {
		t.Fatal(err)
	}
	return store.(*mysqlStore), db, database
}

func TestMySQLHistoryFactoryInitializesDefaultHistoryDatasource(t *testing.T) {
	_, database := openMySQLHistoryTestDB(t)
	connection, err := drivermysql.ParseDSN(os.Getenv("HISTORY_MYSQL_TEST_DSN"))
	if err != nil {
		t.Fatal("invalid HISTORY_MYSQL_TEST_DSN")
	}
	previous := viper.AllSettings()
	viper.Reset()
	manager := datasource.GetDataSourceManager()
	t.Cleanup(func() {
		if err := manager.CloseAll(); err != nil {
			t.Errorf("close test datasource: %v", err)
		}
		viper.Reset()
		if err := viper.MergeConfigMap(previous); err != nil {
			t.Errorf("restore Viper settings: %v", err)
		}
	})
	viper.Set("datasource", []map[string]any{{
		"name": "history", "database-type": "mysql", "database": database,
		"host": connection.Addr, "username": connection.User, "password": connection.Passwd,
		"max-idle-connections": 2, "max-open-connections": 4, "log-level": 1,
	}})
	if err := manager.InitFromViper(); err != nil {
		t.Fatalf("initialize MySQL datasource: %v", err)
	}
	// Omitting history-storage reproduces the reported configuration. Defaults
	// must now select MySQL and create the current partition instead of failing.
	store, err := NewFromConfig(nil)
	if err != nil {
		t.Fatalf("initialize history store from MySQL datasource: %v", err)
	}
	s, ok := store.(*mysqlStore)
	if !ok {
		t.Fatalf("factory returned %T for mysql", store)
	}
	t.Cleanup(func() { _ = store.Close(context.Background()) })
	ctx := context.Background()
	now := time.Now().In(time.Local)
	if exists, err := s.lookupTable(ctx, s.tableName(now)); err != nil || !exists {
		t.Fatalf("factory did not prepare current partition: exists=%t err=%v", exists, err)
	}
	record := Record{RecordID: 9007199254740993, No: "factory-point", Prop: "YC", ReportTime: now.UnixMilli()}
	if err := store.InsertBatch(ctx, []Record{record}, 1); err != nil {
		t.Fatal(err)
	}
	rows, err := store.QueryRecords(ctx, []string{record.No}, record.ReportTime, record.ReportTime)
	if err != nil || !reflect.DeepEqual(rows, []Record{record}) {
		t.Fatalf("factory store round trip: %#v, %v", rows, err)
	}
}

func TestMySQLHistoryRoundTripAcrossPartitions(t *testing.T) {
	s, db, database := newMySQLHistoryTestStore(t, options.HistoryRetentionConfig{})
	ctx := context.Background()
	start := time.Date(2024, 4, 18, 0, 0, 0, 0, time.Local)
	value := 123.456789
	records := []Record{
		{RecordID: 4, No: "point-a", Station: "station-中", Prop: "P", ReportTime: start.AddDate(0, 0, 6).UnixMilli(), Value: &value},
		{RecordID: 3, No: "point-c", Station: "station-b", Prop: "Q", ReportTime: start.AddDate(0, 0, 3).UnixMilli()},
		{RecordID: 2, No: "point-b", Station: "station-b", Prop: "P", ReportTime: start.UnixMilli(), Value: &value},
		{RecordID: 1, No: "point-a", Station: "station-中", Prop: "P", ReportTime: start.UnixMilli(), Value: &value},
	}
	if err := s.InsertBatch(ctx, records, 2); err != nil {
		t.Fatal(err)
	}
	end := start.AddDate(0, 0, 9).UnixMilli()
	got, err := s.QueryRecords(ctx, nil, start.UnixMilli(), end)
	if err != nil {
		t.Fatal(err)
	}
	want := []Record{records[3], records[2], records[1], records[0]}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("round trip:\n got %#v\nwant %#v", got, want)
	}
	filtered, err := s.QueryRecords(ctx, []string{"point-c"}, start.UnixMilli(), end)
	if err != nil || !reflect.DeepEqual(filtered, []Record{records[1]}) {
		t.Fatalf("point filter: %#v, %v", filtered, err)
	}
	for _, tc := range []struct {
		prop string
		want []string
	}{{"P", []string{"point-a", "point-b"}}, {"", []string{"point-a", "point-b", "point-c"}}} {
		nos, err := s.QueryDistinctNos(ctx, start.UnixMilli(), end, tc.prop)
		if err != nil || !reflect.DeepEqual(nos, tc.want) {
			t.Fatalf("distinct %q: %#v, %v", tc.prop, nos, err)
		}
	}
	var count int64
	if err := db.Raw("SELECT COUNT(*) FROM INFORMATION_SCHEMA.TABLES WHERE TABLE_SCHEMA = ? AND TABLE_NAME = ?", database, "record_20240427").Scan(&count).Error; err != nil || count != 0 {
		t.Fatalf("read created missing partition: count=%d err=%v", count, err)
	}
	var types []string
	if err := db.Raw("SELECT DATA_TYPE FROM INFORMATION_SCHEMA.COLUMNS WHERE TABLE_SCHEMA = ? AND TABLE_NAME = ? AND COLUMN_NAME IN ('record_id', 'report_time')", database, "record_20240418").Scan(&types).Error; err != nil || len(types) != 2 {
		t.Fatalf("timestamp/id column types: %#v, %v", types, err)
	}
	for _, kind := range types {
		if kind != "bigint" {
			t.Errorf("64-bit integer column unexpectedly %s", kind)
		}
	}
}

func TestMySQLHistoryRollsBackFailedPartitionBatch(t *testing.T) {
	s, _, _ := newMySQLHistoryTestStore(t, options.HistoryRetentionConfig{})
	ctx := context.Background()
	stamp := time.Date(2024, 4, 18, 0, 0, 0, 0, time.Local).UnixMilli()
	records := []Record{
		{RecordID: 1, No: "same", ReportTime: stamp},
		{RecordID: 2, No: "same", ReportTime: stamp},
	}
	// batch size one ensures the duplicate fails after an earlier INSERT.
	if err := s.InsertBatch(ctx, records, 1); err == nil {
		t.Fatal("duplicate point/timestamp unexpectedly succeeded")
	}
	rows, err := s.QueryRecords(ctx, nil, stamp, stamp)
	if err != nil || len(rows) != 0 {
		t.Fatalf("failed batch was partially committed: %#v, %v", rows, err)
	}
}

func createMySQLHistoryTestTable(t *testing.T, db *gorm.DB, database, table string) {
	t.Helper()
	ddl, err := buildMySQLCreateTableSQL(database, table)
	if err != nil {
		t.Fatal(err)
	}
	if err := db.Exec(ddl).Error; err != nil {
		t.Fatal(err)
	}
}

func TestMySQLHistoryRetentionKeepsBoundaryAndUnrelatedTables(t *testing.T) {
	months := 24
	s, db, database := newMySQLHistoryTestStore(t, options.HistoryRetentionConfig{Enabled: true, Months: &months})
	ctx := context.Background()
	now := time.Now().In(time.Local)
	cutoff := s.retention.cutoff(now)
	old := s.partitionStart(cutoff).AddDate(0, 0, -s.interval)
	oldName := s.tableName(old)
	boundaryName := s.tableName(cutoff)
	wrongPhaseName := s.prefix + old.AddDate(0, 0, 1).Format("20060102")
	protected := []string{boundaryName, wrongPhaseName, "other_20200101", "record_20200101_backup", s.tableName(now.AddDate(0, 0, 30))}
	for _, table := range append([]string{oldName}, protected...) {
		createMySQLHistoryTestTable(t, db, database, table)
	}
	if err := s.Maintain(ctx, now); err != nil {
		t.Fatal(err)
	}
	if exists, err := s.lookupTable(ctx, oldName); err != nil || exists {
		t.Fatalf("expired partition retained: exists=%t err=%v", exists, err)
	}
	for _, table := range protected {
		if exists, err := s.lookupTable(ctx, table); err != nil || !exists {
			t.Errorf("protected table removed: %s exists=%t err=%v", table, exists, err)
		}
	}
	if err := s.InsertBatch(ctx, []Record{{RecordID: 1, No: "late", ReportTime: old.UnixMilli()}}, 1); !errors.Is(err, ErrExpiredPartition) {
		t.Fatalf("expired write should fail permanently: %v", err)
	}
	if exists, err := s.lookupTable(ctx, oldName); err != nil || exists {
		t.Fatalf("late write recreated expired table: exists=%t err=%v", exists, err)
	}
	if err := s.Maintain(ctx, now); err != nil {
		t.Fatalf("repeat maintenance: %v", err)
	}
}

func TestMySQLHistoryRetentionDisabledAndClosedStore(t *testing.T) {
	s, db, database := newMySQLHistoryTestStore(t, options.HistoryRetentionConfig{})
	ctx := context.Background()
	now := time.Now().In(time.Local)
	old := s.tableName(now.AddDate(-3, 0, 0))
	createMySQLHistoryTestTable(t, db, database, old)
	if err := s.Maintain(ctx, now); err != nil {
		t.Fatal(err)
	}
	if exists, err := s.lookupTable(ctx, old); err != nil || !exists {
		t.Fatalf("disabled retention dropped history: exists=%t err=%v", exists, err)
	}
	if err := s.Close(ctx); err != nil {
		t.Fatal(err)
	}
	if err := s.Close(ctx); err != nil {
		t.Fatalf("repeat Close: %v", err)
	}
	if err := s.InsertBatch(ctx, []Record{{No: "a", ReportTime: now.UnixMilli()}}, 1); !errors.Is(err, ErrStoreClosed) {
		t.Errorf("InsertBatch after close: %v", err)
	}
	if _, err := s.QueryRecords(ctx, nil, now.UnixMilli(), now.UnixMilli()); !errors.Is(err, ErrStoreClosed) {
		t.Errorf("QueryRecords after close: %v", err)
	}
	if _, err := s.QueryDistinctNos(ctx, now.UnixMilli(), now.UnixMilli(), ""); !errors.Is(err, ErrStoreClosed) {
		t.Errorf("QueryDistinctNos after close: %v", err)
	}
	if err := s.EnsurePartitions(ctx, now, now); !errors.Is(err, ErrStoreClosed) {
		t.Errorf("EnsurePartitions after close: %v", err)
	}
	if err := s.Maintain(ctx, now); !errors.Is(err, ErrStoreClosed) {
		t.Errorf("Maintain after close: %v", err)
	}
}

func TestMySQLHistoryDDLRejectsUnsafeIdentifiers(t *testing.T) {
	for _, value := range []string{"a`b", "a.b", "a; DROP TABLE other", "a b", ""} {
		if _, err := buildMySQLCreateTableSQL(value, "record_20240418"); err == nil {
			t.Errorf("unsafe database accepted: %q", value)
		}
		if _, err := buildMySQLCreateTableSQL("history_test", value); err == nil {
			t.Errorf("unsafe table accepted: %q", value)
		}
	}
	ddl, err := buildMySQLCreateTableSQL("history_test", "record_20240418")
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(ddl, "VARCHAR2") || strings.Contains(ddl, "NOT CLUSTER") {
		t.Fatal("DM-specific SQL leaked into MySQL DDL")
	}
}

package history_store

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"time"

	"git.utapp.cn/das-go/internal/das-config-server/options"
	genericoptions "git.utapp.cn/das-go/internal/pkg/options"
	"gorm.io/gorm"
)

func openBackendSQLiteRegressionStore(t *testing.T, dir string, retention options.HistoryRetentionConfig) *sqliteStore {
	t.Helper()
	store, err := NewSQLiteStore(&genericoptions.MySQLOptions{
		Database: dir, MaxIdleConnections: 1, MaxOpenConnections: 1, LogLevel: 1,
	}, options.SQLiteHistoryStorageConfig{
		DatabasePrefix: "backend_regression_", PastYears: 1, FutureYears: 1,
	}, retention)
	if err != nil {
		t.Fatal(err)
	}
	s := store.(*sqliteStore)
	t.Cleanup(func() {
		if err := s.Close(context.Background()); err != nil {
			t.Errorf("close SQLite test store: %v", err)
		}
	})
	return s
}

func TestBackendSQLiteRoundTripAcrossQuarterBoundary(t *testing.T) {
	s := openBackendSQLiteRegressionStore(t, t.TempDir(), options.HistoryRetentionConfig{})
	ctx := context.Background()
	boundary := time.Date(2024, time.April, 1, 0, 0, 0, 0, time.Local)
	value := 123.456789
	records := []Record{
		{RecordID: 9007199254740993, No: "测点-b", Station: "厂站", Prop: "YC", ReportTime: boundary.UnixMilli(), Value: &value},
		{RecordID: 2, No: "point-a", Station: "station", Prop: "CALCULATION", ReportTime: boundary.Add(-time.Millisecond).UnixMilli()},
		{RecordID: 3, No: "point-a", Station: "station", Prop: "YC", ReportTime: boundary.UnixMilli(), Value: &value},
	}
	if err := s.InsertBatch(ctx, records, 1); err != nil {
		t.Fatal(err)
	}
	start, end := boundary.Add(-time.Second).UnixMilli(), boundary.Add(time.Second).UnixMilli()
	got, err := s.QueryRecords(ctx, nil, start, end)
	want := []Record{records[1], records[2], records[0]}
	if err != nil || !reflect.DeepEqual(got, want) {
		t.Fatalf("cross-quarter round trip: got %#v, want %#v, err=%v", got, want, err)
	}
	filtered, err := s.QueryRecords(ctx, []string{"测点-b"}, start, end)
	if err != nil || !reflect.DeepEqual(filtered, records[:1]) {
		t.Fatalf("point filter: got %#v, err=%v", filtered, err)
	}
	nos, err := s.QueryDistinctNos(ctx, start, end, "YC")
	if err != nil || !reflect.DeepEqual(nos, []string{"point-a", "测点-b"}) {
		t.Fatalf("distinct points across quarters: got %#v, err=%v", nos, err)
	}
	if err := s.Maintain(ctx, time.Now()); err != nil {
		t.Fatal(err)
	}
	got, err = s.QueryRecords(ctx, nil, start, end)
	if err != nil || !reflect.DeepEqual(got, want) {
		t.Fatalf("disabled retention changed old records: got %#v, err=%v", got, err)
	}
	missing := time.Date(1998, time.January, 1, 0, 0, 0, 0, time.Local)
	rows, err := s.QueryRecords(ctx, nil, missing.UnixMilli(), missing.AddDate(0, 0, 1).UnixMilli())
	if err != nil || len(rows) != 0 {
		t.Fatalf("missing quarter query: rows=%#v err=%v", rows, err)
	}
	if _, err := os.Stat(s.dbPath(missing)); !os.IsNotExist(err) {
		t.Fatalf("read created a missing quarter: %v", err)
	}
}

func TestBackendSQLiteRetentionDeletesOnlyWholeExpiredQuarters(t *testing.T) {
	dir := t.TempDir()
	ctx := context.Background()
	now := time.Now().In(time.Local)
	months := 24
	retention := options.HistoryRetentionConfig{Enabled: true, Months: &months}
	policy, err := newRetentionPolicy(retention)
	if err != nil {
		t.Fatal(err)
	}
	cutoff := policy.cutoff(now)
	boundary := quarterStart(cutoff)
	expired := boundary.AddDate(0, -3, 0)
	seed := openBackendSQLiteRegressionStore(t, dir, options.HistoryRetentionConfig{})
	records := []Record{
		{RecordID: 1, No: "expired", Prop: "YC", ReportTime: expired.UnixMilli()},
		{RecordID: 2, No: "boundary", Prop: "YC", ReportTime: boundary.UnixMilli()},
	}
	if err := seed.InsertBatch(ctx, records, 1); err != nil {
		t.Fatal(err)
	}
	if err := seed.Close(ctx); err != nil {
		t.Fatal(err)
	}
	expiredPath := seed.dbPath(expired)
	for _, suffix := range []string{"-wal", "-shm"} {
		if err := os.WriteFile(expiredPath+suffix, []byte("orphan sidecar"), 0600); err != nil {
			t.Fatal(err)
		}
	}
	unrelated := filepath.Join(dir, "another_service1998Q1.db")
	if err := os.WriteFile(unrelated, []byte("keep"), 0600); err != nil {
		t.Fatal(err)
	}
	// Reopening with the default one-year preload leaves the expired quarter
	// outside the open connection cache. Maintenance must still find it on disk.
	s := openBackendSQLiteRegressionStore(t, dir, retention)
	if err := s.Maintain(ctx, now); err != nil {
		t.Fatal(err)
	}
	for _, suffix := range []string{"", "-wal", "-shm"} {
		if _, err := os.Stat(expiredPath + suffix); !os.IsNotExist(err) {
			t.Errorf("expired quarter file survived: %s, err=%v", expiredPath+suffix, err)
		}
	}
	if data, err := os.ReadFile(unrelated); err != nil || string(data) != "keep" {
		t.Fatalf("unrelated file changed: data=%q err=%v", data, err)
	}
	got, err := s.QueryRecords(ctx, nil, expired.UnixMilli(), boundary.AddDate(0, 3, 0).UnixMilli())
	if err != nil || !reflect.DeepEqual(got, records[1:]) {
		t.Fatalf("boundary quarter was not preserved: got %#v err=%v", got, err)
	}
	lateBatch := []Record{
		{RecordID: 3, No: "current", Prop: "YC", ReportTime: now.UnixMilli()},
		records[0],
	}
	if err := s.InsertBatch(ctx, lateBatch, 1); !errors.Is(err, ErrExpiredPartition) {
		t.Fatalf("late write must fail permanently: %v", err)
	}
	current, err := s.QueryRecords(ctx, []string{"current"}, now.UnixMilli(), now.UnixMilli())
	if err != nil || len(current) != 0 {
		t.Fatalf("late batch partially wrote the current record: %#v, %v", current, err)
	}
	if _, err := os.Stat(expiredPath); !os.IsNotExist(err) {
		t.Fatalf("late write recreated retired quarter: %v", err)
	}
	if err := s.Maintain(ctx, now); err != nil {
		t.Fatalf("repeat maintenance: %v", err)
	}
}

func TestBackendDMRetentionBoundaryAndDDLContract(t *testing.T) {
	// A disconnected GORM handle is sufficient: this test verifies the DM
	// partition-selection and DDL contracts without contacting a DM server.
	store, err := NewDMStore(&gorm.DB{}, "history_schema", options.DMHistoryStorageConfig{
		TablePrefix: "record_", StartDate: "2024-04-18", IntervalDays: 3, PrecreateDays: 90,
	}, options.HistoryRetentionConfig{Enabled: true})
	if err != nil {
		t.Fatal(err)
	}
	s := store.(*dmStore)
	cutoff := time.Date(2024, time.April, 21, 0, 0, 0, 0, time.Local)
	for _, tc := range []struct {
		table string
		want  bool
	}{
		{"record_20240415", true},
		{"record_20240418", true},
		{"record_20240421", false},
		{"record_20240424", false},
		{"record_20240419", false},
		{"record_20240230", false},
		{"record_20240418_backup", false},
		{"another_20240418", false},
	} {
		if got := s.expiredTable(tc.table, cutoff); got != tc.want {
			t.Errorf("expiredTable(%q)=%t, want %t", tc.table, got, tc.want)
		}
	}
	if s.expiredTable("record_20240418", cutoff.Add(-time.Millisecond)) {
		t.Fatal("DM partition crossing the retention boundary would be deleted")
	}
	s.retention.enabled = false
	if s.expiredTable("record_20240415", cutoff) {
		t.Fatal("disabled DM retention selected an old table")
	}
	ddl, err := buildDMCreateTableSQL("history_schema", "record_20240418")
	if err != nil {
		t.Fatal(err)
	}
	for _, fragment := range []string{
		`CREATE TABLE "history_schema"."record_20240418"`,
		`"record_id" NUMBER(20,0) NOT NULL`, `"report_time" NUMBER(20,0) NOT NULL`,
		`"no" VARCHAR2(64) NOT NULL`, `NOT CLUSTER PRIMARY KEY ("no", "report_time")`,
		`STORAGE(ON "MAIN", CLUSTERBTR)`,
	} {
		if !strings.Contains(ddl, fragment) {
			t.Errorf("DM DDL lost its contract fragment %q", fragment)
		}
	}
	if strings.Contains(ddl, "ENGINE=InnoDB") || strings.Contains(ddl, "`") {
		t.Fatal("MySQL-specific DDL leaked into DM")
	}
	if _, err := buildDMCreateTableSQL("history_schema", `record_20240418"; DROP TABLE other`); err == nil {
		t.Fatal("DM DDL accepted an unsafe identifier")
	}
}

package options

import (
	"strings"
	"testing"

	"github.com/spf13/viper"
)

func TestMySQLHistoryLegacyConfiguration(t *testing.T) {
	v := viper.New()
	v.SetConfigType("yaml")
	if err := v.ReadConfig(strings.NewReader(`
scheduled-tasks:
  create-shard-table-job:
    datasource-name: history
    table-prefix: old_record_
    start-date: "2022-03-15"
    interval-days: 7
`)); err != nil {
		t.Fatal(err)
	}
	opts := NewOptions()
	if err := v.Unmarshal(opts); err != nil {
		t.Fatal(err)
	}
	if err := opts.Complete(); err != nil {
		t.Fatal(err)
	}
	cfg := opts.HistoryStorage
	if cfg.MySQL.TablePrefix != "old_record_" || cfg.MySQL.StartDate != "2022-03-15" || cfg.MySQL.IntervalDays != 7 {
		t.Fatalf("legacy partition settings lost: %+v", cfg.MySQL)
	}
	if cfg.MySQL.PrecreateDays != 90 || cfg.Retention.Enabled || cfg.Retention.KeepMonths() != 24 {
		t.Fatalf("unexpected policy defaults: %+v", cfg)
	}
	if cfg.DM.StartDate != "2026-07-01" || cfg.DM.IntervalDays != 3 || cfg.SQLite.PastYears != 1 || cfg.SQLite.FutureYears != 1 {
		t.Fatalf("DM/SQLite defaults changed: %+v", cfg)
	}
}

func TestMySQLHistoryExplicitConfigurationWins(t *testing.T) {
	opts := NewOptions()
	opts.HistoryStorage.MySQL = MySQLHistoryStorageConfig{
		TablePrefix: "custom_", StartDate: "2025-01-01", IntervalDays: 5, PrecreateDays: 30,
	}
	opts.ScheduledTasks.CreateShardTableJob = CreateShardTableJobConfig{
		DatasourceName: "history", TablePrefix: "old_", StartDate: "2022-03-15", IntervalDays: 7,
	}
	if err := opts.Complete(); err != nil {
		t.Fatal(err)
	}
	cfg := opts.HistoryStorage.MySQL
	if cfg.TablePrefix != "custom_" || cfg.StartDate != "2025-01-01" || cfg.IntervalDays != 5 || cfg.PrecreateDays != 30 {
		t.Fatalf("new partition settings overridden: %+v", cfg)
	}
}

func TestMySQLHistoryPartialLegacyFallback(t *testing.T) {
	cfg := HistoryStorageConfig{MySQL: MySQLHistoryStorageConfig{TablePrefix: "custom_"}}
	cfg.ApplyLegacyMySQLConfig(CreateShardTableJobConfig{StartDate: "2021-02-03", IntervalDays: 7, TablePrefix: "old_"})
	cfg.FillDefaults()
	if cfg.MySQL.TablePrefix != "custom_" || cfg.MySQL.StartDate != "2021-02-03" || cfg.MySQL.IntervalDays != 7 {
		t.Fatalf("per-field fallback failed: %+v", cfg.MySQL)
	}
}

func TestMySQLHistoryLegacyLogicTablePrefix(t *testing.T) {
	for _, tt := range []struct {
		name       string
		newPrefix  string
		oldPrefix  string
		logicTable string
		want       string
	}{
		{name: "logic table fallback", logicTable: "old_record", want: "old_record_"},
		{name: "old explicit prefix wins", oldPrefix: "old_", logicTable: "ignored", want: "old_"},
		{name: "new explicit prefix wins", newPrefix: "new_", logicTable: "ignored", want: "new_"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			cfg := HistoryStorageConfig{MySQL: MySQLHistoryStorageConfig{TablePrefix: tt.newPrefix}}
			cfg.ApplyLegacyMySQLConfig(CreateShardTableJobConfig{TablePrefix: tt.oldPrefix, LogicTable: tt.logicTable})
			cfg.FillDefaults()
			if cfg.MySQL.TablePrefix != tt.want {
				t.Fatalf("prefix = %q, want %q", cfg.MySQL.TablePrefix, tt.want)
			}
		})
	}
}

func TestMySQLHistoryIgnoresUnrelatedLegacyDatasource(t *testing.T) {
	cfg := HistoryStorageConfig{DatasourceName: "other_history"}
	cfg.ApplyLegacyMySQLConfig(CreateShardTableJobConfig{DatasourceName: "history", StartDate: "2021-02-03", IntervalDays: 7})
	cfg.FillDefaults()
	if cfg.MySQL.StartDate != "2024-04-18" || cfg.MySQL.IntervalDays != 3 {
		t.Fatalf("unrelated datasource settings applied: %+v", cfg.MySQL)
	}
}

func TestMySQLHistoryDefaultsWithNoScheduledTasks(t *testing.T) {
	opts := &Options{}
	if err := opts.Complete(); err != nil {
		t.Fatal(err)
	}
	cfg := opts.HistoryStorage
	if cfg.DatasourceName != "history" || cfg.MySQL.TablePrefix != "record_" || cfg.MySQL.StartDate != "2024-04-18" || cfg.MySQL.IntervalDays != 3 || cfg.MySQL.PrecreateDays != 90 {
		t.Fatalf("unexpected MySQL defaults: %+v", cfg)
	}
	if cfg.Retention.Enabled {
		t.Fatal("history cleanup must remain opt-in")
	}
}

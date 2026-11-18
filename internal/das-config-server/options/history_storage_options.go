package options

import (
	"fmt"
	"time"
)

// HistoryStorageConfig describes the physical layout used by the history store.
// Connection settings remain under datasource; this section only contains
// partitioning and storage-policy settings.
type HistoryStorageConfig struct {
	DatasourceName string                     `json:"datasource-name" mapstructure:"datasource-name"`
	Retention      HistoryRetentionConfig     `json:"retention" mapstructure:"retention"`
	SQLite         SQLiteHistoryStorageConfig `json:"sqlite" mapstructure:"sqlite"`
	DM             DMHistoryStorageConfig     `json:"dm" mapstructure:"dm"`
	MySQL          MySQLHistoryStorageConfig  `json:"mysql" mapstructure:"mysql"`
}

// HistoryRetentionConfig applies to every history point in a physical partition.
// A nil Months means 24; keeping the pointer distinguishes an omitted value from
// an explicitly invalid zero. Retention is disabled unless explicitly enabled.
type HistoryRetentionConfig struct {
	Enabled bool `json:"enabled" mapstructure:"enabled"`
	Months  *int `json:"months,omitempty" mapstructure:"months"`
}

func (c HistoryRetentionConfig) KeepMonths() int {
	if c.Months == nil {
		return 24
	}
	return *c.Months
}

func (c HistoryRetentionConfig) Validate() error {
	if c.KeepMonths() <= 0 {
		return fmt.Errorf("history-storage.retention.months 必须为正整数")
	}
	return nil
}

type SQLiteHistoryStorageConfig struct {
	DatabasePrefix string `json:"database-prefix" mapstructure:"database-prefix"`
	PastYears      int    `json:"past-years" mapstructure:"past-years"`
	FutureYears    int    `json:"future-years" mapstructure:"future-years"`
}

type DMHistoryStorageConfig struct {
	TablePrefix   string `json:"table-prefix" mapstructure:"table-prefix"`
	StartDate     string `json:"start-date" mapstructure:"start-date"`
	IntervalDays  int    `json:"interval-days" mapstructure:"interval-days"`
	PrecreateDays int    `json:"precreate-days" mapstructure:"precreate-days"`
}

// MySQLHistoryStorageConfig retains the date-based record_* layout used by
// existing MySQL history databases. Changing the anchor or interval changes
// which table receives a timestamp, so existing installations must retain them.
type MySQLHistoryStorageConfig struct {
	TablePrefix   string `json:"table-prefix" mapstructure:"table-prefix"`
	StartDate     string `json:"start-date" mapstructure:"start-date"`
	IntervalDays  int    `json:"interval-days" mapstructure:"interval-days"`
	PrecreateDays int    `json:"precreate-days" mapstructure:"precreate-days"`
}

// ApplyLegacyMySQLConfig keeps existing deployments compatible with the old
// scheduled-tasks.create-shard-table-job partition settings. Explicit new MySQL
// settings win; DM and SQLite settings are never affected.
func (c *HistoryStorageConfig) ApplyLegacyMySQLConfig(legacy CreateShardTableJobConfig) {
	if c == nil {
		return
	}
	datasourceName := c.DatasourceName
	if datasourceName == "" {
		datasourceName = "history"
	}
	if legacy.DatasourceName != "" && legacy.DatasourceName != datasourceName {
		return
	}
	if c.MySQL.TablePrefix == "" {
		c.MySQL.TablePrefix = legacy.TablePrefix
		if c.MySQL.TablePrefix == "" && legacy.LogicTable != "" {
			c.MySQL.TablePrefix = legacy.LogicTable + "_"
		}
	}
	if c.MySQL.StartDate == "" {
		c.MySQL.StartDate = legacy.StartDate
	}
	if c.MySQL.IntervalDays == 0 {
		c.MySQL.IntervalDays = legacy.IntervalDays
	}
}

func (c *HistoryStorageConfig) FillDefaults() {
	if c == nil {
		return
	}
	if c.DatasourceName == "" {
		c.DatasourceName = "history"
	}
	if c.SQLite.DatabasePrefix == "" {
		c.SQLite.DatabasePrefix = "data_server"
	}
	if c.SQLite.PastYears <= 0 {
		c.SQLite.PastYears = 1
	}
	if c.SQLite.FutureYears <= 0 {
		c.SQLite.FutureYears = 1
	}
	if c.DM.TablePrefix == "" {
		c.DM.TablePrefix = "record_"
	}
	if c.DM.StartDate == "" {
		c.DM.StartDate = "2026-07-01"
	}
	if c.DM.IntervalDays <= 0 {
		c.DM.IntervalDays = 3
	}
	if c.DM.PrecreateDays <= 0 {
		c.DM.PrecreateDays = 90
	}
	c.MySQL.FillDefaults()
}

func (c DMHistoryStorageConfig) Start() (time.Time, error) {
	return time.ParseInLocation("2006-01-02", c.StartDate, time.Local)
}

func (c *MySQLHistoryStorageConfig) FillDefaults() {
	if c.TablePrefix == "" {
		c.TablePrefix = "record_"
	}
	if c.StartDate == "" {
		c.StartDate = "2024-04-18"
	}
	if c.IntervalDays <= 0 {
		c.IntervalDays = 3
	}
	if c.PrecreateDays <= 0 {
		c.PrecreateDays = 90
	}
}

func (c MySQLHistoryStorageConfig) Start() (time.Time, error) {
	return time.ParseInLocation("2006-01-02", c.StartDate, time.Local)
}

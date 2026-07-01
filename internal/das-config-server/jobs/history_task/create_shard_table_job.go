package history_task

import (
	"context"
	"database/sql"
	"fmt"
	"time"

	"git.utapp.cn/das-go/internal/das-config-server/options"
	"git.utapp.cn/das-go/internal/pkg/datasource"
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/log"
)

// CreateShardTableJob 创建分表任务
type CreateShardTableJob struct {
	config options.CreateShardTableJobConfig
}

// NewCreateShardTableJob 创建任务实例
func NewCreateShardTableJob(cfg options.CreateShardTableJobConfig) *CreateShardTableJob {
	return &CreateShardTableJob{
		config: cfg,
	}
}

// Run 执行任务
func (j *CreateShardTableJob) Run() {
	start := time.Now()
	defer func() {
		duration := time.Since(start)
		log.Infof("任务 create-shard-table-job 执行完成，耗时: %v", duration)
		if r := recover(); r != nil {
			log.Errorf("任务 create-shard-table-job 执行异常: %v", r)
		}
	}()

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Minute)
	defer cancel()

	log.Info("开始执行分表创建任务")

	// 获取数据库连接（使用配置的实例名称）
	datasourceName := j.config.DatasourceName
	if datasourceName == "" {
		log.Error("未配置 datasource-name，无法执行分表创建任务")
		return
	}

	gormDB, err := datasource.GetDataSourceManager().GetInstance(datasourceName)
	if err != nil {
		log.Errorf("获取数据库连接 [%s] 失败: %v", datasourceName, err)
		return
	}

	sqlDB, err := gormDB.DB()
	if err != nil {
		log.Errorf("获取底层 sql.DB 失败: %v", err)
		return
	}

	// 执行分表创建
	if err := j.runCreateHistoryTablesTask(ctx, sqlDB, j.config); err != nil {
		log.Errorf("分表创建任务执行失败: %v", err)
		return
	}

	log.Info("分表创建任务执行完成")
}

// getCurrentPeriodStart 计算当前时间所在分表周期的开始日期
func getCurrentPeriodStart(startDate time.Time, now time.Time, intervalDays int) time.Time {
	// 计算从 startDate 到 now 的天数差
	daysDiff := int(now.Sub(startDate).Hours() / 24)
	if daysDiff < 0 {
		// 如果当前时间早于 startDate，返回 startDate
		return startDate
	}

	// 计算经过了多少个周期
	periods := daysDiff / intervalDays

	// 计算当前周期的开始日期
	periodStart := startDate.AddDate(0, 0, periods*intervalDays)

	return periodStart
}

// generateExpectedTables 生成应该存在的物理表名列表
func generateExpectedTables(currentStart time.Time, createAheadDays int, intervalDays int, tablePrefix string) []string {
	var tables []string

	// 从当前周期开始，向未来生成表名
	endDate := currentStart.AddDate(0, 0, createAheadDays)

	for t := currentStart; !t.After(endDate); t = t.AddDate(0, 0, intervalDays) {
		tableName := fmt.Sprintf("%s%s", tablePrefix, t.Format("20060102"))
		tables = append(tables, tableName)
	}

	return tables
}

// loadExistingTables 一次性查询已存在的分表
func loadExistingTables(db *sql.DB, tablePrefix string) (map[string]bool, error) {
	existingTables := make(map[string]bool)

	// 先尝试使用 SQLite 的 sqlite_master 表查询
	query := "SELECT name FROM sqlite_master WHERE type='table' AND name LIKE ?"
	rows, err := db.Query(query, tablePrefix+"%")
	
	if err != nil {
		// SQLite 查询失败，说明可能是达梦/Oracle 数据库，尝试使用 USER_TABLES
		log.Debugf("sqlite_master 查询失败，尝试使用 USER_TABLES: %v", err)
		query = "SELECT TABLE_NAME FROM USER_TABLES WHERE TABLE_NAME LIKE ?"
		rows, err = db.Query(query, tablePrefix+"%")
		if err != nil {
			return nil, fmt.Errorf("查询已有表失败: %w", err)
		}
	} else {
		log.Debug("使用 SQLite 元数据查询表")
	}
	
	defer rows.Close()

	for rows.Next() {
		var tableName string
		if err := rows.Scan(&tableName); err != nil {
			log.Warnf("扫描表名失败: %v", err)
			continue
		}
		existingTables[tableName] = true
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("遍历查询结果失败: %w", err)
	}

	log.Infof("查询到已存在的表数量: %d", len(existingTables))
	return existingTables, nil
}

// buildCreateTableSQL 根据表名生成建表 SQL
func buildCreateTableSQL(tableName string) []string {
	var sqls []string

	// 1. 建表
	createTableSQL := fmt.Sprintf(`
		CREATE TABLE %s (
			"record_id"     NUMBER(20) NOT NULL,
			"no"            VARCHAR2(64) NOT NULL,
			"station"       VARCHAR2(64),
			"prop"          VARCHAR2(64),
			"report_time"   NUMBER(20) NOT NULL,
			"value"         DOUBLE(53),
			UNIQUE ("no", "report_time"),
			PRIMARY KEY ("no", "report_time")
		)`, tableName)

	sqls = append(sqls, createTableSQL)

	return sqls
}

// createTableBySQLTemplate 执行建表 SQL
func createTableBySQLTemplate(db *sql.DB, sqls []string) error {
	for _, sql := range sqls {
		if _, err := db.Exec(sql); err != nil {
			return fmt.Errorf("执行 SQL 失败 [%s]: %w", sql, err)
		}
	}
	return nil
}

// runCreateHistoryTablesTask 执行完整的分表创建任务
func (j *CreateShardTableJob) runCreateHistoryTablesTask(ctx context.Context, db *sql.DB, cfg options.CreateShardTableJobConfig) error {
	// 解析 startDate
	startDate, err := time.Parse("2006-01-02", cfg.StartDate)
	if err != nil {
		return fmt.Errorf("解析 startDate 失败: %w", err)
	}

	now := time.Now()
	intervalDays := cfg.IntervalDays
	if intervalDays <= 0 {
		intervalDays = 3
	}

	createAheadDays := cfg.RangeYears * 365
	if createAheadDays <= 0 {
		createAheadDays = 1095 // 默认 3 年
	}

	// 表名前缀：优先使用 TablePrefix，否则使用 LogicTable + "_"
	tablePrefix := cfg.TablePrefix
	if tablePrefix == "" {
		if cfg.LogicTable == "" {
			return fmt.Errorf("logic-table 或 table-prefix 必须配置一个")
		}
		tablePrefix = cfg.LogicTable + "_"
	}

	// 1. 计算当前周期开始日期
	currentStart := getCurrentPeriodStart(startDate, now, intervalDays)
	log.Infof("当前周期开始日期: %s", currentStart.Format("2006-01-02"))

	// 2. 生成应该存在的表名
	expectedTables := generateExpectedTables(currentStart, createAheadDays, intervalDays, tablePrefix)
	log.Infof("应该存在的表数量: %d", len(expectedTables))

	// 3. 查询已存在的表
	existingTables, err := loadExistingTables(db, tablePrefix)
	if err != nil {
		return fmt.Errorf("查询已有表失败: %w", err)
	}
	log.Infof("已存在的表数量: %d", len(existingTables))

	// 4. 检查并创建缺失的表
	createdCount := 0
	skippedCount := 0

	for _, tableName := range expectedTables {
		if existingTables[tableName] {
			skippedCount++
			continue
		}

		// 表不存在，创建
		sqls := buildCreateTableSQL(tableName)
		if err := createTableBySQLTemplate(db, sqls); err != nil {
			log.Errorf("创建表 %s 失败: %v", tableName, err)
			continue
		}

		createdCount++
		log.Infof("成功创建表: %s", tableName)
	}

	log.Infof("分表创建完成: 新建 %d 张表, 跳过 %d 张表", createdCount, skippedCount)
	return nil
}

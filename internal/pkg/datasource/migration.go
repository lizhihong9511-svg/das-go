package datasource

import (
	"errors"
	"fmt"
	"io/fs"
	"path"
	"sort"
	"strconv"
	"strings"
	"time"

	"gorm.io/gorm"

	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/log"
)

// SQLMigrationRecord SQL迁移记录
type SQLMigrationRecord struct {
	ID            uint      `gorm:"primaryKey;autoIncrement"`
	Version       string    `gorm:"uniqueIndex;size:50;not null"`
	Description   string    `gorm:"size:255"`
	FileName      string    `gorm:"size:255;not null"`
	ExecutedAt    time.Time `gorm:"column:executed_at;type:timestamp;default:current_timestamp"`
	Success       bool      `gorm:"default:0"`
	ExecutionTime int64     `gorm:"comment:执行时间(毫秒)"`
	Error         string    `gorm:"type:text"`
}

// TableName 指定表名
func (SQLMigrationRecord) TableName() string {
	return "schema_migrations"
}

// SQLMigration SQL迁移文件信息
type SQLMigration struct {
	Version     string
	Description string
	FileName    string
	FilePath    string
}

// MultiDataSourceMigrationManager 多数据源SQL迁移管理器
type MultiDataSourceMigrationManager struct {
	dbInstances map[string]*DataSourceMigrationConfig
	embedFS     fs.FS
	basePath    string
}

// DataSourceMigrationConfig 单个数据源的迁移配置
type DataSourceMigrationConfig struct {
	Name    string
	DB      *gorm.DB
	Enabled bool
	// DatabaseType 数据源对应的数据库类型（sqlite/mysql/dm8/mssql），
	// 用于按方言选择不同的 SQL 迁移目录。
	DatabaseType string
}

// NewMultiDataSourceMigrationManager 创建多数据源迁移管理器
func NewMultiDataSourceMigrationManager(embedFS fs.FS, basePath string) *MultiDataSourceMigrationManager {
	return &MultiDataSourceMigrationManager{
		dbInstances: make(map[string]*DataSourceMigrationConfig),
		embedFS:     embedFS,
		basePath:    basePath,
	}
}

// RunMigrationsWithFS 通用迁移执行函数（供各服务调用）
func RunMigrationsWithFS(embedFS fs.FS, basePath string) error {
	log.Info("开始执行多数据源SQL迁移...")

	// 获取数据源管理器
	dsManager := GetDataSourceManager()

	// 获取所有数据源实例
	dataSources := dsManager.ListInstances()
	if len(dataSources) == 0 {
		log.Info("没有可用的数据源，跳过SQL迁移")
		return nil
	}

	// 创建迁移管理器
	manager := NewMultiDataSourceMigrationManager(embedFS, basePath)

	// 注册所有数据源
	for _, dsName := range dataSources {
		// 获取数据库实例
		db, err := dsManager.GetInstance(dsName)
		if err != nil {
			log.Warnf("获取数据源 [%s] 实例失败，跳过: %v", dsName, err)
			continue
		}

		// 获取数据源配置
		config, err := dsManager.GetDataSourceConfig(dsName)
		if err != nil {
			log.Warnf("获取数据源 [%s] 配置失败，跳过: %v", dsName, err)
			continue
		}

		// 从配置读取是否启用 SQL 迁移
		enabled := config.SqlMigrate

		// 注册数据源
		manager.RegisterDataSource(dsName, db, enabled, string(config.DatabaseType))

		log.Infof("注册数据源 [%s] SQL迁移，启用: %v, 数据库类型: %s", dsName, enabled, config.DatabaseType)
	}

	// 执行所有迁移
	return manager.MigrateAll()
}

// RegisterDataSource 注册数据源
func (m *MultiDataSourceMigrationManager) RegisterDataSource(name string, db *gorm.DB, enabled bool, databaseType string) {
	m.dbInstances[name] = &DataSourceMigrationConfig{
		Name:         name,
		DB:           db,
		Enabled:      enabled,
		DatabaseType: databaseType,
	}
}

// MigrateAll 执行所有已注册数据源的迁移
func (m *MultiDataSourceMigrationManager) MigrateAll() error {
	log.Info("开始执行多数据源SQL迁移...")

	totalSuccess := 0
	totalFailed := 0

	for name, config := range m.dbInstances {
		// The dedicated internationalization store owns its schema and ledger.
		// Never even create the business schema_migrations table in this file,
		// including when SQL migrations were accidentally enabled in YAML.
		if name == "i18n" || config.Name == "i18n" {
			continue
		}
		// 自动创建迁移记录表
		if err := config.DB.AutoMigrate(&SQLMigrationRecord{}); err != nil {
			return fmt.Errorf("数据源 [%s] 创建迁移记录表失败: %w", config.Name, err)
		}
		if !config.Enabled {
			log.Infof("数据源 [%s] SQL迁移未启用，跳过", name)
			continue
		}

		log.Infof("开始执行数据源 [%s] 的SQL迁移...", name)

		if err := m.executeSingleDataSource(config); err != nil {
			log.Errorf("数据源 [%s] SQL迁移失败: %v", name, err)
			totalFailed++
		} else {
			log.Infof("数据源 [%s] SQL迁移完成", name)
			totalSuccess++
		}
	}

	if totalFailed > 0 {
		return fmt.Errorf("多数据源SQL迁移完成，成功 %d 个，失败 %d 个", totalSuccess, totalFailed)
	}

	log.Infof("多数据源SQL迁移全部完成，成功 %d 个", totalSuccess)
	return nil
}

// 迁移目录命名约定：基础目录 + "_" + 数据库类型。
//
// 例如 basePath = "migrations" 时：
//
//	mysql  -> migrations_mysql
//	dm8    -> migrations_dm8
//	mssql  -> migrations_mssql
//	sqlite -> migrations_sqlite（不存在时回退到 migrations）
const migrationDirTypeSeparator = "_"

// dbTypeAliases 数据库类型别名归一化，屏蔽配置与驱动之间的写法差异
var dbTypeAliases = map[string]string{
	"mysql":     "mysql",
	"maria":     "mysql",
	"mariadb":   "mysql",
	"sqlite":    "sqlite",
	"sqlite3":   "sqlite",
	"dm":        "dm8",
	"dm8":       "dm8",
	"dameng":    "dm8",
	"mssql":     "mssql",
	"sqlserver": "mssql",
}

// resolveMigrationBasePath 按数据库类型解析该数据源使用的迁移根目录。
//
// 优先使用方言专属目录（如 migrations_mysql），不存在时回退到默认目录（migrations），
// 保证只提供一套 SQL 的服务仍可正常迁移。
func (m *MultiDataSourceMigrationManager) resolveMigrationBasePath(config *DataSourceMigrationConfig) string {
	dbType := normalizeDBType(config.DatabaseType)
	if dbType == "" && config.DB != nil {
		dbType = normalizeDBType(config.DB.Dialector.Name())
	}
	if dbType == "" {
		return m.basePath
	}

	specific := m.basePath + migrationDirTypeSeparator + dbType
	if m.dirExists(specific) {
		log.Infof("数据源 [%s] 数据库类型 [%s]，使用迁移目录: %s", config.Name, dbType, specific)
		return specific
	}

	if dbType == "sqlite" {
		// SQLite 迁移脚本即默认目录内容，无需告警
		return m.basePath
	}

	log.Warnf("数据源 [%s] 数据库类型 [%s] 未找到专属迁移目录 [%s]，回退到默认目录: %s",
		config.Name, dbType, specific, m.basePath)
	return m.basePath
}

// normalizeDBType 归一化数据库类型名称
func normalizeDBType(dbType string) string {
	dbType = strings.ToLower(strings.TrimSpace(dbType))
	if dbType == "" {
		return ""
	}
	if normalized, ok := dbTypeAliases[dbType]; ok {
		return normalized
	}
	return dbType
}

// dirExists 判断嵌入文件系统中的目录是否存在
func (m *MultiDataSourceMigrationManager) dirExists(dir string) bool {
	if dir == "" {
		return false
	}
	entries, err := fs.ReadDir(m.embedFS, dir)
	if err != nil {
		if !errors.Is(err, fs.ErrNotExist) {
			log.Debugf("读取迁移目录 [%s] 失败: %v", dir, err)
		}
		return false
	}
	return len(entries) > 0
}

// executeSingleDataSource 执行单个数据源的迁移
func (m *MultiDataSourceMigrationManager) executeSingleDataSource(config *DataSourceMigrationConfig) error {
	// 构建此数据源的迁移路径（按数据库类型选择不同的 SQL 目录）
	migrationPath := path.Join(m.resolveMigrationBasePath(config), config.Name)

	// 读取迁移文件
	migrations, err := m.loadMigrations(migrationPath)
	if err != nil {
		return fmt.Errorf("数据源 [%s] 加载迁移文件失败: %w", config.Name, err)
	}

	if len(migrations) == 0 {
		log.Infof("数据源 [%s] 未找到SQL迁移文件", config.Name)
		return nil
	}

	log.Infof("数据源 [%s] 找到 %d 个SQL迁移文件", config.Name, len(migrations))

	// 获取已执行的版本
	executedVersions, err := m.getExecutedVersions(config.DB)
	if err != nil {
		return fmt.Errorf("数据源 [%s] 获取已执行版本失败: %w", config.Name, err)
	}

	// 执行迁移
	successCount := 0
	failedCount := 0

	for _, migration := range migrations {
		if _, exists := executedVersions[migration.Version]; exists {
			log.Debugf("数据源 [%s] SQL迁移版本 [%s] 已执行，跳过", config.Name, migration.Version)
			continue
		}

		log.Infof("数据源 [%s] 执行SQL迁移: %s - %s", config.Name, migration.Version, migration.Description)

		// 读取SQL文件
		sqlContent, err := m.readMigrationFile(migration.FilePath)
		if err != nil {
			log.Errorf("数据源 [%s] 读取SQL迁移文件失败 [%s]: %v", config.Name, migration.FilePath, err)
			failedCount++
			continue
		}

		// 执行迁移
		if err := m.executeMigration(config.DB, migration, sqlContent); err != nil {
			log.Errorf("数据源 [%s] SQL迁移失败 [%s]: %v", config.Name, migration.Version, err)
			failedCount++
			continue
		}

		successCount++
		log.Infof("数据源 [%s] SQL迁移成功 [%s]", config.Name, migration.Version)
	}

	if failedCount > 0 {
		return fmt.Errorf("数据源 [%s] SQL迁移完成，成功 %d 个，失败 %d 个", config.Name, successCount, failedCount)
	}

	log.Infof("数据源 [%s] SQL迁移全部成功，共执行 %d 个迁移", config.Name, successCount)
	return nil
}

// loadMigrations 加载指定路径的迁移文件
func (m *MultiDataSourceMigrationManager) loadMigrations(migrationPath string) ([]*SQLMigration, error) {
	var migrations []*SQLMigration

	if _, err := fs.ReadDir(m.embedFS, migrationPath); err != nil {
		if errors.Is(err, fs.ErrNotExist) || strings.Contains(err.Error(), "no such file") {
			log.Warnf("迁移目录不存在: %s", migrationPath)
			return nil, nil
		}
		return nil, err
	}

	err := fs.WalkDir(m.embedFS, migrationPath, func(filePath string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}

		if d.IsDir() {
			return nil
		}

		if !strings.HasSuffix(strings.ToLower(d.Name()), ".sql") {
			return nil
		}

		if strings.HasPrefix(d.Name(), ".") {
			return nil
		}

		migration, err := m.parseMigrationFile(d.Name(), filePath)
		if err != nil {
			log.Warnf("解析SQL迁移文件失败 [%s]: %v", d.Name(), err)
			return nil
		}

		migrations = append(migrations, migration)
		return nil
	})

	if err != nil {
		return nil, err
	}

	sort.Slice(migrations, func(i, j int) bool {
		return migrations[i].Version < migrations[j].Version
	})

	return migrations, nil
}

// readMigrationFile 读取嵌入的SQL文件
func (m *MultiDataSourceMigrationManager) readMigrationFile(filePath string) (string, error) {
	content, err := fs.ReadFile(m.embedFS, filePath)
	if err != nil {
		return "", fmt.Errorf("读取嵌入文件失败 [%s]: %w", filePath, err)
	}
	return string(content), nil
}

// parseMigrationFile 解析迁移文件名
func (m *MultiDataSourceMigrationManager) parseMigrationFile(fileName, filePath string) (*SQLMigration, error) {
	name := strings.TrimSuffix(fileName, ".sql")

	parts := strings.SplitN(name, "__", 2)
	if len(parts) != 2 {
		return nil, fmt.Errorf("SQL迁移文件命名格式错误，应为 V{version}__{description}.sql: %s", fileName)
	}

	version := parts[0]
	description := parts[1]

	// 移除版本号前的V
	if strings.HasPrefix(version, "V") || strings.HasPrefix(version, "v") {
		version = version[1:]
	}

	// 验证版本号（支持小数点版本，如 1.0.2）
	if !isValidVersion(version) {
		return nil, fmt.Errorf("SQL版本号无效 [%s]: 版本号只能包含数字和小数点", version)
	}

	description = strings.ReplaceAll(description, "_", " ")

	return &SQLMigration{
		Version:     version,
		Description: description,
		FileName:    fileName,
		FilePath:    filePath,
	}, nil
}

// isValidVersion 验证版本号格式（支持 1, 1.0, 1.0.2 等）
func isValidVersion(version string) bool {
	if version == "" {
		return false
	}

	parts := strings.Split(version, ".")
	for _, part := range parts {
		if part == "" {
			return false
		}
		// 每个部分必须是数字
		if _, err := strconv.Atoi(part); err != nil {
			return false
		}
	}
	return true
}

// getExecutedVersions 获取已执行的版本
func (m *MultiDataSourceMigrationManager) getExecutedVersions(db *gorm.DB) (map[string]bool, error) {
	var records []SQLMigrationRecord
	if err := db.Select("version").Where("success = ?", true).Find(&records).Error; err != nil {
		return nil, err
	}

	versions := make(map[string]bool, len(records))
	for _, record := range records {
		versions[record.Version] = true
	}

	return versions, nil
}

// executeMigration 执行单个SQL迁移
func (m *MultiDataSourceMigrationManager) executeMigration(db *gorm.DB, migration *SQLMigration, sqlContent string) error {
	startTime := time.Now()

	tx := db.Begin()
	defer func() {
		if r := recover(); r != nil {
			tx.Rollback()
		}
	}()

	sqlStatements := m.splitSQLStatements(sqlContent)

	for _, sql := range sqlStatements {
		sql = strings.TrimSpace(sql)
		if sql == "" {
			continue
		}

		if err := tx.Exec(sql).Error; err != nil {
			executionTime := time.Since(startTime).Milliseconds()
			record := SQLMigrationRecord{
				Version:       migration.Version,
				Description:   migration.Description,
				FileName:      migration.FileName,
				ExecutedAt:    time.Now(),
				Success:       false,
				ExecutionTime: executionTime,
				Error:         err.Error(),
			}
			tx.Create(&record)
			tx.Rollback()

			return fmt.Errorf("执行SQL失败: %w", err)
		}
	}

	executionTime := time.Since(startTime).Milliseconds()
	record := SQLMigrationRecord{
		Version:       migration.Version,
		Description:   migration.Description,
		FileName:      migration.FileName,
		ExecutedAt:    time.Now(),
		Success:       true,
		ExecutionTime: executionTime,
	}

	if err := tx.Create(&record).Error; err != nil {
		tx.Rollback()
		return fmt.Errorf("记录迁移成功失败: %w", err)
	}

	if err := tx.Commit().Error; err != nil {
		return fmt.Errorf("提交事务失败: %w", err)
	}

	return nil
}

// splitSQLStatements 分割SQL语句
//
// 按行累积，遇到"字符串字面量之外"出现 ';' 的行收尾。
//
// 必须识别字符串字面量：基础数据里存在中文描述含 ASCII 分号的情况
// （例如 '0:未投运;1:备投;2:运行状态'），若按行盲切会把一条 INSERT
// 从字符串中间截断，产出未闭合的引号，导致整条迁移报语法错误。
func (m *MultiDataSourceMigrationManager) splitSQLStatements(sqlContent string) []string {
	var statements []string
	var current strings.Builder
	// 字符串字面量状态需跨行保持（XML/JSON 内容可能跨多行）
	inSingleQuote := false
	inDoubleQuote := false

	for _, line := range strings.Split(sqlContent, "\n") {
		line = strings.TrimSpace(line)

		if line == "" || strings.HasPrefix(line, "--") || strings.HasPrefix(line, "//") {
			continue
		}

		current.WriteString(line)
		current.WriteString(" ")

		if scanSQLLine(line, &inSingleQuote, &inDoubleQuote) {
			statements = append(statements, current.String())
			current.Reset()
		}
	}

	if remaining := strings.TrimSpace(current.String()); remaining != "" {
		statements = append(statements, remaining)
	}

	return statements
}

// scanSQLLine 扫描一行 SQL 并更新字符串字面量状态，
// 返回该行是否出现了"字符串字面量之外"的分号（即语句终止符）。
//
// 单引号：标准 SQL 字符串，'' 表示转义单引号；
// 双引号：MySQL 默认 sql_mode 下是字符串字面量，SQLite 下是标识符引号，
//
//	两者都需要整体跳过，避免其中的 ';' 被误判为语句终止符。
func scanSQLLine(line string, inSingleQuote *bool, inDoubleQuote *bool) bool {
	terminated := false

	for i := 0; i < len(line); i++ {
		c := line[i]

		switch {
		case *inSingleQuote:
			if c == '\\' && i+1 < len(line) {
				i++ // 反斜杠转义，连同下一个字符一起跳过
				continue
			}
			if c == '\'' {
				if i+1 < len(line) && line[i+1] == '\'' {
					i++ // '' 表示转义单引号
					continue
				}
				*inSingleQuote = false
			}

		case *inDoubleQuote:
			if c == '\\' && i+1 < len(line) {
				i++
				continue
			}
			if c == '"' {
				if i+1 < len(line) && line[i+1] == '"' {
					i++
					continue
				}
				*inDoubleQuote = false
			}

		default:
			switch c {
			case '\'':
				*inSingleQuote = true
			case '"':
				*inDoubleQuote = true
			case ';':
				terminated = true
			}
		}
	}

	return terminated
}

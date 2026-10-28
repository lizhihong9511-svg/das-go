package datasource

import (
	"embed"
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
	embedFS     embed.FS
	basePath    string
}

// DataSourceMigrationConfig 单个数据源的迁移配置
type DataSourceMigrationConfig struct {
	Name    string
	DB      *gorm.DB
	Enabled bool
}

// NewMultiDataSourceMigrationManager 创建多数据源迁移管理器
func NewMultiDataSourceMigrationManager(embedFS embed.FS, basePath string) *MultiDataSourceMigrationManager {
	return &MultiDataSourceMigrationManager{
		dbInstances: make(map[string]*DataSourceMigrationConfig),
		embedFS:     embedFS,
		basePath:    basePath,
	}
}

// RunMigrationsWithFS 通用迁移执行函数（供各服务调用）
func RunMigrationsWithFS(embedFS embed.FS, basePath string) error {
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
		manager.RegisterDataSource(dsName, db, enabled)

		log.Infof("注册数据源 [%s] SQL迁移，启用: %v", dsName, enabled)
	}

	// 执行所有迁移
	return manager.MigrateAll()
}

// RegisterDataSource 注册数据源
func (m *MultiDataSourceMigrationManager) RegisterDataSource(name string, db *gorm.DB, enabled bool) {
	m.dbInstances[name] = &DataSourceMigrationConfig{
		Name:    name,
		DB:      db,
		Enabled: enabled,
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

// executeSingleDataSource 执行单个数据源的迁移
func (m *MultiDataSourceMigrationManager) executeSingleDataSource(config *DataSourceMigrationConfig) error {
	// 构建此数据源的迁移路径
	migrationPath := path.Join(m.basePath, config.Name)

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

	if _, err := m.embedFS.ReadDir(migrationPath); err != nil {
		if strings.Contains(err.Error(), "no such file") {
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
	content, err := m.embedFS.ReadFile(filePath)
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
func (m *MultiDataSourceMigrationManager) splitSQLStatements(sqlContent string) []string {
	var statements []string
	var current strings.Builder

	lines := strings.Split(sqlContent, "\n")
	for _, line := range lines {
		line = strings.TrimSpace(line)

		if line == "" || strings.HasPrefix(line, "--") || strings.HasPrefix(line, "//") {
			continue
		}

		current.WriteString(line)
		current.WriteString(" ")

		if strings.Contains(line, ";") {
			statements = append(statements, current.String())
			current.Reset()
		}
	}

	if remaining := strings.TrimSpace(current.String()); remaining != "" {
		statements = append(statements, remaining)
	}

	return statements
}

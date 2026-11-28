package datasource

import (
	"embed"
	"fmt"
	"io/fs"
	"path"
	"sort"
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
	steps       map[string]func(*gorm.DB) error
	failFast    bool
	languages   map[string]seedSelection
}

// DataSourceMigrationConfig 单个数据源的迁移配置
type DataSourceMigrationConfig struct {
	Name    string
	DB      *gorm.DB
	Enabled bool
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
func RunMigrationsWithFS(embedFS embed.FS, basePath string, options ...MigrationOption) error {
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
	for _, option := range options {
		option(manager)
	}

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

	names := make([]string, 0, len(m.dbInstances))
	for name := range m.dbInstances {
		names = append(names, name)
	}
	sort.Strings(names)
	if m.failFast {
		for i, name := range names {
			if name == "config" {
				copy(names[1:i+1], names[:i])
				names[0] = name
				break
			}
		}
	}
	for _, name := range names {
		config := m.dbInstances[name]
		// The dedicated internationalization store owns its schema and ledger.
		// Never even create the business schema_migrations table in this file,
		// including when SQL migrations were accidentally enabled in YAML.
		if name == "i18n" || config.Name == "i18n" {
			continue
		}
		if !config.Enabled {
			log.Infof("数据源 [%s] SQL迁移未启用，跳过", name)
			continue
		}

		log.Infof("开始执行数据源 [%s] 的SQL迁移...", name)

		if err := m.executeSingleDataSource(config); err != nil {
			log.Errorf("数据源 [%s] SQL迁移失败: %v", name, err)
			totalFailed++
			if m.failFast {
				return err
			}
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
	var migrations []*SQLMigration
	var err error
	if selection, ok := m.languages[config.Name]; ok {
		if err := CheckMigrationDialect(config.Name, selection.dialect, config.DB.Dialector.Name()); err != nil {
			return err
		}
		migrations, err = LoadLanguageMigrations(m.embedFS, m.basePath, config.Name, selection.dialect, selection.language)
	} else {
		migrations, err = m.loadMigrations(migrationPath)
	}
	if err != nil {
		return fmt.Errorf("数据源 [%s] 加载迁移文件失败: %w", config.Name, err)
	}

	if len(migrations) == 0 {
		log.Infof("数据源 [%s] 未找到SQL迁移文件", config.Name)
		return nil
	}

	log.Infof("数据源 [%s] 找到 %d 个SQL迁移文件", config.Name, len(migrations))

	if err := config.DB.AutoMigrate(&SQLMigrationRecord{}); err != nil {
		return fmt.Errorf("数据源 [%s] 创建迁移记录表失败: %w", config.Name, err)
	}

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
			if m.failFast {
				return err
			}
			continue
		}

		// 执行迁移
		if err := m.executeMigration(config.DB, migration, sqlContent, m.steps[config.Name+":"+migration.Version]); err != nil {
			log.Errorf("数据源 [%s] SQL迁移失败 [%s]: %v", config.Name, migration.Version, err)
			failedCount++
			if m.failFast {
				return err
			}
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
	entries, err := fs.ReadDir(m.embedFS, migrationPath)
	if err != nil {
		if isNotExist(err) {
			return nil, nil
		}
		return nil, err
	}
	for _, e := range entries {
		if e.IsDir() {
			return nil, fmt.Errorf("migration directory %s contains subdirectories; explicit language selection is required", migrationPath)
		}
	}
	items, err := readMigrationDirectory(m.embedFS, migrationPath)
	if err != nil {
		return nil, err
	}
	return sortedUniqueMigrations(items)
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
	name := fileName[:len(fileName)-4]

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
func isValidVersion(version string) bool { _, err := numericVersion(version); return err == nil }

// getExecutedVersions 获取已执行的版本
func (m *MultiDataSourceMigrationManager) getExecutedVersions(db *gorm.DB) (map[string]bool, error) {
	var records []SQLMigrationRecord
	if err := db.Select("version").Where(map[string]interface{}{"success": true}).Find(&records).Error; err != nil {
		return nil, err
	}

	versions := make(map[string]bool, len(records))
	for _, record := range records {
		versions[record.Version] = true
	}

	return versions, nil
}

// executeMigration 执行单个SQL迁移
func (m *MultiDataSourceMigrationManager) executeMigration(db *gorm.DB, migration *SQLMigration, sqlContent string, steps ...func(*gorm.DB) error) (err error) {
	start := time.Now()
	defer func() {
		if p := recover(); p != nil {
			err = fmt.Errorf("migration %s panicked: %v", migration.Version, p)
		}
	}()
	statements, splitErr := SplitSQLStatements(sqlContent)
	if splitErr != nil {
		return splitErr
	}
	return db.Transaction(func(tx *gorm.DB) error {
		for _, statement := range statements {
			if strings.TrimSpace(statement) == "" {
				continue
			}
			if err := tx.Exec(statement).Error; err != nil {
				return fmt.Errorf("execute migration %s: %w", migration.Version, err)
			}
		}
		for _, step := range steps {
			if step != nil {
				if err := step(tx); err != nil {
					return fmt.Errorf("migration %s transaction step: %w", migration.Version, err)
				}
			}
		}
		return tx.Create(&SQLMigrationRecord{
			Version: migration.Version, Description: migration.Description, FileName: migration.FileName,
			ExecutedAt: time.Now(), Success: true, ExecutionTime: time.Since(start).Milliseconds(),
		}).Error
	})
}

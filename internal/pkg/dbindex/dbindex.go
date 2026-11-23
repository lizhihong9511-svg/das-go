// Package dbindex 提供跨数据库方言通用的索引创建 / 删除工具。
//
// 背景（各方言 DDL 差异）：
//   - "CREATE [UNIQUE] INDEX IF NOT EXISTS ..."：仅 SQLite 支持。
//     MySQL 会报 1064 语法错误；达梦 DM8 官方语法
//     （CREATE [OR REPLACE] [CLUSTER|NOT PARTIAL][UNIQUE|BITMAP|SPATIAL] INDEX ON ...）
//     没有该子句；SQL Server 同样不支持。
//   - "DROP INDEX IF EXISTS idx"：SQLite / 达梦 DM8 支持（对象不存在不报错）；
//     MySQL / SQL Server 需写成 "DROP INDEX idx ON tbl"。
//
// 因此统一实现为：
//  1. 先查各数据库的系统目录，判断索引是否已存在；
//  2. 不存在再执行各方言通用写法 "CREATE [UNIQUE] INDEX idx ON tbl(cols)"；
//  3. 创建 / 删除发生并发竞态时，按错误特征判断"对象已存在 / 对象不存在"，按幂等成功处理。
//
// 标识符处理：
//   - 传入的表名 / 索引名 / 列名必须匹配 ^[A-Za-z_][A-Za-z0-9_]*$（防止 SQL 注入）；
//   - 通过当前方言的 Dialector.QuoteTo 加引号，保证与 GORM AutoMigrate 建表时的
//     标识符写法一致（MySQL / glebarez-sqlite 用反引号；达梦 DM8 / SQL Server 用双引号）。
package dbindex

import (
	"errors"
	"fmt"
	"regexp"
	"strings"

	"gorm.io/gorm"
)

// errUnsupportedDialect 表示当前方言没有对应的系统目录查询实现。
var errUnsupportedDialect = errors.New("dbindex: unsupported dialect for index catalog query")

// 各驱动 Dialector.Name() 取值。
const (
	dialectMySQL     = "mysql"
	dialectSQLite    = "sqlite"
	dialectDM        = "dm"
	dialectSQLServer = "sqlserver"
)

// identPattern 允许的标识符格式（ASCII 字母、数字、下划线，且不以数字开头）。
var identPattern = regexp.MustCompile(`^[A-Za-z_][A-Za-z0-9_]*$`)

// EnsureUniqueIndex 在 table 上创建唯一索引（幂等）。
//
// index：索引名；columns：索引列（按顺序）。
// 已存在同名索引时直接返回 nil；并发创建导致的"对象已存在"错误同样视为成功。
func EnsureUniqueIndex(db *gorm.DB, table string, index string, columns ...string) error {
	return ensureIndex(db, table, index, true, columns)
}

// EnsureIndex 在 table 上创建普通索引（幂等）。
//
// 用法与 EnsureUniqueIndex 相同，仅唯一性不同。
func EnsureIndex(db *gorm.DB, table string, index string, columns ...string) error {
	return ensureIndex(db, table, index, false, columns)
}

// ensureIndex 索引创建的公共实现。
func ensureIndex(db *gorm.DB, table string, index string, unique bool, columns []string) error {
	if db == nil {
		return fmt.Errorf("dbindex: db is nil")
	}
	if err := validateIdent("table", table); err != nil {
		return err
	}
	if err := validateIdent("index", index); err != nil {
		return err
	}
	if len(columns) == 0 {
		return fmt.Errorf("dbindex: index %s on %s has no column", index, table)
	}
	for _, col := range columns {
		if err := validateIdent("column", col); err != nil {
			return err
		}
	}

	exists, err := indexExists(db, table, index)
	if err != nil {
		// 系统目录查询失败不阻断流程：退化为"直接尝试创建"，
		// 并发竞态由 isAlreadyExists 兜底（视为幂等成功）。
		exists = false
	}
	if exists {
		return nil
	}

	stmt := createIndexSQL(db.Dialector.Name(), dbQuoteFunc(db), table, index, unique, columns)
	if err := db.Exec(stmt).Error; err != nil {
		if isAlreadyExists(err) {
			// 并发下已被其它连接创建，视为幂等成功。
			return nil
		}
		return fmt.Errorf("dbindex: create index %s on %s failed: %w%s",
			index, table, err, diagnoseIndexError(err))
	}
	return nil
}

// diagnoseIndexError 针对常见的索引 DDL 失败补充可读诊断信息。
//
// 目前覆盖 MySQL 1170：TEXT/BLOB 列不能直接作索引键列。
// 根因是 GORM 对"未声明 size 的 string"在 MySQL 上会映射成 longtext，
// 解决办法是给该列声明 size（如 size:191）使其映射为定长 varchar。
func diagnoseIndexError(err error) string {
	if err == nil {
		return ""
	}
	msg := strings.ToLower(err.Error())
	if strings.Contains(msg, "without a key length") || strings.Contains(msg, "error 1170") {
		return " | 提示: 索引列被映射为 TEXT/BLOB 类型（MySQL 对未声明 size 的 string " +
			"会生成 longtext），TEXT/BLOB 不能直接作索引键列；请为该列的 GORM 标签补上 " +
			"size:191（映射为 varchar(191)）后重启，AutoMigrate 会自动 ALTER 修正列类型"
	}
	return ""
}

// createIndexSQL 按当前方言拼装 CREATE INDEX 语句。
//
// 只有 SQLite 原生支持 "IF NOT EXISTS"，其余方言（MySQL / 达梦 DM8 / SQL Server）
// 一律使用不带该子句的标准写法，由 indexExists 做幂等判断。
func createIndexSQL(dialect string, quote func(string) string, table string, index string, unique bool, columns []string) string {
	quotedCols := make([]string, 0, len(columns))
	for _, col := range columns {
		quotedCols = append(quotedCols, quote(col))
	}
	uniqueWord := ""
	if unique {
		uniqueWord = "UNIQUE "
	}

	if dialect == dialectSQLite {
		// SQLite 原生支持 IF NOT EXISTS，作为并发兜底可省掉一次目录查询。
		return fmt.Sprintf("CREATE %sINDEX IF NOT EXISTS %s ON %s(%s)",
			uniqueWord, quote(index), quote(table), strings.Join(quotedCols, ", "))
	}
	return fmt.Sprintf("CREATE %sINDEX %s ON %s(%s)",
		uniqueWord, quote(index), quote(table), strings.Join(quotedCols, ", "))
}

// DropIndexIfExists 删除 table 上的索引（幂等，索引不存在不报错）。
//
// MySQL / SQL Server 需要 "DROP INDEX idx ON tbl"；
// SQLite / 达梦 DM8 使用 "DROP INDEX idx"。
func DropIndexIfExists(db *gorm.DB, table string, index string) error {
	if db == nil {
		return fmt.Errorf("dbindex: db is nil")
	}
	if err := validateIdent("table", table); err != nil {
		return err
	}
	if err := validateIdent("index", index); err != nil {
		return err
	}

	exists, err := indexExists(db, table, index)
	if err != nil {
		// 系统目录查询失败不阻断流程：退化为"直接尝试删除"，
		// 索引本就不存在时由 isNotExists 兜底（视为幂等成功）。
		exists = true
	}
	if !exists {
		return nil
	}

	stmt := dropIndexSQL(db.Dialector.Name(), dbQuoteFunc(db), table, index)
	if err := db.Exec(stmt).Error; err != nil {
		if isNotExists(err) {
			return nil
		}
		return fmt.Errorf("dbindex: drop index %s on %s failed: %w", index, table, err)
	}
	return nil
}

// dropIndexSQL 按当前方言拼装 DROP INDEX 语句。
//
// MySQL / SQL Server 需要 "DROP INDEX idx ON tbl"；
// SQLite / 达梦 DM8 使用 "DROP INDEX idx"。
func dropIndexSQL(dialect string, quote func(string) string, table string, index string) string {
	switch dialect {
	case dialectMySQL, dialectSQLServer:
		return fmt.Sprintf("DROP INDEX %s ON %s", quote(index), quote(table))
	default:
		return fmt.Sprintf("DROP INDEX %s", quote(index))
	}
}

// dbQuoteFunc 返回使用当前方言引号规则包裹标识符的函数。
func dbQuoteFunc(db *gorm.DB) func(string) string {
	return func(name string) string {
		return quoteIdent(db, name)
	}
}

// indexExists 查询各数据库系统目录，判断索引是否存在。
//
// 查询失败时返回错误，由调用方退化为"直接尝试建/删索引"，
// 幂等性由错误特征（已存在 / 不存在）兜底。
func indexExists(db *gorm.DB, table string, index string) (bool, error) {
	var count int64
	var err error

	switch db.Dialector.Name() {
	case dialectSQLite:
		// SQLite 索引名 schema-wide 唯一，按名字查即可。
		err = db.Raw("SELECT COUNT(*) FROM sqlite_master WHERE type = 'index' AND name = ?", index).
			Row().Scan(&count)
	case dialectMySQL:
		err = db.Raw("SELECT COUNT(*) FROM information_schema.statistics "+
			"WHERE table_schema = DATABASE() AND table_name = ? AND index_name = ?", table, index).
			Row().Scan(&count)
	case dialectDM:
		// 达梦未加引号的标识符按大写存储；这里两边统一 UPPER 后比较，
		// 兼容 CASE_SENSITIVE = 0（默认）与 = 1 两种配置。
		err = db.Raw("SELECT COUNT(*) FROM USER_INDEXES "+
			"WHERE UPPER(INDEX_NAME) = UPPER(?) AND UPPER(TABLE_NAME) = UPPER(?)", index, table).
			Row().Scan(&count)
	case dialectSQLServer:
		err = db.Raw("SELECT COUNT(*) FROM sys.indexes i "+
			"JOIN sys.objects o ON o.object_id = i.object_id "+
			"WHERE i.name = ? AND o.name = ?", index, table).
			Row().Scan(&count)
	default:
		// 未知方言：无法查系统目录，交由调用方直接尝试建/删索引。
		return false, errUnsupportedDialect
	}

	if err != nil {
		return false, fmt.Errorf("dbindex: check index %s on %s failed: %w", index, table, err)
	}
	return count > 0, nil
}

// quoteIdent 使用当前方言的引号规则包裹标识符。
func quoteIdent(db *gorm.DB, name string) string {
	var builder strings.Builder
	db.Dialector.QuoteTo(&builder, name)
	return builder.String()
}

// validateIdent 校验标识符合法性（同时避免 SQL 注入）。
func validateIdent(kind string, name string) error {
	if !identPattern.MatchString(name) {
		return fmt.Errorf("dbindex: invalid %s identifier %q (want [A-Za-z_][A-Za-z0-9_]*)", kind, name)
	}
	return nil
}

// isAlreadyExists 判断错误是否为"索引 / 对象已存在"。
func isAlreadyExists(err error) bool {
	if err == nil {
		return false
	}
	msg := strings.ToLower(err.Error())
	for _, key := range []string{
		"already exists",
		"already an index named",
		"already in use",
		"duplicate key name",
		"ora-01408",
		"已存在",
	} {
		if strings.Contains(msg, key) {
			return true
		}
	}
	return false
}

// isNotExists 判断错误是否为"索引 / 对象不存在"。
func isNotExists(err error) bool {
	if err == nil {
		return false
	}
	msg := strings.ToLower(err.Error())
	for _, key := range []string{
		"does not exist",
		"doesn't exist",
		"cannot find the index",
		"42s02",
		"不存在",
	} {
		if strings.Contains(msg, key) {
			return true
		}
	}
	return false
}

// Package dbutil 提供跨数据库方言通用的 SQL 片段构造工具。
//
// 背景（各方言对标识符引号的处理差异）：
//   - MySQL（默认 sql_mode，不含 ANSI_QUOTES）：双引号包裹的是字符串常量，
//     只有反引号才能把 type / model / date 这类关键字当作标识符使用；
//     写成 "type" 时 MySQL 会把它当成字符串 'type'，扫进 int64 字段会报
//     "converting driver.Value type []uint8 to a int64: invalid syntax"；
//   - SQLite（glebarez/sqlite）：反引号；
//   - 达梦 DM8（godoes/gorm-dameng）：双引号；
//   - SQL Server（gorm.io/driver/sqlserver）：双引号。
//
// 因此凡是手写 SQL 片段（Select 列清单、Where 条件、Order 排序）中出现
// 保留字列名时，都必须按当前方言动态加引号，不能硬编码双引号。
//
// 用法：
//
//	db.Select(dbutil.Quote(db, "type") + ", name")
//	db.Where(dbutil.Quote(db, "type")+" = ?", v)
package dbutil

import (
	"strings"

	"gorm.io/gorm"
)

// Quote 按当前方言的引号规则包裹标识符（列名 / 表名 / 别名）。
//
// db 为 nil 时原样返回 name，避免 panic。
func Quote(db *gorm.DB, name string) string {
	if db == nil || db.Dialector == nil {
		return name
	}
	var builder strings.Builder
	db.Dialector.QuoteTo(&builder, name)
	return builder.String()
}

// QuoteAll 按当前方言加引号并用逗号连接多个标识符。
func QuoteAll(db *gorm.DB, names ...string) string {
	quoted := make([]string, 0, len(names))
	for _, name := range names {
		quoted = append(quoted, Quote(db, name))
	}
	return strings.Join(quoted, ", ")
}

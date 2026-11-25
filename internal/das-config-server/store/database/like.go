package database

import (
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

// likeAny 保留已有 LIKE 模式的反斜杠转义规则。columns 仅传仓储中固定的列名。
func likeAny(db *gorm.DB, pattern string, columns ...string) clause.Expression {
	sql := "? LIKE ? ESCAPE '\\'"
	if db.Dialector.Name() == "mysql" {
		// 十六进制字面量在 MySQL 的两种反斜杠 SQL 模式下都表示一个反斜杠。
		sql = "? LIKE ? ESCAPE X'5C'"
	}

	conditions := make([]clause.Expression, 0, len(columns))
	for _, column := range columns {
		conditions = append(conditions, clause.Expr{
			SQL:  sql,
			Vars: []any{clause.Column{Name: column, Raw: true}, pattern},
		})
	}
	if len(conditions) == 1 {
		return conditions[0]
	}
	return clause.Or(conditions...)
}

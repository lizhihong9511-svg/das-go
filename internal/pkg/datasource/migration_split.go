package datasource

import (
	"fmt"
	"strings"
)

// SplitSQLStatements handles quoted literals/identifiers and comments. It does
// not implement a procedural SQL grammar (e.g. CREATE TRIGGER bodies).
func SplitSQLStatements(sql string) ([]string, error) {
	sql = strings.TrimPrefix(sql, "\ufeff")
	result := []string{}
	var current strings.Builder
	for i := 0; i < len(sql); {
		if strings.HasPrefix(sql[i:], "--") || strings.HasPrefix(sql[i:], "//") {
			for i < len(sql) && sql[i] != '\n' {
				i++
			}
			current.WriteByte('\n')
			continue
		}
		if strings.HasPrefix(sql[i:], "/*") {
			end := strings.Index(sql[i+2:], "*/")
			if end < 0 {
				return nil, fmt.Errorf("unterminated SQL comment")
			}
			i += end + 4
			current.WriteByte(' ')
			continue
		}
		c := sql[i]
		if c == '\'' || c == '"' || c == '`' || c == '[' {
			end := c
			if c == '[' {
				end = ']'
			}
			current.WriteByte(c)
			i++
			closed := false
			for i < len(sql) {
				c = sql[i]
				current.WriteByte(c)
				i++
				if c == end {
					if i < len(sql) && sql[i] == end {
						current.WriteByte(sql[i])
						i++
						continue
					}
					closed = true
					break
				}
			}
			if !closed {
				return nil, fmt.Errorf("unterminated SQL quote")
			}
			continue
		}
		if c == ';' {
			if s := strings.TrimSpace(current.String()); s != "" {
				result = append(result, s)
			}
			current.Reset()
			i++
			continue
		}
		current.WriteByte(c)
		i++
	}
	if s := strings.TrimSpace(current.String()); s != "" {
		result = append(result, s)
	}
	return result, nil
}

package service

import (
	"reflect"
	"strings"
	"testing"
)

// TestOperatorFilter 操作人筛选：系统身份走 OR 双条件，真实用户名保持纯 LIKE。
func TestOperatorFilter(t *testing.T) {
	dispatch := []string{"@@DISPATCH@@"}
	cases := []struct {
		name     string
		keyword  string
		wantCond string
		wantArgs []any
	}{
		{
			name:     "中文全名",
			keyword:  "智能调度服务",
			wantCond: "(operator LIKE ? OR operator IN ?)",
			wantArgs: []any{"%智能调度服务%", dispatch},
		},
		{
			name:     "中文片段",
			keyword:  "调度",
			wantCond: "(operator LIKE ? OR operator IN ?)",
			wantArgs: []any{"%调度%", dispatch},
		},
		{
			name:     "英文片段",
			keyword:  "Intelligent",
			wantCond: "(operator LIKE ? OR operator IN ?)",
			wantArgs: []any{"%Intelligent%", dispatch},
		},
		{
			name:     "标识",
			keyword:  "@@DISPATCH@@",
			wantCond: "(operator LIKE ? OR operator IN ?)",
			wantArgs: []any{"%@@DISPATCH@@%", dispatch},
		},
		{
			name:     "真实用户名",
			keyword:  "Admin",
			wantCond: "operator LIKE ?",
			wantArgs: []any{"%Admin%"},
		},
		{
			name:     "首尾空白被裁掉",
			keyword:  "  调度  ",
			wantCond: "(operator LIKE ? OR operator IN ?)",
			wantArgs: []any{"%调度%", dispatch},
		},
	}
	for _, c := range cases {
		cond, args := operatorFilter(c.keyword)
		if cond != c.wantCond {
			t.Errorf("%s: cond = %q, want %q", c.name, cond, c.wantCond)
			continue
		}
		if !reflect.DeepEqual(args, c.wantArgs) {
			t.Errorf("%s: args = %#v, want %#v", c.name, args, c.wantArgs)
		}
	}
}

// TestOperatorFilterParenthesized 含 OR 的条件必须整体加括号，
// 否则与时间、区域等条件 AND 串联时，OR 会越界导致筛选与分页总数不一致。
func TestOperatorFilterParenthesized(t *testing.T) {
	for _, keyword := range []string{"智能调度服务", "调度", "Intelligent", "@@DISPATCH@@"} {
		cond, _ := operatorFilter(keyword)
		if !strings.HasPrefix(cond, "(") || !strings.HasSuffix(cond, ")") {
			t.Errorf("keyword=%q: 含 OR 的条件缺少整体括号: %q", keyword, cond)
		}
	}
}
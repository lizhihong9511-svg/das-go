package common

import (
	"reflect"
	"testing"
)

// TestCanonicalSystemOperator 落库归一化：三种表示都收敛成标识，真实用户名不动。
func TestCanonicalSystemOperator(t *testing.T) {
	cases := []struct {
		name  string
		input string
		want  string
	}{
		{"标识原样", "@@DISPATCH@@", "@@DISPATCH@@"},
		{"中文名转标识", "智能调度服务", "@@DISPATCH@@"},
		{"英文名转标识", "Intelligent dispatch service", "@@DISPATCH@@"},
		{"英文名大小写不敏感", "intelligent dispatch service", "@@DISPATCH@@"},
		{"黑启动", "黑启动服务", "@@BLACK_START@@"},
		{"真实用户名不动", "Admin", "Admin"},
		{"中文真实用户名不动", "张三", "张三"},
		{"空值", "", ""},
	}
	for _, c := range cases {
		if got := CanonicalSystemOperator(c.input); got != c.want {
			t.Errorf("%s: CanonicalSystemOperator(%q) = %q, want %q", c.name, c.input, got, c.want)
		}
	}
}

// TestSystemOperatorChineseByCode 只认标识：保证 GetOperator 语义与改造前完全一致。
func TestSystemOperatorChineseByCode(t *testing.T) {
	cases := []struct {
		name  string
		input string
		want  string
	}{
		{"标识转中文", "@@DISPATCH@@", "智能调度服务"},
		{"联动操作", "@@JOINCTRL@@", "联动操作"},
		{"真实用户名", "Admin", "Admin"},
		{"已是中文名不再改写", "智能调度服务", "智能调度服务"},
		{"空值", "", ""},
	}
	for _, c := range cases {
		if got := SystemOperatorChineseByCode(c.input); got != c.want {
			t.Errorf("%s: SystemOperatorChineseByCode(%q) = %q, want %q", c.name, c.input, got, c.want)
		}
	}
}

// TestSystemOperatorEnglish 展示翻译：中英文键、标识键都能取到英文名。
func TestSystemOperatorEnglish(t *testing.T) {
	for _, input := range []string{"@@DISPATCH@@", "智能调度服务", "Intelligent dispatch service"} {
		en, ok := SystemOperatorEnglish(input)
		if !ok || en != "Intelligent dispatch service" {
			t.Errorf("SystemOperatorEnglish(%q) = (%q, %v), want (Intelligent dispatch service, true)", input, en, ok)
		}
	}
	if en, ok := SystemOperatorEnglish("Admin"); ok || en != "" {
		t.Errorf("真实用户名不应命中词典，got (%q, %v)", en, ok)
	}
}

// TestSystemOperatorCodesByKeyword 查询扩展：中文/中文片段/英文/英文片段/标识 都能扩出候选。
func TestSystemOperatorCodesByKeyword(t *testing.T) {
	dispatch := []string{"@@DISPATCH@@"}
	cases := []struct {
		name    string
		keyword string
		want    []string
	}{
		{"中文全名", "智能调度服务", dispatch},
		{"中文片段", "调度", dispatch},
		{"英文全名", "Intelligent dispatch service", dispatch},
		{"英文片段小写", "dispatch", dispatch},
		{"英文片段大写", "DISPATCH", dispatch},
		{"标识", "@@DISPATCH@@", dispatch},
		{"真实用户名无候选", "Admin", nil},
		{"空关键词", "", nil},
	}
	for _, c := range cases {
		got := SystemOperatorCodesByKeyword(c.keyword)
		if !reflect.DeepEqual(got, c.want) {
			t.Errorf("%s: SystemOperatorCodesByKeyword(%q) = %v, want %v", c.name, c.keyword, got, c.want)
		}
	}
}

// TestSystemOperatorsCodeUnique 防止新增身份时复制粘贴出重复标识/重复中文名。
func TestSystemOperatorsCodeUnique(t *testing.T) {
	codes := make(map[string]struct{}, len(SystemOperators))
	zhs := make(map[string]struct{}, len(SystemOperators))
	for _, o := range SystemOperators {
		if _, ok := codes[o.Code]; ok {
			t.Errorf("标识重复: %s", o.Code)
		}
		if _, ok := zhs[o.Zh]; ok {
			t.Errorf("中文名重复: %s", o.Zh)
		}
		if o.Code == "" || o.Zh == "" || o.En == "" {
			t.Errorf("系统操作者字段不完整: %+v", o)
		}
		codes[o.Code] = struct{}{}
		zhs[o.Zh] = struct{}{}
	}
}

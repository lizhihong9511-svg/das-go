package service

import (
	"testing"

	"git.utapp.cn/das-go/internal/das-config-server/api/history"
	"git.utapp.cn/das-go/internal/pkg/locale"
)

// TestOperateTypeDescI18n 事件类型：中文界面保持原中文，英文界面输出英文。
func TestOperateTypeDescI18n(t *testing.T) {
	cases := []struct {
		name       string
		operateTyp int
		zh, en     string
	}{
		{"直控预置", int(history.YKDirectSelect), "直控预置", "Direct control preset"},
		{"直控执行", int(history.YKDirectExecute), "直控执行", "Direct control execute"},
		{"选控预置", int(history.YKSelect), "选控预置", "Selective control preset"},
		{"人工置数", int(history.Manset), "人工置数", "Manual set"},
		{"总召遥信", int(history.CALLYx), "总召遥信", "General interrogation (YX)"},
		{"用户管理", int(history.UserMgr), "用户管理", "User management"},
		{"未知类型", 999, "未知操作类型", "Unknown operation type"},
	}
	for _, c := range cases {
		if got := operateTypeDesc(locale.Chinese, c.operateTyp); got != c.zh {
			t.Errorf("%s 中文 = %q, want %q", c.name, got, c.zh)
		}
		if got := operateTypeDesc(locale.English, c.operateTyp); got != c.en {
			t.Errorf("%s 英文 = %q, want %q", c.name, got, c.en)
		}
	}
}

// TestOperateResultDescI18n 操作结果：四种状态的中英文。
func TestOperateResultDescI18n(t *testing.T) {
	cases := []struct {
		result int
		zh, en string
	}{
		{int(history.Request), "请求", "Requested"},
		{int(history.Failed), "失败", "Failed"},
		{int(history.Success), "成功", "Succeeded"},
		{int(history.Timeout), "超时", "Timeout"},
		{99, "未知操作结果", "Unknown operation result"},
	}
	for _, c := range cases {
		if got := operateResultDesc(locale.Chinese, c.result); got != c.zh {
			t.Errorf("result=%d 中文 = %q, want %q", c.result, got, c.zh)
		}
		if got := operateResultDesc(locale.English, c.result); got != c.en {
			t.Errorf("result=%d 英文 = %q, want %q", c.result, got, c.en)
		}
	}
}

// TestLocalizeOperateContent 操作详情：中文原样返回，英文按 "类型[:术语]-结果" 还原。
func TestLocalizeOperateContent(t *testing.T) {
	cases := []struct {
		name    string
		content string
		typ     int
		result  int
		wantEN  string
	}{
		{
			name:    "无遥控数据",
			content: "直控预置-失败",
			typ:     int(history.YKDirectSelect),
			result:  int(history.Failed),
			wantEN:  "Direct control preset-Failed",
		},
		{
			name:    "含已知术语控合",
			content: "直控预置:控合-成功",
			typ:     int(history.YKDirectSelect),
			result:  int(history.Success),
			wantEN:  "Direct control preset:Close-Succeeded",
		},
		{
			name:    "含已知术语控分",
			content: "选控执行:控分-超时",
			typ:     int(history.YKExecute),
			result:  int(history.Timeout),
			wantEN:  "Selective control execute:Open-Timeout",
		},
		{
			name:    "自定义术语保持原样",
			content: "直控预置:合闸-成功",
			typ:     int(history.YKDirectSelect),
			result:  int(history.Success),
			wantEN:  "Direct control preset:合闸-Succeeded",
		},
		{
			name:    "结构不符时整体不翻译",
			content: "用户自定义内容",
			typ:     int(history.YKDirectSelect),
			result:  int(history.Success),
			wantEN:  "用户自定义内容",
		},
		{
			name:    "空内容",
			content: "",
			typ:     int(history.YKDirectSelect),
			result:  int(history.Success),
			wantEN:  "",
		},
	}
	for _, c := range cases {
		if got := localizeOperateContent(locale.Chinese, c.content, c.typ, c.result); got != c.content {
			t.Errorf("%s 中文 = %q, want %q", c.name, got, c.content)
		}
		if got := localizeOperateContent(locale.English, c.content, c.typ, c.result); got != c.wantEN {
			t.Errorf("%s 英文 = %q, want %q", c.name, got, c.wantEN)
		}
	}
}

// TestLocalizeOperator 操作人：系统身份中文/原始标识都输出英文，真实用户名原样返回。
func TestLocalizeOperator(t *testing.T) {
	cases := []struct {
		name     string
		operator string
		wantEN   string
	}{
		{"落库中文-智能调度", "智能调度服务", "Intelligent dispatch service"},
		{"原始标识-智能调度", "@@DISPATCH@@", "Intelligent dispatch service"},
		{"落库中文-联动", "联动操作", "Linkage operation"},
		{"落库中文-黑启动", "黑启动服务", "Black start service"},
		{"真实用户名", "Admin", "Admin"},
		{"空操作人", "", ""},
	}
	for _, c := range cases {
		// 中文界面不改写，操作系统用户名与系统身份均保持库中值
		if got := localizeOperator(locale.Chinese, c.operator); got != c.operator {
			t.Errorf("%s 中文 = %q, want %q", c.name, got, c.operator)
		}
		if got := localizeOperator(locale.English, c.operator); got != c.wantEN {
			t.Errorf("%s 英文 = %q, want %q", c.name, got, c.wantEN)
		}
	}
}

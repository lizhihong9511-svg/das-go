package service

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"git.utapp.cn/das-go/internal/pkg/locale"
	"github.com/gin-gonic/gin"
)

// testContextWithLang 构造带请求语言的 Gin 上下文，用于校验导入写入的文案。
func testContextWithLang(t *testing.T, lang string) *gin.Context {
	t.Helper()
	gin.SetMode(gin.TestMode)
	req := httptest.NewRequest(http.MethodPost, "/", nil)
	req = req.WithContext(locale.WithLanguage(req.Context(), lang))
	c, _ := gin.CreateTestContext(httptest.NewRecorder())
	c.Request = req
	return c
}

func TestImportText(t *testing.T) {
	cases := []struct {
		name string
		lang string
		want string
	}{
		{name: "中文请求取中文文案", lang: locale.Chinese, want: "用户计量箱-"},
		{name: "英文请求取英文文案", lang: locale.English, want: "User Meter Box-"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			got := importText(testContextWithLang(t, c.lang), "用户计量箱-", "User Meter Box-")
			if got != c.want {
				t.Fatalf("importText()=%q, want %q", got, c.want)
			}
		})
	}
}

func TestGraphImportPrefix(t *testing.T) {
	const fileName = "feeder.cim"
	if got := graphImportPrefix(testContextWithLang(t, locale.Chinese), fileName); got != "自动成图-"+fileName {
		t.Fatalf("中文前缀=%q", got)
	}
	if got := graphImportPrefix(testContextWithLang(t, locale.English), fileName); got != "AutoGraph-"+fileName {
		t.Fatalf("英文前缀=%q", got)
	}
}

func TestAssetImportPrefix(t *testing.T) {
	if got := assetImportPrefix(testContextWithLang(t, locale.Chinese), "一号台区"); got != "收资导入-一号台区" {
		t.Fatalf("中文前缀=%q", got)
	}
	if got := assetImportPrefix(testContextWithLang(t, locale.English), "一号台区"); got != "DataCollection-一号台区" {
		t.Fatalf("英文前缀=%q", got)
	}
	// 变压器未关联台区时用占位名兜底，中文界面不允许出现英文占位名。
	if got := assetImportPrefix(testContextWithLang(t, locale.Chinese), "  "); got != "收资导入-缺失台区" {
		t.Fatalf("中文占位前缀=%q", got)
	}
	if got := assetImportPrefix(testContextWithLang(t, locale.English), ""); got != "DataCollection-MissingRadioArea" {
		t.Fatalf("英文占位前缀=%q", got)
	}
}

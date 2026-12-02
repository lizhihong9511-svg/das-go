package utils

import (
	"net/http/httptest"
	"strings"
	"testing"

	"git.utapp.cn/das-go/internal/pkg/locale"
	"github.com/gin-gonic/gin"
	"github.com/xuri/excelize/v2"
)

type demoRow struct {
	Name string
	Type string
}

func newLangContext(lang string) (*gin.Context, *httptest.ResponseRecorder) {
	rec := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(rec)
	req := httptest.NewRequest("GET", "/excelExport", nil)
	req = req.WithContext(locale.WithLanguage(req.Context(), lang))
	req.Header.Set(locale.HeaderLanguage, lang)
	c.Request = req
	return c, rec
}

func TestLocalizeExcelText(t *testing.T) {
	cases := []struct {
		in, lang, want string
	}{
		{"名称", locale.English, "Name"},
		{"台区数据", locale.English, "Radio Area Data"},
		{"*设备类型", locale.English, "*Device Category"},
		{"MRID", locale.English, "MRID"},
		{"未收录的列", locale.English, "未收录的列"},
		{"名称", locale.Chinese, "名称"},
	}
	for _, c := range cases {
		if got := LocalizeExcelText(c.in, c.lang); got != c.want {
			t.Errorf("LocalizeExcelText(%q,%q)=%q, want %q", c.in, c.lang, got, c.want)
		}
	}
}

func TestExcelExportEnglish(t *testing.T) {
	cfg := &ExcelConfig{
		SheetName: "台区数据",
		Headers: []ExcelHeader{
			{Field: "Name", Title: "名称", Width: 20},
			{Field: "Type", Title: "类型", Width: 10},
		},
	}
	ctx, rec := newLangContext(locale.English)
	if err := NewExcelUtil(cfg).Export(ctx, []demoRow{{Name: "台区A", Type: "公变"}}, "RadioArea_20261201.xlsx"); err != nil {
		t.Fatalf("export: %v", err)
	}

	if cd := rec.Header().Get("Content-Disposition"); !strings.Contains(cd, "filename*=UTF-8''RadioArea_20261201.xlsx") {
		t.Errorf("unexpected Content-Disposition: %s", cd)
	}
	if cfg.Headers[0].Title != "名称" || cfg.SheetName != "台区数据" {
		t.Fatalf("source config mutated: %+v", cfg)
	}

	f, err := excelize.OpenReader(rec.Body)
	if err != nil {
		t.Fatalf("open exported excel: %v", err)
	}
	defer f.Close()

	if sheets := f.GetSheetList(); len(sheets) != 1 || sheets[0] != "Radio Area Data" {
		t.Fatalf("unexpected sheets: %v", sheets)
	}
	for cell, want := range map[string]string{"A1": "Name", "B1": "Type", "A2": "台区A", "B2": "公变"} {
		got, err := f.GetCellValue("Radio Area Data", cell)
		if err != nil {
			t.Fatalf("read %s: %v", cell, err)
		}
		if got != want {
			t.Errorf("cell %s = %q, want %q", cell, got, want)
		}
	}
}

func TestExcelImportAcceptsEnglishHeaders(t *testing.T) {
	cfg := &ExcelConfig{
		SheetName: "台区数据",
		Headers: []ExcelHeader{
			{Field: "Name", Title: "名称", Required: true},
			{Field: "Type", Title: "类型"},
		},
	}
	ctx, rec := newLangContext(locale.English)
	// 先按英文界面导出模板
	if err := NewExcelUtil(cfg).Export(ctx, []demoRow{{Name: "台区A", Type: "公变"}}, "x.xlsx"); err != nil {
		t.Fatalf("export: %v", err)
	}
	// 再用同一份配置导入，中英文表头/工作表名都应被接受
	u := NewExcelUtil(cfg)
	f, err := excelize.OpenReader(rec.Body)
	if err != nil {
		t.Fatalf("open: %v", err)
	}
	defer f.Close()

	rows, err := f.GetRows(pickSheetName(f, u.config.SheetName))
	if err != nil {
		t.Fatalf("get rows: %v", err)
	}
	if err := u.validateHeaders(rows[0]); err != nil {
		t.Fatalf("english header rejected: %v", err)
	}
	if err := u.validateHeaders([]string{"名称", "类型"}); err != nil {
		t.Fatalf("chinese header rejected: %v", err)
	}
	if err := u.validateHeaders([]string{"Name", "Wrong"}); err == nil {
		t.Fatal("unrelated header should be rejected")
	}
}

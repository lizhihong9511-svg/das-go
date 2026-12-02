package utils

import (
	"strings"
	"testing"

	"git.utapp.cn/das-go/internal/pkg/locale"
)

func TestDatedExportFileName(t *testing.T) {
	zhCtx, _ := newLangContext(locale.Chinese)
	zhName := DatedExportFileName(zhCtx, "台区", "RadioArea")
	if !strings.HasPrefix(zhName, "台区_") || !strings.HasSuffix(zhName, ".xlsx") {
		t.Fatalf("中文默认文件名=%q", zhName)
	}

	enCtx, _ := newLangContext(locale.English)
	enName := DatedExportFileName(enCtx, "台区", "RadioArea")
	if !strings.HasPrefix(enName, "RadioArea_") || !strings.HasSuffix(enName, ".xlsx") {
		t.Fatalf("英文默认文件名=%q", enName)
	}
	if strings.ContainsAny(enName, "台区") {
		t.Fatalf("英文界面不应出现中文文件名=%q", enName)
	}
}

func TestDatedExportFileNameFrontendNameWins(t *testing.T) {
	c, _ := newLangContext(locale.English)
	c.Request.URL.RawQuery = "fileName=MyExport&fileType=csv"
	if got := DatedExportFileName(c, "台区", "RadioArea"); got != "MyExport.csv" {
		t.Fatalf("前端指定文件名=%q, want MyExport.csv", got)
	}

	c2, _ := newLangContext(locale.English)
	c2.Request.URL.RawQuery = "fileName=MyExport.xlsx"
	if got := DatedExportFileName(c2, "台区", "RadioArea"); got != "MyExport.xlsx" {
		t.Fatalf("带扩展名的前端文件名=%q, want MyExport.xlsx", got)
	}
}

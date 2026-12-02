package utils

import (
	"fmt"
	"path/filepath"
	"strings"
	"time"

	"git.utapp.cn/das-go/internal/pkg/locale"
	"github.com/gin-gonic/gin"
)

// DefaultExportFileType 导出文件的默认扩展名。
const DefaultExportFileType = "xlsx"

// ResolveExportFileName 统一解析导出文件名，供各 excelExport 接口共用。
//
// 命名权归属（与馈线导出的既有约定保持一致）：
//  1. 前端传了 fileName：完全尊重前端（界面语言由前端决定），后端只补扩展名；
//  2. 前端没传：按请求语言（lang 头 / Accept-Language，由 locale 中间件写入 ctx）
//     取中文或英文默认名，并补时间戳。
//
// 扩展名来源：fileType 优先，缺省 xlsx，并纠正前端常见的 "xslx"/"xsl" 拼写。
func ResolveExportFileName(c *gin.Context, zhName, enName string) string {
	if name := strings.TrimSpace(c.Query("fileName")); name != "" {
		// 前端已带扩展名时不再叠加，避免出现 "xxx.xlsx.xlsx"
		if filepath.Ext(name) != "" {
			return name
		}
		return name + "." + NormalizeExportFileType(c.Query("fileType"))
	}
	return LocalizedExportFileName(locale.FromContext(c), zhName, enName, c.Query("fileType"))
}

// LocalizedExportFileName 无前端文件名时的兜底：按语言选基名，补时间戳与扩展名。
func LocalizedExportFileName(lang, zhName, enName, fileType string) string {
	base := strings.TrimSpace(zhName)
	if strings.EqualFold(strings.TrimSpace(lang), locale.English) {
		base = strings.TrimSpace(enName)
	}
	if base == "" {
		base = "export"
	}
	// 基名自带扩展名时原样返回，便于调用方自行拼好日期
	if filepath.Ext(base) != "" {
		return base
	}
	return fmt.Sprintf("%s-%s.%s", base, time.Now().Format("20060102150405"), NormalizeExportFileType(fileType))
}

// DatedExportFileName 生成带日期戳的默认导出文件名（中文界面 zhBase_日期，英文界面 enBase_日期）。
//
// 前端传了 fileName 时仍以前端为准，扩展名取 fileType，见 ResolveExportFileName。
// 供各 excelExport 接口替换“if fileName == \"\" 就写中文名”的旧写法。
func DatedExportFileName(c *gin.Context, zhBase, enBase string) string {
	date := time.Now().Format("20060102")
	return ResolveExportFileName(c,
		fmt.Sprintf("%s_%s.xlsx", zhBase, date),
		fmt.Sprintf("%s_%s.xlsx", enBase, date))
}

// NormalizeExportFileNameExtension 修正导出文件名的扩展名：
// 空名给出带时间戳的默认名，缺扩展名补 .xlsx，纠正 xslx / xsl 拼写。
func NormalizeExportFileNameExtension(fileName string) string {
	fileName = strings.TrimSpace(fileName)
	if fileName == "" {
		return fmt.Sprintf("export_%s.%s", time.Now().Format("20060102_150405"), DefaultExportFileType)
	}
	ext := strings.ToLower(filepath.Ext(fileName))
	if ext == "" {
		return fileName + "." + DefaultExportFileType
	}
	// 只修正已知拼写，未知扩展名保持原样，避免把 txt/pdf 等改成 xlsx
	var fixed string
	switch ext {
	case ".xslx":
		fixed = ".xlsx"
	case ".xsl":
		fixed = ".xls"
	default:
		return fileName
	}
	return strings.TrimSuffix(fileName, filepath.Ext(fileName)) + fixed
}

// NormalizeExportFileType 归一化导出扩展名，容错前端拼写。
func NormalizeExportFileType(fileType string) string {
	switch strings.ToLower(strings.TrimPrefix(strings.TrimSpace(fileType), ".")) {
	case "csv":
		return "csv"
	case "xls", "xsl":
		return "xls"
	case "xlsx", "xslx":
		return "xlsx"
	default:
		return DefaultExportFileType
	}
}

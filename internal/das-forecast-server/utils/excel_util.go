package utils

import (
	"encoding/json"
	"fmt"
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/errors"
	"github.com/gin-gonic/gin"
	"github.com/xuri/excelize/v2"
	"math"
	"mime/multipart"
	"path/filepath"
	"reflect"
	"strconv"
	"strings"
	"time"
)

// ExcelConfig Excel 配置
type ExcelConfig struct {
	SheetName    string        // 工作表名称
	Headers      []ExcelHeader // 表头配置
	DataStartRow int           // 数据起始行（默认2）
	AutoFilter   bool          // 是否启用自动筛选
	FreezePane   string        // 冻结窗口，如 "A2"
}

// ExcelHeader 表头配置
type ExcelHeader struct {
	Field     string      // 字段名（对应结构体字段）
	Title     string      // 表头名称
	Width     float64     // 列宽
	Required  bool        // 是否必填（导入时验证）
	MaxLength int         // 最大长度（导入时验证）
	Regex     string      // 正则表达式验证
	Default   interface{} // 默认值
}

// ExcelUtil Excel 工具类
type ExcelUtil struct {
	config *ExcelConfig
}

// NewExcelUtil 创建 Excel 工具实例
func NewExcelUtil(config *ExcelConfig) *ExcelUtil {
	if config.SheetName == "" {
		config.SheetName = "Sheet1"
	}
	if config.DataStartRow == 0 {
		config.DataStartRow = 2
	}
	return &ExcelUtil{config: config}
}

// ==================== 导出相关方法 ====================

// Export 导出 Excel 文件
func (u *ExcelUtil) Export(c *gin.Context, data interface{}, filename string) error {
	// 创建 Excel 文件
	f := excelize.NewFile()
	defer f.Close()

	// 设置工作表名称
	f.SetSheetName("Sheet1", u.config.SheetName)

	// 写入表头
	if err := u.writeHeaders(f); err != nil {
		return fmt.Errorf("写入表头失败: %w", err)
	}

	// 写入数据
	if err := u.writeData(f, data); err != nil {
		return fmt.Errorf("写入数据失败: %w", err)
	}

	// 设置自动筛选
	if u.config.AutoFilter {
		lastCol := string(rune('A' + len(u.config.Headers) - 1))
		f.AutoFilter(u.config.SheetName, fmt.Sprintf("A1:%s1", lastCol), []excelize.AutoFilterOptions{})
	}

	// 冻结窗口
	if u.config.FreezePane != "" {
		f.SetPanes(u.config.SheetName, &excelize.Panes{
			Freeze:      true,
			Split:       false,
			XSplit:      0,
			YSplit:      1,
			TopLeftCell: u.config.FreezePane,
			ActivePane:  "bottomLeft",
		})
	}

	// 设置响应头
	if filename == "" {
		filename = fmt.Sprintf("export_%s.xlsx", time.Now().Format("20060102_150405"))
	}
	c.Header("Content-Type", "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet")
	c.Header("Content-Disposition", fmt.Sprintf("attachment; filename=%s", filename))
	c.Header("Content-Transfer-Encoding", "binary")

	// 写入响应
	if err := f.Write(c.Writer); err != nil {
		return fmt.Errorf("写入响应失败: %w", err)
	}

	return nil
}

// 写入表头
func (u *ExcelUtil) writeHeaders(f *excelize.File) error {
	// 创建表头样式
	headerStyle, err := f.NewStyle(&excelize.Style{
		Font: &excelize.Font{
			Bold:  true,
			Size:  12,
			Color: "#FFFFFF",
		},
		Fill: excelize.Fill{
			Type:    "pattern",
			Color:   []string{"#4472C4"},
			Pattern: 1,
		},
		Border: []excelize.Border{
			{Type: "left", Color: "#FFFFFF", Style: 1},
			{Type: "top", Color: "#FFFFFF", Style: 1},
			{Type: "bottom", Color: "#FFFFFF", Style: 1},
			{Type: "right", Color: "#FFFFFF", Style: 1},
		},
		Alignment: &excelize.Alignment{
			Horizontal: "center",
			Vertical:   "center",
		},
	})
	if err != nil {
		return err
	}

	// 写入表头
	for i, header := range u.config.Headers {
		cell := getColumnLetter(i+1) + "1"
		f.SetCellValue(u.config.SheetName, cell, header.Title)
		f.SetCellStyle(u.config.SheetName, cell, cell, headerStyle)

		// 设置列宽
		if header.Width > 0 {
			colLetter := string(rune('A' + i))
			f.SetColWidth(u.config.SheetName, colLetter, colLetter, header.Width)
		}
	}

	return nil
}

// getColumnLetter 将列索引转换为Excel列标识符 (1->A, 2->B, ..., 26->Z, 27->AA, ...)
func getColumnLetter(colIndex int) string {
	if colIndex <= 0 {
		return ""
	}

	var result strings.Builder
	for colIndex > 0 {
		colIndex-- // 从0开始计数
		result.WriteString(string(rune('A' + (colIndex % 26))))
		colIndex /= 26
	}

	// 反转字符串
	runes := []rune(result.String())
	for i, j := 0, len(runes)-1; i < j; i, j = i+1, j-1 {
		runes[i], runes[j] = runes[j], runes[i]
	}

	return string(runes)
}

// 写入数据
func (u *ExcelUtil) writeData(f *excelize.File, data interface{}) error {
	// 创建数据行样式
	dataStyle, err := f.NewStyle(&excelize.Style{
		Border: []excelize.Border{
			{Type: "left", Color: "#CCCCCC", Style: 1},
			{Type: "right", Color: "#CCCCCC", Style: 1},
		},
		Alignment: &excelize.Alignment{
			Vertical: "center",
		},
	})
	if err != nil {
		return err
	}

	// 使用反射处理数据
	sliceValue := reflect.ValueOf(data)
	if sliceValue.Kind() != reflect.Slice {
		return fmt.Errorf("data must be a slice")
	}

	for i := 0; i < sliceValue.Len(); i++ {
		rowNum := i + u.config.DataStartRow
		item := sliceValue.Index(i)

		// 处理指针类型
		if item.Kind() == reflect.Ptr {
			item = item.Elem()
		}

		// 写入每一列
		for j, header := range u.config.Headers {
			cell := getColumnLetter(j+1) + fmt.Sprintf("%d", rowNum)

			// 获取字段值
			fieldValue := u.getFieldValue(item, header.Field)
			f.SetCellValue(u.config.SheetName, cell, fieldValue)

			// 设置样式
			f.SetCellStyle(u.config.SheetName, cell, cell, dataStyle)
		}
	}

	return nil
}

// 获取字段值（支持嵌套结构体）
func (u *ExcelUtil) getFieldValue(v reflect.Value, fieldPath string) interface{} {
	fields := strings.Split(fieldPath, ".")
	current := v

	for _, field := range fields {
		// 先处理指针/接口解包
		for current.Kind() == reflect.Ptr || current.Kind() == reflect.Interface {
			if current.IsNil() {
				return ""
			}
			current = current.Elem()
		}

		if current.Kind() == reflect.Struct {
			current = current.FieldByName(field)
		} else {
			return ""
		}

		// 字段找不到
		if !current.IsValid() {
			return ""
		}
	}

	if !current.IsValid() {
		return ""
	}

	// 最终如果是指针且为nil
	for current.Kind() == reflect.Ptr || current.Kind() == reflect.Interface {
		if current.IsNil() {
			return ""
		}
		current = current.Elem()
	}

	return current.Interface()
}

// ==================== 导入相关方法 ====================

// Import 导入 Excel 文件
func (u *ExcelUtil) Import(file *multipart.FileHeader, targetType reflect.Type) (interface{}, error) {
	// 打开文件
	src, err := file.Open()
	if err != nil {
		return nil, fmt.Errorf("打开文件失败: %w", err)
	}
	defer src.Close()

	// 读取 Excel
	f, err := excelize.OpenReader(src)
	if err != nil {
		return nil, fmt.Errorf("读取Excel失败: %w", err)
	}
	defer f.Close()

	// 获取工作表
	rows, err := f.GetRows(u.config.SheetName)
	if err != nil {
		return nil, fmt.Errorf("获取工作表失败: %w", err)
	}

	if len(rows) < u.config.DataStartRow {
		return nil, fmt.Errorf("文件没有数据")
	}

	// 验证表头
	if err := u.validateHeaders(rows[0]); err != nil {
		return nil, err
	}

	// 解析数据
	result := reflect.MakeSlice(reflect.SliceOf(targetType), 0, len(rows)-1)
	errors := make([]map[string]interface{}, 0)

	for i := u.config.DataStartRow - 1; i < len(rows); i++ {
		row := rows[i]

		// 跳过空行
		if u.isEmptyRow(row) {
			continue
		}

		// 创建新的实例
		item := reflect.New(targetType).Elem()
		rowErrors := make(map[string]string)

		// 解析每一列
		for j, header := range u.config.Headers {
			if j >= len(row) || row[j] == "" {
				// 空值处理
				if header.Required {
					rowErrors[header.Field] = fmt.Sprintf("%s不能为空", header.Title)
				} else if header.Default != nil {
					u.setFieldValue(item, header.Field, header.Default)
				}
				continue
			}

			value := row[j]

			// 验证数据
			if err := u.validateValue(value, header); err != nil {
				rowErrors[header.Field] = err.Error()
				continue
			}

			// 转换类型并设置值
			converted, err := u.convertValue(value, item.FieldByName(header.Field).Type())
			if err != nil {
				rowErrors[header.Field] = fmt.Sprintf("类型转换失败: %s", err.Error())
				continue
			}

			u.setFieldValue(item, header.Field, converted)
		}

		// 如果有错误，记录错误行
		if len(rowErrors) > 0 {
			errors = append(errors, map[string]interface{}{
				"row":    i + 1,
				"data":   row,
				"errors": rowErrors,
			})
			continue
		}

		result = reflect.Append(result, item)
	}

	// 如果有错误，返回错误信息
	if len(errors) > 0 {
		return nil, &ImportError{Errors: errors}
	}

	return result.Interface(), nil
}

// 验证表头
func (u *ExcelUtil) validateHeaders(headerRow []string) error {
	if len(headerRow) < len(u.config.Headers) {
		return fmt.Errorf("表头列数不匹配: 期望 %d 列, 实际 %d 列",
			len(u.config.Headers), len(headerRow))
	}

	for i, header := range u.config.Headers {
		if headerRow[i] != header.Title {
			return fmt.Errorf("表头[%d]不匹配: 期望 '%s', 实际 '%s'",
				i+1, header.Title, headerRow[i])
		}
	}

	return nil
}

// 验证值
func (u *ExcelUtil) validateValue(value string, header ExcelHeader) error {
	// 必填验证
	if header.Required && value == "" {
		return fmt.Errorf("%s不能为空", header.Title)
	}

	// 最大长度验证
	if header.MaxLength > 0 && len(value) > header.MaxLength {
		return fmt.Errorf("%s长度不能超过%d", header.Title, header.MaxLength)
	}

	// 正则验证
	if header.Regex != "" {
		// 这里实现正则验证
	}

	return nil
}

// 转换值类型
func (u *ExcelUtil) convertValue(value string, targetType reflect.Type) (interface{}, error) {
	// 🔥 关键：自动解指针！！！
	for targetType.Kind() == reflect.Ptr {
		targetType = targetType.Elem()
	}

	switch targetType.Kind() {
	case reflect.String:
		return value, nil
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
		return strconv.ParseInt(value, 10, 64)
	case reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64:
		return strconv.ParseUint(value, 10, 64)
	case reflect.Float32, reflect.Float64:
		return strconv.ParseFloat(value, 64)
	case reflect.Bool:
		return strconv.ParseBool(value)
	case reflect.Struct:
		if targetType == reflect.TypeOf(time.Time{}) {
			return u.parseTime(value)
		}
	}
	return value, nil
}

// 解析时间
func (u *ExcelUtil) parseTime(value string) (time.Time, error) {
	layouts := []string{
		"2006-01-02 15:04:05",
		"2006-01-02",
		"2006/01/02 15:04:05",
		"2006/01/02",
		time.RFC3339,
	}

	for _, layout := range layouts {
		if t, err := time.Parse(layout, value); err == nil {
			return t, nil
		}
	}

	return time.Time{}, fmt.Errorf("无法解析时间格式: %s", value)
}

// TimeLayoutStandard 标准时间字符串格式（controller 落库前统一归一化为此格式）。
const TimeLayoutStandard = "2006-01-02 15:04:05"

// ParseTimeString 把 Excel 单元格读取到的"任意时间形态"统一解析为 time.Time，
// 同时返回归一化后的字符串 TimeLayoutStandard。
//
// Excel 读取日期单元格时，可能得到以下形态：
//  1. 自定义格式字符串："2026-09-25 00:00:15" / "2026/9/25 0:00:15"
//  2. ISO8601："2026-09-25T00:00:15" / "2026-09-25T00:00:15Z07:00"
//  3. 仅日期："2026-09-25" / "2026/9/25"
//  4. Excel 序列号："45123.5"（距 1900-01-00 的天数，带小数表示时分秒）
//  5. 毫秒精度："2026-09-25 00:00:15.123"
//
// 入参可以是上述任意一种；返回 (time.Time, "2006-01-02 15:04:05", error)。
// 解析失败时返回错误，调用方应决定是跳过该行还是整体中断。
func ParseTimeString(value string) (time.Time, string, error) {
	if value == "" {
		return time.Time{}, "", fmt.Errorf("时间字符串为空")
	}
	trimmed := strings.TrimSpace(value)

	// 1. 数字形态：Excel 序列号（自 1900-01-00 起的天数，小数位表示时分秒）。
	//    仅尝试纯数字 / 小数字符串（>= 4 位以避免误判年份短串）。
	if isExcelSerial(trimmed) {
		if serial, err := strconv.ParseFloat(trimmed, 64); err == nil {
			t, err := excelSerialToTime(serial)
			if err == nil {
				return t, t.Format(TimeLayoutStandard), nil
			}
		}
	}

	// 2. 字符串形态：尝试多种 layout。
	//    优先级：带毫秒 > 标准格式 > ISO8601 > 无前导零变体 > 仅日期。
	layouts := []string{
		"2006-01-02 15:04:05.000", // 毫秒
		"2006-01-02 15:04:05",     // 标准
		"2006/01/02 15:04:05",
		"2006-1-2 15:04:05",         // 无前导零 + -
		"2006/1/2 15:04:05",         // 无前导零 + /
		"2006-01-02T15:04:05",       // ISO8601（无时区）
		"2006-01-02T15:04:05Z07:00", // ISO8601（带时区）
		time.RFC3339,
		time.RFC3339Nano,
		"2006-01-02 15:04",   // 标准（无秒）
		"2006-01-02 3:04:05", // 小时无前导零
		"2006-01-02 3:04",
		"2006/01/02 15:04",
		"2006/01/02 3:04:05",
		"2006/01/02 3:04",
		"2006-1-2 15:04",
		"2006-1-2 3:04:05",
		"2006-1-2 3:04",
		"2006/1/2 15:04",
		"2006/1/2 3:04:05",
		"2006/1/2 3:04",
		"2006-01-02", // 仅日期
		"2006/01/02",
		"2006-1-2",
		"2006/1/2",
		// 美式（月/日/年）：Excel 在英文区域下常见的显示格式，如 "10/13/26 00:00"。
		"01/02/2006 15:04:05",
		"01/02/2006 15:04",
		"01/02/2006 3:04:05",
		"01/02/2006 3:04",
		"1/2/2006 15:04:05",
		"1/2/2006 15:04",
		"1/2/2006 3:04:05",
		"1/2/2006 3:04",
		"01/02/06 15:04:05",
		"01/02/06 15:04",
		"01/02/06 3:04:05",
		"01/02/06 3:04",
		"1/2/06 15:04:05",
		"1/2/06 15:04",
		"1/2/06 3:04:05",
		"1/2/06 3:04",
		"1/2/06 3:04 PM", // 12 小时制
		"1/2/2006 3:04 PM",
		"2006-01-02 3:04 PM",
		"01-02-06", // 兜底美式（不推荐但兼容）
		"15:04:05 2006-01-02",
	}
	for _, layout := range layouts {
		if t, err := time.ParseInLocation(layout, trimmed, time.Local); err == nil {
			return t, t.Format(TimeLayoutStandard), nil
		}
		// 兼容 UTC 解析（避免 ISO8601 在 time.Local 下失败）
		if t, err := time.Parse(layout, trimmed); err == nil {
			return t, t.Format(TimeLayoutStandard), nil
		}
	}

	return time.Time{}, "", fmt.Errorf("无法解析时间格式: %s", value)
}

// isExcelSerial 判断 trimmed 是否可能是 Excel 日期序列号。
// 序列号通常 >= 1（对应 1900-01-01）且为浮点数字符串。
func isExcelSerial(trimmed string) bool {
	if trimmed == "" {
		return false
	}
	// 必须包含至少一个数字字符；不允许字母 / 中文。
	for _, r := range trimmed {
		if (r < '0' || r > '9') && r != '.' && r != '-' && r != '+' {
			return false
		}
	}
	// 必须能被 ParseFloat 解析。
	f, err := strconv.ParseFloat(trimmed, 64)
	if err != nil {
		return false
	}
	// 1900-01-01 的序列号约为 1，过滤掉年份短串（如 "2024"）。
	// 上限设大一点，覆盖到 2070 年（约 50000）。
	return f >= 1 && f < 100000
}

// excelSerialToTime 把 Excel 日期序列号转换为 time.Time。
// Excel 把 1900-01-01 视为序列号 1；为兼容 Lotus 1-2-3 的错误，
// 视 1900-03-01 之后多算 1 天（即序列号 >= 60 时减 1）。
func excelSerialToTime(serial float64) (time.Time, error) {
	const excelEpoch = "1899-12-30" // 经验值：序列号 1 = 1900-01-01，反推 1899-12-30
	base, err := time.Parse("2006-01-02", excelEpoch)
	if err != nil {
		return time.Time{}, err
	}
	days := int64(serial)
	fraction := serial - float64(days)
	// 把天数转换为秒，fraction 表示当天的小数部分。
	return base.AddDate(0, 0, int(days)).Add(time.Duration(fraction*24*3600) * time.Second), nil
}

// 设置字段值
func (u *ExcelUtil) setFieldValue(v reflect.Value, fieldPath string, value interface{}) {
	fields := strings.Split(fieldPath, ".")
	current := v

	for i, field := range fields {
		if current.Kind() == reflect.Struct {
			if i == len(fields)-1 {
				fieldValue := current.FieldByName(field)
				if fieldValue.CanSet() {
					val := reflect.ValueOf(value)
					// 检查类型兼容性并进行适当的类型转换
					if val.Type().AssignableTo(fieldValue.Type()) {
						fieldValue.Set(val)
					} else if fieldValue.Kind() == reflect.Ptr && val.Kind() != reflect.Ptr {
						// 当fieldValue是指针而val不是指针时，需要创建一个指向val的新指针
						if fieldValue.Type().Elem().AssignableTo(val.Type()) {
							// 创建新指针并设置其值
							ptrValue := reflect.New(val.Type())
							ptrValue.Elem().Set(val)
							fieldValue.Set(ptrValue)
						} else if u.isNumericTypeCompatible(val.Type(), fieldValue.Type().Elem()) {
							// 如果数字类型兼容，则先转换再包装成指针
							convertedVal := u.convertNumericValue(val, fieldValue.Type().Elem())
							if convertedVal.IsValid() {
								ptrValue := reflect.New(fieldValue.Type().Elem())
								ptrValue.Elem().Set(convertedVal)
								fieldValue.Set(ptrValue)
							}
						}
					} else if u.isNumericTypeCompatible(val.Type(), fieldValue.Type()) {
						// 如果是数字类型兼容，则进行转换
						convertedVal := u.convertNumericValue(val, fieldValue.Type())
						if convertedVal.IsValid() {
							fieldValue.Set(convertedVal)
						}
					}
				}
			} else {
				fieldValue := current.FieldByName(field)
				// 处理嵌套结构体中的指针字段
				for fieldValue.Kind() == reflect.Ptr {
					if fieldValue.IsNil() {
						newValue := reflect.New(fieldValue.Type().Elem())
						fieldValue.Set(newValue)
					}
					fieldValue = fieldValue.Elem()
				}
				current = fieldValue
			}
		}
	}
}

// 转换数字值到目标类型
func (u *ExcelUtil) convertNumericValue(val reflect.Value, targetType reflect.Type) reflect.Value {
	source := val
	sourceKind := source.Type().Kind()
	targetKind := targetType.Kind()

	// 检查源值是否有效
	if !source.IsValid() {
		return reflect.Value{}
	}

	// 如果源值已经是目标类型，直接返回
	if source.Type().AssignableTo(targetType) {
		return source
	}

	// 整数之间的转换
	if sourceKind >= reflect.Int && sourceKind <= reflect.Int64 &&
		targetKind >= reflect.Int && targetKind <= reflect.Int64 {
		intVal := source.Int()
		switch targetKind {
		case reflect.Int:
			return reflect.ValueOf(int(intVal))
		case reflect.Int8:
			return reflect.ValueOf(int8(intVal))
		case reflect.Int16:
			return reflect.ValueOf(int16(intVal))
		case reflect.Int32:
			return reflect.ValueOf(int32(intVal))
		case reflect.Int64:
			return reflect.ValueOf(intVal)
		}
	}

	// 无符号整数之间的转换
	if sourceKind >= reflect.Uint && sourceKind <= reflect.Uint64 &&
		targetKind >= reflect.Uint && targetKind <= reflect.Uint64 {
		uintVal := source.Uint()
		switch targetKind {
		case reflect.Uint:
			return reflect.ValueOf(uint(uintVal))
		case reflect.Uint8:
			return reflect.ValueOf(uint8(uintVal))
		case reflect.Uint16:
			return reflect.ValueOf(uint16(uintVal))
		case reflect.Uint32:
			return reflect.ValueOf(uint32(uintVal))
		case reflect.Uint64:
			return reflect.ValueOf(uintVal)
		}
	}

	// 整数转无符号整数
	if (sourceKind >= reflect.Int && sourceKind <= reflect.Int64) &&
		(targetKind >= reflect.Uint && targetKind <= reflect.Uint64) {
		intVal := source.Int()
		if intVal >= 0 { // 确保非负数
			uintVal := uint64(intVal)
			switch targetKind {
			case reflect.Uint:
				return reflect.ValueOf(uint(uintVal))
			case reflect.Uint8:
				return reflect.ValueOf(uint8(uintVal))
			case reflect.Uint16:
				return reflect.ValueOf(uint16(uintVal))
			case reflect.Uint32:
				return reflect.ValueOf(uint32(uintVal))
			case reflect.Uint64:
				return reflect.ValueOf(uintVal)
			}
		}
	}

	// 无符号整数转整数
	if (sourceKind >= reflect.Uint && sourceKind <= reflect.Uint64) &&
		(targetKind >= reflect.Int && targetKind <= reflect.Int64) {
		uintVal := source.Uint()
		if uintVal <= math.MaxInt64 { // 确保不会溢出
			intVal := int64(uintVal)
			switch targetKind {
			case reflect.Int:
				return reflect.ValueOf(int(intVal))
			case reflect.Int8:
				return reflect.ValueOf(int8(intVal))
			case reflect.Int16:
				return reflect.ValueOf(int16(intVal))
			case reflect.Int32:
				return reflect.ValueOf(int32(intVal))
			case reflect.Int64:
				return reflect.ValueOf(intVal)
			}
		}
	}

	// 浮点数之间的转换
	if (sourceKind == reflect.Float32 || sourceKind == reflect.Float64) &&
		(targetKind == reflect.Float32 || targetKind == reflect.Float64) {
		floatVal := source.Float()
		switch targetKind {
		case reflect.Float32:
			return reflect.ValueOf(float32(floatVal))
		case reflect.Float64:
			return reflect.ValueOf(floatVal)
		}
	}

	// 整数转浮点数
	if (sourceKind >= reflect.Int && sourceKind <= reflect.Int64 ||
		sourceKind >= reflect.Uint && sourceKind <= reflect.Uint64) &&
		(targetKind == reflect.Float32 || targetKind == reflect.Float64) {
		var floatVal float64
		if sourceKind >= reflect.Int && sourceKind <= reflect.Int64 {
			floatVal = float64(source.Int())
		} else {
			floatVal = float64(source.Uint())
		}
		switch targetKind {
		case reflect.Float32:
			return reflect.ValueOf(float32(floatVal))
		case reflect.Float64:
			return reflect.ValueOf(floatVal)
		}
	}

	// 浮点数转整数
	if (sourceKind == reflect.Float32 || sourceKind == reflect.Float64) &&
		(targetKind >= reflect.Int && targetKind <= reflect.Int64 ||
			targetKind >= reflect.Uint && targetKind <= reflect.Uint64) {
		floatVal := source.Float()
		if targetKind >= reflect.Int && targetKind <= reflect.Int64 {
			intVal := int64(floatVal)
			switch targetKind {
			case reflect.Int:
				return reflect.ValueOf(int(intVal))
			case reflect.Int8:
				return reflect.ValueOf(int8(intVal))
			case reflect.Int16:
				return reflect.ValueOf(int16(intVal))
			case reflect.Int32:
				return reflect.ValueOf(int32(intVal))
			case reflect.Int64:
				return reflect.ValueOf(intVal)
			}
		} else {
			uintVal := uint64(floatVal)
			switch targetKind {
			case reflect.Uint:
				return reflect.ValueOf(uint(uintVal))
			case reflect.Uint8:
				return reflect.ValueOf(uint8(uintVal))
			case reflect.Uint16:
				return reflect.ValueOf(uint16(uintVal))
			case reflect.Uint32:
				return reflect.ValueOf(uint32(uintVal))
			case reflect.Uint64:
				return reflect.ValueOf(uintVal)
			}
		}
	}

	return reflect.Value{}
}

// 检查数字类型是否兼容
func (u *ExcelUtil) isNumericTypeCompatible(fromType, toType reflect.Type) bool {
	fromKind := fromType.Kind()
	toKind := toType.Kind()

	// 检查是否都是整数类型
	isFromInt := fromKind >= reflect.Int && fromKind <= reflect.Int64
	isToInt := toKind >= reflect.Int && toKind <= reflect.Int64
	if isFromInt && isToInt {
		return true
	}

	// 检查是否都是无符号整数类型
	isFromUint := fromKind >= reflect.Uint && fromKind <= reflect.Uint64
	isToUint := toKind >= reflect.Uint && toKind <= reflect.Uint64
	if isFromUint && isToUint {
		return true
	}

	// 检查是否都是浮点数类型
	isFromFloat := fromKind == reflect.Float32 || fromKind == reflect.Float64
	isToFloat := toKind == reflect.Float32 || toKind == reflect.Float64
	if isFromFloat && isToFloat {
		return true
	}

	// 支持整数和浮点数之间的转换（但要注意精度问题）
	if (isFromInt || isFromUint) && isToFloat {
		return true
	}
	if isFromFloat && (isToInt || isToUint) {
		return true
	}

	return false
}

// 判断空行
func (u *ExcelUtil) isEmptyRow(row []string) bool {
	for _, cell := range row {
		if strings.TrimSpace(cell) != "" {
			return false
		}
	}
	return true
}

// ==================== 批量导入导出 ====================

// BatchExport 批量导出（支持流式写入）
func (u *ExcelUtil) BatchExport(c *gin.Context, dataChan <-chan interface{}, filename string) error {
	f := excelize.NewFile()
	defer f.Close()

	f.SetSheetName("Sheet1", u.config.SheetName)

	// 写入表头
	if err := u.writeHeaders(f); err != nil {
		return err
	}

	// 创建流式写入器
	streamWriter, err := f.NewStreamWriter(u.config.SheetName)
	if err != nil {
		return err
	}

	rowNum := u.config.DataStartRow

	// 从 channel 读取数据并写入
	for data := range dataChan {
		item := reflect.ValueOf(data)
		if item.Kind() == reflect.Ptr {
			item = item.Elem()
		}

		rowData := make([]interface{}, len(u.config.Headers))
		for j, header := range u.config.Headers {
			rowData[j] = u.getFieldValue(item, header.Field)
		}

		cell := fmt.Sprintf("A%d", rowNum)
		if err := streamWriter.SetRow(cell, rowData); err != nil {
			return err
		}

		rowNum++
	}

	// 刷新流式写入器
	if err := streamWriter.Flush(); err != nil {
		return err
	}

	// 设置响应头
	if filename == "" {
		filename = fmt.Sprintf("export_%s.xlsx", time.Now().Format("20060102_150405"))
	}
	c.Header("Content-Type", "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet")
	c.Header("Content-Disposition", fmt.Sprintf("attachment; filename=%s", filename))

	return f.Write(c.Writer)
}

// ==================== 错误类型 ====================

// ImportError 导入错误
type ImportError struct {
	Errors []map[string]interface{}
}

func (e *ImportError) Error() string {
	return fmt.Sprintf("导入失败，有 %d 行数据错误", len(e.Errors))
}

// ToJSON 转换为 JSON 格式
func (e *ImportError) ToJSON() string {
	jsonData, _ := json.Marshal(map[string]interface{}{
		"code":    400,
		"message": e.Error(),
		"errors":  e.Errors,
	})
	return string(jsonData)
}

// ==================== 多 Sheet 导入导出 ====================

// MultiSheetExportConfig 多 Sheet 导出配置
type MultiSheetExportConfig struct {
	SheetName string      // 工作表名称
	Headers   []string    // 表头字段名（对应结构体字段名）
	Titles    []string    // 表头标题
	Data      interface{} // 数据列表
}

// ExportMultiSheetWithConfig 带配置的多 Sheet 导出
func ExportMultiSheetWithConfig(c *gin.Context, configs []MultiSheetExportConfig, filename string) error {
	f := excelize.NewFile()
	defer f.Close()

	for i, config := range configs {
		// 第一个 sheet 使用默认名称，后续创建新 sheet
		if i == 0 {
			f.SetSheetName("Sheet1", config.SheetName)
		} else {
			_, err := f.NewSheet(config.SheetName)
			if err != nil {
				return fmt.Errorf("创建工作表 '%s' 失败: %w", config.SheetName, err)
			}
		}

		// 写入表头
		if err := writeSheetHeaders(f, config.SheetName, config.Titles); err != nil {
			return fmt.Errorf("写入表头失败: %w", err)
		}

		// 写入数据
		if err := writeSheetDataWithHeaders(f, config.SheetName, config.Data, config.Headers); err != nil {
			return fmt.Errorf("写入工作表 '%s' 失败: %w", config.SheetName, err)
		}
	}

	// 设置响应头
	if filename == "" {
		filename = fmt.Sprintf("export_%s.xlsx", time.Now().Format("20060102_150405"))
	}
	c.Header("Content-Type", "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet")
	c.Header("Content-Disposition", fmt.Sprintf("attachment; filename=%s", filename))
	c.Header("Content-Transfer-Encoding", "binary")

	return f.Write(c.Writer)
}

// 写入 Sheet 表头
func writeSheetHeaders(f *excelize.File, sheetName string, titles []string) error {
	// 创建表头样式
	headerStyle, err := f.NewStyle(&excelize.Style{
		Font: &excelize.Font{
			Bold:  true,
			Size:  12,
			Color: "#FFFFFF",
		},
		Fill: excelize.Fill{
			Type:    "pattern",
			Color:   []string{"#4472C4"},
			Pattern: 1,
		},
		Alignment: &excelize.Alignment{
			Horizontal: "center",
			Vertical:   "center",
		},
	})
	if err != nil {
		return err
	}

	// 写入表头
	for i, title := range titles {
		cell := fmt.Sprintf("%c1", 'A'+i)
		f.SetCellValue(sheetName, cell, title)
		f.SetCellStyle(sheetName, cell, cell, headerStyle)
	}

	return nil
}

// 写入 Sheet 数据（带表头映射）
func writeSheetDataWithHeaders(f *excelize.File, sheetName string, data interface{}, headers []string) error {
	sliceValue := reflect.ValueOf(data)
	if sliceValue.Kind() != reflect.Slice {
		return fmt.Errorf("data must be a slice")
	}

	// 写入数据行
	for i := 0; i < sliceValue.Len(); i++ {
		rowNum := i + 2 // 从第2行开始（第1行是表头）
		item := sliceValue.Index(i)

		if item.Kind() == reflect.Ptr {
			item = item.Elem()
		}

		// 按 headers 顺序写入字段
		for j, fieldName := range headers {
			cell := fmt.Sprintf("%c%d", 'A'+j, rowNum)
			fieldValue := item.FieldByName(fieldName)
			if fieldValue.IsValid() {
				f.SetCellValue(sheetName, cell, fieldValue.Interface())
			}
		}
	}

	return nil
}

// MultiSheetImportConfig 多 Sheet 导入配置
type MultiSheetImportConfig struct {
	SheetName  string       // 工作表名称
	Headers    []string     // 字段名（对应结构体字段）
	Titles     []string     // 表头标题
	TargetType reflect.Type // 目标类型
	IsLeader   bool         // 是否主表
}

// MultiSheetImportResult 多 Sheet 导入结果
type MultiSheetImportResult struct {
	SheetName string      // 工作表名称
	Data      interface{} // 解析后的数据
	Errors    []string    // 错误信息
}

// ImportMultiSheetWithValidation 带验证的多 Sheet 导入
func ImportMultiSheetWithValidation(file *multipart.FileHeader, configs []MultiSheetImportConfig) ([]MultiSheetImportResult, error) {
	// 打开文件
	src, err := file.Open()
	if err != nil {
		return nil, fmt.Errorf("打开文件失败: %w", err)
	}
	defer src.Close()

	// 读取 Excel
	f, err := excelize.OpenReader(src)
	if err != nil {
		return nil, fmt.Errorf("读取Excel失败: %w", err)
	}
	defer f.Close()

	var results []MultiSheetImportResult

	for _, config := range configs {
		result := MultiSheetImportResult{
			SheetName: config.SheetName,
		}

		// 获取工作表数据
		rows, err := f.GetRows(config.SheetName)
		if err != nil {
			result.Errors = append(result.Errors, fmt.Sprintf("获取工作表失败: %v", err))
			results = append(results, result)
			continue
		}

		if len(rows) < 2 {
			result.Errors = append(result.Errors, "工作表没有数据")
			results = append(results, result)
			continue
		}

		// 验证表头
		if err := validateImportHeaders(rows[0], config.Titles); err != nil {
			result.Errors = append(result.Errors, err.Error())
			results = append(results, result)
			continue
		}

		// 解析数据
		sliceValue := reflect.MakeSlice(reflect.SliceOf(reflect.PtrTo(config.TargetType)), 0, len(rows)-1)

		for i := 1; i < len(rows); i++ {
			row := rows[i]
			if isEmptyRow(row) {
				continue
			}

			// 创建实例
			item := reflect.New(config.TargetType).Elem()

			// 解析每一列
			for j, fieldName := range config.Headers {
				if j >= len(row) {
					continue
				}

				value := row[j]
				if value == "" {
					continue
				}

				// 设置字段值
				field := item.FieldByName(fieldName)
				if field.IsValid() && field.CanSet() {
					converted, err := convertImportValue(value, field.Type())
					if err == nil {
						field.Set(reflect.ValueOf(converted))
					}
				}
			}

			sliceValue = reflect.Append(sliceValue, item.Addr())
		}

		result.Data = sliceValue.Interface()
		results = append(results, result)
	}

	return results, nil
}

// validateImportHeaders 验证导入表头
func validateImportHeaders(headerRow []string, expectedTitles []string) error {
	if len(headerRow) < len(expectedTitles) {
		return fmt.Errorf("表头列数不匹配: 期望 %d 列, 实际 %d 列", len(expectedTitles), len(headerRow))
	}

	for i, title := range expectedTitles {
		if i < len(headerRow) && headerRow[i] != title {
			return fmt.Errorf("表头[%d]不匹配: 期望 '%s', 实际 '%s'", i+1, title, headerRow[i])
		}
	}

	return nil
}

// convertImportValue 转换导入值
func convertImportValue(value string, targetType reflect.Type) (interface{}, error) {
	switch targetType.Kind() {
	case reflect.String:
		return value, nil
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
		return strconv.ParseInt(value, 10, 64)
	case reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64:
		return strconv.ParseUint(value, 10, 64)
	case reflect.Float32, reflect.Float64:
		return strconv.ParseFloat(value, 64)
	case reflect.Bool:
		return strconv.ParseBool(value)
	}
	return value, nil
}

// 判断空行
func isEmptyRow(row []string) bool {
	for _, cell := range row {
		if strings.TrimSpace(cell) != "" {
			return false
		}
	}
	return true
}

// validateFileType 验证文件类型
func ValidateFileType(file *multipart.FileHeader) error {
	ext := strings.ToLower(filepath.Ext(file.Filename))
	allowed := []string{".xlsx", ".xls", ".csv"}
	for _, a := range allowed {
		if ext == a {
			return nil
		}
	}
	return errors.New("不支持的文件类型，仅支持 xlsx, xls, csv")
}

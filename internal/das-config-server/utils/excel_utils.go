package utils

import (
	"encoding/json"
	"fmt"
	"github.com/gin-gonic/gin"
	"github.com/xuri/excelize/v2"
	"mime/multipart"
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
		cell := fmt.Sprintf("%c1", 'A'+i)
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
			cell := fmt.Sprintf("%c%d", 'A'+j, rowNum)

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
		if current.Kind() == reflect.Struct {
			current = current.FieldByName(field)
		} else {
			return nil
		}
	}

	if !current.IsValid() {
		return nil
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
					if val.Type().AssignableTo(fieldValue.Type()) {
						fieldValue.Set(val)
					}
				}
			} else {
				current = current.FieldByName(field)
			}
		}
	}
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

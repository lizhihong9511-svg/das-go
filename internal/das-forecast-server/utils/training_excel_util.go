package utils

import (
	"fmt"
	"sort"
	"strings"

	"git.utapp.cn/das-go/internal/das-forecast-server/api"

	"github.com/xuri/excelize/v2"
)

// TrainingExcelConfig 训练 Excel 解析配置。
//
// 默认列（按列名匹配，匹配不到再按列下标兜底）：
//   - 第 1 列：台区名称（业务辅助标识，可选；缺列/留空 → 字符串为空）
//   - 第 2 列：时间（任意常见格式，内部用 ParseTimeString 归一化）
//   - 第 3 列：负荷（kW）
//   - 第 4 列：温度（℃，可选；为空时记 0）
//   - 第 5 列：辐照度（W/m²，可选；为空时记 0）
//
// 关于"台区名称"列：
//   - 列名匹配靠 cfg.RadioAreaNameColName；缺省时按列下标兜底为第 1 列；
//   - 取值进入 api.TrainLoadPoint.RadioAreaName，omitempty 序列化；
//   - 不进入 mrid 也不进入上游 alg-train 业务字段，仅作业务侧标识。
//
// 业务硬性要求：
//   - 行数 ≥ 14 天 × 96 点/天 = 1344 个采样点；不足直接报错不做降级；
//   - 不做 96 点/天 重新分桶（要求上游 Excel 已经按 15min 步长铺平）。
//   - 列名匹配模式：完全相等 / 去空格 / 大小写不敏感。
type TrainingExcelConfig struct {
	RadioAreaNameColName string // 表头中"台区名称"列的标题；空则用默认 / 按列下标（缺列允许）
	TimeColName          string // 表头中"时间"列的标题；空则用默认 / 按列下标
	PowerColName         string
	TempColName          string
	IrradianceColName    string // 辐照度列；可选
	HeaderRow            int    // 表头所在行（默认 1）
	DataStartRow         int    // 数据起始行（默认 2）
}

// DefaultTrainingExcelConfig 默认训练 Excel 列匹配配置。
//
// 注意："台区名称"放在第 1 列是为了"看一眼文件就知道归属"，但解析器不强依赖；
// 列下标兜底时台区名称为第 1 列，其余列下推一位（2=时间,3=负荷,4=温度,5=辐照度）。
var DefaultTrainingExcelConfig = TrainingExcelConfig{
	RadioAreaNameColName: "台区名称",
	TimeColName:          "时间",
	PowerColName:         "功率值",
	TempColName:          "温度",
	IrradianceColName:    "辐照度",
	HeaderRow:            1,
	DataStartRow:         2,
}

// minTrainingPoints 模型训练最小样本数（≥14 天 × 96 点/天）。
const minTrainingPoints = 14 * 96 // 1344

// ParseTrainingExcel 解析训练 Excel 文件内容为 {mrid, load_data} 形态。
//
// 入参：
//   - filePath  Excel 文件绝对路径；
//   - mrid      设备/区域标识（从 t_base_forecast_model.mrid 传入）；
//   - cfg       解析配置；传 nil 时使用 DefaultTrainingExcelConfig。
//
// 返回：
//   - api.TrainLoadData  按时间升序排列；
//   - error  解析失败 / 列名不匹配 / 样本数不足 1344 时返回业务错误。
func ParseTrainingExcel(filePath, mrid string, cfg *TrainingExcelConfig) (api.TrainLoadData, error) {
	if cfg == nil {
		cfg = &DefaultTrainingExcelConfig
	}
	if cfg.HeaderRow <= 0 {
		cfg.HeaderRow = 1
	}
	if cfg.DataStartRow <= cfg.HeaderRow {
		cfg.DataStartRow = cfg.HeaderRow + 1
	}

	f, err := excelize.OpenFile(filePath)
	if err != nil {
		return api.TrainLoadData{}, fmt.Errorf("打开Excel失败: %w", err)
	}
	defer f.Close()

	sheet := f.GetSheetList()
	if len(sheet) == 0 {
		return api.TrainLoadData{}, fmt.Errorf("Excel没有可用Sheet")
	}
	rows, err := f.GetRows(sheet[0])
	if err != nil {
		return api.TrainLoadData{}, fmt.Errorf("读取Sheet失败: %w", err)
	}

	if len(rows) < cfg.DataStartRow {
		return api.TrainLoadData{}, fmt.Errorf("Excel数据行不足")
	}

	// 解析表头并定位列下标。
	headerRow := rows[cfg.HeaderRow-1]
	radioAreaNameIdx, timeIdx, powerIdx, tempIdx, irradianceIdx, err := locateTrainingColumns(headerRow, cfg)
	if err != nil {
		return api.TrainLoadData{}, err
	}

	points := make([]api.TrainLoadPoint, 0, len(rows)-cfg.DataStartRow+1)
	for i := cfg.DataStartRow - 1; i < len(rows); i++ {
		row := rows[i]
		if isEmptyRow(row) {
			continue
		}
		// 列越界保护（时间 / 负荷 是必填列，缺则跳过该行）。
		if maxIdx(row) < powerIdx || maxIdx(row) < timeIdx {
			continue
		}

		// 时间：归一化到 "2006-01-02 15:04:05"。
		_, timeStr, tErr := ParseTimeString(getCell(row, timeIdx))
		if tErr != nil {
			// 时间解析失败的整行直接跳过，不阻塞整体（业务约定 Excel 已按 15min 铺平）。
			continue
		}
		power, pErr := parseNumericCell(getCell(row, powerIdx))
		if pErr != nil {
			continue
		}
		// 温度 / 辐照度 用 *float64 指针：列缺/单元空格 → nil（序列化为 null，与"显式 0"区分），
		// 这样 alg-train 上游能正确识别"未采集"与"夜间为 0"两种语义，
		// 避免 omitempty 对 float64 零值的误吞。
		temp := parseOptionalNumericCell(getCell(row, tempIdx))
		irr := parseOptionalNumericCell(getCell(row, irradianceIdx))
		// radioAreaNameIdx 为 -1 表示 Excel 里没有该列 → 跳过赋值，
		// 序列化和落库时 RadioAreaName 保持 "" 由 omitempty 处理（业务侧由 mrid 兜底）。
		radioAreaName := ""
		if radioAreaNameIdx >= 0 {
			radioAreaName = strings.TrimSpace(getCell(row, radioAreaNameIdx))
		}

		points = append(points, api.TrainLoadPoint{
			Time:          timeStr,
			Power:         power,
			Temp:          temp,
			Irradiance:    irr,
			RadioAreaName: radioAreaName,
		})
	}

	if len(points) < minTrainingPoints {
		return api.TrainLoadData{}, fmt.Errorf(
			"训练样本数不足: 要求 ≥%d (14天×96点), 实际 %d",
			minTrainingPoints, len(points),
		)
	}

	// 按时间升序排列（Excel 可能未排序）。
	sort.SliceStable(points, func(i, j int) bool {
		return points[i].Time < points[j].Time
	})

	return api.TrainLoadData{
		Mrid:     mrid,
		LoadData: points,
	}, nil
}

// locateTrainingColumns 根据表头行定位 台区名称 / 时间 / 负荷 / 温度 / 辐照度 五列的下标。
//
// 匹配策略：
//  1. 优先按 cfg 中给定的列名精确匹配（去空格 + 大小写不敏感）；
//  2. 匹配不到再按列下标兜底（1=台区名 / 2=时间 / 3=负荷 / 4=温度 / 5=辐照度）；
//  3. 时间 / 负荷 任意一个无法定位则报错；台区名称 / 温度 / 辐照度 缺列则记 0/空（允许）。
func locateTrainingColumns(headerRow []string, cfg *TrainingExcelConfig) (
	radioAreaNameIdx, timeIdx, powerIdx, tempIdx, irradianceIdx int, err error,
) {
	// 先全部置 -1，方便后续判断"未找到"。
	radioAreaNameIdx = -1
	timeIdx = -1
	powerIdx = -1
	tempIdx = -1
	irradianceIdx = -1

	for i, name := range headerRow {
		norm := normalizeHeader(name)
		switch norm {
		case normalizeHeader(cfg.RadioAreaNameColName):
			radioAreaNameIdx = i
		case normalizeHeader(cfg.TimeColName):
			timeIdx = i
		case normalizeHeader(cfg.PowerColName):
			powerIdx = i
		case normalizeHeader(cfg.TempColName):
			tempIdx = i
		case normalizeHeader(cfg.IrradianceColName):
			irradianceIdx = i
		}
	}

	// 表头匹配不到时按列下标兜底（1-based 转 0-based）。
	// 注意顺序：台区名（1）→ 时间（2）→ 负荷（3）→ 温度（4）→ 辐照度（5）。
	if radioAreaNameIdx < 0 && len(headerRow) >= 1 {
		radioAreaNameIdx = 0
	}
	if timeIdx < 0 && len(headerRow) >= 2 {
		timeIdx = 1
	}
	if powerIdx < 0 && len(headerRow) >= 3 {
		powerIdx = 2
	}
	if tempIdx < 0 && len(headerRow) >= 4 {
		tempIdx = 3
	}
	if irradianceIdx < 0 && len(headerRow) >= 5 {
		irradianceIdx = 4
	}

	if timeIdx < 0 || powerIdx < 0 {
		return 0, 0, 0, 0, 0, fmt.Errorf(
			"训练Excel表头缺少必要列: 时间=%d 负荷=%d 温度=%d 辐照度=%d 台区名=%d",
			timeIdx, powerIdx, tempIdx, irradianceIdx, radioAreaNameIdx,
		)
	}
	// 台区名 / 温度 / 辐照度缺列允许（记 0/空），下标保持 -1 即可：
	//   - 温度 / 辐照度：后续 getCell 返回 "" → 数值解析为 0；
	//   - 台区名       ：radioAreaNameIdx=-1 → 跳过赋值，最终 RadioAreaName 为 ""。
	return radioAreaNameIdx, timeIdx, powerIdx, tempIdx, irradianceIdx, nil
}

// normalizeHeader 归一化表头名：去空格 + 转小写。
func normalizeHeader(name string) string {
	out := make([]rune, 0, len(name))
	for _, r := range name {
		if r == ' ' || r == '\t' || r == '\r' || r == '\n' {
			continue
		}
		// 简单小写化（ASCII 范围足够覆盖中英文表头英文别名场景）。
		if r >= 'A' && r <= 'Z' {
			r = r + ('a' - 'A')
		}
		out = append(out, r)
	}
	return string(out)
}

// parseNumericCell 把单元格字符串解析为 float64；空串返回 0 且无错误。
//
// 主要用于必填列（Power），缺值即视作 0 不报错是历史行为，调用方应在缺值时
// 用返回的 0 决定是否整行跳过。
func parseNumericCell(s string) (float64, error) {
	if s == "" {
		return 0, nil
	}
	var f float64
	_, err := fmt.Sscanf(s, "%f", &f)
	if err != nil {
		return 0, err
	}
	return f, nil
}

// parseOptionalNumericCell 把单元格字符串解析为 *float64：
//   - 空串 / 解析失败 → nil（业务语义"未采集"，序列化为 JSON null）；
//   - 有值（含 0）    → *float64（业务语义"显式取值"，序列化为数字）。
//
// 主要用于可选列（Temp / Irradiance），用于在序列化阶段区分
// "未采集（nil）" 与 "显式 0" 两种语义，避免 omitempty 对 float64 零值的误吞。
func parseOptionalNumericCell(s string) *float64 {
	if s == "" {
		return nil
	}
	var f float64
	if _, err := fmt.Sscanf(s, "%f", &f); err != nil {
		return nil
	}
	return &f
}

// maxIdx 安全地返回 row 的最后一个可用下标（避免越界判空）。
func maxIdx(row []string) int {
	return len(row) - 1
}

// getCell 安全取列值，越界返回 ""。
func getCell(row []string, idx int) string {
	if idx < 0 || idx >= len(row) {
		return ""
	}
	return row[idx]
}

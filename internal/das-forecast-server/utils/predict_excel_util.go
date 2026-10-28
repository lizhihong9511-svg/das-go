package utils

import (
	"fmt"
	"io"
	"sort"
	"time"

	"git.utapp.cn/das-go/internal/das-forecast-server/api"

	"github.com/xuri/excelize/v2"
)

// PredictExcelConfig 手动预测 Excel 解析配置。
//
// 文件结构约定（与上游 alg-predict manual_predict 接口对齐）：
//   - Sheet1：过去 7 天历史负荷（672 点，每 15min 1 点）
//     列：时间 / 功率（必填）/ 温度（可选）/ 辐照度（可选）
//   - Sheet2：未来 1 天预测输入（96 点）
//     列：时间 / 温度（必填）/ 辐照度（PV 场景必填，Load 场景可留空）
//
// 默认列名（按列名匹配，匹配不到再按列下标兜底）：
//   - "时间" / "time"   → 时间
//   - "功率" / "power"  → 历史负荷
//   - "温度" / "temp"   → 温度
//   - "辐照度" / "irradiance" → 辐照度
type PredictExcelConfig struct {
	// Sheet1（历史）配置。
	HistorySheetName         string
	HistoryTimeColName       string
	HistoryPowerColName      string
	HistoryTempColName       string
	HistoryIrradianceColName string

	// Sheet2（未来）配置。
	ForecastSheetName         string
	ForecastTimeColName       string
	ForecastTempColName       string
	ForecastIrradianceColName string

	HeaderRow    int // 表头所在行（默认 1）
	DataStartRow int // 数据起始行（默认 2）
}

// DefaultPredictExcelConfig 默认列匹配配置。
//
// 列名用 normalizeHeader 归一化（去空格 + 大小写不敏感），
// 匹配时"时间" / "TIME" / "time" 都视为同名列。
var DefaultPredictExcelConfig = PredictExcelConfig{
	HistorySheetName:          "Sheet1",
	HistoryTimeColName:        "时间",
	HistoryPowerColName:       "功率",
	HistoryTempColName:        "温度",
	HistoryIrradianceColName:  "辐照度",
	ForecastSheetName:         "Sheet2",
	ForecastTimeColName:       "时间",
	ForecastTempColName:       "温度",
	ForecastIrradianceColName: "辐照度",
	HeaderRow:                 1,
	DataStartRow:              2,
}

// 预测入参数量硬约束（与上游约定一致）：
//   - 过去 7 天 × 96 点/天 = 672 历史点；
//   - 未来 1 天 × 96 点/天 = 96 预测点。
const (
	predictHistoryBuckets  = 7 * 96 // 672
	predictForecastBuckets = 96
)

// PredictExcelResult 解析产物。
//
// LoadData 与 ForecastTemp / ForecastIrradiance 一一对应：
//   - LoadData[0..671]         历史 672 点，按时间升序；
//   - ForecastTemp[0..95]      未来 96 点温度；
//   - ForecastIrradiance[0..95] 未来 96 点辐照度（PV 场景必填；Load 场景可全为 0）；
//   - ForecastData[0..95]      未来 96 点协变量（新协议，每点带 time/temp/irradiance）；
//   - StartTime                预测窗口起点（= LoadData[671].Time + 15min），
//     由最后一行的"未来时间"或"历史末尾 + 15min"派生。
type PredictExcelResult struct {
	LoadData           []api.TrainLoadPoint
	ForecastData       []api.ForecastDataPoint
	ForecastTemp       []float64
	ForecastIrradiance []float64
	StartTime          string
}

// ParsePredictExcel 解析手动预测 Excel 文件为预测入参。
//
// 入参：
//   - filePath  Excel 文件绝对路径；
//   - cfg       解析配置；传 nil 时使用 DefaultPredictExcelConfig。
//
// 错误语义：
//   - 文件打开 / Sheet 缺失 / 列名匹配不到必要列 → 业务错误；
//   - 行数 != 672（历史）或 != 96（未来）→ 业务错误并提示预期值；
//   - 时间格式不可解析 / 数值不可解析 → 业务错误并指出具体行号。
//
// 返回值：填好 LoadData / ForecastTemp / ForecastIrradiance / StartTime 的结构。
func ParsePredictExcel(filePath string, cfg *PredictExcelConfig) (*PredictExcelResult, error) {
	f, err := excelize.OpenFile(filePath)
	if err != nil {
		return nil, fmt.Errorf("打开Excel失败: %w", err)
	}
	defer f.Close()
	return parsePredictExcelFromFile(f, cfg)
}

// ParsePredictExcelFromReader 直接从 io.Reader 流式解析 Excel，不落盘到磁盘。
//
// 适用场景：
//   - HTTP multipart 上传场景（*multipart.File），用 file.Open() 得到 io.Reader；
//   - 任何"一次性消费 Excel 流"的入口，避免写临时文件再清理。
//
// 实现：使用 excelize.OpenReader 解析流式 xlsx（xlsx 本身就是 zip 压缩流，
// 可被 excelize 直接消费，无需先解压到磁盘）。语义与 ParsePredictExcel 强一致。
//
// 注意：
//   - reader 不会被内部关闭（与 Go 习惯一致，由调用方控制生命周期）；
//   - cfg 传 nil 时使用 DefaultPredictExcelConfig。
func ParsePredictExcelFromReader(r io.Reader, cfg *PredictExcelConfig) (*PredictExcelResult, error) {
	if r == nil {
		return nil, fmt.Errorf("Excel 输入流为空")
	}
	f, err := excelize.OpenReader(r)
	if err != nil {
		return nil, fmt.Errorf("解析Excel流失败: %w", err)
	}
	defer f.Close()
	return parsePredictExcelFromFile(f, cfg)
}

// parsePredictExcelFromFile 是 ParsePredictExcel / ParsePredictExcelFromReader
// 共用的核心解析逻辑：sheet1 + sheet2 + start_time 派生。
func parsePredictExcelFromFile(f *excelize.File, cfg *PredictExcelConfig) (*PredictExcelResult, error) {
	if cfg == nil {
		cfg = &DefaultPredictExcelConfig
	}
	if cfg.HeaderRow <= 0 {
		cfg.HeaderRow = 1
	}
	if cfg.DataStartRow <= cfg.HeaderRow {
		cfg.DataStartRow = cfg.HeaderRow + 1
	}

	// 1. 解析 Sheet1：历史 672 点。
	loadData, err := parseHistorySheet(f, cfg)
	if err != nil {
		return nil, err
	}

	// 2. start_time 派生：优先取未来Sheet 首行时间列，兜底用"历史末尾 + 15min"。
	//    必须在解析 Sheet2 之前拿到 —— Sheet2 无时间列时要用它按 15min 步进派生每点时间。
	startTime := ""
	rows, gErr := f.GetRows(cfg.ForecastSheetName)
	if gErr == nil && len(rows) >= cfg.DataStartRow {
		headerRow := rows[cfg.HeaderRow-1]
		tIdx := locateColumn(headerRow, cfg.ForecastTimeColName, -1)
		if tIdx >= 0 && tIdx < len(rows[cfg.DataStartRow-1]) {
			if _, timeStr, tErr := ParseTimeString(rows[cfg.DataStartRow-1][tIdx]); tErr == nil {
				startTime = timeStr
			}
		}
	}
	if startTime == "" {
		// 兜底：历史末尾 + 15min。
		if len(loadData) > 0 {
			if t, _, tErr := ParseTimeString(loadData[len(loadData)-1].Time); tErr == nil {
				startTime = t.Add(15 * 60 * 1000 * 1000 * 1000).Format(TimeLayoutStandard)
			}
		}
	}

	// 3. 解析 Sheet2：未来 96 点（温度/辐照度 + 带 time 的协变量点）。
	forecastTemp, forecastIrradiance, forecastData, err := parseForecastSheet(f, cfg, startTime)
	if err != nil {
		return nil, err
	}

	return &PredictExcelResult{
		LoadData:           loadData,
		ForecastData:       forecastData,
		ForecastTemp:       forecastTemp,
		ForecastIrradiance: forecastIrradiance,
		StartTime:          startTime,
	}, nil
}

// parseHistorySheet 解析 Sheet1 → []api.TrainLoadPoint（按时间升序）。
func parseHistorySheet(f *excelize.File, cfg *PredictExcelConfig) ([]api.TrainLoadPoint, error) {
	rows, err := f.GetRows(cfg.HistorySheetName)
	if err != nil {
		return nil, fmt.Errorf("读取历史Sheet失败: %w", err)
	}
	if len(rows) < cfg.DataStartRow {
		return nil, fmt.Errorf("历史Sheet数据行不足")
	}
	header := rows[cfg.HeaderRow-1]
	timeIdx := locateColumn(header, cfg.HistoryTimeColName, 0)
	powerIdx := locateColumn(header, cfg.HistoryPowerColName, 1)
	tempIdx := locateColumn(header, cfg.HistoryTempColName, 2)
	irrIdx := locateColumn(header, cfg.HistoryIrradianceColName, 3)
	if timeIdx < 0 || powerIdx < 0 {
		return nil, fmt.Errorf("历史Sheet表头缺少必要列: 时间=%d 功率=%d 温度=%d 辐照度=%d",
			timeIdx, powerIdx, tempIdx, irrIdx)
	}

	points := make([]api.TrainLoadPoint, 0, predictHistoryBuckets)
	for i := cfg.DataStartRow - 1; i < len(rows); i++ {
		row := rows[i]
		if isEmptyRow(row) {
			continue
		}
		if maxIdx(row) < powerIdx || maxIdx(row) < timeIdx {
			continue
		}
		_, timeStr, tErr := ParseTimeString(getCell(row, timeIdx))
		if tErr != nil {
			return nil, fmt.Errorf("历史Sheet第%d行时间解析失败: %w", i+1, tErr)
		}
		power, pErr := parseNumericCell(getCell(row, powerIdx))
		if pErr != nil {
			return nil, fmt.Errorf("历史Sheet第%d行功率解析失败: %w", i+1, pErr)
		}
		temp := parseOptionalNumericCell(getCell(row, tempIdx))
		irr := parseOptionalNumericCell(getCell(row, irrIdx))

		points = append(points, api.TrainLoadPoint{
			Time:       timeStr,
			Power:      power,
			Temp:       temp,
			Irradiance: irr,
		})
	}

	if len(points) != predictHistoryBuckets {
		return nil, fmt.Errorf("历史Sheet点数必须为 %d，实际 %d", predictHistoryBuckets, len(points))
	}

	// 按时间升序排列。
	sort.SliceStable(points, func(i, j int) bool {
		return points[i].Time < points[j].Time
	})
	return points, nil
}

// parseForecastSheet 解析 Sheet2 → (temps, irradiance, forecastData)。
//
// forecastData 是新协议产物：每点自带 time / temp / irradiance，
// 上游按"日内时刻编号"分组时靠 time 定位到具体钟点，
// 再与 load_data 中同时刻的 7 天历史序列配对成样本。
//
// 时间列的处理：
//   - 有"时间"列 → 直接取该列（用户手填，可能带秒）；
//   - 无"时间"列 → 按 startTime + 15min 步进派生，保证 96 点时间严格连续对齐。
//
// 返回的 temps / irradiance 保留给旧协议路径使用（兼容既有前端）。
func parseForecastSheet(f *excelize.File, cfg *PredictExcelConfig, startTime string) ([]float64, []float64, []api.ForecastDataPoint, error) {
	rows, err := f.GetRows(cfg.ForecastSheetName)
	if err != nil {
		return nil, nil, nil, fmt.Errorf("读取未来Sheet失败: %w", err)
	}
	if len(rows) < cfg.DataStartRow {
		return nil, nil, nil, fmt.Errorf("未来Sheet数据行不足")
	}
	header := rows[cfg.HeaderRow-1]
	timeIdx := locateColumn(header, cfg.ForecastTimeColName, -1)
	tempIdx := locateColumn(header, cfg.ForecastTempColName, 0)
	irrIdx := locateColumn(header, cfg.ForecastIrradianceColName, 1)
	if tempIdx < 0 {
		return nil, nil, nil, fmt.Errorf("未来Sheet表头缺少必要列: 温度=%d 辐照度=%d", tempIdx, irrIdx)
	}

	temps := make([]float64, 0, predictForecastBuckets)
	irrs := make([]float64, 0, predictForecastBuckets)
	points := make([]api.ForecastDataPoint, 0, predictForecastBuckets)
	// startBase 用于无时间列时按 15min 步进派生时间。
	startBase, _, startErr := ParseTimeString(startTime)
	for i := cfg.DataStartRow - 1; i < len(rows); i++ {
		row := rows[i]
		if isEmptyRow(row) {
			continue
		}
		if maxIdx(row) < tempIdx {
			continue
		}
		t, tErr := parseNumericCell(getCell(row, tempIdx))
		if tErr != nil {
			return nil, nil, nil, fmt.Errorf("未来Sheet第%d行温度解析失败: %w", i+1, tErr)
		}
		// 辐照度允许为 0（Load 场景不关心），缺列或单元空格视为 0。
		var irr float64
		if irrIdx >= 0 && maxIdx(row) >= irrIdx {
			irrStr := getCell(row, irrIdx)
			if irrStr != "" {
				parsed, perr := parseNumericCell(irrStr)
				if perr != nil {
					return nil, nil, nil, fmt.Errorf("未来Sheet第%d行辐照度解析失败: %w", i+1, perr)
				}
				irr = parsed
			}
		}
		temps = append(temps, t)
		irrs = append(irrs, irr)

		// 时间：优先取时间列；缺失时按 startTime + 15min×序号 派生。
		var ts string
		if timeIdx >= 0 && maxIdx(row) >= timeIdx {
			_, timeStr, perr := ParseTimeString(getCell(row, timeIdx))
			if perr != nil {
				return nil, nil, nil, fmt.Errorf("未来Sheet第%d行时间解析失败: %w", i+1, perr)
			}
			ts = timeStr
		} else {
			if startErr != nil {
				return nil, nil, nil, fmt.Errorf("未来Sheet缺少时间列，且 start_time(%q)无法解析以派生时间: %w", startTime, startErr)
			}
			ts = startBase.Add(time.Duration(len(points)) * 15 * time.Minute).Format("2006-01-02 15:04:05")
		}
		points = append(points, api.ForecastDataPoint{
			Time:       ts,
			Temp:       t,
			Irradiance: irr,
		})
	}

	if len(temps) != predictForecastBuckets {
		return nil, nil, nil, fmt.Errorf("未来Sheet点数必须为 %d，实际 %d", predictForecastBuckets, len(temps))
	}
	return temps, irrs, points, nil
}

// locateColumn 按表头名匹配列下标；未匹配则返回 fallback（兜底下标）。
//
// 注意：fallback 是 0-based 列下标；传 -1 表示"缺失也不兜底"。
func locateColumn(headerRow []string, colName string, fallback int) int {
	if colName == "" {
		return fallback
	}
	norm := normalizeHeader(colName)
	for i, h := range headerRow {
		if normalizeHeader(h) == norm {
			return i
		}
	}
	return fallback
}

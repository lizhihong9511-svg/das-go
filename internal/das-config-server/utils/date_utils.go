package utils

import (
	"fmt"
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/log"
	"time"
)

const (
	// NormDatePattern 标准日期格式 yyyy-MM-dd
	NormDatePattern = "2006-01-02"
	// NormDateTimePattern 标准日期时间格式 yyyy-MM-dd HH:mm:ss
	NormDateTimePattern = "2006-01-02 15:04:05"
	// NormDateTimeMsPattern 标准日期时间毫秒格式 yyyy-MM-dd HH:mm:ss.SSS
	NormDateTimeMsPattern = "2006/01/02 15:04:05.000"
)

// CommonDateUtil 通用日期工具类

// GetMillisecond 获取当前时间戳（毫秒）
func GetMillisecond() int64 {
	return time.Now().UnixMilli()
}

// GetDateTimeMsFormatByTimeStamp 根据时间戳获取格式化的日期字符串,格式为：yyyy-MM-dd HH:mm:ss.SSS
func GetDateTimeMsFormatByTimeStamp(timestamp int64) string {
	return time.UnixMilli(timestamp).Format(NormDateTimeMsPattern)
}

// GetDateTimeFormatByTimeStamp 根据时间戳获取格式化的日期字符串,格式为：yyyy-MM-dd HH:mm:ss
func GetDateTimeFormatByTimeStamp(timestamp int64) string {
	return time.UnixMilli(timestamp).Format(NormDateTimePattern)
}

// GetDateFormatByTimeStamp 根据时间戳获取格式化的日期字符串,格式为：yyyy-MM-dd
func GetDateFormatByTimeStamp(timestamp int64) string {
	return time.UnixMilli(timestamp).Format(NormDatePattern)
}

// GetDateTimeMsFormatByDate 根据Time类型获取格式化的日期字符串,格式为：yyyy-MM-dd HH:mm:ss.SSS
func GetDateTimeMsFormatByDate(t time.Time) string {
	return t.Format(NormDateTimeMsPattern)
}

// GetDateTimeFormatByDate 根据Time类型获取格式化的日期字符串,格式为：yyyy-MM-dd HH:mm:ss
func GetDateTimeFormatByDate(t time.Time) string {
	return t.Format(NormDateTimePattern)
}

// GetDateFormatByDate 根据Time类型获取格式化的日期字符串,格式为：yyyy-MM-dd
func GetDateFormatByDate(t time.Time) string {
	return t.Format(NormDatePattern)
}

// ParseStringToDate 将string类型的日期格式转换成Time类型
func ParseStringToDate(dateFormat string) (time.Time, error) {
	if dateFormat == "" {
		return time.Time{}, fmt.Errorf("日期字符串为空")
	}

	layouts := []string{
		NormDateTimeMsPattern,
		NormDateTimePattern,
		NormDatePattern,
		"2006/01/02 15:04:05",
		"2006/01/02",
		time.RFC3339,
	}

	for _, layout := range layouts {
		if t, err := time.ParseInLocation(layout, dateFormat, time.Local); err == nil {
			return t, nil
		}
	}

	return time.Time{}, fmt.Errorf("无法解析日期格式: %s, 只支持%s或者%s的格式",
		dateFormat, NormDatePattern, NormDateTimePattern)
}

// ParseDateTimeStringToLong 支持多种格式的字符串转换成时间戳（毫秒）
// 支持格式: yyyy-MM-dd HH:mm:ss, yyyy/MM/dd HH:mm:ss, yyyy-MM-dd
func ParseDateTimeStringToLong(dateString string) (int64, error) {
	if dateString == "" {
		return 0, fmt.Errorf("日期字符串为空")
	}

	// 支持多种日期格式
	layouts := []string{
		"2006-01-02 15:04:05", // yyyy-MM-dd HH:mm:ss
		"2006/01/02 15:04:05", // yyyy/MM/dd HH:mm:ss
		"2006-01-02",          // yyyy-MM-dd
		"2006/01/02",          // yyyy/MM/dd
		time.RFC3339,          // ISO 8601
	}

	for _, layout := range layouts {
		if t, err := time.ParseInLocation(layout, dateString, time.Local); err == nil {
			return t.UnixMilli(), nil
		}
	}

	return 0, fmt.Errorf("日期格式不正确: %s, 支持的格式: yyyy-MM-dd HH:mm:ss 或 yyyy/MM/dd HH:mm:ss", dateString)
}

// ParseDateTimeMsStringToLong yyyy-MM-dd HH:mm:ss.SSS格式的字符串 转换成时间戳（毫秒）
func ParseDateTimeMsStringToLong(dateString string) (int64, error) {
	if dateString == "" {
		return 0, fmt.Errorf("日期字符串为空")
	}

	t, err := time.ParseInLocation(NormDateTimeMsPattern, dateString, time.Local)
	if err != nil {
		return 0, fmt.Errorf("日期格式不正确,只支持%s的格式", NormDateTimeMsPattern)
	}

	return t.UnixMilli(), nil
}

// ParseDateStringToLong yyyy-MM-dd格式的字符串 转换成时间戳（毫秒）
func ParseDateStringToLong(dateString string) (int64, error) {
	if dateString == "" {
		return 0, fmt.Errorf("日期字符串为空")
	}

	t, err := time.ParseInLocation(NormDatePattern, dateString, time.Local)
	if err != nil {
		return 0, fmt.Errorf("日期格式不正确,只支持%s的格式", NormDatePattern)
	}

	return t.UnixMilli(), nil
}

// IsLegalDate 校验日期字符串格式是否正确
func IsLegalDate(dateString string) bool {
	if dateString == "" {
		return false
	}

	_, err := time.ParseInLocation(NormDateTimePattern, dateString, time.Local)
	if err == nil {
		return true
	}

	_, err = time.ParseInLocation(NormDatePattern, dateString, time.Local)
	return err == nil
}

// IsNotLegalDate 校验日期字符串格式是否不正确
func IsNotLegalDate(dateString string) bool {
	return !IsLegalDate(dateString)
}

// GetTodayTimeStamp 获取今天日期的时间戳:yyyy-MM-dd
func GetTodayTimeStamp() int64 {
	today := time.Now().Format(NormDatePattern)
	t, _ := time.ParseInLocation(NormDatePattern, today, time.Local)
	return t.UnixMilli()
}

// GetToday 获取今天日期字符串:yyyy-MM-dd
func GetToday() string {
	return time.Now().Format(NormDatePattern)
}

// IsThisYearSimple 判断时间是否为今年
func IsThisYearSimple(timeStr string) bool {
	if timeStr == "" {
		return false
	}

	// 假设时间格式为 "yyyy-MM-dd HH:mm:ss"
	t, err := time.Parse("2006-01-02 15:04:05", timeStr)
	if err != nil {
		return false
	}

	currentYear := time.Now().Year()
	return t.Year() == currentYear
}

// GetDateByStamp 根据时间戳获取格式化日期字符串
func GetDateByStamp(stamp int64) string {
	if stamp == 0 {
		return ""
	}

	// 将毫秒时间戳转换为秒
	t := time.UnixMilli(stamp)

	// 格式化为 "yyyy-MM-dd HH:mm:ss"
	return t.Format("2006-01-02 15:04:05")
}

// IsToday 判断日期是否为今天
func IsToday(dateStr string) bool {
	if dateStr == "" {
		return false
	}

	// 解析日期字符串
	t, err := time.Parse("2006-01-02", dateStr)
	if err != nil {
		return false
	}

	// 获取今天的日期
	now := time.Now()
	today := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, now.Location())

	// 获取解析日期的零点
	checkDate := time.Date(t.Year(), t.Month(), t.Day(), 0, 0, 0, 0, t.Location())

	return today.Equal(checkDate)
}

// DateToDay 将日期字符串转换为 yyyyMMdd 格式
// 输入格式：yyyy-MM-dd HH:mm:ss
// 输出格式：yyyyMMdd
func DateToDay(inputDate string) string {
	if inputDate == "" {
		return ""
	}

	// 解析输入日期
	t, err := time.Parse("2006-01-02 15:04:05", inputDate)
	if err != nil {
		log.Errorf("日期解析失败: %v, 输入: %s", err, inputDate)
		return ""
	}

	// 格式化为 yyyyMMdd
	return t.Format("20060102")
}

// DateToDayTimestamp 将日期字符串转换为时间戳（毫秒）
// 输入格式：yyyy-MM-dd HH:mm:ss
func DateToDayTimestamp(inputDate string) int64 {
	if inputDate == "" {
		return 0
	}

	// 解析输入日期（使用本地时区）
	t, err := time.ParseInLocation("2006-01-02 15:04:05", inputDate, time.Local)
	if err != nil {
		log.Errorf("日期解析失败: %v, 输入: %s", err, inputDate)
		return 0
	}

	// 返回毫秒时间戳（兼容 Go 1.17 以下版本）
	return t.Unix() * 1000
}

func GetYesterday(dateStr string) string {
	if dateStr == "" {
		return ""
	}

	// 解析日期
	t, err := time.Parse("20060102", dateStr)
	if err != nil {
		log.Errorf("日期解析失败: %v, 输入: %s", err, dateStr)
		return ""
	}

	// 减去1天
	yesterday := t.AddDate(0, 0, -1)

	// 格式化输出
	return yesterday.Format("20060102")
}

// AddDaysToDate 给日期添加天数
// 输入格式：yyyyMMdd
// 输出格式：yyyyMMdd
func AddDaysToDate(dateStr string, days int) string {
	if dateStr == "" {
		return ""
	}

	// 解析日期
	t, err := time.Parse("20060102", dateStr)
	if err != nil {
		log.Errorf("日期解析失败: %v, 输入: %s", err, dateStr)
		return ""
	}

	// 添加天数
	t = t.AddDate(0, 0, days)

	// 格式化输出
	return t.Format("20060102")
}

// DateFormatTimestamp 将毫秒时间戳格式化为日期字符串
// 输入：毫秒时间戳
// 输出：yyyy-MM-dd HH:mm:ss
func DateFormatTimestamp(timestamp int64) string {
	if timestamp == 0 {
		return ""
	}

	// 转换为秒
	sec := timestamp / 1000
	nsec := (timestamp % 1000) * 1000000

	// 格式化时间
	t := time.Unix(sec, nsec)
	return t.Format("2006-01-02 15:04:05")
}

// IsLegalDateTime 校验时间字符串格式是否正确
// 参数 dateString: 待校验的日期时间字符串
// 返回: 是否合法
func IsLegalDateTime(dateString string) bool {
	if dateString == "" {
		return false
	}

	// 使用严格模式解析时间
	_, err := time.Parse(NORM_DATETIME_PATTERN, dateString)
	return err == nil
}

const (
	// NORM_DATETIME_PATTERN 标准日期时间格式
	NORM_DATETIME_PATTERN = "2006-01-02 15:04:05"

	// NORM_DATE_PATTERN 标准日期格式
	NORM_DATE_PATTERN = "2006-01-02"
)

// GetFirstDayOfMonth 获取当月第一天（00:00:00）
// 返回: 格式为"yyyy-MM-dd HH:mm:ss"的字符串
func GetFirstDayOfMonth() string {
	// 获取当前时间
	now := time.Now()

	// 获取当前月的第一天
	firstDay := time.Date(now.Year(), now.Month(), 1, 0, 0, 0, 0, time.Local)

	// 格式化为字符串
	return firstDay.Format(NORM_DATETIME_PATTERN)
}

// GetLastDayOfMonth 获取当月最后一天（23:59:59）
// 返回: 格式为"yyyy-MM-dd HH:mm:ss"的字符串
func GetLastDayOfMonth() string {
	// 获取当前时间
	now := time.Now()

	// 获取下个月的第一天，然后减去1秒得到当前月的最后一天
	nextMonth := time.Date(now.Year(), now.Month()+1, 1, 0, 0, 0, 0, time.Local)
	lastDay := nextMonth.Add(-1 * time.Second)

	// 格式化为字符串
	return lastDay.Format(NORM_DATETIME_PATTERN)
}

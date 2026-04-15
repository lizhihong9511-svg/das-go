package utils

import (
	"time"
)

// GetDayOfStartTimeStamp 获取今天开始的时间戳
func GetDayOfStartTimeStamp() int64 {
	now := time.Now()
	startOfDay := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, now.Location())
	return startOfDay.UnixNano() / int64(time.Millisecond)
}

// GetDayOfEndTimeStamp 获取今天结束的时间戳
func GetDayOfEndTimeStamp() int64 {
	now := time.Now()
	endOfDay := time.Date(now.Year(), now.Month(), now.Day(), 23, 59, 59, int(999*time.Millisecond), now.Location())
	return endOfDay.UnixNano() / int64(time.Millisecond)
}

// GetWeekOfStartTimeStamp 获取该周开始的时间戳
func GetWeekOfStartTimeStamp() int64 {
	now := time.Now()
	weekday := int(now.Weekday())
	if weekday == 0 { // 如果是周日，则调整为上周一
		weekday = 7
	}
	startOfWeek := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, now.Location()).AddDate(0, 0, -(weekday - 1))
	return startOfWeek.UnixNano() / int64(time.Millisecond)
}

// GetWeekOfEndTimeStamp 获取该周结束的时间戳
func GetWeekOfEndTimeStamp() int64 {
	now := time.Now()
	weekday := int(now.Weekday())
	daysUntilSunday := 7 - weekday
	if weekday == 0 { // 如果是周日，则不需要额外增加天数
		daysUntilSunday = 0
	}
	endOfWeek := time.Date(now.Year(), now.Month(), now.Day(), 23, 59, 59, int(999*time.Millisecond), now.Location()).AddDate(0, 0, daysUntilSunday)
	return endOfWeek.UnixNano() / int64(time.Millisecond)
}

// GetMonthOfStartTimeStamp 获取该月的开始时间戳
func GetMonthOfStartTimeStamp() int64 {
	now := time.Now()
	startOfMonth := time.Date(now.Year(), now.Month(), 1, 0, 0, 0, 0, now.Location())
	return startOfMonth.UnixNano() / int64(time.Millisecond)
}

// GetMonthOfEndTimeStamp 获取该月的结束时间戳
func GetMonthOfEndTimeStamp() int64 {
	now := time.Now()
	nextMonth := time.Date(now.Year(), now.Month()+1, 1, 0, 0, 0, 0, now.Location())
	endOfMonth := nextMonth.Add(-time.Nanosecond).In(now.Location())
	return endOfMonth.UnixNano() / int64(time.Millisecond)
}

// GetYearOfStartTimeStamp 获取该年开始的时间戳
func GetYearOfStartTimeStamp() int64 {
	now := time.Now()
	startOfYear := time.Date(now.Year(), time.January, 1, 0, 0, 0, 0, now.Location())
	return startOfYear.UnixNano() / int64(time.Millisecond)
}

// GetYearOfEndTimeStamp 获取该年的结束时间戳
func GetYearOfEndTimeStamp() int64 {
	now := time.Now()
	endOfYear := time.Date(now.Year(), time.December, 31, 23, 59, 59, int(999*time.Millisecond), now.Location())
	return endOfYear.UnixNano() / int64(time.Millisecond)
}

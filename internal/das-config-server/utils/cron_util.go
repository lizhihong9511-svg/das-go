package utils

import (
	"fmt"

	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/log"
)

// Cron 类型常量
const (
	CronTypeSecond = 0 // 秒级
	CronTypeDay    = 1 // 天级
	CronTypeMonth  = 2 // 月级
	CronTypeWeek   = 3 // 周级
	CronTypeMinute = 4 // 分钟级
	CronTypeHour   = 5 // 小时级
)

// GetCron 将分钟数转换为 cron 表达式
// 参数 saveMinutes: 保存周期（分钟）
// 返回: cron 表达式（6段式，带秒）
func GetCron(saveMinutes int) string {
	// 转换为秒
	period := saveMinutes * 60
	return getCron(period)
}

// GetCronBySeconds 直接将秒数转换为 cron 表达式（用于测试）
// 参数 saveSeconds: 保存周期（秒）
// 返回: cron 表达式（6段式，带秒）
func GetCronBySeconds(saveSeconds int) string {
	return getCron(saveSeconds)
}

// getCron 秒转换成 cron 表达式
func getCron(period int) string {
	if period < 0 {
		return ""
	}
	if period == 0 {
		return "* * * * * ?"
	}

	hour := period / 3600
	minute := (period % 3600) / 60
	second := period % 60

	if period < 60 {
		// 秒级
		return createCronExpression(CronTypeSecond, &period, nil, nil, nil, nil, nil)
	} else if period < 3600 {
		// 分钟级
		return createCronExpression(CronTypeMinute, &second, &minute, nil, nil, nil, nil)
	} else if period < 86400 {
		// 小时级
		return createCronExpression(CronTypeHour, &second, &minute, &hour, nil, nil, nil)
	} else if period > 86400 && period < 86400*31 {
		// 天级
		hour = (period % 86400) / 3600
		day := period / 86400
		return createCronExpression(CronTypeDay, &second, &minute, &hour, &day, nil, nil)
	}

	log.Warn("输入的周期超过31天")
	return ""
}

// createCronExpression 构建 Cron 表达式
// jobType: 0=秒, 4=分钟, 5=小时, 1=天, 2=月, 3=周
func createCronExpression(jobType int, second, minute, hour, day *int, dayOfWeeks []int, dayOfMonths []int) string {
	var cronExp string

	// 处理秒、分、时（jobType 0/4/5）
	flag := (second != nil || minute != nil || hour != nil) && (jobType == CronTypeSecond || jobType == CronTypeMinute || jobType == CronTypeHour)

	if flag {
		// 秒
		if second != nil {
			if jobType == CronTypeSecond {
				cronExp += fmt.Sprintf("*/%d ", *second)
			} else {
				cronExp += fmt.Sprintf("%d ", *second)
			}
		} else {
			cronExp += "* "
		}

		// 分
		if minute != nil {
			if jobType == CronTypeMinute {
				cronExp += fmt.Sprintf("*/%d ", *minute)
			} else {
				cronExp += fmt.Sprintf("%d ", *minute)
			}
		} else {
			cronExp += "* "
		}

		// 时
		if hour != nil {
			if jobType == CronTypeHour {
				cronExp += fmt.Sprintf("*/%d ", *hour)
			} else {
				cronExp += " "
			}
		} else {
			cronExp += "* "
		}

		// 日 月
		cronExp += "* * "
		// 周
		cronExp += "?"
		return cronExp
	}

	// 处理天/周/月级（jobType 1/2/3）
	if second != nil && minute != nil && hour != nil {
		cronExp = fmt.Sprintf("%d %d %d ", *second, *minute, *hour)

		switch jobType {
		case CronTypeDay:
			// 每 N 天
			if day != nil {
				cronExp += fmt.Sprintf("*/%d ", *day)
			} else {
				cronExp += "* "
			}
			cronExp += "* ?"

		case CronTypeWeek:
			// 每周的哪几天执行
			cronExp += "?"
			cronExp += " * "
			for i, d := range dayOfWeeks {
				if i == 0 {
					cronExp += fmt.Sprintf("%d", d)
				} else {
					cronExp += fmt.Sprintf(",%d", d)
				}
			}

		case CronTypeMonth:
			// 每月的哪几天执行
			for i, d := range dayOfMonths {
				if i == 0 {
					cronExp += fmt.Sprintf("%d", d)
				} else {
					cronExp += fmt.Sprintf(",%d", d)
				}
			}
			cronExp += " * ?"
		}
	}

	return cronExp
}

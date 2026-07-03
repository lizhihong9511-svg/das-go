package utils

import "time"

/**
 * @author wangshuo1
 * @time 2026/5/21 11:53
 * @desc
 * @version 1.0
 */

func TimeToStringWithMS(t *time.Time) string {
	if t.IsZero() {
		return ""
	}
	return t.Format("2006-01-02 15:04:05.000")
}

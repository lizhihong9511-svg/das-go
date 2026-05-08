package common

import (
	"fmt"
	"strings"
)

// MemHeadProcess 用来处理跟内存库相关的关键字头和尾的处理
// 对应Java: MemHeadProcess
type MemHeadProcess struct{}

// CombinationInhibitionKey 组装最新的告警抑制唯一Key
// 参数 mrid: 点唯一标识
// 参数 mridType: 点类型
// 返回: 组装后的抑制告警Key，格式为 HEADER + TYPE + ":" + mRID
func CombinationInhibitionKey(mrid string, mridType int) string {
	if mrid == "" {
		return ""
	}
	// 组装抑制告警的格式应该为 HEADER + TYPE + ":" + mRID
	return fmt.Sprintf("%s%d:%s", INHIBITION_HEADER, mridType, mrid)
}

// DecomposeInhibitionKey 解析处理后的唯一标识
// 参数 key: 封装后的唯一标识
// 返回: 解析后的原始mrid
func DecomposeInhibitionKey(key string) string {
	if key == "" {
		return ""
	}
	if !strings.Contains(key, INHIBITION_HEADER) {
		return key
	}
	// 找Header之后的第一个":" 的方式，防止mrid里面出现":"
	index := strings.Index(key, ":")
	if index == -1 {
		return key
	}
	// 跳过 HEADER + TYPE 后的第一个冒号
	remainingKey := key[index+1:]
	secondIndex := strings.Index(remainingKey, ":")
	if secondIndex == -1 {
		return remainingKey
	}
	return remainingKey[secondIndex+1:]
}

// CombinationRealAlarm 组装实时告警唯一Key
// 参数 mrid: 唯一标识
// 参数 time: 时间戳
// 参数 mridType: 点类型
// 返回: 组装后的实时告警Key，格式为 HEADER + TYPE + ":" + mRID + ":" + time
func CombinationRealAlarm(mrid string, timestamp int64, mridType int) string {
	if mrid == "" {
		return ""
	}
	// 组装实时告警的格式应该为 HEADER + TYPE + ":" + mRID + ":" + time
	return fmt.Sprintf("%s%d:%s:%d", REAL_ALARM_HEADER, mridType, mrid, timestamp)
}

// DecomposeRealAlarm 解析封装后的key，分出点唯一标识
// 参数 key: 封装后的点唯一标识
// 返回: 解析后的原始mrid
func DecomposeRealAlarm(key string) string {
	if key == "" {
		return ""
	}
	if !strings.Contains(key, REAL_ALARM_HEADER) {
		return key
	}
	// 组装实时告警的格式应该为 HEADER + TYPE + ":" + mRID + ":" + time
	// 查找到Type位
	headerLen := len(REAL_ALARM_HEADER)
	firstIndex := strings.Index(key[headerLen:], ":")
	if firstIndex == -1 {
		return key
	}
	firstIndex += headerLen + 1

	// 查找到Time（最后一个冒号）
	lastIndex := strings.LastIndex(key, ":")
	if lastIndex == -1 || lastIndex <= firstIndex {
		return key
	}

	// 提取中间的mrid部分
	return key[firstIndex:lastIndex]
}

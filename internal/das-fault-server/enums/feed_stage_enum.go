package enums

/**
 * @author lizhihong
 * @description 馈线自动化模式枚举
 * @date 2023-12-01
 */

// FeedStageEnum 馈线自动化模式枚举
type FeedStageEnum string

// 枚举常量定义
const (
	FeedStageVoltageTime      FeedStageEnum = "VOLTAGE_TIME"      // 电压时间型
	FeedStageCurrent          FeedStageEnum = "CURRENT"           // 电流型
	FeedStageDifferential     FeedStageEnum = "DIFFERENTIAL"      // 差动型
	FeedStageLocalIntelligent FeedStageEnum = "LOCAL_INTELLIGENT" // 本地智能分布式
	FeedStageHybrid           FeedStageEnum = "HYBRID"            // 混合型
)

// String 获取中文描述
func (e FeedStageEnum) String() string {
	switch e {
	case FeedStageVoltageTime:
		return "电压时间型"
	case FeedStageCurrent:
		return "电流型"
	case FeedStageDifferential:
		return "差动型"
	case FeedStageLocalIntelligent:
		return "本地智能分布式"
	case FeedStageHybrid:
		return "混合型"
	default:
		return "未知馈线自动化模式"
	}
}

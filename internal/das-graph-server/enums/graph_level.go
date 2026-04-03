package enums

// GraphLevel 图形层级枚举
type GraphLevel string

const (
	// LevelOne 一级连接关系
	LevelOne GraphLevel = "LEVEL_ONE"
	// LevelTwo 二级连接关系
	LevelTwo GraphLevel = "LEVEL_TWO"
)

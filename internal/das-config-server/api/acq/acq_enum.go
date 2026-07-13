package acq

// AcqRedisTmpEnum 采集模块 redis临时数据前缀枚举
type AcqRedisTmpEnum string

const (
	//AcqYX  AcqRedisTmpEnum = "tmp_t_acq_yx:"  // 遥信
	//AcqYC  AcqRedisTmpEnum = "tmp_t_acq_yc:"  // 遥测
	//AcqYK  AcqRedisTmpEnum = "tmp_t_acq_yk:"  // 遥控
	//AcqDD  AcqRedisTmpEnum = "tmp_t_acq_dd:"  // 电度
	//AcqSET AcqRedisTmpEnum = "tmp_t_acq_set:" // 设置
	//AcqFW  AcqRedisTmpEnum = "tmp_t_acq_fw:"  // 防误
	AcqYX  AcqRedisTmpEnum = "update_t_acq_yx:"  // 遥信
	AcqYC  AcqRedisTmpEnum = "update_t_acq_yc:"  // 遥测
	AcqYK  AcqRedisTmpEnum = "update_t_acq_yk:"  // 遥控
	AcqDD  AcqRedisTmpEnum = "update_t_acq_dd:"  // 电度
	AcqSET AcqRedisTmpEnum = "update_t_acq_set:" // 设置
	AcqFW  AcqRedisTmpEnum = "update_t_acq_fw:"  // 防误
)

// Key 获取枚举对应的redis前缀
func (e AcqRedisTmpEnum) Key() string {
	return string(e)
}

// AcqTableEnum 采集模块表名枚举
type AcqTableEnum string

const (
	AcqTableYX  AcqTableEnum = "t_acq_yx"  // 遥信表
	AcqTableYC  AcqTableEnum = "t_acq_yc"  // 遥测表
	AcqTableYK  AcqTableEnum = "t_acq_yk"  // 遥控表
	AcqTableDD  AcqTableEnum = "t_acq_dd"  // 电度表
	AcqTableSET AcqTableEnum = "t_acq_set" // 设置表
	AcqTableFW  AcqTableEnum = "t_acq_fw"  // 防误表
)

// TableName 获取表名
func (e AcqTableEnum) TableName() string {
	return string(e)
}

package scada_api

type RedisTmpOperationEnum struct {
	Operation string
}

var (
	ADD  = RedisTmpOperationEnum{Operation: "add"}
	EDIT = RedisTmpOperationEnum{Operation: "edit"}
	DEL  = RedisTmpOperationEnum{Operation: "del"}
)

func (e RedisTmpOperationEnum) GetOperation() string {
	return e.Operation
}

type RedisTmpEnum struct {
	Key string
}

var (
	YX               = RedisTmpEnum{Key: "tmp_t_scada_yx:"}
	UPDATE_YX        = RedisTmpEnum{Key: "update_t_scada_yx:"}
	YC               = RedisTmpEnum{Key: "tmp_t_scada_yc:"}
	UPDATE_YC        = RedisTmpEnum{Key: "update_t_scada_yc:"}
	YK               = RedisTmpEnum{Key: "tmp_t_scada_yk:"}
	UPDATE_YK        = RedisTmpEnum{Key: "update_t_scada_yk:"}
	DD               = RedisTmpEnum{Key: "tmp_t_scada_dd:"}
	UPDATE_DD        = RedisTmpEnum{Key: "update_t_scada_dd:"}
	SET              = RedisTmpEnum{Key: "tmp_t_scada_set:"}
	UPDATE_SET       = RedisTmpEnum{Key: "update_t_scada_set:"}
	FW               = RedisTmpEnum{Key: "tmp_t_scada_fw:"}
	UPDATE_FW        = RedisTmpEnum{Key: "update_t_scada_fw:"}
	EQUIPMENT        = RedisTmpEnum{Key: "tmp_t_base_equipment:"}
	UPDATE_EQUIPMENT = RedisTmpEnum{Key: "update_t_scada_equipment:"}

	YX_ALARM         = RedisTmpEnum{Key: "tmp_t_scada_yx_alarm:"}
	YX_ALARM_UPDATE  = RedisTmpEnum{Key: "update_t_scada_yx_alarm:"}
	YC_ALARM         = RedisTmpEnum{Key: "tmp_t_scada_yc_alarm:"}
	YC_ALARM_UPDATE  = RedisTmpEnum{Key: "update_t_scada_yc_alarm:"}
	YK_ALARM         = RedisTmpEnum{Key: "tmp_t_scada_yk_alarm:"}
	YK_ALARM_UPDATE  = RedisTmpEnum{Key: "update_t_scada_yk_alarm:"}
	DD_ALARM         = RedisTmpEnum{Key: "tmp_t_scada_dd_alarm:"}
	DD_ALARM_UPDATE  = RedisTmpEnum{Key: "update_t_scada_dd_alarm:"}
	SET_ALARM        = RedisTmpEnum{Key: "tmp_t_scada_set_alarm:"}
	SET_ALARM_UPDATE = RedisTmpEnum{Key: "update_t_scada_set_alarm:"}
	FW_ALARM         = RedisTmpEnum{Key: "tmp_t_scada_fw_alarm:"}
)

func (e RedisTmpEnum) GetKey() string {
	return e.Key
}

type ScadaTableNameEnum struct {
	TableName string
}

var (
	TABLE_YX        = ScadaTableNameEnum{TableName: "t_scada_yx"}
	TABLE_YC        = ScadaTableNameEnum{TableName: "t_scada_yc"}
	TABLE_YK        = ScadaTableNameEnum{TableName: "t_scada_yk"}
	TABLE_DD        = ScadaTableNameEnum{TableName: "t_scada_dd"}
	TABLE_SET       = ScadaTableNameEnum{TableName: "t_scada_set"}
	TABLE_EQUIPMENT = ScadaTableNameEnum{TableName: "t_base_equipment"}
	TABLE_FW        = ScadaTableNameEnum{TableName: "t_scada_fw"}

	TABLE_YX_ALARM  = ScadaTableNameEnum{TableName: "t_scada_yx_alarm"}
	TABLE_YC_ALARM  = ScadaTableNameEnum{TableName: "t_scada_yc_alarm"}
	TABLE_YK_ALARM  = ScadaTableNameEnum{TableName: "t_scada_yk_alarm"}
	TABLE_DD_ALARM  = ScadaTableNameEnum{TableName: "t_scada_dd_alarm"}
	TABLE_SET_ALARM = ScadaTableNameEnum{TableName: "t_scada_set_alarm"}
	TABLE_FW_ALARM  = ScadaTableNameEnum{TableName: "t_scada_fw_alarm"}
)

func (e ScadaTableNameEnum) GetTableName() string {
	return e.TableName
}

type PointTypeEnum struct {
	Code int
	Name string
}

var (
	POINT_YX        = PointTypeEnum{Code: 1, Name: "遥信"}
	POINT_YC        = PointTypeEnum{Code: 2, Name: "遥测"}
	POINT_YK        = PointTypeEnum{Code: 3, Name: "遥控"}
	POINT_DD        = PointTypeEnum{Code: 4, Name: "电度"}
	POINT_SET       = PointTypeEnum{Code: 5, Name: "设置点"}
	POINT_LOGICAL   = PointTypeEnum{Code: 6, Name: "逻辑计算点"}
	POINT_STATISTIC = PointTypeEnum{Code: 7, Name: "统计点"}
)

func (e PointTypeEnum) GetCode() int {
	return e.Code
}

func (e PointTypeEnum) GetName() string {
	return e.Name
}

func PointTypeEnumFromMsgType(name string) *PointTypeEnum {
	if name == "" {
		return nil
	}
	all := []PointTypeEnum{
		POINT_YX, POINT_YC, POINT_YK, POINT_DD, POINT_SET, POINT_LOGICAL, POINT_STATISTIC,
	}
	for _, item := range all {
		if item.Name == name {
			return &item
		}
	}
	return nil
}

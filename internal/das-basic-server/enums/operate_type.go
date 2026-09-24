package enums

// OperateType 操作类型枚举，对应 Java OperateTypeEnums
type OperateType struct {
	Value int
	Desc  string
	Code  string
}

var (
	ManSetYc            = &OperateType{Value: 1, Desc: "人工置数", Code: "MAN_SET_YC"}
	ManSetYx            = &OperateType{Value: 2, Desc: "人工置位", Code: "MAN_SET_YX"}
	HangTag             = &OperateType{Value: 3, Desc: "挂牌", Code: "HANG_TAG"}
	DelTag              = &OperateType{Value: 4, Desc: "摘牌", Code: "DEL_TAG"}
	YxLock              = &OperateType{Value: 5, Desc: "遥信封锁", Code: "YX_LOCK"}
	YxUnlock            = &OperateType{Value: 6, Desc: "遥信解锁", Code: "YX_UNLOCK"}
	YcLock              = &OperateType{Value: 7, Desc: "遥测封锁", Code: "YC_LOCK"}
	YcUnlock            = &OperateType{Value: 8, Desc: "遥测解锁", Code: "YC_UNLOCK"}
	YkLock              = &OperateType{Value: 9, Desc: "遥控闭锁", Code: "YK_LOCK"}
	YkUnlock            = &OperateType{Value: 10, Desc: "遥控解锁", Code: "YK_UNLOCK"}
	YkCancelControl     = &OperateType{Value: 11, Desc: "遥控取消", Code: "YK_CANCEL_CONTROL"}
	YkPreControl        = &OperateType{Value: 12, Desc: "遥控预置", Code: "YK_PRE_CONTROL"}
	YkExecuteControl    = &OperateType{Value: 13, Desc: "遥控执行", Code: "YK_EXECUTE_CONTROL"}
	YkStraightControl   = &OperateType{Value: 14, Desc: "遥控直接控制", Code: "YK_STRAIGHT_CONTROL"}
	SuppressAlarm       = &OperateType{Value: 15, Desc: "抑制告警", Code: "SUPPRESS_ALARM"}
	CancelSuppressAlarm = &OperateType{Value: 16, Desc: "取消抑制告警", Code: "CANCEL_SUPPRESS_ALARM"}
	TempJumpAdd         = &OperateType{Value: 17, Desc: "临时跳接", Code: "TEMP_JUMP_ADD"}
	TempJumpRemove      = &OperateType{Value: 18, Desc: "取消临时跳接", Code: "TEMP_JUMP_REMOVE"}
	AddTextRemark       = &OperateType{Value: 19, Desc: "添加文本备注", Code: "ADD_TEXT_REMARK"}
	DelTextRemark       = &OperateType{Value: 20, Desc: "删除文本备注", Code: "DEL_TEXT_REMARK"}
	AddEventRemark      = &OperateType{Value: 21, Desc: "添加事件备注", Code: "ADD_EVENT_REMARK"}
	DelEventRemark      = &OperateType{Value: 22, Desc: "删除事件备注", Code: "DEL_EVENT_REMARK"}
)

var operateTypeValues []*OperateType

func init() {
	operateTypeValues = []*OperateType{
		ManSetYc, ManSetYx, HangTag, DelTag, YxLock, YxUnlock,
		YcLock, YcUnlock, YkLock, YkUnlock, YkCancelControl, YkPreControl,
		YkExecuteControl, YkStraightControl, SuppressAlarm, CancelSuppressAlarm,
		TempJumpAdd, TempJumpRemove, AddTextRemark, DelTextRemark, AddEventRemark, DelEventRemark,
	}
}

// GetByCode 根据 code 获取枚举
func GetByCode(code string) *OperateType {
	if code == "" {
		return nil
	}
	for _, e := range operateTypeValues {
		if e.Code == code {
			return e
		}
	}
	return nil
}

// GetByValue 根据 value 获取枚举
func GetByValue(value int) *OperateType {
	for _, e := range operateTypeValues {
		if e.Value == value {
			return e
		}
	}
	return nil
}

// @File operation_i18n.go
// @Description 操作记录枚举的英文描述（与 operation_req.go 中的中文描述一一对应）
// @Note    中文描述函数保持不变，英文描述单独提供，由调用方按请求语言选择。

package history

// GetOperateTypeDescEn 获取操作类型英文描述。
func (ot OperateType) GetOperateTypeDescEn() string {
	switch ot {
	case YKCancel:
		return "Remote control cancel"
	case YKSelect:
		return "Selective control preset"
	case YKExecute:
		return "Selective control execute"
	case YKDirectSelect:
		return "Direct control preset"
	case YKDirectExecute:
		return "Direct control execute"
	case CancelManset:
		return "Cancel manual set"
	case Manset:
		return "Manual set"
	case CancelHangtag:
		return "Remove tag"
	case Hangtag:
		return "Tag"
	case Setpoint:
		return "Setpoint"
	case YTCancel:
		return "Telemetry adjust cancel"
	case YTSelect:
		return "Selective adjust preset"
	case YTExecute:
		return "Selective adjust execute"
	case YTDirectSelect:
		return "Direct adjust preset"
	case YTDirectExecute:
		return "Direct adjust execute"
	case Fangwu:
		return "Misoperation check"
	case ManualReset:
		return "Manual reset"
	case CALL:
		return "General interrogation"
	case CALLYx:
		return "General interrogation (YX)"
	case CALLYc:
		return "General interrogation (YC)"
	case AUDIT:
		return "Remote control approval"
	case PWParamGet:
		return "Parameter read"
	case PWParamSet:
		return "Parameter write"
	case PWParamActivate:
		return "Parameter activate"
	case PWParamCancel:
		return "Parameter cancel"
	case LoginLogout:
		return "Login/Logout"
	case UserMgr:
		return "User management"
	default:
		return "Unknown operation type"
	}
}

// GetOperateResultDescEn 获取操作结果英文描述。
func (or OperateResult) GetOperateResultDescEn() string {
	switch or {
	case Request:
		return "Requested"
	case Failed:
		return "Failed"
	case Success:
		return "Succeeded"
	case Timeout:
		return "Timeout"
	default:
		return "Unknown operation result"
	}
}

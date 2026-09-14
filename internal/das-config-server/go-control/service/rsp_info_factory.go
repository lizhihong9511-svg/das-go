package service

import (
	"log"
	"time"

	"git.utapp.cn/das-go/internal/das-config-server/go-control/config"
	"git.utapp.cn/das-go/internal/das-config-server/go-control/model"
)

// RspInfoFactory 遥控响应信息工厂类
type RspInfoFactory struct{}

// NewRspInfoFactory 创建新的响应信息工厂
func NewRspInfoFactory() *RspInfoFactory {
	return &RspInfoFactory{}
}

// CreateCtrlRspInfo 创建遥控响应信息
func (f *RspInfoFactory) CreateCtrlRspInfo(reqInfo *model.CtrlReqInfo, resultReason *model.YKResultReason) *model.CtrlRspInfo {
	rspInfo := &model.CtrlRspInfo{
		RspInfo: model.RspInfo{
			Result: resultReason.YKResult.Value(),
			Reason: resultReason.Reason,
			Code:   reqInfo.Code,
			Time:   reqInfo.Time,
			UUID:   reqInfo.UUID,
		},
	}

	// 为每个请求数据创建响应数据
	for _, reqData := range reqInfo.Data {
		rspData := f.toControlRspData(reqData, resultReason.YKResult.Value(), resultReason.Reason)
		rspInfo.Data = append(rspInfo.Data, rspData)
	}

	return rspInfo
}

// CreateRspInfo 根据任务信息生成遥控响应信息
// 参照 Java RspInfoFactory.create(YKTaskInfo taskInfo, int result, String reason)
func (f *RspInfoFactory) CreateRspInfo(taskInfo *model.YKTaskInfo, result int, reason string) interface{} {
	if taskInfo == nil {
		log.Println("CreateRspInfo failed: taskInfo is nil")
		return nil
	}

	var rspInfo interface{}
	switch taskInfo.YKType {
	case model.Cancel, model.Select, model.Execute, model.Directctrl:
		rspInfo = f.createCtrlRspInfo(taskInfo, result, reason)
	case model.Setpoint:
		rspInfo = f.createSetpointRspInfo(taskInfo, result, reason)
	case model.PWCallYx:
		rspInfo = f.createPWCallRspInfo(taskInfo, result, reason, config.YkCodePwCallYxRsp, "总召遥信")
	case model.PWCallYc:
		rspInfo = f.createPWCallRspInfo(taskInfo, result, reason, config.YkCodePwCallYcRsp, "总召遥测")
	case model.PWParamGet, model.PWParamSet, model.PWParamActivate, model.PWParamCancel:
		rspInfo = f.createPWParamRspInfo(taskInfo, result, reason)
	default:
		log.Printf("CreateRspInfo failed: wrong ykType '%s'", taskInfo.YKType.String())
		return nil
	}

	if rspInfo != nil {
		f.fillRspInfoCommonFields(rspInfo, taskInfo)
	}
	return rspInfo
}

// createCtrlRspInfo 创建遥控响应信息（取消/预置/执行/直控）
// 支持批量同发任务：当 taskInfo.BatchYKData 非空时，遍历生成 N 条响应；否则按单点逻辑用 YKData 生成 1 条
func (f *RspInfoFactory) createCtrlRspInfo(taskInfo *model.YKTaskInfo, result int, reason string) *model.CtrlRspInfo {
	code := config.YkCodeYkRsp
	if taskInfo.Code == config.YkCodeYtReq {
		code = config.YkCodeYtRsp
	}
	rspInfo := &model.CtrlRspInfo{
		RspInfo: model.RspInfo{Code: code},
	}
	// 批量同发场景：遍历 BatchYKData 生成每 mrid 独立的响应
	if len(taskInfo.BatchYKData) > 0 {
		for _, batchData := range taskInfo.BatchYKData {
			rspInfo.Data = append(rspInfo.Data, f.toControlRspData(batchData, result, reason))
		}
		return rspInfo
	}
	// 单点场景：原逻辑
	rspInfo.Data = append(rspInfo.Data, f.toControlRspData(taskInfo.YKData, result, reason))
	return rspInfo
}

// createSetpointRspInfo 创建设点响应信息
// 支持批量同发任务：当 taskInfo.BatchYKData 非空时，遍历生成 N 条响应；否则按单点逻辑用 YKData 生成 1 条。
// 展开为 N 条后，网关代理会逐点写 t_tmp_control_result:{uuid}:{mrid} 并逐点推送前端，
// 同步接口与前端即可拿到每个 mrid 的结果。
func (f *RspInfoFactory) createSetpointRspInfo(taskInfo *model.YKTaskInfo, result int, reason string) *model.CtrlRspInfo {
	rspInfo := &model.CtrlRspInfo{
		RspInfo: model.RspInfo{Code: config.YkCodeSetpointRsp},
	}
	// 批量同发场景：遍历 BatchYKData 生成每 mrid 独立的响应
	if len(taskInfo.BatchYKData) > 0 {
		for _, batchData := range taskInfo.BatchYKData {
			rspInfo.Data = append(rspInfo.Data, f.toSetpointRspData(batchData.MRID, result, reason))
		}
		return rspInfo
	}
	// 单点场景：原逻辑
	rspInfo.Data = append(rspInfo.Data, f.toSetpointRspData(taskInfo.YKData.MRID, result, reason))
	return rspInfo
}

// toSetpointRspData 构建设点响应数据
func (f *RspInfoFactory) toSetpointRspData(mrid string, result int, reason string) model.CtrlRspData {
	rspData := model.CtrlRspData{
		MRID:   mrid,
		Result: result,
		Type:   int(model.Setpoint),
		Reason: reason,
	}
	if result == config.YKRspResultSuccess {
		rspData.Reason = "设点-成功"
	}
	return rspData
}

// createPWCallRspInfo 创建配网总召响应信息
func (f *RspInfoFactory) createPWCallRspInfo(taskInfo *model.YKTaskInfo, result int, reason string, code string, oper string) *model.PWCallRspInfo {
	rspInfo := &model.PWCallRspInfo{
		RspInfo: model.RspInfo{Code: code},
	}
	callRspData := model.PWCallRspData{Paras: make(map[string]any)}
	if taskInfo.PwBaseData != nil {
		switch pwData := taskInfo.PwBaseData.(type) {
		case model.PWCallReqData:
			callRspData.PWBaseData = pwData.PWBaseData
		case *model.PWCallReqData:
			callRspData.PWBaseData = pwData.PWBaseData
		case model.PWBaseData:
			callRspData.PWBaseData = pwData
		case *model.PWBaseData:
			callRspData.PWBaseData = *pwData
		}
	}
	callRspData.Result = result
	if result == config.YKRspResultSuccess {
		callRspData.Reason = oper + "-成功"
	} else {
		callRspData.Reason = reason
	}
	rspInfo.Data = callRspData
	return rspInfo
}

// createPWParamRspInfo 创建配网参数响应信息
func (f *RspInfoFactory) createPWParamRspInfo(taskInfo *model.YKTaskInfo, result int, reason string) *model.PWParamRspInfo {
	var code, oper string
	switch taskInfo.YKType {
	case model.PWParamGet:
		code = config.YkCodePwParamGetRsp
		oper = "参数查询"
	case model.PWParamSet:
		code = config.YkCodePwParamSetRsp
		oper = "参数设置"
	case model.PWParamActivate:
		code = config.YkCodePwParamActivateRsp
		oper = "参数激活"
	case model.PWParamCancel:
		code = config.YkCodePwParamCancelRsp
		oper = "取消参数设置"
	}
	rspInfo := &model.PWParamRspInfo{
		RspInfo: model.RspInfo{Code: code},
	}
	paramRspData := model.PWParamRspData{Paras: make(map[string]any), Area: "0"}
	if taskInfo.PwBaseData != nil {
		switch pwData := taskInfo.PwBaseData.(type) {
		case model.PWParamReqData:
			paramRspData.PWBaseData = pwData.PWBaseData
		case *model.PWParamReqData:
			paramRspData.PWBaseData = pwData.PWBaseData
		case model.PWBaseData:
			paramRspData.PWBaseData = pwData
		case *model.PWBaseData:
			paramRspData.PWBaseData = *pwData
		}
	}
	paramRspData.Result = result
	if result == config.YKRspResultSuccess {
		paramRspData.Reason = oper + "-成功"
	} else {
		paramRspData.Reason = reason
	}
	rspInfo.Data = paramRspData
	return rspInfo
}

// ctrlReqDataToBaseDataWithResult 将 CtrlReqData 转换为 BaseDataWithResult
func (f *RspInfoFactory) ctrlReqDataToBaseDataWithResult(reqData model.CtrlReqData, result int, reason string) model.BaseDataWithResult {
	return f.baseDataToBaseDataWithResult(model.BaseData{
		MRID:          reqData.MRID,
		Value:         reqData.Value,
		Type:          reqData.Type,
		Name:          reqData.Name,
		EquipmentMRID: reqData.EquipmentMRID,
		Extend:        reqData.Extend,
	}, result, reason)
}

// baseDataToBaseDataWithResult 将 BaseData 转换为 BaseDataWithResult
func (f *RspInfoFactory) baseDataToBaseDataWithResult(baseData model.BaseData, result int, reason string) model.BaseDataWithResult {
	bdwr := model.BaseDataWithResult{BaseData: baseData, Result: result}
	if result == config.YKRspResultSuccess {
		bdwr.Reason = "成功"
	} else {
		bdwr.Reason = reason
	}
	return bdwr
}

// fillRspInfoCommonFields 填充响应信息公共字段
// 参照 Java: BeanUtil.copyProperties(taskInfo, rspInfo) + setTime + setResult(Success) + setReason("")
func (f *RspInfoFactory) fillRspInfoCommonFields(rspInfo interface{}, taskInfo *model.YKTaskInfo) {
	now := time.Now().UnixMilli()
	fill := func(r *model.RspInfo) {
		r.Operator = taskInfo.Operator
		r.UUID = taskInfo.UUID
		r.Token = taskInfo.Token
		r.FaultId = ""
		r.Time = now
		r.Result = config.YKRspResultSuccess
		r.Reason = ""
	}
	switch r := rspInfo.(type) {
	case *model.CtrlRspInfo:
		fill(&r.RspInfo)
	case *model.PWCallRspInfo:
		fill(&r.RspInfo)
	case *model.PWParamRspInfo:
		fill(&r.RspInfo)
	}
}

// toControlRspData 将遥控请求数据转换成响应数据
func (f *RspInfoFactory) toControlRspData(reqData model.CtrlReqData, result int, reason string) model.CtrlRspData {
	rspData := model.CtrlRspData{
		MRID:   reqData.MRID,
		Result: result,
		Extend: reqData.Extend,
		Type:   reqData.Type,
	}

	// 根据结果设置响应原因
	if result == int(model.YKRspResultSuccess) {
		var oper string
		switch reqData.Type {
		case int(model.Cancel):
			oper = "取消"
		case int(model.Select):
			oper = "预置"
		case int(model.Execute):
			oper = "执行"
		case int(model.Directctrl):

			oper = "直接控制"
		default:
			oper = "未知操作"
		}
		rspData.Reason = oper + "-成功"
	} else {
		rspData.Reason = reason
	}

	return rspData
}

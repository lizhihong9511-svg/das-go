package service

import (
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

// toControlRspData 将遥控请求数据转换成响应数据
func (f *RspInfoFactory) toControlRspData(reqData model.CtrlReqData, result int, reason string) model.CtrlRspData {
	rspData := model.CtrlRspData{
		MRID:   reqData.MRID,
		Result: result,
		Extend: reqData.Extend,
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

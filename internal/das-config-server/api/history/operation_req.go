package history

// OperationReqDTO 操作记录查询请求
type OperationReqDTO struct {
	DeviceId *string `json:"deviceId" form:"deviceId"` // 设备 ID
	Uuid     *string `json:"uuid" form:"uuid"`         // 任务 UUID
}

type OperationHistoryDTO struct {
	Page                *int64 `json:"page" form:"page"`
	Rows                *int64 `json:"rows" form:"rows"`
	BeginTime           string `json:"beginTime" form:"beginTime"`
	EndTime             string `json:"endTime" form:"endTime"`
	Mrids               string `json:"mrids" form:"mrids"`
	EquipmentMrids      string `json:"equipmentMrids" form:"equipmentMrids"`
	SubregionMrid       string `json:"subregionMrid" form:"subregionMrid"`
	StationMrid         string `json:"stationMrid" form:"stationMrid"`
	FeederMrid          string `json:"feederMrid" form:"feederMrid"`
	AreaMrid            string `json:"areaMrid" form:"areaMrid"`
	RadioAreaMrid       string `json:"radioAreaMrid" form:"radioAreaMrid"`
	ElectricityUserMrid string `json:"electricityUserMrid" form:"electricityUserMrid"`
	TypeListStr         string `json:"typeListStr" form:"typeListStr"`
	EquipmentType       int64  `json:"equipmentType" form:"equipmentType"`
	EquipmentSmallType  int64  `json:"equipmentSmallType" form:"equipmentSmallType"`
	Keyword             string `json:"keyword" form:"keyword"`
	Operator            string `json:"operator" form:"operator"`
}

type THistoryOperateVO struct {
	Id                      *int64 `json:"id" form:"id"`
	Mrid                    string `json:"mrid" form:"mrid"`
	Name                    string `json:"name" form:"name"`
	Type                    string `json:"type" form:"type"`                   // 操作类型: 0遥控取消,1选控选择,2选控执行,3直控选择,4直控执行,5取消人工置数,6人工置数,7取消挂牌,8挂牌
	Result                  string `json:"result" form:"result"`               // 操作结果: -1请求,0失败,1成功,2超时
	Operator                string `json:"operator" form:"operator"`           // 操作人
	Value                   string `json:"value" form:"value"`                 // 动作/值
	Time                    string `json:"time" form:"time"`                   // 确认时间
	Content                 string `json:"content" form:"content"`             // 操作内容
	EquipmentMrid           string `json:"equipmentMrid" form:"equipmentMrid"` // 设备
	EquipmentName           string `json:"equipmentName" form:"equipmentName"` // 设备名称
	SubregionMrid           string `json:"subregionMrid" form:"subregionMrid"`
	SubregionMridName       string `json:"subregionMridName" form:"subregionMridName"`
	StationMrid             string `json:"stationMrid" form:"stationMrid"`
	StationMridName         string `json:"stationMridName" form:"stationMridName"`
	FeederMrid              string `json:"feederMrid" form:"feederMrid"`
	FeederMridName          string `json:"feederMridName" form:"feederMridName"`
	AreaMrid                string `json:"areaMrid" form:"areaMrid"`
	AreaMridName            string `json:"areaMridName" form:"areaMridName"`
	RadioAreaMrid           string `json:"radioAreaMrid" form:"radioAreaMrid"`
	RadioAreaMridName       string `json:"radioAreaMridName" form:"radioAreaMridName"`
	ElectricityUserMrid     string `json:"electricityUserMrid" form:"electricityUserMrid"`
	ElectricityUserMridName string `json:"electricityUserMridName" form:"electricityUserMridName"`
	GraphId                 string `json:"graphId" form:"graphId"`
	GraphName               string `json:"graphName" form:"graphName"`
	Reason                  string `json:"reason" form:"reason"` // 操作理由
	EquipmentType           int    `json:"equipmentType" form:"equipmentType"`
	EquipmentSmallType      int    `json:"equipmentSmallType" form:"equipmentSmallType"`
	Params                  string `json:"params" form:"params"` // 参数
}

type IPageTHistoryOperateVO struct {
	Pages   int64                `json:"pages" form:"pages"`
	Total   int64                `json:"total" form:"total"`
	Records []*THistoryOperateVO `json:"records" form:"records"`
}

// OperateType 操作类型枚举
type OperateType int

const (
	YKCancel        OperateType = 0   // 遥控取消
	YKSelect        OperateType = 1   // 选控预置
	YKExecute       OperateType = 2   // 选控执行
	YKDirectSelect  OperateType = 3   // 直控预置
	YKDirectExecute OperateType = 4   // 直控执行
	CancelManset    OperateType = 5   // 取消人工置数
	Manset          OperateType = 6   // 人工置数
	CancelHangtag   OperateType = 7   // 取消挂牌
	Hangtag         OperateType = 8   // 挂牌
	Setpoint        OperateType = 9   // 设点
	YTCancel        OperateType = 10  // 遥调取消
	YTSelect        OperateType = 11  // 选调预置
	YTExecute       OperateType = 12  // 选调执行
	YTDirectSelect  OperateType = 13  // 直调预置
	YTDirectExecute OperateType = 14  // 直调执行
	Fangwu          OperateType = 15  // 防误校验
	ManualReset     OperateType = 16  // 手动复归
	CALL            OperateType = 17  // 总召
	CALLYx          OperateType = 18  // 总召遥信
	CALLYc          OperateType = 19  // 总召遥测
	AUDIT           OperateType = 20  // 遥控审批
	PWParamGet      OperateType = 21  // 参数查询
	PWParamSet      OperateType = 22  // 参数设置
	PWParamActivate OperateType = 23  // 参数激活
	PWParamCancel   OperateType = 24  // 撤销参数设置
	LoginLogout     OperateType = 100 // 登录/注销
	UserMgr         OperateType = 101 // 用户管理
)

// GetOperateTypeDesc 获取操作类型描述
func (ot OperateType) GetOperateTypeDesc() string {
	switch ot {
	case YKCancel:
		return "遥控取消"
	case YKSelect:
		return "选控预置"
	case YKExecute:
		return "选控执行"
	case YKDirectSelect:
		return "直控预置"
	case YKDirectExecute:
		return "直控执行"
	case CancelManset:
		return "取消人工置数"
	case Manset:
		return "人工置数"
	case CancelHangtag:
		return "取消挂牌"
	case Hangtag:
		return "挂牌"
	case Setpoint:
		return "设点"
	case YTCancel:
		return "遥调取消"
	case YTSelect:
		return "选调预置"
	case YTExecute:
		return "选调执行"
	case YTDirectSelect:
		return "直调预置"
	case YTDirectExecute:
		return "直调执行"
	case Fangwu:
		return "防误校验"
	case ManualReset:
		return "手动复归"
	case CALL:
		return "总召"
	case CALLYx:
		return "总召遥信"
	case CALLYc:
		return "总召遥测"
	case AUDIT:
		return "遥控审批"
	case PWParamGet:
		return "参数查询"
	case PWParamSet:
		return "参数设置"
	case PWParamActivate:
		return "参数激活"
	case PWParamCancel:
		return "撤销参数设置"
	case LoginLogout:
		return "登录/注销"
	case UserMgr:
		return "用户管理"
	default:
		return "未知操作类型"
	}
}

// OperateResult 操作结果枚举
type OperateResult int

const (
	Request OperateResult = -1 // 请求
	Failed  OperateResult = 0  // 失败
	Success OperateResult = 1  // 成功
	Timeout OperateResult = 2  // 超时
)

// GetOperateResultDesc 获取操作结果描述
func (or OperateResult) GetOperateResultDesc() string {
	switch or {
	case Request:
		return "请求"
	case Failed:
		return "失败"
	case Success:
		return "成功"
	case Timeout:
		return "超时"
	default:
		return "未知操作结果"
	}
}

package api

type BatchDeleteMridsDTO struct {
	Mrid string `json:"mrid" form:"mrid"` //点唯一标识

	Mrids string `json:"mrids" form:"mrids"` //点唯一标识列表,用逗号分隔

	MridList []string `json:"mridList" form:"mridList"` //点唯一标识列表

	MridIntList []int64 `json:"mridIntList" form:"mridIntList"` //点唯一标识列表

	IdList []string `json:"idList" form:"idList"` //ID列表
}

type DevicesObjectDTO struct {
	Mrid         string   `json:"mrid" form:"mrid"`                 //点唯一标识
	Digitals     []string `json:"digitals" form:"digitals"`         //遥信点的属性名列表.
	Analogs      []string `json:"analogs" form:"analogs"`           //遥测点的属性名列表.
	Controls     []string `json:"controls" form:"controls"`         //遥控点的属性名列表.
	SetPoints    []string `json:"setPoints" form:"setPoints"`       //定值点的属性名列表.
	Statics      []string `json:"statics" form:"statics"`           //静态点的属性名列表.
	Calculations []string `json:"calculations" form:"calculations"` //计算点的属性名列表.
	Ledger       []string `json:"ledger" form:"ledger"`             //台账点的属性名列表.
}

type ObjectDataDTO struct {
	Type string              `json:"type" form:"type"` //对象类型"data_device(设备);data_subregion(区域);data_feeder(馈线);data_powerArea(供区);data_radioArea(台区);data_electricityUser(用电用户))"
	Data []*DevicesObjectDTO `json:"data" form:"data"` //模型信息
}

type DeviceObject struct {
	Mrid         string              `json:"mrid" form:"mrid"`                 //点唯一标识
	Digitals     []DeviceObjectPoint `json:"digitals" form:"digitals"`         //遥信点的属性名列表.
	Analogs      []DeviceObjectPoint `json:"analogs" form:"analogs"`           //遥测点的属性名列表.
	Controls     []DeviceObjectPoint `json:"controls" form:"controls"`         //遥控点的属性名列表.
	SetPoints    []DeviceObjectPoint `json:"setPoints" form:"setPoints"`       //定值点的属性名列表.
	Statics      []DeviceObjectPoint `json:"statics" form:"statics"`           //静态点的属性名列表.
	Calculations []DeviceObjectPoint `json:"calculations" form:"calculations"` //计算点的属性名列表.
	Ledger       []Ledger            `json:"ledger" form:"ledger"`             //台账点的属性名列表.
}

type DeviceObjectPoint struct {
	Mrid     string  `json:"mrid" form:"mrid"`         //点唯一标识
	AttrName string  `json:"attrName" form:"attrName"` //属性名
	Desc     string  `json:"desc" form:"desc"`         //描述
	Value    float64 `json:"value" form:"value"`       //值
	Quality  int64   `json:"quality" form:"quality"`   //质量
	Enabled  int64   `json:"enabled" form:"enabled"`   //是否启用
}

type Ledger struct {
	ModelIndex int    `json:"modelIndex" form:"modelIndex"`
	Name       string `json:"name" form:"name"`
	Desc       string `json:"desc" form:"desc"`
	Value      string `json:"value" form:"value"`
}

type EconomicStrategyVo struct {
	Id                    string                     `json:"id" form:"id"`                             //主键
	MicrogridMrid         string                     `json:"microgridMrid" form:"microgridMrid"`       //微电网唯一标识
	StartTime             string                     `json:"startTime" form:"startTime"`               //开始时间
	EndTime               string                     `json:"endTime" form:"endTime"`                   //结束时间
	RegulationTarget      string                     `json:"regulationTarget" form:"regulationTarget"` //调节目标
	ElectricityPrice      float64                    `json:"electricityPrice" form:"electricityPrice"` //电价
	OperationUser         string                     `json:"operationUser" form:"operationUser"`       //操作用户
	EconomicStrategyInfos []*EconomicStrategyInfoDTO `json:"economicStrategyInfos" form:"economicStrategyInfos"`
}

type EconomicStrategyInfoDTO struct {
	Id                 string `json:"id" form:"id"`                                 //主键
	StrategyId         string `json:"strategyId" form:"strategyId"`                 //策略ID
	RegulationResource string `json:"regulationResource" form:"regulationResource"` //调节资源
	TargetStatus       string `json:"targetStatus" form:"targetStatus"`             //目标状态
	Priority           int64  `json:"priority" form:"priority"`                     //优先级
	OperationUser      string `json:"operationUser" form:"operationUser"`           //操作用户
}

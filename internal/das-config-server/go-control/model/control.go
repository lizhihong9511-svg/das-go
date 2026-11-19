package model

import (
	"encoding/json"
	"fmt"
	"strconv"
)

// StringMap 是一个兼容数字、布尔等类型的 map[string]string
// JSON 反序列化时会自动将非字符串值转为字符串
type StringMap map[string]string

// UnmarshalJSON 实现 json.Unmarshaler 接口
func (m *StringMap) UnmarshalJSON(data []byte) error {
	var raw map[string]interface{}
	if err := json.Unmarshal(data, &raw); err != nil {
		return err
	}

	*m = make(StringMap, len(raw))
	for k, v := range raw {
		switch val := v.(type) {
		case string:
			(*m)[k] = val
		case float64:
			(*m)[k] = strconv.FormatFloat(val, 'f', -1, 64)
		case bool:
			(*m)[k] = strconv.FormatBool(val)
		case nil:
			(*m)[k] = ""
		default:
			(*m)[k] = fmt.Sprintf("%v", v)
		}
	}
	return nil
}

// ReqInfo 请求信息基类
type ReqInfo struct {
	Code     string `json:"code"`
	Time     int64  `json:"time"`
	Operator string `json:"operator"`
	UUID     string `json:"uuid"`
	FaultID  string `json:"faultId"`
	Token    string `json:"token"`
	// SignTs / Signature: 仅系统身份(@@XXX@@)消息必填
	// 普通用户消息可为空。omitempty 让 JSON 输出干净。
	SignTs    int64  `json:"signTs,omitempty"`
	Signature string `json:"signature,omitempty"`
	// TaskID / Nonce: 系统身份消息必填(F6 修复幂等去重)。
	//   - TaskID: 业务任务 ID(同一任务重试时复用,接收方按"已处理"对待)
	//   - Nonce : 一次性随机数(每次新生成,与 TaskID 联合做去重 key)
	// 普通用户消息可为空。omitempty 让 JSON 输出干净。
	TaskID string `json:"taskId,omitempty"`
	Nonce  string `json:"nonce,omitempty"`
}

// CtrlReqInfo 遥控请求信息
type CtrlReqInfo struct {
	ReqInfo
	Data []CtrlReqData `json:"data"`
}

// CtrlReqData 遥控请求数据
type CtrlReqData struct {
	MRID              string  `json:"mrid"`
	Value             float64 `json:"value"`
	Type              int     `json:"type"`
	OutTime           int     `json:"outTime"`
	CheckFlag         int     `json:"checkFlag"`         // 判断对应点值标志,1判断,0不判断
	AssociateMridType int     `json:"associateMridType"` // 对应点类型,可为空
	AssociateMrid     string  `json:"associateMrid"`     // 对应点id,可为空
	BeforeValue       int     `json:"beforeValue"`       // 遥控前值,可为空
	AfterValue        int     `json:"afterValue"`        // 遥控后值,可为空
	Extend            string  `json:"extend"`            // 扩展
	BeforeYcDtValue   float64 `json:"-"`                 // 遥控前的遥测实时值
	Name              string  `json:"name"`              // 名称
	EquipmentMRID     string  `json:"equipmentMrid"`     // 设备MRID
	BatchGroupID      string  `json:"batchGroupId"`      // 批量同发分组ID：相同ID的mrids将打包成1条MQTT同时下发到数采（满足≤20ms间隔），为空时走原逐点下发
}

// RspInfo 响应信息
type RspInfo struct {
	Result   int    `json:"result"`
	Reason   string `json:"reason"`
	Code     string `json:"code,omitempty"`
	Time     int64  `json:"time,omitempty"`
	UUID     string `json:"uuid,omitempty"`
	Operator string `json:"operator,omitempty"`
	Token    string `json:"token,omitempty"`
	FaultId  string `json:"faultId,omitempty"`
}

// RspInfoCarrier 响应信息载体接口，消除 interface{} 滥用，提供编译期类型安全
type RspInfoCarrier interface {
	GetRspInfo() *RspInfo
}

func (r *CtrlRspInfo) GetRspInfo() *RspInfo    { return &r.RspInfo }
func (r *PWCallRspInfo) GetRspInfo() *RspInfo  { return &r.RspInfo }
func (r *PWParamRspInfo) GetRspInfo() *RspInfo { return &r.RspInfo }

// CtrlRspInfo 遥控响应信息
type CtrlRspInfo struct {
	RspInfo
	Data []CtrlRspData `json:"data"`
}

// CtrlRspData 遥控响应数据
type CtrlRspData struct {
	Result int    `json:"result"`
	Reason string `json:"reason"`
	Extend string `json:"extend,omitempty"`
	MRID   string `json:"mrid"`
	Type   int    `json:"type"`
}

// AcqCtrlReqInfo 采集遥控请求信息
type AcqCtrlReqInfo struct {
	Code   string         `json:"code"`
	Time   int64          `json:"time"`
	TaskID string         `json:"taskId"`
	Data   []AcqYKReqData `json:"data"`
}

// AcqYKReqData 采集遥控请求数据
type AcqYKReqData struct {
	MRID  string `json:"mrid"`
	Value int    `json:"value"`
	Type  int    `json:"type"`
}

// AcqCtrlRspInfo 采集遥控响应信息
type AcqCtrlRspInfo struct {
	Code   string         `json:"code"`
	TaskID string         `json:"taskId"`
	Data   []AcqYKRspData `json:"data"`
}

// AcqYKRspData 采集遥控响应数据
type AcqYKRspData struct {
	MRID   string `json:"mrid"`
	Result int    `json:"result"`
	Reason string `json:"reason"`
	Type   int    `json:"type"`
}

// AcqCtrlRspResult 采集遥控响应结果
type AcqCtrlRspResult struct {
	Code   string `json:"code"`
	MRID   string `json:"mrid"`
	Result int    `json:"result"`
	Reason string `json:"reason"`
	TaskID string `json:"taskId"` // M2: 作为"按请求隔离"的唯一标识,Redis 写入键中包含此字段
	Type   int    `json:"type"`
}

// YKTaskInfo 遥控任务信息
type YKTaskInfo struct {
	Code         string          `json:"code"`
	Time         int64           `json:"time"`
	Operator     string          `json:"operator"`
	UUID         string          `json:"uuid"`
	FaultID      string          `json:"faultId,omitempty"` // 故障ID:外部业务(如故障自愈)发起遥控时透传,响应原样带回
	Token        string          `json:"token"`
	YKType       YKReqType       `json:"ykType"`
	YKData       CtrlReqData     `json:"ykData"`
	PwBaseData   interface{}     `json:"pwBaseData"` // 配网总召/参数相关数据
	UserInfo     UserInfo        `json:"userInfo"`
	Timeout      int             `json:"timeout"`
	TaskID       string          `json:"taskId"`
	IsTwoYk      bool            `json:"isTwoYk"`
	TwoYkData    CtrlReqData     `json:"twoYkData"`
	RunStatus    YKTaskRunStatus `json:"runStatus"`    // 任务运行状态
	BatchYKData  []CtrlReqData   `json:"batchYkData"`  // 批量同发任务的多mrids（同BatchGroupID聚合）
	BatchGroupID string          `json:"batchGroupId"` // 批量同发分组ID（用于逆向取消、审计关联）
}

// MaskToken 脱敏 Token:保留前 6 位,其余以 *** 代替;空值原样返回。
func MaskToken(token string) string {
	if token == "" {
		return ""
	}
	if len(token) <= 6 {
		return "***"
	}
	return token[:6] + "***"
}

// String 实现 fmt.Stringer:打印 YKTaskInfo 时脱敏 Token(#15)。
// 此前 %+v 直接打印任务信息会把操作者 Token 一并落日志,日志汇集系统中泄露面大;
// 所有 %v/%+v 打印 YKTaskInfo(含作为结构体字段被嵌套打印)统一走本方法。
func (t YKTaskInfo) String() string {
	type ykTaskInfoPlain YKTaskInfo // 别名类型剥离 Stringer,避免 fmt 递归调用本方法
	masked := t
	masked.Token = MaskToken(t.Token)
	return fmt.Sprintf("%+v", ykTaskInfoPlain(masked))
}

// UserPermissionInfo 用户权限信息
type UserPermissionInfo struct {
	PermissionID   int    `json:"permissionId"`
	PermissionName string `json:"permissionName"`
	Resources      string `json:"resources"` // 权限编码
}

// UserInfo 用户信息
type UserInfo struct {
	UserName           string               `json:"userName"`
	UserID             string               `json:"userId"`
	Level              int                  `json:"level"`              // 服务优先级（安全）,1级为最低,最高无限制
	UserType           int                  `json:"userType"`           // 用户类型
	ValidFlag          int                  `json:"validFlag"`          // 用户状态 0已注销 1正常 2休眠
	UserPermissionList []UserPermissionInfo `json:"userPermissionList"` // 用户权限列表
}

// YKResultReason 遥控结果原因
type YKResultReason struct {
	Reason   string
	YKResult YKRspResult
}

// NewYKResultReason 创建一个新的 YKResultReason，并初始化默认值
// 对应 Java: public YKResultReason() { reason = ""; ykResult = ControlConstant.YKRspResult.Success; }
func NewYKResultReason() *YKResultReason {
	return &YKResultReason{
		Reason:   "",
		YKResult: YKRspResultSuccess,
	}
}

// Error 实现 error 接口
func (e *YKResultReason) Error() string {
	return e.Reason
}

// ReqInfoInterface 定义 ReqInfo 的接口
type ReqInfoInterface interface {
	GetCode() string
	GetTime() int64
	GetOperator() string
	GetUUID() string
	GetFaultID() string
	GetToken() string
	GetSignTs() int64
	GetSignature() string
	GetTaskID() string
	GetNonce() string
}

// Getter 方法
func (r *ReqInfo) GetCode() string {
	return r.Code
}

func (r *ReqInfo) GetTime() int64 {
	return r.Time
}

func (r *ReqInfo) GetOperator() string {
	return r.Operator
}

func (r *ReqInfo) GetUUID() string {
	return r.UUID
}

func (r *ReqInfo) GetFaultID() string {
	return r.FaultID
}

func (r *ReqInfo) GetToken() string {
	return r.Token
}

func (r *ReqInfo) GetSignTs() int64 {
	return r.SignTs
}

func (r *ReqInfo) GetSignature() string {
	return r.Signature
}

func (r *ReqInfo) GetTaskID() string {
	return r.TaskID
}

func (r *ReqInfo) GetNonce() string {
	return r.Nonce
}

// YKReqType 遥控请求类型
type YKReqType int

const (
	Cancel          YKReqType = iota // 取消
	Select                           // 预置
	Execute                          // 执行
	Directctrl                       // 直接控制
	CancelManset                     // 取消人工置数
	Manset                           // 人工置数
	CancelHangtag                    // 取消挂牌
	Hangtag                          // 挂牌
	Setpoint                         // 设点
	Fangwu                           // 防误校验
	BingKong                         // 并控
	ManualReset                      // 手动复归
	PWCallYx                         // 总召遥信
	PWCallYc                         // 总召遥测
	Audit                            // 遥控审批
	PWParamGet                       // 参数查询
	PWParamSet                       // 参数设置
	PWParamActivate                  // 参数激活
	PWParamCancel                    // 撤销参数设置
)

func (t YKReqType) String() string {
	switch t {
	case Cancel:
		return "Cancel"
	case Select:
		return "Select"
	case Execute:
		return "Execute"
	case Directctrl:
		return "Directctrl"
	case CancelManset:
		return "CancelManset"
	case Manset:
		return "Manset"
	case CancelHangtag:
		return "CancelHangtag"
	case Hangtag:
		return "Hangtag"
	case Setpoint:
		return "Setpoint"
	case Fangwu:
		return "Fangwu"
	case BingKong:
		return "BingKong"
	case ManualReset:
		return "ManualReset"
	case PWCallYx:
		return "PWCallYx"
	case PWCallYc:
		return "PWCallYc"
	case Audit:
		return "Audit"
	case PWParamGet:
		return "PWParamGet"
	case PWParamSet:
		return "PWParamSet"
	case PWParamActivate:
		return "PWParamActivate"
	case PWParamCancel:
		return "PWParamCancel"
	default:
		return "Unknown"
	}
}

// YKControlType 遥控控制方式（对应 TScadaYk.model / TScadaTwoYk.model）
type YKControlType int

const (
	YKControlTypeSelect       YKControlType = 1 // 选择遥控
	YKControlTypeDirect       YKControlType = 2 // 直接遥控(不预置,只下发执行)
	YKControlTypeSimpleDirect YKControlType = 3 // 简单直控
	YKControlTypeDualSeat     YKControlType = 4 // 双席遥控
)

// YKRspResult 遥控响应结果
type YKRspResult int

const (
	YKRspResultUnknown YKRspResult = -1 // 未知
	YKRspResultFailed  YKRspResult = 0  // 失败
	YKRspResultSuccess YKRspResult = 1  // 成功
	YKRspResultTimeout YKRspResult = 2  // 超时
)

func (r YKRspResult) Value() int {
	return int(r)
}

// YKTaskRunStatus 遥控任务运行状态
type YKTaskRunStatus int

const (
	YKTaskRunStatusNotstart YKTaskRunStatus = iota // 未开始
	YKTaskRunStatusDoing                           // 运行中
	YKTaskRunStatusTimeout                         // 超时
	YKTaskRunStatusEnd                             // 结束
)

// TScadaYk 遥控配置信息
type TScadaYk struct {
	MRID              string `json:"mrid"`
	Description       string `json:"description"`
	ControlType       int    `json:"model"`             // 控制方式：1选择遥控(YKControlTypeSelect) 2直接遥控(YKControlTypeDirect) 3简单直控(YKControlTypeSimpleDirect) 4双席遥控(YKControlTypeDualSeat)
	EquipmentMrid     string `json:"equipmentMrid"`     // 关联设备
	FwFlag            int    `json:"fwFlag"`            // 防误校验标志（0：不校验；1：校验）
	AssociateMrid     string `json:"associateMrid"`     // 关联点ID
	AssociateMridType int    `json:"associateMridType"` // 关联点类型
	Checkflag         int    `json:"checkflag"`         // 控后状态开关
	OffAllow          string `json:"offAllow"`          // 允许控分
	OnAllow           string `json:"onAllow"`           // 允许控合
	Name              string `json:"name"`              // 名称
	SourceType        int    `json:"sourceType"`        // 数据源类型
	StationMRID       string `json:"stationMrid"`       // 站点MRID
}

// TDtYx 遥信实时数据
type TDtYx struct {
	MRID  string  `json:"mrid"`
	Value float64 `json:"value"`
}

// TBaseEquipment 基础设备信息（与Java端保持一致）
type TBaseEquipment struct {
	MRID                string `json:"mrid"`                // 设备唯一标识
	Name                string `json:"name"`                // 设备名
	AliasName           string `json:"aliasName"`           // 设备别名
	Description         string `json:"description"`         // 设备描述
	FwCheckFlag         int    `json:"fwCheckFlag"`         // 防误校验标志; 0：不校验,1：校验; 默认为0
	FwMrid              string `json:"fwMrid"`              // 防误点唯一标识
	SubregionMrid       string `json:"subregionMrid"`       // 子区域MRID
	StationMrid         string `json:"stationMrid"`         // 厂站MRID
	FeederMrid          string `json:"feederMrid"`          // 馈线MRID
	PowerAreaMrid       string `json:"powerAreaMrid"`       // 供区MRID
	RadioAreaMrid       string `json:"radioAreaMrid"`       // 台区MRID
	ElectricityUserMrid string `json:"electricityUserMrid"` // 用户MRID
	RtuMrid             string `json:"rtuMrid"`             // RTU MRID
	EquipmentType       int    `json:"equipmentType"`       // 设备类型
	EquipmentSmallType  int    `json:"equipmentSmallType"`  // 设备小类
}

// TBaseFeeder 馈线信息
type TBaseFeeder struct {
	MRID         string `json:"mrid"`         // 馈线唯一标识
	Name         string `json:"name"`         // 馈线名称
	MonitorGraph string `json:"monitorGraph"` // 监视图
}

// YKStatics 遥控总统计数据
type YKStatics struct {
	OnCount         int     `json:"on_count"`          // on操作次数统计
	OffCount        int     `json:"off_count"`         // off操作次数统计
	OnSuccessCount  int     `json:"on_success_count"`  // on操作成功次数统计
	OffSuccessCount int     `json:"off_success_count"` // off操作成功次数统计
	SuccessRate     float64 `json:"success_rate"`      // 操作成功率统计
	TimeStamp       int64   `json:"times_stamp"`       // 最近操作时间时间
}

// TScadaTwoYk 双遥控配置信息
type TScadaTwoYk struct {
	MRID              string `json:"mrid"`
	Description       string `json:"description"`
	ControlType       int    `json:"model"`             // 控制方式：1选择遥控(YKControlTypeSelect) 2直接遥控(YKControlTypeDirect) 3简单直控(YKControlTypeSimpleDirect) 4双席遥控(YKControlTypeDualSeat)
	EquipmentMrid     string `json:"equipmentMrid"`     // 关联设备
	FwFlag            int    `json:"fwFlag"`            // 防误校验标志（0：不校验；1：校验）
	AssociateMrid     string `json:"associateMrid"`     // 关联点ID
	AssociateMridType int    `json:"associateMridType"` // 关联点类型
	Checkflag         int    `json:"checkflag"`         // 控后状态开关
	OffAllow          int    `json:"offAllow"`          // 允许控分
	OnAllow           int    `json:"onAllow"`           // 允许控合
	FirstControlMRID  string `json:"firstControlMrid"`  // 第一遥控MRID
	SecondControlMRID string `json:"secondControlMrid"` // 第二遥控MRID
	OnMRID            string `json:"onMrid"`            // 合闸遥控MRID
	OffMRID           string `json:"offMrid"`           // 分闸遥控MRID
}

// TDtEquipment 实时设备信息
type TDtEquipment struct {
	MRID        string  `json:"mrid"`
	Description string  `json:"description"`
	Value       float64 `json:"value"`             // 设备当前值
	Status      int     `json:"status"`            // 设备状态
	UpdateTime  int64   `json:"updateTime"`        // 更新时间戳
	Quality     int     `json:"quality"`           // 数据质量
	Voltage     float64 `json:"voltage,omitempty"` // 电压值(可选)
	Current     float64 `json:"current,omitempty"` // 电流值(可选)
	Power       float64 `json:"power,omitempty"`   // 功率值(可选)
	HangFlag    string  `json:"hangFlag"`          // 挂牌标识
}

// TScadaTag 挂牌信息
type TScadaTag struct {
	MRID           string `json:"mrid"`
	Description    string `json:"description"`
	TagType        int    `json:"tagType"`        // 挂牌类型：1检修 2警告 3接地 4隔离等
	EquipmentMrid  string `json:"equipmentMrid"`  // 关联设备MRID
	TagStatus      int    `json:"tagStatus"`      // 挂牌状态：0无 1有
	Operator       string `json:"operator"`       // 操作员
	OperateTime    int64  `json:"operateTime"`    // 操作时间
	Remark         string `json:"remark"`         // 备注
	CtrlForbidFlag int    `json:"ctrlForbidFlag"` // 控制禁止标志：0不禁控 1禁控
}

// TScadaYx 遥信配置信息
type TScadaYx struct {
	MRID            string  `json:"mrid"`
	Description     string  `json:"description"`
	EquipmentMrid   string  `json:"equipmentMrid"`   // 关联设备MRID
	YxType          int     `json:"yxType"`          // 遥信类型
	YxValueType     int     `json:"yxValueType"`     // 遥信值类型：1单点 2双点
	Threshold       float64 `json:"threshold"`       // 阈值
	AlarmEnable     int     `json:"alarmEnable"`     // 是否启用告警：0否 1是
	AlarmDelay      int     `json:"alarmDelay"`      // 告警延时(毫秒)
	YxArea          string  `json:"yxArea"`          // 遥信区域
	YxGroup         string  `json:"yxGroup"`         // 遥信组别
	DisplayPriority int     `json:"displayPriority"` // 显示优先级
	Type            int     `json:"type"`            // 类型
}

// TDtCalc 逻辑计算实时数据
type TDtCalc struct {
	MRID        string    `json:"mrid"`
	Description string    `json:"description"`
	Value       *float64  `json:"value"`             // 计算结果值
	CalcMethod  string    `json:"calcMethod"`        // 计算方法
	InputValues []float64 `json:"inputValues"`       // 输入值数组
	UpdateTime  int64     `json:"updateTime"`        // 更新时间
	Quality     int       `json:"quality"`           // 数据质量
	Formula     string    `json:"formula,omitempty"` // 计算公式
}

// TCalculation 逻辑计算配置信息
type TCalculation struct {
	MRID          string   `json:"mrid"`
	Description   string   `json:"description"`
	CalcName      string   `json:"calcName"`      // 计算名称
	CalcMethod    string   `json:"calcMethod"`    // 计算方法
	Formula       string   `json:"formula"`       // 计算公式
	InputPoints   []string `json:"inputPoints"`   // 输入点数组
	OutputPoint   string   `json:"outputPoint"`   // 输出点
	CalcInterval  int      `json:"calcInterval"`  // 计算间隔(秒)
	Enable        int      `json:"enable"`        // 是否启用：0否 1是
	ThresholdHigh float64  `json:"thresholdHigh"` // 高阈值
	ThresholdLow  float64  `json:"thresholdLow"`  // 低阈值
	AlarmEnable   int      `json:"alarmEnable"`   // 是否启用告警
}

// TScadaYxGlossary 遥信术语配置信息
type TScadaYxGlossary struct {
	TypeVal     int    `json:"typeVal"`     // 类型值
	Value       int    `json:"value"`       // 状态值
	Description string `json:"description"` // 描述
	Text        string `json:"text"`        // 显示文本
	Color       string `json:"color"`       // 显示颜色
	Icon        string `json:"icon"`        // 图标标识
	Priority    int    `json:"priority"`    // 优先级
	GroupName   string `json:"groupName"`   // 组名
	Term        string `json:"term"`        // 术语
}

// JoinCtrlInfo 遥控联动信息
type JoinCtrlInfo struct {
	Code string        `json:"code"`
	Time int64         `json:"time"`
	Data *JoinCtrlData `json:"data"`
}

// TScadaYkGlossary 遥控术语配置信息
type TScadaYkGlossary struct {
	ID    int    `json:"id"`    // 唯一标识
	Type  int    `json:"type"`  // 遥控类型
	Value int    `json:"value"` // 遥控值
	Term  string `json:"term"`  // 术语
}

// JoinCtrlData 遥控联动数据
type JoinCtrlData struct {
	MRID        string `json:"mrid"`        // 点唯一标识
	MRIDType    int    `json:"mridType"`    // 点类型
	StationMRID string `json:"stationMrid"` // 厂站
	State       int    `json:"state"`
	Value       int    `json:"value"`
}

// TDtYc 遥测实时数据
type TDtYc struct {
	MRID        string   `json:"mrid"`
	Description string   `json:"description"`
	Value       float64  `json:"value"`                 // 遥测值
	Status      int      `json:"status"`                // 状态
	UpdateTime  int64    `json:"updateTime"`            // 更新时间戳
	Quality     int      `json:"quality"`               // 数据质量
	Unit        string   `json:"unit,omitempty"`        // 单位
	Coefficient *float64 `json:"coefficient,omitempty"` // 系数
	BaseValue   *float64 `json:"baseValue,omitempty"`   // 基准值
}

// YKLockInfo 遥控锁定信息
type YKLockInfo struct {
	YKType    int    `json:"yktype"`    // 遥控操作类型
	MRID      string `json:"mrid"`      // 点唯一标志
	Operator  string `json:"operator"`  // 操作者
	UserID    int    `json:"userId"`    // 操作者用户ID号
	Token     string `json:"token"`     // 操作者用户token
	Timeout   int    `json:"timeout"`   // 超时时间
	ProcessID int    `json:"processId"` // 执行的进程ID号
	TaskID    string `json:"taskId"`    // 任务ID
}

// THistoryOperate 遥控操作记录信息
type THistoryOperate struct {
	ID                  int64  `gorm:"column:id;primaryKey;autoIncrement:false;type:bigint unsigned;not null;comment:记录ID" json:"id"` // 记录ID
	MRID                string `json:"mrid"`                                                                                          // 遥控点标识
	Name                string `json:"name"`                                                                                          // 遥控点名称
	Type                int    `json:"type"`                                                                                          // 操作类型
	TypeText            string `json:"typeText"`                                                                                      // 操作大类文本值
	SmallType           string `json:"smallType"`                                                                                     // 操作小类
	Value               string `json:"value"`                                                                                         // 动作/值
	SmallTypeText       string `json:"smallTypeText"`                                                                                 // 操作小类文本值
	Result              int    `json:"result"`                                                                                        // 操作结果: -1请求,0失败,1成功,2超时
	Params              string `json:"params"`                                                                                        // 参数
	Reason              string `json:"reason"`                                                                                        // 操作理由
	Operator            string `json:"operator"`                                                                                      // 操作人
	Time                int64  `json:"time"`                                                                                          // 确认时间
	Content             string `json:"content"`                                                                                       // 操作内容
	EquipmentMrid       string `json:"equipmentMrid"`                                                                                 // 设备
	SubregionMrid       string `json:"subregionMrid"`                                                                                 // 所属子区域
	StationMrid         string `json:"stationMrid"`                                                                                   // 所属厂站
	FeederMrid          string `json:"feederMrid"`                                                                                    // 所属馈线
	PowerAreaMrid       string `json:"powerAreaMrid"`                                                                                 // 所属供区
	RadioAreaMrid       string `json:"radioAreaMrid"`                                                                                 // 所属台区
	ElectricityUserMrid string `json:"electricityUserMrid"`                                                                           // 所属用户
	GraphId             string `json:"graphId"`                                                                                       // 图id
	GraphName           string `json:"graphName"`                                                                                     // 图名称
	EquipmentType       int    `json:"equipmentType"`                                                                                 // 设备类型
	EquipmentSmallType  int    `json:"equipmentSmallType"`                                                                            // 设备小类
}

// OperateType 操作类型枚举
type OperateType int

const (
	OperateTypeYKCancel        OperateType = 0  // 遥控取消
	OperateTypeYKSelect        OperateType = 1  // 选控预置
	OperateTypeYKExecute       OperateType = 2  // 选控执行
	OperateTypeYKDirectSelect  OperateType = 3  // 直控预置
	OperateTypeYKDirectExecute OperateType = 4  // 直控执行
	OperateTypeCancelManset    OperateType = 5  // 取消人工置数
	OperateTypeManset          OperateType = 6  // 人工置数
	OperateTypeCancelHangtag   OperateType = 7  // 取消挂牌
	OperateTypeHangtag         OperateType = 8  // 挂牌
	OperateTypeSetpoint        OperateType = 9  // 设点
	OperateTypeYTCancel        OperateType = 10 // 遥调取消
	OperateTypeYTSelect        OperateType = 11 // 遥调预置
	OperateTypeYTExecute       OperateType = 12 // 遥调执行
	OperateTypeYTDirectSelect  OperateType = 13 // 遥调直控预置
	OperateTypeYTDirectExecute OperateType = 14 // 遥调直控执行
	OperateTypeFangwu          OperateType = 15 // 防误校验
	OperateTypeManualReset     OperateType = 16 // 手动复归
	OperateTypeCALL            OperateType = 17 // 总召
	OperateTypeCALLYx          OperateType = 18 // 总召遥信
	OperateTypeCALLYc          OperateType = 19 // 总召遥测
	OperateTypeAUDIT           OperateType = 20 // 遥控审批
	OperateTypePWParamGet      OperateType = 21 // 参数查询
	OperateTypePWParamSet      OperateType = 22 // 参数设置
	OperateTypePWParamActivate OperateType = 23 // 参数激活
	OperateTypePWParamCancel   OperateType = 24 // 撤销参数设置
)

// OperateResult 操作结果枚举
type OperateResult int

const (
	OperateResultRequest OperateResult = -1 // 请求
	OperateResultFailed  OperateResult = 0  // 失败
	OperateResultSuccess OperateResult = 1  // 成功
	OperateResultTimeout OperateResult = 2  // 超时
)

func (r OperateResult) Desc() string {
	switch r {
	case OperateResultRequest:
		return "请求"
	case OperateResultFailed:
		return "失败"
	case OperateResultSuccess:
		return "成功"
	case OperateResultTimeout:
		return "超时"
	default:
		return "未知"
	}
}

// PWBaseData 配网基础数据
type PWBaseData struct {
	DeviceId string         `json:"deviceId"`
	Paras    map[string]any `json:"paras"`
}

// 配网参数值类型（语义与设点 SetpointReqData 的 type 保持一致）
const (
	PWParamValueTypeDec   = 0 // 小数
	PWParamValueTypeInt   = 1 // 整型
	PWParamValueTypeFloat = 2 // 浮点
	PWParamValueTypeStr   = 3 // 位串
)

// NewPWParamValue 按设点 type 语义构造配网参数值对象，形如 {type:2, floatValue:100}。
//
// 为什么返回 map 而不是 struct：Paras 是 map[string]any，收方反序列化后嵌套值也是
// map[string]any，只有收发两侧都用 map，json.Marshal 才会输出同一段 JSON（map key 有序）；
// 若发方用 struct，会按字段声明顺序输出，与收方重排后的结果不一致，
// PWParamDataDigest 对不上，验签必然失败。
//
// 四个值字段始终输出，与数采约定保持一致（同 SetpointReqData，不加 omitempty）。
func NewPWParamValue(valueType int, value any) map[string]any {
	v := map[string]any{
		"type":       valueType,
		"decValue":   float64(0),
		"intValue":   0,
		"floatValue": float64(0),
		"strValue":   "",
	}
	switch valueType {
	case PWParamValueTypeDec:
		v["decValue"] = anyToFloat64(value)
	case PWParamValueTypeInt:
		v["intValue"] = int(anyToFloat64(value))
	case PWParamValueTypeFloat:
		// 统一用 float64 承载，避免 float32 截断导致收发两侧摘要不一致
		v["floatValue"] = anyToFloat64(value)
	case PWParamValueTypeStr:
		if s, ok := value.(string); ok {
			v["strValue"] = s
		} else {
			v["strValue"] = fmt.Sprint(value)
		}
	}
	return v
}

// anyToFloat64 宽松数值转换，无法识别时返回 0
func anyToFloat64(value any) float64 {
	switch v := value.(type) {
	case float64:
		return v
	case float32:
		return float64(v)
	case int:
		return float64(v)
	case int64:
		return float64(v)
	case string:
		if f, err := strconv.ParseFloat(v, 64); err == nil {
			return f
		}
	}
	return 0
}

// PWCallReqInfo 总召请求信息
type PWCallReqInfo struct {
	ReqInfo
	Data PWCallReqData `json:"data"`
}

// PWCallReqData 总召请求数据
type PWCallReqData struct {
	PWBaseData
	Type int `json:"type"` // 操作类型：0-总召遥信,1-总召遥测
}

// PWParamReqInfo 参数请求信息
type PWParamReqInfo struct {
	ReqInfo
	Data PWParamReqData `json:"data"`
}

// PWParamReqData 参数请求数据
type PWParamReqData struct {
	PWBaseData
	Area       string `json:"area"`
	IsActivate int    `json:"isActivate"`
	Type       int    `json:"type"` // 操作类型：0-参数查询,1-参数设置,2-参数激活,3-撤销参数设置
}

// PWCallRspInfo 总召响应信息
type PWCallRspInfo struct {
	RspInfo
	Data PWCallRspData `json:"data"`
}

// PWCallRspData 总召响应数据
type PWCallRspData struct {
	PWBaseData
	Paras  map[string]any `json:"paras"`
	Result int            `json:"result"`
	Reason string         `json:"reason"`
}

// PWParamRspInfo 参数响应信息
type PWParamRspInfo struct {
	RspInfo
	Data PWParamRspData `json:"data"`
}

// PWParamRspData 参数响应数据
type PWParamRspData struct {
	PWBaseData
	Area       string         `json:"area"`
	IsActivate int            `json:"isActivate"`
	Paras      map[string]any `json:"paras"`
	Result     int            `json:"result"`
	Reason     string         `json:"reason"`
}

// AcqPWCallReqInfo 采集总召请求信息
type AcqPWCallReqInfo struct {
	Code   string           `json:"code"`
	Time   int64            `json:"time"`
	TaskID string           `json:"taskId"`
	Data   AcqPWCallReqData `json:"data"`
}

// BaseData 基础数据（与Java端BaseData对齐）
type BaseData struct {
	MRID          string  `json:"mrid"`
	Value         float64 `json:"value"`
	Type          int     `json:"type"`
	Name          string  `json:"name"`
	EquipmentMRID string  `json:"equipmentMrid"`
	Extend        string  `json:"extend"`
}

// SetpointReqInfo 设置点请求信息
type SetpointReqInfo struct {
	ReqInfo
	Data []SetpointReqData `json:"data"`
}

// SetpointReqData 设置点请求数据
type SetpointReqData struct {
	BaseData
	DecValue   float64 `json:"decValue"`   // 小数值
	IntValue   int     `json:"intValue"`   // 整数值
	FloatValue float32 `json:"floatValue"` // 浮点值
	StrValue   string  `json:"strValue"`   // 位串值
	// BatchGroupID 批量同发分组ID：相同ID的mrids将打包成1条MQTT同时下发到数采（满足≤20ms间隔），
	// 为空时走原逐点下发。由调度服务在 data 中显式标记。
	BatchGroupID string `json:"batchGroupId"`
}

// BaseDataWithResult 带结果的基础数据（与Java端BaseDataWithResult对齐）
type BaseDataWithResult struct {
	BaseData
	Result int    `json:"result"`
	Reason string `json:"reason"`
}

// TScadaSet 设点配置信息（与Java端TScadaSet对齐）
type TScadaSet struct {
	MRID            string  `json:"mrid"`
	Name            string  `json:"name"`
	Description     string  `json:"description"`
	EquipmentMrid   string  `json:"equipmentMrid"`
	Type            int     `json:"type"`
	StationMrid     string  `json:"stationMrid"`
	AssociateMrid   string  `json:"associateMrid"`
	Modulus         int     `json:"modulus"`
	Offset          int     `json:"offset"`
	Accuracy        int     `json:"accuracy"`
	MaxEnginerrunit float64 `json:"maxEnginerrunit"`
	MinEngineerunit float64 `json:"minEngineerunit"`
}

// AcqSetpointReqInfo 采集设点请求信息
type AcqSetpointReqInfo struct {
	Code   string               `json:"code"`
	Time   int64                `json:"time"`
	TaskID string               `json:"taskId"`
	Data   []AcqSetpointReqData `json:"data"`
}

// AcqSetpointReqData 采集设点请求数据（与Java端对齐）
type AcqSetpointReqData struct {
	MRID       string  `json:"mrid"`
	Type       int     `json:"type"`
	DecValue   float64 `json:"decValue"`
	IntValue   int     `json:"intValue"`
	FloatValue float32 `json:"floatValue"`
	StrValue   string  `json:"strValue"`
}

// AcqPWCallReqData 采集总召请求数据
type AcqPWCallReqData struct {
	DeviceId string         `json:"deviceId"`
	RtuId    string         `json:"rtuId"`
	Paras    map[string]any `json:"paras"`
}

// AcqPWParamReqInfo 采集参数请求信息
type AcqPWParamReqInfo struct {
	Code   string            `json:"code"`
	Time   int64             `json:"time"`
	TaskID string            `json:"taskId"`
	Data   AcqPWParamReqData `json:"data"`
}

// AcqPWParamReqData 采集参数请求数据
type AcqPWParamReqData struct {
	DeviceId   string         `json:"deviceId"`
	RtuId      string         `json:"rtuId"`
	Area       string         `json:"area"`
	IsActivate int            `json:"isActivate"`
	Paras      map[string]any `json:"paras"`
}

// AcqPWUpRspResult 采集配网上行响应结果
type AcqPWUpRspResult struct {
	Code   string `json:"code"`
	Result int    `json:"result"`
	Reason string `json:"reason"`
	Data   string `json:"data"`
	TaskID string `json:"taskId"`
	MRID   string `json:"mrid"`
}

// AcqPWCallRspInfo 采集总召响应信息（数采返回的原始消息）
type AcqPWCallRspInfo struct {
	Code   string           `json:"code"`
	Time   int64            `json:"time"`
	TaskID string           `json:"taskId"`
	Data   AcqPWCallRspData `json:"data"`
}

// AcqPWCallRspData 采集总召响应数据
type AcqPWCallRspData struct {
	DeviceId string         `json:"deviceId"`
	RtuId    string         `json:"rtuId"`
	Result   int            `json:"result"`
	Reason   string         `json:"reason"`
	Paras    map[string]any `json:"paras"`
}

// AcqPWParamRspInfo 采集参数响应信息（数采返回的原始消息）
type AcqPWParamRspInfo struct {
	Code   string            `json:"code"`
	Time   int64             `json:"time"`
	TaskID string            `json:"taskId"`
	Data   AcqPWParamRspData `json:"data"`
}

// AcqPWParamRspData 采集参数响应数据
type AcqPWParamRspData struct {
	DeviceId   string         `json:"deviceId"`
	RtuId      string         `json:"rtuId"`
	Area       string         `json:"area"`
	IsActivate int            `json:"isActivate"`
	Result     int            `json:"result"`
	Reason     string         `json:"reason"`
	Paras      map[string]any `json:"paras"`
}

// PwCmdResult 配网命令结果
// 对应Java的 TmpPWResult（UUID、MRID为查询时填充的字段）
type PwCmdResult struct {
	UUID   string         `json:"uuid"`
	MRID   string         `json:"mrid"`
	Result int            `json:"result"`
	Time   int64          `json:"time"`
	Reason string         `json:"reason"`
	Paras  map[string]any `json:"paras"`
}

// TmpControlResult 控制临时结果（与Java端保持一致）
type TmpControlResult struct {
	UUID     string `json:"uuid"`
	Mrid     string `json:"mrid"`
	DeviceId string `json:"deviceId"`
	Result   int    `json:"result"`
	Reason   string `json:"reason"`
	FaultId  string `json:"faultId"`
	Type     int    `json:"type"`
}

// ResultData 通用响应包装结构（与Java端保持一致）
type ResultData struct {
	Code    int         `json:"code"`
	Msg     string      `json:"msg"`
	Data    interface{} `json:"data"`
	Success bool        `json:"success"`
}

// TmpPWResult 临时配网结果（与Java端保持一致）
type TmpPWResult struct {
	UUID     string         `json:"uuid"`
	DeviceId string         `json:"deviceId"`
	Result   int            `json:"result"`
	Reason   string         `json:"reason"`
	Time     int64          `json:"time"`
	Paras    map[string]any `json:"paras"`
}

// SyncCmdResult 同步命令执行结果
type SyncCmdResult struct {
	Success bool   `json:"success"` // true=全部成功 false=失败或超时
	Reason  string `json:"reason"`  // 失败原因，成功时为空
}

package api

/**
 * @author lizhihong
 * @description 故障处理功能配置（线路）
 * @date 2023-10-20
 */

import (
	"time"

	"git.utapp.cn/das-go/internal/das-fault-server/enums"
)

// FaultConfig 故障处理功能配置（线路）Model
type FaultConfig struct {
	ID                  string               `gorm:"column:id;primaryKey;comment:id" json:"id"`
	LineID              string               `gorm:"column:line_id;comment:线路id" json:"lineId"`
	LineName            string               `gorm:"column:line_name;comment:线路名称" json:"lineName"`
	SubstationID        string               `gorm:"column:substation_id;comment:变电站id" json:"substationId"`
	SubstationName      string               `gorm:"column:substation_name;comment:变电站名称" json:"substationName"`
	AutoProcessJSON     string               `gorm:"column:auto_process_json;comment:自动处理配置" json:"autoProcessJson"`
	FaStage             enums.FaultStageEnum `gorm:"column:fa_stage;comment:故障阶段设置" json:"faStage"`
	FaStartJSON         string               `gorm:"column:fa_start_json;comment:启动FA参数配置" json:"faStartJson"`
	FaPositionJSON      string               `gorm:"column:fa_position_json;comment:自动定位参数配置" json:"faPositionJson"`
	FaIsolateJSON       string               `gorm:"column:fa_isolate_json;comment:自动隔离参数配置" json:"faIsolateJson"`
	FaUpRecoveryJSON    string               `gorm:"column:fa_up_recovery_json;comment:故障上游隔离恢复参数配置" json:"faUpRecoveryJson"`
	FaDownRecoveryJSON  string               `gorm:"column:fa_down_recovery_json;comment:故障下游隔离恢复参数配置" json:"faDownRecoveryJson"`
	FaultFeedConfigJSON string               `gorm:"column:fault_feed_config_json;comment:故障线路自动化配置参数" json:"faultFeedConfigJson"`
	CreateBy            string               `gorm:"column:create_by;comment:创建人" json:"createBy"`
	CreateTime          time.Time            `gorm:"column:create_time;comment:创建时间" json:"createTime"`
	UpdateBy            string               `gorm:"column:update_by;comment:更新人" json:"updateBy"`
	UpdateTime          time.Time            `gorm:"column:update_time;comment:更新时间" json:"updateTime"`
	SubregionID         string               `gorm:"column:subregion_id;comment:子区域id" json:"subregionId"`
	Status              int                  `gorm:"column:status;comment:删除状态：0删除，1正常" json:"status"`
}

func (FaultConfig) TableName() string {
	return "t_fault_config"
}

// FaultConfigVO 故障处理功能配置(线路) VO
type FaultConfigVO struct {
	ID                 string               `json:"id"`
	LineID             string               `json:"lineId"`
	LineName           string               `json:"lineName"`
	SubstationID       string               `json:"substationId"`
	SubstationName     string               `json:"substationName"`
	AutoProcessDTO     *AutoProcessDTO      `json:"autoProcessDTO"`
	FaStage            enums.FaultStageEnum `json:"faStage"`
	FaStartDTO         *FaStartDTO          `json:"faStartDTO"`
	FaPositionDTO      *FaPositionDTO       `json:"faPositionDTO"`
	FaIsolateDTO       *FaIsolateDTO        `json:"faIsolateDTO"`
	FaUpRecoveryDTO    *FaUpRecoveryDTO     `json:"faUpRecoveryDTO"`
	FaDownRecoveryDTO  *FaDownRecoveryDTO   `json:"faDownRecoveryDTO"`
	FaultFeedConfigDTO *FaultFeedConfigDTO  `json:"faultFeedConfigDTO"`
}

// FaultConfigDTO 故障处理功能配置(线路) DTO
type FaultConfigDTO struct {
	ID                 string               `json:"id"`
	AutoProcessDTO     *AutoProcessDTO      `json:"autoProcessDTO"`
	FaStage            enums.FaultStageEnum `json:"faStage"`
	FaStartDTO         *FaStartDTO          `json:"faStartDTO"`
	FaPositionDTO      *FaPositionDTO       `json:"faPositionDTO"`
	FaIsolateDTO       *FaIsolateDTO        `json:"faIsolateDTO"`
	FaUpRecoveryDTO    *FaUpRecoveryDTO     `json:"faUpRecoveryDTO"`
	FaDownRecoveryDTO  *FaDownRecoveryDTO   `json:"faDownRecoveryDTO"`
	FaultFeedConfigDTO *FaultFeedConfigDTO  `json:"faultFeedConfigDTO"`
	LineDTOs           []*FaultLineDTO      `json:"lineDTOs"`
}

// FaultLineDTO 关联线路DTO
type FaultLineDTO struct {
	SubstationID   string `json:"substationId"`
	SubstationName string `json:"substationName"`
	LineID         string `json:"lineId"`
	LineName       string `json:"lineName"`
}

// FaultConfigPageDTO 馈线自动化分页查询参数 DTO
type FaultConfigPageDTO struct {
	PageIndex          int                      `json:"pageIndex"`
	PageSize           int                      `json:"pageSize"`
	ExecuteMethodEnum  enums.ExecuteMethodEnum  `json:"executeMethodEnum"`
	StartConditionEnum enums.StartConditionEnum `json:"startConditionEnum"`
	FeederID           string                   `json:"feederId"`
	StationID          string                   `json:"stationId"`
}

// FaultConfigParamDTO 获取故障自愈配置参数 DTO
type FaultConfigParamDTO struct {
	LineName string `json:"lineName"`
	LineID   string `json:"lineId"`
}

// AutoProcessDTO 自动处理参数 DTO
type AutoProcessDTO struct {
	DevRemoteControlTimes   int `json:"devRemoteControlTimes"`   // 设备遥控操作允许次数
	DevRemoteControlTimeOut int `json:"devRemoteControlTimeOut"` // 遥控结果意向过期时间(s)
}

// FaStartDTO Fa启动参数配置 DTO
type FaStartDTO struct {
	StartCondition    enums.StartConditionEnum `json:"startCondition"`    // 启动条件
	TowTripRangeTime  int                      `json:"towTripRangeTime"`  // 两次跳闸时间范围
	ProtectTripTime   int                      `json:"protectTripTime"`   // 保护跳闸配合时间
	TripProtectTime   int                      `json:"tripProtectTime"`   // 跳闸保护配合时间
	TripAccidentTime  int                      `json:"tripAccidentTime"`  // 跳闸事故总配合时间
	ContinueFaultTime int                      `json:"continueFaultTime"` // 相继故障时间
	IsFaultNoProJudge int                      `json:"isFaultNoProJudge"` // 是否允许跳闸开关无保护启动策略
}

// FaPositionDTO Fa自动定位参数配置 DTO
type FaPositionDTO struct {
	CurrentFaultIntervalJudgeTime int `json:"currentFaultIntervalJudgeTime"` // 电流型故障区间判定时间
}

// FaIsolateDTO Fa自动隔离参数配置 DTO
type FaIsolateDTO struct {
	ExecuteMethod enums.ExecuteMethodEnum `json:"executeMethod"` // 故障执行模式设置
}

// FaUpRecoveryDTO Fa故障上游隔离恢复参数配置 DTO
type FaUpRecoveryDTO struct {
	FaultExecWaitTime int `json:"faultExecWaitTime"` // 故障执行等待时间
}

// FaDownRecoveryDTO Fa故障下游隔离恢复参数配置 DTO
type FaDownRecoveryDTO struct {
	IsolateFailStrategy   enums.IsolateFailStrategy  `json:"isolateFailStrategy"`   // 隔离失败策略
	TransferDeviceOpt     enums.TransferDeviceOpt    `json:"transferDeviceOpt"`     // 参与转供设备
	TransferLoadType      enums.TransferLoadType     `json:"transferLoadType"`      // 转供负荷设置
	TransferStrategy      enums.TransferStrategy     `json:"transferStrategy"`      // 转供策略
	LoadRejectStrategy    enums.LoadRejectStrategy   `json:"loadRejectStrategy"`    // 甩负荷策略
	TransferFailStrategy  enums.TransferFailStrategy `json:"transferFailStrategy"`  // 转供失败策略
	DistributePowerEnable bool                       `json:"distributePowerEnable"` // 分布式电源是否作为转供源
	TransferRetryTimes    int                        `json:"transferRetryTimes"`    // 转供失败启动负荷转供计算次数
}

// FaultFeedConfigDTO 故障线路自动化配置参数 DTO
type FaultFeedConfigDTO struct {
	FeederAutomationFlag    int                 `json:"feederAutomationFlag"`    // 馈线自动化标识
	FeederAutomationPattern enums.FeedStageEnum `json:"feederAutomationPattern"` // 馈线自动化模式
	IsClosedLoop            bool                `json:"isClosedLoop"`            // 是否合环
	IsMissingInformation    bool                `json:"isMissingInformation"`    // 是否信息缺失
}

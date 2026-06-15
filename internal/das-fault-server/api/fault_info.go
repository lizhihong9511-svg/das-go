package api

import (
	"strings"
	"time"

	"git.utapp.cn/das-go/internal/das-fault-server/enums"
	"github.com/google/uuid"
)

/**
 * @author wangshuo1
 * @time 2026/6/4 13:51
 * @desc   故障DTO
 * @version 1.0
 */

// FaultInfoDTO 故障DTO (ErrorDTO)
type FaultInfoDTO struct {
	FaultID   string              `json:"faultId"  `
	FaultMsg  enums.FaultTypeEnum `json:"faultMsg"  `
	GraphID   int64               `json:"graphId" `
	FcbID     string              `json:"fcbId"   `
	GraphName string              `json:"graphName"`
	FeederID  string              `json:"feederId" `
	RegionId  string              `json:"region_id"`
	FaultList []FaultListDTO      `json:"err_list" `
}

// NewFaultDTO 构造函数：自动生成UUID故障ID
func NewFaultDTO() *FaultInfoDTO {
	return &FaultInfoDTO{
		FaultID: strings.ReplaceAll(uuid.NewString(), "-", ""),
	}
}

// NewFaultDTOWithParams 带参构造函数
func NewFaultDTOWithParams(faultId string, faultMsg enums.FaultTypeEnum, graphId int64, graphName string, errList []FaultListDTO) *FaultInfoDTO {
	return &FaultInfoDTO{
		FaultID:   faultId,
		FaultMsg:  faultMsg,
		GraphID:   graphId,
		GraphName: graphName,
		FaultList: errList,
	}
}

// FaultListDTO 故障列表DTO
type FaultListDTO struct {
	Datetime string               `json:"datetime"`
	ErrMsg   enums.SignalTypeEnum `json:"err_msg"`
	Device   string               `json:"device"`
}

// GetLocalDatetime 解析时间字符串为 time.Time
// 时间格式：yyyy/MM/dd HH:mm:ss.SSS
func (e *FaultListDTO) GetLocalDatetime() (time.Time, error) {
	const layout = "2006/01/02 15:04:05.000"
	return time.ParseInLocation(layout, e.Datetime, time.Local)
}

// DatetimeString 将时间中的 / 替换为 -
func (e *FaultListDTO) DatetimeString() string {
	if e.Datetime == "" {
		return ""
	}
	var result []byte
	for i := 0; i < len(e.Datetime); i++ {
		if e.Datetime[i] == '/' {
			result = append(result, '-')
		} else {
			result = append(result, e.Datetime[i])
		}
	}
	return string(result)
}

// JudgeBasisItemDTO 故障判断依据项
type JudgeBasisItemDTO struct {
	Time       string               `json:"time"`
	DeviceName string               `json:"deviceName"`
	DeviceId   string               `json:"deviceId"`
	SignalType enums.SignalTypeEnum `json:"signalType"`
}

package api

import "git.utapp.cn/das-go/internal/das-fault-server/enums"

/**
* @author yangzhao
* @version 1.0
* Create by 2026/5/25 14:47
* @description:  图形信息
 */

type GraphInfoVO struct {
	// 图id
	GraphId string `json:"graphId"`
	// 图名称
	GraphName string `json:"graphName"`
	// 馈线id
	FeederId string `json:"feederId"`
	// 区域id
	RegionId string `json:"regionId"`
	// 创建人id
	CreateUserId string `json:"createUserId"`
	// 创建人名称
	CreateUserName string `json:"createUserName"`
}

// OperationInfoVO 故障模拟操作信息VO
// 对应Java: OperationInfoVO
type OperationInfoVO struct {
	// 图id
	GraphId string `json:"graphId"`
	// 故障id
	FaultId string `json:"faultId"`
	// 校核类型。DRIVING表示传动,TEST表示调试
	CheckTypeEnum enums.CheckTypeEnum `json:"checkTypeEnum"`
	// 操作人id
	CheckUserId string `json:"checkUserId"`
	// 操作人姓名
	CheckUserName string `json:"checkUserName"`
	// 负责人id
	ChargeUserId string `json:"chargeUserId"`
	// 负责人姓名
	ChargeUserName string `json:"chargeUserName"`
	// 操作阶段，0表示开始，1表示结束
	CheckStage int `json:"checkStage"`
}

package api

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

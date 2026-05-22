package api

/**
 * @author wangshuo1
 * @time 2026/5/21 16:50
 * @desc
 * @version 1.0
 */

// FaultRecordTable 故障记录表实体
type FaultRecordTable struct {
	LoginTime         int64  `json:"logintime"`
	ExpandIsolation   int    `json:"expandIsolation"` // 对应图片 expandIsolation
	IsAutos           int    `json:"isautos"`
	TripEquipmentName string `json:"tripequipname"`
	FeederName        string `json:"feedername"`
	StationName       string `json:"stationname"`
	RecordId          string `json:"recordid"`
	HappenTime        string `json:"happentime"`
	FeederId          string `json:"feederid"`
	Protype           string `json:"protype"`
	TripEquipId       string `json:"tripequipid"`
	ProtypeMax        int    `json:"protypemax"`
	SubregionAreaMrid string `json:"subregionAreaMrid"`
	GraphId           string `json:"graphId"` // 对应图片 graphId
	IsFormal          string `json:"isformal"`
	Status            int    `json:"status"`
	StationId         string `json:"stationid"`
	KeepClose         int    `json:"keepclose"`
	JudgeTime         string `json:"judgetime"`
	AreaDescribe      string `json:"areadescribe"`
	FeederType        int    `json:"feedertype"`
	FareMoveArea      string `json:"faremovearea"`
}

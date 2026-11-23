package api

/**
 * @author wangshuo1
 * @time 2026/5/21 16:50
 * @desc
 * @version 1.0
 */

// FaultRecordTable 故障记录表实体
type FaultRecordTable struct {
	RecordID          string `json:"recordid"`
	Status            int    `json:"status"`
	LoginTime         int64  `json:"logintime"`
	HappenTime        string `json:"happentime"`
	JudgeTime         string `json:"judgetime"`
	FailoverTime      string `json:"failovertime"`
	RecoveryTime      string `json:"recoverytime"`
	TripEquipID       string `json:"tripequipid"`
	TripEquipmentName string `json:"tripequipname"`
	FeederType        int    `json:"feedertype"`
	FaultType         int    `json:"faulttype"`
	ProtypeMax        int    `json:"protypemax"`
	IsCon             int    `json:"iscon"`
	Protype           string `json:"protype"`
	StationID         string `json:"stationid"`
	StationName       string `json:"stationname"`
	PowerTransferID   string `json:"powertransferid"`
	PowerTransferName string `json:"powertransfername"`
	FeederID          string `json:"feederid"`
	FeederName        string `json:"feedername"`
	BreakerID         string `json:"breakerid"`
	BreakerName       string `json:"breakername"`
	JudgeSu           int    `json:"judgesu"`
	AreaDescribe      string `json:"areadescribe"`
	AutoTransferSu    string `json:"autotransfersu"`
	MainFailSu        int    `json:"mainfailsu"`
	LoadFailSu        int    `json:"loadfailsu"`
	BothFailSu        int    `json:"bothfailsu"`
	InsFailSu         int    `json:"insfailsu"`
	Dsptak            int    `json:"ndsptak"`
	FareMoveArea      string `json:"faremovearea"`
	KeepClose         int    `json:"keepclose"`
	ZiyuSuccess       int    `json:"ziyusuccess"`
	IsAutos           int    `json:"isautos"`
	ZiyuTime          string `json:"ziyutime"`
	RecoverTime       string `json:"recovertime"`
	IsFormal          string `json:"isformal"`
	GraphID           string `json:"graphId"`
	SubregionAreaMrid string `json:"subregionAreaMrid"`
	ExpandIsolation   int    `json:"expandIsolation"`
	PtNums            int    `json:"ptNums"`        // 跳闸开关下游配变总数
	PublicPtNums      int    `json:"publicPtNums"`  // 公变数量
	PrivatePtNums     int    `json:"privatePtNums"` // 专变数量
}

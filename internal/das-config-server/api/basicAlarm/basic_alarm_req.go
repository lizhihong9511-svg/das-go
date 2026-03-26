package basicAlarm

type BasicAlarmReqPage struct {
	Page          *int64  `json:"page" form:"page"`                     //当前页
	Rows          *int64  `json:"rows" form:"rows"`                     //每页行数
	SubregionMrid *string `json:"subregion_mrid" form:"subregionMrid"`  //所属子区域
	StationMrid   *string `json:"station_mrid" form:"stationMrid"`      //所属厂站
	FeederMrid    *string `json:"feeder_mrid" form:"feederMrid"`        //所属馈线
	RadioAreaMrid *string `json:"radio_area_mrid" form:"radioAreaMrid"` //所属台区
	OperationType *int    `json:"operation_type" form:"operationType"`  //告警类型
	AlarmState    *int    `json:"alarm_state" form:"alarmState"`        //告警状态
	Keyword       *string `json:"keyword" form:"keyword"`               // 关键字
}

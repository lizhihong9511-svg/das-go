package radio_area

import "git.utapp.cn/das-go/internal/das-config-server/model/das-yfk/tbaseradioarea"

type RadioAreaConfigVO struct {
	RadioAreaMrid      string `json:"radioAreaMrid"`      //台区mrid
	RadioAreaName      string `json:"radioAreaName"`      //台区名称
	Breaker_10KV       int64  `json:"breaker_10KV"`       //10kv刀闸
	Breaker_400V       int64  `json:"breaker_400V"`       //400v刀闸
	TransformerTotal   int64  `json:"transformerTotal"`   //变压器总台数
	SensitiveUserTotal int64  `json:"sensitiveUserTotal"` //敏感用户总数量
	ImportantUserTotal int64  `json:"importantUserTotal"` //重要用户总数量
}

type RadioAreaTransformerVO struct {
	TransformerMrid               string `json:"transformerMrid"` //变压器mrid
	TransformerName               string `json:"transformerName"` //变压器名称
	tbaseradioarea.TBaseRadioArea        // 台区信息
}

package api

import "git.utapp.cn/das-go/internal/das-config-server/model/das-yfk/tbaseequipment"

type EquipmentVO struct {
	tbaseequipment.TBaseEquipment
	ParentName                string `json:"parentName"`                //父设备名
	EquipmentTypeDescription  string `json:"equipmentTypeDescription"`  //设备类型描述
	ProfessionTypeDescription string `json:"professionTypeDescription"` //所属业务描述
}

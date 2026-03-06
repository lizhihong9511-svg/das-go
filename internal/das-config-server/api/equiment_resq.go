package api

import (
	"git.utapp.cn/das-go/internal/das-config-server/model/das-yfk/tbaseequipment"
)

type EquipmentResp struct {
	Mrid string `json:"mrid"`
	Name string `json:"name"`
}

func (t *EquipmentResp) From(data *tbaseequipment.TBaseEquipment) *EquipmentResp {
	t.Name = data.Name
	t.Mrid = data.Mrid
	return t
}

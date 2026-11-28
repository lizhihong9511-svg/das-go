package database_acq

import "git.utapp.cn/das-go/internal/das-config-server/model/das-yfk-acq/tacqnode"

// nodeSeedSchema includes the description column used by the published SQL.
// The embedded HTTP model and its JSON shape stay unchanged.
type nodeSeedSchema struct {
	tacqnode.TacqNode
	Description *string
}

func (*nodeSeedSchema) TableName() string { return "t_acq_node" }

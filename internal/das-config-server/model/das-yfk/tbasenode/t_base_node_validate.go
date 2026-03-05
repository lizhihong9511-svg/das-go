package tbasenode

import (
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/validationx"
)

func (u *TBaseNode) TBaseNodeValidate() map[string][]string {
	rules := map[string][]string{
		"mrid": {"required"},
		"name": {"required"},
		"ip":   {"required"},
		"type": {"numeric"},
	}

	messages := map[string][]string{
		"mrid": {"required:节点号为必填项"},
		"name": {"required:服务名称为必填项"},
		"ip":   {"required:服务器IP为必填项"},
		"type": {"numeric:服务器类型,0:一体机;1:SCADA服务器;2:数据库服务器;3:前置数采服务器;4:无线数采服务器必须为数字"},
	}

	return validationx.Validate(u, rules, messages)
}

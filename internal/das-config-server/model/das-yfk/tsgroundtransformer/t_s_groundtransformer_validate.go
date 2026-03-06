package tsgroundtransformer

import (
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/validationx"
)

func (u *TSGroundtransformer) TSGroundtransformerValidate() map[string][]string {
	rules := map[string][]string{
		"resourceid":       {"required"},
		"substation":       {"required"},
		"voltagelevel":     {"required"},
		"name":             {"required"},
		"connectivitynode": {"required"},
		"R0":               {"required"},
		"X0":               {"required"},
		"capacity":         {"required"},
	}

	messages := map[string][]string{
		"resourceid":       {"required:资源Id为必填项"},
		"substation":       {"required:厂站为必填项"},
		"voltagelevel":     {"required:电压等级为必填项"},
		"name":             {"required:名称为必填项"},
		"connectivitynode": {"required:节点为必填项"},
		"R0":               {"required:零序电阻为必填项"},
		"X0":               {"required:零序电抗为必填项"},
		"capacity":         {"required:容量(兆瓦)为必填项"},
	}

	return validationx.Validate(u, rules, messages)
}

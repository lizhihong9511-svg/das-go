package tsshuntcompensator

import (
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/validationx"
)

func (u *TSShuntcompensator) TSShuntcompensatorValidate() map[string][]string {
	rules := map[string][]string{
		"resourceid":       {"required"},
		"substation":       {"required"},
		"voltagelevel":     {"required"},
		"name":             {"required"},
		"connectivitynode": {"required"},
		"RATEDKV":          {"required"},
		"CAP":              {"required"},
		"X0":               {"required"},
	}

	messages := map[string][]string{
		"resourceid":       {"required:资源Id为必填项"},
		"substation":       {"required:厂站为必填项"},
		"voltagelevel":     {"required:电压等级为必填项"},
		"name":             {"required:名称为必填项"},
		"connectivitynode": {"required:节点为必填项"},
		"RATEDKV":          {"required:额定电压为必填项"},
		"CAP":              {"required:容量(容+感-)为必填项"},
		"X0":               {"required:零序电抗(标幺)为必填项"},
	}

	return validationx.Validate(u, rules, messages)
}

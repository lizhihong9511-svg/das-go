package tjoinctrltrigger

import (
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/validationx"
)

func (u *TJoinctrlTrigger) TJoinctrlTriggerValidate() map[string][]string {
	rules := map[string][]string{
		"id":          {"numeric"},
		"name":        {"required"},
		"stationMrid": {"required"},
		"mridType":    {"numeric"},
		"mrid":        {"required"},
		"state":       {"required"},
		"enableFlag":  {"required"},
		"value":       {"numeric"},
	}

	messages := map[string][]string{
		"id":          {"numeric:trigger_id必须为数字"},
		"name":        {"required:名称,不能重复为必填项"},
		"stationMrid": {"required:厂站ID为必填项"},
		"mridType":    {"numeric:点类型必须为数字"},
		"mrid":        {"required:点唯一ID为必填项"},
		"state":       {"required:触发联动状态(0复归,1告警),默认1为必填项"},
		"enableFlag":  {"required:启用标志:0不启用,1启用,默认1为必填项"},
		"value":       {"numeric:状态值,遥信、逻辑点:0:正常,1:报警;遥测:-3:越三级下限;-2:越二级下限;-1: 越一级下限;0: 正常 ;1:越一级上限;2:越二级上限;3:越三级上限必须为数字"},
	}

	return validationx.Validate(u, rules, messages)
}

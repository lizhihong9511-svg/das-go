package tjoinctrlys

import (
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/validationx"
)

func (u *TJoinctrlYs) TJoinctrlYsValidate() map[string][]string {
	rules := map[string][]string{
		"triggerID": {"numeric"},
		"triggerNo": {"numeric"},
		"name":      {"required"},
		"jkpointID": {"required"},
		"mode":      {"numeric"},
	}

	messages := map[string][]string{
		"triggerID": {"numeric:联动触发ID,不能重复必须为数字"},
		"triggerNo": {"numeric:联动步骤号,不能重复必须为数字"},
		"name":      {"required:联动名称,不能重复为必填项"},
		"jkpointID": {"required:监控点id为必填项"},
		"mode":      {"numeric:视频联动模式 :本地联动(1)、远端联动(2)必须为数字"},
	}

	return validationx.Validate(u, rules, messages)
}

package tjoinctrlstep

import (
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/validationx"
)

func (u *TJoinctrlStep) TJoinctrlStepValidate() map[string][]string {
	rules := map[string][]string{
		"triggerID": {"numeric"},
		"triggerNo": {"numeric"},
		"name":      {"required"},
		"type":      {"numeric"},
	}

	messages := map[string][]string{
		"triggerID": {"numeric:联动触发ID必须为数字"},
		"triggerNo": {"numeric:联动序号,同一联动触发ID任务下不能重复必须为数字"},
		"name":      {"required:名称,根据联动触发点名、触发ID、序号自动生成为必填项"},
		"type":      {"numeric:联动类型;1:开关联动;2:视频联动;3:状态设置;4:LED联动;5:闭环联动;6:短信推送;7:二维码联动;8:车牌白名单联动;9:人脸识别语音联动必须为数字"},
	}

	return validationx.Validate(u, rules, messages)
}

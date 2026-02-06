package tdirectoryarearelation

import (
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/validationx"
)

func (u *TDirectoryAreaRelation) TDirectoryAreaRelationValidate() map[string][]string {
	rules := map[string][]string{
		"id":          {"required"},
		"directoryID": {"required"},
		"subAreaID":   {"required"},
		"areaID":      {"required"},
	}

	messages := map[string][]string{
		"id":          {"required:Id为必填项"},
		"directoryID": {"required:目录Id为必填项"},
		"subAreaID":   {"required:云辅控子区域Id为必填项"},
		"areaID":      {"required:云辅控区域Id为必填项"},
	}

	return validationx.Validate(u, rules, messages)
}

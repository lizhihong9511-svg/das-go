package flywayschemahistory

import (
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/validationx"
)

func (u *FlywaySchemaHistory) FlywaySchemaHistoryValidate() map[string][]string {
	rules := map[string][]string{
		"installedRank": {"numeric"},
		"description":   {"required"},
		"type":          {"required"},
		"script":        {"required"},
		"installedBy":   {"required"},
		"installedOn":   {"required"},
		"executionTime": {"numeric"},
		"success":       {"required"},
	}

	messages := map[string][]string{
		"installedRank": {"numeric:InstalledRank必须为数字"},
		"description":   {"required:Description为必填项"},
		"type":          {"required:Type为必填项"},
		"script":        {"required:Script为必填项"},
		"installedBy":   {"required:InstalledBy为必填项"},
		"installedOn":   {"required:InstalledOn为必填项"},
		"executionTime": {"numeric:ExecutionTime必须为数字"},
		"success":       {"required:Success为必填项"},
	}

	return validationx.Validate(u, rules, messages)
}

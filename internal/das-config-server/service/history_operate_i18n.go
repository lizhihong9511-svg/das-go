// @File history_operate_i18n.go
// @Description 操作记录（t_history_operate）对外文案的语言适配
// @Note    事件类型、操作结果由枚举翻译；操作详情（content）落库时是中文
//          "操作类型[:术语]-操作结果" 拼接串，读取时按同一结构还原成英文。

package service

import (
	"strings"

	"git.utapp.cn/das-go/internal/das-config-server/api/history"
	"git.utapp.cn/das-go/internal/das-config-server/common"
	"git.utapp.cn/das-go/internal/pkg/locale"
)

// operateTypeDesc 按语言返回操作类型文本。
func operateTypeDesc(lang string, operateType int) string {
	if lang == locale.English {
		return history.OperateType(operateType).GetOperateTypeDescEn()
	}
	return history.OperateType(operateType).GetOperateTypeDesc()
}

// operateResultDesc 按语言返回操作结果文本。
func operateResultDesc(lang string, result int) string {
	if lang == locale.English {
		return history.OperateResult(result).GetOperateResultDescEn()
	}
	return history.OperateResult(result).GetOperateResultDesc()
}

// operateContentGlossaryEn 遥控术语英文对照。
// 术语本体来自 t_scada_yk_glossary.term（业务配置，只有中文），已知的固定回退值在此翻译。
var operateContentGlossaryEn = map[string]string{
	"控合": "Close",
	"控分": "Open",
}

// localizeOperateContent 按语言重写操作详情。
//
// 落库格式为 base_task.go 生成的两段结构：
//   - 有遥控数据： "操作类型:术语-操作结果"（如 "直控预置:控合-失败"）
//   - 无遥控数据： "操作类型-操作结果"（如 "直控预置-失败"）
//
// 只翻译首尾两段（类型、结果）与已知术语，中间部分原样保留；结构与落库时不一致则整体不翻译，
// 避免历史脏数据被改坏。
func localizeOperateContent(lang string, content string, operateType, result int) string {
	if lang != locale.English || content == "" {
		return content
	}
	zhType := history.OperateType(operateType).GetOperateTypeDesc()
	if !strings.HasPrefix(content, zhType) {
		return content
	}
	zhResult := history.OperateResult(result).GetOperateResultDesc()
	suffix := "-" + zhResult
	rest, ok := strings.CutSuffix(content, suffix)
	if !ok {
		return content
	}
	rest = strings.TrimPrefix(rest, zhType)
	return history.OperateType(operateType).GetOperateTypeDescEn() +
		localizeOperateGlossary(rest) + "-" + history.OperateResult(result).GetOperateResultDescEn()
}

// localizeOperateGlossary 翻译 ":术语" 中的术语，未知术语（业务自定义）保持原样。
func localizeOperateGlossary(rest string) string {
	idx := strings.Index(rest, ":")
	if idx < 0 {
		return rest
	}
	term := rest[idx+1:]
	en, ok := operateContentGlossaryEn[term]
	if !ok {
		return rest
	}
	return rest[:idx+1] + en
}

// localizeOperator 按语言返回操作人。
//
// 系统身份（"@@DISPATCH@@" 或其中文名"智能调度服务"）输出英文展示名，
// 真实用户名（Admin 等）保持原样，避免误改用户输入。
// 词典收敛到 common.SystemOperators，与落库归一化、查询筛选共用一份数据源。
func localizeOperator(lang, operator string) string {
	if lang != locale.English || operator == "" {
		return operator
	}
	if en, ok := common.SystemOperatorEnglish(operator); ok {
		return en
	}
	return operator
}

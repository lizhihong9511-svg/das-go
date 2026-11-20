package utils

import (
	"fmt"
	"regexp"
	"strings"

	exprengine "git.utapp.cn/das-go/internal/das-config-server/utils/expr"
)

// functionCallPattern 匹配"裸标识符 + (" 的函数调用形态，例如 myFunc([a],[b])。
// 自定义函数类型的表达式不走 expr 引擎（引擎只认 if/else/elseif 关键字），
// 需要靠该特征区分"合法函数调用"与"无意义标识符"。
var functionCallPattern = regexp.MustCompile(`[A-Za-z_][A-Za-z0-9_]*\s*\(`)

// ifKeywordPattern 匹配独立的 if / elseif / else 关键字（忽略大小写）。
var ifKeywordPattern = regexp.MustCompile(`(?i)\b(if|elseif|else)\b`)

// CheckExpressionSyntax 校验表达式语法是否合法。
//
// 校验口径与运行时求值保持一致：计算点周期任务通过 utils/expr 引擎求值，
// 因此这里优先使用同一引擎做词法 + 语法校验，保证"检查通过"等价于"运行时不会解析报错"。
//
// if 表达式必须补齐 else 分支：运行时缺少 else 时，所有条件不成立会静默取默认值 0，
// 与"漏写 else"难以区分，故在配置检查阶段直接判为不合法。
//
// 自定义函数类型（形如 myFunc([a],[b])）当前 expr 引擎不支持裸标识符调用，
// 这类表达式回退到结构性检查（括号配平 + if/else 结构）。
func CheckExpressionSyntax(expression string) (bool, error) {
	exprTrim := strings.TrimSpace(expression)
	if exprTrim == "" {
		return false, fmt.Errorf("表达式不能为空")
	}

	// 1) 与运行时一致的严格校验
	if err := exprengine.ValidateExpression(exprTrim); err == nil {
		// 1.1) if / elseif 必须带 else 分支（基于 AST 判断，区分关键字与变量名中的 if）
		if elseErr := exprengine.RequireElseBranch(exprTrim); elseErr != nil {
			return false, elseErr
		}
		return true, nil
	} else if !strings.Contains(err.Error(), "unknown identifier") {
		// 明确的语法错误（如 "||!8"、"1+"），直接判定不合法
		return false, err
	}

	// 2) expr 引擎不认识的裸标识符：仅当是函数调用形态时才继续做结构性检查
	if !functionCallPattern.MatchString(exprTrim) {
		return false, fmt.Errorf("表达式包含无法识别的标识符")
	}
	if !CheckExpressionStructure(exprTrim) {
		return false, fmt.Errorf("表达式结构不合法")
	}
	return true, nil
}

// CheckExpressionStructure 结构性检查：if/else 表达式检查分支结构，
// 普通表达式检查圆括号是否配平。不做词法/语法校验。
func CheckExpressionStructure(expression string) bool {
	exprTrim := strings.TrimSpace(expression)

	// if/else 表达式：校验 if(){}else{} 基本结构
	// 先去掉方括号中的变量内容，避免变量名（如 [if_flag]）中的 "if" 被当成关键字
	if ifKeywordPattern.MatchString(ReplaceSquareBrackets(exprTrim)) {
		// 替换所有圆括号和花括号为占位符，检查基本结构
		exprFormatter := ReplaceParenthesesAndBraces(exprTrim)

		// 验证if-else的基本结构
		matched, _ := regexp.MatchString(`^if\(\)\{\}(elseif\(\)\{\})*else\{\}$`, exprFormatter)
		return matched
	}

	// 普通表达式：验证括号匹配
	content := ReplaceSquareBrackets(expression)
	return CheckBrackets(content)
}

// ReplaceParenthesesAndBraces 替换圆括号和花括号
func ReplaceParenthesesAndBraces(input string) string {
	// 先去掉自定义函数名（myFunc( → (），只保留调用结构；
	// if / elseif / else 是关键字，不能当作函数名处理
	result := functionCallPattern.ReplaceAllStringFunc(input, func(match string) string {
		name := strings.ToLower(strings.TrimSpace(strings.TrimSuffix(strings.TrimSpace(match), "(")))
		switch name {
		case "if", "elseif", "else":
			return match
		default:
			return "("
		}
	})

	// 再替换()为()
	re := regexp.MustCompile(`\([^)]*\)`)
	result = re.ReplaceAllString(result, "()")

	// 再替换{}为{}
	re = regexp.MustCompile(`\{[^}]*\}`)
	result = re.ReplaceAllString(result, "{}")

	return result
}

// ReplaceSquareBrackets 替换方括号
func ReplaceSquareBrackets(input string) string {
	re := regexp.MustCompile(`\[[^\[\]]*\]`)
	return re.ReplaceAllString(input, "X")
}

// CheckBrackets 检查括号是否匹配
func CheckBrackets(expression string) bool {
	count := 0
	for _, char := range expression {
		switch char {
		case '(':
			count++
		case ')':
			count--
			if count < 0 {
				return false
			}
		}
	}
	return count == 0
}

// SplitLogicalExpr 从逻辑表达式中提取变量列表
func SplitLogicalExpr(logicalExpr string) []string {
	// 检查表达式中是否包含if或else关键字，如果有则替换它们
	if strings.Contains(strings.ToLower(logicalExpr), "if") || strings.Contains(strings.ToLower(logicalExpr), "else") {
		logicalExpr = strings.ReplaceAll(logicalExpr, "if", " ")
		logicalExpr = strings.ReplaceAll(logicalExpr, "else", " ")
	}

	// 使用正则表达式替换所有操作符为空格
	// 匹配常见的操作符: !, *, -, +, (, ), &, /, {, }, [, ], |
	re := regexp.MustCompile(`[\!\*\-\+\(\)\&\/\|\{\}\[\]]`)
	logicalExpr = re.ReplaceAllString(logicalExpr, " ")

	// 按空白字符分割字符串
	variables := strings.Fields(logicalExpr)

	// 过滤掉空字符串
	var variableList []string
	for _, variable := range variables {
		if variable != "" {
			variableList = append(variableList, variable)
		}
	}

	return variableList
}

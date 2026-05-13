package utils

import (
	"regexp"
	"strings"
)

// CheckIfExpression 检查if表达式的语法
func CheckIfExpression(expression string) bool {
	// 去掉空白字符
	exprTrim := strings.TrimSpace(expression)

	// 检查是否以if开头且以})结尾（缺少起始括号）
	if strings.HasPrefix(exprTrim, "if") && strings.HasSuffix(exprTrim, "})") {
		return false
	}

	// 如果以(if开头，需要确保以)结尾
	if strings.HasPrefix(exprTrim, "(if") {
		exprTrim = exprTrim[1:]
		if strings.HasSuffix(exprTrim, ")") {
			exprTrim = exprTrim[:len(exprTrim)-1]
		} else {
			return false
		}
	}

	// 检查if-else表达式的基本结构
	if strings.Contains(exprTrim, "if") {
		// 替换所有圆括号和花括号为占位符，检查基本结构
		exprFormatter := ReplaceParenthesesAndBraces(exprTrim)

		// 验证if-else的基本结构
		matched, _ := regexp.MatchString(`^if\(\)\{\}(elseif\(\)\{\})*else\{\}$`, exprFormatter)
		if matched {
			// 进一步分析表达式结构
			return analyticalExpression(exprTrim)
		} else {
			return false
		}
	} else {
		// 验证括号匹配
		content := ReplaceSquareBrackets(expression)
		return CheckBrackets(content)
	}
}

// ReplaceParenthesesAndBraces 替换圆括号和花括号
func ReplaceParenthesesAndBraces(input string) string {
	// 先替换()为()
	re := regexp.MustCompile(`\([^)]*\)`)
	result := re.ReplaceAllString(input, "()")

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

// analyticalExpression 分析表达式
func analyticalExpression(expr string) bool {
	// 这里可以实现更复杂的表达式分析逻辑
	// 为了简化，我们只做基本检查
	return true
}

// GetParamListFromExpressionBySquareBrackets 从表达式中提取方括号内的参数列表
func GetParamListFromExpressionBySquareBrackets(expression string, includeFlag bool) []string {
	var result []string

	if includeFlag {
		// 包含方括号的匹配
		re := regexp.MustCompile(`\[[^\[\]]*\]`)
		result = re.FindAllString(expression, -1)
	} else {
		// 不包含方括号的匹配
		re := regexp.MustCompile(`\[([^\[\]]*)\]`)
		matches := re.FindAllStringSubmatch(expression, -1)
		for _, match := range matches {
			if len(match) > 1 {
				result = append(result, match[1])
			}
		}
	}

	return result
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

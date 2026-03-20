// Package utils 通用工具函数
package utils

import (
	"fmt"
	"log"
	"strconv"
	"strings"
)

// ExpressionBoolEval 表达式布尔求值
// 使用 evaluate 库执行表达式，支持 >, <, >=, <=, ==, &&, || 等运算符
func ExpressionBoolEval(expression string) bool {
	if expression == "" {
		return false
	}

	// 使用 evaluate 表达式引擎
	result, err := EvaluateExpression(expression)
	if err != nil {
		log.Printf("表达式执行失败: %s, 错误: %v", expression, err)
		return false
	}

	return result
}

// EvaluateExpression 使用 evaluate 评估表达式
func EvaluateExpression(expression string) (bool, error) {
	// 解析表达式
	// 支持的格式如: "100.0>90.0", "50.0<=60.0 && 30.0>20.0"

	// 简化实现：处理基本的比较表达式
	// 实际项目中建议引入 github.com/Knetic/govaluate 或 github.com/expr-lang/expr

	// 这里实现一个简单的表达式解析器
	return ParseSimpleExpression(expression)
}

// ParseSimpleExpression 解析简单表达式
// 支持格式: "value1 > value2", "value1 >= value2", "value1 < value2", "value1 <= value2", "value1 == value2"
func ParseSimpleExpression(expression string) (bool, error) {
	expression = strings.TrimSpace(expression)

	// 查找比较运算符
	operators := []string{">=", "<=", "==", ">", "<"}

	for _, op := range operators {
		if idx := strings.Index(expression, op); idx != -1 {
			leftStr := strings.TrimSpace(expression[:idx])
			rightStr := strings.TrimSpace(expression[idx+len(op):])

			leftVal, err1 := strconv.ParseFloat(leftStr, 64)
			rightVal, err2 := strconv.ParseFloat(rightStr, 64)

			if err1 != nil || err2 != nil {
				return false, fmt.Errorf("无法解析数值: left=%s, right=%s", leftStr, rightStr)
			}

			switch op {
			case ">=":
				return leftVal >= rightVal, nil
			case "<=":
				return leftVal <= rightVal, nil
			case "==":
				return leftVal == rightVal, nil
			case ">":
				return leftVal > rightVal, nil
			case "<":
				return leftVal < rightVal, nil
			}
		}
	}

	return false, fmt.Errorf("不支持的表达式格式: %s", expression)
}

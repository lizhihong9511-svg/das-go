package expr

import "fmt"

// RequireElseBranch 校验表达式中的 if / elseif 结构是否都补齐了 else 分支。
//
// 运行时若缺少 else 分支，当所有条件都不成立时会静默返回默认值 0，
// 容易与"配置者漏写 else"混淆，因此配置检查阶段统一要求 if 必须带 else。
// 校验基于 AST，能区分关键字与变量名中出现的 if 字样（如 [if_flag]）。
func RequireElseBranch(input string) error {
	node, err := ParseExpression(input)
	if err != nil {
		return err
	}
	if missing := countMissingElse(node); missing > 0 {
		return fmt.Errorf("expr: if 表达式缺少 else 分支（共 %d 处）", missing)
	}
	return nil
}

// countMissingElse 统计 AST 中缺少 else 分支的 if 节点数量（含嵌套）。
func countMissingElse(node Node) int {
	switch x := node.(type) {
	case *UnaryOp:
		return countMissingElse(x.Expr)
	case *BinaryOp:
		return countMissingElse(x.Left) + countMissingElse(x.Right)
	case *IfExpr:
		count := 0
		if x.Else == nil {
			count++
		}
		for _, branch := range x.Branches {
			count += countMissingElse(branch.Cond)
			count += countMissingElse(branch.Then)
		}
		if x.Else != nil {
			count += countMissingElse(x.Else)
		}
		return count
	default:
		return 0
	}
}

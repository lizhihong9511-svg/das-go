package expr

import (
	"fmt"
)

// Value 表达式求值结果（统一 float64）。
// 布尔值语义：0 = false，非 0 = true。
type Value = float64

// TrueValue / FalseValue 布尔值常量。
const (
	TrueValue  Value = 1
	FalseValue Value = 0
)

// Env 变量求值函数：传入变量名（去掉方括号的原文），返回变量值。
// 返回 error 表示变量不存在或取值失败。
type Env func(name string) (Value, error)

// Eval 求值 AST。
//
// 语义：
//   - Number → 字面量
//   - Variable → 调用 Env 取值
//   - UnaryOp(-x) → 算术取负
//   - UnaryOp(!x) → 逻辑取反（0→1，非0→0）
//   - BinaryOp(+ - * / %) → 算术运算（除零/模零返回错误）
//   - BinaryOp(> < >= <= == !=) → 比较运算，返回 TrueValue/FalseValue
//   - BinaryOp(&& ||) → 逻辑运算（短路求值），返回 TrueValue/FalseValue
//   - IfExpr → 顺序求值条件，第一个为 true 的分支返回其值；
//     全部为 false 且无 else → 返回默认值 0（不报错）
//
// 布尔值语义：0 = false，非 0 = true。
func Eval(node Node, env Env) (Value, error) {
	switch n := node.(type) {
	case *Number:
		return n.Value, nil

	case *Variable:
		if env == nil {
			return 0, fmt.Errorf("expr: variable [%s] resolved with nil env", n.Name)
		}
		val, err := env(n.Name)
		if err != nil {
			return 0, fmt.Errorf("expr: variable [%s]: %w", n.Name, err)
		}
		return val, nil

	case *UnaryOp:
		return evalUnaryOp(n, env)

	case *BinaryOp:
		return evalBinaryOp(n, env)

	case *IfExpr:
		return evalIfExpr(n, env)
	}
	return 0, fmt.Errorf("expr: unknown node type %T", node)
}

// evalUnaryOp 求值一元运算。
func evalUnaryOp(n *UnaryOp, env Env) (Value, error) {
	val, err := Eval(n.Expr, env)
	if err != nil {
		return 0, err
	}
	switch n.Op {
	case TokenMinus:
		return -val, nil
	case TokenNot:
		if val == 0 {
			return TrueValue, nil
		}
		return FalseValue, nil
	case TokenBitNot:
		// 按位取反：先转 int64，再取反，再转回 float64。
		return float64(^int64(val)), nil
	}
	return 0, fmt.Errorf("expr: unknown unary op %s", tokenNames[n.Op])
}

// evalBinaryOp 求值二元运算。
func evalBinaryOp(n *BinaryOp, env Env) (Value, error) {
	// 逻辑运算符短路求值
	switch n.Op {
	case TokenAnd:
		left, err := Eval(n.Left, env)
		if err != nil {
			return 0, err
		}
		if !isTrue(left) {
			return FalseValue, nil
		}
		right, err := Eval(n.Right, env)
		if err != nil {
			return 0, err
		}
		if isTrue(right) {
			return TrueValue, nil
		}
		return FalseValue, nil

	case TokenOr:
		left, err := Eval(n.Left, env)
		if err != nil {
			return 0, err
		}
		if isTrue(left) {
			return TrueValue, nil
		}
		right, err := Eval(n.Right, env)
		if err != nil {
			return 0, err
		}
		if isTrue(right) {
			return TrueValue, nil
		}
		return FalseValue, nil
	}

	// 其余运算符：先求值两边
	left, err := Eval(n.Left, env)
	if err != nil {
		return 0, err
	}
	right, err := Eval(n.Right, env)
	if err != nil {
		return 0, err
	}

	switch n.Op {
	case TokenPlus:
		return left + right, nil
	case TokenMinus:
		return left - right, nil
	case TokenMul:
		return left * right, nil
	case TokenDiv:
		if right == 0 {
			return 0, fmt.Errorf("expr: division by zero")
		}
		return left / right, nil
	case TokenMod:
		if right == 0 {
			return 0, fmt.Errorf("expr: modulo by zero")
		}
		// 对浮点取模等价于 math.Mod
		return float64(int64(left) % int64(right)), nil

	case TokenBitAnd:
		return float64(int64(left) & int64(right)), nil
	case TokenBitOr:
		return float64(int64(left) | int64(right)), nil
	case TokenBitXor:
		return float64(int64(left) ^ int64(right)), nil
	case TokenShl:
		if right < 0 {
			return 0, fmt.Errorf("expr: negative shift count %v", right)
		}
		// 限制移位位数，避免 int64 行为未定义 / 越界
		if right >= 64 {
			return 0, fmt.Errorf("expr: shift count %v too large (max 63)", right)
		}
		return float64(int64(left) << uint(right)), nil
	case TokenShr:
		if right < 0 {
			return 0, fmt.Errorf("expr: negative shift count %v", right)
		}
		if right >= 64 {
			return 0, fmt.Errorf("expr: shift count %v too large (max 63)", right)
		}
		return float64(int64(left) >> uint(right)), nil

	case TokenGt:
		return boolValue(left > right), nil
	case TokenLt:
		return boolValue(left < right), nil
	case TokenGe:
		return boolValue(left >= right), nil
	case TokenLe:
		return boolValue(left <= right), nil
	case TokenEq:
		return boolValue(left == right), nil
	case TokenNe:
		return boolValue(left != right), nil
	}
	return 0, fmt.Errorf("expr: unknown binary op %s", tokenNames[n.Op])
}

// evalIfExpr 求值 if / elseif / else 表达式。
// 无分支命中且未提供 else 时返回默认值 0，不报错。
func evalIfExpr(n *IfExpr, env Env) (Value, error) {
	for _, branch := range n.Branches {
		condVal, err := Eval(branch.Cond, env)
		if err != nil {
			return 0, err
		}
		if isTrue(condVal) {
			return Eval(branch.Then, env)
		}
	}
	if n.Else != nil {
		return Eval(n.Else, env)
	}
	// 无分支命中且无 else：返回默认值 0
	return 0, nil
}

// isTrue 判断布尔值（0 = false，非 0 = true）。
func isTrue(v Value) bool { return v != 0 }

// boolValue 把 bool 转为 Value。
func boolValue(b bool) Value {
	if b {
		return TrueValue
	}
	return FalseValue
}

// EvalExpression 一站式入口：解析 + 求值。
// 返回值统一为 float64（布尔结果为 1/0）。
func EvalExpression(input string, env Env) (Value, error) {
	node, err := ParseExpression(input)
	if err != nil {
		return 0, err
	}
	return Eval(node, env)
}

// ValidateExpression 校验表达式语法（不求值）。
// 只做词法 + 语法检查，变量名不校验（无 Env）。
func ValidateExpression(input string) error {
	_, err := ParseExpression(input)
	return err
}

// CollectVariables 收集表达式中引用的所有变量名（去重、保持出现顺序）。
// 变量名为去掉方括号的原文，如 "t_dt_yc:PD_xxx:A_phsB"。
func CollectVariables(input string) ([]string, error) {
	node, err := ParseExpression(input)
	if err != nil {
		return nil, err
	}
	seen := make(map[string]struct{})
	var vars []string
	var walk func(Node)
	walk = func(n Node) {
		switch x := n.(type) {
		case *Variable:
			if _, ok := seen[x.Name]; !ok {
				seen[x.Name] = struct{}{}
				vars = append(vars, x.Name)
			}
		case *UnaryOp:
			walk(x.Expr)
		case *BinaryOp:
			walk(x.Left)
			walk(x.Right)
		case *IfExpr:
			for _, b := range x.Branches {
				walk(b.Cond)
				walk(b.Then)
			}
			if x.Else != nil {
				walk(x.Else)
			}
		}
	}
	walk(node)
	return vars, nil
}

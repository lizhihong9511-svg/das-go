package expr

import "fmt"

// Node AST 节点接口。
type Node interface {
	nodeType() string
}

// Number 数字字面量。
type Number struct {
	Value float64
}

func (n *Number) nodeType() string { return "Number" }

// Variable 方括号变量。
type Variable struct {
	Name string // 去掉方括号的原文，如 "t_dt_yc:PD_xxx:A_phsB"
}

func (n *Variable) nodeType() string { return "Variable" }

// UnaryOp 一元运算（-x 或 !x）。
type UnaryOp struct {
	Op   TokenType // TokenMinus 或 TokenNot
	Expr Node
}

func (n *UnaryOp) nodeType() string { return "UnaryOp" }

// BinaryOp 二元运算（+ - * / % > < >= <= == != && ||）。
type BinaryOp struct {
	Op    TokenType
	Left  Node
	Right Node
}

func (n *BinaryOp) nodeType() string { return "BinaryOp" }

// IfExpr if / elseif / else 表达式。
// 语义：按顺序求值 Cond，第一个为 true 的分支返回 Then 的值；
// 全部为 false 且存在 Else 时返回 Else 的值；否则返回错误。
type IfExpr struct {
	// Branches 为 (Cond, Then) 对，至少一个。
	Branches []IfBranch
	// Else 为默认分支（可为 nil）。
	Else Node
}

// IfBranch 单个 if/elseif 分支。
type IfBranch struct {
	Cond Node
	Then Node
}

func (n *IfExpr) nodeType() string { return "IfExpr" }

// Parser 递归下降语法分析器。
//
// 优先级（低→高）：
//
//	||  <  &&  <  |  <  ^  <  &  <  == !=  <  > < >= <=  <  << >>  <  + -  <  * / %  <  一元 ! - ~  <  括号/变量/数字
//
// 顶层允许：
//
//	expr      = or_expr | if_expr
//	if_expr   = "if" "(" or_expr ")" block ("elseif" "(" or_expr ")" block)* ("else" block)?
//	block     = "{" expr "}"
type Parser struct {
	tokens []Token
	pos    int
}

// NewParser 创建语法分析器。
func NewParser(tokens []Token) *Parser {
	return &Parser{tokens: tokens}
}

// Parse 解析完整表达式。
func (p *Parser) Parse() (Node, error) {
	node, err := p.parseExpr()
	if err != nil {
		return nil, err
	}
	// 消费末尾 EOF
	if p.peek().Type != TokenEOF {
		return nil, fmt.Errorf("expr: position %d: unexpected %s after expression", p.peek().Pos, p.peek())
	}
	return node, nil
}

// peek 查看当前 token。
func (p *Parser) peek() Token {
	if p.pos < len(p.tokens) {
		return p.tokens[p.pos]
	}
	return Token{Type: TokenEOF}
}

// advance 前进一个 token。
func (p *Parser) advance() Token {
	tok := p.peek()
	p.pos++
	return tok
}

// expect 期望指定类型的 token，否则报错。
func (p *Parser) expect(t TokenType) (Token, error) {
	tok := p.peek()
	if tok.Type != t {
		return Token{}, fmt.Errorf("expr: position %d: expected %s but got %s", tok.Pos, tokenNames[t], tok)
	}
	return p.advance(), nil
}

// parseExpr 解析完整表达式。
func (p *Parser) parseExpr() (Node, error) {
	return p.parseOrExpr()
}

// parseIfExpr 解析 if / elseif / else 表达式。
func (p *Parser) parseIfExpr() (Node, error) {
	ifTok, err := p.expect(TokenIf)
	if err != nil {
		return nil, err
	}
	cond, err := p.parseIfCondition(ifTok)
	if err != nil {
		return nil, err
	}
	then, err := p.parseBlock()
	if err != nil {
		return nil, err
	}
	result := &IfExpr{
		Branches: []IfBranch{{Cond: cond, Then: then}},
	}

	// 处理 elseif / else
	for {
		switch p.peek().Type {
		case TokenElseIf:
			eiTok := p.advance()
			cond, err := p.parseIfCondition(eiTok)
			if err != nil {
				return nil, err
			}
			then, err := p.parseBlock()
			if err != nil {
				return nil, err
			}
			result.Branches = append(result.Branches, IfBranch{Cond: cond, Then: then})
		case TokenElse:
			p.advance()
			elseNode, err := p.parseBlock()
			if err != nil {
				return nil, err
			}
			result.Else = elseNode
			// else 后不允许再接 elseif
			return result, nil
		default:
			return result, nil
		}
	}
}

// parseIfCondition 解析 if/elseif 后的条件表达式（必须用圆括号包裹）。
func (p *Parser) parseIfCondition(kw Token) (Node, error) {
	if _, err := p.expect(TokenLParen); err != nil {
		return nil, fmt.Errorf("expr: position %d: %q requires condition in parentheses", kw.Pos, tokenNames[kw.Type])
	}
	cond, err := p.parseOrExpr()
	if err != nil {
		return nil, err
	}
	if _, err := p.expect(TokenRParen); err != nil {
		return nil, err
	}
	return cond, nil
}

// parseBlock 解析 { expr } 块。
func (p *Parser) parseBlock() (Node, error) {
	if _, err := p.expect(TokenLBrace); err != nil {
		return nil, fmt.Errorf("expr: position %d: expected '{' to start block", p.peek().Pos)
	}
	node, err := p.parseExpr()
	if err != nil {
		return nil, err
	}
	if _, err := p.expect(TokenRBrace); err != nil {
		return nil, fmt.Errorf("expr: position %d: expected '}' to close block", p.peek().Pos)
	}
	return node, nil
}

// parseOrExpr 解析 || 表达式。
func (p *Parser) parseOrExpr() (Node, error) {
	left, err := p.parseBitOrExpr()
	if err != nil {
		return nil, err
	}
	for p.peek().Type == TokenOr {
		op := p.advance().Type
		right, err := p.parseBitOrExpr()
		if err != nil {
			return nil, err
		}
		left = &BinaryOp{Op: op, Left: left, Right: right}
	}
	return left, nil
}

// parseBitOrExpr 解析按位或 | 表达式。
func (p *Parser) parseBitOrExpr() (Node, error) {
	left, err := p.parseBitXorExpr()
	if err != nil {
		return nil, err
	}
	for p.peek().Type == TokenBitOr {
		op := p.advance().Type
		right, err := p.parseBitXorExpr()
		if err != nil {
			return nil, err
		}
		left = &BinaryOp{Op: op, Left: left, Right: right}
	}
	return left, nil
}

// parseBitXorExpr 解析按位异或 ^ 表达式。
func (p *Parser) parseBitXorExpr() (Node, error) {
	left, err := p.parseBitAndExpr()
	if err != nil {
		return nil, err
	}
	for p.peek().Type == TokenBitXor {
		op := p.advance().Type
		right, err := p.parseBitAndExpr()
		if err != nil {
			return nil, err
		}
		left = &BinaryOp{Op: op, Left: left, Right: right}
	}
	return left, nil
}

// parseBitAndExpr 解析按位与 & 表达式。
func (p *Parser) parseBitAndExpr() (Node, error) {
	left, err := p.parseAndExpr()
	if err != nil {
		return nil, err
	}
	for p.peek().Type == TokenBitAnd {
		op := p.advance().Type
		right, err := p.parseAndExpr()
		if err != nil {
			return nil, err
		}
		left = &BinaryOp{Op: op, Left: left, Right: right}
	}
	return left, nil
}

// parseAndExpr 解析 && 表达式。
func (p *Parser) parseAndExpr() (Node, error) {
	left, err := p.parseEqualityExpr()
	if err != nil {
		return nil, err
	}
	for p.peek().Type == TokenAnd {
		op := p.advance().Type
		right, err := p.parseEqualityExpr()
		if err != nil {
			return nil, err
		}
		left = &BinaryOp{Op: op, Left: left, Right: right}
	}
	return left, nil
}

// parseEqualityExpr 解析 == / != 表达式。
func (p *Parser) parseEqualityExpr() (Node, error) {
	left, err := p.parseRelationalExpr()
	if err != nil {
		return nil, err
	}
	for p.peek().Type == TokenEq || p.peek().Type == TokenNe {
		op := p.advance().Type
		right, err := p.parseRelationalExpr()
		if err != nil {
			return nil, err
		}
		left = &BinaryOp{Op: op, Left: left, Right: right}
	}
	return left, nil
}

// parseRelationalExpr 解析 > / < / >= / <= 表达式。
func (p *Parser) parseRelationalExpr() (Node, error) {
	left, err := p.parseShiftExpr()
	if err != nil {
		return nil, err
	}
	for p.peek().Type == TokenGt || p.peek().Type == TokenLt ||
		p.peek().Type == TokenGe || p.peek().Type == TokenLe {
		op := p.advance().Type
		right, err := p.parseShiftExpr()
		if err != nil {
			return nil, err
		}
		left = &BinaryOp{Op: op, Left: left, Right: right}
	}
	return left, nil
}

// parseShiftExpr 解析 << / >> 移位表达式。
func (p *Parser) parseShiftExpr() (Node, error) {
	left, err := p.parseAdditiveExpr()
	if err != nil {
		return nil, err
	}
	for p.peek().Type == TokenShl || p.peek().Type == TokenShr {
		op := p.advance().Type
		right, err := p.parseAdditiveExpr()
		if err != nil {
			return nil, err
		}
		left = &BinaryOp{Op: op, Left: left, Right: right}
	}
	return left, nil
}

// parseAdditiveExpr 解析 + / - 表达式。
func (p *Parser) parseAdditiveExpr() (Node, error) {
	left, err := p.parseMultiplicativeExpr()
	if err != nil {
		return nil, err
	}
	for p.peek().Type == TokenPlus || p.peek().Type == TokenMinus {
		op := p.advance().Type
		right, err := p.parseMultiplicativeExpr()
		if err != nil {
			return nil, err
		}
		left = &BinaryOp{Op: op, Left: left, Right: right}
	}
	return left, nil
}

// parseMultiplicativeExpr 解析 * / % 表达式。
func (p *Parser) parseMultiplicativeExpr() (Node, error) {
	left, err := p.parseUnaryExpr()
	if err != nil {
		return nil, err
	}
	for p.peek().Type == TokenMul || p.peek().Type == TokenDiv || p.peek().Type == TokenMod {
		op := p.advance().Type
		right, err := p.parseUnaryExpr()
		if err != nil {
			return nil, err
		}
		left = &BinaryOp{Op: op, Left: left, Right: right}
	}
	return left, nil
}

// parseUnaryExpr 解析一元运算（!x、-x、~x）。
func (p *Parser) parseUnaryExpr() (Node, error) {
	switch p.peek().Type {
	case TokenNot, TokenMinus, TokenBitNot:
		op := p.advance().Type
		operand, err := p.parseUnaryExpr()
		if err != nil {
			return nil, err
		}
		return &UnaryOp{Op: op, Expr: operand}, nil
	}
	return p.parsePrimary()
}

// parsePrimary 解析基本单元：括号表达式 / if 表达式 / 数字 / 变量。
// if 表达式作为 primary 参与后续二元运算，支持
//
//	if(...){...}else{...} + [b]
//
// 这类组合。
func (p *Parser) parsePrimary() (Node, error) {
	tok := p.peek()
	switch tok.Type {
	case TokenLParen:
		p.advance()
		node, err := p.parseOrExpr()
		if err != nil {
			return nil, err
		}
		if _, err := p.expect(TokenRParen); err != nil {
			return nil, err
		}
		return node, nil
	case TokenIf:
		return p.parseIfExpr()
	case TokenNumber:
		p.advance()
		var val float64
		if _, err := fmt.Sscanf(tok.Value, "%g", &val); err != nil {
			return nil, fmt.Errorf("expr: position %d: invalid number %q", tok.Pos, tok.Value)
		}
		return &Number{Value: val}, nil
	case TokenVariable:
		p.advance()
		return &Variable{Name: tok.Value}, nil
	}
	return nil, fmt.Errorf("expr: position %d: unexpected %s", tok.Pos, tok)
}

// ParseExpression 一站式入口：词法分析 + 语法分析，返回 AST。
func ParseExpression(input string) (Node, error) {
	lexer := NewLexer(input)
	tokens, err := lexer.Tokenize()
	if err != nil {
		return nil, err
	}
	parser := NewParser(tokens)
	return parser.Parse()
}

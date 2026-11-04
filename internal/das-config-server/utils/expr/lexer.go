// Package expr 实现一个类 Aviator 的表达式引擎，支持 if-else / elseif 分支、
// 算术运算（+ - * / %）、比较运算（> < >= <= == !=）、逻辑运算（&& || !）、
// 以及方括号变量引用（如 [t_dt_yc:PD_xxx:A_phsB]）。
//
// 语法示例：
//
//	if([t_dt_yc:PD_xxx:A_phsB]>=[t_dt_yc:PD_xxx:A_phsC]){[t_dt_yc:PD_xxx:A_phsB]}else{[t_dt_yc:PD_xxx:A_phsC]}
//	if([a]>100){[a]*1.2}elseif([a]>50){[a]}else{0}
//	([a]+[b])*2
package expr

import (
	"fmt"
	"strings"
	"unicode"
)

// TokenType 词法单元类型。
type TokenType int

const (
	TokenEOF      TokenType = iota // EOF
	TokenNumber                    // 数字字面量：123, 1.5, 1e10
	TokenVariable                  // 方括号变量：[t_dt_yc:PD_xxx:A_phsB]
	TokenPlus                      // +
	TokenMinus                     // -
	TokenMul                       // *
	TokenDiv                       // /
	TokenMod                       // %
	TokenGt                        // >
	TokenLt                        // <
	TokenGe                        // >=
	TokenLe                        // <=
	TokenEq                        // ==
	TokenNe                        // !=
	TokenAnd                       // &&
	TokenOr                        // ||
	TokenNot                       // !
	TokenBitAnd                    // &
	TokenBitOr                     // |
	TokenBitXor                    // ^
	TokenBitNot                    // ~
	TokenShl                       // <<
	TokenShr                       // >>
	TokenLParen                    // (
	TokenRParen                    // )
	TokenLBrace                    // {
	TokenRBrace                    // }
	TokenIf                        // if
	TokenElse                      // else
	TokenElseIf                    // elseif
)

// tokenNames 用于错误信息展示。
var tokenNames = map[TokenType]string{
	TokenEOF:      "EOF",
	TokenNumber:   "number",
	TokenVariable: "variable",
	TokenPlus:     "+",
	TokenMinus:    "-",
	TokenMul:      "*",
	TokenDiv:      "/",
	TokenMod:      "%",
	TokenGt:       ">",
	TokenLt:       "<",
	TokenGe:       ">=",
	TokenLe:       "<=",
	TokenEq:       "==",
	TokenNe:       "!=",
	TokenAnd:      "&&",
	TokenOr:       "||",
	TokenNot:      "!",
	TokenBitAnd:   "&",
	TokenBitOr:    "|",
	TokenBitXor:   "^",
	TokenBitNot:   "~",
	TokenShl:      "<<",
	TokenShr:      ">>",
	TokenLParen:   "(",
	TokenRParen:   ")",
	TokenLBrace:   "{",
	TokenRBrace:   "}",
	TokenIf:       "if",
	TokenElse:     "else",
	TokenElseIf:   "elseif",
}

// Token 词法单元。
type Token struct {
	Type  TokenType
	Value string // 变量名为去掉方括号的原文；数字为原文；其他为空
	Pos   int    // 起始下标（用于错误定位）
}

// String 实现 fmt.Stringer。
func (t Token) String() string {
	if t.Value != "" {
		return fmt.Sprintf("%s(%s)", tokenNames[t.Type], t.Value)
	}
	return tokenNames[t.Type]
}

// Lexer 词法分析器。
type Lexer struct {
	input string
	pos   int // 当前下标
}

// NewLexer 创建词法分析器。
func NewLexer(input string) *Lexer {
	return &Lexer{input: input}
}

// Tokenize 将输入切分为词法单元序列（末尾追加 EOF）。
func (l *Lexer) Tokenize() ([]Token, error) {
	var tokens []Token
	for {
		tok, err := l.nextToken()
		if err != nil {
			return nil, err
		}
		tokens = append(tokens, tok)
		if tok.Type == TokenEOF {
			return tokens, nil
		}
	}
}

// skipWhitespace 跳过空白字符。
func (l *Lexer) skipWhitespace() {
	for l.pos < len(l.input) && unicode.IsSpace(rune(l.input[l.pos])) {
		l.pos++
	}
}

// nextToken 读取下一个词法单元。
func (l *Lexer) nextToken() (Token, error) {
	l.skipWhitespace()
	if l.pos >= len(l.input) {
		return Token{Type: TokenEOF, Pos: l.pos}, nil
	}

	start := l.pos
	c := l.input[l.pos]

	// 数字
	if isDigit(c) || (c == '.' && l.pos+1 < len(l.input) && isDigit(l.input[l.pos+1])) {
		return l.scanNumber()
	}

	// 方括号变量 [ ... ]
	if c == '[' {
		return l.scanVariable()
	}

	// 关键字 / 标识符（if / else / elseif）
	if isLetter(c) {
		return l.scanKeyword()
	}

	// 运算符与定界符
	switch c {
	case '+':
		l.pos++
		return Token{Type: TokenPlus, Pos: start}, nil
	case '-':
		l.pos++
		return Token{Type: TokenMinus, Pos: start}, nil
	case '*':
		l.pos++
		return Token{Type: TokenMul, Pos: start}, nil
	case '/':
		l.pos++
		return Token{Type: TokenDiv, Pos: start}, nil
	case '%':
		l.pos++
		return Token{Type: TokenMod, Pos: start}, nil
	case '>':
		if l.pos+2 <= len(l.input) && l.input[l.pos+1] == '>' {
			l.pos += 2
			return Token{Type: TokenShr, Pos: start}, nil
		}
		if l.pos+1 < len(l.input) && l.input[l.pos+1] == '=' {
			l.pos += 2
			return Token{Type: TokenGe, Pos: start}, nil
		}
		l.pos++
		return Token{Type: TokenGt, Pos: start}, nil
	case '<':
		if l.pos+2 <= len(l.input) && l.input[l.pos+1] == '<' {
			l.pos += 2
			return Token{Type: TokenShl, Pos: start}, nil
		}
		if l.pos+1 < len(l.input) && l.input[l.pos+1] == '=' {
			l.pos += 2
			return Token{Type: TokenLe, Pos: start}, nil
		}
		l.pos++
		return Token{Type: TokenLt, Pos: start}, nil
	case '=':
		if l.pos+1 < len(l.input) && l.input[l.pos+1] == '=' {
			l.pos += 2
			return Token{Type: TokenEq, Pos: start}, nil
		}
		return Token{}, fmt.Errorf("expr: position %d: unexpected '=' (did you mean '=='?)", start)
	case '!':
		if l.pos+1 < len(l.input) && l.input[l.pos+1] == '=' {
			l.pos += 2
			return Token{Type: TokenNe, Pos: start}, nil
		}
		l.pos++
		return Token{Type: TokenNot, Pos: start}, nil
	case '&':
		if l.pos+1 < len(l.input) && l.input[l.pos+1] == '&' {
			l.pos += 2
			return Token{Type: TokenAnd, Pos: start}, nil
		}
		l.pos++
		return Token{Type: TokenBitAnd, Pos: start}, nil
	case '|':
		if l.pos+1 < len(l.input) && l.input[l.pos+1] == '|' {
			l.pos += 2
			return Token{Type: TokenOr, Pos: start}, nil
		}
		l.pos++
		return Token{Type: TokenBitOr, Pos: start}, nil
	case '^':
		l.pos++
		return Token{Type: TokenBitXor, Pos: start}, nil
	case '~':
		l.pos++
		return Token{Type: TokenBitNot, Pos: start}, nil
	case '(':
		l.pos++
		return Token{Type: TokenLParen, Pos: start}, nil
	case ')':
		l.pos++
		return Token{Type: TokenRParen, Pos: start}, nil
	case '{':
		l.pos++
		return Token{Type: TokenLBrace, Pos: start}, nil
	case '}':
		l.pos++
		return Token{Type: TokenRBrace, Pos: start}, nil
	}

	return Token{}, fmt.Errorf("expr: position %d: unexpected character %q", start, c)
}

// scanNumber 扫描数字字面量。
func (l *Lexer) scanNumber() (Token, error) {
	start := l.pos
	hasDot := false
	hasExp := false
	for l.pos < len(l.input) {
		c := l.input[l.pos]
		if isDigit(c) {
			l.pos++
		} else if c == '.' && !hasDot && !hasExp {
			hasDot = true
			l.pos++
		} else if (c == 'e' || c == 'E') && !hasExp {
			hasExp = true
			l.pos++
			// 指数符号后可跟 +/-
			if l.pos < len(l.input) && (l.input[l.pos] == '+' || l.input[l.pos] == '-') {
				l.pos++
			}
		} else {
			break
		}
	}
	return Token{Type: TokenNumber, Value: l.input[start:l.pos], Pos: start}, nil
}

// scanVariable 扫描方括号变量 [...]。
func (l *Lexer) scanVariable() (Token, error) {
	start := l.pos
	l.pos++ // 跳过 [
	inner := l.pos
	for l.pos < len(l.input) && l.input[l.pos] != ']' {
		// 变量内部不允许嵌套方括号
		if l.input[l.pos] == '[' {
			return Token{}, fmt.Errorf("expr: position %d: nested '[' in variable", l.pos)
		}
		l.pos++
	}
	if l.pos >= len(l.input) {
		return Token{}, fmt.Errorf("expr: position %d: unclosed '['", start)
	}
	name := l.input[inner:l.pos]
	l.pos++ // 跳过 ]
	if name == "" {
		return Token{}, fmt.Errorf("expr: position %d: empty variable '[]'", start)
	}
	return Token{Type: TokenVariable, Value: name, Pos: start}, nil
}

// scanKeyword 扫描关键字（if / else / elseif）。
func (l *Lexer) scanKeyword() (Token, error) {
	start := l.pos
	for l.pos < len(l.input) && isLetter(l.input[l.pos]) {
		l.pos++
	}
	word := l.input[start:l.pos]
	switch strings.ToLower(word) {
	case "if":
		return Token{Type: TokenIf, Pos: start}, nil
	case "else":
		return Token{Type: TokenElse, Pos: start}, nil
	case "elseif":
		return Token{Type: TokenElseIf, Pos: start}, nil
	default:
		return Token{}, fmt.Errorf("expr: position %d: unknown identifier %q", start, word)
	}
}

func isDigit(c byte) bool { return c >= '0' && c <= '9' }

func isLetter(c byte) bool {
	return (c >= 'a' && c <= 'z') || (c >= 'A' && c <= 'Z') || c == '_'
}

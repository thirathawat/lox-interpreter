// Package syntax turns Lox source code into syntax trees.
package syntax

// Kind is the kind of a token.
type Kind int

// The kinds of tokens.
const (
	LeftParen Kind = iota
	RightParen
	LeftBrace
	RightBrace
	Comma
	Dot
	Minus
	Plus
	Semicolon
	Slash
	Star
	Bang
	BangEqual
	Equal
	EqualEqual
	Greater
	GreaterEqual
	Less
	LessEqual

	// The literals and names.

	Identifier
	String
	Number

	// The keywords.

	And
	Class
	Else
	False
	For
	Fun
	If
	Nil
	Or
	Print
	Return
	Super
	This
	True
	Var
	While

	// EOF marks the end of the source.
	EOF
)

var keywords = map[string]Kind{
	"and":    And,
	"class":  Class,
	"else":   Else,
	"false":  False,
	"for":    For,
	"fun":    Fun,
	"if":     If,
	"nil":    Nil,
	"or":     Or,
	"print":  Print,
	"return": Return,
	"super":  Super,
	"this":   This,
	"true":   True,
	"var":    Var,
	"while":  While,
}

// Token is a word, a literal or a symbol of the source.
type Token struct {
	Kind Kind
	// Lexeme is the text of the token in the source. It is empty for EOF.
	Lexeme string
	// Literal is the string value of a String, the float64 value of a Number, and nil for other kinds.
	Literal any
	// Line is the line on which the token ends, counted from 1.
	Line int
}

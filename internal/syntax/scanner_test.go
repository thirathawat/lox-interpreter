package syntax

import (
	"slices"
	"strings"
	"testing"
)

func TestScan(t *testing.T) {
	tests := []struct {
		name   string
		source string
		want   []Token
	}{
		{"empty source", "", []Token{{Kind: EOF, Line: 1}}},
		{
			"punctuation",
			"(){},.-+;*/",
			[]Token{
				{Kind: LeftParen, Lexeme: "(", Line: 1},
				{Kind: RightParen, Lexeme: ")", Line: 1},
				{Kind: LeftBrace, Lexeme: "{", Line: 1},
				{Kind: RightBrace, Lexeme: "}", Line: 1},
				{Kind: Comma, Lexeme: ",", Line: 1},
				{Kind: Dot, Lexeme: ".", Line: 1},
				{Kind: Minus, Lexeme: "-", Line: 1},
				{Kind: Plus, Lexeme: "+", Line: 1},
				{Kind: Semicolon, Lexeme: ";", Line: 1},
				{Kind: Star, Lexeme: "*", Line: 1},
				{Kind: Slash, Lexeme: "/", Line: 1},
				{Kind: EOF, Line: 1},
			},
		},
		{
			"operators that can end in an equal sign",
			"! != = == < <= > >=",
			[]Token{
				{Kind: Bang, Lexeme: "!", Line: 1},
				{Kind: BangEqual, Lexeme: "!=", Line: 1},
				{Kind: Equal, Lexeme: "=", Line: 1},
				{Kind: EqualEqual, Lexeme: "==", Line: 1},
				{Kind: Less, Lexeme: "<", Line: 1},
				{Kind: LessEqual, Lexeme: "<=", Line: 1},
				{Kind: Greater, Lexeme: ">", Line: 1},
				{Kind: GreaterEqual, Lexeme: ">=", Line: 1},
				{Kind: EOF, Line: 1},
			},
		},
		{
			"longest operator first",
			"===",
			[]Token{
				{Kind: EqualEqual, Lexeme: "==", Line: 1},
				{Kind: Equal, Lexeme: "=", Line: 1},
				{Kind: EOF, Line: 1},
			},
		},
		{
			"whitespace and comments",
			"\t+ // a + comment\r\n// another\n-\r\n// last",
			[]Token{
				{Kind: Plus, Lexeme: "+", Line: 1},
				{Kind: Minus, Lexeme: "-", Line: 3},
				{Kind: EOF, Line: 4},
			},
		},
		{
			"strings",
			`"" "a // b" "ผัดไทย"`,
			[]Token{
				{Kind: String, Lexeme: `""`, Literal: "", Line: 1},
				{Kind: String, Lexeme: `"a // b"`, Literal: "a // b", Line: 1},
				{Kind: String, Lexeme: `"ผัดไทย"`, Literal: "ผัดไทย", Line: 1},
				{Kind: EOF, Line: 1},
			},
		},
		{
			"string over several lines",
			"\"a\nb\"\n;",
			[]Token{
				{Kind: String, Lexeme: "\"a\nb\"", Literal: "a\nb", Line: 2},
				{Kind: Semicolon, Lexeme: ";", Line: 3},
				{Kind: EOF, Line: 3},
			},
		},
		{
			"numbers",
			"0 12.50 7. .5 9.5",
			[]Token{
				{Kind: Number, Lexeme: "0", Literal: 0.0, Line: 1},
				{Kind: Number, Lexeme: "12.50", Literal: 12.5, Line: 1},
				{Kind: Number, Lexeme: "7", Literal: 7.0, Line: 1},
				{Kind: Dot, Lexeme: ".", Line: 1},
				{Kind: Dot, Lexeme: ".", Line: 1},
				{Kind: Number, Lexeme: "5", Literal: 5.0, Line: 1},
				{Kind: Number, Lexeme: "9.5", Literal: 9.5, Line: 1},
				{Kind: EOF, Line: 1},
			},
		},
		{
			"identifiers",
			"_a1 classy Class 2b",
			[]Token{
				{Kind: Identifier, Lexeme: "_a1", Line: 1},
				{Kind: Identifier, Lexeme: "classy", Line: 1},
				{Kind: Identifier, Lexeme: "Class", Line: 1},
				{Kind: Number, Lexeme: "2", Literal: 2.0, Line: 1},
				{Kind: Identifier, Lexeme: "b", Line: 1},
				{Kind: EOF, Line: 1},
			},
		},
		{
			"keywords",
			"and class else false for fun if nil or print return super this true var while",
			[]Token{
				{Kind: And, Lexeme: "and", Line: 1},
				{Kind: Class, Lexeme: "class", Line: 1},
				{Kind: Else, Lexeme: "else", Line: 1},
				{Kind: False, Lexeme: "false", Line: 1},
				{Kind: For, Lexeme: "for", Line: 1},
				{Kind: Fun, Lexeme: "fun", Line: 1},
				{Kind: If, Lexeme: "if", Line: 1},
				{Kind: Nil, Lexeme: "nil", Line: 1},
				{Kind: Or, Lexeme: "or", Line: 1},
				{Kind: Print, Lexeme: "print", Line: 1},
				{Kind: Return, Lexeme: "return", Line: 1},
				{Kind: Super, Lexeme: "super", Line: 1},
				{Kind: This, Lexeme: "this", Line: 1},
				{Kind: True, Lexeme: "true", Line: 1},
				{Kind: Var, Lexeme: "var", Line: 1},
				{Kind: While, Lexeme: "while", Line: 1},
				{Kind: EOF, Line: 1},
			},
		},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			got, err := Scan(test.source)
			if err != nil {
				t.Errorf("Scan(%q) error = %v, want none", test.source, err)
			}
			if !slices.Equal(got, test.want) {
				t.Errorf("Scan(%q) = %+v, want %+v", test.source, got, test.want)
			}
		})
	}
}

func TestScanErrors(t *testing.T) {
	tests := []struct {
		name    string
		source  string
		wantErr string
		// wantKinds are the tokens around the error, which the parser still needs.
		wantKinds []Kind
	}{
		{
			"unexpected characters",
			"+ @\n# -",
			"[line 1] Error: Unexpected character.\n[line 2] Error: Unexpected character.",
			[]Kind{Plus, Minus, EOF},
		},
		{
			"character of several bytes",
			"ก +",
			"[line 1] Error: Unexpected character.",
			[]Kind{Plus, EOF},
		},
		{
			"unterminated string",
			"+ \"a\nb",
			"[line 2] Error: Unterminated string.",
			[]Kind{Plus, EOF},
		},
		{
			"number too large",
			"1" + strings.Repeat("0", 309) + " +",
			"[line 1] Error: Number too large.",
			[]Kind{Plus, EOF},
		},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			tokens, err := Scan(test.source)
			if err == nil || err.Error() != test.wantErr {
				t.Errorf("Scan(%q) error = %v, want %s", test.source, err, test.wantErr)
			}
			var kinds []Kind
			for _, token := range tokens {
				kinds = append(kinds, token.Kind)
			}
			if !slices.Equal(kinds, test.wantKinds) {
				t.Errorf("Scan(%q) kinds = %v, want %v", test.source, kinds, test.wantKinds)
			}
		})
	}
}

func TestIsUnfinished(t *testing.T) {
	tests := []struct {
		source string
		want   bool
	}{
		{"", false},
		{"print 1;", false},
		{"print 1", false},
		{"fun f() {", true},
		{"fun f() {}", false},
		{"f(1,", true},
		{"{ (", true},
		{"{ ()", true},
		{"} {", false},
		{"print \"{\"; // {", false},
		{"print \"a", false},
		{"{ @", true},
	}
	for _, test := range tests {
		if got := IsUnfinished(test.source); got != test.want {
			t.Errorf("IsUnfinished(%q) = %t, want %t", test.source, got, test.want)
		}
	}
}

package syntax

import (
	"fmt"
	"strings"
	"testing"
)

func TestParse(t *testing.T) {
	tests := []struct {
		name   string
		source string
		want   string
	}{
		{"empty program", "", ""},
		{"literals", `nil; true; false; 1.5; "a";`, `nil; true; false; 1.5; "a";`},
		{"factors before terms", "1 + 2 * 3 - 4 / 5;", "(- (+ 1 (* 2 3)) (/ 4 5));"},
		{"operators group from the left", "1 - 2 - 3; 8 / 4 / 2;", "(- (- 1 2) 3); (/ (/ 8 4) 2);"},
		{"terms before comparisons", "1 < 2 + 3; 1 >= 2 - 3;", "(< 1 (+ 2 3)); (>= 1 (- 2 3));"},
		{"comparisons before equality", "1 <= 2 == 3 > 4; 1 != 2 < 3;", "(== (<= 1 2) (> 3 4)); (!= 1 (< 2 3));"},
		{"equality before and, and before or", "a or b and c == d;", "(or a (and b (== c d)));"},
		{"unary before factors", "-1 * !!a;", "(* (- 1) (! (! a)));"},
		{"parentheses", "(1 + 2) * 3;", "(* (group (+ 1 2)) 3);"},
		{"assignment groups from the right", "a = b = c or d;", "(= a (= b (or c d)));"},
		{"calls and properties", "a.b(1, c)().d;", "(. (call (call (. a b) 1 c)) d);"},
		{"property assignment", "a.b.c = 1;", "(= (. (. a b) c) 1);"},
		{"this and super", "this.a; super.b();", "(. this a); (call (super b));"},
		{"print", "print a;", "print a;"},
		{"variables", "var a; var b = 1;", "var a; var b = 1;"},
		{"block", "{ a; { } b; }", "{ a; { } b; }"},
		{"if", "if (a) b;", "if a b;"},
		{"else belongs to the closest if", "if (a) if (b) c; else d;", "if a if b c; else d;"},
		{"while", "while (a) b;", "while a b;"},
		{"for", "for (var i = 0; i < 2; i = i + 1) a;", "{ var i = 0; while (< i 2) increment (= i (+ i 1)) a; }"},
		{"for with an expression first", "for (a; b; c) d;", "{ a; while b increment c d; }"},
		{"for without clauses", "for (;;) a;", "while true a;"},
		{"function", "fun f() {} fun g(a, b) { return a; return; }", "fun f() { } fun g(a b) { return a; return; }"},
		{"class", "class A {} class B < A { init(a) {} b() {} }", "class A { } class B < A { init(a) { } b() { } }"},
		{"255 arguments", "f(" + strings.Repeat("1,", 254) + "1);", "(call f" + strings.Repeat(" 1", 255) + ");"},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			program, err := Parse(test.source)
			if err != nil {
				t.Fatalf("Parse(%q) error = %v, want none", test.source, err)
			}
			if got := joinStmts(program); got != test.want {
				t.Errorf("Parse(%q) = %s, want %s", test.source, got, test.want)
			}
		})
	}
}

func TestParseErrors(t *testing.T) {
	tests := []struct {
		name   string
		source string
		want   []string
	}{
		{"no expression", "print;", []string{"[line 1] Error at ';': Expect expression."}},
		{"no right operand", "1 +;", []string{"[line 1] Error at ';': Expect expression."}},
		{"unclosed parenthesis", "(1;", []string{"[line 1] Error at ';': Expect ')' after expression."}},
		{"unclosed arguments", "f(1;", []string{"[line 1] Error at ';': Expect ')' after arguments."}},
		{"no property name", "a.1;", []string{"[line 1] Error at '1': Expect property name after '.'."}},
		{"super alone", "super;", []string{"[line 1] Error at ';': Expect '.' after 'super'."}},
		{"super without a name", "super.;", []string{"[line 1] Error at ';': Expect superclass method name."}},
		{"no semicolon after an expression", "a", []string{"[line 1] Error at end: Expect ';' after expression."}},
		{"no semicolon after a value", "print a\nb;", []string{"[line 2] Error at 'b': Expect ';' after value."}},
		{"no semicolon after return", "return a", []string{"[line 1] Error at end: Expect ';' after return value."}},
		{"no variable name", "var 1;", []string{"[line 1] Error at '1': Expect variable name."}},
		{
			"no semicolon after a variable", "var a = 1",
			[]string{"[line 1] Error at end: Expect ';' after variable declaration."},
		},
		{"unclosed block", "{ a;", []string{"[line 1] Error at end: Expect '}' after block."}},
		{"unclosed blocks", "{{{ a;", []string{"[line 1] Error at end: Expect '}' after block."}},
		{"if without a condition", "if a;", []string{"[line 1] Error at 'a': Expect '(' after 'if'."}},
		{"if with an unclosed condition", "if (a b;", []string{"[line 1] Error at 'b': Expect ')' after if condition."}},
		{"while without a condition", "while a;", []string{"[line 1] Error at 'a': Expect '(' after 'while'."}},
		{"while with an unclosed condition", "while (a b;", []string{"[line 1] Error at 'b': Expect ')' after condition."}},
		{"for without clauses", "for a;", []string{"[line 1] Error at 'a': Expect '(' after 'for'."}},
		{"for with one clause", "for (;a) b;", []string{"[line 1] Error at ')': Expect ';' after loop condition."}},
		{"for with unclosed clauses", "for (;;a b;", []string{"[line 1] Error at 'b': Expect ')' after for clauses."}},
		{"no function name", "fun (a) {}", []string{"[line 1] Error at '(': Expect function name."}},
		{"no parameters", "fun f {}", []string{"[line 1] Error at '{': Expect '(' after function name."}},
		{"no parameter name", "fun f(a,) {}", []string{"[line 1] Error at ')': Expect parameter name."}},
		{"unclosed parameters", "fun f(a b) {}", []string{"[line 1] Error at 'b': Expect ')' after parameters."}},
		{"no function body", "fun f() a;", []string{"[line 1] Error at 'a': Expect '{' before function body."}},
		{"no class name", "class {}", []string{"[line 1] Error at '{': Expect class name."}},
		{"no superclass name", "class A < {}", []string{"[line 1] Error at '{': Expect superclass name."}},
		{"no class body", "class A;", []string{"[line 1] Error at ';': Expect '{' before class body."}},
		{"no method name", "class A { 1 }", []string{"[line 1] Error at '1': Expect method name."}},
		{"unclosed class", "class A { a() {}", []string{"[line 1] Error at end: Expect '}' after class body."}},
		{
			"invalid assignment targets", "1 = a;\n(a) = b;\na + b = c;",
			[]string{
				"[line 1] Error at '=': Invalid assignment target.",
				"[line 2] Error at '=': Invalid assignment target.",
				"[line 3] Error at '=': Invalid assignment target.",
			},
		},
		{
			"invalid assignment target and another mistake", "1 = a b;",
			[]string{
				"[line 1] Error at '=': Invalid assignment target.",
				"[line 1] Error at 'b': Expect ';' after expression.",
			},
		},
		{
			"invalid assignment targets in one statement", "1 =\n2 = 3;",
			[]string{
				"[line 2] Error at '=': Invalid assignment target.",
				"[line 1] Error at '=': Invalid assignment target.",
			},
		},
		{
			"257 arguments", "f(" + strings.Repeat("1,", 255) + "a, b);",
			[]string{
				"[line 1] Error at 'a': Can't have more than 255 arguments.",
				"[line 1] Error at 'b': Can't have more than 255 arguments.",
			},
		},
		{
			"257 parameters", "fun f(" + strings.Repeat("p,", 255) + "a, b) {}",
			[]string{
				"[line 1] Error at 'a': Can't have more than 255 parameters.",
				"[line 1] Error at 'b': Can't have more than 255 parameters.",
			},
		},
		{
			// b is at offset 10,000, where both limits apply.
			"256th argument in a statement that is too long",
			"f(" + strings.Repeat("1,", 254) + strings.Repeat("-", 9_488) + "1, b, c);",
			[]string{"[line 1] Error at 'b': Can't have more than 255 arguments."},
		},
		{
			"every statement with a mistake", "print;\nprint 1;\n{ var; }\nvar 1 var 2;",
			[]string{
				"[line 1] Error at ';': Expect expression.",
				"[line 3] Error at ';': Expect variable name.",
				"[line 4] Error at '1': Expect variable name.",
				"[line 4] Error at '2': Expect variable name.",
			},
		},
		{
			"mistakes in the tokens too", "print;\n@",
			[]string{"[line 2] Error: Unexpected character.", "[line 1] Error at ';': Expect expression."},
		},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			want := strings.Join(test.want, "\n")
			if _, err := Parse(test.source); err == nil || err.Error() != want {
				t.Errorf("Parse(%q) error = %v, want %s", test.source, err, want)
			}
		})
	}
}

// TestParseLimits checks source that would otherwise make a tree too high for the Go stack.
func TestParseLimits(t *testing.T) {
	const (
		tooLong   = "Statement too long."
		tooNested = "Too many nested statements."
	)
	// repeat returns a function that puts count copies of before and after around middle.
	repeat := func(before, middle, after, end string) func(count int) string {
		return func(count int) string {
			return strings.Repeat(before, count) + middle + strings.Repeat(after, count) + end
		}
	}
	tests := []struct {
		name   string
		source func(count int) string
		// maxCount is the largest count that is within the limits.
		maxCount int
		wantErr  string
	}{
		{"parentheses", repeat("(", "1", ")", ";"), 4_999, tooLong},
		{"unary operators", repeat("!", "1", "", ";"), 9_998, tooLong},
		{"binary operators", repeat("1+", "1", "", ";"), 4_999, tooLong},
		{"logical operators", repeat("a or ", "a", "", ";"), 4_999, tooLong},
		{"assignments", repeat("a=", "1", "", ";"), 4_999, tooLong},
		{"calls", repeat("", "f", "()", ";"), 4_999, tooLong},
		{"properties", repeat("", "a", ".b", ";"), 4_999, tooLong},
		{"blocks", repeat("{", "1;", "}", ""), 999, tooNested},
		{"conditions", repeat("if (a) ", "1;", "", ""), 999, tooNested},
		{"else branches", repeat("if (a) 1; else ", "1;", "", ""), 999, tooNested},
		{"loops", repeat("while (a) for (;;) ", "1;", "", ""), 499, tooNested},
		{"functions", repeat("fun f() {", "1;", "}", ""), 999, tooNested},
		{"classes", repeat("class A { a() {", "1;", "}}", ""), 999, tooNested},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			if _, err := Parse(test.source(test.maxCount)); err != nil {
				t.Errorf("Parse(source(%d)) error = %.200v, want none", test.maxCount, err)
			}
			for _, count := range []int{test.maxCount + 1, 20_000} {
				_, err := Parse(test.source(count))
				if err == nil || !strings.HasSuffix(err.Error(), ": "+test.wantErr) || strings.Contains(err.Error(), "\n") {
					t.Errorf("Parse(source(%d)) error = %.200v, want one error: %s", count, err, test.wantErr)
				}
			}
		})
	}
}

func joinStmts(statements []Stmt) string {
	var texts []string
	for _, statement := range statements {
		texts = append(texts, formatStmt(statement))
	}
	return strings.Join(texts, " ")
}

func formatStmt(statement Stmt) string {
	switch s := statement.(type) {
	case *ExprStmt:
		return formatExpr(s.Expression) + ";"
	case *PrintStmt:
		return "print " + formatExpr(s.Value) + ";"
	case *VarStmt:
		if s.Initializer == nil {
			return "var " + s.Name.Lexeme + ";"
		}
		return "var " + s.Name.Lexeme + " = " + formatExpr(s.Initializer) + ";"
	case *BlockStmt:
		return formatBlock(s.Statements)
	case *IfStmt:
		text := "if " + formatExpr(s.Condition) + " " + formatStmt(s.Then)
		if s.Else != nil {
			text += " else " + formatStmt(s.Else)
		}
		return text
	case *WhileStmt:
		text := "while " + formatExpr(s.Condition)
		if s.Increment != nil {
			text += " increment " + formatExpr(s.Increment)
		}
		return text + " " + formatStmt(s.Body)
	case *FunctionStmt:
		return "fun " + formatFunction(s)
	case *ReturnStmt:
		if s.Value == nil {
			return "return;"
		}
		return "return " + formatExpr(s.Value) + ";"
	case *ClassStmt:
		text := "class " + s.Name.Lexeme
		if s.Superclass != nil {
			text += " < " + s.Superclass.Name.Lexeme
		}
		text += " { "
		for _, method := range s.Methods {
			text += formatFunction(method) + " "
		}
		return text + "}"
	default:
		return fmt.Sprintf("unexpected %T", s)
	}
}

func formatFunction(f *FunctionStmt) string {
	var parameters []string
	for _, parameter := range f.Parameters {
		parameters = append(parameters, parameter.Lexeme)
	}
	return f.Name.Lexeme + "(" + strings.Join(parameters, " ") + ") " + formatBlock(f.Body)
}

func formatBlock(statements []Stmt) string {
	if len(statements) == 0 {
		return "{ }"
	}
	return "{ " + joinStmts(statements) + " }"
}

func formatExpr(expression Expr) string {
	switch e := expression.(type) {
	case *LiteralExpr:
		if e.Value == nil {
			return "nil"
		}
		return fmt.Sprintf("%#v", e.Value)
	case *GroupingExpr:
		return formatList("group", e.Inner)
	case *UnaryExpr:
		return formatList(e.Operator.Lexeme, e.Operand)
	case *BinaryExpr:
		return formatList(e.Operator.Lexeme, e.Left, e.Right)
	case *LogicalExpr:
		return formatList(e.Operator.Lexeme, e.Left, e.Right)
	case *VariableExpr:
		return e.Name.Lexeme
	case *AssignExpr:
		return formatList("= "+e.Name.Lexeme, e.Value)
	case *CallExpr:
		return formatList("call", append([]Expr{e.Callee}, e.Arguments...)...)
	case *GetExpr:
		return "(. " + formatExpr(e.Object) + " " + e.Name.Lexeme + ")"
	case *SetExpr:
		return "(= (. " + formatExpr(e.Object) + " " + e.Name.Lexeme + ") " + formatExpr(e.Value) + ")"
	case *ThisExpr:
		return "this"
	case *SuperExpr:
		return "(super " + e.Method.Lexeme + ")"
	default:
		return fmt.Sprintf("unexpected %T", e)
	}
}

func formatList(name string, operands ...Expr) string {
	text := "(" + name
	for _, operand := range operands {
		text += " " + formatExpr(operand)
	}
	return text + ")"
}

package resolver

import (
	"strings"
	"testing"

	"github.com/thirathawat/lox-interpreter/internal/syntax"
)

// resolveErrors returns the text of the error for the program in source, or "" if there is none.
func resolveErrors(t *testing.T, source string) string {
	t.Helper()
	program, err := syntax.Parse(source)
	if err != nil {
		t.Fatal(err)
	}
	if err := Resolve(program); err != nil {
		return err.Error()
	}
	return ""
}

func TestResolveDeclarations(t *testing.T) {
	const message = ": Already a variable with this name in this scope."
	tests := []struct {
		name   string
		source string
		want   []string
	}{
		{"global variables", "var a; var a; fun a() {}", nil},
		{"inner block", "{ var a; { var a; } }", nil},
		{"later block", "{ var a; } { var a; }", nil},
		{"body of a loop", "for (var i;;) { var i; }", nil},
		{"same block", "{ var a;\nvar a; }", []string{"[line 2] Error at 'a'" + message}},
		{
			"same block, with the variable in its own initializer", "{ var a = 1;\nvar a =\na; }",
			[]string{
				"[line 2] Error at 'a'" + message,
				"[line 3] Error at 'a': Can't read local variable in its own initializer.",
			},
		},
		{
			"function in the same block", "{ var a;\nfun a() {} }",
			[]string{"[line 2] Error at 'a'" + message},
		},
		{"parameters", "fun f(a,\na) {}", []string{"[line 2] Error at 'a'" + message}},
		{"parameter and variable", "fun f(a) {\nvar a; }", []string{"[line 2] Error at 'a'" + message}},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			got := resolveErrors(t, test.source)
			if want := strings.Join(test.want, "\n"); got != want {
				t.Errorf("Resolve(%q) error = %q, want %q", test.source, got, want)
			}
		})
	}
}

// TestResolveInitializers also checks that the resolver visits every part of every kind of expression.
func TestResolveInitializers(t *testing.T) {
	const message = "[line 1] Error at 'a': Can't read local variable in its own initializer."
	for _, initializer := range []string{
		"a", "(a)", "-a", "a + 1", "1 + a", "a and 1", "1 or a", "b = a", "a()", "b(1, a)",
	} {
		source := "{ var a; { var a = " + initializer + "; } }"
		if got := resolveErrors(t, source); got != message {
			t.Errorf("Resolve(%q) error = %q, want %q", source, got, message)
		}
	}
	for _, source := range []string{"var a = a;", "{ var a; { var b = a; } }", "{ var a = 1; var b = a; }", "{ var a = a = 1; }"} {
		if got := resolveErrors(t, source); got != "" {
			t.Errorf("Resolve(%q) error = %q, want none", source, got)
		}
	}
}

func TestResolveReturns(t *testing.T) {
	const message = "[line 1] Error at 'return': Can't return from top-level code."
	tests := []struct {
		source string
		want   string
	}{
		{"return;", message},
		{"{ return 1; }", message},
		{"fun f() {} return;", message},
		{"fun f() { return; } fun g() { while (true) { return 1; } }", ""},
	}
	for _, test := range tests {
		if got := resolveErrors(t, test.source); got != test.want {
			t.Errorf("Resolve(%q) error = %q, want %q", test.source, got, test.want)
		}
	}
}

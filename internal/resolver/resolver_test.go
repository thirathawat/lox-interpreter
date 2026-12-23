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
		{"global variables", "var a; var a; fun a() {} class a {}", nil},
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
			"function and class in the same block", "{ var a;\nfun a() {}\nclass a {} }",
			[]string{"[line 2] Error at 'a'" + message, "[line 3] Error at 'a'" + message},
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
		"a", "(a)", "-a", "a + 1", "1 + a", "a and 1", "1 or a", "b = a", "a()", "b(1, a)", "a.b", "a.b = 1", "b.c = a",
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

// TestResolveClassKeywords also checks that the resolver visits every part of every kind of statement.
func TestResolveClassKeywords(t *testing.T) {
	const (
		outsideThis  = "[line 1] Error at 'this': Can't use 'this' outside of a class."
		outsideSuper = "[line 1] Error at 'super': Can't use 'super' outside of a class."
		baseSuper    = "[line 1] Error at 'super': Can't use 'super' in a class with no superclass."
	)
	for _, source := range []string{
		"this;", "print this;", "var a = this;", "{ this; }", "if (this) 1;", "if (1) this;", "if (1) 1; else this;",
		"while (this) 1;", "while (1) this;", "for (this;;) 1;", "for (;this;) 1;", "for (;;this) 1;", "for (;;) this;",
		"fun f() { this; }", "fun f() { return this; }", "class A {} this;", "class A { f() {} } fun f() { this; }",
	} {
		if got := resolveErrors(t, source); got != outsideThis {
			t.Errorf("Resolve(%q) error = %q, want %q", source, got, outsideThis)
		}
	}

	tests := []struct {
		source string
		want   string
	}{
		{"super.a;", outsideSuper},
		{"class A < B { f() { super.f; } } super.a;", outsideSuper},
		{"class A { f() { super.f; } }", baseSuper},
		{"class A < B { f() { class C { g() { super.g; } } } }", baseSuper},
		{"class A < B { f() { class C {} super.f; fun g() { super.g; this; } } }", ""},
	}
	for _, test := range tests {
		if got := resolveErrors(t, test.source); got != test.want {
			t.Errorf("Resolve(%q) error = %q, want %q", test.source, got, test.want)
		}
	}
}

func TestResolveReturns(t *testing.T) {
	const (
		topLevel    = "[line 1] Error at 'return': Can't return from top-level code."
		initializer = "[line 1] Error at 'return': Can't return a value from an initializer."
	)
	tests := []struct {
		source string
		want   string
	}{
		{"return;", topLevel},
		{"{ return 1; }", topLevel},
		{"fun f() {} return;", topLevel},
		{"class A { init() { return 1; } }", initializer},
		{"class A { init() { fun f() { return 1; } return; } f() { return 1; } } fun init() { return 1; }", ""},
	}
	for _, test := range tests {
		if got := resolveErrors(t, test.source); got != test.want {
			t.Errorf("Resolve(%q) error = %q, want %q", test.source, got, test.want)
		}
	}
}

func TestResolveInheritance(t *testing.T) {
	const message = "[line 1] Error at 'A': A class can't inherit from itself."
	tests := []struct {
		source string
		want   string
	}{
		{"class A < A {}", message},
		{"{ class A < A {} }", message},
		{"class A < B {}", ""},
	}
	for _, test := range tests {
		if got := resolveErrors(t, test.source); got != test.want {
			t.Errorf("Resolve(%q) error = %q, want %q", test.source, got, test.want)
		}
	}
}

func TestResolveErrorOrder(t *testing.T) {
	want := strings.Join([]string{
		"[line 1] Error at 'this': Can't use 'this' outside of a class.",
		"[line 2] Error at 'this': Can't use 'this' outside of a class.",
	}, "\n")
	for _, source := range []string{"this.a =\nthis;", "for (;; this)\nthis;"} {
		if got := resolveErrors(t, source); got != want {
			t.Errorf("Resolve(%q) error = %q, want %q", source, got, want)
		}
	}
}

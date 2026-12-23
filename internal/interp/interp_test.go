package interp

import (
	"errors"
	"strings"
	"testing"

	"github.com/thirathawat/lox-interpreter/internal/resolver"
	"github.com/thirathawat/lox-interpreter/internal/syntax"
)

// The test suite in testdata, which the main package runs, covers what the original Lox interpreters do. These
// tests cover what it leaves out.

func parseProgram(t *testing.T, source string) []syntax.Stmt {
	t.Helper()
	program, err := syntax.Parse(source)
	if err != nil {
		t.Fatal(err)
	}
	if err := resolver.Resolve(program); err != nil {
		t.Fatal(err)
	}
	return program
}

func TestRun(t *testing.T) {
	tests := []struct {
		name   string
		source string
		want   string
	}{
		{"whole numbers without an exponent", "print 100000000000000000000000;", "100000000000000000000000\n"},
		{"fractions with the fewest digits", "print 0.1 + 0.2; print 0.0000001;", "0.30000000000000004\n0.0000001\n"},
		{"division by zero", "print 1 / 0; print -1 / 0; print 0 / 0;", "Infinity\n-Infinity\nNaN\n"},
		{"operands from left to right", "var a = 1; print a + (a = 5) * a;", "26\n"},
		{"loop with an increment", "for (var i = 0; i < 3; i = i + 1) print i;", "0\n1\n2\n"},
		{"new variables in each iteration", "for (var i = 0; i < 2; i = i + 1) { var a; print a; a = i; }", "nil\nnil\n"},
		{
			"local variable in each part of an if",
			"{ var a = 1; if (a == 1) print a; if (a == 2) print 0; else print a; }",
			"1\n1\n",
		},
		{"assignment in the initializer of the same variable", "{ var a = (a = 1) + 1; print a; }", "2\n"},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			program := parseProgram(t, test.source)
			var output strings.Builder
			if err := New(&output).Run(program); err != nil {
				t.Errorf("Run() error = %v, want none", err)
			}
			if output.String() != test.want {
				t.Errorf("Run() output = %q, want %q", output.String(), test.want)
			}
		})
	}
}

func TestRunError(t *testing.T) {
	tests := []struct {
		name       string
		source     string
		wantOutput string
		wantErr    RuntimeError
	}{
		{"statements before the mistake", "print 1;\nprint a;\nprint 2;", "1\n", RuntimeError{2, "Undefined variable 'a'."}},
		{"left operand first", "a + b;", "", RuntimeError{1, "Undefined variable 'a'."}},
		{"mistake in a condition", "while (a) {}", "", RuntimeError{1, "Undefined variable 'a'."}},
		{"mistake in an increment", "for (;;\na) {}", "", RuntimeError{2, "Undefined variable 'a'."}},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			program := parseProgram(t, test.source)
			var output strings.Builder
			err := New(&output).Run(program)
			var runtimeErr *RuntimeError
			if !errors.As(err, &runtimeErr) || *runtimeErr != test.wantErr {
				t.Errorf("Run() error = %v, want %v", err, &test.wantErr)
			}
			if output.String() != test.wantOutput {
				t.Errorf("Run() output = %q, want %q", output.String(), test.wantOutput)
			}
		})
	}
}

func TestRunSharesGlobals(t *testing.T) {
	var output strings.Builder
	in := New(&output)
	if err := in.Run(parseProgram(t, "var a = 1; b;")); err == nil {
		t.Fatal("Run() error = nil, want an error in the first program")
	}
	if err := in.Run(parseProgram(t, "a = a + 1; print a;")); err != nil {
		t.Errorf("Run() error = %v, want none after an error in an earlier program", err)
	}
	if got, want := output.String(), "2\n"; got != want {
		t.Errorf("Run() output = %q, want %q", got, want)
	}
}

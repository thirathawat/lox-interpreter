package main

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

type result struct {
	stdout string
	// message and status describe the error, if any.
	message string
	status  int
}

func runCommand(args ...string) result {
	var stdout strings.Builder
	err := run(args, &stdout)
	if err == nil {
		return result{stdout: stdout.String()}
	}
	message, status := describe(err)
	return result{stdout: stdout.String(), message: message, status: status}
}

func writeProgram(t *testing.T, source string) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "program.lox")
	if err := os.WriteFile(path, []byte(source), 0o600); err != nil {
		t.Fatal(err)
	}
	return path
}

func TestRunFile(t *testing.T) {
	tests := []struct {
		name   string
		source string
		want   result
	}{
		{"program", "print 1;\nprint 2;", result{stdout: "1\n2\n"}},
		{
			"mistakes in the source", "print 1;\nprint;\nvar;",
			result{
				message: "[line 2] Error at ';': Expect expression.\n[line 3] Error at ';': Expect variable name.",
				status:  65,
			},
		},
		{
			"mistakes in the scopes", "print 1;\n{ var a = a; }",
			result{message: "[line 2] Error at 'a': Can't read local variable in its own initializer.", status: 65},
		},
		{
			"mistake at run time", "print 1;\nprint -nil;\nprint 2;",
			result{stdout: "1\n", message: "Operand must be a number.\n[line 2]", status: 70},
		},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			if got := runCommand(writeProgram(t, test.source)); got != test.want {
				t.Errorf("run() = %+v, want %+v", got, test.want)
			}
		})
	}
}

func TestRunHelp(t *testing.T) {
	if got, want := runCommand("-h"), (result{stdout: usage}); got != want {
		t.Errorf("run(\"-h\") = %+v, want %+v", got, want)
	}
}

func TestRunInvalidArguments(t *testing.T) {
	want := result{
		message: "lox-interpreter: invalid arguments; run \"lox-interpreter -h\" for usage",
		status:  64,
	}
	for _, args := range [][]string{{"-x"}, {"a.lox", "b.lox"}, {"-h", "a.lox"}} {
		if got := runCommand(args...); got != want {
			t.Errorf("run(%q) = %+v, want %+v", args, got, want)
		}
	}
}

func TestRunMissingFile(t *testing.T) {
	path := filepath.Join(t.TempDir(), "missing.lox")
	got := runCommand(path)
	if got.status != 74 || got.stdout != "" || !strings.HasPrefix(got.message, "lox-interpreter: open "+path) {
		t.Errorf("run(%q) = %+v, want status 74 and an error that names the file", path, got)
	}
}

type brokenWriter struct{}

func (brokenWriter) Write([]byte) (int, error) {
	return 0, errors.New("disk full")
}

func TestRunBrokenOutput(t *testing.T) {
	tests := []struct {
		name string
		arg  string
		want string
	}{
		{"program", writeProgram(t, "print 1; print 2;"), "lox-interpreter: print: disk full"},
		{"help", "-h", "lox-interpreter: disk full"},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			err := run([]string{test.arg}, brokenWriter{})
			if err == nil {
				t.Fatal("run() error = nil, want an error")
			}
			if message, status := describe(err); message != test.want || status != 74 {
				t.Errorf("run() error = %q with status %d, want %q with status 74", message, status, test.want)
			}
		})
	}
}

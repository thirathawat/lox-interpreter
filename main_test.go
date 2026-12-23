package main

import (
	"errors"
	"io"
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

func runCommand(t *testing.T, stdin string, args ...string) result {
	t.Helper()
	input, err := os.Open(writeProgram(t, stdin))
	if err != nil {
		t.Fatal(err)
	}
	defer closeFile(t, input)

	var stdout strings.Builder
	err = run(args, input, &stdout, io.Discard)
	if err == nil {
		return result{stdout: stdout.String()}
	}
	message, status := describe(err)
	return result{stdout: stdout.String(), message: message, status: status}
}

func closeFile(t *testing.T, file *os.File) {
	t.Helper()
	if err := file.Close(); err != nil {
		t.Error(err)
	}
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
			if got := runCommand(t, "", writeProgram(t, test.source)); got != test.want {
				t.Errorf("run() = %+v, want %+v", got, test.want)
			}
		})
	}
}

func TestRunStandardInput(t *testing.T) {
	tests := []struct {
		name   string
		source string
		want   result
	}{
		{"program", "print 1;\nprint 2;", result{stdout: "1\n2\n"}},
		{"no program", "", result{}},
		{"mistake", "print 1;\nprint;", result{message: "[line 2] Error at ';': Expect expression.", status: 65}},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			if got := runCommand(t, test.source); got != test.want {
				t.Errorf("run() with input %q = %+v, want %+v", test.source, got, test.want)
			}
		})
	}
}

func TestRunNullDevice(t *testing.T) {
	input, err := os.Open(os.DevNull)
	if err != nil {
		t.Fatal(err)
	}
	defer closeFile(t, input)

	var stdout, stderr strings.Builder
	if err := run(nil, input, &stdout, &stderr); err != nil {
		t.Errorf("run() error = %v, want none", err)
	}
	if stdout.String() != "" || stderr.String() != "" {
		t.Errorf("run() printed %q and %q, want nothing", stdout.String(), stderr.String())
	}
}

func TestRunUnreadableInput(t *testing.T) {
	directory, err := os.Open(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	defer closeFile(t, directory)

	err = run(nil, directory, io.Discard, io.Discard)
	if err == nil {
		t.Fatal("run() with a directory as input: error = nil, want an error")
	}
	if message, status := describe(err); status != 74 {
		t.Errorf("run() with a directory as input: error = %q with status %d, want status 74", message, status)
	}
}

func TestIsTerminal(t *testing.T) {
	// Opening this device creates a pseudo-terminal.
	terminal, err := os.Open("/dev/ptmx")
	if err != nil {
		t.Skip(err)
	}
	defer closeFile(t, terminal)

	if !isTerminal(terminal) {
		t.Error("isTerminal() = false for a pseudo-terminal, want true")
	}
}

func TestRunPrompt(t *testing.T) {
	var stdout, stderr strings.Builder
	input := "var a = 1;\nprint;\nprint -nil;\nprint a;\n"
	if err := runPrompt(strings.NewReader(input), &stdout, &stderr); err != nil {
		t.Errorf("runPrompt() error = %v, want none", err)
	}
	if want := "1\n"; stdout.String() != want {
		t.Errorf("runPrompt() output = %q, want %q", stdout.String(), want)
	}
	want := "> > [line 1] Error at ';': Expect expression.\n> Operand must be a number.\n[line 1]\n> > \n"
	if stderr.String() != want {
		t.Errorf("runPrompt() prompts and errors = %q, want %q", stderr.String(), want)
	}
}

func TestRunPromptBrokenOutput(t *testing.T) {
	var stderr strings.Builder
	err := runPrompt(strings.NewReader("print 1;\nprint 2;\n"), brokenWriter{}, &stderr)
	if err == nil {
		t.Fatal("runPrompt() error = nil, want an error")
	}
	if message, status := describe(err); message != "lox-interpreter: print: disk full" || status != 74 {
		t.Errorf("runPrompt() error = %q with status %d, want the print error with status 74", message, status)
	}
	if want := "> "; stderr.String() != want {
		t.Errorf("runPrompt() prompts = %q, want %q", stderr.String(), want)
	}
}

func TestRunHelp(t *testing.T) {
	if got, want := runCommand(t, "", "-h"), (result{stdout: usage}); got != want {
		t.Errorf("run(\"-h\") = %+v, want %+v", got, want)
	}
}

func TestRunInvalidArguments(t *testing.T) {
	want := result{
		message: "lox-interpreter: invalid arguments; run \"lox-interpreter -h\" for usage",
		status:  64,
	}
	for _, args := range [][]string{{"-x"}, {"a.lox", "b.lox"}, {"-h", "a.lox"}} {
		if got := runCommand(t, "", args...); got != want {
			t.Errorf("run(%q) = %+v, want %+v", args, got, want)
		}
	}
}

func TestRunMissingFile(t *testing.T) {
	path := filepath.Join(t.TempDir(), "missing.lox")
	got := runCommand(t, "", path)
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
			err := run([]string{test.arg}, nil, brokenWriter{}, io.Discard)
			if err == nil {
				t.Fatal("run() error = nil, want an error")
			}
			if message, status := describe(err); message != test.want || status != 74 {
				t.Errorf("run() error = %q with status %d, want %q with status 74", message, status, test.want)
			}
		})
	}
}

package prompt

import (
	"errors"
	"io"
	"slices"
	"strings"
	"testing"
	"testing/iotest"
)

func TestRun(t *testing.T) {
	tests := []struct {
		name       string
		input      string
		want       []string
		wantOutput string
	}{
		{"no input", "", []string{""}, "> \n"},
		{"program on each line", "a;\nb;\n", []string{"a;", "b;", ""}, "> > > \n"},
		{"last line without an end", "a;", []string{"a;"}, "> \n"},
		{"program over several lines", "f(\n1) {\n\n}\nb;\n", []string{"f(\n1) {\n\n}", "b;", ""}, "> ... ... ... > > \n"},
		{"end of the input inside a block", "{\n", []string{"{"}, "> ... \n"},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			var output strings.Builder
			var got []string
			err := Run(strings.NewReader(test.input), &output, func(source string) error {
				got = append(got, source)
				return nil
			})
			if err != nil {
				t.Errorf("Run(%q) error = %v, want none", test.input, err)
			}
			if !slices.Equal(got, test.want) {
				t.Errorf("Run(%q) programs = %q, want %q", test.input, got, test.want)
			}
			if output.String() != test.wantOutput {
				t.Errorf("Run(%q) output = %q, want %q", test.input, output.String(), test.wantOutput)
			}
		})
	}
}

func TestRunBrokenInput(t *testing.T) {
	want := errors.New("broken input")
	err := Run(iotest.ErrReader(want), io.Discard, func(source string) error {
		t.Errorf("execute(%q), want no program", source)
		return nil
	})
	if !errors.Is(err, want) {
		t.Errorf("Run() error = %v, want %v", err, want)
	}
}

func TestRunExecuteError(t *testing.T) {
	want := errors.New("broken output")
	var got []string
	err := Run(strings.NewReader("a;\nb;\n"), io.Discard, func(source string) error {
		got = append(got, source)
		return want
	})
	if !errors.Is(err, want) {
		t.Errorf("Run() error = %v, want %v", err, want)
	}
	if !slices.Equal(got, []string{"a;"}) {
		t.Errorf("Run() programs = %q, want only the first", got)
	}
}

func TestRunEndOfInput(t *testing.T) {
	var output strings.Builder
	err := Run(strings.NewReader("a;"), &output, func(source string) error {
		_, err := io.WriteString(&output, "result of "+source+"\n")
		return err
	})
	if err != nil {
		t.Errorf("Run() error = %v, want none", err)
	}
	if got, want := output.String(), "> \nresult of a;\n"; got != want {
		t.Errorf("Run() output = %q, want %q", got, want)
	}
}

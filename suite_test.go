package main

import (
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"
)

// suiteDir holds the tests of the original Lox interpreters. Its README says where they come from.
const suiteDir = "testdata/craftinginterpreters"

// The comments with which a program in the suite says what it does.
var (
	outputComment       = regexp.MustCompile(`// expect: ?(.*)`)
	runtimeErrorComment = regexp.MustCompile(`// expect runtime error: (.+)`)
	// A comment for a source error can name another line. It can also apply to only one of the original
	// interpreters: the one in Java, which this project follows, or the one in C.
	sourceErrorComment = regexp.MustCompile(`// (?:\[(java |c )?line (\d+)\] )?(Error.*)`)
)

func TestSuite(t *testing.T) {
	var paths []string
	err := filepath.WalkDir(suiteDir, func(path string, _ fs.DirEntry, err error) error {
		if filepath.Ext(path) == ".lox" {
			paths = append(paths, path)
		}
		return err
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(paths) == 0 {
		t.Fatalf("no programs in %s", suiteDir)
	}
	for _, path := range paths {
		t.Run(path, func(t *testing.T) {
			source, err := os.ReadFile(path)
			if err != nil {
				t.Fatal(err)
			}
			want := expectedResult(string(source))
			got := runCommand(t, "", path)
			if want.status == sourceErrorStatus {
				// The comments don't say in which order the errors come.
				got.message = sortLines(got.message)
				want.message = sortLines(want.message)
			}
			if got != want {
				t.Errorf("run(%q) = %+v, want %+v", path, got, want)
			}
		})
	}
}

// expectedResult reads the comments in a program of the suite.
func expectedResult(source string) result {
	var want result
	var sourceErrors []string
	for i, line := range strings.Split(source, "\n") {
		if match := outputComment.FindStringSubmatch(line); match != nil {
			want.stdout += match[1] + "\n"
		}
		if match := runtimeErrorComment.FindStringSubmatch(line); match != nil {
			want.message = fmt.Sprintf("%s\n[line %d]", match[1], i+1)
			want.status = runtimeErrorStatus
		}
		if match := sourceErrorComment.FindStringSubmatch(line); match != nil && match[1] != "c " {
			errorLine := match[2]
			if errorLine == "" {
				errorLine = fmt.Sprint(i + 1)
			}
			sourceErrors = append(sourceErrors, fmt.Sprintf("[line %s] %s", errorLine, match[3]))
		}
	}
	if sourceErrors != nil {
		want.message = strings.Join(sourceErrors, "\n")
		want.status = sourceErrorStatus
	}
	return want
}

func sortLines(text string) string {
	lines := strings.Split(text, "\n")
	slices.Sort(lines)
	return strings.Join(lines, "\n")
}

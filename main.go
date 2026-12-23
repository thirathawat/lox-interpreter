// Command lox-interpreter runs programs written in the Lox language.
package main

import (
	"errors"
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/thirathawat/lox-interpreter/internal/interp"
	"github.com/thirathawat/lox-interpreter/internal/resolver"
	"github.com/thirathawat/lox-interpreter/internal/syntax"
)

const usage = `Run a program written in the Lox language.

Usage:
  lox-interpreter FILE    Run the program in FILE
  lox-interpreter -h      Print this help
`

// The exit statuses of the original Lox interpreters, which come from the BSD file sysexits.h.
const (
	usageStatus        = 64
	sourceErrorStatus  = 65
	runtimeErrorStatus = 70
	ioErrorStatus      = 74
)

// errUsage is a mistake in the command-line arguments.
var errUsage = errors.New("invalid arguments; run \"lox-interpreter -h\" for usage")

func main() {
	err := run(os.Args[1:], os.Stdout)
	if err == nil {
		return
	}
	message, status := describe(err)
	fmt.Fprintln(os.Stderr, message)
	os.Exit(status)
}

// run runs the command in args. The program that it runs prints to stdout.
func run(args []string, stdout io.Writer) error {
	switch {
	case len(args) == 1 && args[0] == "-h":
		_, err := io.WriteString(stdout, usage)
		return err
	case len(args) == 1 && !strings.HasPrefix(args[0], "-"):
		source, err := os.ReadFile(args[0])
		if err != nil {
			return err
		}
		return execute(interp.New(stdout), string(source))
	default:
		return errUsage
	}
}

// execute runs the program in source.
func execute(in *interp.Interpreter, source string) error {
	program, err := syntax.Parse(source)
	if err != nil {
		return err
	}
	if err := resolver.Resolve(program); err != nil {
		return err
	}
	return in.Run(program)
}

// describe returns the message and the exit status for an error. A message about a Lox program is the same as in the
// original interpreters.
func describe(err error) (message string, status int) {
	switch {
	case errors.As(err, new(*syntax.Error)):
		return err.Error(), sourceErrorStatus
	case errors.As(err, new(*interp.RuntimeError)):
		return err.Error(), runtimeErrorStatus
	case errors.Is(err, errUsage):
		return "lox-interpreter: " + err.Error(), usageStatus
	default:
		return "lox-interpreter: " + err.Error(), ioErrorStatus
	}
}

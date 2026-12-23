// Package prompt lets a person enter Lox programs line by line.
package prompt

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"strings"

	"github.com/thirathawat/lox-interpreter/internal/syntax"
)

const (
	firstPrompt = "> "
	// nextPrompt asks for another line of a program that has an open parenthesis or brace.
	nextPrompt = "... "
)

// Run reads programs from input until it ends, and calls execute with each one. It writes the prompts to output. An
// error from execute ends the session.
func Run(input io.Reader, output io.Writer, execute func(source string) error) error {
	lines := bufio.NewReader(input)
	for {
		source, err := readProgram(lines, output)
		isLast := errors.Is(err, io.EOF)
		if err != nil && !isLast {
			return err
		}
		if isLast {
			// Whatever follows the last prompt, such as the output of the program, starts on a new line.
			if _, err := fmt.Fprintln(output); err != nil {
				return err
			}
		}
		// Without its last line end, a mistake at the end of the program is on the line that the person entered.
		if err := execute(strings.TrimSuffix(source, "\n")); err != nil || isLast {
			return err
		}
	}
}

// readProgram reads lines until all parentheses and braces are closed. At the end of the input, it returns io.EOF
// with what it has read so far.
func readProgram(lines *bufio.Reader, output io.Writer) (string, error) {
	var source string
	prompt := firstPrompt
	for {
		if _, err := io.WriteString(output, prompt); err != nil {
			return "", err
		}
		line, err := lines.ReadString('\n')
		source += line
		if err != nil || !syntax.IsUnfinished(source) {
			return source, err
		}
		prompt = nextPrompt
	}
}

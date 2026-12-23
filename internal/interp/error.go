package interp

import (
	"fmt"

	"github.com/thirathawat/lox-interpreter/internal/syntax"
)

// RuntimeError is a mistake that a Lox program makes while it runs.
type RuntimeError struct {
	Line    int
	Message string
}

// Error returns the mistake in the form that the original Lox interpreters use.
func (e *RuntimeError) Error() string {
	return fmt.Sprintf("%s\n[line %d]", e.Message, e.Line)
}

func errorAt(token syntax.Token, message string) *RuntimeError {
	return &RuntimeError{Line: token.Line, Message: message}
}

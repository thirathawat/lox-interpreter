package syntax

import "fmt"

// Error is a mistake in Lox source code, found before the program runs.
type Error struct {
	Line int
	// Location says what the mistake is at, such as "at end". It is empty if there is no token to point to.
	Location string
	Message  string
}

// ErrorAt returns an error that points to token.
func ErrorAt(token Token, message string) *Error {
	location := "at end"
	if token.Kind != EOF {
		location = fmt.Sprintf("at '%s'", token.Lexeme)
	}
	return &Error{Line: token.Line, Location: location, Message: message}
}

// Error returns the mistake in the form that the original Lox interpreters use.
func (e *Error) Error() string {
	if e.Location == "" {
		return fmt.Sprintf("[line %d] Error: %s", e.Line, e.Message)
	}
	return fmt.Sprintf("[line %d] Error %s: %s", e.Line, e.Location, e.Message)
}

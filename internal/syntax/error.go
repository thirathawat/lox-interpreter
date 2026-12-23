package syntax

import "fmt"

// Error is a mistake in Lox source code, found before the program runs.
type Error struct {
	Line int
	// Location says what the mistake is at, such as "at end". It is empty if there is no token to point to.
	Location string
	Message  string
}

// Error returns the mistake in the form that the original Lox interpreters use.
func (e *Error) Error() string {
	if e.Location == "" {
		return fmt.Sprintf("[line %d] Error: %s", e.Line, e.Message)
	}
	return fmt.Sprintf("[line %d] Error %s: %s", e.Line, e.Location, e.Message)
}

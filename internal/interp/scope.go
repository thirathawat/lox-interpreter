package interp

import "github.com/thirathawat/lox-interpreter/internal/syntax"

// scope holds the local variables of a block or a function call.
type scope struct {
	// enclosing is nil if the scope is directly inside global code.
	enclosing *scope
	slots     []any
}

func newScope(enclosing *scope, slots int) *scope {
	return &scope{enclosing: enclosing, slots: make([]any, slots)}
}

// at returns the variable that binding, which must be local, refers to in this scope.
func (s *scope) at(binding syntax.Binding) *any {
	for range binding.Depth {
		s = s.enclosing
	}
	return &s.slots[binding.Slot]
}

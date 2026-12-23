package interp

import (
	"time"

	"github.com/thirathawat/lox-interpreter/internal/syntax"
)

// callable is a value that a program can call.
type callable interface {
	// arity returns the number of arguments that call needs.
	arity() int
	// height returns the height of the syntax tree that call executes.
	height() int
	call(in *Interpreter, arguments []any) (any, error)
}

// clock is the native function that returns the time in seconds since 1970.
type clock struct{}

func (clock) arity() int { return 0 }

func (clock) height() int { return 0 }

func (clock) call(*Interpreter, []any) (any, error) {
	return float64(time.Now().UnixMicro()) / 1e6, nil
}

// function is a function that a program declares.
type function struct {
	declaration *syntax.FunctionStmt
	// closure is the scope around the declaration, or nil in global code.
	closure *scope
}

func (f *function) arity() int { return len(f.declaration.Parameters) }

func (f *function) height() int { return f.declaration.Height }

func (f *function) call(in *Interpreter, arguments []any) (any, error) {
	env := newScope(f.closure, f.declaration.Slots)
	copy(env.slots, arguments)
	done, err := in.executeAll(f.declaration.Body, env)
	return done.value, err
}

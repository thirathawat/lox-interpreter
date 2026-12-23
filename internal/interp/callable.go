package interp

import (
	"fmt"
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

// function is a function, or a method that may be bound to an instance.
type function struct {
	declaration *syntax.FunctionStmt
	// closure is the scope around the declaration, or nil in global code. For a method, the scopes that hold super
	// and this come in between.
	closure       *scope
	isInitializer bool
}

func (f *function) arity() int { return len(f.declaration.Parameters) }

func (f *function) height() int { return f.declaration.Height }

func (f *function) call(in *Interpreter, arguments []any) (any, error) {
	env := newScope(f.closure, f.declaration.Slots)
	copy(env.slots, arguments)
	done, err := in.executeAll(f.declaration.Body, env)
	if err != nil {
		return nil, err
	}
	if f.isInitializer {
		// An initializer is only called after bind, which puts this in slot 0.
		return f.closure.slots[0], nil
	}
	return done.value, nil
}

// bind returns the method f with this set to receiver.
func (f *function) bind(receiver *instance) *function {
	env := newScope(f.closure, 1)
	env.slots[0] = receiver
	return &function{declaration: f.declaration, closure: env, isInitializer: f.isInitializer}
}

type class struct {
	name string
	// superclass is nil if there is none.
	superclass *class
	methods    map[string]*function
}

func (c *class) arity() int {
	if initializer := c.method(syntax.InitializerName); initializer != nil {
		return initializer.arity()
	}
	return 0
}

func (c *class) height() int {
	if initializer := c.method(syntax.InitializerName); initializer != nil {
		return initializer.height()
	}
	return 0
}

func (c *class) call(in *Interpreter, arguments []any) (any, error) {
	object := &instance{class: c, fields: map[string]any{}}
	if initializer := c.method(syntax.InitializerName); initializer != nil {
		return initializer.bind(object).call(in, arguments)
	}
	return object, nil
}

// method returns the method of the class or of the closest superclass that has it, or nil if none does.
func (c *class) method(name string) *function {
	for ; c != nil; c = c.superclass {
		if method, ok := c.methods[name]; ok {
			return method
		}
	}
	return nil
}

func (c *class) bindMethod(name syntax.Token, receiver *instance) (any, error) {
	method := c.method(name.Lexeme)
	if method == nil {
		return nil, errorAt(name, fmt.Sprintf("Undefined property '%s'.", name.Lexeme))
	}
	return method.bind(receiver), nil
}

type instance struct {
	class  *class
	fields map[string]any
}

// Package interp runs Lox programs.
package interp

import (
	"fmt"
	"io"

	"github.com/thirathawat/lox-interpreter/internal/syntax"
)

// maxStackHeight limits the sum of the heights of the functions that are running. A level of a syntax tree takes
// up to about 1 KB of the Go stack, which can't be larger than 1 GB.
const maxStackHeight = 200_000

// Interpreter runs programs that share their global variables.
type Interpreter struct {
	output  io.Writer
	globals map[string]any
	// stackHeight is the sum of the heights of the functions that are running.
	stackHeight int
}

// New returns an interpreter whose programs print to output.
func New(output io.Writer) *Interpreter {
	return &Interpreter{output: output, globals: map[string]any{"clock": clock{}}}
}

// Run executes a program that the resolver package has resolved. If the program itself makes a mistake, the error
// is a *RuntimeError.
func (in *Interpreter) Run(program []syntax.Stmt) error {
	_, err := in.executeAll(program, nil)
	return err
}

// completion says how a statement ended. The zero value means that the next statement follows.
type completion struct {
	hasReturned bool
	// value is what a return statement returned.
	value any
}

func (in *Interpreter) executeAll(statements []syntax.Stmt, env *scope) (completion, error) {
	for _, statement := range statements {
		if done, err := in.execute(statement, env); done.hasReturned || err != nil {
			return done, err
		}
	}
	return completion{}, nil
}

func (in *Interpreter) execute(statement syntax.Stmt, env *scope) (completion, error) {
	switch s := statement.(type) {
	case *syntax.ExprStmt:
		_, err := in.evaluate(s.Expression, env)
		return completion{}, err
	case *syntax.PrintStmt:
		return completion{}, in.print(s, env)
	case *syntax.VarStmt:
		value, err := in.evaluateOptional(s.Initializer, env)
		if err != nil {
			return completion{}, err
		}
		in.define(s.Name, s.Binding, env, value)
		return completion{}, nil
	case *syntax.BlockStmt:
		return in.executeAll(s.Statements, newScope(env, s.Slots))
	case *syntax.IfStmt:
		return in.executeIf(s, env)
	case *syntax.WhileStmt:
		return in.executeWhile(s, env)
	case *syntax.FunctionStmt:
		in.define(s.Name, s.Binding, env, &function{declaration: s, closure: env})
		return completion{}, nil
	case *syntax.ReturnStmt:
		value, err := in.evaluateOptional(s.Value, env)
		return completion{hasReturned: true, value: value}, err
	case *syntax.ClassStmt:
		return completion{}, in.declareClass(s, env)
	default:
		panic(fmt.Sprintf("unexpected statement %T", s))
	}
}

func (in *Interpreter) print(s *syntax.PrintStmt, env *scope) error {
	value, err := in.evaluate(s.Value, env)
	if err != nil {
		return err
	}
	if _, err := fmt.Fprintln(in.output, format(value)); err != nil {
		return fmt.Errorf("print: %w", err)
	}
	return nil
}

func (in *Interpreter) executeIf(s *syntax.IfStmt, env *scope) (completion, error) {
	condition, err := in.evaluate(s.Condition, env)
	if err != nil {
		return completion{}, err
	}
	if isTruthy(condition) {
		return in.execute(s.Then, env)
	}
	if s.Else != nil {
		return in.execute(s.Else, env)
	}
	return completion{}, nil
}

func (in *Interpreter) executeWhile(s *syntax.WhileStmt, env *scope) (completion, error) {
	for {
		condition, err := in.evaluate(s.Condition, env)
		if err != nil || !isTruthy(condition) {
			return completion{}, err
		}
		if done, err := in.execute(s.Body, env); done.hasReturned || err != nil {
			return done, err
		}
		if _, err := in.evaluateOptional(s.Increment, env); err != nil {
			return completion{}, err
		}
	}
}

func (in *Interpreter) declareClass(s *syntax.ClassStmt, env *scope) error {
	c := &class{name: s.Name.Lexeme, methods: make(map[string]*function, len(s.Methods))}
	methodScope := env
	if s.Superclass != nil {
		value, err := in.evaluate(s.Superclass, env)
		if err != nil {
			return err
		}
		superclass, ok := value.(*class)
		if !ok {
			return errorAt(s.Superclass.Name, "Superclass must be a class.")
		}
		c.superclass = superclass
		methodScope = newScope(env, 1)
		methodScope.slots[0] = superclass
	}
	for _, method := range s.Methods {
		c.methods[method.Name.Lexeme] = &function{
			declaration:   method,
			closure:       methodScope,
			isInitializer: method.Name.Lexeme == syntax.InitializerName,
		}
	}
	in.define(s.Name, s.Binding, env, c)
	return nil
}

// define gives a new variable its first value.
func (in *Interpreter) define(name syntax.Token, binding syntax.Binding, env *scope, value any) {
	if binding.IsLocal {
		*env.at(binding) = value
		return
	}
	in.globals[name.Lexeme] = value
}

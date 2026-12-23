// Package interp runs Lox programs.
package interp

import (
	"fmt"
	"io"

	"github.com/thirathawat/lox-interpreter/internal/syntax"
)

// Interpreter runs programs that share their global variables.
type Interpreter struct {
	output  io.Writer
	globals map[string]any
}

// New returns an interpreter whose programs print to output.
func New(output io.Writer) *Interpreter {
	return &Interpreter{output: output, globals: map[string]any{}}
}

// Run executes a program that the resolver package has resolved. If the program itself makes a mistake, the error
// is a *RuntimeError.
func (in *Interpreter) Run(program []syntax.Stmt) error {
	return in.executeAll(program, nil)
}

func (in *Interpreter) executeAll(statements []syntax.Stmt, env *scope) error {
	for _, statement := range statements {
		if err := in.execute(statement, env); err != nil {
			return err
		}
	}
	return nil
}

func (in *Interpreter) execute(statement syntax.Stmt, env *scope) error {
	switch s := statement.(type) {
	case *syntax.ExprStmt:
		_, err := in.evaluate(s.Expression, env)
		return err
	case *syntax.PrintStmt:
		return in.print(s, env)
	case *syntax.VarStmt:
		value, err := in.evaluateOptional(s.Initializer, env)
		if err != nil {
			return err
		}
		in.define(s.Name, s.Binding, env, value)
		return nil
	case *syntax.BlockStmt:
		return in.executeAll(s.Statements, newScope(env, s.Slots))
	case *syntax.IfStmt:
		return in.executeIf(s, env)
	case *syntax.WhileStmt:
		return in.executeWhile(s, env)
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

func (in *Interpreter) executeIf(s *syntax.IfStmt, env *scope) error {
	condition, err := in.evaluate(s.Condition, env)
	if err != nil {
		return err
	}
	if isTruthy(condition) {
		return in.execute(s.Then, env)
	}
	if s.Else != nil {
		return in.execute(s.Else, env)
	}
	return nil
}

func (in *Interpreter) executeWhile(s *syntax.WhileStmt, env *scope) error {
	for {
		condition, err := in.evaluate(s.Condition, env)
		if err != nil || !isTruthy(condition) {
			return err
		}
		if err := in.execute(s.Body, env); err != nil {
			return err
		}
		if _, err := in.evaluateOptional(s.Increment, env); err != nil {
			return err
		}
	}
}

// define gives a new variable its first value.
func (in *Interpreter) define(name syntax.Token, binding syntax.Binding, env *scope, value any) {
	if binding.IsLocal {
		*env.at(binding) = value
		return
	}
	in.globals[name.Lexeme] = value
}

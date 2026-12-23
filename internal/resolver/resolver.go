// Package resolver finds the declaration of each variable in a Lox program before it runs.
package resolver

import (
	"errors"
	"fmt"

	"github.com/thirathawat/lox-interpreter/internal/syntax"
)

// Resolve sets the fields in the syntax tree of program that depend on its scopes, such as each Binding. The error
// joins a *syntax.Error for each mistake, in the order of the source.
func Resolve(program []syntax.Stmt) error {
	var r resolver
	r.statements(program)
	return errors.Join(r.errs...)
}

type resolver struct {
	// scopes are the local scopes around the current code, innermost last. Global code has none, because a
	// global variable can be used before its declaration.
	scopes []scope
	errs   []error
}

// scope holds the variables that are declared so far, by name.
type scope map[string]variable

type variable struct {
	slot int
	// isDefined is false while the initializer of the variable is resolved.
	isDefined bool
}

func (r *resolver) statements(statements []syntax.Stmt) {
	for _, statement := range statements {
		r.statement(statement)
	}
}

func (r *resolver) statement(statement syntax.Stmt) {
	switch s := statement.(type) {
	case *syntax.ExprStmt:
		r.expression(s.Expression)
	case *syntax.PrintStmt:
		r.expression(s.Value)
	case *syntax.VarStmt:
		s.Binding = r.declare(s.Name)
		if s.Initializer != nil {
			r.expression(s.Initializer)
		}
		r.define(s.Name)
	case *syntax.BlockStmt:
		r.beginScope()
		r.statements(s.Statements)
		s.Slots = r.endScope()
	case *syntax.IfStmt:
		r.expression(s.Condition)
		r.statement(s.Then)
		if s.Else != nil {
			r.statement(s.Else)
		}
	case *syntax.WhileStmt:
		r.expression(s.Condition)
		if s.Increment != nil {
			r.expression(s.Increment)
		}
		r.statement(s.Body)
	default:
		r.errs = append(r.errs, fmt.Errorf("unsupported statement %T", s))
	}
}

func (r *resolver) expression(expression syntax.Expr) {
	switch e := expression.(type) {
	case *syntax.LiteralExpr:
	case *syntax.GroupingExpr:
		r.expression(e.Inner)
	case *syntax.UnaryExpr:
		r.expression(e.Operand)
	case *syntax.BinaryExpr:
		r.expression(e.Left)
		r.expression(e.Right)
	case *syntax.LogicalExpr:
		r.expression(e.Left)
		r.expression(e.Right)
	case *syntax.VariableExpr:
		if v, ok := r.innermost()[e.Name.Lexeme]; ok && !v.isDefined {
			r.addError(e.Name, "Can't read local variable in its own initializer.")
		}
		e.Binding = r.binding(e.Name)
	case *syntax.AssignExpr:
		r.expression(e.Value)
		e.Binding = r.binding(e.Name)
	default:
		r.errs = append(r.errs, fmt.Errorf("unsupported expression %T", e))
	}
}

func (r *resolver) beginScope() {
	r.scopes = append(r.scopes, scope{})
}

// endScope removes the innermost scope and returns the number of variables in it.
func (r *resolver) endScope() int {
	slots := len(r.innermost())
	r.scopes = r.scopes[:len(r.scopes)-1]
	return slots
}

// innermost returns the scope that a declaration adds to, or nil in global code.
func (r *resolver) innermost() scope {
	if len(r.scopes) == 0 {
		return nil
	}
	return r.scopes[len(r.scopes)-1]
}

// declare adds a variable to the innermost scope. The variable can't be read until define.
func (r *resolver) declare(name syntax.Token) syntax.Binding {
	s := r.innermost()
	if s == nil {
		return syntax.Binding{}
	}
	if _, ok := s[name.Lexeme]; ok {
		r.addError(name, "Already a variable with this name in this scope.")
	}
	slot := len(s)
	s[name.Lexeme] = variable{slot: slot}
	return syntax.Binding{IsLocal: true, Slot: slot}
}

func (r *resolver) define(name syntax.Token) {
	if s := r.innermost(); s != nil {
		s[name.Lexeme] = variable{slot: s[name.Lexeme].slot, isDefined: true}
	}
}

// binding finds the variable that name refers to in the current code.
func (r *resolver) binding(name syntax.Token) syntax.Binding {
	for depth := range r.scopes {
		if v, ok := r.scopes[len(r.scopes)-1-depth][name.Lexeme]; ok {
			return syntax.Binding{IsLocal: true, Depth: depth, Slot: v.slot}
		}
	}
	return syntax.Binding{}
}

func (r *resolver) addError(token syntax.Token, message string) {
	r.errs = append(r.errs, syntax.ErrorAt(token, message))
}

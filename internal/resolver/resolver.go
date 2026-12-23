// Package resolver checks a Lox program and prepares its syntax tree before it runs.
package resolver

import (
	"errors"
	"fmt"

	"github.com/thirathawat/lox-interpreter/internal/syntax"
)

// Resolve sets the fields in the syntax tree of program that the interp package needs, such as each Binding and
// Height. The error joins a *syntax.Error for each mistake, in the order of the source.
func Resolve(program []syntax.Stmt) error {
	var r resolver
	r.statements(program)
	return errors.Join(r.errs...)
}

type resolver struct {
	// scopes are the local scopes around the current code, innermost last. Global code has none, because a
	// global variable can be used before its declaration.
	scopes   []scope
	function functionKind
	// height is the number of levels between the current code and the function around it, and maxHeight is the
	// largest one in that function so far.
	height, maxHeight int
	errs              []error
}

// scope holds the variables that are declared so far, by name.
type scope map[string]variable

type variable struct {
	slot int
	// isDefined is false while the initializer of the variable is resolved.
	isDefined bool
}

// functionKind is the kind of the innermost function around the current code.
type functionKind int

const (
	noFunction functionKind = iota
	plainFunction
)

func (r *resolver) statements(statements []syntax.Stmt) {
	for _, statement := range statements {
		r.statement(statement)
	}
}

func (r *resolver) statement(statement syntax.Stmt) {
	r.enterLevel()
	defer r.leaveLevel()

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
	case *syntax.FunctionStmt:
		s.Binding = r.declare(s.Name)
		r.define(s.Name)
		r.functionBody(s, plainFunction)
	case *syntax.ReturnStmt:
		r.returnStatement(s)
	default:
		r.errs = append(r.errs, fmt.Errorf("unsupported statement %T", s))
	}
}

func (r *resolver) functionBody(f *syntax.FunctionStmt, kind functionKind) {
	function, height, maxHeight := r.function, r.height, r.maxHeight
	r.function, r.height, r.maxHeight = kind, 0, 0

	r.beginScope()
	for _, parameter := range f.Parameters {
		r.declare(parameter)
		r.define(parameter)
	}
	r.statements(f.Body)
	f.Slots = r.endScope()
	f.Height = r.maxHeight

	r.function, r.height, r.maxHeight = function, height, maxHeight
}

func (r *resolver) returnStatement(s *syntax.ReturnStmt) {
	if r.function == noFunction {
		r.addError(s.Keyword, "Can't return from top-level code.")
	}
	if s.Value != nil {
		r.expression(s.Value)
	}
}

func (r *resolver) expression(expression syntax.Expr) {
	r.enterLevel()
	defer r.leaveLevel()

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
	case *syntax.CallExpr:
		r.expression(e.Callee)
		for _, argument := range e.Arguments {
			r.expression(argument)
		}
	default:
		r.errs = append(r.errs, fmt.Errorf("unsupported expression %T", e))
	}
}

// enterLevel counts a level of the syntax tree, until leaveLevel.
func (r *resolver) enterLevel() {
	r.height++
	r.maxHeight = max(r.maxHeight, r.height)
}

func (r *resolver) leaveLevel() {
	r.height--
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

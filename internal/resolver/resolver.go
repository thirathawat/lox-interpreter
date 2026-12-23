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
	class    classKind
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
	method
	initializer
)

// classKind is the kind of the innermost class around the current code.
type classKind int

const (
	noClass classKind = iota
	baseClass
	subclass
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
	case *syntax.ClassStmt:
		r.classStatement(s)
	default:
		panic(fmt.Sprintf("unexpected statement %T", s))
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
	if s.Value == nil {
		return
	}
	if r.function == initializer {
		r.addError(s.Keyword, "Can't return a value from an initializer.")
	}
	r.expression(s.Value)
}

func (r *resolver) classStatement(s *syntax.ClassStmt) {
	class := r.class
	r.class = baseClass

	s.Binding = r.declare(s.Name)
	r.define(s.Name)
	if s.Superclass != nil {
		r.class = subclass
		if s.Superclass.Name.Lexeme == s.Name.Lexeme {
			r.addError(s.Superclass.Name, "A class can't inherit from itself.")
		}
		r.expression(s.Superclass)
		r.beginScope("super")
	}
	r.beginScope("this")
	for _, m := range s.Methods {
		kind := method
		if m.Name.Lexeme == syntax.InitializerName {
			kind = initializer
		}
		r.functionBody(m, kind)
	}
	r.endScope()
	if s.Superclass != nil {
		r.endScope()
	}

	r.class = class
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
	case *syntax.GetExpr:
		r.expression(e.Object)
	case *syntax.SetExpr:
		r.expression(e.Object)
		r.expression(e.Value)
	case *syntax.ThisExpr:
		if r.class == noClass {
			r.addError(e.Keyword, "Can't use 'this' outside of a class.")
		}
		e.Binding = r.binding(e.Keyword)
	case *syntax.SuperExpr:
		switch r.class {
		case noClass:
			r.addError(e.Keyword, "Can't use 'super' outside of a class.")
		case baseClass:
			r.addError(e.Keyword, "Can't use 'super' in a class with no superclass.")
		}
		e.Binding = r.binding(e.Keyword)
	default:
		panic(fmt.Sprintf("unexpected expression %T", e))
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

// beginScope adds a scope in which names are already defined.
func (r *resolver) beginScope(names ...string) {
	s := scope{}
	for slot, name := range names {
		s[name] = variable{slot: slot, isDefined: true}
	}
	r.scopes = append(r.scopes, s)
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

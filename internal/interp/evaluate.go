package interp

import (
	"fmt"

	"github.com/thirathawat/lox-interpreter/internal/syntax"
)

// evaluateOptional returns nil if there is no expression.
func (in *Interpreter) evaluateOptional(expression syntax.Expr, env *scope) (any, error) {
	if expression == nil {
		return nil, nil
	}
	return in.evaluate(expression, env)
}

// evaluate returns the value of an expression, which is of one of the types that format lists.
func (in *Interpreter) evaluate(expression syntax.Expr, env *scope) (any, error) {
	switch e := expression.(type) {
	case *syntax.LiteralExpr:
		return e.Value, nil
	case *syntax.GroupingExpr:
		return in.evaluate(e.Inner, env)
	case *syntax.UnaryExpr:
		return in.evaluateUnary(e, env)
	case *syntax.BinaryExpr:
		return in.evaluateBinary(e, env)
	case *syntax.LogicalExpr:
		left, err := in.evaluate(e.Left, env)
		if err != nil || isTruthy(left) == (e.Operator.Kind == syntax.Or) {
			return left, err
		}
		return in.evaluate(e.Right, env)
	case *syntax.VariableExpr:
		return in.readVariable(e, env)
	case *syntax.AssignExpr:
		return in.evaluateAssign(e, env)
	case *syntax.CallExpr:
		return in.evaluateCall(e, env)
	case *syntax.GetExpr:
		return in.evaluateGet(e, env)
	case *syntax.SetExpr:
		return in.evaluateSet(e, env)
	case *syntax.ThisExpr:
		return *env.at(e.Binding), nil
	case *syntax.SuperExpr:
		return in.evaluateSuper(e, env)
	default:
		panic(fmt.Sprintf("unexpected expression %T", e))
	}
}

func (in *Interpreter) evaluateUnary(e *syntax.UnaryExpr, env *scope) (any, error) {
	operand, err := in.evaluate(e.Operand, env)
	if err != nil {
		return nil, err
	}
	if e.Operator.Kind == syntax.Bang {
		return !isTruthy(operand), nil
	}
	number, ok := operand.(float64)
	if !ok {
		return nil, errorAt(e.Operator, "Operand must be a number.")
	}
	return -number, nil
}

func (in *Interpreter) evaluateBinary(e *syntax.BinaryExpr, env *scope) (any, error) {
	left, err := in.evaluate(e.Left, env)
	if err != nil {
		return nil, err
	}
	right, err := in.evaluate(e.Right, env)
	if err != nil {
		return nil, err
	}

	switch e.Operator.Kind {
	case syntax.EqualEqual:
		return left == right, nil
	case syntax.BangEqual:
		return left != right, nil
	}

	if e.Operator.Kind == syntax.Plus {
		a, aIsString := left.(string)
		b, bIsString := right.(string)
		if aIsString && bIsString {
			return a + b, nil
		}
	}
	a, aIsNumber := left.(float64)
	b, bIsNumber := right.(float64)
	if !aIsNumber || !bIsNumber {
		if e.Operator.Kind == syntax.Plus {
			return nil, errorAt(e.Operator, "Operands must be two numbers or two strings.")
		}
		return nil, errorAt(e.Operator, "Operands must be numbers.")
	}

	switch e.Operator.Kind {
	case syntax.Plus:
		return a + b, nil
	case syntax.Minus:
		return a - b, nil
	case syntax.Star:
		return a * b, nil
	case syntax.Slash:
		return a / b, nil
	case syntax.Greater:
		return a > b, nil
	case syntax.GreaterEqual:
		return a >= b, nil
	case syntax.Less:
		return a < b, nil
	case syntax.LessEqual:
		return a <= b, nil
	default:
		panic(fmt.Sprintf("unexpected operator %s", e.Operator.Lexeme))
	}
}

func (in *Interpreter) readVariable(e *syntax.VariableExpr, env *scope) (any, error) {
	if e.Binding.IsLocal {
		return *env.at(e.Binding), nil
	}
	value, ok := in.globals[e.Name.Lexeme]
	if !ok {
		return nil, undefinedVariable(e.Name)
	}
	return value, nil
}

func (in *Interpreter) evaluateAssign(e *syntax.AssignExpr, env *scope) (any, error) {
	value, err := in.evaluate(e.Value, env)
	if err != nil {
		return nil, err
	}
	if e.Binding.IsLocal {
		*env.at(e.Binding) = value
		return value, nil
	}
	if _, ok := in.globals[e.Name.Lexeme]; !ok {
		return nil, undefinedVariable(e.Name)
	}
	in.globals[e.Name.Lexeme] = value
	return value, nil
}

func undefinedVariable(name syntax.Token) error {
	return errorAt(name, fmt.Sprintf("Undefined variable '%s'.", name.Lexeme))
}

func (in *Interpreter) evaluateCall(e *syntax.CallExpr, env *scope) (any, error) {
	callee, err := in.evaluate(e.Callee, env)
	if err != nil {
		return nil, err
	}
	arguments := make([]any, len(e.Arguments))
	for i, argument := range e.Arguments {
		if arguments[i], err = in.evaluate(argument, env); err != nil {
			return nil, err
		}
	}

	target, ok := callee.(callable)
	if !ok {
		return nil, errorAt(e.End, "Can only call functions and classes.")
	}
	if len(arguments) != target.arity() {
		return nil, errorAt(e.End, fmt.Sprintf("Expected %d arguments but got %d.", target.arity(), len(arguments)))
	}
	height := target.height()
	if in.stackHeight+height > maxStackHeight {
		return nil, errorAt(e.End, "Stack overflow.")
	}
	in.stackHeight += height
	value, err := target.call(in, arguments)
	in.stackHeight -= height
	return value, err
}

func (in *Interpreter) evaluateGet(e *syntax.GetExpr, env *scope) (any, error) {
	object, err := in.evaluate(e.Object, env)
	if err != nil {
		return nil, err
	}
	target, ok := object.(*instance)
	if !ok {
		return nil, errorAt(e.Name, "Only instances have properties.")
	}
	if value, ok := target.fields[e.Name.Lexeme]; ok {
		return value, nil
	}
	return target.class.bindMethod(e.Name, target)
}

func (in *Interpreter) evaluateSet(e *syntax.SetExpr, env *scope) (any, error) {
	object, err := in.evaluate(e.Object, env)
	if err != nil {
		return nil, err
	}
	target, ok := object.(*instance)
	if !ok {
		return nil, errorAt(e.Name, "Only instances have fields.")
	}
	value, err := in.evaluate(e.Value, env)
	if err != nil {
		return nil, err
	}
	target.fields[e.Name.Lexeme] = value
	return value, nil
}

func (in *Interpreter) evaluateSuper(e *syntax.SuperExpr, env *scope) (any, error) {
	superclass := (*env.at(e.Binding)).(*class)
	// The scope that holds this is directly inside the one that holds super.
	this := e.Binding
	this.Depth--
	return superclass.bindMethod(e.Method, (*env.at(this)).(*instance))
}

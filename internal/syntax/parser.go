package syntax

import (
	"errors"
	"fmt"
	"slices"
)

const (
	// maxArguments is the limit that Lox sets on the arguments of a call and the parameters of a function.
	maxArguments = 255
	// maxNesting is how deep statements can be inside each other.
	maxNesting = 1_000
	// maxStatementTokens is how long a statement can be, not counting the statements inside it. Together with
	// maxNesting, it limits the height of a syntax tree, which the Go stack has to hold.
	maxStatementTokens = 10_000
)

// Parse reads the program in source. The error joins an *Error for each mistake.
func Parse(source string) ([]Stmt, error) {
	tokens, scanErr := Scan(source)
	p := parser{tokens: tokens, reportedAt: -1}
	program := p.declarations(EOF)
	if err := errors.Join(scanErr, errors.Join(p.errs...)); err != nil {
		return nil, err
	}
	return program, nil
}

type parser struct {
	// tokens ends with an EOF, which is never consumed.
	tokens  []Token
	current int
	// statementStart is the first token of the innermost statement.
	statementStart int
	// nesting is the number of statements and functions around the current token.
	nesting int
	errs    []error
	// reportedAt is the token at which report drops further errors, or -1.
	reportedAt int
}

// declarations parses statements up to a token of kind end, or up to the end of the source. After a mistake it
// continues with the next statement, to find the other mistakes.
func (p *parser) declarations(end Kind) []Stmt {
	var statements []Stmt
	for !p.check(end) && !p.check(EOF) {
		statement, err := p.declaration()
		if err != nil {
			p.report(err)
			p.synchronize()
			continue
		}
		statements = append(statements, statement)
	}
	return statements
}

// report records an error at the current token, unless that token already has one.
func (p *parser) report(err error) {
	if p.reportedAt == p.current {
		return
	}
	p.errs = append(p.errs, err)
	p.reportedAt = p.current
}

// synchronize skips the rest of a statement that has a mistake.
func (p *parser) synchronize() {
	for !p.check(EOF) {
		p.current++
		if p.previous().Kind == Semicolon {
			return
		}
		switch p.peek().Kind {
		case Class, For, Fun, If, Print, Return, Var, While:
			return
		}
	}
}

func (p *parser) declaration() (Stmt, error) {
	p.statementStart = p.current
	switch {
	case p.match(Class):
		return p.classDeclaration()
	case p.match(Fun):
		return p.function("function")
	case p.match(Var):
		return p.varDeclaration()
	default:
		return p.statement()
	}
}

func (p *parser) classDeclaration() (Stmt, error) {
	name, err := p.consume(Identifier, "Expect class name.")
	if err != nil {
		return nil, err
	}
	var superclass *VariableExpr
	if p.match(Less) {
		superclassName, err := p.consume(Identifier, "Expect superclass name.")
		if err != nil {
			return nil, err
		}
		superclass = &VariableExpr{Name: superclassName}
	}
	if _, err := p.consume(LeftBrace, "Expect '{' before class body."); err != nil {
		return nil, err
	}
	var methods []*FunctionStmt
	for !p.check(RightBrace) && !p.check(EOF) {
		method, err := p.function("method")
		if err != nil {
			return nil, err
		}
		methods = append(methods, method)
	}
	if _, err := p.consume(RightBrace, "Expect '}' after class body."); err != nil {
		return nil, err
	}
	return &ClassStmt{Name: name, Superclass: superclass, Methods: methods}, nil
}

// function parses a function or a method from its name on. The errors call it kind.
func (p *parser) function(kind string) (*FunctionStmt, error) {
	if err := p.enter(); err != nil {
		return nil, err
	}
	defer p.leave()

	name, err := p.consume(Identifier, fmt.Sprintf("Expect %s name.", kind))
	if err != nil {
		return nil, err
	}
	if _, err := p.consume(LeftParen, fmt.Sprintf("Expect '(' after %s name.", kind)); err != nil {
		return nil, err
	}
	parameters, err := list(p, "parameters", p.parameter)
	if err != nil {
		return nil, err
	}
	if _, err := p.consume(LeftBrace, fmt.Sprintf("Expect '{' before %s body.", kind)); err != nil {
		return nil, err
	}
	body, err := p.block()
	if err != nil {
		return nil, err
	}
	return &FunctionStmt{Name: name, Parameters: parameters, Body: body}, nil
}

func (p *parser) parameter() (Token, error) {
	return p.consume(Identifier, "Expect parameter name.")
}

func (p *parser) varDeclaration() (Stmt, error) {
	name, err := p.consume(Identifier, "Expect variable name.")
	if err != nil {
		return nil, err
	}
	var initializer Expr
	if p.match(Equal) {
		if initializer, err = p.expression(); err != nil {
			return nil, err
		}
	}
	if _, err := p.consume(Semicolon, "Expect ';' after variable declaration."); err != nil {
		return nil, err
	}
	return &VarStmt{Name: name, Initializer: initializer}, nil
}

func (p *parser) statement() (Stmt, error) {
	if err := p.enter(); err != nil {
		return nil, err
	}
	defer p.leave()

	p.statementStart = p.current
	switch {
	case p.match(For):
		return p.forStatement()
	case p.match(If):
		return p.ifStatement()
	case p.match(Print):
		return p.printStatement()
	case p.match(Return):
		return p.returnStatement()
	case p.match(While):
		return p.whileStatement()
	case p.match(LeftBrace):
		statements, err := p.block()
		if err != nil {
			return nil, err
		}
		return &BlockStmt{Statements: statements}, nil
	default:
		return p.expressionStatement()
	}
}

// enter counts a statement or function that can contain others. The caller must leave it, unless there is an error.
func (p *parser) enter() error {
	if p.nesting == maxNesting {
		return p.abort("Too many nested statements.")
	}
	p.nesting++
	return nil
}

func (p *parser) leave() {
	p.nesting--
}

// abort reports a mistake at the current token and skips the rest of the source.
func (p *parser) abort(message string) error {
	err := ErrorAt(p.peek(), message)
	p.report(err)
	p.current = len(p.tokens) - 1
	// The statements that are cut short here are not mistakes of their own.
	p.reportedAt = p.current
	return err
}

// forStatement returns a while loop, in a block with the initializer if there is one.
func (p *parser) forStatement() (Stmt, error) {
	if _, err := p.consume(LeftParen, "Expect '(' after 'for'."); err != nil {
		return nil, err
	}
	initializer, err := p.forInitializer()
	if err != nil {
		return nil, err
	}

	loop := &WhileStmt{Condition: &LiteralExpr{Value: true}}
	if !p.check(Semicolon) {
		if loop.Condition, err = p.expression(); err != nil {
			return nil, err
		}
	}
	if _, err := p.consume(Semicolon, "Expect ';' after loop condition."); err != nil {
		return nil, err
	}
	if !p.check(RightParen) {
		if loop.Increment, err = p.expression(); err != nil {
			return nil, err
		}
	}
	if _, err := p.consume(RightParen, "Expect ')' after for clauses."); err != nil {
		return nil, err
	}
	if loop.Body, err = p.statement(); err != nil {
		return nil, err
	}

	if initializer == nil {
		return loop, nil
	}
	return &BlockStmt{Statements: []Stmt{initializer, loop}}, nil
}

// forInitializer parses the first clause of a for loop and returns nil if it is empty.
func (p *parser) forInitializer() (Stmt, error) {
	switch {
	case p.match(Semicolon):
		return nil, nil
	case p.match(Var):
		return p.varDeclaration()
	default:
		return p.expressionStatement()
	}
}

func (p *parser) ifStatement() (Stmt, error) {
	if _, err := p.consume(LeftParen, "Expect '(' after 'if'."); err != nil {
		return nil, err
	}
	condition, err := p.expression()
	if err != nil {
		return nil, err
	}
	if _, err := p.consume(RightParen, "Expect ')' after if condition."); err != nil {
		return nil, err
	}
	then, err := p.statement()
	if err != nil {
		return nil, err
	}
	var otherwise Stmt
	if p.match(Else) {
		if otherwise, err = p.statement(); err != nil {
			return nil, err
		}
	}
	return &IfStmt{Condition: condition, Then: then, Else: otherwise}, nil
}

func (p *parser) printStatement() (Stmt, error) {
	value, err := p.expression()
	if err != nil {
		return nil, err
	}
	if _, err := p.consume(Semicolon, "Expect ';' after value."); err != nil {
		return nil, err
	}
	return &PrintStmt{Value: value}, nil
}

func (p *parser) returnStatement() (Stmt, error) {
	statement := &ReturnStmt{Keyword: p.previous()}
	if !p.check(Semicolon) {
		var err error
		if statement.Value, err = p.expression(); err != nil {
			return nil, err
		}
	}
	if _, err := p.consume(Semicolon, "Expect ';' after return value."); err != nil {
		return nil, err
	}
	return statement, nil
}

func (p *parser) whileStatement() (Stmt, error) {
	if _, err := p.consume(LeftParen, "Expect '(' after 'while'."); err != nil {
		return nil, err
	}
	condition, err := p.expression()
	if err != nil {
		return nil, err
	}
	if _, err := p.consume(RightParen, "Expect ')' after condition."); err != nil {
		return nil, err
	}
	body, err := p.statement()
	if err != nil {
		return nil, err
	}
	return &WhileStmt{Condition: condition, Body: body}, nil
}

// block parses statements and the brace that closes them.
func (p *parser) block() ([]Stmt, error) {
	statements := p.declarations(RightBrace)
	if _, err := p.consume(RightBrace, "Expect '}' after block."); err != nil {
		return nil, err
	}
	return statements, nil
}

func (p *parser) expressionStatement() (Stmt, error) {
	expression, err := p.expression()
	if err != nil {
		return nil, err
	}
	if _, err := p.consume(Semicolon, "Expect ';' after expression."); err != nil {
		return nil, err
	}
	return &ExprStmt{Expression: expression}, nil
}

func (p *parser) expression() (Expr, error) {
	return p.assignment()
}

func (p *parser) assignment() (Expr, error) {
	target, err := p.or()
	if err != nil {
		return nil, err
	}
	if !p.match(Equal) {
		return target, nil
	}
	equal := p.previous()
	value, err := p.assignment()
	if err != nil {
		return nil, err
	}
	switch target := target.(type) {
	case *VariableExpr:
		return &AssignExpr{Name: target.Name, Value: value}, nil
	case *GetExpr:
		return &SetExpr{Object: target.Object, Name: target.Name, Value: value}, nil
	default:
		// The rest of the statement can still be parsed, and its current token can have a mistake too.
		p.errs = append(p.errs, ErrorAt(equal, "Invalid assignment target."))
		return target, nil
	}
}

func (p *parser) or() (Expr, error) {
	return p.operators(p.and, newLogical, Or)
}

func (p *parser) and() (Expr, error) {
	return p.operators(p.equality, newLogical, And)
}

func (p *parser) equality() (Expr, error) {
	return p.operators(p.comparison, newBinary, BangEqual, EqualEqual)
}

func (p *parser) comparison() (Expr, error) {
	return p.operators(p.term, newBinary, Greater, GreaterEqual, Less, LessEqual)
}

func (p *parser) term() (Expr, error) {
	return p.operators(p.factor, newBinary, Minus, Plus)
}

func (p *parser) factor() (Expr, error) {
	return p.operators(p.unary, newBinary, Slash, Star)
}

// operators parses operands with operators of the given kinds between them, which it groups from the left.
func (p *parser) operators(
	operand func() (Expr, error), combine func(left Expr, operator Token, right Expr) Expr, kinds ...Kind,
) (Expr, error) {
	left, err := operand()
	if err != nil {
		return nil, err
	}
	for p.match(kinds...) {
		operator := p.previous()
		right, err := operand()
		if err != nil {
			return nil, err
		}
		left = combine(left, operator, right)
	}
	return left, nil
}

func newLogical(left Expr, operator Token, right Expr) Expr {
	return &LogicalExpr{Left: left, Operator: operator, Right: right}
}

func newBinary(left Expr, operator Token, right Expr) Expr {
	return &BinaryExpr{Left: left, Operator: operator, Right: right}
}

func (p *parser) unary() (Expr, error) {
	if err := p.checkLength(); err != nil {
		return nil, err
	}
	if !p.match(Bang, Minus) {
		return p.call()
	}
	operator := p.previous()
	operand, err := p.unary()
	if err != nil {
		return nil, err
	}
	return &UnaryExpr{Operator: operator, Operand: operand}, nil
}

// checkLength returns an error if the innermost statement is too long. Everything that can repeat or nest inside
// an expression must call it.
func (p *parser) checkLength() error {
	if p.current-p.statementStart >= maxStatementTokens {
		return p.abort("Statement too long.")
	}
	return nil
}

func (p *parser) call() (Expr, error) {
	expression, err := p.primary()
	if err != nil {
		return nil, err
	}
	for {
		if err := p.checkLength(); err != nil {
			return nil, err
		}
		switch {
		case p.match(LeftParen):
			arguments, err := list(p, "arguments", p.expression)
			if err != nil {
				return nil, err
			}
			expression = &CallExpr{Callee: expression, Arguments: arguments, End: p.previous()}
		case p.match(Dot):
			name, err := p.consume(Identifier, "Expect property name after '.'.")
			if err != nil {
				return nil, err
			}
			expression = &GetExpr{Object: expression, Name: name}
		default:
			return expression, nil
		}
	}
}

// list parses items with commas between them and the closing parenthesis. The errors call the items noun.
func list[T any](p *parser, noun string, item func() (T, error)) ([]T, error) {
	var items []T
	if p.match(RightParen) {
		return items, nil
	}
	for {
		if len(items) >= maxArguments {
			p.report(ErrorAt(p.peek(), fmt.Sprintf("Can't have more than %d %s.", maxArguments, noun)))
		}
		value, err := item()
		if err != nil {
			return nil, err
		}
		items = append(items, value)
		if !p.match(Comma) {
			break
		}
	}
	if _, err := p.consume(RightParen, fmt.Sprintf("Expect ')' after %s.", noun)); err != nil {
		return nil, err
	}
	return items, nil
}

func (p *parser) primary() (Expr, error) {
	switch {
	case p.match(False):
		return &LiteralExpr{Value: false}, nil
	case p.match(True):
		return &LiteralExpr{Value: true}, nil
	case p.match(Nil):
		return &LiteralExpr{Value: nil}, nil
	case p.match(Number, String):
		return &LiteralExpr{Value: p.previous().Literal}, nil
	case p.match(Identifier):
		return &VariableExpr{Name: p.previous()}, nil
	case p.match(This):
		return &ThisExpr{Keyword: p.previous()}, nil
	case p.match(Super):
		return p.super()
	case p.match(LeftParen):
		return p.grouping()
	default:
		return nil, ErrorAt(p.peek(), "Expect expression.")
	}
}

func (p *parser) super() (Expr, error) {
	keyword := p.previous()
	if _, err := p.consume(Dot, "Expect '.' after 'super'."); err != nil {
		return nil, err
	}
	method, err := p.consume(Identifier, "Expect superclass method name.")
	if err != nil {
		return nil, err
	}
	return &SuperExpr{Keyword: keyword, Method: method}, nil
}

func (p *parser) grouping() (Expr, error) {
	inner, err := p.expression()
	if err != nil {
		return nil, err
	}
	if _, err := p.consume(RightParen, "Expect ')' after expression."); err != nil {
		return nil, err
	}
	return &GroupingExpr{Inner: inner}, nil
}

// consume reads a token of the given kind. If the next token is of another kind, message says what is wrong.
func (p *parser) consume(kind Kind, message string) (Token, error) {
	if !p.match(kind) {
		return Token{}, ErrorAt(p.peek(), message)
	}
	return p.previous(), nil
}

// match reads the next token if it is of one of kinds, and reports whether it did.
func (p *parser) match(kinds ...Kind) bool {
	if !slices.Contains(kinds, p.peek().Kind) {
		return false
	}
	p.current++
	return true
}

func (p *parser) check(kind Kind) bool {
	return p.peek().Kind == kind
}

func (p *parser) peek() Token {
	return p.tokens[p.current]
}

func (p *parser) previous() Token {
	return p.tokens[p.current-1]
}

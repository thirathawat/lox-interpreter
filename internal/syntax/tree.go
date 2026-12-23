package syntax

// Binding says where a variable is stored at run time. The resolver package sets it.
type Binding struct {
	// IsLocal is false for a global variable, which has no slot and is found by its name.
	IsLocal bool
	// Depth is the number of scopes between the one that uses the variable and the one that declares it.
	Depth int
	// Slot is the position of the variable in the scope that declares it.
	Slot int
}

// Expr is an expression, which has a value.
type Expr interface {
	isExpr()
}

// LiteralExpr is a value that is written out in the source.
type LiteralExpr struct {
	// Value is a bool, a float64, a string, or nil.
	Value any
}

// GroupingExpr is an expression in parentheses.
type GroupingExpr struct {
	Inner Expr
}

// UnaryExpr is an operator and the operand after it.
type UnaryExpr struct {
	Operator Token
	Operand  Expr
}

// BinaryExpr is an operator between two operands, which are both evaluated.
type BinaryExpr struct {
	Left     Expr
	Operator Token
	Right    Expr
}

// LogicalExpr is an and or an or, which evaluates its right operand only if it needs to.
type LogicalExpr struct {
	Left     Expr
	Operator Token
	Right    Expr
}

// VariableExpr is the value of a variable.
type VariableExpr struct {
	Name    Token
	Binding Binding
}

// AssignExpr sets a variable that already exists.
type AssignExpr struct {
	Name    Token
	Binding Binding
	Value   Expr
}

// CallExpr calls a function or a class.
type CallExpr struct {
	Callee    Expr
	Arguments []Expr
	// End is the closing parenthesis.
	End Token
}

// GetExpr is the value of a property.
type GetExpr struct {
	Object Expr
	Name   Token
}

// SetExpr sets a field.
type SetExpr struct {
	Object Expr
	Name   Token
	Value  Expr
}

// ThisExpr is the instance that a method was called on.
type ThisExpr struct {
	Keyword Token
	Binding Binding
}

// SuperExpr is a method of the superclass.
type SuperExpr struct {
	Keyword Token
	// Binding is that of the superclass.
	Binding Binding
	Method  Token
}

func (*LiteralExpr) isExpr()  {}
func (*GroupingExpr) isExpr() {}
func (*UnaryExpr) isExpr()    {}
func (*BinaryExpr) isExpr()   {}
func (*LogicalExpr) isExpr()  {}
func (*VariableExpr) isExpr() {}
func (*AssignExpr) isExpr()   {}
func (*CallExpr) isExpr()     {}
func (*GetExpr) isExpr()      {}
func (*SetExpr) isExpr()      {}
func (*ThisExpr) isExpr()     {}
func (*SuperExpr) isExpr()    {}

// Stmt is a statement, which a program executes for its effect.
type Stmt interface {
	isStmt()
}

// ExprStmt evaluates an expression and ignores its value.
type ExprStmt struct {
	Expression Expr
}

// PrintStmt prints the value of an expression on a line.
type PrintStmt struct {
	Value Expr
}

// VarStmt declares a variable.
type VarStmt struct {
	Name    Token
	Binding Binding
	// Initializer is nil if there is none.
	Initializer Expr
}

// BlockStmt is a list of statements in braces.
type BlockStmt struct {
	Statements []Stmt
	// Slots is the number of variables that the block declares. The resolver package sets it.
	Slots int
}

// IfStmt executes one of two statements.
type IfStmt struct {
	Condition Expr
	Then      Stmt
	// Else is nil if there is none.
	Else Stmt
}

// WhileStmt is a while loop, or the loop part of a for loop.
type WhileStmt struct {
	Condition Expr
	Body      Stmt
	// Increment is evaluated after each iteration. It is nil if there is none.
	Increment Expr
}

// FunctionStmt declares a function, or a method inside a ClassStmt.
type FunctionStmt struct {
	Name    Token
	Binding Binding
	// Parameters are the variables in the first slots of the function's scope.
	Parameters []Token
	Body       []Stmt
	// Slots is the number of parameters and of variables that the body declares outside of blocks. The resolver
	// package sets it.
	Slots int
	// Height is the number of levels in the syntax tree of the body, which is how much stack a call needs. The
	// resolver package sets it.
	Height int
}

// ReturnStmt returns from a function.
type ReturnStmt struct {
	Keyword Token
	// Value is nil if there is none.
	Value Expr
}

// InitializerName is the name of the method that a class calls for each new instance.
const InitializerName = "init"

// ClassStmt declares a class.
type ClassStmt struct {
	Name    Token
	Binding Binding
	// Superclass is nil if there is none.
	Superclass *VariableExpr
	Methods    []*FunctionStmt
}

func (*ExprStmt) isStmt()     {}
func (*PrintStmt) isStmt()    {}
func (*VarStmt) isStmt()      {}
func (*BlockStmt) isStmt()    {}
func (*IfStmt) isStmt()       {}
func (*WhileStmt) isStmt()    {}
func (*FunctionStmt) isStmt() {}
func (*ReturnStmt) isStmt()   {}
func (*ClassStmt) isStmt()    {}

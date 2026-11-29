package constant

import (
	"reflect"

	"github.com/codenameakshay/dartgo/internal/ast"
	"github.com/codenameakshay/dartgo/internal/diagnostic"
	"github.com/codenameakshay/dartgo/internal/scanner"
)

func rtAssertMutable(any) {}

// The analyzer's visitor base classes. Dispatch is by method name (ast.Node.Accept).
type AstVisitor interface{}
type RecursiveAstVisitor interface{}
type GeneralizingAstVisitor interface{}
type ThrowingAstVisitor interface{}
type SimpleAstVisitor interface{}
type UnifyingAstVisitor interface{}

type NodeList[T ast.Node] = *ast.NodeList[T]
type NodeListImpl[T ast.Node] = *ast.NodeList[T]

func isNilNode(x any) bool {
	if x == nil {
		return true
	}
	v := reflect.ValueOf(x)
	return v.Kind() == reflect.Pointer && v.IsNil()
}

// Diagnostics: the analyzer's types as the translated code names them.

type DiagnosticWithoutArguments = *diagnostic.Code

type DiagnosticWithArguments[F any] = *diagnostic.CodeWithArguments[F]

// DiagInvalidConstant is diag.invalidConstant (the class InvalidConstant has its name).
var DiagInvalidConstant = diagnostic.InvalidConstant

// Operator token types the translated code compares with.

type ASTTokenType = *scanner.TokenType

var (
	TokenType_AMPERSAND           = scanner.TokenTypeAmpersand
	TokenType_AMPERSAND_AMPERSAND = scanner.TokenTypeAmpersandAmpersand
	TokenType_BANG                = scanner.TokenTypeBang
	TokenType_BANG_EQ             = scanner.TokenTypeBangEq
	TokenType_BAR                 = scanner.TokenTypeBar
	TokenType_BAR_BAR             = scanner.TokenTypeBarBar
	TokenType_CARET               = scanner.TokenTypeCaret
	TokenType_EQ_EQ               = scanner.TokenTypeEqEq
	TokenType_GT                  = scanner.TokenTypeGt
	TokenType_GT_EQ               = scanner.TokenTypeGtEq
	TokenType_GT_GT               = scanner.TokenTypeGtGt
	TokenType_GT_GT_GT            = scanner.TokenTypeGtGtGt
	TokenType_LT                  = scanner.TokenTypeLt
	TokenType_LT_EQ               = scanner.TokenTypeLtEq
	TokenType_LT_LT               = scanner.TokenTypeLtLt
	TokenType_MINUS               = scanner.TokenTypeMinus
	TokenType_PERCENT             = scanner.TokenTypePercent
	TokenType_PLUS                = scanner.TokenTypePlus
	TokenType_QUESTION_QUESTION   = scanner.TokenTypeQuestionQuestion
	TokenType_SLASH               = scanner.TokenTypeSlash
	TokenType_STAR                = scanner.TokenTypeStar
	TokenType_TILDE               = scanner.TokenTypeTilde
	TokenType_TILDE_SLASH         = scanner.TokenTypeTildeSlash
)

// RecursiveAstVisitor: nodes without a Visit method visit their children.
func (this *constantExpressionsDependenciesFinderObj) VisitNode(n ast.Node) {
	n.VisitChildren(this.self)
}
func (this *constantFinderObj) VisitNode(n ast.Node)  { n.VisitChildren(this.self) }
func (this *referenceFinderObj) VisitNode(n ast.Node) { n.VisitChildren(this.self) }

// ConstantVisitor is a UnifyingAstVisitor: every node it has no Visit method for
// goes to VisitNode (the generalizing walk finds no intermediate Visit methods).
func (this *constantVisitorObj) GeneralizingAstVisitor() {}

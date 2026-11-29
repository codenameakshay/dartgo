package resolve

import (
	"reflect"

	"github.com/codenameakshay/dartgo/internal/ast"
	"github.com/codenameakshay/dartgo/internal/diagnostic"
	. "github.com/codenameakshay/dartgo/internal/model"
	"github.com/codenameakshay/dartgo/internal/scanner"
	"github.com/codenameakshay/dartgo/internal/typeinfer"
)

func rtAssertMutable(any) {}

// Syntax names the translated code uses that internal/ast spells differently.

type ASTTokenType = *scanner.TokenType
type ASTKeyword = *scanner.Keyword

var (
	TokenType_AMPERSAND_AMPERSAND    = scanner.TokenTypeAmpersandAmpersand
	TokenType_AMPERSAND_AMPERSAND_EQ = scanner.TokenTypeAmpersandAmpersandEq
	TokenType_BANG                   = scanner.TokenTypeBang
	TokenType_BANG_EQ                = scanner.TokenTypeBangEq
	TokenType_BANG_EQ_EQ             = scanner.TokenTypeBangEqEq
	TokenType_BAR_BAR                = scanner.TokenTypeBarBar
	TokenType_BAR_BAR_EQ             = scanner.TokenTypeBarBarEq
	TokenType_EQ                     = scanner.TokenTypeEq
	TokenType_EQ_EQ                  = scanner.TokenTypeEqEq
	TokenType_EQ_EQ_EQ               = scanner.TokenTypeEqEqEq
	TokenType_MINUS                  = scanner.TokenTypeMinus
	TokenType_MINUS_MINUS            = scanner.TokenTypeMinusMinus
	TokenType_PERIOD                 = scanner.TokenTypePeriod
	TokenType_PLUS                   = scanner.TokenTypePlus
	TokenType_PLUS_PLUS              = scanner.TokenTypePlusPlus
	TokenType_QUESTION               = scanner.TokenTypeQuestion
	TokenType_QUESTION_PERIOD        = scanner.TokenTypeQuestionPeriod
	TokenType_QUESTION_PERIOD_PERIOD = scanner.TokenTypeQuestionPeriodPeriod
	TokenType_QUESTION_QUESTION      = scanner.TokenTypeQuestionQuestion
	TokenType_QUESTION_QUESTION_EQ   = scanner.TokenTypeQuestionQuestionEq
	Keyword_FINAL                    = scanner.KeywordFinal
)

// The analyzer's visitor base classes. Dispatch is by method name (ast.Node.Accept).
type AstVisitor interface{}
type RecursiveAstVisitor interface{}
type GeneralizingAstVisitor interface{}
type ThrowingAstVisitor interface{}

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

type DiagnosticListener = *diagnostic.Listener

var DiagnosticListener_nullListener DiagnosticListener

func NewDiagnosticReporter(listener DiagnosticListener, source Source) DiagnosticReporter {
	return diagnostic.NewListenerReporter(listener, source)
}

type DiagnosticMessageImpl = DiagnosticMessage

func NewDiagnosticMessageImpl(filePath string, length int, message string, offset int, url *string) DiagnosticMessageImpl {
	return DiagnosticMessage{FilePath: filePath, Length: length, Message: message, Offset: offset, URL: url}
}

// Linker is what AstResolver needs of the summary2 linker.
type Linker interface {
	Inheritance() InheritanceManager3
}

// AnalysisOptions is the part of the analysis options the resolver reads.
type AnalysisOptions interface {
	StrictCasts() bool
	StrictInference() bool
	StrictRawTypes() bool
}

type analysisOptions struct{ strictCasts, strictInference, strictRawTypes bool }

func (o analysisOptions) StrictCasts() bool     { return o.strictCasts }
func (o analysisOptions) StrictInference() bool { return o.strictInference }
func (o analysisOptions) StrictRawTypes() bool  { return o.strictRawTypes }

func NewAnalysisOptions(strictCasts, strictInference, strictRawTypes bool) AnalysisOptions {
	return analysisOptions{strictCasts, strictInference, strictRawTypes}
}

type SourceRange struct{ offset, length int }

func NewSourceRange(offset, length int) SourceRange { return SourceRange{offset, length} }
func (r SourceRange) Offset() int                   { return r.offset }
func (r SourceRange) Length() int                   { return r.length }
func (r SourceRange) End() int                      { return r.offset + r.length }
func (r SourceRange) Contains(x int) bool           { return r.offset <= x && x < r.offset+r.length }

func ConditionallyStartInferenceLogging(enabled bool) {}
func StopInferenceLogging()                           {}

type MemberId interface{}

func ComputeMemberId(node ast.Node) MemberId { return nil }

// DefaultTypesBuilder is summary2's DefaultTypesBuilder, which lives in
// internal/link (it imports this package); link sets NewDefaultTypesBuilder.
type DefaultTypesBuilder interface {
	Build(nodes []ASTAstNode)
}

var NewDefaultTypesBuilder func(getTypeParameterNode func(FragmentImpl) ASTAstNode) DefaultTypesBuilder

// The shared analyzer's mixins the resolver embeds, named as the translated code refers to them.
type typeAnalyzerObj = typeinfer.TypeAnalyzerObj[ASTAstNodeImpl, StatementImpl, ASTExpressionImpl, PromotableElementImpl, DartPatternImpl, struct{}, InterfaceTypeImpl, InterfaceElementImpl]
type nullShortingMixinObj = typeinfer.NullShortingMixinObj[any, ASTExpressionImpl, PromotableElementImpl]

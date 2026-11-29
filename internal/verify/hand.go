package verify

import (
	"reflect"

	"github.com/codenameakshay/dartgo/internal/ast"
	. "github.com/codenameakshay/dartgo/internal/model"
	"github.com/codenameakshay/dartgo/internal/scanner"
)

func rtAssertMutable(any) {}

// The analyzer's visitor base classes. Dispatch is by method name (ast.Node.Accept).
type AstVisitor interface{}
type RecursiveAstVisitor interface{}
type SimpleAstVisitor interface{}
type GeneralizingAstVisitor interface{}

type NodeList[T ast.Node] = *ast.NodeList[T]
type NodeListImpl[T ast.Node] = *ast.NodeList[T]

func isNilNode(x any) bool {
	if x == nil {
		return true
	}
	v := reflect.ValueOf(x)
	return v.Kind() == reflect.Pointer && v.IsNil()
}

// Syntax names the translated code uses that internal/ast spells differently.
type ASTTokenType = *scanner.TokenType
type ASTKeyword = *scanner.Keyword
type ASTCombinator = ast.Combinator

var (
	TokenType_AMPERSAND_AMPERSAND         = scanner.TokenTypeAmpersandAmpersand
	TokenType_BANG                        = scanner.TokenTypeBang
	TokenType_BANG_EQ                     = scanner.TokenTypeBangEq
	TokenType_BAR_BAR                     = scanner.TokenTypeBarBar
	TokenType_COLON                       = scanner.TokenTypeColon
	TokenType_COMMA                       = scanner.TokenTypeComma
	TokenType_EQ_EQ                       = scanner.TokenTypeEqEq
	TokenType_GT_GT_GT                    = scanner.TokenTypeGtGtGt
	TokenType_HEXADECIMAL_WITH_SEPARATORS = scanner.TokenTypeHexadecimalWithSeparators
	TokenType_INT_WITH_SEPARATORS         = scanner.TokenTypeIntWithSeparators
	TokenType_MULTI_LINE_COMMENT          = scanner.TokenTypeMultiLineComment
	TokenType_QUESTION_PERIOD             = scanner.TokenTypeQuestionPeriod
	TokenType_QUESTION_PERIOD_PERIOD      = scanner.TokenTypeQuestionPeriodPeriod
	TokenType_QUESTION_QUESTION           = scanner.TokenTypeQuestionQuestion
	TokenType_QUESTION_QUESTION_EQ        = scanner.TokenTypeQuestionQuestionEq
	TokenType_SCRIPT_TAG                  = scanner.TokenTypeScriptTag
	TokenType_SINGLE_LINE_COMMENT         = scanner.TokenTypeSingleLineComment

	Keyword_AUGMENT  = scanner.KeywordAugment
	Keyword_EXTERNAL = scanner.KeywordExternal
	Keyword_FACTORY  = scanner.KeywordFactory
	Keyword_FINAL    = scanner.KeywordFinal
	Keyword_INOUT    = scanner.KeywordInout
	Keyword_NEW      = scanner.KeywordNew
	Keyword_OUT      = scanner.KeywordOut
	Keyword_VAR      = scanner.KeywordVar
)

// Character codes of package:charcode.
const (
	_STAB   = '\t'
	_SLF    = '\n'
	_SCR    = '\r'
	_SSPACE = ' '
	_SSTAR  = '*'
	_SSLASH = '/'
	_S_     = '_'
	_S0     = '0'
	_S9     = '9'
	_SAT    = '@'
	_SA     = 'A'
	_SC     = 'C'
	_SD     = 'D'
	_SE     = 'E'
	_SF     = 'F'
	_SH     = 'H'
	_SI     = 'I'
	_SK     = 'K'
	_SM     = 'M'
	_SN     = 'N'
	_SO     = 'O'
	_ST     = 'T'
	_SU     = 'U'
	_SX     = 'X'
	_SZ     = 'Z'
	_Sa     = 'a'
	_Sz     = 'z'
)

// rtMapSeqAs is rtMapSeq into a slice of a supertype R of the results.
func rtMapSeqAs[R, T, U any](s []T, f func(T) U) []R {
	out := make([]R, len(s))
	for i, x := range s {
		out[i] = any(f(x)).(R)
	}
	return out
}

// A Dart map lookup takes any key: a key of another type is absent.

func mapGetAs[K comparable, V any](m *OrderedMap[K, V], key any) V {
	if k, ok := key.(K); ok {
		return m.Get(k)
	}
	var zero V
	return zero
}

func mapGetPtrAs[K comparable, V any](m *OrderedMap[K, V], key any) *V {
	if k, ok := key.(K); ok {
		return m.GetPtr(k)
	}
	return nil
}

func setHasAs[K comparable](s *OrderedSet[K], key any) bool {
	k, ok := key.(K)
	return ok && s.Has(k)
}

// rtDerefNonNil is whereType<T>() over a list of T? whose T is a Go value type.
func rtDerefNonNil[T any](s []*T) []T {
	out := []T{}
	for _, p := range s {
		if p != nil {
			out = append(out, *p)
		}
	}
	return out
}

// rtNonNullList is a list that is not null: NodeList.Slice() is nil when empty.
func rtNonNullList[T any](s []T) []T {
	if s == nil {
		return []T{}
	}
	return s
}

// rtContainsP is List<T>.contains(x) of a T? x: null is not an element.
func rtContainsP[T comparable](s []T, p *T) bool {
	return p != nil && rtContains(s, *p)
}

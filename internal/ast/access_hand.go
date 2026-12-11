// Hand-written syntax tree API that the formatter needs and the generator does
// not derive: shared interfaces, ancestor and sibling lookups, precedence and the
// bodies the generated interface members call.

package ast

import (
	"sort"

	"github.com/codenameakshay/dartgo/internal/scanner"
)

// Assertion is the analyzer's Assertion: an assert statement or initializer.
type Assertion interface {
	Node
	AssertKeyword() *scanner.Token
	Comma() *scanner.Token
	Condition() Expression
	LeftParenthesis() *scanner.Token
	Message() Expression
	RightParenthesis() *scanner.Token
}

var (
	_ Assertion = (*AssertStatement)(nil)
	_ Assertion = (*AssertInitializer)(nil)
)

// Root is AstNode.root.
func Root(n Node) Node {
	for n.Parent() != nil {
		n = n.Parent()
	}
	return n
}

// ThisOrAncestorMatching is AstNode.thisOrAncestorMatching: n or its nearest
// ancestor for which pred holds, or the zero E (nil) when there is none. It panics
// when the match is not an E, as the Dart cast does.
func ThisOrAncestorMatching[E Node](n Node, pred func(Node) bool) E {
	for ; n != nil; n = n.Parent() {
		if pred(n) {
			return any(n).(E)
		}
	}
	var zero E
	return zero
}

// ThisOrAncestorOfType is AstNode.thisOrAncestorOfType: n or its nearest ancestor
// that is an E, or the zero E (nil).
func ThisOrAncestorOfType[E Node](n Node) E {
	for ; n != nil; n = n.Parent() {
		if e, ok := any(n).(E); ok {
			return e
		}
	}
	var zero E
	return zero
}

// FindPrevious is AstNode.findPrevious: the token before target, looked for from
// the node's first token and then from each ancestor's, or nil.
func FindPrevious(n Node, target *scanner.Token) *scanner.Token {
	for ; n != nil; n = n.Parent() {
		if t := findPreviousToken(n.BeginToken(), target); t != nil {
			return t
		}
	}
	return nil
}

// findPreviousToken is fasta's findPrevious(start, target).
func findPreviousToken(start, target *scanner.Token) *scanner.Token {
	if start == target || (target != nil && target.IsCommentToken()) {
		return nil
	}
	token := start
	if start.IsCommentToken() {
		token = start.CommentParent()
	}
	for {
		next := token.Next
		if next == target {
			return token
		}
		token = next
		if token.Type == scanner.TokenTypeEof {
			return nil
		}
	}
}

func lexicalOrder(nodes []Node) []Node {
	sort.SliceStable(nodes, func(i, j int) bool { return nodes[i].Offset() < nodes[j].Offset() })
	return nodes
}

// SortedCommentAndAnnotations is AnnotatedNode.sortedCommentAndAnnotations.
func SortedCommentAndAnnotations(n AnnotatedNode) []Node {
	var nodes []Node
	if c := n.DocumentationComment(); c != nil {
		nodes = append(nodes, c)
	}
	for _, a := range n.Metadata().Slice() {
		nodes = append(nodes, a)
	}
	return lexicalOrder(nodes)
}

// SortedDirectivesAndDeclarations is CompilationUnit.sortedDirectivesAndDeclarations.
func SortedDirectivesAndDeclarations(u *CompilationUnit) []Node {
	nodes := make([]Node, 0, u.directives.Len()+u.declarations.Len())
	for _, d := range u.directives.elems {
		nodes = append(nodes, d)
	}
	for _, d := range u.declarations.elems {
		nodes = append(nodes, d)
	}
	return lexicalOrder(nodes)
}

// IsNotEmpty is NodeList.isNotEmpty.
func (l *NodeList[E]) IsNotEmpty() bool { return len(l.elems) != 0 }

// IndexOf is NodeList.indexOf: the index of the node, or -1.
func (l *NodeList[E]) IndexOf(n Node) int {
	for i, e := range l.elems {
		if Node(e) == n {
			return i
		}
	}
	return -1
}

// Contains is NodeList.contains.
func (l *NodeList[E]) Contains(n Node) bool { return l.IndexOf(n) >= 0 }

// IndexWhere is NodeList.indexWhere with no start index.
func (l *NodeList[E]) IndexWhere(pred func(E) bool) int {
	for i, e := range l.elems {
		if pred(e) {
			return i
		}
	}
	return -1
}

// Any is NodeList.any.
func (l *NodeList[E]) Any(pred func(E) bool) bool { return l.IndexWhere(pred) >= 0 }

// ForEach is NodeList.forEach.
func (l *NodeList[E]) ForEach(f func(E)) {
	for _, e := range l.elems {
		f(e)
	}
}

// Precedence is the analyzer's Precedence: the binding strength of an expression.
type Precedence int

const (
	PrecedenceNone           Precedence = scanner.NO_PRECEDENCE
	PrecedenceAssignment     Precedence = scanner.ASSIGNMENT_PRECEDENCE
	PrecedenceCascade        Precedence = scanner.CASCADE_PRECEDENCE
	PrecedenceConditional    Precedence = scanner.CONDITIONAL_PRECEDENCE
	PrecedenceIfNull         Precedence = scanner.IF_NULL_PRECEDENCE
	PrecedenceLogicalOr      Precedence = scanner.LOGICAL_OR_PRECEDENCE
	PrecedenceLogicalAnd     Precedence = scanner.LOGICAL_AND_PRECEDENCE
	PrecedenceEquality       Precedence = scanner.EQUALITY_PRECEDENCE
	PrecedenceRelational     Precedence = scanner.RELATIONAL_PRECEDENCE
	PrecedenceBitwiseOr      Precedence = scanner.BITWISE_OR_PRECEDENCE
	PrecedenceBitwiseXor     Precedence = scanner.BITWISE_XOR_PRECEDENCE
	PrecedenceBitwiseAnd     Precedence = scanner.BITWISE_AND_PRECEDENCE
	PrecedenceShift          Precedence = scanner.SHIFT_PRECEDENCE
	PrecedenceAdditive       Precedence = scanner.ADDITIVE_PRECEDENCE
	PrecedenceMultiplicative Precedence = scanner.MULTIPLICATIVE_PRECEDENCE
	PrecedencePrefix         Precedence = scanner.PREFIX_PRECEDENCE
	PrecedencePostfix        Precedence = scanner.POSTFIX_PRECEDENCE
	PrecedencePrimary        Precedence = scanner.SELECTOR_PRECEDENCE
)

// PrecedenceForTokenType is Precedence.forTokenType.
func PrecedenceForTokenType(t *scanner.TokenType) Precedence { return Precedence(t.Precedence) }

// PatternPrecedence is the analyzer's PatternPrecedence.
type PatternPrecedence int

const (
	PatternPrecedenceLogicalOr PatternPrecedence = iota + 1
	PatternPrecedenceLogicalAnd
	PatternPrecedenceRelational
	PatternPrecedencePostfix
	PatternPrecedencePrimary
)

func expressionPrecedence(n Expression) Precedence {
	switch n := n.(type) {
	case *AsExpression, *IsExpression:
		return PrecedenceRelational
	case *AssignmentExpression, *PatternAssignment, *RethrowExpression, *ThrowExpression:
		return PrecedenceAssignment
	case *AwaitExpression, *PrefixExpression:
		return PrecedencePrefix
	case *BinaryExpression:
		return PrecedenceForTokenType(n.operator.Type)
	case *CascadeExpression:
		return PrecedenceCascade
	case *ConditionalExpression:
		return PrecedenceConditional
	case *FunctionReference:
		if n.typeArguments == nil {
			return n.function.Precedence()
		}
		return PrecedencePostfix
	case *ImplicitCallReference:
		if n.typeArguments == nil {
			return n.expression.Precedence()
		}
		return PrecedencePostfix
	case *TypeLiteral:
		if n.type_.typeArguments != nil || n.type_.importPrefix != nil {
			return PrecedencePostfix
		}
		return PrecedencePrimary
	case *AnonymousMethodInvocation, *ConstructorReference, *DotShorthandConstructorInvocation,
		*DotShorthandInvocation, *DotShorthandPropertyAccess, *ExtensionOverride,
		*FunctionExpressionInvocation, *IndexExpression, *MethodInvocation, *PostfixExpression,
		*PrefixedIdentifier, *PropertyAccess:
		return PrecedencePostfix
	}
	return PrecedencePrimary
}

func patternPrecedence(n DartPattern) PatternPrecedence {
	switch n.(type) {
	case *CastPattern, *NullAssertPattern, *NullCheckPattern:
		return PatternPrecedencePostfix
	case *LogicalAndPattern:
		return PatternPrecedenceLogicalAnd
	case *LogicalOrPattern:
		return PatternPrecedenceLogicalOr
	case *RelationalPattern:
		return PatternPrecedenceRelational
	}
	return PatternPrecedencePrimary
}

func unParenthesizedExpression(n *ParenthesizedExpression) Expression {
	var result Expression = n
	for {
		p, ok := result.(*ParenthesizedExpression)
		if !ok {
			return result
		}
		result = p.expression
	}
}

func unParenthesizedPattern(n *ParenthesizedPattern) DartPattern {
	var result DartPattern = n
	for {
		p, ok := result.(*ParenthesizedPattern)
		if !ok {
			return result
		}
		result = p.pattern
	}
}

func adjacentStringsValue(n *AdjacentStrings) *string {
	value := ""
	for _, s := range n.strings.elems {
		v := s.StringValue()
		if v == nil {
			return nil
		}
		value += *v
	}
	return &value
}

// RealTarget is the target of the node, or of the enclosing cascade when the
// node is a cascade section.
func (n *AnonymousMethodInvocation) RealTarget() Expression {
	if n.propIsCascaded() {
		return ancestorCascade(n).target
	}
	return n.target
}

func (n *IndexExpression) RealTarget() Expression {
	if n.propIsCascaded() {
		return ancestorCascade(n).target
	}
	return n.target
}

func (n *MethodInvocation) RealTarget() Expression {
	if n.propIsCascaded() {
		return ancestorCascade(n).target
	}
	return n.target
}

func (n *PropertyAccess) RealTarget() Expression {
	if n.propIsCascaded() {
		return ancestorCascade(n).target
	}
	return n.target
}

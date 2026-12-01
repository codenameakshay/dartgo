// Compatibility hooks for the retained V1 parser and resolver API.
package ast

import "github.com/codenameakshay/dartgo/internal/scanner"

type DotShorthandMixin interface {
	Node
	Argument
	CollectionElement
	Expression
	RecordLiteralField
	isDotShorthandMixin()
	IsDotShorthand() bool
	SetIsDotShorthand(bool)
}
type RewrittenMethodInvocation interface {
	Node
	Argument
	CollectionElement
	Expression
	RecordLiteralField
	isRewrittenMethodInvocation()
}

func (n *MethodInvocation) SetOperator(v *scanner.Token)                  { n.operator = v }
func (n *AnonymousMethodInvocation) isDotShorthandMixin()                 {}
func (n *DotShorthandConstructorInvocation) isDotShorthandMixin()         {}
func (n *DotShorthandConstructorInvocation) isRewrittenMethodInvocation() {}
func (n *DotShorthandInvocation) isDotShorthandMixin()                    {}
func (n *DotShorthandPropertyAccess) isDotShorthandMixin()                {}
func (n *FunctionExpressionInvocation) isDotShorthandMixin()              {}
func (n *FunctionExpressionInvocation) isRewrittenMethodInvocation()      {}
func (n *FunctionReference) isDotShorthandMixin()                         {}
func (n *IndexExpression) isDotShorthandMixin()                           {}
func (n *MethodInvocation) isDotShorthandMixin()                          {}
func (n *PostfixExpression) isDotShorthandMixin()                         {}
func (n *PropertyAccess) isDotShorthandMixin()                            {}

// SetAugmentKeyword preserves the existing constructor signature while exposing
// the 3.14 primary-constructor-body token to the builder.
func (n *PrimaryConstructorBody) SetAugmentKeyword(token *scanner.Token) { n.augmentKeyword = token }

// Port of front_end/chain_builder.dart.
package format

import (
	"github.com/codenameakshay/dartgo/internal/ast"
	"github.com/codenameakshay/dartgo/internal/scanner"
)

// ChainBuilder creates ChainPieces from method calls and property accesses,
// along with postfix operations that follow them.
type ChainBuilder struct {
	visitor *AstNodeVisitor

	root ast.Expression

	target Piece

	allowSplitInTarget bool

	hasSingleElementTarget bool

	calls []*ChainCall
}

// NewChainBuilder is ChainBuilder(visitor, root).
func NewChainBuilder(visitor *AstNodeVisitor, root ast.Expression) *ChainBuilder {
	b := &ChainBuilder{visitor: visitor, root: root}

	if cascade, ok := root.(*ast.CascadeExpression); ok {
		b.visitTarget(cascade.Target(), true)

		for _, section := range cascade.CascadeSections().Slice() {
			piece := b.visitor.NodePiece(section, false, NodeContextNone)

			var callType CallType
			_, isLeading := piece.(*LeadingCommentPiece)
			invocation, isInvocation := section.(*ast.MethodInvocation)
			switch {
			case isLeading:
				callType = CallTypeUnsplittableCall

			case isInvocation && invocation.Target() != nil:
				callType = CallTypeUnsplittableCall

			case isInvocation && CanSplit(nodeListToNodes(invocation.ArgumentList().Arguments().Slice()), invocation.ArgumentList().RightParenthesis()):
				callType = CallTypeSplittableCall

			default:
				callType = CallTypeUnsplittableCall
			}

			b.calls = append(b.calls, NewChainCall(piece, callType))
		}
	} else {
		b.unwrapCall(root)
	}

	return b
}

// BuildCascade builds a ChainPiece for a series of cascade sections.
func (b *ChainBuilder) BuildCascade() Piece {
	blockCallIndex := -1
	if len(b.calls) == 1 && b.calls[0].CanSplit() {
		blockCallIndex = 0
	}

	chain := NewChainPiece(
		b.target,
		b.calls,
		true,
		0,
		blockCallIndex,
		IndentCascade,
		b.allowSplitInTarget,
		b.hasSingleElementTarget,
		b.visitor.Style.Is3Dot7(),
	)

	if !AllowInline(b.root.(*ast.CascadeExpression)) {
		chain.Pin(StateSplit)
	}

	return chain
}

// Build builds a ChainPiece for a series of method calls and property
// accesses.
func (b *ChainBuilder) Build(isCascadeTarget bool) Piece {
	if len(b.calls) == 0 {
		return b.target
	}

	leadingProperties := 0
	for leadingProperties < len(b.calls) &&
		b.calls[leadingProperties].Type == CallTypeProperty {
		leadingProperties++
	}

	leadingUnsplittable := leadingProperties
	for leadingUnsplittable < len(b.calls) &&
		!b.calls[leadingUnsplittable].CanSplit() {
		leadingUnsplittable++
	}

	lastCallIndex := len(b.calls) - 1
	if !b.calls[lastCallIndex].CanSplit() &&
		len(b.calls) > 1 &&
		b.calls[lastCallIndex-1].Type == CallTypeBlockFormatCall {
		lastCallIndex = len(b.calls) - 2
	}

	blockCallIndex := -1
	if leadingUnsplittable == lastCallIndex &&
		b.calls[lastCallIndex].CanSplit() {
		blockCallIndex = lastCallIndex
	} else if b.calls[lastCallIndex].Type == CallTypeBlockFormatCall {
		blockCallIndex = lastCallIndex
	}

	indent := IndentExpression
	if isCascadeTarget {
		indent = IndentCascade
	}
	return NewChainPiece(
		b.target,
		b.calls,
		false,
		leadingProperties,
		blockCallIndex,
		indent,
		b.allowSplitInTarget,
		b.hasSingleElementTarget,
		b.visitor.Style.Is3Dot7(),
	)
}

func (b *ChainBuilder) unwrapCall(expression ast.Expression) {
	if LooksLikeStaticCall(expression) {
		b.visitTarget(expression, false)
		return
	}

	switch e := expression.(type) {
	case *ast.MethodInvocation:
		if e.Target() == nil {
			break
		}
		b.unwrapCall(e.Target())

		callType := CallTypeUnsplittableCall

		if CanSplit(nodeListToNodes(e.ArgumentList().Arguments().Slice()), e.ArgumentList().RightParenthesis()) {
			callType = CallTypeSplittableCall
		}

		callPiece := b.visitor.Pieces.Build(func() {
			b.visitor.Pieces.Token(e.Operator(), false, false, false)
			b.visitor.Pieces.Visit(e.MethodName(), false, false, NodeContextNone)
			if e.TypeArguments() != nil {
				b.visitor.Pieces.Visit(e.TypeArguments(), false, false, NodeContextNone)
			}

			arguments := b.visitor.Pieces.Build(func() {
				b.visitor.WriteArgumentList(e.ArgumentList())
			}, nil, false)

			if list, ok := arguments.(*ListPiece); ok && list.HasBlockElement() {
				callType = CallTypeBlockFormatCall
			}

			b.visitor.Pieces.Add(arguments)
		}, nil, false)

		b.calls = append(b.calls, NewChainCall(callPiece, callType))
		return

	case *ast.PropertyAccess:
		if e.Target() == nil {
			break
		}
		b.unwrapCall(e.Target())

		piece := b.visitor.Pieces.Build(func() {
			b.visitor.Pieces.Token(e.Operator(), false, false, false)
			b.visitor.Pieces.Visit(e.PropertyName(), false, false, NodeContextNone)
		}, nil, false)

		b.calls = append(b.calls, NewChainCall(piece, CallTypeProperty))
		return

	case *ast.PrefixedIdentifier:
		b.unwrapCall(e.Prefix())

		piece := b.visitor.Pieces.Build(func() {
			b.visitor.Pieces.Token(e.Period(), false, false, false)
			b.visitor.Pieces.Visit(e.Identifier(), false, false, NodeContextNone)
		}, nil, false)

		b.calls = append(b.calls, NewChainCall(piece, CallTypeProperty))
		return

	case *ast.FunctionExpressionInvocation:
		b.unwrapPostfix(e, e.Function(), func(target Piece) Piece {
			return b.visitor.Pieces.Build(func() {
				b.visitor.Pieces.Add(target)
				if e.TypeArguments() != nil {
					b.visitor.Pieces.Visit(e.TypeArguments(), false, false, NodeContextNone)
				}
				b.visitor.Pieces.Visit(e.ArgumentList(), false, false, NodeContextNone)
			}, nil, false)
		})
		return

	case *ast.IndexExpression:
		if e.Target() == nil {
			break
		}
		b.unwrapPostfix(e, e.Target(), func(target Piece) Piece {
			return b.visitor.Pieces.Build(func() {
				b.visitor.Pieces.Add(target)
				b.visitor.WriteIndexExpression(e)
			}, nil, false)
		})
		return

	case *ast.PostfixExpression:
		if e.Operator().Type != scanner.TokenTypeBang {
			break
		}
		b.unwrapPostfix(e, e.Operand(), func(target Piece) Piece {
			return b.visitor.Pieces.Build(func() {
				b.visitor.Pieces.Add(target)
				b.visitor.Pieces.Token(e.Operator(), false, false, false)
			}, nil, false)
		})
		return
	}

	b.visitTarget(expression, false)
}

func (b *ChainBuilder) visitTarget(target ast.Expression, cascadeTarget bool) {
	b.initializeTargetProperties(target)
	context := NodeContextNone
	if cascadeTarget {
		context = NodeContextCascadeTarget
	}
	b.target = b.visitor.NodePiece(target, false, context)
}

func (b *ChainBuilder) unwrapPostfix(expression, postfixPart ast.Expression, createPostfix func(target Piece) Piece) {
	b.unwrapCall(postfixPart)

	if len(b.calls) == 0 {
		if b.visitor.Style.AvoidSplittingSingleElementCallChainTargets() {
			b.initializeTargetProperties(expression)
		}

		b.target = createPostfix(b.target)
	} else {
		b.calls[len(b.calls)-1].WrapPostfix(createPostfix)
	}
}

func (b *ChainBuilder) initializeTargetProperties(target ast.Expression) {
	b.allowSplitInTarget = CanBlockSplit(target)

	b.hasSingleElementTarget =
		b.visitor.Style.AvoidSplittingSingleElementCallChainTargets() &&
			HasSingleElement(target)
}

// Port of ast_extensions.dart. The Dart extension members are free functions;
// where two extensions share a member name the function carries the receiver type.
package format

import (
	"github.com/codenameakshay/dartgo/internal/ast"
	"github.com/codenameakshay/dartgo/internal/scanner"
)

// AstNodes is the elements of a node list as plain nodes.
func AstNodes[E ast.Node](list *ast.NodeList[E]) []ast.Node {
	nodes := make([]ast.Node, 0, list.Len())
	for _, e := range list.Slice() {
		nodes = append(nodes, e)
	}
	return nodes
}

func argumentNodes(list *ast.NodeList[ast.Argument]) []ast.Node { return AstNodes(list) }

// BlockFormatTypeAstNode is AstNodeExtensions.blockFormatType.
func BlockFormatTypeAstNode(n ast.Node) BlockFormat {
	switch n := n.(type) {
	case *ast.AdjacentStrings:
		if IndentStrings(n) {
			return BlockFormatIndentedAdjacentStrings
		}
		return BlockFormatUnindentedAdjacentStrings
	case *ast.NamedArgument:
		return BlockFormatTypeExpression(n.ArgumentExpression())
	case ast.Expression:
		return BlockFormatTypeExpression(n)
	}
	return BlockFormatNone
}

// FirstNonCommentToken is AstNodeExtensions.firstNonCommentToken.
func FirstNonCommentToken(n ast.Node) *scanner.Token {
	switch n := n.(type) {
	case ast.AnnotatedNode:
		if n.Metadata().IsNotEmpty() {
			return n.Metadata().First().BeginToken()
		}
		return n.FirstTokenAfterCommentAndMetadata()
	case *ast.PatternVariableDeclarationStatement:
		return FirstNonCommentToken(n.Declaration())
	case *ast.VariableDeclarationStatement:
		return FirstNonCommentToken(n.Variables())
	}
	return n.BeginToken()
}

// CommaAfter is AstNodeExtensions.commaAfter.
func CommaAfter(n ast.Node) *scanner.Token {
	next := n.EndToken().Next
	if next.Type == scanner.TokenTypeComma {
		return next
	}

	if next.Type == scanner.TokenTypeQuestion && next.Next.Type == scanner.TokenTypeComma {
		return next.Next
	}

	return nil
}

// HasCommaAfter is AstNodeExtensions.hasCommaAfter.
func HasCommaAfter(n ast.Node) bool { return CommaAfter(n) != nil }

// HasNonEmptyBody is AstNodeExtensions.hasNonEmptyBody.
func HasNonEmptyBody(n ast.Node) bool {
	var body ast.Node
	switch n := n.(type) {
	case *ast.MethodDeclaration:
		body = n.Body()
	case *ast.FunctionDeclarationStatement:
		body = n.FunctionDeclaration().FunctionExpression().Body()
	case *ast.FunctionDeclaration:
		body = n.FunctionExpression().Body()
	}

	b, ok := body.(*ast.BlockFunctionBody)
	return ok && b.Block().Statements().IsNotEmpty()
}

// IsCollectionLiteral is AstNodeExtensions.isCollectionLiteral.
func IsCollectionLiteral(n ast.Node) bool {
	switch n.(type) {
	case *ast.ListLiteral, *ast.RecordLiteral, *ast.SetOrMapLiteral:
		return true
	}
	return false
}

// IsControlFlowElement is AstNodeExtensions.isControlFlowElement.
func IsControlFlowElement(n ast.Node) bool {
	switch n.(type) {
	case *ast.IfElement, *ast.ForElement:
		return true
	}
	return false
}

// IsFunctionExpressionBody is AstNodeExtensions.isFunctionExpressionBody.
func IsFunctionExpressionBody(n ast.Node) bool {
	parent, ok := n.Parent().(*ast.FunctionExpression)
	if !ok {
		return false
	}
	_, isDeclaration := parent.Parent().(*ast.FunctionDeclaration)
	return !isDeclaration
}

// IsSpreadCollection is AstNodeExtensions.isSpreadCollection.
func IsSpreadCollection(n ast.Node) bool { return SpreadCollectionBracket(n) != nil }

// SpreadCollectionBracket is AstNodeExtensions.spreadCollectionBracket.
func SpreadCollectionBracket(n ast.Node) *scanner.Token {
	if node, ok := n.(*ast.SpreadElement); ok {
		switch expression := node.Expression().(type) {
		case *ast.ListLiteral:
			if CanSplit(expression.Elements().Slice(), expression.RightBracket()) {
				return expression.LeftBracket()
			}
		case *ast.SetOrMapLiteral:
			if CanSplit(expression.Elements().Slice(), expression.RightBracket()) {
				return expression.LeftBracket()
			}
		}
	}

	return nil
}

// SpreadCollection is AstNodeExtensions.spreadCollection.
func SpreadCollection(n ast.Node) *ast.SpreadElement {
	node, ok := n.(*ast.SpreadElement)
	if !ok {
		return nil
	}

	switch expression := node.Expression().(type) {
	case *ast.ListLiteral:
		if CanSplit(expression.Elements().Slice(), expression.RightBracket()) {
			return node
		}
	case *ast.SetOrMapLiteral:
		if CanSplit(expression.Elements().Slice(), expression.RightBracket()) {
			return node
		}
	}
	return nil
}

// HasCommaAfterIterable is AstIterableExtensions.hasCommaAfter.
func HasCommaAfterIterable[E ast.Node](nodes []E) bool {
	return len(nodes) != 0 && HasCommaAfter(nodes[len(nodes)-1])
}

// CanSplit is AstIterableExtensions.canSplit.
func CanSplit[E ast.Node](nodes []E, rightBracket *scanner.Token) bool {
	return len(nodes) != 0 || rightBracket.PrecedingComments() != nil
}

// ContainsLineComments is AstIterableExtensions.containsLineComments. The right
// bracket may be nil.
func ContainsLineComments[E ast.Node](nodes []E, rightBracket *scanner.Token) bool {
	for _, element := range nodes {
		if HasLineCommentBefore(element.BeginToken()) {
			return true
		}
	}
	return rightBracket != nil && HasLineCommentBefore(rightBracket)
}

// IsHomogeneousCollectionBody is ExpressionExtensions.isHomogeneousCollectionBody.
func IsHomogeneousCollectionBody(e ast.Expression) bool {
	switch e.(type) {
	case *ast.ListLiteral, *ast.SetOrMapLiteral:
		return true
	}
	return false
}

// CanBlockSplitExpression is ExpressionExtensions.canBlockSplit.
func CanBlockSplitExpression(e ast.Expression) bool {
	return BlockFormatTypeExpression(e) != BlockFormatNone
}

// CanBlockSplitDartPattern is PatternExtensions.canBlockSplit.
func CanBlockSplitDartPattern(p ast.DartPattern) bool {
	switch p := p.(type) {
	case *ast.ConstantPattern:
		return CanBlockSplitExpression(p.Expression())
	case *ast.ListPattern:
		return CanSplit(p.Elements().Slice(), p.RightBracket())
	case *ast.MapPattern:
		return CanSplit(p.Elements().Slice(), p.RightBracket())
	case *ast.ObjectPattern:
		return CanSplit(p.Fields().Slice(), p.RightParenthesis())
	case *ast.RecordPattern:
		return CanSplit(p.Fields().Slice(), p.RightParenthesis())
	}
	return false
}

// CanBlockSplit dispatches to CanBlockSplitExpression or CanBlockSplitDartPattern.
func CanBlockSplit(n ast.Node) bool {
	switch n := n.(type) {
	case ast.Expression:
		return CanBlockSplitExpression(n)
	case ast.DartPattern:
		return CanBlockSplitDartPattern(n)
	}
	return false
}

// BlockFormatTypeExpression is ExpressionExtensions.blockFormatType.
func BlockFormatTypeExpression(e ast.Expression) BlockFormat {
	switch e := e.(type) {
	case *ast.CascadeExpression:
		if e.CascadeSections().Len() == 1 && CanBlockSplitExpression(e.Target()) {
			return BlockFormatInvocation
		}

	case *ast.FunctionExpression:
		if body, ok := e.Body().(*ast.BlockFunctionBody); ok &&
			CanSplit(body.Block().Statements().Slice(), body.Block().RightBracket()) {
			return BlockFormatFunction
		}

	case *ast.FunctionExpressionInvocation:
		if function, ok := e.Function().(*ast.FunctionExpression); ok &&
			BlockFormatTypeExpression(function) == BlockFormatFunction {
			return BlockFormatFunction
		}
		if CanSplit(e.ArgumentList().Arguments().Slice(), e.ArgumentList().RightParenthesis()) {
			return BlockFormatInvocation
		}

	case *ast.ListLiteral:
		if CanSplit(e.Elements().Slice(), e.RightBracket()) {
			return BlockFormatCollection
		}
	case *ast.SetOrMapLiteral:
		if CanSplit(e.Elements().Slice(), e.RightBracket()) {
			return BlockFormatCollection
		}
	case *ast.RecordLiteral:
		if CanSplit(e.Fields().Slice(), e.RightParenthesis()) {
			return BlockFormatCollection
		}
	case *ast.SwitchExpression:
		if CanSplit(e.Cases().Slice(), e.RightBracket()) {
			return BlockFormatCollection
		}

	case *ast.InstanceCreationExpression:
		if CanSplit(e.ArgumentList().Arguments().Slice(), e.ArgumentList().RightParenthesis()) {
			return BlockFormatInvocation
		}
	case *ast.MethodInvocation:
		if CanSplit(e.ArgumentList().Arguments().Slice(), e.ArgumentList().RightParenthesis()) {
			return BlockFormatInvocation
		}

	case *ast.StringInterpolation:
		if e.IsMultiline() {
			return BlockFormatCollection
		}
	case *ast.SimpleStringLiteral:
		if e.IsMultiline() {
			return BlockFormatCollection
		}

	case *ast.ParenthesizedExpression:
		return BlockFormatTypeExpression(e.Expression())

	case *ast.AwaitExpression:
		return BlockFormatTypeExpression(e.Expression())
	}
	return BlockFormatNone
}

// HasSingleElement is ExpressionExtensions.hasSingleElement.
func HasSingleElement(e ast.Expression) bool {
	expression := e
loop:
	for {
		switch x := expression.(type) {
		case *ast.ParenthesizedExpression:
			expression = x.Expression()
		case *ast.AwaitExpression:
			expression = x.Expression()
		case *ast.PostfixExpression:
			expression = x.Operand()
		default:
			break loop
		}
	}

	switch x := expression.(type) {
	case *ast.MethodInvocation:
		return x.ArgumentList().Arguments().Len() == 1
	case *ast.InstanceCreationExpression:
		return x.ArgumentList().Arguments().Len() == 1
	case *ast.FunctionExpressionInvocation:
		return x.ArgumentList().Arguments().Len() == 1
	case *ast.ListLiteral:
		return x.Elements().Len() == 1
	case *ast.SetOrMapLiteral:
		return x.Elements().Len() == 1
	case *ast.RecordLiteral:
		return x.Fields().Len() == 1
	}
	return false
}

// IsTrailingCommaArgument is ExpressionExtensions.isTrailingCommaArgument.
func IsTrailingCommaArgument(e ast.Expression) bool {
	parent := e.Parent()
	if named, ok := parent.(*ast.NamedArgument); ok {
		parent = named.Parent()
	}

	argumentList, ok := parent.(*ast.ArgumentList)
	return ok && HasCommaAfterIterable(argumentList.Arguments().Slice())
}

// LooksLikeStaticCall is ExpressionExtensions.looksLikeStaticCall.
func LooksLikeStaticCall(n ast.Node) bool {
	node, ok := n.(*ast.MethodInvocation)
	if !ok {
		return false
	}
	if node.Target() == nil {
		return false
	}

	if _, ok := node.Target().(*ast.SimpleIdentifier); ok &&
		looksLikeClassName(node.MethodName().Name()) {
		return true
	}

	target := node.Target()
	if prefixed, ok := target.(*ast.PrefixedIdentifier); ok {
		target = prefixed.Identifier()
	}

	identifier, ok := target.(*ast.SimpleIdentifier)
	return ok && looksLikeClassName(identifier.Name())
}

func looksLikeClassName(name string) bool {
	if name == "bool" {
		return true
	}
	if name == "double" {
		return true
	}
	if name == "int" {
		return true
	}
	if name == "num" {
		return true
	}

	const (
		underscore = 95
		capitalA   = 65
		capitalZ   = 90
		lowerA     = 97
		lowerZ     = 122
	)

	start := 0
	firstChar := name[start]
	start++

	if firstChar == underscore {
		if len(name) == 1 {
			return false
		}
		firstChar = name[start]
		start++
	}

	if firstChar < capitalA || firstChar > capitalZ {
		return false
	}

	for i := start; i < len(name); i++ {
		char := name[i]
		if char >= lowerA && char <= lowerZ {
			return true
		}
	}

	return false
}

// AllowInline is CascadeExpressionExtensions.allowInline.
func AllowInline(c *ast.CascadeExpression) bool {
	if c.CascadeSections().Len() > 1 {
		return false
	}

	switch c.Target().(type) {
	case *ast.ConditionalExpression, *ast.BinaryExpression, *ast.PrefixExpression, *ast.AwaitExpression:
		return false
	}
	return true
}

// IndentStrings is AdjacentStringsExtensions.indentStrings.
func IndentStrings(n *ast.AdjacentStrings) bool {
	switch parent := n.Parent().(type) {
	case *ast.ArgumentList:
		return hasOtherStringArgument(n, argumentNodes(parent.Arguments()))

	case ast.Assertion:
		return hasOtherStringArgument(n, assertionArguments(parent))
	}
	return true
}

// IndentStrings3Dot7 is AdjacentStringsExtensions.indentStrings3Dot7.
func IndentStrings3Dot7(n *ast.AdjacentStrings) bool {
	switch parent := n.Parent().(type) {
	case *ast.ArgumentList:
		return hasOtherStringArgument(n, argumentNodes(parent.Arguments()))

	case ast.Assertion:
		return hasOtherStringArgument(n, assertionArguments(parent))

	case *ast.VariableDeclaration:
		return false
	case *ast.AssignmentExpression:
		if ast.Node(parent.RightHandSide()) == ast.Node(n) {
			return false
		}

	case *ast.MapLiteralEntry:
		if ast.Node(parent.Value()) == ast.Node(n) {
			return false
		}
	case *ast.NamedArgument:
		return false
	case *ast.RecordLiteralNamedField:
		return false

	case *ast.ExpressionFunctionBody:
		return false
	}
	return true
}

func assertionArguments(a ast.Assertion) []ast.Node {
	arguments := []ast.Node{a.Condition()}
	if a.Message() != nil {
		arguments = append(arguments, a.Message())
	}
	return arguments
}

func hasOtherStringArgument(n *ast.AdjacentStrings, arguments []ast.Node) bool {
	for _, argument := range arguments {
		if argument != ast.Node(n) {
			if _, ok := argument.(ast.StringLiteral); ok {
				return true
			}
		}
	}
	return false
}

// HasCommaBefore is TokenExtensions.hasCommaBefore.
func HasCommaBefore(t *scanner.Token) bool {
	return t.Previous != nil && t.Previous.Type == scanner.TokenTypeComma
}

// HasLineCommentBefore is TokenExtensions.hasLineCommentBefore.
func HasLineCommentBefore(t *scanner.Token) bool {
	for comment := t.PrecedingComments(); comment != nil; comment = comment.Next {
		if comment.Type == scanner.TokenTypeSingleLineComment {
			return true
		}
	}

	return false
}

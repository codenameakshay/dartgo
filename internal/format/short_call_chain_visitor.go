// Port of short/call_chain_visitor.dart.
package format

import (
	"github.com/codenameakshay/dartgo/internal/ast"
	"github.com/codenameakshay/dartgo/internal/scanner"
)

// CallChainVisitor handles visiting and writing a chained series of "selectors": method
// invocations, property accesses, prefixed identifiers, index expressions, and
// null-assertion operators.
//
// The AST nests selectors bottom up, so visiting it from the top down visits them from
// right to left. This organizes them as a series from left to right with two tiers: an
// outer list of method calls and property accesses, each of which may have postfix
// selectors attached.
type CallChainVisitor struct {
	visitor *SourceVisitor

	// target is the initial target of the call chain.
	target ast.Expression

	// properties is the list of dotted names at the start of the call chain. It is empty
	// if the target is not a SimpleIdentifier.
	properties []callSelector

	// calls are the mixed method calls and property accesses in the call chain in the
	// order that they appear in the source reading from left to right.
	calls []callSelector

	// blockCalls are the method calls containing block function literals that break the
	// method chain and escape its indentation. They must be contiguous and must be a
	// suffix of the list of calls (except for the one allowed hanging call).
	blockCalls []callSelector

	// hangingCall is, if there is one or more block calls and a single chained expression
	// after that, that expression.
	hangingCall *callSelector

	// ruleEnabled is whether a Rule is currently active for the call chain.
	ruleEnabled bool

	// spanEnded is whether the span wrapping the call chain has ended.
	spanEnded bool

	// propertyRule is, after the properties are visited (if there are any), the rule used
	// to split between them.
	propertyRule *Rule
}

// visitCallChain visits the method chain contained in node, the outermost expression
// containing the chained "." operators.
func (v *SourceVisitor) visitCallChain(node ast.Expression) {
	// Flatten the call chain tree to a list of selectors with postfix
	// expressions. The chains inside this one put their selectors after these.
	start := len(v.selectors)
	target := unwrapTarget(node, start, &v.selectors)
	end := len(v.selectors)

	c := newCallChainVisitor(v, target, v.selectors[start:end:end])
	c.visit()

	clear(v.selectors[start:])
	v.selectors = v.selectors[:start]
}

// newCallChainVisitor creates a new call chain visitor for calls on target.
func newCallChainVisitor(visitor *SourceVisitor, target ast.Expression, calls []callSelector) (c CallChainVisitor) {
	c.visitor, c.target = visitor, target

	// An expression that starts with a series of dotted names gets treated a
	// little specially. We don't force leading properties to split with the
	// rest of the chain. Allows code like:
	//
	//     address.street.number
	//       .toString()
	//       .length;
	if isSimpleIdentifier(unwrapNullAssertion(c.target)) {
		n := 0
		for n < len(calls) && calls[n].isProperty() {
			n++
		}
		c.properties, calls = calls[:n], calls[n:]
	}

	// Separate out the block calls, if there are any.
	firstBlockCall := -1
	for i := range calls {
		if calls[i].isBlockCall(visitor) {
			if firstBlockCall == -1 {
				firstBlockCall = i
			}
		} else if firstBlockCall != -1 {
			// We found a non-block call after a block call.
			if i == len(calls)-1 {
				// It's the one allowed hanging one, so it's OK.
				c.hangingCall = &calls[i]
				break
			}

			// Don't allow any of the calls to be block formatted.
			firstBlockCall = -1
			break
		}
	}

	if firstBlockCall != -1 {
		c.blockCalls = calls[firstBlockCall:]
		if c.hangingCall != nil {
			c.blockCalls = c.blockCalls[:len(c.blockCalls)-1]
		}
		calls = calls[:firstBlockCall]
	}
	c.calls = calls
	return c
}

func isSimpleIdentifier(expression ast.Expression) bool {
	_, ok := expression.(*ast.SimpleIdentifier)
	return ok
}

// visit builds chunks for the call chain.
func (c *CallChainVisitor) visit() {
	visitor := c.visitor
	visitor.nestExpression()

	// Try to keep the entire method invocation one line.
	visitor.builder.startSpan(CostNormal)

	// If a split in the target expression forces the first `.` to split, then
	// start the rule now so that it surrounds the target.
	splitOnTarget := forcesSplit(c.target)

	if splitOnTarget {
		if len(c.properties) > 1 {
			c.propertyRule = visitor.memory.NewPositionalRule(nil, len(c.properties), 0, 0)
			visitor.builder.startLazyRule(c.propertyRule)
		} else {
			c.enableRule(true)
		}
	}

	visitor.visit(c.target)

	// Leading properties split like positional arguments: either not at all,
	// before one ".", or before all of them.
	if len(c.properties) == 1 {
		visitor.soloZeroSplit()
		c.properties[0].write(c)
	} else if len(c.properties) > 1 {
		if !splitOnTarget {
			c.propertyRule = visitor.memory.NewPositionalRule(nil, len(c.properties), 0, 0)
			visitor.builder.startRule(c.propertyRule)
		}

		for i := range c.properties {
			c.propertyRule.beforeArgument(visitor.zeroSplit())
			c.properties[i].write(c)
		}

		visitor.builder.endRule()
	}

	// Indent any block arguments in the chain that don't get special formatting
	// below. Only do this if there is more than one argument to avoid spurious
	// indentation in cases like:
	//
	//     object.method(wrapper(() {
	//       body;
	//     });
	if len(c.calls) > 1 {
		visitor.builder.startBlockArgumentNesting()
	}

	// The chain of calls splits atomically (either all or none). Any block
	// arguments inside them get indented to line up with the `.`.
	for i := range c.calls {
		c.enableRule(false)
		visitor.zeroSplit()
		c.calls[i].write(c)
	}

	if len(c.calls) > 1 {
		visitor.builder.endBlockArgumentNesting()
	}

	// If there are block calls, end the chain and write those without any
	// extra indentation.
	if c.blockCalls != nil {
		c.enableRule(false)
		visitor.zeroSplit()
		c.disableRule()

		for i := range c.blockCalls {
			c.blockCalls[i].write(c)
		}

		// If there is a hanging call after the last block, write it without any
		// split before the ".".
		if c.hangingCall != nil {
			c.hangingCall.write(c)
		}
	}

	c.disableRule()
	c.endSpan()
	visitor.unnest()
}

// forcesSplit is whether the method chain should split if a split occurs inside
// expression.
//
// In most cases, splitting in a method chain's target forces the chain to split too.
// However, if the target is a collection or function literal (or an argument list ending
// in one of those), we don't want to split.
func forcesSplit(expression ast.Expression) bool {
	// Unwrap parentheses.
	for {
		parenthesized, ok := expression.(*ast.ParenthesizedExpression)
		if !ok {
			break
		}
		expression = parenthesized.Expression()
	}

	// Don't split right after a collection literal.
	if IsCollectionLiteral(expression) {
		return false
	}

	// Don't split right after a non-empty curly-bodied function.
	//
	// If the expression ends in an argument list, base the splitting on the
	// last argument.
	var argumentList *ast.ArgumentList
	switch e := expression.(type) {
	case *ast.FunctionExpression:
		body, ok := e.Body().(*ast.BlockFunctionBody)
		return ok && body.Block().Statements().IsEmpty()
	case *ast.MethodInvocation:
		argumentList = e.ArgumentList()
	case *ast.InstanceCreationExpression:
		argumentList = e.ArgumentList()
	case *ast.FunctionExpressionInvocation:
		argumentList = e.ArgumentList()
	}

	// Any other kind of expression always splits.
	if argumentList == nil || argumentList.Arguments().IsEmpty() {
		return true
	}

	argument := argumentList.Arguments().Last()

	// If the argument list has a trailing comma, treat it like a collection.
	if HasCommaAfter(argument) {
		return false
	}

	return forcesSplit(argument.ArgumentExpression())
}

// beforeMethodArguments is called when a method selector has written its name and is
// about to write the argument list.
func (c *CallChainVisitor) beforeMethodArguments(selector *callSelector) {
	// If we don't have any block calls, stop the rule after the last method
	// call name, but before its arguments. This allows unsplit chains where
	// the last argument list wraps, like:
	//
	//     foo().bar().baz(
	//         argument, list);
	if c.blockCalls == nil && len(c.calls) != 0 && selector == &c.calls[len(c.calls)-1] {
		c.disableRule()
	}

	// For a single method call on an identifier, stop the span before the
	// arguments to make it easier to keep the call name with the target. In
	// other words, prefer:
	//
	//     target.method(
	//         argument, list);
	//
	// Over:
	//
	//     target
	//         .method(argument, list);
	//
	// Alternatively, the way to think of this is try to avoid splitting on the
	// "." when calling a single method on a single name. This is especially
	// important because the identifier is often a library prefix, and splitting
	// there looks really odd.
	if len(c.properties) == 0 && len(c.calls) == 1 && c.blockCalls == nil && isSimpleIdentifier(c.target) {
		c.endSpan()
	}
}

// disableRule ends the Rule for the method chain if it is currently active.
func (c *CallChainVisitor) disableRule() {
	if !c.ruleEnabled {
		return
	}

	c.visitor.builder.endRule()
	c.ruleEnabled = false
}

// enableRule creates a new method chain Rule if one is not already active.
func (c *CallChainVisitor) enableRule(lazy bool) {
	if c.ruleEnabled {
		return
	}

	// If the properties split, force the calls to split too.
	rule := c.visitor.memory.NewRule(CostNormal)
	if c.propertyRule != nil {
		c.propertyRule.addNamedArgsConstraints(rule)
	}

	if lazy {
		c.visitor.builder.startLazyRule(rule)
	} else {
		c.visitor.builder.startRule(rule)
	}

	c.ruleEnabled = true
}

// endSpan ends the span wrapping the call chain if it hasn't ended already.
func (c *CallChainVisitor) endSpan() {
	if c.spanEnded {
		return
	}

	c.visitor.builder.endSpan()
	c.spanEnded = true
}

// callSelector is one "selector" in a method call chain: a method call or property
// access, which may be followed by postfix expressions.
type callSelector struct {
	// node is a MethodInvocation, a PrefixedIdentifier or a PropertyAccess.
	node ast.Expression

	// postfixes are the index, null-assertion and invocation expressions that follow and
	// are attached to this selector.
	postfixes []ast.Expression
}

// isProperty is whether this selector is a property access as opposed to a method call.
func (s *callSelector) isProperty() bool {
	_, isMethod := s.node.(*ast.MethodInvocation)
	return !isMethod
}

// isBlockCall is whether this selector is a method call whose arguments are block
// formatted.
func (s *callSelector) isBlockCall(visitor *SourceVisitor) bool {
	node, ok := s.node.(*ast.MethodInvocation)
	if !ok {
		return false
	}
	list := node.ArgumentList()
	arguments := NewArgumentListVisitor(visitor, list.LeftParenthesis(), list.RightParenthesis(), list.Arguments().Slice())
	return arguments.hasBlockArguments()
}

// write writes the selector portion of the expression wrapped by this selector,
// followed by any postfix selectors.
func (s *callSelector) write(c *CallChainVisitor) {
	visitor := c.visitor
	switch node := s.node.(type) {
	case *ast.MethodInvocation:
		visitor.token(node.Operator())
		visitor.token(node.MethodName().Token())

		c.beforeMethodArguments(s)

		visitor.nestExpression()
		visitor.visitTypeArguments(node.TypeArguments())
		visitor.visitArgumentList(node.ArgumentList(), false)
		visitor.unnest()
	case *ast.PrefixedIdentifier:
		visitor.token(node.Period())
		visitor.visit(node.Identifier())
	case *ast.PropertyAccess:
		visitor.token(node.Operator())
		visitor.visit(node.PropertyName())
	}

	// Write any trailing index and null-assertion operators.
	visitor.nestExpression()
	for _, postfix := range s.postfixes {
		switch postfix := postfix.(type) {
		case *ast.FunctionExpressionInvocation:
			// Allow splitting between the invocations if needed.
			visitor.soloZeroSplit()

			visitor.visitTypeArguments(postfix.TypeArguments())
			visitor.visitArgumentList(postfix.ArgumentList(), true)
		case *ast.IndexExpression:
			visitor.finishIndexExpression(postfix)
		case *ast.PostfixExpression:
			visitor.token(postfix.Operator())
		}
	}
	visitor.unnest()
}

// unwrapNullAssertion returns the operand of expression if it is a null-assertion
// operator.
func unwrapNullAssertion(expression ast.Expression) ast.Expression {
	if postfix, ok := expression.(*ast.PostfixExpression); ok && postfix.Operator().Type == scanner.TokenTypeBang {
		return postfix.Operand()
	}

	return expression
}

// unwrapTarget, given node, which is the outermost expression for some call chain,
// recursively traverses the selectors to fill in the list of calls after its first start
// elements. It returns the remaining target expression that precedes the method chain.
func unwrapTarget(node ast.Expression, start int, calls *[]callSelector) ast.Expression {
	// Don't include things that look like static method or constructor
	// calls in the call chain because that tends to split up named
	// constructors from their class.
	if LooksLikeStaticCall(node) {
		return node
	}

	switch n := node.(type) {
	// Selectors.
	case *ast.MethodInvocation:
		if n.Target() != nil {
			return unwrapSelector(n.Target(), node, start, calls)
		}
	case *ast.PropertyAccess:
		if n.Target() != nil {
			return unwrapSelector(n.Target(), node, start, calls)
		}
	case *ast.PrefixedIdentifier:
		return unwrapSelector(n.Prefix(), node, start, calls)

	// Postfix expressions.
	case *ast.IndexExpression:
		if n.Target() != nil {
			return unwrapPostfix(node, n.Target(), start, calls)
		}
	case *ast.FunctionExpressionInvocation:
		return unwrapPostfix(node, n.Function(), start, calls)
	case *ast.PostfixExpression:
		if n.Operator().Type == scanner.TokenTypeBang {
			return unwrapPostfix(node, n.Operand(), start, calls)
		}
	}

	// Otherwise, it isn't a selector so we're done.
	return node
}

func unwrapPostfix(node, target ast.Expression, start int, calls *[]callSelector) ast.Expression {
	target = unwrapTarget(target, start, calls)

	// If we don't have a preceding selector to hang the postfix expression off
	// of, don't unwrap it and leave it attached to the target expression. For
	// example:
	//
	//     (list + another)[index]
	if len(*calls) == start {
		return node
	}

	last := &(*calls)[len(*calls)-1]
	last.postfixes = append(last.postfixes, node)
	return target
}

func unwrapSelector(target, selector ast.Expression, start int, calls *[]callSelector) ast.Expression {
	target = unwrapTarget(target, start, calls)
	*calls = append(*calls, callSelector{node: selector})
	return target
}

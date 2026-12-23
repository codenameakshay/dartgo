// Port of short/argument_list_visitor.dart.
package format

import (
	"github.com/codenameakshay/dartgo/internal/ast"
	"github.com/codenameakshay/dartgo/internal/scanner"
)

// ArgumentListVisitor handles visiting and writing an ArgumentList, including all of
// the special code needed to handle block-formatted arguments.
type ArgumentListVisitor struct {
	visitor *SourceVisitor

	leftParenthesis, rightParenthesis *scanner.Token

	// allArguments are all of the arguments, positional, named, and functions.
	allArguments []ast.Argument

	// arguments are the normal arguments preceding any block function arguments.
	arguments ArgumentSublist

	// functions is the contiguous list of block function arguments, if any.
	functions []ast.Argument

	// argumentsAfterFunctions are, if there are block function arguments, the arguments
	// after them.
	argumentsAfterFunctions ArgumentSublist
}

// NewArgumentListVisitor creates the visitor for arguments between the parentheses.
func NewArgumentListVisitor(visitor *SourceVisitor, leftParenthesis, rightParenthesis *scanner.Token, arguments []ast.Argument) (v ArgumentListVisitor) {
	v = ArgumentListVisitor{
		visitor: visitor, leftParenthesis: leftParenthesis, rightParenthesis: rightParenthesis,
		allArguments: arguments,
	}

	start, end, ok := contiguousFunctions(arguments)
	if !ok {
		// No functions, so there is just a single argument list.
		v.arguments = newArgumentSublist(arguments, arguments)
		return v
	}

	// Split the arguments into two independent argument lists with the
	// functions in the middle.
	v.arguments = newArgumentSublist(arguments, arguments[:start])
	v.functions = arguments[start:end]
	v.argumentsAfterFunctions = newArgumentSublist(arguments, arguments[end:])
	return v
}

func isNamedArgument(argument ast.Argument) bool {
	_, ok := argument.(*ast.NamedArgument)
	return ok
}

// isSingle is whether there is only a single positional argument.
func (v *ArgumentListVisitor) isSingle() bool {
	return len(v.allArguments) == 1 && !isNamedArgument(v.allArguments[0])
}

// hasBlockArguments is whether this argument list has any arguments that should be
// formatted as blocks.
func (v *ArgumentListVisitor) hasBlockArguments() bool {
	return v.arguments.hasBlocks() || v.functions != nil
}

// visit builds chunks for the argument list.
func (v *ArgumentListVisitor) visit() {
	visitor := v.visitor

	// If there is just one positional argument, it tends to look weird to
	// split before it, so try not to.
	if v.isSingle() {
		visitor.builder.startSpan(CostNormal)
	}

	visitor.builder.startSpan(CostNormal)
	visitor.token(v.leftParenthesis)

	v.arguments.visit(visitor)

	visitor.builder.endSpan()

	if v.functions != nil {
		if v.functions[0] == v.allArguments[0] {
			visitor.soloZeroSplit()
		} else {
			visitor.soloSplit(CostNormal)
		}

		for i, argument := range v.functions {
			if i != 0 {
				visitor.space()
			}

			visitor.visit(argument)

			// Write the following comma.
			if HasCommaAfter(argument) {
				visitor.token(argument.EndToken().Next)
			}
		}

		visitor.builder.startSpan(CostNormal)
		v.argumentsAfterFunctions.visit(visitor)
		visitor.builder.endSpan()
	}

	visitor.token(v.rightParenthesis)

	if v.isSingle() {
		visitor.builder.endSpan()
	}
}

// contiguousFunctions looks for a single contiguous range of block function arguments
// that should receive special formatting.
func contiguousFunctions(arguments []ast.Argument) (functionsStart, functionsEnd int, ok bool) {
	functionsStart, functionsEnd = -1, -1

	// Find the range of block function arguments, if any.
	for i, argument := range arguments {
		if isBlockFunction(argument) {
			if functionsStart == -1 {
				functionsStart = i
			}

			// The functions must be one contiguous section.
			if functionsEnd != -1 && functionsEnd != i {
				return 0, 0, false
			}

			functionsEnd = i + 1
		}
	}

	if functionsStart == -1 {
		return 0, 0, false
	}

	// Edge case: If all of the arguments are named, but they aren't all
	// functions, then don't handle the functions specially. A function with a
	// bunch of named arguments tends to look best when they are all lined up,
	// even the function ones (unless they are all functions).
	if isAllNamed(arguments) && (functionsStart > 0 || functionsEnd < len(arguments)) {
		return 0, 0, false
	}

	// Edge case: If all of the function arguments are named and there are
	// other named arguments that are "=>" functions, then don't treat the
	// block-bodied functions specially. In a mixture of the two function
	// styles, it looks cleaner to treat them all like normal expressions so
	// that the named arguments line up.
	if isAllNamed(arguments[functionsStart:functionsEnd]) {
		isNamedArrow := func(argument ast.Argument) bool {
			if !isNamedArgument(argument) {
				return false
			}
			function, ok := argument.ArgumentExpression().(*ast.FunctionExpression)
			return ok && isExpressionFunctionBody(function.Body())
		}

		for i, argument := range arguments {
			if (i < functionsStart || i >= functionsEnd) && isNamedArrow(argument) {
				return 0, 0, false
			}
		}
	}

	return functionsStart, functionsEnd, true
}

func isAllNamed(arguments []ast.Argument) bool {
	for _, argument := range arguments {
		if !isNamedArgument(argument) {
			return false
		}
	}
	return true
}

func isExpressionFunctionBody(body ast.FunctionBody) bool {
	_, ok := body.(*ast.ExpressionFunctionBody)
	return ok
}

// isBlockFunction is whether argument is a FunctionExpression with a non-empty block
// body.
func isBlockFunction(argument ast.Argument) bool {
	expression := argument.ArgumentExpression()

	switch e := expression.(type) {
	case *ast.MethodInvocation:
		// Allow functions wrapped in dotted method calls like "a.b.c(() { ... })".
		if !isValidWrappingTarget(e.Target()) {
			return false
		}
		arguments := e.ArgumentList().Arguments()
		return arguments.Len() == 1 && isBlockFunction(arguments.First())

	case *ast.InstanceCreationExpression:
		arguments := e.ArgumentList().Arguments()
		return arguments.Len() == 1 && isBlockFunction(arguments.First())

	case *ast.FunctionExpressionInvocation:
		// Allow immediately-invoked functions like "() { ... }()".
		if !e.ArgumentList().Arguments().IsEmpty() {
			return false
		}
		expression = e.Function()
	}

	// Unwrap parenthesized expressions.
	for {
		parenthesized, ok := expression.(*ast.ParenthesizedExpression)
		if !ok {
			break
		}
		expression = parenthesized.Expression()
	}

	// Must be a function.
	function, ok := expression.(*ast.FunctionExpression)
	if !ok {
		return false
	}

	// With a curly body.
	body, ok := function.Body().(*ast.BlockFunctionBody)
	if !ok {
		return false
	}

	// That isn't empty.
	return !body.Block().Statements().IsEmpty() || body.Block().RightBracket().PrecedingComments() != nil
}

// isValidWrappingTarget is whether expression is a valid method invocation target for an
// invocation that wraps a function literal argument.
func isValidWrappingTarget(expression ast.Expression) bool {
	// Allow bare function calls.
	if expression == nil {
		return true
	}

	// Allow property accesses.
	for {
		access, ok := expression.(*ast.PropertyAccess)
		if !ok {
			break
		}
		expression = access.Target()
	}

	switch expression.(type) {
	case *ast.PrefixedIdentifier, *ast.SimpleIdentifier:
		return true
	}
	return false
}

// ArgumentSublist is a range of arguments from a complete argument list.
//
// One of these typically covers all of the arguments in an invocation. But, when an
// argument list has block functions in the middle, the arguments before and after the
// functions are treated as separate independent lists.
type ArgumentSublist struct {
	// allArguments is the full argument list from the AST.
	allArguments []ast.Argument

	// arguments are the arguments of this sublist. The first positionalCount are
	// positional, unless positional arguments occur after named ones: then all of them
	// are treated as named.
	arguments       []ast.Argument
	positionalCount int

	// leadingBlocks and trailingBlocks are the number of leading or trailing block
	// arguments, excluding functions. If all arguments are blocks, they are leading.
	leadingBlocks, trailingBlocks int

	// blockRule is the rule used to split the bodies of all block arguments.
	blockRule *Rule

	// previousSplit is the most recent chunk that split before an argument.
	previousSplit *Chunk
}

func newArgumentSublist(allArguments, arguments []ast.Argument) ArgumentSublist {
	l := ArgumentSublist{allArguments: allArguments, arguments: arguments}

	// Split into the list of leading positional arguments and the list of trailing
	// named arguments.
	l.positionalCount = len(arguments)
	for i, argument := range arguments {
		if isNamedArgument(argument) {
			if l.positionalCount == len(arguments) {
				l.positionalCount = i
			}
		} else if l.positionalCount != len(arguments) {
			// Got a positional argument after a named one.
			l.positionalCount = 0
			break
		}
	}

	blocks := 0
	for _, argument := range arguments {
		if blockToken(argument) != nil {
			blocks++
		}
	}
	if blocks == 0 {
		return l
	}

	// Count the leading arguments that are blocks.
	for _, argument := range arguments {
		if blockToken(argument) == nil {
			break
		}
		l.leadingBlocks++
	}

	// Count the trailing arguments that are blocks.
	if l.leadingBlocks != len(arguments) {
		for i := len(arguments) - 1; i >= 0; i-- {
			if blockToken(arguments[i]) == nil {
				break
			}
			l.trailingBlocks++
		}
	}

	// Blocks must all be a prefix or suffix of the argument list (and not
	// both). Ignore any blocks in the middle of the argument list.
	if l.leadingBlocks != blocks {
		l.leadingBlocks = 0
	}
	if l.trailingBlocks != blocks {
		l.trailingBlocks = 0
	}
	return l
}

func (l *ArgumentSublist) hasBlocks() bool { return l.leadingBlocks != 0 || l.trailingBlocks != 0 }

func (l *ArgumentSublist) visit(visitor *SourceVisitor) {
	if l.hasBlocks() {
		l.blockRule = visitor.memory.NewRule(CostSplitBlocks)
	}

	rule := l.visitPositional(visitor)
	l.visitNamed(visitor, rule)
}

// visitPositional writes the positional arguments, if any.
func (l *ArgumentSublist) visitPositional(visitor *SourceVisitor) *Rule {
	if l.positionalCount == 0 {
		return nil
	}

	// Allow splitting after "(".
	// Only count the blocks in the positional rule.
	leadingBlocks := min(l.leadingBlocks, l.positionalCount)
	trailingBlocks := max(l.trailingBlocks-(len(l.arguments)-l.positionalCount), 0)
	rule := visitor.memory.NewPositionalRule(l.blockRule, l.positionalCount, leadingBlocks, trailingBlocks)
	l.visitArguments(visitor, 0, l.positionalCount, true, rule)

	return rule
}

// visitNamed writes the named arguments, if any.
func (l *ArgumentSublist) visitNamed(visitor *SourceVisitor, positionalRule *Rule) {
	named := len(l.arguments) - l.positionalCount
	if named == 0 {
		return
	}

	// Only count the blocks in the named rule.
	leadingBlocks := max(l.leadingBlocks-l.positionalCount, 0)
	trailingBlocks := min(l.trailingBlocks, named)
	namedRule := visitor.memory.NewNamedRule(l.blockRule, leadingBlocks, trailingBlocks)

	// Let the positional args force the named ones to split.
	if positionalRule != nil {
		positionalRule.addNamedArgsConstraints(namedRule)
	}

	l.visitArguments(visitor, l.positionalCount, len(l.arguments), false, namedRule)
}

func (l *ArgumentSublist) visitArguments(visitor *SourceVisitor, start, end int, positional bool, rule *Rule) {
	visitor.builder.startRule(rule)

	// Split before the first argument.
	l.previousSplit = visitor.builder.split(true, l.arguments[start] != l.allArguments[0])
	rule.beforeArgument(l.previousSplit)

	// Try to not split the positional arguments.
	if positional {
		visitor.builder.startSpan(CostPositionalArguments)
	}

	for i := start; i < end; i++ {
		l.visitArgument(visitor, rule, i)

		// Write the split.
		if i != end-1 {
			l.previousSplit = visitor.split()
			rule.beforeArgument(l.previousSplit)
		}
	}

	if positional {
		visitor.builder.endSpan()
	}

	visitor.builder.endRule()
}

func (l *ArgumentSublist) visitArgument(visitor *SourceVisitor, rule *Rule, index int) {
	argument := l.arguments[index]
	named, _ := argument.(*ast.NamedArgument)
	isBlock := index < l.leadingBlocks || index >= len(l.arguments)-l.trailingBlocks

	nestBlocks := len(l.allArguments) > 1
	if !nestBlocks {
		_, nestBlocks = l.allArguments[0].(*ast.RecordLiteral)
	}

	// If we're about to write a block argument, handle it specially.
	if isBlock {
		rule.disableSplitOnInnerRules()

		// Tell it to use the rule we've already created.
		visitor.beforeBlock(blockToken(argument), l.blockRule, l.previousSplit)
	} else if nestBlocks {
		// Edge case: Only bump the nesting if there are multiple arguments. This
		// lets us avoid spurious indentation in cases like:
		//
		//     function(function(() {
		//       body;
		//     }));
		//
		// Do bump the nesting if the single argument is a record because records
		// are formatted like regular values when they appear in argument lists
		// even though they internally get block-like formatting.
		visitor.builder.startBlockArgumentNesting()
	} else if named == nil {
		// Edge case: Likewise, don't force the argument to split if there is
		// only a single positional one, like:
		//
		//     outer(inner(
		//         longArgument));
		rule.disableSplitOnInnerRules()
	}

	if named != nil {
		visitor.visitNamedNode(named.Name(), named.Colon(), named.ArgumentExpression(), rule)
	} else {
		visitor.visit(argument)
	}

	if isBlock {
		rule.enableSplitOnInnerRules()
	} else if nestBlocks {
		visitor.builder.endBlockArgumentNesting()
	} else if named == nil {
		rule.enableSplitOnInnerRules()
	}

	// Write the following comma.
	if HasCommaAfter(argument) {
		visitor.token(argument.EndToken().Next)
	}
}

// blockToken returns, if argument can be formatted as a block, the token that opens the
// block, such as a collection's bracket.
func blockToken(argument ast.Argument) *scanner.Token {
	switch expression := argument.ArgumentExpression().(type) {
	case *ast.ListLiteral:
		return expression.LeftBracket()
	case *ast.RecordLiteral:
		return expression.LeftParenthesis()
	case *ast.SetOrMapLiteral:
		return expression.LeftBracket()
	case ast.SingleStringLiteral:
		if expression.IsMultiline() {
			return expression.BeginToken()
		}
	}

	// Not a collection literal.
	return nil
}

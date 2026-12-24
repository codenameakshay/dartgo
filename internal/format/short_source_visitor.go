// Port of short/source_visitor.dart: the shared state and the helper methods. The
// visitor methods for the AST are in short_source_visitor_nodes.go.
package format

import (
	"strings"

	"github.com/codenameakshay/dartgo/internal/ast"
	"github.com/codenameakshay/dartgo/internal/scanner"
)

// SourceVisitor visits every token of the AST and passes all of the relevant bits to a
// ChunkBuilder.
type SourceVisitor struct {
	memory *shortMemory

	// builder is the builder for the block that is currently being visited.
	builder *ChunkBuilder

	// comments calculates lines and columns.
	comments *CommentWriter

	selection selectionMarkers

	// lastToken is the most recently written token.
	lastToken *scanner.Token

	// collectionSplits is a stack that tracks forcing nested collections to split.
	//
	// Each entry corresponds to a collection currently being visited and the
	// value is whether or not it should be forced to split. Every time a
	// collection is entered, it sets all of the existing elements to true
	// then it pushes false for itself.
	collectionSplits []bool

	// blockRules and blockPreviousChunks are the mapping for blocks that are managed by
	// the argument list that contains them. It is also used for spread collection literals
	// that appear inside control flow elements.
	blockRules          map[*scanner.Token]*Rule
	blockPreviousChunks map[*scanner.Token]*Chunk

	// suppressPrecedingCommentsAndNewLines tracks tokens whose preceding comments have
	// already been handled and written and thus don't need to be written when the token is.
	suppressPrecedingCommentsAndNewLines map[*scanner.Token]struct{}

	// selectors are the selectors of the call chains being visited, the innermost chain
	// last.
	selectors []callSelector

	// The callbacks of visitNodes, bound once.
	spaceFunc, splitFunc, newlineFunc, oneOrTwoNewlinesFunc func()
}

// NewSourceVisitor creates a visitor that will write source code representing the
// visited nodes.
func NewSourceVisitor(pageWidth, indent int, lineInfo *LineInfo, source *SourceCode) *SourceVisitor {
	memory := &shortMemory{text: make([]byte, 0, len(source.Text))}
	v := &SourceVisitor{
		memory:                               memory,
		builder:                              NewChunkBuilder(memory, pageWidth, indent, source),
		comments:                             NewCommentWriter(lineInfo),
		selection:                            newSelectionMarkers(source),
		blockRules:                           map[*scanner.Token]*Rule{},
		blockPreviousChunks:                  map[*scanner.Token]*Chunk{},
		suppressPrecedingCommentsAndNewLines: map[*scanner.Token]struct{}{},
	}
	v.spaceFunc = v.space
	v.splitFunc = func() { v.split() }
	v.newlineFunc = v.newline
	v.oneOrTwoNewlinesFunc = v.oneOrTwoNewlines
	return v
}

// Run runs the visitor on node, formatting its contents.
//
// This is the only method that should be called externally. Everything else is
// effectively private.
func (v *SourceVisitor) Run(node ast.Node, lineEnding string) *SourceCode {
	v.visit(node)

	// Output trailing comments.
	v.writePrecedingCommentsAndNewlines(node.EndToken().Next)

	// Finish writing and return the complete result.
	return v.builder.end(lineEnding)
}

func (v *SourceVisitor) nestExpression() { v.builder.nestExpression(shortIndentExpression, false) }
func (v *SourceVisitor) unnest()         { v.builder.unnest(true) }

// startRule and startLazyRule start a new rule with the default cost.
func (v *SourceVisitor) startRule()     { v.builder.startRule(v.memory.NewRule(CostNormal)) }
func (v *SourceVisitor) startLazyRule() { v.builder.startLazyRule(v.memory.NewRule(CostNormal)) }

func (v *SourceVisitor) visitTypeArguments(typeArguments *ast.TypeArgumentList) {
	if typeArguments != nil {
		v.visit(typeArguments)
	}
}

func (v *SourceVisitor) visitTypeParameters(typeParameters *ast.TypeParameterList) {
	if typeParameters != nil {
		v.visit(typeParameters)
	}
}

// visitMetadata visits metadata annotations on declarations, and members.
//
// These always force the annotations to be on the previous line.
func (v *SourceVisitor) visitMetadata(metadata *ast.NodeList[*ast.Annotation]) {
	visitNodes(v, metadata.Slice(), nil, v.newlineFunc, v.newlineFunc)
}

// visitDirectiveMetadata visits metadata annotations for a directive.
//
// Always force the annotations to be on a previous line.
func (v *SourceVisitor) visitDirectiveMetadata(directive ast.Directive) {
	// Preserve a blank line before the first directive since users (in
	// particular the test package) sometimes use that for metadata that
	// applies to the entire library and not the following directive itself.
	after := v.newlineFunc
	if directive == directive.Parent().(*ast.CompilationUnit).Directives().First() {
		after = v.oneOrTwoNewlinesFunc
	}

	visitNodes(v, directive.Metadata().Slice(), nil, v.newlineFunc, after)
}

// visitParameterMetadata visits metadata annotations on parameters and type parameters.
//
// Unlike other annotations, these are allowed to stay on the same line as the parameter.
func (v *SourceVisitor) visitParameterMetadata(metadata *ast.NodeList[*ast.Annotation], visitParameter func()) {
	if metadata.IsEmpty() {
		visitParameter()
		return
	}

	// Split before all of the annotations on this parameter or none of them.
	v.startLazyRule()

	visitNodes(v, metadata.Slice(), nil, v.splitFunc, v.splitFunc)
	visitParameter()

	// Wrap the rule around the parameter too. If it splits, we want to force
	// the annotations to split as well.
	v.builder.endRule()
}

// visitNamedNode visits syntax of the form `identifier: <node>`: a named argument or a
// named record field. rule, if not nil, is the surrounding named argument rule: a split
// between the name and argument forces the argument list to split too.
func (v *SourceVisitor) visitNamedNode(name, colon *scanner.Token, node ast.Node, rule *Rule) {
	v.nestExpression()
	v.builder.startSpan(CostNormal)
	v.token(name)
	v.token(colon)

	// Don't allow a split between a name and a collection. Instead, we want
	// the collection itself to split, or to split before the argument.
	if IsCollectionLiteral(node) {
		v.space()
	} else {
		split := v.soloSplit(CostNormal)
		if rule != nil {
			split.constrainWhenSplit(rule)
		}
	}

	v.visit(node)
	v.builder.endSpan()
	v.unnest()
}

// visitAssignment visits the `=` and the following expression in any place where an `=`
// appears: assignment, variable declaration and constructor initialization.
//
// If nest is true, an extra level of expression nesting is added after the "=".
func (v *SourceVisitor) visitAssignment(equalsOperator *scanner.Token, rightHandSide ast.Expression, nest bool) {
	v.space()
	v.token(equalsOperator)

	if nest {
		v.builder.nestExpression(shortIndentExpression, true)
	}

	v.soloSplit(assignmentCost(rightHandSide))
	v.builder.startSpan(CostNormal)
	v.visit(rightHandSide)
	v.builder.endSpan()

	if nest {
		v.unnest()
	}
}

// visitBinary visits an infix operator-like AST node: a binary operator expression, or
// binary pattern.
//
// In a tree of binary AST nodes, all operators at the same precedence are treated as a
// single chain of operators that either all split or none do. Operands within those
// (which may themselves be chains of higher precedence binary operators) are then
// formatted independently.
//
// destructureNode yields the operands and operator of the nodes to flatten into node. If
// nest is false, then elides the nesting around the expression.
func (v *SourceVisitor) visitBinary(node ast.Node, destructureNode func(ast.Node) (BinaryOperation, bool), nest bool) {
	v.builder.startSpan(CostNormal)

	if nest {
		v.nestExpression()
	}

	// Start lazily so we don't force the operator to split if a line comment
	// appears before the first operand.
	v.startLazyRule()

	// Blocks as operands to infix operators should always nest like regular
	// operands. (Granted, this case is exceedingly rare in real code.)
	v.builder.startBlockArgumentNesting()

	var traverse func(ast.Node)
	traverse = func(e ast.Node) {
		binary, ok := destructureNode(e)
		if !ok {
			v.visit(e)
			return
		}

		traverse(binary.Left)

		v.space()
		v.token(binary.Operator)

		v.split()
		traverse(binary.Right)
	}

	traverse(node)

	v.builder.endBlockArgumentNesting()

	if nest {
		v.unnest()
	}
	v.builder.endSpan()
	v.builder.endRule()
}

// visitClauses visits the "with" and "implements" clauses in a type declaration.
func (v *SourceVisitor) visitClauses(withClause *ast.WithClause, implementsClause *ast.ImplementsClause) {
	v.builder.startRule(v.memory.NewCombinatorRule())
	if withClause != nil {
		v.visit(withClause)
	}
	if implementsClause != nil {
		v.visit(implementsClause)
	}
	v.builder.endRule()
}

// visitCombinators visits a list of combinators in a directive.
func (v *SourceVisitor) visitCombinators(combinators *ast.NodeList[ast.Combinator]) {
	v.builder.startRule(v.memory.NewCombinatorRule())
	visitNodes(v, combinators.Slice(), nil, nil, nil)
	v.builder.endRule()
}

// visitGenericList visits a type parameter or type argument list.
func visitGenericList[E ast.Node](v *SourceVisitor, leftBracket, rightBracket *scanner.Token, nodes []E) {
	rule := v.memory.NewTypeArgumentRule()
	v.builder.startLazyRule(rule)
	v.builder.startSpan(CostNormal)
	v.nestExpression()

	v.token(leftBracket)
	rule.beforeArgument(v.zeroSplit())

	// Set the block nesting in case an argument is a function type with a
	// trailing comma or a record type.
	v.builder.startBlockArgumentNesting()

	for i, node := range nodes {
		v.visit(node)

		// Write the comma separator.
		if i != len(nodes)-1 {
			v.token(commaAfterType(node))
			rule.beforeArgument(v.split())
		}
	}

	v.token(rightBracket)

	v.builder.endBlockArgumentNesting()
	v.unnest()
	v.builder.endSpan()
	v.builder.endRule()
}

// commaAfterType is the comma after a type. The end token of a nullable record type is
// the ")" and not the "?" in the analyzer, so skip the "?".
func commaAfterType(node ast.Node) *scanner.Token {
	comma := node.EndToken().Next
	if comma != nil && comma.Lexeme() == "?" {
		comma = comma.Next
	}
	return comma
}

// visitLabels visits a sequence of labels before a statement or switch case.
func (v *SourceVisitor) visitLabels(labels *ast.NodeList[*ast.Label]) {
	visitNodes(v, labels.Slice(), nil, v.newlineFunc, v.newlineFunc)
}

// visitBodyContents visits the members in a type declaration or the statements in a
// block.
func visitBodyContents[E ast.Node](v *SourceVisitor, nodes []E) {
	for i, node := range nodes {
		v.visit(node)

		// If the node has a non-empty braced body, then require a blank line
		// between it and the next node.
		if i != len(nodes)-1 {
			if HasNonEmptyBody(node) {
				v.twoNewlines()
			} else {
				v.oneOrTwoNewlines()
			}
		}
	}
}

// visitVariablePattern visits a variable or wildcard pattern.
func (v *SourceVisitor) visitVariablePattern(keyword *scanner.Token, typ ast.TypeAnnotation, name *scanner.Token) {
	v.modifier(keyword)
	if typ != nil {
		v.visit(typ)
		v.soloSplit(CostNormal)
	}
	v.token(name)
}

// functionParts are the parts of a function or method declaration.
type functionParts struct {
	metadata         *ast.NodeList[*ast.Annotation]
	externalKeyword  *scanner.Token
	propertyKeyword  *scanner.Token
	modifierKeyword  *scanner.Token
	operatorKeyword  *scanner.Token
	name             *scanner.Token
	returnType       ast.TypeAnnotation
	typeParameters   *ast.TypeParameterList
	formalParameters *ast.FormalParameterList
	body             ast.FunctionBody
}

// visitFunctionOrMethodDeclaration visits a top-level function or method declaration.
func (v *SourceVisitor) visitFunctionOrMethodDeclaration(f functionParts) {
	v.visitMetadata(f.metadata)

	// Nest the signature in case we have to split between the return type and
	// name.
	v.nestExpression()
	v.builder.startSpan(CostNormal)
	v.modifier(f.externalKeyword)
	v.modifier(f.modifierKeyword)
	if f.returnType != nil {
		v.visit(f.returnType)
		v.soloSplit(CostNormal)
	}
	v.modifier(f.propertyKeyword)
	v.modifier(f.operatorKeyword)
	v.token(f.name)
	v.builder.endSpan()

	isExpression := isExpressionFunctionBody(f.body)
	v.visitFunctionBody(f.typeParameters, f.formalParameters, f.body, func() {
		// If the body is a block, we need to exit nesting before we hit the body
		// indentation, but we do want to wrap it around the parameters.
		if !isExpression {
			v.unnest()
		}
	})

	// If it's an expression, we want to wrap the nesting around that so that
	// the body gets nested farther.
	if isExpression {
		v.unnest()
	}
}

// visitFunctionBody visits the given function parameters followed by its body, printing a
// space before it if it's not empty.
//
// If beforeBody is not nil, it is invoked before the body is visited.
func (v *SourceVisitor) visitFunctionBody(typeParameters *ast.TypeParameterList, parameters *ast.FormalParameterList, body ast.FunctionBody, beforeBody func()) {
	// If the body is "=>", add an extra level of indentation around the
	// parameters and a rule that spans the parameters and the "=>". This
	// ensures that if the parameters wrap, they wrap more deeply than the "=>"
	// does, as in:
	//
	//     someFunction(parameter,
	//             parameter, parameter) =>
	//         "the body";
	//
	// Also, it ensures that if the parameters wrap, we split at the "=>" too
	// to avoid:
	//
	//     someFunction(parameter,
	//         parameter) => function(
	//         argument);
	//
	// This is confusing because it looks like those two lines are at the same
	// level when they are actually unrelated.
	isExpression := isExpressionFunctionBody(body)
	if isExpression {
		v.nestExpression()

		// This rule is ended by visitExpressionFunctionBody.
		v.builder.startLazyRule(v.memory.NewRule(CostArrow))
	}

	v.visitParameterSignature(typeParameters, parameters)

	if beforeBody != nil {
		beforeBody()
	}
	v.visit(body)

	if isExpression {
		v.unnest()
	}
}

// visitParameterSignature visits the type parameters (if any) and formal parameters of a
// method declaration, function declaration, or generic function type.
func (v *SourceVisitor) visitParameterSignature(typeParameters *ast.TypeParameterList, parameters *ast.FormalParameterList) {
	// Start the nesting for the parameters here, so they indent past the
	// type parameters too, if any.
	v.nestExpression()

	v.visitTypeParameters(typeParameters)
	if parameters != nil {
		v.visitFormalParameterList(parameters, false)
	}

	v.unnest()
}

// visitLoopBody visits the body statement of a `for`, `for in`, or `while` loop.
func (v *SourceVisitor) visitLoopBody(body ast.Statement) {
	switch body.(type) {
	case *ast.EmptyStatement:
		// No space before the ";".
		v.visit(body)
	case *ast.Block:
		v.space()
		v.visit(body)
	default:
		// Allow splitting in a statement-bodied loop even though it's against
		// the style guide. Since we can't fix the code itself to follow the
		// style guide, we should at least format it as well as we can.
		v.builder.indent(shortIndentBlock)
		v.startRule()

		v.builder.split(false, true)
		v.visit(body)

		v.builder.endRule()
		v.builder.unindent()
	}
}

// visitNodes visits a list of nodes, optionally separated and/or preceded and followed
// by the given functions.
func visitNodes[E ast.Node](v *SourceVisitor, nodes []E, before, between, after func()) {
	if len(nodes) == 0 {
		return
	}

	if before != nil {
		before()
	}

	for i, node := range nodes {
		if i != 0 && between != nil {
			between()
		}
		v.visit(node)
	}

	if after != nil {
		after()
	}
}

// visitCommaSeparatedNodes visits a comma-separated list of nodes.
func visitCommaSeparatedNodes[E ast.Node](v *SourceVisitor, nodes []E, between func()) {
	for i, node := range nodes {
		if i != 0 {
			between()
		}

		v.visit(node)

		// The comma after the node.
		if next := node.EndToken().Next; next.Lexeme() == "," {
			v.token(next)
		}
	}
}

// collectionOptions are the optional arguments of visitCollectionLiteral.
type collectionOptions struct {
	constKeyword  *scanner.Token
	typeArguments *ast.TypeArgumentList

	// splitOuterCollection is whether this collection forces any surrounding collections
	// to split even if this one doesn't. We do this for collection literals, but not other
	// collection-like constructs.
	splitOuterCollection bool

	isRecord bool
}

// visitCollectionLiteral visits the construct whose body starts with leftBracket, ends
// with rightBracket and contains elements.
//
// This is used for collection literals, collection patterns, and argument lists with a
// trailing comma which are considered "collection-like".
func visitCollectionLiteral[E ast.Node](v *SourceVisitor, leftBracket *scanner.Token, elements []E, rightBracket *scanner.Token, options collectionOptions) {
	v.modifier(options.constKeyword)

	// Don't use the normal type argument list formatting code because we don't
	// want to allow splitting before the "<" since there is no preceding
	// identifier and it looks weird to have a "<" hanging by itself.
	if typeArguments := options.typeArguments; typeArguments != nil {
		v.builder.startSpan(CostNormal)
		v.nestExpression()
		v.token(typeArguments.LeftBracket())
		v.builder.startRule(v.memory.NewRule(CostTypeArgument))

		arguments := typeArguments.Arguments().Slice()
		for i, typeArgument := range arguments {
			v.visit(typeArgument)

			// Write the comma separator.
			if i != len(arguments)-1 {
				v.token(commaAfterType(typeArgument))
				v.split()
			}
		}

		v.token(typeArguments.RightBracket())
		v.builder.endRule()
		v.unnest()
		v.builder.endSpan()
	}

	// Handle empty collections, with or without comments.
	if len(elements) == 0 {
		visitBody(v, leftBracket, elements, rightBracket)
		return
	}

	// Unlike other collections, records don't force outer ones to split.
	if options.splitOuterCollection {
		// Force all of the surrounding collections to split.
		for i := range v.collectionSplits {
			v.collectionSplits[i] = true
		}

		// Add this collection to the stack.
		v.collectionSplits = append(v.collectionSplits, false)
	}

	v.beginBody(leftBracket, false)

	// If a collection contains a line comment, we assume it's a big complex
	// blob of data with some documented structure. In that case, the user
	// probably broke the elements into lines deliberately, so preserve those.
	if ContainsLineComments(elements, rightBracket) {
		// Newlines are significant, so we'll explicitly write those. Elements
		// on the same line all share an argument-list-like rule that allows
		// splitting between zero, one, or all of them. This is faster in long
		// lists than using individual splits after each element.
		lineRule := v.memory.NewTypeArgumentRule()
		v.builder.startLazyRule(lineRule)

		for _, element := range elements {
			// See if the next element is on the next line.
			begin := element.BeginToken()
			if v.comments.endLine(begin.Previous) != v.comments.startLine(begin) {
				v.oneOrTwoNewlines()

				// Start a new rule for the new line.
				v.builder.endRule()
				lineRule = v.memory.NewTypeArgumentRule()
				v.builder.startLazyRule(lineRule)
			} else {
				lineRule.beforeArgument(v.split())
			}

			v.visit(element)
			v.writeCommaAfter(element)
		}

		v.builder.endRule()
	} else {
		for i, element := range elements {
			v.builder.split(false, i != 0)
			v.visit(element)
			v.writeCommaAfter(element)
		}
	}

	// If there is a collection inside this one, it forces this one to split.
	force := false
	if options.splitOuterCollection {
		last := len(v.collectionSplits) - 1
		force = v.collectionSplits[last]
		v.collectionSplits = v.collectionSplits[:last]
	}

	// If the collection has a trailing comma, the user must want it to split.
	// (Unless it's a single-element record literal, in which case the trailing
	// comma is required for disambiguation.)
	isSingleElementRecord := options.isRecord && len(elements) == 1
	if HasCommaAfterIterable(elements) && !isSingleElementRecord {
		force = true
	}

	v.endBody(rightBracket, force)
}

// visitTrailingCommaParameterList writes parameters, which is assumed to have a trailing
// comma after the last parameter.
//
// Parameter lists with trailing commas are formatted differently from regular parameter
// lists. They are treated more like collection literals.
func (v *SourceVisitor) visitTrailingCommaParameterList(parameters *ast.FormalParameterList) {
	list := parameters.Parameters().Slice()

	// Always split the parameters.
	v.builder.startRule(v.memory.NewHardRule())

	v.token(parameters.LeftParenthesis())

	// Find the parameter immediately preceding the optional parameters (if
	// there are any).
	lastRequired := -1
	for i, parameter := range list {
		if parameter.IsNamed() || parameter.IsOptionalPositional() {
			lastRequired = i - 1
			break
		}
	}

	// If all parameters are optional, put the "[" or "{" right after "(".
	if list[0].IsNamed() || list[0].IsOptionalPositional() {
		v.token(parameters.LeftDelimiter())
	}

	// Process the parameters as a separate set of chunks.
	v.builder = v.builder.startBlock(nil, true, false)

	for i, parameter := range list {
		v.newline()
		v.visit(parameter)
		v.writeCommaAfter(parameter)

		// If the optional parameters start after this one, put the delimiter
		// at the end of its line.
		if i == lastRequired {
			v.space()
			v.token(parameters.LeftDelimiter())
		}
	}

	// Put comments before the closing ")", "]", or "}" inside the block.
	firstDelimiter := parameters.RightDelimiter()
	if firstDelimiter == nil {
		firstDelimiter = parameters.RightParenthesis()
	}
	if firstDelimiter.PrecedingComments() != nil {
		v.newline()
		v.writePrecedingCommentsAndNewlines(firstDelimiter)
	}

	v.builder = v.builder.endBlock(true)
	v.builder.endRule()

	// Now write the delimiter itself.
	v.writeText(firstDelimiter.Lexeme(), firstDelimiter)
	if firstDelimiter != parameters.RightParenthesis() {
		v.token(parameters.RightParenthesis())
	}
}

// beginFormalParameter begins writing a formal parameter of any kind.
func (v *SourceVisitor) beginFormalParameter(node ast.FormalParameter) {
	v.builder.startLazyRule(v.memory.NewRule(CostParameterType))
	v.nestExpression()
	v.modifier(node.RequiredKeyword())
	v.modifier(node.CovariantKeyword())
}

// endFormalParameter ends writing a formal parameter of any kind.
func (v *SourceVisitor) endFormalParameter() {
	v.unnest()
	v.builder.endRule()
}

// visitIfCondition visits the `if (<expr> [case <pattern> [when <expr>]])` header of an
// if statement or element.
func (v *SourceVisitor) visitIfCondition(ifKeyword, leftParenthesis *scanner.Token, condition ast.Node, caseClause *ast.CaseClause, rightParenthesis *scanner.Token) {
	v.nestExpression()
	v.token(ifKeyword)
	v.space()
	v.token(leftParenthesis)

	if caseClause == nil {
		// Simple if with no "case".
		v.visit(condition)
	} else {
		// If-case.

		// Wrap the rule for splitting before "case" around the value expression
		// so that if the value splits, we split before "case" too.
		v.startRule()

		v.visit(condition)

		// "case" and pattern.
		v.split()
		v.token(caseClause.CaseKeyword())
		v.space()
		v.builder.startBlockArgumentNesting()
		v.builder.nestExpression(shortIndentExpression, true)
		v.visit(caseClause.GuardedPattern().Pattern())
		v.unnest()
		v.builder.endBlockArgumentNesting()

		v.builder.endRule() // Case rule.

		if whenClause := caseClause.GuardedPattern().WhenClause(); whenClause != nil {
			// Wrap the rule for "when" around the guard so that a split in the
			// guard splits at "when" too.
			v.startRule()
			v.split()
			v.builder.startBlockArgumentNesting()
			v.nestExpression()
			v.visitWhenClause(whenClause)
			v.unnest()
			v.builder.endBlockArgumentNesting()
			v.builder.endRule() // Guard rule.
		}
	}

	v.token(rightParenthesis)
	v.unnest()
}

func (v *SourceVisitor) visitWhenClause(whenClause *ast.WhenClause) {
	v.token(whenClause.WhenKeyword())
	v.space()
	v.visit(whenClause.Expression())
}

// separatorBetweenTypeAndVariable writes the separator between a type annotation and a
// variable or parameter. If the preceding type annotation ends in a delimited list of
// elements that have block formatting, then we don't split between the type annotation
// and parameter name, as in:
//
//	Function(
//	  int,
//	) variable;
//
// Otherwise, we can.
func (v *SourceVisitor) separatorBetweenTypeAndVariable(typ ast.TypeAnnotation, isSolo bool) {
	if typ == nil {
		return
	}

	isBlockType := false
	switch t := typ.(type) {
	case *ast.GenericFunctionType:
		// Function types get block-like formatting if they have a trailing comma.
		isBlockType = HasCommaAfterIterable(t.Parameters().Parameters().Slice())
	case *ast.RecordTypeAnnotation:
		// Record types always have block-like formatting.
		isBlockType = true
	}

	if isBlockType {
		v.space()
	} else if isSolo {
		v.soloSplit(CostNormal)
	} else {
		v.split()
	}
}

// splitEmptyBlock is whether node should be forced to split even if completely empty.
//
// Most empty blocks format as `{}` but in a couple of cases where there is a subsequent
// block, we split the previous one.
func splitEmptyBlock(node *ast.Block) bool {
	switch parent := node.Parent().(type) {
	case *ast.IfStatement:
		// Force a split when used as the then body of an if with an else:
		//
		//     if (condition) {
		//     } else ...
		return parent.ElseStatement() != nil && parent.ThenStatement() == ast.Statement(node)
	case *ast.CatchClause:
		// Force a split in an empty catch if there is a finally or other catch
		// after it.
		if tryStatement, ok := parent.Parent().(*ast.TryStatement); ok {
			return tryStatement.FinallyBlock() != nil || node != tryStatement.CatchClauses().Last().Body()
		}
	}

	return false
}

// assignmentCost gets the cost to split at an assignment (or `:` in the case of a named
// default value) with the given rightHandSide.
//
// "Block-like" expressions (collections and cascades) bind a bit tighter because it
// looks better to split inside them.
func assignmentCost(rightHandSide ast.Expression) int {
	switch rightHandSide.(type) {
	case *ast.ListLiteral, *ast.SetOrMapLiteral, *ast.CascadeExpression:
		return CostAssignBlock
	}
	return CostAssign
}

// beginBody begins writing a bracket-delimited body whose contents are a nested block
// chunk.
//
// Writes the delimiter (with a space after it when unsplit if space is set).
func (v *SourceVisitor) beginBody(leftBracket *scanner.Token, space bool) {
	v.token(leftBracket)

	// Create a rule for whether or not to split the block contents. If this
	// literal is associated with an argument list or if element that wants to
	// handle splitting and indenting it, use its rule. Otherwise, use a
	// default rule.
	rule := v.blockRules[leftBracket]
	if rule == nil {
		rule = v.memory.NewRule(CostNormal)
	}
	v.builder.startRule(rule)

	// Process the contents as a separate set of chunks.
	v.builder = v.builder.startBlock(v.blockPreviousChunks[leftBracket], true, space)
}

// endBody ends the body started by a call to beginBody. If forceSplit is set, forces the
// body to split.
func (v *SourceVisitor) endBody(rightBracket *scanner.Token, forceSplit bool) {
	// Put comments before the closing delimiter inside the block.
	hasLeadingNewline := v.writePrecedingCommentsAndNewlines(rightBracket)

	v.builder = v.builder.endBlock(hasLeadingNewline || forceSplit)

	v.builder.endRule()

	// Now write the delimiter itself.
	v.writeText(rightBracket.Lexeme(), rightBracket)
}

// visitConfigurations visits a list of configurations in an import or export directive.
func (v *SourceVisitor) visitConfigurations(configurations *ast.NodeList[*ast.Configuration]) {
	if configurations.IsEmpty() {
		return
	}

	v.startRule()

	for _, configuration := range configurations.Slice() {
		v.split()
		v.visit(configuration)
	}

	v.builder.endRule()
}

// visitCombinator visits a "combinator".
//
// This is a keyword followed by a list of nodes, with specific line splitting rules. As
// the name implies, this is used for HideCombinator and ShowCombinator, but it also used
// for "with" and "implements" clauses in class declarations, which are formatted the
// same way.
//
// This assumes the current rule is a CombinatorRule.
func visitCombinator[E ast.Node](v *SourceVisitor, keyword *scanner.Token, nodes []E) {
	// Allow splitting before the keyword.
	rule := v.builder.rule()
	if rule.kind != RuleKindCombinator {
		panic("the current rule is not a CombinatorRule")
	}
	rule.addCombinator(v.split())

	v.nestExpression()
	v.token(keyword)

	rule.addName(v.split())
	visitCommaSeparatedNodes(v, nodes, func() { rule.addName(v.split()) })

	v.unnest()
}

// simpleStatement writes the simple statement or semicolon-delimited top-level
// declaration.
//
// Handles nesting if a line break occurs in the statement and writes the terminating
// semicolon. Invokes body which should write statement itself.
func (v *SourceVisitor) simpleStatement(semicolon *scanner.Token, body func()) {
	v.nestExpression()
	body()

	v.token(semicolon)
	v.unnest()
}

// beforeBlock marks the block that starts with token as being controlled by rule and
// following previousChunk, which may be nil.
//
// When the block is visited, these will determine the indentation and splitting rule for
// the block.
func (v *SourceVisitor) beforeBlock(token *scanner.Token, rule *Rule, previousChunk *Chunk) {
	v.blockRules[token] = rule
	if previousChunk != nil {
		v.blockPreviousChunks[token] = previousChunk
	}
}

// visitBody writes the brace-delimited body containing nodes.
func visitBody[E ast.Node](v *SourceVisitor, leftBracket *scanner.Token, nodes []E, rightBracket *scanner.Token) {
	// Don't allow splitting in an empty body.
	if !CanSplit(nodes, rightBracket) {
		v.token(leftBracket)
		v.token(rightBracket)
		return
	}

	v.beginBody(leftBracket, false)
	visitBodyContents(v, nodes)
	v.endBody(rightBracket, len(nodes) != 0)
}

// writeStringLiteral writes the string literal to the output.
//
// Splits multiline strings into separate chunks so that the line splitter can handle
// them correctly.
func (v *SourceVisitor) writeStringLiteral(token *scanner.Token) {
	// Since we output the string literal manually, ensure any preceding
	// comments are written first.
	v.writePrecedingCommentsAndNewlines(token)

	line, rest, more := cutLine(token.Lexeme())
	offset := token.Offset
	if more {
		// Special case for multiline string which contains
		// at least one newline.
		v.writeStringFirstLine(line, token, offset)
	} else {
		v.writeTextAt(line, token, offset, true)
	}

	for more {
		// The Dart code counts every line terminator as one character, even "\r\n".
		offset += Length16(line) + 1
		line, rest, more = cutLine(rest)
		v.builder.writeNewline(false, true, true)
		v.writeTextAt(line, token, offset, false)
	}
}

// cutLine returns the text before and after the first line terminator in s, and whether
// there is one.
func cutLine(s string) (line, rest string, more bool) {
	i := strings.IndexAny(s, "\r\n")
	if i < 0 {
		return s, "", false
	}
	if s[i] == '\r' && i+1 < len(s) && s[i+1] == '\n' {
		return s[:i], s[i+2:], true
	}
	return s[:i], s[i+1:], true
}

// writeStringFirstLine writes the first line of a multi-line string.
//
// If the string is a multiline string, and it has only whitespace and escaped whitespace
// before a first line break, omit the non-escaped trailing whitespace. Normalize escaped
// non-final whitespace to spaces.
func (v *SourceVisitor) writeStringFirstLine(line string, token *scanner.Token, offset int) {
	// Detect leading whitespace on the first line of multiline strings.
	quoteStart := 0
	if strings.HasPrefix(line, "r") {
		quoteStart = 1
	}
	quoteEnd := quoteStart + 3
	backslashCount := 0
	if len(line) > quoteEnd &&
		(strings.HasPrefix(line[quoteStart:], "'''") || strings.HasPrefix(line[quoteStart:], `"""`)) {
		// Start of a multiline string literal.
		// Check if rest of the line is whitespace, possibly preceded by
		// backslash, or has a single trailing backslash preceding the newline.
		// Count the backslashes.
		cursor := quoteEnd
		for {
			char := line[cursor]
			if char == '\\' {
				cursor++
				backslashCount++
				if cursor >= len(line) {
					break
				}
				char = line[cursor]
			}
			if char != ' ' && char != '\t' {
				break
			}
			cursor++
			if cursor >= len(line) {
				break
			}
		}
		if cursor == len(line) {
			// No invalid character sequence found before end of line.
			// Normalize the ignored "escaped" whitespace which has no
			// effect on string content.
			firstLineText := line[:quoteEnd]
			if backslashCount > 0 {
				firstLineText += `\` + strings.Repeat(` \`, backslashCount-1)
			}
			v.writeTextAt(firstLineText, token, offset, true)
			return
		}
	}
	v.writeTextAt(line, token, offset, true)
}

// writeCommaAfter writes the comma token following node, if there is one.
func (v *SourceVisitor) writeCommaAfter(node ast.Node) { v.token(CommaAfter(node)) }

// modifier emits the given modifier if it's not nil, followed by non-breaking
// whitespace.
func (v *SourceVisitor) modifier(modifier *scanner.Token) {
	if modifier != nil {
		v.token(modifier)
		v.space()
	}
}

// space emits a non-breaking space.
func (v *SourceVisitor) space() { v.builder.writeSpace() }

// newline emits a single mandatory newline.
func (v *SourceVisitor) newline() { v.builder.writeNewline(false, false, false) }

// twoNewlines emits two mandatory newlines.
func (v *SourceVisitor) twoNewlines() { v.builder.writeNewline(true, false, false) }

// splitOrNewline allows either a single split or newline to be emitted before the next
// non-whitespace token based on whether a newline exists in the source between the last
// token and the next one.
func (v *SourceVisitor) splitOrNewline() {
	if v.linesBeforeNextToken() > 0 {
		v.builder.writeNewline(false, false, true)
	} else {
		v.split()
	}
}

// splitOrTwoNewlines allows either a single split or two newlines to be emitted before
// the next non-whitespace token based on whether any blank lines exist in the source
// between the last token and the next one.
func (v *SourceVisitor) splitOrTwoNewlines() {
	if v.linesBeforeNextToken() > 1 {
		v.twoNewlines()
	} else {
		v.split()
	}
}

// oneOrTwoNewlines allows either one or two newlines to be emitted before the next
// non-whitespace token based on whether any blank lines exist in the source between the
// last token and the next one.
func (v *SourceVisitor) oneOrTwoNewlines() {
	v.builder.writeNewline(v.linesBeforeNextToken() > 1, false, false)
}

// linesBeforeNextToken is the number of newlines between the last written token and the
// next one to be written, including comments.
func (v *SourceVisitor) linesBeforeNextToken() int {
	next := v.lastToken.Next
	if comments := next.PrecedingComments(); comments != nil {
		next = comments
	}

	return v.comments.startLine(next) - v.comments.endLine(v.lastToken)
}

// split writes a single space split owned by the current rule. Returns the chunk the
// split was applied to.
func (v *SourceVisitor) split() *Chunk { return v.builder.split(true, true) }

// zeroSplit writes a zero-space split owned by the current rule. Returns the chunk the
// split was applied to.
func (v *SourceVisitor) zeroSplit() *Chunk { return v.builder.split(true, false) }

// soloSplit writes a single space split with its own rule.
func (v *SourceVisitor) soloSplit(cost int) *Rule {
	rule := v.memory.NewRule(cost)
	v.builder.startRule(rule)
	v.split()
	v.builder.endRule()
	return rule
}

// soloZeroSplit writes a zero-space split with its own rule.
func (v *SourceVisitor) soloZeroSplit() {
	v.startRule()
	v.zeroSplit()
	v.builder.endRule()
}

// token emits token, along with any comments and formatted whitespace that comes before
// it. Does nothing if token is nil.
func (v *SourceVisitor) token(token *scanner.Token) {
	if token == nil {
		return
	}

	v.writePrecedingCommentsAndNewlines(token)
	v.writeText(token.Lexeme(), token)
}

// tokenAfterSpace is token with a space before the token, after its comments.
func (v *SourceVisitor) tokenAfterSpace(token *scanner.Token) {
	if token == nil {
		return
	}

	v.writePrecedingCommentsAndNewlines(token)
	v.space()
	v.writeText(token.Lexeme(), token)
}

// writePrecedingCommentsAndNewlines writes all formatted whitespace and comments that
// appear before token.
func (v *SourceVisitor) writePrecedingCommentsAndNewlines(token *scanner.Token) bool {
	comment := token.PrecedingComments()

	// For performance, avoid calculating newlines between tokens unless
	// actually needed.
	if comment == nil {
		return false
	}

	// If the token's comments are already handled, do not write them here.
	if _, ok := v.suppressPrecedingCommentsAndNewLines[token]; ok {
		return false
	}

	previousLine := v.comments.endLine(token.Previous)
	tokenLine := v.comments.startLine(token)

	// Edge case: The analyzer includes the "\n" in the script tag's lexeme,
	// which confuses some of these calculations. We don't want to allow a
	// blank line between the script tag and a following comment anyway, so
	// just override the script tag's line.
	if token.Previous.Type == scanner.TokenTypeScriptTag {
		previousLine = tokenLine
	}

	var comments []*ShortComment
	for ; comment != nil; comment = comment.Next {
		commentLine := v.comments.startLine(comment)
		isFirst := comment == token.PrecedingComments()

		// Don't preserve newlines at the top of the file.
		if isFirst && token.Previous.Type == scanner.TokenTypeEof {
			previousLine = commentLine
		}

		text := trimDartWhitespace(comment.Lexeme())
		linesBefore := commentLine - previousLine
		flushLeft := v.comments.startColumn(comment) == 1
		isLineDoc := strings.HasPrefix(text, "///") && !strings.HasPrefix(text, "////")

		if isLineDoc {
			// Line doc comments are always indented even if they were flush left.
			flushLeft = false

			// Always add a blank line (if possible) before a doc comment block.
			if isFirst {
				linesBefore = 2
			}
		}

		typ := CommentTypeBlock
		if isLineDoc || strings.HasPrefix(text, "/**") && text != "/**/" {
			typ = CommentTypeDoc
		} else if comment.Type == scanner.TokenTypeSingleLineComment {
			typ = CommentTypeLine
		} else if commentLine == previousLine || commentLine == tokenLine {
			typ = CommentTypeInlineBlock
		}

		sourceComment := &ShortComment{
			SourceComment: SourceComment{Text: text, Type: typ, Offset: comment.Offset, FlushLeft: flushLeft},
			linesBefore:   linesBefore,
		}

		// If this comment contains either of the selection endpoints, mark them
		// in the comment.
		sourceComment.selectionStart, sourceComment.selectionEnd = v.selection.within(comment.Offset, comment.Length())

		comments = append(comments, sourceComment)

		previousLine = v.comments.endLine(comment)
	}

	v.builder.writeComments(comments, tokenLine-previousLine, token.Lexeme())

	// This is wrong for a block comment before a line comment, but the Dart code
	// does the same.
	return comments[0].linesBefore > 0
}

// writeText writes text to the current chunk, derived from token.
//
// Also outputs the selection endpoints if needed.
func (v *SourceVisitor) writeText(text string, token *scanner.Token) {
	v.writeTextAt(text, token, token.Offset, true)
}

// writeTextAt is writeText with the offset of the text in the source. See
// ChunkBuilder.write for mergeEmptySplits.
func (v *SourceVisitor) writeTextAt(text string, token *scanner.Token, offset int, mergeEmptySplits bool) {
	v.builder.write(text, mergeEmptySplits)

	// If this text contains either of the selection endpoints, mark them in
	// the chunk.
	if v.selection.source.HasSelection {
		length := Length16(text)
		start, end := v.selection.within(offset, length)
		if start >= 0 {
			v.builder.startSelectionFromEnd(length - start)
		}
		if end >= 0 {
			v.builder.endSelectionFromEnd(length - end)
		}
	}

	v.lastToken = token
}

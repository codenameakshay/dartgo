// Port of front_end/piece_factory.dart.
package format

import (
	"reflect"

	"github.com/codenameakshay/dartgo/internal/ast"
	"github.com/codenameakshay/dartgo/internal/scanner"
	"github.com/codenameakshay/dartgo/internal/sdkver"
)

// BinaryOperation is a destructured binary operator-like syntactic construct.
type BinaryOperation struct {
	Left     ast.Node
	Operator *scanner.Token
	Right    ast.Node
}

// DefaultValue is Dart's `(Token separator, Expression value)` record: the `=`
// or `:` separator and the constant value expression.
type DefaultValue struct {
	Separator *scanner.Token
	Value     ast.Expression
}

// NodeContext is the kind of syntax surrounding a node when being converted to
// a Piece, if that surrounding syntax may affect how the child node is
// formatted.
type NodeContext int

const (
	// NodeContextNone is no specified context.
	NodeContextNone NodeContext = iota

	// NodeContextAssignment is the right-hand side of an assignment-like form.
	NodeContextAssignment

	// NodeContextCascadeTarget is the target of a cascade expression.
	NodeContextCascadeTarget

	// NodeContextConditionalBranch is the then or else operand of a conditional
	// expression.
	NodeContextConditionalBranch

	// NodeContextForLoopVariable is a variable declaration in a for loop.
	NodeContextForLoopVariable

	// NodeContextNamedExpression is an expression in a named argument or named
	// record field.
	NodeContextNamedExpression

	// NodeContextMultilineStringInterpolation is a string interpolation inside a
	// multiline string.
	NodeContextMultilineStringInterpolation

	// NodeContextSwitchExpressionCase is the outermost pattern in a switch
	// expression case.
	NodeContextSwitchExpressionCase
)

// pfNode turns a typed nil pointer held in an ast.Node into a nil interface.
func pfNode(n ast.Node) ast.Node {
	if n == nil {
		return nil
	}
	if rv := reflect.ValueOf(n); rv.Kind() == reflect.Ptr && rv.IsNil() {
		return nil
	}
	return n
}

// pfCanBlockSplit is `canBlockSplit` for an Expression or a DartPattern.
func pfCanBlockSplit(n ast.Node) bool {
	switch n := n.(type) {
	case ast.Expression:
		return CanBlockSplitExpression(n)
	case ast.DartPattern:
		return CanBlockSplitDartPattern(n)
	}
	return false
}

func pfDefaultListStyle() ListStyle { return NewListStyle(CommasTrailing, 1, false) }

// WriteArgumentList writes a ListPiece for an argument list.
func (v *AstNodeVisitor) WriteArgumentList(argumentList *ast.ArgumentList) {
	v.WriteArguments(
		argumentList.LeftParenthesis(),
		argumentList.Arguments().Slice(),
		argumentList.RightParenthesis(),
	)
}

// WriteArguments writes a ListPiece for an argument list.
func (v *AstNodeVisitor) WriteArguments(leftBracket *scanner.Token, arguments []ast.Argument, rightBracket *scanner.Token) {
	argumentNodes := nodeListToNodes(arguments)

	// In 3.7, we don't support preserving trailing commas or eager splitting.
	if v.Style.Is3Dot7() {
		v.WriteList(argumentNodes, leftBracket, rightBracket, pfDefaultListStyle(), false, true, true)
		return
	}

	// If the argument list is completely empty, write the brackets inline so
	// we create fewer pieces.
	if !CanSplit(argumentNodes, rightBracket) {
		v.Pieces.Token(leftBracket, false, false, false)
		v.Pieces.Token(rightBracket, false, false, false)
		return
	}

	v.Contents.BeginCall(arguments)

	builder := NewDelimitedListBuilder(v, pfDefaultListStyle())
	builder.LeftBracket(leftBracket)
	builder.VisitAll(argumentNodes, true)
	builder.RightBracket(rightBracket, nil, nil)
	argumentsPiece := builder.Build(v.Style.PreserveTrailingCommaBefore(rightBracket), true)

	// If the call is complex enough, force it to split even if it would fit.
	if v.Contents.EndCall(arguments) {
		// Don't force an argument list to fully split if it could block split.
		// ListPiece can't be forced to block split, so it isn't eagerly split
		// at all: block arguments will force the call to split on their own.
		if lp, ok := argumentsPiece.(*ListPiece); !ok || !lp.HasBlockElement() {
			argumentsPiece.Pin(StateSplit)
		}
	}

	v.Pieces.Add(argumentsPiece)
}

// WriteBody writes a bracket-delimited block or declaration body.
//
// If forceSplit is true, then the block will split even if empty.
func (v *AstNodeVisitor) WriteBody(leftBracket *scanner.Token, contents []ast.Node, rightBracket *scanner.Token, forceSplit bool) {
	// If the body is completely empty, write the brackets directly inline so
	// that we create fewer pieces.
	if !forceSplit && !CanSplit(contents, rightBracket) {
		v.Pieces.Token(leftBracket, false, false, false)
		v.Pieces.Token(rightBracket, false, false, false)
		return
	}

	sequence := NewSequenceBuilder(v)

	// Treat the `{` as soft so that if a function expression follows a long
	// string literal (like the lambda after a description in a `test()` call),
	// then the function header doesn't interfere with the soft overflow of the
	// string.
	sequence.LeftBracket(leftBracket, true)

	needsBlank := false
	for _, node := range contents {
		// dart_style 3.1.6 and older added a blank line immediately after a node
		// with a body, which also added a blank before a trailing comment (#1644).
		if sdkver.Before(3, 13, 0) {
			sequence.Visit(node, IndentNone, false)
			if HasNonEmptyBody(node) {
				sequence.AddBlank()
			}
			continue
		}
		sequence.Visit(node, IndentNone, needsBlank)

		// If the node has a non-empty braced body, then require a blank line
		// between it and the next node.
		needsBlank = HasNonEmptyBody(node)
	}

	sequence.RightBracket(rightBracket)
	v.Pieces.Add(sequence.Build(forceSplit))
}

// WriteBlock writes a SequencePiece for a given Block.
func (v *AstNodeVisitor) WriteBlock(block *ast.Block, forceSplit bool) {
	v.WriteBody(
		block.LeftBracket(),
		AstNodes(block.Statements()),
		block.RightBracket(),
		forceSplit,
	)
}

// WriteBreak writes a piece for a `break` or `continue` statement.
func (v *AstNodeVisitor) WriteBreak(keyword *scanner.Token, label *ast.LabelReference, semicolon *scanner.Token) {
	v.Pieces.Token(keyword, false, false, false)
	v.Pieces.Visit(pfNode(label), true, false, NodeContextNone)
	v.Pieces.Token(semicolon, false, false, false)
}

func (v *AstNodeVisitor) WriteChain(node ast.Expression) {
	v.Pieces.Add(
		NewChainBuilder(v, node).Build(v.ParentContext() == NodeContextCascadeTarget),
	)
}

// WriteCollection writes a ListPiece for a collection literal or pattern.
//
// If splitEagerly is true, then this collection is forced to split if its
// contents are sufficiently complex enough to be hard to read on one line even
// if it would otherwise fit.
//
// If preserveNewlines is true, then any newlines or lack of newlines between
// pairs of elements in the input are preserved in the output.
func (v *AstNodeVisitor) WriteCollection(leftBracket *scanner.Token, elements []ast.Node, rightBracket *scanner.Token, constKeyword *scanner.Token, typeArguments *ast.TypeArgumentList, style ListStyle, splitEagerly, preserveNewlines bool) {
	v.Pieces.Modifier(constKeyword)
	v.Pieces.Visit(pfNode(typeArguments), false, false, NodeContextNone)

	// If the collection is completely empty, write the brackets inline so we
	// create fewer pieces. The early return here also means that an empty
	// collection won't affect nesting and force outer collections to split.
	if !CanSplit(elements, rightBracket) {
		v.Pieces.Token(leftBracket, false, false, false)
		v.Pieces.Token(rightBracket, false, false, false)
		return
	}

	// Add this collection to the stack.
	if splitEagerly {
		v.Contents.BeginCollection(v.ParentContext() == NodeContextNamedExpression)
	}

	collection := v.Pieces.Build(func() {
		v.WriteList(elements, leftBracket, rightBracket, style, preserveNewlines, false, true)
	}, nil, false)

	if splitEagerly && v.Contents.EndCollection(len(elements)) {
		collection.Pin(StateSplit)
	}

	v.Pieces.Add(collection)
}

// CreateCommaSeparated creates a comma-separated ListPiece for nodes.
func (v *AstNodeVisitor) CreateCommaSeparated(nodes []ast.Node) Piece {
	builder := NewDelimitedListBuilder(v, NewListStyle(CommasNonTrailing, 1, false))
	for _, node := range nodes {
		builder.Visit(node)
	}
	return builder.Build(false, true)
}

// WriteControlFlowStart writes the leading keyword and parenthesized
// expression at the beginning of an `if`, `while`, or `switch` expression or
// statement.
func (v *AstNodeVisitor) WriteControlFlowStart(keyword, leftParenthesis *scanner.Token, value ast.Expression, rightParenthesis *scanner.Token) {
	v.Pieces.Token(keyword, false, false, false)
	v.Pieces.Space()
	v.Pieces.Token(leftParenthesis, false, false, false)
	v.Pieces.Visit(value, false, false, NodeContextNone)
	v.Pieces.Token(rightParenthesis, false, false, false)
}

// CreateEnumConstant creates a Piece for an enum constant.
//
// If commaAfter is true, then a comma after the constant is written, if
// present. If the constant is the last constant in an enum declaration that
// also declares members (and preserve trailing commas is off), then semicolon
// is the `;` token before the members and will be written after the constant.
func (v *AstNodeVisitor) CreateEnumConstant(node *ast.EnumConstantDeclaration, commaAfter bool, semicolon *scanner.Token) Piece {
	return v.Pieces.Build(func() {
		v.Pieces.Token(node.Name(), false, false, false)
		if arguments := node.Arguments(); arguments != nil {
			v.Pieces.Visit(pfNode(arguments.TypeArguments()), false, false, NodeContextNone)
			v.Pieces.Visit(pfNode(arguments.ConstructorSelector()), false, false, NodeContextNone)
			v.Pieces.Visit(pfNode(arguments.ArgumentList()), false, false, NodeContextNone)
		}

		if commaAfter {
			v.Pieces.Token(CommaAfter(node), false, false, false)
		} else if semicolon != nil {
			// Discard the trailing comma if there is one since there is a
			// semicolon to use as the separator, but preserve any comments before
			// the discarded comma.
			v.Pieces.Add(v.Pieces.TokenPiece(semicolon, CommaAfter(node), false, false))
		}
	}, node.Metadata().Slice(), false)
}

// WriteFor writes a piece for a for statement or element.
func (v *AstNodeVisitor) WriteFor(awaitKeyword, forKeyword, leftParenthesis *scanner.Token, forLoopParts ast.ForLoopParts, rightParenthesis *scanner.Token, body ast.Node, hasBlockBody, forceSplitBody bool) {
	forKeywordPiece := v.Pieces.Build(func() {
		v.Pieces.Modifier(awaitKeyword)
		v.Pieces.Token(forKeyword, false, false, false)
	}, nil, false)

	var forPartsPiece Piece

	emptyFor := false
	if fpe, ok := forLoopParts.(*ast.ForPartsWithExpression); ok {
		emptyFor = fpe.Initialization() == nil &&
			fpe.LeftSeparator().PrecedingComments() == nil &&
			fpe.Condition() == nil &&
			fpe.RightSeparator().PrecedingComments() == nil &&
			fpe.Updaters().IsEmpty() &&
			rightParenthesis.PrecedingComments() == nil
	}

	if emptyFor {
		// Edge case: A totally empty for loop is formatted just as `(;;)` with
		// no splits or spaces anywhere.
		fpe := forLoopParts.(*ast.ForPartsWithExpression)
		forPartsPiece = v.Pieces.Build(func() {
			v.Pieces.Token(leftParenthesis, false, false, false)
			v.Pieces.Token(fpe.LeftSeparator(), false, false, false)
			v.Pieces.Token(fpe.RightSeparator(), false, false, false)
			v.Pieces.Token(rightParenthesis, false, false, false)
		}, nil, false)
	} else if forParts, ok := forLoopParts.(ast.ForParts); ok {
		var initializer ast.Node
		switch fp := forParts.(type) {
		case *ast.ForPartsWithDeclarations:
			initializer = pfNode(fp.Variables())
		case *ast.ForPartsWithExpression:
			initializer = pfNode(fp.Initialization())
		case *ast.ForPartsWithPattern:
			initializer = pfNode(fp.Variables())
		}

		// In a C-style for loop, treat the for loop parts like an argument list
		// where each clause is a separate argument. This means that when they
		// split, they split like:
		//
		//     for (
		//       initializerClause;
		//       conditionClause;
		//       incrementClause
		//     ) {
		//       body;
		//     }
		partsList := NewDelimitedListBuilder(v, NewListStyle(CommasNone, 1, false))
		partsList.LeftBracket(leftParenthesis)

		// The initializer clause.
		if initializer != nil {
			partsList.AddCommentsBefore(initializer.BeginToken())
			partsList.Add(v.Pieces.Build(func() {
				v.Pieces.Visit(initializer, false, false, NodeContextForLoopVariable)
				v.Pieces.Token(forParts.LeftSeparator(), false, false, false)
			}, nil, false))
		} else {
			// No initializer, so look at the comments before `;`.
			partsList.AddCommentsBefore(forParts.LeftSeparator())
			partsList.Add(v.TokenPiece(forParts.LeftSeparator(), false, false))
		}

		// The condition clause.
		if conditionExpression := forParts.Condition(); conditionExpression != nil {
			partsList.AddCommentsBefore(conditionExpression.BeginToken())
			partsList.Add(v.Pieces.Build(func() {
				v.Pieces.Visit(conditionExpression, false, false, NodeContextNone)
				v.Pieces.Token(forParts.RightSeparator(), false, false, false)
			}, nil, false))
		} else {
			partsList.AddCommentsBefore(forParts.RightSeparator())
			partsList.Add(v.TokenPiece(forParts.RightSeparator(), false, false))
		}

		// The update clauses.
		if !forParts.Updaters().IsEmpty() {
			partsList.AddCommentsBefore(forParts.Updaters().First().BeginToken())

			// Unlike most places in the language, if the updaters split, we
			// don't want to add a trailing comma. But if the user has preserve
			// trailing commas on, we should preserve the comma if there is one
			// but not add one if there isn't and it splits.
			listStyle := NewListStyle(CommasNonTrailing, 1, false)
			if v.Style.PreserveTrailingCommaAfterForUpdaters() &&
				HasCommaBefore(rightParenthesis) {
				listStyle = NewListStyle(CommasTrailing, 1, false)
			}

			// Create a nested list builder for the updaters so that they can
			// remain unsplit even while the clauses split.
			updaterBuilder := NewDelimitedListBuilder(v, listStyle)

			for _, updater := range forParts.Updaters().Slice() {
				updaterBuilder.Visit(updater)
			}

			// Add the updater builder to the clause builder so that any comments
			// around a trailing comma after the updaters don't get dropped.
			partsList.AddInnerBuilder(
				updaterBuilder,
				v.Style.PreserveTrailingCommaBefore(rightParenthesis),
			)
		}

		partsList.RightBracket(rightParenthesis, nil, nil)
		forPartsPiece = partsList.Build(false, true)
	} else {
		switch forEachParts := forLoopParts.(type) {
		case *ast.ForEachPartsWithDeclaration:
			loopVariable := forEachParts.LoopVariable()
			forPartsPiece = v.Pieces.Build(func() {
				v.Pieces.Token(leftParenthesis, false, false, false)
				v.writeDeclaredForIn(
					loopVariable,
					forEachParts.InKeyword(),
					forEachParts.Iterable(),
				)
				v.Pieces.Token(rightParenthesis, false, false, false)
			}, nil, false)

		case *ast.ForEachPartsWithIdentifier:
			// If a for-in loop, treat the for parts like an assignment, so they
			// split like:
			//
			//     for (var variable in [
			//       initializer,
			//     ]) {
			//       body;
			//     }
			//
			// Passing `canBlockSplitLeft: true` allows `for (variable in
			// longExpression +\n thatWraps)`; the formatter prefers that over
			// forcing the `in` to split when the initializer does.
			identifier := forEachParts.Identifier()
			forPartsPiece = v.Pieces.Build(func() {
				v.Pieces.Token(leftParenthesis, false, false, false)
				v.writeForIn(
					identifier,
					forEachParts.InKeyword(),
					forEachParts.Iterable(),
				)
				v.Pieces.Token(rightParenthesis, false, false, false)
			}, nil, false)

		case *ast.ForEachPartsWithPattern:
			keyword := forEachParts.Keyword()
			metadata := forEachParts.Metadata().Slice()
			pattern := forEachParts.Pattern()
			forPartsPiece = v.Pieces.Build(func() {
				v.Pieces.Token(leftParenthesis, false, false, false)

				// Hoist any leading comments so they don't force the for-in
				// clauses to split.
				firstToken := keyword
				if len(metadata) > 0 {
					firstToken = metadata[0].BeginToken()
				}
				v.Pieces.HoistLeadingComments(firstToken, func() Piece {
					// Use a nested piece so that the metadata precedes the
					// keyword and not the `(`.
					return v.Pieces.Build(func() {
						v.Pieces.Token(keyword, false, false, false)
						v.Pieces.Space()
						v.writeForIn(
							pattern,
							forEachParts.InKeyword(),
							forEachParts.Iterable(),
						)
					}, metadata, true)
				})

				v.Pieces.Token(rightParenthesis, false, false, false)
			}, nil, false)

		default:
			panic("piece_factory: unhandled ForLoopParts")
		}
	}

	bodyPiece := v.NodePiece(body, false, NodeContextNone)

	// If there is metadata before the for loop variable or pattern, then make
	// sure that the entire contents of the for loop parts are indented so that
	// the annotations are indented.
	indentHeader := false
	switch parts := forLoopParts.(type) {
	case *ast.ForEachPartsWithDeclaration:
		indentHeader = !parts.LoopVariable().Metadata().IsEmpty()
	case *ast.ForEachPartsWithPattern:
		indentHeader = !parts.Metadata().IsEmpty()
	}

	if hasBlockBody {
		v.Pieces.Add(NewForPiece(forKeywordPiece, forPartsPiece, indentHeader))
		v.Pieces.Space()
		v.Pieces.Add(bodyPiece)
	} else {
		forPiece := NewControlFlowPiece(true)
		forPiece.Add(
			NewForPiece(forKeywordPiece, forPartsPiece, indentHeader),
			bodyPiece,
			false,
		)

		if forceSplitBody {
			forPiece.Pin(StateSplit)
		}
		v.Pieces.Add(forPiece)
	}
}

// WriteFormalParameter writes a normal (not function-typed) formal parameter
// with a name and/or type annotation.
//
// If mutableKeyword is given, it should be the `var` or `final` keyword. If
// fieldKeyword and period are given, the former should be the `this` or
// `super` keyword for an initializing formal or super parameter.
func (v *AstNodeVisitor) WriteFormalParameter(node ast.FormalParameter, typ ast.TypeAnnotation, name, mutableKeyword, fieldKeyword, period *scanner.Token) {
	var defaultValueRecord *DefaultValue
	if defaultClause := node.DefaultClause(); defaultClause != nil {
		defaultValueRecord = &DefaultValue{defaultClause.Separator(), defaultClause.Value()}
	}

	v.WriteParameter(
		typ,
		name,
		node.Metadata().Slice(),
		[]*scanner.Token{node.RequiredKeyword(), node.CovariantKeyword(), mutableKeyword},
		fieldKeyword,
		period,
		defaultValueRecord,
	)
}

// WriteFunction writes a function, method, getter, or setter declaration.
//
// If modifierKeyword is given, it should be the `static` or `abstract`
// modifier on a method declaration. If operatorKeyword is given, it should be
// the `operator` keyword on an operator declaration. If propertyKeyword is
// given, it should be the `get` or `set` keyword on a getter or setter
// declaration.
func (v *AstNodeVisitor) WriteFunction(metadata []*ast.Annotation, modifiers []*scanner.Token, returnType ast.TypeAnnotation, operatorKeyword, propertyKeyword, name *scanner.Token, typeParameters *ast.TypeParameterList, parameters *ast.FormalParameterList, body ast.FunctionBody) {
	// Create a piece to attach metadata to the function.
	v.Pieces.WithMetadata(metadata, func() {
		v.WriteFunctionAndReturnType(modifiers, returnType, func() {
			// If there's no return type, attach modifiers to the signature.
			if returnType == nil {
				for _, keyword := range modifiers {
					v.Pieces.Modifier(keyword)
				}
			}

			v.Pieces.Modifier(operatorKeyword)
			v.Pieces.Modifier(propertyKeyword)
			v.Pieces.Token(name, false, false, false)
			v.Pieces.Visit(pfNode(typeParameters), false, false, NodeContextNone)
			v.Pieces.Visit(pfNode(parameters), false, false, NodeContextNone)
			v.Pieces.Visit(body, false, false, NodeContextNone)
		})
	}, false)
}

// WriteFunctionAndReturnType writes a return type followed by either a
// function signature (when writing a function type annotation or
// function-typed formal) or a signature and a body (when writing a function
// declaration).
//
// The writeFunction callback should write the function's signature and body if
// there is one.
//
// If there is no return type, invokes writeFunction directly and returns.
// Otherwise, writes the return type and function and wraps them in a piece to
// allow splitting after the return type.
func (v *AstNodeVisitor) WriteFunctionAndReturnType(modifiers []*scanner.Token, returnType ast.TypeAnnotation, writeFunction func()) {
	if returnType == nil {
		writeFunction()
		return
	}

	// Hoist any comments before the function so they don't force a split
	// between the return type and function. In most cases, this doesn't matter
	// because the SequenceBuilder for the surrounding code will separate out
	// the leading comment. But if there is a metadata annotation followed by
	// a comment, then the function, then the comment doesn't get captured by
	// the SequenceBuilder, as in:
	//
	//     @meta
	//     // Weird place for comment.
	//     int f() {}
	firstToken := FirstNonCommentToken(returnType)
	for _, modifier := range modifiers {
		if modifier != nil {
			firstToken = modifier
			break
		}
	}
	v.Pieces.HoistLeadingComments(firstToken, func() Piece {
		returnTypePiece := v.Pieces.Build(func() {
			for _, keyword := range modifiers {
				v.Pieces.Modifier(keyword)
			}

			v.Pieces.Visit(returnType, false, false, NodeContextNone)
		}, nil, false)

		signature := v.Pieces.Build(func() {
			writeFunction()
		}, nil, false)

		return NewVariablePiece(returnTypePiece, []Piece{signature}, true, v.Style.Is3Dot7())
	})
}

// WriteDefaultValue writes a piece for the parameter followed by its default
// value, if it has one. Otherwise, just writes parameter.
func (v *AstNodeVisitor) WriteDefaultValue(parameter Piece, defaultValue *DefaultValue) {
	if defaultValue == nil {
		v.Pieces.Add(parameter)
		return
	}

	separator, value := defaultValue.Separator, defaultValue.Value

	operatorPiece := v.Pieces.Build(func() {
		if !v.Style.Is3Dot7() {
			v.Pieces.Add(parameter)
		}
		if separator.Type == scanner.TokenTypeEq {
			v.Pieces.Space()
		}
		v.Pieces.Token(separator, false, false, false)
		if separator.Type != scanner.TokenTypeEq {
			v.Pieces.Space()
		}
	}, nil, false)

	valuePiece := v.NodePiece(value, false, NodeContextAssignment)

	if v.Style.Is3Dot7() {
		v.Pieces.Add(NewAssignPiece3Dot7(
			operatorPiece,
			valuePiece,
			parameter,
			false,
			CanBlockSplitExpression(value),
			false,
		))
	} else {
		v.Pieces.Add(NewAssignPiece(operatorPiece, valuePiece, true))
	}
}

// WriteFunctionType writes a function type or function-typed formal.
//
// If creating a piece for a function-typed formal, then parameter is the
// formal parameter. If there is a default value, then it is the `=` or `:`
// separator followed by the constant expression.
//
// If this is a function-typed initializing formal (`this.foo()`), then
// fieldKeyword is `this` and period is the `.`. Likewise, for a function-typed
// super parameter, fieldKeyword is `super`.
func (v *AstNodeVisitor) WriteFunctionType(returnType ast.TypeAnnotation, functionKeywordOrName *scanner.Token, typeParameters *ast.TypeParameterList, parameters *ast.FormalParameterList, question *scanner.Token, parameter ast.FormalParameter, fieldKeyword, period *scanner.Token) {
	var metadata []*ast.Annotation
	if parameter != nil {
		metadata = parameter.Metadata().Slice()
	}
	v.Pieces.WithMetadata(metadata, func() {
		var modifiers []*scanner.Token
		if parameter != nil {
			modifiers = []*scanner.Token{
				parameter.RequiredKeyword(),
				parameter.CovariantKeyword(),
				parameter.ConstFinalOrVarKeyword(),
			}
		} else {
			modifiers = []*scanner.Token{nil, nil, nil}
		}

		write := func() {
			// If there's no return type, attach the parameter modifiers to the
			// signature.
			if returnType == nil {
				for _, modifier := range modifiers {
					v.Pieces.Modifier(modifier)
				}
			}

			v.Pieces.Token(fieldKeyword, false, false, false)
			v.Pieces.Token(period, false, false, false)
			v.Pieces.Token(functionKeywordOrName, false, false, false)
			v.Pieces.Visit(pfNode(typeParameters), false, false, NodeContextNone)
			v.Pieces.Visit(pfNode(parameters), false, false, NodeContextNone)
			v.Pieces.Token(question, false, false, false)
		}

		var defaultClause *ast.FormalParameterDefaultClause
		if parameter != nil {
			defaultClause = parameter.DefaultClause()
		}

		if defaultClause != nil {
			function := v.Pieces.Build(func() {
				v.WriteFunctionAndReturnType(modifiers, returnType, write)
			}, nil, false)

			v.WriteDefaultValue(function, &DefaultValue{defaultClause.Separator(), defaultClause.Value()})
		} else {
			v.WriteFunctionAndReturnType(modifiers, returnType, write)
		}
	}, true)
}

// WriteParenthesized writes a parenthesized expression or pattern.
func (v *AstNodeVisitor) WriteParenthesized(leftBracket *scanner.Token, content ast.Node, rightBracket *scanner.Token) {
	v.Pieces.Token(leftBracket, false, false, false)
	v.Pieces.Visit(content, false, false, NodeContextNone)
	v.Pieces.Token(rightBracket, false, false, false)
}

// WriteIfCondition writes a piece for the header -- everything from the `if`
// keyword to the closing `)` -- of an if statement, if element, if-case
// statement, or if-case element.
func (v *AstNodeVisitor) WriteIfCondition(ifKeyword, leftParenthesis *scanner.Token, expression ast.Expression, caseClause *ast.CaseClause, rightParenthesis *scanner.Token) {
	v.Pieces.Token(ifKeyword, false, false, false)
	v.Pieces.Space()
	v.Pieces.Token(leftParenthesis, false, false, false)

	if caseClause != nil {
		expressionPiece := v.NodePiece(expression, false, NodeContextNone)

		casePiece := v.Pieces.Build(func() {
			v.Pieces.Token(caseClause.CaseKeyword(), false, false, false)
			v.Pieces.Space()
			v.Pieces.Visit(caseClause.GuardedPattern().Pattern(), false, false, NodeContextNone)
		}, nil, false)

		guardPiece := v.OptionalNodePiece(pfNode(caseClause.GuardedPattern().WhenClause()))

		v.Pieces.Add(NewIfCasePiece(
			expressionPiece,
			casePiece,
			guardPiece,
			CanBlockSplitDartPattern(caseClause.GuardedPattern().Pattern()),
			v.Style.BlockFormatIfCaseWithGuard(),
		))
	} else {
		v.Pieces.Visit(expression, false, false, NodeContextNone)
	}

	v.Pieces.Token(rightParenthesis, false, false, false)
}

// WriteTry writes a TryPiece for try statement.
func (v *AstNodeVisitor) WriteTry(tryStatement *ast.TryStatement) {
	v.Pieces.Token(tryStatement.TryKeyword(), false, false, false)
	v.Pieces.Space()
	v.WriteBlock(tryStatement.Body(), false)

	catchClauses := tryStatement.CatchClauses().Slice()
	for i, catchClause := range catchClauses {
		v.Pieces.Space()
		if onKeyword := catchClause.OnKeyword(); onKeyword != nil {
			v.Pieces.Token(onKeyword, false, true, false)
			v.Pieces.Visit(catchClause.ExceptionType(), false, false, NodeContextNone)
		}

		if catchClause.OnKeyword() != nil && catchClause.CatchKeyword() != nil {
			v.Pieces.Space()
		}

		if catchKeyword := catchClause.CatchKeyword(); catchKeyword != nil {
			v.Pieces.Token(catchKeyword, false, false, false)
			v.Pieces.Space()

			parameters := NewDelimitedListBuilder(v, NewListStyle(CommasNonTrailing, 1, false))
			parameters.LeftBracket(catchClause.LeftParenthesis())
			if exceptionParameter := catchClause.ExceptionParameter(); exceptionParameter != nil {
				parameters.Visit(exceptionParameter)
			}
			if stackTraceParameter := catchClause.StackTraceParameter(); stackTraceParameter != nil {
				parameters.Visit(stackTraceParameter)
			}
			parameters.RightBracket(catchClause.RightParenthesis(), nil, nil)
			v.Pieces.Add(parameters.Build(false, true))
		}

		v.Pieces.Space()

		// Edge case: When there's another catch/on/finally after this one, we
		// want to force the block to split even if it's empty.
		//
		//     try {
		//       ..
		//     } on Foo {
		//     } finally Bar {
		//       body;
		//     }
		forceSplit := i < len(catchClauses)-1 || tryStatement.FinallyBlock() != nil
		v.WriteBlock(catchClause.Body(), forceSplit)
	}

	if finallyBlock := tryStatement.FinallyBlock(); finallyBlock != nil {
		v.Pieces.Space()
		v.Pieces.Token(tryStatement.FinallyKeyword(), false, false, false)
		v.Pieces.Space()
		v.WriteBlock(finallyBlock, false)
	}
}

// WriteImport writes an ImportPiece for an import or export directive.
func (v *AstNodeVisitor) WriteImport(directive ast.NamespaceDirective, keyword, deferredKeyword, asKeyword *scanner.Token, prefix *ast.SimpleIdentifier) {
	v.Pieces.WithMetadata(directive.Metadata().Slice(), func() {
		// Build a piece for the directive itself.
		directivePiece := v.Pieces.Build(func() {
			v.Pieces.Token(keyword, false, false, false)
			v.Pieces.Space()
			v.Pieces.Visit(directive.Uri(), false, false, NodeContextNone)
		}, nil, false)

		// Add all of the clauses and combinators.
		var clauses []Piece

		// Include any `if` clauses.
		for _, configuration := range directive.Configurations().Slice() {
			clauses = append(clauses, v.NodePiece(configuration, false, NodeContextNone))
		}

		// Include the `as` clause.
		if asKeyword != nil {
			clauses = append(clauses, v.Pieces.Build(func() {
				v.Pieces.Token(deferredKeyword, false, true, false)
				v.Pieces.Token(asKeyword, false, false, false)
				v.Pieces.Space()
				v.Pieces.Visit(prefix, false, false, NodeContextNone)
			}, nil, false))
		}

		// Include the `show` and `hide` clauses.
		for _, combinatorNode := range directive.Combinators().Slice() {
			var names []*ast.SimpleIdentifier
			switch c := combinatorNode.(type) {
			case *ast.HideCombinator:
				names = c.HiddenNames().Slice()
			case *ast.ShowCombinator:
				names = c.ShownNames().Slice()
			default:
				continue
			}

			operands := []Piece{v.TokenPiece(combinatorNode.Keyword(), false, false)}
			for _, name := range names {
				operands = append(operands, v.TokenPiece(name.Token(), true, false))
			}
			clauses = append(clauses, NewInfixPiece(operands, v.Style.Is3Dot7(), false, IndentExpression))
		}

		// If there are clauses, include them.
		if len(clauses) > 0 {
			v.Pieces.Add(NewClausePiece(directivePiece, clauses, false))
		} else {
			v.Pieces.Add(directivePiece)
		}

		v.Pieces.Token(directive.Semicolon(), false, false, false)
	}, false)
}

// WriteIndexExpression writes a Piece for an index expression.
func (v *AstNodeVisitor) WriteIndexExpression(index *ast.IndexExpression) {
	// The current formatter allows splitting between successive index
	// expressions, but it's very rarely used, so that isn't supported here.
	v.Pieces.Token(index.Question(), false, false, false)
	v.Pieces.Token(index.Period(), false, false, false)

	if v.Style.Is3Dot7() {
		v.Pieces.Token(index.LeftBracket(), false, false, false)
		v.Pieces.Visit(index.Index(), false, false, NodeContextNone)
		v.Pieces.Token(index.RightBracket(), false, false, false)
	} else {
		// Wrap the index expression in a GroupingPiece so that a split inside
		// the index doesn't cause the surrounding piece to have a certain shape.
		v.Pieces.Add(NewGroupingPiece(
			v.Pieces.Build(func() {
				v.Pieces.Token(index.LeftBracket(), false, false, false)
				v.Pieces.Visit(index.Index(), false, false, NodeContextNone)
				v.Pieces.Token(index.RightBracket(), false, false, false)
			}, nil, false),
		))
	}
}

// WriteInfix writes a single infix operation.
//
// If hanging is true then the operator goes at the end of the first line, like
// `+`. Otherwise, it goes at the beginning of the second, like `as`.
//
// The operator2 parameter may be passed if the "operator" is actually two
// separate tokens, as in `foo is! Bar`.
func (v *AstNodeVisitor) WriteInfix(left ast.Node, operator *scanner.Token, right ast.Node, hanging bool, operator2 *scanner.Token, indent Indent) {
	leftPiece := v.Pieces.Build(func() {
		v.Pieces.Visit(left, false, false, NodeContextNone)
		if hanging {
			v.Pieces.Space()
			v.Pieces.Token(operator, false, false, false)
			v.Pieces.Token(operator2, false, false, false)
		}
	}, nil, false)

	rightPiece := v.Pieces.Build(func() {
		if !hanging {
			v.Pieces.Token(operator, false, false, false)
			v.Pieces.Token(operator2, false, false, false)
			v.Pieces.Space()
		}

		v.Pieces.Visit(right, false, false, NodeContextNone)
	}, nil, false)

	v.Pieces.Add(NewInfixPiece([]Piece{leftPiece, rightPiece}, v.Style.Is3Dot7(), false, indent))
}

// WriteInfixChain writes a chained infix operation: a binary operator
// expression, or binary pattern.
//
// In a tree of binary AST nodes, all operators at the same precedence are
// treated as a single chain of operators that either all split or none do.
// Operands within those (which may themselves be chains of higher precedence
// binary operators) are then formatted independently.
//
// destructure takes a node and yields its operands and operator, or false if
// the node is not one of the binary node types being flattened (Dart's `e is
// T`).
//
// If precedence is given, then this only flattens binary nodes with that same
// precedence.
func (v *AstNodeVisitor) WriteInfixChain(node ast.Node, destructure func(node ast.Node) (BinaryOperation, bool), precedence *int, indent bool) {
	var operands []Piece

	var traverse func(e ast.Node)
	traverse = func(e ast.Node) {
		// If the node is one if our infix operators, then recurse into the
		// operands.
		if op, ok := destructure(e); ok {
			left, operator, right := op.Left, op.Operator, op.Right
			if precedence == nil || operator.Type.Precedence == *precedence {
				operands = append(operands, v.Pieces.Build(func() {
					traverse(left)
					v.Pieces.Space()
					v.Pieces.Token(operator, false, false, false)
				}, nil, false))

				traverse(right)
				return
			}
		}

		// Otherwise, just write the node itself.
		v.Pieces.Visit(e, false, false, NodeContextNone)
	}

	operands = append(operands, v.Pieces.Build(func() {
		traverse(node)
	}, nil, false))

	infixIndent := IndentNone
	if indent {
		infixIndent = IndentInfix
	}
	v.Pieces.Add(NewInfixPiece(operands, v.Style.Is3Dot7(), false, infixIndent))
}

// WriteList writes a ListPiece for the given bracket-delimited set of
// elements.
//
// If preserveNewlines is true, then any newlines or lack of newlines between
// pairs of elements in the input are preserved in the output. This is used for
// collection literals that contain line comments to preserve the author's
// deliberate structuring.
func (v *AstNodeVisitor) WriteList(elements []ast.Node, leftBracket, rightBracket *scanner.Token, style ListStyle, preserveNewlines, allowBlockArgument, blockShaped bool) {
	// If the list is completely empty, write the brackets directly inline so
	// that we create fewer pieces.
	if !CanSplit(elements, rightBracket) {
		v.Pieces.Token(leftBracket, false, false, false)
		v.Pieces.Token(rightBracket, false, false, false)
		return
	}

	builder := NewDelimitedListBuilder(v, style)

	builder.LeftBracket(leftBracket)

	if preserveNewlines && ContainsLineComments(elements, rightBracket) {
		v.preserveNewlinesInCollection(elements, builder)
	} else {
		builder.VisitAll(elements, allowBlockArgument)
	}

	builder.RightBracket(rightBracket, nil, nil)
	v.Pieces.Add(
		builder.Build(
			// If we are always writing a trailing comma (because it's a
			// single-element record), then the comma shouldn't force a split.
			style.Commas != CommasAlwaysTrailing &&
				v.Style.PreserveTrailingCommaBefore(rightBracket),
			blockShaped,
		),
	)
}

// preserveNewlinesInCollection writes elements into builder, preserving the
// original newlines (or lack thereof) between elements.
//
// This is used for formatting collection literals that contain at least one
// line comment between elements. In that case, we use the line comment as a
// signal to prefer the author's chosen newlines between elements.
func (v *AstNodeVisitor) preserveNewlinesInCollection(elements []ast.Node, builder *DelimitedListBuilder) {
	// Builder for all of the elements on a single line. We use a ListPiece for
	// this too because even though we prefer to keep all elements that are on
	// a single line in the input also on a single line in the output, we will
	// split them if they don't fit.
	lineStyle := NewListStyle(CommasNonTrailing, 1, false)
	lineBuilder := NewDelimitedListBuilder(v, lineStyle)
	atLineStart := true

	for i := 0; i < len(elements); i++ {
		element := elements[i]

		if !atLineStart &&
			v.Comments.HasNewlineBetween(
				elements[i-1].EndToken(),
				element.BeginToken(),
			) {
			// This element begins a new line. Add the elements on the previous
			// line to the list builder and start a new line.
			builder.AddInnerBuilder(lineBuilder, false)
			lineBuilder = NewDelimitedListBuilder(v, lineStyle)
			atLineStart = true
		}

		// Let the main list builder handle comments that occur between elements
		// that aren't on the same line.
		if atLineStart {
			builder.AddCommentsBefore(element.BeginToken())
		}

		lineBuilder.Visit(element)

		// There is an element on this line now.
		atLineStart = false
	}

	// Finish the last line if there is anything on it.
	if !atLineStart {
		builder.AddInnerBuilder(lineBuilder, false)
	}
}

// WritePatternVariable writes a VariablePiece for a named or wildcard variable
// pattern.
func (v *AstNodeVisitor) WritePatternVariable(keyword *scanner.Token, typ ast.TypeAnnotation, name *scanner.Token) {
	// If it's a wildcard with no declaration keyword or type, there is just a
	// name token.
	if keyword == nil && typ == nil {
		v.Pieces.Token(name, false, false, false)
		return
	}

	header := v.Pieces.Build(func() {
		v.Pieces.Modifier(keyword)
		v.Pieces.Visit(typ, false, false, NodeContextNone)
	}, nil, false)

	v.Pieces.Add(NewVariablePiece(
		header,
		[]Piece{v.TokenPiece(name, false, false)},
		typ != nil,
		v.Style.Is3Dot7(),
	))
}

// WritePostfix writes a Piece for an AST node followed by an unsplittable
// token.
func (v *AstNodeVisitor) WritePostfix(node ast.Node, operator *scanner.Token) {
	v.Pieces.Visit(node, false, false, NodeContextNone)
	v.Pieces.Token(operator, false, false, false)
}

// WritePrefix writes a Piece for an AST node preceded by an unsplittable
// token.
//
// If space is true and there is an operator, writes a space between the
// operator and operand.
func (v *AstNodeVisitor) WritePrefix(operator *scanner.Token, operand ast.Node, space bool) {
	if v.Style.Is3Dot7() {
		v.Pieces.Token(operator, false, space, false)
		v.Pieces.Visit(operand, false, false, NodeContextNone)
		return
	}

	// Wrap in grouping so that an infix split inside the prefix operator
	// doesn't get collapsed in the surrounding context, like:
	//
	//     // Wrong:
	//     var x =
	//         throw 'Some long string '
	//         'wrapped.';
	//
	//     // Right:
	//     var x =
	//         throw 'Some long string '
	//             'wrapped.';
	v.Pieces.Add(NewPrefixPiece(
		v.Pieces.Build(func() {
			v.Pieces.Token(operator, false, space, false)
			v.Pieces.Visit(operand, false, false, NodeContextNone)
		}, nil, false),
	))
}

// WriteRecordTypeField writes an AdjacentPiece for a given record type field.
func (v *AstNodeVisitor) WriteRecordTypeField(node ast.RecordTypeAnnotationField) {
	v.WriteParameter(node.Type(), node.Name(), node.Metadata().Slice(), nil, nil, nil, nil)
}

// WriteRecord writes a ListPiece for a record literal or pattern.
func (v *AstNodeVisitor) WriteRecord(leftParenthesis *scanner.Token, fields []ast.Node, rightParenthesis *scanner.Token, constKeyword *scanner.Token, preserveNewlines bool) {
	var style ListStyle
	switch {
	// Record types or patterns with a single named field don't add a trailing
	// comma unless it's split, like:
	//
	//     ({int n}) x;
	//
	// Or:
	//
	//     if (obj case (name: value)) {
	//       ;
	//     }
	case len(fields) == 1 && isNamedPatternField(fields[0]):
		style = NewListStyle(CommasTrailing, 1, false)
	case len(fields) == 1 && isRecordLiteralNamedField(fields[0]):
		style = NewListStyle(CommasTrailing, 1, false)

	// Record types or patterns with a single positional field always have a
	// trailing comma to disambiguate from parenthesized expressions or
	// patterns, like:
	//
	//     (int,) x;
	//
	// Or:
	//
	//     if (obj case (pattern,)) {
	//       ;
	//     }
	case len(fields) == 1:
		style = NewListStyle(CommasAlwaysTrailing, 1, false)

	// Record types or patterns with multiple fields have regular trailing
	// commas when split.
	default:
		style = NewListStyle(CommasTrailing, 1, false)
	}

	v.WriteCollection(
		leftParenthesis,
		fields,
		rightParenthesis,
		constKeyword,
		nil,
		style,
		false,
		preserveNewlines,
	)
}

func isNamedPatternField(n ast.Node) bool {
	f, ok := n.(*ast.PatternField)
	return ok && f.Name() != nil
}

func isRecordLiteralNamedField(n ast.Node) bool {
	_, ok := n.(*ast.RecordLiteralNamedField)
	return ok
}

// WriteTypeList writes a ListPiece for a type argument or type parameter list.
func (v *AstNodeVisitor) WriteTypeList(leftBracket *scanner.Token, elements []ast.Node, rightBracket *scanner.Token) {
	v.WriteList(
		elements,
		leftBracket,
		rightBracket,
		NewListStyle(CommasNonTrailing, 3, false),
		false,
		false,
		false,
	)
}

// WriteTypeTest writes an `as`, `is`, or `is!` expression.
func (v *AstNodeVisitor) WriteTypeTest(expression ast.Expression, keyword *scanner.Token, typ ast.TypeAnnotation, bang *scanner.Token) {
	if v.Style.BlockFormatTypeTest() {
		expressionPiece := v.NodePiece(expression, false, NodeContextNone)

		operatorPiece := v.Pieces.Build(func() {
			v.Pieces.Token(keyword, false, false, false)
			v.Pieces.Token(bang, false, false, false)
		}, nil, false)

		v.Pieces.Add(NewTypeTestPiece(
			expressionPiece,
			operatorPiece,
			v.NodePiece(typ, false, NodeContextNone),
			CanBlockSplitExpression(expression),
		))
	} else {
		// Don't use Indent.infix after 3.7 because it will flatten the
		// indentation if the expression occurs in an assignment.
		indent := IndentExpression
		if v.Style.Is3Dot7() {
			indent = IndentInfix
		}
		v.WriteInfix(expression, keyword, typ, false, bang, indent)
	}
}

// WriteFunctionBodyModifiers handles the `async`, `sync*`, or `async*`
// modifiers on a function body.
func (v *AstNodeVisitor) WriteFunctionBodyModifiers(body ast.FunctionBody) {
	// The `async` or `sync` keyword.
	v.Pieces.Token(body.Keyword(), false, false, true)
	v.Pieces.Token(body.Star(), false, false, true)

	// We treat these keywords as soft so that overly long test descriptions in
	// `test()` calls don't force the test call to split and make it easier for
	// the user to see they need to split the string.

	if body.Keyword() != nil {
		v.Pieces.Space()
	}
}

// WriteAssignment writes a Piece with "assignment-like" splitting.
//
// This is used for assignments and variable declarations to handle splitting
// after the `=`, but is also used in any context where an expression follows
// something that it "defines" or "initializes":
//
//   - Assignment
//   - Variable declaration
//   - Constructor initializer
//   - Expression (`=>`) function body
//   - Named argument or named record field (`:`)
//   - Map entry (`:`)
func (v *AstNodeVisitor) WriteAssignment(leftHandSide ast.Node, operator *scanner.Token, rightHandSide ast.Node, includeComma bool, leftHandSideContext, rightHandSideContext NodeContext) {
	if v.Style.Is3Dot7() {
		v.writeAssignment3Dot7(
			leftHandSide,
			operator,
			rightHandSide,
			includeComma,
			leftHandSideContext,
		)
		return
	}

	leftPiece := v.Pieces.Build(func() {
		v.Pieces.Visit(leftHandSide, false, false, leftHandSideContext)
		if operator.Type != scanner.TokenTypeColon {
			v.Pieces.Space()
		}
		v.Pieces.Token(operator, false, false, false)
	}, nil, false)

	rightPiece := v.NodePiece(rightHandSide, includeComma, rightHandSideContext)

	v.Pieces.Add(NewAssignPiece(leftPiece, rightPiece, true))
}

// WriteTokenAssignment writes an assignment-like construct with a token on the
// left-hand side.
//
// This is used instead of WriteAssignment when the left-hand side is a Token
// (like the name of a named argument or record field) rather than a full
// AstNode.
func (v *AstNodeVisitor) WriteTokenAssignment(leftHandSide, operator *scanner.Token, rightHandSide ast.Node, includeComma bool, rightHandSideContext NodeContext) {
	if v.Style.Is3Dot7() {
		canBlockSplitRight := pfCanBlockSplit(rightHandSide)

		operatorPiece := v.Pieces.Build(func() {
			if operator.Type != scanner.TokenTypeColon {
				v.Pieces.Space()
			}
			v.Pieces.Token(operator, false, false, false)
		}, nil, false)

		rightPiece := v.NodePiece(rightHandSide, includeComma, NodeContextAssignment)

		v.Pieces.Add(NewAssignPiece3Dot7(
			operatorPiece,
			rightPiece,
			v.TokenPiece(leftHandSide, false, false),
			false,
			canBlockSplitRight,
			false,
		))
		return
	}

	leftPiece := v.Pieces.Build(func() {
		v.Pieces.Token(leftHandSide, false, false, false)
		if operator.Type != scanner.TokenTypeColon {
			v.Pieces.Space()
		}
		v.Pieces.Token(operator, false, false, false)
	}, nil, false)

	rightPiece := v.NodePiece(rightHandSide, includeComma, rightHandSideContext)

	v.Pieces.Add(NewAssignPiece(leftPiece, rightPiece, true))
}

// writeForIn writes the `<variable> in <expression>` part of an identifier or
// pattern for-in loop.
func (v *AstNodeVisitor) writeForIn(leftHandSide ast.Node, inKeyword *scanner.Token, sequence ast.Expression) {
	// Hoist any leading comments so they don't force the for-in clauses to
	// split.
	v.Pieces.HoistLeadingComments(FirstNonCommentToken(leftHandSide), func() Piece {
		leftPiece := v.NodePiece(leftHandSide, false, NodeContextForLoopVariable)
		sequencePiece := v.createForInSequence(inKeyword, sequence)
		return NewForInPiece(
			leftPiece,
			sequencePiece,
			CanBlockSplitExpression(sequence),
			v.Style.Is3Dot7(),
		)
	})
}

// writeDeclaredForIn writes the `<variable> in <expression>` part of a for-in
// loop when the part before `in` is a variable declaration.
//
// A for-in loop with a variable declaration can have metadata before it, which
// requires some special handling so that we don't push the metadata and any
// comments after it into the left child piece of ForInPiece.
func (v *AstNodeVisitor) writeDeclaredForIn(identifier *ast.DeclaredIdentifier, inKeyword *scanner.Token, sequence ast.Expression) {
	// Hoist any leading comments so they don't force the for-in clauses to
	// split.
	v.Pieces.HoistLeadingComments(identifier.BeginToken(), func() Piece {
		// Use a nested piece so that the metadata precedes the keyword and not
		// the `(`.
		return v.Pieces.Build(func() {
			leftPiece := v.Pieces.Build(func() {
				v.WriteParameter(
					identifier.Type(),
					identifier.Name(),
					nil,
					[]*scanner.Token{identifier.Keyword()},
					nil,
					nil,
					nil,
				)
			}, nil, false)

			sequencePiece := v.createForInSequence(inKeyword, sequence)

			v.Pieces.Add(NewForInPiece(
				leftPiece,
				sequencePiece,
				CanBlockSplitExpression(sequence),
				v.Style.Is3Dot7(),
			))
		}, identifier.Metadata().Slice(), true)
	})
}

// createForInSequence creates a piece for the `in <sequence>` part of a for-in
// loop.
func (v *AstNodeVisitor) createForInSequence(inKeyword *scanner.Token, sequence ast.Expression) Piece {
	return v.Pieces.Build(func() {
		// Put the `in` at the beginning of the sequence.
		v.Pieces.Token(inKeyword, false, false, false)
		v.Pieces.Space()
		v.Pieces.Visit(sequence, false, false, NodeContextNone)
	}, nil, false)
}

func (v *AstNodeVisitor) writeAssignment3Dot7(leftHandSide ast.Node, operator *scanner.Token, rightHandSide ast.Node, includeComma bool, leftHandSideContext NodeContext) {
	// If an operand can have block formatting, then a newline in it doesn't
	// force the operator to split, as in:
	//
	//    var [
	//      element,
	//    ] = list;
	//
	// Or:
	//
	//    var list = [
	//      element,
	//    ];
	var canBlockSplitLeft bool
	switch leftHandSide.(type) {
	// Treat method chains and cascades on the LHS as if they were blocks.
	// They don't really fit the "block" term, but it looks much better to
	// force a method chain to split on the left than to try to avoid
	// splitting it and split at the assignment instead:
	//
	//    // Worse:
	//    target.method(
	//          argument,
	//        ).setter =
	//        value;
	//
	//    // Better:
	//    target.method(argument)
	//        .setter = value;
	//
	case *ast.MethodInvocation, *ast.PropertyAccess, *ast.PrefixedIdentifier:
		canBlockSplitLeft = true

	// Otherwise, it must be an actual block construct.
	default:
		canBlockSplitLeft = pfCanBlockSplit(leftHandSide)
	}

	canBlockSplitRight := pfCanBlockSplit(rightHandSide)

	leftPiece := v.NodePiece(leftHandSide, false, leftHandSideContext)

	operatorPiece := v.Pieces.Build(func() {
		if operator.Type != scanner.TokenTypeColon {
			v.Pieces.Space()
		}
		v.Pieces.Token(operator, false, false, false)
	}, nil, false)

	rightPiece := v.NodePiece(rightHandSide, includeComma, NodeContextAssignment)

	v.Pieces.Add(NewAssignPiece3Dot7(
		operatorPiece,
		rightPiece,
		leftPiece,
		canBlockSplitLeft,
		canBlockSplitRight,
		false,
	))
}

// WriteParameter writes a piece for a parameter-like constructor: Either a
// simple formal parameter or a record type field, which is syntactically
// similar to a parameter.
//
// If the parameter has a default value, then defaultValue contains the `:` or
// `=` separator and the constant value expression.
func (v *AstNodeVisitor) WriteParameter(typ ast.TypeAnnotation, name *scanner.Token, metadata []*ast.Annotation, modifiers []*scanner.Token, fieldKeyword, period *scanner.Token, defaultValue *DefaultValue) {
	// Begin a piece to attach metadata to the parameter.
	v.Pieces.WithMetadata(metadata, func() {
		var typePiece Piece
		if typ != nil {
			typePiece = v.Pieces.Build(func() {
				for _, keyword := range modifiers {
					v.Pieces.Modifier(keyword)
				}

				v.Pieces.Visit(typ, false, false, NodeContextNone)
			}, nil, false)
		}

		var namePiece Piece
		if name != nil {
			namePiece = v.Pieces.Build(func() {
				// If there is a type annotation, the modifiers will be before the
				// type. Otherwise, they go before the name.
				if typ == nil {
					for _, keyword := range modifiers {
						v.Pieces.Modifier(keyword)
					}
				}

				v.Pieces.Token(fieldKeyword, false, false, false)
				v.Pieces.Token(period, false, false, false)
				v.Pieces.Token(name, false, false, false)
			}, nil, false)
		}

		var parameterPiece Piece
		if typePiece != nil && namePiece != nil {
			// We have both a type and name, allow splitting between them.
			parameterPiece = NewVariablePiece(
				typePiece,
				[]Piece{namePiece},
				true,
				v.Style.Is3Dot7(),
			)
		} else if typePiece != nil {
			// Will have at least a type or name.
			parameterPiece = typePiece
		} else {
			parameterPiece = namePiece
		}

		// If there's a default value, include it. We do that inside here so that
		// any metadata surrounds the entire assignment instead of being part of
		// the assignment's left-hand side where a split in the metadata would
		// force a split at the default value separator.
		v.WriteDefaultValue(parameterPiece, defaultValue)
	}, true)
}

// NodePiece visits node and creates a piece from it.
//
// If commaAfter is true, looks for a comma token after node and writes it to
// the piece as well.
func (v *AstNodeVisitor) NodePiece(node ast.Node, commaAfter bool, context NodeContext) Piece {
	result := v.Pieces.Build(func() {
		v.VisitNode(node, context)
	}, nil, false)

	if commaAfter {
		nextToken := node.EndToken().Next
		if nextToken.Lexeme() == "," {
			comma := v.TokenPiece(nextToken, false, false)
			result = NewAdjacentPiece([]Piece{result, comma})
		}
	}

	return result
}

// OptionalNodePiece visits node and creates a piece from it if not nil.
//
// Otherwise returns nil.
func (v *AstNodeVisitor) OptionalNodePiece(node ast.Node) Piece {
	node = pfNode(node)
	if node == nil {
		return nil
	}
	return v.NodePiece(node, false, NodeContextNone)
}

// TokenPiece creates a piece for only token.
//
// If commaAfter is true, will look for and write a comma following the token
// if there is one.
//
// If soft is true, then the token is considered to be "soft" code. See
// FormattingStyle.UseSoftOverflow for more details.
func (v *AstNodeVisitor) TokenPiece(token *scanner.Token, commaAfter, soft bool) Piece {
	return v.Pieces.TokenPiece(token, nil, commaAfter, soft)
}

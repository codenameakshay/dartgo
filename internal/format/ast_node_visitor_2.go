// Port of front_end/ast_node_visitor.dart (second half).
package format

import (
	"strings"

	"github.com/codenameakshay/dartgo/internal/ast"
	"github.com/codenameakshay/dartgo/internal/scanner"
)

func (v *AstNodeVisitor) VisitListLiteral(node *ast.ListLiteral) {
	v.WriteCollection(
		node.LeftBracket(),
		AstNodes(node.Elements()),
		node.RightBracket(),
		node.ConstKeyword(),
		node.TypeArguments(),
		pfDefaultListStyle(),
		true,
		true,
	)
}

func (v *AstNodeVisitor) VisitListPattern(node *ast.ListPattern) {
	v.WriteCollection(
		node.LeftBracket(),
		AstNodes(node.Elements()),
		node.RightBracket(),
		nil,
		node.TypeArguments(),
		pfDefaultListStyle(),
		false,
		false,
	)
}

func (v *AstNodeVisitor) VisitLogicalAndPattern(node *ast.LogicalAndPattern) {
	indent := true
	if v.Style.Is3Dot7() {
		// If a logical and pattern occurs inside a map pattern entry, we want to
		// format the operands in parallel, like:
		//
		//     var {
		//       key:
		//         operand1 &&
		//         operand2,
		//     } = value;
		indent = v.parentContext != NodeContextAssignment
	}

	precedence := node.Operator().Type.Precedence
	v.WriteInfixChain(node, func(e ast.Node) (BinaryOperation, bool) {
		expression, ok := e.(*ast.LogicalAndPattern)
		if !ok {
			return BinaryOperation{}, false
		}
		return BinaryOperation{expression.LeftOperand(), expression.Operator(), expression.RightOperand()}, true
	}, &precedence, indent)
}

func (v *AstNodeVisitor) VisitLogicalOrPattern(node *ast.LogicalOrPattern) {
	// If a logical or pattern is the outermost pattern in a switch expression
	// case, we flatten the operands like parallel cases:
	//
	//     e = switch (obj) {
	//       operand1 ||
	//       operand2 => value,
	//     };
	indent := v.parentContext != NodeContextSwitchExpressionCase

	if v.Style.Is3Dot7() {
		// If a logical or pattern occurs inside a map pattern entry, we want to
		// format the operands in parallel, like:
		//
		//     var {
		//       key:
		//         operand1 ||
		//         operand2,
		//     } = value;
		if v.parentContext == NodeContextAssignment {
			indent = false
		}
	}

	precedence := node.Operator().Type.Precedence
	v.WriteInfixChain(node, func(e ast.Node) (BinaryOperation, bool) {
		expression, ok := e.(*ast.LogicalOrPattern)
		if !ok {
			return BinaryOperation{}, false
		}
		return BinaryOperation{expression.LeftOperand(), expression.Operator(), expression.RightOperand()}, true
	}, &precedence, indent)
}

func (v *AstNodeVisitor) VisitMapLiteralEntry(node *ast.MapLiteralEntry) {
	if v.Style.Is3Dot7() {
		v.WriteAssignment(node.Key(), node.Separator(), node.Value(), false, NodeContextNone, NodeContextNone)
	} else {
		leftPiece := v.Pieces.Build(func() {
			v.Pieces.Token(node.KeyQuestion(), false, false, false)
			v.Pieces.Visit(pfNode(node.Key()), false, false, NodeContextNone)
			v.Pieces.Token(node.Separator(), false, false, false)
		}, nil, false)

		rightPiece := v.Pieces.Build(func() {
			v.Pieces.Token(node.ValueQuestion(), false, false, false)
			v.Pieces.Visit(pfNode(node.Value()), false, false, NodeContextNone)
		}, nil, false)

		v.Pieces.Add(NewAssignPiece(leftPiece, rightPiece, false))
	}
}

func (v *AstNodeVisitor) VisitMapPattern(node *ast.MapPattern) {
	v.WriteCollection(
		node.LeftBracket(),
		AstNodes(node.Elements()),
		node.RightBracket(),
		nil,
		node.TypeArguments(),
		pfDefaultListStyle(),
		false,
		false,
	)
}

func (v *AstNodeVisitor) VisitMapPatternEntry(node *ast.MapPatternEntry) {
	v.WriteAssignment(node.Key(), node.Separator(), node.Value(), false, NodeContextNone, NodeContextNone)
}

func (v *AstNodeVisitor) VisitMethodDeclaration(node *ast.MethodDeclaration) {
	propertyKeyword := node.OperatorKeyword()
	if propertyKeyword == nil {
		propertyKeyword = node.PropertyKeyword()
	}
	v.WriteFunction(
		node.Metadata().Slice(),
		[]*scanner.Token{node.ExternalKeyword(), node.ModifierKeyword()},
		node.ReturnType(),
		nil,
		propertyKeyword,
		node.Name(),
		node.TypeParameters(),
		node.Parameters(),
		node.Body(),
	)
}

func (v *AstNodeVisitor) VisitMethodInvocation(node *ast.MethodInvocation) {
	// If there's no target, this is a "bare" function call like "foo(1, 2)", or a
	// section in a cascade.
	//
	// If it looks like a constructor or static call, we want to keep the target
	// and method together instead of including the method in the subsequent
	// method chain.
	if node.Target() == nil || LooksLikeStaticCall(node) {
		v.Pieces.Visit(pfNode(node.Target()), false, false, NodeContextNone)
		v.Pieces.Token(node.Operator(), false, false, false)
		v.Pieces.Visit(pfNode(node.MethodName()), false, false, NodeContextNone)
		v.Pieces.Visit(pfNode(node.TypeArguments()), false, false, NodeContextNone)
		v.Pieces.Visit(pfNode(node.ArgumentList()), false, false, NodeContextNone)
		return
	}

	v.WriteChain(node)
}

func (v *AstNodeVisitor) VisitMixinDeclaration(node *ast.MixinDeclaration) {
	builder := NewTypeBuilder(
		v,
		node.Metadata(),
		[]*scanner.Token{node.BaseKeyword(), node.MixinKeyword()},
		node.Name(),
		node.TypeParameters(),
		nil,
		nil,
		nil,
		node.ImplementsClause(),
		node.OnClause(),
		nil,
		nil,
	)
	builder.BuildClassBody(node.Body())
}

func (v *AstNodeVisitor) VisitMixinOnClause(node *ast.MixinOnClause) {
	panic("UnsupportedError: This node is handled by PieceFactory.createType().")
}

func (v *AstNodeVisitor) VisitNamedArgument(node *ast.NamedArgument) {
	v.WriteTokenAssignment(
		node.Name(),
		node.Colon(),
		node.ArgumentExpression(),
		false,
		NodeContextNamedExpression,
	)
}

func (v *AstNodeVisitor) VisitNamedType(node *ast.NamedType) {
	if importPrefix := node.ImportPrefix(); importPrefix != nil {
		v.Pieces.Token(importPrefix.Name(), false, false, false)
		v.Pieces.Token(importPrefix.Period(), false, false, false)
	}
	v.Pieces.Token(node.Name(), false, false, false)
	v.Pieces.Visit(pfNode(node.TypeArguments()), false, false, NodeContextNone)
	v.Pieces.Token(node.Question(), false, false, false)
}

func (v *AstNodeVisitor) VisitNativeClause(node *ast.NativeClause) {
	v.Pieces.Token(node.NativeKeyword(), false, false, false)
	v.Pieces.Visit(pfNode(node.Name()), true, false, NodeContextNone)
}

func (v *AstNodeVisitor) VisitNativeFunctionBody(node *ast.NativeFunctionBody) {
	v.Pieces.Space()
	v.Pieces.Token(node.NativeKeyword(), false, false, false)
	v.Pieces.Visit(pfNode(node.StringLiteral()), true, false, NodeContextNone)
	v.Pieces.Token(node.Semicolon(), false, false, false)
}

func (v *AstNodeVisitor) VisitNullAssertPattern(node *ast.NullAssertPattern) {
	v.WritePostfix(node.Pattern(), node.Operator())
}

func (v *AstNodeVisitor) VisitNullAwareElement(node *ast.NullAwareElement) {
	v.WritePrefix(node.Question(), node.Value(), false)
}

func (v *AstNodeVisitor) VisitNullCheckPattern(node *ast.NullCheckPattern) {
	v.WritePostfix(node.Pattern(), node.Operator())
}

func (v *AstNodeVisitor) VisitNullLiteral(node *ast.NullLiteral) {
	v.Pieces.Token(node.Literal(), false, false, false)
}

func (v *AstNodeVisitor) VisitObjectPattern(node *ast.ObjectPattern) {
	// If the object pattern is completely empty, write it inline so that we
	// create fewer pieces.
	if !CanSplit(AstNodes(node.Fields()), node.RightParenthesis()) {
		v.Pieces.Visit(pfNode(node.Type()), false, false, NodeContextNone)
		v.Pieces.Token(node.LeftParenthesis(), false, false, false)
		v.Pieces.Token(node.RightParenthesis(), false, false, false)
		return
	}

	builder := NewDelimitedListBuilder(v, pfDefaultListStyle())

	builder.AddLeftBracket(
		v.Pieces.Build(func() {
			v.Pieces.Visit(pfNode(node.Type()), false, false, NodeContextNone)
			v.Pieces.Token(node.LeftParenthesis(), false, false, false)
		}, nil, false),
	)

	for _, field := range node.Fields().Slice() {
		builder.Visit(field)
	}
	builder.RightBracket(node.RightParenthesis(), nil, nil)
	v.Pieces.Add(
		builder.Build(v.Style.PreserveTrailingCommaBefore(node.RightParenthesis()), true),
	)
}

func (v *AstNodeVisitor) VisitParenthesizedExpression(node *ast.ParenthesizedExpression) {
	v.WriteParenthesized(
		node.LeftParenthesis(),
		node.Expression(),
		node.RightParenthesis(),
	)
}

func (v *AstNodeVisitor) VisitParenthesizedPattern(node *ast.ParenthesizedPattern) {
	v.WriteParenthesized(
		node.LeftParenthesis(),
		node.Pattern(),
		node.RightParenthesis(),
	)
}

func (v *AstNodeVisitor) VisitPartDirective(node *ast.PartDirective) {
	v.Pieces.WithMetadata(node.Metadata().Slice(), func() {
		v.Pieces.Token(node.PartKeyword(), false, false, false)
		v.Pieces.Space()
		v.Pieces.Visit(pfNode(node.Uri()), false, false, NodeContextNone)
		v.Pieces.Token(node.Semicolon(), false, false, false)
	}, false)
}

func (v *AstNodeVisitor) VisitPartOfDirective(node *ast.PartOfDirective) {
	v.Pieces.WithMetadata(node.Metadata().Slice(), func() {
		v.Pieces.Token(node.PartKeyword(), false, false, false)
		v.Pieces.Space()
		v.Pieces.Token(node.OfKeyword(), false, false, false)
		v.Pieces.Space()

		// Part-of may have either a name or a URI. Only one of these will be
		// non-null. We visit both since visit() ignores null.
		v.Pieces.Visit(pfNode(node.LibraryName()), false, false, NodeContextNone)
		v.Pieces.Visit(pfNode(node.Uri()), false, false, NodeContextNone)
		v.Pieces.Token(node.Semicolon(), false, false, false)
	}, false)
}

func (v *AstNodeVisitor) VisitPatternAssignment(node *ast.PatternAssignment) {
	v.WriteAssignment(node.Pattern(), node.Equals(), node.Expression(), false, NodeContextNone, NodeContextNone)
}

func (v *AstNodeVisitor) VisitPatternField(node *ast.PatternField) {
	v.Pieces.Visit(pfNode(node.Name()), false, false, NodeContextNone)
	v.Pieces.Visit(pfNode(node.Pattern()), false, false, NodeContextNone)
}

func (v *AstNodeVisitor) VisitPatternFieldName(node *ast.PatternFieldName) {
	v.Pieces.Token(node.Name(), false, false, false)
	v.Pieces.Token(node.Colon(), false, false, false)
	if node.Name() != nil {
		v.Pieces.Space()
	}
}

func (v *AstNodeVisitor) VisitPatternVariableDeclaration(node *ast.PatternVariableDeclaration) {
	v.Pieces.WithMetadata(
		node.Metadata().Slice(),
		func() {
			v.Pieces.Token(node.Keyword(), false, false, false)
			v.Pieces.Space()
			v.WriteAssignment(node.Pattern(), node.Equals(), node.Expression(), false, NodeContextNone, NodeContextNone)
		},
		// If the variable is part of a for loop, it looks weird to force the
		// metadata to split since it's in a sort of expression-ish location:
		//
		//     for (@meta var (x, y) in pairs) ...
		v.parentContext == NodeContextForLoopVariable,
	)
}

func (v *AstNodeVisitor) VisitPatternVariableDeclarationStatement(node *ast.PatternVariableDeclarationStatement) {
	v.Pieces.Visit(pfNode(node.Declaration()), false, false, NodeContextNone)
	v.Pieces.Token(node.Semicolon(), false, false, false)
}

func (v *AstNodeVisitor) VisitPostfixExpression(node *ast.PostfixExpression) {
	v.WritePostfix(node.Operand(), node.Operator())
}

func (v *AstNodeVisitor) VisitPrefixedIdentifier(node *ast.PrefixedIdentifier) {
	v.WriteChain(node)
}

func (v *AstNodeVisitor) VisitPrefixExpression(node *ast.PrefixExpression) {
	// Edge case: If we have two adjacent `-` or `--` operators, insert a space
	// between them so that we don't inadvertently collapse `- -` into `--`.
	space := false
	if lexeme := node.Operator().Lexeme(); lexeme == "-" || lexeme == "--" {
		if operand, ok := node.Operand().(*ast.PrefixExpression); ok {
			if lexeme := operand.Operator().Lexeme(); lexeme == "-" || lexeme == "--" {
				space = true
			}
		}
	}

	v.WritePrefix(node.Operator(), node.Operand(), space)
}

func (v *AstNodeVisitor) VisitPrimaryConstructorBody(node *ast.PrimaryConstructorBody) {
	v.Pieces.WithMetadata(node.Metadata().Slice(), func() {
		header := v.Pieces.Build(func() {
			v.Pieces.Token(node.ThisKeyword(), false, false, false)
		}, nil, false)

		var colon Piece
		var initializers Piece
		if !node.Initializers().IsEmpty() {
			colon = v.TokenPiece(node.Colon(), false, false)
			initializers = v.CreateCommaSeparated(AstNodes(node.Initializers()))
		}

		body := v.NodePiece(node.Body(), false, NodeContextNone)

		v.Pieces.Add(NewConstructorPieceThisBlock(header, body, colon, initializers))
	}, false)
}

func (v *AstNodeVisitor) VisitPrimaryConstructorName(node *ast.PrimaryConstructorName) {
	v.Pieces.Token(node.Period(), false, false, false)
	v.Pieces.Token(node.Name(), false, false, false)
}

func (v *AstNodeVisitor) VisitPropertyAccess(node *ast.PropertyAccess) {
	// If there's no target, this is a section in a cascade.
	if node.Target() == nil {
		v.Pieces.Token(node.Operator(), false, false, false)
		v.Pieces.Visit(pfNode(node.PropertyName()), false, false, NodeContextNone)
		return
	}

	v.WriteChain(node)
}

func (v *AstNodeVisitor) VisitRedirectingConstructorInvocation(node *ast.RedirectingConstructorInvocation) {
	v.Pieces.Token(node.ThisKeyword(), false, false, false)
	v.Pieces.Token(node.Period(), false, false, false)
	v.Pieces.Visit(pfNode(node.ConstructorName()), false, false, NodeContextNone)
	v.Pieces.Visit(pfNode(node.ArgumentList()), false, false, NodeContextNone)
}

func (v *AstNodeVisitor) VisitRecordLiteral(node *ast.RecordLiteral) {
	v.WriteRecord(
		node.LeftParenthesis(),
		AstNodes(node.Fields()),
		node.RightParenthesis(),
		node.ConstKeyword(),
		true,
	)
}

func (v *AstNodeVisitor) VisitRecordLiteralNamedField(node *ast.RecordLiteralNamedField) {
	v.WriteTokenAssignment(
		node.Name(),
		node.Colon(),
		node.FieldExpression(),
		false,
		NodeContextNamedExpression,
	)
}

func (v *AstNodeVisitor) VisitRecordPattern(node *ast.RecordPattern) {
	v.WriteRecord(node.LeftParenthesis(), AstNodes(node.Fields()), node.RightParenthesis(), nil, false)
}

func (v *AstNodeVisitor) VisitRecordTypeAnnotation(node *ast.RecordTypeAnnotation) {
	namedFields := node.NamedFields()
	positionalFields := node.PositionalFields().Slice()

	// Single positional record types always have a trailing comma and are not
	// forced to split.
	isSinglePositional := len(positionalFields) == 1 && namedFields == nil

	var listStyle ListStyle
	if isSinglePositional {
		listStyle = NewListStyle(CommasAlwaysTrailing, 1, false)
	} else {
		listStyle = NewListStyle(CommasTrailing, 1, false)
	}
	builder := NewDelimitedListBuilder(v, listStyle)

	// If all parameters are optional, put the `{` right after `(`.
	builder.AddLeftBracket(
		v.Pieces.Build(func() {
			v.Pieces.Token(node.LeftParenthesis(), false, false, false)
			if len(positionalFields) == 0 && namedFields != nil {
				v.Pieces.Token(namedFields.LeftBracket(), false, false, false)
			}
		}, nil, false),
	)

	for _, positionalField := range positionalFields {
		builder.Visit(positionalField)
	}

	var rightDelimiter *scanner.Token
	if namedFields != nil {
		// If we have both positional fields and named fields, then we need to add
		// the left bracket delimiter before the first named field.
		if len(positionalFields) != 0 {
			builder.LeftDelimiter(namedFields.LeftBracket())
		}
		for _, namedField := range namedFields.Fields().Slice() {
			builder.Visit(namedField)
		}
		rightDelimiter = namedFields.RightBracket()
	}

	builder.RightBracket(node.RightParenthesis(), rightDelimiter, nil)
	rightBracket := rightDelimiter
	if rightBracket == nil {
		rightBracket = node.RightParenthesis()
	}
	v.Pieces.Add(
		builder.Build(
			!isSinglePositional && v.Style.PreserveTrailingCommaBefore(rightBracket),
			true,
		),
	)
	v.Pieces.Token(node.Question(), false, false, false)
}

func (v *AstNodeVisitor) VisitRecordTypeAnnotationNamedField(node *ast.RecordTypeAnnotationNamedField) {
	v.WriteRecordTypeField(node)
}

func (v *AstNodeVisitor) VisitRecordTypeAnnotationPositionalField(node *ast.RecordTypeAnnotationPositionalField) {
	v.WriteRecordTypeField(node)
}

func (v *AstNodeVisitor) VisitRelationalPattern(node *ast.RelationalPattern) {
	v.Pieces.Token(node.Operator(), false, false, false)
	v.Pieces.Space()
	v.Pieces.Visit(pfNode(node.Operand()), false, false, NodeContextNone)
}

func (v *AstNodeVisitor) VisitRethrowExpression(node *ast.RethrowExpression) {
	v.Pieces.Token(node.RethrowKeyword(), false, false, false)
}

func (v *AstNodeVisitor) VisitRestPatternElement(node *ast.RestPatternElement) {
	v.WritePrefix(node.Operator(), node.Pattern(), false)
}

func (v *AstNodeVisitor) VisitReturnStatement(node *ast.ReturnStatement) {
	v.Pieces.Token(node.ReturnKeyword(), false, false, false)
	v.Pieces.Visit(pfNode(node.Expression()), true, false, NodeContextNone)
	v.Pieces.Token(node.Semicolon(), false, false, false)
}

func (v *AstNodeVisitor) VisitScriptTag(node *ast.ScriptTag) {
	v.Pieces.Token(node.ScriptTag(), false, false, false)
}

func (v *AstNodeVisitor) VisitSetOrMapLiteral(node *ast.SetOrMapLiteral) {
	v.WriteCollection(
		node.LeftBracket(),
		AstNodes(node.Elements()),
		node.RightBracket(),
		node.ConstKeyword(),
		node.TypeArguments(),
		pfDefaultListStyle(),
		true,
		true,
	)
}

func (v *AstNodeVisitor) VisitShowCombinator(node *ast.ShowCombinator) {
	panic("UnsupportedError: Combinators are handled by createImport().")
}

func (v *AstNodeVisitor) VisitRegularFormalParameter(node *ast.RegularFormalParameter) {
	if functionTypedSuffix := node.FunctionTypedSuffix(); functionTypedSuffix != nil {
		v.WriteFunctionType(
			node.Type(),
			node.Name(),
			functionTypedSuffix.TypeParameters(),
			functionTypedSuffix.FormalParameters(),
			functionTypedSuffix.Question(),
			node,
			nil,
			nil,
		)
	} else {
		v.WriteFormalParameter(
			node,
			node.Type(),
			node.Name(),
			node.ConstFinalOrVarKeyword(),
			nil,
			nil,
		)
	}
}

func (v *AstNodeVisitor) VisitSimpleIdentifier(node *ast.SimpleIdentifier) {
	v.Pieces.Token(node.Token(), false, false, false)
}

func (v *AstNodeVisitor) VisitSimpleStringLiteral(node *ast.SimpleStringLiteral) {
	if node.IsMultiline() {
		v.Pieces.MultilineToken(node.Literal(), true)
	} else {
		v.Pieces.Token(node.Literal(), false, false, true)
	}
}

func (v *AstNodeVisitor) VisitSpreadElement(node *ast.SpreadElement) {
	v.WritePrefix(node.SpreadOperator(), node.Expression(), false)
}

func (v *AstNodeVisitor) VisitStringInterpolation(node *ast.StringInterpolation) {
	for _, element := range node.Elements().Slice() {
		context := NodeContextNone
		if node.IsMultiline() {
			context = NodeContextMultilineStringInterpolation
		}
		v.Pieces.Visit(pfNode(element), false, false, context)
	}
}

func (v *AstNodeVisitor) VisitSuperConstructorInvocation(node *ast.SuperConstructorInvocation) {
	v.Pieces.Token(node.SuperKeyword(), false, false, false)
	v.Pieces.Token(node.Period(), false, false, false)
	v.Pieces.Visit(pfNode(node.ConstructorName()), false, false, NodeContextNone)
	v.Pieces.Visit(pfNode(node.ArgumentList()), false, false, NodeContextNone)
}

func (v *AstNodeVisitor) VisitSuperExpression(node *ast.SuperExpression) {
	v.Pieces.Token(node.SuperKeyword(), false, false, false)
}

func (v *AstNodeVisitor) VisitSuperFormalParameter(node *ast.SuperFormalParameter) {
	if functionTypedSuffix := node.FunctionTypedSuffix(); functionTypedSuffix != nil {
		// A function-typed super parameter like:
		//
		//     C(super.fn(parameter));
		v.WriteFunctionType(
			node.Type(),
			node.Name(),
			functionTypedSuffix.TypeParameters(),
			functionTypedSuffix.FormalParameters(),
			functionTypedSuffix.Question(),
			node,
			node.SuperKeyword(),
			node.Period(),
		)
	} else {
		v.WriteFormalParameter(
			node,
			node.Type(),
			node.Name(),
			node.ConstFinalOrVarKeyword(),
			node.SuperKeyword(),
			node.Period(),
		)
	}
}

func (v *AstNodeVisitor) VisitSwitchExpression(node *ast.SwitchExpression) {
	list := NewDelimitedListBuilder(v, NewListStyle(CommasTrailing, 1, true))

	list.AddLeftBracket(
		v.Pieces.Build(func() {
			v.WriteControlFlowStart(
				node.SwitchKeyword(),
				node.LeftParenthesis(),
				node.Expression(),
				node.RightParenthesis(),
			)
			v.Pieces.Space()
			v.Pieces.Token(node.LeftBracket(), false, false, false)
		}, nil, false),
	)

	for _, member := range node.Cases().Slice() {
		list.Visit(member)
	}

	list.RightBracket(node.RightBracket(), nil, nil)
	v.Pieces.Add(list.Build(!node.Cases().IsEmpty(), true))
}

func (v *AstNodeVisitor) VisitSwitchExpressionCase(node *ast.SwitchExpressionCase) {
	patternPiece := v.NodePiece(
		node.GuardedPattern().Pattern(),
		false,
		NodeContextSwitchExpressionCase,
	)

	guardPiece := v.OptionalNodePiece(node.GuardedPattern().WhenClause())
	arrowPiece := v.TokenPiece(node.Arrow(), false, false)
	bodyPiece := v.NodePiece(node.Expression(), false, NodeContextNone)

	_, patternIsLogicalOr := node.GuardedPattern().Pattern().(*ast.LogicalOrPattern)
	v.Pieces.Add(
		NewCaseExpressionPiece(
			patternPiece,
			guardPiece,
			arrowPiece,
			bodyPiece,
			CanBlockSplitDartPattern(node.GuardedPattern().Pattern()),
			patternIsLogicalOr,
			!v.Style.Is3Dot7() || CanBlockSplitExpression(node.Expression()),
		),
	)
}

func (v *AstNodeVisitor) VisitSwitchStatement(node *ast.SwitchStatement) {
	v.WriteControlFlowStart(
		node.SwitchKeyword(),
		node.LeftParenthesis(),
		node.Expression(),
		node.RightParenthesis(),
	)
	v.Pieces.Space()

	sequence := NewSequenceBuilder(v)
	sequence.LeftBracket(node.LeftBracket(), false)

	for _, member := range node.Members().Slice() {
		for _, label := range member.Labels().Slice() {
			sequence.Visit(label, IndentNone, false)
		}

		sequence.AddCommentsBefore(member.Keyword(), IndentNone, false)

		casePiece := v.Pieces.Build(func() {
			v.Pieces.Token(member.Keyword(), false, false, false)

			switch member := member.(type) {
			case *ast.SwitchCase:
				v.Pieces.Space()
				v.Pieces.Visit(pfNode(member.Expression()), false, false, NodeContextNone)
			case *ast.SwitchPatternCase:
				v.Pieces.Space()

				patternPiece := v.NodePiece(member.GuardedPattern().Pattern(), false, NodeContextNone)

				if whenClause := member.GuardedPattern().WhenClause(); whenClause != nil {
					v.Pieces.Add(
						NewInfixPiece([]Piece{
							patternPiece,
							v.NodePiece(whenClause, false, NodeContextNone),
						}, v.Style.Is3Dot7(), false, IndentExpression),
					)
				} else {
					v.Pieces.Add(patternPiece)
				}

			case *ast.SwitchDefault:
				// Nothing to do.
			}

			v.Pieces.Token(member.Colon(), false, false, false)
		}, nil, false)

		// Don't allow any blank lines between the `case` line and the first
		// statement in the case (or the next case if this case has no body).
		sequence.Add(casePiece, IndentNone, false)

		for _, statement := range member.Statements().Slice() {
			sequence.Visit(statement, IndentBlock, false)
		}
	}

	sequence.RightBracket(node.RightBracket())
	v.Pieces.Add(sequence.Build(false))
}

func (v *AstNodeVisitor) VisitSymbolLiteral(node *ast.SymbolLiteral) {
	v.Pieces.Token(node.PoundSign(), false, false, false)
	components := node.Components()
	for _, component := range components {
		// The '.' separator.
		if component != components[0] {
			v.Pieces.Token(component.Previous, false, false, false)
		}

		v.Pieces.Token(component, false, false, false)
	}
}

func (v *AstNodeVisitor) VisitThisExpression(node *ast.ThisExpression) {
	v.Pieces.Token(node.ThisKeyword(), false, false, false)
}

func (v *AstNodeVisitor) VisitThrowExpression(node *ast.ThrowExpression) {
	v.WritePrefix(node.ThrowKeyword(), node.Expression(), true)
}

func (v *AstNodeVisitor) VisitTopLevelVariableDeclaration(node *ast.TopLevelVariableDeclaration) {
	v.Pieces.WithMetadata(node.Metadata().Slice(), func() {
		v.Pieces.Modifier(node.ExternalKeyword())
		v.Pieces.Visit(pfNode(node.Variables()), false, false, NodeContextNone)
		v.Pieces.Token(node.Semicolon(), false, false, false)
	}, false)
}

func (v *AstNodeVisitor) VisitTryStatement(node *ast.TryStatement) {
	v.WriteTry(node)
}

func (v *AstNodeVisitor) VisitTypeArgumentList(node *ast.TypeArgumentList) {
	v.WriteTypeList(node.LeftBracket(), AstNodes(node.Arguments()), node.RightBracket())
}

func (v *AstNodeVisitor) VisitTypeParameter(node *ast.TypeParameter) {
	v.Pieces.WithMetadata(node.Metadata().Slice(), func() {
		if bound := node.Bound(); bound != nil {
			typeParameterPiece := v.Pieces.Build(func() {
				v.Pieces.Token(node.Name(), false, false, false)
			}, nil, false)

			boundPiece := v.Pieces.Build(func() {
				v.Pieces.Token(node.ExtendsKeyword(), false, false, false)
				v.Pieces.Space()
				v.Pieces.Visit(bound, false, false, NodeContextNone)
			}, nil, false)

			v.Pieces.Add(NewTypeParameterBoundPiece(typeParameterPiece, boundPiece))
		} else {
			// No bound.
			v.Pieces.Token(node.Name(), false, false, false)
		}
	}, true)
}

func (v *AstNodeVisitor) VisitTypeParameterList(node *ast.TypeParameterList) {
	v.WriteTypeList(node.LeftBracket(), AstNodes(node.TypeParameters()), node.RightBracket())
}

func (v *AstNodeVisitor) VisitVariableDeclaration(node *ast.VariableDeclaration) {
	panic("UnsupportedError: This is handled by visitVariableDeclarationList()")
}

func (v *AstNodeVisitor) VisitVariableDeclarationList(node *ast.VariableDeclarationList) {
	v.Pieces.WithMetadata(
		node.Metadata().Slice(),
		func() {
			header := v.Pieces.Build(func() {
				v.Pieces.Modifier(node.LateKeyword())
				v.Pieces.Modifier(node.Keyword())
				v.Pieces.Visit(pfNode(node.Type()), false, false, NodeContextNone)
			}, nil, false)

			var variables []Piece

			for _, variable := range node.Variables().Slice() {
				equals, initializer := variable.Equals(), variable.Initializer()
				if equals != nil && initializer != nil {
					if v.Style.Is3Dot7() {
						variablePiece := v.TokenPiece(variable.Name(), false, false)

						equalsPiece := v.Pieces.Build(func() {
							v.Pieces.Space()
							v.Pieces.Token(equals, false, false, false)
						}, nil, false)

						initializerPiece := v.NodePiece(initializer, true, NodeContextAssignment)

						variables = append(variables, NewAssignPiece3Dot7(
							equalsPiece,
							initializerPiece,
							variablePiece,
							false,
							CanBlockSplitExpression(initializer),
							false,
						))
					} else {
						variablePiece := v.Pieces.Build(func() {
							v.Pieces.Token(variable.Name(), false, false, false)
							v.Pieces.Space()
							v.Pieces.Token(equals, false, false, false)
						}, nil, false)

						initializerPiece := v.NodePiece(initializer, true, NodeContextNone)

						variables = append(variables, NewAssignPiece(variablePiece, initializerPiece, false))
					}
				} else {
					variables = append(variables, v.TokenPiece(variable.Name(), true, false))
				}
			}

			v.Pieces.Add(
				NewVariablePiece(
					header,
					variables,
					node.Type() != nil,
					v.Style.Is3Dot7(),
				),
			)
		},
		// If the variable is part of a for loop, it looks weird to force the
		// metadata to split since it's in a sort of expression-ish location:
		//
		//     for (@meta var x in list) ...
		v.parentContext == NodeContextForLoopVariable,
	)
}

func (v *AstNodeVisitor) VisitVariableDeclarationStatement(node *ast.VariableDeclarationStatement) {
	v.Pieces.Visit(pfNode(node.Variables()), false, false, NodeContextNone)
	v.Pieces.Token(node.Semicolon(), false, false, false)
}

func (v *AstNodeVisitor) VisitWhenClause(node *ast.WhenClause) {
	v.WritePrefix(node.WhenKeyword(), node.Expression(), true)
}

func (v *AstNodeVisitor) VisitWhileStatement(node *ast.WhileStatement) {
	condition := v.Pieces.Build(func() {
		v.WriteControlFlowStart(
			node.WhileKeyword(),
			node.LeftParenthesis(),
			node.Condition(),
			node.RightParenthesis(),
		)
		v.Pieces.Space()
	}, nil, false)

	body := v.NodePiece(node.Body(), false, NodeContextNone)

	piece := NewControlFlowPiece(true)
	_, isBlock := node.Body().(*ast.Block)
	piece.Add(condition, body, isBlock)
	v.Pieces.Add(piece)
}

func (v *AstNodeVisitor) VisitWildcardPattern(node *ast.WildcardPattern) {
	v.WritePatternVariable(node.Keyword(), node.Type(), node.Name())
}

func (v *AstNodeVisitor) VisitWithClause(node *ast.WithClause) {
	panic("UnsupportedError: This node is handled by PieceFactory.createType().")
}

func (v *AstNodeVisitor) VisitYieldStatement(node *ast.YieldStatement) {
	v.Pieces.Token(node.YieldKeyword(), false, false, false)
	v.Pieces.Token(node.Star(), false, false, false)
	v.Pieces.Space()
	v.Pieces.Visit(pfNode(node.Expression()), false, false, NodeContextNone)
	v.Pieces.Token(node.Semicolon(), false, false, false)
}

// VisitNode visits node in context.
func (v *AstNodeVisitor) VisitNode(node ast.Node, context NodeContext) {
	previousContext := v.parentContext
	v.parentContext = context

	// If there are comments before this node, then some of them may be leading
	// comments. If so, capture them now. We do this here so that the comments are
	// wrapped around the outermost possible Piece for the AST node. For example:
	//
	//     // Comment
	//     a.b && c || d ? e : f;
	//
	// Here, the node that actually owns the token before the comment is `a`,
	// which is an identifier expression inside a property access inside an `&&`
	// expression inside an `||` expression inside `?:` expression. If we attach
	// the comment to the identifier expression, then the newline from the comment
	// will force all of those surrounding pieces to split:
	//
	//     // Comment
	//     a
	//                 .b &&
	//             c ||
	//             d
	//         ? e
	//         : f;
	//
	// Instead, we hoist the comment out of all of those and then have comment
	// precede them all so that they don't split.
	firstToken := FirstNonCommentToken(node)
	if firstToken.PrecedingComments() != nil {
		comments := v.Pieces.TakeCommentsBefore(firstToken)
		piece := v.Pieces.Build(func() {
			v.Visit(node)
		}, nil, false)

		// Check again because the preceding comments may not necessarily end up
		// as leading comments.
		if len(comments) != 0 {
			piece = NewLeadingCommentPiece(comments, piece)
		}

		v.Pieces.Add(piece)
	} else {
		// No preceding comments, so just visit it inline.
		v.Visit(node)
	}

	v.parentContext = previousContext
}

// DirectiveSection is the sections of imports and exports that should have
// blank lines between them.
//
// "Effective Dart" says that "dart:", "package:", and other imports and exports
// should be grouped into their own sections with blank lines between them. The
// formatter doesn't reorder directives, but it can enforce a blank line between
// sections.
//
// See: https://dart.dev/effective-dart/style#ordering
type DirectiveSection int

const (
	// DirectiveSectionDart is a "dart:" URI.
	DirectiveSectionDart DirectiveSection = iota

	// DirectiveSectionPackage is a "package:" URI.
	DirectiveSectionPackage

	// DirectiveSectionOther is a relative or other kind of URI.
	DirectiveSectionOther

	// DirectiveSectionNone is a directive that doesn't have a URI.
	DirectiveSectionNone
)

// DirectiveSectionParse returns the section that directive belongs to, for the
// purpose of separateImportSections.
func DirectiveSectionParse(directive ast.Directive) DirectiveSection {
	namespace, ok := directive.(ast.NamespaceDirective)
	if !ok {
		return DirectiveSectionNone
	}

	uri := namespace.Uri().StringValue()
	if uri == nil {
		return DirectiveSectionNone
	}

	if strings.HasPrefix(*uri, "dart:") {
		return DirectiveSectionDart
	}
	if strings.HasPrefix(*uri, "package:") {
		return DirectiveSectionPackage
	}
	return DirectiveSectionOther
}

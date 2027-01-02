// Port of short/source_visitor.dart: the visitor methods for the AST.
package format

import (
	"fmt"

	"github.com/codenameakshay/dartgo/internal/ast"
	"github.com/codenameakshay/dartgo/internal/scanner"
	"github.com/codenameakshay/dartgo/internal/sdkver"
)

// visit visits node. A nil interface is ignored, but not a nil pointer in one. Node
// types that the visitor does not override panic like ThrowingAstVisitor.
func (v *SourceVisitor) visit(node ast.Node) {
	switch n := node.(type) {
	case nil:
	case *ast.AdjacentStrings:
		v.visitAdjacentStrings(n)
	case *ast.Annotation:
		v.visitAnnotation(n)
	case *ast.ArgumentList:
		v.visitArgumentList(n, true)
	case *ast.AsExpression:
		v.visitInfixType(n.Expression(), n.AsOperator(), nil, n.Type())
	case *ast.AssertInitializer:
		v.token(n.AssertKeyword())
		v.visitAssertion(n, true)
	case *ast.AssertStatement:
		v.simpleStatement(n.Semicolon(), func() {
			v.token(n.AssertKeyword())
			v.visitAssertion(n, false)
		})
	case *ast.AssignedVariablePattern:
		v.token(n.Name())
	case *ast.AssignmentExpression:
		v.nestExpression()
		v.visit(n.LeftHandSide())
		v.visitAssignment(n.Operator(), n.RightHandSide(), false)
		v.unnest()
	case *ast.AwaitExpression:
		v.token(n.AwaitKeyword())
		v.space()
		v.visit(n.Expression())
	case *ast.BinaryExpression:
		v.visitBinaryExpression(n)
	case *ast.Block:
		v.visitBlock(n)
	case *ast.BlockClassBody:
		visitBody(v, n.LeftBracket(), n.Members().Slice(), n.RightBracket())
	case *ast.BlockEnumBody:
		v.visitBlockEnumBody(n)
	case *ast.BlockFunctionBody:
		v.visitBlockFunctionBody(n)
	case *ast.BooleanLiteral:
		v.token(n.Literal())
	case *ast.BreakStatement:
		v.simpleStatement(n.Semicolon(), func() {
			v.token(n.BreakKeyword())
			if n.Label() != nil {
				v.space()
				v.visit(n.Label())
			}
		})
	case *ast.CascadeExpression:
		v.visitCascadeExpression(n)
	case *ast.CastPattern:
		v.visitInfixType(n.Pattern(), n.AsToken(), nil, n.Type())
	case *ast.CatchClause:
		v.visitCatchClause(n)
	case *ast.CatchClauseParameter:
		v.token(n.Name())
	case *ast.ClassDeclaration:
		v.visitClassDeclaration(n)
	case *ast.ClassTypeAlias:
		v.visitClassTypeAlias(n)
	case *ast.Comment, *ast.CommentReference:
	case *ast.CompilationUnit:
		v.visitCompilationUnit(n)
	case *ast.ConditionalExpression:
		v.visitConditionalExpression(n)
	case *ast.Configuration:
		v.visitConfiguration(n)
	case *ast.ConstantPattern:
		v.modifier(n.ConstKeyword())
		v.visit(n.Expression())
	case *ast.ConstructorDeclaration:
		v.visitConstructorDeclaration(n)
	case *ast.ConstructorFieldInitializer:
		v.nestExpression()
		v.token(n.ThisKeyword())
		v.token(n.Period())
		v.visit(n.FieldName())
		v.visitAssignment(n.Equals(), n.Expression(), false)
		v.unnest()
	case *ast.ConstructorName:
		v.visit(n.Type())
		v.token(n.Period())
		if n.Name() != nil {
			v.visit(n.Name())
		}
	case *ast.ContinueStatement:
		v.simpleStatement(n.Semicolon(), func() {
			v.token(n.ContinueKeyword())
			if n.Label() != nil {
				v.space()
				v.visit(n.Label())
			}
		})
	case *ast.DeclaredIdentifier:
		v.modifier(n.Keyword())
		if n.Type() != nil {
			v.visit(n.Type())
			v.space()
		}
		v.token(n.Name())
	case *ast.DeclaredVariablePattern:
		v.visitVariablePattern(n.Keyword(), n.Type(), n.Name())
	case *ast.DoStatement:
		v.visitDoStatement(n)
	case *ast.DottedName:
		for _, token := range n.Tokens() {
			v.token(token)
		}
	case *ast.DoubleLiteral:
		v.token(n.Literal())
	case *ast.EmptyClassBody:
		v.token(n.Semicolon())
	case *ast.EmptyEnumBody:
		v.token(n.Semicolon())
	case *ast.EmptyFunctionBody:
		v.token(n.Semicolon())
	case *ast.EmptyStatement:
		v.token(n.Semicolon())
	case *ast.EnumConstantDeclaration:
		v.visitEnumConstantDeclaration(n)
	case *ast.EnumDeclaration:
		v.visitEnumDeclaration(n)
	case *ast.ExportDirective:
		v.visitDirectiveMetadata(n)
		v.simpleStatement(n.Semicolon(), func() {
			v.token(n.ExportKeyword())
			v.space()
			v.visit(n.Uri())

			v.visitConfigurations(n.Configurations())
			v.visitCombinators(n.Combinators())
		})
	case *ast.ExpressionFunctionBody:
		v.visitExpressionFunctionBody(n)
	case *ast.ExpressionStatement:
		v.nestExpression()
		v.visit(n.Expression())
		v.token(n.Semicolon())
		v.unnest()
	case *ast.ExtendsClause:
		v.soloSplit(CostNormal)
		v.token(n.ExtendsKeyword())
		v.space()
		v.visit(n.Superclass())
	case *ast.ExtensionDeclaration:
		v.visitExtensionDeclaration(n)
	case *ast.ExtensionTypeDeclaration:
		v.visitExtensionTypeDeclaration(n)
	case *ast.FieldDeclaration:
		v.visitMetadata(n.Metadata())
		v.simpleStatement(n.Semicolon(), func() {
			v.modifier(n.ExternalKeyword())
			v.modifier(n.StaticKeyword())
			v.modifier(n.AbstractKeyword())
			v.modifier(n.CovariantKeyword())
			v.visit(n.Fields())
		})
	case *ast.FieldFormalParameter:
		v.visitFieldFormalParameter(n)
	case *ast.FormalParameterDefaultClause:
		v.visitFormalParameterDefaultClause(n)
	case *ast.FormalParameterList:
		v.visitFormalParameterList(n, true)
	case *ast.ForElement:
		v.visitForElement(n)
	case *ast.ForStatement:
		v.visitForStatement(n)
	case *ast.ForEachPartsWithDeclaration:
		visitNodes(v, n.LoopVariable().Metadata().Slice(), nil, v.splitFunc, v.splitFunc)
		v.visit(n.LoopVariable())
		v.visitForEachPartsFromIn(n)
	case *ast.ForEachPartsWithIdentifier:
		v.visit(n.Identifier())
		v.visitForEachPartsFromIn(n)
	case *ast.ForEachPartsWithPattern:
		v.builder.startBlockArgumentNesting()
		visitNodes(v, n.Metadata().Slice(), nil, v.splitFunc, v.splitFunc)
		v.token(n.Keyword())
		v.space()
		v.visit(n.Pattern())
		v.builder.endBlockArgumentNesting()
		v.visitForEachPartsFromIn(n)
	case *ast.ForPartsWithDeclarations:
		v.visitForPartsWithDeclarations(n)
	case *ast.ForPartsWithExpression:
		v.visit(n.Initialization())
		v.visitForPartsFromLeftSeparator(n)
	case *ast.ForPartsWithPattern:
		v.visitForPartsWithPattern(n)
	case *ast.FunctionDeclaration:
		function := n.FunctionExpression()
		v.visitFunctionOrMethodDeclaration(functionParts{
			metadata:         n.Metadata(),
			externalKeyword:  n.ExternalKeyword(),
			propertyKeyword:  n.PropertyKeyword(),
			name:             n.Name(),
			returnType:       n.ReturnType(),
			typeParameters:   function.TypeParameters(),
			formalParameters: function.Parameters(),
			body:             function.Body(),
		})
	case *ast.FunctionDeclarationStatement:
		v.visit(n.FunctionDeclaration())
	case *ast.FunctionExpression:
		v.visitFunctionBody(n.TypeParameters(), n.Parameters(), n.Body(), nil)
	case *ast.FunctionExpressionInvocation:
		// Try to keep the entire invocation one line.
		v.builder.startSpan(CostNormal)
		v.nestExpression()

		v.visit(n.Function())
		v.visitTypeArguments(n.TypeArguments())
		v.visitArgumentList(n.ArgumentList(), false)

		v.unnest()
		v.builder.endSpan()
	case *ast.FunctionReference:
		v.visit(n.Function())
		v.visitTypeArguments(n.TypeArguments())
	case *ast.FunctionTypeAlias:
		v.visitMetadata(n.Metadata())
		v.simpleStatement(n.Semicolon(), func() {
			v.token(n.TypedefKeyword())
			v.space()
			if n.ReturnType() != nil {
				v.visit(n.ReturnType())
				v.space()
			}
			v.token(n.Name())
			v.visitTypeParameters(n.TypeParameters())
			v.visit(n.Parameters())
		})
	case *ast.FunctionTypedFormalParameterSuffix:
		v.visitParameterSignature(n.TypeParameters(), n.FormalParameters())
		v.token(n.Question())
	case *ast.GenericFunctionType:
		v.startLazyRule()
		v.nestExpression()

		if n.ReturnType() != nil {
			v.visit(n.ReturnType())
			v.split()
		}
		v.token(n.FunctionKeyword())

		v.unnest()
		v.builder.endRule()
		v.visitParameterSignature(n.TypeParameters(), n.Parameters())

		v.token(n.Question())
	case *ast.GenericTypeAlias:
		v.visitGenericTypeAlias(n)
	case *ast.HideCombinator:
		visitCombinator(v, n.Keyword(), n.HiddenNames().Slice())
	case *ast.IfElement:
		v.visitIfElement(n)
	case *ast.IfStatement:
		v.visitIfStatement(n)
	case *ast.ImplementsClause:
		visitCombinator(v, n.ImplementsKeyword(), n.Interfaces().Slice())
	case *ast.ImportDirective:
		v.visitImportDirective(n)
	case *ast.IndexExpression:
		v.nestExpression()

		if n.Target() == nil { // isCascaded
			v.token(n.Period())
		} else {
			v.visit(n.Target())
		}

		v.finishIndexExpression(n)

		v.unnest()
	case *ast.InstanceCreationExpression:
		v.visitInstanceCreationExpression(n)
	case *ast.IntegerLiteral:
		v.token(n.Literal())
	case *ast.InterpolationExpression:
		v.builder.preventSplit()
		v.token(n.LeftBracket())
		v.builder.startSpan(CostNormal)
		v.visit(n.Expression())
		v.builder.endSpan()
		v.token(n.RightBracket())
		v.builder.endPreventSplit()
	case *ast.InterpolationString:
		v.writeStringLiteral(n.Contents())
	case *ast.IsExpression:
		v.visitInfixType(n.Expression(), n.IsOperator(), n.NotOperator(), n.Type())
	case *ast.Label:
		v.token(n.Name())
		v.token(n.Colon())
	case *ast.LabelReference:
		v.token(n.Name())
	case *ast.LabeledStatement:
		v.visitLabels(n.Labels())
		v.visit(n.Statement())
	case *ast.LibraryDirective:
		v.visitDirectiveMetadata(n)
		v.simpleStatement(n.Semicolon(), func() {
			v.token(n.LibraryKeyword())
			if n.Name() != nil {
				v.space()
				v.visit(n.Name())
			}
		})
	case *ast.ListLiteral:
		visitCollectionLiteral(v, n.LeftBracket(), n.Elements().Slice(), n.RightBracket(), collectionOptions{
			constKeyword: n.ConstKeyword(), typeArguments: n.TypeArguments(), splitOuterCollection: true,
		})
	case *ast.ListPattern:
		visitCollectionLiteral(v, n.LeftBracket(), n.Elements().Slice(), n.RightBracket(), collectionOptions{typeArguments: n.TypeArguments()})
	case *ast.LogicalAndPattern:
		v.visitBinary(n, func(e ast.Node) (BinaryOperation, bool) {
			pattern, ok := e.(*ast.LogicalAndPattern)
			if !ok {
				return BinaryOperation{}, false
			}
			return BinaryOperation{pattern.LeftOperand(), pattern.Operator(), pattern.RightOperand()}, true
		}, true)
	case *ast.LogicalOrPattern:
		v.visitBinary(n, func(e ast.Node) (BinaryOperation, bool) {
			pattern, ok := e.(*ast.LogicalOrPattern)
			if !ok {
				return BinaryOperation{}, false
			}
			return BinaryOperation{pattern.LeftOperand(), pattern.Operator(), pattern.RightOperand()}, true
		}, true)
	case *ast.MapLiteralEntry:
		v.visitMapEntry(n.Key(), n.Separator(), n.Value())
	case *ast.MapPattern:
		visitCollectionLiteral(v, n.LeftBracket(), n.Elements().Slice(), n.RightBracket(), collectionOptions{typeArguments: n.TypeArguments()})
	case *ast.MapPatternEntry:
		v.visitMapEntry(n.Key(), n.Separator(), n.Value())
	case *ast.MethodDeclaration:
		v.visitFunctionOrMethodDeclaration(functionParts{
			metadata:         n.Metadata(),
			externalKeyword:  n.ExternalKeyword(),
			propertyKeyword:  n.PropertyKeyword(),
			modifierKeyword:  n.ModifierKeyword(),
			operatorKeyword:  n.OperatorKeyword(),
			name:             n.Name(),
			returnType:       n.ReturnType(),
			typeParameters:   n.TypeParameters(),
			formalParameters: n.Parameters(),
			body:             n.Body(),
		})
	case *ast.MethodInvocation:
		v.visitMethodInvocation(n)
	case *ast.MixinDeclaration:
		v.visitMixinDeclaration(n)
	case *ast.NameWithTypeParameters:
		v.token(n.TypeName())
		v.visitTypeParameters(n.TypeParameters())
	case *ast.NamedArgument:
		v.visitNamedNode(n.Name(), n.Colon(), n.ArgumentExpression(), nil)
	case *ast.NamedType:
		v.visitNamedType(n)
	case *ast.NativeClause:
		v.token(n.NativeKeyword())
		if n.Name() != nil {
			v.space()
			v.visit(n.Name())
		}
	case *ast.NativeFunctionBody:
		v.simpleStatement(n.Semicolon(), func() {
			v.builder.nestExpression(shortIndentExpression, true)
			v.soloSplit(CostNormal)
			v.token(n.NativeKeyword())
			if n.StringLiteral() != nil {
				v.space()
				v.visit(n.StringLiteral())
			}
			v.unnest()
		})
	case *ast.NullAssertPattern:
		v.visit(n.Pattern())
		v.token(n.Operator())
	case *ast.NullCheckPattern:
		v.visit(n.Pattern())
		v.token(n.Operator())
	case *ast.NullLiteral:
		v.token(n.Literal())
	case *ast.ObjectPattern:
		// Even though object patterns syntactically resemble constructor or
		// function calls, we format them like collections (or like argument lists
		// with trailing commas).
		v.visit(n.Type())
		visitCollectionLiteral(v, n.LeftParenthesis(), n.Fields().Slice(), n.RightParenthesis(), collectionOptions{})
	case *ast.MixinOnClause:
		visitCombinator(v, n.OnKeyword(), n.SuperclassConstraints().Slice())
	case *ast.ParenthesizedExpression:
		v.nestExpression()
		v.token(n.LeftParenthesis())
		v.visit(n.Expression())
		v.unnest()
		v.token(n.RightParenthesis())
	case *ast.ParenthesizedPattern:
		v.nestExpression()
		v.token(n.LeftParenthesis())
		v.visit(n.Pattern())
		v.unnest()
		v.token(n.RightParenthesis())
	case *ast.PartDirective:
		v.visitDirectiveMetadata(n)
		v.simpleStatement(n.Semicolon(), func() {
			v.token(n.PartKeyword())
			v.space()
			v.visit(n.Uri())
		})
	case *ast.PartOfDirective:
		v.visitDirectiveMetadata(n)
		v.simpleStatement(n.Semicolon(), func() {
			v.token(n.PartKeyword())
			v.space()
			v.token(n.OfKeyword())
			v.space()

			// Part-of may have either a name or a URI. Only one of these will be
			// non-nil.
			if n.LibraryName() != nil {
				v.visit(n.LibraryName())
			}
			v.visit(n.Uri())
		})
	case *ast.PatternAssignment:
		v.visit(n.Pattern())
		v.visitAssignment(n.Equals(), n.Expression(), false)
	case *ast.PatternField:
		v.visitPatternField(n)
	case *ast.PatternVariableDeclaration:
		v.visitMetadata(n.Metadata())
		v.nestExpression()
		v.token(n.Keyword())
		v.space()
		v.visit(n.Pattern())
		v.visitAssignment(n.Equals(), n.Expression(), false)
		v.unnest()
	case *ast.PatternVariableDeclarationStatement:
		v.visit(n.Declaration())
		v.token(n.Semicolon())
	case *ast.PostfixExpression:
		v.visit(n.Operand())
		v.token(n.Operator())
	case *ast.PrefixedIdentifier:
		v.visitCallChain(n)
	case *ast.PrefixExpression:
		v.token(n.Operator())

		// Edge case: put a space after "-" if the operand is "-" or "--" so we
		// don't merge the operators.
		if operand, ok := n.Operand().(*ast.PrefixExpression); ok {
			if operator := operand.Operator().Lexeme(); operator == "-" || operator == "--" {
				v.space()
			}
		}

		v.visit(n.Operand())
	case *ast.PrimaryConstructorDeclaration:
		v.modifier(n.ConstKeyword())
		v.token(n.TypeName())
		v.visitTypeParameters(n.TypeParameters())
		if n.ConstructorName() != nil {
			v.visit(n.ConstructorName())
		}
		v.visit(n.FormalParameters())
	case *ast.PrimaryConstructorBody:
		v.visitMetadata(n.Metadata())
		v.token(n.ThisKeyword())

		if !n.Initializers().IsEmpty() {
			v.startRule()
			v.builder.indent(shortIndentConstructorInitializer)
			v.split()
			v.token(n.Colon())
			v.space()
			visitCommaSeparatedNodes(v, n.Initializers().Slice(), v.spaceFunc)
			v.builder.unindent()
			v.builder.endRule()
		}

		v.visit(n.Body())
	case *ast.PrimaryConstructorName:
		v.token(n.Period())
		v.token(n.Name())
	case *ast.PropertyAccess:
		if operator := n.Operator().Type; operator == scanner.TokenTypePeriodPeriod || operator == scanner.TokenTypeQuestionPeriodPeriod {
			v.token(n.Operator())
			v.visit(n.PropertyName())
			return
		}

		v.visitCallChain(n)
	case *ast.RedirectingConstructorInvocation:
		v.visitConstructorInvocation(n.ThisKeyword(), n.Period(), n.ConstructorName(), n.ArgumentList())
	case *ast.RecordLiteral:
		v.modifier(n.ConstKeyword())
		visitCollectionLiteral(v, n.LeftParenthesis(), n.Fields().Slice(), n.RightParenthesis(), collectionOptions{isRecord: true})
	case *ast.RecordLiteralNamedField:
		v.visitNamedNode(n.Name(), n.Colon(), n.FieldExpression(), nil)
	case *ast.RecordPattern:
		visitCollectionLiteral(v, n.LeftParenthesis(), n.Fields().Slice(), n.RightParenthesis(), collectionOptions{isRecord: true})
	case *ast.RecordTypeAnnotation:
		v.visitRecordTypeAnnotation(n)
	case *ast.RecordTypeAnnotationNamedField:
		v.visitParameterMetadata(n.Metadata(), func() {
			v.visit(n.Type())
			v.tokenAfterSpace(n.Name())
		})
	case *ast.RecordTypeAnnotationPositionalField:
		v.visitParameterMetadata(n.Metadata(), func() {
			v.visit(n.Type())
			v.tokenAfterSpace(n.Name())
		})
	case *ast.RelationalPattern:
		v.token(n.Operator())
		v.space()
		v.visit(n.Operand())
	case *ast.RethrowExpression:
		v.token(n.RethrowKeyword())
	case *ast.RestPatternElement:
		v.token(n.Operator())
		v.visit(n.Pattern())
	case *ast.ReturnStatement:
		v.nestExpression()
		v.token(n.ReturnKeyword())
		if n.Expression() != nil {
			v.space()
			v.visit(n.Expression())
		}
		v.token(n.Semicolon())
		v.unnest()
	case *ast.ScriptTag:
		// The lexeme includes the trailing newline. Strip it off since the
		// formatter ensures it gets a newline after it. Since the script tag must
		// come at the top of the file, we don't have to worry about preceding
		// comments or whitespace.
		v.writeText(trimDartWhitespace(n.ScriptTag().Lexeme()), n.ScriptTag())
		v.twoNewlines()
	case *ast.SetOrMapLiteral:
		visitCollectionLiteral(v, n.LeftBracket(), n.Elements().Slice(), n.RightBracket(), collectionOptions{
			constKeyword: n.ConstKeyword(), typeArguments: n.TypeArguments(), splitOuterCollection: true,
		})
	case *ast.ShowCombinator:
		visitCombinator(v, n.Keyword(), n.ShownNames().Slice())
	case *ast.RegularFormalParameter:
		v.visitRegularFormalParameter(n)
	case *ast.SimpleIdentifier:
		v.token(n.Token())
	case *ast.SimpleStringLiteral:
		v.writeStringLiteral(n.Literal())
	case *ast.SpreadElement:
		v.token(n.SpreadOperator())
		v.visit(n.Expression())
	case *ast.StringInterpolation:
		for _, element := range n.Elements().Slice() {
			v.visit(element)
		}
	case *ast.SuperConstructorInvocation:
		v.visitConstructorInvocation(n.SuperKeyword(), n.Period(), n.ConstructorName(), n.ArgumentList())
	case *ast.SuperExpression:
		v.token(n.SuperKeyword())
	case *ast.SuperFormalParameter:
		v.visitSuperFormalParameter(n)
	case *ast.SwitchExpression:
		v.visitSwitchExpression(n)
	case *ast.SwitchExpressionCase:
		v.visitSwitchExpressionCase(n)
	case *ast.SwitchStatement:
		v.visitSwitchStatement(n)
	case *ast.SymbolLiteral:
		v.token(n.PoundSign())
		for _, component := range n.Components() {
			// The '.' separator
			if component.Previous.Lexeme() == "." {
				v.token(component.Previous)
			}
			v.token(component)
		}
	case *ast.ThisExpression:
		v.token(n.ThisKeyword())
	case *ast.ThrowExpression:
		v.token(n.ThrowKeyword())
		v.space()
		v.visit(n.Expression())
	case *ast.TopLevelVariableDeclaration:
		v.visitMetadata(n.Metadata())
		v.simpleStatement(n.Semicolon(), func() {
			v.modifier(n.ExternalKeyword())
			v.visit(n.Variables())
		})
	case *ast.TryStatement:
		v.token(n.TryKeyword())
		v.space()
		v.visit(n.Body())
		visitNodes(v, n.CatchClauses().Slice(), v.spaceFunc, v.spaceFunc, nil)
		if n.FinallyKeyword() != nil {
			v.tokenAfterSpace(n.FinallyKeyword())
			v.space()
		}
		if n.FinallyBlock() != nil {
			v.visit(n.FinallyBlock())
		}
	case *ast.TypeArgumentList:
		visitGenericList(v, n.LeftBracket(), n.RightBracket(), n.Arguments().Slice())
	case *ast.TypeParameter:
		v.visitParameterMetadata(n.Metadata(), func() {
			v.token(n.Name())
			if n.ExtendsKeyword() != nil {
				v.tokenAfterSpace(n.ExtendsKeyword())
				v.space()
			}
			v.visit(n.Bound())
		})
	case *ast.TypeParameterList:
		visitGenericList(v, n.LeftBracket(), n.RightBracket(), n.TypeParameters().Slice())
	case *ast.VariableDeclaration:
		v.token(n.Name())
		if n.Initializer() == nil {
			return
		}

		// If there are multiple variables being declared, we want to nest the
		// initializers farther so they don't line up with the variables.
		hasMultipleVariables := n.Parent().(*ast.VariableDeclarationList).Variables().Len() > 1
		v.visitAssignment(n.Equals(), n.Initializer(), hasMultipleVariables)
	case *ast.VariableDeclarationList:
		v.visitVariableDeclarationList(n)
	case *ast.VariableDeclarationStatement:
		v.nestExpression()
		v.visit(n.Variables())
		v.token(n.Semicolon())
		v.unnest()
	case *ast.WhileStatement:
		v.nestExpression()
		v.token(n.WhileKeyword())
		v.space()
		v.token(n.LeftParenthesis())
		v.soloZeroSplit()
		v.visit(n.Condition())
		v.token(n.RightParenthesis())
		v.unnest()

		v.visitLoopBody(n.Body())
	case *ast.WildcardPattern:
		v.visitVariablePattern(n.Keyword(), n.Type(), n.Name())
	case *ast.WithClause:
		visitCombinator(v, n.WithKeyword(), n.MixinTypes().Slice())
	case *ast.YieldStatement:
		v.simpleStatement(n.Semicolon(), func() {
			v.token(n.YieldKeyword())
			v.token(n.Star())
			v.space()
			v.visit(n.Expression())
		})
	default:
		panic(fmt.Sprintf("Missing implementation of visit%T", node))
	}
}

func (v *SourceVisitor) visitAdjacentStrings(node *ast.AdjacentStrings) {
	// We generally want to indent adjacent strings because it can be confusing
	// otherwise when they appear in a list of expressions, like:
	//
	//     [
	//       "one",
	//       "two"
	//       "three",
	//       "four"
	//     ]
	//
	// However, the indentation is distracting in argument lists that don't
	// suffer from this ambiguity. To balance these, we omit the indentation when
	// an adjacent string expression is the only string in an argument list.
	shouldNest := true

	switch parent := node.Parent().(type) {
	case *ast.ArgumentList, ast.Assertion:
		// Treat asserts like argument lists.
		shouldNest = IndentStrings(node)
	case *ast.VariableDeclaration, *ast.NamedArgument, *ast.ExpressionFunctionBody:
		// Don't add extra indentation in a variable initializer or assignment.
		shouldNest = false
	case *ast.AssignmentExpression:
		if _, ok := parent.Parent().(*ast.ExpressionStatement); ok && parent.RightHandSide() == ast.Expression(node) {
			shouldNest = false
		}
	}

	v.builder.startSpan(CostNormal)
	v.startRule()
	if shouldNest {
		v.nestExpression()
	}
	visitNodes(v, node.Strings().Slice(), nil, v.splitOrNewline, nil)
	if shouldNest {
		v.unnest()
	}
	v.builder.endRule()
	v.builder.endSpan()
}

func (v *SourceVisitor) visitAnnotation(node *ast.Annotation) {
	v.token(node.AtSign())
	v.visit(node.Name())

	v.nestExpression()
	v.visitTypeArguments(node.TypeArguments())
	v.token(node.Period())
	if node.ConstructorName() != nil {
		v.visit(node.ConstructorName())
	}

	if node.Arguments() != nil {
		v.visitArgumentList(node.Arguments(), false)
	}

	v.unnest()
}

// visitArgumentList visits an argument list.
//
// This is a bit complex to handle the rules for formatting positional and named
// arguments. The goals, in rough order of descending priority are:
//
//  1. Keep everything on the first line.
//  2. Keep the named arguments together on the next line.
//  3. Keep everything together on the second line.
//  4. Split between one or more positional arguments, trying to keep as many on earlier
//     lines as possible.
//  5. Split the named arguments each onto their own line.
func (v *SourceVisitor) visitArgumentList(node *ast.ArgumentList, nestExpression bool) {
	arguments := node.Arguments().Slice()

	// Corner case: handle empty argument lists.
	if len(arguments) == 0 {
		v.visitEmptyParentheses(node.LeftParenthesis(), node.RightParenthesis())
		return
	}

	// If the argument list has a trailing comma, format it like a collection
	// literal where each argument goes on its own line, they are indented +2,
	// and the ")" ends up on its own line.
	if HasCommaAfterIterable(arguments) {
		visitCollectionLiteral(v, node.LeftParenthesis(), arguments, node.RightParenthesis(), collectionOptions{})
		return
	}

	if nestExpression {
		v.nestExpression()
	}
	list := NewArgumentListVisitor(v, node.LeftParenthesis(), node.RightParenthesis(), arguments)
	list.visit()
	if nestExpression {
		v.unnest()
	}
}

// visitEmptyParentheses visits an argument, parameter or record type field list without
// elements.
func (v *SourceVisitor) visitEmptyParentheses(leftParenthesis, rightParenthesis *scanner.Token) {
	v.token(leftParenthesis)

	// If there is a comment inside the parens, do allow splitting before it.
	if rightParenthesis.PrecedingComments() != nil {
		v.soloZeroSplit()
	}

	v.token(rightParenthesis)
}

// visitInfixType visits an `is` or `as` expression or a cast pattern.
func (v *SourceVisitor) visitInfixType(operand ast.Node, operator, notOperator *scanner.Token, typ ast.TypeAnnotation) {
	v.builder.startSpan(CostNormal)
	v.nestExpression()
	v.visit(operand)
	v.soloSplit(CostNormal)
	v.token(operator)
	v.token(notOperator)
	v.space()
	v.visit(typ)
	v.unnest()
	v.builder.endSpan()
}

// visitAssertion visits the arguments of an assertion.
func (v *SourceVisitor) visitAssertion(node ast.Assertion, nestExpression bool) {
	arguments := []ast.Argument{node.Condition()}
	if node.Message() != nil {
		arguments = append(arguments, node.Message())
	}

	// If the argument list has a trailing comma, format it like a collection
	// literal where each argument goes on its own line, they are indented +2,
	// and the ")" ends up on its own line.
	if HasCommaAfterIterable(arguments) {
		visitCollectionLiteral(v, node.LeftParenthesis(), arguments, node.RightParenthesis(), collectionOptions{})
		return
	}

	if nestExpression {
		v.nestExpression()
	}
	list := NewArgumentListVisitor(v, node.LeftParenthesis(), node.RightParenthesis(), arguments)
	list.visit()
	if nestExpression {
		v.unnest()
	}
}

func (v *SourceVisitor) visitBinaryExpression(node *ast.BinaryExpression) {
	// If a binary operator sequence appears immediately after a `=>`, don't
	// add an extra level of nesting. Instead, let the subsequent operands line
	// up with the first, as in:
	//
	//     method() =>
	//         argument &&
	//         argument &&
	//         argument;
	_, afterArrow := node.Parent().(*ast.ExpressionFunctionBody)

	precedence := node.Operator().Type.Precedence
	v.visitBinary(node, func(e ast.Node) (BinaryOperation, bool) {
		// A binary node with a different precedence is not flattened.
		expression, ok := e.(*ast.BinaryExpression)
		if !ok || expression.Operator().Type.Precedence != precedence {
			return BinaryOperation{}, false
		}
		return BinaryOperation{expression.LeftOperand(), expression.Operator(), expression.RightOperand()}, true
	}, !afterArrow)
}

func (v *SourceVisitor) visitBlock(node *ast.Block) {
	// Treat empty blocks specially. In most cases, they are not allowed to
	// split. However, an empty block as the then statement of an if with an
	// else is always split.
	statements := node.Statements().Slice()
	if !CanSplit(statements, node.RightBracket()) {
		v.token(node.LeftBracket())
		if splitEmptyBlock(node) {
			v.newline()
		}
		v.token(node.RightBracket())
		return
	}

	visitBody(v, node.LeftBracket(), statements, node.RightBracket())
}

func (v *SourceVisitor) visitBlockEnumBody(node *ast.BlockEnumBody) {
	v.beginBody(node.LeftBracket(), true)

	constants := node.Constants()
	visitCommaSeparatedNodes(v, constants.Slice(), v.splitOrTwoNewlines)

	// If there is a trailing comma, always force the constants to split.
	trailingComma := CommaAfter(constants.Last())
	if trailingComma != nil {
		v.builder.forceRules()
	}

	// The ";" after the constants, which may occur after a trailing comma.
	afterConstants := constants.Last().EndToken().Next
	var semicolon *scanner.Token
	if afterConstants.Type == scanner.TokenTypeSemicolon {
		semicolon = afterConstants
	} else if trailingComma != nil && trailingComma.Next.Type == scanner.TokenTypeSemicolon {
		semicolon = afterConstants.Next
	}

	if semicolon != nil {
		// If there is both a trailing comma and a semicolon, move the semicolon
		// to the next line. This doesn't look great but it's less bad than being
		// next to the comma.
		if trailingComma != nil {
			v.newline()
		}

		v.token(semicolon)

		// Put a blank line between the constants and members.
		if !node.Members().IsEmpty() {
			v.twoNewlines()
		}
	}

	visitBodyContents(v, node.Members().Slice())

	v.endBody(node.RightBracket(), semicolon != nil || trailingComma != nil || !node.Members().IsEmpty() ||
		ContainsLineComments(constants.Slice(), nil))
}

func (v *SourceVisitor) visitBlockFunctionBody(node *ast.BlockFunctionBody) {
	// Space after the parameter list.
	v.space()

	// The "async" or "sync" keyword.
	v.token(node.Keyword())

	// The "*" in "async*" or "sync*".
	v.token(node.Star())
	if node.Keyword() != nil {
		v.space()
	}

	v.visit(node.Block())
}

func (v *SourceVisitor) visitCascadeExpression(node *ast.CascadeExpression) {
	// Optimized path if we know the cascade will split.
	if node.CascadeSections().Len() > 1 {
		v.visitSplitCascade(node)
		return
	}

	// Whether a split in the cascade target expression forces the cascade to
	// move to the next line. It looks weird to move the cascade down if the
	// target expression is a collection, so we don't:
	//
	//     var list = [
	//       stuff
	//     ]
	//       ..add(more);
	splitIfTargetSplits := true
	if IsCollectionLiteral(node.Target()) {
		splitIfTargetSplits = false
	} else {
		// If the target is a call with a trailing comma in the argument list,
		// treat it like a collection literal.
		switch target := node.Target().(type) {
		case ast.InvocationExpression:
			splitIfTargetSplits = !HasCommaAfterIterable(target.ArgumentList().Arguments().Slice())
		case *ast.InstanceCreationExpression:
			splitIfTargetSplits = !HasCommaAfterIterable(target.ArgumentList().Arguments().Slice())
		}
	}

	rule := v.memory.NewHardRule()
	if AllowInline(node) {
		rule = v.memory.NewRule(CostNormal)
	}

	if splitIfTargetSplits {
		v.builder.startLazyRule(rule)
	}

	v.visit(node.Target())

	v.builder.nestExpression(shortIndentCascade, true)
	v.builder.startBlockArgumentNesting()

	// If the cascade section shouldn't cause the cascade to split, end the
	// rule early so it isn't affected by it.
	if !splitIfTargetSplits {
		v.builder.startRule(rule)
	}

	v.zeroSplit()

	if !splitIfTargetSplits {
		v.builder.endRule()
	}

	v.visit(node.CascadeSections().First())

	if splitIfTargetSplits {
		v.builder.endRule()
	}

	v.builder.endBlockArgumentNesting()
	v.unnest()
}

// visitSplitCascade formats the cascade using a nested block instead of a single inline
// expression.
//
// If the cascade has multiple sections, we know each section will be on its own line and
// we know there will be at least one trailing section following a preceding one. That
// let's us treat all of the earlier sections as a separate block like we do with
// collections and functions, instead of a monolithic expression. The last section may
// have other trailing code, so it is formatted with the surrounding expression.
func (v *SourceVisitor) visitSplitCascade(node *ast.CascadeExpression) {
	sections := node.CascadeSections()

	// Rule to split the block.
	v.builder.startLazyRule(v.memory.NewHardRule())
	v.visit(node.Target())

	v.builder.nestExpression(shortIndentCascade, true)
	v.builder.startBlockArgumentNesting()

	// If there are comments before the first section, keep them outside of the
	// block. That way code like:
	//
	//     receiver // comment
	//       ..cascade();
	//
	// Keeps the comment on the first line.
	firstCommentToken := sections.First().BeginToken()
	v.writePrecedingCommentsAndNewlines(firstCommentToken)
	v.suppressPrecedingCommentsAndNewLines[firstCommentToken] = struct{}{}

	// Process the inner cascade sections as a separate block. This way the
	// entire cascade expression isn't line split as a single monolithic unit,
	// which is very slow.
	v.builder = v.builder.startBlock(nil, false, false)

	for _, section := range sections.Slice()[:sections.Len()-1] {
		v.newline()
		v.visit(section)
	}

	// Put comments before the last section inside the block.
	lastCommentToken := sections.Last().BeginToken()
	v.writePrecedingCommentsAndNewlines(lastCommentToken)
	v.suppressPrecedingCommentsAndNewLines[lastCommentToken] = struct{}{}

	v.builder = v.builder.endBlock(true)

	// The last section is outside of the block.
	v.visit(sections.Last())

	v.builder.endRule()
	v.builder.endBlockArgumentNesting()
	v.unnest()
}

func (v *SourceVisitor) visitCatchClause(node *ast.CatchClause) {
	v.modifier(node.OnKeyword())
	v.visit(node.ExceptionType())

	if node.CatchKeyword() != nil {
		if node.ExceptionType() != nil {
			v.space()
		}
		v.token(node.CatchKeyword())
		v.space()
		v.token(node.LeftParenthesis())
		if node.ExceptionParameter() != nil {
			v.visit(node.ExceptionParameter())
		}
		v.modifier(node.Comma())
		if node.StackTraceParameter() != nil {
			v.visit(node.StackTraceParameter())
		}
		v.token(node.RightParenthesis())
		v.space()
	} else {
		v.space()
	}
	v.visit(node.Body())
}

func (v *SourceVisitor) visitClassDeclaration(node *ast.ClassDeclaration) {
	v.visitMetadata(node.Metadata())

	v.nestExpression()
	v.modifier(node.AbstractKeyword())
	v.modifier(node.BaseKeyword())
	v.modifier(node.InterfaceKeyword())
	v.modifier(node.FinalKeyword())
	v.modifier(node.SealedKeyword())
	v.modifier(node.MixinKeyword())
	v.token(node.ClassKeyword())
	v.space()
	v.visit(node.NamePart())
	if node.ExtendsClause() != nil {
		v.visit(node.ExtendsClause())
	}
	v.visitClauses(node.WithClause(), node.ImplementsClause())
	if node.NativeClause() != nil {
		v.space()
		v.visit(node.NativeClause())
	}
	v.spaceBeforeClassBody(node.Body())
	v.unnest()

	v.visit(node.Body())
}

func (v *SourceVisitor) spaceBeforeClassBody(body ast.ClassBody) {
	if _, ok := body.(*ast.EmptyClassBody); !ok {
		v.space()
	}
}

func (v *SourceVisitor) visitClassTypeAlias(node *ast.ClassTypeAlias) {
	v.visitMetadata(node.Metadata())

	v.simpleStatement(node.Semicolon(), func() {
		v.modifier(node.AbstractKeyword())
		v.modifier(node.BaseKeyword())
		v.modifier(node.InterfaceKeyword())
		v.modifier(node.FinalKeyword())
		v.modifier(node.SealedKeyword())
		v.modifier(node.MixinKeyword())
		v.token(node.TypedefKeyword())
		v.space()
		v.token(node.Name())
		v.visitTypeParameters(node.TypeParameters())
		v.space()
		v.token(node.Equals())
		v.space()

		v.visit(node.Superclass())
		v.visitClauses(node.WithClause(), node.ImplementsClause())
	})
}

func (v *SourceVisitor) visitCompilationUnit(node *ast.CompilationUnit) {
	if node.ScriptTag() != nil {
		v.visit(node.ScriptTag())
	}

	// Put a blank line between the library tag and the other directives.
	directives := node.Directives().Slice()
	if len(directives) != 0 {
		if _, ok := directives[0].(*ast.LibraryDirective); ok {
			v.visit(directives[0])
			v.twoNewlines()

			directives = directives[1:]
		}
	}

	visitNodes(v, directives, nil, v.oneOrTwoNewlinesFunc, nil)

	needsDouble := true
	for _, declaration := range node.Declarations().Slice() {
		hasBody := false
		switch declaration.(type) {
		case *ast.ClassDeclaration, *ast.EnumDeclaration, *ast.ExtensionDeclaration:
			hasBody = true
		}

		// Add a blank line before types with bodies.
		if hasBody {
			needsDouble = true
		}

		if needsDouble {
			v.twoNewlines()
		} else {
			// Variables and arrow-bodied members can be more tightly packed if
			// the user wants to group things together.
			v.oneOrTwoNewlines()
		}

		v.visit(declaration)

		needsDouble = false
		if hasBody {
			// Add a blank line after types declarations with bodies.
			needsDouble = true
		} else if function, ok := declaration.(*ast.FunctionDeclaration); ok {
			// Add a blank line after non-empty block functions.
			needsDouble = HasNonEmptyBody(function)
		}
	}
}

func (v *SourceVisitor) visitConditionalExpression(node *ast.ConditionalExpression) {
	v.nestExpression()

	// Start lazily so we don't force the operator to split if a line comment
	// appears before the first operand. If we split after one clause in a
	// conditional, always split after both.
	v.startLazyRule()
	v.visit(node.Condition())

	// Push any block arguments all the way past the leading "?" and ":".
	v.builder.nestExpression(shortIndentBlock, true)
	v.builder.startBlockArgumentNesting()
	v.unnest()

	v.builder.startSpan(CostNormal)

	v.split()
	v.token(node.Question())
	v.space()
	v.nestExpression()
	v.visit(node.ThenExpression())
	v.unnest()

	v.split()
	v.token(node.Colon())
	v.space()
	v.visit(node.ElseExpression())

	// If conditional expressions are directly nested, force them all to split.
	// This line here forces the child, which implicitly forces the surrounding
	// parent rules to split too.
	if _, ok := node.Parent().(*ast.ConditionalExpression); ok {
		v.builder.forceRules()
	}

	v.builder.endRule()
	v.builder.endSpan()
	v.builder.endBlockArgumentNesting()

	v.unnest()
}

func (v *SourceVisitor) visitConfiguration(node *ast.Configuration) {
	v.token(node.IfKeyword())
	v.space()
	v.token(node.LeftParenthesis())
	v.visit(node.Name())

	if node.EqualToken() != nil {
		v.nestExpression()
		v.space()
		v.token(node.EqualToken())
		v.soloSplit(CostNormal)
		v.visit(node.Value())
		v.unnest()
	}

	v.token(node.RightParenthesis())
	v.space()
	v.visit(node.Uri())
}

func (v *SourceVisitor) visitConstructorDeclaration(node *ast.ConstructorDeclaration) {
	v.visitMetadata(node.Metadata())

	v.modifier(node.ExternalKeyword())
	v.modifier(node.ConstKeyword())
	v.modifier(node.NewKeyword())
	v.modifier(node.FactoryKeyword())
	if node.TypeName() != nil {
		v.visit(node.TypeName())
	}
	v.token(node.Period())
	v.token(node.Name())

	hasInitializers := !node.Initializers().IsEmpty()

	// Make the rule for the ":" span both the preceding parameter list and
	// the entire initialization list. This ensures that we split before the
	// ":" if the parameters and initialization list don't all fit on one line.
	if hasInitializers {
		v.startRule()
	}

	// If the redirecting constructor happens to wrap, we want to make sure
	// the parameter list gets more deeply indented.
	if node.RedirectedConstructor() != nil {
		v.nestExpression()
	}

	v.visitFunctionBody(nil, node.Parameters(), node.Body(), func() {
		// Check for redirects or initializer lists.
		if node.RedirectedConstructor() != nil {
			v.tokenAfterSpace(node.Separator() /* = */)
			v.soloSplit(CostNormal)
			visitCommaSeparatedNodes(v, node.Initializers().Slice(), v.spaceFunc)
			v.visit(node.RedirectedConstructor())
			v.unnest()
		} else if hasInitializers {
			v.visitConstructorInitializers(node)

			// End the rule for ":" after all of the initializers.
			v.builder.endRule()
		}
	})
}

func (v *SourceVisitor) visitConstructorInitializers(node *ast.ConstructorDeclaration) {
	initializers := node.Initializers().Slice()
	parameters := node.Parameters().Parameters().Slice()
	hasTrailingComma := HasCommaAfterIterable(parameters)

	if hasTrailingComma {
		// Since the ")", "])", or "})" on the preceding line doesn't take up
		// much space, it looks weird to move the ":" onto it's own line. Instead,
		// keep it and the first initializer on the current line but add enough
		// space before it to line it up with any subsequent initializers.
		//
		//     Foo(
		//       parameter,
		//     )   : field = value,
		//           super();
		v.space()
		if len(initializers) > 1 {
			padding := "  "
			if last := parameters[len(parameters)-1]; last.IsNamed() || last.IsOptionalPositional() {
				padding = " "
			}
			v.writeText(padding, node.Separator())
		}

		// ":".
		v.token(node.Separator())
		v.space()

		v.builder.indent(6)
	} else {
		// Shift the itself ":" forward.
		v.builder.indent(shortIndentConstructorInitializer)

		// If the parameters or initializers split, put the ":" on its own line.
		v.split()

		// ":".
		v.token(node.Separator())
		v.space()

		// Try to line up the initializers with the first one that follows the ":"
		//
		//     Foo(notTrailing)
		//         : initializer = value,
		//           super(); // +2 from previous line.
		//
		//     Foo(
		//       trailing,
		//     ) : initializer = value,
		//         super(); // +4 from previous line.
		//
		// This doesn't work if there is a trailing comma in an optional
		// parameter, but we don't want to do a weird +5 alignment:
		//
		//     Foo({
		//       trailing,
		//     }) : initializer = value,
		//         super(); // Doesn't quite line up. :(
		v.builder.indent(2)
	}

	for i, initializer := range initializers {
		if i > 0 {
			// Preceding comma.
			v.token(initializer.BeginToken().Previous)
			v.newline()
		}

		v.visit(initializer)
	}

	v.builder.unindent()
	if !hasTrailingComma {
		v.builder.unindent()
	}
}

// visitConstructorInvocation visits a redirecting or super constructor invocation.
func (v *SourceVisitor) visitConstructorInvocation(keyword, period *scanner.Token, name *ast.SimpleIdentifier, argumentList *ast.ArgumentList) {
	v.builder.startSpan(CostNormal)

	v.token(keyword)
	v.token(period)
	if name != nil {
		v.visit(name)
	}
	v.visit(argumentList)

	v.builder.endSpan()
}

func (v *SourceVisitor) visitDoStatement(node *ast.DoStatement) {
	v.nestExpression()
	v.token(node.DoKeyword())
	v.space()
	v.builder.unnest(false)
	v.visit(node.Body())

	v.nestExpression()
	v.space()
	v.token(node.WhileKeyword())
	v.space()
	v.token(node.LeftParenthesis())
	v.soloZeroSplit()
	v.visit(node.Condition())
	v.token(node.RightParenthesis())
	v.token(node.Semicolon())
	v.unnest()
}

func (v *SourceVisitor) visitEnumConstantDeclaration(node *ast.EnumConstantDeclaration) {
	v.visitMetadata(node.Metadata())
	v.token(node.Name())

	if arguments := node.Arguments(); arguments != nil {
		v.nestExpression()
		v.visitTypeArguments(arguments.TypeArguments())

		if constructor := arguments.ConstructorSelector(); constructor != nil {
			v.token(constructor.Period())
			v.visit(constructor.Name())
		}

		v.visitArgumentList(arguments.ArgumentList(), false)
		v.unnest()
	}
}

func (v *SourceVisitor) visitEnumDeclaration(node *ast.EnumDeclaration) {
	v.visitMetadata(node.Metadata())

	v.nestExpression()
	v.token(node.EnumKeyword())
	v.space()
	v.visit(node.NamePart())
	v.visitClauses(node.WithClause(), node.ImplementsClause())

	if _, ok := node.Body().(*ast.EmptyEnumBody); !ok {
		v.space()
	}
	v.unnest()

	v.visit(node.Body())
}

func (v *SourceVisitor) visitExpressionFunctionBody(node *ast.ExpressionFunctionBody) {
	// Space after the parameter list.
	v.space()

	// The "async" or "sync" keyword and "*".
	v.token(node.Keyword())
	v.token(node.Star())
	if node.Keyword() != nil || node.Star() != nil {
		v.space()
	}

	// Try to keep the "(...) => " with the start of the body for anonymous
	// functions.
	isFunctionExpressionBody := IsFunctionExpressionBody(node)
	if isFunctionExpressionBody {
		v.builder.startSpan(CostNormal)
	}

	v.token(node.FunctionDefinition()) // "=>".

	// Split after the "=>", using the rule created before the parameters
	// by visitFunctionBody.
	v.split()

	// If the body is a binary operator expression, then we want to force the
	// split at `=>` if the operators split. See visitBinaryExpression.
	_, isBinary := node.Expression().(*ast.BinaryExpression)
	if !isBinary {
		v.builder.endRule()
	}

	if isFunctionExpressionBody {
		v.builder.endSpan()
	}

	// If this function invocation appears in an argument list with trailing
	// comma, don't add extra nesting to preserve normal indentation.
	isArgWithTrailingComma := false
	if parent, ok := node.Parent().(*ast.FunctionExpression); ok {
		isArgWithTrailingComma = IsTrailingCommaArgument(parent)
	}

	if !isArgWithTrailingComma {
		v.builder.startBlockArgumentNesting()
	}
	v.builder.startSpan(CostNormal)
	v.visit(node.Expression())
	v.builder.endSpan()
	if !isArgWithTrailingComma {
		v.builder.endBlockArgumentNesting()
	}

	if isBinary {
		v.builder.endRule()
	}

	v.token(node.Semicolon())
}

func (v *SourceVisitor) visitExtensionDeclaration(node *ast.ExtensionDeclaration) {
	v.visitMetadata(node.Metadata())

	v.nestExpression()
	v.token(node.ExtensionKeyword())

	// Don't put a space after `extension` if the extension is unnamed. That
	// way, generic unnamed extensions format like `extension<T> on ...`.
	v.tokenAfterSpace(node.Name())

	v.visitTypeParameters(node.TypeParameters())
	if onClause := node.OnClause(); onClause != nil {
		v.soloSplit(CostNormal)
		v.token(onClause.OnKeyword())
		v.space()
		v.visit(onClause.ExtendedType())
	}
	v.spaceBeforeClassBody(node.Body())
	v.unnest()

	v.visit(node.Body())
}

func (v *SourceVisitor) visitExtensionTypeDeclaration(node *ast.ExtensionTypeDeclaration) {
	v.visitMetadata(node.Metadata())

	v.nestExpression()
	v.token(node.ExtensionKeyword())
	v.space()
	v.token(node.TypeKeyword())

	v.space()
	// dart_style 3.1.4 nested typeParameters and representation under the type name.
	if pcd, ok := node.NamePart().(*ast.PrimaryConstructorDeclaration); ok && sdkver.Before(3, 12, 0) {
		v.modifier(pcd.ConstKeyword())
		v.token(pcd.TypeName())
		v.nestExpression()
		v.visitTypeParameters(pcd.TypeParameters())
		if pcd.ConstructorName() != nil {
			v.visit(pcd.ConstructorName())
		}
		params := pcd.FormalParameters()
		if params.Parameters().Len() == 1 {
			if rep, ok := params.Parameters().At(0).(*ast.RegularFormalParameter); ok && rep.FunctionTypedSuffix() == nil {
				v.token(params.LeftParenthesis())
				rule := v.memory.NewPositionalRule(nil, 1, 0, 0)
				v.builder.startRule(rule)
				rule.beforeArgument(v.zeroSplit())
				v.builder.startBlockArgumentNesting()
				v.builder.startSpan(CostNormal)
				v.visitParameterMetadata(rep.Metadata(), func() {
					v.builder.startLazyRule(v.memory.NewRule(CostParameterType))
					v.nestExpression()
					v.visit(rep.Type())
					v.separatorBetweenTypeAndVariable(rep.Type(), false)
					v.token(rep.Name())
					v.unnest()
					v.builder.endRule()
				})
				v.builder.endBlockArgumentNesting()
				v.builder.endSpan()
				v.builder.endRule()
				v.token(params.RightParenthesis())
			} else {
				v.visitFormalParameterList(params, false)
			}
		} else {
			v.visitFormalParameterList(params, false)
		}
		v.unnest()
	} else {
		v.visit(node.NamePart())
	}

	v.visitClauses(nil, node.ImplementsClause())

	v.spaceBeforeClassBody(node.Body())
	v.unnest()

	v.visit(node.Body())
}

func (v *SourceVisitor) visitFieldFormalParameter(node *ast.FieldFormalParameter) {
	v.visitParameterMetadata(node.Metadata(), func() {
		v.beginFormalParameter(node)
		v.modifier(node.ConstFinalOrVarKeyword())
		v.visit(node.Type())
		v.separatorBetweenTypeAndVariable(node.Type(), false)
		v.token(node.ThisKeyword())
		v.token(node.Period())
		v.token(node.Name())
		v.visitFunctionTypedSuffix(node.FunctionTypedSuffix())
		v.endFormalParameter()
		if node.DefaultClause() != nil {
			v.visit(node.DefaultClause())
		}
	})
}

func (v *SourceVisitor) visitSuperFormalParameter(node *ast.SuperFormalParameter) {
	v.visitParameterMetadata(node.Metadata(), func() {
		v.beginFormalParameter(node)
		v.modifier(node.ConstFinalOrVarKeyword())
		if node.Type() != nil {
			v.visit(node.Type())
			v.split()
		}
		v.token(node.SuperKeyword())
		v.token(node.Period())
		v.token(node.Name())
		v.visitFunctionTypedSuffix(node.FunctionTypedSuffix())
		v.endFormalParameter()
		if node.DefaultClause() != nil {
			v.visit(node.DefaultClause())
		}
	})
}

// visitFunctionTypedSuffix visits the function type of a field or super parameter.
func (v *SourceVisitor) visitFunctionTypedSuffix(suffix *ast.FunctionTypedFormalParameterSuffix) {
	if suffix != nil {
		v.visitTypeParameters(suffix.TypeParameters())
		v.visit(suffix.FormalParameters())
		v.token(suffix.Question())
	}
}

func (v *SourceVisitor) visitFormalParameterDefaultClause(node *ast.FormalParameterDefaultClause) {
	v.builder.startSpan(CostNormal)
	v.nestExpression()

	// The '=' separator is preceded by a space, ":" is not.
	if node.Separator().Type == scanner.TokenTypeEq {
		v.space()
	}
	v.token(node.Separator())

	v.soloSplit(assignmentCost(node.Value()))
	v.visit(node.Value())

	v.unnest()
	v.builder.endSpan()
}

func (v *SourceVisitor) visitFormalParameterList(node *ast.FormalParameterList, nestExpression bool) {
	parameters := node.Parameters().Slice()

	// Corner case: empty parameter lists.
	if len(parameters) == 0 {
		v.visitEmptyParentheses(node.LeftParenthesis(), node.RightParenthesis())
		return
	}

	// If the parameter list has a trailing comma, format it like a collection
	// literal where each parameter goes on its own line, they are indented +2,
	// and the ")" ends up on its own line.
	if HasCommaAfterIterable(parameters) {
		v.visitTrailingCommaParameterList(node)
		return
	}

	var requiredParams, optionalParams []ast.FormalParameter
	for _, param := range parameters {
		if param.IsNamed() || param.IsOptionalPositional() {
			optionalParams = append(optionalParams, param)
		} else {
			requiredParams = append(requiredParams, param)
		}
	}

	if nestExpression {
		v.nestExpression()
	}
	v.token(node.LeftParenthesis())

	var rule *Rule
	if len(requiredParams) != 0 {
		rule = v.memory.NewPositionalRule(nil, len(requiredParams), 0, 0)

		v.builder.startRule(rule)
		if IsFunctionExpressionBody(node) {
			// Don't allow splitting before the first argument (i.e. right after
			// the bare "(" in a lambda. Instead, just stuff a nil chunk in there
			// to avoid confusing the arg rule.
			rule.beforeArgument(nil)
		} else {
			// Split before the first argument.
			rule.beforeArgument(v.zeroSplit())
		}

		// Make sure record and function type parameter lists are indented.
		v.builder.startBlockArgumentNesting()
		v.builder.startSpan(CostNormal)

		for i, param := range requiredParams {
			v.visit(param)
			v.writeCommaAfter(param)

			if i != len(requiredParams)-1 {
				rule.beforeArgument(v.split())
			}
		}

		v.builder.endBlockArgumentNesting()
		v.builder.endSpan()
		v.builder.endRule()
	}

	if len(optionalParams) != 0 {
		namedRule := v.memory.NewNamedRule(nil, 0, 0)
		if rule != nil {
			rule.addNamedArgsConstraints(namedRule)
		}

		v.builder.startRule(namedRule)

		// Make sure multi-line default values, record types, and inner function
		// types are indented.
		v.builder.startBlockArgumentNesting()

		namedRule.beforeArgument(v.builder.split(true, len(requiredParams) != 0))

		// "[" or "{" for optional parameters.
		v.token(node.LeftDelimiter())

		for i, param := range optionalParams {
			v.visit(param)
			v.writeCommaAfter(param)

			if i != len(optionalParams)-1 {
				namedRule.beforeArgument(v.split())
			}
		}

		v.builder.endBlockArgumentNesting()
		v.builder.endRule()

		// "]" or "}" for optional parameters.
		v.token(node.RightDelimiter())
	}

	v.token(node.RightParenthesis())
	if nestExpression {
		v.unnest()
	}
}

func (v *SourceVisitor) visitForElement(node *ast.ForElement) {
	// Treat a spread of a collection literal like a block in a for statement
	// and don't split after the for parts.
	isSpreadBody := IsSpreadCollection(node.Body())

	v.nestExpression()
	v.modifier(node.AwaitKeyword())
	v.token(node.ForKeyword())
	v.space()
	v.token(node.LeftParenthesis())

	// Start the body rule so that if the parts split, the body does too.
	v.startRule()

	// The rule for the parts.
	v.startRule()
	v.visit(node.ForLoopParts())
	v.token(node.RightParenthesis())
	v.builder.endRule()
	v.unnest()

	v.builder.nestExpression(shortIndentBlock, true)

	if isSpreadBody {
		v.space()
	} else {
		v.split()

		// If the body is a non-spread collection or lambda, indent it.
		v.builder.startBlockArgumentNesting()
	}

	v.visit(node.Body())

	if !isSpreadBody {
		v.builder.endBlockArgumentNesting()
	}
	v.unnest()

	// If a control flow element is nested inside another, force the outer one
	// to split.
	if IsControlFlowElement(node.Body()) {
		v.builder.forceRules()
	}

	v.builder.endRule()
}

func (v *SourceVisitor) visitForStatement(node *ast.ForStatement) {
	v.nestExpression()
	v.modifier(node.AwaitKeyword())
	v.token(node.ForKeyword())
	v.space()
	v.token(node.LeftParenthesis())

	v.startRule()

	v.visit(node.ForLoopParts())

	v.token(node.RightParenthesis())
	v.builder.endRule()
	v.unnest()

	v.visitLoopBody(node.Body())
}

func (v *SourceVisitor) visitForEachPartsFromIn(node ast.ForEachParts) {
	v.soloSplit(CostNormal)
	v.token(node.InKeyword())
	v.space()
	v.visit(node.Iterable())
}

func (v *SourceVisitor) visitForPartsWithDeclarations(node *ast.ForPartsWithDeclarations) {
	// Nest split variables more so they aren't at the same level
	// as the rest of the loop clauses.
	v.nestExpression()

	// Allow the variables to stay unsplit even if the clauses split.
	v.startRule()

	declaration := node.Variables()
	visitNodes(v, declaration.Metadata().Slice(), nil, v.splitFunc, v.splitFunc)
	v.modifier(declaration.Keyword())
	if declaration.Type() != nil {
		v.visit(declaration.Type())
		v.space()
	}

	visitCommaSeparatedNodes(v, declaration.Variables().Slice(), v.splitFunc)

	v.builder.endRule()
	v.unnest()

	v.visitForPartsFromLeftSeparator(node)
}

func (v *SourceVisitor) visitForPartsWithPattern(node *ast.ForPartsWithPattern) {
	v.builder.startBlockArgumentNesting()
	v.nestExpression()

	declaration := node.Variables()
	visitNodes(v, declaration.Metadata().Slice(), nil, v.splitFunc, v.splitFunc)
	v.token(declaration.Keyword())
	v.space()
	v.visit(declaration.Pattern())
	v.visitAssignment(declaration.Equals(), declaration.Expression(), false)

	v.unnest()
	v.builder.endBlockArgumentNesting()

	v.visitForPartsFromLeftSeparator(node)
}

func (v *SourceVisitor) visitForPartsFromLeftSeparator(node ast.ForParts) {
	v.token(node.LeftSeparator())

	// The condition clause.
	if node.Condition() != nil {
		v.split()
	}
	v.visit(node.Condition())
	v.token(node.RightSeparator())

	// The update clause.
	if !node.Updaters().IsEmpty() {
		v.split()

		// Allow the updates to stay unsplit even if the clauses split.
		v.startRule()

		visitCommaSeparatedNodes(v, node.Updaters().Slice(), v.splitFunc)

		v.builder.endRule()
	}
}

func (v *SourceVisitor) visitGenericTypeAlias(node *ast.GenericTypeAlias) {
	v.visitMetadata(node.Metadata())
	v.simpleStatement(node.Semicolon(), func() {
		v.token(node.TypedefKeyword())
		v.space()

		// If the typedef's type parameters split, split after the "=" too,
		// mainly to ensure the function's type parameters and parameters get
		// end up on successive lines with the same indentation.
		v.startRule()

		v.token(node.Name())
		v.visitTypeParameters(node.TypeParameters())
		v.split()
		v.token(node.Equals())

		v.builder.endRule()

		v.space()
		v.visit(node.Type())
	})
}

func (v *SourceVisitor) visitIfElement(node *ast.IfElement) {
	// Treat a chain of if-else elements as a single unit so that we don't
	// unnecessarily indent each subsequent section of the chain.
	ifElements := []*ast.IfElement{node}
	for {
		next, ok := ifElements[len(ifElements)-1].ElseElement().(*ast.IfElement)
		if !ok {
			break
		}
		ifElements = append(ifElements, next)
	}

	// If the body of the then or else branch is a spread of a collection
	// literal, then we want to format those collections more like blocks than
	// like standalone objects. In particular, if both the then and else branch
	// are spread collection literals, we want to ensure that they both split
	// if either splits. So this:
	//
	//     [
	//       if (condition) ...[
	//         thenClause
	//       ] else ...[
	//         elseClause
	//       ]
	//     ]
	//
	// And not something like this:
	//
	//     [
	//       if (condition) ...[
	//         thenClause
	//       ] else ...[elseClause]
	//     ]
	//
	// To do that, if we see that either clause is a spread collection, we
	// create a single rule and force both collections to use it.
	spreadRule := v.memory.NewRule(CostNormal)
	for _, element := range ifElements {
		if bracket := SpreadCollectionBracket(element.ThenElement()); bracket != nil {
			v.beforeBlock(bracket, spreadRule, nil)
		}
	}

	// The final trailing else, if there is one.
	lastElse := ifElements[len(ifElements)-1].ElseElement()
	if lastElse != nil {
		if bracket := SpreadCollectionBracket(lastElse); bracket != nil {
			v.beforeBlock(bracket, spreadRule, nil)
		}
	}

	visitChild := func(child ast.CollectionElement) {
		v.builder.nestExpression(2, true)

		// Treat a spread of a collection literal like a block in an if statement
		// and don't split after the "else".
		isSpread := IsSpreadCollection(child)
		if isSpread {
			v.space()
		} else {
			v.split()

			// If the then clause is a non-spread collection or lambda, make sure
			// the body is indented.
			v.builder.startBlockArgumentNesting()
		}

		v.visit(child)

		if !isSpread {
			v.builder.endBlockArgumentNesting()
		}
		v.unnest()
	}

	// Wrap the whole thing in a single rule. If a split happens inside the
	// condition or the then clause, we want the then and else clauses to split.
	v.startLazyRule()

	hasInnerControlFlow := false
	for i, element := range ifElements {
		v.visitIfCondition(element.IfKeyword(), element.LeftParenthesis(), element.Expression(), element.CaseClause(), element.RightParenthesis())

		visitChild(element.ThenElement())
		if IsControlFlowElement(element.ThenElement()) {
			hasInnerControlFlow = true
		}

		// Handle this element's "else" keyword and prepare to write the element,
		// but don't write it. It will either be the next element in ifElements
		// or the final else element handled after the loop.
		if element.ElseElement() != nil {
			if IsSpreadCollection(element.ThenElement()) {
				v.space()
			} else {
				v.split()
			}

			v.token(element.ElseKeyword())

			// If there is another if element in the chain, put a space between
			// it and this "else".
			if i != len(ifElements)-1 {
				v.space()
			}
		}
	}

	// Handle the final trailing else if there is one.
	if lastElse != nil {
		visitChild(lastElse)

		if IsControlFlowElement(lastElse) {
			hasInnerControlFlow = true
		}
	}

	// If a control flow element is nested inside another, force the outer one
	// to split.
	if hasInnerControlFlow {
		v.builder.forceRules()
	}
	v.builder.endRule()
}

func (v *SourceVisitor) visitIfStatement(node *ast.IfStatement) {
	v.visitIfCondition(node.IfKeyword(), node.LeftParenthesis(), node.Expression(), node.CaseClause(), node.RightParenthesis())

	visitClause := func(clause ast.Statement) {
		switch clause.(type) {
		case *ast.Block, *ast.IfStatement:
			v.space()
			v.visit(clause)
		default:
			// Allow splitting in a statement-bodied if even though it's against
			// the style guide. Since we can't fix the code itself to follow the
			// style guide, we should at least format it as well as we can.
			v.builder.indent(shortIndentBlock)
			v.startRule()

			// If there is an else clause, always split before both the then and
			// else statements.
			if node.ElseStatement() != nil {
				v.newline()
			} else {
				v.builder.split(false, true)
			}

			v.visit(clause)

			v.builder.endRule()
			v.builder.unindent()
		}
	}

	visitClause(node.ThenStatement())

	if node.ElseStatement() != nil {
		if _, ok := node.ThenStatement().(*ast.Block); ok {
			v.space()
		} else {
			// Corner case where an else follows a single-statement then clause.
			// This is against the style guide, but we still need to handle it. If
			// it happens, put the else on the next line.
			v.newline()
		}

		v.token(node.ElseKeyword())
		visitClause(node.ElseStatement())
	}
}

func (v *SourceVisitor) visitImportDirective(node *ast.ImportDirective) {
	v.visitDirectiveMetadata(node)
	v.simpleStatement(node.Semicolon(), func() {
		v.token(node.ImportKeyword())
		v.space()
		v.visit(node.Uri())

		v.visitConfigurations(node.Configurations())

		if node.AsKeyword() != nil {
			v.soloSplit(CostNormal)
			v.modifier(node.DeferredKeyword())
			v.token(node.AsKeyword())
			v.space()
			v.visit(node.Prefix())
		}

		v.visitCombinators(node.Combinators())
	})
}

// finishIndexExpression visits the index part of node, excluding the target.
//
// Called by CallChainVisitor to handle index expressions in the middle of call chains.
func (v *SourceVisitor) finishIndexExpression(node *ast.IndexExpression) {
	if _, ok := node.Target().(*ast.IndexExpression); ok {
		// Edge case: On a chain of [] accesses, allow splitting between them.
		// Produces nicer output in cases like:
		//
		//     someJson['property']['property']['property']['property']...
		v.soloZeroSplit()
	}

	v.builder.startSpan(CostIndex)
	v.token(node.Question())
	v.token(node.LeftBracket())
	v.soloZeroSplit()
	v.visit(node.Index())
	v.token(node.RightBracket())
	v.builder.endSpan()
}

func (v *SourceVisitor) visitInstanceCreationExpression(node *ast.InstanceCreationExpression) {
	v.builder.startSpan(CostNormal)

	v.modifier(node.Keyword())
	v.builder.startSpan(CostConstructorName)

	// Start the expression nesting for the argument list here, in case this
	// is a generic constructor with type arguments. If it is, we need the type
	// arguments to be nested too so they get indented past the arguments.
	v.nestExpression()
	v.visit(node.ConstructorName())

	v.builder.endSpan()
	v.visitArgumentList(node.ArgumentList(), false)
	v.builder.endSpan()

	v.unnest()
}

// visitMapEntry visits a map literal or pattern entry.
func (v *SourceVisitor) visitMapEntry(key ast.Expression, separator *scanner.Token, value ast.Node) {
	v.nestExpression()
	v.visit(key)
	v.token(separator)
	v.soloSplit(CostNormal)
	v.visit(value)
	v.unnest()
}

func (v *SourceVisitor) visitMethodInvocation(node *ast.MethodInvocation) {
	// If there's no target, this is a "bare" function call like "foo(1, 2)",
	// or a section in a cascade.
	//
	// If it looks like a constructor or static call, we want to keep the
	// target and method together instead of including the method in the
	// subsequent method chain. When this happens, it's important that this
	// code here has the same rules as in visitInstanceCreationExpression.
	//
	// That ensures that the way some code is formatted is not affected by the
	// presence or absence of `new`/`const`.
	if node.Target() == nil || LooksLikeStaticCall(node) {
		// Try to keep the entire method invocation one line.
		v.nestExpression()
		v.builder.startSpan(CostNormal)

		if node.Target() != nil {
			v.builder.startSpan(CostConstructorName)
			v.visit(node.Target())
			v.soloZeroSplit()
		}

		// If target is nil, this will be `..` for a cascade.
		v.token(node.Operator())
		v.visit(node.MethodName())

		if node.Target() != nil {
			v.builder.endSpan()
		}

		v.nestExpression()
		v.visitTypeArguments(node.TypeArguments())
		v.visitArgumentList(node.ArgumentList(), false)
		v.unnest()

		v.builder.endSpan()
		v.unnest()
		return
	}

	v.visitCallChain(node)
}

func (v *SourceVisitor) visitMixinDeclaration(node *ast.MixinDeclaration) {
	v.visitMetadata(node.Metadata())

	v.nestExpression()
	v.modifier(node.BaseKeyword())
	v.token(node.MixinKeyword())
	v.space()
	v.token(node.Name())
	v.visitTypeParameters(node.TypeParameters())

	// If there is only a single superclass constraint, format it like an
	// "extends" in a class.
	onClause := node.OnClause()
	if onClause != nil && onClause.SuperclassConstraints().Len() == 1 {
		v.soloSplit(CostNormal)
		v.token(onClause.OnKeyword())
		v.space()
		v.visit(onClause.SuperclassConstraints().First())
	}

	v.builder.startRule(v.memory.NewCombinatorRule())

	// If there are multiple superclass constraints, format them like the
	// "implements" clause.
	if onClause != nil && onClause.SuperclassConstraints().Len() > 1 {
		v.visit(onClause)
	}

	if node.ImplementsClause() != nil {
		v.visit(node.ImplementsClause())
	}
	v.builder.endRule()

	v.spaceBeforeClassBody(node.Body())
	v.unnest()

	v.visit(node.Body())
}

func (v *SourceVisitor) visitNamedType(node *ast.NamedType) {
	if importPrefix := node.ImportPrefix(); importPrefix != nil {
		v.builder.startSpan(CostNormal)
		v.token(importPrefix.Name())
		v.soloZeroSplit()
		v.token(importPrefix.Period())
		v.token(node.Name())
		v.builder.endSpan()
	} else {
		v.token(node.Name())
	}

	v.visitTypeArguments(node.TypeArguments())
	v.token(node.Question())
}

func (v *SourceVisitor) visitPatternField(node *ast.PatternField) {
	if fieldName := node.Name(); fieldName != nil {
		if fieldName.Name() != nil {
			v.visitNamedNode(fieldName.Name(), fieldName.Colon(), node.Pattern(), nil)
		} else {
			// Named field with inferred name, like:
			//
			//     var (:x) = (x: 1);
			v.token(fieldName.Colon())
			v.visit(node.Pattern())
		}
	} else {
		v.visit(node.Pattern())
	}
}

func (v *SourceVisitor) visitRecordTypeAnnotation(node *ast.RecordTypeAnnotation) {
	positionalFields := node.PositionalFields().Slice()
	namedFields := node.NamedFields()

	// Handle empty record types specially.
	if len(positionalFields) == 0 && namedFields == nil {
		v.visitEmptyParentheses(node.LeftParenthesis(), node.RightParenthesis())
		v.token(node.Question())
		return
	}

	v.token(node.LeftParenthesis())
	v.startRule()

	// If all parameters are named, put the "{" right after "(".
	if len(positionalFields) == 0 {
		v.token(namedFields.LeftBracket())
	}

	// Process the parameters as a separate set of chunks.
	v.builder = v.builder.startBlock(nil, true, false)

	// Write the positional fields.
	for i, field := range positionalFields {
		v.builder.split(false, i != 0)
		v.visit(field)
		v.writeCommaAfter(field)
	}

	// Then the named fields.
	firstClosingDelimiter := node.RightParenthesis()
	if namedFields != nil {
		if len(positionalFields) != 0 {
			v.space()
			v.token(namedFields.LeftBracket())
		}

		for i, field := range namedFields.Fields().Slice() {
			v.builder.split(false, i != 0)
			v.visit(field)
			v.writeCommaAfter(field)
		}

		firstClosingDelimiter = namedFields.RightBracket()
	}

	// Put comments before the closing ")" or "}" inside the block.
	if firstClosingDelimiter.PrecedingComments() != nil {
		v.newline()
		v.writePrecedingCommentsAndNewlines(firstClosingDelimiter)
	}

	// If there is a trailing comma, then force the record type to split. But
	// don't force if there is only a single positional element because then
	// the trailing comma is actually mandatory.
	var force bool
	if namedFields == nil {
		force = len(positionalFields) > 1 && HasCommaAfterIterable(positionalFields)
	} else {
		force = HasCommaAfter(namedFields.Fields().Last())
	}

	v.builder = v.builder.endBlock(force)
	v.builder.endRule()

	// Now write the delimiter(s) themselves.
	v.writeText(firstClosingDelimiter.Lexeme(), firstClosingDelimiter)
	if namedFields != nil {
		v.token(node.RightParenthesis())
	}

	v.token(node.Question())
}

func (v *SourceVisitor) visitRegularFormalParameter(node *ast.RegularFormalParameter) {
	v.visitParameterMetadata(node.Metadata(), func() {
		if suffix := node.FunctionTypedSuffix(); suffix != nil {
			v.modifier(node.RequiredKeyword())
			v.modifier(node.CovariantKeyword())
			if node.Type() != nil {
				v.visit(node.Type())
				v.space()
			}
			// Try to keep the function's parameters with its name.
			v.builder.startSpan(CostNormal)
			v.token(node.Name())
			v.visitParameterSignature(suffix.TypeParameters(), suffix.FormalParameters())
			v.token(suffix.Question())
			v.builder.endSpan()
		} else {
			v.beginFormalParameter(node)

			v.modifier(node.ConstFinalOrVarKeyword())

			v.visit(node.Type())
			if node.Name() != nil {
				v.separatorBetweenTypeAndVariable(node.Type(), false)
			}
			v.token(node.Name())

			v.endFormalParameter()
		}
		if node.DefaultClause() != nil {
			v.visit(node.DefaultClause())
		}
	})
}

func (v *SourceVisitor) visitSwitchExpression(node *ast.SwitchExpression) {
	cases := node.Cases().Slice()
	if !CanSplit(cases, node.RightBracket()) {
		// Don't allow splitting an empty switch expression.
		v.visitSwitchValue(node.SwitchKeyword(), node.LeftParenthesis(), node.Expression(), node.RightParenthesis())
		v.token(node.LeftBracket())
		v.token(node.RightBracket())
		return
	}

	// Start the rule for splitting between the cases before the value. That
	// way, if the value expression splits, the cases do too. Avoids:
	//
	//     switch ([
	//        element,
	//     ]) { inline => caseBody };
	v.startRule()

	v.visitSwitchValue(node.SwitchKeyword(), node.LeftParenthesis(), node.Expression(), node.RightParenthesis())

	v.token(node.LeftBracket())
	v.builder = v.builder.startBlock(nil, true, len(cases) != 0)

	visitCommaSeparatedNodes(v, cases, v.splitFunc)

	hasTrailingComma := HasCommaAfterIterable(cases)

	// If there is a line comment at the end of a case, make sure the switch
	// expression splits.
	forceSplit := ContainsLineComments(cases, node.RightBracket())

	v.endBody(node.RightBracket(), hasTrailingComma || forceSplit)
}

func (v *SourceVisitor) visitSwitchExpressionCase(node *ast.SwitchExpressionCase) {
	// If the pattern is a series of `||` patterns, then flatten them out and
	// format them like empty cases with fallthrough in a switch statement
	// instead of like a single indented binary pattern. Prefer:
	//
	//   e = switch (obj) {
	//     constant1 ||
	//     constant2 ||
	//     constant3 =>
	//       body
	//   };
	//
	// Instead of:
	//
	//   e = switch (obj) {
	//     constant1 ||
	//        constant2 ||
	//        constant3 =>
	//       body
	//   };
	var orBranches []ast.DartPattern
	var orTokens []*scanner.Token

	var flattenOr func(ast.DartPattern)
	flattenOr = func(e ast.DartPattern) {
		if or, ok := e.(*ast.LogicalOrPattern); ok {
			flattenOr(or.LeftOperand())
			orTokens = append(orTokens, or.Operator())
			flattenOr(or.RightOperand())
		} else {
			orBranches = append(orBranches, e)
		}
	}

	flattenOr(node.GuardedPattern().Pattern())

	// Wrap the rule for splitting after "=>" around the pattern so that a
	// split in the pattern forces the expression to move to the next line too.
	v.startLazyRule()

	// Write the "||" operands up to the last one.
	for i, operator := range orTokens {
		// Note that orBranches will always have one more element than orTokens.
		v.visit(orBranches[i])
		v.space()
		v.token(operator)
		v.split()
	}

	// Wrap the expression's nesting around the final pattern so that a split in
	// the pattern is indented farther then the body expression. Used +2 indent
	// because switch expressions are block-like, similar to how we split the
	// bodies of if and for elements in collections.
	v.builder.nestExpression(shortIndentBlock, false)

	whenClause := node.GuardedPattern().WhenClause()
	if whenClause != nil {
		// Wrap the when clause rule around the pattern so that if the pattern
		// splits then we split before "when" too.
		v.startLazyRule()
		v.builder.nestExpression(shortIndentBlock, false)
	}

	// Write the last pattern in the "||" chain. If the case pattern isn't an
	// "||" pattern at all, this writes the one pattern.
	v.visit(orBranches[len(orBranches)-1])

	if whenClause != nil {
		v.split()
		v.builder.startBlockArgumentNesting()
		v.visitWhenClause(whenClause)
		v.builder.endBlockArgumentNesting()
		v.unnest()
		v.builder.endRule()
	}

	v.space()
	v.token(node.Arrow())
	v.split()
	v.builder.endRule()

	v.builder.startBlockArgumentNesting()
	v.visit(node.Expression())
	v.builder.endBlockArgumentNesting()

	v.unnest()
}

func (v *SourceVisitor) visitSwitchStatement(node *ast.SwitchStatement) {
	v.visitSwitchValue(node.SwitchKeyword(), node.LeftParenthesis(), node.Expression(), node.RightParenthesis())
	v.beginBody(node.LeftBracket(), false)
	for _, member := range node.Members().Slice() {
		v.visitLabels(member.Labels())
		v.token(member.Keyword())

		switch member := member.(type) {
		case *ast.SwitchCase:
			v.space()
			v.visit(member.Expression())
		case *ast.SwitchPatternCase:
			v.space()
			pattern := member.GuardedPattern().Pattern()
			if whenClause := member.GuardedPattern().WhenClause(); whenClause == nil {
				v.builder.indent(shortIndentBlock)
				v.visit(pattern)
				v.builder.unindent()
			} else {
				// Wrap the when clause rule around the pattern so that if the pattern
				// splits then we split before "when" too.
				v.startRule()
				v.nestExpression()
				v.builder.startBlockArgumentNesting()
				v.visit(pattern)
				v.split()
				v.visitWhenClause(whenClause)
				v.builder.endBlockArgumentNesting()
				v.unnest()
				v.builder.endRule()
			}
		}

		v.token(member.Colon())

		if !member.Statements().IsEmpty() {
			v.builder.indent(shortIndentBlock)
			v.newline()
			visitNodes(v, member.Statements().Slice(), nil, v.oneOrTwoNewlinesFunc, nil)
			v.builder.unindent()
			v.oneOrTwoNewlines()
		} else {
			// Don't preserve blank lines between empty cases.
			v.newline()
		}
	}

	hasMembers := !node.Members().IsEmpty()
	if hasMembers {
		v.newline()
	}
	v.endBody(node.RightBracket(), hasMembers)
}

// visitSwitchValue visits the `switch (expr)` part of a switch statement or expression.
func (v *SourceVisitor) visitSwitchValue(switchKeyword, leftParenthesis *scanner.Token, value ast.Expression, rightParenthesis *scanner.Token) {
	v.nestExpression()
	v.token(switchKeyword)
	v.space()
	v.token(leftParenthesis)
	v.soloZeroSplit()
	v.visit(value)
	v.token(rightParenthesis)
	v.space()
	v.unnest()
}

func (v *SourceVisitor) visitVariableDeclarationList(node *ast.VariableDeclarationList) {
	v.visitMetadata(node.Metadata())

	// Allow but try to avoid splitting between the type and name.
	v.builder.startSpan(CostNormal)

	v.modifier(node.LateKeyword())
	v.modifier(node.Keyword())
	v.visit(node.Type())
	v.separatorBetweenTypeAndVariable(node.Type(), true)

	v.builder.endSpan()

	// Use a single rule for all of the variables. If there are multiple
	// declarations, we will try to keep them all on one line. If that isn't
	// possible, we split after *every* declaration so that each is on its own
	// line.
	v.startRule()

	// If there are multiple declarations split across lines, then we want any
	// blocks in the initializers to indent past the variables.
	multiple := node.Variables().Len() > 1
	if multiple {
		v.builder.startBlockArgumentNesting()
	}

	visitCommaSeparatedNodes(v, node.Variables().Slice(), v.splitFunc)

	if multiple {
		v.builder.endBlockArgumentNesting()
	}

	v.builder.endRule()
}

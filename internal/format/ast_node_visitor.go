// Port of front_end/ast_node_visitor.dart.
package format

import (
	"fmt"

	"github.com/codenameakshay/dartgo/internal/ast"
	"github.com/codenameakshay/dartgo/internal/scanner"
	"github.com/codenameakshay/dartgo/internal/sdkver"
)

// AstNodeVisitor visits every token of the AST and produces a tree of Pieces
// that corresponds to it and contains every token and comment in the original
// source.
//
// Functionality is divided into a couple of mixins, one for each area. This
// type contains only shared state and the visitor methods for the AST; the
// PieceFactory methods live in piece_factory.go.
type AstNodeVisitor struct {
	Style    *FormattingStyle
	Pieces   *PieceWriter
	Comments *CommentWriter

	// parentContext is the context set by the surrounding AstNode when visiting
	// a child, or NodeContextNone if the parent node doesn't set a context.
	parentContext NodeContext

	// Contents is PieceFactory's `_contents`.
	Contents *ExpressionContents
}

// ParentContext is the context set by the surrounding AstNode when visiting a
// child, or NodeContextNone if the parent node doesn't set a context.
func (v *AstNodeVisitor) ParentContext() NodeContext { return v.parentContext }

// NewAstNodeVisitor creates a new visitor that will be called to visit the code
// in source.
func NewAstNodeVisitor(style *FormattingStyle, lineInfo *LineInfo, source *SourceCode) *AstNodeVisitor {
	comments := NewCommentWriter(lineInfo)
	pieces := NewPieceWriter(source, comments)
	v := &AstNodeVisitor{
		Style:         style,
		Pieces:        pieces,
		Comments:      comments,
		parentContext: NodeContextNone,
		Contents:      NewExpressionContents(),
	}
	pieces.BindVisitor(v)
	return v
}

// Run visits node and returns the formatted result.
//
// This is the only method that should be called externally. Everything else is
// effectively private.
func (v *AstNodeVisitor) Run(source *SourceCode, node ast.Node) *SourceCode {
	// Always treat the code being formatted as contained in a sequence, even if
	// we aren't formatting an entire compilation unit. That way, comments before
	// and after the node are handled properly.
	sequence := NewSequenceBuilder(v)

	if unit, ok := node.(*ast.CompilationUnit); ok {
		if scriptTag := unit.ScriptTag(); scriptTag != nil {
			sequence.Visit(scriptTag, IndentNone, false)
			sequence.AddBlank()
		}

		// Put a blank line between the library tag and the other directives.
		directives := unit.Directives().Slice()
		if len(directives) != 0 {
			if _, ok := directives[0].(*ast.LibraryDirective); ok {
				sequence.Visit(directives[0], IndentNone, false)
				sequence.AddBlank()
				directives = directives[1:]
			}
		}

		precedingSection := DirectiveSectionNone
		for _, directive := range directives {
			// Separate sections of different import categories with blank lines.
			needsBlank := false
			if v.Style.SeparateDirectiveSections() {
				section := DirectiveSectionParse(directive)
				if section != DirectiveSectionNone &&
					precedingSection != DirectiveSectionNone &&
					section != precedingSection {
					needsBlank = true
				}

				precedingSection = section
			}

			sequence.Visit(directive, IndentNone, needsBlank)
		}

		// Add a blank line between directives and declarations.
		sequence.AddBlank()

		needsBlank := false
		for _, declaration := range unit.Declarations().Slice() {
			// "Type" declarations that have braced bodies are surrounded by blank
			// lines.
			addBlankLines := false
			switch d := declaration.(type) {
			case *ast.ClassDeclaration:
				_, addBlankLines = d.Body().(*ast.BlockClassBody)
			case *ast.EnumDeclaration:
				_, addBlankLines = d.Body().(*ast.BlockEnumBody)
			case *ast.ExtensionDeclaration:
				_, addBlankLines = d.Body().(*ast.BlockClassBody)
			case *ast.ExtensionTypeDeclaration:
				if _, ok := d.Body().(*ast.BlockClassBody); ok && v.Style.BlankLineAroundMixinAndExtensionTypes() {
					addBlankLines = true
				}
			case *ast.MixinDeclaration:
				if _, ok := d.Body().(*ast.BlockClassBody); ok && v.Style.BlankLineAroundMixinAndExtensionTypes() {
					addBlankLines = true
				}
			}

			// dart_style 3.1.6 and older added blank lines directly before and after
			// declarations, which also added a blank before a trailing comment (#1644).
			if sdkver.Before(3, 13, 0) {
				if addBlankLines {
					sequence.AddBlank()
				}
				sequence.Visit(declaration, IndentNone, false)
				if addBlankLines || HasNonEmptyBody(declaration) {
					sequence.AddBlank()
				}
				continue
			}

			sequence.Visit(declaration, IndentNone, needsBlank || addBlankLines)

			// Add a blank line after type or function declarations with bodies.
			needsBlank = addBlankLines || HasNonEmptyBody(declaration)
		}
	} else {
		// Just formatting a single statement.
		sequence.Visit(node, IndentNone, false)
	}

	// Write any comments at the end of the code.
	sequence.AddCommentsBefore(node.EndToken().Next, IndentNone, false)

	unitPiece := sequence.Build(false)

	// Finish writing and return the complete result.
	return v.Pieces.Finish(v.Style, source, unitPiece)
}

// Visit dispatches to the VisitXxx method for node's type. Node types that the
// visitor does not override panic like ThrowingAstVisitor.
func (v *AstNodeVisitor) Visit(node ast.Node) {
	switch n := node.(type) {
	case *ast.AdjacentStrings:
		v.VisitAdjacentStrings(n)
	case *ast.Annotation:
		v.VisitAnnotation(n)
	case *ast.ArgumentList:
		v.VisitArgumentList(n)
	case *ast.AsExpression:
		v.VisitAsExpression(n)
	case *ast.AssertInitializer:
		v.VisitAssertInitializer(n)
	case *ast.AssertStatement:
		v.VisitAssertStatement(n)
	case *ast.AssignedVariablePattern:
		v.VisitAssignedVariablePattern(n)
	case *ast.AssignmentExpression:
		v.VisitAssignmentExpression(n)
	case *ast.AwaitExpression:
		v.VisitAwaitExpression(n)
	case *ast.BinaryExpression:
		v.VisitBinaryExpression(n)
	case *ast.Block:
		v.VisitBlock(n)
	case *ast.BlockFunctionBody:
		v.VisitBlockFunctionBody(n)
	case *ast.BooleanLiteral:
		v.VisitBooleanLiteral(n)
	case *ast.BreakStatement:
		v.VisitBreakStatement(n)
	case *ast.CascadeExpression:
		v.VisitCascadeExpression(n)
	case *ast.CastPattern:
		v.VisitCastPattern(n)
	case *ast.CatchClause:
		v.VisitCatchClause(n)
	case *ast.CatchClauseParameter:
		v.VisitCatchClauseParameter(n)
	case *ast.ClassDeclaration:
		v.VisitClassDeclaration(n)
	case *ast.ClassTypeAlias:
		v.VisitClassTypeAlias(n)
	case *ast.Comment:
		v.VisitComment(n)
	case *ast.CommentReference:
		v.VisitCommentReference(n)
	case *ast.CompilationUnit:
		v.VisitCompilationUnit(n)
	case *ast.ConditionalExpression:
		v.VisitConditionalExpression(n)
	case *ast.Configuration:
		v.VisitConfiguration(n)
	case *ast.ConstantPattern:
		v.VisitConstantPattern(n)
	case *ast.ConstructorDeclaration:
		v.VisitConstructorDeclaration(n)
	case *ast.ConstructorFieldInitializer:
		v.VisitConstructorFieldInitializer(n)
	case *ast.ConstructorName:
		v.VisitConstructorName(n)
	case *ast.ConstructorSelector:
		v.VisitConstructorSelector(n)
	case *ast.ContinueStatement:
		v.VisitContinueStatement(n)
	case *ast.DeclaredIdentifier:
		v.VisitDeclaredIdentifier(n)
	case *ast.DeclaredVariablePattern:
		v.VisitDeclaredVariablePattern(n)
	case *ast.DoStatement:
		v.VisitDoStatement(n)
	case *ast.DotShorthandConstructorInvocation:
		v.VisitDotShorthandConstructorInvocation(n)
	case *ast.DotShorthandInvocation:
		v.VisitDotShorthandInvocation(n)
	case *ast.DotShorthandPropertyAccess:
		v.VisitDotShorthandPropertyAccess(n)
	case *ast.DottedName:
		v.VisitDottedName(n)
	case *ast.DoubleLiteral:
		v.VisitDoubleLiteral(n)
	case *ast.EmptyFunctionBody:
		v.VisitEmptyFunctionBody(n)
	case *ast.EmptyStatement:
		v.VisitEmptyStatement(n)
	case *ast.EnumConstantDeclaration:
		v.VisitEnumConstantDeclaration(n)
	case *ast.EnumDeclaration:
		v.VisitEnumDeclaration(n)
	case *ast.ExportDirective:
		v.VisitExportDirective(n)
	case *ast.ExpressionFunctionBody:
		v.VisitExpressionFunctionBody(n)
	case *ast.ExpressionStatement:
		v.VisitExpressionStatement(n)
	case *ast.ExtendsClause:
		v.VisitExtendsClause(n)
	case *ast.ExtensionDeclaration:
		v.VisitExtensionDeclaration(n)
	case *ast.ExtensionTypeDeclaration:
		v.VisitExtensionTypeDeclaration(n)
	case *ast.FieldDeclaration:
		v.VisitFieldDeclaration(n)
	case *ast.FieldFormalParameter:
		v.VisitFieldFormalParameter(n)
	case *ast.FormalParameterList:
		v.VisitFormalParameterList(n)
	case *ast.ForElement:
		v.VisitForElement(n)
	case *ast.ForStatement:
		v.VisitForStatement(n)
	case *ast.ForEachPartsWithDeclaration:
		v.VisitForEachPartsWithDeclaration(n)
	case *ast.ForEachPartsWithIdentifier:
		v.VisitForEachPartsWithIdentifier(n)
	case *ast.ForEachPartsWithPattern:
		v.VisitForEachPartsWithPattern(n)
	case *ast.ForPartsWithDeclarations:
		v.VisitForPartsWithDeclarations(n)
	case *ast.ForPartsWithExpression:
		v.VisitForPartsWithExpression(n)
	case *ast.ForPartsWithPattern:
		v.VisitForPartsWithPattern(n)
	case *ast.FunctionDeclaration:
		v.VisitFunctionDeclaration(n)
	case *ast.FunctionDeclarationStatement:
		v.VisitFunctionDeclarationStatement(n)
	case *ast.FunctionExpression:
		v.VisitFunctionExpression(n)
	case *ast.FunctionExpressionInvocation:
		v.VisitFunctionExpressionInvocation(n)
	case *ast.FunctionReference:
		v.VisitFunctionReference(n)
	case *ast.FunctionTypeAlias:
		v.VisitFunctionTypeAlias(n)
	case *ast.GenericFunctionType:
		v.VisitGenericFunctionType(n)
	case *ast.GenericTypeAlias:
		v.VisitGenericTypeAlias(n)
	case *ast.HideCombinator:
		v.VisitHideCombinator(n)
	case *ast.IfElement:
		v.VisitIfElement(n)
	case *ast.IfStatement:
		v.VisitIfStatement(n)
	case *ast.ImplementsClause:
		v.VisitImplementsClause(n)
	case *ast.ImportDirective:
		v.VisitImportDirective(n)
	case *ast.IndexExpression:
		v.VisitIndexExpression(n)
	case *ast.InstanceCreationExpression:
		v.VisitInstanceCreationExpression(n)
	case *ast.IntegerLiteral:
		v.VisitIntegerLiteral(n)
	case *ast.InterpolationExpression:
		v.VisitInterpolationExpression(n)
	case *ast.InterpolationString:
		v.VisitInterpolationString(n)
	case *ast.IsExpression:
		v.VisitIsExpression(n)
	case *ast.Label:
		v.VisitLabel(n)
	case *ast.LabelReference:
		v.VisitLabelReference(n)
	case *ast.LabeledStatement:
		v.VisitLabeledStatement(n)
	case *ast.LibraryDirective:
		v.VisitLibraryDirective(n)
	case *ast.ListLiteral:
		v.VisitListLiteral(n)
	case *ast.ListPattern:
		v.VisitListPattern(n)
	case *ast.LogicalAndPattern:
		v.VisitLogicalAndPattern(n)
	case *ast.LogicalOrPattern:
		v.VisitLogicalOrPattern(n)
	case *ast.MapLiteralEntry:
		v.VisitMapLiteralEntry(n)
	case *ast.MapPattern:
		v.VisitMapPattern(n)
	case *ast.MapPatternEntry:
		v.VisitMapPatternEntry(n)
	case *ast.MethodDeclaration:
		v.VisitMethodDeclaration(n)
	case *ast.MethodInvocation:
		v.VisitMethodInvocation(n)
	case *ast.MixinDeclaration:
		v.VisitMixinDeclaration(n)
	case *ast.MixinOnClause:
		v.VisitMixinOnClause(n)
	case *ast.NamedArgument:
		v.VisitNamedArgument(n)
	case *ast.NamedType:
		v.VisitNamedType(n)
	case *ast.NativeClause:
		v.VisitNativeClause(n)
	case *ast.NativeFunctionBody:
		v.VisitNativeFunctionBody(n)
	case *ast.NullAssertPattern:
		v.VisitNullAssertPattern(n)
	case *ast.NullAwareElement:
		v.VisitNullAwareElement(n)
	case *ast.NullCheckPattern:
		v.VisitNullCheckPattern(n)
	case *ast.NullLiteral:
		v.VisitNullLiteral(n)
	case *ast.ObjectPattern:
		v.VisitObjectPattern(n)
	case *ast.ParenthesizedExpression:
		v.VisitParenthesizedExpression(n)
	case *ast.ParenthesizedPattern:
		v.VisitParenthesizedPattern(n)
	case *ast.PartDirective:
		v.VisitPartDirective(n)
	case *ast.PartOfDirective:
		v.VisitPartOfDirective(n)
	case *ast.PatternAssignment:
		v.VisitPatternAssignment(n)
	case *ast.PatternField:
		v.VisitPatternField(n)
	case *ast.PatternFieldName:
		v.VisitPatternFieldName(n)
	case *ast.PatternVariableDeclaration:
		v.VisitPatternVariableDeclaration(n)
	case *ast.PatternVariableDeclarationStatement:
		v.VisitPatternVariableDeclarationStatement(n)
	case *ast.PostfixExpression:
		v.VisitPostfixExpression(n)
	case *ast.PrefixedIdentifier:
		v.VisitPrefixedIdentifier(n)
	case *ast.PrefixExpression:
		v.VisitPrefixExpression(n)
	case *ast.PrimaryConstructorBody:
		v.VisitPrimaryConstructorBody(n)
	case *ast.PrimaryConstructorName:
		v.VisitPrimaryConstructorName(n)
	case *ast.PropertyAccess:
		v.VisitPropertyAccess(n)
	case *ast.RedirectingConstructorInvocation:
		v.VisitRedirectingConstructorInvocation(n)
	case *ast.RecordLiteral:
		v.VisitRecordLiteral(n)
	case *ast.RecordLiteralNamedField:
		v.VisitRecordLiteralNamedField(n)
	case *ast.RecordPattern:
		v.VisitRecordPattern(n)
	case *ast.RecordTypeAnnotation:
		v.VisitRecordTypeAnnotation(n)
	case *ast.RecordTypeAnnotationNamedField:
		v.VisitRecordTypeAnnotationNamedField(n)
	case *ast.RecordTypeAnnotationPositionalField:
		v.VisitRecordTypeAnnotationPositionalField(n)
	case *ast.RelationalPattern:
		v.VisitRelationalPattern(n)
	case *ast.RethrowExpression:
		v.VisitRethrowExpression(n)
	case *ast.RestPatternElement:
		v.VisitRestPatternElement(n)
	case *ast.ReturnStatement:
		v.VisitReturnStatement(n)
	case *ast.ScriptTag:
		v.VisitScriptTag(n)
	case *ast.SetOrMapLiteral:
		v.VisitSetOrMapLiteral(n)
	case *ast.ShowCombinator:
		v.VisitShowCombinator(n)
	case *ast.RegularFormalParameter:
		v.VisitRegularFormalParameter(n)
	case *ast.SimpleIdentifier:
		v.VisitSimpleIdentifier(n)
	case *ast.SimpleStringLiteral:
		v.VisitSimpleStringLiteral(n)
	case *ast.SpreadElement:
		v.VisitSpreadElement(n)
	case *ast.StringInterpolation:
		v.VisitStringInterpolation(n)
	case *ast.SuperConstructorInvocation:
		v.VisitSuperConstructorInvocation(n)
	case *ast.SuperExpression:
		v.VisitSuperExpression(n)
	case *ast.SuperFormalParameter:
		v.VisitSuperFormalParameter(n)
	case *ast.SwitchExpression:
		v.VisitSwitchExpression(n)
	case *ast.SwitchExpressionCase:
		v.VisitSwitchExpressionCase(n)
	case *ast.SwitchStatement:
		v.VisitSwitchStatement(n)
	case *ast.SymbolLiteral:
		v.VisitSymbolLiteral(n)
	case *ast.ThisExpression:
		v.VisitThisExpression(n)
	case *ast.ThrowExpression:
		v.VisitThrowExpression(n)
	case *ast.TopLevelVariableDeclaration:
		v.VisitTopLevelVariableDeclaration(n)
	case *ast.TryStatement:
		v.VisitTryStatement(n)
	case *ast.TypeArgumentList:
		v.VisitTypeArgumentList(n)
	case *ast.TypeParameter:
		v.VisitTypeParameter(n)
	case *ast.TypeParameterList:
		v.VisitTypeParameterList(n)
	case *ast.VariableDeclaration:
		v.VisitVariableDeclaration(n)
	case *ast.VariableDeclarationList:
		v.VisitVariableDeclarationList(n)
	case *ast.VariableDeclarationStatement:
		v.VisitVariableDeclarationStatement(n)
	case *ast.WhenClause:
		v.VisitWhenClause(n)
	case *ast.WhileStatement:
		v.VisitWhileStatement(n)
	case *ast.WildcardPattern:
		v.VisitWildcardPattern(n)
	case *ast.WithClause:
		v.VisitWithClause(n)
	case *ast.YieldStatement:
		v.VisitYieldStatement(n)
	default:
		panic(fmt.Sprintf("Missing implementation of visit%T", node))
	}
}

func (v *AstNodeVisitor) VisitAdjacentStrings(node *ast.AdjacentStrings) {
	var indent bool
	if v.Style.Is3Dot7() {
		indent = IndentStrings3Dot7(node)
	} else {
		indent = IndentStrings(node)
	}
	strings := node.Strings().Slice()
	operands := make([]Piece, 0, len(strings))
	for _, s := range strings {
		operands = append(operands, v.NodePiece(s, false, NodeContextNone))
	}
	infixIndent := IndentNone
	if indent {
		infixIndent = IndentInfix
	}
	piece := NewInfixPiece(operands, v.Style.Is3Dot7(), false, infixIndent)

	// Adjacent strings always split.
	piece.Pin(StateSplit)

	v.Pieces.Add(piece)
}

func (v *AstNodeVisitor) VisitAnnotation(node *ast.Annotation) {
	v.Pieces.Token(node.AtSign(), false, false, false)
	v.Pieces.Visit(pfNode(node.Name()), false, false, NodeContextNone)
	v.Pieces.Visit(pfNode(node.TypeArguments()), false, false, NodeContextNone)
	v.Pieces.Token(node.Period(), false, false, false)
	v.Pieces.Visit(pfNode(node.ConstructorName()), false, false, NodeContextNone)
	v.Pieces.Visit(pfNode(node.Arguments()), false, false, NodeContextNone)
}

func (v *AstNodeVisitor) VisitArgumentList(node *ast.ArgumentList) {
	v.WriteArgumentList(node)
}

func (v *AstNodeVisitor) VisitAsExpression(node *ast.AsExpression) {
	v.WriteTypeTest(node.Expression(), node.AsOperator(), node.Type(), nil)
}

func (v *AstNodeVisitor) VisitAssertInitializer(node *ast.AssertInitializer) {
	v.Pieces.Token(node.AssertKeyword(), false, false, false)
	arguments := []ast.Argument{node.Condition()}
	if node.Message() != nil {
		arguments = append(arguments, node.Message())
	}
	v.WriteArguments(node.LeftParenthesis(), arguments, node.RightParenthesis())
}

func (v *AstNodeVisitor) VisitAssertStatement(node *ast.AssertStatement) {
	v.Pieces.Token(node.AssertKeyword(), false, false, false)
	arguments := []ast.Argument{node.Condition()}
	if node.Message() != nil {
		arguments = append(arguments, node.Message())
	}
	v.WriteArguments(node.LeftParenthesis(), arguments, node.RightParenthesis())
	v.Pieces.Token(node.Semicolon(), false, false, false)
}

func (v *AstNodeVisitor) VisitAssignedVariablePattern(node *ast.AssignedVariablePattern) {
	v.Pieces.Token(node.Name(), false, false, false)
}

func (v *AstNodeVisitor) VisitAssignmentExpression(node *ast.AssignmentExpression) {
	v.WriteAssignment(node.LeftHandSide(), node.Operator(), node.RightHandSide(), false, NodeContextNone, NodeContextNone)
}

func (v *AstNodeVisitor) VisitAwaitExpression(node *ast.AwaitExpression) {
	v.WritePrefix(node.AwaitKeyword(), node.Expression(), true)
}

func (v *AstNodeVisitor) VisitBinaryExpression(node *ast.BinaryExpression) {
	// In 3.7 style, flatten binary operands in assignment contexts. (In 3.8 and
	// later, indentation merging accomplishes the same thing.)
	indent := !v.Style.Is3Dot7() || v.parentContext != NodeContextAssignment

	precedence := node.Operator().Type.Precedence
	v.WriteInfixChain(node, func(e ast.Node) (BinaryOperation, bool) {
		expression, ok := e.(*ast.BinaryExpression)
		if !ok {
			return BinaryOperation{}, false
		}
		return BinaryOperation{expression.LeftOperand(), expression.Operator(), expression.RightOperand()}, true
	}, &precedence, indent)
}

func (v *AstNodeVisitor) VisitBlock(node *ast.Block) {
	v.WriteBlock(node, false)
}

func (v *AstNodeVisitor) VisitBlockFunctionBody(node *ast.BlockFunctionBody) {
	v.Pieces.Space()
	v.WriteFunctionBodyModifiers(node)
	v.Pieces.Visit(pfNode(node.Block()), false, false, NodeContextNone)
}

func (v *AstNodeVisitor) VisitBooleanLiteral(node *ast.BooleanLiteral) {
	v.Pieces.Token(node.Literal(), false, false, false)
}

func (v *AstNodeVisitor) VisitBreakStatement(node *ast.BreakStatement) {
	v.WriteBreak(node.BreakKeyword(), node.Label(), node.Semicolon())
}

func (v *AstNodeVisitor) VisitCascadeExpression(node *ast.CascadeExpression) {
	v.Pieces.Add(NewChainBuilder(v, node).BuildCascade())
}

func (v *AstNodeVisitor) VisitCastPattern(node *ast.CastPattern) {
	v.WriteInfix(node.Pattern(), node.AsToken(), node.Type(), false, nil, IndentInfix)
}

func (v *AstNodeVisitor) VisitCatchClause(node *ast.CatchClause) {
	panic("UnsupportedError: This node is handled by visitTryStatement().")
}

func (v *AstNodeVisitor) VisitCatchClauseParameter(node *ast.CatchClauseParameter) {
	v.Pieces.Token(node.Name(), false, false, false)
}

func (v *AstNodeVisitor) VisitClassDeclaration(node *ast.ClassDeclaration) {
	builder := NewTypeBuilder(
		v,
		node.Metadata(),
		[]*scanner.Token{
			node.AbstractKeyword(),
			node.BaseKeyword(),
			node.InterfaceKeyword(),
			node.FinalKeyword(),
			node.SealedKeyword(),
			node.MixinKeyword(),
			node.ClassKeyword(),
		},
		nil,
		nil,
		node.NamePart(),
		node.ExtendsClause(),
		node.WithClause(),
		node.ImplementsClause(),
		nil,
		nil,
		node.NativeClause(),
	)
	builder.BuildClassBody(node.Body())
}

func (v *AstNodeVisitor) VisitClassTypeAlias(node *ast.ClassTypeAlias) {
	builder := NewTypeBuilder(
		v,
		node.Metadata(),
		[]*scanner.Token{
			node.AbstractKeyword(),
			node.BaseKeyword(),
			node.InterfaceKeyword(),
			node.FinalKeyword(),
			node.SealedKeyword(),
			node.MixinKeyword(),
			node.TypedefKeyword(),
		},
		node.Name(),
		node.TypeParameters(),
		nil,
		nil,
		node.WithClause(),
		node.ImplementsClause(),
		nil,
		nil,
		nil,
	)
	builder.BuildMixinApplicationClass(node.Equals(), node.Superclass(), node.Semicolon())
}

func (v *AstNodeVisitor) VisitComment(node *ast.Comment) {
	panic("UnsupportedError: Comments should be handled elsewhere.")
}

func (v *AstNodeVisitor) VisitCommentReference(node *ast.CommentReference) {
	panic("UnsupportedError: Comments should be handled elsewhere.")
}

func (v *AstNodeVisitor) VisitCompilationUnit(node *ast.CompilationUnit) {
	panic("UnsupportedError: CompilationUnit should be handled directly by run().")
}

func (v *AstNodeVisitor) VisitConditionalExpression(node *ast.ConditionalExpression) {
	// Flatten a series of else-if-like chained conditionals into a single long
	// infix piece. This produces a flattened style like:
	//
	//     condition
	//     ? thenBranch
	//     : condition2
	//     ? thenBranch2
	//     : elseBranch;
	//
	// This (arguably) looks nicer. More importantly, it means that all but the
	// last operand can be formatted separately, which is important to avoid
	// pathological performance in the solved with long nested conditional
	// chains.
	operands := []Piece{v.NodePiece(node.Condition(), false, NodeContextNone)}

	addOperand := func(operator *scanner.Token, operand ast.Expression) {
		if !v.Style.Is3Dot7() {
			// If there are comments before a branch, then hoist them so they aren't
			// indented with the branch body.
			operands = append(operands, v.Pieces.TakeCommentsBefore(operator)...)
		}

		operands = append(operands, v.Pieces.Build(func() {
			v.Pieces.Token(operator, false, false, false)
			v.Pieces.Space()
			v.Pieces.Visit(operand, false, false, NodeContextConditionalBranch)
		}, nil, false))
	}

	conditional := node
	for {
		addOperand(conditional.Question(), conditional.ThenExpression())

		elseBranch := conditional.ElseExpression()
		if elseConditional, ok := elseBranch.(*ast.ConditionalExpression); ok {
			addOperand(conditional.Colon(), elseConditional.Condition())
			conditional = elseConditional
		} else {
			addOperand(conditional.Colon(), conditional.ElseExpression())
			break
		}
	}

	piece := NewInfixPieceConditional(operands, v.Style.Is3Dot7())

	// If conditional expressions are directly nested, force them all to split,
	// both parents and children.
	_, thenIsConditional := node.ThenExpression().(*ast.ConditionalExpression)
	_, elseIsConditional := node.ElseExpression().(*ast.ConditionalExpression)
	if v.parentContext == NodeContextConditionalBranch || thenIsConditional || elseIsConditional {
		piece.Pin(StateSplit)
	}

	v.Pieces.Add(piece)
}

func (v *AstNodeVisitor) VisitConfiguration(node *ast.Configuration) {
	v.Pieces.Token(node.IfKeyword(), false, false, false)
	v.Pieces.Space()
	v.Pieces.Token(node.LeftParenthesis(), false, false, false)

	if equals := node.EqualToken(); equals != nil {
		// Hoist comments so that they don't force the `==` to split.
		v.Pieces.HoistLeadingComments(FirstNonCommentToken(node.Name()), func() Piece {
			return NewInfixPiece([]Piece{
				v.Pieces.Build(func() {
					v.Pieces.Visit(pfNode(node.Name()), false, false, NodeContextNone)
					v.Pieces.Space()
					v.Pieces.Token(equals, false, false, false)
				}, nil, false),
				v.NodePiece(node.Value(), false, NodeContextNone),
			}, v.Style.Is3Dot7(), false, IndentExpression)
		})
	} else {
		v.Pieces.Visit(pfNode(node.Name()), false, false, NodeContextNone)
	}

	v.Pieces.Token(node.RightParenthesis(), false, false, false)
	v.Pieces.Space()
	v.Pieces.Visit(pfNode(node.Uri()), false, false, NodeContextNone)
}

func (v *AstNodeVisitor) VisitConstantPattern(node *ast.ConstantPattern) {
	if v.Style.Is3Dot7() {
		v.WritePrefix(node.ConstKeyword(), node.Expression(), true)
	} else {
		if constKeyword := node.ConstKeyword(); constKeyword != nil {
			v.Pieces.Token(constKeyword, false, true, false)
			v.Pieces.Visit(pfNode(node.Expression()), false, false, NodeContextNone)
		} else {
			v.Pieces.Visit(pfNode(node.Expression()), false, false, NodeContextNone)
		}
	}
}

func (v *AstNodeVisitor) VisitConstructorDeclaration(node *ast.ConstructorDeclaration) {
	v.Pieces.WithMetadata(node.Metadata().Slice(), func() {
		header := v.Pieces.Build(func() {
			v.Pieces.Modifier(node.ExternalKeyword())
			v.Pieces.Modifier(node.ConstKeyword())

			// If there is no type name, then this is an unnamed constructor using
			// `new` or `factory` to declare the constructor. In that case, don't
			// put a space after the keyword.
			if node.TypeName() != nil || node.Name() != nil {
				v.Pieces.Modifier(node.NewKeyword())
				v.Pieces.Modifier(node.FactoryKeyword())
				v.Pieces.Visit(pfNode(node.TypeName()), false, false, NodeContextNone)
			} else {
				v.Pieces.Token(node.NewKeyword(), false, false, false)
				v.Pieces.Token(node.FactoryKeyword(), false, false, false)
			}

			v.Pieces.Token(node.Period(), false, false, false)
			v.Pieces.Token(node.Name(), false, false, false)
		}, nil, false)

		parameters := v.NodePiece(node.Parameters(), false, NodeContextNone)

		var redirect Piece
		var initializerSeparator Piece
		var initializers Piece
		if constructor := node.RedirectedConstructor(); constructor != nil {
			separator := v.Pieces.Build(func() {
				v.Pieces.Token(node.Separator(), false, false, false)
				v.Pieces.Space()
			}, nil, false)

			if v.Style.Is3Dot7() {
				redirect = NewAssignPiece3Dot7(
					separator,
					v.NodePiece(constructor, false, NodeContextAssignment),
					nil,
					false,
					false,
					false,
				)
			} else {
				redirect = NewAssignPiece(separator, v.NodePiece(constructor, false, NodeContextNone), true)
			}
		} else if !node.Initializers().IsEmpty() {
			initializerSeparator = v.TokenPiece(node.Separator(), false, false)
			initializers = v.CreateCommaSeparated(AstNodes(node.Initializers()))
		}

		body := v.NodePiece(node.Body(), false, NodeContextNone)

		v.Pieces.Add(NewConstructorPiece(
			header,
			parameters,
			body,
			CanSplit(AstNodes(node.Parameters().Parameters()), node.Parameters().RightParenthesis()),
			node.Parameters().RightDelimiter() != nil,
			redirect,
			initializerSeparator,
			initializers,
		))
	}, false)
}

func (v *AstNodeVisitor) VisitConstructorFieldInitializer(node *ast.ConstructorFieldInitializer) {
	v.Pieces.Token(node.ThisKeyword(), false, false, false)
	v.Pieces.Token(node.Period(), false, false, false)
	v.WriteAssignment(node.FieldName(), node.Equals(), node.Expression(), false, NodeContextNone, NodeContextNone)
}

func (v *AstNodeVisitor) VisitConstructorName(node *ast.ConstructorName) {
	if importPrefix := node.Type().ImportPrefix(); importPrefix != nil {
		v.Pieces.Token(importPrefix.Name(), false, false, false)
		v.Pieces.Token(importPrefix.Period(), false, false, false)
	}

	// The name of the type being constructed.
	typ := node.Type()
	v.Pieces.Token(typ.Name(), false, false, false)
	v.Pieces.Visit(pfNode(typ.TypeArguments()), false, false, NodeContextNone)
	v.Pieces.Token(typ.Question(), false, false, false)

	// If this is a named constructor, the name.
	if node.Name() != nil {
		v.Pieces.Token(node.Period(), false, false, false)
		v.Pieces.Visit(pfNode(node.Name()), false, false, NodeContextNone)
	}
}

func (v *AstNodeVisitor) VisitConstructorSelector(node *ast.ConstructorSelector) {
	v.Pieces.Token(node.Period(), false, false, false)
	v.Pieces.Visit(pfNode(node.Name()), false, false, NodeContextNone)
}

func (v *AstNodeVisitor) VisitContinueStatement(node *ast.ContinueStatement) {
	v.WriteBreak(node.ContinueKeyword(), node.Label(), node.Semicolon())
}

func (v *AstNodeVisitor) VisitDeclaredIdentifier(node *ast.DeclaredIdentifier) {
	v.WriteParameter(
		node.Type(),
		node.Name(),
		node.Metadata().Slice(),
		[]*scanner.Token{node.Keyword()},
		nil,
		nil,
		nil,
	)
}

func (v *AstNodeVisitor) VisitDeclaredVariablePattern(node *ast.DeclaredVariablePattern) {
	v.WritePatternVariable(node.Keyword(), node.Type(), node.Name())
}

func (v *AstNodeVisitor) VisitDoStatement(node *ast.DoStatement) {
	v.Pieces.Token(node.DoKeyword(), false, false, false)
	v.Pieces.Space()
	v.Pieces.Visit(pfNode(node.Body()), false, false, NodeContextNone)
	v.Pieces.Space()
	v.Pieces.Token(node.WhileKeyword(), false, false, false)
	v.Pieces.Space()
	v.Pieces.Token(node.LeftParenthesis(), false, false, false)
	v.Pieces.Visit(pfNode(node.Condition()), false, false, NodeContextNone)
	v.Pieces.Token(node.RightParenthesis(), false, false, false)
	v.Pieces.Token(node.Semicolon(), false, false, false)
}

func (v *AstNodeVisitor) VisitDotShorthandConstructorInvocation(node *ast.DotShorthandConstructorInvocation) {
	v.Pieces.Modifier(node.ConstKeyword())
	v.Pieces.Token(node.Period(), false, false, false)
	v.Pieces.Visit(pfNode(node.ConstructorName()), false, false, NodeContextNone)
	v.Pieces.Visit(pfNode(node.TypeArguments()), false, false, NodeContextNone)
	v.Pieces.Visit(pfNode(node.ArgumentList()), false, false, NodeContextNone)
}

func (v *AstNodeVisitor) VisitDotShorthandInvocation(node *ast.DotShorthandInvocation) {
	v.Pieces.Token(node.Period(), false, false, false)
	v.Pieces.Visit(pfNode(node.MemberName()), false, false, NodeContextNone)
	v.Pieces.Visit(pfNode(node.TypeArguments()), false, false, NodeContextNone)
	v.Pieces.Visit(pfNode(node.ArgumentList()), false, false, NodeContextNone)
}

func (v *AstNodeVisitor) VisitDotShorthandPropertyAccess(node *ast.DotShorthandPropertyAccess) {
	v.Pieces.Token(node.Period(), false, false, false)
	v.Pieces.Visit(pfNode(node.PropertyName()), false, false, NodeContextNone)
}

func (v *AstNodeVisitor) VisitDottedName(node *ast.DottedName) {
	for _, token := range node.Tokens() {
		v.Pieces.Token(token, false, false, false)
	}
}

func (v *AstNodeVisitor) VisitDoubleLiteral(node *ast.DoubleLiteral) {
	v.Pieces.Token(node.Literal(), false, false, false)
}

func (v *AstNodeVisitor) VisitEmptyFunctionBody(node *ast.EmptyFunctionBody) {
	v.Pieces.Token(node.Semicolon(), false, false, false)
}

func (v *AstNodeVisitor) VisitEmptyStatement(node *ast.EmptyStatement) {
	v.Pieces.Token(node.Semicolon(), false, false, false)
}

func (v *AstNodeVisitor) VisitEnumConstantDeclaration(node *ast.EnumConstantDeclaration) {
	v.Pieces.Add(v.CreateEnumConstant(node, false, nil))
}

func (v *AstNodeVisitor) VisitEnumDeclaration(node *ast.EnumDeclaration) {
	builder := NewTypeBuilder(
		v,
		node.Metadata(),
		[]*scanner.Token{node.EnumKeyword()},
		nil,
		nil,
		node.NamePart(),
		nil,
		node.WithClause(),
		node.ImplementsClause(),
		nil,
		nil,
		nil,
	)
	builder.BuildEnum(node)
}

func (v *AstNodeVisitor) VisitExportDirective(node *ast.ExportDirective) {
	v.WriteImport(node, node.ExportKeyword(), nil, nil, nil)
}

func (v *AstNodeVisitor) VisitExpressionFunctionBody(node *ast.ExpressionFunctionBody) {
	operatorPiece := v.Pieces.Build(func() {
		v.Pieces.Space()
		v.WriteFunctionBodyModifiers(node)
		v.Pieces.Token(node.FunctionDefinition(), false, false, false)
	}, nil, false)

	expression := v.NodePiece(node.Expression(), false, NodeContextAssignment)

	if v.Style.Is3Dot7() {
		v.Pieces.Add(NewAssignPiece3Dot7(
			operatorPiece,
			expression,
			nil,
			false,
			CanBlockSplitExpression(node.Expression()),
			BlockFormatTypeExpression(node.Expression()) == BlockFormatInvocation,
		))
	} else {
		assignPiece := NewAssignPiece(
			operatorPiece,
			expression,
			// Prefer splitting at `=>` and keeping the expression together unless
			// it's a collection literal.
			IsHomogeneousCollectionBody(node.Expression()),
		)

		// If a `=>` is directly nested inside another, force the outer one to
		// split. This is for performance reasons. A series of nested AssignPieces
		// can have combinatorial performance otherwise.
		// TODO(rnystrom): Figure out a better way to handle this. We could
		// possibly collapse a series of curried function expressions into a
		// single piece similar to how we handle nested conditional expressions.
		// In practice, outside of a few libraries that lean heavily on currying,
		// this is very rare.
		if function, ok := node.Expression().(*ast.FunctionExpression); ok {
			if _, ok := function.Body().(*ast.ExpressionFunctionBody); ok {
				assignPiece.Pin(StateSplit)
			}
		}

		v.Pieces.Add(assignPiece)
	}

	v.Pieces.Token(node.Semicolon(), false, false, false)
}

func (v *AstNodeVisitor) VisitExpressionStatement(node *ast.ExpressionStatement) {
	v.Pieces.Visit(pfNode(node.Expression()), false, false, NodeContextNone)

	// Treat the ";" as soft so that a long expression containing soft code at
	// the end isn't split unnecessarily.
	v.Pieces.Token(node.Semicolon(), false, false, true)
}

func (v *AstNodeVisitor) VisitExtendsClause(node *ast.ExtendsClause) {
	panic("UnsupportedError: This node is handled by PieceFactory.createType().")
}

func (v *AstNodeVisitor) VisitExtensionDeclaration(node *ast.ExtensionDeclaration) {
	builder := NewTypeBuilder(
		v,
		node.Metadata(),
		[]*scanner.Token{node.ExtensionKeyword()},
		node.Name(),
		node.TypeParameters(),
		nil,
		nil,
		nil,
		nil,
		nil,
		node.OnClause(),
		nil,
	)
	builder.BuildClassBody(node.Body())
}

func (v *AstNodeVisitor) VisitExtensionTypeDeclaration(node *ast.ExtensionTypeDeclaration) {
	builder := NewTypeBuilder(
		v,
		node.Metadata(),
		[]*scanner.Token{node.ExtensionKeyword(), node.TypeKeyword()},
		nil,
		nil,
		node.NamePart(),
		nil,
		nil,
		node.ImplementsClause(),
		nil,
		nil,
		nil,
	)
	builder.BuildClassBody(node.Body())
}

func (v *AstNodeVisitor) VisitFieldDeclaration(node *ast.FieldDeclaration) {
	v.Pieces.WithMetadata(node.Metadata().Slice(), func() {
		v.Pieces.Modifier(node.ExternalKeyword())
		v.Pieces.Modifier(node.StaticKeyword())
		v.Pieces.Modifier(node.AbstractKeyword())
		v.Pieces.Modifier(node.CovariantKeyword())
		v.Pieces.Visit(pfNode(node.Fields()), false, false, NodeContextNone)
		v.Pieces.Token(node.Semicolon(), false, false, false)
	}, false)
}

func (v *AstNodeVisitor) VisitFieldFormalParameter(node *ast.FieldFormalParameter) {
	if functionTypedSuffix := node.FunctionTypedSuffix(); functionTypedSuffix != nil {
		// A function-typed field formal like:
		//
		//     C(this.fn(parameter));
		v.WriteFunctionType(
			node.Type(),
			node.Name(),
			functionTypedSuffix.TypeParameters(),
			functionTypedSuffix.FormalParameters(),
			functionTypedSuffix.Question(),
			node,
			node.ThisKeyword(),
			node.Period(),
		)
	} else {
		v.WriteFormalParameter(
			node,
			node.Type(),
			node.Name(),
			node.ConstFinalOrVarKeyword(),
			node.ThisKeyword(),
			node.Period(),
		)
	}
}

func (v *AstNodeVisitor) VisitFormalParameterList(node *ast.FormalParameterList) {
	parameters := node.Parameters().Slice()

	// Find the first non-mandatory parameter (if there are any).
	firstOptional := -1
	for i, p := range parameters {
		if p.IsNamed() || p.IsOptionalPositional() {
			firstOptional = i
			break
		}
	}

	// If the parameter list is completely empty, write the brackets inline so
	// that we generate fewer separate pieces.
	if !CanSplit(AstNodes(node.Parameters()), node.RightParenthesis()) {
		// Treat the "()" as soft so that if a function expression follows a long
		// string literal (typically after the description in  a `test()` call),
		// then we allow soft overflow for the string and the rest of the line.
		v.Pieces.Token(node.LeftParenthesis(), false, false, true)
		v.Pieces.Token(node.RightParenthesis(), false, false, true)
		return
	}

	// Extension type representation clauses prior to Dart 3.13 don't allow a
	// trailing comma.
	var grandparent ast.Node
	if parent := node.Parent(); parent != nil {
		grandparent = parent.Parent()
	}
	_, isExtensionTypeRep := grandparent.(*ast.ExtensionTypeDeclaration)
	listStyle := pfDefaultListStyle()
	if !v.Style.AllowTrailingCommaInRepresentationClause() && isExtensionTypeRep {
		listStyle = NewListStyle(CommasNonTrailing, 1, false)
	}

	builder := NewDelimitedListBuilder(v, listStyle)

	builder.AddLeftBracket(
		v.Pieces.Build(func() {
			v.Pieces.Token(node.LeftParenthesis(), false, false, false)
			// If all parameters are optional, put the `[` or `{` right after `(`.
			if len(parameters) != 0 && firstOptional == 0 {
				v.Pieces.Token(node.LeftDelimiter(), false, false, false)
			}
		}, nil, false),
	)

	if isExtensionTypeRep && sdkver.Before(3, 12, 0) {
		// dart_style 3.1.4's visitRepresentationDeclaration added the parameter piece
		// directly without calling AddCommentsBefore, so comments right after `(`
		// attach to `(` instead of leading the parameter metadata.
		for _, param := range parameters {
			builder.Add(v.Pieces.Build(func() {
				v.Pieces.Visit(param, false, false, NodeContextNone)
			}, nil, false))
		}
	} else {
		for i := 0; i < len(parameters); i++ {
			// If this is the first optional parameter, put the delimiter before it.
			if firstOptional > 0 && i == firstOptional {
				builder.LeftDelimiter(node.LeftDelimiter())
			}

			builder.Visit(parameters[i])
		}
	}

	builder.RightBracket(node.RightParenthesis(), node.RightDelimiter(), nil)
	rightBracket := node.RightDelimiter()
	if rightBracket == nil {
		rightBracket = node.RightParenthesis()
	}
	forceSplit := v.Style.PreserveTrailingCommaBefore(rightBracket)
	blockShaped := v.Style.BlockFormatParameterLists()
	if sdkver.Before(3, 13, 0) {
		if sdkver.Before(3, 12, 0) {
			// dart_style 3.1.4 built extension type representation clauses with
			// DelimitedListBuilder.build() defaults (forceSplit: false, blockShaped: true).
			blockShaped = isExtensionTypeRep
			if isExtensionTypeRep {
				forceSplit = false
			}
		} else {
			// dart_style 3.1.6 only block-shaped primary constructor parameter lists.
			_, blockShaped = node.Parent().(*ast.PrimaryConstructorDeclaration)
		}
	}
	v.Pieces.Add(builder.Build(forceSplit, blockShaped))
}

func (v *AstNodeVisitor) VisitForElement(node *ast.ForElement) {
	v.WriteFor(
		node.AwaitKeyword(),
		node.ForKeyword(),
		node.LeftParenthesis(),
		node.ForLoopParts(),
		node.RightParenthesis(),
		node.Body(),
		IsSpreadCollection(node.Body()),
		IsControlFlowElement(node.Body()),
	)
}

func (v *AstNodeVisitor) VisitForStatement(node *ast.ForStatement) {
	_, hasBlockBody := node.Body().(*ast.Block)
	v.WriteFor(
		node.AwaitKeyword(),
		node.ForKeyword(),
		node.LeftParenthesis(),
		node.ForLoopParts(),
		node.RightParenthesis(),
		node.Body(),
		hasBlockBody,
		false,
	)
}

func (v *AstNodeVisitor) VisitForEachPartsWithDeclaration(node *ast.ForEachPartsWithDeclaration) {
	panic("UnsupportedError: This node is handled by writeFor().")
}

func (v *AstNodeVisitor) VisitForEachPartsWithIdentifier(node *ast.ForEachPartsWithIdentifier) {
	panic("UnsupportedError: This node is handled by writeFor().")
}

func (v *AstNodeVisitor) VisitForEachPartsWithPattern(node *ast.ForEachPartsWithPattern) {
	panic("UnsupportedError: This node is handled by writeFor().")
}

func (v *AstNodeVisitor) VisitForPartsWithDeclarations(node *ast.ForPartsWithDeclarations) {
	panic("UnsupportedError: This node is handled by writeFor().")
}

func (v *AstNodeVisitor) VisitForPartsWithExpression(node *ast.ForPartsWithExpression) {
	panic("UnsupportedError: This node is handled by writeFor().")
}

func (v *AstNodeVisitor) VisitForPartsWithPattern(node *ast.ForPartsWithPattern) {
	panic("UnsupportedError: This node is handled by writeFor().")
}

func (v *AstNodeVisitor) VisitFunctionDeclaration(node *ast.FunctionDeclaration) {
	v.WriteFunction(
		node.Metadata().Slice(),
		[]*scanner.Token{node.ExternalKeyword()},
		node.ReturnType(),
		nil,
		node.PropertyKeyword(),
		node.Name(),
		node.FunctionExpression().TypeParameters(),
		node.FunctionExpression().Parameters(),
		node.FunctionExpression().Body(),
	)
}

func (v *AstNodeVisitor) VisitFunctionDeclarationStatement(node *ast.FunctionDeclarationStatement) {
	v.Pieces.Add(v.NodePiece(node.FunctionDeclaration(), false, NodeContextNone))
}

func (v *AstNodeVisitor) VisitFunctionExpression(node *ast.FunctionExpression) {
	v.WriteFunction(
		nil,
		nil,
		nil,
		nil,
		nil,
		nil,
		node.TypeParameters(),
		node.Parameters(),
		node.Body(),
	)
}

func (v *AstNodeVisitor) VisitFunctionExpressionInvocation(node *ast.FunctionExpressionInvocation) {
	v.Pieces.Visit(pfNode(node.Function()), false, false, NodeContextNone)
	v.Pieces.Visit(pfNode(node.TypeArguments()), false, false, NodeContextNone)
	v.Pieces.Visit(pfNode(node.ArgumentList()), false, false, NodeContextNone)
}

func (v *AstNodeVisitor) VisitFunctionReference(node *ast.FunctionReference) {
	v.Pieces.Visit(pfNode(node.Function()), false, false, NodeContextNone)
	v.Pieces.Visit(pfNode(node.TypeArguments()), false, false, NodeContextNone)
}

func (v *AstNodeVisitor) VisitFunctionTypeAlias(node *ast.FunctionTypeAlias) {
	v.Pieces.WithMetadata(node.Metadata().Slice(), func() {
		v.Pieces.Token(node.TypedefKeyword(), false, false, false)
		v.Pieces.Space()
		v.Pieces.Visit(pfNode(node.ReturnType()), false, true, NodeContextNone)
		v.Pieces.Token(node.Name(), false, false, false)
		v.Pieces.Visit(pfNode(node.TypeParameters()), false, false, NodeContextNone)
		v.Pieces.Visit(pfNode(node.Parameters()), false, false, NodeContextNone)
		v.Pieces.Token(node.Semicolon(), false, false, false)
	}, false)
}

func (v *AstNodeVisitor) VisitGenericFunctionType(node *ast.GenericFunctionType) {
	v.WriteFunctionType(
		node.ReturnType(),
		node.FunctionKeyword(),
		node.TypeParameters(),
		node.Parameters(),
		node.Question(),
		nil,
		nil,
		nil,
	)
}

func (v *AstNodeVisitor) VisitGenericTypeAlias(node *ast.GenericTypeAlias) {
	v.Pieces.WithMetadata(node.Metadata().Slice(), func() {
		v.Pieces.Token(node.TypedefKeyword(), false, false, false)
		v.Pieces.Space()
		v.Pieces.Token(node.Name(), false, false, false)
		v.Pieces.Visit(pfNode(node.TypeParameters()), false, false, NodeContextNone)
		v.Pieces.Space()
		if v.Style.Is3Dot7() {
			v.Pieces.Add(
				NewAssignPiece3Dot7(
					v.TokenPiece(node.Equals(), false, false),
					v.NodePiece(node.Type(), false, NodeContextNone),
					nil,
					false,
					false,
					false,
				),
			)
		} else {
			v.Pieces.Add(NewAssignPiece(
				v.TokenPiece(node.Equals(), false, false),
				v.NodePiece(node.Type(), false, NodeContextNone),
				true,
			))
		}
		v.Pieces.Token(node.Semicolon(), false, false, false)
	}, false)
}

func (v *AstNodeVisitor) VisitHideCombinator(node *ast.HideCombinator) {
	panic("UnsupportedError: Combinators are handled by createImport().")
}

func (v *AstNodeVisitor) VisitIfElement(node *ast.IfElement) {
	piece := NewControlFlowPiece(false)

	// Recurses through the else branches to flatten them into a linear if-else
	// chain handled by a single IfPiece.
	var traverse func(precedingElse *scanner.Token, ifElement *ast.IfElement)
	traverse = func(precedingElse *scanner.Token, ifElement *ast.IfElement) {
		spreadThen := SpreadCollection(ifElement.ThenElement())

		condition := v.Pieces.Build(func() {
			v.Pieces.Token(precedingElse, false, true, false)
			v.WriteIfCondition(
				ifElement.IfKeyword(),
				ifElement.LeftParenthesis(),
				ifElement.Expression(),
				ifElement.CaseClause(),
				ifElement.RightParenthesis(),
			)

			// Make the `...` part of the header so that IfPiece can correctly
			// constrain the inner collection literal's ListPiece to split.
			if spreadThen != nil {
				v.Pieces.Space()
				v.Pieces.Token(spreadThen.SpreadOperator(), false, false, false)
			}
		}, nil, false)

		var thenElement Piece
		if spreadThen != nil {
			thenElement = v.NodePiece(spreadThen.Expression(), false, NodeContextNone)
		} else {
			thenElement = v.NodePiece(ifElement.ThenElement(), false, NodeContextNone)
		}

		// If the then branch of an if element is itself a control flow element,
		// then force the outer if to always split.
		if IsControlFlowElement(ifElement.ThenElement()) {
			piece.Pin(StateSplit)
		}

		piece.Add(condition, thenElement, spreadThen != nil)

		if elseElement := ifElement.ElseElement(); elseElement != nil {
			if elseIf, ok := elseElement.(*ast.IfElement); ok {
				// Hit an else-if, so flatten it into the chain with the `else`
				// becoming part of the next section's header.
				traverse(ifElement.ElseKeyword(), elseIf)
			} else {
				spreadElse := SpreadCollection(elseElement)

				// Any other kind of else body ends the chain, with the header for
				// the last section just being the `else` keyword.
				header := v.Pieces.Build(func() {
					v.Pieces.Token(ifElement.ElseKeyword(), false, false, false)

					// Make the `...` part of the header so that IfPiece can
					// correctly constrain the inner collection literal's ListPiece
					// to split.
					if spreadElse != nil {
						v.Pieces.Space()
						v.Pieces.Token(spreadElse.SpreadOperator(), false, false, false)
					}
				}, nil, false)

				var statement Piece
				if spreadElse != nil {
					statement = v.NodePiece(spreadElse.Expression(), false, NodeContextNone)
				} else {
					statement = v.NodePiece(elseElement, false, NodeContextNone)
				}

				piece.Add(header, statement, spreadElse != nil)

				// If the else branch of an if element is itself a control flow
				// element, then force the outer if to always split.
				if IsControlFlowElement(ifElement.ThenElement()) {
					piece.Pin(StateSplit)
				}
			}
		}
	}

	traverse(nil, node)
	v.Pieces.Add(piece)
}

func (v *AstNodeVisitor) VisitIfStatement(node *ast.IfStatement) {
	piece := NewControlFlowPiece(true)

	// Recurses through the else branches to flatten them into a linear if-else
	// chain handled by a single IfPiece.
	var traverse func(precedingElse *scanner.Token, ifStatement *ast.IfStatement)
	traverse = func(precedingElse *scanner.Token, ifStatement *ast.IfStatement) {
		condition := v.Pieces.Build(func() {
			v.Pieces.Token(precedingElse, false, true, false)
			v.WriteIfCondition(
				ifStatement.IfKeyword(),
				ifStatement.LeftParenthesis(),
				ifStatement.Expression(),
				ifStatement.CaseClause(),
				ifStatement.RightParenthesis(),
			)
			v.Pieces.Space()
		}, nil, false)

		// Edge case: When the then branch is a block and there is an else clause
		// after it, we want to force the block to split even if empty, like:
		//
		//     if (condition) {
		//     } else {
		//       body;
		//     }
		var thenStatement Piece
		if thenBlock, ok := ifStatement.ThenStatement().(*ast.Block); ok && ifStatement.ElseStatement() != nil {
			thenStatement = v.Pieces.Build(func() {
				v.WriteBlock(thenBlock, true)
			}, nil, false)
		} else {
			thenStatement = v.NodePiece(ifStatement.ThenStatement(), false, NodeContextNone)
		}

		_, thenIsBlock := ifStatement.ThenStatement().(*ast.Block)
		piece.Add(condition, thenStatement, thenIsBlock)

		if elseStatement := ifStatement.ElseStatement(); elseStatement != nil {
			if elseIf, ok := elseStatement.(*ast.IfStatement); ok {
				// Hit an else-if, so flatten it into the chain with the `else`
				// becoming part of the next section's header.
				traverse(ifStatement.ElseKeyword(), elseIf)
			} else {
				// Any other kind of else body ends the chain, with the header for
				// the last section just being the `else` keyword.
				header := v.Pieces.Build(func() {
					v.Pieces.Token(ifStatement.ElseKeyword(), false, true, false)
				}, nil, false)
				statement := v.NodePiece(elseStatement, false, NodeContextNone)
				_, elseIsBlock := elseStatement.(*ast.Block)
				piece.Add(header, statement, elseIsBlock)
			}
		}
	}

	traverse(nil, node)

	// If statements almost always split at the clauses unless the if is a simple
	// if with only a single unbraced then statement and no else clause, like:
	//
	//     if (condition) print("ok");
	_, thenIsBlock := node.ThenStatement().(*ast.Block)
	if thenIsBlock || node.ElseStatement() != nil {
		piece.Pin(StateSplit)
	}

	v.Pieces.Add(piece)
}

func (v *AstNodeVisitor) VisitImplementsClause(node *ast.ImplementsClause) {
	panic("UnsupportedError: This node is handled by PieceFactory.createType().")
}

func (v *AstNodeVisitor) VisitImportDirective(node *ast.ImportDirective) {
	v.WriteImport(
		node,
		node.ImportKeyword(),
		node.DeferredKeyword(),
		node.AsKeyword(),
		node.Prefix(),
	)
}

func (v *AstNodeVisitor) VisitIndexExpression(node *ast.IndexExpression) {
	v.Pieces.Visit(pfNode(node.Target()), false, false, NodeContextNone)
	v.WriteIndexExpression(node)
}

func (v *AstNodeVisitor) VisitInstanceCreationExpression(node *ast.InstanceCreationExpression) {
	v.Pieces.Token(node.Keyword(), false, true, false)

	constructor := node.ConstructorName()
	if importPrefix := constructor.Type().ImportPrefix(); importPrefix != nil {
		v.Pieces.Token(importPrefix.Name(), false, false, false)
		v.Pieces.Token(importPrefix.Period(), false, false, false)
	}

	// The type being constructed.
	typ := constructor.Type()
	v.Pieces.Token(typ.Name(), false, false, false)
	v.Pieces.Visit(pfNode(typ.TypeArguments()), false, false, NodeContextNone)

	// If this is a named constructor call, the name.
	if name := constructor.Name(); name != nil {
		v.Pieces.Token(constructor.Period(), false, false, false)
		v.Pieces.Visit(name, false, false, NodeContextNone)
	}

	v.Pieces.Visit(pfNode(node.ArgumentList()), false, false, NodeContextNone)
}

func (v *AstNodeVisitor) VisitIntegerLiteral(node *ast.IntegerLiteral) {
	v.Pieces.Token(node.Literal(), false, false, false)
}

func (v *AstNodeVisitor) VisitInterpolationExpression(node *ast.InterpolationExpression) {
	piece := v.Pieces.Build(func() {
		v.Pieces.Token(node.LeftBracket(), false, false, false)
		v.Pieces.Visit(pfNode(node.Expression()), false, false, NodeContextNone)
		v.Pieces.Token(node.RightBracket(), false, false, false)
	}, nil, false)

	// Don't allow splitting inside interpolated expressions (except for
	// mandatory splits from comments and sequences). Splits inside
	// interpolations almost never look good. It's usually better to just let the
	// lines overflow. More importantly, a single string literal with many
	// interpolations can easily lead to combinatorial performance in the solver.
	// TODO(rnystrom): Traversing the entire interpolation Piece tree and pinning
	// it feels sort of inelegant. Is there a cleaner approach?
	var traverse func(piece Piece)
	traverse = func(piece Piece) {
		piece.PreventSplit()
		piece.ForEachChild(traverse)
	}

	traverse(piece)

	if v.Style.Is3Dot7() {
		v.Pieces.Add(piece)
	} else {
		// Wrap in grouping so that an infix split inside the interpolation
		// doesn't get collapsed in the surrounding context, like:
		//
		//     // Wrong:
		//     var x =
		//         '${"a"
		//         "b"}';
		//
		//     // Right:
		//     var x =
		//         '${"a"
		//             "b"}';
		v.Pieces.Add(NewGroupingPiece(piece))
	}
}

func (v *AstNodeVisitor) VisitInterpolationString(node *ast.InterpolationString) {
	if v.parentContext == NodeContextMultilineStringInterpolation {
		v.Pieces.MultilineToken(node.Contents(), false)
	} else {
		v.Pieces.Token(node.Contents(), false, false, false)
	}
}

func (v *AstNodeVisitor) VisitIsExpression(node *ast.IsExpression) {
	v.WriteTypeTest(
		node.Expression(),
		node.IsOperator(),
		node.Type(),
		node.NotOperator(),
	)
}

func (v *AstNodeVisitor) VisitLabel(node *ast.Label) {
	v.Pieces.Token(node.Name(), false, false, false)
	v.Pieces.Token(node.Colon(), false, false, false)
}

func (v *AstNodeVisitor) VisitLabelReference(node *ast.LabelReference) {
	v.Pieces.Token(node.Name(), false, false, false)
}

func (v *AstNodeVisitor) VisitLabeledStatement(node *ast.LabeledStatement) {
	sequence := NewSequenceBuilder(v)
	for _, label := range node.Labels().Slice() {
		sequence.Visit(label, IndentNone, false)
	}

	sequence.Visit(node.Statement(), IndentNone, false)
	v.Pieces.Add(sequence.Build(false))
}

func (v *AstNodeVisitor) VisitLibraryDirective(node *ast.LibraryDirective) {
	v.Pieces.WithMetadata(node.Metadata().Slice(), func() {
		v.Pieces.Token(node.LibraryKeyword(), false, false, false)
		v.Pieces.Visit(pfNode(node.Name()), true, false, NodeContextNone)
		v.Pieces.Token(node.Semicolon(), false, false, false)
	}, false)
}

// Ported from analyzer/lib/src/dart/ast/to_source_visitor.dart (internal/tosource/gen.sh, postgen.py, then by hand).

package tosource

type ToSourceVisitor interface {
	AstVisitor
	_w(o any)
	VisitAdjacentStrings(node AdjacentStrings)
	VisitAnnotation(node Annotation)
	VisitAnonymousBlockBody(node AnonymousBlockBody)
	VisitAnonymousExpressionBody(node AnonymousExpressionBody)
	VisitAnonymousMethodInvocation(node AnonymousMethodInvocation)
	VisitArgumentList(node ArgumentList)
	VisitAsExpression(node AsExpression)
	VisitAssertInitializer(node AssertInitializer)
	VisitAssertStatement(node AssertStatement)
	VisitAssignedVariablePattern(node AssignedVariablePattern)
	VisitAssignmentExpression(node AssignmentExpression)
	VisitAwaitExpression(node AwaitExpression)
	VisitBinaryExpression(node BinaryExpression)
	VisitBlock(node Block)
	VisitBlockClassBody(node BlockClassBody)
	VisitBlockEnumBody(node BlockEnumBody)
	VisitBlockFunctionBody(node BlockFunctionBody)
	VisitBooleanLiteral(node BooleanLiteral)
	VisitBreakStatement(node BreakStatement)
	VisitCascadeExpression(node CascadeExpression)
	VisitCaseClause(node CaseClause)
	VisitCastPattern(node CastPattern)
	VisitCatchClause(node CatchClause)
	VisitCatchClauseParameter(node CatchClauseParameter)
	VisitClassDeclaration(node ClassDeclarationImpl)
	VisitClassTypeAlias(node ClassTypeAliasImpl)
	VisitComment(node Comment)
	VisitCommentReference(node CommentReference)
	VisitCompilationUnit(node CompilationUnit)
	VisitConditionalExpression(node ConditionalExpression)
	VisitConfiguration(node Configuration)
	VisitConstantPattern(node ConstantPattern)
	VisitConstructorDeclaration(node ConstructorDeclaration)
	VisitConstructorFieldInitializer(node ConstructorFieldInitializer)
	VisitConstructorName(node ConstructorName)
	VisitConstructorReference(node ConstructorReference)
	VisitConstructorSelector(node ConstructorSelector)
	VisitContinueStatement(node ContinueStatement)
	VisitDeclaredIdentifier(node DeclaredIdentifier)
	VisitDeclaredVariablePattern(node DeclaredVariablePattern)
	VisitDoStatement(node DoStatement)
	VisitDotShorthandConstructorInvocation(node DotShorthandConstructorInvocation)
	VisitDotShorthandInvocation(node DotShorthandInvocation)
	VisitDotShorthandPropertyAccess(node DotShorthandPropertyAccess)
	VisitDottedName(node DottedName)
	VisitDoubleLiteral(node DoubleLiteral)
	VisitEmptyClassBody(node EmptyClassBody)
	VisitEmptyEnumBody(node EmptyEnumBody)
	VisitEmptyFunctionBody(node EmptyFunctionBody)
	VisitEmptyStatement(node EmptyStatement)
	VisitEnumConstantArguments(node EnumConstantArguments)
	VisitEnumConstantDeclaration(node EnumConstantDeclaration)
	VisitEnumDeclaration(node EnumDeclaration)
	VisitExportDirective(node ExportDirective)
	VisitExpressionFunctionBody(node ExpressionFunctionBody)
	VisitExpressionStatement(node ExpressionStatement)
	VisitExtendsClause(node ExtendsClause)
	VisitExtensionDeclaration(node ExtensionDeclaration)
	VisitExtensionOnClause(node ExtensionOnClause)
	VisitExtensionOverride(node ExtensionOverride)
	VisitExtensionTypeDeclaration(node ExtensionTypeDeclaration)
	VisitFieldDeclaration(node FieldDeclaration)
	VisitFieldFormalParameter(node FieldFormalParameter)
	VisitForEachPartsWithDeclaration(node ForEachPartsWithDeclaration)
	VisitForEachPartsWithIdentifier(node ForEachPartsWithIdentifier)
	VisitForEachPartsWithPattern(node ForEachPartsWithPattern)
	VisitForElement(node ForElement)
	VisitFormalParameterDefaultClause(node FormalParameterDefaultClause)
	VisitFormalParameterList(node FormalParameterList)
	VisitForPartsWithDeclarations(node ForPartsWithDeclarations)
	VisitForPartsWithExpression(node ForPartsWithExpression)
	VisitForPartsWithPattern(node ForPartsWithPattern)
	VisitForStatement(node ForStatement)
	VisitFunctionDeclaration(node FunctionDeclaration)
	VisitFunctionDeclarationStatement(node FunctionDeclarationStatement)
	VisitFunctionExpression(node FunctionExpression)
	VisitFunctionExpressionInvocation(node FunctionExpressionInvocation)
	VisitFunctionReference(node FunctionReference)
	VisitFunctionTypeAlias(node FunctionTypeAlias)
	VisitFunctionTypedFormalParameterSuffix(node FunctionTypedFormalParameterSuffix)
	VisitGenericFunctionType(node GenericFunctionType)
	VisitGenericTypeAlias(node GenericTypeAlias)
	VisitGuardedPattern(node GuardedPattern)
	VisitHideCombinator(node HideCombinator)
	VisitIfElement(node IfElement)
	VisitIfStatement(node IfStatement)
	VisitImplementsClause(node ImplementsClause)
	VisitImplicitCallReference(node ImplicitCallReference)
	VisitImportDirective(node ImportDirective)
	VisitImportPrefixReference(node ImportPrefixReference)
	VisitIndexExpression(node IndexExpression)
	VisitInstanceCreationExpression(node InstanceCreationExpression)
	VisitIntegerLiteral(node IntegerLiteral)
	VisitInterpolationExpression(node InterpolationExpression)
	VisitInterpolationString(node InterpolationString)
	VisitIsExpression(node IsExpression)
	VisitLabel(node Label)
	VisitLabeledStatement(node LabeledStatement)
	VisitLabelReference(node LabelReference)
	VisitLibraryDirective(node LibraryDirective)
	VisitListLiteral(node ListLiteral)
	VisitListPattern(node ListPattern)
	VisitLogicalAndPattern(node LogicalAndPattern)
	VisitLogicalOrPattern(node LogicalOrPattern)
	VisitMapLiteralEntry(node MapLiteralEntry)
	VisitMapPattern(node MapPattern)
	VisitMapPatternEntry(node MapPatternEntry)
	VisitMethodDeclaration(node MethodDeclaration)
	VisitMethodInvocation(node MethodInvocation)
	VisitMixinDeclaration(node MixinDeclaration)
	VisitMixinOnClause(node MixinOnClause)
	VisitNamedArgument(node NamedArgument)
	VisitNamedType(node NamedType)
	VisitNameWithTypeParameters(node NameWithTypeParameters)
	VisitNativeClause(node NativeClause)
	VisitNativeFunctionBody(node NativeFunctionBody)
	VisitNullAssertPattern(node NullAssertPattern)
	VisitNullAwareElement(node NullAwareElement)
	VisitNullCheckPattern(node NullCheckPattern)
	VisitNullLiteral(node NullLiteral)
	VisitObjectPattern(node ObjectPattern)
	VisitParenthesizedExpression(node ParenthesizedExpression)
	VisitParenthesizedPattern(node ParenthesizedPattern)
	VisitPartDirective(node PartDirective)
	VisitPartOfDirective(node PartOfDirective)
	VisitPatternAssignment(node PatternAssignment)
	VisitPatternField(node PatternField)
	VisitPatternFieldName(node PatternFieldName)
	VisitPatternVariableDeclaration(node PatternVariableDeclaration)
	VisitPatternVariableDeclarationStatement(node PatternVariableDeclarationStatement)
	VisitPostfixExpression(node PostfixExpression)
	VisitPrefixedIdentifier(node PrefixedIdentifier)
	VisitPrefixExpression(node PrefixExpression)
	VisitPrimaryConstructorBody(node PrimaryConstructorBody)
	VisitPrimaryConstructorDeclaration(node PrimaryConstructorDeclaration)
	VisitPrimaryConstructorName(node PrimaryConstructorName)
	VisitPropertyAccess(node PropertyAccess)
	VisitRecordLiteral(node RecordLiteral)
	VisitRecordLiteralNamedField(node RecordLiteralNamedField)
	VisitRecordPattern(node RecordPattern)
	VisitRecordTypeAnnotation(node RecordTypeAnnotation)
	VisitRecordTypeAnnotationNamedField(node RecordTypeAnnotationNamedField)
	VisitRecordTypeAnnotationNamedFields(node RecordTypeAnnotationNamedFields)
	VisitRecordTypeAnnotationPositionalField(node RecordTypeAnnotationPositionalField)
	VisitRedirectingConstructorInvocation(node RedirectingConstructorInvocation)
	VisitRegularFormalParameter(node RegularFormalParameter)
	VisitRelationalPattern(node RelationalPattern)
	VisitRestPatternElement(node RestPatternElement)
	VisitRethrowExpression(node RethrowExpression)
	VisitReturnStatement(node ReturnStatement)
	VisitScriptTag(node ScriptTag)
	VisitSetOrMapLiteral(node SetOrMapLiteral)
	VisitShowCombinator(node ShowCombinator)
	VisitSimpleIdentifier(node SimpleIdentifier)
	VisitSimpleStringLiteral(node SimpleStringLiteral)
	VisitSpreadElement(node SpreadElement)
	VisitStringInterpolation(node StringInterpolation)
	VisitSuperConstructorInvocation(node SuperConstructorInvocation)
	VisitSuperExpression(node SuperExpression)
	VisitSuperFormalParameter(node SuperFormalParameter)
	VisitSwitchCase(node SwitchCase)
	VisitSwitchDefault(node SwitchDefault)
	VisitSwitchExpression(node SwitchExpression)
	VisitSwitchExpressionCase(node SwitchExpressionCase)
	VisitSwitchPatternCase(node SwitchPatternCase)
	VisitSwitchStatement(node SwitchStatement)
	VisitSymbolLiteral(node SymbolLiteral)
	VisitThisExpression(node ThisExpression)
	VisitThrowExpression(node ThrowExpression)
	VisitTopLevelVariableDeclaration(node TopLevelVariableDeclaration)
	VisitTryStatement(node TryStatement)
	VisitTypeArgumentList(node TypeArgumentList)
	VisitTypeLiteral(node TypeLiteral)
	VisitTypeParameter(node TypeParameter)
	VisitTypeParameterList(node TypeParameterList)
	VisitVariableDeclaration(node VariableDeclaration)
	VisitVariableDeclarationList(node VariableDeclarationList)
	VisitVariableDeclarationStatement(node VariableDeclarationStatement)
	VisitWhenClause(node WhenClause)
	VisitWhileStatement(node WhileStatement)
	VisitWildcardPattern(node WildcardPattern)
	VisitWithClause(node WithClause)
	VisitYieldStatement(node YieldStatement)
	_visitFormalParameterHeader(node FormalParameter)
	_visitFunctionBody(body FunctionBody)
	_visitNode(node AstNode, prefix string, suffix string)
	_visitNodeList(list any, prefix string, separator string, suffix string)
	_visitToken(token Token, prefix string, suffix string)
	_writeOperand(node Expression, operand Expression)
	Sink() any
	is_ToSourceVisitor()
}
type toSourceVisitorObj struct {
	self   ToSourceVisitor
	f_sink any
}

func (this *toSourceVisitorObj) is_ToSourceVisitor() {}
func (this *toSourceVisitorObj) Sink() any           { return this.f_sink }
func init_ToSourceVisitor(this *toSourceVisitorObj, self ToSourceVisitor, sink any) {
	this.self = self
	this.f_sink = sink
}

func NewToSourceVisitor(sink any) ToSourceVisitor {
	o := &toSourceVisitorObj{}
	init_ToSourceVisitor(o, o, sink)
	return o
}

func (this *toSourceVisitorObj) VisitAdjacentStrings(node AdjacentStrings) {
	this.self._visitNodeList(node.Strings(), "", " ", "")
}

func (this *toSourceVisitorObj) VisitAnnotation(node Annotation) {
	this.self._w("@")
	this.self._visitNode(node.Name(), "", "")
	this.self._visitNode(node.TypeArguments(), "", "")
	this.self._visitNode(node.ConstructorName(), ".", "")
	this.self._visitNode(node.Arguments(), "", "")
}

func (this *toSourceVisitorObj) VisitAnonymousBlockBody(node AnonymousBlockBody) {
	this.self._visitNode(node.Block(), "", "")
}

func (this *toSourceVisitorObj) VisitAnonymousExpressionBody(node AnonymousExpressionBody) {
	this.self._w(node.FunctionDefinition().Lexeme())
	this.self._w(" ")
	this.self._visitNode(node.Expression(), "", "")
}

func (this *toSourceVisitorObj) VisitAnonymousMethodInvocation(node AnonymousMethodInvocation) {
	this.self._visitNode(node.Target(), "", "")
	this.self._visitToken(node.Operator(), "", "")
	this.self._visitNode(node.Parameters(), "", "")
	if node.Parameters() != nil {
		this.self._w(" ")
	}
	this.self._visitNode(node.Body(), "", "")
}

func (this *toSourceVisitorObj) VisitArgumentList(node ArgumentList) {
	this.self._w("(")
	this.self._visitNodeList(node.Arguments(), "", ", ", "")
	this.self._w(")")
}

func (this *toSourceVisitorObj) VisitAsExpression(node AsExpression) {
	this.self._visitNode(node.Expression(), "", "")
	this.self._w(" as ")
	this.self._visitNode(node.Type(), "", "")
}

func (this *toSourceVisitorObj) VisitAssertInitializer(node AssertInitializer) {
	this.self._w("assert (")
	this.self._visitNode(node.Condition(), "", "")
	if node.Message() != nil {
		this.self._w(", ")
		this.self._visitNode(node.Message(), "", "")
	}
	this.self._w(")")
}

func (this *toSourceVisitorObj) VisitAssertStatement(node AssertStatement) {
	this.self._w("assert (")
	this.self._visitNode(node.Condition(), "", "")
	if node.Message() != nil {
		this.self._w(", ")
		this.self._visitNode(node.Message(), "", "")
	}
	this.self._w(");")
}

func (this *toSourceVisitorObj) VisitAssignedVariablePattern(node AssignedVariablePattern) {
	this.self._w(node.Name().Lexeme())
}

func (this *toSourceVisitorObj) VisitAssignmentExpression(node AssignmentExpression) {
	this.self._visitNode(node.LeftHandSide(), "", "")
	this.self._w(" ")
	this.self._w(node.Operator().Lexeme())
	this.self._w(" ")
	this.self._visitNode(node.RightHandSide(), "", "")
}

func (this *toSourceVisitorObj) VisitAwaitExpression(node AwaitExpression) {
	this.self._w("await ")
	this.self._visitNode(node.Expression(), "", "")
}

func (this *toSourceVisitorObj) VisitBinaryExpression(node BinaryExpression) {
	this.self._writeOperand(node, node.LeftOperand())
	this.self._w(" ")
	this.self._w(node.Operator().Lexeme())
	this.self._w(" ")
	this.self._writeOperand(node, node.RightOperand())
}

func (this *toSourceVisitorObj) VisitBlock(node Block) {
	this.self._w("{")
	this.self._visitNodeList(node.Statements(), "", " ", "")
	this.self._w("}")
}

func (this *toSourceVisitorObj) VisitBlockClassBody(node BlockClassBody) {
	this.self._w(" {")
	this.self._visitNodeList(node.Members(), "", " ", "")
	this.self._w("}")
}

func (this *toSourceVisitorObj) VisitBlockEnumBody(node BlockEnumBody) {
	this.self._w(" {")
	this.self._visitNodeList(node.Constants(), "", ", ", "")
	this.self._visitToken(node.Semicolon(), "", "")
	this.self._visitNodeList(node.Members(), " ", " ", "")
	this.self._w("}")
}

func (this *toSourceVisitorObj) VisitBlockFunctionBody(node BlockFunctionBody) {
	var keyword Token = node.Keyword()
	if keyword != nil {
		this.self._w(keyword.Lexeme())
		if node.Star() != nil {
			this.self._w("*")
		}
		this.self._w(" ")
	}
	this.self._visitNode(node.Block(), "", "")
}

func (this *toSourceVisitorObj) VisitBooleanLiteral(node BooleanLiteral) {
	this.self._w(node.Literal().Lexeme())
}

func (this *toSourceVisitorObj) VisitBreakStatement(node BreakStatement) {
	this.self._w("break")
	this.self._visitNode(node.Label(), " ", "")
	this.self._w(";")
}

func (this *toSourceVisitorObj) VisitCascadeExpression(node CascadeExpression) {
	this.self._visitNode(node.Target(), "", "")
	this.self._visitNodeList(node.CascadeSections(), "", "", "")
}

func (this *toSourceVisitorObj) VisitCaseClause(node CaseClause) {
	this.self._w("case ")
	this.self._visitNode(node.GuardedPattern(), "", "")
}

func (this *toSourceVisitorObj) VisitCastPattern(node CastPattern) {
	this.self._visitNode(node.Pattern(), "", "")
	this.self._w(" as ")
	this.self._visitNode(node.Type(), "", "")
}

func (this *toSourceVisitorObj) VisitCatchClause(node CatchClause) {
	this.self._visitNode(node.ExceptionType(), "on ", "")
	if node.CatchKeyword() != nil {
		if node.ExceptionType() != nil {
			this.self._w(" ")
		}
		this.self._w("catch (")
		this.self._visitNode(node.ExceptionParameter(), "", "")
		this.self._visitNode(node.StackTraceParameter(), ", ", "")
		this.self._w(") ")
	} else {
		this.self._w(" ")
	}
	this.self._visitNode(node.Body(), "", "")
}

func (this *toSourceVisitorObj) VisitCatchClauseParameter(node CatchClauseParameter) {
	this.self._visitToken(node.Name(), "", "")
}

func (this *toSourceVisitorObj) VisitClassDeclaration(node ClassDeclarationImpl) {
	this.self._visitNodeList(node.Metadata(), "", " ", " ")
	this.self._visitToken(node.AugmentKeyword(), "", " ")
	this.self._visitToken(node.AbstractKeyword(), "", " ")
	this.self._visitToken(node.SealedKeyword(), "", " ")
	this.self._visitToken(node.BaseKeyword(), "", " ")
	this.self._visitToken(node.InterfaceKeyword(), "", " ")
	this.self._visitToken(node.FinalKeyword(), "", " ")
	this.self._visitToken(node.MixinKeyword(), "", " ")
	this.self._w("class ")
	this.self._visitNode(node.NamePart().(ClassNamePartImpl), "", "")
	this.self._visitNode(rtAsNil[ExtendsClauseImpl](node.ExtendsClause()), " ", "")
	this.self._visitNode(rtAsNil[WithClauseImpl](node.WithClause()), " ", "")
	this.self._visitNode(rtAsNil[ImplementsClauseImpl](node.ImplementsClause()), " ", "")
	this.self._visitNode(node.Body().(ClassBodyImpl), "", "")
}

func (this *toSourceVisitorObj) VisitClassTypeAlias(node ClassTypeAliasImpl) {
	this.self._visitNodeList(node.Metadata(), "", " ", " ")
	this.self._visitToken(node.AugmentKeyword(), "", " ")
	this.self._visitToken(node.AbstractKeyword(), "", " ")
	this.self._visitToken(node.SealedKeyword(), "", " ")
	this.self._visitToken(node.BaseKeyword(), "", " ")
	this.self._visitToken(node.InterfaceKeyword(), "", " ")
	this.self._visitToken(node.FinalKeyword(), "", " ")
	this.self._visitToken(node.MixinKeyword(), "", " ")
	this.self._w("class ")
	this.self._visitToken(node.Name(), "", "")
	this.self._visitNode(rtAsNil[TypeParameterListImpl](node.TypeParameters()), "", "")
	this.self._w(" = ")
	this.self._visitNode(node.Superclass(), "", "")
	this.self._visitNode(node.WithClause(), " ", "")
	this.self._visitNode(rtAsNil[ImplementsClauseImpl](node.ImplementsClause()), " ", "")
	this.self._w(";")
}

func (this *toSourceVisitorObj) VisitComment(node Comment) {
}

func (this *toSourceVisitorObj) VisitCommentReference(node CommentReference) {
	this.self._w(func() string {
		if _v0 := func() *string {
			if _t1 := node.NewKeyword(); _t1 != nil {
				return rtPtr(_t1.Lexeme())
			}
			return nil
		}(); _v0 != nil {
			return *_v0
		}
		return ""
	}())
	this.self._visitNode(node.Expression(), "[", "]")
}

func (this *toSourceVisitorObj) VisitCompilationUnit(node CompilationUnit) {
	var scriptTag ScriptTag = node.ScriptTag()
	var directives NodeList[Directive] = node.Directives()
	this.self._visitNode(scriptTag, "", "")
	var prefix string = func() string {
		if scriptTag == nil {
			return ""
		}
		return " "
	}()
	this.self._visitNodeList(directives, prefix, " ", "")
	prefix = func() string {
		if scriptTag == nil && (len(directives.Slice()) == 0) {
			return ""
		}
		return " "
	}()
	this.self._visitNodeList(node.Declarations(), prefix, " ", "")
}

func (this *toSourceVisitorObj) VisitConditionalExpression(node ConditionalExpression) {
	this.self._visitNode(node.Condition(), "", "")
	this.self._w(" ? ")
	this.self._visitNode(node.ThenExpression(), "", "")
	this.self._w(" : ")
	this.self._visitNode(node.ElseExpression(), "", "")
}

func (this *toSourceVisitorObj) VisitConfiguration(node Configuration) {
	this.self._w("if (")
	this.self._visitNode(node.Name(), "", "")
	this.self._visitNode(node.Value(), " == ", "")
	this.self._w(") ")
	this.self._visitNode(node.Uri(), "", "")
}

func (this *toSourceVisitorObj) VisitConstantPattern(node ConstantPattern) {
	this.self._visitToken(node.ConstKeyword(), "", " ")
	this.self._visitNode(node.Expression(), "", "")
}

func (this *toSourceVisitorObj) VisitConstructorDeclaration(node ConstructorDeclaration) {
	this.self._visitNodeList(node.Metadata(), "", " ", " ")
	this.self._visitToken(node.AugmentKeyword(), "", " ")
	this.self._visitToken(node.ExternalKeyword(), "", " ")
	this.self._visitToken(node.ConstKeyword(), "", " ")
	this.self._visitToken(node.FactoryKeyword(), "", " ")
	this.self._visitToken(node.NewKeyword(), "", " ")
	if node.TypeName() != nil {
		this.self._visitNode(node.TypeName(), "", "")
		this.self._visitToken(node.Name(), ".", "")
	} else {
		this.self._visitToken(node.Name(), "", "")
	}
	this.self._visitNode(node.Parameters(), "", "")
	this.self._visitNodeList(node.Initializers(), " : ", ", ", "")
	this.self._visitNode(node.RedirectedConstructor(), " = ", "")
	this.self._visitFunctionBody(node.Body())
}

func (this *toSourceVisitorObj) VisitConstructorFieldInitializer(node ConstructorFieldInitializer) {
	this.self._visitToken(node.ThisKeyword(), "", ".")
	this.self._visitNode(node.FieldName(), "", "")
	this.self._w(" = ")
	this.self._visitNode(node.Expression(), "", "")
}

func (this *toSourceVisitorObj) VisitConstructorName(node ConstructorName) {
	this.self._visitNode(node.Type(), "", "")
	this.self._visitNode(node.Name(), ".", "")
}

func (this *toSourceVisitorObj) VisitConstructorReference(node ConstructorReference) {
	this.self._visitNode(node.ConstructorName(), "", "")
}

func (this *toSourceVisitorObj) VisitConstructorSelector(node ConstructorSelector) {
	this.self._visitToken(node.Period(), "", "")
	this.self._visitNode(node.Name(), "", "")
}

func (this *toSourceVisitorObj) VisitContinueStatement(node ContinueStatement) {
	this.self._w("continue")
	this.self._visitNode(node.Label(), " ", "")
	this.self._w(";")
}

func (this *toSourceVisitorObj) VisitDeclaredIdentifier(node DeclaredIdentifier) {
	this.self._visitNodeList(node.Metadata(), "", " ", " ")
	this.self._visitToken(node.Keyword(), "", " ")
	this.self._visitNode(node.Type(), "", " ")
	this.self._visitToken(node.Name(), "", "")
}

func (this *toSourceVisitorObj) VisitDeclaredVariablePattern(node DeclaredVariablePattern) {
	this.self._visitToken(node.Keyword(), "", " ")
	this.self._visitNode(node.Type(), "", " ")
	this.self._w(node.Name().Lexeme())
}

func (this *toSourceVisitorObj) VisitDoStatement(node DoStatement) {
	this.self._w("do ")
	this.self._visitNode(node.Body(), "", "")
	this.self._w(" while (")
	this.self._visitNode(node.Condition(), "", "")
	this.self._w(");")
}

func (this *toSourceVisitorObj) VisitDotShorthandConstructorInvocation(node DotShorthandConstructorInvocation) {
	this.self._visitToken(node.ConstKeyword(), "", " ")
	this.self._visitToken(node.Period(), "", "")
	this.self._visitNode(node.ConstructorName(), "", "")
	this.self._visitNode(node.TypeArguments(), "", "")
	this.self._visitNode(node.ArgumentList(), "", "")
}

func (this *toSourceVisitorObj) VisitDotShorthandInvocation(node DotShorthandInvocation) {
	this.self._visitToken(node.Period(), "", "")
	this.self._visitNode(node.MemberName(), "", "")
	this.self._visitNode(node.TypeArguments(), "", "")
	this.self._visitNode(node.ArgumentList(), "", "")
}

func (this *toSourceVisitorObj) VisitDotShorthandPropertyAccess(node DotShorthandPropertyAccess) {
	this.self._visitToken(node.Period(), "", "")
	this.self._visitNode(node.PropertyName(), "", "")
}

func (this *toSourceVisitorObj) VisitDottedName(node DottedName) {
	for _, token := range node.Tokens() {
		this.self._w(token.Lexeme())
	}
}

func (this *toSourceVisitorObj) VisitDoubleLiteral(node DoubleLiteral) {
	this.self._w(node.Literal().Lexeme())
}

func (this *toSourceVisitorObj) VisitEmptyClassBody(node EmptyClassBody) {
	this.self._w(";")
}

func (this *toSourceVisitorObj) VisitEmptyEnumBody(node EmptyEnumBody) {
	this.self._w(";")
}

func (this *toSourceVisitorObj) VisitEmptyFunctionBody(node EmptyFunctionBody) {
	this.self._w(";")
}

func (this *toSourceVisitorObj) VisitEmptyStatement(node EmptyStatement) {
	this.self._w(";")
}

func (this *toSourceVisitorObj) VisitEnumConstantArguments(node EnumConstantArguments) {
	this.self._visitNode(node.TypeArguments(), "", "")
	this.self._visitNode(node.ConstructorSelector(), "", "")
	this.self._visitNode(node.ArgumentList(), "", "")
}

func (this *toSourceVisitorObj) VisitEnumConstantDeclaration(node EnumConstantDeclaration) {
	this.self._visitNodeList(node.Metadata(), "", " ", " ")
	this.self._visitToken(node.AugmentKeyword(), "", " ")
	this.self._visitToken(node.Name(), "", "")
	this.self._visitNode(node.Arguments(), "", "")
}

func (this *toSourceVisitorObj) VisitEnumDeclaration(node EnumDeclaration) {
	this.self._visitNodeList(node.Metadata(), "", " ", " ")
	this.self._visitToken(node.AugmentKeyword(), "", " ")
	this.self._w("enum ")
	this.self._visitNode(node.NamePart(), "", "")
	this.self._visitNode(node.WithClause(), " ", "")
	this.self._visitNode(node.ImplementsClause(), " ", "")
	this.self._visitNode(node.Body(), "", "")
}

func (this *toSourceVisitorObj) VisitExportDirective(node ExportDirective) {
	this.self._visitNodeList(node.Metadata(), "", " ", " ")
	this.self._w("export ")
	this.self._visitNode(node.Uri(), "", "")
	this.self._visitNodeList(node.Configurations(), " ", " ", "")
	this.self._visitNodeList(node.Combinators(), " ", " ", "")
	this.self._w(";")
}

func (this *toSourceVisitorObj) VisitExpressionFunctionBody(node ExpressionFunctionBody) {
	var keyword Token = node.Keyword()
	if keyword != nil {
		this.self._w(keyword.Lexeme())
		if node.Star() != nil {
			this.self._w("*")
		}
		this.self._w(" ")
	}
	this.self._w(node.FunctionDefinition().Lexeme() + " ")
	this.self._visitNode(node.Expression(), "", "")
	if node.Semicolon() != nil {
		this.self._w(";")
	}
}

func (this *toSourceVisitorObj) VisitExpressionStatement(node ExpressionStatement) {
	this.self._visitNode(node.Expression(), "", "")
	this.self._w(";")
}

func (this *toSourceVisitorObj) VisitExtendsClause(node ExtendsClause) {
	this.self._w("extends ")
	this.self._visitNode(node.Superclass(), "", "")
}

func (this *toSourceVisitorObj) VisitExtensionDeclaration(node ExtensionDeclaration) {
	this.self._visitNodeList(node.Metadata(), "", " ", " ")
	this.self._visitToken(node.AugmentKeyword(), "", " ")
	this.self._visitToken(node.ExtensionKeyword(), "", " ")
	this.self._visitToken(node.TypeKeyword(), "", " ")
	this.self._visitToken(node.Name(), "", "")
	this.self._visitNode(node.TypeParameters(), "", "")
	this.self._visitNode(node.OnClause(), " ", "")
	this.self._visitNode(node.Body(), "", "")
}

func (this *toSourceVisitorObj) VisitExtensionOnClause(node ExtensionOnClause) {
	this.self._w("on ")
	this.self._visitNode(node.ExtendedType(), "", "")
}

func (this *toSourceVisitorObj) VisitExtensionOverride(node ExtensionOverride) {
	this.self._visitNode(node.ImportPrefix(), "", "")
	this.self._visitToken(node.Name(), "", "")
	this.self._visitNode(node.TypeArguments(), "", "")
	this.self._visitNode(node.ArgumentList(), "", "")
}

func (this *toSourceVisitorObj) VisitExtensionTypeDeclaration(node ExtensionTypeDeclaration) {
	this.self._visitNodeList(node.Metadata(), "", " ", " ")
	this.self._visitToken(node.AugmentKeyword(), "", " ")
	this.self._visitToken(node.ExtensionKeyword(), "", " ")
	this.self._visitToken(node.TypeKeyword(), "", " ")
	this.self._visitNode(node.NamePart(), "", "")
	this.self._visitNode(node.ImplementsClause(), " ", "")
	this.self._visitNode(node.Body(), "", "")
}

func (this *toSourceVisitorObj) VisitFieldDeclaration(node FieldDeclaration) {
	this.self._visitNodeList(node.Metadata(), "", " ", " ")
	this.self._visitToken(node.AugmentKeyword(), "", " ")
	this.self._visitToken(node.ExternalKeyword(), "", " ")
	this.self._visitToken(node.StaticKeyword(), "", " ")
	this.self._visitToken(node.AbstractKeyword(), "", " ")
	this.self._visitToken(node.CovariantKeyword(), "", " ")
	this.self._visitNode(node.Fields(), "", "")
	this.self._w(";")
}

func (this *toSourceVisitorObj) VisitFieldFormalParameter(node FieldFormalParameter) {
	this.self._visitFormalParameterHeader(node)
	this.self._w("this.")
	this.self._visitToken(node.Name(), "", "")
	this.self._visitNode(node.FunctionTypedSuffix(), "", "")
	this.self._visitNode(node.DefaultClause(), "", "")
}

func (this *toSourceVisitorObj) VisitForEachPartsWithDeclaration(node ForEachPartsWithDeclaration) {
	this.self._visitNode(node.LoopVariable(), "", "")
	this.self._w(" in ")
	this.self._visitNode(node.Iterable(), "", "")
}

func (this *toSourceVisitorObj) VisitForEachPartsWithIdentifier(node ForEachPartsWithIdentifier) {
	this.self._visitNode(node.Identifier(), "", "")
	this.self._w(" in ")
	this.self._visitNode(node.Iterable(), "", "")
}

func (this *toSourceVisitorObj) VisitForEachPartsWithPattern(node ForEachPartsWithPattern) {
	this.self._visitNodeList(node.Metadata(), "", " ", " ")
	this.self._visitToken(node.Keyword(), "", " ")
	this.self._visitNode(node.Pattern(), "", "")
	this.self._w(" in ")
	this.self._visitNode(node.Iterable(), "", "")
}

func (this *toSourceVisitorObj) VisitForElement(node ForElement) {
	this.self._visitToken(node.AwaitKeyword(), "", " ")
	this.self._w("for (")
	this.self._visitNode(node.ForLoopParts(), "", "")
	this.self._w(") ")
	this.self._visitNode(node.Body(), "", "")
}

func (this *toSourceVisitorObj) VisitFormalParameterDefaultClause(node FormalParameterDefaultClause) {
	if node.Separator().Lexeme() != ":" {
		this.self._w(" ")
	}
	this.self._w(node.Separator().Lexeme())
	this.self._visitNode(node.Value(), " ", "")
}

func (this *toSourceVisitorObj) VisitFormalParameterList(node FormalParameterList) {
	var groupEnd *string
	this.self._w("(")
	var parameters NodeList[FormalParameter] = node.Parameters()
	var size int = len(parameters.Slice())
	for i := 0; i < size; i++ {
		var parameter FormalParameter = parameters.OpIndex(i)
		if i > 0 {
			this.self._w(", ")
		}
		if groupEnd == nil && node.LeftDelimiter() != nil && !parameter.IsRequiredPositional() {
			groupEnd = rtPtr(node.RightDelimiter().Lexeme())
			this.self._w(node.LeftDelimiter().Lexeme())
		}
		parameter.Accept(this.self)
	}
	if groupEnd != nil {
		this.self._w((*groupEnd))
	}
	this.self._w(")")
}

func (this *toSourceVisitorObj) VisitForPartsWithDeclarations(node ForPartsWithDeclarations) {
	this.self._visitNode(node.Variables(), "", "")
	this.self._w(";")
	this.self._visitNode(node.Condition(), " ", "")
	this.self._w(";")
	this.self._visitNodeList(node.Updaters(), " ", ", ", "")
}

func (this *toSourceVisitorObj) VisitForPartsWithExpression(node ForPartsWithExpression) {
	this.self._visitNode(node.Initialization(), "", "")
	this.self._w(";")
	this.self._visitNode(node.Condition(), " ", "")
	this.self._w(";")
	this.self._visitNodeList(node.Updaters(), " ", ", ", "")
}

func (this *toSourceVisitorObj) VisitForPartsWithPattern(node ForPartsWithPattern) {
	this.self._visitNode(node.Variables(), "", "")
	this.self._w("; ")
	this.self._visitNode(node.Condition(), "", "")
	this.self._w("; ")
	this.self._visitNodeList(node.Updaters(), "", ", ", "")
}

func (this *toSourceVisitorObj) VisitForStatement(node ForStatement) {
	if node.AwaitKeyword() != nil {
		this.self._w("await ")
	}
	this.self._w("for (")
	this.self._visitNode(node.ForLoopParts(), "", "")
	this.self._w(") ")
	this.self._visitNode(node.Body(), "", "")
}

func (this *toSourceVisitorObj) VisitFunctionDeclaration(node FunctionDeclaration) {
	this.self._visitNodeList(node.Metadata(), "", " ", " ")
	this.self._visitToken(node.AugmentKeyword(), "", " ")
	this.self._visitToken(node.ExternalKeyword(), "", " ")
	this.self._visitNode(node.ReturnType(), "", " ")
	this.self._visitToken(node.PropertyKeyword(), "", " ")
	this.self._visitToken(node.Name(), "", "")
	this.self._visitNode(node.FunctionExpression(), "", "")
}

func (this *toSourceVisitorObj) VisitFunctionDeclarationStatement(node FunctionDeclarationStatement) {
	this.self._visitNode(node.FunctionDeclaration(), "", "")
}

func (this *toSourceVisitorObj) VisitFunctionExpression(node FunctionExpression) {
	this.self._visitNode(node.TypeParameters(), "", "")
	this.self._visitNode(node.Parameters(), "", "")
	this.self._visitFunctionBody(node.Body())
}

func (this *toSourceVisitorObj) VisitFunctionExpressionInvocation(node FunctionExpressionInvocation) {
	this.self._visitNode(node.Function(), "", "")
	this.self._visitNode(node.TypeArguments(), "", "")
	this.self._visitNode(node.ArgumentList(), "", "")
}

func (this *toSourceVisitorObj) VisitFunctionReference(node FunctionReference) {
	this.self._visitNode(node.Function(), "", "")
	this.self._visitNode(node.TypeArguments(), "", "")
}

func (this *toSourceVisitorObj) VisitFunctionTypeAlias(node FunctionTypeAlias) {
	this.self._visitNodeList(node.Metadata(), "", " ", " ")
	this.self._visitToken(node.AugmentKeyword(), "", " ")
	this.self._w("typedef ")
	this.self._visitNode(node.ReturnType(), "", " ")
	this.self._visitToken(node.Name(), "", "")
	this.self._visitNode(node.TypeParameters(), "", "")
	this.self._visitNode(node.Parameters(), "", "")
	this.self._w(";")
}

func (this *toSourceVisitorObj) VisitFunctionTypedFormalParameterSuffix(node FunctionTypedFormalParameterSuffix) {
	this.self._visitNode(node.TypeParameters(), "", "")
	this.self._visitNode(node.FormalParameters(), "", "")
	if node.Question() != nil {
		this.self._w("?")
	}
}

func (this *toSourceVisitorObj) VisitGenericFunctionType(node GenericFunctionType) {
	this.self._visitNode(node.ReturnType(), "", "")
	this.self._w(" Function")
	this.self._visitNode(node.TypeParameters(), "", "")
	this.self._visitNode(node.Parameters(), "", "")
	if node.Question() != nil {
		this.self._w("?")
	}
}

func (this *toSourceVisitorObj) VisitGenericTypeAlias(node GenericTypeAlias) {
	this.self._visitNodeList(node.Metadata(), "", " ", " ")
	this.self._visitToken(node.AugmentKeyword(), "", " ")
	this.self._w("typedef ")
	this.self._visitToken(node.Name(), "", "")
	this.self._visitNode(node.TypeParameters(), "", "")
	this.self._w(" = ")
	this.self._visitNode(node.Type(), "", "")
	this.self._w(";")
}

func (this *toSourceVisitorObj) VisitGuardedPattern(node GuardedPattern) {
	this.self._visitNode(node.Pattern(), "", "")
	this.self._visitNode(node.WhenClause(), " ", "")
}

func (this *toSourceVisitorObj) VisitHideCombinator(node HideCombinator) {
	this.self._w("hide ")
	this.self._visitNodeList(node.HiddenNames(), "", ", ", "")
}

func (this *toSourceVisitorObj) VisitIfElement(node IfElement) {
	this.self._w("if (")
	this.self._visitNode(node.Expression(), "", "")
	this.self._visitNode(node.CaseClause(), " ", "")
	this.self._w(") ")
	this.self._visitNode(node.ThenElement(), "", "")
	this.self._visitNode(node.ElseElement(), " else ", "")
}

func (this *toSourceVisitorObj) VisitIfStatement(node IfStatement) {
	this.self._w("if (")
	this.self._visitNode(node.Expression(), "", "")
	this.self._visitNode(node.CaseClause(), " ", "")
	this.self._w(") ")
	this.self._visitNode(node.ThenStatement(), "", "")
	this.self._visitNode(node.ElseStatement(), " else ", "")
}

func (this *toSourceVisitorObj) VisitImplementsClause(node ImplementsClause) {
	this.self._w("implements ")
	this.self._visitNodeList(node.Interfaces(), "", ", ", "")
}

func (this *toSourceVisitorObj) VisitImplicitCallReference(node ImplicitCallReference) {
	this.self._visitNode(node.Expression(), "", "")
	this.self._visitNode(node.TypeArguments(), "", "")
}

func (this *toSourceVisitorObj) VisitImportDirective(node ImportDirective) {
	this.self._visitNodeList(node.Metadata(), "", " ", " ")
	this.self._w("import ")
	this.self._visitNode(node.Uri(), "", "")
	this.self._visitNodeList(node.Configurations(), " ", " ", "")
	if node.DeferredKeyword() != nil {
		this.self._w(" deferred")
	}
	this.self._visitNode(node.Prefix(), " as ", "")
	this.self._visitNodeList(node.Combinators(), " ", " ", "")
	this.self._w(";")
}

func (this *toSourceVisitorObj) VisitImportPrefixReference(node ImportPrefixReference) {
	this.self._w(node.Name().Lexeme())
	this.self._w(".")
}

func (this *toSourceVisitorObj) VisitIndexExpression(node IndexExpression) {
	if node.IsCascaded() {
		this.self._visitToken(node.Period(), "", "")
	} else {
		this.self._visitNode(node.Target(), "", "")
	}
	this.self._visitToken(node.Question(), "", "")
	this.self._visitToken(node.LeftBracket(), "", "")
	this.self._visitNode(node.Index(), "", "")
	this.self._visitToken(node.RightBracket(), "", "")
}

func (this *toSourceVisitorObj) VisitInstanceCreationExpression(node InstanceCreationExpression) {
	this.self._visitToken(node.Keyword(), "", " ")
	this.self._visitNode(node.ConstructorName(), "", "")
	this.self._visitNode(node.ArgumentList(), "", "")
}

func (this *toSourceVisitorObj) VisitIntegerLiteral(node IntegerLiteral) {
	this.self._w(node.Literal().Lexeme())
}

func (this *toSourceVisitorObj) VisitInterpolationExpression(node InterpolationExpression) {
	if node.RightBracket() != nil {
		this.self._w("${")
		this.self._visitNode(node.Expression(), "", "")
		this.self._w("}")
	} else {
		this.self._w("$")
		this.self._visitNode(node.Expression(), "", "")
	}
}

func (this *toSourceVisitorObj) VisitInterpolationString(node InterpolationString) {
	this.self._w(node.Contents().Lexeme())
}

func (this *toSourceVisitorObj) VisitIsExpression(node IsExpression) {
	this.self._visitNode(node.Expression(), "", "")
	if node.NotOperator() == nil {
		this.self._w(" is ")
	} else {
		this.self._w(" is! ")
	}
	this.self._visitNode(node.Type(), "", "")
}

func (this *toSourceVisitorObj) VisitLabel(node Label) {
	this.self._visitToken(node.Name(), "", "")
	this.self._w(":")
}

func (this *toSourceVisitorObj) VisitLabeledStatement(node LabeledStatement) {
	this.self._visitNodeList(node.Labels(), "", " ", " ")
	this.self._visitNode(node.Statement(), "", "")
}

func (this *toSourceVisitorObj) VisitLabelReference(node LabelReference) {
	this.self._visitToken(node.Name(), "", "")
}

func (this *toSourceVisitorObj) VisitLibraryDirective(node LibraryDirective) {
	this.self._visitNodeList(node.Metadata(), "", " ", " ")
	this.self._w("library ")
	this.self._visitNode(node.Name(), "", "")
	this.self._w(";")
}

func (this *toSourceVisitorObj) VisitListLiteral(node ListLiteral) {
	this.self._visitToken(node.ConstKeyword(), "", " ")
	this.self._visitNode(node.TypeArguments(), "", "")
	this.self._w("[")
	this.self._visitNodeList(node.Elements(), "", ", ", "")
	this.self._w("]")
}

func (this *toSourceVisitorObj) VisitListPattern(node ListPattern) {
	this.self._visitNode(node.TypeArguments(), "", "")
	this.self._w("[")
	this.self._visitNodeList(node.Elements(), "", ", ", "")
	this.self._w("]")
}

func (this *toSourceVisitorObj) VisitLogicalAndPattern(node LogicalAndPattern) {
	this.self._visitNode(node.LeftOperand(), "", "")
	this.self._w(" ")
	this.self._w(node.Operator().Lexeme())
	this.self._w(" ")
	this.self._visitNode(node.RightOperand(), "", "")
}

func (this *toSourceVisitorObj) VisitLogicalOrPattern(node LogicalOrPattern) {
	this.self._visitNode(node.LeftOperand(), "", "")
	this.self._w(" ")
	this.self._w(node.Operator().Lexeme())
	this.self._w(" ")
	this.self._visitNode(node.RightOperand(), "", "")
}

func (this *toSourceVisitorObj) VisitMapLiteralEntry(node MapLiteralEntry) {
	this.self._visitNode(node.Key(), "", "")
	this.self._w(" : ")
	this.self._visitNode(node.Value(), "", "")
}

func (this *toSourceVisitorObj) VisitMapPattern(node MapPattern) {
	this.self._visitNode(node.TypeArguments(), "", "")
	this.self._w("{")
	this.self._visitNodeList(node.Elements(), "", ", ", "")
	this.self._w("}")
}

func (this *toSourceVisitorObj) VisitMapPatternEntry(node MapPatternEntry) {
	this.self._visitNode(node.Key(), "", "")
	this.self._w(": ")
	this.self._visitNode(node.Value(), "", "")
}

func (this *toSourceVisitorObj) VisitMethodDeclaration(node MethodDeclaration) {
	this.self._visitNodeList(node.Metadata(), "", " ", " ")
	this.self._visitToken(node.AugmentKeyword(), "", " ")
	this.self._visitToken(node.ExternalKeyword(), "", " ")
	this.self._visitToken(node.ModifierKeyword(), "", " ")
	this.self._visitNode(node.ReturnType(), "", " ")
	this.self._visitToken(node.PropertyKeyword(), "", " ")
	this.self._visitToken(node.OperatorKeyword(), "", " ")
	this.self._visitToken(node.Name(), "", "")
	if !node.IsGetter() {
		this.self._visitNode(node.TypeParameters(), "", "")
		this.self._visitNode(node.Parameters(), "", "")
	}
	this.self._visitFunctionBody(node.Body())
}

func (this *toSourceVisitorObj) VisitMethodInvocation(node MethodInvocation) {
	this.self._visitNode(node.Target(), "", "")
	this.self._visitToken(node.Operator(), "", "")
	this.self._visitNode(node.MethodName(), "", "")
	this.self._visitNode(node.TypeArguments(), "", "")
	this.self._visitNode(node.ArgumentList(), "", "")
}

func (this *toSourceVisitorObj) VisitMixinDeclaration(node MixinDeclaration) {
	this.self._visitNodeList(node.Metadata(), "", " ", " ")
	this.self._visitToken(node.AugmentKeyword(), "", " ")
	this.self._visitToken(node.BaseKeyword(), "", " ")
	this.self._w("mixin ")
	this.self._visitToken(node.Name(), "", "")
	this.self._visitNode(node.TypeParameters(), "", "")
	this.self._visitNode(node.OnClause(), " ", "")
	this.self._visitNode(node.ImplementsClause(), " ", "")
	this.self._visitNode(node.Body(), "", "")
}

func (this *toSourceVisitorObj) VisitMixinOnClause(node MixinOnClause) {
	this.self._w("on ")
	this.self._visitNodeList(node.SuperclassConstraints(), "", ", ", "")
}

func (this *toSourceVisitorObj) VisitNamedArgument(node NamedArgument) {
	this.self._visitToken(node.Name(), "", "")
	this.self._visitToken(node.Colon(), "", "")
	this.self._visitNode(node.ArgumentExpression(), " ", "")
}

func (this *toSourceVisitorObj) VisitNamedType(node NamedType) {
	this.self._visitNode(node.ImportPrefix(), "", "")
	this.self._visitToken(node.Name(), "", "")
	this.self._visitNode(node.TypeArguments(), "", "")
	if node.Question() != nil {
		this.self._w("?")
	}
}

func (this *toSourceVisitorObj) VisitNameWithTypeParameters(node NameWithTypeParameters) {
	this.self._visitToken(node.TypeName(), "", "")
	this.self._visitNode(node.TypeParameters(), "", "")
}

func (this *toSourceVisitorObj) VisitNativeClause(node NativeClause) {
	this.self._w("native ")
	this.self._visitNode(node.Name(), "", "")
}

func (this *toSourceVisitorObj) VisitNativeFunctionBody(node NativeFunctionBody) {
	this.self._w("native ")
	this.self._visitNode(node.StringLiteral(), "", "")
	this.self._w(";")
}

func (this *toSourceVisitorObj) VisitNullAssertPattern(node NullAssertPattern) {
	this.self._visitNode(node.Pattern(), "", "")
	this.self._w(node.Operator().Lexeme())
}

func (this *toSourceVisitorObj) VisitNullAwareElement(node NullAwareElement) {
	this.self._w(node.Question().Lexeme())
	this.self._visitNode(node.Value(), "", "")
}

func (this *toSourceVisitorObj) VisitNullCheckPattern(node NullCheckPattern) {
	this.self._visitNode(node.Pattern(), "", "")
	this.self._w(node.Operator().Lexeme())
}

func (this *toSourceVisitorObj) VisitNullLiteral(node NullLiteral) {
	this.self._w("null")
}

func (this *toSourceVisitorObj) VisitObjectPattern(node ObjectPattern) {
	this.self._visitNode(node.Type(), "", "")
	this.self._w("(")
	this.self._visitNodeList(node.Fields(), "", ", ", "")
	this.self._w(")")
}

func (this *toSourceVisitorObj) VisitParenthesizedExpression(node ParenthesizedExpression) {
	this.self._w("(")
	this.self._visitNode(node.Expression(), "", "")
	this.self._w(")")
}

func (this *toSourceVisitorObj) VisitParenthesizedPattern(node ParenthesizedPattern) {
	this.self._w("(")
	this.self._visitNode(node.Pattern(), "", "")
	this.self._w(")")
}

func (this *toSourceVisitorObj) VisitPartDirective(node PartDirective) {
	this.self._visitNodeList(node.Metadata(), "", " ", " ")
	this.self._w("part ")
	this.self._visitNode(node.Uri(), "", "")
	this.self._w(";")
}

func (this *toSourceVisitorObj) VisitPartOfDirective(node PartOfDirective) {
	this.self._visitNodeList(node.Metadata(), "", " ", " ")
	this.self._w("part of ")
	this.self._visitNode(node.LibraryName(), "", "")
	this.self._visitNode(node.Uri(), "", "")
	this.self._w(";")
}

func (this *toSourceVisitorObj) VisitPatternAssignment(node PatternAssignment) {
	this.self._visitNode(node.Pattern(), "", "")
	this.self._w(" = ")
	this.self._visitNode(node.Expression(), "", "")
}

func (this *toSourceVisitorObj) VisitPatternField(node PatternField) {
	this.self._visitNode(node.Name(), "", " ")
	this.self._visitNode(node.Pattern(), "", "")
}

func (this *toSourceVisitorObj) VisitPatternFieldName(node PatternFieldName) {
	this.self._visitToken(node.Name(), "", "")
	this.self._w(":")
}

func (this *toSourceVisitorObj) VisitPatternVariableDeclaration(node PatternVariableDeclaration) {
	this.self._visitNodeList(node.Metadata(), "", " ", " ")
	this.self._w(node.Keyword().Lexeme())
	this.self._w(" ")
	this.self._visitNode(node.Pattern(), "", "")
	this.self._w(" = ")
	this.self._visitNode(node.Expression(), "", "")
}

func (this *toSourceVisitorObj) VisitPatternVariableDeclarationStatement(node PatternVariableDeclarationStatement) {
	this.self._visitNode(node.Declaration(), "", "")
	this.self._w(";")
}

func (this *toSourceVisitorObj) VisitPostfixExpression(node PostfixExpression) {
	this.self._writeOperand(node, node.Operand())
	this.self._w(node.Operator().Lexeme())
}

func (this *toSourceVisitorObj) VisitPrefixedIdentifier(node PrefixedIdentifier) {
	this.self._visitNode(node.Prefix(), "", "")
	this.self._w(".")
	this.self._visitNode(node.Identifier(), "", "")
}

func (this *toSourceVisitorObj) VisitPrefixExpression(node PrefixExpression) {
	this.self._w(node.Operator().Lexeme())
	this.self._writeOperand(node, node.Operand())
}

func (this *toSourceVisitorObj) VisitPrimaryConstructorBody(node PrimaryConstructorBody) {
	this.self._visitNodeList(node.Metadata(), "", " ", " ")
	this.self._visitToken(node.ThisKeyword(), "", "")
	if len(node.Initializers().Slice()) > 0 {
		this.self._visitToken(node.Colon(), " ", " ")
		this.self._visitNodeList(node.Initializers(), "", ", ", "")
	}
	this.self._visitFunctionBody(node.Body())
}

func (this *toSourceVisitorObj) VisitPrimaryConstructorDeclaration(node PrimaryConstructorDeclaration) {
	this.self._visitToken(node.ConstKeyword(), "", " ")
	this.self._visitToken(node.TypeName(), "", "")
	this.self._visitNode(node.TypeParameters(), "", "")
	this.self._visitNode(node.ConstructorName(), "", "")
	this.self._visitNode(node.FormalParameters(), "", "")
}

func (this *toSourceVisitorObj) VisitPrimaryConstructorName(node PrimaryConstructorName) {
	this.self._visitToken(node.Period(), "", "")
	this.self._visitToken(node.Name(), "", "")
}

func (this *toSourceVisitorObj) VisitPropertyAccess(node PropertyAccess) {
	if node.IsCascaded() {
		this.self._w(node.Operator().Lexeme())
	} else {
		this.self._visitNode(node.Target(), "", "")
		this.self._w(node.Operator().Lexeme())
	}
	this.self._visitNode(node.PropertyName(), "", "")
}

func (this *toSourceVisitorObj) VisitRecordLiteral(node RecordLiteral) {
	this.self._visitToken(node.LeftParenthesis(), "", "")
	this.self._visitNodeList(node.Fields(), "", ", ", "")
	this.self._visitToken(node.RightParenthesis(), "", "")
}

func (this *toSourceVisitorObj) VisitRecordLiteralNamedField(node RecordLiteralNamedField) {
	this.self._visitToken(node.Name(), "", "")
	this.self._visitToken(node.Colon(), "", "")
	this.self._visitNode(node.FieldExpression(), " ", "")
}

func (this *toSourceVisitorObj) VisitRecordPattern(node RecordPattern) {
	var fields NodeList[PatternField] = node.Fields()
	this.self._w("(")
	this.self._visitNodeList(fields, "", ", ", "")
	if len(fields.Slice()) == 1 {
		this.self._w(",")
	}
	this.self._w(")")
}

func (this *toSourceVisitorObj) VisitRecordTypeAnnotation(node RecordTypeAnnotation) {
	var positionalFields NodeList[RecordTypeAnnotationPositionalField] = node.PositionalFields()
	var namedFields RecordTypeAnnotationNamedFields = node.NamedFields()
	this.self._w("(")
	if len(positionalFields.Slice()) > 0 {
		this.self._visitNodeList(positionalFields, "", ", ", "")
		if namedFields != nil {
			this.self._w(", ")
		}
	}
	this.self._visitNode(namedFields, "", "")
	this.self._w(")")
	if node.Question() != nil {
		this.self._w("?")
	}
}

func (this *toSourceVisitorObj) VisitRecordTypeAnnotationNamedField(node RecordTypeAnnotationNamedField) {
	this.self._visitNode(node.Type(), "", "")
	this.self._w(" ")
	this.self._w(node.Name())
}

func (this *toSourceVisitorObj) VisitRecordTypeAnnotationNamedFields(node RecordTypeAnnotationNamedFields) {
	this.self._w("{")
	this.self._visitNodeList(node.Fields(), "", ", ", "")
	this.self._w("}")
}

func (this *toSourceVisitorObj) VisitRecordTypeAnnotationPositionalField(node RecordTypeAnnotationPositionalField) {
	this.self._visitNode(node.Type(), "", "")
	if node.Name() != nil {
		this.self._w(" ")
		this.self._w(node.Name())
	}
}

func (this *toSourceVisitorObj) VisitRedirectingConstructorInvocation(node RedirectingConstructorInvocation) {
	this.self._w("this")
	this.self._visitNode(node.ConstructorName(), ".", "")
	this.self._visitNode(node.ArgumentList(), "", "")
}

func (this *toSourceVisitorObj) VisitRegularFormalParameter(node RegularFormalParameter) {
	this.self._visitFormalParameterHeader(node)
	this.self._visitToken(node.Name(), "", "")
	this.self._visitNode(node.FunctionTypedSuffix(), "", "")
	this.self._visitNode(node.DefaultClause(), "", "")
}

func (this *toSourceVisitorObj) VisitRelationalPattern(node RelationalPattern) {
	this.self._w(node.Operator().Lexeme())
	this.self._w(" ")
	this.self._visitNode(node.Operand(), "", "")
}

func (this *toSourceVisitorObj) VisitRestPatternElement(node RestPatternElement) {
	this.self._w(node.Operator().Lexeme())
	this.self._visitNode(node.Pattern(), "", "")
}

func (this *toSourceVisitorObj) VisitRethrowExpression(node RethrowExpression) {
	this.self._w("rethrow")
}

func (this *toSourceVisitorObj) VisitReturnStatement(node ReturnStatement) {
	var expression Expression = node.Expression()
	if expression == nil {
		this.self._w("return;")
	} else {
		this.self._w("return ")
		expression.Accept(this.self)
		this.self._w(";")
	}
}

func (this *toSourceVisitorObj) VisitScriptTag(node ScriptTag) {
	this.self._w(node.ScriptTag().Lexeme())
}

func (this *toSourceVisitorObj) VisitSetOrMapLiteral(node SetOrMapLiteral) {
	this.self._visitToken(node.ConstKeyword(), "", " ")
	this.self._visitNode(node.TypeArguments(), "", "")
	this.self._w("{")
	this.self._visitNodeList(node.Elements(), "", ", ", "")
	this.self._w("}")
}

func (this *toSourceVisitorObj) VisitShowCombinator(node ShowCombinator) {
	this.self._w("show ")
	this.self._visitNodeList(node.ShownNames(), "", ", ", "")
}

func (this *toSourceVisitorObj) VisitSimpleIdentifier(node SimpleIdentifier) {
	this.self._w(node.Token().Lexeme())
}

func (this *toSourceVisitorObj) VisitSimpleStringLiteral(node SimpleStringLiteral) {
	this.self._w(node.Literal().Lexeme())
}

func (this *toSourceVisitorObj) VisitSpreadElement(node SpreadElement) {
	this.self._w(node.SpreadOperator().Lexeme())
	this.self._visitNode(node.Expression(), "", "")
}

func (this *toSourceVisitorObj) VisitStringInterpolation(node StringInterpolation) {
	this.self._visitNodeList(node.Elements(), "", "", "")
}

func (this *toSourceVisitorObj) VisitSuperConstructorInvocation(node SuperConstructorInvocation) {
	this.self._w("super")
	this.self._visitNode(node.ConstructorName(), ".", "")
	this.self._visitNode(node.ArgumentList(), "", "")
}

func (this *toSourceVisitorObj) VisitSuperExpression(node SuperExpression) {
	this.self._w("super")
}

func (this *toSourceVisitorObj) VisitSuperFormalParameter(node SuperFormalParameter) {
	this.self._visitFormalParameterHeader(node)
	this.self._w("super.")
	this.self._visitToken(node.Name(), "", "")
	this.self._visitNode(node.FunctionTypedSuffix(), "", "")
	this.self._visitNode(node.DefaultClause(), "", "")
}

func (this *toSourceVisitorObj) VisitSwitchCase(node SwitchCase) {
	this.self._visitNodeList(node.Labels(), "", " ", " ")
	this.self._w("case ")
	this.self._visitNode(node.Expression(), "", "")
	this.self._w(": ")
	this.self._visitNodeList(node.Statements(), "", " ", "")
}

func (this *toSourceVisitorObj) VisitSwitchDefault(node SwitchDefault) {
	this.self._visitNodeList(node.Labels(), "", " ", " ")
	this.self._w("default: ")
	this.self._visitNodeList(node.Statements(), "", " ", "")
}

func (this *toSourceVisitorObj) VisitSwitchExpression(node SwitchExpression) {
	this.self._w("switch (")
	this.self._visitNode(node.Expression(), "", "")
	this.self._w(") {")
	this.self._visitNodeList(node.Cases(), "", ", ", "")
	this.self._w("}")
}

func (this *toSourceVisitorObj) VisitSwitchExpressionCase(node SwitchExpressionCase) {
	this.self._visitNode(node.GuardedPattern(), "", "")
	this.self._w(" => ")
	this.self._visitNode(node.Expression(), "", "")
}

func (this *toSourceVisitorObj) VisitSwitchPatternCase(node SwitchPatternCase) {
	this.self._visitNodeList(node.Labels(), "", " ", " ")
	this.self._w("case ")
	this.self._visitNode(node.GuardedPattern(), "", "")
	this.self._w(": ")
	this.self._visitNodeList(node.Statements(), "", " ", "")
}

func (this *toSourceVisitorObj) VisitSwitchStatement(node SwitchStatement) {
	this.self._w("switch (")
	this.self._visitNode(node.Expression(), "", "")
	this.self._w(") {")
	this.self._visitNodeList(node.Members(), "", " ", "")
	this.self._w("}")
}

func (this *toSourceVisitorObj) VisitSymbolLiteral(node SymbolLiteral) {
	this.self._w("#")
	var components []Token = node.Components()
	for i := 0; i < len(components); i++ {
		if i > 0 {
			this.self._w(".")
		}
		this.self._w(components[i].Lexeme())
	}
}

func (this *toSourceVisitorObj) VisitThisExpression(node ThisExpression) {
	this.self._w("this")
}

func (this *toSourceVisitorObj) VisitThrowExpression(node ThrowExpression) {
	this.self._w("throw ")
	this.self._visitNode(node.Expression(), "", "")
}

func (this *toSourceVisitorObj) VisitTopLevelVariableDeclaration(node TopLevelVariableDeclaration) {
	this.self._visitNodeList(node.Metadata(), "", " ", " ")
	this.self._visitToken(node.AugmentKeyword(), "", " ")
	this.self._visitToken(node.ExternalKeyword(), "", " ")
	this.self._visitToken(node.AbstractKeyword(), "", " ")
	this.self._visitNode(node.Variables(), "", ";")
}

func (this *toSourceVisitorObj) VisitTryStatement(node TryStatement) {
	this.self._w("try ")
	this.self._visitNode(node.Body(), "", "")
	this.self._visitNodeList(node.CatchClauses(), " ", " ", "")
	this.self._visitNode(node.FinallyBlock(), " finally ", "")
}

func (this *toSourceVisitorObj) VisitTypeArgumentList(node TypeArgumentList) {
	this.self._w("<")
	this.self._visitNodeList(node.Arguments(), "", ", ", "")
	this.self._w(">")
}

func (this *toSourceVisitorObj) VisitTypeLiteral(node TypeLiteral) {
	this.self._visitNode(node.Type(), "", "")
}

func (this *toSourceVisitorObj) VisitTypeParameter(node TypeParameter) {
	this.self._visitNodeList(node.Metadata(), "", " ", " ")
	var varianceKeyword Token = (node).VarianceKeyword()
	if varianceKeyword != nil {
		this.self._w(varianceKeyword.Lexeme() + " ")
	}
	this.self._visitToken(node.Name(), "", "")
	this.self._visitNode(rtAsNil[TypeAnnotationImpl](node.Bound()), " extends ", "")
}

func (this *toSourceVisitorObj) VisitTypeParameterList(node TypeParameterList) {
	this.self._w("<")
	this.self._visitNodeList(node.TypeParameters(), "", ", ", "")
	this.self._w(">")
}

func (this *toSourceVisitorObj) VisitVariableDeclaration(node VariableDeclaration) {
	this.self._visitNodeList(node.Metadata(), "", " ", " ")
	this.self._visitToken(node.Name(), "", "")
	this.self._visitNode(node.Initializer(), " = ", "")
}

func (this *toSourceVisitorObj) VisitVariableDeclarationList(node VariableDeclarationList) {
	this.self._visitNodeList(node.Metadata(), "", " ", " ")
	this.self._visitToken(node.LateKeyword(), "", " ")
	this.self._visitToken(node.Keyword(), "", " ")
	this.self._visitNode(node.Type(), "", " ")
	this.self._visitNodeList(node.Variables(), "", ", ", "")
}

func (this *toSourceVisitorObj) VisitVariableDeclarationStatement(node VariableDeclarationStatement) {
	this.self._visitNode(node.Variables(), "", "")
	this.self._w(";")
}

func (this *toSourceVisitorObj) VisitWhenClause(node WhenClause) {
	this.self._w("when ")
	this.self._visitNode(node.Expression(), "", "")
}

func (this *toSourceVisitorObj) VisitWhileStatement(node WhileStatement) {
	this.self._w("while (")
	this.self._visitNode(node.Condition(), "", "")
	this.self._w(") ")
	this.self._visitNode(node.Body(), "", "")
}

func (this *toSourceVisitorObj) VisitWildcardPattern(node WildcardPattern) {
	this.self._visitToken(node.Keyword(), "", " ")
	this.self._visitNode(node.Type(), "", " ")
	this.self._w(node.Name().Lexeme())
}

func (this *toSourceVisitorObj) VisitWithClause(node WithClause) {
	this.self._w("with ")
	this.self._visitNodeList(node.MixinTypes(), "", ", ", "")
}

func (this *toSourceVisitorObj) VisitYieldStatement(node YieldStatement) {
	if node.Star() != nil {
		this.self._w("yield* ")
	} else {
		this.self._w("yield ")
	}
	this.self._visitNode(node.Expression(), "", "")
	this.self._w(";")
}

func (this *toSourceVisitorObj) _visitFormalParameterHeader(node FormalParameter) {
	this.self._visitNodeList(node.Metadata(), "", " ", " ")
	this.self._visitToken(node.RequiredKeyword(), "", " ")
	this.self._visitToken(node.CovariantKeyword(), "", " ")
	this.self._visitToken(node.ConstFinalOrVarKeyword(), "", " ")
	this.self._visitNode(node.Type(), "", "")
	if node.Type() != nil && (node.Name() != nil || node.FunctionTypedSuffix() != nil) {
		this.self._w(" ")
	}
}

func (this *toSourceVisitorObj) _visitFunctionBody(body FunctionBody) {
	if !(rtIs[EmptyFunctionBody](body)) {
		this.self._w(" ")
	}
	this.self._visitNode(body, "", "")
}

func (this *toSourceVisitorObj) _visitNode(node AstNode, prefix string, suffix string) {
	if !isNilNode(node) {
		this.self._w(prefix)
		node.Accept(this.self)
		this.self._w(suffix)
	}
}

func (this *toSourceVisitorObj) _visitNodeList(list any, prefix string, separator string, suffix string) {
	nodes := listNodes(list)
	var length int = len(nodes)
	if length > 0 {
		this.self._w(prefix)
		for i := 0; i < length; i++ {
			if i > 0 {
				this.self._w(separator)
			}
			nodes[i].Accept(this.self)
		}
		this.self._w(suffix)
	}
}

func (this *toSourceVisitorObj) _visitToken(token Token, prefix string, suffix string) {
	if token != nil {
		this.self._w(prefix)
		this.self._w(token.Lexeme())
		this.self._w(suffix)
	}
}

func (this *toSourceVisitorObj) _writeOperand(node Expression, operand Expression) {
	var needsParenthesis bool = operand.Precedence() < node.Precedence()
	if needsParenthesis {
		this.self._w("(")
	}
	operand.Accept(this.self)
	if needsParenthesis {
		this.self._w(")")
	}
}

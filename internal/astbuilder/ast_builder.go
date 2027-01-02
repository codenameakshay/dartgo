// Hand-maintained port of ast_builder.dart for Dart 3.14.
// Do not regenerate: upstream now builds V2 nodes; this builder retains the V1 AST.

package astbuilder

import (
	"github.com/codenameakshay/dartgo/internal/ast"
	"github.com/codenameakshay/dartgo/internal/diagnostic"
	"github.com/codenameakshay/dartgo/internal/features"
	"github.com/codenameakshay/dartgo/internal/parser"
	"github.com/codenameakshay/dartgo/internal/parser/diag"
	"github.com/codenameakshay/dartgo/internal/scanner"
	"github.com/codenameakshay/dartgo/internal/sdkver"
	"strconv"
	"strings"
)

type AstBuilder struct {
	stackListenerBase
	diagnosticReporter           *FastaErrorReporter
	fileUri                      string
	scriptTag                    *ast.ScriptTag
	directives                   []ast.Directive
	declarations                 []ast.CompilationUnitMember
	invalidNodes                 []ast.Node
	uri                          string
	parser                       *parser.Parser
	classLikeBuilder             classLikeDeclarationBuilder
	isFullAst                    bool
	linkDocComments              bool // see ParseDocComment
	allowNativeClause            bool
	nativeName                   ast.StringLiteral
	parseFunctionBodies          bool
	enableAugmentations          bool
	enableTripleShift            bool
	enableNonFunctionTypeAliases bool
	enableVariance               bool
	enableConstructorTearoffs    bool
	enableNamedArgumentsAnywhere bool
	enableSuperParameters        bool
	enableEnhancedEnums          bool
	enableEnhancedParts          bool
	enableRecords                bool
	enableUnnamedLibraries       bool
	enableInlineClass            bool
	enableSealedClass            bool
	enableClassModifiers         bool
	enableNullAwareElements      bool
	enabledDotShorthands         bool
	enableDigitSeparators        bool
	featureSet                   *features.FeatureSet
	languageVersion              features.LibraryLanguageVersion
	lineInfo                     *ast.LineInfo
}

func (this *AstBuilder) initAstBuilder(errorReporter *diagnostic.Reporter, fileUri string, isFullAst bool, featureSet *features.FeatureSet, languageVersion features.LibraryLanguageVersion, lineInfo *ast.LineInfo, uri *string) {
	this.directives = []ast.Directive{}
	this.declarations = []ast.CompilationUnitMember{}
	this.invalidNodes = []ast.Node{}
	this.allowNativeClause = false
	this.parseFunctionBodies = true
	this.stackListenerBase.initStackListenerBase()
	this.fileUri = fileUri
	this.isFullAst = isFullAst
	this.featureSet = featureSet
	this.languageVersion = languageVersion
	this.lineInfo = lineInfo
	this.diagnosticReporter = NewFastaErrorReporter(errorReporter)
	this.enableAugmentations = featureSet.IsEnabled(features.FeatureAugmentations)
	this.enableTripleShift = featureSet.IsEnabled(features.FeatureTriple_shift)
	this.enableNonFunctionTypeAliases = featureSet.IsEnabled(features.FeatureNonfunction_type_aliases)
	this.enableVariance = featureSet.IsEnabled(features.FeatureVariance)
	this.enableConstructorTearoffs = featureSet.IsEnabled(features.FeatureConstructor_tearoffs)
	this.enableNamedArgumentsAnywhere = featureSet.IsEnabled(features.FeatureNamed_arguments_anywhere)
	this.enableSuperParameters = featureSet.IsEnabled(features.FeatureSuper_parameters)
	this.enableEnhancedEnums = featureSet.IsEnabled(features.FeatureEnhanced_enums)
	this.enableEnhancedParts = featureSet.IsEnabled(features.FeatureEnhanced_parts)
	this.enableRecords = featureSet.IsEnabled(features.FeatureRecords)
	this.enableUnnamedLibraries = featureSet.IsEnabled(features.FeatureUnnamedLibraries)
	this.enableInlineClass = featureSet.IsEnabled(features.FeatureInline_class)
	this.enableSealedClass = featureSet.IsEnabled(features.FeatureSealed_class)
	this.enableClassModifiers = featureSet.IsEnabled(features.FeatureClass_modifiers)
	this.enableNullAwareElements = featureSet.IsEnabled(features.FeatureNull_aware_elements)
	this.enabledDotShorthands = featureSet.IsEnabled(features.FeatureDot_shorthands)
	this.enableDigitSeparators = featureSet.IsEnabled(features.FeatureDigit_separators)
	this.uri = func() string {
		if _v := uri; _v != nil {
			return *_v
		}
		return fileUri
	}()
}

func NewAstBuilder(errorReporter *diagnostic.Reporter, fileUri string, isFullAst bool, featureSet *features.FeatureSet, languageVersion features.LibraryLanguageVersion, lineInfo *ast.LineInfo, uri *string) *AstBuilder {
	this := &AstBuilder{}
	this.initAstBuilder(errorReporter, fileUri, isFullAst, featureSet, languageVersion, lineInfo, uri)
	this.selfStackListener = this
	return this
}

func (this *AstBuilder) DiagnosticReporter() *FastaErrorReporter { return this.diagnosticReporter }

func (this *AstBuilder) FileUri() string { return this.fileUri }

func (this *AstBuilder) ScriptTag() *ast.ScriptTag { return this.scriptTag }

func (this *AstBuilder) SetScriptTag(v *ast.ScriptTag) { this.scriptTag = v }

func (this *AstBuilder) Directives() []ast.Directive { return this.directives }

func (this *AstBuilder) SetDirectives(v []ast.Directive) { this.directives = v }

func (this *AstBuilder) Declarations() []ast.CompilationUnitMember { return this.declarations }

func (this *AstBuilder) SetDeclarations(v []ast.CompilationUnitMember) { this.declarations = v }

func (this *AstBuilder) InvalidNodes() []ast.Node { return this.invalidNodes }

func (this *AstBuilder) SetInvalidNodes(v []ast.Node) { this.invalidNodes = v }

func (this *AstBuilder) Uri() string { return this.uri }

func (this *AstBuilder) Parser() *parser.Parser { return this.parser }

func (this *AstBuilder) SetParser(v *parser.Parser) { this.parser = v }

func (this *AstBuilder) IsFullAst() bool { return this.isFullAst }

func (this *AstBuilder) AllowNativeClause() bool { return this.allowNativeClause }

func (this *AstBuilder) SetAllowNativeClause(v bool) { this.allowNativeClause = v }

func (this *AstBuilder) NativeName() ast.StringLiteral { return this.nativeName }

func (this *AstBuilder) SetNativeName(v ast.StringLiteral) { this.nativeName = v }

func (this *AstBuilder) ParseFunctionBodies() bool { return this.parseFunctionBodies }

func (this *AstBuilder) SetParseFunctionBodies(v bool) { this.parseFunctionBodies = v }

func (this *AstBuilder) EnableAugmentations() bool { return this.enableAugmentations }

func (this *AstBuilder) EnableTripleShift() bool { return this.enableTripleShift }

func (this *AstBuilder) EnableNonFunctionTypeAliases() bool { return this.enableNonFunctionTypeAliases }

func (this *AstBuilder) EnableVariance() bool { return this.enableVariance }

func (this *AstBuilder) EnableConstructorTearoffs() bool { return this.enableConstructorTearoffs }

func (this *AstBuilder) EnableNamedArgumentsAnywhere() bool { return this.enableNamedArgumentsAnywhere }

func (this *AstBuilder) EnableSuperParameters() bool { return this.enableSuperParameters }

func (this *AstBuilder) EnableEnhancedEnums() bool { return this.enableEnhancedEnums }

func (this *AstBuilder) EnableEnhancedParts() bool { return this.enableEnhancedParts }

func (this *AstBuilder) EnableRecords() bool { return this.enableRecords }

func (this *AstBuilder) EnableUnnamedLibraries() bool { return this.enableUnnamedLibraries }

func (this *AstBuilder) EnableInlineClass() bool { return this.enableInlineClass }

func (this *AstBuilder) EnableSealedClass() bool { return this.enableSealedClass }

func (this *AstBuilder) EnableClassModifiers() bool { return this.enableClassModifiers }

func (this *AstBuilder) EnableNullAwareElements() bool { return this.enableNullAwareElements }

func (this *AstBuilder) EnabledDotShorthands() bool { return this.enabledDotShorthands }

func (this *AstBuilder) IsDartLibrary() bool {
	return uriIsScheme(this.Uri(), "dart") || uriIsScheme(this.Uri(), "org-dartlang-sdk")
}

func (this *AstBuilder) AddProblem(message *diag.Message, charOffset int, length int, context []any, wasHandled bool) {
	if (len(this.Directives()) == 0) && pseudoCode(message.Code) == diag.PseudoSharedCodeNonPartOfDirectiveInPart {
		message = diag.DirectiveAfterDeclaration
	}
	this.DiagnosticReporter().ReportMessage(message, charOffset, length)
}

func (this *AstBuilder) BeginAsOperatorType(asOperator *scanner.Token) {
}

func (this *AstBuilder) BeginCascade(token *scanner.Token) {
	this.DebugEvent("beginCascade")
	var expression ast.Expression = cast[ast.Expression](this.Pop(nil))
	this.Push(token)
	if func() bool { _, ok := any(expression).(*ast.CascadeExpression); return ok }() {
		this.Push(expression.(*ast.CascadeExpression))
	} else {
		this.Push(ast.NewCascadeExpression([]ast.Expression{}, expression))
	}
	this.Push(NullValuesCascadeReceiver)
}

func (this *AstBuilder) BeginClassDeclaration(begin *scanner.Token, abstractToken *scanner.Token, sealedToken *scanner.Token, baseToken *scanner.Token, interfaceToken *scanner.Token, finalToken *scanner.Token, augmentToken *scanner.Token, mixinToken *scanner.Token, name *scanner.Token) {
	this.Push(func() *modifiers { _c := NewModifiers(); _c.AbstractKeyword = abstractToken; return _c }())
	if !this.EnableSealedClass() {
		if sealedToken != nil {
			this.reportFeatureNotEnabled(nil, features.FeatureSealed_class, sealedToken)
			sealedToken = nil
		}
	}
	if !this.EnableClassModifiers() {
		if baseToken != nil {
			this.reportFeatureNotEnabled(nil, features.FeatureClass_modifiers, baseToken)
			baseToken = nil
		}
		if interfaceToken != nil {
			this.reportFeatureNotEnabled(nil, features.FeatureClass_modifiers, interfaceToken)
			interfaceToken = nil
		}
		if finalToken != nil {
			this.reportFeatureNotEnabled(nil, features.FeatureClass_modifiers, finalToken)
			finalToken = nil
		}
		if mixinToken != nil {
			this.reportFeatureNotEnabled(nil, features.FeatureClass_modifiers, mixinToken)
			mixinToken = nil
		}
	}
	this.Push(func() any {
		if _v := sealedToken; _v != nil {
			return _v
		}
		return NullValuesToken
	}())
	this.Push(func() any {
		if _v := baseToken; _v != nil {
			return _v
		}
		return NullValuesToken
	}())
	this.Push(func() any {
		if _v := interfaceToken; _v != nil {
			return _v
		}
		return NullValuesToken
	}())
	this.Push(func() any {
		if _v := finalToken; _v != nil {
			return _v
		}
		return NullValuesToken
	}())
	this.Push(func() any {
		if _v := augmentToken; _v != nil {
			return _v
		}
		return NullValuesToken
	}())
	this.Push(func() any {
		if _v := mixinToken; _v != nil {
			return _v
		}
		return NullValuesToken
	}())
}

func (this *AstBuilder) BeginCompilationUnit(token *scanner.Token) {
	this.Push(token)
}

func (this *AstBuilder) BeginConstantPattern(constKeyword *scanner.Token) {
}

func (this *AstBuilder) BeginConstructor(declarationKind parser.DeclarationKind, augmentToken *scanner.Token, externalToken *scanner.Token, staticToken *scanner.Token, covariantToken *scanner.Token, varFinalOrConst *scanner.Token, getOrSet *scanner.Token, newToken *scanner.Token, name *scanner.Token, enclosingDeclarationName *string) {
	this.beginMethod(declarationKind, augmentToken, externalToken, staticToken, covariantToken, varFinalOrConst, newToken, getOrSet, name, enclosingDeclarationName)
}

func (this *AstBuilder) BeginEnumDeclaration(beginToken *scanner.Token, augmentToken *scanner.Token, enumKeyword *scanner.Token, name *scanner.Token) {
}

func (this *AstBuilder) BeginEnumDeclarationPrelude(enumKeyword *scanner.Token) {
}

func (this *AstBuilder) BeginExtensionDeclaration(augmentKeyword *scanner.Token, extensionKeyword *scanner.Token, nameToken *scanner.Token) {
	this.DebugEvent("ExtensionHeader")
	var typeParameters *ast.TypeParameterList = castNil[*ast.TypeParameterList](this.Pop(nil))
	var metadata []*ast.Annotation = castSliceNil[*ast.Annotation](this.Pop(nil))
	var comment *ast.Comment = this.findComment(metadata, extensionKeyword)
	this.classLikeBuilder = NewExtensionDeclarationBuilder(augmentKeyword, comment, extensionKeyword, TokensOpenCurlyBracket(), metadata, nameToken, TokensCloseCurlyBracket(), typeParameters)
}

func (this *AstBuilder) BeginExtensionTypeDeclaration(augmentKeyword *scanner.Token, extensionKeyword *scanner.Token, name *scanner.Token) {
	var typeParameters *ast.TypeParameterList = castNil[*ast.TypeParameterList](this.Pop(nil))
	var metadata []*ast.Annotation = castSliceNil[*ast.Annotation](this.Pop(nil))
	var comment *ast.Comment = this.findComment(metadata, extensionKeyword)
	this.classLikeBuilder = NewExtensionTypeDeclarationBuilder(augmentKeyword, comment, extensionKeyword, TokensOpenCurlyBracket(), metadata, name, TokensCloseCurlyBracket(), typeParameters)
}

func (this *AstBuilder) BeginFactory(declarationKind parser.DeclarationKind, lastConsumed *scanner.Token, augmentToken *scanner.Token, externalToken *scanner.Token, constToken *scanner.Token) {
	this.Push(func() *modifiers {
		_c := NewModifiers()
		_c.AugmentKeyword = augmentToken
		_c.ExternalKeyword = externalToken
		_c.FinalConstOrVarKeyword = constToken
		return _c
	}())
}

func (this *AstBuilder) BeginFormalParameter(token *scanner.Token, kind parser.MemberKind, requiredToken *scanner.Token, covariantToken *scanner.Token, varFinalOrConst *scanner.Token) {
	this.Push(func() *modifiers {
		_c := NewModifiers()
		_c.CovariantKeyword = covariantToken
		_c.FinalConstOrVarKeyword = varFinalOrConst
		_c.RequiredToken = requiredToken
		return _c
	}())
}

func (this *AstBuilder) BeginFormalParameterDefaultValueExpression() {
}

func (this *AstBuilder) BeginIfControlFlow(ifToken *scanner.Token) {
	this.Push(ifToken)
}

func (this *AstBuilder) BeginIsOperatorType(asOperator *scanner.Token) {
}

func (this *AstBuilder) BeginLibraryAugmentation(augmentKeyword *scanner.Token, libraryKeyword *scanner.Token) {
}

func (this *AstBuilder) BeginLiteralString(literalString *scanner.Token) {
	this.DebugEvent("beginLiteralString")
	this.Push(literalString)
}

func (this *AstBuilder) BeginMetadataStar(token *scanner.Token) {
	this.DebugEvent("beginMetadataStar")
}

func (this *AstBuilder) BeginMethod(declarationKind parser.DeclarationKind, augmentToken *scanner.Token, externalToken *scanner.Token, staticToken *scanner.Token, covariantToken *scanner.Token, varFinalOrConst *scanner.Token, getOrSet *scanner.Token, name *scanner.Token, enclosingDeclarationName *string) {
	this.beginMethod(declarationKind, augmentToken, externalToken, staticToken, covariantToken, varFinalOrConst, nil, getOrSet, name, enclosingDeclarationName)
}

func (this *AstBuilder) BeginMixinDeclaration(beginToken *scanner.Token, augmentToken *scanner.Token, baseToken *scanner.Token, mixinKeyword *scanner.Token, name *scanner.Token) {
	if !this.EnableClassModifiers() {
		if baseToken != nil {
			this.reportFeatureNotEnabled(nil, features.FeatureClass_modifiers, baseToken)
			baseToken = nil
		}
	}
	this.Push(func() any {
		if _v := augmentToken; _v != nil {
			return _v
		}
		return NullValuesToken
	}())
	this.Push(func() any {
		if _v := baseToken; _v != nil {
			return _v
		}
		return NullValuesToken
	}())
}

func (this *AstBuilder) BeginNamedMixinApplication(begin *scanner.Token, abstractToken *scanner.Token, sealedToken *scanner.Token, baseToken *scanner.Token, interfaceToken *scanner.Token, finalToken *scanner.Token, augmentToken *scanner.Token, mixinToken *scanner.Token, name *scanner.Token) {
	this.Push(func() *modifiers { _c := NewModifiers(); _c.AbstractKeyword = abstractToken; return _c }())
	if !this.EnableSealedClass() {
		if sealedToken != nil {
			this.reportFeatureNotEnabled(nil, features.FeatureSealed_class, sealedToken)
			sealedToken = nil
		}
	}
	if !this.EnableClassModifiers() {
		if baseToken != nil {
			this.reportFeatureNotEnabled(nil, features.FeatureClass_modifiers, baseToken)
			baseToken = nil
		}
		if interfaceToken != nil {
			this.reportFeatureNotEnabled(nil, features.FeatureClass_modifiers, interfaceToken)
			interfaceToken = nil
		}
		if finalToken != nil {
			this.reportFeatureNotEnabled(nil, features.FeatureClass_modifiers, finalToken)
			finalToken = nil
		}
		if mixinToken != nil {
			this.reportFeatureNotEnabled(nil, features.FeatureClass_modifiers, mixinToken)
			mixinToken = nil
		}
	}
	this.Push(func() any {
		if _v := sealedToken; _v != nil {
			return _v
		}
		return NullValuesToken
	}())
	this.Push(func() any {
		if _v := baseToken; _v != nil {
			return _v
		}
		return NullValuesToken
	}())
	this.Push(func() any {
		if _v := interfaceToken; _v != nil {
			return _v
		}
		return NullValuesToken
	}())
	this.Push(func() any {
		if _v := finalToken; _v != nil {
			return _v
		}
		return NullValuesToken
	}())
	this.Push(func() any {
		if _v := augmentToken; _v != nil {
			return _v
		}
		return NullValuesToken
	}())
	this.Push(func() any {
		if _v := mixinToken; _v != nil {
			return _v
		}
		return NullValuesToken
	}())
}

func (this *AstBuilder) BeginPattern(token *scanner.Token) {
	this.DebugEvent("Pattern")
}

func (this *AstBuilder) BeginPatternGuard(when *scanner.Token) {
	this.DebugEvent("PatternGuard")
}

func (this *AstBuilder) BeginPrimaryConstructor(beginToken *scanner.Token) {
	this.DebugEvent("PrimaryConstructor")
}

func (this *AstBuilder) BeginPrimaryConstructorBody(beginToken *scanner.Token, augmentToken *scanner.Token) {
	this.DebugEvent("PrimaryConstructorBody")
	modifiers := NewModifiers()
	modifiers.AugmentKeyword = augmentToken
	this.Push(modifiers)
}

func (this *AstBuilder) BeginSwitchCaseWhenClause(when *scanner.Token) {
	this.DebugEvent("PatternSwitchCaseGuard")
}

func (this *AstBuilder) BeginTopLevelMethod(lastConsumed *scanner.Token, augmentToken *scanner.Token, externalToken *scanner.Token) {
	this.Push(func() *modifiers {
		_c := NewModifiers()
		_c.AugmentKeyword = augmentToken
		_c.ExternalKeyword = externalToken
		return _c
	}())
}

func (this *AstBuilder) BeginTypeVariable(token *scanner.Token) {
	this.DebugEvent("beginTypeVariable")
	var name *ast.SimpleIdentifier = cast[*ast.SimpleIdentifier](this.Pop(nil))
	var metadata []*ast.Annotation = castSliceNil[*ast.Annotation](this.Pop(nil))
	var comment *ast.Comment = this.findComment(metadata, name.BeginToken())
	var typeParameter *ast.TypeParameter = ast.NewTypeParameter(nil, comment, nil, metadata, name.Token(), nil)
	this.Push(typeParameter)
}

func (this *AstBuilder) BeginVariablesDeclaration(token *scanner.Token, lateToken *scanner.Token, varFinalOrConst *scanner.Token) {
	this.DebugEvent("beginVariablesDeclaration")
	if varFinalOrConst != nil || lateToken != nil {
		this.Push(func() *modifiers {
			_c := NewModifiers()
			_c.FinalConstOrVarKeyword = varFinalOrConst
			_c.LateToken = lateToken
			return _c
		}())
	} else {
		this.Push(NullValuesModifiers)
	}
}

func (this *AstBuilder) BuildInitializer(initializerObject any) ast.ConstructorInitializer {
	if func() bool { _, ok := any(initializerObject).(*ast.FunctionExpressionInvocation); return ok }() {
		var function ast.Expression = initializerObject.(*ast.FunctionExpressionInvocation).Function()
		if func() bool { _, ok := any(function).(*ast.SuperExpression); return ok }() {
			return ast.NewSuperConstructorInvocation(initializerObject.(*ast.FunctionExpressionInvocation).ArgumentList(), nil, nil, function.(*ast.SuperExpression).SuperKeyword())
		}
		if func() bool { _, ok := any(function).(*ast.ThisExpression); return ok }() {
			return ast.NewRedirectingConstructorInvocation(initializerObject.(*ast.FunctionExpressionInvocation).ArgumentList(), nil, nil, function.(*ast.ThisExpression).ThisKeyword())
		}
		return nil
	}
	if func() bool { _, ok := any(initializerObject).(*ast.MethodInvocation); return ok }() {
		var target ast.Expression = initializerObject.(*ast.MethodInvocation).Target()
		if func() bool { _, ok := any(target).(*ast.SuperExpression); return ok }() {
			return ast.NewSuperConstructorInvocation(initializerObject.(*ast.MethodInvocation).ArgumentList(), initializerObject.(*ast.MethodInvocation).MethodName(), initializerObject.(*ast.MethodInvocation).Operator(), target.(*ast.SuperExpression).SuperKeyword())
		}
		if func() bool { _, ok := any(target).(*ast.ThisExpression); return ok }() {
			return ast.NewRedirectingConstructorInvocation(initializerObject.(*ast.MethodInvocation).ArgumentList(), initializerObject.(*ast.MethodInvocation).MethodName(), initializerObject.(*ast.MethodInvocation).Operator(), target.(*ast.ThisExpression).ThisKeyword())
		}
		return this.BuildInitializerTargetExpressionRecovery(target, initializerObject.(*ast.MethodInvocation))
	}
	if func() bool { _, ok := any(initializerObject).(*ast.PropertyAccess); return ok }() {
		return this.BuildInitializerTargetExpressionRecovery(initializerObject.(*ast.PropertyAccess).Target(), initializerObject.(*ast.PropertyAccess))
	}
	if func() bool { _, ok := any(initializerObject).(*ast.AssignmentExpression); return ok }() {
		var thisKeyword *scanner.Token
		var period *scanner.Token
		var fieldName *ast.SimpleIdentifier
		var left ast.Expression = initializerObject.(*ast.AssignmentExpression).LeftHandSide()
		if func() bool { _, ok := any(left).(*ast.PropertyAccess); return ok }() {
			var target ast.Expression = left.(*ast.PropertyAccess).Target()
			if func() bool { _, ok := any(target).(*ast.ThisExpression); return ok }() {
				thisKeyword = target.(*ast.ThisExpression).ThisKeyword()
				period = left.(*ast.PropertyAccess).Operator()
			} else {
			}
			fieldName = left.(*ast.PropertyAccess).PropertyName()
		} else if func() bool { _, ok := any(left).(*ast.SimpleIdentifier); return ok }() {
			fieldName = left.(*ast.SimpleIdentifier)
		} else {
			return nil
		}
		return ast.NewConstructorFieldInitializer(initializerObject.(*ast.AssignmentExpression).Operator(), initializerObject.(*ast.AssignmentExpression).RightHandSide(), fieldName, period, thisKeyword)
	}
	if func() bool { _, ok := any(initializerObject).(*ast.AssertInitializer); return ok }() {
		return initializerObject.(*ast.AssertInitializer)
	}
	if func() bool { _, ok := any(initializerObject).(*ast.IndexExpression); return ok }() {
		return this.BuildInitializerTargetExpressionRecovery(initializerObject.(*ast.IndexExpression).Target(), initializerObject.(*ast.IndexExpression))
	}
	if func() bool { _, ok := any(initializerObject).(*ast.CascadeExpression); return ok }() {
		return this.BuildInitializerTargetExpressionRecovery(initializerObject.(*ast.CascadeExpression).Target(), initializerObject.(*ast.CascadeExpression))
	}
	return nil
}

func (this *AstBuilder) BuildInitializerTargetExpressionRecovery(target ast.Expression, initializerObject any) ast.ConstructorInitializer {
	var argumentList *ast.ArgumentList
	for {
		if func() bool { _, ok := any(target).(*ast.FunctionExpressionInvocation); return ok }() {
			argumentList = target.(*ast.FunctionExpressionInvocation).ArgumentList()
			target = target.(*ast.FunctionExpressionInvocation).Function()
		} else if func() bool { _, ok := any(target).(*ast.MethodInvocation); return ok }() {
			argumentList = target.(*ast.MethodInvocation).ArgumentList()
			target = target.(*ast.MethodInvocation).Target()
		} else if func() bool { _, ok := any(target).(*ast.PropertyAccess); return ok }() {
			argumentList = nil
			target = target.(*ast.PropertyAccess).Target()
		} else {
			break
		}
	}
	if func() bool { _, ok := any(target).(*ast.SuperExpression); return ok }() {
		this.HandleRecoverableError(diag.InvalidSuperInInitializer, target.(*ast.SuperExpression).SuperKeyword(), target.(*ast.SuperExpression).SuperKeyword())
		return ast.NewSuperConstructorInvocation(func() *ast.ArgumentList {
			if _v := argumentList; _v != nil {
				return _v
			}
			return this.syntheticArgumentList(target.(*ast.SuperExpression).SuperKeyword())
		}(), nil, nil, target.(*ast.SuperExpression).SuperKeyword())
	} else if func() bool { _, ok := any(target).(*ast.ThisExpression); return ok }() {
		this.HandleRecoverableError(diag.InvalidThisInInitializer, target.(*ast.ThisExpression).ThisKeyword(), target.(*ast.ThisExpression).ThisKeyword())
		return ast.NewRedirectingConstructorInvocation(func() *ast.ArgumentList {
			if _v := argumentList; _v != nil {
				return _v
			}
			return this.syntheticArgumentList(target.(*ast.ThisExpression).ThisKeyword())
		}(), nil, nil, target.(*ast.ThisExpression).ThisKeyword())
	}
	return nil
}

func (this *AstBuilder) CreateFakeClassDeclarationBuilder(className string) *classDeclarationBuilder {
	return func() *classDeclarationBuilder {
		var _v *classDeclarationBuilder = NewClassDeclarationBuilder(nil, nil, nil, scanner.NewToken(scanner.KeywordClass, 0, nil), nil, nil, nil, nil, nil, TokensOpenCurlyBracket(), nil, nil, scanner.NewStringTokenImplFromString(scanner.TokenTypeString, className, -1, nil), nil, nil, TokensCloseCurlyBracket(), nil, nil, nil)
		this.classLikeBuilder = _v
		return _v
	}()
}

func (this *AstBuilder) DebugEvent(name string) {
}

func (this *AstBuilder) DoDotExpression(dot *scanner.Token) {
	var identifierOrInvoke ast.Expression = cast[ast.Expression](this.Pop(nil))
	var receiver ast.Expression = castNil[ast.Expression](this.Pop(nil))
	if func() bool { _, ok := any(identifierOrInvoke).(*ast.SimpleIdentifier); return ok }() {
		if func() bool { _, ok := any(receiver).(*ast.SimpleIdentifier); return ok }() && (strEq(strp("."), dot.StringValue())) {
			this.Push(ast.NewPrefixedIdentifier(identifierOrInvoke.(*ast.SimpleIdentifier), dot, receiver.(*ast.SimpleIdentifier)))
		} else {
			this.Push(ast.NewPropertyAccess(dot, identifierOrInvoke.(*ast.SimpleIdentifier), receiver))
		}
	} else if func() bool { _, ok := any(identifierOrInvoke).(*ast.MethodInvocation); return ok }() {
		{
			_c := identifierOrInvoke.(*ast.MethodInvocation)
			_c.SetTarget(receiver)
			_c.SetOperator(dot)
			_ = _c
		}
		this.Push(identifierOrInvoke.(*ast.MethodInvocation))
	} else {
		var token *scanner.Token = identifierOrInvoke.BeginToken()
		this.HandleRecoverableError(diag.ExpectedIdentifier.WithArguments(token), token, token)
		var identifier *ast.SimpleIdentifier = ast.NewSimpleIdentifier(this.Parser().Rewriter().InsertSyntheticIdentifier(dot, ""))
		this.Push(ast.NewPropertyAccess(dot, identifier, receiver))
	}
}

func (this *AstBuilder) DoInvocation(typeArguments *ast.TypeArgumentList, argumentList *ast.ArgumentList) {
	var receiver ast.Expression = cast[ast.Expression](this.Pop(nil))
	switch tsv := any(receiver).(type) {
	case *ast.SimpleIdentifier:
		_ = tsv
		this.Push(ast.NewMethodInvocation(argumentList, receiver.(*ast.SimpleIdentifier), nil, nil, typeArguments))
	default:
		_ = tsv
		this.Push(ast.NewFunctionExpressionInvocation(argumentList, receiver, typeArguments))
	}
}

func (this *AstBuilder) DoPropertyGet() {
}

func (this *AstBuilder) EndAnonymousMethodInvocation(startToken *scanner.Token, functionDefinition *scanner.Token, endToken *scanner.Token, isExpression bool) {
	this.DebugEvent("AnonymousMethodInvocation")
	var expressionOrBlock any = this.Pop(nil)
	var formals *ast.FormalParameterList = castNil[*ast.FormalParameterList](this.Pop(NullValuesFormalParameters))
	var target ast.Expression = castNil[ast.Expression](this.Pop(nil))
	if formals != nil && (formals.Parameters().IsEmpty() || formals.Parameters().Len() > 1 || formals.Parameters().First().IsNamed() || formals.Parameters().First().IsOptional()) {
		this.HandleRecoverableError(diag.AnonymousMethodWrongParameterList, formals.LeftParenthesis(), formals.RightParenthesis())
		formals = nil
	}
	var methodBody ast.AnonymousMethodBody
	if isExpression {
		cast[ast.Expression](expressionOrBlock)
		methodBody = ast.NewAnonymousExpressionBody(expressionOrBlock.(ast.Expression), nonNull(functionDefinition))
	} else {
		cast[*ast.Block](expressionOrBlock)
		methodBody = ast.NewAnonymousBlockBody(expressionOrBlock.(*ast.Block))
	}
	this.Push(ast.NewAnonymousMethodInvocation(methodBody, startToken, formals, target))
}

func (this *AstBuilder) EndArguments(count int, leftParenthesis *scanner.Token, rightParenthesis *scanner.Token) {
	this.DebugEvent("Arguments")
	var expressions []ast.Argument = PopTypedList2[ast.Argument](this, count)
	for _, argument := range expressions {
		this.ReportErrorIfSuper(argument.ArgumentExpression())
	}
	var argumentList *ast.ArgumentList = ast.NewArgumentList(expressions, leftParenthesis, rightParenthesis)
	if !this.EnableNamedArgumentsAnywhere() {
		var hasSeenNamedArgument bool = false
		for _, expression := range expressions {
			if func() bool { _, ok := any(expression).(*ast.NamedArgument); return ok }() {
				hasSeenNamedArgument = true
			} else if hasSeenNamedArgument {
				this.HandleRecoverableError(diag.PositionalAfterNamedArgument, expression.BeginToken(), expression.EndToken())
			}
		}
	}
	this.Push(argumentList)
}

func (this *AstBuilder) EndAsOperatorType(asOperator *scanner.Token) {
	this.DebugEvent("AsOperatorType")
}

func (this *AstBuilder) EndAssert(assertKeyword *scanner.Token, kind parser.Assert, leftParenthesis *scanner.Token, comma *scanner.Token, endToken *scanner.Token) {
	this.DebugEvent("Assert")
	var message ast.Expression = castNil[ast.Expression](this.PopIfNotNull(comma))
	var condition ast.Expression = cast[ast.Expression](this.Pop(nil))
	switch kind {
	case parser.AssertExpression:
		var arguments []ast.Expression = []ast.Expression{condition}
		if message != nil {
			arguments = append(arguments, message)
		}
		this.Push(ast.NewFunctionExpressionInvocation(ast.NewArgumentList(castSlice[ast.Argument](arguments), leftParenthesis, nonNull(leftParenthesis.EndGroup())), ast.NewSimpleIdentifier(assertKeyword), nil))
	case parser.AssertInitializer:
		this.Push(ast.NewAssertInitializer(assertKeyword, comma, condition, leftParenthesis, message, nonNull(leftParenthesis.EndGroup())))
	case parser.AssertStatement:
		this.Push(ast.NewAssertStatement(assertKeyword, comma, condition, leftParenthesis, message, nonNull(leftParenthesis.EndGroup()), nonNull(endToken.Next)))
	}
}

func (this *AstBuilder) EndAwaitExpression(awaitKeyword *scanner.Token, endToken *scanner.Token) {
	this.DebugEvent("AwaitExpression")
	var expression ast.Expression = cast[ast.Expression](this.Pop(nil))
	this.ReportErrorIfSuper(expression)
	this.Push(ast.NewAwaitExpression(awaitKeyword, expression))
}

func (this *AstBuilder) EndBinaryExpression(operatorToken *scanner.Token, endToken *scanner.Token) {
	this.DebugEvent("BinaryExpression")
	var right ast.Expression = cast[ast.Expression](this.Pop(nil))
	var left ast.Expression = cast[ast.Expression](this.Pop(nil))
	this.ReportErrorIfSuper(right)
	this.Push(ast.NewBinaryExpression(left, operatorToken, right))
	if !this.EnableTripleShift() && operatorToken.Type == scanner.TokenTypeGtGtGt {
		this.reportFeatureNotEnabled(nil, features.FeatureTriple_shift, operatorToken)
	}
}

func (this *AstBuilder) EndBinaryPattern(operatorToken *scanner.Token) {
	this.DebugEvent("BinaryPattern")
	var right ast.DartPattern = cast[ast.DartPattern](this.Pop(nil))
	var left ast.DartPattern = cast[ast.DartPattern](this.Pop(nil))
	if operatorToken.Lexeme() == "&&" {
		this.Push(ast.NewLogicalAndPattern(left, operatorToken, right))
	} else if operatorToken.Lexeme() == "||" {
		this.Push(ast.NewLogicalOrPattern(left, operatorToken, right))
	} else {
		panic(ptr("operatorToken: " + dartStr(operatorToken)))
	}
}

func (this *AstBuilder) EndBlock(count int, leftBracket *scanner.Token, rightBracket *scanner.Token, blockKind *parser.BlockKind) {
	this.DebugEvent("Block")
	var statements []ast.Statement = PopTypedList2[ast.Statement](this, count)
	this.Push(ast.NewBlock(leftBracket, rightBracket, statements))
}

func (this *AstBuilder) EndBlockFunctionBody(count int, leftBracket *scanner.Token, rightBracket *scanner.Token) {
	this.DebugEvent("BlockFunctionBody")
	var statements []ast.Statement = PopTypedList2[ast.Statement](this, count)
	var block *ast.Block = ast.NewBlock(leftBracket, rightBracket, statements)
	var star *scanner.Token = castNil[*scanner.Token](this.Pop(nil))
	var asyncKeyword *scanner.Token = castNil[*scanner.Token](this.Pop(nil))
	if this.ParseFunctionBodies() {
		this.Push(ast.NewBlockFunctionBody(block, asyncKeyword, star))
	} else {
		this.Push(ast.NewEmptyFunctionBody(scanner.NewSyntheticToken(scanner.TokenTypeSemicolon, leftBracket.CharOffset())))
	}
}

func (this *AstBuilder) EndCascade() {
	this.DebugEvent("Cascade")
	var expression ast.Expression = cast[ast.Expression](this.Pop(nil))
	var cascade *ast.CascadeExpression = cast[*ast.CascadeExpression](this.Pop(nil))
	this.Pop(nil)
	this.Push(ast.NewCascadeExpression(concat[ast.Expression](cascade.CascadeSections().Slice(), []ast.Expression{expression}), cascade.Target()))
}

func (this *AstBuilder) EndCaseExpression(caseKeyword *scanner.Token, when *scanner.Token, colon *scanner.Token) {
	this.DebugEvent("CaseMatch")
	var whenClause *ast.WhenClause
	if when != nil {
		var expression ast.Expression = cast[ast.Expression](this.Pop(nil))
		whenClause = ast.NewWhenClause(expression, when)
	}
	if this.featureSet.IsEnabled(features.FeaturePatterns) {
		var pattern ast.DartPattern = cast[ast.DartPattern](this.Pop(nil))
		this.Push(ast.NewSwitchPatternCase(colon, ast.NewGuardedPattern(pattern, whenClause), caseKeyword, []*ast.Label{}, []ast.Statement{}))
	} else {
		var expression ast.Expression = cast[ast.Expression](this.Pop(nil))
		this.Push(ast.NewSwitchCase(colon, expression, caseKeyword, []*ast.Label{}, []ast.Statement{}))
	}
}

func (this *AstBuilder) EndClassDeclaration(beginToken *scanner.Token, endToken *scanner.Token) {
	this.DebugEvent("ClassDeclaration")
	var builder *classDeclarationBuilder = cast[*classDeclarationBuilder](this.classLikeBuilder)
	this.declarations = append(this.Declarations(), builder.Build())
	this.classLikeBuilder = nil
}

func (this *AstBuilder) EndClassOrMixinOrExtensionBody(kind parser.DeclarationKind, memberCount int, leftBracket *scanner.Token, rightBracket *scanner.Token) {
	this.DebugEvent("ClassOrMixinBody")
	var builder classLikeDeclarationBuilder = this.classLikeBuilder
	if builder != nil {
		{
			_c := builder
			_c.SetLeftBracket(leftBracket)
			_c.SetRightBracket(rightBracket)
			_ = _c
		}
	}
}

func (this *AstBuilder) EndCombinators(count int) {
	this.DebugEvent("Combinators")
	this.Push(func() any {
		if _v := PopTypedList[ast.Combinator](this, count); _v != nil {
			return _v
		}
		return NullValuesCombinators
	}())
}

func (this *AstBuilder) EndCompilationUnit(count int, endToken *scanner.Token) {
	this.DebugEvent("CompilationUnit")
	var beginToken *scanner.Token = cast[*scanner.Token](this.Pop(nil))
	this.CheckEmpty(endToken.CharOffset())
	var unit *ast.CompilationUnit = ast.NewCompilationUnit(beginToken, this.Declarations(), this.Directives(), endToken, this.featureSet, this.InvalidNodes(), this.languageVersion, this.lineInfo, this.ScriptTag())
	this.Push(unit)
}

func (this *AstBuilder) EndConditionalExpression(question *scanner.Token, colon *scanner.Token, endToken *scanner.Token) {
	this.DebugEvent("ConditionalExpression")
	var elseExpression ast.Expression = cast[ast.Expression](this.Pop(nil))
	var thenExpression ast.Expression = cast[ast.Expression](this.Pop(nil))
	var condition ast.Expression = cast[ast.Expression](this.Pop(nil))
	this.ReportErrorIfSuper(elseExpression)
	this.ReportErrorIfSuper(thenExpression)
	this.Push(ast.NewConditionalExpression(colon, condition, elseExpression, question, thenExpression))
}

func (this *AstBuilder) EndConditionalUri(ifKeyword *scanner.Token, leftParen *scanner.Token, equalSign *scanner.Token) {
	this.DebugEvent("ConditionalUri")
	var libraryUri ast.StringLiteral = cast[ast.StringLiteral](this.Pop(nil))
	var value ast.StringLiteral = castNil[ast.StringLiteral](this.PopIfNotNull(equalSign))
	if func() bool { _, ok := any(value).(*ast.StringInterpolation); return ok }() {
		for _, child := range ast.EntitiesOf(value.(*ast.StringInterpolation)) {
			if func() bool { _, ok := any(child).(*ast.InterpolationExpression); return ok }() {
				this.HandleRecoverableError(diag.InterpolationInUri, child.(*ast.InterpolationExpression).BeginToken(), child.(*ast.InterpolationExpression).EndToken())
				break
			}
		}
	}
	var name *ast.DottedName = cast[*ast.DottedName](this.Pop(nil))
	this.Push(ast.NewConfiguration(equalSign, ifKeyword, leftParen, name, nonNull(leftParen.EndGroup()), libraryUri, value))
}

func (this *AstBuilder) EndConditionalUris(count int) {
	this.DebugEvent("ConditionalUris")
	this.Push(func() any {
		if _v := PopTypedList[*ast.Configuration](this, count); _v != nil {
			return _v
		}
		return NullValuesConditionalUris
	}())
}

func (this *AstBuilder) EndConstantPattern(constKeyword *scanner.Token) {
	this.Push(ast.NewConstantPattern(constKeyword, cast[ast.Expression](this.Pop(nil))))
}

func (this *AstBuilder) EndConstDotShorthand(token *scanner.Token) {
	this.DebugEvent("endConstDotShorthand")
	if !this.EnabledDotShorthands() {
		this.reportFeatureNotEnabled(nil, features.FeatureDot_shorthands, token)
	}
	var dotShorthand ast.Expression = cast[ast.Expression](this.Pop(nil))
	if func() bool { _, ok := any(dotShorthand).(*ast.DotShorthandInvocation); return ok }() {
		this.Push(ast.NewDotShorthandConstructorInvocation(dotShorthand.(*ast.DotShorthandInvocation).ArgumentList(), token, dotShorthand.(*ast.DotShorthandInvocation).MemberName(), dotShorthand.(*ast.DotShorthandInvocation).Period(), dotShorthand.(*ast.DotShorthandInvocation).TypeArguments()))
	} else if func() bool { _, ok := any(dotShorthand).(*ast.DotShorthandPropertyAccess); return ok }() {
		this.Push(ast.NewDotShorthandConstructorInvocation(this.syntheticArgumentList(dotShorthand.(*ast.DotShorthandPropertyAccess).PropertyName().Token()), token, dotShorthand.(*ast.DotShorthandPropertyAccess).PropertyName(), dotShorthand.(*ast.DotShorthandPropertyAccess).Period(), nil))
	}
}

func (this *AstBuilder) EndConstExpression(constKeyword *scanner.Token) {
	this.DebugEvent("ConstExpression")
	this.handleInstanceCreation(constKeyword)
}

func (this *AstBuilder) EndConstLiteral(endToken *scanner.Token) {
	this.DebugEvent("endConstLiteral")
}

func (this *AstBuilder) EndConstructor(kind parser.DeclarationKind, beginToken *scanner.Token, newToken *scanner.Token, beginParam *scanner.Token, beginInitializers *scanner.Token, endToken *scanner.Token) {
	this.DebugEvent("endConstructor")
	switch kind {
	case parser.DeclarationKindClass, parser.DeclarationKindExtensionType, parser.DeclarationKindEnum:
		this.endClassConstructor(beginToken, beginParam, beginInitializers, endToken)
	case parser.DeclarationKindMixin, parser.DeclarationKindExtension:
		this.invalidNodes = append(this.InvalidNodes(), this.buildConstructorDeclaration(beginToken, endToken))
	case parser.DeclarationKindTopLevel:
		panic("Unexpected constructor kind " + dartStr(kind) + ".")
	}
}

func (this *AstBuilder) EndConstructorReference(start *scanner.Token, periodBeforeName *scanner.Token, endToken *scanner.Token, constructorReferenceContext parser.ConstructorReferenceContext) {
	this.DebugEvent("ConstructorReference")
	var constructorName *ast.SimpleIdentifier = castNil[*ast.SimpleIdentifier](this.Pop(nil))
	var typeArguments *ast.TypeArgumentList = castNil[*ast.TypeArgumentList](this.Pop(nil))
	var typeNameIdentifier ast.Identifier = cast[ast.Identifier](this.Pop(nil))
	this.Push(ast.NewConstructorName(constructorName, periodBeforeName, ast.ToNamedType(typeNameIdentifier, nil, typeArguments)))
}

func (this *AstBuilder) EndDoWhileStatement(doKeyword *scanner.Token, whileKeyword *scanner.Token, semicolon *scanner.Token) {
	this.DebugEvent("DoWhileStatement")
	var condition *parenthesizedCondition = cast[*parenthesizedCondition](this.Pop(nil))
	var body ast.Statement = cast[ast.Statement](this.Pop(nil))
	this.Push(ast.NewDoStatement(body, condition.Expression, doKeyword, condition.LeftParenthesis, condition.RightParenthesis(), semicolon, whileKeyword))
}

func (this *AstBuilder) EndDoWhileStatementBody(token *scanner.Token) {
	this.DebugEvent("endDoWhileStatementBody")
}

func (this *AstBuilder) EndElseStatement(beginToken *scanner.Token, endToken *scanner.Token) {
	this.DebugEvent("endElseStatement")
}

func (this *AstBuilder) EndEnumDeclaration(beginToken *scanner.Token, enumKeyword *scanner.Token, leftBrace *scanner.Token, memberCount int, endToken *scanner.Token) {
	this.DebugEvent("Enum")
	var builder *enumDeclarationBuilder = cast[*enumDeclarationBuilder](this.classLikeBuilder)
	this.declarations = append(this.Declarations(), builder.Build())
	this.classLikeBuilder = nil
}

func (this *AstBuilder) EndExport(exportKeyword *scanner.Token, semicolon *scanner.Token) {
	this.DebugEvent("Export")
	var combinators []ast.Combinator = castSliceNil[ast.Combinator](this.Pop(nil))
	var configurations []*ast.Configuration = castSliceNil[*ast.Configuration](this.Pop(nil))
	var uri ast.StringLiteral = cast[ast.StringLiteral](this.Pop(nil))
	var metadata []*ast.Annotation = castSliceNil[*ast.Annotation](this.Pop(nil))
	var comment *ast.Comment = this.findComment(metadata, exportKeyword)
	this.directives = append(this.Directives(), ast.NewExportDirective(combinators, comment, configurations, exportKeyword, metadata, semicolon, uri))
}

func (this *AstBuilder) EndExtensionDeclaration(beginToken *scanner.Token, extensionKeyword *scanner.Token, onKeyword *scanner.Token, token *scanner.Token) {
	var builder *extensionDeclarationBuilder = cast[*extensionDeclarationBuilder](this.classLikeBuilder)
	var onClause *ast.ExtensionOnClause
	if onKeyword != nil {
		var extendedType ast.TypeAnnotation = cast[ast.TypeAnnotation](this.Pop(nil))
		onClause = ast.NewExtensionOnClause(extendedType, onKeyword)
	}
	this.Pop(nil)
	this.Pop(nil)
	this.declarations = append(this.Declarations(), builder.Build(onClause, nil))
	this.classLikeBuilder = nil
}

func (this *AstBuilder) EndExtensionTypeDeclaration(beginToken *scanner.Token, augmentToken *scanner.Token, extensionKeyword *scanner.Token, typeKeyword *scanner.Token, endToken *scanner.Token) {
	var implementsClause *ast.ImplementsClause = castNil[*ast.ImplementsClause](this.Pop(NullValuesIdentifierList))
	var primaryConstructorBuilder *primaryConstructorBuilder = castNil[*primaryConstructorBuilder](this.Pop(NullValuesPrimaryConstructor))
	var constKeyword *scanner.Token = castNil[*scanner.Token](this.Pop(nil))
	if this.EnableInlineClass() {
		var builder *extensionTypeDeclarationBuilder = cast[*extensionTypeDeclarationBuilder](this.classLikeBuilder)
		if builder.AugmentKeyword() == nil {
			if primaryConstructorBuilder == nil {
				primaryConstructorBuilder = NewPrimaryConstructorBuilder(nil, nil, this.syntheticFormalParameterList(builder.Name()))
			}
		}
		this.declarations = append(this.Declarations(), builder.Build(constKeyword, implementsClause, primaryConstructorBuilder, typeKeyword))
	} else {
		this.reportFeatureNotEnabled(nil, features.FeatureInline_class, typeKeyword)
	}
	this.classLikeBuilder = nil
}

func (this *AstBuilder) EndFactory(kind parser.DeclarationKind, beginToken *scanner.Token, factoryKeyword *scanner.Token, endToken *scanner.Token) {
	this.DebugEvent("endFactory")
	switch kind {
	case parser.DeclarationKindClass, parser.DeclarationKindEnum, parser.DeclarationKindExtensionType:
		this.endFactoryMethod(beginToken, factoryKeyword, endToken)
	case parser.DeclarationKindMixin, parser.DeclarationKindExtension:
		this.invalidNodes = append(this.InvalidNodes(), this.buildFactoryConstructorDeclaration(beginToken, endToken, factoryKeyword))
	case parser.DeclarationKindTopLevel:
		panic("Unexpected factory kind " + dartStr(kind) + ".")
	}
}

func (this *AstBuilder) EndFieldInitializer(equals *scanner.Token, endToken *scanner.Token) {
	this.DebugEvent("FieldInitializer")
	var initializer ast.Expression = cast[ast.Expression](this.Pop(nil))
	var name *ast.SimpleIdentifier = cast[*ast.SimpleIdentifier](this.Pop(nil))
	this.ReportErrorIfSuper(initializer)
	this.Push(ast.NewVariableDeclaration(nil, equals, initializer, []*ast.Annotation{}, name.Token()))
}

func (this *AstBuilder) EndFields(kind parser.DeclarationKind, abstractToken *scanner.Token, augmentToken *scanner.Token, externalToken *scanner.Token, staticToken *scanner.Token, covariantToken *scanner.Token, lateToken *scanner.Token, varFinalOrConst *scanner.Token, count int, beginToken *scanner.Token, endToken *scanner.Token) {
	this.DebugEvent("endFields")
	this.endClassFields(abstractToken, augmentToken, externalToken, staticToken, covariantToken, lateToken, varFinalOrConst, count, beginToken, endToken)
}

func (this *AstBuilder) EndForControlFlow(token *scanner.Token) {
	this.DebugEvent("endForControlFlow")
	var body ast.CollectionElement = cast[ast.CollectionElement](this.Pop(nil))
	var forLoopParts ast.ForParts = cast[ast.ForParts](this.Pop(nil))
	var leftParenthesis *scanner.Token = cast[*scanner.Token](this.Pop(nil))
	var forToken *scanner.Token = cast[*scanner.Token](this.Pop(nil))
	this.Push(ast.NewForElement(nil, body, forToken, forLoopParts, leftParenthesis, nonNull(leftParenthesis.EndGroup())))
}

func (this *AstBuilder) EndForIn(endToken *scanner.Token) {
	this.DebugEvent("ForInExpression")
	var body ast.Statement = cast[ast.Statement](this.Pop(nil))
	var forLoopParts ast.ForEachParts = cast[ast.ForEachParts](this.Pop(nil))
	var leftParenthesis *scanner.Token = cast[*scanner.Token](this.Pop(nil))
	var forToken *scanner.Token = cast[*scanner.Token](this.Pop(nil))
	var awaitToken *scanner.Token = castNil[*scanner.Token](this.Pop(NullValuesAwaitToken))
	this.Push(ast.NewForStatement(awaitToken, body, forToken, forLoopParts, leftParenthesis, nonNull(leftParenthesis.EndGroup())))
}

func (this *AstBuilder) EndForInBody(endToken *scanner.Token) {
	this.DebugEvent("endForInBody")
}

func (this *AstBuilder) EndForInControlFlow(token *scanner.Token) {
	this.DebugEvent("endForInControlFlow")
	var body ast.CollectionElement = cast[ast.CollectionElement](this.Pop(nil))
	var forLoopParts ast.ForEachParts = cast[ast.ForEachParts](this.Pop(nil))
	var leftParenthesis *scanner.Token = cast[*scanner.Token](this.Pop(nil))
	var forToken *scanner.Token = cast[*scanner.Token](this.Pop(nil))
	var awaitToken *scanner.Token = castNil[*scanner.Token](this.Pop(NullValuesAwaitToken))
	this.Push(ast.NewForElement(awaitToken, body, forToken, forLoopParts, leftParenthesis, nonNull(leftParenthesis.EndGroup())))
}

func (this *AstBuilder) EndForInExpression(token *scanner.Token) {
	this.DebugEvent("ForInExpression")
}

func (this *AstBuilder) EndFormalParameter(varOrFinal *scanner.Token, thisKeyword *scanner.Token, superKeyword *scanner.Token, periodAfterThisOrSuper *scanner.Token, nameToken *scanner.Token, initializerStart *scanner.Token, initializerEnd *scanner.Token, kind parser.FormalParameterKind, memberKind parser.MemberKind) {
	this.DebugEvent("FormalParameter")
	if superKeyword != nil && !this.EnableSuperParameters() {
		this.reportFeatureNotEnabled(nil, features.FeatureSuper_parameters, superKeyword)
	}
	var defaultClause *ast.FormalParameterDefaultClause = castNil[*ast.FormalParameterDefaultClause](this.Pop(nil))
	var name *ast.SimpleIdentifier = castNil[*ast.SimpleIdentifier](this.Pop(nil))
	var typeOrFunctionTypedParameter any = this.Pop(nil)
	var modifiers *modifiers = castNil[*modifiers](this.Pop(nil))
	var keyword *scanner.Token = func() *scanner.Token {
		if _t := modifiers; _t != nil {
			return _t.FinalConstOrVarKeyword
		}
		return nil
	}()
	var covariantKeyword *scanner.Token = func() *scanner.Token {
		if _t := modifiers; _t != nil {
			return _t.CovariantKeyword
		}
		return nil
	}()
	var requiredKeyword *scanner.Token = func() *scanner.Token {
		if _t := modifiers; _t != nil {
			return _t.RequiredToken
		}
		return nil
	}()
	var typeOrFunctionTypedBeginToken *scanner.Token
	switch tsv := any(typeOrFunctionTypedParameter).(type) {
	case ast.Node:
		_ = tsv
		self_ := tsv
		_ = self_
		typeOrFunctionTypedBeginToken = self_.BeginToken()
	case *functionTypedFormalParameterData:
		_ = tsv
		returnType := tsv.ReturnType
		_ = returnType
		functionTypedSuffix := tsv.FunctionTypedSuffix
		_ = functionTypedSuffix
		typeOrFunctionTypedBeginToken = func() *scanner.Token {
			if _v := func() *scanner.Token {
				if _t := returnType; _t != nil {
					return _t.BeginToken()
				}
				return nil
			}(); _v != nil {
				return _v
			}
			return functionTypedSuffix.BeginToken()
		}()
	}
	var metadata []*ast.Annotation = castSliceNil[*ast.Annotation](this.Pop(nil))
	var comment *ast.Comment = this.findComment(metadata, func() *scanner.Token {
		if _v := func() *scanner.Token {
			if _v := func() *scanner.Token {
				if _v := func() *scanner.Token {
					if _t := modifiers; _t != nil && !sdkver.Before(3, 12, 0) {
						return _t.BeginToken()
					}
					return nil
				}(); _v != nil {
					return _v
				}
				return thisKeyword
			}(); _v != nil {
				return _v
			}
			return typeOrFunctionTypedBeginToken
		}(); _v != nil {
			return _v
		}
		return nameToken
	}())
	var type_ ast.TypeAnnotation
	var functionTypedSuffix *ast.FunctionTypedFormalParameterSuffix
	if func() bool { _, ok := any(typeOrFunctionTypedParameter).(*functionTypedFormalParameterData); return ok }() {
		type_ = typeOrFunctionTypedParameter.(*functionTypedFormalParameterData).ReturnType
		functionTypedSuffix = typeOrFunctionTypedParameter.(*functionTypedFormalParameterData).FunctionTypedSuffix
	} else {
		type_ = castNil[ast.TypeAnnotation](typeOrFunctionTypedParameter)
	}
	if functionTypedSuffix != nil && (thisKeyword != nil || superKeyword != nil) && keyword.IsKeywordToken() {
		var keywordKind *scanner.TokenType = keyword.Keyword()
		if keywordKind == scanner.KeywordConst || keywordKind == scanner.KeywordFinal || keywordKind == scanner.KeywordVar {
			this.HandleRecoverableError(diag.FunctionTypedParameterVar, keyword, keyword)
		}
	}
	var analyzerKind ast.ParameterKind = this.toAnalyzerParameterKind(kind)
	var parameter ast.FormalParameter
	if superKeyword != nil {
		if memberKind != parser.MemberKindPrimaryConstructor {
			if functionTypedSuffix == nil && keyword.IsKeywordToken() && keyword.Keyword() == scanner.KeywordVar {
				this.HandleRecoverableError(diag.ExtraneousModifier.WithArguments(keyword), keyword, keyword)
			}
		}
		parameter = ast.NewSuperFormalParameter(comment, keyword, covariantKeyword, defaultClause, functionTypedSuffix, analyzerKind, metadata, nonNull(name).Token(), nonNull(periodAfterThisOrSuper), requiredKeyword, superKeyword, type_)
	} else if thisKeyword != nil {
		parameter = ast.NewFieldFormalParameter(comment, keyword, covariantKeyword, defaultClause, functionTypedSuffix, analyzerKind, metadata, nonNull(name).Token(), nonNull(periodAfterThisOrSuper), requiredKeyword, thisKeyword, type_)
	} else {
		parameter = ast.NewRegularFormalParameter(comment, keyword, covariantKeyword, defaultClause, functionTypedSuffix, analyzerKind, metadata, func() *scanner.Token {
			if _t := name; _t != nil {
				return _t.Token()
			}
			return nil
		}(), requiredKeyword, type_)
	}
	this.Push(parameter)
}

func (this *AstBuilder) EndFormalParameterDefaultValueExpression() {
	this.DebugEvent("FormalParameterDefaultValueExpression")
}

func (this *AstBuilder) EndFormalParameters(count int, leftParenthesis *scanner.Token, rightParenthesis *scanner.Token, kind parser.MemberKind) {
	this.DebugEvent("FormalParameters")
	var rawParameters []any = func() []any {
		if _v := PopTypedList[any](this, count); _v != nil {
			return _v
		}
		return []any{}
	}()
	var parameters []ast.FormalParameter = []ast.FormalParameter{}
	var leftDelimiter *scanner.Token
	var rightDelimiter *scanner.Token
	for _, raw := range rawParameters {
		if func() bool { _, ok := any(raw).(*optionalFormalParameters); return ok }() {
			parameters = append(parameters, func() []ast.FormalParameter {
				if _v := raw.(*optionalFormalParameters).Parameters; _v != nil {
					return _v
				}
				return []ast.FormalParameter{}
			}()...)
			leftDelimiter = raw.(*optionalFormalParameters).LeftDelimiter
			rightDelimiter = raw.(*optionalFormalParameters).RightDelimiter
		} else {
			parameters = append(parameters, cast[ast.FormalParameter](raw))
		}
	}
	this.Push(ast.NewFormalParameterList(leftDelimiter, leftParenthesis, parameters, rightDelimiter, rightParenthesis))
}

func (this *AstBuilder) EndForStatement(endToken *scanner.Token) {
	this.DebugEvent("ForStatement")
	var body ast.Statement = cast[ast.Statement](this.Pop(nil))
	var forLoopParts ast.ForParts = cast[ast.ForParts](this.Pop(nil))
	var leftParen *scanner.Token = cast[*scanner.Token](this.Pop(nil))
	var forToken *scanner.Token = cast[*scanner.Token](this.Pop(nil))
	this.Push(ast.NewForStatement(nil, body, forToken, forLoopParts, leftParen, nonNull(leftParen.EndGroup())))
}

func (this *AstBuilder) EndForStatementBody(endToken *scanner.Token) {
	this.DebugEvent("endForStatementBody")
}

func (this *AstBuilder) EndFunctionExpression(beginToken *scanner.Token, endToken *scanner.Token) {
	this.DebugEvent("FunctionExpression")
	var body ast.FunctionBody = cast[ast.FunctionBody](this.Pop(nil))
	var parameters *ast.FormalParameterList = castNil[*ast.FormalParameterList](this.Pop(nil))
	var typeParameters *ast.TypeParameterList = castNil[*ast.TypeParameterList](this.Pop(nil))
	this.Push(ast.NewFunctionExpression(body, parameters, typeParameters))
}

func (this *AstBuilder) EndFunctionName(beginToken *scanner.Token, token *scanner.Token, isFunctionExpression bool) {
	this.DebugEvent("FunctionName")
}

func (this *AstBuilder) EndFunctionType(functionToken *scanner.Token, questionMark *scanner.Token) {
	this.DebugEvent("FunctionType")
	var parameters *ast.FormalParameterList = cast[*ast.FormalParameterList](this.Pop(nil))
	var returnType ast.TypeAnnotation = castNil[ast.TypeAnnotation](this.Pop(nil))
	var typeParameters *ast.TypeParameterList = castNil[*ast.TypeParameterList](this.Pop(nil))
	this.Push(ast.NewGenericFunctionType(functionToken, parameters, questionMark, returnType, typeParameters))
}

func (this *AstBuilder) EndFunctionTypedFormalParameter(nameToken *scanner.Token, question *scanner.Token) {
	this.DebugEvent("FunctionTypedFormalParameter")
	var formalParameters *ast.FormalParameterList = cast[*ast.FormalParameterList](this.Pop(nil))
	var returnType ast.TypeAnnotation = castNil[ast.TypeAnnotation](this.Pop(nil))
	var typeParameters *ast.TypeParameterList = castNil[*ast.TypeParameterList](this.Pop(nil))
	this.Push(NewFunctionTypedFormalParameterData(ast.NewFunctionTypedFormalParameterSuffix(formalParameters, question, typeParameters), returnType))
}

func (this *AstBuilder) EndHide(hideKeyword *scanner.Token) {
	this.DebugEvent("Hide")
	var hiddenNames []*ast.SimpleIdentifier = castSlice[*ast.SimpleIdentifier](this.Pop(nil))
	this.Push(ast.NewHideCombinator(hiddenNames, hideKeyword))
}

func (this *AstBuilder) EndIfControlFlow(token *scanner.Token) {
	var thenElement ast.CollectionElement = cast[ast.CollectionElement](this.Pop(nil))
	var condition *parenthesizedCondition = cast[*parenthesizedCondition](this.Pop(nil))
	var ifToken *scanner.Token = cast[*scanner.Token](this.Pop(nil))
	this.Push(ast.NewIfElement(condition.CaseClause, nil, nil, condition.Expression, ifToken, condition.LeftParenthesis, condition.RightParenthesis(), thenElement))
}

func (this *AstBuilder) EndIfElseControlFlow(token *scanner.Token) {
	var elseElement ast.CollectionElement = cast[ast.CollectionElement](this.Pop(nil))
	var elseToken *scanner.Token = cast[*scanner.Token](this.Pop(nil))
	var thenElement ast.CollectionElement = cast[ast.CollectionElement](this.Pop(nil))
	var condition *parenthesizedCondition = cast[*parenthesizedCondition](this.Pop(nil))
	var ifToken *scanner.Token = cast[*scanner.Token](this.Pop(nil))
	this.Push(ast.NewIfElement(condition.CaseClause, elseElement, elseToken, condition.Expression, ifToken, condition.LeftParenthesis, condition.RightParenthesis(), thenElement))
}

func (this *AstBuilder) EndIfStatement(ifToken *scanner.Token, elseToken *scanner.Token, endToken *scanner.Token) {
	var elsePart ast.Statement = castNil[ast.Statement](this.PopIfNotNull(elseToken))
	var thenPart ast.Statement = cast[ast.Statement](this.Pop(nil))
	var condition *parenthesizedCondition = cast[*parenthesizedCondition](this.Pop(nil))
	this.Push(ast.NewIfStatement(condition.CaseClause, elseToken, elsePart, condition.Expression, ifToken, condition.LeftParenthesis, condition.RightParenthesis(), thenPart))
}

func (this *AstBuilder) EndImplicitCreationExpression(token *scanner.Token, openAngleBracket *scanner.Token) {
	this.DebugEvent("ImplicitCreationExpression")
	this.handleInstanceCreation(nil)
}

func (this *AstBuilder) EndImport(importKeyword *scanner.Token, semicolon *scanner.Token) {
	this.DebugEvent("Import")
	var combinators []ast.Combinator = castSliceNil[ast.Combinator](this.Pop(nil))
	var deferredKeyword *scanner.Token = castNil[*scanner.Token](this.Pop(NullValuesDeferred))
	var asKeyword *scanner.Token = castNil[*scanner.Token](this.Pop(NullValuesAs))
	var prefix *ast.SimpleIdentifier = castNil[*ast.SimpleIdentifier](this.Pop(NullValuesPrefix))
	var configurations []*ast.Configuration = castSliceNil[*ast.Configuration](this.Pop(nil))
	var uri ast.StringLiteral = cast[ast.StringLiteral](this.Pop(nil))
	var metadata []*ast.Annotation = castSliceNil[*ast.Annotation](this.Pop(nil))
	var comment *ast.Comment = this.findComment(metadata, importKeyword)
	this.directives = append(this.Directives(), ast.NewImportDirective(asKeyword, combinators, comment, configurations, deferredKeyword, importKeyword, metadata, prefix, func() *scanner.Token {
		if _v := semicolon; _v != nil {
			return _v
		}
		return TokensSemicolon()
	}(), uri))
}

func (this *AstBuilder) EndInitializedIdentifier(nameToken *scanner.Token) {
	this.DebugEvent("InitializedIdentifier")
	var node ast.Node = castNil[ast.Node](this.Pop(nil))
	var variable *ast.VariableDeclaration
	if func() bool { _, ok := any(node).(*ast.VariableDeclaration); return ok }() {
		variable = node.(*ast.VariableDeclaration)
	} else if func() bool { _, ok := any(node).(*ast.SimpleIdentifier); return ok }() {
		variable = ast.NewVariableDeclaration(nil, nil, nil, []*ast.Annotation{}, node.(*ast.SimpleIdentifier).Token())
	} else {
		internalProblem(diag.InternalProblemUnhandled.WithArguments(dartStr(dartTypeName(node)), "identifier"), nameToken.CharOffset(), this.Uri())
	}
	this.Push(variable)
}

func (this *AstBuilder) EndInitializers(count int, colon *scanner.Token, endToken *scanner.Token) {
	this.DebugEvent("Initializers")
	var initializerObjects []any = func() []any {
		if _v := PopTypedList[any](this, count); _v != nil {
			return _v
		}
		return []any{}
	}()
	if !this.IsFullAst() {
		return
	}
	this.Push(colon)
	var initializers []ast.ConstructorInitializer = []ast.ConstructorInitializer{}
	for _, initializerObject := range initializerObjects {
		var initializer ast.ConstructorInitializer = this.BuildInitializer(initializerObject)
		if initializer != nil {
			initializers = append(initializers, initializer)
		} else {
			this.HandleRecoverableError(diag.InvalidInitializer, func() *scanner.Token {
				if func() bool { _, ok := any(initializerObject).(ast.Node); return ok }() {
					return initializerObject.(ast.Node).BeginToken()
				}
				return colon
			}(), func() *scanner.Token {
				if func() bool { _, ok := any(initializerObject).(ast.Node); return ok }() {
					return initializerObject.(ast.Node).EndToken()
				}
				return colon
			}())
		}
	}
	this.Push(initializers)
}

func (this *AstBuilder) EndInvalidAwaitExpression(awaitKeyword *scanner.Token, endToken *scanner.Token, errorCode *diag.Message) {
	this.DebugEvent("InvalidAwaitExpression")
	this.EndAwaitExpression(awaitKeyword, endToken)
}

func (this *AstBuilder) EndInvalidYieldStatement(yieldKeyword *scanner.Token, starToken *scanner.Token, endToken *scanner.Token, errorCode *diag.Message) {
	this.DebugEvent("InvalidYieldStatement")
	this.EndYieldStatement(yieldKeyword, starToken, endToken)
}

func (this *AstBuilder) EndIsOperatorType(asOperator *scanner.Token) {
	this.DebugEvent("IsOperatorType")
}

func (this *AstBuilder) EndLabeledStatement(labelCount int) {
	this.DebugEvent("LabeledStatement")
	var statement ast.Statement = cast[ast.Statement](this.Pop(nil))
	var labels []*ast.Label = PopTypedList2[*ast.Label](this, labelCount)
	this.Push(ast.NewLabeledStatement(labels, statement))
}

func (this *AstBuilder) EndLibraryAugmentation(augmentKeyword *scanner.Token, libraryKeyword *scanner.Token, semicolon *scanner.Token) {
	cast[ast.StringLiteral](this.Pop(nil))
	castSliceNil[*ast.Annotation](this.Pop(nil))
}

func (this *AstBuilder) EndLibraryName(libraryKeyword *scanner.Token, semicolon *scanner.Token, hasName bool) {
	this.DebugEvent("LibraryName")
	var libraryName []*scanner.Token = func() []*scanner.Token {
		if hasName {
			return castSliceNil[*scanner.Token](this.Pop(nil))
		}
		return nil
	}()
	if !hasName && !this.EnableUnnamedLibraries() {
		this.reportFeatureNotEnabled(nil, features.FeatureUnnamed_libraries, libraryKeyword)
	}
	var name *ast.DottedName
	if libraryName != nil {
		name = ast.NewDottedName(libraryName)
	}
	var metadata []*ast.Annotation = castSliceNil[*ast.Annotation](this.Pop(nil))
	var comment *ast.Comment = this.findComment(metadata, libraryKeyword)
	this.directives = append(this.Directives(), ast.NewLibraryDirective(comment, libraryKeyword, metadata, name, semicolon))
}

func (this *AstBuilder) EndLiteralString(interpolationCount int, endToken *scanner.Token) {
	this.DebugEvent("endLiteralString")
	if interpolationCount == 0 {
		var token *scanner.Token = cast[*scanner.Token](this.Pop(nil))
		var value string = parser.UnescapeString(token.Lexeme(), token, this)
		this.Push(ast.NewSimpleStringLiteral(token, value))
	} else {
		var parts []any = PopTypedList[any](this, 1+interpolationCount*2)
		var first *scanner.Token = cast[*scanner.Token](parts[0])
		var last *scanner.Token = cast[*scanner.Token](parts[len(parts)-1])
		var quote parser.Quote = parser.AnalyzeQuote(first.Lexeme())
		var elements []ast.InterpolationElement = []ast.InterpolationElement{}
		elements = append(elements, ast.NewInterpolationString(first, parser.UnescapeFirstStringPart(first.Lexeme(), quote, first, this)))
		for i := 1; i < len(parts)-1; i++ {
			var part any = parts[i]
			if func() bool { _, ok := any(part).(*scanner.Token); return ok }() {
				elements = append(elements, ast.NewInterpolationString(part.(*scanner.Token), parser.UnescapeMiddleStringPart(part.(*scanner.Token).Lexeme(), quote, part.(*scanner.Token), this)))
			} else if func() bool { _, ok := any(part).(*ast.InterpolationExpression); return ok }() {
				elements = append(elements, part.(*ast.InterpolationExpression))
			} else {
				internalProblem(diag.InternalProblemUnhandled.WithArguments(dartStr(dartStr(part)), "string interpolation"), first.CharOffset(), this.Uri())
			}
		}
		elements = append(elements, ast.NewInterpolationString(last, parser.UnescapeLastStringPart(last.Lexeme(), quote, last, last.IsSynthetic(), this)))
		this.Push(ast.NewStringInterpolation(elements))
	}
}

func (this *AstBuilder) EndLiteralSymbol(hashToken *scanner.Token, tokenCount int) {
	this.DebugEvent("LiteralSymbol")
	var components []*scanner.Token = PopTypedList2[*scanner.Token](this, tokenCount)
	this.Push(ast.NewSymbolLiteral(components, hashToken))
}

func (this *AstBuilder) EndLocalFunctionDeclaration(token *scanner.Token) {
	this.DebugEvent("LocalFunctionDeclaration")
	var body ast.FunctionBody = cast[ast.FunctionBody](this.Pop(nil))
	if this.IsFullAst() {
		this.Pop(nil)
		this.Pop(nil)
	}
	var parameters *ast.FormalParameterList = cast[*ast.FormalParameterList](this.Pop(nil))
	var name *ast.SimpleIdentifier = cast[*ast.SimpleIdentifier](this.Pop(nil))
	var returnType ast.TypeAnnotation = castNil[ast.TypeAnnotation](this.Pop(nil))
	var typeParameters *ast.TypeParameterList = castNil[*ast.TypeParameterList](this.Pop(nil))
	var metadata []*ast.Annotation = castSliceNil[*ast.Annotation](this.Pop(NullValuesMetadata))
	var functionExpression *ast.FunctionExpression = ast.NewFunctionExpression(body, parameters, typeParameters)
	var functionDeclaration *ast.FunctionDeclaration = ast.NewFunctionDeclaration(nil, nil, nil, functionExpression, metadata, name.Token(), nil, returnType)
	this.Push(ast.NewFunctionDeclarationStatement(functionDeclaration))
}

func (this *AstBuilder) EndMember() {
	this.DebugEvent("Member")
}

func (this *AstBuilder) EndMetadata(atSign *scanner.Token, periodBeforeName *scanner.Token, endToken *scanner.Token) {
	this.DebugEvent("Metadata")
	var argumentList *ast.ArgumentList = castNil[*ast.ArgumentList](this.Pop(nil))
	var constructorName *ast.SimpleIdentifier = func() *ast.SimpleIdentifier {
		if periodBeforeName != nil {
			return cast[*ast.SimpleIdentifier](this.Pop(nil))
		}
		return nil
	}()
	var typeArguments *ast.TypeArgumentList = castNil[*ast.TypeArgumentList](this.Pop(nil))
	if typeArguments != nil && !this.featureSet.IsEnabled(features.FeatureGeneric_metadata) {
		this.reportFeatureNotEnabled(nil, features.FeatureGeneric_metadata, typeArguments.BeginToken())
	}
	var name ast.Identifier = cast[ast.Identifier](this.Pop(nil))
	this.Push(ast.NewAnnotation(argumentList, atSign, constructorName, name, periodBeforeName, typeArguments))
}

func (this *AstBuilder) EndMetadataStar(count int) {
	this.DebugEvent("MetadataStar")
	this.Push(func() any {
		if _v := PopTypedList[*ast.Annotation](this, count); _v != nil {
			return _v
		}
		return NullValuesMetadata
	}())
}

func (this *AstBuilder) EndMethod(kind parser.DeclarationKind, getOrSet *scanner.Token, beginToken *scanner.Token, beginParam *scanner.Token, beginInitializers *scanner.Token, endToken *scanner.Token) {
	this.DebugEvent("endMethod")
	this.endClassMethod(getOrSet, beginToken, beginParam, beginInitializers, endToken)
}

func (this *AstBuilder) EndMixinDeclaration(beginToken *scanner.Token, endToken *scanner.Token) {
	this.DebugEvent("MixinDeclaration")
	var builder *mixinDeclarationBuilder = cast[*mixinDeclarationBuilder](this.classLikeBuilder)
	this.declarations = append(this.Declarations(), builder.Build())
	this.classLikeBuilder = nil
}

func (this *AstBuilder) EndNamedFunctionExpression(endToken *scanner.Token) {
	this.DebugEvent("NamedFunctionExpression")
	var body ast.FunctionBody = cast[ast.FunctionBody](this.Pop(nil))
	if this.IsFullAst() {
		this.Pop(nil)
		this.Pop(nil)
	}
	var parameters *ast.FormalParameterList = cast[*ast.FormalParameterList](this.Pop(nil))
	this.Pop(nil)
	this.Pop(nil)
	var typeParameters *ast.TypeParameterList = castNil[*ast.TypeParameterList](this.Pop(nil))
	this.Push(ast.NewFunctionExpression(body, parameters, typeParameters))
}

func (this *AstBuilder) EndNamedMixinApplication(beginToken *scanner.Token, classKeyword *scanner.Token, equalsToken *scanner.Token, implementsKeyword *scanner.Token, semicolon *scanner.Token) {
	this.DebugEvent("NamedMixinApplication")
	var implementsClause *ast.ImplementsClause
	if implementsKeyword != nil {
		var interfaces []*ast.NamedType = this.popNamedTypeList(diagnostic.ExpectedNamedTypeImplements)
		implementsClause = ast.NewImplementsClause(implementsKeyword, interfaces)
	}
	var withClause *ast.WithClause = cast[*ast.WithClause](this.Pop(NullValuesWithClause))
	var superclass ast.TypeAnnotation = cast[ast.TypeAnnotation](this.Pop(nil))
	if !(func() bool { _, ok := any(superclass).(*ast.NamedType); return ok }()) {
		func() *diagnostic.Diagnostic {
			if _t := this.DiagnosticReporter().DiagnosticReporter; _t != nil {
				return _t.Report(diagnostic.ExpectedNamedTypeExtends.At(superclass))
			}
			return nil
		}()
		var beginToken_local *scanner.Token = superclass.BeginToken()
		var endToken *scanner.Token = superclass.EndToken()
		var currentToken *scanner.Token = beginToken_local
		var count int = 1
		for currentToken != endToken {
			count++
			currentToken = nonNull(currentToken.Next)
		}
		var nameToken *scanner.Token = this.Parser().Rewriter().ReplaceNextTokensWithSyntheticToken(nonNull(beginToken_local.Previous), count, scanner.TokenTypeIdentifier)
		superclass = ast.NewNamedType(nil, nameToken, nil, nil)
	}
	var mixinKeyword *scanner.Token = castNil[*scanner.Token](this.Pop(NullValuesToken))
	var augmentKeyword *scanner.Token = castNil[*scanner.Token](this.Pop(NullValuesToken))
	var finalKeyword *scanner.Token = castNil[*scanner.Token](this.Pop(NullValuesToken))
	var interfaceKeyword *scanner.Token = castNil[*scanner.Token](this.Pop(NullValuesToken))
	var baseKeyword *scanner.Token = castNil[*scanner.Token](this.Pop(NullValuesToken))
	var sealedKeyword *scanner.Token = castNil[*scanner.Token](this.Pop(NullValuesToken))
	var modifiers *modifiers = castNil[*modifiers](this.Pop(nil))
	var typeParameters *ast.TypeParameterList = castNil[*ast.TypeParameterList](this.Pop(nil))
	var name *ast.SimpleIdentifier = cast[*ast.SimpleIdentifier](this.Pop(nil))
	var abstractKeyword *scanner.Token = func() *scanner.Token {
		if _t := modifiers; _t != nil {
			return _t.AbstractKeyword
		}
		return nil
	}()
	var metadata []*ast.Annotation = castSliceNil[*ast.Annotation](this.Pop(nil))
	var comment *ast.Comment = this.findComment(metadata, beginToken)
	this.declarations = append(this.Declarations(), ast.NewClassTypeAlias(abstractKeyword, augmentKeyword, baseKeyword, comment, equalsToken, finalKeyword, implementsClause, interfaceKeyword, metadata, mixinKeyword, name.Token(), sealedKeyword, semicolon, superclass.(*ast.NamedType), typeParameters, classKeyword, withClause))
}

func (this *AstBuilder) EndNewExpression(newKeyword *scanner.Token) {
	this.DebugEvent("NewExpression")
	this.handleInstanceCreation(newKeyword)
}

func (this *AstBuilder) EndOptionalFormalParameters(count int, leftDelimiter *scanner.Token, rightDelimiter *scanner.Token, kind parser.MemberKind) {
	this.DebugEvent("OptionalFormalParameters")
	this.Push(NewOptionalFormalParameters(PopTypedList2[ast.FormalParameter](this, count), leftDelimiter, rightDelimiter))
}

func (this *AstBuilder) EndParenthesizedExpression(leftParenthesis *scanner.Token) {
	this.DebugEvent("ParenthesizedExpression")
	var expression ast.Expression = cast[ast.Expression](this.Pop(nil))
	this.ReportErrorIfSuper(expression)
	this.Push(ast.NewParenthesizedExpression(expression, leftParenthesis, nonNull(leftParenthesis.EndGroup())))
}

func (this *AstBuilder) EndPart(partKeyword *scanner.Token, semicolon *scanner.Token) {
	this.DebugEvent("Part")
	var uri ast.StringLiteral = cast[ast.StringLiteral](this.Pop(nil))
	var metadata []*ast.Annotation = castSliceNil[*ast.Annotation](this.Pop(nil))
	var comment *ast.Comment = this.findComment(metadata, partKeyword)
	this.directives = append(this.Directives(), ast.NewPartDirective(comment, metadata, partKeyword, semicolon, uri))
}

func (this *AstBuilder) EndPartOf(partKeyword *scanner.Token, ofKeyword *scanner.Token, semicolon *scanner.Token, hasName bool) {
	this.DebugEvent("PartOf")
	var libraryNameOrUri any = this.Pop(nil)
	var name *ast.DottedName
	var uri ast.StringLiteral
	if func() bool { _, ok := any(libraryNameOrUri).(ast.StringLiteral); return ok }() {
		uri = libraryNameOrUri.(ast.StringLiteral)
	} else {
		var libraryName []*scanner.Token = castSlice[*scanner.Token](libraryNameOrUri)
		name = ast.NewDottedName(libraryName)
		if this.featureSet.IsEnabled(features.FeatureEnhanced_parts) {
			func() *diagnostic.Diagnostic {
				if _t := this.DiagnosticReporter().DiagnosticReporter; _t != nil {
					return _t.Report(diagnostic.PartOfName.At(name))
				}
				return nil
			}()
		}
	}
	var metadata []*ast.Annotation = castSliceNil[*ast.Annotation](this.Pop(nil))
	var comment *ast.Comment = this.findComment(metadata, partKeyword)
	this.directives = append(this.Directives(), ast.NewPartOfDirective(comment, name, metadata, ofKeyword, partKeyword, semicolon, uri))
}

func (this *AstBuilder) EndPattern(token *scanner.Token) {
	this.DebugEvent("Pattern")
}

func (this *AstBuilder) EndPatternGuard(when *scanner.Token) {
	this.DebugEvent("PatternGuard")
	var expression ast.Expression = cast[ast.Expression](this.Pop(nil))
	this.Push(ast.NewWhenClause(expression, when))
}

func (this *AstBuilder) EndPrimaryConstructor(kind parser.DeclarationKind, beginToken *scanner.Token, endToken *scanner.Token, constKeyword *scanner.Token, hasConstructorName bool) {
	var formalParameterList *ast.FormalParameterList = castNil[*ast.FormalParameterList](this.Pop(nil))
	if formalParameterList == nil {
		var extensionTypeName *scanner.Token = nonNull(beginToken.Previous)
		formalParameterList = this.syntheticFormalParameterList(extensionTypeName)
	}
	switch kind {
	case parser.DeclarationKindTopLevel, parser.DeclarationKindMixin, parser.DeclarationKindExtension:
		break
	case parser.DeclarationKindExtensionType:
		break
	case parser.DeclarationKindClass, parser.DeclarationKindEnum:
		if !this.featureSet.IsEnabled(features.FeaturePrimary_constructors) {
			this.reportFeatureNotEnabled(nil, features.FeaturePrimary_constructors, beginToken)
		}
	}
	var constructorName *ast.PrimaryConstructorName
	if hasConstructorName {
		var nameIdentifier *ast.SimpleIdentifier = cast[*ast.SimpleIdentifier](this.Pop(nil))
		constructorName = ast.NewPrimaryConstructorName(nameIdentifier.Token(), beginToken)
	}
	this.Push(func() any {
		if _v := constKeyword; _v != nil {
			return _v
		}
		return NewNullValue("Token")
	}())
	this.Push(NewPrimaryConstructorBuilder(constKeyword, constructorName, formalParameterList))
}

func (this *AstBuilder) EndPrimaryConstructorBody(beginToken *scanner.Token, thisToken *scanner.Token, beginInitializers *scanner.Token, endToken *scanner.Token) {
	var body ast.FunctionBody = cast[ast.FunctionBody](this.Pop(nil))
	var initializers []ast.ConstructorInitializer = func() []ast.ConstructorInitializer {
		if _v := (castSliceNil[ast.ConstructorInitializer](this.Pop(nil))); _v != nil {
			return _v
		}
		return []ast.ConstructorInitializer{}
	}()
	var colon *scanner.Token = castNil[*scanner.Token](this.Pop(nil))
	var modifiers = cast[*modifiers](this.Pop(nil))
	var metadata []*ast.Annotation = castSliceNil[*ast.Annotation](this.Pop(nil))
	var comment *ast.Comment = this.findComment(metadata, beginToken)
	node := ast.NewPrimaryConstructorBody(body, colon, comment, initializers, metadata, thisToken)
	node.SetAugmentKeyword(modifiers.AugmentKeyword)
	nonNull(this.classLikeBuilder).SetMembers(append(nonNull(this.classLikeBuilder).Members(), node))
}

func (this *AstBuilder) EndRecordLiteral(leftParenthesis *scanner.Token, count int, constKeyword *scanner.Token) {
	this.DebugEvent("RecordLiteral")
	var fields []ast.RecordLiteralField = func() []ast.RecordLiteralField {
		if _v := PopTypedList[ast.RecordLiteralField](this, count); _v != nil {
			return _v
		}
		return []ast.RecordLiteralField{}
	}()
	var rightParenthesis *scanner.Token = nonNull(leftParenthesis.EndGroup())
	if this.EnableRecords() {
		this.Push(ast.NewRecordLiteral(constKeyword, fields, leftParenthesis, rightParenthesis))
	} else {
		this.reportFeatureNotEnabled(nil, features.FeatureRecords, leftParenthesis)
		var expression ast.Expression = func() ast.Expression {
			if _t := firstOrNull(fields); _t != nil {
				return _t.FieldExpression()
			}
			return nil
		}()
		if expression == nil {
			expression = ast.NewSimpleIdentifier(this.Parser().Rewriter().InsertSyntheticIdentifier(leftParenthesis, ""))
		}
		this.Push(ast.NewParenthesizedExpression(expression, leftParenthesis, rightParenthesis))
	}
}

func (this *AstBuilder) EndRecordType(leftBracket *scanner.Token, questionMark *scanner.Token, count int, hasNamedFields bool) {
	this.DebugEvent("RecordType")
	var namedFields *ast.RecordTypeAnnotationNamedFields
	var elements []any = func() []any {
		if _v := PopTypedList[any](this, count); _v != nil {
			return _v
		}
		return []any{}
	}()
	var last any = lastOrNull(elements)
	if func() bool { _, ok := any(last).(*ast.RecordTypeAnnotationNamedFields); return ok }() {
		dartRemoveLast(&elements)
		namedFields = last.(*ast.RecordTypeAnnotationNamedFields)
	}
	var positionalFields []*ast.RecordTypeAnnotationPositionalField = []*ast.RecordTypeAnnotationPositionalField{}
	for _, elem := range elements {
		positionalFields = append(positionalFields, cast[*ast.RecordTypeAnnotationPositionalField](elem))
	}
	if this.EnableRecords() {
		this.Push(ast.NewRecordTypeAnnotation(leftBracket, namedFields, positionalFields, questionMark, nonNull(leftBracket.EndGroup())))
	} else {
		this.reportFeatureNotEnabled(nil, features.FeatureRecords, leftBracket)
		this.Push(ast.NewNamedType(nil, this.Parser().Rewriter().InsertSyntheticIdentifier(leftBracket, ""), questionMark, nil))
	}
}

func (this *AstBuilder) EndRecordTypeEntry() {
	this.DebugEvent("RecordTypeEntry")
	var name *ast.SimpleIdentifier = castNil[*ast.SimpleIdentifier](this.Pop(nil))
	var type_ ast.TypeAnnotation = cast[ast.TypeAnnotation](this.Pop(nil))
	var metadata []*ast.Annotation = castSliceNil[*ast.Annotation](this.Pop(nil))
	this.Push(ast.NewRecordTypeAnnotationPositionalField(metadata, func() *scanner.Token {
		if _t := name; _t != nil {
			return _t.Token()
		}
		return nil
	}(), type_))
}

func (this *AstBuilder) EndRecordTypeNamedFields(count int, leftBracket *scanner.Token) {
	this.DebugEvent("RecordTypeNamedFields")
	var elements []*ast.RecordTypeAnnotationPositionalField = func() []*ast.RecordTypeAnnotationPositionalField {
		if _v := PopTypedList[*ast.RecordTypeAnnotationPositionalField](this, count); _v != nil {
			return _v
		}
		return []*ast.RecordTypeAnnotationPositionalField{}
	}()
	var fields []*ast.RecordTypeAnnotationNamedField = []*ast.RecordTypeAnnotationNamedField{}
	for _, elem := range elements {
		fields = append(fields, ast.NewRecordTypeAnnotationNamedField(elem.Metadata().Slice(), nonNull(elem.Name()), elem.Type()))
	}
	this.Push(ast.NewRecordTypeAnnotationNamedFields(fields, leftBracket, nonNull(leftBracket.EndGroup())))
}

func (this *AstBuilder) EndRedirectingFactoryBody(equalToken *scanner.Token, endToken *scanner.Token) {
	this.DebugEvent("RedirectingFactoryBody")
	var constructorName *ast.ConstructorName = cast[*ast.ConstructorName](this.Pop(nil))
	var starToken *scanner.Token = castNil[*scanner.Token](this.Pop(nil))
	var asyncToken *scanner.Token = castNil[*scanner.Token](this.Pop(nil))
	this.Push(NewRedirectingFactoryBody(asyncToken, starToken, equalToken, constructorName))
}

func (this *AstBuilder) EndRethrowStatement(rethrowToken *scanner.Token, semicolon *scanner.Token) {
	this.DebugEvent("RethrowStatement")
	var expression *ast.RethrowExpression = ast.NewRethrowExpression(rethrowToken)
	this.Push(ast.NewExpressionStatement(expression, semicolon))
}

func (this *AstBuilder) EndReturnStatement(hasExpression bool, returnKeyword *scanner.Token, semicolon *scanner.Token) {
	this.DebugEvent("ReturnStatement")
	var expression ast.Expression = func() ast.Expression {
		if hasExpression {
			return cast[ast.Expression](this.Pop(nil))
		}
		return nil
	}()
	this.Push(ast.NewReturnStatement(expression, returnKeyword, semicolon))
}

func (this *AstBuilder) EndShow(showKeyword *scanner.Token) {
	this.DebugEvent("Show")
	var shownNames []*ast.SimpleIdentifier = castSlice[*ast.SimpleIdentifier](this.Pop(nil))
	this.Push(ast.NewShowCombinator(showKeyword, shownNames))
}

func (this *AstBuilder) EndSwitchBlock(caseCount int, leftBracket *scanner.Token, rightBracket *scanner.Token) {
	this.DebugEvent("SwitchBlock")
	var membersList [][]ast.SwitchMember = PopTypedList2[[]ast.SwitchMember](this, caseCount)
	var members []ast.SwitchMember = flatten(membersList)
	var labels map[string]struct{} = map[string]struct{}{}
	for _, member := range members {
		for _, label := range member.Labels().Slice() {
			var lexeme string = label.Name().Lexeme()
			if !setAdd(labels, lexeme) {
				this.HandleRecoverableError(diag.DuplicateLabelInSwitchStatement.WithArguments(lexeme), label.BeginToken(), label.BeginToken())
			}
		}
	}
	this.Push(leftBracket)
	this.Push(members)
	this.Push(rightBracket)
}

func (this *AstBuilder) EndSwitchCase(labelCount int, expressionCount int, defaultKeyword *scanner.Token, colonAfterDefault *scanner.Token, statementCount int, beginToken *scanner.Token, endToken *scanner.Token) {
	this.DebugEvent("SwitchCase")
	var statements []ast.Statement = PopTypedList2[ast.Statement](this, statementCount)
	var members []ast.SwitchMember
	var popLabels func() []*ast.Label
	popLabels = func() []*ast.Label {
		var labels []*ast.Label = []*ast.Label{}
		for func() bool { _, ok := any(this.Peek(nil)).(*ast.Label); return ok }() {
			labels = dartInsert(labels, 0, cast[*ast.Label](this.Pop(nil)))
			labelCount--
		}
		return labels
	}
	_ = popLabels
	var updateSwitchMember func(labels []*ast.Label, member ast.SwitchMember, statements []ast.Statement) ast.SwitchMember
	updateSwitchMember = func(labels []*ast.Label, member ast.SwitchMember, statements []ast.Statement) ast.SwitchMember {
		if func() bool { _, ok := any(member).(*ast.SwitchCase); return ok }() {
			return ast.NewSwitchCase(member.(*ast.SwitchCase).Colon(), member.(*ast.SwitchCase).Expression(), member.(*ast.SwitchCase).Keyword(), func() []*ast.Label {
				if _v := labels; _v != nil {
					return _v
				}
				return member.(*ast.SwitchCase).Labels().Slice()
			}(), func() []ast.Statement {
				if _v := statements; _v != nil {
					return _v
				}
				return member.(*ast.SwitchCase).Statements().Slice()
			}())
		} else if func() bool { _, ok := any(member).(*ast.SwitchDefault); return ok }() {
			return ast.NewSwitchDefault(member.(*ast.SwitchDefault).Colon(), member.(*ast.SwitchDefault).Keyword(), func() []*ast.Label {
				if _v := labels; _v != nil {
					return _v
				}
				return member.(*ast.SwitchDefault).Labels().Slice()
			}(), func() []ast.Statement {
				if _v := statements; _v != nil {
					return _v
				}
				return member.(*ast.SwitchDefault).Statements().Slice()
			}())
		} else if func() bool { _, ok := any(member).(*ast.SwitchPatternCase); return ok }() {
			return ast.NewSwitchPatternCase(member.(*ast.SwitchPatternCase).Colon(), member.(*ast.SwitchPatternCase).GuardedPattern(), member.(*ast.SwitchPatternCase).Keyword(), func() []*ast.Label {
				if _v := labels; _v != nil {
					return _v
				}
				return member.(*ast.SwitchPatternCase).Labels().Slice()
			}(), func() []ast.Statement {
				if _v := statements; _v != nil {
					return _v
				}
				return member.(*ast.SwitchPatternCase).Statements().Slice()
			}())
		} else {
			panic(ptr("(" + dartStr(dartTypeName(member)) + ") " + dartStr(member)))
		}
	}
	_ = updateSwitchMember
	if labelCount == 0 && defaultKeyword == nil {
		members = PopTypedList2[ast.SwitchMember](this, expressionCount)
	} else {
		if defaultKeyword != nil {
			var labels []*ast.Label = popLabels()
			var member *ast.SwitchDefault = ast.NewSwitchDefault(nonNull(colonAfterDefault), defaultKeyword, labels, []ast.Statement{})
			members = dartFilled[ast.SwitchMember](expressionCount+1, *new(ast.SwitchMember))
			members[expressionCount] = member
		} else {
			members = dartFilled[ast.SwitchMember](expressionCount, *new(ast.SwitchMember))
		}
		for index := expressionCount - 1; index >= 0; index-- {
			var member ast.SwitchMember = cast[ast.SwitchMember](this.Pop(nil))
			var labels []*ast.Label = popLabels()
			members[index] = updateSwitchMember(labels, member, nil)
		}
	}
	var members2 []ast.SwitchMember = nonNulls(members)
	if len(members2) > 0 {
		members2[len(members2)-1] = updateSwitchMember(nil, members2[len(members2)-1], statements)
	}
	this.Push(members2)
}

func (this *AstBuilder) EndSwitchCaseWhenClause(token *scanner.Token) {
	this.DebugEvent("SwitchCaseWhenClause")
}

func (this *AstBuilder) EndSwitchExpression(switchKeyword *scanner.Token, endToken *scanner.Token) {
	this.DebugEvent("SwitchExpression")
	var rightBracket *scanner.Token = cast[*scanner.Token](this.Pop(nil))
	var cases []*ast.SwitchExpressionCase = castSlice[*ast.SwitchExpressionCase](this.Pop(nil))
	var leftBracket *scanner.Token = cast[*scanner.Token](this.Pop(nil))
	var condition *parenthesizedCondition = cast[*parenthesizedCondition](this.Pop(nil))
	this.Push(ast.NewSwitchExpression(cases, condition.Expression, leftBracket, condition.LeftParenthesis, rightBracket, condition.RightParenthesis(), switchKeyword))
}

func (this *AstBuilder) EndSwitchExpressionBlock(caseCount int, leftBracket *scanner.Token, rightBracket *scanner.Token) {
	this.DebugEvent("SwitchExpressionBlock")
	var cases []*ast.SwitchExpressionCase = PopTypedList2[*ast.SwitchExpressionCase](this, caseCount)
	this.Push(leftBracket)
	this.Push(cases)
	this.Push(rightBracket)
}

func (this *AstBuilder) EndSwitchExpressionCase(beginToken *scanner.Token, when *scanner.Token, arrow *scanner.Token, endToken *scanner.Token) {
	this.DebugEvent("SwitchExpressionCase")
	var expression ast.Expression = cast[ast.Expression](this.Pop(nil))
	var whenClause *ast.WhenClause
	if when != nil {
		var expression ast.Expression = cast[ast.Expression](this.Pop(nil))
		whenClause = ast.NewWhenClause(expression, when)
	}
	var pattern ast.DartPattern = cast[ast.DartPattern](this.Pop(nil))
	this.Push(ast.NewSwitchExpressionCase(arrow, expression, ast.NewGuardedPattern(pattern, whenClause)))
}

func (this *AstBuilder) EndSwitchStatement(switchKeyword *scanner.Token, endToken *scanner.Token) {
	this.DebugEvent("SwitchStatement")
	var rightBracket *scanner.Token = cast[*scanner.Token](this.Pop(nil))
	var members []ast.SwitchMember = castSlice[ast.SwitchMember](this.Pop(nil))
	var leftBracket *scanner.Token = cast[*scanner.Token](this.Pop(nil))
	var condition *parenthesizedCondition = cast[*parenthesizedCondition](this.Pop(nil))
	this.Push(ast.NewSwitchStatement(condition.Expression, leftBracket, condition.LeftParenthesis, members, rightBracket, condition.RightParenthesis(), switchKeyword))
}

func (this *AstBuilder) EndThenStatement(beginToken *scanner.Token, endToken *scanner.Token) {
	this.DebugEvent("endThenStatement")
}

func (this *AstBuilder) EndTopLevelDeclaration(endToken *scanner.Token) {
	this.DebugEvent("TopLevelDeclaration")
}

func (this *AstBuilder) EndTopLevelFields(augmentToken *scanner.Token, abstractToken *scanner.Token, externalToken *scanner.Token, staticToken *scanner.Token, covariantToken *scanner.Token, lateToken *scanner.Token, varFinalOrConst *scanner.Token, count int, beginToken *scanner.Token, semicolon *scanner.Token) {
	this.DebugEvent("TopLevelFields")
	if externalToken != nil {
		if lateToken != nil {
			this.HandleRecoverableError(diag.ExternalLateField, externalToken, externalToken)
		}
	}
	var variables []*ast.VariableDeclaration = PopTypedList2[*ast.VariableDeclaration](this, count)
	var type_ ast.TypeAnnotation = castNil[ast.TypeAnnotation](this.Pop(nil))
	var variableList *ast.VariableDeclarationList = ast.NewVariableDeclarationList(nil, varFinalOrConst, lateToken, nil, type_, variables)
	var metadata []*ast.Annotation = castSliceNil[*ast.Annotation](this.Pop(nil))
	var comment *ast.Comment = this.findComment(metadata, beginToken)
	this.declarations = append(this.Declarations(), ast.NewTopLevelVariableDeclaration(abstractToken, augmentToken, comment, externalToken, metadata, semicolon, variableList))
}

func (this *AstBuilder) EndTopLevelMethod(beginToken *scanner.Token, getOrSet *scanner.Token, endToken *scanner.Token) {
	this.DebugEvent("TopLevelMethod")
	var body ast.FunctionBody = cast[ast.FunctionBody](this.Pop(nil))
	var formalParameters *ast.FormalParameterList = castNil[*ast.FormalParameterList](this.Pop(nil))
	var typeParameters *ast.TypeParameterList = castNil[*ast.TypeParameterList](this.Pop(nil))
	var name *ast.SimpleIdentifier = cast[*ast.SimpleIdentifier](this.Pop(nil))
	var returnType ast.TypeAnnotation = castNil[ast.TypeAnnotation](this.Pop(nil))
	var modifiers *modifiers = castNil[*modifiers](this.Pop(nil))
	var augmentKeyword *scanner.Token = func() *scanner.Token {
		if _t := modifiers; _t != nil {
			return _t.AugmentKeyword
		}
		return nil
	}()
	var externalKeyword *scanner.Token = func() *scanner.Token {
		if _t := modifiers; _t != nil {
			return _t.ExternalKeyword
		}
		return nil
	}()
	var metadata []*ast.Annotation = castSliceNil[*ast.Annotation](this.Pop(nil))
	var comment *ast.Comment = this.findComment(metadata, beginToken)
	if func() *scanner.TokenType {
		if _t := getOrSet; _t != nil {
			return _t.Keyword()
		}
		return nil
	}() == scanner.KeywordSet {
		formalParameters = this.ensureSetterFormalParameter(name, formalParameters)
	}
	this.declarations = append(this.Declarations(), ast.NewFunctionDeclaration(augmentKeyword, comment, externalKeyword, ast.NewFunctionExpression(body, formalParameters, typeParameters), metadata, name.Token(), getOrSet, returnType))
}

func (this *AstBuilder) EndTryStatement(catchCount int, tryKeyword *scanner.Token, finallyKeyword *scanner.Token, endToken *scanner.Token) {
	this.DebugEvent("TryStatement")
	var finallyBlock *ast.Block = castNil[*ast.Block](this.PopIfNotNull(finallyKeyword))
	var catchClauses []*ast.CatchClause = PopTypedList2[*ast.CatchClause](this, catchCount)
	var body *ast.Block = cast[*ast.Block](this.Pop(nil))
	this.Push(ast.NewTryStatement(body, catchClauses, finallyBlock, finallyKeyword, tryKeyword))
}

func (this *AstBuilder) EndTypeArguments(count int, leftBracket *scanner.Token, rightBracket *scanner.Token) {
	this.DebugEvent("TypeArguments")
	var arguments []ast.TypeAnnotation = PopTypedList2[ast.TypeAnnotation](this, count)
	this.Push(ast.NewTypeArgumentList(arguments, leftBracket, rightBracket))
}

func (this *AstBuilder) EndTypedef(augmentToken *scanner.Token, typedefKeyword *scanner.Token, equals *scanner.Token, semicolon *scanner.Token) {
	this.DebugEvent("FunctionTypeAlias")
	if equals == nil {
		var parameters *ast.FormalParameterList = cast[*ast.FormalParameterList](this.Pop(nil))
		var typeParameters *ast.TypeParameterList = castNil[*ast.TypeParameterList](this.Pop(nil))
		var name *ast.SimpleIdentifier = cast[*ast.SimpleIdentifier](this.Pop(nil))
		var returnType ast.TypeAnnotation = castNil[ast.TypeAnnotation](this.Pop(nil))
		var metadata []*ast.Annotation = castSliceNil[*ast.Annotation](this.Pop(nil))
		var comment *ast.Comment = this.findComment(metadata, typedefKeyword)
		this.declarations = append(this.Declarations(), ast.NewFunctionTypeAlias(augmentToken, comment, metadata, name.Token(), parameters, returnType, semicolon, typeParameters, typedefKeyword))
	} else {
		var type_ ast.TypeAnnotation = cast[ast.TypeAnnotation](this.Pop(nil))
		var codeParameters *ast.TypeParameterList = castNil[*ast.TypeParameterList](this.Pop(nil))
		var name *ast.SimpleIdentifier = cast[*ast.SimpleIdentifier](this.Pop(nil))
		var metadata []*ast.Annotation = castSliceNil[*ast.Annotation](this.Pop(nil))
		var comment *ast.Comment = this.findComment(metadata, typedefKeyword)
		if !(func() bool { _, ok := any(type_).(*ast.GenericFunctionType); return ok }()) && !this.EnableNonFunctionTypeAliases() {
			this.reportFeatureNotEnabled(nil, features.FeatureNonfunction_type_aliases, equals)
		}
		this.declarations = append(this.Declarations(), ast.NewGenericTypeAlias(augmentToken, comment, equals, metadata, name.Token(), semicolon, type_, codeParameters, typedefKeyword))
	}
}

func (this *AstBuilder) EndTypeList(count int) {
	this.DebugEvent("TypeList")
	this.Push(func() any {
		if _v := PopTypedList[ast.TypeAnnotation](this, count); _v != nil {
			return _v
		}
		return NullValuesTypeList
	}())
}

func (this *AstBuilder) EndTypeVariable(token *scanner.Token, index int, extendsOrSuper *scanner.Token, variance *scanner.Token) {
	this.DebugEvent("TypeVariable")
	if !this.EnableVariance() {
		this.ReportVarianceModifierNotEnabled(variance)
	}
	var bound ast.TypeAnnotation = castNil[ast.TypeAnnotation](this.Pop(nil))
	var typeParameters []*ast.TypeParameter = castSlice[*ast.TypeParameter](this.Peek(nil))
	{
		_c := typeParameters[index]
		_c.SetExtendsKeyword(extendsOrSuper)
		_c.SetBound(bound)
		_c.SetVarianceKeyword(variance)
		_ = _c
	}
}

func (this *AstBuilder) EndTypeVariables(beginToken *scanner.Token, endToken *scanner.Token) {
	this.DebugEvent("TypeVariables")
	var typeParameters []*ast.TypeParameter = castSlice[*ast.TypeParameter](this.Pop(nil))
	this.Push(ast.NewTypeParameterList(beginToken, endToken, typeParameters))
}

func (this *AstBuilder) EndVariableInitializer(equals *scanner.Token) {
	this.DebugEvent("VariableInitializer")
	var initializer ast.Expression = cast[ast.Expression](this.Pop(nil))
	var identifier *ast.SimpleIdentifier = cast[*ast.SimpleIdentifier](this.Pop(nil))
	this.ReportErrorIfSuper(initializer)
	this.Push(ast.NewVariableDeclaration(nil, equals, initializer, []*ast.Annotation{}, identifier.Token()))
}

func (this *AstBuilder) EndVariablesDeclaration(count int, semicolon *scanner.Token) {
	this.DebugEvent("VariablesDeclaration")
	var variables []*ast.VariableDeclaration = PopTypedList2[*ast.VariableDeclaration](this, count)
	var modifiers *modifiers = castNil[*modifiers](this.Pop(NullValuesModifiers))
	var type_ ast.TypeAnnotation = castNil[ast.TypeAnnotation](this.Pop(nil))
	var keyword *scanner.Token = func() *scanner.Token {
		if _t := modifiers; _t != nil {
			return _t.FinalConstOrVarKeyword
		}
		return nil
	}()
	var metadata []*ast.Annotation = castSliceNil[*ast.Annotation](this.Pop(nil))
	var comment *ast.Comment = this.findComment(metadata, variables[0].BeginToken())
	if semicolon != nil && semicolon.IsSynthetic() {
		if variable := singleOrNull(variables); variable != nil {
			if func() bool { _, ok := any(type_).(*ast.NamedType); return ok }() {
				var importPrefix *ast.ImportPrefixReference = type_.(*ast.NamedType).ImportPrefix()
				if importPrefix != nil {
					{
						var awaitToken *scanner.Token = type_.(*ast.NamedType).Name()
						if awaitToken.Type == scanner.KeywordAwait {
							this.Push(ast.NewExpressionStatement(ast.NewPrefixedIdentifier(ast.NewSimpleIdentifier(this.Parser().Rewriter().InsertSyntheticIdentifier(importPrefix.Period(), "")), importPrefix.Period(), ast.NewSimpleIdentifier(importPrefix.Name())), semicolon))
							this.Parser().Rewriter().InsertToken(semicolon, awaitToken)
							this.Parser().Rewriter().InsertToken(awaitToken, variable.Name())
							return
						}
					}
					{
						var awaitToken *scanner.Token = variable.Name()
						if awaitToken.Type == scanner.KeywordAwait || awaitToken.Type == scanner.TokenTypeIdentifier {
							type_.(*ast.NamedType).Name().SetNext(nonNull(semicolon.Next))
							var semicolon2 *scanner.Token = this.Parser().Rewriter().InsertSyntheticToken(type_.(*ast.NamedType).Name(), scanner.TokenTypeSemicolon)
							this.Push(ast.NewExpressionStatement(ast.NewPrefixedIdentifier(ast.NewSimpleIdentifier(type_.(*ast.NamedType).Name()), importPrefix.Period(), ast.NewSimpleIdentifier(importPrefix.Name())), semicolon2))
							return
						}
					}
				}
			}
		}
	}
	this.Push(ast.NewVariableDeclarationStatement(func() *scanner.Token {
		if _v := semicolon; _v != nil {
			return _v
		}
		return TokensSemicolon()
	}(), ast.NewVariableDeclarationList(comment, keyword, func() *scanner.Token {
		if _t := modifiers; _t != nil {
			return _t.LateToken
		}
		return nil
	}(), metadata, type_, variables)))
}

func (this *AstBuilder) EndWhileStatement(whileKeyword *scanner.Token, endToken *scanner.Token) {
	this.DebugEvent("WhileStatement")
	var body ast.Statement = cast[ast.Statement](this.Pop(nil))
	var condition *parenthesizedCondition = cast[*parenthesizedCondition](this.Pop(nil))
	this.Push(ast.NewWhileStatement(body, condition.Expression, condition.LeftParenthesis, condition.RightParenthesis(), whileKeyword))
}

func (this *AstBuilder) EndWhileStatementBody(endToken *scanner.Token) {
	this.DebugEvent("endWhileStatementBody")
}

func (this *AstBuilder) EndYieldStatement(yieldToken *scanner.Token, starToken *scanner.Token, semicolon *scanner.Token) {
	this.DebugEvent("YieldStatement")
	var expression ast.Expression = cast[ast.Expression](this.Pop(nil))
	this.Push(ast.NewYieldStatement(expression, semicolon, starToken, yieldToken))
}

func (this *AstBuilder) HandleAdjacentStringLiterals(startToken *scanner.Token, literalCount int) {
	this.DebugEvent("AdjacentStringLiterals")
	var strings_ []ast.StringLiteral = PopTypedList2[ast.StringLiteral](this, literalCount)
	this.Push(ast.NewAdjacentStrings(strings_))
}

func (this *AstBuilder) HandleAsOperator(asOperator *scanner.Token) {
	this.DebugEvent("AsOperator")
	var type_ ast.TypeAnnotation = cast[ast.TypeAnnotation](this.Pop(nil))
	var expression ast.Expression = cast[ast.Expression](this.Pop(nil))
	this.ReportErrorIfSuper(expression)
	this.Push(ast.NewAsExpression(asOperator, expression, type_))
}

func (this *AstBuilder) HandleAssignedVariablePattern(variable *scanner.Token) {
	this.DebugEvent("AssignedVariablePattern")
	this.Push(ast.NewAssignedVariablePattern(variable))
}

func (this *AstBuilder) HandleAssignmentExpression(token *scanner.Token, endToken *scanner.Token) {
	this.DebugEvent("AssignmentExpression")
	var rhs ast.Expression = cast[ast.Expression](this.Pop(nil))
	var lhs ast.Expression = cast[ast.Expression](this.Pop(nil))
	if !lhs.IsAssignable() {
		this.HandleRecoverableError(diag.MissingAssignableSelector, lhs.BeginToken(), lhs.EndToken())
	}
	this.ReportErrorIfSuper(rhs)
	this.Push(ast.NewAssignmentExpression(lhs, token, rhs))
	if !this.EnableTripleShift() && token.Type == scanner.TokenTypeGtGtGtEq {
		this.reportFeatureNotEnabled(nil, features.FeatureTriple_shift, token)
	}
}

func (this *AstBuilder) HandleAsyncModifier(asyncToken *scanner.Token, starToken *scanner.Token) {
	this.DebugEvent("AsyncModifier")
	this.Push(func() any {
		if _v := asyncToken; _v != nil {
			return _v
		}
		return NullValuesFunctionBodyAsyncToken
	}())
	this.Push(func() any {
		if _v := starToken; _v != nil {
			return _v
		}
		return NullValuesFunctionBodyStarToken
	}())
}

func (this *AstBuilder) HandleBreakStatement(hasTarget bool, breakKeyword *scanner.Token, semicolon *scanner.Token) {
	this.DebugEvent("BreakStatement")
	var labelIdentifier *scanner.Token = func() *scanner.Token {
		if hasTarget {
			return cast[*scanner.Token](this.Pop(nil))
		}
		return nil
	}()
	var labelReference *ast.LabelReference = func() *ast.LabelReference {
		if labelIdentifier != nil {
			return ast.NewLabelReference(labelIdentifier)
		}
		return nil
	}()
	this.Push(ast.NewBreakStatement(breakKeyword, labelReference, semicolon))
}

func (this *AstBuilder) HandleCascadeAccess(operatorToken *scanner.Token, endToken *scanner.Token, isNullAware bool) {
	this.DebugEvent("CascadeAccess")
	this.DoDotExpression(operatorToken)
}

// V1 cascades are assembled by EndCascade, so the V2 finalization event
// has no additional stack effect here.
func (this *AstBuilder) HandleCascadeExpressionEnd(sectionCount int) {
	this.DebugEvent("CascadeExpressionEnd")
}

func (this *AstBuilder) HandleCastPattern(asOperator *scanner.Token) {
	this.DebugEvent("CastPattern")
	var type_ ast.TypeAnnotation = cast[ast.TypeAnnotation](this.Pop(nil))
	var pattern ast.DartPattern = cast[ast.DartPattern](this.Pop(nil))
	this.Push(ast.NewCastPattern(asOperator, pattern, type_))
}

func (this *AstBuilder) HandleCatchBlock(onKeyword *scanner.Token, catchKeyword *scanner.Token, comma *scanner.Token) {
	this.DebugEvent("CatchBlock")
	var body *ast.Block = cast[*ast.Block](this.Pop(nil))
	var catchParameterList *ast.FormalParameterList = castNil[*ast.FormalParameterList](this.PopIfNotNull(catchKeyword))
	var type_ ast.TypeAnnotation = castNil[ast.TypeAnnotation](this.PopIfNotNull(onKeyword))
	var exception *scanner.Token
	var stackTrace *scanner.Token
	if catchParameterList != nil {
		var catchParameters *ast.NodeList[ast.FormalParameter] = catchParameterList.Parameters()
		if !catchParameters.IsEmpty() {
			exception = catchParameters.At(0).Name()
		}
		if catchParameters.Len() > 1 {
			stackTrace = catchParameters.At(1).Name()
		}
	}
	this.Push(ast.NewCatchClause(body, catchKeyword, comma, func() *ast.CatchClauseParameter {
		if exception != nil {
			return ast.NewCatchClauseParameter(exception)
		}
		return nil
	}(), type_, func() *scanner.Token {
		if _t := catchParameterList; _t != nil {
			return _t.LeftParenthesis()
		}
		return nil
	}(), onKeyword, func() *scanner.Token {
		if _t := catchParameterList; _t != nil {
			return _t.RightParenthesis()
		}
		return nil
	}(), func() *ast.CatchClauseParameter {
		if stackTrace != nil {
			return ast.NewCatchClauseParameter(stackTrace)
		}
		return nil
	}()))
}

func (this *AstBuilder) HandleClassExtends(extendsKeyword *scanner.Token, typeCount int) {
	this.DebugEvent("ClassExtends")
	for typeCount > 1 {
		this.Pop(nil)
		typeCount--
	}
	var supertype ast.TypeAnnotation = castNil[ast.TypeAnnotation](this.Pop(nil))
	if func() bool { _, ok := any(supertype).(*ast.NamedType); return ok }() {
		this.Push(ast.NewExtendsClause(nonNull(extendsKeyword), supertype.(*ast.NamedType)))
	} else {
		this.Push(NullValuesExtendsClause)
		if supertype != nil {
			func() *diagnostic.Diagnostic {
				if _t := this.DiagnosticReporter().DiagnosticReporter; _t != nil {
					return _t.Report(diagnostic.ExpectedNamedTypeExtends.At(supertype))
				}
				return nil
			}()
		}
	}
}

func (this *AstBuilder) HandleClassHeader(begin *scanner.Token, classKeyword *scanner.Token, nativeToken *scanner.Token) {
	this.DebugEvent("ClassHeader")
	var nativeClause *ast.NativeClause
	if nativeToken != nil {
		nativeClause = ast.NewNativeClause(this.NativeName(), nativeToken)
	}
	var implementsClause *ast.ImplementsClause = castNil[*ast.ImplementsClause](this.Pop(NullValuesIdentifierList))
	var withClause *ast.WithClause = castNil[*ast.WithClause](this.Pop(NullValuesWithClause))
	var extendsClause *ast.ExtendsClause = castNil[*ast.ExtendsClause](this.Pop(NullValuesExtendsClause))
	var primaryConstructorBuilder *primaryConstructorBuilder = castNil[*primaryConstructorBuilder](this.Pop(NullValuesPrimaryConstructor))
	castNil[*scanner.Token](this.Pop(nil))
	var mixinKeyword *scanner.Token = castNil[*scanner.Token](this.Pop(NullValuesToken))
	var augmentKeyword *scanner.Token = castNil[*scanner.Token](this.Pop(NullValuesToken))
	var finalKeyword *scanner.Token = castNil[*scanner.Token](this.Pop(NullValuesToken))
	var interfaceKeyword *scanner.Token = castNil[*scanner.Token](this.Pop(NullValuesToken))
	var baseKeyword *scanner.Token = castNil[*scanner.Token](this.Pop(NullValuesToken))
	var sealedKeyword *scanner.Token = castNil[*scanner.Token](this.Pop(NullValuesToken))
	var modifiers *modifiers = castNil[*modifiers](this.Pop(nil))
	var typeParameters *ast.TypeParameterList = castNil[*ast.TypeParameterList](this.Pop(nil))
	var name *ast.SimpleIdentifier = cast[*ast.SimpleIdentifier](this.Pop(nil))
	var abstractKeyword *scanner.Token = func() *scanner.Token {
		if _t := modifiers; _t != nil {
			return _t.AbstractKeyword
		}
		return nil
	}()
	var metadata []*ast.Annotation = castSliceNil[*ast.Annotation](this.Pop(nil))
	var comment *ast.Comment = this.findComment(metadata, begin)
	this.classLikeBuilder = NewClassDeclarationBuilder(abstractKeyword, augmentKeyword, baseKeyword, classKeyword, comment, extendsClause, finalKeyword, implementsClause, interfaceKeyword, TokensOpenCurlyBracket(), metadata, mixinKeyword, name.Token(), nativeClause, primaryConstructorBuilder, TokensCloseCurlyBracket(), sealedKeyword, typeParameters, withClause)
}

func (this *AstBuilder) HandleClassNoWithClause() {
	this.Push(NullValuesWithClause)
}

func (this *AstBuilder) HandleClassWithClause(withKeyword *scanner.Token) {
	var mixinTypes []*ast.NamedType = this.popNamedTypeList(diagnostic.ExpectedNamedTypeWith)
	this.Push(ast.NewWithClause(mixinTypes, withKeyword))
}

func (this *AstBuilder) HandleConstFactory(constKeyword *scanner.Token) {
	this.DebugEvent("ConstFactory")
}

func (this *AstBuilder) HandleContinueStatement(hasTarget bool, continueKeyword *scanner.Token, semicolon *scanner.Token) {
	this.DebugEvent("ContinueStatement")
	var labelIdentifier *scanner.Token = func() *scanner.Token {
		if hasTarget {
			return cast[*scanner.Token](this.Pop(nil))
		}
		return nil
	}()
	var labelReference *ast.LabelReference = func() *ast.LabelReference {
		if labelIdentifier != nil {
			return ast.NewLabelReference(labelIdentifier)
		}
		return nil
	}()
	this.Push(ast.NewContinueStatement(continueKeyword, labelReference, semicolon))
}

func (this *AstBuilder) HandleDeclaredVariablePattern(keyword *scanner.Token, variable *scanner.Token, inAssignmentPattern bool) {
	this.DebugEvent("DeclaredVariablePattern")
	var type_ ast.TypeAnnotation = castNil[ast.TypeAnnotation](this.Pop(nil))
	this.Push(ast.NewDeclaredVariablePattern(keyword, variable, type_))
}

func (this *AstBuilder) HandleDotAccess(operatorToken *scanner.Token, endToken *scanner.Token, isNullAware bool) {
	this.DebugEvent("DotAccess")
	this.DoDotExpression(operatorToken)
}

func (this *AstBuilder) HandleDotShorthandContext(token *scanner.Token) {
	this.DebugEvent("DotShorthandContext")
	if !this.EnabledDotShorthands() {
		this.reportFeatureNotEnabled(nil, features.FeatureDot_shorthands, token)
	}
	var dotShorthand ast.Expression = cast[ast.Expression](this.Pop(nil))
	if func() bool { _, ok := any(dotShorthand).(ast.DotShorthandMixin); return ok }() {
		dotShorthand.(ast.DotShorthandMixin).SetIsDotShorthand(true)
	} else {
	}
	this.Push(dotShorthand)
}

func (this *AstBuilder) HandleDotShorthandHead(periodToken *scanner.Token) {
	this.DebugEvent("DotShorthandHead")
	if !this.EnabledDotShorthands() {
		this.reportFeatureNotEnabled(nil, features.FeatureDot_shorthands, periodToken)
	}
	var operand ast.Expression = cast[ast.Expression](this.Pop(nil))
	if func() bool { _, ok := any(operand).(*ast.SimpleIdentifier); return ok }() {
		this.Push(ast.NewDotShorthandPropertyAccess(periodToken, operand.(*ast.SimpleIdentifier)))
	} else if func() bool { _, ok := any(operand).(*ast.MethodInvocation); return ok }() {
		this.Push(ast.NewDotShorthandInvocation(operand.(*ast.MethodInvocation).ArgumentList(), operand.(*ast.MethodInvocation).MethodName(), periodToken, operand.(*ast.MethodInvocation).TypeArguments()))
	} else {
		this.Push(operand)
	}
}

func (this *AstBuilder) HandleDottedName(count int, firstIdentifier *scanner.Token) {
	this.DebugEvent("DottedName")
	var identifiers []*scanner.Token = PopTypedList2[*scanner.Token](this, count)
	var tokens []*scanner.Token = []*scanner.Token{}
	if len(identifiers) > 0 {
		var t *scanner.Token = identifiers[0]
		var end *scanner.Token = identifiers[len(identifiers)-1]
		for t != end {
			tokens = append(tokens, t)
			t = nonNull(t.Next)
		}
		tokens = append(tokens, end)
	}
	this.Push(ast.NewDottedName(tokens))
}

func (this *AstBuilder) HandleElseControlFlow(elseToken *scanner.Token) {
	this.Push(elseToken)
}

func (this *AstBuilder) HandleEmptyFunctionBody(semicolon *scanner.Token) {
	this.DebugEvent("EmptyFunctionBody")
	this.Pop(nil)
	this.Pop(nil)
	this.Push(ast.NewEmptyFunctionBody(semicolon))
}

func (this *AstBuilder) HandleEmptyStatement(semicolon *scanner.Token) {
	this.DebugEvent("EmptyStatement")
	this.Push(ast.NewEmptyStatement(semicolon))
}

func (this *AstBuilder) HandleEnumElement(beginToken *scanner.Token, augmentToken *scanner.Token) {
	this.DebugEvent("EnumElement")
	var argumentList *ast.ArgumentList = castNil[*ast.ArgumentList](this.Pop(nil))
	var tmpConstructor *ast.ConstructorName = castNil[*ast.ConstructorName](this.Pop(nil))
	var constant *ast.EnumConstantDeclaration = cast[*ast.EnumConstantDeclaration](this.Pop(nil))
	if !this.EnableEnhancedEnums() && (argumentList != nil || tmpConstructor != nil && (tmpConstructor.Type().TypeArguments() != nil || tmpConstructor.Name() != nil)) {
		var token *scanner.Token = func() *scanner.Token {
			if argumentList != nil {
				return argumentList.BeginToken()
			}
			return nonNull(tmpConstructor).BeginToken()
		}()
		this.reportFeatureNotEnabled(nil, features.FeatureEnhanced_enums, token)
	}
	var typeArguments *ast.TypeArgumentList
	var constructorSelector *ast.ConstructorSelector
	if tmpConstructor != nil {
		typeArguments = tmpConstructor.Type().TypeArguments()
		var constructorNamePeriod *scanner.Token = tmpConstructor.Period()
		var constructorNameId *ast.SimpleIdentifier = tmpConstructor.Name()
		if constructorNamePeriod != nil && constructorNameId != nil {
			constructorSelector = ast.NewConstructorSelector(constructorNameId, constructorNamePeriod)
		}
	}
	if argumentList != nil {
		constant = ast.NewEnumConstantDeclaration(ast.NewEnumConstantArguments(argumentList, constructorSelector, typeArguments), augmentToken, constant.DocumentationComment(), constant.Metadata().Slice(), constant.Name())
	}
	this.Push(constant)
}

func (this *AstBuilder) HandleEnumElements(elementsEndToken *scanner.Token, elementsCount int) {
	this.DebugEvent("EnumElements")
	var builder *enumDeclarationBuilder = cast[*enumDeclarationBuilder](this.classLikeBuilder)
	var constants []*ast.EnumConstantDeclaration = PopTypedList2[*ast.EnumConstantDeclaration](this, elementsCount)
	builder.constants = append(builder.Constants(), constants...)
	if parser.Optional(";", elementsEndToken) {
		builder.SetSemicolon(elementsEndToken)
	}
	if !this.EnableEnhancedEnums() && parser.Optional(";", elementsEndToken) {
		this.reportFeatureNotEnabled(nil, features.FeatureEnhanced_enums, elementsEndToken)
	}
}

func (this *AstBuilder) HandleEnumHeader(augmentToken *scanner.Token, enumKeyword *scanner.Token, leftBrace *scanner.Token) {
	this.DebugEvent("EnumHeader")
	var implementsClause *ast.ImplementsClause = castNil[*ast.ImplementsClause](this.Pop(NullValuesIdentifierList))
	var withClause *ast.WithClause = castNil[*ast.WithClause](this.Pop(NullValuesWithClause))
	var primaryConstructorBuilder *primaryConstructorBuilder = castNil[*primaryConstructorBuilder](this.Pop(NullValuesPrimaryConstructor))
	castNil[*scanner.Token](this.Pop(nil))
	var typeParameters *ast.TypeParameterList = castNil[*ast.TypeParameterList](this.Pop(nil))
	var name *ast.SimpleIdentifier = cast[*ast.SimpleIdentifier](this.Pop(nil))
	var metadata []*ast.Annotation = castSliceNil[*ast.Annotation](this.Pop(nil))
	var comment *ast.Comment = this.findComment(metadata, enumKeyword)
	if !this.EnableEnhancedEnums() && (withClause != nil || implementsClause != nil || typeParameters != nil) {
		var token *scanner.Token = func() *scanner.Token {
			if withClause != nil {
				return withClause.WithKeyword()
			}
			return func() *scanner.Token {
				if implementsClause != nil {
					return implementsClause.ImplementsKeyword()
				}
				return nonNull(typeParameters).BeginToken()
			}()
		}()
		this.reportFeatureNotEnabled(nil, features.FeatureEnhanced_enums, token)
	}
	this.classLikeBuilder = NewEnumDeclarationBuilder(augmentToken, comment, enumKeyword, implementsClause, leftBrace, metadata, name.Token(), primaryConstructorBuilder, func() *scanner.Token {
		if _v := leftBrace.EndGroup(); _v != nil {
			return _v
		}
		return leftBrace
	}(), nil, typeParameters, withClause)
}

func (this *AstBuilder) HandleEnumNoWithClause() {
	this.Push(NullValuesWithClause)
}

func (this *AstBuilder) HandleEnumWithClause(withKeyword *scanner.Token) {
	var mixinTypes []*ast.NamedType = this.popNamedTypeList(diagnostic.ExpectedNamedTypeWith)
	this.Push(ast.NewWithClause(mixinTypes, withKeyword))
}

func (this *AstBuilder) HandleErrorToken(token *scanner.Token) {
	translateErrorToken(token, this.DiagnosticReporter().ReportScannerError)
}

func (this *AstBuilder) HandleExpressionFunctionBody(arrowToken *scanner.Token, semicolon *scanner.Token) {
	this.DebugEvent("ExpressionFunctionBody")
	var expression ast.Expression = cast[ast.Expression](this.Pop(nil))
	this.ReportErrorIfSuper(expression)
	var star *scanner.Token = castNil[*scanner.Token](this.Pop(nil))
	var asyncKeyword *scanner.Token = castNil[*scanner.Token](this.Pop(nil))
	if this.ParseFunctionBodies() {
		this.Push(ast.NewExpressionFunctionBody(expression, arrowToken, asyncKeyword, semicolon, star))
	} else {
		this.Push(ast.NewEmptyFunctionBody(nonNull(semicolon)))
	}
}

func (this *AstBuilder) HandleExpressionStatement(beginToken *scanner.Token, semicolon *scanner.Token) {
	this.DebugEvent("ExpressionStatement")
	var expression ast.Expression = cast[ast.Expression](this.Pop(nil))
	this.ReportErrorIfSuper(expression)
	if func() bool { _, ok := any(expression).(*ast.SimpleIdentifier); return ok }() && ptrEq(func() *bool {
		if _t := expression.(*ast.SimpleIdentifier).Token().Keyword(); _t != nil {
			return ptr(_t.IsBuiltInOrPseudo())
		}
		return nil
	}(), false) {
		this.HandleRecoverableError(diag.ExpectedStatement, expression.(*ast.SimpleIdentifier).BeginToken(), expression.(*ast.SimpleIdentifier).EndToken())
	}
	if func() bool { _, ok := any(expression).(*ast.AssignmentExpression); return ok }() {
		if !expression.(*ast.AssignmentExpression).LeftHandSide().IsAssignable() {
			this.HandleRecoverableError(diag.IllegalAssignmentToNonAssignable, expression.(*ast.AssignmentExpression).LeftHandSide().BeginToken(), expression.(*ast.AssignmentExpression).LeftHandSide().EndToken())
		}
	}
	this.Push(ast.NewExpressionStatement(expression, semicolon))
}

func (this *AstBuilder) HandleFinallyBlock(finallyKeyword *scanner.Token) {
	this.DebugEvent("FinallyBlock")
}

func (this *AstBuilder) HandleForInitializerEmptyStatement(token *scanner.Token) {
	this.DebugEvent("ForInitializerEmptyStatement")
	this.Push(NullValuesExpression)
}

func (this *AstBuilder) HandleForInitializerExpressionStatement(token *scanner.Token, forIn bool) {
	this.DebugEvent("ForInitializerExpressionStatement")
}

func (this *AstBuilder) HandleForInitializerLocalVariableDeclaration(token *scanner.Token, forIn bool) {
	this.DebugEvent("ForInitializerLocalVariableDeclaration")
}

func (this *AstBuilder) HandleForInitializerPatternVariableAssignment(keyword *scanner.Token, equals *scanner.Token) {
	var expression ast.Expression = cast[ast.Expression](this.Pop(nil))
	var pattern ast.DartPattern = cast[ast.DartPattern](this.Pop(nil))
	var metadata []*ast.Annotation = castSliceNil[*ast.Annotation](this.Pop(nil))
	this.Push(ast.NewPatternVariableDeclaration(nil, equals, expression, keyword, metadata, pattern))
}

func (this *AstBuilder) HandleForInLoopParts(awaitToken *scanner.Token, forToken *scanner.Token, leftParenthesis *scanner.Token, patternKeyword *scanner.Token, inKeyword *scanner.Token) {
	var iterable ast.Expression = cast[ast.Expression](this.Pop(nil))
	var variableOrDeclaration any = this.Pop(nil)
	this.ReportErrorIfSuper(iterable)
	var forLoopParts ast.ForEachParts
	if patternKeyword != nil {
		var metadata []*ast.Annotation = castSliceNil[*ast.Annotation](this.Pop(nil))
		forLoopParts = ast.NewForEachPartsWithPattern(inKeyword, iterable, patternKeyword, func() []*ast.Annotation {
			if _v := metadata; _v != nil {
				return _v
			}
			return []*ast.Annotation{}
		}(), cast[ast.DartPattern](variableOrDeclaration))
	} else if func() bool { _, ok := any(variableOrDeclaration).(*ast.VariableDeclarationStatement); return ok }() {
		var variableList *ast.VariableDeclarationList = variableOrDeclaration.(*ast.VariableDeclarationStatement).Variables()
		forLoopParts = ast.NewForEachPartsWithDeclaration(inKeyword, iterable, ast.NewDeclaredIdentifier(variableList.DocumentationComment(), variableList.Keyword(), variableList.Metadata().Slice(), variableList.Variables().First().Name(), variableList.Type()))
	} else {
		if !(func() bool { _, ok := any(variableOrDeclaration).(*ast.SimpleIdentifier); return ok }()) {
			if !nonNull(leftParenthesis.Next).IsIdentifier() {
				this.Parser().Rewriter().InsertSyntheticIdentifier(leftParenthesis, "")
			}
			variableOrDeclaration = ast.NewSimpleIdentifier(nonNull(leftParenthesis.Next))
		}
		forLoopParts = ast.NewForEachPartsWithIdentifier(variableOrDeclaration.(*ast.SimpleIdentifier), inKeyword, iterable)
	}
	this.Push(func() any {
		if _v := awaitToken; _v != nil {
			return _v
		}
		return NullValuesAwaitToken
	}())
	this.Push(forToken)
	this.Push(leftParenthesis)
	this.Push(forLoopParts)
}

func (this *AstBuilder) HandleForLoopParts(forKeyword *scanner.Token, leftParen *scanner.Token, leftSeparator *scanner.Token, rightSeparator *scanner.Token, updateExpressionCount int) {
	var updates []ast.Expression = PopTypedList2[ast.Expression](this, updateExpressionCount)
	var conditionStatement ast.Statement = cast[ast.Statement](this.Pop(nil))
	var initializerPart any = this.Pop(nil)
	for _, update := range updates {
		this.ReportErrorIfSuper(update)
	}
	var condition ast.Expression
	var rightSeparator_local *scanner.Token
	if func() bool { _, ok := any(conditionStatement).(*ast.ExpressionStatement); return ok }() {
		condition = conditionStatement.(*ast.ExpressionStatement).Expression()
		rightSeparator_local = nonNull(conditionStatement.(*ast.ExpressionStatement).Semicolon())
	} else {
		rightSeparator_local = (cast[*ast.EmptyStatement](conditionStatement)).Semicolon()
	}
	var forLoopParts ast.ForParts
	if func() bool { _, ok := any(initializerPart).(*ast.VariableDeclarationStatement); return ok }() {
		forLoopParts = ast.NewForPartsWithDeclarations(condition, leftSeparator, rightSeparator_local, updates, initializerPart.(*ast.VariableDeclarationStatement).Variables())
	} else if func() bool { _, ok := any(initializerPart).(*ast.PatternVariableDeclaration); return ok }() {
		forLoopParts = ast.NewForPartsWithPattern(condition, leftSeparator, rightSeparator_local, updates, initializerPart.(*ast.PatternVariableDeclaration))
	} else {
		forLoopParts = ast.NewForPartsWithExpression(condition, castNil[ast.Expression](initializerPart), leftSeparator, rightSeparator_local, updates)
	}
	this.Push(forKeyword)
	this.Push(leftParen)
	this.Push(forLoopParts)
}

func (this *AstBuilder) HandleFormalParameterWithoutValue(token *scanner.Token) {
	this.DebugEvent("FormalParameterWithoutValue")
	this.Push(NullValuesParameterDefaultValue)
}

func (this *AstBuilder) HandleIdentifier(token *scanner.Token, context parser.IdentifierContext) {
	this.DebugEvent("handleIdentifier")
	if context.InSymbol() || context == parser.IdentifierContextDottedName || context == parser.IdentifierContextDottedNameContinuation || context == parser.IdentifierContextLabelDeclaration || context == parser.IdentifierContextLabelReference {
		this.Push(token)
		return
	}
	var identifier *ast.SimpleIdentifier = ast.NewSimpleIdentifier(token)
	if context.InLibraryOrPartOfDeclaration() {
		if !context.IsContinuation() {
			this.Push([]*scanner.Token{token})
		} else {
			this.Push(token)
		}
	} else if context == parser.IdentifierContextEnumValueDeclaration {
		var metadata []*ast.Annotation = castSliceNil[*ast.Annotation](this.Pop(nil))
		var comment *ast.Comment = this.findComment(metadata, token)
		var augmentKeyword *scanner.Token
		if previous := token.Previous; previous != nil {
			if parser.Optional("augment", previous) {
				augmentKeyword = previous
			}
		}
		this.Push(ast.NewEnumConstantDeclaration(nil, augmentKeyword, comment, metadata, token))
	} else {
		this.Push(identifier)
	}
}

func (this *AstBuilder) HandleIdentifierList(count int) {
	this.DebugEvent("IdentifierList")
	this.Push(func() any {
		if _v := PopTypedList[*ast.SimpleIdentifier](this, count); _v != nil {
			return _v
		}
		return NullValuesIdentifierList
	}())
}

func (this *AstBuilder) HandleImplements(implementsKeyword *scanner.Token, interfacesCount int) {
	this.DebugEvent("Implements")
	if implementsKeyword != nil {
		this.EndTypeList(interfacesCount)
		var interfaces []*ast.NamedType = this.popNamedTypeList(diagnostic.ExpectedNamedTypeImplements)
		this.Push(ast.NewImplementsClause(implementsKeyword, interfaces))
	} else {
		this.Push(NullValuesIdentifierList)
	}
}

func (this *AstBuilder) HandleImportPrefix(deferredKeyword *scanner.Token, asKeyword *scanner.Token) {
	this.DebugEvent("ImportPrefix")
	if asKeyword == nil {
		this.Push(NullValuesPrefix)
		this.Push(NullValuesAs)
	} else {
		this.Push(asKeyword)
	}
	this.Push(func() any {
		if _v := deferredKeyword; _v != nil {
			return _v
		}
		return NullValuesDeferred
	}())
}

func (this *AstBuilder) HandleIndexedExpression(question *scanner.Token, leftBracket *scanner.Token, rightBracket *scanner.Token) {
	this.DebugEvent("IndexedExpression")
	var index ast.Expression = cast[ast.Expression](this.Pop(nil))
	var target ast.Expression = castNil[ast.Expression](this.Pop(nil))
	this.ReportErrorIfSuper(index)
	if target == nil {
		var receiver *ast.CascadeExpression = cast[*ast.CascadeExpression](this.Pop(nil))
		var token *scanner.Token = cast[*scanner.Token](this.Peek(nil))
		this.Push(receiver)
		var expression *ast.IndexExpression = ast.NewIndexExpression(index, leftBracket, token, question, rightBracket, nil)
		this.Push(expression)
	} else {
		this.Push(ast.NewIndexExpression(index, leftBracket, nil, question, rightBracket, target))
	}
}

func (this *AstBuilder) HandleInterpolationExpression(leftBracket *scanner.Token, rightBracket *scanner.Token) {
	var expression ast.Expression = cast[ast.Expression](this.Pop(nil))
	this.Push(ast.NewInterpolationExpression(expression, leftBracket, rightBracket))
}

func (this *AstBuilder) HandleInvalidExpression(token *scanner.Token) {
	this.DebugEvent("InvalidExpression")
}

func (this *AstBuilder) HandleInvalidFunctionBody(leftBracket *scanner.Token) {
	this.DebugEvent("InvalidFunctionBody")
	var block *ast.Block = ast.NewBlock(leftBracket, nonNull(leftBracket.EndGroup()), []ast.Statement{})
	var star *scanner.Token = castNil[*scanner.Token](this.Pop(nil))
	var asyncKeyword *scanner.Token = castNil[*scanner.Token](this.Pop(nil))
	this.Push(ast.NewBlockFunctionBody(block, asyncKeyword, star))
}

func (this *AstBuilder) HandleInvalidMember(endToken *scanner.Token) {
	this.DebugEvent("InvalidMember")
	this.Pop(nil)
}

func (this *AstBuilder) HandleInvalidOperatorName(operatorKeyword *scanner.Token, token *scanner.Token) {
	this.DebugEvent("InvalidOperatorName")
	this.Push(NewOperatorName(operatorKeyword, ast.NewSimpleIdentifier(token)))
}

func (this *AstBuilder) HandleInvalidTopLevelBlock(token *scanner.Token) {
	this.Pop(nil)
}

func (this *AstBuilder) HandleInvalidTopLevelDeclaration(endToken *scanner.Token) {
	this.DebugEvent("InvalidTopLevelDeclaration")
	this.Pop(nil)
}

func (this *AstBuilder) HandleInvalidTypeArguments(token *scanner.Token) {
	var invalidTypeArgs *ast.TypeArgumentList = cast[*ast.TypeArgumentList](this.Pop(nil))
	var node any = this.Pop(nil)
	if func() bool { _, ok := any(node).(*ast.ConstructorName); return ok }() {
		this.Push(NewConstructorNameWithInvalidTypeArgs(node.(*ast.ConstructorName), invalidTypeArgs))
	} else {
		panic(ptr("node is an instance of " + dartStr(dartStr(node)) + " in handleInvalidTypeArguments"))
	}
}

func (this *AstBuilder) HandleIsOperator(isOperator *scanner.Token, not *scanner.Token) {
	this.DebugEvent("IsOperator")
	var type_ ast.TypeAnnotation = cast[ast.TypeAnnotation](this.Pop(nil))
	var expression ast.Expression = cast[ast.Expression](this.Pop(nil))
	this.ReportErrorIfSuper(expression)
	this.Push(ast.NewIsExpression(expression, isOperator, not, type_))
}

func (this *AstBuilder) HandleLabel(colon *scanner.Token) {
	this.DebugEvent("Label")
	var name *scanner.Token = cast[*scanner.Token](this.Pop(nil))
	this.Push(ast.NewLabel(colon, name))
}

func (this *AstBuilder) HandleListPattern(count int, leftBracket *scanner.Token, rightBracket *scanner.Token) {
	this.DebugEvent("ListPattern")
	var elements []ast.ListPatternElement = PopTypedList2[ast.ListPatternElement](this, count)
	var typeArguments *ast.TypeArgumentList = castNil[*ast.TypeArgumentList](this.Pop(nil))
	this.Push(ast.NewListPattern(elements, leftBracket, rightBracket, typeArguments))
}

func (this *AstBuilder) HandleLiteralBool(token *scanner.Token) {
	var value bool = parser.BoolFromToken(token)
	this.DebugEvent("LiteralBool")
	this.Push(ast.NewBooleanLiteral(token, value))
}

func (this *AstBuilder) HandleLiteralDouble(token *scanner.Token) {
	this.DebugEvent("LiteralDouble")
	this.Push(ast.NewDoubleLiteral(token, dartDoubleParse(token.Lexeme())))
}

func (this *AstBuilder) HandleLiteralDoubleWithSeparators(token *scanner.Token) {
	this.DebugEvent("LiteralDouble")
	if !this.enableDigitSeparators {
		this.reportFeatureNotEnabled(nil, features.FeatureDigit_separators, token)
	}
	this.Push(ast.NewDoubleLiteral(token, doubleFromToken(token, true)))
}

func (this *AstBuilder) HandleLiteralInt(token *scanner.Token) {
	this.DebugEvent("LiteralInt")
	this.Push(ast.NewIntegerLiteral(token, intFromToken(token, false)))
}

func (this *AstBuilder) HandleLiteralIntWithSeparators(token *scanner.Token) {
	this.DebugEvent("LiteralInt")
	if !this.enableDigitSeparators {
		this.reportFeatureNotEnabled(nil, features.FeatureDigit_separators, token)
	}
	this.Push(ast.NewIntegerLiteral(token, intFromToken(token, true)))
}

func (this *AstBuilder) HandleLiteralList(count int, leftBracket *scanner.Token, constKeyword *scanner.Token, rightBracket *scanner.Token) {
	this.DebugEvent("LiteralList")
	var elements []ast.CollectionElement = this.PopCollectionElements(count)
	var typeArguments *ast.TypeArgumentList = castNil[*ast.TypeArgumentList](this.Pop(nil))
	this.Push(ast.NewListLiteral(constKeyword, elements, leftBracket, rightBracket, typeArguments))
}

func (this *AstBuilder) HandleLiteralMapEntry(colon *scanner.Token, endToken *scanner.Token, nullAwareKeyToken *scanner.Token, nullAwareValueToken *scanner.Token) {
	this.DebugEvent("LiteralMapEntry")
	if !this.EnableNullAwareElements() && (nullAwareKeyToken != nil || nullAwareValueToken != nil) {
		this.reportFeatureNotEnabled(nil, features.FeatureNull_aware_elements, func() *scanner.Token {
			if _v := nullAwareKeyToken; _v != nil {
				return _v
			}
			return nonNull(nullAwareValueToken)
		}())
		nullAwareKeyToken = nil
		nullAwareValueToken = nil
	}
	var value ast.Expression = cast[ast.Expression](this.Pop(nil))
	var key ast.Expression = cast[ast.Expression](this.Pop(nil))
	this.Push(ast.NewMapLiteralEntry(key, nullAwareKeyToken, colon, value, nullAwareValueToken))
}

func (this *AstBuilder) HandleLiteralNull(token *scanner.Token) {
	this.DebugEvent("LiteralNull")
	this.Push(ast.NewNullLiteral(token))
}

func (this *AstBuilder) HandleLiteralSetOrMap(count int, leftBrace *scanner.Token, constKeyword *scanner.Token, rightBrace *scanner.Token, hasSetEntry bool) {
	var elements []ast.CollectionElement = this.PopCollectionElements(count)
	var typeArguments *ast.TypeArgumentList = castNil[*ast.TypeArgumentList](this.Pop(nil))
	this.Push(ast.NewSetOrMapLiteral(constKeyword, elements, leftBrace, rightBrace, typeArguments))
}

func (this *AstBuilder) HandleMapPattern(count int, leftBrace *scanner.Token, rightBrace *scanner.Token) {
	this.DebugEvent("MapPattern")
	var elements []ast.MapPatternElement = PopTypedList2[ast.MapPatternElement](this, count)
	var typeArguments *ast.TypeArgumentList = castNil[*ast.TypeArgumentList](this.Pop(nil))
	this.Push(ast.NewMapPattern(elements, leftBrace, rightBrace, typeArguments))
}

func (this *AstBuilder) HandleMapPatternEntry(colon *scanner.Token, endToken *scanner.Token) {
	this.DebugEvent("MapPatternEntry")
	var value ast.DartPattern = cast[ast.DartPattern](this.Pop(nil))
	var key ast.Expression = cast[ast.Expression](this.Pop(nil))
	this.Push(ast.NewMapPatternEntry(key, colon, value))
}

func (this *AstBuilder) HandleMixinHeader(mixinKeyword *scanner.Token) {
	this.DebugEvent("MixinHeader")
	var implementsClause *ast.ImplementsClause = castNil[*ast.ImplementsClause](this.Pop(NullValuesIdentifierList))
	var onClause *ast.MixinOnClause = castNil[*ast.MixinOnClause](this.Pop(NullValuesIdentifierList))
	this.Pop(nil)
	this.Pop(nil)
	var baseKeyword *scanner.Token = castNil[*scanner.Token](this.Pop(NullValuesToken))
	var augmentKeyword *scanner.Token = castNil[*scanner.Token](this.Pop(NullValuesToken))
	var typeParameters *ast.TypeParameterList = castNil[*ast.TypeParameterList](this.Pop(nil))
	var name *ast.SimpleIdentifier = cast[*ast.SimpleIdentifier](this.Pop(nil))
	var metadata []*ast.Annotation = castSliceNil[*ast.Annotation](this.Pop(nil))
	var begin *scanner.Token = func() *scanner.Token {
		if _v := baseKeyword; _v != nil {
			return _v
		}
		return mixinKeyword
	}()
	var comment *ast.Comment = this.findComment(metadata, begin)
	this.classLikeBuilder = NewMixinDeclarationBuilder(augmentKeyword, baseKeyword, comment, implementsClause, TokensOpenCurlyBracket(), metadata, mixinKeyword, name.Token(), onClause, TokensCloseCurlyBracket(), typeParameters)
}

func (this *AstBuilder) HandleMixinOn(onKeyword *scanner.Token, typeCount int) {
	this.DebugEvent("MixinOn")
	if onKeyword != nil {
		this.EndTypeList(typeCount)
		var onTypes []*ast.NamedType = this.popNamedTypeList(diagnostic.ExpectedNamedTypeOn)
		this.Push(ast.NewMixinOnClause(onKeyword, onTypes))
	} else {
		this.Push(NullValuesIdentifierList)
	}
}

func (this *AstBuilder) HandleMixinWithClause(withKeyword *scanner.Token) {
	this.popNamedTypeList(diagnostic.ExpectedNamedTypeWith)
}

func (this *AstBuilder) HandleNamedArgument(colon *scanner.Token) {
	this.DebugEvent("NamedArgument")
	var expression ast.Expression = cast[ast.Expression](this.Pop(nil))
	var name *ast.SimpleIdentifier = cast[*ast.SimpleIdentifier](this.Pop(nil))
	this.Push(ast.NewNamedArgument(expression, colon, name.Token()))
}

func (this *AstBuilder) HandleNamedMixinApplicationWithClause(withKeyword *scanner.Token) {
	var mixinTypes []*ast.NamedType = this.popNamedTypeList(diagnostic.ExpectedNamedTypeWith)
	this.Push(ast.NewWithClause(mixinTypes, withKeyword))
}

func (this *AstBuilder) HandleNamedRecordField(colon *scanner.Token) {
	this.DebugEvent("NamedRecordField")
	var expression ast.Expression = cast[ast.Expression](this.Pop(nil))
	var name *ast.SimpleIdentifier = cast[*ast.SimpleIdentifier](this.Pop(nil))
	this.Push(ast.NewRecordLiteralNamedField(colon, expression, name.Token()))
}

func (this *AstBuilder) HandleNativeClause(nativeToken *scanner.Token, hasName bool) {
	this.DebugEvent("NativeClause")
	if hasName {
		this.nativeName = cast[ast.StringLiteral](this.Pop(nil))
	} else {
		this.nativeName = nil
	}
}

func (this *AstBuilder) HandleNativeFunctionBody(nativeToken *scanner.Token, semicolon *scanner.Token) {
	this.DebugEvent("NativeFunctionBody")
	this.Pop(nil)
	this.Pop(nil)
	this.Push(ast.NewNativeFunctionBody(nativeToken, semicolon, this.NativeName()))
}

func (this *AstBuilder) HandleNewAsIdentifier(token *scanner.Token) {
	if !this.EnableConstructorTearoffs() {
		this.reportFeatureNotEnabled(nil, features.FeatureConstructor_tearoffs, token)
	}
}

func (this *AstBuilder) HandleNoClassBody(semicolonToken *scanner.Token) {
	this.DebugEvent("NoClassBody")
	var builder classLikeDeclarationBuilder = this.classLikeBuilder
	if builder != nil {
		builder.SetEmptyClassBodySemicolon(semicolonToken)
	}
}

func (this *AstBuilder) HandleNoConstructorReferenceContinuationAfterTypeArguments(token *scanner.Token) {
	this.DebugEvent("NoConstructorReferenceContinuationAfterTypeArguments")
	this.Push(NullValuesConstructorReferenceContinuationAfterTypeArguments)
}

func (this *AstBuilder) HandleNoEnumBody(semicolonToken *scanner.Token) {
	this.DebugEvent("NoEnumBody")
	var builder classLikeDeclarationBuilder = this.classLikeBuilder
	if builder != nil {
		builder.SetEmptyClassBodySemicolon(semicolonToken)
	}
}

func (this *AstBuilder) HandleNoExtensionBody(semicolonToken *scanner.Token) {
	this.DebugEvent("NoExtensionBody")
	var builder classLikeDeclarationBuilder = this.classLikeBuilder
	if builder != nil {
		builder.SetEmptyClassBodySemicolon(semicolonToken)
	}
}

func (this *AstBuilder) HandleNoExtensionTypeBody(semicolonToken *scanner.Token) {
	this.DebugEvent("NoExtensionTypeBody")
	var builder classLikeDeclarationBuilder = this.classLikeBuilder
	if builder != nil {
		builder.SetEmptyClassBodySemicolon(semicolonToken)
	}
}

func (this *AstBuilder) HandleNoFieldInitializer(token *scanner.Token) {
	this.DebugEvent("NoFieldInitializer")
	var name *ast.SimpleIdentifier = cast[*ast.SimpleIdentifier](this.Pop(nil))
	this.Push(ast.NewVariableDeclaration(nil, nil, nil, []*ast.Annotation{}, name.Token()))
}

func (this *AstBuilder) HandleNoIdentifier(token *scanner.Token, context parser.IdentifierContext) {
	this.DebugEvent("handleNoIdentifier")
	this.Push(NullValuesIdentifier)
}

func (this *AstBuilder) HandleNoInitializers() {
	this.DebugEvent("NoInitializers")
	if !this.IsFullAst() {
		return
	}
	this.Push(NullValuesConstructorInitializerSeparator)
	this.Push(NullValuesConstructorInitializers)
}

func (this *AstBuilder) HandleNoMixinBody(semicolonToken *scanner.Token) {
	this.DebugEvent("NoMixinBody")
	var builder classLikeDeclarationBuilder = this.classLikeBuilder
	if builder != nil {
		builder.SetEmptyClassBodySemicolon(semicolonToken)
	}
}

func (this *AstBuilder) HandleNonNullAssertExpression(bang *scanner.Token) {
	this.DebugEvent("NonNullAssertExpression")
	this.Push(ast.NewPostfixExpression(cast[ast.Expression](this.Pop(nil)), bang))
}

func (this *AstBuilder) HandleNoPrimaryConstructor(kind parser.DeclarationKind, token *scanner.Token, constKeyword *scanner.Token) {
	this.Push(func() any {
		if _v := constKeyword; _v != nil {
			return _v
		}
		return NewNullValue("Token")
	}())
	this.Push(NullValuesPrimaryConstructor)
}

func (this *AstBuilder) HandleNoTypeNameInConstructorReference(token *scanner.Token) {
	this.DebugEvent("NoTypeNameInConstructorReference")
	var builder *enumDeclarationBuilder = cast[*enumDeclarationBuilder](this.classLikeBuilder)
	this.Push(ast.NewSimpleIdentifier(builder.Name()))
}

func (this *AstBuilder) HandleNoVariableInitializer(token *scanner.Token) {
	this.DebugEvent("NoVariableInitializer")
}

func (this *AstBuilder) HandleNullAssertPattern(bang *scanner.Token) {
	this.DebugEvent("NullAssertPattern")
	this.Push(ast.NewNullAssertPattern(bang, cast[ast.DartPattern](this.Pop(nil))))
}

func (this *AstBuilder) HandleNullAwareElement(nullAwareElement *scanner.Token) {
	this.DebugEvent("NullAwareElement")
	if !this.EnableNullAwareElements() {
		this.reportFeatureNotEnabled(nil, features.FeatureNull_aware_elements, nullAwareElement)
	} else {
		var expression ast.Expression = cast[ast.Expression](this.Pop(nil))
		this.Push(ast.NewNullAwareElement(nullAwareElement, expression))
	}
}

func (this *AstBuilder) HandleNullCheckPattern(question *scanner.Token) {
	this.DebugEvent("NullCheckPattern")
	if !this.featureSet.IsEnabled(features.FeaturePatterns) {
		panic(ptr("Patterns not enabled"))
	}
	this.Push(ast.NewNullCheckPattern(question, cast[ast.DartPattern](this.Pop(nil))))
}

func (this *AstBuilder) HandleObjectPattern(firstIdentifierToken *scanner.Token, dot *scanner.Token, secondIdentifierToken *scanner.Token) {
	this.DebugEvent("ExtractorPattern")
	var arguments *objectPatternFields = cast[*objectPatternFields](this.Pop(nil))
	var typeArguments *ast.TypeArgumentList = castNil[*ast.TypeArgumentList](this.Pop(nil))
	var namedType *ast.NamedType
	if dot != nil && secondIdentifierToken != nil {
		namedType = ast.NewNamedType(ast.NewImportPrefixReference(firstIdentifierToken, dot), secondIdentifierToken, nil, typeArguments)
	} else {
		namedType = ast.NewNamedType(nil, firstIdentifierToken, nil, typeArguments)
	}
	this.Push(ast.NewObjectPattern(arguments.Fields, arguments.LeftParenthesis, arguments.RightParenthesis, namedType))
}

func (this *AstBuilder) HandleObjectPatternFields(count int, beginToken *scanner.Token, endToken *scanner.Token) {
	this.DebugEvent("ExtractorPatternFields")
	var fields []*ast.PatternField = PopTypedList2[*ast.PatternField](this, count)
	this.Push(NewObjectPatternFields(beginToken, endToken, fields))
}

func (this *AstBuilder) HandleOperator(operatorToken *scanner.Token) {
	this.DebugEvent("Operator")
	this.Push(operatorToken)
}

func (this *AstBuilder) HandleOperatorName(operatorKeyword *scanner.Token, token *scanner.Token) {
	this.DebugEvent("OperatorName")
	this.Push(NewOperatorName(operatorKeyword, ast.NewSimpleIdentifier(token)))
}

func (this *AstBuilder) HandleParenthesizedCondition(leftParenthesis *scanner.Token, case_ *scanner.Token, when *scanner.Token) {
	var condition ast.Expression
	var caseClause *ast.CaseClause
	if case_ != nil {
		var whenClause *ast.WhenClause = func() *ast.WhenClause {
			if when != nil {
				return cast[*ast.WhenClause](this.Pop(nil))
			}
			return nil
		}()
		var pattern ast.DartPattern = cast[ast.DartPattern](this.Pop(nil))
		caseClause = ast.NewCaseClause(case_, ast.NewGuardedPattern(pattern, whenClause))
	}
	condition = cast[ast.Expression](this.Pop(nil))
	this.ReportErrorIfSuper(condition)
	this.Push(NewParenthesizedCondition(leftParenthesis, condition, caseClause))
}

func (this *AstBuilder) HandleParenthesizedPattern(leftParenthesis *scanner.Token) {
	this.DebugEvent("ParenthesizedPattern")
	var pattern ast.DartPattern = cast[ast.DartPattern](this.Pop(nil))
	this.Push(ast.NewParenthesizedPattern(leftParenthesis, pattern, nonNull(leftParenthesis.EndGroup())))
}

func (this *AstBuilder) HandlePatternAssignment(equals *scanner.Token) {
	var expression ast.Expression = cast[ast.Expression](this.Pop(nil))
	var pattern ast.DartPattern = cast[ast.DartPattern](this.Pop(nil))
	this.Push(ast.NewPatternAssignment(equals, expression, pattern))
}

func (this *AstBuilder) HandlePatternField(colon *scanner.Token) {
	this.DebugEvent("PatternField")
	var pattern ast.DartPattern = cast[ast.DartPattern](this.Pop(nil))
	var fieldName *ast.PatternFieldName
	if colon != nil {
		var name *scanner.Token = func() *scanner.Token {
			if _t := (castNil[*ast.SimpleIdentifier](this.Pop(nil))); _t != nil {
				return _t.Token()
			}
			return nil
		}()
		fieldName = ast.NewPatternFieldName(colon, name)
	}
	this.Push(ast.NewPatternField(fieldName, pattern))
}

func (this *AstBuilder) HandlePatternVariableDeclarationStatement(keyword *scanner.Token, equals *scanner.Token, semicolon *scanner.Token) {
	var expression ast.Expression = cast[ast.Expression](this.Pop(nil))
	var pattern ast.DartPattern = cast[ast.DartPattern](this.Pop(nil))
	var metadata []*ast.Annotation = castSliceNil[*ast.Annotation](this.Pop(nil))
	var comment *ast.Comment = this.findComment(metadata, keyword)
	this.Push(ast.NewPatternVariableDeclarationStatement(ast.NewPatternVariableDeclaration(comment, equals, expression, keyword, metadata, pattern), semicolon))
}

func (this *AstBuilder) HandleQualified(period *scanner.Token) {
	var identifier any = this.Pop(nil)
	var prefix any = this.Pop(nil)
	if isList(prefix) {
		prefix = append(anyList(prefix), period)
		prefix = append(anyList(prefix), identifier)
		this.Push(anyList(prefix))
	} else if func() bool { _, ok := any(prefix).(*ast.SimpleIdentifier); return ok }() {
		this.Push(ast.NewPrefixedIdentifier(cast[*ast.SimpleIdentifier](identifier), period, prefix.(*ast.SimpleIdentifier)))
	} else {
		this.LogEvent("Qualified with >1 dot")
	}
}

func (this *AstBuilder) HandleRecordPattern(token *scanner.Token, count int) {
	this.DebugEvent("RecordPattern")
	var fields []*ast.PatternField = PopTypedList2[*ast.PatternField](this, count)
	this.Push(ast.NewRecordPattern(fields, token, nonNull(token.EndGroup())))
}

func (this *AstBuilder) HandleRecoverableError(message *diag.Message, startToken *scanner.Token, endToken *scanner.Token) {
	if message == diag.NativeClauseShouldBeAnnotation && this.AllowNativeClause() {
		return
	} else if message.Code == &diag.BuiltInIdentifierInDeclaration.Code {
		if this.IsDartLibrary() {
			return
		}
	}
	this.DebugEvent("Error: " + message.ProblemMessage)
	if pseudoCode(message.Code) == -1 && startToken.IsErrorToken() {
		translateErrorToken(startToken, this.DiagnosticReporter().ReportScannerError)
	} else {
		var offset int = startToken.Offset
		var length int = endToken.End() - offset
		this.AddProblem(message, offset, length, nil, false)
	}
}

func (this *AstBuilder) HandleRecoverDeclarationHeader(kind parser.DeclarationHeaderKind) {
	this.DebugEvent("RecoverClassHeader")
	var implementsClause *ast.ImplementsClause = castNil[*ast.ImplementsClause](this.Pop(NullValuesIdentifierList))
	var withClause *ast.WithClause = castNil[*ast.WithClause](this.Pop(NullValuesWithClause))
	var extendsClause *ast.ExtendsClause = castNil[*ast.ExtendsClause](this.Pop(NullValuesExtendsClause))
	switch kind {
	case parser.DeclarationHeaderKindClass:
		var declaration *classDeclarationBuilder = cast[*classDeclarationBuilder](this.classLikeBuilder)
		if extendsClause != nil {
			if func() *ast.NamedType {
				if _t := declaration.ExtendsClause(); _t != nil {
					return _t.Superclass()
				}
				return nil
			}() == nil {
				declaration.SetExtendsClause(extendsClause)
			}
		}
		if withClause != nil {
			var existingClause *ast.WithClause = declaration.WithClause()
			if existingClause == nil {
				declaration.SetWithClause(withClause)
			} else {
				declaration.SetWithClause(ast.NewWithClause(concat[*ast.NamedType](existingClause.MixinTypes().Slice(), withClause.MixinTypes().Slice()), existingClause.WithKeyword()))
			}
		}
		if implementsClause != nil {
			var existingClause *ast.ImplementsClause = declaration.ImplementsClause()
			if existingClause == nil {
				declaration.SetImplementsClause(implementsClause)
			} else {
				declaration.SetImplementsClause(ast.NewImplementsClause(existingClause.ImplementsKeyword(), concat[*ast.NamedType](existingClause.Interfaces().Slice(), implementsClause.Interfaces().Slice())))
			}
		}
	case parser.DeclarationHeaderKindExtensionType:
	}
}

func (this *AstBuilder) HandleRecoverImport(semicolon *scanner.Token) {
	this.DebugEvent("RecoverImport")
	var combinators []ast.Combinator = castSliceNil[ast.Combinator](this.Pop(nil))
	var deferredKeyword *scanner.Token = castNil[*scanner.Token](this.Pop(NullValuesDeferred))
	var asKeyword *scanner.Token = castNil[*scanner.Token](this.Pop(NullValuesAs))
	var prefix *ast.SimpleIdentifier = castNil[*ast.SimpleIdentifier](this.Pop(NullValuesPrefix))
	var configurations []*ast.Configuration = castSliceNil[*ast.Configuration](this.Pop(nil))
	var directive ast.Directive = this.Directives()[len(this.Directives())-1]
	switch tsv := any(directive).(type) {
	case *ast.ImportDirective:
		_ = tsv
		var mergedAsKeyword *scanner.Token = directive.(*ast.ImportDirective).AsKeyword()
		var mergedPrefix *ast.SimpleIdentifier = directive.(*ast.ImportDirective).Prefix()
		if directive.(*ast.ImportDirective).AsKeyword() == nil && asKeyword != nil {
			mergedAsKeyword = asKeyword
			mergedPrefix = prefix
		}
		this.Directives()[len(this.Directives())-1] = ast.NewImportDirective(mergedAsKeyword, concat[ast.Combinator](directive.(*ast.ImportDirective).Combinators().Slice(), combinators), directive.(*ast.ImportDirective).DocumentationComment(), concat[*ast.Configuration](directive.(*ast.ImportDirective).Configurations().Slice(), configurations), func() *scanner.Token {
			if _v := directive.(*ast.ImportDirective).DeferredKeyword(); _v != nil {
				return _v
			}
			return deferredKeyword
		}(), directive.(*ast.ImportDirective).ImportKeyword(), directive.(*ast.ImportDirective).Metadata().Slice(), mergedPrefix, func() *scanner.Token {
			if _v := semicolon; _v != nil {
				return _v
			}
			return directive.(*ast.ImportDirective).Semicolon()
		}(), directive.(*ast.ImportDirective).Uri())
	default:
		_ = tsv
		panic(ptr(dartStr(dartTypeName(directive))))
	}
}

func (this *AstBuilder) HandleRecoverMixinHeader() {
	var builder *mixinDeclarationBuilder = cast[*mixinDeclarationBuilder](this.classLikeBuilder)
	var implementsClause *ast.ImplementsClause = castNil[*ast.ImplementsClause](this.Pop(NullValuesIdentifierList))
	var onClause *ast.MixinOnClause = castNil[*ast.MixinOnClause](this.Pop(NullValuesIdentifierList))
	if onClause != nil {
		var existingClause *ast.MixinOnClause = builder.OnClause()
		if existingClause == nil {
			builder.SetOnClause(onClause)
		} else {
			builder.SetOnClause(ast.NewMixinOnClause(existingClause.OnKeyword(), concat[*ast.NamedType](existingClause.SuperclassConstraints().Slice(), onClause.SuperclassConstraints().Slice())))
		}
	}
	if implementsClause != nil {
		var existingClause *ast.ImplementsClause = builder.ImplementsClause()
		if existingClause == nil {
			builder.SetImplementsClause(implementsClause)
		} else {
			builder.SetImplementsClause(ast.NewImplementsClause(implementsClause.ImplementsKeyword(), concat[*ast.NamedType](existingClause.Interfaces().Slice(), implementsClause.Interfaces().Slice())))
		}
	}
}

func (this *AstBuilder) HandleRelationalPattern(token *scanner.Token) {
	this.DebugEvent("RelationalPattern")
	this.Push(ast.NewRelationalPattern(cast[ast.Expression](this.Pop(nil)), token))
}

func (this *AstBuilder) HandleRestPattern(dots *scanner.Token, hasSubPattern bool) {
	var subPattern ast.DartPattern = func() ast.DartPattern {
		if hasSubPattern {
			return cast[ast.DartPattern](this.Pop(nil))
		}
		return nil
	}()
	this.Push(ast.NewRestPatternElement(dots, subPattern))
}

func (this *AstBuilder) HandleScript(token *scanner.Token) {
	this.DebugEvent("Script")
	this.scriptTag = ast.NewScriptTag(token)
}

func (this *AstBuilder) HandleSend(beginToken *scanner.Token, endToken *scanner.Token) {
	this.DebugEvent("Send")
	var argumentList *ast.ArgumentList = castNil[*ast.ArgumentList](this.Pop(nil))
	var typeArguments *ast.TypeArgumentList = castNil[*ast.TypeArgumentList](this.Pop(nil))
	if argumentList != nil {
		this.DoInvocation(typeArguments, argumentList)
	} else {
		this.DoPropertyGet()
	}
}

// The 3.14 parser combines the old noTypeArguments/noArguments/send events.
// Keep their V1 stack effects rather than constructing upstream V2 nodes.
func (this *AstBuilder) HandleSendWithoutArguments(beginToken, endToken, nextToken *scanner.Token) {
	this.HandleNoTypeArguments(nextToken)
	this.HandleNoArguments(nextToken)
	this.HandleSend(beginToken, endToken)
}

func (this *AstBuilder) HandleInvocationWithoutTypeArguments(beginToken, endToken *scanner.Token) {
	argumentList := cast[*ast.ArgumentList](this.Pop(nil))
	this.HandleNoTypeArguments(beginToken)
	this.Push(argumentList)
	this.HandleSend(beginToken, endToken)
}

func (this *AstBuilder) HandleSpreadExpression(spreadToken *scanner.Token) {
	var expression ast.Expression = cast[ast.Expression](this.Pop(nil))
	this.Push(ast.NewSpreadElement(expression, spreadToken))
}

func (this *AstBuilder) HandleStringPart(literalString *scanner.Token) {
	this.DebugEvent("StringPart")
	this.Push(literalString)
}

func (this *AstBuilder) HandleSuperExpression(superKeyword *scanner.Token, context parser.IdentifierContext) {
	this.DebugEvent("SuperExpression")
	this.Push(ast.NewSuperExpression(superKeyword))
}

func (this *AstBuilder) HandleSwitchCaseNoWhenClause(token *scanner.Token) {
	this.DebugEvent("SwitchCaseNoWhenClause")
}

func (this *AstBuilder) HandleSwitchExpressionCasePattern(token *scanner.Token) {
	this.DebugEvent("SwitchExpressionCasePattern")
}

func (this *AstBuilder) HandleSymbolVoid(voidKeyword *scanner.Token) {
	this.DebugEvent("SymbolVoid")
	this.Push(voidKeyword)
}

func (this *AstBuilder) HandleThisExpression(thisKeyword *scanner.Token, context parser.IdentifierContext) {
	this.DebugEvent("ThisExpression")
	this.Push(ast.NewThisExpression(thisKeyword))
}

func (this *AstBuilder) HandleThrowExpression(throwToken *scanner.Token, endToken *scanner.Token) {
	this.DebugEvent("ThrowExpression")
	this.Push(ast.NewThrowExpression(cast[ast.Expression](this.Pop(nil)), throwToken))
}

func (this *AstBuilder) HandleType(beginToken *scanner.Token, question *scanner.Token) {
	this.DebugEvent("Type")
	var arguments *ast.TypeArgumentList = castNil[*ast.TypeArgumentList](this.Pop(nil))
	var name ast.Identifier = cast[ast.Identifier](this.Pop(nil))
	this.Push(ast.ToNamedType(name, question, arguments))
}

func (this *AstBuilder) HandleTypeArgumentApplication(openAngleBracket *scanner.Token) {
	var typeArguments *ast.TypeArgumentList = cast[*ast.TypeArgumentList](this.Pop(nil))
	var receiver ast.Expression = cast[ast.Expression](this.Pop(nil))
	if !this.EnableConstructorTearoffs() {
		this.reportFeatureNotEnabled(typeArguments.RightBracket(), features.FeatureConstructor_tearoffs, typeArguments.LeftBracket())
	}
	this.ReportErrorIfSuper(receiver)
	this.Push(ast.NewFunctionReference(receiver, typeArguments))
}

func (this *AstBuilder) HandleTypeVariablesDefined(token *scanner.Token, count int) {
	this.DebugEvent("handleTypeVariablesDefined")
	this.Push(PopTypedList[*ast.TypeParameter](this, count))
}

func (this *AstBuilder) HandleUnaryPostfixAssignmentExpression(operator *scanner.Token) {
	this.DebugEvent("UnaryPostfixAssignmentExpression")
	var expression ast.Expression = cast[ast.Expression](this.Pop(nil))
	if !expression.IsAssignable() {
		this.HandleRecoverableError(diag.IllegalAssignmentToNonAssignable, operator, operator)
	}
	this.Push(ast.NewPostfixExpression(expression, operator))
}

func (this *AstBuilder) HandleUnaryPrefixAssignmentExpression(operator *scanner.Token) {
	this.DebugEvent("UnaryPrefixAssignmentExpression")
	var expression ast.Expression = cast[ast.Expression](this.Pop(nil))
	if !expression.IsAssignable() {
		this.HandleRecoverableError(diag.MissingAssignableSelector, expression.EndToken(), expression.EndToken())
	}
	this.Push(ast.NewPrefixExpression(expression, operator))
}

func (this *AstBuilder) HandleUnaryPrefixExpression(operator *scanner.Token) {
	this.DebugEvent("UnaryPrefixExpression")
	var operand ast.Expression = cast[ast.Expression](this.Pop(nil))
	if !(operator.Type == scanner.TokenTypeMinus || operator.Type == scanner.TokenTypeTilde) {
		this.ReportErrorIfSuper(operand)
	}
	this.Push(ast.NewPrefixExpression(operand, operator))
}

func (this *AstBuilder) HandleValuedFormalParameter(equals *scanner.Token, token *scanner.Token, kind parser.FormalParameterKind) {
	this.DebugEvent("ValuedFormalParameter")
	var value ast.Expression = cast[ast.Expression](this.Pop(nil))
	this.Push(ast.NewFormalParameterDefaultClause(equals, value))
}

func (this *AstBuilder) HandleVoidKeyword(voidKeyword *scanner.Token) {
	this.DebugEvent("VoidKeyword")
	this.HandleIdentifier(voidKeyword, parser.IdentifierContextTypeReference)
	this.HandleNoTypeArguments(voidKeyword)
	this.HandleType(voidKeyword, nil)
}

func (this *AstBuilder) HandleVoidKeywordWithTypeArguments(voidKeyword *scanner.Token) {
	this.DebugEvent("VoidKeywordWithTypeArguments")
	var arguments *ast.TypeArgumentList = cast[*ast.TypeArgumentList](this.Pop(nil))
	this.HandleIdentifier(voidKeyword, parser.IdentifierContextTypeReference)
	this.Push(arguments)
	this.HandleType(voidKeyword, nil)
}

func (this *AstBuilder) HandleWildcardPattern(keyword *scanner.Token, wildcard *scanner.Token) {
	this.DebugEvent("WildcardPattern")
	var type_ ast.TypeAnnotation = castNil[ast.TypeAnnotation](this.Pop(nil))
	this.Push(ast.NewWildcardPattern(keyword, wildcard, type_))
}

func (this *AstBuilder) InternalProblem(message *diag.Message, charOffset int, uri string) any {
	panic(message.ProblemMessage)
}

func (this *AstBuilder) OptionalOrNull(value string, token *scanner.Token) bool {
	return token == nil || (strEq(strp(value), token.StringValue()))
}

func (this *AstBuilder) ParseDocComment(dartdoc *scanner.Token) *ast.Comment {
	if this.linkDocComments {
		// Linking reads only a comment's raw text (element documentation) and its
		// doc imports; references, code blocks and directives are not built.
		tokens := docTokens(dartdoc)
		docImport := false
		for _, t := range tokens {
			if strings.Contains(t.Lexeme(), "@docImport") {
				docImport = true
				break
			}
		}
		if !docImport {
			return ast.NewComment(nil, nil, nil, false, nil, tokens)
		}
	}
	return NewDocCommentBuilder(this.Parser(), this.DiagnosticReporter().DiagnosticReporter, this.Uri(), this.featureSet, this.languageVersion, this.lineInfo, dartdoc).Build()
}

func (this *AstBuilder) PopCollectionElements(count int) []ast.CollectionElement {
	var elements []ast.CollectionElement = []ast.CollectionElement{}
	for index := count - 1; index >= 0; index-- {
		var element any = this.Pop(nil)
		elements = append(elements, cast[ast.CollectionElement](element))
	}
	return reversed(elements)
}

func (this *AstBuilder) PopList(n int, list []any) []any {
	if n == 0 {
		return nil
	}
	return PopList[any](this.Stack(), n, list, nil)
}

func PopTypedList[T any](this *AstBuilder, count int) []T {
	if count == 0 {
		return nil
	}
	var tailList []T = dartFilled[T](count, *new(T))
	PopList[T](this.Stack(), count, tailList, nil)
	return nonNulls(tailList)
}

func PopTypedList2[T any](this *AstBuilder, count int) []T {
	return PopNonNullableNewList[T](this.Stack(), count)
}

func (this *AstBuilder) ReportErrorIfNullableType(questionMark *scanner.Token) {
	if questionMark != nil {
		this.reportFeatureNotEnabled(nil, features.FeatureNon_nullable, questionMark)
	}
}

func (this *AstBuilder) ReportErrorIfSuper(expression ast.Expression) {
	if func() bool { _, ok := any(expression).(*ast.SuperExpression); return ok }() {
		this.HandleRecoverableError(diag.MissingAssignableSelector, expression.(*ast.SuperExpression).BeginToken(), expression.(*ast.SuperExpression).EndToken())
	}
}

func (this *AstBuilder) beginMethod(declarationKind parser.DeclarationKind, augmentToken *scanner.Token, externalToken *scanner.Token, staticToken *scanner.Token, covariantToken *scanner.Token, varFinalOrConst *scanner.Token, newKeyword *scanner.Token, getOrSet *scanner.Token, name *scanner.Token, enclosingDeclarationName *string) {
	var modifiers *modifiers = NewModifiers()
	if augmentToken != nil {
		modifiers.AugmentKeyword = augmentToken
	}
	if externalToken != nil {
		modifiers.ExternalKeyword = externalToken
	}
	if staticToken != nil {
		var builder classLikeDeclarationBuilder = this.classLikeBuilder
		if !(func() bool { _, ok := any(builder).(*classDeclarationBuilder); return ok }()) || builder.(*classDeclarationBuilder).Name().Lexeme() != name.Lexeme() || getOrSet != nil {
			modifiers.StaticKeyword = staticToken
		}
	}
	if covariantToken != nil {
		modifiers.CovariantKeyword = covariantToken
	}
	if varFinalOrConst != nil {
		modifiers.FinalConstOrVarKeyword = varFinalOrConst
	}
	if newKeyword != nil {
		modifiers.NewKeyword = newKeyword
	}
	this.Push(modifiers)
}

func (this *AstBuilder) buildConstructorDeclaration(beginToken *scanner.Token, endToken *scanner.Token) *ast.ConstructorDeclaration {
	var bodyObject any = this.Pop(nil)
	var initializers []ast.ConstructorInitializer = func() []ast.ConstructorInitializer {
		if _v := (castSliceNil[ast.ConstructorInitializer](this.Pop(nil))); _v != nil {
			return _v
		}
		return []ast.ConstructorInitializer{}
	}()
	var separator *scanner.Token = castNil[*scanner.Token](this.Pop(nil))
	var parameters *ast.FormalParameterList = cast[*ast.FormalParameterList](this.Pop(nil))
	var typeParameters *ast.TypeParameterList = castNil[*ast.TypeParameterList](this.Pop(nil))
	var preliminaryName any = this.Pop(nil)
	this.Pop(nil)
	var modifiers *modifiers = castNil[*modifiers](this.Pop(nil))
	var metadata []*ast.Annotation = castSliceNil[*ast.Annotation](this.Pop(nil))
	var comment *ast.Comment = this.findComment(metadata, beginToken)
	var redirectedConstructor *ast.ConstructorName
	var body ast.FunctionBody
	if func() bool { _, ok := any(bodyObject).(ast.FunctionBody); return ok }() {
		body = bodyObject.(ast.FunctionBody)
	} else if func() bool { _, ok := any(bodyObject).(*redirectingFactoryBody); return ok }() {
		separator = bodyObject.(*redirectingFactoryBody).EqualToken
		redirectedConstructor = bodyObject.(*redirectingFactoryBody).ConstructorName
		body = ast.NewEmptyFunctionBody(endToken)
	} else {
		internalProblem(diag.InternalProblemUnhandled.WithArguments(dartStr(dartStr(bodyObject)), "bodyObject"), beginToken.CharOffset(), this.Uri())
	}
	var typeNameIdentifier *ast.SimpleIdentifier
	var period *scanner.Token
	var constructorNameToken *scanner.Token
	var newKeyword *scanner.Token = func() *scanner.Token {
		if _t := modifiers; _t != nil {
			return _t.NewKeyword
		}
		return nil
	}()
	switch tsv := any(preliminaryName).(type) {
	case nil:
		_ = tsv
		break
	case *ast.SimpleIdentifier:
		_ = tsv
		if newKeyword != nil {
			constructorNameToken = preliminaryName.(*ast.SimpleIdentifier).Token()
		} else {
			typeNameIdentifier = preliminaryName.(*ast.SimpleIdentifier)
		}
	case *ast.PrefixedIdentifier:
		_ = tsv
		typeNameIdentifier = preliminaryName.(*ast.PrefixedIdentifier).Prefix()
		period = preliminaryName.(*ast.PrefixedIdentifier).Period()
		constructorNameToken = preliminaryName.(*ast.PrefixedIdentifier).Identifier().Token()
	case *operatorName:
		_ = tsv
		typeNameIdentifier = preliminaryName.(*operatorName).Name
	default:
		_ = tsv
		panic(ptr("name is an instance of " + dartStr(dartStr(preliminaryName)) + " in endClassConstructor"))
	}
	if typeParameters != nil {
		this.HandleRecoverableError(diag.ConstructorWithTypeParameters, typeParameters.BeginToken(), typeParameters.EndToken())
	}
	if func() *scanner.Token {
		if _t := modifiers; _t != nil {
			return _t.ExternalKeyword
		}
		return nil
	}() != nil {
		for _, formalParameter := range parameters.Parameters().Slice() {
			if func() bool { _, ok := any(formalParameter).(*ast.FieldFormalParameter); return ok }() {
				func() *diagnostic.Diagnostic {
					if _t := this.DiagnosticReporter().DiagnosticReporter; _t != nil {
						return _t.Report(diagnostic.ExternalConstructorWithFieldInitializers.At(formalParameter.(*ast.FieldFormalParameter).ThisKeyword()))
					}
					return nil
				}()
			}
		}
	}
	var constructor *ast.ConstructorDeclaration = ast.NewConstructorDeclaration(func() *scanner.Token {
		if _t := modifiers; _t != nil {
			return _t.AugmentKeyword
		}
		return nil
	}(), body, comment, func() *scanner.Token {
		if _t := modifiers; _t != nil {
			return _t.FinalConstOrVarKeyword
		}
		return nil
	}(), func() *scanner.Token {
		if _t := modifiers; _t != nil {
			return _t.ExternalKeyword
		}
		return nil
	}(), nil, initializers, metadata, constructorNameToken, func() *scanner.Token {
		if _t := modifiers; _t != nil {
			return _t.NewKeyword
		}
		return nil
	}(), parameters, period, redirectedConstructor, separator, typeNameIdentifier)
	return constructor
}

func (this *AstBuilder) buildFactoryConstructorDeclaration(beginToken *scanner.Token, endToken *scanner.Token, factoryKeyword *scanner.Token) *ast.ConstructorDeclaration {
	var body ast.FunctionBody
	var separator *scanner.Token
	var redirectedConstructor *ast.ConstructorName
	var bodyObject any = this.Pop(nil)
	if func() bool { _, ok := any(bodyObject).(ast.FunctionBody); return ok }() {
		body = bodyObject.(ast.FunctionBody)
	} else if func() bool { _, ok := any(bodyObject).(*redirectingFactoryBody); return ok }() {
		separator = bodyObject.(*redirectingFactoryBody).EqualToken
		redirectedConstructor = bodyObject.(*redirectingFactoryBody).ConstructorName
		body = ast.NewEmptyFunctionBody(endToken)
	} else {
		internalProblem(diag.InternalProblemUnhandled.WithArguments(dartStr(dartStr(bodyObject)), "bodyObject"), beginToken.CharOffset(), this.Uri())
	}
	var parameters *ast.FormalParameterList = cast[*ast.FormalParameterList](this.Pop(nil))
	var typeParameters *ast.TypeParameterList = castNil[*ast.TypeParameterList](this.Pop(nil))
	var preliminaryName ast.Identifier = castNil[ast.Identifier](this.Pop(nil))
	var modifiers *modifiers = castNil[*modifiers](this.Pop(nil))
	var metadata []*ast.Annotation = castSliceNil[*ast.Annotation](this.Pop(nil))
	var comment *ast.Comment = this.findComment(metadata, beginToken)
	if typeParameters != nil {
		this.HandleRecoverableError(diag.ConstructorWithTypeParameters, typeParameters.BeginToken(), typeParameters.EndToken())
	}
	var typeNameIdentifier *ast.SimpleIdentifier
	var period *scanner.Token
	var constructorNameToken *scanner.Token
	switch tsv := any(preliminaryName).(type) {
	case nil:
		_ = tsv
		break
	case *ast.SimpleIdentifier:
		_ = tsv
		if this.featureSet.IsEnabled(features.FeaturePrimary_constructors) {
			var enclosingClassName *scanner.Token = func() *scanner.Token {
				if _t := this.classLikeBuilder; _t != nil {
					return _t.Name()
				}
				return nil
			}()
			if strEq(func() *string {
				if _t := enclosingClassName; _t != nil {
					return ptr(_t.Lexeme())
				}
				return nil
			}(), strp(preliminaryName.(*ast.SimpleIdentifier).Token().Lexeme())) {
				typeNameIdentifier = preliminaryName.(*ast.SimpleIdentifier)
			} else {
				constructorNameToken = preliminaryName.(*ast.SimpleIdentifier).Token()
			}
		} else {
			typeNameIdentifier = preliminaryName.(*ast.SimpleIdentifier)
		}
	case *ast.PrefixedIdentifier:
		_ = tsv
		typeNameIdentifier = preliminaryName.(*ast.PrefixedIdentifier).Prefix()
		period = preliminaryName.(*ast.PrefixedIdentifier).Period()
		constructorNameToken = preliminaryName.(*ast.PrefixedIdentifier).Identifier().Token()
	}
	var constructor *ast.ConstructorDeclaration = ast.NewConstructorDeclaration(func() *scanner.Token {
		if _t := modifiers; _t != nil {
			return _t.AugmentKeyword
		}
		return nil
	}(), body, comment, func() *scanner.Token {
		if _t := modifiers; _t != nil {
			return _t.FinalConstOrVarKeyword
		}
		return nil
	}(), func() *scanner.Token {
		if _t := modifiers; _t != nil {
			return _t.ExternalKeyword
		}
		return nil
	}(), factoryKeyword, []ast.ConstructorInitializer{}, metadata, constructorNameToken, nil, parameters, period, redirectedConstructor, separator, typeNameIdentifier)
	return constructor
}

func (this *AstBuilder) endClassConstructor(beginToken *scanner.Token, beginParam *scanner.Token, beginInitializers *scanner.Token, endToken *scanner.Token) {
	this.classLikeBuilder.SetMembers(append(func() []ast.ClassMember {
		if _t := this.classLikeBuilder; _t != nil {
			return _t.Members()
		}
		return nil
	}(), this.buildConstructorDeclaration(beginToken, endToken)))
}

func (this *AstBuilder) endClassFields(abstractToken *scanner.Token, augmentToken *scanner.Token, externalToken *scanner.Token, staticToken *scanner.Token, covariantToken *scanner.Token, lateToken *scanner.Token, varFinalOrConst *scanner.Token, count int, beginToken *scanner.Token, endToken *scanner.Token) {
	if abstractToken != nil {
		if staticToken != nil && !this.EnableAugmentations() {
			this.HandleRecoverableError(diag.AbstractStaticField, abstractToken, abstractToken)
		}
		if lateToken != nil {
			this.HandleRecoverableError(diag.AbstractLateField, abstractToken, abstractToken)
		}
	}
	if externalToken != nil {
		if lateToken != nil {
			this.HandleRecoverableError(diag.ExternalLateField, externalToken, externalToken)
		}
	}
	var variables []*ast.VariableDeclaration = PopTypedList2[*ast.VariableDeclaration](this, count)
	var type_ ast.TypeAnnotation = castNil[ast.TypeAnnotation](this.Pop(nil))
	var variableList *ast.VariableDeclarationList = ast.NewVariableDeclarationList(nil, varFinalOrConst, lateToken, nil, type_, variables)
	var metadata []*ast.Annotation = castSliceNil[*ast.Annotation](this.Pop(nil))
	var comment *ast.Comment = this.findComment(metadata, beginToken)
	this.classLikeBuilder.SetMembers(append(func() []ast.ClassMember {
		if _t := this.classLikeBuilder; _t != nil {
			return _t.Members()
		}
		return nil
	}(), ast.NewFieldDeclaration(abstractToken, augmentToken, comment, covariantToken, externalToken, variableList, metadata, endToken, staticToken)))
}

func (this *AstBuilder) endClassMethod(getOrSet *scanner.Token, beginToken *scanner.Token, beginParam *scanner.Token, beginInitializers *scanner.Token, endToken *scanner.Token) {
	var bodyObject any = this.Pop(nil)
	this.Pop(nil)
	this.Pop(nil)
	var formalParameters *ast.FormalParameterList = castNil[*ast.FormalParameterList](this.Pop(nil))
	var typeParameters *ast.TypeParameterList = castNil[*ast.TypeParameterList](this.Pop(nil))
	var name any = this.Pop(nil)
	var returnType ast.TypeAnnotation = castNil[ast.TypeAnnotation](this.Pop(nil))
	var modifiers *modifiers = castNil[*modifiers](this.Pop(nil))
	var metadata []*ast.Annotation = castSliceNil[*ast.Annotation](this.Pop(nil))
	var comment *ast.Comment = this.findComment(metadata, beginToken)
	var operatorKeyword *scanner.Token
	var nameId *ast.SimpleIdentifier
	if func() bool { _, ok := any(name).(*ast.SimpleIdentifier); return ok }() {
		nameId = name.(*ast.SimpleIdentifier)
	} else if func() bool { _, ok := any(name).(*operatorName); return ok }() {
		operatorKeyword = name.(*operatorName).OperatorKeyword
		nameId = name.(*operatorName).Name
		if typeParameters != nil {
			this.HandleRecoverableError(diag.OperatorWithTypeParameters, typeParameters.BeginToken(), typeParameters.EndToken())
		}
	} else {
		panic(ptr("name is an instance of " + dartStr(dartStr(name)) + " in endClassMethod"))
	}
	if func() *scanner.TokenType {
		if _t := getOrSet; _t != nil {
			return _t.Keyword()
		}
		return nil
	}() == scanner.KeywordSet {
		formalParameters = this.ensureSetterFormalParameter(nameId, formalParameters)
	}
	var body ast.FunctionBody
	if func() bool { _, ok := any(bodyObject).(ast.FunctionBody); return ok }() {
		body = bodyObject.(ast.FunctionBody)
	} else if func() bool { _, ok := any(bodyObject).(*redirectingFactoryBody); return ok }() {
		body = ast.NewEmptyFunctionBody(endToken)
	} else {
		internalProblem(diag.InternalProblemUnhandled.WithArguments(dartStr(dartStr(bodyObject)), "bodyObject"), beginToken.CharOffset(), this.Uri())
	}
	this.classLikeBuilder.SetMembers(append(func() []ast.ClassMember {
		if _t := this.classLikeBuilder; _t != nil {
			return _t.Members()
		}
		return nil
	}(), ast.NewMethodDeclaration(func() *scanner.Token {
		if _t := modifiers; _t != nil {
			return _t.AugmentKeyword
		}
		return nil
	}(), body, comment, func() *scanner.Token {
		if _t := modifiers; _t != nil {
			return _t.ExternalKeyword
		}
		return nil
	}(), metadata, func() *scanner.Token {
		if _v := func() *scanner.Token {
			if _t := modifiers; _t != nil {
				return _t.AbstractKeyword
			}
			return nil
		}(); _v != nil {
			return _v
		}
		return func() *scanner.Token {
			if _t := modifiers; _t != nil {
				return _t.StaticKeyword
			}
			return nil
		}()
	}(), nameId.Token(), operatorKeyword, formalParameters, getOrSet, returnType, typeParameters)))
}

func (this *AstBuilder) endFactoryMethod(beginToken *scanner.Token, factoryKeyword *scanner.Token, endToken *scanner.Token) {
	this.classLikeBuilder.SetMembers(append(func() []ast.ClassMember {
		if _t := this.classLikeBuilder; _t != nil {
			return _t.Members()
		}
		return nil
	}(), this.buildFactoryConstructorDeclaration(beginToken, endToken, factoryKeyword)))
}

func (this *AstBuilder) ensureSetterFormalParameter(setterName *ast.SimpleIdentifier, formalParameters *ast.FormalParameterList) *ast.FormalParameterList {
	if formalParameters == nil {
		panic("Parser has recovery, this never happens.")
	}
	var valueFormalParameter ast.FormalParameter = formalParameters.Parameters().FirstOrNull()
	if valueFormalParameter == nil {
		if !formalParameters.LeftParenthesis().IsSynthetic() {
			func() *diagnostic.Diagnostic {
				if _t := this.DiagnosticReporter().DiagnosticReporter; _t != nil {
					return _t.Report(diagnostic.WrongNumberOfParametersForSetter.At(setterName.Token()))
				}
				return nil
			}()
		}
		var valueNameToken *scanner.Token = this.Parser().Rewriter().InsertSyntheticIdentifier(formalParameters.LeftParenthesis(), "")
		return ast.NewFormalParameterList(nil, formalParameters.LeftParenthesis(), []ast.FormalParameter{ast.NewRegularFormalParameter(nil, nil, nil, nil, nil, ast.ParameterKindRequired, nil, valueNameToken, nil, nil)}, nil, formalParameters.RightParenthesis())
	}
	if valueFormalParameter.IsRequiredPositional() && formalParameters.Parameters().Len() == 1 {
		return formalParameters
	}
	func() *diagnostic.Diagnostic {
		if _t := this.DiagnosticReporter().DiagnosticReporter; _t != nil {
			return _t.Report(diagnostic.WrongNumberOfParametersForSetter.At(setterName.Token()))
		}
		return nil
	}()
	return ast.NewFormalParameterList(nil, formalParameters.LeftParenthesis(), []ast.FormalParameter{valueFormalParameter}, nil, formalParameters.RightParenthesis())
}

func (this *AstBuilder) findComment(metadata []*ast.Annotation, tokenAfterMetadata *scanner.Token) *ast.Comment {
	var dartdoc *scanner.Token = this.Parser().FindDartDoc(tokenAfterMetadata)
	if dartdoc == nil {
		if metadata == nil {
			return nil
		}
		var index int = len(metadata)
		for {
			if index == 0 {
				return nil
			}
			index--
			dartdoc = this.Parser().FindDartDoc(metadata[index].BeginToken())
			if dartdoc != nil {
				break
			}
		}
	}
	return this.ParseDocComment(dartdoc)
}

func (this *AstBuilder) handleInstanceCreation(token *scanner.Token) {
	var argumentList *ast.ArgumentList = cast[*ast.ArgumentList](this.Pop(nil))
	var constructorName *ast.ConstructorName
	var typeArguments *ast.TypeArgumentList
	var object any = this.Pop(nil)
	if func() bool { _, ok := any(object).(*constructorNameWithInvalidTypeArgs); return ok }() {
		constructorName = object.(*constructorNameWithInvalidTypeArgs).Name
		typeArguments = object.(*constructorNameWithInvalidTypeArgs).InvalidTypeArgs
	} else {
		constructorName = cast[*ast.ConstructorName](object)
	}
	this.Push(ast.NewInstanceCreationExpression(argumentList, constructorName, token, typeArguments))
}

func (this *AstBuilder) popNamedTypeList(locatableDiagnostic diagnostic.Locatable) []*ast.NamedType {
	var types []ast.TypeAnnotation = castSlice[ast.TypeAnnotation](this.Pop(nil))
	var namedTypes []*ast.NamedType = []*ast.NamedType{}
	for _, type_ := range types {
		if func() bool { _, ok := any(type_).(*ast.NamedType); return ok }() {
			namedTypes = append(namedTypes, type_.(*ast.NamedType))
		} else {
			func() *diagnostic.Diagnostic {
				if _t := this.DiagnosticReporter().DiagnosticReporter; _t != nil {
					return _t.Report(locatableDiagnostic.At(type_))
				}
				return nil
			}()
		}
	}
	return namedTypes
}

func (this *AstBuilder) reportFeatureNotEnabled(endToken *scanner.Token, feature *features.Feature, startToken *scanner.Token) {
	var requiredVersion features.Version = func() features.Version {
		if _v := feature.ReleaseVersion; _v != nil {
			return *_v
		}
		return features.CurrentVersion
	}()
	this.HandleRecoverableError(diag.ExperimentNotEnabled.WithArguments(astBuilderVersionAsString(requiredVersion), feature.EnableString), startToken, func() *scanner.Token {
		if _v := endToken; _v != nil {
			return _v
		}
		return startToken
	}())
}

func (this *AstBuilder) syntheticArgumentList(precedingToken *scanner.Token) *ast.ArgumentList {
	var left *scanner.Token = this.Parser().Rewriter().InsertParens(precedingToken, false)
	var right *scanner.Token = nonNull(left.EndGroup())
	return ast.NewArgumentList([]ast.Argument{}, left, right)
}

func (this *AstBuilder) syntheticFormalParameterList(precedingToken *scanner.Token) *ast.FormalParameterList {
	var left *scanner.Token = this.Parser().Rewriter().InsertParens(precedingToken, false)
	var right *scanner.Token = nonNull(left.EndGroup())
	return ast.NewFormalParameterList(nil, left, []ast.FormalParameter{}, nil, right)
}

func (this *AstBuilder) toAnalyzerParameterKind(type_ parser.FormalParameterKind) ast.ParameterKind {
	switch type_ {
	case parser.FormalParameterKindRequiredPositional:
		return ast.ParameterKindRequired
	case parser.FormalParameterKindRequiredNamed:
		return ast.ParameterKindNamedRequired
	case parser.FormalParameterKindOptionalNamed:
		return ast.ParameterKindNamed
	case parser.FormalParameterKindOptionalPositional:
		return ast.ParameterKindPositional
	}
	panic("unreachable")
}

func astBuilderVersionAsString(version features.Version) string {
	return strconv.Itoa(version.Major) + "." + strconv.Itoa(version.Minor) + "." + strconv.Itoa(version.Patch)
}

type classDeclarationBuilder struct {
	classLikeDeclarationBuilderBase
	augmentKeyword            *scanner.Token
	abstractKeyword           *scanner.Token
	sealedKeyword             *scanner.Token
	baseKeyword               *scanner.Token
	interfaceKeyword          *scanner.Token
	finalKeyword              *scanner.Token
	mixinKeyword              *scanner.Token
	classKeyword              *scanner.Token
	primaryConstructorBuilder *primaryConstructorBuilder
	name                      *scanner.Token
	extendsClause             *ast.ExtendsClause
	withClause                *ast.WithClause
	implementsClause          *ast.ImplementsClause
	nativeClause              *ast.NativeClause
}

func (this *classDeclarationBuilder) initClassDeclarationBuilder(abstractKeyword *scanner.Token, augmentKeyword *scanner.Token, baseKeyword *scanner.Token, classKeyword *scanner.Token, comment *ast.Comment, extendsClause *ast.ExtendsClause, finalKeyword *scanner.Token, implementsClause *ast.ImplementsClause, interfaceKeyword *scanner.Token, leftBracket *scanner.Token, metadata []*ast.Annotation, mixinKeyword *scanner.Token, name *scanner.Token, nativeClause *ast.NativeClause, primaryConstructorBuilder *primaryConstructorBuilder, rightBracket *scanner.Token, sealedKeyword *scanner.Token, typeParameters *ast.TypeParameterList, withClause *ast.WithClause) {
	this.classLikeDeclarationBuilderBase.initClassLikeDeclarationBuilderBase(comment, leftBracket, metadata, rightBracket, typeParameters)
	this.abstractKeyword = abstractKeyword
	this.augmentKeyword = augmentKeyword
	this.baseKeyword = baseKeyword
	this.classKeyword = classKeyword
	this.extendsClause = extendsClause
	this.finalKeyword = finalKeyword
	this.implementsClause = implementsClause
	this.interfaceKeyword = interfaceKeyword
	this.mixinKeyword = mixinKeyword
	this.name = name
	this.nativeClause = nativeClause
	this.primaryConstructorBuilder = primaryConstructorBuilder
	this.sealedKeyword = sealedKeyword
	this.withClause = withClause
}

func NewClassDeclarationBuilder(abstractKeyword *scanner.Token, augmentKeyword *scanner.Token, baseKeyword *scanner.Token, classKeyword *scanner.Token, comment *ast.Comment, extendsClause *ast.ExtendsClause, finalKeyword *scanner.Token, implementsClause *ast.ImplementsClause, interfaceKeyword *scanner.Token, leftBracket *scanner.Token, metadata []*ast.Annotation, mixinKeyword *scanner.Token, name *scanner.Token, nativeClause *ast.NativeClause, primaryConstructorBuilder *primaryConstructorBuilder, rightBracket *scanner.Token, sealedKeyword *scanner.Token, typeParameters *ast.TypeParameterList, withClause *ast.WithClause) *classDeclarationBuilder {
	this := &classDeclarationBuilder{}
	this.initClassDeclarationBuilder(abstractKeyword, augmentKeyword, baseKeyword, classKeyword, comment, extendsClause, finalKeyword, implementsClause, interfaceKeyword, leftBracket, metadata, mixinKeyword, name, nativeClause, primaryConstructorBuilder, rightBracket, sealedKeyword, typeParameters, withClause)
	this.selfclassLikeDeclarationBuilder = this
	return this
}

func (this *classDeclarationBuilder) AugmentKeyword() *scanner.Token { return this.augmentKeyword }

func (this *classDeclarationBuilder) AbstractKeyword() *scanner.Token { return this.abstractKeyword }

func (this *classDeclarationBuilder) SealedKeyword() *scanner.Token { return this.sealedKeyword }

func (this *classDeclarationBuilder) BaseKeyword() *scanner.Token { return this.baseKeyword }

func (this *classDeclarationBuilder) InterfaceKeyword() *scanner.Token { return this.interfaceKeyword }

func (this *classDeclarationBuilder) FinalKeyword() *scanner.Token { return this.finalKeyword }

func (this *classDeclarationBuilder) MixinKeyword() *scanner.Token { return this.mixinKeyword }

func (this *classDeclarationBuilder) ClassKeyword() *scanner.Token { return this.classKeyword }

func (this *classDeclarationBuilder) PrimaryConstructorBuilder() *primaryConstructorBuilder {
	return this.primaryConstructorBuilder
}

func (this *classDeclarationBuilder) Name() *scanner.Token { return this.name }

func (this *classDeclarationBuilder) ExtendsClause() *ast.ExtendsClause { return this.extendsClause }

func (this *classDeclarationBuilder) SetExtendsClause(v *ast.ExtendsClause) { this.extendsClause = v }

func (this *classDeclarationBuilder) WithClause() *ast.WithClause { return this.withClause }

func (this *classDeclarationBuilder) SetWithClause(v *ast.WithClause) { this.withClause = v }

func (this *classDeclarationBuilder) ImplementsClause() *ast.ImplementsClause {
	return this.implementsClause
}

func (this *classDeclarationBuilder) SetImplementsClause(v *ast.ImplementsClause) {
	this.implementsClause = v
}

func (this *classDeclarationBuilder) NativeClause() *ast.NativeClause { return this.nativeClause }

func (this *classDeclarationBuilder) Build() *ast.ClassDeclaration {
	var body ast.ClassBody
	if semicolon := this.EmptyClassBodySemicolon(); semicolon != nil {
		body = ast.NewEmptyClassBody(semicolon)
	} else {
		body = ast.NewBlockClassBody(this.LeftBracket(), this.Members(), this.RightBracket())
	}
	return ast.NewClassDeclaration(this.AbstractKeyword(), this.AugmentKeyword(), this.BaseKeyword(), body, this.ClassKeyword(), this.Comment(), this.ExtendsClause(), this.FinalKeyword(), this.ImplementsClause(), this.InterfaceKeyword(), this.Metadata(), this.MixinKeyword(), this.BuildClassNamePart(this.PrimaryConstructorBuilder(), this.Name()), this.NativeClause(), this.SealedKeyword(), this.WithClause())
}

type classLikeDeclarationBuilderBase struct {
	selfclassLikeDeclarationBuilder classLikeDeclarationBuilder
	comment                         *ast.Comment
	metadata                        []*ast.Annotation
	typeParameters                  *ast.TypeParameterList
	emptyClassBodySemicolon         *scanner.Token
	leftBracket                     *scanner.Token
	members                         []ast.ClassMember
	rightBracket                    *scanner.Token
}

type classLikeDeclarationBuilder interface {
	BuildClassNamePart(primaryConstructorBuilder *primaryConstructorBuilder, typeName *scanner.Token) ast.ClassNamePart
	Comment() *ast.Comment
	Metadata() []*ast.Annotation
	SetMetadata(v []*ast.Annotation)
	TypeParameters() *ast.TypeParameterList
	EmptyClassBodySemicolon() *scanner.Token
	SetEmptyClassBodySemicolon(v *scanner.Token)
	LeftBracket() *scanner.Token
	SetLeftBracket(v *scanner.Token)
	Members() []ast.ClassMember
	SetMembers(v []ast.ClassMember)
	RightBracket() *scanner.Token
	SetRightBracket(v *scanner.Token)
	Name() *scanner.Token
}

func (this *classLikeDeclarationBuilderBase) initClassLikeDeclarationBuilderBase(comment *ast.Comment, leftBracket *scanner.Token, metadata []*ast.Annotation, rightBracket *scanner.Token, typeParameters *ast.TypeParameterList) {
	this.members = []ast.ClassMember{}
	this.comment = comment
	this.leftBracket = leftBracket
	this.metadata = metadata
	this.rightBracket = rightBracket
	this.typeParameters = typeParameters
}

func (this *classLikeDeclarationBuilderBase) Comment() *ast.Comment { return this.comment }

func (this *classLikeDeclarationBuilderBase) Metadata() []*ast.Annotation { return this.metadata }

func (this *classLikeDeclarationBuilderBase) SetMetadata(v []*ast.Annotation) { this.metadata = v }

func (this *classLikeDeclarationBuilderBase) TypeParameters() *ast.TypeParameterList {
	return this.typeParameters
}

func (this *classLikeDeclarationBuilderBase) EmptyClassBodySemicolon() *scanner.Token {
	return this.emptyClassBodySemicolon
}

func (this *classLikeDeclarationBuilderBase) SetEmptyClassBodySemicolon(v *scanner.Token) {
	this.emptyClassBodySemicolon = v
}

func (this *classLikeDeclarationBuilderBase) LeftBracket() *scanner.Token { return this.leftBracket }

func (this *classLikeDeclarationBuilderBase) SetLeftBracket(v *scanner.Token) { this.leftBracket = v }

func (this *classLikeDeclarationBuilderBase) Members() []ast.ClassMember { return this.members }

func (this *classLikeDeclarationBuilderBase) SetMembers(v []ast.ClassMember) { this.members = v }

func (this *classLikeDeclarationBuilderBase) RightBracket() *scanner.Token { return this.rightBracket }

func (this *classLikeDeclarationBuilderBase) SetRightBracket(v *scanner.Token) { this.rightBracket = v }

func (this *classLikeDeclarationBuilderBase) BuildClassNamePart(primaryConstructorBuilder *primaryConstructorBuilder, typeName *scanner.Token) ast.ClassNamePart {
	if builder := primaryConstructorBuilder; builder != nil {
		return builder.Build(typeName, this.TypeParameters())
	} else {
		return ast.NewNameWithTypeParameters(typeName, this.TypeParameters())
	}
}

type constructorNameWithInvalidTypeArgs struct {
	Name            *ast.ConstructorName
	InvalidTypeArgs *ast.TypeArgumentList
}

func (this *constructorNameWithInvalidTypeArgs) initConstructorNameWithInvalidTypeArgs(name *ast.ConstructorName, invalidTypeArgs *ast.TypeArgumentList) {
	this.Name = name
	this.InvalidTypeArgs = invalidTypeArgs
}

func NewConstructorNameWithInvalidTypeArgs(name *ast.ConstructorName, invalidTypeArgs *ast.TypeArgumentList) *constructorNameWithInvalidTypeArgs {
	this := &constructorNameWithInvalidTypeArgs{}
	this.initConstructorNameWithInvalidTypeArgs(name, invalidTypeArgs)
	return this
}

type enumDeclarationBuilder struct {
	classLikeDeclarationBuilderBase
	augmentKeyword            *scanner.Token
	enumKeyword               *scanner.Token
	primaryConstructorBuilder *primaryConstructorBuilder
	name                      *scanner.Token
	withClause                *ast.WithClause
	implementsClause          *ast.ImplementsClause
	constants                 []*ast.EnumConstantDeclaration
	semicolon                 *scanner.Token
}

func (this *enumDeclarationBuilder) initEnumDeclarationBuilder(augmentKeyword *scanner.Token, comment *ast.Comment, enumKeyword *scanner.Token, implementsClause *ast.ImplementsClause, leftBracket *scanner.Token, metadata []*ast.Annotation, name *scanner.Token, primaryConstructorBuilder *primaryConstructorBuilder, rightBracket *scanner.Token, semicolon *scanner.Token, typeParameters *ast.TypeParameterList, withClause *ast.WithClause) {
	this.constants = []*ast.EnumConstantDeclaration{}
	this.classLikeDeclarationBuilderBase.initClassLikeDeclarationBuilderBase(comment, leftBracket, metadata, rightBracket, typeParameters)
	this.augmentKeyword = augmentKeyword
	this.enumKeyword = enumKeyword
	this.implementsClause = implementsClause
	this.name = name
	this.primaryConstructorBuilder = primaryConstructorBuilder
	this.semicolon = semicolon
	this.withClause = withClause
}

func NewEnumDeclarationBuilder(augmentKeyword *scanner.Token, comment *ast.Comment, enumKeyword *scanner.Token, implementsClause *ast.ImplementsClause, leftBracket *scanner.Token, metadata []*ast.Annotation, name *scanner.Token, primaryConstructorBuilder *primaryConstructorBuilder, rightBracket *scanner.Token, semicolon *scanner.Token, typeParameters *ast.TypeParameterList, withClause *ast.WithClause) *enumDeclarationBuilder {
	this := &enumDeclarationBuilder{}
	this.initEnumDeclarationBuilder(augmentKeyword, comment, enumKeyword, implementsClause, leftBracket, metadata, name, primaryConstructorBuilder, rightBracket, semicolon, typeParameters, withClause)
	this.selfclassLikeDeclarationBuilder = this
	return this
}

func (this *enumDeclarationBuilder) AugmentKeyword() *scanner.Token { return this.augmentKeyword }

func (this *enumDeclarationBuilder) EnumKeyword() *scanner.Token { return this.enumKeyword }

func (this *enumDeclarationBuilder) PrimaryConstructorBuilder() *primaryConstructorBuilder {
	return this.primaryConstructorBuilder
}

func (this *enumDeclarationBuilder) Name() *scanner.Token { return this.name }

func (this *enumDeclarationBuilder) WithClause() *ast.WithClause { return this.withClause }

func (this *enumDeclarationBuilder) ImplementsClause() *ast.ImplementsClause {
	return this.implementsClause
}

func (this *enumDeclarationBuilder) Constants() []*ast.EnumConstantDeclaration { return this.constants }

func (this *enumDeclarationBuilder) SetConstants(v []*ast.EnumConstantDeclaration) {
	this.constants = v
}

func (this *enumDeclarationBuilder) Semicolon() *scanner.Token { return this.semicolon }

func (this *enumDeclarationBuilder) SetSemicolon(v *scanner.Token) { this.semicolon = v }

func (this *enumDeclarationBuilder) Build() *ast.EnumDeclaration {
	var body ast.EnumBody
	if semicolon := this.EmptyClassBodySemicolon(); semicolon != nil {
		body = ast.NewEmptyEnumBody(semicolon)
	} else {
		body = ast.NewBlockEnumBody(this.Constants(), this.LeftBracket(), this.Members(), this.RightBracket(), this.Semicolon())
	}
	return ast.NewEnumDeclaration(this.AugmentKeyword(), body, this.Comment(), this.EnumKeyword(), this.ImplementsClause(), this.Metadata(), this.BuildClassNamePart(this.PrimaryConstructorBuilder(), this.Name()), this.WithClause())
}

type extensionDeclarationBuilder struct {
	classLikeDeclarationBuilderBase
	augmentKeyword   *scanner.Token
	extensionKeyword *scanner.Token
	name             *scanner.Token
}

func (this *extensionDeclarationBuilder) initExtensionDeclarationBuilder(augmentKeyword *scanner.Token, comment *ast.Comment, extensionKeyword *scanner.Token, leftBracket *scanner.Token, metadata []*ast.Annotation, name *scanner.Token, rightBracket *scanner.Token, typeParameters *ast.TypeParameterList) {
	this.classLikeDeclarationBuilderBase.initClassLikeDeclarationBuilderBase(comment, leftBracket, metadata, rightBracket, typeParameters)
	this.augmentKeyword = augmentKeyword
	this.extensionKeyword = extensionKeyword
	this.name = name
}

func NewExtensionDeclarationBuilder(augmentKeyword *scanner.Token, comment *ast.Comment, extensionKeyword *scanner.Token, leftBracket *scanner.Token, metadata []*ast.Annotation, name *scanner.Token, rightBracket *scanner.Token, typeParameters *ast.TypeParameterList) *extensionDeclarationBuilder {
	this := &extensionDeclarationBuilder{}
	this.initExtensionDeclarationBuilder(augmentKeyword, comment, extensionKeyword, leftBracket, metadata, name, rightBracket, typeParameters)
	this.selfclassLikeDeclarationBuilder = this
	return this
}

func (this *extensionDeclarationBuilder) AugmentKeyword() *scanner.Token { return this.augmentKeyword }

func (this *extensionDeclarationBuilder) ExtensionKeyword() *scanner.Token {
	return this.extensionKeyword
}

func (this *extensionDeclarationBuilder) Name() *scanner.Token { return this.name }

func (this *extensionDeclarationBuilder) Build(onClause *ast.ExtensionOnClause, typeKeyword *scanner.Token) *ast.ExtensionDeclaration {
	var body ast.ClassBody
	if semicolon := this.EmptyClassBodySemicolon(); semicolon != nil {
		body = ast.NewEmptyClassBody(semicolon)
	} else {
		body = ast.NewBlockClassBody(this.LeftBracket(), this.Members(), this.RightBracket())
	}
	return ast.NewExtensionDeclaration(this.AugmentKeyword(), body, this.Comment(), this.ExtensionKeyword(), this.Metadata(), this.Name(), onClause, typeKeyword, this.TypeParameters())
}

type extensionTypeDeclarationBuilder struct {
	classLikeDeclarationBuilderBase
	augmentKeyword   *scanner.Token
	extensionKeyword *scanner.Token
	name             *scanner.Token
}

func (this *extensionTypeDeclarationBuilder) initExtensionTypeDeclarationBuilder(augmentKeyword *scanner.Token, comment *ast.Comment, extensionKeyword *scanner.Token, leftBracket *scanner.Token, metadata []*ast.Annotation, name *scanner.Token, rightBracket *scanner.Token, typeParameters *ast.TypeParameterList) {
	this.classLikeDeclarationBuilderBase.initClassLikeDeclarationBuilderBase(comment, leftBracket, metadata, rightBracket, typeParameters)
	this.augmentKeyword = augmentKeyword
	this.extensionKeyword = extensionKeyword
	this.name = name
}

func NewExtensionTypeDeclarationBuilder(augmentKeyword *scanner.Token, comment *ast.Comment, extensionKeyword *scanner.Token, leftBracket *scanner.Token, metadata []*ast.Annotation, name *scanner.Token, rightBracket *scanner.Token, typeParameters *ast.TypeParameterList) *extensionTypeDeclarationBuilder {
	this := &extensionTypeDeclarationBuilder{}
	this.initExtensionTypeDeclarationBuilder(augmentKeyword, comment, extensionKeyword, leftBracket, metadata, name, rightBracket, typeParameters)
	this.selfclassLikeDeclarationBuilder = this
	return this
}

func (this *extensionTypeDeclarationBuilder) AugmentKeyword() *scanner.Token {
	return this.augmentKeyword
}

func (this *extensionTypeDeclarationBuilder) ExtensionKeyword() *scanner.Token {
	return this.extensionKeyword
}

func (this *extensionTypeDeclarationBuilder) Name() *scanner.Token { return this.name }

func (this *extensionTypeDeclarationBuilder) Build(constKeyword *scanner.Token, implementsClause *ast.ImplementsClause, primaryConstructorBuilder *primaryConstructorBuilder, typeKeyword *scanner.Token) *ast.ExtensionTypeDeclaration {
	var body ast.ClassBody
	if semicolon := this.EmptyClassBodySemicolon(); semicolon != nil {
		body = ast.NewEmptyClassBody(semicolon)
	} else {
		body = ast.NewBlockClassBody(this.LeftBracket(), this.Members(), this.RightBracket())
	}
	var namePart ast.ClassNamePart = this.BuildClassNamePart(primaryConstructorBuilder, this.Name())
	return ast.NewExtensionTypeDeclaration(this.AugmentKeyword(), body, this.Comment(), this.ExtensionKeyword(), implementsClause, this.Metadata(), namePart, typeKeyword)
}

type functionTypedFormalParameterData struct {
	ReturnType          ast.TypeAnnotation
	FunctionTypedSuffix *ast.FunctionTypedFormalParameterSuffix
}

func (this *functionTypedFormalParameterData) initFunctionTypedFormalParameterData(functionTypedSuffix *ast.FunctionTypedFormalParameterSuffix, returnType ast.TypeAnnotation) {
	this.FunctionTypedSuffix = functionTypedSuffix
	this.ReturnType = returnType
}

func NewFunctionTypedFormalParameterData(functionTypedSuffix *ast.FunctionTypedFormalParameterSuffix, returnType ast.TypeAnnotation) *functionTypedFormalParameterData {
	this := &functionTypedFormalParameterData{}
	this.initFunctionTypedFormalParameterData(functionTypedSuffix, returnType)
	return this
}

type mixinDeclarationBuilder struct {
	classLikeDeclarationBuilderBase
	augmentKeyword   *scanner.Token
	baseKeyword      *scanner.Token
	mixinKeyword     *scanner.Token
	name             *scanner.Token
	onClause         *ast.MixinOnClause
	implementsClause *ast.ImplementsClause
}

func (this *mixinDeclarationBuilder) initMixinDeclarationBuilder(augmentKeyword *scanner.Token, baseKeyword *scanner.Token, comment *ast.Comment, implementsClause *ast.ImplementsClause, leftBracket *scanner.Token, metadata []*ast.Annotation, mixinKeyword *scanner.Token, name *scanner.Token, onClause *ast.MixinOnClause, rightBracket *scanner.Token, typeParameters *ast.TypeParameterList) {
	this.classLikeDeclarationBuilderBase.initClassLikeDeclarationBuilderBase(comment, leftBracket, metadata, rightBracket, typeParameters)
	this.augmentKeyword = augmentKeyword
	this.baseKeyword = baseKeyword
	this.implementsClause = implementsClause
	this.mixinKeyword = mixinKeyword
	this.name = name
	this.onClause = onClause
}

func NewMixinDeclarationBuilder(augmentKeyword *scanner.Token, baseKeyword *scanner.Token, comment *ast.Comment, implementsClause *ast.ImplementsClause, leftBracket *scanner.Token, metadata []*ast.Annotation, mixinKeyword *scanner.Token, name *scanner.Token, onClause *ast.MixinOnClause, rightBracket *scanner.Token, typeParameters *ast.TypeParameterList) *mixinDeclarationBuilder {
	this := &mixinDeclarationBuilder{}
	this.initMixinDeclarationBuilder(augmentKeyword, baseKeyword, comment, implementsClause, leftBracket, metadata, mixinKeyword, name, onClause, rightBracket, typeParameters)
	this.selfclassLikeDeclarationBuilder = this
	return this
}

func (this *mixinDeclarationBuilder) AugmentKeyword() *scanner.Token { return this.augmentKeyword }

func (this *mixinDeclarationBuilder) BaseKeyword() *scanner.Token { return this.baseKeyword }

func (this *mixinDeclarationBuilder) MixinKeyword() *scanner.Token { return this.mixinKeyword }

func (this *mixinDeclarationBuilder) Name() *scanner.Token { return this.name }

func (this *mixinDeclarationBuilder) OnClause() *ast.MixinOnClause { return this.onClause }

func (this *mixinDeclarationBuilder) SetOnClause(v *ast.MixinOnClause) { this.onClause = v }

func (this *mixinDeclarationBuilder) ImplementsClause() *ast.ImplementsClause {
	return this.implementsClause
}

func (this *mixinDeclarationBuilder) SetImplementsClause(v *ast.ImplementsClause) {
	this.implementsClause = v
}

func (this *mixinDeclarationBuilder) Build() *ast.MixinDeclaration {
	var body ast.ClassBody
	if semicolon := this.EmptyClassBodySemicolon(); semicolon != nil {
		body = ast.NewEmptyClassBody(semicolon)
	} else {
		body = ast.NewBlockClassBody(this.LeftBracket(), this.Members(), this.RightBracket())
	}
	return ast.NewMixinDeclaration(this.AugmentKeyword(), this.BaseKeyword(), body, this.Comment(), this.ImplementsClause(), this.Metadata(), this.MixinKeyword(), this.Name(), this.OnClause(), this.TypeParameters())
}

type modifiers struct {
	AbstractKeyword        *scanner.Token
	AugmentKeyword         *scanner.Token
	ExternalKeyword        *scanner.Token
	FinalConstOrVarKeyword *scanner.Token
	NewKeyword             *scanner.Token
	StaticKeyword          *scanner.Token
	CovariantKeyword       *scanner.Token
	RequiredToken          *scanner.Token
	LateToken              *scanner.Token
}

func (this *modifiers) initModifiers() {
}

func NewModifiers() *modifiers {
	this := &modifiers{}
	this.initModifiers()
	return this
}

func (this *modifiers) BeginToken() *scanner.Token {
	var firstToken *scanner.Token
	for _, token := range []*scanner.Token{this.AbstractKeyword, this.ExternalKeyword, this.FinalConstOrVarKeyword, this.NewKeyword, this.StaticKeyword, this.CovariantKeyword, this.RequiredToken, this.LateToken} {
		if firstToken == nil {
			firstToken = token
		} else if token != nil {
			if token.Offset < firstToken.Offset {
				firstToken = token
			}
		}
	}
	return firstToken
}

func (this *modifiers) ConstKeyword() *scanner.Token {
	return func() *scanner.Token {
		if strEq(strp("const"), func() *string {
			if _t := this.FinalConstOrVarKeyword; _t != nil {
				return ptr(_t.Lexeme())
			}
			return nil
		}()) {
			return this.FinalConstOrVarKeyword
		}
		return nil
	}()
}

type objectPatternFields struct {
	LeftParenthesis  *scanner.Token
	RightParenthesis *scanner.Token
	Fields           []*ast.PatternField
}

func (this *objectPatternFields) initObjectPatternFields(leftParenthesis *scanner.Token, rightParenthesis *scanner.Token, fields []*ast.PatternField) {
	this.LeftParenthesis = leftParenthesis
	this.RightParenthesis = rightParenthesis
	this.Fields = fields
}

func NewObjectPatternFields(leftParenthesis *scanner.Token, rightParenthesis *scanner.Token, fields []*ast.PatternField) *objectPatternFields {
	this := &objectPatternFields{}
	this.initObjectPatternFields(leftParenthesis, rightParenthesis, fields)
	return this
}

type operatorName struct {
	OperatorKeyword *scanner.Token
	Name            *ast.SimpleIdentifier
}

func (this *operatorName) initOperatorName(operatorKeyword *scanner.Token, name *ast.SimpleIdentifier) {
	this.OperatorKeyword = operatorKeyword
	this.Name = name
}

func NewOperatorName(operatorKeyword *scanner.Token, name *ast.SimpleIdentifier) *operatorName {
	this := &operatorName{}
	this.initOperatorName(operatorKeyword, name)
	return this
}

type optionalFormalParameters struct {
	Parameters     []ast.FormalParameter
	LeftDelimiter  *scanner.Token
	RightDelimiter *scanner.Token
}

func (this *optionalFormalParameters) initOptionalFormalParameters(parameters []ast.FormalParameter, leftDelimiter *scanner.Token, rightDelimiter *scanner.Token) {
	this.Parameters = parameters
	this.LeftDelimiter = leftDelimiter
	this.RightDelimiter = rightDelimiter
}

func NewOptionalFormalParameters(parameters []ast.FormalParameter, leftDelimiter *scanner.Token, rightDelimiter *scanner.Token) *optionalFormalParameters {
	this := &optionalFormalParameters{}
	this.initOptionalFormalParameters(parameters, leftDelimiter, rightDelimiter)
	return this
}

type parenthesizedCondition struct {
	LeftParenthesis *scanner.Token
	Expression      ast.Expression
	CaseClause      *ast.CaseClause
}

func (this *parenthesizedCondition) initParenthesizedCondition(leftParenthesis *scanner.Token, expression ast.Expression, caseClause *ast.CaseClause) {
	this.LeftParenthesis = leftParenthesis
	this.Expression = expression
	this.CaseClause = caseClause
}

func NewParenthesizedCondition(leftParenthesis *scanner.Token, expression ast.Expression, caseClause *ast.CaseClause) *parenthesizedCondition {
	this := &parenthesizedCondition{}
	this.initParenthesizedCondition(leftParenthesis, expression, caseClause)
	return this
}

func (this *parenthesizedCondition) RightParenthesis() *scanner.Token {
	return nonNull(this.LeftParenthesis.EndGroup())
}

type primaryConstructorBuilder struct {
	ConstKeyword        *scanner.Token
	ConstructorName     *ast.PrimaryConstructorName
	FormalParameterList *ast.FormalParameterList
}

func (this *primaryConstructorBuilder) initPrimaryConstructorBuilder(constKeyword *scanner.Token, constructorName *ast.PrimaryConstructorName, formalParameterList *ast.FormalParameterList) {
	this.ConstKeyword = constKeyword
	this.ConstructorName = constructorName
	this.FormalParameterList = formalParameterList
}

func NewPrimaryConstructorBuilder(constKeyword *scanner.Token, constructorName *ast.PrimaryConstructorName, formalParameterList *ast.FormalParameterList) *primaryConstructorBuilder {
	this := &primaryConstructorBuilder{}
	this.initPrimaryConstructorBuilder(constKeyword, constructorName, formalParameterList)
	return this
}

func (this *primaryConstructorBuilder) Build(typeName *scanner.Token, typeParameters *ast.TypeParameterList) *ast.PrimaryConstructorDeclaration {
	return ast.NewPrimaryConstructorDeclaration(this.ConstKeyword, this.ConstructorName, this.FormalParameterList, typeName, typeParameters)
}

type redirectingFactoryBody struct {
	AsyncKeyword    *scanner.Token
	StarKeyword     *scanner.Token
	EqualToken      *scanner.Token
	ConstructorName *ast.ConstructorName
}

func (this *redirectingFactoryBody) initRedirectingFactoryBody(asyncKeyword *scanner.Token, starKeyword *scanner.Token, equalToken *scanner.Token, constructorName *ast.ConstructorName) {
	this.AsyncKeyword = asyncKeyword
	this.StarKeyword = starKeyword
	this.EqualToken = equalToken
	this.ConstructorName = constructorName
}

func NewRedirectingFactoryBody(asyncKeyword *scanner.Token, starKeyword *scanner.Token, equalToken *scanner.Token, constructorName *ast.ConstructorName) *redirectingFactoryBody {
	this := &redirectingFactoryBody{}
	this.initRedirectingFactoryBody(asyncKeyword, starKeyword, equalToken, constructorName)
	return this
}

// Hand-maintained port of stack_listener.dart for Dart 3.14.
// Do not regenerate: upstream now supports the V2 builder; retain V1 stack values.

package astbuilder

import (
	"fmt"
	"github.com/codenameakshay/dartgo/internal/parser"
	"github.com/codenameakshay/dartgo/internal/parser/diag"
	"github.com/codenameakshay/dartgo/internal/scanner"
	"strings"
)

type NullValues struct {
}

func (this *NullValues) initNullValues() {
}

func NewNullValues() *NullValues {
	this := &NullValues{}
	this.initNullValues()
	return this
}

var NullValuesArguments *NullValue = NewNullValue("Arguments")

var NullValuesAs *NullValue = NewNullValue("As")

var NullValuesAwaitToken *NullValue = NewNullValue("AwaitToken")

var NullValuesBlock *NullValue = NewNullValue("Block")

var NullValuesBreakTarget *NullValue = NewNullValue("BreakTarget")

var NullValuesCascadeReceiver *NullValue = NewNullValue("CascadeReceiver")

var NullValuesCombinators *NullValue = NewNullValue("Combinators")

var NullValuesComments *NullValue = NewNullValue("Comments")

var NullValuesConditionalUris *NullValue = NewNullValue("ConditionalUris")

var NullValuesConditionallySelectedImport *NullValue = NewNullValue("ConditionallySelectedImport")

var NullValuesConstructorInitializerSeparator *NullValue = NewNullValue("ConstructorInitializerSeparator")

var NullValuesConstructorInitializers *NullValue = NewNullValue("ConstructorInitializers")

var NullValuesConstructorReference *NullValue = NewNullValue("ConstructorReference")

var NullValuesConstructorReferenceContinuationAfterTypeArguments *NullValue = NewNullValue("ConstructorReferenceContinuationAfterTypeArguments")

var NullValuesContinueTarget *NullValue = NewNullValue("ContinueTarget")

var NullValuesDeferred *NullValue = NewNullValue("Deferred")

var NullValuesDocumentationComment *NullValue = NewNullValue("DocumentationComment")

var NullValuesEnumConstantInfo *NullValue = NewNullValue("EnumConstantInfo")

var NullValuesExpression *NullValue = NewNullValue("Expression")

var NullValuesExtendsClause *NullValue = NewNullValue("ExtendsClause")

var NullValuesFieldInitializer *NullValue = NewNullValue("FieldInitializer")

var NullValuesFormalParameters *NullValue = NewNullValue("FormalParameters")

var NullValuesFunctionBody *NullValue = NewNullValue("FunctionBody")

var NullValuesFunctionBodyAsyncToken *NullValue = NewNullValue("FunctionBodyAsyncToken")

var NullValuesFunctionBodyStarToken *NullValue = NewNullValue("FunctionBodyStarToken")

var NullValuesHideClause *NullValue = NewNullValue("HideClause")

var NullValuesIdentifier *NullValue = NewNullValue("Identifier")

var NullValuesIdentifierList *NullValue = NewNullValue("IdentifierList")

var NullValuesInitializers *NullValue = NewNullValue("Initializers")

var NullValuesLabels *NullValue = NewNullValue("Labels")

var NullValuesMetadata *NullValue = NewNullValue("Metadata")

var NullValuesModifiers *NullValue = NewNullValue("Modifiers")

var NullValuesName *NullValue = NewNullValue("Name")

var NullValuesNominalVariable *NullValue = NewNullValue("NominalVariable")

var NullValuesNominalParameters *NullValue = NewNullValue("NominalParameters")

var NullValuesOperatorList *NullValue = NewNullValue("OperatorList")

var NullValuesParameterDefaultValue *NullValue = NewNullValue("ParameterDefaultValue")

var NullValuesPattern *NullValue = NewNullValue("Pattern")

var NullValuesPatternList *NullValue = NewNullValue("PatternList")

var NullValuesPrefix *NullValue = NewNullValue("Prefix")

var NullValuesPrimaryConstructor *NullValue = NewNullValue("PrimaryConstructor")

var NullValuesRecordTypeFieldList *NullValue = NewNullValue("RecordTypeFieldList")

var NullValuesShowClause *NullValue = NewNullValue("ShowClause")

var NullValuesStringLiteral *NullValue = NewNullValue("StringLiteral")

var NullValuesStructuralParameters *NullValue = NewNullValue("StructuralParameters")

var NullValuesToken *NullValue = NewNullValue("Token")

var NullValuesType *NullValue = NewNullValue("Type")

var NullValuesTypeArguments *NullValue = NewNullValue("TypeArguments")

var NullValuesTypeBuilder *NullValue = NewNullValue("TypeBuilder")

var NullValuesTypeBuilderList *NullValue = NewNullValue("TypeBuilderList")

var NullValuesTypeList *NullValue = NewNullValue("TypeList")

var NullValuesVarFinalOrConstToken *NullValue = NewNullValue("VarFinalOrConstToken")

var NullValuesVariableDeclarationList *NullValue = NewNullValue("VariableDeclarationList")

var NullValuesWithClause *NullValue = NewNullValue("WithClause")

type stackListenerBase struct {
	parser.NopListener
	selfStackListener StackListener
	stack             Stack
}

type StackListener interface {
	LookupStack(index int) any
	Discard(n int)
	Push(node any)
	PushIfNull(tokenOrNull *scanner.Token, nullValue *NullValue)
	Peek(nullValue *NullValue) any
	Pop(nullValue *NullValue) any
	PopIfNotNull(value any) any
	DebugEvent(name string)
	PrintEvent(name string)
	HandleNoName(token *scanner.Token)
	EndInitializer(endToken *scanner.Token)
	CheckEmpty(charOffset int)
	EndTopLevelDeclaration(endToken *scanner.Token)
	EndCompilationUnit(count int, token *scanner.Token)
	HandleImplicitFormalParameters(token *scanner.Token)
	EndAnonymousMethodInvocation(beginToken *scanner.Token, functionDefinition *scanner.Token, endToken *scanner.Token, isExpression bool)
	HandleClassExtends(extendsKeyword *scanner.Token, typeCount int)
	HandleMixinOn(onKeyword *scanner.Token, typeCount int)
	HandleClassHeader(begin *scanner.Token, classKeyword *scanner.Token, nativeToken *scanner.Token)
	HandleMixinHeader(mixinKeyword *scanner.Token)
	HandleRecoverDeclarationHeader(kind parser.DeclarationHeaderKind)
	HandleRecoverMixinHeader()
	HandleImplements(implementsKeyword *scanner.Token, interfacesCount int)
	HandleInvocationWithoutTypeArguments(beginToken, endToken *scanner.Token)
	HandleSendWithoutArguments(beginToken, endToken, nextToken *scanner.Token)
	HandleNoTypeArguments(token *scanner.Token)
	HandleNoTypeVariables(token *scanner.Token)
	HandleNoConstructorReferenceContinuationAfterTypeArguments(token *scanner.Token)
	HandleNoType(lastConsumed *scanner.Token)
	HandleNoFormalParameters(token *scanner.Token, kind parser.MemberKind)
	HandleNoArguments(token *scanner.Token)
	HandleNativeFunctionBody(nativeToken *scanner.Token, semicolon *scanner.Token)
	HandleNativeFunctionBodyIgnored(nativeToken *scanner.Token, semicolon *scanner.Token)
	HandleNativeFunctionBodySkipped(nativeToken *scanner.Token, semicolon *scanner.Token)
	HandleNoFunctionBody(token *scanner.Token)
	HandleNoInitializers()
	HandleParenthesizedCondition(token *scanner.Token, case_ *scanner.Token, when *scanner.Token)
	EndRecordLiteral(token *scanner.Token, count int, constKeyword *scanner.Token)
	EndParenthesizedExpression(token *scanner.Token)
	BeginLiteralString(token *scanner.Token)
	EndLiteralString(interpolationCount int, endToken *scanner.Token)
	HandleNativeClause(nativeToken *scanner.Token, hasName bool)
	HandleDirectivesOnly()
	HandleExtraneousExpression(token *scanner.Token, message *diag.Message)
	EndCaseExpression(caseKeyword *scanner.Token, when *scanner.Token, colon *scanner.Token)
	EndCatchClause(token *scanner.Token)
	HandleRecoverableError(message *diag.Message, startToken *scanner.Token, endToken *scanner.Token)
	IsIgnoredError(code *diag.Code, token *scanner.Token) bool
	HandleUnescapeError(message *diag.Message, token *scanner.Token, stringOffset int, length int)
	AddProblem(message *diag.Message, charOffset int, length int, context []any, wasHandled bool)
	Stack() Stack
	StackHeight() int
	Uri() string
	IsDartLibrary() bool
}

func (this *stackListenerBase) initStackListenerBase() {
	this.stack = NewStackImpl()
}

func (this *stackListenerBase) Stack() Stack { return this.stack }

var StackListenerDebugStack bool = false

func (this *stackListenerBase) StackHeight() int {
	return this.Stack().Length()
}

func (this *stackListenerBase) LookupStack(index int) any {
	return this.Stack().At(index)
}

func (this *stackListenerBase) Discard(n int) {
	for i := 0; i < n; i++ {
		this.Pop(nil)
	}
}

func (this *stackListenerBase) Push(node any) {
	if isNil(node) {
		internalProblem(diag.InternalProblemUnhandled.WithArguments("null", "push"), -1, this.selfStackListener.Uri())
	}
	this.Stack().Push(node)
}

func (this *stackListenerBase) PushIfNull(tokenOrNull *scanner.Token, nullValue *NullValue) {
	if tokenOrNull == nil {
		this.Stack().Push(nullValue)
	}
}

func (this *stackListenerBase) Peek(nullValue *NullValue) any {
	return this.Stack().Peek(nullValue)
}

func (this *stackListenerBase) Pop(nullValue *NullValue) any {
	return this.Stack().Pop(nullValue)
}

func (this *stackListenerBase) PopIfNotNull(value any) any {
	return func() any {
		if isNil(value) {
			return nil
		}
		return this.Pop(nil)
	}()
}

func (this *stackListenerBase) DebugEvent(name string) {
}

func (this *stackListenerBase) PrintEvent(name string) {
	fmt.Println("\n------------------")
	for _, o := range this.Stack().Values() {
		var s string = "  " + dartStr(o)
		var index int = strings.Index(s, "\n")
		if index != -1 {
			s = s[0:index] + "..."
		}
		fmt.Println(s)
	}
	fmt.Println("  >> " + name)
}

func (this *stackListenerBase) HandleNoName(token *scanner.Token) {
	this.selfStackListener.DebugEvent("handleNoName")
	this.Push(NullValuesIdentifier)
}

func (this *stackListenerBase) EndInitializer(endToken *scanner.Token) {
	this.selfStackListener.DebugEvent("endInitializer")
}

func (this *stackListenerBase) CheckEmpty(charOffset int) {
	if this.Stack().IsNotEmpty() {
		internalProblem(diag.InternalProblemStackNotEmpty.WithArguments(dartJoin(this.Stack().Values(), "\n  "), dartStr(dartTypeName(this))), charOffset, this.selfStackListener.Uri())
	}
}

func (this *stackListenerBase) EndTopLevelDeclaration(endToken *scanner.Token) {
	this.selfStackListener.DebugEvent("TopLevelDeclaration")
	this.CheckEmpty(endToken.CharOffset())
}

func (this *stackListenerBase) EndCompilationUnit(count int, token *scanner.Token) {
	this.selfStackListener.DebugEvent("CompilationUnit")
	this.CheckEmpty(token.CharOffset())
}

func (this *stackListenerBase) HandleImplicitFormalParameters(token *scanner.Token) {
	this.selfStackListener.DebugEvent("ImplicitFormalParameters")
	this.Push(NullValuesFormalParameters)
}

func (this *stackListenerBase) EndAnonymousMethodInvocation(beginToken *scanner.Token, functionDefinition *scanner.Token, endToken *scanner.Token, isExpression bool) {
	this.selfStackListener.DebugEvent("AnonymousMethodInvocation")
	this.Pop(nil)
	this.Pop(nil)
}

func (this *stackListenerBase) HandleClassExtends(extendsKeyword *scanner.Token, typeCount int) {
	this.selfStackListener.DebugEvent("ClassExtends")
}

func (this *stackListenerBase) HandleMixinOn(onKeyword *scanner.Token, typeCount int) {
	this.selfStackListener.DebugEvent("MixinOn")
}

func (this *stackListenerBase) HandleClassHeader(begin *scanner.Token, classKeyword *scanner.Token, nativeToken *scanner.Token) {
	this.selfStackListener.DebugEvent("ClassHeader")
}

func (this *stackListenerBase) HandleMixinHeader(mixinKeyword *scanner.Token) {
	this.selfStackListener.DebugEvent("MixinHeader")
}

func (this *stackListenerBase) HandleRecoverDeclarationHeader(kind parser.DeclarationHeaderKind) {
	this.selfStackListener.DebugEvent("RecoverClassHeader")
}

func (this *stackListenerBase) HandleRecoverMixinHeader() {
	this.selfStackListener.DebugEvent("RecoverMixinHeader")
}

func (this *stackListenerBase) HandleImplements(implementsKeyword *scanner.Token, interfacesCount int) {
	this.selfStackListener.DebugEvent("Implements")
}

func (this *stackListenerBase) HandleNoTypeArguments(token *scanner.Token) {
	this.selfStackListener.DebugEvent("NoTypeArguments")
	this.Push(NullValuesTypeArguments)
}

func (this *stackListenerBase) HandleNoTypeVariables(token *scanner.Token) {
	this.selfStackListener.DebugEvent("NoTypeVariables")
	this.Push(NullValuesNominalParameters)
}

func (this *stackListenerBase) HandleNoConstructorReferenceContinuationAfterTypeArguments(token *scanner.Token) {
	this.selfStackListener.DebugEvent("NoConstructorReferenceContinuationAfterTypeArguments")
}

func (this *stackListenerBase) HandleNoType(lastConsumed *scanner.Token) {
	this.selfStackListener.DebugEvent("NoType")
	this.Push(NullValuesTypeBuilder)
}

func (this *stackListenerBase) HandleNoFormalParameters(token *scanner.Token, kind parser.MemberKind) {
	this.selfStackListener.DebugEvent("NoFormalParameters")
	this.Push(NullValuesFormalParameters)
}

func (this *stackListenerBase) HandleNoArguments(token *scanner.Token) {
	this.selfStackListener.DebugEvent("NoArguments")
	this.Push(NullValuesArguments)
}

func (this *stackListenerBase) HandleNativeFunctionBody(nativeToken *scanner.Token, semicolon *scanner.Token) {
	this.selfStackListener.DebugEvent("NativeFunctionBody")
	this.Push(NullValuesFunctionBody)
}

func (this *stackListenerBase) HandleNativeFunctionBodyIgnored(nativeToken *scanner.Token, semicolon *scanner.Token) {
	this.selfStackListener.DebugEvent("NativeFunctionBodyIgnored")
}

func (this *stackListenerBase) HandleNativeFunctionBodySkipped(nativeToken *scanner.Token, semicolon *scanner.Token) {
	this.selfStackListener.DebugEvent("NativeFunctionBodySkipped")
}

func (this *stackListenerBase) HandleNoFunctionBody(token *scanner.Token) {
	this.selfStackListener.DebugEvent("NoFunctionBody")
	this.Push(NullValuesFunctionBody)
}

func (this *stackListenerBase) HandleNoInitializers() {
	this.selfStackListener.DebugEvent("NoInitializers")
	this.Push(NullValuesInitializers)
}

func (this *stackListenerBase) HandleParenthesizedCondition(token *scanner.Token, case_ *scanner.Token, when *scanner.Token) {
	this.selfStackListener.DebugEvent("handleParenthesizedCondition")
}

func (this *stackListenerBase) EndRecordLiteral(token *scanner.Token, count int, constKeyword *scanner.Token) {
	this.selfStackListener.DebugEvent("RecordLiteral")
}

func (this *stackListenerBase) EndParenthesizedExpression(token *scanner.Token) {
	this.selfStackListener.DebugEvent("ParenthesizedExpression")
}

func (this *stackListenerBase) BeginLiteralString(token *scanner.Token) {
	this.selfStackListener.DebugEvent("beginLiteralString")
	this.Push(token)
}

func (this *stackListenerBase) EndLiteralString(interpolationCount int, endToken *scanner.Token) {
	this.selfStackListener.DebugEvent("endLiteralString")
	if interpolationCount == 0 {
		var token *scanner.Token = cast[*scanner.Token](this.Pop(nil))
		this.Push(parser.UnescapeString(token.Lexeme(), token, this))
	} else {
		internalProblem(diag.InternalProblemUnhandled.WithArguments("string interpolation", "endLiteralString"), endToken.CharOffset(), this.selfStackListener.Uri())
	}
}

func (this *stackListenerBase) HandleNativeClause(nativeToken *scanner.Token, hasName bool) {
	this.selfStackListener.DebugEvent("NativeClause")
	if hasName {
		this.Pop(nil)
	}
}

func (this *stackListenerBase) HandleDirectivesOnly() {
	this.Pop(nil)
}

func (this *stackListenerBase) HandleExtraneousExpression(token *scanner.Token, message *diag.Message) {
	this.selfStackListener.DebugEvent("ExtraneousExpression")
	this.Pop(nil)
}

func (this *stackListenerBase) EndCaseExpression(caseKeyword *scanner.Token, when *scanner.Token, colon *scanner.Token) {
	this.selfStackListener.DebugEvent("CaseExpression")
}

func (this *stackListenerBase) EndCatchClause(token *scanner.Token) {
	this.selfStackListener.DebugEvent("CatchClause")
}

func (this *stackListenerBase) HandleRecoverableError(message *diag.Message, startToken *scanner.Token, endToken *scanner.Token) {
	this.selfStackListener.DebugEvent("Error: " + message.ProblemMessage)
	if this.IsIgnoredError(message.Code, startToken) {
		return
	}
	this.selfStackListener.AddProblem(message, startToken.CharOffset(), parser.LengthOfSpan(startToken, endToken), nil, false)
}

func (this *stackListenerBase) IsIgnoredError(code *diag.Code, token *scanner.Token) bool {
	if code == diag.NativeClauseShouldBeAnnotation.Code {
		return true
	} else if code == diag.CatchSyntaxExtraParameters.Code {
		return true
	} else if code == &diag.BuiltInIdentifierInDeclaration.Code {
		if this.selfStackListener.IsDartLibrary() {
			return true
		}
		return false
	} else {
		return false
	}
}

func (this *stackListenerBase) HandleUnescapeError(message *diag.Message, token *scanner.Token, stringOffset int, length int) {
	this.selfStackListener.AddProblem(message, token.CharOffset()+stringOffset, length, nil, false)
}

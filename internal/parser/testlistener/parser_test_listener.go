// Port of parser_test_listener.dart.

package testlistener

import (
	. "github.com/codenameakshay/dartgo/internal/parser"
	"github.com/codenameakshay/dartgo/internal/parser/diag"
	"github.com/codenameakshay/dartgo/internal/scanner"
	"strconv"
	"strings"
)

type ParserTestListener struct {
	indent int
	sb     *strings.Builder
	trace  bool
	OnSeen func(*scanner.Token)
}

func (this *ParserTestListener) initParserTestListener(trace bool) {
	this.indent = 0
	this.sb = &strings.Builder{}
	this.trace = trace
}

func NewParserTestListener(trace bool) *ParserTestListener {
	this := &ParserTestListener{}
	this.initParserTestListener(trace)
	return this
}

func (this *ParserTestListener) Indent() int { return this.indent }

func (this *ParserTestListener) SetIndent(v int) { this.indent = v }

func (this *ParserTestListener) Sb() *strings.Builder { return this.sb }

func (this *ParserTestListener) Trace() bool { return this.trace }

func (this *ParserTestListener) CheckEof(token *scanner.Token) bool {
	if token.IsEOF() {
		this.DoPrint("// WARNING: Reporting at eof for " + dartStr(token) + ".")
		return true
	}
	var next *scanner.Token = token.Next
	for next != nil && next.Offset == token.Offset && !next.IsEOF() {
		next = next.Next
	}
	if next != nil && next.Offset == token.Offset && next.IsEOF() {
		this.DoPrint("// WARNING: Reporting at the eof offset for " + dartStr(token) + ".")
		return true
	}
	return false
}

func (this *ParserTestListener) Seen(token *scanner.Token) {
	if this.OnSeen != nil {
		this.OnSeen(token)
	}
}

func (this *ParserTestListener) LogEvent(name string) {
	this.DoPrint("logEvent(" + name + ")")
}

func (this *ParserTestListener) BeginArguments(token *scanner.Token) {
	this.Seen(token)
	this.DoPrint("beginArguments(" + dartStr(token) + ")")
	this.indent++
}

func (this *ParserTestListener) EndArguments(count int, beginToken *scanner.Token, endToken *scanner.Token) {
	this.indent--
	this.Seen(beginToken)
	this.Seen(endToken)
	this.DoPrint("endArguments(" + strconv.Itoa(count) + ", " + dartStr(beginToken) + ", " + dartStr(endToken) + ")")
}

func (this *ParserTestListener) HandleObjectPatternFields(count int, beginToken *scanner.Token, endToken *scanner.Token) {
	this.Seen(beginToken)
	this.Seen(endToken)
	this.DoPrint("handleObjectPatternFields(" + strconv.Itoa(count) + ", " + dartStr(beginToken) + ", " + dartStr(endToken) + ")")
}

func (this *ParserTestListener) HandleAsyncModifier(asyncToken *scanner.Token, starToken *scanner.Token) {
	this.Seen(asyncToken)
	this.Seen(starToken)
	this.DoPrint("handleAsyncModifier(" + dartStr(asyncToken) + ", " + dartStr(starToken) + ")")
}

func (this *ParserTestListener) BeginAwaitExpression(token *scanner.Token) {
	this.Seen(token)
	this.DoPrint("beginAwaitExpression(" + dartStr(token) + ")")
	this.indent++
}

func (this *ParserTestListener) EndAwaitExpression(beginToken *scanner.Token, endToken *scanner.Token) {
	this.indent--
	this.Seen(beginToken)
	this.Seen(endToken)
	this.DoPrint("endAwaitExpression(" + dartStr(beginToken) + ", " + dartStr(endToken) + ")")
}

func (this *ParserTestListener) EndInvalidAwaitExpression(beginToken *scanner.Token, endToken *scanner.Token, errorCode *diag.Message) {
	this.indent--
	this.Seen(beginToken)
	this.Seen(endToken)
	this.DoPrint("endInvalidAwaitExpression(" + dartStr(beginToken) + ", " + dartStr(endToken) + ", " + dartStr(errorCode) + ")")
}

func (this *ParserTestListener) BeginBlock(token *scanner.Token, blockKind *BlockKind) {
	this.Seen(token)
	this.DoPrint("beginBlock(" + dartStr(token) + ", " + dartStr(blockKind) + ")")
	this.indent++
}

func (this *ParserTestListener) EndBlock(count int, beginToken *scanner.Token, endToken *scanner.Token, blockKind *BlockKind) {
	this.indent--
	this.Seen(beginToken)
	this.Seen(endToken)
	this.DoPrint("endBlock(" + strconv.Itoa(count) + ", " + dartStr(beginToken) + ", " + dartStr(endToken) + ", " + dartStr(blockKind) + ")")
}

func (this *ParserTestListener) HandleInvalidTopLevelBlock(token *scanner.Token) {
	this.Seen(token)
	this.DoPrint("handleInvalidTopLevelBlock(" + dartStr(token) + ")")
}

func (this *ParserTestListener) BeginCascade(token *scanner.Token) {
	this.Seen(token)
	this.DoPrint("beginCascade(" + dartStr(token) + ")")
	this.indent++
}

func (this *ParserTestListener) EndCascade() {
	this.indent--
	this.DoPrint("endCascade()")
}

func (this *ParserTestListener) BeginCaseExpression(caseKeyword *scanner.Token) {
	this.Seen(caseKeyword)
	this.DoPrint("beginCaseExpression(" + dartStr(caseKeyword) + ")")
	this.indent++
}

func (this *ParserTestListener) EndCaseExpression(caseKeyword *scanner.Token, when *scanner.Token, colon *scanner.Token) {
	this.indent--
	this.Seen(caseKeyword)
	this.Seen(when)
	this.Seen(colon)
	this.DoPrint("endCaseExpression(" + dartStr(caseKeyword) + ", " + dartStr(when) + ", " + dartStr(colon) + ")")
}

func (this *ParserTestListener) BeginClassOrMixinOrExtensionBody(kind DeclarationKind, token *scanner.Token) {
	this.Seen(token)
	this.DoPrint("beginClassOrMixinOrExtensionBody(" + dartStr(kind) + ", " + dartStr(token) + ")")
	this.indent++
}

func (this *ParserTestListener) EndClassOrMixinOrExtensionBody(kind DeclarationKind, memberCount int, beginToken *scanner.Token, endToken *scanner.Token) {
	this.indent--
	this.Seen(beginToken)
	this.Seen(endToken)
	this.DoPrint("endClassOrMixinOrExtensionBody(" + dartStr(kind) + ", " + strconv.Itoa(memberCount) + ", " + dartStr(beginToken) + ", " + dartStr(endToken) + ")")
}

func (this *ParserTestListener) BeginClassOrMixinOrNamedMixinApplicationPrelude(token *scanner.Token) {
	this.Seen(token)
	this.DoPrint("beginClassOrMixinOrNamedMixinApplicationPrelude(" + dartStr(token) + ")")
	this.indent++
}

func (this *ParserTestListener) BeginClassDeclaration(begin *scanner.Token, abstractToken *scanner.Token, sealedToken *scanner.Token, baseToken *scanner.Token, interfaceToken *scanner.Token, finalToken *scanner.Token, augmentToken *scanner.Token, mixinToken *scanner.Token, name *scanner.Token) {
	this.Seen(begin)
	this.Seen(abstractToken)
	this.Seen(sealedToken)
	this.Seen(baseToken)
	this.Seen(interfaceToken)
	this.Seen(finalToken)
	this.Seen(augmentToken)
	this.Seen(mixinToken)
	this.Seen(name)
	this.DoPrint("beginClassDeclaration(" + dartStr(begin) + ", " + dartStr(abstractToken) + ", " + dartStr(sealedToken) + ", " + dartStr(baseToken) + ", " + dartStr(interfaceToken) + ", " + dartStr(finalToken) + ", " + dartStr(augmentToken) + ", " + dartStr(mixinToken) + ", " + dartStr(name) + ")")
	this.indent++
}

func (this *ParserTestListener) HandleClassExtends(extendsKeyword *scanner.Token, typeCount int) {
	this.Seen(extendsKeyword)
	this.DoPrint("handleClassExtends(" + dartStr(extendsKeyword) + ", " + strconv.Itoa(typeCount) + ")")
}

func (this *ParserTestListener) HandleImplements(implementsKeyword *scanner.Token, interfacesCount int) {
	this.Seen(implementsKeyword)
	this.DoPrint("handleImplements(" + dartStr(implementsKeyword) + ", " + strconv.Itoa(interfacesCount) + ")")
}

func (this *ParserTestListener) HandleClassHeader(begin *scanner.Token, classKeyword *scanner.Token, nativeToken *scanner.Token) {
	this.Seen(begin)
	this.Seen(classKeyword)
	this.Seen(nativeToken)
	this.DoPrint("handleClassHeader(" + dartStr(begin) + ", " + dartStr(classKeyword) + ", " + dartStr(nativeToken) + ")")
}

func (this *ParserTestListener) HandleRecoverDeclarationHeader(kind DeclarationHeaderKind) {
	this.DoPrint("handleRecoverDeclarationHeader(" + dartStr(kind) + ")")
}

func (this *ParserTestListener) EndClassDeclaration(beginToken *scanner.Token, endToken *scanner.Token) {
	this.indent--
	this.Seen(beginToken)
	this.Seen(endToken)
	this.DoPrint("endClassDeclaration(" + dartStr(beginToken) + ", " + dartStr(endToken) + ")")
}

func (this *ParserTestListener) HandleNoClassBody(semicolonToken *scanner.Token) {
	this.Seen(semicolonToken)
	this.DoPrint("handleNoClassBody(" + dartStr(semicolonToken) + ")")
}

func (this *ParserTestListener) HandleNoExtensionTypeBody(semicolonToken *scanner.Token) {
	this.Seen(semicolonToken)
	this.DoPrint("handleNoExtensionTypeBody(" + dartStr(semicolonToken) + ")")
}

func (this *ParserTestListener) BeginMixinDeclaration(beginToken *scanner.Token, augmentToken *scanner.Token, baseToken *scanner.Token, mixinKeyword *scanner.Token, name *scanner.Token) {
	this.Seen(beginToken)
	this.Seen(augmentToken)
	this.Seen(baseToken)
	this.Seen(mixinKeyword)
	this.Seen(name)
	this.DoPrint("beginMixinDeclaration(" + dartStr(beginToken) + ", " + dartStr(augmentToken) + ", " + dartStr(baseToken) + ", " + dartStr(mixinKeyword) + ", " + dartStr(name) + ")")
	this.indent++
}

func (this *ParserTestListener) HandleMixinOn(onKeyword *scanner.Token, typeCount int) {
	this.Seen(onKeyword)
	this.DoPrint("handleMixinOn(" + dartStr(onKeyword) + ", " + strconv.Itoa(typeCount) + ")")
}

func (this *ParserTestListener) HandleMixinHeader(mixinKeyword *scanner.Token) {
	this.Seen(mixinKeyword)
	this.DoPrint("handleMixinHeader(" + dartStr(mixinKeyword) + ")")
}

func (this *ParserTestListener) HandleRecoverMixinHeader() {
	this.DoPrint("handleRecoverMixinHeader()")
}

func (this *ParserTestListener) HandleNoMixinBody(semicolonToken *scanner.Token) {
	this.Seen(semicolonToken)
	this.DoPrint("handleNoMixinBody(" + dartStr(semicolonToken) + ")")
}

func (this *ParserTestListener) EndMixinDeclaration(beginToken *scanner.Token, endToken *scanner.Token) {
	this.indent--
	this.Seen(beginToken)
	this.Seen(endToken)
	this.DoPrint("endMixinDeclaration(" + dartStr(beginToken) + ", " + dartStr(endToken) + ")")
}

func (this *ParserTestListener) BeginUncategorizedTopLevelDeclaration(token *scanner.Token) {
	this.Seen(token)
	this.DoPrint("beginUncategorizedTopLevelDeclaration(" + dartStr(token) + ")")
	this.indent++
}

func (this *ParserTestListener) BeginExtensionDeclarationPrelude(extensionKeyword *scanner.Token) {
	this.Seen(extensionKeyword)
	this.DoPrint("beginExtensionDeclarationPrelude(" + dartStr(extensionKeyword) + ")")
	this.indent++
}

func (this *ParserTestListener) BeginExtensionDeclaration(augmentToken *scanner.Token, extensionKeyword *scanner.Token, name *scanner.Token) {
	this.Seen(augmentToken)
	this.Seen(extensionKeyword)
	this.Seen(name)
	this.DoPrint("beginExtensionDeclaration(" + dartStr(augmentToken) + ", " + dartStr(extensionKeyword) + ", " + dartStr(name) + ")")
	this.indent++
}

func (this *ParserTestListener) EndExtensionDeclaration(beginToken *scanner.Token, extensionKeyword *scanner.Token, onKeyword *scanner.Token, endToken *scanner.Token) {
	this.indent--
	this.Seen(beginToken)
	this.Seen(extensionKeyword)
	this.Seen(onKeyword)
	this.Seen(endToken)
	this.DoPrint("endExtensionDeclaration(" + dartStr(beginToken) + ", " + dartStr(extensionKeyword) + ", " + dartStr(onKeyword) + ", " + dartStr(endToken) + ")")
}

func (this *ParserTestListener) HandleNoExtensionBody(semicolonToken *scanner.Token) {
	this.Seen(semicolonToken)
	this.DoPrint("handleNoExtensionBody(" + dartStr(semicolonToken) + ")")
}

func (this *ParserTestListener) BeginExtensionTypeDeclaration(augmentKeyword *scanner.Token, extensionKeyword *scanner.Token, name *scanner.Token) {
	this.Seen(augmentKeyword)
	this.Seen(extensionKeyword)
	this.Seen(name)
	this.DoPrint("beginExtensionTypeDeclaration(" + dartStr(augmentKeyword) + ", " + dartStr(extensionKeyword) + ", " + dartStr(name) + ")")
	this.indent++
}

func (this *ParserTestListener) EndExtensionTypeDeclaration(beginToken *scanner.Token, augmentToken *scanner.Token, extensionKeyword *scanner.Token, typeKeyword *scanner.Token, endToken *scanner.Token) {
	this.indent--
	this.Seen(beginToken)
	this.Seen(augmentToken)
	this.Seen(extensionKeyword)
	this.Seen(typeKeyword)
	this.Seen(endToken)
	this.DoPrint("endExtensionTypeDeclaration(" + dartStr(beginToken) + ", " + dartStr(augmentToken) + ", " + dartStr(extensionKeyword) + ", " + dartStr(typeKeyword) + ", " + dartStr(endToken) + ")")
}

func (this *ParserTestListener) BeginPrimaryConstructor(beginToken *scanner.Token) {
	this.Seen(beginToken)
	this.DoPrint("beginPrimaryConstructor(" + dartStr(beginToken) + ")")
	this.indent++
}

func (this *ParserTestListener) EndPrimaryConstructor(kind DeclarationKind, beginToken *scanner.Token, endToken *scanner.Token, constKeyword *scanner.Token, hasConstructorName bool) {
	this.indent--
	this.Seen(beginToken)
	this.Seen(endToken)
	this.Seen(constKeyword)
	this.DoPrint("endPrimaryConstructor(" + dartStr(kind) + ", " + dartStr(beginToken) + ", " + dartStr(endToken) + ", " + dartStr(constKeyword) + ", " + strconv.FormatBool(hasConstructorName) + ")")
}

func (this *ParserTestListener) HandleNoPrimaryConstructor(kind DeclarationKind, token *scanner.Token, constKeyword *scanner.Token) {
	this.Seen(token)
	this.Seen(constKeyword)
	this.DoPrint("handleNoPrimaryConstructor(" + dartStr(kind) + ", " + dartStr(token) + ", " + dartStr(constKeyword) + ")")
}

func (this *ParserTestListener) BeginPrimaryConstructorBody(token *scanner.Token, augmentToken *scanner.Token) {
	this.Seen(token)
	this.Seen(augmentToken)
	this.DoPrint("beginPrimaryConstructorBody(" + dartStr(token) + ", " + dartStr(augmentToken) + ")")
	this.indent++
}

func (this *ParserTestListener) EndPrimaryConstructorBody(beginToken *scanner.Token, thisToken *scanner.Token, beginInitializers *scanner.Token, endToken *scanner.Token) {
	this.indent--
	this.Seen(beginToken)
	this.Seen(thisToken)
	this.Seen(beginInitializers)
	this.Seen(endToken)
	this.DoPrint("endPrimaryConstructorBody(" + dartStr(beginToken) + ", " + dartStr(thisToken) + ", " + dartStr(beginInitializers) + ", " + dartStr(endToken) + ")")
}

func (this *ParserTestListener) BeginCombinators(token *scanner.Token) {
	this.Seen(token)
	this.DoPrint("beginCombinators(" + dartStr(token) + ")")
	this.indent++
}

func (this *ParserTestListener) EndCombinators(count int) {
	this.indent--
	this.DoPrint("endCombinators(" + strconv.Itoa(count) + ")")
}

func (this *ParserTestListener) BeginCompilationUnit(token *scanner.Token) {
	this.Seen(token)
	this.DoPrint("beginCompilationUnit(" + dartStr(token) + ")")
	this.indent++
}

func (this *ParserTestListener) HandleDirectivesOnly() {
	this.DoPrint("handleDirectivesOnly()")
}

func (this *ParserTestListener) EndCompilationUnit(count int, token *scanner.Token) {
	this.indent--
	this.Seen(token)
	this.DoPrint("endCompilationUnit(" + strconv.Itoa(count) + ", " + dartStr(token) + ")")
}

func (this *ParserTestListener) BeginConstLiteral(token *scanner.Token) {
	this.Seen(token)
	this.DoPrint("beginConstLiteral(" + dartStr(token) + ")")
	this.indent++
}

func (this *ParserTestListener) EndConstLiteral(endToken *scanner.Token) {
	this.indent--
	this.Seen(endToken)
	this.DoPrint("endConstLiteral(" + dartStr(endToken) + ")")
}

func (this *ParserTestListener) BeginConstructorReference(start *scanner.Token) {
	this.Seen(start)
	this.DoPrint("beginConstructorReference(" + dartStr(start) + ")")
	this.indent++
}

func (this *ParserTestListener) EndConstructorReference(start *scanner.Token, periodBeforeName *scanner.Token, endToken *scanner.Token, constructorReferenceContext ConstructorReferenceContext) {
	this.indent--
	this.Seen(start)
	this.Seen(periodBeforeName)
	this.Seen(endToken)
	this.DoPrint("endConstructorReference(" + dartStr(start) + ", " + dartStr(periodBeforeName) + ", " + dartStr(endToken) + ", " + dartStr(constructorReferenceContext) + ")")
}

func (this *ParserTestListener) BeginDoWhileStatement(token *scanner.Token) {
	this.Seen(token)
	this.DoPrint("beginDoWhileStatement(" + dartStr(token) + ")")
	this.indent++
}

func (this *ParserTestListener) EndDoWhileStatement(doKeyword *scanner.Token, whileKeyword *scanner.Token, endToken *scanner.Token) {
	this.indent--
	this.Seen(doKeyword)
	this.Seen(whileKeyword)
	this.Seen(endToken)
	this.DoPrint("endDoWhileStatement(" + dartStr(doKeyword) + ", " + dartStr(whileKeyword) + ", " + dartStr(endToken) + ")")
}

func (this *ParserTestListener) BeginDoWhileStatementBody(token *scanner.Token) {
	this.Seen(token)
	this.DoPrint("beginDoWhileStatementBody(" + dartStr(token) + ")")
	this.indent++
}

func (this *ParserTestListener) EndDoWhileStatementBody(token *scanner.Token) {
	this.indent--
	this.Seen(token)
	this.DoPrint("endDoWhileStatementBody(" + dartStr(token) + ")")
}

func (this *ParserTestListener) BeginWhileStatementBody(token *scanner.Token) {
	this.Seen(token)
	this.DoPrint("beginWhileStatementBody(" + dartStr(token) + ")")
	this.indent++
}

func (this *ParserTestListener) EndWhileStatementBody(endToken *scanner.Token) {
	this.indent--
	this.Seen(endToken)
	this.DoPrint("endWhileStatementBody(" + dartStr(endToken) + ")")
}

func (this *ParserTestListener) BeginEnumDeclarationPrelude(enumKeyword *scanner.Token) {
	this.Seen(enumKeyword)
	this.DoPrint("beginEnumDeclarationPrelude(" + dartStr(enumKeyword) + ")")
	this.indent++
}

func (this *ParserTestListener) BeginEnumDeclaration(beginToken *scanner.Token, augmentToken *scanner.Token, enumKeyword *scanner.Token, name *scanner.Token) {
	this.Seen(beginToken)
	this.Seen(augmentToken)
	this.Seen(enumKeyword)
	this.Seen(name)
	this.DoPrint("beginEnumDeclaration(" + dartStr(beginToken) + ", " + dartStr(augmentToken) + ", " + dartStr(enumKeyword) + ", " + dartStr(name) + ")")
	this.indent++
}

func (this *ParserTestListener) EndEnumDeclaration(beginToken *scanner.Token, enumKeyword *scanner.Token, leftBrace *scanner.Token, memberCount int, endToken *scanner.Token) {
	this.indent--
	this.Seen(beginToken)
	this.Seen(enumKeyword)
	this.Seen(leftBrace)
	this.Seen(endToken)
	this.DoPrint("endEnumDeclaration(" + dartStr(beginToken) + ", " + dartStr(enumKeyword) + ", " + dartStr(leftBrace) + ", " + strconv.Itoa(memberCount) + ", " + dartStr(endToken) + ")")
}

func (this *ParserTestListener) HandleEnumElements(elementsEndToken *scanner.Token, elementsCount int) {
	this.Seen(elementsEndToken)
	this.DoPrint("handleEnumElements(" + dartStr(elementsEndToken) + ", " + strconv.Itoa(elementsCount) + ")")
}

func (this *ParserTestListener) HandleEnumHeader(augmentToken *scanner.Token, enumKeyword *scanner.Token, leftBrace *scanner.Token) {
	this.Seen(augmentToken)
	this.Seen(enumKeyword)
	this.Seen(leftBrace)
	this.DoPrint("handleEnumHeader(" + dartStr(augmentToken) + ", " + dartStr(enumKeyword) + ", " + dartStr(leftBrace) + ")")
}

func (this *ParserTestListener) BeginEnumBody(token *scanner.Token) {
	this.Seen(token)
	this.DoPrint("beginEnumBody(" + dartStr(token) + ")")
	this.indent++
}

func (this *ParserTestListener) EndEnumBody(beginToken *scanner.Token, endToken *scanner.Token) {
	this.indent--
	this.Seen(beginToken)
	this.Seen(endToken)
	this.DoPrint("endEnumBody(" + dartStr(beginToken) + ", " + dartStr(endToken) + ")")
}

func (this *ParserTestListener) HandleNoEnumBody(semicolonToken *scanner.Token) {
	this.Seen(semicolonToken)
	this.DoPrint("handleNoEnumBody(" + dartStr(semicolonToken) + ")")
}

func (this *ParserTestListener) HandleEnumElement(beginToken *scanner.Token, augmentToken *scanner.Token) {
	this.Seen(beginToken)
	this.Seen(augmentToken)
	this.DoPrint("handleEnumElement(" + dartStr(beginToken) + ", " + dartStr(augmentToken) + ")")
}

func (this *ParserTestListener) BeginExport(token *scanner.Token) {
	this.Seen(token)
	this.DoPrint("beginExport(" + dartStr(token) + ")")
	this.indent++
}

func (this *ParserTestListener) EndExport(exportKeyword *scanner.Token, semicolon *scanner.Token) {
	this.indent--
	this.Seen(exportKeyword)
	this.Seen(semicolon)
	this.DoPrint("endExport(" + dartStr(exportKeyword) + ", " + dartStr(semicolon) + ")")
}

func (this *ParserTestListener) HandleExtraneousExpression(token *scanner.Token, message *diag.Message) {
	this.Seen(token)
	this.DoPrint("handleExtraneousExpression(" + dartStr(token) + ", " + dartStr(message) + ")")
}

func (this *ParserTestListener) HandleExpressionStatement(beginToken *scanner.Token, endToken *scanner.Token) {
	this.Seen(beginToken)
	this.Seen(endToken)
	this.DoPrint("handleExpressionStatement(" + dartStr(beginToken) + ", " + dartStr(endToken) + ")")
}

func (this *ParserTestListener) BeginFactory(declarationKind DeclarationKind, lastConsumed *scanner.Token, augmentToken *scanner.Token, externalToken *scanner.Token, constToken *scanner.Token) {
	this.Seen(lastConsumed)
	this.Seen(augmentToken)
	this.Seen(externalToken)
	this.Seen(constToken)
	this.DoPrint("beginFactory(" + dartStr(declarationKind) + ", " + dartStr(lastConsumed) + ", " + dartStr(augmentToken) + ", " + dartStr(externalToken) + ", " + dartStr(constToken) + ")")
	this.indent++
}

func (this *ParserTestListener) EndFactory(kind DeclarationKind, beginToken *scanner.Token, factoryKeyword *scanner.Token, endToken *scanner.Token) {
	this.indent--
	this.Seen(beginToken)
	this.Seen(factoryKeyword)
	this.Seen(endToken)
	this.DoPrint("endFactory(" + dartStr(kind) + ", " + dartStr(beginToken) + ", " + dartStr(factoryKeyword) + ", " + dartStr(endToken) + ")")
}

func (this *ParserTestListener) BeginFormalParameter(token *scanner.Token, kind MemberKind, requiredToken *scanner.Token, covariantToken *scanner.Token, varFinalOrConst *scanner.Token) {
	this.Seen(token)
	this.Seen(requiredToken)
	this.Seen(covariantToken)
	this.Seen(varFinalOrConst)
	this.DoPrint("beginFormalParameter(" + dartStr(token) + ", " + dartStr(kind) + ", " + dartStr(requiredToken) + ", " + dartStr(covariantToken) + ", " + dartStr(varFinalOrConst) + ")")
	this.indent++
}

func (this *ParserTestListener) EndFormalParameter(varOrFinal *scanner.Token, thisKeyword *scanner.Token, superKeyword *scanner.Token, periodAfterThisOrSuper *scanner.Token, nameToken *scanner.Token, initializerStart *scanner.Token, initializerEnd *scanner.Token, kind FormalParameterKind, memberKind MemberKind) {
	this.indent--
	this.Seen(varOrFinal)
	this.Seen(thisKeyword)
	this.Seen(superKeyword)
	this.Seen(periodAfterThisOrSuper)
	this.Seen(nameToken)
	this.Seen(initializerStart)
	this.Seen(initializerEnd)
	this.DoPrint("endFormalParameter(" + dartStr(varOrFinal) + ", " + dartStr(thisKeyword) + ", " + dartStr(superKeyword) + ", " + dartStr(periodAfterThisOrSuper) + ", " + dartStr(nameToken) + ", " + dartStr(initializerStart) + ", " + dartStr(initializerEnd) + ", " + dartStr(kind) + ", " + dartStr(memberKind) + ")")
}

func (this *ParserTestListener) HandleNoFormalParameters(token *scanner.Token, kind MemberKind) {
	this.Seen(token)
	this.DoPrint("handleNoFormalParameters(" + dartStr(token) + ", " + dartStr(kind) + ")")
}

func (this *ParserTestListener) BeginFormalParameters(token *scanner.Token, kind MemberKind) {
	this.Seen(token)
	this.DoPrint("beginFormalParameters(" + dartStr(token) + ", " + dartStr(kind) + ")")
	this.indent++
}

func (this *ParserTestListener) EndFormalParameters(count int, beginToken *scanner.Token, endToken *scanner.Token, kind MemberKind) {
	this.indent--
	this.Seen(beginToken)
	this.Seen(endToken)
	this.DoPrint("endFormalParameters(" + strconv.Itoa(count) + ", " + dartStr(beginToken) + ", " + dartStr(endToken) + ", " + dartStr(kind) + ")")
}

func (this *ParserTestListener) EndFields(kind DeclarationKind, abstractToken *scanner.Token, augmentToken *scanner.Token, externalToken *scanner.Token, staticToken *scanner.Token, covariantToken *scanner.Token, lateToken *scanner.Token, varFinalOrConst *scanner.Token, count int, beginToken *scanner.Token, endToken *scanner.Token) {
	this.indent--
	this.Seen(abstractToken)
	this.Seen(augmentToken)
	this.Seen(externalToken)
	this.Seen(staticToken)
	this.Seen(covariantToken)
	this.Seen(lateToken)
	this.Seen(varFinalOrConst)
	this.Seen(beginToken)
	this.Seen(endToken)
	this.DoPrint("endFields(" + dartStr(kind) + ", " + dartStr(abstractToken) + ", " + dartStr(augmentToken) + ", " + dartStr(externalToken) + ", " + dartStr(staticToken) + ", " + dartStr(covariantToken) + ", " + dartStr(lateToken) + ", " + dartStr(varFinalOrConst) + ", " + strconv.Itoa(count) + ", " + dartStr(beginToken) + ", " + dartStr(endToken) + ")")
}

func (this *ParserTestListener) HandleForInitializerEmptyStatement(token *scanner.Token) {
	this.Seen(token)
	this.DoPrint("handleForInitializerEmptyStatement(" + dartStr(token) + ")")
}

func (this *ParserTestListener) HandleForInitializerExpressionStatement(token *scanner.Token, forIn bool) {
	this.Seen(token)
	this.DoPrint("handleForInitializerExpressionStatement(" + dartStr(token) + ", " + strconv.FormatBool(forIn) + ")")
}

func (this *ParserTestListener) HandleForInitializerLocalVariableDeclaration(token *scanner.Token, forIn bool) {
	this.Seen(token)
	this.DoPrint("handleForInitializerLocalVariableDeclaration(" + dartStr(token) + ", " + strconv.FormatBool(forIn) + ")")
}

func (this *ParserTestListener) HandleForInitializerPatternVariableAssignment(keyword *scanner.Token, equals *scanner.Token) {
	this.Seen(keyword)
	this.Seen(equals)
	this.DoPrint("handleForInitializerPatternVariableAssignment(" + dartStr(keyword) + ", " + dartStr(equals) + ")")
}

func (this *ParserTestListener) BeginForStatement(token *scanner.Token) {
	this.Seen(token)
	this.DoPrint("beginForStatement(" + dartStr(token) + ")")
	this.indent++
}

func (this *ParserTestListener) HandleForLoopParts(forKeyword *scanner.Token, leftParen *scanner.Token, leftSeparator *scanner.Token, rightSeparator *scanner.Token, updateExpressionCount int) {
	this.Seen(forKeyword)
	this.Seen(leftParen)
	this.Seen(leftSeparator)
	this.Seen(rightSeparator)
	this.DoPrint("handleForLoopParts(" + dartStr(forKeyword) + ", " + dartStr(leftParen) + ", " + dartStr(leftSeparator) + ", " + dartStr(rightSeparator) + ", " + strconv.Itoa(updateExpressionCount) + ")")
}

func (this *ParserTestListener) EndForStatement(endToken *scanner.Token) {
	this.indent--
	this.Seen(endToken)
	this.DoPrint("endForStatement(" + dartStr(endToken) + ")")
}

func (this *ParserTestListener) BeginForStatementBody(token *scanner.Token) {
	this.Seen(token)
	this.DoPrint("beginForStatementBody(" + dartStr(token) + ")")
	this.indent++
}

func (this *ParserTestListener) EndForStatementBody(endToken *scanner.Token) {
	this.indent--
	this.Seen(endToken)
	this.DoPrint("endForStatementBody(" + dartStr(endToken) + ")")
}

func (this *ParserTestListener) HandleForInLoopParts(awaitToken *scanner.Token, forToken *scanner.Token, leftParenthesis *scanner.Token, patternKeyword *scanner.Token, inKeyword *scanner.Token) {
	this.Seen(awaitToken)
	this.Seen(forToken)
	this.Seen(leftParenthesis)
	this.Seen(patternKeyword)
	this.Seen(inKeyword)
	this.DoPrint("handleForInLoopParts(" + dartStr(awaitToken) + ", " + dartStr(forToken) + ", " + dartStr(leftParenthesis) + ", " + dartStr(patternKeyword) + ", " + dartStr(inKeyword) + ")")
}

func (this *ParserTestListener) EndForIn(endToken *scanner.Token) {
	this.indent--
	this.Seen(endToken)
	this.DoPrint("endForIn(" + dartStr(endToken) + ")")
}

func (this *ParserTestListener) BeginForInExpression(token *scanner.Token) {
	this.Seen(token)
	this.DoPrint("beginForInExpression(" + dartStr(token) + ")")
	this.indent++
}

func (this *ParserTestListener) EndForInExpression(token *scanner.Token) {
	this.indent--
	this.Seen(token)
	this.DoPrint("endForInExpression(" + dartStr(token) + ")")
}

func (this *ParserTestListener) BeginForInBody(token *scanner.Token) {
	this.Seen(token)
	this.DoPrint("beginForInBody(" + dartStr(token) + ")")
	this.indent++
}

func (this *ParserTestListener) EndForInBody(endToken *scanner.Token) {
	this.indent--
	this.Seen(endToken)
	this.DoPrint("endForInBody(" + dartStr(endToken) + ")")
}

func (this *ParserTestListener) BeginNamedFunctionExpression(token *scanner.Token) {
	this.Seen(token)
	this.DoPrint("beginNamedFunctionExpression(" + dartStr(token) + ")")
	this.indent++
}

func (this *ParserTestListener) EndNamedFunctionExpression(endToken *scanner.Token) {
	this.indent--
	this.Seen(endToken)
	this.DoPrint("endNamedFunctionExpression(" + dartStr(endToken) + ")")
}

func (this *ParserTestListener) BeginLocalFunctionDeclaration(token *scanner.Token) {
	this.Seen(token)
	this.DoPrint("beginLocalFunctionDeclaration(" + dartStr(token) + ")")
	this.indent++
}

func (this *ParserTestListener) EndLocalFunctionDeclaration(endToken *scanner.Token) {
	this.indent--
	this.Seen(endToken)
	this.DoPrint("endLocalFunctionDeclaration(" + dartStr(endToken) + ")")
}

func (this *ParserTestListener) BeginBlockFunctionBody(token *scanner.Token) {
	this.Seen(token)
	this.DoPrint("beginBlockFunctionBody(" + dartStr(token) + ")")
	this.indent++
}

func (this *ParserTestListener) EndBlockFunctionBody(count int, beginToken *scanner.Token, endToken *scanner.Token) {
	this.indent--
	this.Seen(beginToken)
	this.Seen(endToken)
	this.DoPrint("endBlockFunctionBody(" + strconv.Itoa(count) + ", " + dartStr(beginToken) + ", " + dartStr(endToken) + ")")
}

func (this *ParserTestListener) HandleNoFunctionBody(token *scanner.Token) {
	this.Seen(token)
	this.DoPrint("handleNoFunctionBody(" + dartStr(token) + ")")
}

func (this *ParserTestListener) HandleFunctionBodySkipped(beginToken *scanner.Token, endToken *scanner.Token, isExpressionBody bool) {
	this.Seen(beginToken)
	this.Seen(endToken)
	this.DoPrint("handleFunctionBodySkipped(" + dartStr(beginToken) + ", " + dartStr(endToken) + ", " + strconv.FormatBool(isExpressionBody) + ")")
}

func (this *ParserTestListener) BeginFunctionName(token *scanner.Token) {
	this.Seen(token)
	this.DoPrint("beginFunctionName(" + dartStr(token) + ")")
	this.indent++
}

func (this *ParserTestListener) EndFunctionName(beginToken *scanner.Token, token *scanner.Token, isFunctionExpression bool) {
	this.indent--
	this.Seen(beginToken)
	this.Seen(token)
	this.DoPrint("endFunctionName(" + dartStr(beginToken) + ", " + dartStr(token) + ", " + strconv.FormatBool(isFunctionExpression) + ")")
}

func (this *ParserTestListener) BeginTypedef(token *scanner.Token) {
	this.Seen(token)
	this.DoPrint("beginTypedef(" + dartStr(token) + ")")
	this.indent++
}

func (this *ParserTestListener) EndTypedef(augmentToken *scanner.Token, typedefKeyword *scanner.Token, equals *scanner.Token, endToken *scanner.Token) {
	this.indent--
	this.Seen(augmentToken)
	this.Seen(typedefKeyword)
	this.Seen(equals)
	this.Seen(endToken)
	this.DoPrint("endTypedef(" + dartStr(augmentToken) + ", " + dartStr(typedefKeyword) + ", " + dartStr(equals) + ", " + dartStr(endToken) + ")")
}

func (this *ParserTestListener) HandleClassWithClause(withKeyword *scanner.Token) {
	this.Seen(withKeyword)
	this.DoPrint("handleClassWithClause(" + dartStr(withKeyword) + ")")
}

func (this *ParserTestListener) HandleClassNoWithClause() {
	this.DoPrint("handleClassNoWithClause()")
}

func (this *ParserTestListener) HandleEnumWithClause(withKeyword *scanner.Token) {
	this.Seen(withKeyword)
	this.DoPrint("handleEnumWithClause(" + dartStr(withKeyword) + ")")
}

func (this *ParserTestListener) HandleEnumNoWithClause() {
	this.DoPrint("handleEnumNoWithClause()")
}

func (this *ParserTestListener) HandleMixinWithClause(withKeyword *scanner.Token) {
	this.Seen(withKeyword)
	this.DoPrint("handleMixinWithClause(" + dartStr(withKeyword) + ")")
}

func (this *ParserTestListener) BeginNamedMixinApplication(beginToken *scanner.Token, abstractToken *scanner.Token, sealedToken *scanner.Token, baseToken *scanner.Token, interfaceToken *scanner.Token, finalToken *scanner.Token, augmentToken *scanner.Token, mixinToken *scanner.Token, name *scanner.Token) {
	this.Seen(beginToken)
	this.Seen(abstractToken)
	this.Seen(sealedToken)
	this.Seen(baseToken)
	this.Seen(interfaceToken)
	this.Seen(finalToken)
	this.Seen(augmentToken)
	this.Seen(mixinToken)
	this.Seen(name)
	this.DoPrint("beginNamedMixinApplication(" + dartStr(beginToken) + ", " + dartStr(abstractToken) + ", " + dartStr(sealedToken) + ", " + dartStr(baseToken) + ", " + dartStr(interfaceToken) + ", " + dartStr(finalToken) + ", " + dartStr(augmentToken) + ", " + dartStr(mixinToken) + ", " + dartStr(name) + ")")
	this.indent++
}

func (this *ParserTestListener) HandleNamedMixinApplicationWithClause(withKeyword *scanner.Token) {
	this.Seen(withKeyword)
	this.DoPrint("handleNamedMixinApplicationWithClause(" + dartStr(withKeyword) + ")")
}

func (this *ParserTestListener) EndNamedMixinApplication(begin *scanner.Token, classKeyword *scanner.Token, equals *scanner.Token, implementsKeyword *scanner.Token, endToken *scanner.Token) {
	this.indent--
	this.Seen(begin)
	this.Seen(classKeyword)
	this.Seen(equals)
	this.Seen(implementsKeyword)
	this.Seen(endToken)
	this.DoPrint("endNamedMixinApplication(" + dartStr(begin) + ", " + dartStr(classKeyword) + ", " + dartStr(equals) + ", " + dartStr(implementsKeyword) + ", " + dartStr(endToken) + ")")
}

func (this *ParserTestListener) BeginHide(hideKeyword *scanner.Token) {
	this.Seen(hideKeyword)
	this.DoPrint("beginHide(" + dartStr(hideKeyword) + ")")
	this.indent++
}

func (this *ParserTestListener) EndHide(hideKeyword *scanner.Token) {
	this.indent--
	this.Seen(hideKeyword)
	this.DoPrint("endHide(" + dartStr(hideKeyword) + ")")
}

func (this *ParserTestListener) HandleIdentifierList(count int) {
	this.DoPrint("handleIdentifierList(" + strconv.Itoa(count) + ")")
}

func (this *ParserTestListener) BeginTypeList(token *scanner.Token) {
	this.Seen(token)
	this.DoPrint("beginTypeList(" + dartStr(token) + ")")
	this.indent++
}

func (this *ParserTestListener) EndTypeList(count int) {
	this.indent--
	this.DoPrint("endTypeList(" + strconv.Itoa(count) + ")")
}

func (this *ParserTestListener) BeginIfStatement(token *scanner.Token) {
	this.Seen(token)
	this.DoPrint("beginIfStatement(" + dartStr(token) + ")")
	this.indent++
}

func (this *ParserTestListener) EndIfStatement(ifToken *scanner.Token, elseToken *scanner.Token, endToken *scanner.Token) {
	this.indent--
	this.Seen(ifToken)
	this.Seen(elseToken)
	this.Seen(endToken)
	this.DoPrint("endIfStatement(" + dartStr(ifToken) + ", " + dartStr(elseToken) + ", " + dartStr(endToken) + ")")
}

func (this *ParserTestListener) BeginThenStatement(token *scanner.Token) {
	this.Seen(token)
	this.DoPrint("beginThenStatement(" + dartStr(token) + ")")
	this.indent++
}

func (this *ParserTestListener) EndThenStatement(beginToken *scanner.Token, endToken *scanner.Token) {
	this.indent--
	this.Seen(beginToken)
	this.Seen(endToken)
	this.DoPrint("endThenStatement(" + dartStr(beginToken) + ", " + dartStr(endToken) + ")")
}

func (this *ParserTestListener) BeginElseStatement(token *scanner.Token) {
	this.Seen(token)
	this.DoPrint("beginElseStatement(" + dartStr(token) + ")")
	this.indent++
}

func (this *ParserTestListener) EndElseStatement(beginToken *scanner.Token, endToken *scanner.Token) {
	this.indent--
	this.Seen(beginToken)
	this.Seen(endToken)
	this.DoPrint("endElseStatement(" + dartStr(beginToken) + ", " + dartStr(endToken) + ")")
}

func (this *ParserTestListener) BeginImport(importKeyword *scanner.Token) {
	this.Seen(importKeyword)
	this.DoPrint("beginImport(" + dartStr(importKeyword) + ")")
	this.indent++
}

func (this *ParserTestListener) HandleImportPrefix(deferredKeyword *scanner.Token, asKeyword *scanner.Token) {
	this.Seen(deferredKeyword)
	this.Seen(asKeyword)
	this.DoPrint("handleImportPrefix(" + dartStr(deferredKeyword) + ", " + dartStr(asKeyword) + ")")
}

func (this *ParserTestListener) EndImport(importKeyword *scanner.Token, semicolon *scanner.Token) {
	this.indent--
	this.Seen(importKeyword)
	this.Seen(semicolon)
	this.DoPrint("endImport(" + dartStr(importKeyword) + ", " + dartStr(semicolon) + ")")
}

func (this *ParserTestListener) HandleRecoverImport(semicolon *scanner.Token) {
	this.Seen(semicolon)
	this.DoPrint("handleRecoverImport(" + dartStr(semicolon) + ")")
}

func (this *ParserTestListener) BeginConditionalUris(token *scanner.Token) {
	this.Seen(token)
	this.DoPrint("beginConditionalUris(" + dartStr(token) + ")")
	this.indent++
}

func (this *ParserTestListener) EndConditionalUris(count int) {
	this.indent--
	this.DoPrint("endConditionalUris(" + strconv.Itoa(count) + ")")
}

func (this *ParserTestListener) BeginConditionalUri(ifKeyword *scanner.Token) {
	this.Seen(ifKeyword)
	this.DoPrint("beginConditionalUri(" + dartStr(ifKeyword) + ")")
	this.indent++
}

func (this *ParserTestListener) EndConditionalUri(ifKeyword *scanner.Token, leftParen *scanner.Token, equalSign *scanner.Token) {
	this.indent--
	this.Seen(ifKeyword)
	this.Seen(leftParen)
	this.Seen(equalSign)
	this.DoPrint("endConditionalUri(" + dartStr(ifKeyword) + ", " + dartStr(leftParen) + ", " + dartStr(equalSign) + ")")
}

func (this *ParserTestListener) HandleDottedName(count int, firstIdentifier *scanner.Token) {
	this.Seen(firstIdentifier)
	this.DoPrint("handleDottedName(" + strconv.Itoa(count) + ", " + dartStr(firstIdentifier) + ")")
}

func (this *ParserTestListener) BeginImplicitCreationExpression(token *scanner.Token) {
	this.Seen(token)
	this.DoPrint("beginImplicitCreationExpression(" + dartStr(token) + ")")
	this.indent++
}

func (this *ParserTestListener) EndImplicitCreationExpression(token *scanner.Token, openAngleBracket *scanner.Token) {
	this.indent--
	this.Seen(token)
	this.Seen(openAngleBracket)
	this.DoPrint("endImplicitCreationExpression(" + dartStr(token) + ", " + dartStr(openAngleBracket) + ")")
}

func (this *ParserTestListener) BeginInitializedIdentifier(token *scanner.Token) {
	this.Seen(token)
	this.DoPrint("beginInitializedIdentifier(" + dartStr(token) + ")")
	this.indent++
}

func (this *ParserTestListener) EndInitializedIdentifier(nameToken *scanner.Token) {
	this.indent--
	this.Seen(nameToken)
	this.DoPrint("endInitializedIdentifier(" + dartStr(nameToken) + ")")
}

func (this *ParserTestListener) BeginFieldInitializer(token *scanner.Token) {
	this.Seen(token)
	this.DoPrint("beginFieldInitializer(" + dartStr(token) + ")")
	this.indent++
}

func (this *ParserTestListener) EndFieldInitializer(assignment *scanner.Token, endToken *scanner.Token) {
	this.indent--
	this.Seen(assignment)
	this.Seen(endToken)
	this.DoPrint("endFieldInitializer(" + dartStr(assignment) + ", " + dartStr(endToken) + ")")
}

func (this *ParserTestListener) HandleNoFieldInitializer(token *scanner.Token) {
	this.Seen(token)
	this.DoPrint("handleNoFieldInitializer(" + dartStr(token) + ")")
}

func (this *ParserTestListener) BeginVariableInitializer(token *scanner.Token) {
	this.Seen(token)
	this.DoPrint("beginVariableInitializer(" + dartStr(token) + ")")
	this.indent++
}

func (this *ParserTestListener) EndVariableInitializer(assignmentOperator *scanner.Token) {
	this.indent--
	this.Seen(assignmentOperator)
	this.DoPrint("endVariableInitializer(" + dartStr(assignmentOperator) + ")")
}

func (this *ParserTestListener) HandleNoVariableInitializer(token *scanner.Token) {
	this.Seen(token)
	this.DoPrint("handleNoVariableInitializer(" + dartStr(token) + ")")
}

func (this *ParserTestListener) BeginInitializer(token *scanner.Token) {
	this.Seen(token)
	this.DoPrint("beginInitializer(" + dartStr(token) + ")")
	this.indent++
}

func (this *ParserTestListener) EndInitializer(endToken *scanner.Token) {
	this.indent--
	this.Seen(endToken)
	this.DoPrint("endInitializer(" + dartStr(endToken) + ")")
}

func (this *ParserTestListener) BeginInitializers(token *scanner.Token) {
	this.Seen(token)
	this.DoPrint("beginInitializers(" + dartStr(token) + ")")
	this.indent++
}

func (this *ParserTestListener) EndInitializers(count int, beginToken *scanner.Token, endToken *scanner.Token) {
	this.indent--
	this.Seen(beginToken)
	this.Seen(endToken)
	this.DoPrint("endInitializers(" + strconv.Itoa(count) + ", " + dartStr(beginToken) + ", " + dartStr(endToken) + ")")
}

func (this *ParserTestListener) HandleNoInitializers() {
	this.DoPrint("handleNoInitializers()")
}

func (this *ParserTestListener) HandleInvalidExpression(token *scanner.Token) {
	this.Seen(token)
	this.DoPrint("handleInvalidExpression(" + dartStr(token) + ")")
}

func (this *ParserTestListener) HandleInvalidFunctionBody(token *scanner.Token) {
	this.Seen(token)
	this.DoPrint("handleInvalidFunctionBody(" + dartStr(token) + ")")
}

func (this *ParserTestListener) HandleInvalidTypeReference(token *scanner.Token) {
	this.Seen(token)
	this.DoPrint("handleInvalidTypeReference(" + dartStr(token) + ")")
}

func (this *ParserTestListener) HandleLabel(token *scanner.Token) {
	this.Seen(token)
	this.DoPrint("handleLabel(" + dartStr(token) + ")")
}

func (this *ParserTestListener) BeginLabeledStatement(token *scanner.Token, labelCount int) {
	this.Seen(token)
	this.DoPrint("beginLabeledStatement(" + dartStr(token) + ", " + strconv.Itoa(labelCount) + ")")
	this.indent++
}

func (this *ParserTestListener) EndLabeledStatement(labelCount int) {
	this.indent--
	this.DoPrint("endLabeledStatement(" + strconv.Itoa(labelCount) + ")")
}

func (this *ParserTestListener) BeginLibraryAugmentation(augmentKeyword *scanner.Token, libraryKeyword *scanner.Token) {
	this.Seen(augmentKeyword)
	this.Seen(libraryKeyword)
	this.DoPrint("beginLibraryAugmentation(" + dartStr(augmentKeyword) + ", " + dartStr(libraryKeyword) + ")")
	this.indent++
}

func (this *ParserTestListener) EndLibraryAugmentation(augmentKeyword *scanner.Token, libraryKeyword *scanner.Token, semicolon *scanner.Token) {
	this.indent--
	this.Seen(augmentKeyword)
	this.Seen(libraryKeyword)
	this.Seen(semicolon)
	this.DoPrint("endLibraryAugmentation(" + dartStr(augmentKeyword) + ", " + dartStr(libraryKeyword) + ", " + dartStr(semicolon) + ")")
}

func (this *ParserTestListener) BeginLibraryName(token *scanner.Token) {
	this.Seen(token)
	this.DoPrint("beginLibraryName(" + dartStr(token) + ")")
	this.indent++
}

func (this *ParserTestListener) EndLibraryName(libraryKeyword *scanner.Token, semicolon *scanner.Token, hasName bool) {
	this.indent--
	this.Seen(libraryKeyword)
	this.Seen(semicolon)
	this.DoPrint("endLibraryName(" + dartStr(libraryKeyword) + ", " + dartStr(semicolon) + ", " + strconv.FormatBool(hasName) + ")")
}

func (this *ParserTestListener) HandleLiteralMapEntry(colon *scanner.Token, endToken *scanner.Token, nullAwareKeyToken *scanner.Token, nullAwareValueToken *scanner.Token) {
	this.Seen(colon)
	this.Seen(endToken)
	this.Seen(nullAwareKeyToken)
	this.Seen(nullAwareValueToken)
	this.DoPrint("handleLiteralMapEntry(" + dartStr(colon) + ", " + dartStr(endToken) + ", " + dartStr(nullAwareKeyToken) + ", " + dartStr(nullAwareValueToken) + ")")
}

func (this *ParserTestListener) HandleMapPatternEntry(colon *scanner.Token, endToken *scanner.Token) {
	this.Seen(colon)
	this.Seen(endToken)
	this.DoPrint("handleMapPatternEntry(" + dartStr(colon) + ", " + dartStr(endToken) + ")")
}

func (this *ParserTestListener) BeginLiteralString(token *scanner.Token) {
	this.Seen(token)
	this.DoPrint("beginLiteralString(" + dartStr(token) + ")")
	this.indent++
}

func (this *ParserTestListener) HandleInterpolationExpression(leftBracket *scanner.Token, rightBracket *scanner.Token) {
	this.Seen(leftBracket)
	this.Seen(rightBracket)
	this.DoPrint("handleInterpolationExpression(" + dartStr(leftBracket) + ", " + dartStr(rightBracket) + ")")
}

func (this *ParserTestListener) EndLiteralString(interpolationCount int, endToken *scanner.Token) {
	this.indent--
	this.Seen(endToken)
	this.DoPrint("endLiteralString(" + strconv.Itoa(interpolationCount) + ", " + dartStr(endToken) + ")")
}

func (this *ParserTestListener) HandleAdjacentStringLiterals(startToken *scanner.Token, literalCount int) {
	this.Seen(startToken)
	this.DoPrint("handleAdjacentStringLiterals(" + dartStr(startToken) + ", " + strconv.Itoa(literalCount) + ")")
}

func (this *ParserTestListener) BeginMember() {
	this.DoPrint("beginMember()")
	this.indent++
}

func (this *ParserTestListener) HandleInvalidMember(endToken *scanner.Token) {
	this.Seen(endToken)
	this.DoPrint("handleInvalidMember(" + dartStr(endToken) + ")")
}

func (this *ParserTestListener) EndMember() {
	this.indent--
	this.DoPrint("endMember()")
}

func (this *ParserTestListener) BeginMethod(declarationKind DeclarationKind, augmentToken *scanner.Token, externalToken *scanner.Token, staticToken *scanner.Token, covariantToken *scanner.Token, varFinalOrConst *scanner.Token, getOrSet *scanner.Token, name *scanner.Token, enclosingDeclarationName *string) {
	this.Seen(augmentToken)
	this.Seen(externalToken)
	this.Seen(staticToken)
	this.Seen(covariantToken)
	this.Seen(varFinalOrConst)
	this.Seen(getOrSet)
	this.Seen(name)
	this.DoPrint("beginMethod(" + dartStr(declarationKind) + ", " + dartStr(augmentToken) + ", " + dartStr(externalToken) + ", " + dartStr(staticToken) + ", " + dartStr(covariantToken) + ", " + dartStr(varFinalOrConst) + ", " + dartStr(getOrSet) + ", " + dartStr(name) + ", " + dartStr(enclosingDeclarationName) + ")")
	this.indent++
}

func (this *ParserTestListener) EndMethod(kind DeclarationKind, getOrSet *scanner.Token, beginToken *scanner.Token, beginParam *scanner.Token, beginInitializers *scanner.Token, endToken *scanner.Token) {
	this.indent--
	this.Seen(getOrSet)
	this.Seen(beginToken)
	this.Seen(beginParam)
	this.Seen(beginInitializers)
	this.Seen(endToken)
	this.DoPrint("endMethod(" + dartStr(kind) + ", " + dartStr(getOrSet) + ", " + dartStr(beginToken) + ", " + dartStr(beginParam) + ", " + dartStr(beginInitializers) + ", " + dartStr(endToken) + ")")
}

func (this *ParserTestListener) BeginConstructor(declarationKind DeclarationKind, augmentToken *scanner.Token, externalToken *scanner.Token, staticToken *scanner.Token, covariantToken *scanner.Token, varFinalOrConst *scanner.Token, getOrSet *scanner.Token, newToken *scanner.Token, name *scanner.Token, enclosingDeclarationName *string) {
	this.Seen(augmentToken)
	this.Seen(externalToken)
	this.Seen(staticToken)
	this.Seen(covariantToken)
	this.Seen(varFinalOrConst)
	this.Seen(getOrSet)
	this.Seen(newToken)
	this.Seen(name)
	this.DoPrint("beginConstructor(" + dartStr(declarationKind) + ", " + dartStr(augmentToken) + ", " + dartStr(externalToken) + ", " + dartStr(staticToken) + ", " + dartStr(covariantToken) + ", " + dartStr(varFinalOrConst) + ", " + dartStr(getOrSet) + ", " + dartStr(newToken) + ", " + dartStr(name) + ", " + dartStr(enclosingDeclarationName) + ")")
	this.indent++
}

func (this *ParserTestListener) EndConstructor(kind DeclarationKind, beginToken *scanner.Token, newToken *scanner.Token, beginParam *scanner.Token, beginInitializers *scanner.Token, endToken *scanner.Token) {
	this.indent--
	this.Seen(beginToken)
	this.Seen(newToken)
	this.Seen(beginParam)
	this.Seen(beginInitializers)
	this.Seen(endToken)
	this.DoPrint("endConstructor(" + dartStr(kind) + ", " + dartStr(beginToken) + ", " + dartStr(newToken) + ", " + dartStr(beginParam) + ", " + dartStr(beginInitializers) + ", " + dartStr(endToken) + ")")
}

func (this *ParserTestListener) BeginMetadataStar(token *scanner.Token) {
	this.Seen(token)
	this.DoPrint("beginMetadataStar(" + dartStr(token) + ")")
	this.indent++
}

func (this *ParserTestListener) EndMetadataStar(count int) {
	this.indent--
	this.DoPrint("endMetadataStar(" + strconv.Itoa(count) + ")")
}

func (this *ParserTestListener) BeginMetadata(token *scanner.Token) {
	this.Seen(token)
	this.DoPrint("beginMetadata(" + dartStr(token) + ")")
	this.indent++
}

func (this *ParserTestListener) EndMetadata(beginToken *scanner.Token, periodBeforeName *scanner.Token, endToken *scanner.Token) {
	this.indent--
	this.Seen(beginToken)
	this.Seen(periodBeforeName)
	this.Seen(endToken)
	this.DoPrint("endMetadata(" + dartStr(beginToken) + ", " + dartStr(periodBeforeName) + ", " + dartStr(endToken) + ")")
}

func (this *ParserTestListener) BeginOptionalFormalParameters(token *scanner.Token) {
	this.Seen(token)
	this.DoPrint("beginOptionalFormalParameters(" + dartStr(token) + ")")
	this.indent++
}

func (this *ParserTestListener) EndOptionalFormalParameters(count int, beginToken *scanner.Token, endToken *scanner.Token, kind MemberKind) {
	this.indent--
	this.Seen(beginToken)
	this.Seen(endToken)
	this.DoPrint("endOptionalFormalParameters(" + strconv.Itoa(count) + ", " + dartStr(beginToken) + ", " + dartStr(endToken) + ", " + dartStr(kind) + ")")
}

func (this *ParserTestListener) BeginPart(token *scanner.Token) {
	this.Seen(token)
	this.DoPrint("beginPart(" + dartStr(token) + ")")
	this.indent++
}

func (this *ParserTestListener) EndPart(partKeyword *scanner.Token, semicolon *scanner.Token) {
	this.indent--
	this.Seen(partKeyword)
	this.Seen(semicolon)
	this.DoPrint("endPart(" + dartStr(partKeyword) + ", " + dartStr(semicolon) + ")")
}

func (this *ParserTestListener) BeginPartOf(token *scanner.Token) {
	this.Seen(token)
	this.DoPrint("beginPartOf(" + dartStr(token) + ")")
	this.indent++
}

func (this *ParserTestListener) EndPartOf(partKeyword *scanner.Token, ofKeyword *scanner.Token, semicolon *scanner.Token, hasName bool) {
	this.indent--
	this.Seen(partKeyword)
	this.Seen(ofKeyword)
	this.Seen(semicolon)
	this.DoPrint("endPartOf(" + dartStr(partKeyword) + ", " + dartStr(ofKeyword) + ", " + dartStr(semicolon) + ", " + strconv.FormatBool(hasName) + ")")
}

func (this *ParserTestListener) BeginRedirectingFactoryBody(token *scanner.Token) {
	this.Seen(token)
	this.DoPrint("beginRedirectingFactoryBody(" + dartStr(token) + ")")
	this.indent++
}

func (this *ParserTestListener) EndRedirectingFactoryBody(beginToken *scanner.Token, endToken *scanner.Token) {
	this.indent--
	this.Seen(beginToken)
	this.Seen(endToken)
	this.DoPrint("endRedirectingFactoryBody(" + dartStr(beginToken) + ", " + dartStr(endToken) + ")")
}

func (this *ParserTestListener) BeginReturnStatement(token *scanner.Token) {
	this.Seen(token)
	this.DoPrint("beginReturnStatement(" + dartStr(token) + ")")
	this.indent++
}

func (this *ParserTestListener) HandleNativeFunctionBody(nativeToken *scanner.Token, semicolon *scanner.Token) {
	this.Seen(nativeToken)
	this.Seen(semicolon)
	this.DoPrint("handleNativeFunctionBody(" + dartStr(nativeToken) + ", " + dartStr(semicolon) + ")")
}

func (this *ParserTestListener) HandleNativeFunctionBodyIgnored(nativeToken *scanner.Token, semicolon *scanner.Token) {
	this.Seen(nativeToken)
	this.Seen(semicolon)
	this.DoPrint("handleNativeFunctionBodyIgnored(" + dartStr(nativeToken) + ", " + dartStr(semicolon) + ")")
}

func (this *ParserTestListener) HandleNativeFunctionBodySkipped(nativeToken *scanner.Token, semicolon *scanner.Token) {
	this.Seen(nativeToken)
	this.Seen(semicolon)
	this.DoPrint("handleNativeFunctionBodySkipped(" + dartStr(nativeToken) + ", " + dartStr(semicolon) + ")")
}

func (this *ParserTestListener) HandleEmptyFunctionBody(semicolon *scanner.Token) {
	this.Seen(semicolon)
	this.DoPrint("handleEmptyFunctionBody(" + dartStr(semicolon) + ")")
}

func (this *ParserTestListener) HandleExpressionFunctionBody(arrowToken *scanner.Token, endToken *scanner.Token) {
	this.Seen(arrowToken)
	this.Seen(endToken)
	this.DoPrint("handleExpressionFunctionBody(" + dartStr(arrowToken) + ", " + dartStr(endToken) + ")")
}

func (this *ParserTestListener) EndReturnStatement(hasExpression bool, beginToken *scanner.Token, endToken *scanner.Token) {
	this.indent--
	this.Seen(beginToken)
	this.Seen(endToken)
	this.DoPrint("endReturnStatement(" + strconv.FormatBool(hasExpression) + ", " + dartStr(beginToken) + ", " + dartStr(endToken) + ")")
}

func (this *ParserTestListener) HandleSend(beginToken *scanner.Token, endToken *scanner.Token) {
	this.Seen(beginToken)
	this.Seen(endToken)
	this.DoPrint("handleSend(" + dartStr(beginToken) + ", " + dartStr(endToken) + ")")
}

func (this *ParserTestListener) BeginShow(showKeyword *scanner.Token) {
	this.Seen(showKeyword)
	this.DoPrint("beginShow(" + dartStr(showKeyword) + ")")
	this.indent++
}

func (this *ParserTestListener) EndShow(showKeyword *scanner.Token) {
	this.indent--
	this.Seen(showKeyword)
	this.DoPrint("endShow(" + dartStr(showKeyword) + ")")
}

func (this *ParserTestListener) BeginSwitchStatement(token *scanner.Token) {
	this.Seen(token)
	this.DoPrint("beginSwitchStatement(" + dartStr(token) + ")")
	this.indent++
}

func (this *ParserTestListener) EndSwitchStatement(switchKeyword *scanner.Token, endToken *scanner.Token) {
	this.indent--
	this.Seen(switchKeyword)
	this.Seen(endToken)
	this.DoPrint("endSwitchStatement(" + dartStr(switchKeyword) + ", " + dartStr(endToken) + ")")
}

func (this *ParserTestListener) BeginSwitchExpression(token *scanner.Token) {
	this.Seen(token)
	this.DoPrint("beginSwitchExpression(" + dartStr(token) + ")")
	this.indent++
}

func (this *ParserTestListener) EndSwitchExpression(switchKeyword *scanner.Token, endToken *scanner.Token) {
	this.indent--
	this.Seen(switchKeyword)
	this.Seen(endToken)
	this.DoPrint("endSwitchExpression(" + dartStr(switchKeyword) + ", " + dartStr(endToken) + ")")
}

func (this *ParserTestListener) BeginSwitchBlock(token *scanner.Token) {
	this.Seen(token)
	this.DoPrint("beginSwitchBlock(" + dartStr(token) + ")")
	this.indent++
}

func (this *ParserTestListener) EndSwitchBlock(caseCount int, beginToken *scanner.Token, endToken *scanner.Token) {
	this.indent--
	this.Seen(beginToken)
	this.Seen(endToken)
	this.DoPrint("endSwitchBlock(" + strconv.Itoa(caseCount) + ", " + dartStr(beginToken) + ", " + dartStr(endToken) + ")")
}

func (this *ParserTestListener) BeginSwitchExpressionBlock(token *scanner.Token) {
	this.Seen(token)
	this.DoPrint("beginSwitchExpressionBlock(" + dartStr(token) + ")")
	this.indent++
}

func (this *ParserTestListener) EndSwitchExpressionBlock(caseCount int, beginToken *scanner.Token, endToken *scanner.Token) {
	this.indent--
	this.Seen(beginToken)
	this.Seen(endToken)
	this.DoPrint("endSwitchExpressionBlock(" + strconv.Itoa(caseCount) + ", " + dartStr(beginToken) + ", " + dartStr(endToken) + ")")
}

func (this *ParserTestListener) BeginLiteralSymbol(token *scanner.Token) {
	this.Seen(token)
	this.DoPrint("beginLiteralSymbol(" + dartStr(token) + ")")
	this.indent++
}

func (this *ParserTestListener) EndLiteralSymbol(hashToken *scanner.Token, identifierCount int) {
	this.indent--
	this.Seen(hashToken)
	this.DoPrint("endLiteralSymbol(" + dartStr(hashToken) + ", " + strconv.Itoa(identifierCount) + ")")
}

func (this *ParserTestListener) HandleThrowExpression(throwToken *scanner.Token, endToken *scanner.Token) {
	this.Seen(throwToken)
	this.Seen(endToken)
	this.DoPrint("handleThrowExpression(" + dartStr(throwToken) + ", " + dartStr(endToken) + ")")
}

func (this *ParserTestListener) BeginRethrowStatement(token *scanner.Token) {
	this.Seen(token)
	this.DoPrint("beginRethrowStatement(" + dartStr(token) + ")")
	this.indent++
}

func (this *ParserTestListener) EndRethrowStatement(rethrowToken *scanner.Token, endToken *scanner.Token) {
	this.indent--
	this.Seen(rethrowToken)
	this.Seen(endToken)
	this.DoPrint("endRethrowStatement(" + dartStr(rethrowToken) + ", " + dartStr(endToken) + ")")
}

func (this *ParserTestListener) EndTopLevelDeclaration(endToken *scanner.Token) {
	this.indent--
	this.Seen(endToken)
	this.DoPrint("endTopLevelDeclaration(" + dartStr(endToken) + ")")
}

func (this *ParserTestListener) HandleInvalidTopLevelDeclaration(endToken *scanner.Token) {
	this.Seen(endToken)
	this.DoPrint("handleInvalidTopLevelDeclaration(" + dartStr(endToken) + ")")
}

func (this *ParserTestListener) BeginTopLevelMember(token *scanner.Token) {
	this.Seen(token)
	this.DoPrint("beginTopLevelMember(" + dartStr(token) + ")")
	this.indent++
}

func (this *ParserTestListener) BeginFields(declarationKind DeclarationKind, augmentToken *scanner.Token, abstractToken *scanner.Token, externalToken *scanner.Token, staticToken *scanner.Token, covariantToken *scanner.Token, lateToken *scanner.Token, varFinalOrConst *scanner.Token, lastConsumed *scanner.Token) {
	this.Seen(augmentToken)
	this.Seen(abstractToken)
	this.Seen(externalToken)
	this.Seen(staticToken)
	this.Seen(covariantToken)
	this.Seen(lateToken)
	this.Seen(varFinalOrConst)
	this.Seen(lastConsumed)
	this.DoPrint("beginFields(" + dartStr(declarationKind) + ", " + dartStr(augmentToken) + ", " + dartStr(abstractToken) + ", " + dartStr(externalToken) + ", " + dartStr(staticToken) + ", " + dartStr(covariantToken) + ", " + dartStr(lateToken) + ", " + dartStr(varFinalOrConst) + ", " + dartStr(lastConsumed) + ")")
	this.indent++
}

func (this *ParserTestListener) EndTopLevelFields(augmentToken *scanner.Token, abstractToken *scanner.Token, externalToken *scanner.Token, staticToken *scanner.Token, covariantToken *scanner.Token, lateToken *scanner.Token, varFinalOrConst *scanner.Token, count int, beginToken *scanner.Token, endToken *scanner.Token) {
	this.indent--
	this.Seen(augmentToken)
	this.Seen(abstractToken)
	this.Seen(externalToken)
	this.Seen(staticToken)
	this.Seen(covariantToken)
	this.Seen(lateToken)
	this.Seen(varFinalOrConst)
	this.Seen(beginToken)
	this.Seen(endToken)
	this.DoPrint("endTopLevelFields(" + dartStr(augmentToken) + ", " + dartStr(abstractToken) + ", " + dartStr(externalToken) + ", " + dartStr(staticToken) + ", " + dartStr(covariantToken) + ", " + dartStr(lateToken) + ", " + dartStr(varFinalOrConst) + ", " + strconv.Itoa(count) + ", " + dartStr(beginToken) + ", " + dartStr(endToken) + ")")
}

func (this *ParserTestListener) BeginTopLevelMethod(lastConsumed *scanner.Token, augmentToken *scanner.Token, externalToken *scanner.Token) {
	this.Seen(lastConsumed)
	this.Seen(augmentToken)
	this.Seen(externalToken)
	this.DoPrint("beginTopLevelMethod(" + dartStr(lastConsumed) + ", " + dartStr(augmentToken) + ", " + dartStr(externalToken) + ")")
	this.indent++
}

func (this *ParserTestListener) EndTopLevelMethod(beginToken *scanner.Token, getOrSet *scanner.Token, endToken *scanner.Token) {
	this.indent--
	this.Seen(beginToken)
	this.Seen(getOrSet)
	this.Seen(endToken)
	this.DoPrint("endTopLevelMethod(" + dartStr(beginToken) + ", " + dartStr(getOrSet) + ", " + dartStr(endToken) + ")")
}

func (this *ParserTestListener) BeginTryStatement(token *scanner.Token) {
	this.Seen(token)
	this.DoPrint("beginTryStatement(" + dartStr(token) + ")")
	this.indent++
}

func (this *ParserTestListener) BeginCatchClause(token *scanner.Token) {
	this.Seen(token)
	this.DoPrint("beginCatchClause(" + dartStr(token) + ")")
	this.indent++
}

func (this *ParserTestListener) EndCatchClause(token *scanner.Token) {
	this.indent--
	this.Seen(token)
	this.DoPrint("endCatchClause(" + dartStr(token) + ")")
}

func (this *ParserTestListener) HandleCatchBlock(onKeyword *scanner.Token, catchKeyword *scanner.Token, comma *scanner.Token) {
	this.Seen(onKeyword)
	this.Seen(catchKeyword)
	this.Seen(comma)
	this.DoPrint("handleCatchBlock(" + dartStr(onKeyword) + ", " + dartStr(catchKeyword) + ", " + dartStr(comma) + ")")
}

func (this *ParserTestListener) HandleFinallyBlock(finallyKeyword *scanner.Token) {
	this.Seen(finallyKeyword)
	this.DoPrint("handleFinallyBlock(" + dartStr(finallyKeyword) + ")")
}

func (this *ParserTestListener) EndTryStatement(catchCount int, tryKeyword *scanner.Token, finallyKeyword *scanner.Token, endToken *scanner.Token) {
	this.indent--
	this.Seen(tryKeyword)
	this.Seen(finallyKeyword)
	this.Seen(endToken)
	this.DoPrint("endTryStatement(" + strconv.Itoa(catchCount) + ", " + dartStr(tryKeyword) + ", " + dartStr(finallyKeyword) + ", " + dartStr(endToken) + ")")
}

func (this *ParserTestListener) HandleType(beginToken *scanner.Token, questionMark *scanner.Token) {
	this.Seen(beginToken)
	this.Seen(questionMark)
	this.DoPrint("handleType(" + dartStr(beginToken) + ", " + dartStr(questionMark) + ")")
}

func (this *ParserTestListener) HandleNonNullAssertExpression(bang *scanner.Token) {
	this.Seen(bang)
	this.DoPrint("handleNonNullAssertExpression(" + dartStr(bang) + ")")
}

func (this *ParserTestListener) HandleNullAssertPattern(bang *scanner.Token) {
	this.Seen(bang)
	this.DoPrint("handleNullAssertPattern(" + dartStr(bang) + ")")
}

func (this *ParserTestListener) HandleNullCheckPattern(question *scanner.Token) {
	this.Seen(question)
	this.DoPrint("handleNullCheckPattern(" + dartStr(question) + ")")
}

func (this *ParserTestListener) HandleAssignedVariablePattern(variable *scanner.Token) {
	this.Seen(variable)
	this.DoPrint("handleAssignedVariablePattern(" + dartStr(variable) + ")")
}

func (this *ParserTestListener) HandleDeclaredVariablePattern(keyword *scanner.Token, variable *scanner.Token, inAssignmentPattern bool) {
	this.Seen(keyword)
	this.Seen(variable)
	this.DoPrint("handleDeclaredVariablePattern(" + dartStr(keyword) + ", " + dartStr(variable) + ", " + strconv.FormatBool(inAssignmentPattern) + ")")
}

func (this *ParserTestListener) HandleWildcardPattern(keyword *scanner.Token, wildcard *scanner.Token) {
	this.Seen(keyword)
	this.Seen(wildcard)
	this.DoPrint("handleWildcardPattern(" + dartStr(keyword) + ", " + dartStr(wildcard) + ")")
}

func (this *ParserTestListener) HandleNoName(token *scanner.Token) {
	this.Seen(token)
	this.DoPrint("handleNoName(" + dartStr(token) + ")")
}

func (this *ParserTestListener) BeginRecordType(leftBracket *scanner.Token) {
	this.Seen(leftBracket)
	this.DoPrint("beginRecordType(" + dartStr(leftBracket) + ")")
	this.indent++
}

func (this *ParserTestListener) EndRecordType(leftBracket *scanner.Token, questionMark *scanner.Token, count int, hasNamedFields bool) {
	this.indent--
	this.Seen(leftBracket)
	this.Seen(questionMark)
	this.DoPrint("endRecordType(" + dartStr(leftBracket) + ", " + dartStr(questionMark) + ", " + strconv.Itoa(count) + ", " + strconv.FormatBool(hasNamedFields) + ")")
}

func (this *ParserTestListener) BeginRecordTypeEntry() {
	this.DoPrint("beginRecordTypeEntry()")
	this.indent++
}

func (this *ParserTestListener) EndRecordTypeEntry() {
	this.indent--
	this.DoPrint("endRecordTypeEntry()")
}

func (this *ParserTestListener) BeginRecordTypeNamedFields(leftBracket *scanner.Token) {
	this.Seen(leftBracket)
	this.DoPrint("beginRecordTypeNamedFields(" + dartStr(leftBracket) + ")")
	this.indent++
}

func (this *ParserTestListener) EndRecordTypeNamedFields(count int, leftBracket *scanner.Token) {
	this.indent--
	this.Seen(leftBracket)
	this.DoPrint("endRecordTypeNamedFields(" + strconv.Itoa(count) + ", " + dartStr(leftBracket) + ")")
}

func (this *ParserTestListener) BeginFunctionType(beginToken *scanner.Token) {
	this.Seen(beginToken)
	this.DoPrint("beginFunctionType(" + dartStr(beginToken) + ")")
	this.indent++
}

func (this *ParserTestListener) EndFunctionType(functionToken *scanner.Token, questionMark *scanner.Token) {
	this.indent--
	this.Seen(functionToken)
	this.Seen(questionMark)
	this.DoPrint("endFunctionType(" + dartStr(functionToken) + ", " + dartStr(questionMark) + ")")
}

func (this *ParserTestListener) BeginTypeArguments(token *scanner.Token) {
	this.Seen(token)
	this.DoPrint("beginTypeArguments(" + dartStr(token) + ")")
	this.indent++
}

func (this *ParserTestListener) EndTypeArguments(count int, beginToken *scanner.Token, endToken *scanner.Token) {
	this.indent--
	this.Seen(beginToken)
	this.Seen(endToken)
	this.DoPrint("endTypeArguments(" + strconv.Itoa(count) + ", " + dartStr(beginToken) + ", " + dartStr(endToken) + ")")
}

func (this *ParserTestListener) HandleInvalidTypeArguments(token *scanner.Token) {
	this.Seen(token)
	this.DoPrint("handleInvalidTypeArguments(" + dartStr(token) + ")")
}

func (this *ParserTestListener) HandleNoTypeArguments(token *scanner.Token) {
	this.Seen(token)
	this.DoPrint("handleNoTypeArguments(" + dartStr(token) + ")")
}

func (this *ParserTestListener) BeginTypeVariable(token *scanner.Token) {
	this.Seen(token)
	this.DoPrint("beginTypeVariable(" + dartStr(token) + ")")
	this.indent++
}

func (this *ParserTestListener) HandleTypeVariablesDefined(token *scanner.Token, count int) {
	this.Seen(token)
	this.DoPrint("handleTypeVariablesDefined(" + dartStr(token) + ", " + strconv.Itoa(count) + ")")
}

func (this *ParserTestListener) EndTypeVariable(token *scanner.Token, index int, extendsOrSuper *scanner.Token, variance *scanner.Token) {
	this.indent--
	this.Seen(token)
	this.Seen(extendsOrSuper)
	this.Seen(variance)
	this.DoPrint("endTypeVariable(" + dartStr(token) + ", " + strconv.Itoa(index) + ", " + dartStr(extendsOrSuper) + ", " + dartStr(variance) + ")")
}

func (this *ParserTestListener) BeginTypeVariables(token *scanner.Token) {
	this.Seen(token)
	this.DoPrint("beginTypeVariables(" + dartStr(token) + ")")
	this.indent++
}

func (this *ParserTestListener) EndTypeVariables(beginToken *scanner.Token, endToken *scanner.Token) {
	this.indent--
	this.Seen(beginToken)
	this.Seen(endToken)
	this.DoPrint("endTypeVariables(" + dartStr(beginToken) + ", " + dartStr(endToken) + ")")
}

func (this *ParserTestListener) ReportVarianceModifierNotEnabled(variance *scanner.Token) {
	this.Seen(variance)
	this.DoPrint("reportVarianceModifierNotEnabled(" + dartStr(variance) + ")")
}

func (this *ParserTestListener) BeginFunctionExpression(token *scanner.Token) {
	this.Seen(token)
	this.DoPrint("beginFunctionExpression(" + dartStr(token) + ")")
	this.indent++
}

func (this *ParserTestListener) EndFunctionExpression(beginToken *scanner.Token, endToken *scanner.Token) {
	this.indent--
	this.Seen(beginToken)
	this.Seen(endToken)
	this.DoPrint("endFunctionExpression(" + dartStr(beginToken) + ", " + dartStr(endToken) + ")")
}

func (this *ParserTestListener) BeginVariablesDeclaration(token *scanner.Token, lateToken *scanner.Token, varFinalOrConst *scanner.Token) {
	this.Seen(token)
	this.Seen(lateToken)
	this.Seen(varFinalOrConst)
	this.DoPrint("beginVariablesDeclaration(" + dartStr(token) + ", " + dartStr(lateToken) + ", " + dartStr(varFinalOrConst) + ")")
	this.indent++
}

func (this *ParserTestListener) EndVariablesDeclaration(count int, endToken *scanner.Token) {
	this.indent--
	this.Seen(endToken)
	this.DoPrint("endVariablesDeclaration(" + strconv.Itoa(count) + ", " + dartStr(endToken) + ")")
}

func (this *ParserTestListener) BeginWhileStatement(token *scanner.Token) {
	this.Seen(token)
	this.DoPrint("beginWhileStatement(" + dartStr(token) + ")")
	this.indent++
}

func (this *ParserTestListener) EndWhileStatement(whileKeyword *scanner.Token, endToken *scanner.Token) {
	this.indent--
	this.Seen(whileKeyword)
	this.Seen(endToken)
	this.DoPrint("endWhileStatement(" + dartStr(whileKeyword) + ", " + dartStr(endToken) + ")")
}

func (this *ParserTestListener) BeginAsOperatorType(operator *scanner.Token) {
	this.Seen(operator)
	this.DoPrint("beginAsOperatorType(" + dartStr(operator) + ")")
	this.indent++
}

func (this *ParserTestListener) EndAsOperatorType(operator *scanner.Token) {
	this.indent--
	this.Seen(operator)
	this.DoPrint("endAsOperatorType(" + dartStr(operator) + ")")
}

func (this *ParserTestListener) HandleAsOperator(operator *scanner.Token) {
	this.Seen(operator)
	this.DoPrint("handleAsOperator(" + dartStr(operator) + ")")
}

func (this *ParserTestListener) HandleCastPattern(operator *scanner.Token) {
	this.Seen(operator)
	this.DoPrint("handleCastPattern(" + dartStr(operator) + ")")
}

func (this *ParserTestListener) HandleAssignmentExpression(token *scanner.Token, endToken *scanner.Token) {
	this.Seen(token)
	this.Seen(endToken)
	this.DoPrint("handleAssignmentExpression(" + dartStr(token) + ", " + dartStr(endToken) + ")")
}

func (this *ParserTestListener) BeginAnonymousMethodInvocation(token *scanner.Token) {
	this.Seen(token)
	this.DoPrint("beginAnonymousMethodInvocation(" + dartStr(token) + ")")
	this.indent++
}

func (this *ParserTestListener) EndAnonymousMethodInvocation(beginToken *scanner.Token, functionDefinition *scanner.Token, endToken *scanner.Token, isExpression bool) {
	this.indent--
	this.Seen(beginToken)
	this.Seen(functionDefinition)
	this.Seen(endToken)
	this.DoPrint("endAnonymousMethodInvocation(" + dartStr(beginToken) + ", " + dartStr(functionDefinition) + ", " + dartStr(endToken) + ", " + strconv.FormatBool(isExpression) + ")")
}

func (this *ParserTestListener) HandleImplicitFormalParameters(token *scanner.Token) {
	this.Seen(token)
	this.DoPrint("handleImplicitFormalParameters(" + dartStr(token) + ")")
}

func (this *ParserTestListener) BeginBinaryExpression(token *scanner.Token) {
	this.Seen(token)
	this.DoPrint("beginBinaryExpression(" + dartStr(token) + ")")
	this.indent++
}

func (this *ParserTestListener) EndBinaryExpression(token *scanner.Token, endToken *scanner.Token) {
	this.indent--
	this.Seen(token)
	this.Seen(endToken)
	this.DoPrint("endBinaryExpression(" + dartStr(token) + ", " + dartStr(endToken) + ")")
}

func (this *ParserTestListener) BeginBinaryPattern(token *scanner.Token) {
	this.Seen(token)
	this.DoPrint("beginBinaryPattern(" + dartStr(token) + ")")
	this.indent++
}

func (this *ParserTestListener) EndBinaryPattern(operatorToken *scanner.Token) {
	this.indent--
	this.Seen(operatorToken)
	this.DoPrint("endBinaryPattern(" + dartStr(operatorToken) + ")")
}

func (this *ParserTestListener) HandleDotAccess(token *scanner.Token, endToken *scanner.Token, isNullAware bool) {
	this.Seen(token)
	this.Seen(endToken)
	this.DoPrint("handleDotAccess(" + dartStr(token) + ", " + dartStr(endToken) + ", " + strconv.FormatBool(isNullAware) + ")")
}

func (this *ParserTestListener) HandleCascadeAccess(token *scanner.Token, endToken *scanner.Token, isNullAware bool) {
	this.Seen(token)
	this.Seen(endToken)
	this.DoPrint("handleCascadeAccess(" + dartStr(token) + ", " + dartStr(endToken) + ", " + strconv.FormatBool(isNullAware) + ")")
}

func (this *ParserTestListener) BeginConditionalExpression(question *scanner.Token) {
	this.Seen(question)
	this.DoPrint("beginConditionalExpression(" + dartStr(question) + ")")
	this.indent++
}

func (this *ParserTestListener) HandleConditionalExpressionColon() {
	this.DoPrint("handleConditionalExpressionColon()")
}

func (this *ParserTestListener) EndConditionalExpression(question *scanner.Token, colon *scanner.Token, endToken *scanner.Token) {
	this.indent--
	this.Seen(question)
	this.Seen(colon)
	this.Seen(endToken)
	this.DoPrint("endConditionalExpression(" + dartStr(question) + ", " + dartStr(colon) + ", " + dartStr(endToken) + ")")
}

func (this *ParserTestListener) BeginConstExpression(constKeyword *scanner.Token) {
	this.Seen(constKeyword)
	this.DoPrint("beginConstExpression(" + dartStr(constKeyword) + ")")
	this.indent++
}

func (this *ParserTestListener) EndConstExpression(token *scanner.Token) {
	this.indent--
	this.Seen(token)
	this.DoPrint("endConstExpression(" + dartStr(token) + ")")
}

func (this *ParserTestListener) HandleConstFactory(constKeyword *scanner.Token) {
	this.Seen(constKeyword)
	this.DoPrint("handleConstFactory(" + dartStr(constKeyword) + ")")
}

func (this *ParserTestListener) BeginForControlFlow(awaitToken *scanner.Token, forToken *scanner.Token) {
	this.Seen(awaitToken)
	this.Seen(forToken)
	this.DoPrint("beginForControlFlow(" + dartStr(awaitToken) + ", " + dartStr(forToken) + ")")
	this.indent++
}

func (this *ParserTestListener) EndForControlFlow(token *scanner.Token) {
	this.indent--
	this.Seen(token)
	this.DoPrint("endForControlFlow(" + dartStr(token) + ")")
}

func (this *ParserTestListener) EndForInControlFlow(token *scanner.Token) {
	this.indent--
	this.Seen(token)
	this.DoPrint("endForInControlFlow(" + dartStr(token) + ")")
}

func (this *ParserTestListener) BeginIfControlFlow(ifToken *scanner.Token) {
	this.Seen(ifToken)
	this.DoPrint("beginIfControlFlow(" + dartStr(ifToken) + ")")
	this.indent++
}

func (this *ParserTestListener) HandleThenControlFlow(token *scanner.Token) {
	this.Seen(token)
	this.DoPrint("handleThenControlFlow(" + dartStr(token) + ")")
}

func (this *ParserTestListener) HandleElseControlFlow(elseToken *scanner.Token) {
	this.Seen(elseToken)
	this.DoPrint("handleElseControlFlow(" + dartStr(elseToken) + ")")
}

func (this *ParserTestListener) EndIfControlFlow(token *scanner.Token) {
	this.indent--
	this.Seen(token)
	this.DoPrint("endIfControlFlow(" + dartStr(token) + ")")
}

func (this *ParserTestListener) EndIfElseControlFlow(token *scanner.Token) {
	this.indent--
	this.Seen(token)
	this.DoPrint("endIfElseControlFlow(" + dartStr(token) + ")")
}

func (this *ParserTestListener) HandleSpreadExpression(spreadToken *scanner.Token) {
	this.Seen(spreadToken)
	this.DoPrint("handleSpreadExpression(" + dartStr(spreadToken) + ")")
}

func (this *ParserTestListener) HandleNullAwareElement(nullAwareToken *scanner.Token) {
	this.Seen(nullAwareToken)
	this.DoPrint("handleNullAwareElement(" + dartStr(nullAwareToken) + ")")
}

func (this *ParserTestListener) HandleRestPattern(dots *scanner.Token, hasSubPattern bool) {
	this.Seen(dots)
	this.DoPrint("handleRestPattern(" + dartStr(dots) + ", " + strconv.FormatBool(hasSubPattern) + ")")
}

func (this *ParserTestListener) BeginFunctionTypedFormalParameter(token *scanner.Token) {
	this.Seen(token)
	this.DoPrint("beginFunctionTypedFormalParameter(" + dartStr(token) + ")")
	this.indent++
}

func (this *ParserTestListener) EndFunctionTypedFormalParameter(nameToken *scanner.Token, question *scanner.Token) {
	this.indent--
	this.Seen(nameToken)
	this.Seen(question)
	this.DoPrint("endFunctionTypedFormalParameter(" + dartStr(nameToken) + ", " + dartStr(question) + ")")
}

func (this *ParserTestListener) HandleIdentifier(token *scanner.Token, context IdentifierContext) {
	this.Seen(token)
	this.DoPrint("handleIdentifier(" + dartStr(token) + ", " + dartStr(context) + ")")
}

func (this *ParserTestListener) HandleIndexedExpression(question *scanner.Token, openSquareBracket *scanner.Token, closeSquareBracket *scanner.Token) {
	this.Seen(question)
	this.Seen(openSquareBracket)
	this.Seen(closeSquareBracket)
	this.DoPrint("handleIndexedExpression(" + dartStr(question) + ", " + dartStr(openSquareBracket) + ", " + dartStr(closeSquareBracket) + ")")
}

func (this *ParserTestListener) BeginIsOperatorType(operator *scanner.Token) {
	this.Seen(operator)
	this.DoPrint("beginIsOperatorType(" + dartStr(operator) + ")")
	this.indent++
}

func (this *ParserTestListener) EndIsOperatorType(operator *scanner.Token) {
	this.indent--
	this.Seen(operator)
	this.DoPrint("endIsOperatorType(" + dartStr(operator) + ")")
}

func (this *ParserTestListener) HandleIsOperator(isOperator *scanner.Token, not *scanner.Token) {
	this.Seen(isOperator)
	this.Seen(not)
	this.DoPrint("handleIsOperator(" + dartStr(isOperator) + ", " + dartStr(not) + ")")
}

func (this *ParserTestListener) HandleLiteralBool(token *scanner.Token) {
	this.Seen(token)
	this.DoPrint("handleLiteralBool(" + dartStr(token) + ")")
}

func (this *ParserTestListener) HandleBreakStatement(hasTarget bool, breakKeyword *scanner.Token, endToken *scanner.Token) {
	this.Seen(breakKeyword)
	this.Seen(endToken)
	this.DoPrint("handleBreakStatement(" + strconv.FormatBool(hasTarget) + ", " + dartStr(breakKeyword) + ", " + dartStr(endToken) + ")")
}

func (this *ParserTestListener) HandleContinueStatement(hasTarget bool, continueKeyword *scanner.Token, endToken *scanner.Token) {
	this.Seen(continueKeyword)
	this.Seen(endToken)
	this.DoPrint("handleContinueStatement(" + strconv.FormatBool(hasTarget) + ", " + dartStr(continueKeyword) + ", " + dartStr(endToken) + ")")
}

func (this *ParserTestListener) HandleEmptyStatement(token *scanner.Token) {
	this.Seen(token)
	this.DoPrint("handleEmptyStatement(" + dartStr(token) + ")")
}

func (this *ParserTestListener) BeginAssert(assertKeyword *scanner.Token, kind Assert) {
	this.Seen(assertKeyword)
	this.DoPrint("beginAssert(" + dartStr(assertKeyword) + ", " + dartStr(kind) + ")")
	this.indent++
}

func (this *ParserTestListener) EndAssert(assertKeyword *scanner.Token, kind Assert, leftParenthesis *scanner.Token, commaToken *scanner.Token, endToken *scanner.Token) {
	this.indent--
	this.Seen(assertKeyword)
	this.Seen(leftParenthesis)
	this.Seen(commaToken)
	this.Seen(endToken)
	this.DoPrint("endAssert(" + dartStr(assertKeyword) + ", " + dartStr(kind) + ", " + dartStr(leftParenthesis) + ", " + dartStr(commaToken) + ", " + dartStr(endToken) + ")")
}

func (this *ParserTestListener) HandleLiteralDouble(token *scanner.Token) {
	this.Seen(token)
	this.DoPrint("handleLiteralDouble(" + dartStr(token) + ")")
}

func (this *ParserTestListener) HandleLiteralDoubleWithSeparators(token *scanner.Token) {
	this.Seen(token)
	this.DoPrint("handleLiteralDoubleWithSeparators(" + dartStr(token) + ")")
}

func (this *ParserTestListener) HandleLiteralInt(token *scanner.Token) {
	this.Seen(token)
	this.DoPrint("handleLiteralInt(" + dartStr(token) + ")")
}

func (this *ParserTestListener) HandleLiteralIntWithSeparators(token *scanner.Token) {
	this.Seen(token)
	this.DoPrint("handleLiteralIntWithSeparators(" + dartStr(token) + ")")
}

func (this *ParserTestListener) HandleLiteralList(count int, leftBracket *scanner.Token, constKeyword *scanner.Token, rightBracket *scanner.Token) {
	this.Seen(leftBracket)
	this.Seen(constKeyword)
	this.Seen(rightBracket)
	this.DoPrint("handleLiteralList(" + strconv.Itoa(count) + ", " + dartStr(leftBracket) + ", " + dartStr(constKeyword) + ", " + dartStr(rightBracket) + ")")
}

func (this *ParserTestListener) HandleListPattern(count int, leftBracket *scanner.Token, rightBracket *scanner.Token) {
	this.Seen(leftBracket)
	this.Seen(rightBracket)
	this.DoPrint("handleListPattern(" + strconv.Itoa(count) + ", " + dartStr(leftBracket) + ", " + dartStr(rightBracket) + ")")
}

func (this *ParserTestListener) HandleLiteralSetOrMap(count int, leftBrace *scanner.Token, constKeyword *scanner.Token, rightBrace *scanner.Token, hasSetEntry bool) {
	this.Seen(leftBrace)
	this.Seen(constKeyword)
	this.Seen(rightBrace)
	this.DoPrint("handleLiteralSetOrMap(" + strconv.Itoa(count) + ", " + dartStr(leftBrace) + ", " + dartStr(constKeyword) + ", " + dartStr(rightBrace) + ", " + strconv.FormatBool(hasSetEntry) + ")")
}

func (this *ParserTestListener) HandleMapPattern(count int, leftBrace *scanner.Token, rightBrace *scanner.Token) {
	this.Seen(leftBrace)
	this.Seen(rightBrace)
	this.DoPrint("handleMapPattern(" + strconv.Itoa(count) + ", " + dartStr(leftBrace) + ", " + dartStr(rightBrace) + ")")
}

func (this *ParserTestListener) HandleLiteralNull(token *scanner.Token) {
	this.Seen(token)
	this.DoPrint("handleLiteralNull(" + dartStr(token) + ")")
}

func (this *ParserTestListener) HandleNativeClause(nativeToken *scanner.Token, hasName bool) {
	this.Seen(nativeToken)
	this.DoPrint("handleNativeClause(" + dartStr(nativeToken) + ", " + strconv.FormatBool(hasName) + ")")
}

func (this *ParserTestListener) HandleNamedArgument(colon *scanner.Token) {
	this.Seen(colon)
	this.DoPrint("handleNamedArgument(" + dartStr(colon) + ")")
}

func (this *ParserTestListener) HandlePositionalArgument(token *scanner.Token) {
	this.Seen(token)
	this.DoPrint("handlePositionalArgument(" + dartStr(token) + ")")
}

func (this *ParserTestListener) HandlePatternField(colon *scanner.Token) {
	this.Seen(colon)
	this.DoPrint("handlePatternField(" + dartStr(colon) + ")")
}

func (this *ParserTestListener) HandleNamedRecordField(colon *scanner.Token) {
	this.Seen(colon)
	this.DoPrint("handleNamedRecordField(" + dartStr(colon) + ")")
}

func (this *ParserTestListener) HandlePositionalRecordField(token *scanner.Token) {
	this.Seen(token)
	this.DoPrint("handlePositionalRecordField(" + dartStr(token) + ")")
}

func (this *ParserTestListener) BeginNewExpression(token *scanner.Token) {
	this.Seen(token)
	this.DoPrint("beginNewExpression(" + dartStr(token) + ")")
	this.indent++
}

func (this *ParserTestListener) EndNewExpression(token *scanner.Token) {
	this.indent--
	this.Seen(token)
	this.DoPrint("endNewExpression(" + dartStr(token) + ")")
}

func (this *ParserTestListener) HandleNoArguments(token *scanner.Token) {
	this.Seen(token)
	this.DoPrint("handleNoArguments(" + dartStr(token) + ")")
}

func (this *ParserTestListener) HandleNoConstructorReferenceContinuationAfterTypeArguments(token *scanner.Token) {
	this.Seen(token)
	this.DoPrint("handleNoConstructorReferenceContinuationAfterTypeArguments(" + dartStr(token) + ")")
}

func (this *ParserTestListener) HandleNoIdentifier(token *scanner.Token, identifierContext IdentifierContext) {
	this.Seen(token)
	this.DoPrint("handleNoIdentifier(" + dartStr(token) + ", " + dartStr(identifierContext) + ")")
}

func (this *ParserTestListener) HandleNoTypeNameInConstructorReference(token *scanner.Token) {
	this.Seen(token)
	this.DoPrint("handleNoTypeNameInConstructorReference(" + dartStr(token) + ")")
}

func (this *ParserTestListener) HandleNoType(lastConsumed *scanner.Token) {
	this.Seen(lastConsumed)
	this.DoPrint("handleNoType(" + dartStr(lastConsumed) + ")")
}

func (this *ParserTestListener) HandleNoTypeVariables(token *scanner.Token) {
	this.Seen(token)
	this.DoPrint("handleNoTypeVariables(" + dartStr(token) + ")")
}

func (this *ParserTestListener) HandleOperator(token *scanner.Token) {
	this.Seen(token)
	this.DoPrint("handleOperator(" + dartStr(token) + ")")
}

func (this *ParserTestListener) HandleSwitchCaseNoWhenClause(token *scanner.Token) {
	this.Seen(token)
	this.DoPrint("handleSwitchCaseNoWhenClause(" + dartStr(token) + ")")
}

func (this *ParserTestListener) HandleSwitchExpressionCasePattern(token *scanner.Token) {
	this.Seen(token)
	this.DoPrint("handleSwitchExpressionCasePattern(" + dartStr(token) + ")")
}

func (this *ParserTestListener) HandleSymbolVoid(token *scanner.Token) {
	this.Seen(token)
	this.DoPrint("handleSymbolVoid(" + dartStr(token) + ")")
}

func (this *ParserTestListener) HandleOperatorName(operatorKeyword *scanner.Token, token *scanner.Token) {
	this.Seen(operatorKeyword)
	this.Seen(token)
	this.DoPrint("handleOperatorName(" + dartStr(operatorKeyword) + ", " + dartStr(token) + ")")
}

func (this *ParserTestListener) HandleInvalidOperatorName(operatorKeyword *scanner.Token, token *scanner.Token) {
	this.Seen(operatorKeyword)
	this.Seen(token)
	this.DoPrint("handleInvalidOperatorName(" + dartStr(operatorKeyword) + ", " + dartStr(token) + ")")
}

func (this *ParserTestListener) HandleParenthesizedCondition(token *scanner.Token, case_ *scanner.Token, when *scanner.Token) {
	this.Seen(token)
	this.Seen(case_)
	this.Seen(when)
	this.DoPrint("handleParenthesizedCondition(" + dartStr(token) + ", " + dartStr(case_) + ", " + dartStr(when) + ")")
}

func (this *ParserTestListener) BeginPattern(token *scanner.Token) {
	this.Seen(token)
	this.DoPrint("beginPattern(" + dartStr(token) + ")")
	this.indent++
}

func (this *ParserTestListener) BeginPatternGuard(when *scanner.Token) {
	this.Seen(when)
	this.DoPrint("beginPatternGuard(" + dartStr(when) + ")")
	this.indent++
}

func (this *ParserTestListener) BeginParenthesizedExpressionOrRecordLiteral(token *scanner.Token) {
	this.Seen(token)
	this.DoPrint("beginParenthesizedExpressionOrRecordLiteral(" + dartStr(token) + ")")
	this.indent++
}

func (this *ParserTestListener) BeginSwitchCaseWhenClause(when *scanner.Token) {
	this.Seen(when)
	this.DoPrint("beginSwitchCaseWhenClause(" + dartStr(when) + ")")
	this.indent++
}

func (this *ParserTestListener) EndRecordLiteral(token *scanner.Token, count int, constKeyword *scanner.Token) {
	this.indent--
	this.Seen(token)
	this.Seen(constKeyword)
	this.DoPrint("endRecordLiteral(" + dartStr(token) + ", " + strconv.Itoa(count) + ", " + dartStr(constKeyword) + ")")
}

func (this *ParserTestListener) HandleRecordPattern(token *scanner.Token, count int) {
	this.Seen(token)
	this.DoPrint("handleRecordPattern(" + dartStr(token) + ", " + strconv.Itoa(count) + ")")
}

func (this *ParserTestListener) EndPattern(token *scanner.Token) {
	this.indent--
	this.Seen(token)
	this.DoPrint("endPattern(" + dartStr(token) + ")")
}

func (this *ParserTestListener) EndPatternGuard(token *scanner.Token) {
	this.indent--
	this.Seen(token)
	this.DoPrint("endPatternGuard(" + dartStr(token) + ")")
}

func (this *ParserTestListener) EndParenthesizedExpression(token *scanner.Token) {
	this.indent--
	this.Seen(token)
	this.DoPrint("endParenthesizedExpression(" + dartStr(token) + ")")
}

func (this *ParserTestListener) EndSwitchCaseWhenClause(token *scanner.Token) {
	this.indent--
	this.Seen(token)
	this.DoPrint("endSwitchCaseWhenClause(" + dartStr(token) + ")")
}

func (this *ParserTestListener) HandleParenthesizedPattern(token *scanner.Token) {
	this.Seen(token)
	this.DoPrint("handleParenthesizedPattern(" + dartStr(token) + ")")
}

func (this *ParserTestListener) BeginConstantPattern(constKeyword *scanner.Token) {
	this.Seen(constKeyword)
	this.DoPrint("beginConstantPattern(" + dartStr(constKeyword) + ")")
	this.indent++
}

func (this *ParserTestListener) EndConstantPattern(constKeyword *scanner.Token) {
	this.indent--
	this.Seen(constKeyword)
	this.DoPrint("endConstantPattern(" + dartStr(constKeyword) + ")")
}

func (this *ParserTestListener) HandleObjectPattern(firstIdentifier *scanner.Token, dot *scanner.Token, secondIdentifier *scanner.Token) {
	this.Seen(firstIdentifier)
	this.Seen(dot)
	this.Seen(secondIdentifier)
	this.DoPrint("handleObjectPattern(" + dartStr(firstIdentifier) + ", " + dartStr(dot) + ", " + dartStr(secondIdentifier) + ")")
}

func (this *ParserTestListener) HandleQualified(period *scanner.Token) {
	this.Seen(period)
	this.DoPrint("handleQualified(" + dartStr(period) + ")")
}

func (this *ParserTestListener) HandleStringPart(token *scanner.Token) {
	this.Seen(token)
	this.DoPrint("handleStringPart(" + dartStr(token) + ")")
}

func (this *ParserTestListener) HandleSuperExpression(token *scanner.Token, context IdentifierContext) {
	this.Seen(token)
	this.DoPrint("handleSuperExpression(" + dartStr(token) + ", " + dartStr(context) + ")")
}

func (this *ParserTestListener) BeginSwitchCase(labelCount int, expressionCount int, beginToken *scanner.Token) {
	this.Seen(beginToken)
	this.DoPrint("beginSwitchCase(" + strconv.Itoa(labelCount) + ", " + strconv.Itoa(expressionCount) + ", " + dartStr(beginToken) + ")")
	this.indent++
}

func (this *ParserTestListener) EndSwitchCase(labelCount int, expressionCount int, defaultKeyword *scanner.Token, colonAfterDefault *scanner.Token, statementCount int, beginToken *scanner.Token, endToken *scanner.Token) {
	this.indent--
	this.Seen(defaultKeyword)
	this.Seen(colonAfterDefault)
	this.Seen(beginToken)
	this.Seen(endToken)
	this.DoPrint("endSwitchCase(" + strconv.Itoa(labelCount) + ", " + strconv.Itoa(expressionCount) + ", " + dartStr(defaultKeyword) + ", " + dartStr(colonAfterDefault) + ", " + strconv.Itoa(statementCount) + ", " + dartStr(beginToken) + ", " + dartStr(endToken) + ")")
}

func (this *ParserTestListener) BeginSwitchExpressionCase() {
	this.DoPrint("beginSwitchExpressionCase()")
	this.indent++
}

func (this *ParserTestListener) EndSwitchExpressionCase(beginToken *scanner.Token, when *scanner.Token, arrow *scanner.Token, endToken *scanner.Token) {
	this.indent--
	this.Seen(beginToken)
	this.Seen(when)
	this.Seen(arrow)
	this.Seen(endToken)
	this.DoPrint("endSwitchExpressionCase(" + dartStr(beginToken) + ", " + dartStr(when) + ", " + dartStr(arrow) + ", " + dartStr(endToken) + ")")
}

func (this *ParserTestListener) HandleThisExpression(token *scanner.Token, context IdentifierContext) {
	this.Seen(token)
	this.DoPrint("handleThisExpression(" + dartStr(token) + ", " + dartStr(context) + ")")
}

func (this *ParserTestListener) HandleUnaryPostfixAssignmentExpression(token *scanner.Token) {
	this.Seen(token)
	this.DoPrint("handleUnaryPostfixAssignmentExpression(" + dartStr(token) + ")")
}

func (this *ParserTestListener) HandleUnaryPrefixExpression(token *scanner.Token) {
	this.Seen(token)
	this.DoPrint("handleUnaryPrefixExpression(" + dartStr(token) + ")")
}

func (this *ParserTestListener) HandleRelationalPattern(token *scanner.Token) {
	this.Seen(token)
	this.DoPrint("handleRelationalPattern(" + dartStr(token) + ")")
}

func (this *ParserTestListener) HandleUnaryPrefixAssignmentExpression(token *scanner.Token) {
	this.Seen(token)
	this.DoPrint("handleUnaryPrefixAssignmentExpression(" + dartStr(token) + ")")
}

func (this *ParserTestListener) BeginFormalParameterDefaultValueExpression() {
	this.DoPrint("beginFormalParameterDefaultValueExpression()")
	this.indent++
}

func (this *ParserTestListener) EndFormalParameterDefaultValueExpression() {
	this.indent--
	this.DoPrint("endFormalParameterDefaultValueExpression()")
}

func (this *ParserTestListener) HandleValuedFormalParameter(equals *scanner.Token, token *scanner.Token, kind FormalParameterKind) {
	this.Seen(equals)
	this.Seen(token)
	this.DoPrint("handleValuedFormalParameter(" + dartStr(equals) + ", " + dartStr(token) + ", " + dartStr(kind) + ")")
}

func (this *ParserTestListener) HandleFormalParameterWithoutValue(token *scanner.Token) {
	this.Seen(token)
	this.DoPrint("handleFormalParameterWithoutValue(" + dartStr(token) + ")")
}

func (this *ParserTestListener) HandleVoidKeyword(token *scanner.Token) {
	this.Seen(token)
	this.DoPrint("handleVoidKeyword(" + dartStr(token) + ")")
}

func (this *ParserTestListener) HandleVoidKeywordWithTypeArguments(token *scanner.Token) {
	this.Seen(token)
	this.DoPrint("handleVoidKeywordWithTypeArguments(" + dartStr(token) + ")")
}

func (this *ParserTestListener) BeginYieldStatement(token *scanner.Token) {
	this.Seen(token)
	this.DoPrint("beginYieldStatement(" + dartStr(token) + ")")
	this.indent++
}

func (this *ParserTestListener) EndYieldStatement(yieldToken *scanner.Token, starToken *scanner.Token, endToken *scanner.Token) {
	this.indent--
	this.Seen(yieldToken)
	this.Seen(starToken)
	this.Seen(endToken)
	this.DoPrint("endYieldStatement(" + dartStr(yieldToken) + ", " + dartStr(starToken) + ", " + dartStr(endToken) + ")")
}

func (this *ParserTestListener) EndInvalidYieldStatement(beginToken *scanner.Token, starToken *scanner.Token, endToken *scanner.Token, errorCode *diag.Message) {
	this.indent--
	this.Seen(beginToken)
	this.Seen(starToken)
	this.Seen(endToken)
	this.DoPrint("endInvalidYieldStatement(" + dartStr(beginToken) + ", " + dartStr(starToken) + ", " + dartStr(endToken) + ", " + dartStr(errorCode) + ")")
}

func (this *ParserTestListener) HandleRecoverableError(message *diag.Message, startToken *scanner.Token, endToken *scanner.Token) {
	this.Seen(startToken)
	this.Seen(endToken)
	this.DoPrint("handleRecoverableError(" + dartStr(message) + ", " + dartStr(startToken) + ", " + dartStr(endToken) + ")")
	this.CheckEof(endToken)
}

func (this *ParserTestListener) HandleExperimentNotEnabled(experimentalFlag ExperimentalFlag, beginToken *scanner.Token, endToken *scanner.Token) {
	this.Seen(beginToken)
	this.Seen(endToken)
	this.DoPrint("handleExperimentNotEnabled(" + dartStr(experimentalFlag) + ", " + dartStr(beginToken) + ", " + dartStr(endToken) + ")")
}

func (this *ParserTestListener) HandleErrorToken(token *scanner.Token) {
	this.DoPrint("handleErrorToken(" + dartStr(token) + ")")
	this.HandleRecoverableError(AssertionMessage(token), token, token)
}

func (this *ParserTestListener) HandleUnescapeError(message *diag.Message, location *scanner.Token, stringOffset int, length int) {
	this.Seen(location)
	this.DoPrint("handleUnescapeError(" + dartStr(message) + ", " + dartStr(location) + ", " + strconv.Itoa(stringOffset) + ", " + strconv.Itoa(length) + ")")
}

func (this *ParserTestListener) HandleInvalidStatement(token *scanner.Token, message *diag.Message) {
	this.Seen(token)
	this.DoPrint("handleInvalidStatement(" + dartStr(token) + ", " + dartStr(message) + ")")
}

func (this *ParserTestListener) HandleScript(token *scanner.Token) {
	this.Seen(token)
	this.DoPrint("handleScript(" + dartStr(token) + ")")
}

func (this *ParserTestListener) HandleTypeArgumentApplication(openAngleBracket *scanner.Token) {
	this.Seen(openAngleBracket)
	this.DoPrint("handleTypeArgumentApplication(" + dartStr(openAngleBracket) + ")")
}

func (this *ParserTestListener) HandleNewAsIdentifier(token *scanner.Token) {
	this.Seen(token)
	this.DoPrint("handleNewAsIdentifier(" + dartStr(token) + ")")
}

func (this *ParserTestListener) HandlePatternVariableDeclarationStatement(keyword *scanner.Token, equals *scanner.Token, semicolon *scanner.Token) {
	this.Seen(keyword)
	this.Seen(equals)
	this.Seen(semicolon)
	this.DoPrint("handlePatternVariableDeclarationStatement(" + dartStr(keyword) + ", " + dartStr(equals) + ", " + dartStr(semicolon) + ")")
}

func (this *ParserTestListener) HandlePatternAssignment(equals *scanner.Token) {
	this.Seen(equals)
	this.DoPrint("handlePatternAssignment(" + dartStr(equals) + ")")
}

func (this *ParserTestListener) HandleDotShorthandContext(token *scanner.Token) {
	this.Seen(token)
	this.DoPrint("handleDotShorthandContext(" + dartStr(token) + ")")
}

func (this *ParserTestListener) HandleDotShorthandHead(token *scanner.Token) {
	this.Seen(token)
	this.DoPrint("handleDotShorthandHead(" + dartStr(token) + ")")
}

func (this *ParserTestListener) BeginConstDotShorthand(token *scanner.Token) {
	this.Seen(token)
	this.DoPrint("beginConstDotShorthand(" + dartStr(token) + ")")
	this.indent++
}

func (this *ParserTestListener) EndConstDotShorthand(token *scanner.Token) {
	this.indent--
	this.Seen(token)
	this.DoPrint("endConstDotShorthand(" + dartStr(token) + ")")
}

func (this *ParserTestListener) HandleCascadeExpressionEnd(sectionCount int) {
	this.DoPrint("handleCascadeExpressionEnd(" + dartStr(sectionCount) + ")")
}
func (this *ParserTestListener) HandleSendWithoutArguments(beginToken, endToken, nextToken *scanner.Token) {
	this.Seen(beginToken)
	this.Seen(endToken)
	this.Seen(nextToken)
	this.DoPrint("handleSendWithoutArguments(" + dartStr(beginToken) + ", " + dartStr(endToken) + ", " + dartStr(nextToken) + ")")
}
func (this *ParserTestListener) HandleInvocationWithoutTypeArguments(beginToken, endToken *scanner.Token) {
	this.Seen(beginToken)
	this.Seen(endToken)
	this.DoPrint("handleInvocationWithoutTypeArguments(" + dartStr(beginToken) + ", " + dartStr(endToken) + ")")
}

// Port of forwarding_listener.dart.

package parser

import (
	"github.com/codenameakshay/dartgo/internal/parser/diag"
	"github.com/codenameakshay/dartgo/internal/scanner"
)

type forwardingListenerBase struct {
	selfForwardingListener ForwardingListener
	listener               Listener
	forwardErrors          bool
}

type ForwardingListener interface {
	BeginAnonymousMethodInvocation(token *scanner.Token)
	BeginArguments(token *scanner.Token)
	BeginAssert(assertKeyword *scanner.Token, kind Assert)
	BeginAwaitExpression(token *scanner.Token)
	BeginBinaryExpression(token *scanner.Token)
	BeginBinaryPattern(token *scanner.Token)
	BeginBlock(token *scanner.Token, blockKind *BlockKind)
	BeginBlockFunctionBody(token *scanner.Token)
	BeginCascade(token *scanner.Token)
	BeginCaseExpression(caseKeyword *scanner.Token)
	BeginCatchClause(token *scanner.Token)
	BeginClassDeclaration(begin *scanner.Token, abstractToken *scanner.Token, sealedToken *scanner.Token, baseToken *scanner.Token, interfaceToken *scanner.Token, finalToken *scanner.Token, augmentToken *scanner.Token, mixinToken *scanner.Token, name *scanner.Token)
	BeginClassOrMixinOrExtensionBody(kind DeclarationKind, token *scanner.Token)
	BeginClassOrMixinOrNamedMixinApplicationPrelude(token *scanner.Token)
	BeginCombinators(token *scanner.Token)
	BeginCompilationUnit(token *scanner.Token)
	BeginConditionalExpression(question *scanner.Token)
	BeginConditionalUri(ifKeyword *scanner.Token)
	BeginConditionalUris(token *scanner.Token)
	BeginConstExpression(constKeyword *scanner.Token)
	BeginConstLiteral(token *scanner.Token)
	BeginConstructor(declarationKind DeclarationKind, augmentToken *scanner.Token, externalToken *scanner.Token, staticToken *scanner.Token, covariantToken *scanner.Token, varFinalOrConst *scanner.Token, getOrSet *scanner.Token, newToken *scanner.Token, name *scanner.Token, enclosingDeclarationName *string)
	BeginConstructorReference(start *scanner.Token)
	BeginDoWhileStatement(token *scanner.Token)
	BeginDoWhileStatementBody(token *scanner.Token)
	BeginElseStatement(token *scanner.Token)
	BeginEnumDeclaration(beginToken *scanner.Token, augmentToken *scanner.Token, enumKeyword *scanner.Token, name *scanner.Token)
	BeginEnumDeclarationPrelude(enumKeyword *scanner.Token)
	BeginExport(token *scanner.Token)
	BeginUncategorizedTopLevelDeclaration(token *scanner.Token)
	BeginExtensionDeclarationPrelude(extensionKeyword *scanner.Token)
	BeginExtensionDeclaration(augmentToken *scanner.Token, extensionKeyword *scanner.Token, name *scanner.Token)
	BeginFactory(declarationKind DeclarationKind, lastConsumed *scanner.Token, augmentToken *scanner.Token, externalToken *scanner.Token, constToken *scanner.Token)
	BeginFieldInitializer(token *scanner.Token)
	BeginForControlFlow(awaitToken *scanner.Token, forToken *scanner.Token)
	BeginForInBody(token *scanner.Token)
	BeginForInExpression(token *scanner.Token)
	BeginFormalParameter(token *scanner.Token, kind MemberKind, requiredToken *scanner.Token, covariantToken *scanner.Token, varFinalOrConst *scanner.Token)
	BeginFormalParameterDefaultValueExpression()
	BeginFormalParameters(token *scanner.Token, kind MemberKind)
	BeginForStatement(token *scanner.Token)
	BeginForStatementBody(token *scanner.Token)
	BeginFunctionExpression(token *scanner.Token)
	BeginFunctionName(token *scanner.Token)
	BeginRecordType(leftBracket *scanner.Token)
	EndRecordType(leftBracket *scanner.Token, questionMark *scanner.Token, count int, hasNamedFields bool)
	BeginRecordTypeEntry()
	EndRecordTypeEntry()
	BeginRecordTypeNamedFields(leftBracket *scanner.Token)
	EndRecordTypeNamedFields(count int, leftBracket *scanner.Token)
	BeginFunctionType(beginToken *scanner.Token)
	BeginTypedef(token *scanner.Token)
	BeginFunctionTypedFormalParameter(token *scanner.Token)
	BeginHide(hideKeyword *scanner.Token)
	BeginIfControlFlow(ifToken *scanner.Token)
	BeginIfStatement(token *scanner.Token)
	BeginImplicitCreationExpression(token *scanner.Token)
	BeginImport(importKeyword *scanner.Token)
	BeginInitializedIdentifier(token *scanner.Token)
	BeginInitializer(token *scanner.Token)
	BeginInitializers(token *scanner.Token)
	BeginLabeledStatement(token *scanner.Token, labelCount int)
	BeginLibraryAugmentation(augmentKeyword *scanner.Token, libraryKeyword *scanner.Token)
	EndLibraryAugmentation(augmentKeyword *scanner.Token, libraryKeyword *scanner.Token, semicolon *scanner.Token)
	BeginLibraryName(token *scanner.Token)
	BeginLiteralString(token *scanner.Token)
	BeginLiteralSymbol(token *scanner.Token)
	BeginLocalFunctionDeclaration(token *scanner.Token)
	BeginMember()
	BeginMetadata(token *scanner.Token)
	BeginMetadataStar(token *scanner.Token)
	BeginMethod(declarationKind DeclarationKind, augmentToken *scanner.Token, externalToken *scanner.Token, staticToken *scanner.Token, covariantToken *scanner.Token, varFinalOrConst *scanner.Token, getOrSet *scanner.Token, name *scanner.Token, enclosingDeclarationName *string)
	BeginMixinDeclaration(beginToken *scanner.Token, augmentToken *scanner.Token, baseToken *scanner.Token, mixinKeyword *scanner.Token, name *scanner.Token)
	BeginNamedFunctionExpression(token *scanner.Token)
	BeginNamedMixinApplication(beginToken *scanner.Token, abstractToken *scanner.Token, sealedToken *scanner.Token, baseToken *scanner.Token, interfaceToken *scanner.Token, finalToken *scanner.Token, augmentToken *scanner.Token, mixinToken *scanner.Token, name *scanner.Token)
	BeginNewExpression(token *scanner.Token)
	BeginOptionalFormalParameters(token *scanner.Token)
	BeginPart(token *scanner.Token)
	BeginPartOf(token *scanner.Token)
	BeginRedirectingFactoryBody(token *scanner.Token)
	BeginRethrowStatement(token *scanner.Token)
	BeginReturnStatement(token *scanner.Token)
	BeginShow(showKeyword *scanner.Token)
	BeginSwitchBlock(token *scanner.Token)
	BeginSwitchExpressionBlock(token *scanner.Token)
	BeginSwitchCase(labelCount int, expressionCount int, beginToken *scanner.Token)
	BeginSwitchExpressionCase()
	BeginSwitchStatement(token *scanner.Token)
	BeginSwitchExpression(token *scanner.Token)
	HandleThenControlFlow(token *scanner.Token)
	BeginThenStatement(token *scanner.Token)
	BeginTopLevelMember(token *scanner.Token)
	BeginTopLevelMethod(lastConsumed *scanner.Token, augmentToken *scanner.Token, externalToken *scanner.Token)
	BeginTryStatement(token *scanner.Token)
	BeginTypeArguments(token *scanner.Token)
	BeginTypeList(token *scanner.Token)
	BeginTypeVariable(token *scanner.Token)
	BeginTypeVariables(token *scanner.Token)
	BeginVariableInitializer(token *scanner.Token)
	BeginVariablesDeclaration(token *scanner.Token, lateToken *scanner.Token, varFinalOrConst *scanner.Token)
	BeginWhileStatement(token *scanner.Token)
	BeginWhileStatementBody(token *scanner.Token)
	BeginYieldStatement(token *scanner.Token)
	EndArguments(count int, beginToken *scanner.Token, endToken *scanner.Token)
	HandleObjectPatternFields(count int, beginToken *scanner.Token, endToken *scanner.Token)
	EndAssert(assertKeyword *scanner.Token, kind Assert, leftParenthesis *scanner.Token, commaToken *scanner.Token, endToken *scanner.Token)
	EndAwaitExpression(beginToken *scanner.Token, endToken *scanner.Token)
	EndBinaryExpression(token *scanner.Token, endToken *scanner.Token)
	EndBinaryPattern(operatorToken *scanner.Token)
	HandleDotAccess(token *scanner.Token, endToken *scanner.Token, isNullAware bool)
	HandleCascadeAccess(token *scanner.Token, endToken *scanner.Token, isNullAware bool)
	HandleCascadeExpressionEnd(sectionCount int)
	EndBlock(count int, beginToken *scanner.Token, endToken *scanner.Token, blockKind *BlockKind)
	EndBlockFunctionBody(count int, beginToken *scanner.Token, endToken *scanner.Token)
	EndCascade()
	EndCaseExpression(caseKeyword *scanner.Token, when *scanner.Token, colon *scanner.Token)
	EndCatchClause(token *scanner.Token)
	EndConstructor(kind DeclarationKind, beginToken *scanner.Token, newToken *scanner.Token, beginParam *scanner.Token, beginInitializers *scanner.Token, endToken *scanner.Token)
	EndClassDeclaration(beginToken *scanner.Token, endToken *scanner.Token)
	EndFactory(kind DeclarationKind, beginToken *scanner.Token, factoryKeyword *scanner.Token, endToken *scanner.Token)
	EndFields(kind DeclarationKind, abstractToken *scanner.Token, augmentToken *scanner.Token, externalToken *scanner.Token, staticToken *scanner.Token, covariantToken *scanner.Token, lateToken *scanner.Token, varFinalOrConst *scanner.Token, count int, beginToken *scanner.Token, endToken *scanner.Token)
	EndMethod(kind DeclarationKind, getOrSet *scanner.Token, beginToken *scanner.Token, beginParam *scanner.Token, beginInitializers *scanner.Token, endToken *scanner.Token)
	EndClassOrMixinOrExtensionBody(kind DeclarationKind, memberCount int, beginToken *scanner.Token, endToken *scanner.Token)
	EndCombinators(count int)
	EndCompilationUnit(count int, token *scanner.Token)
	EndConditionalExpression(question *scanner.Token, colon *scanner.Token, endToken *scanner.Token)
	EndConditionalUri(ifKeyword *scanner.Token, leftParen *scanner.Token, equalSign *scanner.Token)
	EndConditionalUris(count int)
	EndConstExpression(token *scanner.Token)
	EndConstLiteral(endToken *scanner.Token)
	EndConstructorReference(start *scanner.Token, periodBeforeName *scanner.Token, endToken *scanner.Token, constructorReferenceContext ConstructorReferenceContext)
	EndDoWhileStatement(doKeyword *scanner.Token, whileKeyword *scanner.Token, endToken *scanner.Token)
	EndDoWhileStatementBody(token *scanner.Token)
	EndElseStatement(beginToken *scanner.Token, endToken *scanner.Token)
	EndEnumDeclaration(beginToken *scanner.Token, enumKeyword *scanner.Token, leftBrace *scanner.Token, memberCount int, endToken *scanner.Token)
	HandleEnumElement(beginToken *scanner.Token, augmentToken *scanner.Token)
	HandleEnumElements(elementsEndToken *scanner.Token, elementsCount int)
	HandleEnumHeader(augmentToken *scanner.Token, enumKeyword *scanner.Token, leftBrace *scanner.Token)
	BeginEnumBody(token *scanner.Token)
	EndEnumBody(beginToken *scanner.Token, endToken *scanner.Token)
	EndExport(exportKeyword *scanner.Token, semicolon *scanner.Token)
	EndExtensionDeclaration(beginToken *scanner.Token, extensionKeyword *scanner.Token, onKeyword *scanner.Token, endToken *scanner.Token)
	EndFieldInitializer(assignment *scanner.Token, endToken *scanner.Token)
	EndForControlFlow(token *scanner.Token)
	EndForIn(endToken *scanner.Token)
	EndForInBody(endToken *scanner.Token)
	EndForInControlFlow(token *scanner.Token)
	EndForInExpression(token *scanner.Token)
	EndFormalParameter(varOrFinal *scanner.Token, thisKeyword *scanner.Token, superKeyword *scanner.Token, periodAfterThisOrSuper *scanner.Token, nameToken *scanner.Token, initializerStart *scanner.Token, initializerEnd *scanner.Token, kind FormalParameterKind, memberKind MemberKind)
	EndFormalParameterDefaultValueExpression()
	EndFormalParameters(count int, beginToken *scanner.Token, endToken *scanner.Token, kind MemberKind)
	EndForStatement(endToken *scanner.Token)
	EndForStatementBody(endToken *scanner.Token)
	EndFunctionExpression(beginToken *scanner.Token, endToken *scanner.Token)
	EndFunctionName(beginToken *scanner.Token, token *scanner.Token, isFunctionExpression bool)
	EndFunctionType(functionToken *scanner.Token, questionMark *scanner.Token)
	EndTypedef(augmentToken *scanner.Token, typedefKeyword *scanner.Token, equals *scanner.Token, endToken *scanner.Token)
	EndFunctionTypedFormalParameter(nameToken *scanner.Token, question *scanner.Token)
	HandleTypeArgumentApplication(openAngleBracket *scanner.Token)
	EndHide(hideKeyword *scanner.Token)
	EndIfControlFlow(token *scanner.Token)
	EndIfElseControlFlow(token *scanner.Token)
	EndIfStatement(ifToken *scanner.Token, elseToken *scanner.Token, endToken *scanner.Token)
	EndImplicitCreationExpression(token *scanner.Token, openAngleBracket *scanner.Token)
	EndImport(importKeyword *scanner.Token, semicolon *scanner.Token)
	EndInitializedIdentifier(nameToken *scanner.Token)
	EndInitializer(endToken *scanner.Token)
	EndInitializers(count int, beginToken *scanner.Token, endToken *scanner.Token)
	EndInvalidAwaitExpression(beginToken *scanner.Token, endToken *scanner.Token, errorCode *diag.Message)
	EndInvalidYieldStatement(beginToken *scanner.Token, starToken *scanner.Token, endToken *scanner.Token, errorCode *diag.Message)
	EndLabeledStatement(labelCount int)
	EndLibraryName(libraryKeyword *scanner.Token, semicolon *scanner.Token, hasName bool)
	EndLiteralString(interpolationCount int, endToken *scanner.Token)
	EndLiteralSymbol(hashToken *scanner.Token, identifierCount int)
	EndLocalFunctionDeclaration(endToken *scanner.Token)
	EndMember()
	EndMetadata(beginToken *scanner.Token, periodBeforeName *scanner.Token, endToken *scanner.Token)
	EndMetadataStar(count int)
	HandleNoMixinBody(semicolonToken *scanner.Token)
	EndMixinDeclaration(beginToken *scanner.Token, endToken *scanner.Token)
	EndNamedFunctionExpression(endToken *scanner.Token)
	EndNamedMixinApplication(begin *scanner.Token, classKeyword *scanner.Token, equals *scanner.Token, implementsKeyword *scanner.Token, endToken *scanner.Token)
	EndNewExpression(token *scanner.Token)
	EndOptionalFormalParameters(count int, beginToken *scanner.Token, endToken *scanner.Token, kind MemberKind)
	EndPart(partKeyword *scanner.Token, semicolon *scanner.Token)
	EndPartOf(partKeyword *scanner.Token, ofKeyword *scanner.Token, semicolon *scanner.Token, hasName bool)
	EndRedirectingFactoryBody(beginToken *scanner.Token, endToken *scanner.Token)
	EndRethrowStatement(rethrowToken *scanner.Token, endToken *scanner.Token)
	EndReturnStatement(hasExpression bool, beginToken *scanner.Token, endToken *scanner.Token)
	EndShow(showKeyword *scanner.Token)
	EndSwitchBlock(caseCount int, beginToken *scanner.Token, endToken *scanner.Token)
	EndSwitchExpressionBlock(caseCount int, beginToken *scanner.Token, endToken *scanner.Token)
	EndSwitchCase(labelCount int, expressionCount int, defaultKeyword *scanner.Token, colonAfterDefault *scanner.Token, statementCount int, beginToken *scanner.Token, endToken *scanner.Token)
	EndSwitchExpressionCase(beginToken *scanner.Token, when *scanner.Token, arrow *scanner.Token, endToken *scanner.Token)
	EndSwitchStatement(switchKeyword *scanner.Token, endToken *scanner.Token)
	EndSwitchExpression(switchKeyword *scanner.Token, endToken *scanner.Token)
	EndThenStatement(beginToken *scanner.Token, endToken *scanner.Token)
	EndTopLevelDeclaration(endToken *scanner.Token)
	BeginFields(declarationKind DeclarationKind, augmentToken *scanner.Token, abstractToken *scanner.Token, externalToken *scanner.Token, staticToken *scanner.Token, covariantToken *scanner.Token, lateToken *scanner.Token, varFinalOrConst *scanner.Token, lastConsumed *scanner.Token)
	EndTopLevelFields(augmentToken *scanner.Token, abstractToken *scanner.Token, externalToken *scanner.Token, staticToken *scanner.Token, covariantToken *scanner.Token, lateToken *scanner.Token, varFinalOrConst *scanner.Token, count int, beginToken *scanner.Token, endToken *scanner.Token)
	EndTopLevelMethod(beginToken *scanner.Token, getOrSet *scanner.Token, endToken *scanner.Token)
	EndTryStatement(catchCount int, tryKeyword *scanner.Token, finallyKeyword *scanner.Token, endToken *scanner.Token)
	EndTypeArguments(count int, beginToken *scanner.Token, endToken *scanner.Token)
	EndTypeList(count int)
	EndTypeVariable(token *scanner.Token, index int, extendsOrSuper *scanner.Token, variance *scanner.Token)
	EndTypeVariables(beginToken *scanner.Token, endToken *scanner.Token)
	EndVariableInitializer(assignmentOperator *scanner.Token)
	EndVariablesDeclaration(count int, endToken *scanner.Token)
	EndWhileStatement(whileKeyword *scanner.Token, endToken *scanner.Token)
	EndWhileStatementBody(endToken *scanner.Token)
	EndYieldStatement(yieldToken *scanner.Token, starToken *scanner.Token, endToken *scanner.Token)
	BeginAsOperatorType(operator *scanner.Token)
	EndAsOperatorType(operator *scanner.Token)
	HandleAsOperator(operator *scanner.Token)
	HandleCastPattern(operator *scanner.Token)
	HandleAssignmentExpression(token *scanner.Token, endToken *scanner.Token)
	EndAnonymousMethodInvocation(beginToken *scanner.Token, functionDefinition *scanner.Token, endToken *scanner.Token, isExpression bool)
	HandleImplicitFormalParameters(token *scanner.Token)
	HandleAsyncModifier(asyncToken *scanner.Token, starToken *scanner.Token)
	HandleBreakStatement(hasTarget bool, breakKeyword *scanner.Token, endToken *scanner.Token)
	HandleCatchBlock(onKeyword *scanner.Token, catchKeyword *scanner.Token, comma *scanner.Token)
	HandleClassExtends(extendsKeyword *scanner.Token, typeCount int)
	HandleClassHeader(begin *scanner.Token, classKeyword *scanner.Token, nativeToken *scanner.Token)
	HandleClassNoWithClause()
	HandleNoExtensionBody(semicolonToken *scanner.Token)
	HandleEnumNoWithClause()
	HandleNoEnumBody(semicolonToken *scanner.Token)
	HandleImplements(implementsKeyword *scanner.Token, interfacesCount int)
	HandleClassWithClause(withKeyword *scanner.Token)
	HandleEnumWithClause(withKeyword *scanner.Token)
	HandleMixinWithClause(withKeyword *scanner.Token)
	HandleConditionalExpressionColon()
	HandleConstFactory(constKeyword *scanner.Token)
	HandleContinueStatement(hasTarget bool, continueKeyword *scanner.Token, endToken *scanner.Token)
	HandleDirectivesOnly()
	HandleDottedName(count int, firstIdentifier *scanner.Token)
	HandleElseControlFlow(elseToken *scanner.Token)
	HandleEmptyFunctionBody(semicolon *scanner.Token)
	HandleEmptyStatement(token *scanner.Token)
	HandleErrorToken(token *scanner.Token)
	HandleExpressionFunctionBody(arrowToken *scanner.Token, endToken *scanner.Token)
	HandleExpressionStatement(beginToken *scanner.Token, endToken *scanner.Token)
	HandleExtraneousExpression(token *scanner.Token, message *diag.Message)
	HandleFinallyBlock(finallyKeyword *scanner.Token)
	HandleForInitializerEmptyStatement(token *scanner.Token)
	HandleForInitializerExpressionStatement(token *scanner.Token, forIn bool)
	HandleForInitializerLocalVariableDeclaration(token *scanner.Token, forIn bool)
	HandleForInitializerPatternVariableAssignment(keyword *scanner.Token, equals *scanner.Token)
	HandleForInLoopParts(awaitToken *scanner.Token, forToken *scanner.Token, leftParenthesis *scanner.Token, patternKeyword *scanner.Token, inKeyword *scanner.Token)
	HandleForLoopParts(forKeyword *scanner.Token, leftParen *scanner.Token, leftSeparator *scanner.Token, rightSeparator *scanner.Token, updateExpressionCount int)
	HandleFormalParameterWithoutValue(token *scanner.Token)
	HandleFunctionBodySkipped(beginToken *scanner.Token, endToken *scanner.Token, isExpressionBody bool)
	HandleIdentifier(token *scanner.Token, context IdentifierContext)
	HandleIdentifierList(count int)
	HandleImportPrefix(deferredKeyword *scanner.Token, asKeyword *scanner.Token)
	HandleIndexedExpression(question *scanner.Token, openSquareBracket *scanner.Token, closeSquareBracket *scanner.Token)
	HandleInterpolationExpression(leftBracket *scanner.Token, rightBracket *scanner.Token)
	HandleInvalidExpression(token *scanner.Token)
	HandleInvalidFunctionBody(token *scanner.Token)
	HandleInvalidMember(endToken *scanner.Token)
	HandleInvalidOperatorName(operatorKeyword *scanner.Token, token *scanner.Token)
	HandleInvalidStatement(token *scanner.Token, message *diag.Message)
	HandleInvalidTopLevelBlock(token *scanner.Token)
	HandleInvalidTopLevelDeclaration(endToken *scanner.Token)
	HandleInvalidTypeArguments(token *scanner.Token)
	HandleInvalidTypeReference(token *scanner.Token)
	BeginIsOperatorType(operator *scanner.Token)
	EndIsOperatorType(operator *scanner.Token)
	HandleIsOperator(isOperator *scanner.Token, not *scanner.Token)
	HandleLabel(token *scanner.Token)
	HandleLiteralBool(token *scanner.Token)
	HandleLiteralDouble(token *scanner.Token)
	HandleLiteralDoubleWithSeparators(token *scanner.Token)
	HandleLiteralInt(token *scanner.Token)
	HandleLiteralIntWithSeparators(token *scanner.Token)
	HandleLiteralList(count int, beginToken *scanner.Token, constKeyword *scanner.Token, endToken *scanner.Token)
	HandleListPattern(count int, beginToken *scanner.Token, endToken *scanner.Token)
	HandleLiteralMapEntry(colon *scanner.Token, endToken *scanner.Token, nullAwareKeyToken *scanner.Token, nullAwareValueToken *scanner.Token)
	HandleMapPatternEntry(colon *scanner.Token, endToken *scanner.Token)
	HandleLiteralNull(token *scanner.Token)
	HandleLiteralSetOrMap(count int, leftBrace *scanner.Token, constKeyword *scanner.Token, rightBrace *scanner.Token, hasSetEntry bool)
	HandleMapPattern(count int, leftBrace *scanner.Token, rightBrace *scanner.Token)
	HandleMixinHeader(mixinKeyword *scanner.Token)
	HandleMixinOn(onKeyword *scanner.Token, typeCount int)
	HandleNamedArgument(colon *scanner.Token)
	HandlePositionalArgument(token *scanner.Token)
	HandlePatternField(colon *scanner.Token)
	HandleNamedRecordField(colon *scanner.Token)
	HandlePositionalRecordField(token *scanner.Token)
	HandleNamedMixinApplicationWithClause(withKeyword *scanner.Token)
	HandleNativeClause(nativeToken *scanner.Token, hasName bool)
	HandleNativeFunctionBody(nativeToken *scanner.Token, semicolon *scanner.Token)
	HandleNativeFunctionBodyIgnored(nativeToken *scanner.Token, semicolon *scanner.Token)
	HandleNativeFunctionBodySkipped(nativeToken *scanner.Token, semicolon *scanner.Token)
	HandleNewAsIdentifier(token *scanner.Token)
	HandleNoArguments(token *scanner.Token)
	HandleNoClassBody(semicolonToken *scanner.Token)
	HandleNoConstructorReferenceContinuationAfterTypeArguments(token *scanner.Token)
	HandleNoExtensionTypeBody(semicolonToken *scanner.Token)
	HandleNoFieldInitializer(token *scanner.Token)
	HandleNoFormalParameters(token *scanner.Token, kind MemberKind)
	HandleNoFunctionBody(token *scanner.Token)
	HandleNoInitializers()
	HandleNoName(token *scanner.Token)
	HandleNonNullAssertExpression(bang *scanner.Token)
	HandleNullAssertPattern(bang *scanner.Token)
	HandleNullCheckPattern(question *scanner.Token)
	HandleAssignedVariablePattern(variable *scanner.Token)
	HandleDeclaredVariablePattern(keyword *scanner.Token, variable *scanner.Token, inAssignmentPattern bool)
	HandleWildcardPattern(keyword *scanner.Token, wildcard *scanner.Token)
	HandleNoIdentifier(token *scanner.Token, identifierContext IdentifierContext)
	HandleNoType(lastConsumed *scanner.Token)
	HandleNoTypeArguments(token *scanner.Token)
	HandleNoTypeNameInConstructorReference(token *scanner.Token)
	HandleNoTypeVariables(token *scanner.Token)
	HandleNoVariableInitializer(token *scanner.Token)
	HandleOperator(token *scanner.Token)
	HandleOperatorName(operatorKeyword *scanner.Token, token *scanner.Token)
	HandleParenthesizedCondition(token *scanner.Token, case_ *scanner.Token, when *scanner.Token)
	BeginPattern(token *scanner.Token)
	BeginPatternGuard(when *scanner.Token)
	BeginParenthesizedExpressionOrRecordLiteral(token *scanner.Token)
	BeginSwitchCaseWhenClause(when *scanner.Token)
	EndRecordLiteral(token *scanner.Token, count int, constKeyword *scanner.Token)
	HandleRecordPattern(token *scanner.Token, count int)
	EndPattern(token *scanner.Token)
	EndPatternGuard(token *scanner.Token)
	EndParenthesizedExpression(token *scanner.Token)
	EndSwitchCaseWhenClause(token *scanner.Token)
	HandleParenthesizedPattern(token *scanner.Token)
	BeginConstantPattern(constKeyword *scanner.Token)
	EndConstantPattern(constKeyword *scanner.Token)
	HandleNullAwareElement(nullAwareToken *scanner.Token)
	HandleObjectPattern(firstIdentifier *scanner.Token, dot *scanner.Token, secondIdentifier *scanner.Token)
	HandleQualified(period *scanner.Token)
	HandleRecoverableError(message *diag.Message, startToken *scanner.Token, endToken *scanner.Token)
	HandleRecoverDeclarationHeader(kind DeclarationHeaderKind)
	HandleRecoverImport(semicolon *scanner.Token)
	HandleRecoverMixinHeader()
	HandleScript(token *scanner.Token)
	HandleSend(beginToken *scanner.Token, endToken *scanner.Token)
	HandleSendWithoutArguments(beginToken *scanner.Token, endToken *scanner.Token, nextToken *scanner.Token)
	HandleInvocationWithoutTypeArguments(beginToken *scanner.Token, endToken *scanner.Token)
	HandleSpreadExpression(spreadToken *scanner.Token)
	HandleRestPattern(dots *scanner.Token, hasSubPattern bool)
	HandleAdjacentStringLiterals(startToken *scanner.Token, literalCount int)
	HandleStringPart(token *scanner.Token)
	HandleSuperExpression(token *scanner.Token, context IdentifierContext)
	HandleSwitchCaseNoWhenClause(token *scanner.Token)
	HandleSwitchExpressionCasePattern(token *scanner.Token)
	HandleSymbolVoid(token *scanner.Token)
	HandleThisExpression(token *scanner.Token, context IdentifierContext)
	HandleThrowExpression(throwToken *scanner.Token, endToken *scanner.Token)
	HandleType(beginToken *scanner.Token, questionMark *scanner.Token)
	HandleTypeVariablesDefined(token *scanner.Token, count int)
	HandleUnaryPostfixAssignmentExpression(token *scanner.Token)
	HandleUnaryPrefixAssignmentExpression(token *scanner.Token)
	HandleUnaryPrefixExpression(token *scanner.Token)
	HandleRelationalPattern(token *scanner.Token)
	HandleUnescapeError(message *diag.Message, location *scanner.Token, offset int, length int)
	HandleValuedFormalParameter(equals *scanner.Token, token *scanner.Token, kind FormalParameterKind)
	HandleVoidKeyword(token *scanner.Token)
	HandleVoidKeywordWithTypeArguments(token *scanner.Token)
	HandlePatternVariableDeclarationStatement(keyword *scanner.Token, equals *scanner.Token, semicolon *scanner.Token)
	HandlePatternAssignment(equals *scanner.Token)
	LogEvent(name string)
	ReportVarianceModifierNotEnabled(variance *scanner.Token)
	HandleExperimentNotEnabled(experimentalFlag ExperimentalFlag, startToken *scanner.Token, endToken *scanner.Token)
	BeginExtensionTypeDeclaration(augmentToken *scanner.Token, extensionKeyword *scanner.Token, name *scanner.Token)
	EndExtensionTypeDeclaration(beginToken *scanner.Token, augmentToken *scanner.Token, extensionKeyword *scanner.Token, typeKeyword *scanner.Token, endToken *scanner.Token)
	BeginPrimaryConstructor(beginToken *scanner.Token)
	EndPrimaryConstructor(kind DeclarationKind, beginToken *scanner.Token, endToken *scanner.Token, constKeyword *scanner.Token, hasConstructorName bool)
	HandleNoPrimaryConstructor(kind DeclarationKind, token *scanner.Token, constKeyword *scanner.Token)
	HandleDotShorthandHead(token *scanner.Token)
	HandleDotShorthandContext(token *scanner.Token)
	BeginConstDotShorthand(token *scanner.Token)
	EndConstDotShorthand(token *scanner.Token)
	BeginPrimaryConstructorBody(token *scanner.Token, augmentToken *scanner.Token)
	EndPrimaryConstructorBody(beginToken *scanner.Token, thisToken *scanner.Token, beginInitializers *scanner.Token, endToken *scanner.Token)
	Listener() Listener
	SetListener(v Listener)
	ForwardErrors() bool
	SetForwardErrors(v bool)
}

func (this *forwardingListenerBase) initForwardingListenerBase(listener Listener) {
	this.forwardErrors = true
	this.listener = listener
}

func NewForwardingListener(listener Listener) ForwardingListener {
	this := &forwardingListenerBase{}
	this.initForwardingListenerBase(listener)
	this.selfForwardingListener = this
	return this
}

func (this *forwardingListenerBase) Listener() Listener { return this.listener }

func (this *forwardingListenerBase) SetListener(v Listener) { this.listener = v }

func (this *forwardingListenerBase) ForwardErrors() bool { return this.forwardErrors }

func (this *forwardingListenerBase) SetForwardErrors(v bool) { this.forwardErrors = v }

func (this *forwardingListenerBase) BeginAnonymousMethodInvocation(token *scanner.Token) {
	func() {
		if _t := this.Listener(); _t != nil {
			_t.BeginAnonymousMethodInvocation(token)
		}
	}()
}

func (this *forwardingListenerBase) BeginArguments(token *scanner.Token) {
	func() {
		if _t := this.Listener(); _t != nil {
			_t.BeginArguments(token)
		}
	}()
}

func (this *forwardingListenerBase) BeginAssert(assertKeyword *scanner.Token, kind Assert) {
	func() {
		if _t := this.Listener(); _t != nil {
			_t.BeginAssert(assertKeyword, kind)
		}
	}()
}

func (this *forwardingListenerBase) BeginAwaitExpression(token *scanner.Token) {
	func() {
		if _t := this.Listener(); _t != nil {
			_t.BeginAwaitExpression(token)
		}
	}()
}

func (this *forwardingListenerBase) BeginBinaryExpression(token *scanner.Token) {
	func() {
		if _t := this.Listener(); _t != nil {
			_t.BeginBinaryExpression(token)
		}
	}()
}

func (this *forwardingListenerBase) BeginBinaryPattern(token *scanner.Token) {
	func() {
		if _t := this.Listener(); _t != nil {
			_t.BeginBinaryPattern(token)
		}
	}()
}

func (this *forwardingListenerBase) BeginBlock(token *scanner.Token, blockKind *BlockKind) {
	func() {
		if _t := this.Listener(); _t != nil {
			_t.BeginBlock(token, blockKind)
		}
	}()
}

func (this *forwardingListenerBase) BeginBlockFunctionBody(token *scanner.Token) {
	func() {
		if _t := this.Listener(); _t != nil {
			_t.BeginBlockFunctionBody(token)
		}
	}()
}

func (this *forwardingListenerBase) BeginCascade(token *scanner.Token) {
	func() {
		if _t := this.Listener(); _t != nil {
			_t.BeginCascade(token)
		}
	}()
}

func (this *forwardingListenerBase) BeginCaseExpression(caseKeyword *scanner.Token) {
	func() {
		if _t := this.Listener(); _t != nil {
			_t.BeginCaseExpression(caseKeyword)
		}
	}()
}

func (this *forwardingListenerBase) BeginCatchClause(token *scanner.Token) {
	func() {
		if _t := this.Listener(); _t != nil {
			_t.BeginCatchClause(token)
		}
	}()
}

func (this *forwardingListenerBase) BeginClassDeclaration(begin *scanner.Token, abstractToken *scanner.Token, sealedToken *scanner.Token, baseToken *scanner.Token, interfaceToken *scanner.Token, finalToken *scanner.Token, augmentToken *scanner.Token, mixinToken *scanner.Token, name *scanner.Token) {
	func() {
		if _t := this.Listener(); _t != nil {
			_t.BeginClassDeclaration(begin, abstractToken, sealedToken, baseToken, interfaceToken, finalToken, augmentToken, mixinToken, name)
		}
	}()
}

func (this *forwardingListenerBase) BeginClassOrMixinOrExtensionBody(kind DeclarationKind, token *scanner.Token) {
	func() {
		if _t := this.Listener(); _t != nil {
			_t.BeginClassOrMixinOrExtensionBody(kind, token)
		}
	}()
}

func (this *forwardingListenerBase) BeginClassOrMixinOrNamedMixinApplicationPrelude(token *scanner.Token) {
	func() {
		if _t := this.Listener(); _t != nil {
			_t.BeginClassOrMixinOrNamedMixinApplicationPrelude(token)
		}
	}()
}

func (this *forwardingListenerBase) BeginCombinators(token *scanner.Token) {
	func() {
		if _t := this.Listener(); _t != nil {
			_t.BeginCombinators(token)
		}
	}()
}

func (this *forwardingListenerBase) BeginCompilationUnit(token *scanner.Token) {
	func() {
		if _t := this.Listener(); _t != nil {
			_t.BeginCompilationUnit(token)
		}
	}()
}

func (this *forwardingListenerBase) BeginConditionalExpression(question *scanner.Token) {
	func() {
		if _t := this.Listener(); _t != nil {
			_t.BeginConditionalExpression(question)
		}
	}()
}

func (this *forwardingListenerBase) BeginConditionalUri(ifKeyword *scanner.Token) {
	func() {
		if _t := this.Listener(); _t != nil {
			_t.BeginConditionalUri(ifKeyword)
		}
	}()
}

func (this *forwardingListenerBase) BeginConditionalUris(token *scanner.Token) {
	func() {
		if _t := this.Listener(); _t != nil {
			_t.BeginConditionalUris(token)
		}
	}()
}

func (this *forwardingListenerBase) BeginConstExpression(constKeyword *scanner.Token) {
	func() {
		if _t := this.Listener(); _t != nil {
			_t.BeginConstExpression(constKeyword)
		}
	}()
}

func (this *forwardingListenerBase) BeginConstLiteral(token *scanner.Token) {
	func() {
		if _t := this.Listener(); _t != nil {
			_t.BeginConstLiteral(token)
		}
	}()
}

func (this *forwardingListenerBase) BeginConstructor(declarationKind DeclarationKind, augmentToken *scanner.Token, externalToken *scanner.Token, staticToken *scanner.Token, covariantToken *scanner.Token, varFinalOrConst *scanner.Token, getOrSet *scanner.Token, newToken *scanner.Token, name *scanner.Token, enclosingDeclarationName *string) {
	func() {
		if _t := this.Listener(); _t != nil {
			_t.BeginConstructor(declarationKind, augmentToken, externalToken, staticToken, covariantToken, varFinalOrConst, getOrSet, newToken, name, enclosingDeclarationName)
		}
	}()
}

func (this *forwardingListenerBase) BeginConstructorReference(start *scanner.Token) {
	func() {
		if _t := this.Listener(); _t != nil {
			_t.BeginConstructorReference(start)
		}
	}()
}

func (this *forwardingListenerBase) BeginDoWhileStatement(token *scanner.Token) {
	func() {
		if _t := this.Listener(); _t != nil {
			_t.BeginDoWhileStatement(token)
		}
	}()
}

func (this *forwardingListenerBase) BeginDoWhileStatementBody(token *scanner.Token) {
	func() {
		if _t := this.Listener(); _t != nil {
			_t.BeginDoWhileStatementBody(token)
		}
	}()
}

func (this *forwardingListenerBase) BeginElseStatement(token *scanner.Token) {
	func() {
		if _t := this.Listener(); _t != nil {
			_t.BeginElseStatement(token)
		}
	}()
}

func (this *forwardingListenerBase) BeginEnumDeclaration(beginToken *scanner.Token, augmentToken *scanner.Token, enumKeyword *scanner.Token, name *scanner.Token) {
	func() {
		if _t := this.Listener(); _t != nil {
			_t.BeginEnumDeclaration(beginToken, augmentToken, enumKeyword, name)
		}
	}()
}

func (this *forwardingListenerBase) BeginEnumDeclarationPrelude(enumKeyword *scanner.Token) {
	func() {
		if _t := this.Listener(); _t != nil {
			_t.BeginEnumDeclarationPrelude(enumKeyword)
		}
	}()
}

func (this *forwardingListenerBase) BeginExport(token *scanner.Token) {
	func() {
		if _t := this.Listener(); _t != nil {
			_t.BeginExport(token)
		}
	}()
}

func (this *forwardingListenerBase) BeginUncategorizedTopLevelDeclaration(token *scanner.Token) {
	func() {
		if _t := this.Listener(); _t != nil {
			_t.BeginUncategorizedTopLevelDeclaration(token)
		}
	}()
}

func (this *forwardingListenerBase) BeginExtensionDeclarationPrelude(extensionKeyword *scanner.Token) {
	func() {
		if _t := this.Listener(); _t != nil {
			_t.BeginExtensionDeclarationPrelude(extensionKeyword)
		}
	}()
}

func (this *forwardingListenerBase) BeginExtensionDeclaration(augmentToken *scanner.Token, extensionKeyword *scanner.Token, name *scanner.Token) {
	func() {
		if _t := this.Listener(); _t != nil {
			_t.BeginExtensionDeclaration(augmentToken, extensionKeyword, name)
		}
	}()
}

func (this *forwardingListenerBase) BeginFactory(declarationKind DeclarationKind, lastConsumed *scanner.Token, augmentToken *scanner.Token, externalToken *scanner.Token, constToken *scanner.Token) {
	func() {
		if _t := this.Listener(); _t != nil {
			_t.BeginFactory(declarationKind, lastConsumed, augmentToken, externalToken, constToken)
		}
	}()
}

func (this *forwardingListenerBase) BeginFieldInitializer(token *scanner.Token) {
	func() {
		if _t := this.Listener(); _t != nil {
			_t.BeginFieldInitializer(token)
		}
	}()
}

func (this *forwardingListenerBase) BeginForControlFlow(awaitToken *scanner.Token, forToken *scanner.Token) {
	func() {
		if _t := this.Listener(); _t != nil {
			_t.BeginForControlFlow(awaitToken, forToken)
		}
	}()
}

func (this *forwardingListenerBase) BeginForInBody(token *scanner.Token) {
	func() {
		if _t := this.Listener(); _t != nil {
			_t.BeginForInBody(token)
		}
	}()
}

func (this *forwardingListenerBase) BeginForInExpression(token *scanner.Token) {
	func() {
		if _t := this.Listener(); _t != nil {
			_t.BeginForInExpression(token)
		}
	}()
}

func (this *forwardingListenerBase) BeginFormalParameter(token *scanner.Token, kind MemberKind, requiredToken *scanner.Token, covariantToken *scanner.Token, varFinalOrConst *scanner.Token) {
	func() {
		if _t := this.Listener(); _t != nil {
			_t.BeginFormalParameter(token, kind, requiredToken, covariantToken, varFinalOrConst)
		}
	}()
}

func (this *forwardingListenerBase) BeginFormalParameterDefaultValueExpression() {
	func() {
		if _t := this.Listener(); _t != nil {
			_t.BeginFormalParameterDefaultValueExpression()
		}
	}()
}

func (this *forwardingListenerBase) BeginFormalParameters(token *scanner.Token, kind MemberKind) {
	func() {
		if _t := this.Listener(); _t != nil {
			_t.BeginFormalParameters(token, kind)
		}
	}()
}

func (this *forwardingListenerBase) BeginForStatement(token *scanner.Token) {
	func() {
		if _t := this.Listener(); _t != nil {
			_t.BeginForStatement(token)
		}
	}()
}

func (this *forwardingListenerBase) BeginForStatementBody(token *scanner.Token) {
	func() {
		if _t := this.Listener(); _t != nil {
			_t.BeginForStatementBody(token)
		}
	}()
}

func (this *forwardingListenerBase) BeginFunctionExpression(token *scanner.Token) {
	func() {
		if _t := this.Listener(); _t != nil {
			_t.BeginFunctionExpression(token)
		}
	}()
}

func (this *forwardingListenerBase) BeginFunctionName(token *scanner.Token) {
	func() {
		if _t := this.Listener(); _t != nil {
			_t.BeginFunctionName(token)
		}
	}()
}

func (this *forwardingListenerBase) BeginRecordType(leftBracket *scanner.Token) {
	func() {
		if _t := this.Listener(); _t != nil {
			_t.BeginRecordType(leftBracket)
		}
	}()
}

func (this *forwardingListenerBase) EndRecordType(leftBracket *scanner.Token, questionMark *scanner.Token, count int, hasNamedFields bool) {
	func() {
		if _t := this.Listener(); _t != nil {
			_t.EndRecordType(leftBracket, questionMark, count, hasNamedFields)
		}
	}()
}

func (this *forwardingListenerBase) BeginRecordTypeEntry() {
	func() {
		if _t := this.Listener(); _t != nil {
			_t.BeginRecordTypeEntry()
		}
	}()
}

func (this *forwardingListenerBase) EndRecordTypeEntry() {
	func() {
		if _t := this.Listener(); _t != nil {
			_t.EndRecordTypeEntry()
		}
	}()
}

func (this *forwardingListenerBase) BeginRecordTypeNamedFields(leftBracket *scanner.Token) {
	func() {
		if _t := this.Listener(); _t != nil {
			_t.BeginRecordTypeNamedFields(leftBracket)
		}
	}()
}

func (this *forwardingListenerBase) EndRecordTypeNamedFields(count int, leftBracket *scanner.Token) {
	func() {
		if _t := this.Listener(); _t != nil {
			_t.EndRecordTypeNamedFields(count, leftBracket)
		}
	}()
}

func (this *forwardingListenerBase) BeginFunctionType(beginToken *scanner.Token) {
	func() {
		if _t := this.Listener(); _t != nil {
			_t.BeginFunctionType(beginToken)
		}
	}()
}

func (this *forwardingListenerBase) BeginTypedef(token *scanner.Token) {
	func() {
		if _t := this.Listener(); _t != nil {
			_t.BeginTypedef(token)
		}
	}()
}

func (this *forwardingListenerBase) BeginFunctionTypedFormalParameter(token *scanner.Token) {
	func() {
		if _t := this.Listener(); _t != nil {
			_t.BeginFunctionTypedFormalParameter(token)
		}
	}()
}

func (this *forwardingListenerBase) BeginHide(hideKeyword *scanner.Token) {
	func() {
		if _t := this.Listener(); _t != nil {
			_t.BeginHide(hideKeyword)
		}
	}()
}

func (this *forwardingListenerBase) BeginIfControlFlow(ifToken *scanner.Token) {
	func() {
		if _t := this.Listener(); _t != nil {
			_t.BeginIfControlFlow(ifToken)
		}
	}()
}

func (this *forwardingListenerBase) BeginIfStatement(token *scanner.Token) {
	func() {
		if _t := this.Listener(); _t != nil {
			_t.BeginIfStatement(token)
		}
	}()
}

func (this *forwardingListenerBase) BeginImplicitCreationExpression(token *scanner.Token) {
	func() {
		if _t := this.Listener(); _t != nil {
			_t.BeginImplicitCreationExpression(token)
		}
	}()
}

func (this *forwardingListenerBase) BeginImport(importKeyword *scanner.Token) {
	func() {
		if _t := this.Listener(); _t != nil {
			_t.BeginImport(importKeyword)
		}
	}()
}

func (this *forwardingListenerBase) BeginInitializedIdentifier(token *scanner.Token) {
	func() {
		if _t := this.Listener(); _t != nil {
			_t.BeginInitializedIdentifier(token)
		}
	}()
}

func (this *forwardingListenerBase) BeginInitializer(token *scanner.Token) {
	func() {
		if _t := this.Listener(); _t != nil {
			_t.BeginInitializer(token)
		}
	}()
}

func (this *forwardingListenerBase) BeginInitializers(token *scanner.Token) {
	func() {
		if _t := this.Listener(); _t != nil {
			_t.BeginInitializers(token)
		}
	}()
}

func (this *forwardingListenerBase) BeginLabeledStatement(token *scanner.Token, labelCount int) {
	func() {
		if _t := this.Listener(); _t != nil {
			_t.BeginLabeledStatement(token, labelCount)
		}
	}()
}

func (this *forwardingListenerBase) BeginLibraryAugmentation(augmentKeyword *scanner.Token, libraryKeyword *scanner.Token) {
	func() {
		if _t := this.Listener(); _t != nil {
			_t.BeginLibraryAugmentation(augmentKeyword, libraryKeyword)
		}
	}()
}

func (this *forwardingListenerBase) EndLibraryAugmentation(augmentKeyword *scanner.Token, libraryKeyword *scanner.Token, semicolon *scanner.Token) {
	func() {
		if _t := this.Listener(); _t != nil {
			_t.EndLibraryAugmentation(augmentKeyword, libraryKeyword, semicolon)
		}
	}()
}

func (this *forwardingListenerBase) BeginLibraryName(token *scanner.Token) {
	func() {
		if _t := this.Listener(); _t != nil {
			_t.BeginLibraryName(token)
		}
	}()
}

func (this *forwardingListenerBase) BeginLiteralString(token *scanner.Token) {
	func() {
		if _t := this.Listener(); _t != nil {
			_t.BeginLiteralString(token)
		}
	}()
}

func (this *forwardingListenerBase) BeginLiteralSymbol(token *scanner.Token) {
	func() {
		if _t := this.Listener(); _t != nil {
			_t.BeginLiteralSymbol(token)
		}
	}()
}

func (this *forwardingListenerBase) BeginLocalFunctionDeclaration(token *scanner.Token) {
	func() {
		if _t := this.Listener(); _t != nil {
			_t.BeginLocalFunctionDeclaration(token)
		}
	}()
}

func (this *forwardingListenerBase) BeginMember() {
	func() {
		if _t := this.Listener(); _t != nil {
			_t.BeginMember()
		}
	}()
}

func (this *forwardingListenerBase) BeginMetadata(token *scanner.Token) {
	func() {
		if _t := this.Listener(); _t != nil {
			_t.BeginMetadata(token)
		}
	}()
}

func (this *forwardingListenerBase) BeginMetadataStar(token *scanner.Token) {
	func() {
		if _t := this.Listener(); _t != nil {
			_t.BeginMetadataStar(token)
		}
	}()
}

func (this *forwardingListenerBase) BeginMethod(declarationKind DeclarationKind, augmentToken *scanner.Token, externalToken *scanner.Token, staticToken *scanner.Token, covariantToken *scanner.Token, varFinalOrConst *scanner.Token, getOrSet *scanner.Token, name *scanner.Token, enclosingDeclarationName *string) {
	func() {
		if _t := this.Listener(); _t != nil {
			_t.BeginMethod(declarationKind, augmentToken, externalToken, staticToken, covariantToken, varFinalOrConst, getOrSet, name, enclosingDeclarationName)
		}
	}()
}

func (this *forwardingListenerBase) BeginMixinDeclaration(beginToken *scanner.Token, augmentToken *scanner.Token, baseToken *scanner.Token, mixinKeyword *scanner.Token, name *scanner.Token) {
	func() {
		if _t := this.Listener(); _t != nil {
			_t.BeginMixinDeclaration(beginToken, augmentToken, baseToken, mixinKeyword, name)
		}
	}()
}

func (this *forwardingListenerBase) BeginNamedFunctionExpression(token *scanner.Token) {
	func() {
		if _t := this.Listener(); _t != nil {
			_t.BeginNamedFunctionExpression(token)
		}
	}()
}

func (this *forwardingListenerBase) BeginNamedMixinApplication(beginToken *scanner.Token, abstractToken *scanner.Token, sealedToken *scanner.Token, baseToken *scanner.Token, interfaceToken *scanner.Token, finalToken *scanner.Token, augmentToken *scanner.Token, mixinToken *scanner.Token, name *scanner.Token) {
	func() {
		if _t := this.Listener(); _t != nil {
			_t.BeginNamedMixinApplication(beginToken, abstractToken, sealedToken, baseToken, interfaceToken, finalToken, augmentToken, mixinToken, name)
		}
	}()
}

func (this *forwardingListenerBase) BeginNewExpression(token *scanner.Token) {
	func() {
		if _t := this.Listener(); _t != nil {
			_t.BeginNewExpression(token)
		}
	}()
}

func (this *forwardingListenerBase) BeginOptionalFormalParameters(token *scanner.Token) {
	func() {
		if _t := this.Listener(); _t != nil {
			_t.BeginOptionalFormalParameters(token)
		}
	}()
}

func (this *forwardingListenerBase) BeginPart(token *scanner.Token) {
	func() {
		if _t := this.Listener(); _t != nil {
			_t.BeginPart(token)
		}
	}()
}

func (this *forwardingListenerBase) BeginPartOf(token *scanner.Token) {
	func() {
		if _t := this.Listener(); _t != nil {
			_t.BeginPartOf(token)
		}
	}()
}

func (this *forwardingListenerBase) BeginRedirectingFactoryBody(token *scanner.Token) {
	func() {
		if _t := this.Listener(); _t != nil {
			_t.BeginRedirectingFactoryBody(token)
		}
	}()
}

func (this *forwardingListenerBase) BeginRethrowStatement(token *scanner.Token) {
	func() {
		if _t := this.Listener(); _t != nil {
			_t.BeginRethrowStatement(token)
		}
	}()
}

func (this *forwardingListenerBase) BeginReturnStatement(token *scanner.Token) {
	func() {
		if _t := this.Listener(); _t != nil {
			_t.BeginReturnStatement(token)
		}
	}()
}

func (this *forwardingListenerBase) BeginShow(showKeyword *scanner.Token) {
	func() {
		if _t := this.Listener(); _t != nil {
			_t.BeginShow(showKeyword)
		}
	}()
}

func (this *forwardingListenerBase) BeginSwitchBlock(token *scanner.Token) {
	func() {
		if _t := this.Listener(); _t != nil {
			_t.BeginSwitchBlock(token)
		}
	}()
}

func (this *forwardingListenerBase) BeginSwitchExpressionBlock(token *scanner.Token) {
	func() {
		if _t := this.Listener(); _t != nil {
			_t.BeginSwitchExpressionBlock(token)
		}
	}()
}

func (this *forwardingListenerBase) BeginSwitchCase(labelCount int, expressionCount int, beginToken *scanner.Token) {
	func() {
		if _t := this.Listener(); _t != nil {
			_t.BeginSwitchCase(labelCount, expressionCount, beginToken)
		}
	}()
}

func (this *forwardingListenerBase) BeginSwitchExpressionCase() {
	func() {
		if _t := this.Listener(); _t != nil {
			_t.BeginSwitchExpressionCase()
		}
	}()
}

func (this *forwardingListenerBase) BeginSwitchStatement(token *scanner.Token) {
	func() {
		if _t := this.Listener(); _t != nil {
			_t.BeginSwitchStatement(token)
		}
	}()
}

func (this *forwardingListenerBase) BeginSwitchExpression(token *scanner.Token) {
	func() {
		if _t := this.Listener(); _t != nil {
			_t.BeginSwitchExpression(token)
		}
	}()
}

func (this *forwardingListenerBase) HandleThenControlFlow(token *scanner.Token) {
	func() {
		if _t := this.Listener(); _t != nil {
			_t.HandleThenControlFlow(token)
		}
	}()
}

func (this *forwardingListenerBase) BeginThenStatement(token *scanner.Token) {
	func() {
		if _t := this.Listener(); _t != nil {
			_t.BeginThenStatement(token)
		}
	}()
}

func (this *forwardingListenerBase) BeginTopLevelMember(token *scanner.Token) {
	func() {
		if _t := this.Listener(); _t != nil {
			_t.BeginTopLevelMember(token)
		}
	}()
}

func (this *forwardingListenerBase) BeginTopLevelMethod(lastConsumed *scanner.Token, augmentToken *scanner.Token, externalToken *scanner.Token) {
	func() {
		if _t := this.Listener(); _t != nil {
			_t.BeginTopLevelMethod(lastConsumed, augmentToken, externalToken)
		}
	}()
}

func (this *forwardingListenerBase) BeginTryStatement(token *scanner.Token) {
	func() {
		if _t := this.Listener(); _t != nil {
			_t.BeginTryStatement(token)
		}
	}()
}

func (this *forwardingListenerBase) BeginTypeArguments(token *scanner.Token) {
	func() {
		if _t := this.Listener(); _t != nil {
			_t.BeginTypeArguments(token)
		}
	}()
}

func (this *forwardingListenerBase) BeginTypeList(token *scanner.Token) {
	func() {
		if _t := this.Listener(); _t != nil {
			_t.BeginTypeList(token)
		}
	}()
}

func (this *forwardingListenerBase) BeginTypeVariable(token *scanner.Token) {
	func() {
		if _t := this.Listener(); _t != nil {
			_t.BeginTypeVariable(token)
		}
	}()
}

func (this *forwardingListenerBase) BeginTypeVariables(token *scanner.Token) {
	func() {
		if _t := this.Listener(); _t != nil {
			_t.BeginTypeVariables(token)
		}
	}()
}

func (this *forwardingListenerBase) BeginVariableInitializer(token *scanner.Token) {
	func() {
		if _t := this.Listener(); _t != nil {
			_t.BeginVariableInitializer(token)
		}
	}()
}

func (this *forwardingListenerBase) BeginVariablesDeclaration(token *scanner.Token, lateToken *scanner.Token, varFinalOrConst *scanner.Token) {
	func() {
		if _t := this.Listener(); _t != nil {
			_t.BeginVariablesDeclaration(token, lateToken, varFinalOrConst)
		}
	}()
}

func (this *forwardingListenerBase) BeginWhileStatement(token *scanner.Token) {
	func() {
		if _t := this.Listener(); _t != nil {
			_t.BeginWhileStatement(token)
		}
	}()
}

func (this *forwardingListenerBase) BeginWhileStatementBody(token *scanner.Token) {
	func() {
		if _t := this.Listener(); _t != nil {
			_t.BeginWhileStatementBody(token)
		}
	}()
}

func (this *forwardingListenerBase) BeginYieldStatement(token *scanner.Token) {
	func() {
		if _t := this.Listener(); _t != nil {
			_t.BeginYieldStatement(token)
		}
	}()
}

func (this *forwardingListenerBase) EndArguments(count int, beginToken *scanner.Token, endToken *scanner.Token) {
	func() {
		if _t := this.Listener(); _t != nil {
			_t.EndArguments(count, beginToken, endToken)
		}
	}()
}

func (this *forwardingListenerBase) HandleObjectPatternFields(count int, beginToken *scanner.Token, endToken *scanner.Token) {
	func() {
		if _t := this.Listener(); _t != nil {
			_t.HandleObjectPatternFields(count, beginToken, endToken)
		}
	}()
}

func (this *forwardingListenerBase) EndAssert(assertKeyword *scanner.Token, kind Assert, leftParenthesis *scanner.Token, commaToken *scanner.Token, endToken *scanner.Token) {
	func() {
		if _t := this.Listener(); _t != nil {
			_t.EndAssert(assertKeyword, kind, leftParenthesis, commaToken, endToken)
		}
	}()
}

func (this *forwardingListenerBase) EndAwaitExpression(beginToken *scanner.Token, endToken *scanner.Token) {
	func() {
		if _t := this.Listener(); _t != nil {
			_t.EndAwaitExpression(beginToken, endToken)
		}
	}()
}

func (this *forwardingListenerBase) EndBinaryExpression(token *scanner.Token, endToken *scanner.Token) {
	func() {
		if _t := this.Listener(); _t != nil {
			_t.EndBinaryExpression(token, endToken)
		}
	}()
}

func (this *forwardingListenerBase) EndBinaryPattern(operatorToken *scanner.Token) {
	func() {
		if _t := this.Listener(); _t != nil {
			_t.EndBinaryPattern(operatorToken)
		}
	}()
}

func (this *forwardingListenerBase) HandleDotAccess(token *scanner.Token, endToken *scanner.Token, isNullAware bool) {
	func() {
		if _t := this.Listener(); _t != nil {
			_t.HandleDotAccess(token, endToken, isNullAware)
		}
	}()
}

func (this *forwardingListenerBase) HandleCascadeAccess(token *scanner.Token, endToken *scanner.Token, isNullAware bool) {
	func() {
		if _t := this.Listener(); _t != nil {
			_t.HandleCascadeAccess(token, endToken, isNullAware)
		}
	}()
}

func (this *forwardingListenerBase) HandleCascadeExpressionEnd(sectionCount int) {
	func() {
		if _t := this.Listener(); _t != nil {
			_t.HandleCascadeExpressionEnd(sectionCount)
		}
	}()
}

func (this *forwardingListenerBase) EndBlock(count int, beginToken *scanner.Token, endToken *scanner.Token, blockKind *BlockKind) {
	func() {
		if _t := this.Listener(); _t != nil {
			_t.EndBlock(count, beginToken, endToken, blockKind)
		}
	}()
}

func (this *forwardingListenerBase) EndBlockFunctionBody(count int, beginToken *scanner.Token, endToken *scanner.Token) {
	func() {
		if _t := this.Listener(); _t != nil {
			_t.EndBlockFunctionBody(count, beginToken, endToken)
		}
	}()
}

func (this *forwardingListenerBase) EndCascade() {
	func() {
		if _t := this.Listener(); _t != nil {
			_t.EndCascade()
		}
	}()
}

func (this *forwardingListenerBase) EndCaseExpression(caseKeyword *scanner.Token, when *scanner.Token, colon *scanner.Token) {
	func() {
		if _t := this.Listener(); _t != nil {
			_t.EndCaseExpression(caseKeyword, when, colon)
		}
	}()
}

func (this *forwardingListenerBase) EndCatchClause(token *scanner.Token) {
	func() {
		if _t := this.Listener(); _t != nil {
			_t.EndCatchClause(token)
		}
	}()
}

func (this *forwardingListenerBase) EndConstructor(kind DeclarationKind, beginToken *scanner.Token, newToken *scanner.Token, beginParam *scanner.Token, beginInitializers *scanner.Token, endToken *scanner.Token) {
	func() {
		if _t := this.Listener(); _t != nil {
			_t.EndConstructor(kind, beginToken, newToken, beginParam, beginInitializers, endToken)
		}
	}()
}

func (this *forwardingListenerBase) EndClassDeclaration(beginToken *scanner.Token, endToken *scanner.Token) {
	func() {
		if _t := this.Listener(); _t != nil {
			_t.EndClassDeclaration(beginToken, endToken)
		}
	}()
}

func (this *forwardingListenerBase) EndFactory(kind DeclarationKind, beginToken *scanner.Token, factoryKeyword *scanner.Token, endToken *scanner.Token) {
	func() {
		if _t := this.Listener(); _t != nil {
			_t.EndFactory(kind, beginToken, factoryKeyword, endToken)
		}
	}()
}

func (this *forwardingListenerBase) EndFields(kind DeclarationKind, abstractToken *scanner.Token, augmentToken *scanner.Token, externalToken *scanner.Token, staticToken *scanner.Token, covariantToken *scanner.Token, lateToken *scanner.Token, varFinalOrConst *scanner.Token, count int, beginToken *scanner.Token, endToken *scanner.Token) {
	func() {
		if _t := this.Listener(); _t != nil {
			_t.EndFields(kind, abstractToken, augmentToken, externalToken, staticToken, covariantToken, lateToken, varFinalOrConst, count, beginToken, endToken)
		}
	}()
}

func (this *forwardingListenerBase) EndMethod(kind DeclarationKind, getOrSet *scanner.Token, beginToken *scanner.Token, beginParam *scanner.Token, beginInitializers *scanner.Token, endToken *scanner.Token) {
	func() {
		if _t := this.Listener(); _t != nil {
			_t.EndMethod(kind, getOrSet, beginToken, beginParam, beginInitializers, endToken)
		}
	}()
}

func (this *forwardingListenerBase) EndClassOrMixinOrExtensionBody(kind DeclarationKind, memberCount int, beginToken *scanner.Token, endToken *scanner.Token) {
	func() {
		if _t := this.Listener(); _t != nil {
			_t.EndClassOrMixinOrExtensionBody(kind, memberCount, beginToken, endToken)
		}
	}()
}

func (this *forwardingListenerBase) EndCombinators(count int) {
	func() {
		if _t := this.Listener(); _t != nil {
			_t.EndCombinators(count)
		}
	}()
}

func (this *forwardingListenerBase) EndCompilationUnit(count int, token *scanner.Token) {
	func() {
		if _t := this.Listener(); _t != nil {
			_t.EndCompilationUnit(count, token)
		}
	}()
}

func (this *forwardingListenerBase) EndConditionalExpression(question *scanner.Token, colon *scanner.Token, endToken *scanner.Token) {
	func() {
		if _t := this.Listener(); _t != nil {
			_t.EndConditionalExpression(question, colon, endToken)
		}
	}()
}

func (this *forwardingListenerBase) EndConditionalUri(ifKeyword *scanner.Token, leftParen *scanner.Token, equalSign *scanner.Token) {
	func() {
		if _t := this.Listener(); _t != nil {
			_t.EndConditionalUri(ifKeyword, leftParen, equalSign)
		}
	}()
}

func (this *forwardingListenerBase) EndConditionalUris(count int) {
	func() {
		if _t := this.Listener(); _t != nil {
			_t.EndConditionalUris(count)
		}
	}()
}

func (this *forwardingListenerBase) EndConstExpression(token *scanner.Token) {
	func() {
		if _t := this.Listener(); _t != nil {
			_t.EndConstExpression(token)
		}
	}()
}

func (this *forwardingListenerBase) EndConstLiteral(endToken *scanner.Token) {
	func() {
		if _t := this.Listener(); _t != nil {
			_t.EndConstLiteral(endToken)
		}
	}()
}

func (this *forwardingListenerBase) EndConstructorReference(start *scanner.Token, periodBeforeName *scanner.Token, endToken *scanner.Token, constructorReferenceContext ConstructorReferenceContext) {
	func() {
		if _t := this.Listener(); _t != nil {
			_t.EndConstructorReference(start, periodBeforeName, endToken, constructorReferenceContext)
		}
	}()
}

func (this *forwardingListenerBase) EndDoWhileStatement(doKeyword *scanner.Token, whileKeyword *scanner.Token, endToken *scanner.Token) {
	func() {
		if _t := this.Listener(); _t != nil {
			_t.EndDoWhileStatement(doKeyword, whileKeyword, endToken)
		}
	}()
}

func (this *forwardingListenerBase) EndDoWhileStatementBody(token *scanner.Token) {
	func() {
		if _t := this.Listener(); _t != nil {
			_t.EndDoWhileStatementBody(token)
		}
	}()
}

func (this *forwardingListenerBase) EndElseStatement(beginToken *scanner.Token, endToken *scanner.Token) {
	func() {
		if _t := this.Listener(); _t != nil {
			_t.EndElseStatement(beginToken, endToken)
		}
	}()
}

func (this *forwardingListenerBase) EndEnumDeclaration(beginToken *scanner.Token, enumKeyword *scanner.Token, leftBrace *scanner.Token, memberCount int, endToken *scanner.Token) {
	func() {
		if _t := this.Listener(); _t != nil {
			_t.EndEnumDeclaration(beginToken, enumKeyword, leftBrace, memberCount, endToken)
		}
	}()
}

func (this *forwardingListenerBase) HandleEnumElement(beginToken *scanner.Token, augmentToken *scanner.Token) {
	func() {
		if _t := this.Listener(); _t != nil {
			_t.HandleEnumElement(beginToken, augmentToken)
		}
	}()
}

func (this *forwardingListenerBase) HandleEnumElements(elementsEndToken *scanner.Token, elementsCount int) {
	func() {
		if _t := this.Listener(); _t != nil {
			_t.HandleEnumElements(elementsEndToken, elementsCount)
		}
	}()
}

func (this *forwardingListenerBase) HandleEnumHeader(augmentToken *scanner.Token, enumKeyword *scanner.Token, leftBrace *scanner.Token) {
	func() {
		if _t := this.Listener(); _t != nil {
			_t.HandleEnumHeader(augmentToken, enumKeyword, leftBrace)
		}
	}()
}

func (this *forwardingListenerBase) BeginEnumBody(token *scanner.Token) {
	func() {
		if _t := this.Listener(); _t != nil {
			_t.BeginEnumBody(token)
		}
	}()
}

func (this *forwardingListenerBase) EndEnumBody(beginToken *scanner.Token, endToken *scanner.Token) {
	func() {
		if _t := this.Listener(); _t != nil {
			_t.EndEnumBody(beginToken, endToken)
		}
	}()
}

func (this *forwardingListenerBase) EndExport(exportKeyword *scanner.Token, semicolon *scanner.Token) {
	func() {
		if _t := this.Listener(); _t != nil {
			_t.EndExport(exportKeyword, semicolon)
		}
	}()
}

func (this *forwardingListenerBase) EndExtensionDeclaration(beginToken *scanner.Token, extensionKeyword *scanner.Token, onKeyword *scanner.Token, endToken *scanner.Token) {
	func() {
		if _t := this.Listener(); _t != nil {
			_t.EndExtensionDeclaration(beginToken, extensionKeyword, onKeyword, endToken)
		}
	}()
}

func (this *forwardingListenerBase) EndFieldInitializer(assignment *scanner.Token, endToken *scanner.Token) {
	func() {
		if _t := this.Listener(); _t != nil {
			_t.EndFieldInitializer(assignment, endToken)
		}
	}()
}

func (this *forwardingListenerBase) EndForControlFlow(token *scanner.Token) {
	func() {
		if _t := this.Listener(); _t != nil {
			_t.EndForControlFlow(token)
		}
	}()
}

func (this *forwardingListenerBase) EndForIn(endToken *scanner.Token) {
	func() {
		if _t := this.Listener(); _t != nil {
			_t.EndForIn(endToken)
		}
	}()
}

func (this *forwardingListenerBase) EndForInBody(endToken *scanner.Token) {
	func() {
		if _t := this.Listener(); _t != nil {
			_t.EndForInBody(endToken)
		}
	}()
}

func (this *forwardingListenerBase) EndForInControlFlow(token *scanner.Token) {
	func() {
		if _t := this.Listener(); _t != nil {
			_t.EndForInControlFlow(token)
		}
	}()
}

func (this *forwardingListenerBase) EndForInExpression(token *scanner.Token) {
	func() {
		if _t := this.Listener(); _t != nil {
			_t.EndForInExpression(token)
		}
	}()
}

func (this *forwardingListenerBase) EndFormalParameter(varOrFinal *scanner.Token, thisKeyword *scanner.Token, superKeyword *scanner.Token, periodAfterThisOrSuper *scanner.Token, nameToken *scanner.Token, initializerStart *scanner.Token, initializerEnd *scanner.Token, kind FormalParameterKind, memberKind MemberKind) {
	func() {
		if _t := this.Listener(); _t != nil {
			_t.EndFormalParameter(varOrFinal, thisKeyword, superKeyword, periodAfterThisOrSuper, nameToken, initializerStart, initializerEnd, kind, memberKind)
		}
	}()
}

func (this *forwardingListenerBase) EndFormalParameterDefaultValueExpression() {
	func() {
		if _t := this.Listener(); _t != nil {
			_t.EndFormalParameterDefaultValueExpression()
		}
	}()
}

func (this *forwardingListenerBase) EndFormalParameters(count int, beginToken *scanner.Token, endToken *scanner.Token, kind MemberKind) {
	func() {
		if _t := this.Listener(); _t != nil {
			_t.EndFormalParameters(count, beginToken, endToken, kind)
		}
	}()
}

func (this *forwardingListenerBase) EndForStatement(endToken *scanner.Token) {
	func() {
		if _t := this.Listener(); _t != nil {
			_t.EndForStatement(endToken)
		}
	}()
}

func (this *forwardingListenerBase) EndForStatementBody(endToken *scanner.Token) {
	func() {
		if _t := this.Listener(); _t != nil {
			_t.EndForStatementBody(endToken)
		}
	}()
}

func (this *forwardingListenerBase) EndFunctionExpression(beginToken *scanner.Token, endToken *scanner.Token) {
	func() {
		if _t := this.Listener(); _t != nil {
			_t.EndFunctionExpression(beginToken, endToken)
		}
	}()
}

func (this *forwardingListenerBase) EndFunctionName(beginToken *scanner.Token, token *scanner.Token, isFunctionExpression bool) {
	func() {
		if _t := this.Listener(); _t != nil {
			_t.EndFunctionName(beginToken, token, isFunctionExpression)
		}
	}()
}

func (this *forwardingListenerBase) EndFunctionType(functionToken *scanner.Token, questionMark *scanner.Token) {
	func() {
		if _t := this.Listener(); _t != nil {
			_t.EndFunctionType(functionToken, questionMark)
		}
	}()
}

func (this *forwardingListenerBase) EndTypedef(augmentToken *scanner.Token, typedefKeyword *scanner.Token, equals *scanner.Token, endToken *scanner.Token) {
	func() {
		if _t := this.Listener(); _t != nil {
			_t.EndTypedef(augmentToken, typedefKeyword, equals, endToken)
		}
	}()
}

func (this *forwardingListenerBase) EndFunctionTypedFormalParameter(nameToken *scanner.Token, question *scanner.Token) {
	func() {
		if _t := this.Listener(); _t != nil {
			_t.EndFunctionTypedFormalParameter(nameToken, question)
		}
	}()
}

func (this *forwardingListenerBase) HandleTypeArgumentApplication(openAngleBracket *scanner.Token) {
	func() {
		if _t := this.Listener(); _t != nil {
			_t.HandleTypeArgumentApplication(openAngleBracket)
		}
	}()
}

func (this *forwardingListenerBase) EndHide(hideKeyword *scanner.Token) {
	func() {
		if _t := this.Listener(); _t != nil {
			_t.EndHide(hideKeyword)
		}
	}()
}

func (this *forwardingListenerBase) EndIfControlFlow(token *scanner.Token) {
	func() {
		if _t := this.Listener(); _t != nil {
			_t.EndIfControlFlow(token)
		}
	}()
}

func (this *forwardingListenerBase) EndIfElseControlFlow(token *scanner.Token) {
	func() {
		if _t := this.Listener(); _t != nil {
			_t.EndIfElseControlFlow(token)
		}
	}()
}

func (this *forwardingListenerBase) EndIfStatement(ifToken *scanner.Token, elseToken *scanner.Token, endToken *scanner.Token) {
	func() {
		if _t := this.Listener(); _t != nil {
			_t.EndIfStatement(ifToken, elseToken, endToken)
		}
	}()
}

func (this *forwardingListenerBase) EndImplicitCreationExpression(token *scanner.Token, openAngleBracket *scanner.Token) {
	func() {
		if _t := this.Listener(); _t != nil {
			_t.EndImplicitCreationExpression(token, openAngleBracket)
		}
	}()
}

func (this *forwardingListenerBase) EndImport(importKeyword *scanner.Token, semicolon *scanner.Token) {
	func() {
		if _t := this.Listener(); _t != nil {
			_t.EndImport(importKeyword, semicolon)
		}
	}()
}

func (this *forwardingListenerBase) EndInitializedIdentifier(nameToken *scanner.Token) {
	func() {
		if _t := this.Listener(); _t != nil {
			_t.EndInitializedIdentifier(nameToken)
		}
	}()
}

func (this *forwardingListenerBase) EndInitializer(endToken *scanner.Token) {
	func() {
		if _t := this.Listener(); _t != nil {
			_t.EndInitializer(endToken)
		}
	}()
}

func (this *forwardingListenerBase) EndInitializers(count int, beginToken *scanner.Token, endToken *scanner.Token) {
	func() {
		if _t := this.Listener(); _t != nil {
			_t.EndInitializers(count, beginToken, endToken)
		}
	}()
}

func (this *forwardingListenerBase) EndInvalidAwaitExpression(beginToken *scanner.Token, endToken *scanner.Token, errorCode *diag.Message) {
	func() {
		if _t := this.Listener(); _t != nil {
			_t.EndInvalidAwaitExpression(beginToken, endToken, errorCode)
		}
	}()
}

func (this *forwardingListenerBase) EndInvalidYieldStatement(beginToken *scanner.Token, starToken *scanner.Token, endToken *scanner.Token, errorCode *diag.Message) {
	func() {
		if _t := this.Listener(); _t != nil {
			_t.EndInvalidYieldStatement(beginToken, starToken, endToken, errorCode)
		}
	}()
}

func (this *forwardingListenerBase) EndLabeledStatement(labelCount int) {
	func() {
		if _t := this.Listener(); _t != nil {
			_t.EndLabeledStatement(labelCount)
		}
	}()
}

func (this *forwardingListenerBase) EndLibraryName(libraryKeyword *scanner.Token, semicolon *scanner.Token, hasName bool) {
	func() {
		if _t := this.Listener(); _t != nil {
			_t.EndLibraryName(libraryKeyword, semicolon, hasName)
		}
	}()
}

func (this *forwardingListenerBase) EndLiteralString(interpolationCount int, endToken *scanner.Token) {
	func() {
		if _t := this.Listener(); _t != nil {
			_t.EndLiteralString(interpolationCount, endToken)
		}
	}()
}

func (this *forwardingListenerBase) EndLiteralSymbol(hashToken *scanner.Token, identifierCount int) {
	func() {
		if _t := this.Listener(); _t != nil {
			_t.EndLiteralSymbol(hashToken, identifierCount)
		}
	}()
}

func (this *forwardingListenerBase) EndLocalFunctionDeclaration(endToken *scanner.Token) {
	func() {
		if _t := this.Listener(); _t != nil {
			_t.EndLocalFunctionDeclaration(endToken)
		}
	}()
}

func (this *forwardingListenerBase) EndMember() {
	func() {
		if _t := this.Listener(); _t != nil {
			_t.EndMember()
		}
	}()
}

func (this *forwardingListenerBase) EndMetadata(beginToken *scanner.Token, periodBeforeName *scanner.Token, endToken *scanner.Token) {
	func() {
		if _t := this.Listener(); _t != nil {
			_t.EndMetadata(beginToken, periodBeforeName, endToken)
		}
	}()
}

func (this *forwardingListenerBase) EndMetadataStar(count int) {
	func() {
		if _t := this.Listener(); _t != nil {
			_t.EndMetadataStar(count)
		}
	}()
}

func (this *forwardingListenerBase) HandleNoMixinBody(semicolonToken *scanner.Token) {
	func() {
		if _t := this.Listener(); _t != nil {
			_t.HandleNoMixinBody(semicolonToken)
		}
	}()
}

func (this *forwardingListenerBase) EndMixinDeclaration(beginToken *scanner.Token, endToken *scanner.Token) {
	func() {
		if _t := this.Listener(); _t != nil {
			_t.EndMixinDeclaration(beginToken, endToken)
		}
	}()
}

func (this *forwardingListenerBase) EndNamedFunctionExpression(endToken *scanner.Token) {
	func() {
		if _t := this.Listener(); _t != nil {
			_t.EndNamedFunctionExpression(endToken)
		}
	}()
}

func (this *forwardingListenerBase) EndNamedMixinApplication(begin *scanner.Token, classKeyword *scanner.Token, equals *scanner.Token, implementsKeyword *scanner.Token, endToken *scanner.Token) {
	func() {
		if _t := this.Listener(); _t != nil {
			_t.EndNamedMixinApplication(begin, classKeyword, equals, implementsKeyword, endToken)
		}
	}()
}

func (this *forwardingListenerBase) EndNewExpression(token *scanner.Token) {
	func() {
		if _t := this.Listener(); _t != nil {
			_t.EndNewExpression(token)
		}
	}()
}

func (this *forwardingListenerBase) EndOptionalFormalParameters(count int, beginToken *scanner.Token, endToken *scanner.Token, kind MemberKind) {
	func() {
		if _t := this.Listener(); _t != nil {
			_t.EndOptionalFormalParameters(count, beginToken, endToken, kind)
		}
	}()
}

func (this *forwardingListenerBase) EndPart(partKeyword *scanner.Token, semicolon *scanner.Token) {
	func() {
		if _t := this.Listener(); _t != nil {
			_t.EndPart(partKeyword, semicolon)
		}
	}()
}

func (this *forwardingListenerBase) EndPartOf(partKeyword *scanner.Token, ofKeyword *scanner.Token, semicolon *scanner.Token, hasName bool) {
	func() {
		if _t := this.Listener(); _t != nil {
			_t.EndPartOf(partKeyword, ofKeyword, semicolon, hasName)
		}
	}()
}

func (this *forwardingListenerBase) EndRedirectingFactoryBody(beginToken *scanner.Token, endToken *scanner.Token) {
	func() {
		if _t := this.Listener(); _t != nil {
			_t.EndRedirectingFactoryBody(beginToken, endToken)
		}
	}()
}

func (this *forwardingListenerBase) EndRethrowStatement(rethrowToken *scanner.Token, endToken *scanner.Token) {
	func() {
		if _t := this.Listener(); _t != nil {
			_t.EndRethrowStatement(rethrowToken, endToken)
		}
	}()
}

func (this *forwardingListenerBase) EndReturnStatement(hasExpression bool, beginToken *scanner.Token, endToken *scanner.Token) {
	func() {
		if _t := this.Listener(); _t != nil {
			_t.EndReturnStatement(hasExpression, beginToken, endToken)
		}
	}()
}

func (this *forwardingListenerBase) EndShow(showKeyword *scanner.Token) {
	func() {
		if _t := this.Listener(); _t != nil {
			_t.EndShow(showKeyword)
		}
	}()
}

func (this *forwardingListenerBase) EndSwitchBlock(caseCount int, beginToken *scanner.Token, endToken *scanner.Token) {
	func() {
		if _t := this.Listener(); _t != nil {
			_t.EndSwitchBlock(caseCount, beginToken, endToken)
		}
	}()
}

func (this *forwardingListenerBase) EndSwitchExpressionBlock(caseCount int, beginToken *scanner.Token, endToken *scanner.Token) {
	func() {
		if _t := this.Listener(); _t != nil {
			_t.EndSwitchExpressionBlock(caseCount, beginToken, endToken)
		}
	}()
}

func (this *forwardingListenerBase) EndSwitchCase(labelCount int, expressionCount int, defaultKeyword *scanner.Token, colonAfterDefault *scanner.Token, statementCount int, beginToken *scanner.Token, endToken *scanner.Token) {
	func() {
		if _t := this.Listener(); _t != nil {
			_t.EndSwitchCase(labelCount, expressionCount, defaultKeyword, colonAfterDefault, statementCount, beginToken, endToken)
		}
	}()
}

func (this *forwardingListenerBase) EndSwitchExpressionCase(beginToken *scanner.Token, when *scanner.Token, arrow *scanner.Token, endToken *scanner.Token) {
	func() {
		if _t := this.Listener(); _t != nil {
			_t.EndSwitchExpressionCase(beginToken, when, arrow, endToken)
		}
	}()
}

func (this *forwardingListenerBase) EndSwitchStatement(switchKeyword *scanner.Token, endToken *scanner.Token) {
	func() {
		if _t := this.Listener(); _t != nil {
			_t.EndSwitchStatement(switchKeyword, endToken)
		}
	}()
}

func (this *forwardingListenerBase) EndSwitchExpression(switchKeyword *scanner.Token, endToken *scanner.Token) {
	func() {
		if _t := this.Listener(); _t != nil {
			_t.EndSwitchExpression(switchKeyword, endToken)
		}
	}()
}

func (this *forwardingListenerBase) EndThenStatement(beginToken *scanner.Token, endToken *scanner.Token) {
	func() {
		if _t := this.Listener(); _t != nil {
			_t.EndThenStatement(beginToken, endToken)
		}
	}()
}

func (this *forwardingListenerBase) EndTopLevelDeclaration(endToken *scanner.Token) {
	func() {
		if _t := this.Listener(); _t != nil {
			_t.EndTopLevelDeclaration(endToken)
		}
	}()
}

func (this *forwardingListenerBase) BeginFields(declarationKind DeclarationKind, augmentToken *scanner.Token, abstractToken *scanner.Token, externalToken *scanner.Token, staticToken *scanner.Token, covariantToken *scanner.Token, lateToken *scanner.Token, varFinalOrConst *scanner.Token, lastConsumed *scanner.Token) {
	func() {
		if _t := this.Listener(); _t != nil {
			_t.BeginFields(declarationKind, augmentToken, abstractToken, externalToken, staticToken, covariantToken, lateToken, varFinalOrConst, lastConsumed)
		}
	}()
}

func (this *forwardingListenerBase) EndTopLevelFields(augmentToken *scanner.Token, abstractToken *scanner.Token, externalToken *scanner.Token, staticToken *scanner.Token, covariantToken *scanner.Token, lateToken *scanner.Token, varFinalOrConst *scanner.Token, count int, beginToken *scanner.Token, endToken *scanner.Token) {
	func() {
		if _t := this.Listener(); _t != nil {
			_t.EndTopLevelFields(augmentToken, abstractToken, externalToken, staticToken, covariantToken, lateToken, varFinalOrConst, count, beginToken, endToken)
		}
	}()
}

func (this *forwardingListenerBase) EndTopLevelMethod(beginToken *scanner.Token, getOrSet *scanner.Token, endToken *scanner.Token) {
	func() {
		if _t := this.Listener(); _t != nil {
			_t.EndTopLevelMethod(beginToken, getOrSet, endToken)
		}
	}()
}

func (this *forwardingListenerBase) EndTryStatement(catchCount int, tryKeyword *scanner.Token, finallyKeyword *scanner.Token, endToken *scanner.Token) {
	func() {
		if _t := this.Listener(); _t != nil {
			_t.EndTryStatement(catchCount, tryKeyword, finallyKeyword, endToken)
		}
	}()
}

func (this *forwardingListenerBase) EndTypeArguments(count int, beginToken *scanner.Token, endToken *scanner.Token) {
	func() {
		if _t := this.Listener(); _t != nil {
			_t.EndTypeArguments(count, beginToken, endToken)
		}
	}()
}

func (this *forwardingListenerBase) EndTypeList(count int) {
	func() {
		if _t := this.Listener(); _t != nil {
			_t.EndTypeList(count)
		}
	}()
}

func (this *forwardingListenerBase) EndTypeVariable(token *scanner.Token, index int, extendsOrSuper *scanner.Token, variance *scanner.Token) {
	func() {
		if _t := this.Listener(); _t != nil {
			_t.EndTypeVariable(token, index, extendsOrSuper, variance)
		}
	}()
}

func (this *forwardingListenerBase) EndTypeVariables(beginToken *scanner.Token, endToken *scanner.Token) {
	func() {
		if _t := this.Listener(); _t != nil {
			_t.EndTypeVariables(beginToken, endToken)
		}
	}()
}

func (this *forwardingListenerBase) EndVariableInitializer(assignmentOperator *scanner.Token) {
	func() {
		if _t := this.Listener(); _t != nil {
			_t.EndVariableInitializer(assignmentOperator)
		}
	}()
}

func (this *forwardingListenerBase) EndVariablesDeclaration(count int, endToken *scanner.Token) {
	func() {
		if _t := this.Listener(); _t != nil {
			_t.EndVariablesDeclaration(count, endToken)
		}
	}()
}

func (this *forwardingListenerBase) EndWhileStatement(whileKeyword *scanner.Token, endToken *scanner.Token) {
	func() {
		if _t := this.Listener(); _t != nil {
			_t.EndWhileStatement(whileKeyword, endToken)
		}
	}()
}

func (this *forwardingListenerBase) EndWhileStatementBody(endToken *scanner.Token) {
	func() {
		if _t := this.Listener(); _t != nil {
			_t.EndWhileStatementBody(endToken)
		}
	}()
}

func (this *forwardingListenerBase) EndYieldStatement(yieldToken *scanner.Token, starToken *scanner.Token, endToken *scanner.Token) {
	func() {
		if _t := this.Listener(); _t != nil {
			_t.EndYieldStatement(yieldToken, starToken, endToken)
		}
	}()
}

func (this *forwardingListenerBase) BeginAsOperatorType(operator *scanner.Token) {
	func() {
		if _t := this.Listener(); _t != nil {
			_t.BeginAsOperatorType(operator)
		}
	}()
}

func (this *forwardingListenerBase) EndAsOperatorType(operator *scanner.Token) {
	func() {
		if _t := this.Listener(); _t != nil {
			_t.EndAsOperatorType(operator)
		}
	}()
}

func (this *forwardingListenerBase) HandleAsOperator(operator *scanner.Token) {
	func() {
		if _t := this.Listener(); _t != nil {
			_t.HandleAsOperator(operator)
		}
	}()
}

func (this *forwardingListenerBase) HandleCastPattern(operator *scanner.Token) {
	func() {
		if _t := this.Listener(); _t != nil {
			_t.HandleCastPattern(operator)
		}
	}()
}

func (this *forwardingListenerBase) HandleAssignmentExpression(token *scanner.Token, endToken *scanner.Token) {
	func() {
		if _t := this.Listener(); _t != nil {
			_t.HandleAssignmentExpression(token, endToken)
		}
	}()
}

func (this *forwardingListenerBase) EndAnonymousMethodInvocation(beginToken *scanner.Token, functionDefinition *scanner.Token, endToken *scanner.Token, isExpression bool) {
	func() {
		if _t := this.Listener(); _t != nil {
			_t.EndAnonymousMethodInvocation(beginToken, functionDefinition, endToken, isExpression)
		}
	}()
}

func (this *forwardingListenerBase) HandleImplicitFormalParameters(token *scanner.Token) {
	func() {
		if _t := this.Listener(); _t != nil {
			_t.HandleImplicitFormalParameters(token)
		}
	}()
}

func (this *forwardingListenerBase) HandleAsyncModifier(asyncToken *scanner.Token, starToken *scanner.Token) {
	func() {
		if _t := this.Listener(); _t != nil {
			_t.HandleAsyncModifier(asyncToken, starToken)
		}
	}()
}

func (this *forwardingListenerBase) HandleBreakStatement(hasTarget bool, breakKeyword *scanner.Token, endToken *scanner.Token) {
	func() {
		if _t := this.Listener(); _t != nil {
			_t.HandleBreakStatement(hasTarget, breakKeyword, endToken)
		}
	}()
}

func (this *forwardingListenerBase) HandleCatchBlock(onKeyword *scanner.Token, catchKeyword *scanner.Token, comma *scanner.Token) {
	func() {
		if _t := this.Listener(); _t != nil {
			_t.HandleCatchBlock(onKeyword, catchKeyword, comma)
		}
	}()
}

func (this *forwardingListenerBase) HandleClassExtends(extendsKeyword *scanner.Token, typeCount int) {
	func() {
		if _t := this.Listener(); _t != nil {
			_t.HandleClassExtends(extendsKeyword, typeCount)
		}
	}()
}

func (this *forwardingListenerBase) HandleClassHeader(begin *scanner.Token, classKeyword *scanner.Token, nativeToken *scanner.Token) {
	func() {
		if _t := this.Listener(); _t != nil {
			_t.HandleClassHeader(begin, classKeyword, nativeToken)
		}
	}()
}

func (this *forwardingListenerBase) HandleClassNoWithClause() {
	func() {
		if _t := this.Listener(); _t != nil {
			_t.HandleClassNoWithClause()
		}
	}()
}

func (this *forwardingListenerBase) HandleNoExtensionBody(semicolonToken *scanner.Token) {
	func() {
		if _t := this.Listener(); _t != nil {
			_t.HandleNoExtensionBody(semicolonToken)
		}
	}()
}

func (this *forwardingListenerBase) HandleEnumNoWithClause() {
	func() {
		if _t := this.Listener(); _t != nil {
			_t.HandleEnumNoWithClause()
		}
	}()
}

func (this *forwardingListenerBase) HandleNoEnumBody(semicolonToken *scanner.Token) {
	func() {
		if _t := this.Listener(); _t != nil {
			_t.HandleNoEnumBody(semicolonToken)
		}
	}()
}

func (this *forwardingListenerBase) HandleImplements(implementsKeyword *scanner.Token, interfacesCount int) {
	func() {
		if _t := this.Listener(); _t != nil {
			_t.HandleImplements(implementsKeyword, interfacesCount)
		}
	}()
}

func (this *forwardingListenerBase) HandleClassWithClause(withKeyword *scanner.Token) {
	func() {
		if _t := this.Listener(); _t != nil {
			_t.HandleClassWithClause(withKeyword)
		}
	}()
}

func (this *forwardingListenerBase) HandleEnumWithClause(withKeyword *scanner.Token) {
	func() {
		if _t := this.Listener(); _t != nil {
			_t.HandleEnumWithClause(withKeyword)
		}
	}()
}

func (this *forwardingListenerBase) HandleMixinWithClause(withKeyword *scanner.Token) {
	func() {
		if _t := this.Listener(); _t != nil {
			_t.HandleMixinWithClause(withKeyword)
		}
	}()
}

func (this *forwardingListenerBase) HandleConditionalExpressionColon() {
	func() {
		if _t := this.Listener(); _t != nil {
			_t.HandleConditionalExpressionColon()
		}
	}()
}

func (this *forwardingListenerBase) HandleConstFactory(constKeyword *scanner.Token) {
	func() {
		if _t := this.Listener(); _t != nil {
			_t.HandleConstFactory(constKeyword)
		}
	}()
}

func (this *forwardingListenerBase) HandleContinueStatement(hasTarget bool, continueKeyword *scanner.Token, endToken *scanner.Token) {
	func() {
		if _t := this.Listener(); _t != nil {
			_t.HandleContinueStatement(hasTarget, continueKeyword, endToken)
		}
	}()
}

func (this *forwardingListenerBase) HandleDirectivesOnly() {
	func() {
		if _t := this.Listener(); _t != nil {
			_t.HandleDirectivesOnly()
		}
	}()
}

func (this *forwardingListenerBase) HandleDottedName(count int, firstIdentifier *scanner.Token) {
	func() {
		if _t := this.Listener(); _t != nil {
			_t.HandleDottedName(count, firstIdentifier)
		}
	}()
}

func (this *forwardingListenerBase) HandleElseControlFlow(elseToken *scanner.Token) {
	func() {
		if _t := this.Listener(); _t != nil {
			_t.HandleElseControlFlow(elseToken)
		}
	}()
}

func (this *forwardingListenerBase) HandleEmptyFunctionBody(semicolon *scanner.Token) {
	func() {
		if _t := this.Listener(); _t != nil {
			_t.HandleEmptyFunctionBody(semicolon)
		}
	}()
}

func (this *forwardingListenerBase) HandleEmptyStatement(token *scanner.Token) {
	func() {
		if _t := this.Listener(); _t != nil {
			_t.HandleEmptyStatement(token)
		}
	}()
}

func (this *forwardingListenerBase) HandleErrorToken(token *scanner.Token) {
	func() {
		if _t := this.Listener(); _t != nil {
			_t.HandleErrorToken(token)
		}
	}()
}

func (this *forwardingListenerBase) HandleExpressionFunctionBody(arrowToken *scanner.Token, endToken *scanner.Token) {
	func() {
		if _t := this.Listener(); _t != nil {
			_t.HandleExpressionFunctionBody(arrowToken, endToken)
		}
	}()
}

func (this *forwardingListenerBase) HandleExpressionStatement(beginToken *scanner.Token, endToken *scanner.Token) {
	func() {
		if _t := this.Listener(); _t != nil {
			_t.HandleExpressionStatement(beginToken, endToken)
		}
	}()
}

func (this *forwardingListenerBase) HandleExtraneousExpression(token *scanner.Token, message *diag.Message) {
	func() {
		if _t := this.Listener(); _t != nil {
			_t.HandleExtraneousExpression(token, message)
		}
	}()
}

func (this *forwardingListenerBase) HandleFinallyBlock(finallyKeyword *scanner.Token) {
	func() {
		if _t := this.Listener(); _t != nil {
			_t.HandleFinallyBlock(finallyKeyword)
		}
	}()
}

func (this *forwardingListenerBase) HandleForInitializerEmptyStatement(token *scanner.Token) {
	func() {
		if _t := this.Listener(); _t != nil {
			_t.HandleForInitializerEmptyStatement(token)
		}
	}()
}

func (this *forwardingListenerBase) HandleForInitializerExpressionStatement(token *scanner.Token, forIn bool) {
	func() {
		if _t := this.Listener(); _t != nil {
			_t.HandleForInitializerExpressionStatement(token, forIn)
		}
	}()
}

func (this *forwardingListenerBase) HandleForInitializerLocalVariableDeclaration(token *scanner.Token, forIn bool) {
	func() {
		if _t := this.Listener(); _t != nil {
			_t.HandleForInitializerLocalVariableDeclaration(token, forIn)
		}
	}()
}

func (this *forwardingListenerBase) HandleForInitializerPatternVariableAssignment(keyword *scanner.Token, equals *scanner.Token) {
	func() {
		if _t := this.Listener(); _t != nil {
			_t.HandleForInitializerPatternVariableAssignment(keyword, equals)
		}
	}()
}

func (this *forwardingListenerBase) HandleForInLoopParts(awaitToken *scanner.Token, forToken *scanner.Token, leftParenthesis *scanner.Token, patternKeyword *scanner.Token, inKeyword *scanner.Token) {
	func() {
		if _t := this.Listener(); _t != nil {
			_t.HandleForInLoopParts(awaitToken, forToken, leftParenthesis, patternKeyword, inKeyword)
		}
	}()
}

func (this *forwardingListenerBase) HandleForLoopParts(forKeyword *scanner.Token, leftParen *scanner.Token, leftSeparator *scanner.Token, rightSeparator *scanner.Token, updateExpressionCount int) {
	func() {
		if _t := this.Listener(); _t != nil {
			_t.HandleForLoopParts(forKeyword, leftParen, leftSeparator, rightSeparator, updateExpressionCount)
		}
	}()
}

func (this *forwardingListenerBase) HandleFormalParameterWithoutValue(token *scanner.Token) {
	func() {
		if _t := this.Listener(); _t != nil {
			_t.HandleFormalParameterWithoutValue(token)
		}
	}()
}

func (this *forwardingListenerBase) HandleFunctionBodySkipped(beginToken *scanner.Token, endToken *scanner.Token, isExpressionBody bool) {
	func() {
		if _t := this.Listener(); _t != nil {
			_t.HandleFunctionBodySkipped(beginToken, endToken, isExpressionBody)
		}
	}()
}

func (this *forwardingListenerBase) HandleIdentifier(token *scanner.Token, context IdentifierContext) {
	func() {
		if _t := this.Listener(); _t != nil {
			_t.HandleIdentifier(token, context)
		}
	}()
}

func (this *forwardingListenerBase) HandleIdentifierList(count int) {
	func() {
		if _t := this.Listener(); _t != nil {
			_t.HandleIdentifierList(count)
		}
	}()
}

func (this *forwardingListenerBase) HandleImportPrefix(deferredKeyword *scanner.Token, asKeyword *scanner.Token) {
	func() {
		if _t := this.Listener(); _t != nil {
			_t.HandleImportPrefix(deferredKeyword, asKeyword)
		}
	}()
}

func (this *forwardingListenerBase) HandleIndexedExpression(question *scanner.Token, openSquareBracket *scanner.Token, closeSquareBracket *scanner.Token) {
	func() {
		if _t := this.Listener(); _t != nil {
			_t.HandleIndexedExpression(question, openSquareBracket, closeSquareBracket)
		}
	}()
}

func (this *forwardingListenerBase) HandleInterpolationExpression(leftBracket *scanner.Token, rightBracket *scanner.Token) {
	func() {
		if _t := this.Listener(); _t != nil {
			_t.HandleInterpolationExpression(leftBracket, rightBracket)
		}
	}()
}

func (this *forwardingListenerBase) HandleInvalidExpression(token *scanner.Token) {
	func() {
		if _t := this.Listener(); _t != nil {
			_t.HandleInvalidExpression(token)
		}
	}()
}

func (this *forwardingListenerBase) HandleInvalidFunctionBody(token *scanner.Token) {
	func() {
		if _t := this.Listener(); _t != nil {
			_t.HandleInvalidFunctionBody(token)
		}
	}()
}

func (this *forwardingListenerBase) HandleInvalidMember(endToken *scanner.Token) {
	func() {
		if _t := this.Listener(); _t != nil {
			_t.HandleInvalidMember(endToken)
		}
	}()
}

func (this *forwardingListenerBase) HandleInvalidOperatorName(operatorKeyword *scanner.Token, token *scanner.Token) {
	func() {
		if _t := this.Listener(); _t != nil {
			_t.HandleInvalidOperatorName(operatorKeyword, token)
		}
	}()
}

func (this *forwardingListenerBase) HandleInvalidStatement(token *scanner.Token, message *diag.Message) {
	func() {
		if _t := this.Listener(); _t != nil {
			_t.HandleInvalidStatement(token, message)
		}
	}()
}

func (this *forwardingListenerBase) HandleInvalidTopLevelBlock(token *scanner.Token) {
	func() {
		if _t := this.Listener(); _t != nil {
			_t.HandleInvalidTopLevelBlock(token)
		}
	}()
}

func (this *forwardingListenerBase) HandleInvalidTopLevelDeclaration(endToken *scanner.Token) {
	func() {
		if _t := this.Listener(); _t != nil {
			_t.HandleInvalidTopLevelDeclaration(endToken)
		}
	}()
}

func (this *forwardingListenerBase) HandleInvalidTypeArguments(token *scanner.Token) {
	func() {
		if _t := this.Listener(); _t != nil {
			_t.HandleInvalidTypeArguments(token)
		}
	}()
}

func (this *forwardingListenerBase) HandleInvalidTypeReference(token *scanner.Token) {
	func() {
		if _t := this.Listener(); _t != nil {
			_t.HandleInvalidTypeReference(token)
		}
	}()
}

func (this *forwardingListenerBase) BeginIsOperatorType(operator *scanner.Token) {
	func() {
		if _t := this.Listener(); _t != nil {
			_t.BeginIsOperatorType(operator)
		}
	}()
}

func (this *forwardingListenerBase) EndIsOperatorType(operator *scanner.Token) {
	func() {
		if _t := this.Listener(); _t != nil {
			_t.EndIsOperatorType(operator)
		}
	}()
}

func (this *forwardingListenerBase) HandleIsOperator(isOperator *scanner.Token, not *scanner.Token) {
	func() {
		if _t := this.Listener(); _t != nil {
			_t.HandleIsOperator(isOperator, not)
		}
	}()
}

func (this *forwardingListenerBase) HandleLabel(token *scanner.Token) {
	func() {
		if _t := this.Listener(); _t != nil {
			_t.HandleLabel(token)
		}
	}()
}

func (this *forwardingListenerBase) HandleLiteralBool(token *scanner.Token) {
	func() {
		if _t := this.Listener(); _t != nil {
			_t.HandleLiteralBool(token)
		}
	}()
}

func (this *forwardingListenerBase) HandleLiteralDouble(token *scanner.Token) {
	func() {
		if _t := this.Listener(); _t != nil {
			_t.HandleLiteralDouble(token)
		}
	}()
}

func (this *forwardingListenerBase) HandleLiteralDoubleWithSeparators(token *scanner.Token) {
	func() {
		if _t := this.Listener(); _t != nil {
			_t.HandleLiteralDoubleWithSeparators(token)
		}
	}()
}

func (this *forwardingListenerBase) HandleLiteralInt(token *scanner.Token) {
	func() {
		if _t := this.Listener(); _t != nil {
			_t.HandleLiteralInt(token)
		}
	}()
}

func (this *forwardingListenerBase) HandleLiteralIntWithSeparators(token *scanner.Token) {
	func() {
		if _t := this.Listener(); _t != nil {
			_t.HandleLiteralIntWithSeparators(token)
		}
	}()
}

func (this *forwardingListenerBase) HandleLiteralList(count int, beginToken *scanner.Token, constKeyword *scanner.Token, endToken *scanner.Token) {
	func() {
		if _t := this.Listener(); _t != nil {
			_t.HandleLiteralList(count, beginToken, constKeyword, endToken)
		}
	}()
}

func (this *forwardingListenerBase) HandleListPattern(count int, beginToken *scanner.Token, endToken *scanner.Token) {
	func() {
		if _t := this.Listener(); _t != nil {
			_t.HandleListPattern(count, beginToken, endToken)
		}
	}()
}

func (this *forwardingListenerBase) HandleLiteralMapEntry(colon *scanner.Token, endToken *scanner.Token, nullAwareKeyToken *scanner.Token, nullAwareValueToken *scanner.Token) {
	func() {
		if _t := this.Listener(); _t != nil {
			_t.HandleLiteralMapEntry(colon, endToken, nullAwareKeyToken, nullAwareValueToken)
		}
	}()
}

func (this *forwardingListenerBase) HandleMapPatternEntry(colon *scanner.Token, endToken *scanner.Token) {
	func() {
		if _t := this.Listener(); _t != nil {
			_t.HandleMapPatternEntry(colon, endToken)
		}
	}()
}

func (this *forwardingListenerBase) HandleLiteralNull(token *scanner.Token) {
	func() {
		if _t := this.Listener(); _t != nil {
			_t.HandleLiteralNull(token)
		}
	}()
}

func (this *forwardingListenerBase) HandleLiteralSetOrMap(count int, leftBrace *scanner.Token, constKeyword *scanner.Token, rightBrace *scanner.Token, hasSetEntry bool) {
	func() {
		if _t := this.Listener(); _t != nil {
			_t.HandleLiteralSetOrMap(count, leftBrace, constKeyword, rightBrace, hasSetEntry)
		}
	}()
}

func (this *forwardingListenerBase) HandleMapPattern(count int, leftBrace *scanner.Token, rightBrace *scanner.Token) {
	func() {
		if _t := this.Listener(); _t != nil {
			_t.HandleMapPattern(count, leftBrace, rightBrace)
		}
	}()
}

func (this *forwardingListenerBase) HandleMixinHeader(mixinKeyword *scanner.Token) {
	func() {
		if _t := this.Listener(); _t != nil {
			_t.HandleMixinHeader(mixinKeyword)
		}
	}()
}

func (this *forwardingListenerBase) HandleMixinOn(onKeyword *scanner.Token, typeCount int) {
	func() {
		if _t := this.Listener(); _t != nil {
			_t.HandleMixinOn(onKeyword, typeCount)
		}
	}()
}

func (this *forwardingListenerBase) HandleNamedArgument(colon *scanner.Token) {
	func() {
		if _t := this.Listener(); _t != nil {
			_t.HandleNamedArgument(colon)
		}
	}()
}

func (this *forwardingListenerBase) HandlePositionalArgument(token *scanner.Token) {
	func() {
		if _t := this.Listener(); _t != nil {
			_t.HandlePositionalArgument(token)
		}
	}()
}

func (this *forwardingListenerBase) HandlePatternField(colon *scanner.Token) {
	func() {
		if _t := this.Listener(); _t != nil {
			_t.HandlePatternField(colon)
		}
	}()
}

func (this *forwardingListenerBase) HandleNamedRecordField(colon *scanner.Token) {
	func() {
		if _t := this.Listener(); _t != nil {
			_t.HandleNamedRecordField(colon)
		}
	}()
}

func (this *forwardingListenerBase) HandlePositionalRecordField(token *scanner.Token) {
	func() {
		if _t := this.Listener(); _t != nil {
			_t.HandlePositionalRecordField(token)
		}
	}()
}

func (this *forwardingListenerBase) HandleNamedMixinApplicationWithClause(withKeyword *scanner.Token) {
	func() {
		if _t := this.Listener(); _t != nil {
			_t.HandleNamedMixinApplicationWithClause(withKeyword)
		}
	}()
}

func (this *forwardingListenerBase) HandleNativeClause(nativeToken *scanner.Token, hasName bool) {
	func() {
		if _t := this.Listener(); _t != nil {
			_t.HandleNativeClause(nativeToken, hasName)
		}
	}()
}

func (this *forwardingListenerBase) HandleNativeFunctionBody(nativeToken *scanner.Token, semicolon *scanner.Token) {
	func() {
		if _t := this.Listener(); _t != nil {
			_t.HandleNativeFunctionBody(nativeToken, semicolon)
		}
	}()
}

func (this *forwardingListenerBase) HandleNativeFunctionBodyIgnored(nativeToken *scanner.Token, semicolon *scanner.Token) {
	func() {
		if _t := this.Listener(); _t != nil {
			_t.HandleNativeFunctionBodyIgnored(nativeToken, semicolon)
		}
	}()
}

func (this *forwardingListenerBase) HandleNativeFunctionBodySkipped(nativeToken *scanner.Token, semicolon *scanner.Token) {
	func() {
		if _t := this.Listener(); _t != nil {
			_t.HandleNativeFunctionBodySkipped(nativeToken, semicolon)
		}
	}()
}

func (this *forwardingListenerBase) HandleNewAsIdentifier(token *scanner.Token) {
	func() {
		if _t := this.Listener(); _t != nil {
			_t.HandleNewAsIdentifier(token)
		}
	}()
}

func (this *forwardingListenerBase) HandleNoArguments(token *scanner.Token) {
	func() {
		if _t := this.Listener(); _t != nil {
			_t.HandleNoArguments(token)
		}
	}()
}

func (this *forwardingListenerBase) HandleNoClassBody(semicolonToken *scanner.Token) {
	func() {
		if _t := this.Listener(); _t != nil {
			_t.HandleNoClassBody(semicolonToken)
		}
	}()
}

func (this *forwardingListenerBase) HandleNoConstructorReferenceContinuationAfterTypeArguments(token *scanner.Token) {
	func() {
		if _t := this.Listener(); _t != nil {
			_t.HandleNoConstructorReferenceContinuationAfterTypeArguments(token)
		}
	}()
}

func (this *forwardingListenerBase) HandleNoExtensionTypeBody(semicolonToken *scanner.Token) {
	func() {
		if _t := this.Listener(); _t != nil {
			_t.HandleNoExtensionTypeBody(semicolonToken)
		}
	}()
}

func (this *forwardingListenerBase) HandleNoFieldInitializer(token *scanner.Token) {
	func() {
		if _t := this.Listener(); _t != nil {
			_t.HandleNoFieldInitializer(token)
		}
	}()
}

func (this *forwardingListenerBase) HandleNoFormalParameters(token *scanner.Token, kind MemberKind) {
	func() {
		if _t := this.Listener(); _t != nil {
			_t.HandleNoFormalParameters(token, kind)
		}
	}()
}

func (this *forwardingListenerBase) HandleNoFunctionBody(token *scanner.Token) {
	func() {
		if _t := this.Listener(); _t != nil {
			_t.HandleNoFunctionBody(token)
		}
	}()
}

func (this *forwardingListenerBase) HandleNoInitializers() {
	func() {
		if _t := this.Listener(); _t != nil {
			_t.HandleNoInitializers()
		}
	}()
}

func (this *forwardingListenerBase) HandleNoName(token *scanner.Token) {
	func() {
		if _t := this.Listener(); _t != nil {
			_t.HandleNoName(token)
		}
	}()
}

func (this *forwardingListenerBase) HandleNonNullAssertExpression(bang *scanner.Token) {
	func() {
		if _t := this.Listener(); _t != nil {
			_t.HandleNonNullAssertExpression(bang)
		}
	}()
}

func (this *forwardingListenerBase) HandleNullAssertPattern(bang *scanner.Token) {
	func() {
		if _t := this.Listener(); _t != nil {
			_t.HandleNullAssertPattern(bang)
		}
	}()
}

func (this *forwardingListenerBase) HandleNullCheckPattern(question *scanner.Token) {
	func() {
		if _t := this.Listener(); _t != nil {
			_t.HandleNullCheckPattern(question)
		}
	}()
}

func (this *forwardingListenerBase) HandleAssignedVariablePattern(variable *scanner.Token) {
	func() {
		if _t := this.Listener(); _t != nil {
			_t.HandleAssignedVariablePattern(variable)
		}
	}()
}

func (this *forwardingListenerBase) HandleDeclaredVariablePattern(keyword *scanner.Token, variable *scanner.Token, inAssignmentPattern bool) {
	func() {
		if _t := this.Listener(); _t != nil {
			_t.HandleDeclaredVariablePattern(keyword, variable, inAssignmentPattern)
		}
	}()
}

func (this *forwardingListenerBase) HandleWildcardPattern(keyword *scanner.Token, wildcard *scanner.Token) {
	func() {
		if _t := this.Listener(); _t != nil {
			_t.HandleWildcardPattern(keyword, wildcard)
		}
	}()
}

func (this *forwardingListenerBase) HandleNoIdentifier(token *scanner.Token, identifierContext IdentifierContext) {
	func() {
		if _t := this.Listener(); _t != nil {
			_t.HandleNoIdentifier(token, identifierContext)
		}
	}()
}

func (this *forwardingListenerBase) HandleNoType(lastConsumed *scanner.Token) {
	func() {
		if _t := this.Listener(); _t != nil {
			_t.HandleNoType(lastConsumed)
		}
	}()
}

func (this *forwardingListenerBase) HandleNoTypeArguments(token *scanner.Token) {
	func() {
		if _t := this.Listener(); _t != nil {
			_t.HandleNoTypeArguments(token)
		}
	}()
}

func (this *forwardingListenerBase) HandleNoTypeNameInConstructorReference(token *scanner.Token) {
	func() {
		if _t := this.Listener(); _t != nil {
			_t.HandleNoTypeNameInConstructorReference(token)
		}
	}()
}

func (this *forwardingListenerBase) HandleNoTypeVariables(token *scanner.Token) {
	func() {
		if _t := this.Listener(); _t != nil {
			_t.HandleNoTypeVariables(token)
		}
	}()
}

func (this *forwardingListenerBase) HandleNoVariableInitializer(token *scanner.Token) {
	func() {
		if _t := this.Listener(); _t != nil {
			_t.HandleNoVariableInitializer(token)
		}
	}()
}

func (this *forwardingListenerBase) HandleOperator(token *scanner.Token) {
	func() {
		if _t := this.Listener(); _t != nil {
			_t.HandleOperator(token)
		}
	}()
}

func (this *forwardingListenerBase) HandleOperatorName(operatorKeyword *scanner.Token, token *scanner.Token) {
	func() {
		if _t := this.Listener(); _t != nil {
			_t.HandleOperatorName(operatorKeyword, token)
		}
	}()
}

func (this *forwardingListenerBase) HandleParenthesizedCondition(token *scanner.Token, case_ *scanner.Token, when *scanner.Token) {
	func() {
		if _t := this.Listener(); _t != nil {
			_t.HandleParenthesizedCondition(token, case_, when)
		}
	}()
}

func (this *forwardingListenerBase) BeginPattern(token *scanner.Token) {
	func() {
		if _t := this.Listener(); _t != nil {
			_t.BeginPattern(token)
		}
	}()
}

func (this *forwardingListenerBase) BeginPatternGuard(when *scanner.Token) {
	func() {
		if _t := this.Listener(); _t != nil {
			_t.BeginPatternGuard(when)
		}
	}()
}

func (this *forwardingListenerBase) BeginParenthesizedExpressionOrRecordLiteral(token *scanner.Token) {
	func() {
		if _t := this.Listener(); _t != nil {
			_t.BeginParenthesizedExpressionOrRecordLiteral(token)
		}
	}()
}

func (this *forwardingListenerBase) BeginSwitchCaseWhenClause(when *scanner.Token) {
	func() {
		if _t := this.Listener(); _t != nil {
			_t.BeginSwitchCaseWhenClause(when)
		}
	}()
}

func (this *forwardingListenerBase) EndRecordLiteral(token *scanner.Token, count int, constKeyword *scanner.Token) {
	func() {
		if _t := this.Listener(); _t != nil {
			_t.EndRecordLiteral(token, count, constKeyword)
		}
	}()
}

func (this *forwardingListenerBase) HandleRecordPattern(token *scanner.Token, count int) {
	func() {
		if _t := this.Listener(); _t != nil {
			_t.HandleRecordPattern(token, count)
		}
	}()
}

func (this *forwardingListenerBase) EndPattern(token *scanner.Token) {
	func() {
		if _t := this.Listener(); _t != nil {
			_t.EndPattern(token)
		}
	}()
}

func (this *forwardingListenerBase) EndPatternGuard(token *scanner.Token) {
	func() {
		if _t := this.Listener(); _t != nil {
			_t.EndPatternGuard(token)
		}
	}()
}

func (this *forwardingListenerBase) EndParenthesizedExpression(token *scanner.Token) {
	func() {
		if _t := this.Listener(); _t != nil {
			_t.EndParenthesizedExpression(token)
		}
	}()
}

func (this *forwardingListenerBase) EndSwitchCaseWhenClause(token *scanner.Token) {
	func() {
		if _t := this.Listener(); _t != nil {
			_t.EndSwitchCaseWhenClause(token)
		}
	}()
}

func (this *forwardingListenerBase) HandleParenthesizedPattern(token *scanner.Token) {
	func() {
		if _t := this.Listener(); _t != nil {
			_t.HandleParenthesizedPattern(token)
		}
	}()
}

func (this *forwardingListenerBase) BeginConstantPattern(constKeyword *scanner.Token) {
	func() {
		if _t := this.Listener(); _t != nil {
			_t.BeginConstantPattern(constKeyword)
		}
	}()
}

func (this *forwardingListenerBase) EndConstantPattern(constKeyword *scanner.Token) {
	func() {
		if _t := this.Listener(); _t != nil {
			_t.EndConstantPattern(constKeyword)
		}
	}()
}

func (this *forwardingListenerBase) HandleNullAwareElement(nullAwareToken *scanner.Token) {
	func() {
		if _t := this.Listener(); _t != nil {
			_t.HandleNullAwareElement(nullAwareToken)
		}
	}()
}

func (this *forwardingListenerBase) HandleObjectPattern(firstIdentifier *scanner.Token, dot *scanner.Token, secondIdentifier *scanner.Token) {
	func() {
		if _t := this.Listener(); _t != nil {
			_t.HandleObjectPattern(firstIdentifier, dot, secondIdentifier)
		}
	}()
}

func (this *forwardingListenerBase) HandleQualified(period *scanner.Token) {
	func() {
		if _t := this.Listener(); _t != nil {
			_t.HandleQualified(period)
		}
	}()
}

func (this *forwardingListenerBase) HandleRecoverableError(message *diag.Message, startToken *scanner.Token, endToken *scanner.Token) {
	if this.ForwardErrors() {
		func() {
			if _t := this.Listener(); _t != nil {
				_t.HandleRecoverableError(message, startToken, endToken)
			}
		}()
	}
}

func (this *forwardingListenerBase) HandleRecoverDeclarationHeader(kind DeclarationHeaderKind) {
	func() {
		if _t := this.Listener(); _t != nil {
			_t.HandleRecoverDeclarationHeader(kind)
		}
	}()
}

func (this *forwardingListenerBase) HandleRecoverImport(semicolon *scanner.Token) {
	func() {
		if _t := this.Listener(); _t != nil {
			_t.HandleRecoverImport(semicolon)
		}
	}()
}

func (this *forwardingListenerBase) HandleRecoverMixinHeader() {
	func() {
		if _t := this.Listener(); _t != nil {
			_t.HandleRecoverMixinHeader()
		}
	}()
}

func (this *forwardingListenerBase) HandleScript(token *scanner.Token) {
	func() {
		if _t := this.Listener(); _t != nil {
			_t.HandleScript(token)
		}
	}()
}

func (this *forwardingListenerBase) HandleSend(beginToken *scanner.Token, endToken *scanner.Token) {
	func() {
		if _t := this.Listener(); _t != nil {
			_t.HandleSend(beginToken, endToken)
		}
	}()
}

func (this *forwardingListenerBase) HandleSendWithoutArguments(beginToken *scanner.Token, endToken *scanner.Token, nextToken *scanner.Token) {
	func() {
		if _t := this.Listener(); _t != nil {
			_t.HandleSendWithoutArguments(beginToken, endToken, nextToken)
		}
	}()
}

func (this *forwardingListenerBase) HandleInvocationWithoutTypeArguments(beginToken *scanner.Token, endToken *scanner.Token) {
	func() {
		if _t := this.Listener(); _t != nil {
			_t.HandleInvocationWithoutTypeArguments(beginToken, endToken)
		}
	}()
}

func (this *forwardingListenerBase) HandleSpreadExpression(spreadToken *scanner.Token) {
	func() {
		if _t := this.Listener(); _t != nil {
			_t.HandleSpreadExpression(spreadToken)
		}
	}()
}

func (this *forwardingListenerBase) HandleRestPattern(dots *scanner.Token, hasSubPattern bool) {
	func() {
		if _t := this.Listener(); _t != nil {
			_t.HandleRestPattern(dots, hasSubPattern)
		}
	}()
}

func (this *forwardingListenerBase) HandleAdjacentStringLiterals(startToken *scanner.Token, literalCount int) {
	func() {
		if _t := this.Listener(); _t != nil {
			_t.HandleAdjacentStringLiterals(startToken, literalCount)
		}
	}()
}

func (this *forwardingListenerBase) HandleStringPart(token *scanner.Token) {
	func() {
		if _t := this.Listener(); _t != nil {
			_t.HandleStringPart(token)
		}
	}()
}

func (this *forwardingListenerBase) HandleSuperExpression(token *scanner.Token, context IdentifierContext) {
	func() {
		if _t := this.Listener(); _t != nil {
			_t.HandleSuperExpression(token, context)
		}
	}()
}

func (this *forwardingListenerBase) HandleSwitchCaseNoWhenClause(token *scanner.Token) {
	func() {
		if _t := this.Listener(); _t != nil {
			_t.HandleSwitchCaseNoWhenClause(token)
		}
	}()
}

func (this *forwardingListenerBase) HandleSwitchExpressionCasePattern(token *scanner.Token) {
	func() {
		if _t := this.Listener(); _t != nil {
			_t.HandleSwitchExpressionCasePattern(token)
		}
	}()
}

func (this *forwardingListenerBase) HandleSymbolVoid(token *scanner.Token) {
	func() {
		if _t := this.Listener(); _t != nil {
			_t.HandleSymbolVoid(token)
		}
	}()
}

func (this *forwardingListenerBase) HandleThisExpression(token *scanner.Token, context IdentifierContext) {
	func() {
		if _t := this.Listener(); _t != nil {
			_t.HandleThisExpression(token, context)
		}
	}()
}

func (this *forwardingListenerBase) HandleThrowExpression(throwToken *scanner.Token, endToken *scanner.Token) {
	func() {
		if _t := this.Listener(); _t != nil {
			_t.HandleThrowExpression(throwToken, endToken)
		}
	}()
}

func (this *forwardingListenerBase) HandleType(beginToken *scanner.Token, questionMark *scanner.Token) {
	func() {
		if _t := this.Listener(); _t != nil {
			_t.HandleType(beginToken, questionMark)
		}
	}()
}

func (this *forwardingListenerBase) HandleTypeVariablesDefined(token *scanner.Token, count int) {
	func() {
		if _t := this.Listener(); _t != nil {
			_t.HandleTypeVariablesDefined(token, count)
		}
	}()
}

func (this *forwardingListenerBase) HandleUnaryPostfixAssignmentExpression(token *scanner.Token) {
	func() {
		if _t := this.Listener(); _t != nil {
			_t.HandleUnaryPostfixAssignmentExpression(token)
		}
	}()
}

func (this *forwardingListenerBase) HandleUnaryPrefixAssignmentExpression(token *scanner.Token) {
	func() {
		if _t := this.Listener(); _t != nil {
			_t.HandleUnaryPrefixAssignmentExpression(token)
		}
	}()
}

func (this *forwardingListenerBase) HandleUnaryPrefixExpression(token *scanner.Token) {
	func() {
		if _t := this.Listener(); _t != nil {
			_t.HandleUnaryPrefixExpression(token)
		}
	}()
}

func (this *forwardingListenerBase) HandleRelationalPattern(token *scanner.Token) {
	func() {
		if _t := this.Listener(); _t != nil {
			_t.HandleRelationalPattern(token)
		}
	}()
}

func (this *forwardingListenerBase) HandleUnescapeError(message *diag.Message, location *scanner.Token, offset int, length int) {
	func() {
		if _t := this.Listener(); _t != nil {
			_t.HandleUnescapeError(message, location, offset, length)
		}
	}()
}

func (this *forwardingListenerBase) HandleValuedFormalParameter(equals *scanner.Token, token *scanner.Token, kind FormalParameterKind) {
	func() {
		if _t := this.Listener(); _t != nil {
			_t.HandleValuedFormalParameter(equals, token, kind)
		}
	}()
}

func (this *forwardingListenerBase) HandleVoidKeyword(token *scanner.Token) {
	func() {
		if _t := this.Listener(); _t != nil {
			_t.HandleVoidKeyword(token)
		}
	}()
}

func (this *forwardingListenerBase) HandleVoidKeywordWithTypeArguments(token *scanner.Token) {
	func() {
		if _t := this.Listener(); _t != nil {
			_t.HandleVoidKeywordWithTypeArguments(token)
		}
	}()
}

func (this *forwardingListenerBase) HandlePatternVariableDeclarationStatement(keyword *scanner.Token, equals *scanner.Token, semicolon *scanner.Token) {
	func() {
		if _t := this.Listener(); _t != nil {
			_t.HandlePatternVariableDeclarationStatement(keyword, equals, semicolon)
		}
	}()
}

func (this *forwardingListenerBase) HandlePatternAssignment(equals *scanner.Token) {
	func() {
		if _t := this.Listener(); _t != nil {
			_t.HandlePatternAssignment(equals)
		}
	}()
}

func (this *forwardingListenerBase) LogEvent(name string) {
	func() {
		if _t := this.Listener(); _t != nil {
			_t.LogEvent(name)
		}
	}()
}

func (this *forwardingListenerBase) ReportVarianceModifierNotEnabled(variance *scanner.Token) {
	func() {
		if _t := this.Listener(); _t != nil {
			_t.ReportVarianceModifierNotEnabled(variance)
		}
	}()
}

func (this *forwardingListenerBase) HandleExperimentNotEnabled(experimentalFlag ExperimentalFlag, startToken *scanner.Token, endToken *scanner.Token) {
	func() {
		if _t := this.Listener(); _t != nil {
			_t.HandleExperimentNotEnabled(experimentalFlag, startToken, endToken)
		}
	}()
}

func (this *forwardingListenerBase) BeginExtensionTypeDeclaration(augmentToken *scanner.Token, extensionKeyword *scanner.Token, name *scanner.Token) {
	func() {
		if _t := this.Listener(); _t != nil {
			_t.BeginExtensionTypeDeclaration(augmentToken, extensionKeyword, name)
		}
	}()
}

func (this *forwardingListenerBase) EndExtensionTypeDeclaration(beginToken *scanner.Token, augmentToken *scanner.Token, extensionKeyword *scanner.Token, typeKeyword *scanner.Token, endToken *scanner.Token) {
	func() {
		if _t := this.Listener(); _t != nil {
			_t.EndExtensionTypeDeclaration(beginToken, augmentToken, extensionKeyword, typeKeyword, endToken)
		}
	}()
}

func (this *forwardingListenerBase) BeginPrimaryConstructor(beginToken *scanner.Token) {
	func() {
		if _t := this.Listener(); _t != nil {
			_t.BeginPrimaryConstructor(beginToken)
		}
	}()
}

func (this *forwardingListenerBase) EndPrimaryConstructor(kind DeclarationKind, beginToken *scanner.Token, endToken *scanner.Token, constKeyword *scanner.Token, hasConstructorName bool) {
	func() {
		if _t := this.Listener(); _t != nil {
			_t.EndPrimaryConstructor(kind, beginToken, endToken, constKeyword, hasConstructorName)
		}
	}()
}

func (this *forwardingListenerBase) HandleNoPrimaryConstructor(kind DeclarationKind, token *scanner.Token, constKeyword *scanner.Token) {
	func() {
		if _t := this.Listener(); _t != nil {
			_t.HandleNoPrimaryConstructor(kind, token, constKeyword)
		}
	}()
}

func (this *forwardingListenerBase) HandleDotShorthandHead(token *scanner.Token) {
	func() {
		if _t := this.Listener(); _t != nil {
			_t.HandleDotShorthandHead(token)
		}
	}()
}

func (this *forwardingListenerBase) HandleDotShorthandContext(token *scanner.Token) {
	func() {
		if _t := this.Listener(); _t != nil {
			_t.HandleDotShorthandContext(token)
		}
	}()
}

func (this *forwardingListenerBase) BeginConstDotShorthand(token *scanner.Token) {
	func() {
		if _t := this.Listener(); _t != nil {
			_t.BeginConstDotShorthand(token)
		}
	}()
}

func (this *forwardingListenerBase) EndConstDotShorthand(token *scanner.Token) {
	func() {
		if _t := this.Listener(); _t != nil {
			_t.BeginConstDotShorthand(token)
		}
	}()
}

func (this *forwardingListenerBase) BeginPrimaryConstructorBody(token *scanner.Token, augmentToken *scanner.Token) {
	func() {
		if _t := this.Listener(); _t != nil {
			_t.BeginPrimaryConstructorBody(token, augmentToken)
		}
	}()
}

func (this *forwardingListenerBase) EndPrimaryConstructorBody(beginToken *scanner.Token, thisToken *scanner.Token, beginInitializers *scanner.Token, endToken *scanner.Token) {
	func() {
		if _t := this.Listener(); _t != nil {
			_t.EndPrimaryConstructorBody(beginToken, thisToken, beginInitializers, endToken)
		}
	}()
}

type NullListener struct {
	forwardingListenerBase
	hasErrors bool
}

func (this *NullListener) initNullListener() {
	this.forwardingListenerBase.initForwardingListenerBase(nil)
	this.hasErrors = false
}

func NewNullListener() *NullListener {
	this := &NullListener{}
	this.initNullListener()
	this.selfForwardingListener = this
	return this
}

func (this *NullListener) HasErrors() bool { return this.hasErrors }

func (this *NullListener) SetHasErrors(v bool) { this.hasErrors = v }

func (this *NullListener) HandleRecoverableError(message *diag.Message, startToken *scanner.Token, endToken *scanner.Token) {
	this.hasErrors = true
}

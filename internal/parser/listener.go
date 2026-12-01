// Port of listener.dart.

package parser

import (
	"github.com/codenameakshay/dartgo/internal/parser/diag"
	"github.com/codenameakshay/dartgo/internal/scanner"
)

type UnescapeErrorListener interface {
	HandleUnescapeError(message *diag.Message, location *scanner.Token, offset int, length int)
}

type NopListener struct {
}

type Listener interface {
	LogEvent(name string)
	BeginArguments(token *scanner.Token)
	EndArguments(count int, beginToken *scanner.Token, endToken *scanner.Token)
	HandleObjectPatternFields(count int, beginToken *scanner.Token, endToken *scanner.Token)
	HandleAsyncModifier(asyncToken *scanner.Token, starToken *scanner.Token)
	BeginAwaitExpression(token *scanner.Token)
	EndAwaitExpression(beginToken *scanner.Token, endToken *scanner.Token)
	EndInvalidAwaitExpression(beginToken *scanner.Token, endToken *scanner.Token, errorCode *diag.Message)
	BeginBlock(token *scanner.Token, blockKind *BlockKind)
	EndBlock(count int, beginToken *scanner.Token, endToken *scanner.Token, blockKind *BlockKind)
	HandleInvalidTopLevelBlock(token *scanner.Token)
	BeginCascade(token *scanner.Token)
	EndCascade()
	HandleCascadeExpressionEnd(sectionCount int)
	BeginCaseExpression(caseKeyword *scanner.Token)
	EndCaseExpression(caseKeyword *scanner.Token, when *scanner.Token, colon *scanner.Token)
	BeginClassOrMixinOrExtensionBody(kind DeclarationKind, token *scanner.Token)
	EndClassOrMixinOrExtensionBody(kind DeclarationKind, memberCount int, beginToken *scanner.Token, endToken *scanner.Token)
	BeginClassOrMixinOrNamedMixinApplicationPrelude(token *scanner.Token)
	BeginClassDeclaration(begin *scanner.Token, abstractToken *scanner.Token, sealedToken *scanner.Token, baseToken *scanner.Token, interfaceToken *scanner.Token, finalToken *scanner.Token, augmentToken *scanner.Token, mixinToken *scanner.Token, name *scanner.Token)
	HandleClassExtends(extendsKeyword *scanner.Token, typeCount int)
	HandleImplements(implementsKeyword *scanner.Token, interfacesCount int)
	HandleClassHeader(begin *scanner.Token, classKeyword *scanner.Token, nativeToken *scanner.Token)
	HandleRecoverDeclarationHeader(kind DeclarationHeaderKind)
	EndClassDeclaration(beginToken *scanner.Token, endToken *scanner.Token)
	HandleNoClassBody(semicolonToken *scanner.Token)
	HandleNoExtensionTypeBody(semicolonToken *scanner.Token)
	BeginMixinDeclaration(beginToken *scanner.Token, augmentToken *scanner.Token, baseToken *scanner.Token, mixinKeyword *scanner.Token, name *scanner.Token)
	HandleMixinOn(onKeyword *scanner.Token, typeCount int)
	HandleMixinHeader(mixinKeyword *scanner.Token)
	HandleRecoverMixinHeader()
	HandleNoMixinBody(semicolonToken *scanner.Token)
	EndMixinDeclaration(beginToken *scanner.Token, endToken *scanner.Token)
	BeginUncategorizedTopLevelDeclaration(token *scanner.Token)
	BeginExtensionDeclarationPrelude(extensionKeyword *scanner.Token)
	BeginExtensionDeclaration(augmentToken *scanner.Token, extensionKeyword *scanner.Token, name *scanner.Token)
	EndExtensionDeclaration(beginToken *scanner.Token, extensionKeyword *scanner.Token, onKeyword *scanner.Token, endToken *scanner.Token)
	HandleNoExtensionBody(semicolonToken *scanner.Token)
	BeginExtensionTypeDeclaration(augmentKeyword *scanner.Token, extensionKeyword *scanner.Token, name *scanner.Token)
	EndExtensionTypeDeclaration(beginToken *scanner.Token, augmentToken *scanner.Token, extensionKeyword *scanner.Token, typeKeyword *scanner.Token, endToken *scanner.Token)
	BeginPrimaryConstructor(beginToken *scanner.Token)
	EndPrimaryConstructor(kind DeclarationKind, beginToken *scanner.Token, endToken *scanner.Token, constKeyword *scanner.Token, hasConstructorName bool)
	HandleNoPrimaryConstructor(kind DeclarationKind, token *scanner.Token, constKeyword *scanner.Token)
	BeginPrimaryConstructorBody(token *scanner.Token, augmentToken *scanner.Token)
	EndPrimaryConstructorBody(beginToken *scanner.Token, thisToken *scanner.Token, beginInitializers *scanner.Token, endToken *scanner.Token)
	BeginCombinators(token *scanner.Token)
	EndCombinators(count int)
	BeginCompilationUnit(token *scanner.Token)
	HandleDirectivesOnly()
	EndCompilationUnit(count int, token *scanner.Token)
	BeginConstLiteral(token *scanner.Token)
	EndConstLiteral(endToken *scanner.Token)
	BeginConstructorReference(start *scanner.Token)
	EndConstructorReference(start *scanner.Token, periodBeforeName *scanner.Token, endToken *scanner.Token, constructorReferenceContext ConstructorReferenceContext)
	BeginDoWhileStatement(token *scanner.Token)
	EndDoWhileStatement(doKeyword *scanner.Token, whileKeyword *scanner.Token, endToken *scanner.Token)
	BeginDoWhileStatementBody(token *scanner.Token)
	EndDoWhileStatementBody(token *scanner.Token)
	BeginWhileStatementBody(token *scanner.Token)
	EndWhileStatementBody(endToken *scanner.Token)
	BeginEnumDeclarationPrelude(enumKeyword *scanner.Token)
	BeginEnumDeclaration(beginToken *scanner.Token, augmentToken *scanner.Token, enumKeyword *scanner.Token, name *scanner.Token)
	EndEnumDeclaration(beginToken *scanner.Token, enumKeyword *scanner.Token, leftBrace *scanner.Token, memberCount int, endToken *scanner.Token)
	HandleEnumElements(elementsEndToken *scanner.Token, elementsCount int)
	HandleEnumHeader(augmentToken *scanner.Token, enumKeyword *scanner.Token, leftBrace *scanner.Token)
	BeginEnumBody(token *scanner.Token)
	EndEnumBody(beginToken *scanner.Token, endToken *scanner.Token)
	HandleNoEnumBody(semicolonToken *scanner.Token)
	HandleEnumElement(beginToken *scanner.Token, augmentToken *scanner.Token)
	BeginExport(token *scanner.Token)
	EndExport(exportKeyword *scanner.Token, semicolon *scanner.Token)
	HandleExtraneousExpression(token *scanner.Token, message *diag.Message)
	HandleExpressionStatement(beginToken *scanner.Token, endToken *scanner.Token)
	BeginFactory(declarationKind DeclarationKind, lastConsumed *scanner.Token, augmentToken *scanner.Token, externalToken *scanner.Token, constToken *scanner.Token)
	EndFactory(kind DeclarationKind, beginToken *scanner.Token, factoryKeyword *scanner.Token, endToken *scanner.Token)
	BeginFormalParameter(token *scanner.Token, kind MemberKind, requiredToken *scanner.Token, covariantToken *scanner.Token, varFinalOrConst *scanner.Token)
	EndFormalParameter(varOrFinal *scanner.Token, thisKeyword *scanner.Token, superKeyword *scanner.Token, periodAfterThisOrSuper *scanner.Token, nameToken *scanner.Token, initializerStart *scanner.Token, initializerEnd *scanner.Token, kind FormalParameterKind, memberKind MemberKind)
	HandleNoFormalParameters(token *scanner.Token, kind MemberKind)
	BeginFormalParameters(token *scanner.Token, kind MemberKind)
	EndFormalParameters(count int, beginToken *scanner.Token, endToken *scanner.Token, kind MemberKind)
	EndFields(kind DeclarationKind, abstractToken *scanner.Token, augmentToken *scanner.Token, externalToken *scanner.Token, staticToken *scanner.Token, covariantToken *scanner.Token, lateToken *scanner.Token, varFinalOrConst *scanner.Token, count int, beginToken *scanner.Token, endToken *scanner.Token)
	HandleForInitializerEmptyStatement(token *scanner.Token)
	HandleForInitializerExpressionStatement(token *scanner.Token, forIn bool)
	HandleForInitializerLocalVariableDeclaration(token *scanner.Token, forIn bool)
	HandleForInitializerPatternVariableAssignment(keyword *scanner.Token, equals *scanner.Token)
	BeginForStatement(token *scanner.Token)
	HandleForLoopParts(forKeyword *scanner.Token, leftParen *scanner.Token, leftSeparator *scanner.Token, rightSeparator *scanner.Token, updateExpressionCount int)
	EndForStatement(endToken *scanner.Token)
	BeginForStatementBody(token *scanner.Token)
	EndForStatementBody(endToken *scanner.Token)
	HandleForInLoopParts(awaitToken *scanner.Token, forToken *scanner.Token, leftParenthesis *scanner.Token, patternKeyword *scanner.Token, inKeyword *scanner.Token)
	EndForIn(endToken *scanner.Token)
	BeginForInExpression(token *scanner.Token)
	EndForInExpression(token *scanner.Token)
	BeginForInBody(token *scanner.Token)
	EndForInBody(endToken *scanner.Token)
	BeginNamedFunctionExpression(token *scanner.Token)
	EndNamedFunctionExpression(endToken *scanner.Token)
	BeginLocalFunctionDeclaration(token *scanner.Token)
	EndLocalFunctionDeclaration(endToken *scanner.Token)
	BeginBlockFunctionBody(token *scanner.Token)
	EndBlockFunctionBody(count int, beginToken *scanner.Token, endToken *scanner.Token)
	HandleNoFunctionBody(token *scanner.Token)
	HandleFunctionBodySkipped(beginToken *scanner.Token, endToken *scanner.Token, isExpressionBody bool)
	BeginFunctionName(token *scanner.Token)
	EndFunctionName(beginToken *scanner.Token, token *scanner.Token, isFunctionExpression bool)
	BeginTypedef(token *scanner.Token)
	EndTypedef(augmentToken *scanner.Token, typedefKeyword *scanner.Token, equals *scanner.Token, endToken *scanner.Token)
	HandleClassWithClause(withKeyword *scanner.Token)
	HandleClassNoWithClause()
	HandleEnumWithClause(withKeyword *scanner.Token)
	HandleEnumNoWithClause()
	HandleMixinWithClause(withKeyword *scanner.Token)
	BeginNamedMixinApplication(beginToken *scanner.Token, abstractToken *scanner.Token, sealedToken *scanner.Token, baseToken *scanner.Token, interfaceToken *scanner.Token, finalToken *scanner.Token, augmentToken *scanner.Token, mixinToken *scanner.Token, name *scanner.Token)
	HandleNamedMixinApplicationWithClause(withKeyword *scanner.Token)
	EndNamedMixinApplication(begin *scanner.Token, classKeyword *scanner.Token, equals *scanner.Token, implementsKeyword *scanner.Token, endToken *scanner.Token)
	BeginHide(hideKeyword *scanner.Token)
	EndHide(hideKeyword *scanner.Token)
	HandleIdentifierList(count int)
	BeginTypeList(token *scanner.Token)
	EndTypeList(count int)
	BeginIfStatement(token *scanner.Token)
	EndIfStatement(ifToken *scanner.Token, elseToken *scanner.Token, endToken *scanner.Token)
	BeginThenStatement(token *scanner.Token)
	EndThenStatement(beginToken *scanner.Token, endToken *scanner.Token)
	BeginElseStatement(token *scanner.Token)
	EndElseStatement(beginToken *scanner.Token, endToken *scanner.Token)
	BeginImport(importKeyword *scanner.Token)
	HandleImportPrefix(deferredKeyword *scanner.Token, asKeyword *scanner.Token)
	EndImport(importKeyword *scanner.Token, semicolon *scanner.Token)
	HandleRecoverImport(semicolon *scanner.Token)
	BeginConditionalUris(token *scanner.Token)
	EndConditionalUris(count int)
	BeginConditionalUri(ifKeyword *scanner.Token)
	EndConditionalUri(ifKeyword *scanner.Token, leftParen *scanner.Token, equalSign *scanner.Token)
	HandleDottedName(count int, firstIdentifier *scanner.Token)
	BeginImplicitCreationExpression(token *scanner.Token)
	EndImplicitCreationExpression(token *scanner.Token, openAngleBracket *scanner.Token)
	BeginInitializedIdentifier(token *scanner.Token)
	EndInitializedIdentifier(nameToken *scanner.Token)
	BeginFieldInitializer(token *scanner.Token)
	EndFieldInitializer(assignment *scanner.Token, endToken *scanner.Token)
	HandleNoFieldInitializer(token *scanner.Token)
	BeginVariableInitializer(token *scanner.Token)
	EndVariableInitializer(assignmentOperator *scanner.Token)
	HandleNoVariableInitializer(token *scanner.Token)
	BeginInitializer(token *scanner.Token)
	EndInitializer(endToken *scanner.Token)
	BeginInitializers(token *scanner.Token)
	EndInitializers(count int, beginToken *scanner.Token, endToken *scanner.Token)
	HandleNoInitializers()
	HandleInvalidExpression(token *scanner.Token)
	HandleInvalidFunctionBody(token *scanner.Token)
	HandleInvalidTypeReference(token *scanner.Token)
	HandleLabel(token *scanner.Token)
	BeginLabeledStatement(token *scanner.Token, labelCount int)
	EndLabeledStatement(labelCount int)
	BeginLibraryAugmentation(augmentKeyword *scanner.Token, libraryKeyword *scanner.Token)
	EndLibraryAugmentation(augmentKeyword *scanner.Token, libraryKeyword *scanner.Token, semicolon *scanner.Token)
	BeginLibraryName(token *scanner.Token)
	EndLibraryName(libraryKeyword *scanner.Token, semicolon *scanner.Token, hasName bool)
	HandleLiteralMapEntry(colon *scanner.Token, endToken *scanner.Token, nullAwareKeyToken *scanner.Token, nullAwareValueToken *scanner.Token)
	HandleMapPatternEntry(colon *scanner.Token, endToken *scanner.Token)
	BeginLiteralString(token *scanner.Token)
	HandleInterpolationExpression(leftBracket *scanner.Token, rightBracket *scanner.Token)
	EndLiteralString(interpolationCount int, endToken *scanner.Token)
	HandleAdjacentStringLiterals(startToken *scanner.Token, literalCount int)
	BeginMember()
	HandleInvalidMember(endToken *scanner.Token)
	EndMember()
	BeginMethod(declarationKind DeclarationKind, augmentToken *scanner.Token, externalToken *scanner.Token, staticToken *scanner.Token, covariantToken *scanner.Token, varFinalOrConst *scanner.Token, getOrSet *scanner.Token, name *scanner.Token, enclosingDeclarationName *string)
	EndMethod(kind DeclarationKind, getOrSet *scanner.Token, beginToken *scanner.Token, beginParam *scanner.Token, beginInitializers *scanner.Token, endToken *scanner.Token)
	BeginConstructor(declarationKind DeclarationKind, augmentToken *scanner.Token, externalToken *scanner.Token, staticToken *scanner.Token, covariantToken *scanner.Token, varFinalOrConst *scanner.Token, getOrSet *scanner.Token, newToken *scanner.Token, name *scanner.Token, enclosingDeclarationName *string)
	EndConstructor(kind DeclarationKind, beginToken *scanner.Token, newToken *scanner.Token, beginParam *scanner.Token, beginInitializers *scanner.Token, endToken *scanner.Token)
	BeginMetadataStar(token *scanner.Token)
	EndMetadataStar(count int)
	BeginMetadata(token *scanner.Token)
	EndMetadata(beginToken *scanner.Token, periodBeforeName *scanner.Token, endToken *scanner.Token)
	BeginOptionalFormalParameters(token *scanner.Token)
	EndOptionalFormalParameters(count int, beginToken *scanner.Token, endToken *scanner.Token, kind MemberKind)
	BeginPart(token *scanner.Token)
	EndPart(partKeyword *scanner.Token, semicolon *scanner.Token)
	BeginPartOf(token *scanner.Token)
	EndPartOf(partKeyword *scanner.Token, ofKeyword *scanner.Token, semicolon *scanner.Token, hasName bool)
	BeginRedirectingFactoryBody(token *scanner.Token)
	EndRedirectingFactoryBody(beginToken *scanner.Token, endToken *scanner.Token)
	BeginReturnStatement(token *scanner.Token)
	HandleNativeFunctionBody(nativeToken *scanner.Token, semicolon *scanner.Token)
	HandleNativeFunctionBodyIgnored(nativeToken *scanner.Token, semicolon *scanner.Token)
	HandleNativeFunctionBodySkipped(nativeToken *scanner.Token, semicolon *scanner.Token)
	HandleEmptyFunctionBody(semicolon *scanner.Token)
	HandleExpressionFunctionBody(arrowToken *scanner.Token, endToken *scanner.Token)
	EndReturnStatement(hasExpression bool, beginToken *scanner.Token, endToken *scanner.Token)
	HandleSend(beginToken *scanner.Token, endToken *scanner.Token)
	HandleSendWithoutArguments(beginToken *scanner.Token, endToken *scanner.Token, nextToken *scanner.Token)
	HandleInvocationWithoutTypeArguments(beginToken *scanner.Token, endToken *scanner.Token)
	BeginShow(showKeyword *scanner.Token)
	EndShow(showKeyword *scanner.Token)
	BeginSwitchStatement(token *scanner.Token)
	EndSwitchStatement(switchKeyword *scanner.Token, endToken *scanner.Token)
	BeginSwitchExpression(token *scanner.Token)
	EndSwitchExpression(switchKeyword *scanner.Token, endToken *scanner.Token)
	BeginSwitchBlock(token *scanner.Token)
	EndSwitchBlock(caseCount int, beginToken *scanner.Token, endToken *scanner.Token)
	BeginSwitchExpressionBlock(token *scanner.Token)
	EndSwitchExpressionBlock(caseCount int, beginToken *scanner.Token, endToken *scanner.Token)
	BeginLiteralSymbol(token *scanner.Token)
	EndLiteralSymbol(hashToken *scanner.Token, identifierCount int)
	HandleThrowExpression(throwToken *scanner.Token, endToken *scanner.Token)
	BeginRethrowStatement(token *scanner.Token)
	EndRethrowStatement(rethrowToken *scanner.Token, endToken *scanner.Token)
	EndTopLevelDeclaration(endToken *scanner.Token)
	HandleInvalidTopLevelDeclaration(endToken *scanner.Token)
	BeginTopLevelMember(token *scanner.Token)
	BeginFields(declarationKind DeclarationKind, augmentToken *scanner.Token, abstractToken *scanner.Token, externalToken *scanner.Token, staticToken *scanner.Token, covariantToken *scanner.Token, lateToken *scanner.Token, varFinalOrConst *scanner.Token, lastConsumed *scanner.Token)
	EndTopLevelFields(augmentToken *scanner.Token, abstractToken *scanner.Token, externalToken *scanner.Token, staticToken *scanner.Token, covariantToken *scanner.Token, lateToken *scanner.Token, varFinalOrConst *scanner.Token, count int, beginToken *scanner.Token, endToken *scanner.Token)
	BeginTopLevelMethod(lastConsumed *scanner.Token, augmentToken *scanner.Token, externalToken *scanner.Token)
	EndTopLevelMethod(beginToken *scanner.Token, getOrSet *scanner.Token, endToken *scanner.Token)
	BeginTryStatement(token *scanner.Token)
	BeginCatchClause(token *scanner.Token)
	EndCatchClause(token *scanner.Token)
	HandleCatchBlock(onKeyword *scanner.Token, catchKeyword *scanner.Token, comma *scanner.Token)
	HandleFinallyBlock(finallyKeyword *scanner.Token)
	EndTryStatement(catchCount int, tryKeyword *scanner.Token, finallyKeyword *scanner.Token, endToken *scanner.Token)
	HandleType(beginToken *scanner.Token, questionMark *scanner.Token)
	HandleNonNullAssertExpression(bang *scanner.Token)
	HandleNullAssertPattern(bang *scanner.Token)
	HandleNullCheckPattern(question *scanner.Token)
	HandleAssignedVariablePattern(variable *scanner.Token)
	HandleDeclaredVariablePattern(keyword *scanner.Token, variable *scanner.Token, inAssignmentPattern bool)
	HandleWildcardPattern(keyword *scanner.Token, wildcard *scanner.Token)
	HandleNoName(token *scanner.Token)
	BeginRecordType(leftBracket *scanner.Token)
	EndRecordType(leftBracket *scanner.Token, questionMark *scanner.Token, count int, hasNamedFields bool)
	BeginRecordTypeEntry()
	EndRecordTypeEntry()
	BeginRecordTypeNamedFields(leftBracket *scanner.Token)
	EndRecordTypeNamedFields(count int, leftBracket *scanner.Token)
	BeginFunctionType(beginToken *scanner.Token)
	EndFunctionType(functionToken *scanner.Token, questionMark *scanner.Token)
	BeginTypeArguments(token *scanner.Token)
	EndTypeArguments(count int, beginToken *scanner.Token, endToken *scanner.Token)
	HandleInvalidTypeArguments(token *scanner.Token)
	HandleNoTypeArguments(token *scanner.Token)
	BeginTypeVariable(token *scanner.Token)
	HandleTypeVariablesDefined(token *scanner.Token, count int)
	EndTypeVariable(token *scanner.Token, index int, extendsOrSuper *scanner.Token, variance *scanner.Token)
	BeginTypeVariables(token *scanner.Token)
	EndTypeVariables(beginToken *scanner.Token, endToken *scanner.Token)
	ReportVarianceModifierNotEnabled(variance *scanner.Token)
	BeginFunctionExpression(token *scanner.Token)
	EndFunctionExpression(beginToken *scanner.Token, endToken *scanner.Token)
	BeginVariablesDeclaration(token *scanner.Token, lateToken *scanner.Token, varFinalOrConst *scanner.Token)
	EndVariablesDeclaration(count int, endToken *scanner.Token)
	BeginWhileStatement(token *scanner.Token)
	EndWhileStatement(whileKeyword *scanner.Token, endToken *scanner.Token)
	BeginAsOperatorType(operator *scanner.Token)
	EndAsOperatorType(operator *scanner.Token)
	HandleAsOperator(operator *scanner.Token)
	HandleCastPattern(operator *scanner.Token)
	HandleAssignmentExpression(token *scanner.Token, endToken *scanner.Token)
	BeginAnonymousMethodInvocation(token *scanner.Token)
	EndAnonymousMethodInvocation(beginToken *scanner.Token, functionDefinition *scanner.Token, endToken *scanner.Token, isExpression bool)
	HandleImplicitFormalParameters(token *scanner.Token)
	BeginBinaryExpression(token *scanner.Token)
	EndBinaryExpression(token *scanner.Token, endToken *scanner.Token)
	BeginBinaryPattern(token *scanner.Token)
	EndBinaryPattern(operatorToken *scanner.Token)
	HandleDotAccess(token *scanner.Token, endToken *scanner.Token, isNullAware bool)
	HandleCascadeAccess(token *scanner.Token, endToken *scanner.Token, isNullAware bool)
	BeginConditionalExpression(question *scanner.Token)
	HandleConditionalExpressionColon()
	EndConditionalExpression(question *scanner.Token, colon *scanner.Token, endToken *scanner.Token)
	BeginConstExpression(constKeyword *scanner.Token)
	EndConstExpression(token *scanner.Token)
	HandleConstFactory(constKeyword *scanner.Token)
	BeginForControlFlow(awaitToken *scanner.Token, forToken *scanner.Token)
	EndForControlFlow(token *scanner.Token)
	EndForInControlFlow(token *scanner.Token)
	BeginIfControlFlow(ifToken *scanner.Token)
	HandleThenControlFlow(token *scanner.Token)
	HandleElseControlFlow(elseToken *scanner.Token)
	EndIfControlFlow(token *scanner.Token)
	EndIfElseControlFlow(token *scanner.Token)
	HandleSpreadExpression(spreadToken *scanner.Token)
	HandleNullAwareElement(nullAwareToken *scanner.Token)
	HandleRestPattern(dots *scanner.Token, hasSubPattern bool)
	BeginFunctionTypedFormalParameter(token *scanner.Token)
	EndFunctionTypedFormalParameter(nameToken *scanner.Token, question *scanner.Token)
	HandleIdentifier(token *scanner.Token, context IdentifierContext)
	HandleIndexedExpression(question *scanner.Token, openSquareBracket *scanner.Token, closeSquareBracket *scanner.Token)
	BeginIsOperatorType(operator *scanner.Token)
	EndIsOperatorType(operator *scanner.Token)
	HandleIsOperator(isOperator *scanner.Token, not *scanner.Token)
	HandleLiteralBool(token *scanner.Token)
	HandleBreakStatement(hasTarget bool, breakKeyword *scanner.Token, endToken *scanner.Token)
	HandleContinueStatement(hasTarget bool, continueKeyword *scanner.Token, endToken *scanner.Token)
	HandleEmptyStatement(token *scanner.Token)
	BeginAssert(assertKeyword *scanner.Token, kind Assert)
	EndAssert(assertKeyword *scanner.Token, kind Assert, leftParenthesis *scanner.Token, commaToken *scanner.Token, endToken *scanner.Token)
	HandleLiteralDouble(token *scanner.Token)
	HandleLiteralDoubleWithSeparators(token *scanner.Token)
	HandleLiteralInt(token *scanner.Token)
	HandleLiteralIntWithSeparators(token *scanner.Token)
	HandleLiteralList(count int, leftBracket *scanner.Token, constKeyword *scanner.Token, rightBracket *scanner.Token)
	HandleListPattern(count int, leftBracket *scanner.Token, rightBracket *scanner.Token)
	HandleLiteralSetOrMap(count int, leftBrace *scanner.Token, constKeyword *scanner.Token, rightBrace *scanner.Token, hasSetEntry bool)
	HandleMapPattern(count int, leftBrace *scanner.Token, rightBrace *scanner.Token)
	HandleLiteralNull(token *scanner.Token)
	HandleNativeClause(nativeToken *scanner.Token, hasName bool)
	HandleNamedArgument(colon *scanner.Token)
	HandlePositionalArgument(token *scanner.Token)
	HandlePatternField(colon *scanner.Token)
	HandleNamedRecordField(colon *scanner.Token)
	HandlePositionalRecordField(token *scanner.Token)
	BeginNewExpression(token *scanner.Token)
	EndNewExpression(token *scanner.Token)
	HandleNoArguments(token *scanner.Token)
	HandleNoConstructorReferenceContinuationAfterTypeArguments(token *scanner.Token)
	HandleNoIdentifier(token *scanner.Token, identifierContext IdentifierContext)
	HandleNoTypeNameInConstructorReference(token *scanner.Token)
	HandleNoType(lastConsumed *scanner.Token)
	HandleNoTypeVariables(token *scanner.Token)
	HandleOperator(token *scanner.Token)
	HandleSwitchCaseNoWhenClause(token *scanner.Token)
	HandleSwitchExpressionCasePattern(token *scanner.Token)
	HandleSymbolVoid(token *scanner.Token)
	HandleOperatorName(operatorKeyword *scanner.Token, token *scanner.Token)
	HandleInvalidOperatorName(operatorKeyword *scanner.Token, token *scanner.Token)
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
	HandleObjectPattern(firstIdentifier *scanner.Token, dot *scanner.Token, secondIdentifier *scanner.Token)
	HandleQualified(period *scanner.Token)
	HandleStringPart(token *scanner.Token)
	HandleSuperExpression(token *scanner.Token, context IdentifierContext)
	BeginSwitchCase(labelCount int, expressionCount int, beginToken *scanner.Token)
	EndSwitchCase(labelCount int, expressionCount int, defaultKeyword *scanner.Token, colonAfterDefault *scanner.Token, statementCount int, beginToken *scanner.Token, endToken *scanner.Token)
	BeginSwitchExpressionCase()
	EndSwitchExpressionCase(beginToken *scanner.Token, when *scanner.Token, arrow *scanner.Token, endToken *scanner.Token)
	HandleThisExpression(token *scanner.Token, context IdentifierContext)
	HandleUnaryPostfixAssignmentExpression(token *scanner.Token)
	HandleUnaryPrefixExpression(token *scanner.Token)
	HandleRelationalPattern(token *scanner.Token)
	HandleUnaryPrefixAssignmentExpression(token *scanner.Token)
	BeginFormalParameterDefaultValueExpression()
	EndFormalParameterDefaultValueExpression()
	HandleValuedFormalParameter(equals *scanner.Token, token *scanner.Token, kind FormalParameterKind)
	HandleFormalParameterWithoutValue(token *scanner.Token)
	HandleVoidKeyword(token *scanner.Token)
	HandleVoidKeywordWithTypeArguments(token *scanner.Token)
	BeginYieldStatement(token *scanner.Token)
	EndYieldStatement(yieldToken *scanner.Token, starToken *scanner.Token, endToken *scanner.Token)
	EndInvalidYieldStatement(beginToken *scanner.Token, starToken *scanner.Token, endToken *scanner.Token, errorCode *diag.Message)
	HandleRecoverableError(message *diag.Message, startToken *scanner.Token, endToken *scanner.Token)
	HandleExperimentNotEnabled(experimentalFlag ExperimentalFlag, beginToken *scanner.Token, endToken *scanner.Token)
	HandleErrorToken(token *scanner.Token)
	HandleUnescapeError(message *diag.Message, location *scanner.Token, stringOffset int, length int)
	HandleInvalidStatement(token *scanner.Token, message *diag.Message)
	HandleScript(token *scanner.Token)
	HandleTypeArgumentApplication(openAngleBracket *scanner.Token)
	HandleNewAsIdentifier(token *scanner.Token)
	HandlePatternVariableDeclarationStatement(keyword *scanner.Token, equals *scanner.Token, semicolon *scanner.Token)
	HandlePatternAssignment(equals *scanner.Token)
	HandleDotShorthandContext(token *scanner.Token)
	HandleDotShorthandHead(token *scanner.Token)
	BeginConstDotShorthand(token *scanner.Token)
	EndConstDotShorthand(token *scanner.Token)
}

func (this *NopListener) initNopListener() {
}

func (this *NopListener) LogEvent(name string) {
}

func (this *NopListener) BeginArguments(token *scanner.Token) {
}

func (this *NopListener) EndArguments(count int, beginToken *scanner.Token, endToken *scanner.Token) {
	this.LogEvent("Arguments")
}

func (this *NopListener) HandleObjectPatternFields(count int, beginToken *scanner.Token, endToken *scanner.Token) {
	this.LogEvent("ObjectPatternFields")
}

func (this *NopListener) HandleAsyncModifier(asyncToken *scanner.Token, starToken *scanner.Token) {
	this.LogEvent("AsyncModifier")
}

func (this *NopListener) BeginAwaitExpression(token *scanner.Token) {
}

func (this *NopListener) EndAwaitExpression(beginToken *scanner.Token, endToken *scanner.Token) {
	this.LogEvent("AwaitExpression")
}

func (this *NopListener) EndInvalidAwaitExpression(beginToken *scanner.Token, endToken *scanner.Token, errorCode *diag.Message) {
	this.LogEvent("InvalidAwaitExpression")
}

func (this *NopListener) BeginBlock(token *scanner.Token, blockKind *BlockKind) {
}

func (this *NopListener) EndBlock(count int, beginToken *scanner.Token, endToken *scanner.Token, blockKind *BlockKind) {
	this.LogEvent("Block")
}

func (this *NopListener) HandleInvalidTopLevelBlock(token *scanner.Token) {
}

func (this *NopListener) BeginCascade(token *scanner.Token) {
}

func (this *NopListener) EndCascade() {
	this.LogEvent("Cascade")
}

func (this *NopListener) HandleCascadeExpressionEnd(sectionCount int) {
}

func (this *NopListener) BeginCaseExpression(caseKeyword *scanner.Token) {
}

func (this *NopListener) EndCaseExpression(caseKeyword *scanner.Token, when *scanner.Token, colon *scanner.Token) {
	this.LogEvent("CaseExpression")
}

func (this *NopListener) BeginClassOrMixinOrExtensionBody(kind DeclarationKind, token *scanner.Token) {
}

func (this *NopListener) EndClassOrMixinOrExtensionBody(kind DeclarationKind, memberCount int, beginToken *scanner.Token, endToken *scanner.Token) {
	this.LogEvent("ClassOrMixinOrExtensionBody")
}

func (this *NopListener) BeginClassOrMixinOrNamedMixinApplicationPrelude(token *scanner.Token) {
}

func (this *NopListener) BeginClassDeclaration(begin *scanner.Token, abstractToken *scanner.Token, sealedToken *scanner.Token, baseToken *scanner.Token, interfaceToken *scanner.Token, finalToken *scanner.Token, augmentToken *scanner.Token, mixinToken *scanner.Token, name *scanner.Token) {
}

func (this *NopListener) HandleClassExtends(extendsKeyword *scanner.Token, typeCount int) {
	this.LogEvent("ClassExtends")
}

func (this *NopListener) HandleImplements(implementsKeyword *scanner.Token, interfacesCount int) {
	this.LogEvent("Implements")
}

func (this *NopListener) HandleClassHeader(begin *scanner.Token, classKeyword *scanner.Token, nativeToken *scanner.Token) {
	this.LogEvent("ClassHeader")
}

func (this *NopListener) HandleRecoverDeclarationHeader(kind DeclarationHeaderKind) {
	this.LogEvent("RecoverDeclarationHeader")
}

func (this *NopListener) EndClassDeclaration(beginToken *scanner.Token, endToken *scanner.Token) {
	this.LogEvent("ClassDeclaration")
}

func (this *NopListener) HandleNoClassBody(semicolonToken *scanner.Token) {
	this.LogEvent("NoClassBody")
}

func (this *NopListener) HandleNoExtensionTypeBody(semicolonToken *scanner.Token) {
	this.LogEvent("NoExtensionTypeBody")
}

func (this *NopListener) BeginMixinDeclaration(beginToken *scanner.Token, augmentToken *scanner.Token, baseToken *scanner.Token, mixinKeyword *scanner.Token, name *scanner.Token) {
}

func (this *NopListener) HandleMixinOn(onKeyword *scanner.Token, typeCount int) {
	this.LogEvent("MixinOn")
}

func (this *NopListener) HandleMixinHeader(mixinKeyword *scanner.Token) {
	this.LogEvent("MixinHeader")
}

func (this *NopListener) HandleRecoverMixinHeader() {
	this.LogEvent("RecoverMixinHeader")
}

func (this *NopListener) HandleNoMixinBody(semicolonToken *scanner.Token) {
	this.LogEvent("NoMixinBody")
}

func (this *NopListener) EndMixinDeclaration(beginToken *scanner.Token, endToken *scanner.Token) {
	this.LogEvent("MixinDeclaration")
}

func (this *NopListener) BeginUncategorizedTopLevelDeclaration(token *scanner.Token) {
}

func (this *NopListener) BeginExtensionDeclarationPrelude(extensionKeyword *scanner.Token) {
}

func (this *NopListener) BeginExtensionDeclaration(augmentToken *scanner.Token, extensionKeyword *scanner.Token, name *scanner.Token) {
}

func (this *NopListener) EndExtensionDeclaration(beginToken *scanner.Token, extensionKeyword *scanner.Token, onKeyword *scanner.Token, endToken *scanner.Token) {
	this.LogEvent("ExtensionDeclaration")
}

func (this *NopListener) HandleNoExtensionBody(semicolonToken *scanner.Token) {
	this.LogEvent("NoExtensionBody")
}

func (this *NopListener) BeginExtensionTypeDeclaration(augmentKeyword *scanner.Token, extensionKeyword *scanner.Token, name *scanner.Token) {
}

func (this *NopListener) EndExtensionTypeDeclaration(beginToken *scanner.Token, augmentToken *scanner.Token, extensionKeyword *scanner.Token, typeKeyword *scanner.Token, endToken *scanner.Token) {
	this.LogEvent("ExtensionTypeDeclaration")
}

func (this *NopListener) BeginPrimaryConstructor(beginToken *scanner.Token) {
	this.LogEvent("PrimaryConstructor")
}

func (this *NopListener) EndPrimaryConstructor(kind DeclarationKind, beginToken *scanner.Token, endToken *scanner.Token, constKeyword *scanner.Token, hasConstructorName bool) {
	this.LogEvent("PrimaryConstructor")
}

func (this *NopListener) HandleNoPrimaryConstructor(kind DeclarationKind, token *scanner.Token, constKeyword *scanner.Token) {
}

func (this *NopListener) BeginPrimaryConstructorBody(token *scanner.Token, augmentToken *scanner.Token) {
}

func (this *NopListener) EndPrimaryConstructorBody(beginToken *scanner.Token, thisToken *scanner.Token, beginInitializers *scanner.Token, endToken *scanner.Token) {
	this.LogEvent("endPrimaryConstructorBody")
}

func (this *NopListener) BeginCombinators(token *scanner.Token) {
}

func (this *NopListener) EndCombinators(count int) {
	this.LogEvent("Combinators")
}

func (this *NopListener) BeginCompilationUnit(token *scanner.Token) {
}

func (this *NopListener) HandleDirectivesOnly() {
}

func (this *NopListener) EndCompilationUnit(count int, token *scanner.Token) {
	this.LogEvent("CompilationUnit")
}

func (this *NopListener) BeginConstLiteral(token *scanner.Token) {
}

func (this *NopListener) EndConstLiteral(endToken *scanner.Token) {
	this.LogEvent("ConstLiteral")
}

func (this *NopListener) BeginConstructorReference(start *scanner.Token) {
}

func (this *NopListener) EndConstructorReference(start *scanner.Token, periodBeforeName *scanner.Token, endToken *scanner.Token, constructorReferenceContext ConstructorReferenceContext) {
	this.LogEvent("ConstructorReference")
}

func (this *NopListener) BeginDoWhileStatement(token *scanner.Token) {
}

func (this *NopListener) EndDoWhileStatement(doKeyword *scanner.Token, whileKeyword *scanner.Token, endToken *scanner.Token) {
	this.LogEvent("DoWhileStatement")
}

func (this *NopListener) BeginDoWhileStatementBody(token *scanner.Token) {
}

func (this *NopListener) EndDoWhileStatementBody(token *scanner.Token) {
	this.LogEvent("DoWhileStatementBody")
}

func (this *NopListener) BeginWhileStatementBody(token *scanner.Token) {
}

func (this *NopListener) EndWhileStatementBody(endToken *scanner.Token) {
	this.LogEvent("WhileStatementBody")
}

func (this *NopListener) BeginEnumDeclarationPrelude(enumKeyword *scanner.Token) {
}

func (this *NopListener) BeginEnumDeclaration(beginToken *scanner.Token, augmentToken *scanner.Token, enumKeyword *scanner.Token, name *scanner.Token) {
}

func (this *NopListener) EndEnumDeclaration(beginToken *scanner.Token, enumKeyword *scanner.Token, leftBrace *scanner.Token, memberCount int, endToken *scanner.Token) {
	this.LogEvent("Enum")
}

func (this *NopListener) HandleEnumElements(elementsEndToken *scanner.Token, elementsCount int) {
	this.LogEvent("EnumElements")
}

func (this *NopListener) HandleEnumHeader(augmentToken *scanner.Token, enumKeyword *scanner.Token, leftBrace *scanner.Token) {
	this.LogEvent("EnumHeader")
}

func (this *NopListener) BeginEnumBody(token *scanner.Token) {
}

func (this *NopListener) EndEnumBody(beginToken *scanner.Token, endToken *scanner.Token) {
}

func (this *NopListener) HandleNoEnumBody(semicolonToken *scanner.Token) {
	this.LogEvent("NoEnumBody")
}

func (this *NopListener) HandleEnumElement(beginToken *scanner.Token, augmentToken *scanner.Token) {
	this.LogEvent("EnumElement")
}

func (this *NopListener) BeginExport(token *scanner.Token) {
}

func (this *NopListener) EndExport(exportKeyword *scanner.Token, semicolon *scanner.Token) {
	this.LogEvent("Export")
}

func (this *NopListener) HandleExtraneousExpression(token *scanner.Token, message *diag.Message) {
	this.LogEvent("ExtraneousExpression")
}

func (this *NopListener) HandleExpressionStatement(beginToken *scanner.Token, endToken *scanner.Token) {
	this.LogEvent("ExpressionStatement")
}

func (this *NopListener) BeginFactory(declarationKind DeclarationKind, lastConsumed *scanner.Token, augmentToken *scanner.Token, externalToken *scanner.Token, constToken *scanner.Token) {
}

func (this *NopListener) EndFactory(kind DeclarationKind, beginToken *scanner.Token, factoryKeyword *scanner.Token, endToken *scanner.Token) {
	this.LogEvent("Factory")
}

func (this *NopListener) BeginFormalParameter(token *scanner.Token, kind MemberKind, requiredToken *scanner.Token, covariantToken *scanner.Token, varFinalOrConst *scanner.Token) {
}

func (this *NopListener) EndFormalParameter(varOrFinal *scanner.Token, thisKeyword *scanner.Token, superKeyword *scanner.Token, periodAfterThisOrSuper *scanner.Token, nameToken *scanner.Token, initializerStart *scanner.Token, initializerEnd *scanner.Token, kind FormalParameterKind, memberKind MemberKind) {
	this.LogEvent("FormalParameter")
}

func (this *NopListener) HandleNoFormalParameters(token *scanner.Token, kind MemberKind) {
	this.LogEvent("NoFormalParameters")
}

func (this *NopListener) BeginFormalParameters(token *scanner.Token, kind MemberKind) {
}

func (this *NopListener) EndFormalParameters(count int, beginToken *scanner.Token, endToken *scanner.Token, kind MemberKind) {
	this.LogEvent("FormalParameters")
}

func (this *NopListener) EndFields(kind DeclarationKind, abstractToken *scanner.Token, augmentToken *scanner.Token, externalToken *scanner.Token, staticToken *scanner.Token, covariantToken *scanner.Token, lateToken *scanner.Token, varFinalOrConst *scanner.Token, count int, beginToken *scanner.Token, endToken *scanner.Token) {
	this.LogEvent("Fields")
}

func (this *NopListener) HandleForInitializerEmptyStatement(token *scanner.Token) {
	this.LogEvent("ForInitializerEmptyStatement")
}

func (this *NopListener) HandleForInitializerExpressionStatement(token *scanner.Token, forIn bool) {
	this.LogEvent("ForInitializerExpressionStatement")
}

func (this *NopListener) HandleForInitializerLocalVariableDeclaration(token *scanner.Token, forIn bool) {
	this.LogEvent("ForInitializerLocalVariableDeclaration")
}

func (this *NopListener) HandleForInitializerPatternVariableAssignment(keyword *scanner.Token, equals *scanner.Token) {
	this.LogEvent("handleForInitializerPatternVariableAssignment")
}

func (this *NopListener) BeginForStatement(token *scanner.Token) {
}

func (this *NopListener) HandleForLoopParts(forKeyword *scanner.Token, leftParen *scanner.Token, leftSeparator *scanner.Token, rightSeparator *scanner.Token, updateExpressionCount int) {
}

func (this *NopListener) EndForStatement(endToken *scanner.Token) {
	this.LogEvent("ForStatement")
}

func (this *NopListener) BeginForStatementBody(token *scanner.Token) {
}

func (this *NopListener) EndForStatementBody(endToken *scanner.Token) {
	this.LogEvent("ForStatementBody")
}

func (this *NopListener) HandleForInLoopParts(awaitToken *scanner.Token, forToken *scanner.Token, leftParenthesis *scanner.Token, patternKeyword *scanner.Token, inKeyword *scanner.Token) {
}

func (this *NopListener) EndForIn(endToken *scanner.Token) {
	this.LogEvent("ForIn")
}

func (this *NopListener) BeginForInExpression(token *scanner.Token) {
}

func (this *NopListener) EndForInExpression(token *scanner.Token) {
	this.LogEvent("ForInExpression")
}

func (this *NopListener) BeginForInBody(token *scanner.Token) {
}

func (this *NopListener) EndForInBody(endToken *scanner.Token) {
	this.LogEvent("ForInBody")
}

func (this *NopListener) BeginNamedFunctionExpression(token *scanner.Token) {
}

func (this *NopListener) EndNamedFunctionExpression(endToken *scanner.Token) {
	this.LogEvent("NamedFunctionExpression")
}

func (this *NopListener) BeginLocalFunctionDeclaration(token *scanner.Token) {
}

func (this *NopListener) EndLocalFunctionDeclaration(endToken *scanner.Token) {
	this.LogEvent("FunctionDeclaration")
}

func (this *NopListener) BeginBlockFunctionBody(token *scanner.Token) {
}

func (this *NopListener) EndBlockFunctionBody(count int, beginToken *scanner.Token, endToken *scanner.Token) {
	this.LogEvent("BlockFunctionBody")
}

func (this *NopListener) HandleNoFunctionBody(token *scanner.Token) {
	this.LogEvent("NoFunctionBody")
}

func (this *NopListener) HandleFunctionBodySkipped(beginToken *scanner.Token, endToken *scanner.Token, isExpressionBody bool) {
}

func (this *NopListener) BeginFunctionName(token *scanner.Token) {
}

func (this *NopListener) EndFunctionName(beginToken *scanner.Token, token *scanner.Token, isFunctionExpression bool) {
	this.LogEvent("FunctionName")
}

func (this *NopListener) BeginTypedef(token *scanner.Token) {
}

func (this *NopListener) EndTypedef(augmentToken *scanner.Token, typedefKeyword *scanner.Token, equals *scanner.Token, endToken *scanner.Token) {
	this.LogEvent("FunctionTypeAlias")
}

func (this *NopListener) HandleClassWithClause(withKeyword *scanner.Token) {
	this.LogEvent("ClassWithClause")
}

func (this *NopListener) HandleClassNoWithClause() {
	this.LogEvent("ClassNoWithClause")
}

func (this *NopListener) HandleEnumWithClause(withKeyword *scanner.Token) {
	this.LogEvent("EnumWithClause")
}

func (this *NopListener) HandleEnumNoWithClause() {
	this.LogEvent("EnumNoWithClause")
}

func (this *NopListener) HandleMixinWithClause(withKeyword *scanner.Token) {
	this.LogEvent("MixinWithClause")
}

func (this *NopListener) BeginNamedMixinApplication(beginToken *scanner.Token, abstractToken *scanner.Token, sealedToken *scanner.Token, baseToken *scanner.Token, interfaceToken *scanner.Token, finalToken *scanner.Token, augmentToken *scanner.Token, mixinToken *scanner.Token, name *scanner.Token) {
}

func (this *NopListener) HandleNamedMixinApplicationWithClause(withKeyword *scanner.Token) {
	this.LogEvent("NamedMixinApplicationWithClause")
}

func (this *NopListener) EndNamedMixinApplication(begin *scanner.Token, classKeyword *scanner.Token, equals *scanner.Token, implementsKeyword *scanner.Token, endToken *scanner.Token) {
	this.LogEvent("NamedMixinApplication")
}

func (this *NopListener) BeginHide(hideKeyword *scanner.Token) {
}

func (this *NopListener) EndHide(hideKeyword *scanner.Token) {
	this.LogEvent("Hide")
}

func (this *NopListener) HandleIdentifierList(count int) {
	this.LogEvent("IdentifierList")
}

func (this *NopListener) BeginTypeList(token *scanner.Token) {
}

func (this *NopListener) EndTypeList(count int) {
	this.LogEvent("TypeList")
}

func (this *NopListener) BeginIfStatement(token *scanner.Token) {
}

func (this *NopListener) EndIfStatement(ifToken *scanner.Token, elseToken *scanner.Token, endToken *scanner.Token) {
	this.LogEvent("IfStatement")
}

func (this *NopListener) BeginThenStatement(token *scanner.Token) {
}

func (this *NopListener) EndThenStatement(beginToken *scanner.Token, endToken *scanner.Token) {
	this.LogEvent("ThenStatement")
}

func (this *NopListener) BeginElseStatement(token *scanner.Token) {
}

func (this *NopListener) EndElseStatement(beginToken *scanner.Token, endToken *scanner.Token) {
	this.LogEvent("ElseStatement")
}

func (this *NopListener) BeginImport(importKeyword *scanner.Token) {
}

func (this *NopListener) HandleImportPrefix(deferredKeyword *scanner.Token, asKeyword *scanner.Token) {
	this.LogEvent("ImportPrefix")
}

func (this *NopListener) EndImport(importKeyword *scanner.Token, semicolon *scanner.Token) {
	this.LogEvent("Import")
}

func (this *NopListener) HandleRecoverImport(semicolon *scanner.Token) {
	this.LogEvent("ImportRecovery")
}

func (this *NopListener) BeginConditionalUris(token *scanner.Token) {
}

func (this *NopListener) EndConditionalUris(count int) {
	this.LogEvent("ConditionalUris")
}

func (this *NopListener) BeginConditionalUri(ifKeyword *scanner.Token) {
}

func (this *NopListener) EndConditionalUri(ifKeyword *scanner.Token, leftParen *scanner.Token, equalSign *scanner.Token) {
	this.LogEvent("ConditionalUri")
}

func (this *NopListener) HandleDottedName(count int, firstIdentifier *scanner.Token) {
	this.LogEvent("DottedName")
}

func (this *NopListener) BeginImplicitCreationExpression(token *scanner.Token) {
}

func (this *NopListener) EndImplicitCreationExpression(token *scanner.Token, openAngleBracket *scanner.Token) {
	this.LogEvent("ImplicitCreationExpression")
}

func (this *NopListener) BeginInitializedIdentifier(token *scanner.Token) {
}

func (this *NopListener) EndInitializedIdentifier(nameToken *scanner.Token) {
	this.LogEvent("InitializedIdentifier")
}

func (this *NopListener) BeginFieldInitializer(token *scanner.Token) {
}

func (this *NopListener) EndFieldInitializer(assignment *scanner.Token, endToken *scanner.Token) {
	this.LogEvent("FieldInitializer")
}

func (this *NopListener) HandleNoFieldInitializer(token *scanner.Token) {
	this.LogEvent("NoFieldInitializer")
}

func (this *NopListener) BeginVariableInitializer(token *scanner.Token) {
}

func (this *NopListener) EndVariableInitializer(assignmentOperator *scanner.Token) {
	this.LogEvent("VariableInitializer")
}

func (this *NopListener) HandleNoVariableInitializer(token *scanner.Token) {
	this.LogEvent("NoVariableInitializer")
}

func (this *NopListener) BeginInitializer(token *scanner.Token) {
}

func (this *NopListener) EndInitializer(endToken *scanner.Token) {
	this.LogEvent("ConstructorInitializer")
}

func (this *NopListener) BeginInitializers(token *scanner.Token) {
}

func (this *NopListener) EndInitializers(count int, beginToken *scanner.Token, endToken *scanner.Token) {
	this.LogEvent("Initializers")
}

func (this *NopListener) HandleNoInitializers() {
	this.LogEvent("NoInitializers")
}

func (this *NopListener) HandleInvalidExpression(token *scanner.Token) {
	this.LogEvent("InvalidExpression")
}

func (this *NopListener) HandleInvalidFunctionBody(token *scanner.Token) {
	this.LogEvent("InvalidFunctionBody")
}

func (this *NopListener) HandleInvalidTypeReference(token *scanner.Token) {
	this.LogEvent("InvalidTypeReference")
}

func (this *NopListener) HandleLabel(token *scanner.Token) {
	this.LogEvent("Label")
}

func (this *NopListener) BeginLabeledStatement(token *scanner.Token, labelCount int) {
}

func (this *NopListener) EndLabeledStatement(labelCount int) {
	this.LogEvent("LabeledStatement")
}

func (this *NopListener) BeginLibraryAugmentation(augmentKeyword *scanner.Token, libraryKeyword *scanner.Token) {
}

func (this *NopListener) EndLibraryAugmentation(augmentKeyword *scanner.Token, libraryKeyword *scanner.Token, semicolon *scanner.Token) {
	this.LogEvent("LibraryAugmentation")
}

func (this *NopListener) BeginLibraryName(token *scanner.Token) {
}

func (this *NopListener) EndLibraryName(libraryKeyword *scanner.Token, semicolon *scanner.Token, hasName bool) {
	this.LogEvent("LibraryName")
}

func (this *NopListener) HandleLiteralMapEntry(colon *scanner.Token, endToken *scanner.Token, nullAwareKeyToken *scanner.Token, nullAwareValueToken *scanner.Token) {
	this.LogEvent("LiteralMapEntry")
}

func (this *NopListener) HandleMapPatternEntry(colon *scanner.Token, endToken *scanner.Token) {
	this.LogEvent("MapPatternEntry")
}

func (this *NopListener) BeginLiteralString(token *scanner.Token) {
}

func (this *NopListener) HandleInterpolationExpression(leftBracket *scanner.Token, rightBracket *scanner.Token) {
}

func (this *NopListener) EndLiteralString(interpolationCount int, endToken *scanner.Token) {
	this.LogEvent("LiteralString")
}

func (this *NopListener) HandleAdjacentStringLiterals(startToken *scanner.Token, literalCount int) {
	this.LogEvent("AdjacentStringLiterals")
}

func (this *NopListener) BeginMember() {
}

func (this *NopListener) HandleInvalidMember(endToken *scanner.Token) {
	this.LogEvent("InvalidMember")
}

func (this *NopListener) EndMember() {
	this.LogEvent("Member")
}

func (this *NopListener) BeginMethod(declarationKind DeclarationKind, augmentToken *scanner.Token, externalToken *scanner.Token, staticToken *scanner.Token, covariantToken *scanner.Token, varFinalOrConst *scanner.Token, getOrSet *scanner.Token, name *scanner.Token, enclosingDeclarationName *string) {
}

func (this *NopListener) EndMethod(kind DeclarationKind, getOrSet *scanner.Token, beginToken *scanner.Token, beginParam *scanner.Token, beginInitializers *scanner.Token, endToken *scanner.Token) {
	this.LogEvent("Method")
}

func (this *NopListener) BeginConstructor(declarationKind DeclarationKind, augmentToken *scanner.Token, externalToken *scanner.Token, staticToken *scanner.Token, covariantToken *scanner.Token, varFinalOrConst *scanner.Token, getOrSet *scanner.Token, newToken *scanner.Token, name *scanner.Token, enclosingDeclarationName *string) {
}

func (this *NopListener) EndConstructor(kind DeclarationKind, beginToken *scanner.Token, newToken *scanner.Token, beginParam *scanner.Token, beginInitializers *scanner.Token, endToken *scanner.Token) {
	this.LogEvent("ClassConstructor")
}

func (this *NopListener) BeginMetadataStar(token *scanner.Token) {
}

func (this *NopListener) EndMetadataStar(count int) {
	this.LogEvent("MetadataStar")
}

func (this *NopListener) BeginMetadata(token *scanner.Token) {
}

func (this *NopListener) EndMetadata(beginToken *scanner.Token, periodBeforeName *scanner.Token, endToken *scanner.Token) {
	this.LogEvent("Metadata")
}

func (this *NopListener) BeginOptionalFormalParameters(token *scanner.Token) {
}

func (this *NopListener) EndOptionalFormalParameters(count int, beginToken *scanner.Token, endToken *scanner.Token, kind MemberKind) {
	this.LogEvent("OptionalFormalParameters")
}

func (this *NopListener) BeginPart(token *scanner.Token) {
}

func (this *NopListener) EndPart(partKeyword *scanner.Token, semicolon *scanner.Token) {
	this.LogEvent("Part")
}

func (this *NopListener) BeginPartOf(token *scanner.Token) {
}

func (this *NopListener) EndPartOf(partKeyword *scanner.Token, ofKeyword *scanner.Token, semicolon *scanner.Token, hasName bool) {
	this.LogEvent("PartOf")
}

func (this *NopListener) BeginRedirectingFactoryBody(token *scanner.Token) {
}

func (this *NopListener) EndRedirectingFactoryBody(beginToken *scanner.Token, endToken *scanner.Token) {
	this.LogEvent("RedirectingFactoryBody")
}

func (this *NopListener) BeginReturnStatement(token *scanner.Token) {
}

func (this *NopListener) HandleNativeFunctionBody(nativeToken *scanner.Token, semicolon *scanner.Token) {
	this.LogEvent("NativeFunctionBody")
}

func (this *NopListener) HandleNativeFunctionBodyIgnored(nativeToken *scanner.Token, semicolon *scanner.Token) {
	this.LogEvent("NativeFunctionBodyIgnored")
}

func (this *NopListener) HandleNativeFunctionBodySkipped(nativeToken *scanner.Token, semicolon *scanner.Token) {
	this.LogEvent("NativeFunctionBodySkipped")
}

func (this *NopListener) HandleEmptyFunctionBody(semicolon *scanner.Token) {
	this.LogEvent("EmptyFunctionBody")
}

func (this *NopListener) HandleExpressionFunctionBody(arrowToken *scanner.Token, endToken *scanner.Token) {
	this.LogEvent("ExpressionFunctionBody")
}

func (this *NopListener) EndReturnStatement(hasExpression bool, beginToken *scanner.Token, endToken *scanner.Token) {
	this.LogEvent("ReturnStatement")
}

func (this *NopListener) HandleSend(beginToken *scanner.Token, endToken *scanner.Token) {
	this.LogEvent("Send")
}

func (this *NopListener) HandleSendWithoutArguments(beginToken *scanner.Token, endToken *scanner.Token, nextToken *scanner.Token) {
	this.LogEvent("SendWithoutArguments")
}

func (this *NopListener) HandleInvocationWithoutTypeArguments(beginToken *scanner.Token, endToken *scanner.Token) {
	this.LogEvent("InvocationWithoutTypeArguments")
}

func (this *NopListener) BeginShow(showKeyword *scanner.Token) {
}

func (this *NopListener) EndShow(showKeyword *scanner.Token) {
	this.LogEvent("Show")
}

func (this *NopListener) BeginSwitchStatement(token *scanner.Token) {
}

func (this *NopListener) EndSwitchStatement(switchKeyword *scanner.Token, endToken *scanner.Token) {
	this.LogEvent("SwitchStatement")
}

func (this *NopListener) BeginSwitchExpression(token *scanner.Token) {
}

func (this *NopListener) EndSwitchExpression(switchKeyword *scanner.Token, endToken *scanner.Token) {
	this.LogEvent("SwitchExpression")
}

func (this *NopListener) BeginSwitchBlock(token *scanner.Token) {
}

func (this *NopListener) EndSwitchBlock(caseCount int, beginToken *scanner.Token, endToken *scanner.Token) {
	this.LogEvent("SwitchBlock")
}

func (this *NopListener) BeginSwitchExpressionBlock(token *scanner.Token) {
}

func (this *NopListener) EndSwitchExpressionBlock(caseCount int, beginToken *scanner.Token, endToken *scanner.Token) {
	this.LogEvent("SwitchExpressionBlock")
}

func (this *NopListener) BeginLiteralSymbol(token *scanner.Token) {
}

func (this *NopListener) EndLiteralSymbol(hashToken *scanner.Token, identifierCount int) {
	this.LogEvent("LiteralSymbol")
}

func (this *NopListener) HandleThrowExpression(throwToken *scanner.Token, endToken *scanner.Token) {
	this.LogEvent("ThrowExpression")
}

func (this *NopListener) BeginRethrowStatement(token *scanner.Token) {
}

func (this *NopListener) EndRethrowStatement(rethrowToken *scanner.Token, endToken *scanner.Token) {
	this.LogEvent("RethrowStatement")
}

func (this *NopListener) EndTopLevelDeclaration(endToken *scanner.Token) {
	this.LogEvent("TopLevelDeclaration")
}

func (this *NopListener) HandleInvalidTopLevelDeclaration(endToken *scanner.Token) {
	this.LogEvent("InvalidTopLevelDeclaration")
}

func (this *NopListener) BeginTopLevelMember(token *scanner.Token) {
}

func (this *NopListener) BeginFields(declarationKind DeclarationKind, augmentToken *scanner.Token, abstractToken *scanner.Token, externalToken *scanner.Token, staticToken *scanner.Token, covariantToken *scanner.Token, lateToken *scanner.Token, varFinalOrConst *scanner.Token, lastConsumed *scanner.Token) {
}

func (this *NopListener) EndTopLevelFields(augmentToken *scanner.Token, abstractToken *scanner.Token, externalToken *scanner.Token, staticToken *scanner.Token, covariantToken *scanner.Token, lateToken *scanner.Token, varFinalOrConst *scanner.Token, count int, beginToken *scanner.Token, endToken *scanner.Token) {
	this.LogEvent("TopLevelFields")
}

func (this *NopListener) BeginTopLevelMethod(lastConsumed *scanner.Token, augmentToken *scanner.Token, externalToken *scanner.Token) {
}

func (this *NopListener) EndTopLevelMethod(beginToken *scanner.Token, getOrSet *scanner.Token, endToken *scanner.Token) {
	this.LogEvent("TopLevelMethod")
}

func (this *NopListener) BeginTryStatement(token *scanner.Token) {
}

func (this *NopListener) BeginCatchClause(token *scanner.Token) {
}

func (this *NopListener) EndCatchClause(token *scanner.Token) {
	this.LogEvent("CatchClause")
}

func (this *NopListener) HandleCatchBlock(onKeyword *scanner.Token, catchKeyword *scanner.Token, comma *scanner.Token) {
	this.LogEvent("CatchBlock")
}

func (this *NopListener) HandleFinallyBlock(finallyKeyword *scanner.Token) {
	this.LogEvent("FinallyBlock")
}

func (this *NopListener) EndTryStatement(catchCount int, tryKeyword *scanner.Token, finallyKeyword *scanner.Token, endToken *scanner.Token) {
	this.LogEvent("TryStatement")
}

func (this *NopListener) HandleType(beginToken *scanner.Token, questionMark *scanner.Token) {
	this.LogEvent("Type")
}

func (this *NopListener) HandleNonNullAssertExpression(bang *scanner.Token) {
	this.LogEvent("NonNullAssertExpression")
}

func (this *NopListener) HandleNullAssertPattern(bang *scanner.Token) {
	this.LogEvent("NullAssertPattern")
}

func (this *NopListener) HandleNullCheckPattern(question *scanner.Token) {
	this.LogEvent("NullCheckPattern")
}

func (this *NopListener) HandleAssignedVariablePattern(variable *scanner.Token) {
	this.LogEvent("AssignedVariablePattern")
}

func (this *NopListener) HandleDeclaredVariablePattern(keyword *scanner.Token, variable *scanner.Token, inAssignmentPattern bool) {
	this.LogEvent("DeclaredVariablePattern")
}

func (this *NopListener) HandleWildcardPattern(keyword *scanner.Token, wildcard *scanner.Token) {
	this.LogEvent("WildcardPattern")
}

func (this *NopListener) HandleNoName(token *scanner.Token) {
	this.LogEvent("NoName")
}

func (this *NopListener) BeginRecordType(leftBracket *scanner.Token) {
}

func (this *NopListener) EndRecordType(leftBracket *scanner.Token, questionMark *scanner.Token, count int, hasNamedFields bool) {
	this.LogEvent("RecordType")
}

func (this *NopListener) BeginRecordTypeEntry() {
}

func (this *NopListener) EndRecordTypeEntry() {
	this.LogEvent("RecordTypeEntry")
}

func (this *NopListener) BeginRecordTypeNamedFields(leftBracket *scanner.Token) {
}

func (this *NopListener) EndRecordTypeNamedFields(count int, leftBracket *scanner.Token) {
	this.LogEvent("RecordTypeNamedFields")
}

func (this *NopListener) BeginFunctionType(beginToken *scanner.Token) {
}

func (this *NopListener) EndFunctionType(functionToken *scanner.Token, questionMark *scanner.Token) {
	this.LogEvent("FunctionType")
}

func (this *NopListener) BeginTypeArguments(token *scanner.Token) {
}

func (this *NopListener) EndTypeArguments(count int, beginToken *scanner.Token, endToken *scanner.Token) {
	this.LogEvent("TypeArguments")
}

func (this *NopListener) HandleInvalidTypeArguments(token *scanner.Token) {
	this.LogEvent("NoTypeArguments")
}

func (this *NopListener) HandleNoTypeArguments(token *scanner.Token) {
	this.LogEvent("NoTypeArguments")
}

func (this *NopListener) BeginTypeVariable(token *scanner.Token) {
}

func (this *NopListener) HandleTypeVariablesDefined(token *scanner.Token, count int) {
}

func (this *NopListener) EndTypeVariable(token *scanner.Token, index int, extendsOrSuper *scanner.Token, variance *scanner.Token) {
	this.LogEvent("TypeVariable")
}

func (this *NopListener) BeginTypeVariables(token *scanner.Token) {
}

func (this *NopListener) EndTypeVariables(beginToken *scanner.Token, endToken *scanner.Token) {
	this.LogEvent("TypeVariables")
}

func (this *NopListener) ReportVarianceModifierNotEnabled(variance *scanner.Token) {
	if variance != nil {
		this.HandleExperimentNotEnabled(ExperimentalFlagVariance, variance, variance)
	}
}

func (this *NopListener) BeginFunctionExpression(token *scanner.Token) {
}

func (this *NopListener) EndFunctionExpression(beginToken *scanner.Token, endToken *scanner.Token) {
	this.LogEvent("FunctionExpression")
}

func (this *NopListener) BeginVariablesDeclaration(token *scanner.Token, lateToken *scanner.Token, varFinalOrConst *scanner.Token) {
}

func (this *NopListener) EndVariablesDeclaration(count int, endToken *scanner.Token) {
	this.LogEvent("VariablesDeclaration")
}

func (this *NopListener) BeginWhileStatement(token *scanner.Token) {
}

func (this *NopListener) EndWhileStatement(whileKeyword *scanner.Token, endToken *scanner.Token) {
	this.LogEvent("WhileStatement")
}

func (this *NopListener) BeginAsOperatorType(operator *scanner.Token) {
}

func (this *NopListener) EndAsOperatorType(operator *scanner.Token) {
	this.LogEvent("AsOperatorType")
}

func (this *NopListener) HandleAsOperator(operator *scanner.Token) {
	this.LogEvent("AsOperator")
}

func (this *NopListener) HandleCastPattern(operator *scanner.Token) {
	this.LogEvent("CastPattern")
}

func (this *NopListener) HandleAssignmentExpression(token *scanner.Token, endToken *scanner.Token) {
	this.LogEvent("AssignmentExpression")
}

func (this *NopListener) BeginAnonymousMethodInvocation(token *scanner.Token) {
}

func (this *NopListener) EndAnonymousMethodInvocation(beginToken *scanner.Token, functionDefinition *scanner.Token, endToken *scanner.Token, isExpression bool) {
	this.LogEvent("AnonymousMethodInvocation")
}

func (this *NopListener) HandleImplicitFormalParameters(token *scanner.Token) {
	this.LogEvent("ImplicitFormalParameters")
}

func (this *NopListener) BeginBinaryExpression(token *scanner.Token) {
}

func (this *NopListener) EndBinaryExpression(token *scanner.Token, endToken *scanner.Token) {
	this.LogEvent("BinaryExpression")
}

func (this *NopListener) BeginBinaryPattern(token *scanner.Token) {
}

func (this *NopListener) EndBinaryPattern(operatorToken *scanner.Token) {
	this.LogEvent("BinaryPattern")
}

func (this *NopListener) HandleDotAccess(token *scanner.Token, endToken *scanner.Token, isNullAware bool) {
}

func (this *NopListener) HandleCascadeAccess(token *scanner.Token, endToken *scanner.Token, isNullAware bool) {
}

func (this *NopListener) BeginConditionalExpression(question *scanner.Token) {
}

func (this *NopListener) HandleConditionalExpressionColon() {
}

func (this *NopListener) EndConditionalExpression(question *scanner.Token, colon *scanner.Token, endToken *scanner.Token) {
	this.LogEvent("ConditionalExpression")
}

func (this *NopListener) BeginConstExpression(constKeyword *scanner.Token) {
}

func (this *NopListener) EndConstExpression(token *scanner.Token) {
	this.LogEvent("ConstExpression")
}

func (this *NopListener) HandleConstFactory(constKeyword *scanner.Token) {
	this.LogEvent("ConstFactory")
}

func (this *NopListener) BeginForControlFlow(awaitToken *scanner.Token, forToken *scanner.Token) {
}

func (this *NopListener) EndForControlFlow(token *scanner.Token) {
	this.LogEvent("endForControlFlow")
}

func (this *NopListener) EndForInControlFlow(token *scanner.Token) {
	this.LogEvent("endForInControlFlow")
}

func (this *NopListener) BeginIfControlFlow(ifToken *scanner.Token) {
}

func (this *NopListener) HandleThenControlFlow(token *scanner.Token) {
}

func (this *NopListener) HandleElseControlFlow(elseToken *scanner.Token) {
	this.LogEvent("ElseControlFlow")
}

func (this *NopListener) EndIfControlFlow(token *scanner.Token) {
	this.LogEvent("endIfControlFlow")
}

func (this *NopListener) EndIfElseControlFlow(token *scanner.Token) {
	this.LogEvent("endIfElseControlFlow")
}

func (this *NopListener) HandleSpreadExpression(spreadToken *scanner.Token) {
	this.LogEvent("SpreadExpression")
}

func (this *NopListener) HandleNullAwareElement(nullAwareToken *scanner.Token) {
	this.LogEvent("NullAwareElement")
}

func (this *NopListener) HandleRestPattern(dots *scanner.Token, hasSubPattern bool) {
	this.LogEvent("RestPattern")
}

func (this *NopListener) BeginFunctionTypedFormalParameter(token *scanner.Token) {
}

func (this *NopListener) EndFunctionTypedFormalParameter(nameToken *scanner.Token, question *scanner.Token) {
	this.LogEvent("FunctionTypedFormalParameter")
}

func (this *NopListener) HandleIdentifier(token *scanner.Token, context IdentifierContext) {
	this.LogEvent("Identifier")
}

func (this *NopListener) HandleIndexedExpression(question *scanner.Token, openSquareBracket *scanner.Token, closeSquareBracket *scanner.Token) {
	this.LogEvent("IndexedExpression")
}

func (this *NopListener) BeginIsOperatorType(operator *scanner.Token) {
}

func (this *NopListener) EndIsOperatorType(operator *scanner.Token) {
	this.LogEvent("IsOperatorType")
}

func (this *NopListener) HandleIsOperator(isOperator *scanner.Token, not *scanner.Token) {
	this.LogEvent("IsOperator")
}

func (this *NopListener) HandleLiteralBool(token *scanner.Token) {
	this.LogEvent("LiteralBool")
}

func (this *NopListener) HandleBreakStatement(hasTarget bool, breakKeyword *scanner.Token, endToken *scanner.Token) {
	this.LogEvent("BreakStatement")
}

func (this *NopListener) HandleContinueStatement(hasTarget bool, continueKeyword *scanner.Token, endToken *scanner.Token) {
	this.LogEvent("ContinueStatement")
}

func (this *NopListener) HandleEmptyStatement(token *scanner.Token) {
	this.LogEvent("EmptyStatement")
}

func (this *NopListener) BeginAssert(assertKeyword *scanner.Token, kind Assert) {
}

func (this *NopListener) EndAssert(assertKeyword *scanner.Token, kind Assert, leftParenthesis *scanner.Token, commaToken *scanner.Token, endToken *scanner.Token) {
	this.LogEvent("Assert")
}

func (this *NopListener) HandleLiteralDouble(token *scanner.Token) {
	this.LogEvent("LiteralDouble")
}

func (this *NopListener) HandleLiteralDoubleWithSeparators(token *scanner.Token) {
	this.LogEvent("LiteralDoubleWithSeparators")
}

func (this *NopListener) HandleLiteralInt(token *scanner.Token) {
	this.LogEvent("LiteralInt")
}

func (this *NopListener) HandleLiteralIntWithSeparators(token *scanner.Token) {
	this.LogEvent("LiteralIntWithSeparators")
}

func (this *NopListener) HandleLiteralList(count int, leftBracket *scanner.Token, constKeyword *scanner.Token, rightBracket *scanner.Token) {
	this.LogEvent("LiteralList")
}

func (this *NopListener) HandleListPattern(count int, leftBracket *scanner.Token, rightBracket *scanner.Token) {
	this.LogEvent("ListPattern")
}

func (this *NopListener) HandleLiteralSetOrMap(count int, leftBrace *scanner.Token, constKeyword *scanner.Token, rightBrace *scanner.Token, hasSetEntry bool) {
	this.LogEvent("LiteralSetOrMap")
}

func (this *NopListener) HandleMapPattern(count int, leftBrace *scanner.Token, rightBrace *scanner.Token) {
	this.LogEvent("MapPattern")
}

func (this *NopListener) HandleLiteralNull(token *scanner.Token) {
	this.LogEvent("LiteralNull")
}

func (this *NopListener) HandleNativeClause(nativeToken *scanner.Token, hasName bool) {
	this.LogEvent("NativeClause")
}

func (this *NopListener) HandleNamedArgument(colon *scanner.Token) {
	this.LogEvent("NamedArgument")
}

func (this *NopListener) HandlePositionalArgument(token *scanner.Token) {
}

func (this *NopListener) HandlePatternField(colon *scanner.Token) {
	this.LogEvent("PatternField")
}

func (this *NopListener) HandleNamedRecordField(colon *scanner.Token) {
	this.LogEvent("NamedRecordField")
}

func (this *NopListener) HandlePositionalRecordField(token *scanner.Token) {
}

func (this *NopListener) BeginNewExpression(token *scanner.Token) {
}

func (this *NopListener) EndNewExpression(token *scanner.Token) {
	this.LogEvent("NewExpression")
}

func (this *NopListener) HandleNoArguments(token *scanner.Token) {
	this.LogEvent("NoArguments")
}

func (this *NopListener) HandleNoConstructorReferenceContinuationAfterTypeArguments(token *scanner.Token) {
	this.LogEvent("NoConstructorReferenceContinuationAfterTypeArguments")
}

func (this *NopListener) HandleNoIdentifier(token *scanner.Token, identifierContext IdentifierContext) {
	this.LogEvent("NoIdentifier")
}

func (this *NopListener) HandleNoTypeNameInConstructorReference(token *scanner.Token) {
	this.LogEvent("NoTypeNameInConstructorReference")
}

func (this *NopListener) HandleNoType(lastConsumed *scanner.Token) {
	this.LogEvent("NoType")
}

func (this *NopListener) HandleNoTypeVariables(token *scanner.Token) {
	this.LogEvent("NoTypeVariables")
}

func (this *NopListener) HandleOperator(token *scanner.Token) {
	this.LogEvent("Operator")
}

func (this *NopListener) HandleSwitchCaseNoWhenClause(token *scanner.Token) {
	this.LogEvent("SwitchCaseNoWhenClause")
}

func (this *NopListener) HandleSwitchExpressionCasePattern(token *scanner.Token) {
	this.LogEvent("SwitchExpressionCasePattern")
}

func (this *NopListener) HandleSymbolVoid(token *scanner.Token) {
	this.LogEvent("SymbolVoid")
}

func (this *NopListener) HandleOperatorName(operatorKeyword *scanner.Token, token *scanner.Token) {
	this.LogEvent("OperatorName")
}

func (this *NopListener) HandleInvalidOperatorName(operatorKeyword *scanner.Token, token *scanner.Token) {
	this.LogEvent("InvalidOperatorName")
}

func (this *NopListener) HandleParenthesizedCondition(token *scanner.Token, case_ *scanner.Token, when *scanner.Token) {
	this.LogEvent("ParenthesizedCondition")
}

func (this *NopListener) BeginPattern(token *scanner.Token) {
	this.LogEvent("Pattern")
}

func (this *NopListener) BeginPatternGuard(when *scanner.Token) {
	this.LogEvent("PatternGuard")
}

func (this *NopListener) BeginParenthesizedExpressionOrRecordLiteral(token *scanner.Token) {
}

func (this *NopListener) BeginSwitchCaseWhenClause(when *scanner.Token) {
	this.LogEvent("SwitchCaseWhenClause")
}

func (this *NopListener) EndRecordLiteral(token *scanner.Token, count int, constKeyword *scanner.Token) {
	this.LogEvent("RecordLiteral")
}

func (this *NopListener) HandleRecordPattern(token *scanner.Token, count int) {
	this.LogEvent("RecordPattern")
}

func (this *NopListener) EndPattern(token *scanner.Token) {
	this.LogEvent("Pattern")
}

func (this *NopListener) EndPatternGuard(token *scanner.Token) {
	this.LogEvent("PatternGuard")
}

func (this *NopListener) EndParenthesizedExpression(token *scanner.Token) {
	this.LogEvent("ParenthesizedExpression")
}

func (this *NopListener) EndSwitchCaseWhenClause(token *scanner.Token) {
	this.LogEvent("SwitchCaseWhenClause")
}

func (this *NopListener) HandleParenthesizedPattern(token *scanner.Token) {
	this.LogEvent("ParenthesizedPattern")
}

func (this *NopListener) BeginConstantPattern(constKeyword *scanner.Token) {
	this.LogEvent("ConstantPattern")
}

func (this *NopListener) EndConstantPattern(constKeyword *scanner.Token) {
	this.LogEvent("ConstantPattern")
}

func (this *NopListener) HandleObjectPattern(firstIdentifier *scanner.Token, dot *scanner.Token, secondIdentifier *scanner.Token) {
	this.LogEvent("ObjectPattern")
}

func (this *NopListener) HandleQualified(period *scanner.Token) {
	this.LogEvent("Qualified")
}

func (this *NopListener) HandleStringPart(token *scanner.Token) {
	this.LogEvent("StringPart")
}

func (this *NopListener) HandleSuperExpression(token *scanner.Token, context IdentifierContext) {
	this.LogEvent("SuperExpression")
}

func (this *NopListener) BeginSwitchCase(labelCount int, expressionCount int, beginToken *scanner.Token) {
}

func (this *NopListener) EndSwitchCase(labelCount int, expressionCount int, defaultKeyword *scanner.Token, colonAfterDefault *scanner.Token, statementCount int, beginToken *scanner.Token, endToken *scanner.Token) {
	this.LogEvent("SwitchCase")
}

func (this *NopListener) BeginSwitchExpressionCase() {
}

func (this *NopListener) EndSwitchExpressionCase(beginToken *scanner.Token, when *scanner.Token, arrow *scanner.Token, endToken *scanner.Token) {
	this.LogEvent("SwitchExpressionCase")
}

func (this *NopListener) HandleThisExpression(token *scanner.Token, context IdentifierContext) {
	this.LogEvent("ThisExpression")
}

func (this *NopListener) HandleUnaryPostfixAssignmentExpression(token *scanner.Token) {
	this.LogEvent("UnaryPostfixAssignmentExpression")
}

func (this *NopListener) HandleUnaryPrefixExpression(token *scanner.Token) {
	this.LogEvent("UnaryPrefixExpression")
}

func (this *NopListener) HandleRelationalPattern(token *scanner.Token) {
	this.LogEvent("RelationalPattern")
}

func (this *NopListener) HandleUnaryPrefixAssignmentExpression(token *scanner.Token) {
	this.LogEvent("UnaryPrefixAssignmentExpression")
}

func (this *NopListener) BeginFormalParameterDefaultValueExpression() {
}

func (this *NopListener) EndFormalParameterDefaultValueExpression() {
	this.LogEvent("FormalParameterDefaultValueExpression")
}

func (this *NopListener) HandleValuedFormalParameter(equals *scanner.Token, token *scanner.Token, kind FormalParameterKind) {
	this.LogEvent("ValuedFormalParameter")
}

func (this *NopListener) HandleFormalParameterWithoutValue(token *scanner.Token) {
	this.LogEvent("FormalParameterWithoutValue")
}

func (this *NopListener) HandleVoidKeyword(token *scanner.Token) {
	this.LogEvent("VoidKeyword")
}

func (this *NopListener) HandleVoidKeywordWithTypeArguments(token *scanner.Token) {
	this.LogEvent("handleVoidKeywordWithTypeArguments")
}

func (this *NopListener) BeginYieldStatement(token *scanner.Token) {
}

func (this *NopListener) EndYieldStatement(yieldToken *scanner.Token, starToken *scanner.Token, endToken *scanner.Token) {
	this.LogEvent("YieldStatement")
}

func (this *NopListener) EndInvalidYieldStatement(beginToken *scanner.Token, starToken *scanner.Token, endToken *scanner.Token, errorCode *diag.Message) {
	this.LogEvent("InvalidYieldStatement")
}

func (this *NopListener) HandleRecoverableError(message *diag.Message, startToken *scanner.Token, endToken *scanner.Token) {
}

func (this *NopListener) HandleExperimentNotEnabled(experimentalFlag ExperimentalFlag, beginToken *scanner.Token, endToken *scanner.Token) {
	this.HandleRecoverableError(getExperimentNotEnabledMessage(experimentalFlag), beginToken, endToken)
}

func (this *NopListener) HandleErrorToken(token *scanner.Token) {
	this.HandleRecoverableError(AssertionMessage(token), token, token)
}

func (this *NopListener) HandleUnescapeError(message *diag.Message, location *scanner.Token, stringOffset int, length int) {
	this.HandleRecoverableError(message, location, location)
}

func (this *NopListener) HandleInvalidStatement(token *scanner.Token, message *diag.Message) {
	this.HandleRecoverableError(message, token, token)
}

func (this *NopListener) HandleScript(token *scanner.Token) {
	this.LogEvent("Script")
}

func (this *NopListener) HandleTypeArgumentApplication(openAngleBracket *scanner.Token) {
}

func (this *NopListener) HandleNewAsIdentifier(token *scanner.Token) {
}

func (this *NopListener) HandlePatternVariableDeclarationStatement(keyword *scanner.Token, equals *scanner.Token, semicolon *scanner.Token) {
	this.LogEvent("PatternVariableDeclarationStatement")
}

func (this *NopListener) HandlePatternAssignment(equals *scanner.Token) {
	this.LogEvent("PatternAssignment")
}

func (this *NopListener) HandleDotShorthandContext(token *scanner.Token) {
	this.LogEvent("DotShorthandContext")
}

func (this *NopListener) HandleDotShorthandHead(token *scanner.Token) {
	this.LogEvent("DotShorthandHead")
}

func (this *NopListener) BeginConstDotShorthand(token *scanner.Token) {
}

func (this *NopListener) EndConstDotShorthand(token *scanner.Token) {
	this.LogEvent("ConstDotShorthand")
}

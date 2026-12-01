// Port of parser_impl.dart (statements).

package parser

import (
	"github.com/codenameakshay/dartgo/internal/parser/diag"
	"github.com/codenameakshay/dartgo/internal/scanner"
)

func (this *Parser) IsContinueWithLabelAllowed() bool {
	return this.LoopState != LoopStateOutsideLoop
}

func (this *Parser) ParseDottedName(token *scanner.Token) *scanner.Token {
	token = this.EnsureIdentifier(token, IdentifierContextDottedName)
	var firstIdentifier *scanner.Token = token
	var count int = 1
	for nonNull(token.Next).IsA(scanner.TokenTypePeriod) {
		token = this.EnsureIdentifier(nonNull(token.Next), IdentifierContextDottedNameContinuation)
		count++
	}
	this.Listener.HandleDottedName(count, firstIdentifier)
	return token
}

func (this *Parser) ParseFormalParametersOpt(token *scanner.Token, kind MemberKind) *scanner.Token {
	var next *scanner.Token = nonNull(token.Next)
	if next.IsA(scanner.TokenTypeOpenParen) {
		token = this.ParseFormalParameters(token, kind)
	} else {
		this.Listener.HandleNoFormalParameters(next, kind)
	}
	return token
}

func (this *Parser) ParseFormalParametersRequiredOpt(token *scanner.Token, kind MemberKind) *scanner.Token {
	var next *scanner.Token = nonNull(token.Next)
	if !next.IsA(scanner.TokenTypeOpenParen) {
		this.ReportRecoverableError(next, this.MissingParameterMessage(kind))
		next = this.Rewriter().InsertParens(token, false)
	}
	return this.ParseFormalParametersRest(next, kind)
}

func (this *Parser) ParseFormalParameters(token *scanner.Token, kind MemberKind) *scanner.Token {
	return this.ParseFormalParametersRest(nonNull(token.Next), kind)
}

func (this *Parser) ParseFormalParametersRest(token *scanner.Token, kind MemberKind) *scanner.Token {
	var begin *scanner.Token = token
	this.Listener.BeginFormalParameters(begin, kind)
	var parameterCount int = 0
	for {
		var next *scanner.Token = nonNull(token.Next)
		if next.IsA(scanner.TokenTypeCloseParen) {
			token = next
			break
		}
		parameterCount++
		var value *string = next.StringValue()
		if strEq(value, strp("[")) {
			token = this.ParseOptionalPositionalParameters(token, kind)
			token = this.EnsureCloseParen(token, begin)
			break
		} else if strEq(value, strp("{")) {
			token = this.ParseOptionalNamedParameters(token, kind)
			token = this.EnsureCloseParen(token, begin)
			break
		} else if strEq(value, strp("[]")) {
			token = this.RewriteSquareBrackets(token)
			token = this.ParseOptionalPositionalParameters(token, kind)
			token = this.EnsureCloseParen(token, begin)
			break
		}
		token = this.ParseFormalParameter(token, FormalParameterKindRequiredPositional, kind)
		next = nonNull(token.Next)
		if !next.IsA(scanner.TokenTypeComma) {
			var next *scanner.Token = nonNull(token.Next)
			if next.IsA(scanner.TokenTypeCloseParen) {
				token = next
			} else {
				if nonNull(begin.EndGroup()).IsSynthetic() {
					token = this.Rewriter().MoveSynthetic(token, nonNull(begin.EndGroup()))
				} else if next.Kind() == scanner.IDENTIFIER_TOKEN && nonNull(next.Next).Kind() == scanner.IDENTIFIER_TOKEN {
					token = this.RewriteAndRecover(token, diag.ExpectedButGot.WithArguments(","), scanner.NewSyntheticToken(scanner.TokenTypeComma, next.CharOffset()))
					continue
				} else {
					token = this.EnsureCloseParen(token, begin)
				}
			}
			break
		}
		token = next
	}
	this.Listener.EndFormalParameters(parameterCount, begin, token, kind)
	return token
}

func (this *Parser) ParseFormalParameter(token *scanner.Token, parameterKind FormalParameterKind, memberKind MemberKind) *scanner.Token {
	token = this.ParseMetadataStar(token)
	var skippedNonRequiredRequired *scanner.Token
	var next *scanner.Token = nonNull(token.Next)
	var start *scanner.Token = next
	var inFunctionType bool = memberKind == MemberKindGeneralizedFunctionType
	var requiredToken *scanner.Token
	var covariantToken *scanner.Token
	var varFinalOrConst *scanner.Token
	if isModifier(next) {
		if next.IsA(scanner.KeywordRequired) {
			if parameterKind == FormalParameterKindOptionalNamed {
				parameterKind = FormalParameterKindRequiredNamed
				requiredToken = func() *scanner.Token { var _v *scanner.Token = next; token = _v; return _v }()
				next = nonNull(token.Next)
			}
		}
		if isModifier(next) {
			if next.IsA(scanner.KeywordCovariant) {
				switch memberKind {
				case MemberKindStaticMethod, MemberKindTopLevelMethod, MemberKindExtensionNonStaticMethod, MemberKindExtensionStaticMethod, MemberKindExtensionTypeNonStaticMethod, MemberKindExtensionTypeStaticMethod, MemberKindPrimaryConstructor:
					break
				case MemberKindCatch, MemberKindFactory, MemberKindFunctionTypeAlias, MemberKindFunctionTypedParameter, MemberKindGeneralizedFunctionType, MemberKindLocal, MemberKindAnonymousMethod, MemberKindNonStaticMethod, MemberKindNonStaticField, MemberKindStaticField, MemberKindTopLevelField:
					covariantToken = func() *scanner.Token { var _v *scanner.Token = next; token = _v; return _v }()
					next = nonNull(token.Next)
				}
			}
			if isModifier(next) {
				if !inFunctionType {
					if next.IsA(scanner.KeywordVar) {
						varFinalOrConst = func() *scanner.Token { var _v *scanner.Token = next; token = _v; return _v }()
						next = nonNull(token.Next)
					} else if next.IsA(scanner.KeywordFinal) {
						varFinalOrConst = func() *scanner.Token { var _v *scanner.Token = next; token = _v; return _v }()
						next = nonNull(token.Next)
					}
				}
				if isModifier(next) {
					var context *ModifierContext = func() *ModifierContext {
						_c := NewModifierContext(this)
						_c.CovariantToken = covariantToken
						_c.RequiredToken = requiredToken
						_c.SetVarFinalOrConst(varFinalOrConst)
						return _c
					}()
					token = context.ParseFormalParameterModifiers(token, parameterKind, memberKind)
					next = nonNull(token.Next)
					covariantToken = context.CovariantToken
					requiredToken = context.RequiredToken
					varFinalOrConst = context.VarFinalOrConst()
				}
			}
		}
	}
	if requiredToken == nil {
		requiredToken = skippedNonRequiredRequired
	}
	this.Listener.BeginFormalParameter(start, memberKind, requiredToken, covariantToken, varFinalOrConst)
	var beforeType *scanner.Token = token
	var typeInfo TypeInfo = computeType(token, inFunctionType, false, true)
	token = typeInfo.SkipType(token)
	next = nonNull(token.Next)
	if typeInfo == noType && (next.IsA(scanner.TokenTypePeriod) || (next.IsIdentifier() && nonNull(next.Next).IsA(scanner.TokenTypePeriod))) {
		typeInfo = computeType(beforeType, true, false, false)
		token = typeInfo.SkipType(beforeType)
		next = nonNull(token.Next)
	}
	var thisKeyword *scanner.Token
	var superKeyword *scanner.Token
	var periodAfterThisOrSuper *scanner.Token
	var nameContext IdentifierContext = IdentifierContextFormalParameterDeclaration
	if !inFunctionType && (next.IsA(scanner.KeywordThis) || next.IsA(scanner.KeywordSuper)) {
		var originalToken *scanner.Token = token
		if next.IsA(scanner.KeywordThis) {
			thisKeyword = func() *scanner.Token { var _v *scanner.Token = next; token = _v; return _v }()
		} else {
			superKeyword = func() *scanner.Token { var _v *scanner.Token = next; token = _v; return _v }()
		}
		next = nonNull(token.Next)
		if !next.IsA(scanner.TokenTypePeriod) {
			if isOkNextValueInFormalParameter(next) {
				token = originalToken
				next = nonNull(token.Next)
				thisKeyword = func() *scanner.Token { var _v *scanner.Token = nil; superKeyword = _v; return _v }()
			} else {
				next = this.RewriteAndRecover(token, diag.ExpectedButGot.WithArguments("."), scanner.NewSyntheticToken(scanner.TokenTypePeriod, next.CharOffset()))
				periodAfterThisOrSuper = func() *scanner.Token { var _v *scanner.Token = next; token = _v; return _v }()
				next = nonNull(token.Next)
				nameContext = IdentifierContextFieldInitializer
			}
		} else {
			periodAfterThisOrSuper = func() *scanner.Token { var _v *scanner.Token = next; token = _v; return _v }()
			next = nonNull(token.Next)
			nameContext = IdentifierContextFieldInitializer
		}
	}
	if memberKind == MemberKindPrimaryConstructor {
		if varFinalOrConst != nil && !varFinalOrConst.IsA(scanner.KeywordConst) {
			if thisKeyword != nil {
				this.ReportRecoverableError(thisKeyword, diag.InitializingDeclaringParameter)
			} else if superKeyword != nil {
				this.ReportRecoverableError(superKeyword, diag.SuperInitializingDeclaringParameter)
			}
		}
	}
	if next.IsIdentifier() {
		token = next
		next = nonNull(token.Next)
	}
	var beforeInlineFunctionType *scanner.Token
	var typeParam TypeParamOrArgInfo = noTypeParamOrArg
	if next.IsA(scanner.TokenTypeLt) {
		typeParam = computeTypeParamOrArg(token, false, false)
		if typeParam != noTypeParamOrArg {
			var closer *scanner.Token = typeParam.Skip(token)
			if nonNull(closer.Next).IsA(scanner.TokenTypeOpenParen) {
				if varFinalOrConst != nil {
					if memberKind != MemberKindPrimaryConstructor {
						this.ReportRecoverableError(varFinalOrConst, diag.FunctionTypedParameterVar)
					} else {
						if !this.IsPrimaryConstructorsFeatureEnabled {
							this.ReportExperimentNotEnabled(ExperimentalFlagPrimaryConstructors, varFinalOrConst, varFinalOrConst)
						}
					}
				}
				beforeInlineFunctionType = token
				token = nonNull(nonNull(closer.Next).EndGroup())
				next = nonNull(token.Next)
			}
		}
	} else if next.IsA(scanner.TokenTypeOpenParen) {
		if varFinalOrConst != nil {
			if memberKind != MemberKindPrimaryConstructor {
				this.ReportRecoverableError(varFinalOrConst, diag.FunctionTypedParameterVar)
			} else {
				if !this.IsPrimaryConstructorsFeatureEnabled {
					this.ReportExperimentNotEnabled(ExperimentalFlagPrimaryConstructors, varFinalOrConst, varFinalOrConst)
				}
			}
		}
		beforeInlineFunctionType = token
		token = nonNull(next.EndGroup())
		next = nonNull(token.Next)
	}
	var varOrFinal *scanner.Token
	if varFinalOrConst != nil {
		if varFinalOrConst.IsA(scanner.KeywordVar) {
			if this.IsPrimaryConstructorsFeatureEnabled && memberKind != MemberKindPrimaryConstructor {
				this.ReportRecoverableErrorWithToken(varFinalOrConst, diag.ExtraneousModifier)
			}
			varOrFinal = varFinalOrConst
			if typeInfo != noType {
				if memberKind != MemberKindPrimaryConstructor {
					this.ReportRecoverableError(varFinalOrConst, diag.TypeAfterVar)
				} else {
					if !this.IsPrimaryConstructorsFeatureEnabled {
						this.ReportExperimentNotEnabled(ExperimentalFlagPrimaryConstructors, varOrFinal, varOrFinal)
					}
				}
			}
		} else if varFinalOrConst.IsA(scanner.KeywordFinal) {
			if this.IsPrimaryConstructorsFeatureEnabled && memberKind != MemberKindPrimaryConstructor {
				this.ReportRecoverableErrorWithToken(varFinalOrConst, diag.ExtraneousModifier)
			}
			varOrFinal = varFinalOrConst
		}
	}
	var endInlineFunctionType *scanner.Token
	if beforeInlineFunctionType != nil {
		endInlineFunctionType = typeParam.ParseVariables(beforeInlineFunctionType, this)
		this.Listener.BeginFunctionTypedFormalParameter(nonNull(beforeInlineFunctionType.Next))
		token = typeInfo.ParseType(beforeType, this)
		endInlineFunctionType = this.ParseFormalParametersRequiredOpt(endInlineFunctionType, MemberKindFunctionTypedParameter)
		var question *scanner.Token
		if nonNull(endInlineFunctionType.Next).IsA(scanner.TokenTypeQuestion) {
			question = func() *scanner.Token {
				var _v *scanner.Token = nonNull(endInlineFunctionType.Next)
				endInlineFunctionType = _v
				return _v
			}()
		}
		this.Listener.EndFunctionTypedFormalParameter(beforeInlineFunctionType, question)
		if inFunctionType {
			this.ReportRecoverableError(nonNull(beforeInlineFunctionType.Next), diag.InvalidInlineFunctionType)
		}
	} else if inFunctionType {
		token = typeInfo.EnsureTypeOrVoid(beforeType, this)
	} else {
		token = typeInfo.ParseType(beforeType, this)
	}
	var nameToken *scanner.Token
	if periodAfterThisOrSuper != nil {
		token = periodAfterThisOrSuper
	}
	var isNamedParameter bool = parameterKind.IsNamed()
	next = nonNull(token.Next)
	if inFunctionType && !isNamedParameter && !next.IsKeywordOrIdentifier() && beforeInlineFunctionType == nil {
		nameToken = nonNull(token.Next)
		this.Listener.HandleNoName(nameToken)
	} else {
		nameToken = func() *scanner.Token {
			var _v *scanner.Token = this.EnsureIdentifier(token, nameContext)
			token = _v
			return _v
		}()
	}
	if endInlineFunctionType != nil {
		token = endInlineFunctionType
	}
	next = nonNull(token.Next)
	var value *string = next.StringValue()
	var initializerStart *scanner.Token
	var initializerEnd *scanner.Token
	if (strEq(strp("="), value)) || (strEq(strp(":"), value)) {
		var equal *scanner.Token = next
		initializerStart = nonNull(equal.Next)
		this.Listener.BeginFormalParameterDefaultValueExpression()
		token = func() *scanner.Token {
			var _v *scanner.Token = this.ParseExpression(equal)
			initializerEnd = _v
			return _v
		}()
		next = nonNull(token.Next)
		this.Listener.EndFormalParameterDefaultValueExpression()
		this.Listener.HandleValuedFormalParameter(equal, next, parameterKind)
		if parameterKind.IsRequiredPositional() {
			this.ReportRecoverableError(equal, diag.RequiredParameterWithDefault)
		} else if parameterKind.IsOptionalPositional() && (strEq(strp(":"), value)) {
			this.ReportRecoverableError(equal, diag.PositionalParameterWithEquals)
		} else if inFunctionType || memberKind == MemberKindFunctionTypeAlias || memberKind == MemberKindFunctionTypedParameter {
			this.ReportRecoverableError(equal, diag.FunctionTypeDefaultValue)
		}
	} else {
		this.Listener.HandleFormalParameterWithoutValue(next)
	}
	this.Listener.EndFormalParameter(varOrFinal, thisKeyword, superKeyword, periodAfterThisOrSuper, nameToken, initializerStart, initializerEnd, parameterKind, memberKind)
	return token
}

func (this *Parser) ParseVariableInitializerOpt(token *scanner.Token) *scanner.Token {
	if nonNull(token.Next).IsA(scanner.TokenTypeEq) {
		var assignment *scanner.Token = nonNull(token.Next)
		this.Listener.BeginVariableInitializer(assignment)
		token = this.ParseExpression(assignment)
		this.Listener.EndVariableInitializer(assignment)
	} else {
		this.Listener.HandleNoVariableInitializer(token)
	}
	return token
}

func (this *Parser) ParseStatement(token *scanner.Token) *scanner.Token {
	if func() int { _p := this.StatementDepth; this.StatementDepth++; return _p }() > 500 {
		return this.RecoverFromStackOverflow(token)
	}
	var result *scanner.Token = this.ParseStatementX(token)
	this.StatementDepth--
	return result
}

func (this *Parser) ParseStatementX(token *scanner.Token) *scanner.Token {
	if nonNull(token.Next).Kind() == scanner.IDENTIFIER_TOKEN {
		if nonNull(nonNull(token.Next).Next).IsA(scanner.TokenTypeColon) {
			return this.ParseLabeledStatement(token)
		}
		return this.ParseExpressionStatementOrDeclarationAfterModifiers(token, token, nil, nil, nil, nil)
	}
	var value *string = nonNull(token.Next).StringValue()
	if strEq(value, strp("{")) {
		if this.IsPatternsFeatureEnabled && nonNull(nonNull(nonNull(token.Next).EndGroup()).Next).IsA(scanner.TokenTypeEq) {
			return this.ParseExpressionStatement(token)
		} else {
			return this.ParseBlock(token, BlockKindStatement)
		}
	} else if strEq(value, strp("return")) {
		return this.ParseReturnStatement(token)
	} else if (strEq(value, strp("var"))) || (strEq(value, strp("final"))) {
		var varOrFinal *scanner.Token = nonNull(token.Next)
		if !isModifier(nonNull(varOrFinal.Next)) {
			return this.ParseExpressionStatementOrDeclarationAfterModifiers(varOrFinal, token, nil, varOrFinal, nil, nil)
		}
		return this.ParseExpressionStatementOrDeclaration(token, nil)
	} else if strEq(value, strp("if")) {
		return this.ParseIfStatement(token)
	} else if (strEq(value, strp("await"))) && nonNull(nonNull(token.Next).Next).IsA(scanner.KeywordFor) {
		return this.ParseForStatement(nonNull(token.Next), nonNull(token.Next))
	} else if strEq(value, strp("for")) {
		return this.ParseForStatement(token, nil)
	} else if strEq(value, strp("rethrow")) {
		return this.ParseRethrowStatement(token)
	} else if strEq(value, strp("while")) {
		return this.ParseWhileStatement(token)
	} else if strEq(value, strp("do")) {
		return this.ParseDoWhileStatement(token)
	} else if strEq(value, strp("try")) {
		return this.ParseTryStatement(token)
	} else if strEq(value, strp("switch")) {
		return this.ParseSwitchStatement(token)
	} else if strEq(value, strp("break")) {
		return this.ParseBreakStatement(token)
	} else if strEq(value, strp("continue")) {
		return this.ParseContinueStatement(token)
	} else if strEq(value, strp("assert")) {
		return this.ParseAssertStatement(token)
	} else if strEq(value, strp(";")) {
		return this.ParseEmptyStatement(token)
	} else if strEq(value, strp("yield")) {
		switch this.AsyncState {
		case AsyncModifierSync:
			if nonNull(nonNull(token.Next).Next).IsA(scanner.TokenTypeColon) {
				return this.ParseLabeledStatement(token)
			}
			if this.LooksLikeYieldStatement(token, AwaitOrYieldContextStatement) {
				return this.ParseYieldStatement(token)
			}
			return this.ParseExpressionStatementOrDeclaration(token, nil)
		case AsyncModifierSyncStar, AsyncModifierAsyncStar:
			return this.ParseYieldStatement(token)
		case AsyncModifierAsync:
			return this.ParseYieldStatement(token)
		}
	} else if strEq(value, strp("const")) {
		return this.ParseExpressionStatementOrConstDeclaration(token)
	} else if strEq(value, strp("await")) {
		if this.InPlainSync() {
			if !this.LooksLikeAwaitExpression(token, AwaitOrYieldContextStatement) {
				return this.ParseExpressionStatementOrDeclaration(token, nil)
			}
		}
		return this.ParseExpressionStatement(token)
	} else if (strEq(value, strp("set"))) && nonNull(nonNull(token.Next).Next).IsIdentifier() {
		this.ReportRecoverableErrorWithToken(nonNull(token.Next), diag.UnexpectedToken)
		return this.ParseStatementX(nonNull(token.Next))
	} else if nonNull(token.Next).IsIdentifier() {
		if nonNull(nonNull(token.Next).Next).IsA(scanner.TokenTypeColon) {
			return this.ParseLabeledStatement(token)
		}
		return this.ParseExpressionStatementOrDeclaration(token, nil)
	} else {
		return this.ParseExpressionStatementOrDeclaration(token, nil)
	}
	panic("unreachable")
}

func (this *Parser) ParseYieldStatement(token *scanner.Token) *scanner.Token {
	var begin *scanner.Token = func() *scanner.Token { var _v *scanner.Token = nonNull(token.Next); token = _v; return _v }()
	this.Listener.BeginYieldStatement(begin)
	var starToken *scanner.Token
	if nonNull(token.Next).IsA(scanner.TokenTypeStar) {
		starToken = func() *scanner.Token { var _v *scanner.Token = nonNull(token.Next); token = _v; return _v }()
	}
	token = this.ParseExpression(token)
	token = this.EnsureSemicolon(token)
	if this.InGenerator() {
		this.Listener.EndYieldStatement(begin, starToken, token)
	} else {
		var errorCode *diag.Message = diag.YieldNotGenerator
		this.ReportRecoverableError(begin, errorCode)
		this.Listener.EndInvalidYieldStatement(begin, starToken, token, errorCode)
	}
	return token
}

func (this *Parser) ParseReturnStatement(token *scanner.Token) *scanner.Token {
	var begin *scanner.Token = func() *scanner.Token { var _v *scanner.Token = nonNull(token.Next); token = _v; return _v }()
	this.Listener.BeginReturnStatement(begin)
	var next *scanner.Token = nonNull(token.Next)
	if next.IsA(scanner.TokenTypeSemicolon) {
		this.Listener.EndReturnStatement(false, begin, next)
		return next
	}
	token = this.ParseExpression(token)
	token = this.EnsureSemicolon(token)
	this.Listener.EndReturnStatement(true, begin, token)
	if this.InGenerator() {
		this.Listener.HandleInvalidStatement(begin, diag.GeneratorReturnsValue)
	}
	return token
}

func (this *Parser) ParseLabel(token *scanner.Token) *scanner.Token {
	token = nonNull(this.EnsureIdentifier(token, IdentifierContextLabelDeclaration).Next)
	this.Listener.HandleLabel(token)
	return token
}

func (this *Parser) ParseLabeledStatement(token *scanner.Token) *scanner.Token {
	var next *scanner.Token = nonNull(token.Next)
	var labelCount int = 0
	for _first := true; _first || next.IsIdentifier() && nonNull(next.Next).IsA(scanner.TokenTypeColon); _first = false {
		token = this.ParseLabel(token)
		next = nonNull(token.Next)
		labelCount++
	}
	this.Listener.BeginLabeledStatement(next, labelCount)
	token = this.ParseStatement(token)
	this.Listener.EndLabeledStatement(labelCount)
	return token
}

func (this *Parser) ParseExpressionStatement(token *scanner.Token) *scanner.Token {
	var beginToken *scanner.Token = nonNull(token.Next)
	token = this.ParseExpression(token)
	token = this.EnsureSemicolon(token)
	this.Listener.HandleExpressionStatement(beginToken, token)
	return token
}

func (this *Parser) parsePrecedenceExpressionLoop(precedence int, allowCascades bool, typeArg TypeParamOrArgInfo, token *scanner.Token, constantPatternContext ConstantPatternContext, isDotShorthand bool) *scanner.Token {
	var next *scanner.Token = nonNull(token.Next)
	var type_ *scanner.TokenType = next.Type
	var tokenLevel int = this.computePrecedence(next, false)
	if constantPatternContext != ConstantPatternContextNone {
		if type_ == scanner.TokenTypeBang {
			if tokenLevel == scanner.POSTFIX_PRECEDENCE {
				return token
			} else if nonNull(next.Next).IsA(scanner.TokenTypeQuestion) {
				return token
			}
		} else if type_ == scanner.TokenTypeAs {
			return token
		}
	}
	constantPatternContext = this.checkForInvalidConstantPatternOperator(constantPatternContext, precedence, token, next, type_, tokenLevel)
	if tokenLevel < precedence {
		if this.recoverAtPrecedenceLevel && !this.currentlyRecovering {
			if this.attemptPrecedenceLevelRecovery(token, precedence, -1, allowCascades, typeArg) {
				return this.parsePrecedenceExpressionLoop(precedence, allowCascades, typeArg, token, ConstantPatternContextNone, false)
			}
		}
		return token
	}
	var level int = tokenLevel
	var lastBinaryExpressionLevel int = -1
	var lastCascade *scanner.Token
	var cascadeSectionCount int = 0
	for {
		var operator *scanner.Token = next
		if cascadeSectionCount > 0 && tokenLevel != scanner.CASCADE_PRECEDENCE {
			this.Listener.HandleCascadeExpressionEnd(cascadeSectionCount)
			cascadeSectionCount = 0
		}
		if tokenLevel == scanner.CASCADE_PRECEDENCE {
			if !allowCascades {
				return token
			} else if lastCascade != nil && next.IsA(scanner.TokenTypeQuestionPeriodPeriod) {
				this.ReportRecoverableError(next, diag.NullAwareCascadeOutOfOrder)
			}
			lastCascade = next
			token = this.ParseCascadeExpression(token)
			cascadeSectionCount++
		} else if tokenLevel == scanner.ASSIGNMENT_PRECEDENCE {
			var next *scanner.Token = nonNull(token.Next)
			if nonNull(next.Next).IsA(scanner.TokenTypeGtEq) {
				this.ReportExperimentNotEnabled(ExperimentalFlagTripleShift, next, nonNull(next.Next))
				next = this.Rewriter().ReplaceNextTokensWithSyntheticToken(token, 2, scanner.TokenTypeGtGtGtEq)
				operator = next
			}
			token = this.parseExpression(next, allowCascades)
			this.Listener.HandleAssignmentExpression(operator, token)
		} else if tokenLevel == scanner.POSTFIX_PRECEDENCE {
			if (type_ == scanner.TokenTypePlusPlus) || (type_ == scanner.TokenTypeMinusMinus) {
				this.Listener.HandleUnaryPostfixAssignmentExpression(nonNull(token.Next))
				token = next
			} else if type_ == scanner.TokenTypeBang {
				this.Listener.HandleNonNullAssertExpression(next)
				token = next
			}
		} else if tokenLevel == scanner.SELECTOR_PRECEDENCE {
			if (type_ == scanner.TokenTypePeriod) || (type_ == scanner.TokenTypeQuestionPeriod) {
				var dot *scanner.Token = nonNull(token.Next)
				var afterDot *scanner.Token = nonNull(dot.Next)
				if this.isAnonymousMethodsFeatureEnabled && this.beginsAnonymousMethod(afterDot) {
					token = this.parseAnonymousMethod(dot, afterDot)
				} else {
					token = this.ParsePrimary(dot, IdentifierContextExpressionContinuation, constantPatternContext)
					if isDotShorthand {
						this.Listener.HandleDotShorthandHead(dot)
						isDotShorthand = false
					} else {
						this.Listener.HandleDotAccess(operator, token, (type_ == scanner.TokenTypeQuestionPeriod))
					}
					var bangToken *scanner.Token = token
					if nonNull(token.Next).IsA(scanner.TokenTypeBang) {
						bangToken = nonNull(token.Next)
					}
					typeArg = computeMethodTypeArguments(bangToken)
					if typeArg != noTypeParamOrArg {
						if bangToken.IsA(scanner.TokenTypeBang) {
							this.Listener.HandleNonNullAssertExpression(bangToken)
						}
						token = typeArg.ParseArguments(bangToken, this)
						if !nonNull(token.Next).IsA(scanner.TokenTypeOpenParen) {
							if constantPatternContext != ConstantPatternContextNone {
								this.ReportRecoverableError(nonNull(bangToken.Next), diag.InvalidConstantPatternGeneric)
							}
							this.Listener.HandleTypeArgumentApplication(nonNull(bangToken.Next))
							typeArg = noTypeParamOrArg
						}
					}
				}
			} else if (type_ == scanner.TokenTypeOpenParen) || (type_ == scanner.TokenTypeOpenSquareBracket) {
				token = this.ParseArgumentOrIndexStar(token, typeArg, false)
			} else if type_ == scanner.TokenTypeQuestion {
				token = this.ParseArgumentOrIndexStar(token, typeArg, true)
			} else if type_ == scanner.TokenTypeIndex {
				this.RewriteSquareBrackets(token)
				token = this.ParseArgumentOrIndexStar(token, noTypeParamOrArg, false)
			} else if type_ == scanner.TokenTypeBang {
				this.Listener.HandleNonNullAssertExpression(nonNull(token.Next))
				token = next
			} else {
				this.ReportRecoverableErrorWithToken(nonNull(token.Next), diag.UnexpectedToken)
				token = next
			}
		} else if type_ == scanner.TokenTypeIs {
			token = this.ParseIsOperatorRest(token)
		} else if type_ == scanner.TokenTypeAs {
			token = this.ParseAsOperatorRest(token)
		} else if type_ == scanner.TokenTypeQuestion {
			token = this.ParseConditionalExpressionRest(token)
		} else {
			if level == scanner.EQUALITY_PRECEDENCE || level == scanner.RELATIONAL_PRECEDENCE {
				if lastBinaryExpressionLevel == level {
					this.ReportRecoverableError(next, diag.EqualityCannotBeEqualityOperand)
				} else {
					lastBinaryExpressionLevel = level
				}
			}
			if next.IsA(scanner.TokenTypeGtGt) && next.CharEnd() == nonNull(next.Next).CharOffset() {
				if nonNull(next.Next).IsA(scanner.TokenTypeGt) {
					this.ReportExperimentNotEnabled(ExperimentalFlagTripleShift, next, nonNull(next.Next))
					next = this.Rewriter().ReplaceNextTokensWithSyntheticToken(token, 2, scanner.TokenTypeGtGtGt)
					operator = next
				}
			}
			this.Listener.BeginBinaryExpression(next)
			token = this.ParsePrecedenceExpression(nonNull(token.Next), level+1, allowCascades, ConstantPatternContextNone)
			this.Listener.EndBinaryExpression(operator, token)
		}
		next = nonNull(token.Next)
		type_ = next.Type
		tokenLevel = this.computePrecedence(next, false)
		if constantPatternContext != ConstantPatternContextNone {
			if type_ == scanner.TokenTypeBang {
				if tokenLevel == scanner.POSTFIX_PRECEDENCE {
					break
				} else if nonNull(next.Next).IsA(scanner.TokenTypeQuestion) {
					break
				}
			} else if type_ == scanner.TokenTypeAs {
				break
			}
		}
		constantPatternContext = this.checkForInvalidConstantPatternOperator(constantPatternContext, precedence, token, next, type_, tokenLevel)
		if this.recoverAtPrecedenceLevel && !this.currentlyRecovering {
			if this.attemptPrecedenceLevelRecovery(token, precedence, level, allowCascades, typeArg) {
				next = nonNull(token.Next)
				type_ = next.Type
				tokenLevel = this.computePrecedence(next, false)
			}
		}
		if tokenLevel <= level {
			if tokenLevel < precedence {
				break
			}
			level = tokenLevel
		} else {
			break
		}
	}
	if cascadeSectionCount > 0 {
		this.Listener.HandleCascadeExpressionEnd(cascadeSectionCount)
	}
	return token
}

func (this *Parser) ParseExpressionStatementOrConstDeclaration(start *scanner.Token) *scanner.Token {
	var constToken *scanner.Token = nonNull(start.Next)
	if !isModifier(nonNull(constToken.Next)) {
		var typeInfo TypeInfo = computeType(constToken, false, false, false)
		if typeInfo == noType {
			var next *scanner.Token = nonNull(constToken.Next)
			if !next.IsIdentifier() {
				return this.ParseExpressionStatement(start)
			}
			next = nonNull(next.Next)
			if !(next.IsA(scanner.TokenTypeEq) || next.IsKeywordOrIdentifier() || next.IsA(scanner.TokenTypeSemicolon) || next.IsA(scanner.TokenTypeComma) || next.IsA(scanner.TokenTypeOpenCurlyBracket)) {
				return this.ParseExpressionStatement(start)
			}
		}
		return this.ParseExpressionStatementOrDeclarationAfterModifiers(constToken, start, nil, constToken, typeInfo, nil)
	}
	return this.ParseExpressionStatementOrDeclaration(start, nil)
}

func (this *Parser) ParseExpressionStatementOrDeclaration(start *scanner.Token, forPartsContext *ForPartsContext) *scanner.Token {
	var token *scanner.Token = start
	var next *scanner.Token = nonNull(token.Next)
	if next.IsA(scanner.TokenTypeAt) {
		token = this.ParseMetadataStar(token)
		next = nonNull(token.Next)
	}
	var lateToken *scanner.Token
	var varFinalOrConst *scanner.Token
	if isModifier(next) {
		if next.IsA(scanner.KeywordAugment) && nonNull(next.Next).IsA(scanner.KeywordSuper) {
			return this.ParseExpressionStatement(start)
		} else if next.IsA(scanner.KeywordVar) || next.IsA(scanner.KeywordFinal) || next.IsA(scanner.KeywordConst) {
			varFinalOrConst = func() *scanner.Token { var _v *scanner.Token = nonNull(token.Next); token = _v; return _v }()
			next = nonNull(token.Next)
		} else if next.IsA(scanner.KeywordLate) {
			lateToken = func() *scanner.Token { var _v *scanner.Token = next; token = _v; return _v }()
			next = nonNull(token.Next)
			if isModifier(next) && (next.IsA(scanner.KeywordVar) || next.IsA(scanner.KeywordFinal)) {
				varFinalOrConst = func() *scanner.Token { var _v *scanner.Token = next; token = _v; return _v }()
				next = nonNull(token.Next)
			}
		}
		if isModifier(next) {
			var context *ModifierContext = func() *ModifierContext {
				_c := NewModifierContext(this)
				_c.LateToken = lateToken
				_c.SetVarFinalOrConst(varFinalOrConst)
				return _c
			}()
			token = context.ParseVariableDeclarationModifiers(token)
			next = nonNull(token.Next)
			lateToken = context.LateToken
			varFinalOrConst = context.VarFinalOrConst()
		}
	}
	return this.ParseExpressionStatementOrDeclarationAfterModifiers(token, start, lateToken, varFinalOrConst, nil, forPartsContext)
}

func (this *Parser) ParseExpressionStatementOrDeclarationAfterModifiers(beforeType *scanner.Token, start *scanner.Token, lateToken *scanner.Token, varFinalOrConst *scanner.Token, typeInfo TypeInfo, forPartsContext *ForPartsContext) *scanner.Token {
	if this.IsPatternsFeatureEnabled && varFinalOrConst != nil && (varFinalOrConst.IsA(scanner.KeywordVar) || varFinalOrConst.IsA(scanner.KeywordFinal)) {
		var afterOuterPattern *scanner.Token = this.SkipOuterPattern(beforeType)
		if afterOuterPattern != nil && (nonNull(afterOuterPattern.Next).IsA(scanner.TokenTypeEq) || (forPartsContext != nil && nonNull(afterOuterPattern.Next).IsA(scanner.KeywordIn))) {
			if lateToken != nil {
				this.ReportRecoverableError(lateToken, diag.LatePatternVariableDeclaration)
			}
			if !nonNull(start.Next).IsA(scanner.TokenTypeAt) {
				this.Listener.BeginMetadataStar(nonNull(start.Next))
				this.Listener.EndMetadataStar(0)
			}
			if forPartsContext != nil {
				forPartsContext.PatternKeyword = varFinalOrConst
				return this.ParsePattern(beforeType, PatternContextDeclaration, 1)
			} else {
				return this.ParsePatternVariableDeclarationStatement(beforeType, start, varFinalOrConst)
			}
		}
	}
	if typeInfo == nil {
		typeInfo = computeType(beforeType, false, false, false)
	}
	var token *scanner.Token = typeInfo.SkipType(beforeType)
	var next *scanner.Token = nonNull(token.Next)
	if forPartsContext != nil {
		if lateToken != nil {
			this.ReportRecoverableErrorWithToken(lateToken, diag.ExtraneousModifier)
		}
	} else {
		if this.LooksLikeLocalFunction(next) {
			if varFinalOrConst != nil {
				this.ReportRecoverableErrorWithToken(varFinalOrConst, diag.ExtraneousModifier)
			} else if lateToken != nil {
				this.ReportRecoverableErrorWithToken(lateToken, diag.ExtraneousModifier)
			}
			if !nonNull(start.Next).IsA(scanner.TokenTypeAt) {
				this.Listener.BeginMetadataStar(nonNull(start.Next))
				this.Listener.EndMetadataStar(0)
			}
			var beforeFormals *scanner.Token = computeTypeParamOrArg(next, false, false).ParseVariables(next, this)
			this.Listener.BeginLocalFunctionDeclaration(nonNull(start.Next))
			token = typeInfo.ParseType(beforeType, this)
			return this.ParseNamedFunctionRest(token, nonNull(start.Next), beforeFormals, false)
		}
	}
	if beforeType == start && typeInfo.IsNullable() && typeInfo.CouldBeExpression() {
		if !looksLikeName(next) {
			this.ReportRecoverableError(next, diag.ExpectedIdentifier.WithArguments(next))
			next = this.Rewriter().InsertSyntheticIdentifier(next, "")
		}
		var afterIdentifier *scanner.Token = nonNull(next.Next)
		if afterIdentifier.IsA(scanner.TokenTypeEq) {
			var originalListener Listener = this.Listener
			var originalRewriter TokenStreamRewriter = this.CachedRewriter
			this.Listener = NewNullListener()
			var undoableTokenStreamRewriter *UndoableTokenStreamRewriter = NewUndoableTokenStreamRewriter()
			this.CachedRewriter = undoableTokenStreamRewriter
			var afterExpression *scanner.Token = nonNull(this.ParseExpressionWithoutCascade(afterIdentifier).Next)
			undoableTokenStreamRewriter.Undo()
			this.Listener = originalListener
			this.CachedRewriter = originalRewriter
			if afterExpression.IsA(scanner.TokenTypeColon) {
				typeInfo = noType
				token = start
				next = nonNull(token.Next)
			}
		} else if !afterIdentifier.IsKeyword() && !(afterIdentifier.IsA(scanner.TokenTypeSemicolon) || afterIdentifier.IsA(scanner.TokenTypeComma) || afterIdentifier.IsA(scanner.TokenTypeCloseParen) || afterIdentifier.IsA(scanner.TokenTypeEof)) {
			typeInfo = noType
			token = start
			next = nonNull(token.Next)
		}
	}
	if token == start {
		if forPartsContext != nil {
			return start
		} else {
			return this.ParseExpressionStatement(start)
		}
	}
	if next.Type.IsBuiltIn() && beforeType == start && typeInfo.CouldBeExpression() {
		if next.IsA(scanner.KeywordAs) || next.IsA(scanner.KeywordIs) {
			var kind int = nonNull(next.Next).Kind()
			if scanner.EQ_TOKEN != kind && scanner.SEMICOLON_TOKEN != kind && scanner.COMMA_TOKEN != kind {
				if forPartsContext != nil {
					if !nonNull(next.Next).IsA(scanner.KeywordIn) {
						return start
					}
				} else {
					return this.ParseExpressionStatement(start)
				}
			}
		}
	}
	if next.IsIdentifier() {
		if varFinalOrConst == nil {
			if typeInfo == noType {
				this.ReportRecoverableError(next, diag.MissingConstFinalVarOrType)
			}
		} else if varFinalOrConst.IsA(scanner.KeywordVar) {
			if typeInfo != noType {
				this.ReportRecoverableError(varFinalOrConst, diag.TypeAfterVar)
			}
		}
	}
	if !nonNull(start.Next).IsA(scanner.TokenTypeAt) {
		this.Listener.BeginMetadataStar(nonNull(start.Next))
		this.Listener.EndMetadataStar(0)
	}
	if nonNull(beforeType.Next).IsA(scanner.TokenTypeLt) {
		this.InsertSyntheticIdentifier(beforeType, IdentifierContextLocalVariableDeclaration, diag.ExpectedIdentifier.WithArguments(nonNull(beforeType.Next)), nil)
		typeInfo = computeType(beforeType, true, false, false)
	}
	token = typeInfo.ParseType(beforeType, this)
	next = nonNull(token.Next)
	this.Listener.BeginVariablesDeclaration(next, lateToken, varFinalOrConst)
	if forPartsContext == nil {
		token = this.ParseVariablesDeclarationRest(token, true)
	}
	return token
}

func (this *Parser) ParseVariablesDeclarationRest(token *scanner.Token, endWithSemicolon bool) *scanner.Token {
	var count int = 1
	token = this.ParseOptionallyInitializedIdentifier(token)
	for nonNull(token.Next).IsA(scanner.TokenTypeComma) {
		token = this.ParseOptionallyInitializedIdentifier(nonNull(token.Next))
		count++
	}
	if endWithSemicolon {
		var semicolon *scanner.Token = this.EnsureSemicolon(token)
		this.Listener.EndVariablesDeclaration(count, semicolon)
		return semicolon
	} else {
		this.Listener.EndVariablesDeclaration(count, nil)
		return token
	}
}

func (this *Parser) ParseIfStatement(token *scanner.Token) *scanner.Token {
	var ifToken *scanner.Token = nonNull(token.Next)
	this.Listener.BeginIfStatement(ifToken)
	token = this.EnsureParenthesizedCondition(ifToken, this.IsPatternsFeatureEnabled)
	var thenBeginToken *scanner.Token = nonNull(token.Next)
	this.Listener.BeginThenStatement(thenBeginToken)
	token = this.ParseStatement(token)
	this.Listener.EndThenStatement(thenBeginToken, token)
	var elseToken *scanner.Token = nil
	if nonNull(token.Next).IsA(scanner.KeywordElse) {
		elseToken = nonNull(token.Next)
		this.Listener.BeginElseStatement(elseToken)
		token = this.ParseStatement(elseToken)
		this.Listener.EndElseStatement(elseToken, token)
	}
	this.Listener.EndIfStatement(ifToken, elseToken, token)
	return token
}

func (this *Parser) ParseForStatement(token *scanner.Token, awaitToken *scanner.Token) *scanner.Token {
	var forToken *scanner.Token = func() *scanner.Token { var _v *scanner.Token = nonNull(token.Next); token = _v; return _v }()
	this.Listener.BeginForStatement(forToken)
	var forPartsContext *ForPartsContext = NewForPartsContext()
	token = this.ParseForLoopPartsStart(awaitToken, forToken, forPartsContext)
	var patternKeyword *scanner.Token = forPartsContext.PatternKeyword
	if patternKeyword != nil {
		if nonNull(token.Next).IsA(scanner.TokenTypeEq) {
			var equals *scanner.Token = nonNull(token.Next)
			token = this.ParseExpression(equals)
			this.Listener.HandleForInitializerPatternVariableAssignment(patternKeyword, equals)
			return this.ParseForRest(awaitToken, token, forToken)
		} else {
			return this.ParseForInRest(token, awaitToken, forToken, patternKeyword, nil)
		}
	}
	var identifier *scanner.Token = nonNull(token.Next)
	token = this.ParseForLoopPartsMid(token, awaitToken, forToken)
	if nonNull(token.Next).IsA(scanner.KeywordIn) || nonNull(token.Next).IsA(scanner.TokenTypeColon) {
		return this.ParseForInRest(token, awaitToken, forToken, nil, identifier)
	} else {
		return this.ParseForRest(awaitToken, token, forToken)
	}
}

func (this *Parser) ParseForLoopPartsStart(awaitToken *scanner.Token, forToken *scanner.Token, forPartsContext *ForPartsContext) *scanner.Token {
	var leftParenthesis *scanner.Token = nonNull(forToken.Next)
	if !leftParenthesis.IsA(scanner.TokenTypeOpenParen) {
		this.ReportRecoverableError(leftParenthesis, diag.ExpectedButGot.WithArguments("("))
		var openParen *scanner.Token = this.Rewriter().InsertToken(forToken, scanner.NewSyntheticBeginToken(scanner.TokenTypeOpenParen, leftParenthesis.Offset, nil))
		var token *scanner.Token
		if awaitToken != nil {
			token = this.Rewriter().InsertSyntheticIdentifier(openParen, "")
			token = this.Rewriter().InsertSyntheticKeyword(token, scanner.KeywordIn)
			token = this.Rewriter().InsertSyntheticIdentifier(token, "")
		} else {
			token = this.Rewriter().InsertSyntheticToken(openParen, scanner.TokenTypeSemicolon)
			token = this.Rewriter().InsertSyntheticToken(token, scanner.TokenTypeSemicolon)
		}
		openParen.SetEndGroup(func() *scanner.Token {
			var _v *scanner.Token = this.Rewriter().InsertToken(token, scanner.NewSyntheticToken(scanner.TokenTypeCloseParen, leftParenthesis.Offset))
			token = _v
			return _v
		}())
		token = this.Rewriter().InsertSyntheticIdentifier(token, "")
		this.Rewriter().InsertSyntheticToken(token, scanner.TokenTypeSemicolon)
		leftParenthesis = openParen
	}
	return this.ParseExpressionStatementOrDeclaration(leftParenthesis, forPartsContext)
}

func (this *Parser) ParseForLoopPartsMid(token *scanner.Token, awaitToken *scanner.Token, forToken *scanner.Token) *scanner.Token {
	if token != forToken.Next {
		token = this.ParseVariablesDeclarationRest(token, false)
		this.Listener.HandleForInitializerLocalVariableDeclaration(token, nonNull(token.Next).IsA(scanner.KeywordIn) || nonNull(token.Next).IsA(scanner.TokenTypeColon))
	} else if nonNull(token.Next).IsA(scanner.TokenTypeSemicolon) {
		this.Listener.HandleForInitializerEmptyStatement(nonNull(token.Next))
	} else {
		token = this.ParseExpression(token)
		this.Listener.HandleForInitializerExpressionStatement(token, nonNull(token.Next).IsA(scanner.KeywordIn) || nonNull(token.Next).IsA(scanner.TokenTypeColon) || (awaitToken != nil && nonNull(token.Next).IsA(scanner.TokenTypeCloseParen)))
	}
	var next *scanner.Token = nonNull(token.Next)
	if next.IsA(scanner.TokenTypeSemicolon) {
		if awaitToken != nil {
			this.ReportRecoverableError(awaitToken, diag.InvalidAwaitFor)
		}
	} else if !next.IsA(scanner.KeywordIn) {
		if next.IsA(scanner.TokenTypeColon) {
			this.ReportRecoverableError(next, diag.ColonInPlaceOfIn)
		} else if awaitToken != nil {
			this.ReportRecoverableError(next, diag.ExpectedButGot.WithArguments("in"))
			token.SetNext(func() *scanner.Token {
				_c := scanner.NewSyntheticKeywordToken(scanner.KeywordIn, next.Offset)
				_c.SetNext(next)
				return _c
			}())
		}
	}
	return token
}

func (this *Parser) ParseForRest(awaitToken *scanner.Token, token *scanner.Token, forToken *scanner.Token) *scanner.Token {
	token = this.ParseForLoopPartsRest(token, forToken, awaitToken)
	this.Listener.BeginForStatementBody(nonNull(token.Next))
	var savedLoopState LoopState = this.LoopState
	this.LoopState = LoopStateInsideLoop
	token = this.ParseStatement(token)
	this.LoopState = savedLoopState
	this.Listener.EndForStatementBody(token)
	this.Listener.EndForStatement(token)
	return token
}

func (this *Parser) ParseForLoopPartsRest(token *scanner.Token, forToken *scanner.Token, awaitToken *scanner.Token) *scanner.Token {
	var leftParenthesis *scanner.Token = nonNull(forToken.Next)
	var leftSeparator *scanner.Token = this.EnsureSemicolon(token)
	if nonNull(leftSeparator.Next).IsA(scanner.TokenTypeSemicolon) {
		token = this.ParseEmptyStatement(leftSeparator)
	} else {
		token = this.ParseExpressionStatement(leftSeparator)
	}
	var rightSeparator *scanner.Token = token
	var expressionCount int = 0
	for {
		var next *scanner.Token = nonNull(token.Next)
		if next.IsA(scanner.TokenTypeCloseParen) {
			token = next
			break
		}
		token = nonNull(this.ParseExpression(token).Next)
		expressionCount++
		if !token.IsA(scanner.TokenTypeComma) {
			break
		}
	}
	if token != leftParenthesis.EndGroup() {
		this.ReportRecoverableErrorWithToken(token, diag.UnexpectedToken)
		token = nonNull(leftParenthesis.EndGroup())
	}
	this.Listener.HandleForLoopParts(forToken, leftParenthesis, leftSeparator, rightSeparator, expressionCount)
	return token
}

func (this *Parser) ParseForInRest(token *scanner.Token, awaitToken *scanner.Token, forToken *scanner.Token, patternKeyword *scanner.Token, identifier *scanner.Token) *scanner.Token {
	token = this.ParseForInLoopPartsRest(token, awaitToken, forToken, patternKeyword, identifier)
	this.Listener.BeginForInBody(nonNull(token.Next))
	var savedLoopState LoopState = this.LoopState
	this.LoopState = LoopStateInsideLoop
	token = this.ParseStatement(token)
	this.LoopState = savedLoopState
	this.Listener.EndForInBody(token)
	this.Listener.EndForIn(token)
	return token
}

func (this *Parser) ParseForInLoopPartsRest(token *scanner.Token, awaitToken *scanner.Token, forToken *scanner.Token, patternKeyword *scanner.Token, identifier *scanner.Token) *scanner.Token {
	var inKeyword *scanner.Token = nonNull(token.Next)
	if awaitToken != nil && !this.InAsync() {
		this.ReportRecoverableError(awaitToken, diag.AwaitForNotAsync)
	}
	if identifier != nil {
		if !identifier.IsIdentifier() {
			this.ReportRecoverableErrorWithToken(identifier, diag.ExpectedIdentifier)
		} else if identifier != token {
			if nonNull(identifier.Next).IsA(scanner.TokenTypeEq) {
				this.ReportRecoverableError(nonNull(identifier.Next), diag.InitializedVariableInForEach)
			} else {
				this.ReportRecoverableErrorWithToken(nonNull(identifier.Next), diag.UnexpectedToken)
			}
		}
	}
	this.Listener.BeginForInExpression(nonNull(inKeyword.Next))
	token = this.ParseExpression(inKeyword)
	token = this.EnsureCloseParen(token, nonNull(forToken.Next))
	this.Listener.EndForInExpression(token)
	this.Listener.HandleForInLoopParts(awaitToken, forToken, nonNull(forToken.Next), patternKeyword, inKeyword)
	return token
}

func (this *Parser) ParseWhileStatement(token *scanner.Token) *scanner.Token {
	var whileToken *scanner.Token = nonNull(token.Next)
	this.Listener.BeginWhileStatement(whileToken)
	token = this.EnsureParenthesizedCondition(whileToken, false)
	this.Listener.BeginWhileStatementBody(nonNull(token.Next))
	var savedLoopState LoopState = this.LoopState
	this.LoopState = LoopStateInsideLoop
	token = this.ParseStatement(token)
	this.LoopState = savedLoopState
	this.Listener.EndWhileStatementBody(token)
	this.Listener.EndWhileStatement(whileToken, token)
	return token
}

func (this *Parser) ParseDoWhileStatement(token *scanner.Token) *scanner.Token {
	var doToken *scanner.Token = nonNull(token.Next)
	this.Listener.BeginDoWhileStatement(doToken)
	this.Listener.BeginDoWhileStatementBody(nonNull(doToken.Next))
	var savedLoopState LoopState = this.LoopState
	this.LoopState = LoopStateInsideLoop
	token = this.ParseStatement(doToken)
	this.LoopState = savedLoopState
	this.Listener.EndDoWhileStatementBody(token)
	var whileToken *scanner.Token = nonNull(token.Next)
	if !whileToken.IsA(scanner.KeywordWhile) {
		this.ReportRecoverableError(whileToken, diag.ExpectedButGot.WithArguments("while"))
		whileToken = this.Rewriter().InsertSyntheticKeyword(token, scanner.KeywordWhile)
	}
	token = this.EnsureParenthesizedCondition(whileToken, false)
	token = this.EnsureSemicolon(token)
	this.Listener.EndDoWhileStatement(doToken, whileToken, token)
	return token
}

func (this *Parser) ParseBlock(token *scanner.Token, blockKind *BlockKind) *scanner.Token {
	var begin *scanner.Token = func() *scanner.Token {
		var _v *scanner.Token = this.EnsureBlock(token, blockKind)
		token = _v
		return _v
	}()
	this.Listener.BeginBlock(begin, blockKind)
	var statementCount int = 0
	var startToken *scanner.Token = nonNull(token.Next)
	for this.NotEofOrType(scanner.TokenTypeCloseCurlyBracket, startToken) {
		token = this.ParseStatement(token)
		if nonNull(token.Next) == startToken {
			token = nonNull(token.Next)
			this.ReportRecoverableError(token, diag.UnexpectedToken.WithArguments(token))
		}
		statementCount++
		startToken = nonNull(token.Next)
	}
	token = nonNull(token.Next)
	this.Listener.EndBlock(statementCount, begin, token, blockKind)
	return token
}

func (this *Parser) ParseInvalidBlock(token *scanner.Token) *scanner.Token {
	if this.mode != parseFull {
		return this.SkipBlock(token)
	}
	var begin *scanner.Token = nonNull(token.Next)
	var originalListener Listener = this.Listener
	this.Listener = func() ForwardingListener {
		_c := NewForwardingListener(this.Listener)
		_c.SetForwardErrors(false)
		return _c
	}()
	token = this.ParseBlock(token, BlockKindInvalid)
	this.Listener = originalListener
	this.Listener.HandleInvalidTopLevelBlock(begin)
	return token
}

func (this *Parser) ParseThrowExpression(token *scanner.Token, allowCascades bool) *scanner.Token {
	var throwToken *scanner.Token = nonNull(token.Next)
	if nonNull(throwToken.Next).IsA(scanner.TokenTypeSemicolon) {
		this.ReportRecoverableError(nonNull(throwToken.Next), diag.MissingExpressionInThrow)
		this.Rewriter().InsertToken(throwToken, scanner.NewSyntheticStringToken(scanner.TokenTypeString, "\"\"", nonNull(throwToken.Next).CharOffset(), 0))
	}
	token = func() *scanner.Token {
		if allowCascades {
			return this.ParseExpression(throwToken)
		}
		return this.ParseExpressionWithoutCascade(throwToken)
	}()
	this.Listener.HandleThrowExpression(throwToken, token)
	return token
}

func (this *Parser) ParseRethrowStatement(token *scanner.Token) *scanner.Token {
	var throwToken *scanner.Token = nonNull(token.Next)
	this.Listener.BeginRethrowStatement(throwToken)
	token = this.EnsureSemicolon(throwToken)
	this.Listener.EndRethrowStatement(throwToken, token)
	return token
}

func (this *Parser) ParseTryStatement(token *scanner.Token) *scanner.Token {
	var tryKeyword *scanner.Token = nonNull(token.Next)
	this.Listener.BeginTryStatement(tryKeyword)
	var lastConsumed *scanner.Token = this.ParseBlock(tryKeyword, BlockKindTryStatement)
	token = nonNull(lastConsumed.Next)
	var catchCount int = 0
	var value *string = token.StringValue()
	for (strEq(value, strp("catch"))) || (strEq(value, strp("on"))) {
		var didBeginCatchClause bool = false
		var onKeyword *scanner.Token = nil
		if strEq(value, strp("on")) {
			onKeyword = token
			var typeInfo TypeInfo = computeType(token, true, false, false)
			this.Listener.BeginCatchClause(token)
			didBeginCatchClause = true
			lastConsumed = typeInfo.EnsureTypeNotVoid(token, this)
			token = nonNull(lastConsumed.Next)
			value = token.StringValue()
		}
		var catchKeyword *scanner.Token = nil
		var comma *scanner.Token = nil
		if strEq(value, strp("catch")) {
			if !didBeginCatchClause {
				this.Listener.BeginCatchClause(token)
				didBeginCatchClause = true
			}
			catchKeyword = token
			var openParens *scanner.Token = nonNull(catchKeyword.Next)
			if !openParens.IsA(scanner.TokenTypeOpenParen) {
				this.ReportRecoverableError(openParens, diag.CatchSyntax)
				openParens = this.Rewriter().InsertParens(catchKeyword, true)
			}
			var exceptionName *scanner.Token = nonNull(openParens.Next)
			if exceptionName.Kind() != scanner.IDENTIFIER_TOKEN {
				exceptionName = IdentifierContextCatchParameter.EnsureIdentifier(openParens, this)
			}
			if nonNull(exceptionName.Next).IsA(scanner.TokenTypeCloseParen) {
			} else {
				comma = nonNull(exceptionName.Next)
				if !comma.IsA(scanner.TokenTypeComma) {
					if !exceptionName.IsSynthetic() {
						this.ReportRecoverableError(comma, diag.CatchSyntax)
					}
					if nonNull(openParens.EndGroup()).IsSynthetic() {
						this.Rewriter().MoveSynthetic(exceptionName, nonNull(openParens.EndGroup()))
						comma = nil
					} else {
						comma = this.Rewriter().InsertSyntheticToken(exceptionName, scanner.TokenTypeComma)
					}
				}
				if comma != nil {
					var traceName *scanner.Token = nonNull(comma.Next)
					if traceName.Kind() != scanner.IDENTIFIER_TOKEN {
						traceName = IdentifierContextCatchParameter.EnsureIdentifier(comma, this)
					}
					if !nonNull(traceName.Next).IsA(scanner.TokenTypeCloseParen) {
						if !traceName.IsSynthetic() {
							this.ReportRecoverableError(nonNull(traceName.Next), diag.CatchSyntaxExtraParameters)
						}
						if nonNull(openParens.EndGroup()).IsSynthetic() {
							this.Rewriter().MoveSynthetic(traceName, nonNull(openParens.EndGroup()))
						}
					}
				}
			}
			lastConsumed = this.ParseFormalParameters(catchKeyword, MemberKindCatch)
			token = nonNull(lastConsumed.Next)
		}
		this.Listener.EndCatchClause(token)
		lastConsumed = this.ParseBlock(lastConsumed, BlockKindCatchClause)
		token = nonNull(lastConsumed.Next)
		catchCount++
		this.Listener.HandleCatchBlock(onKeyword, catchKeyword, comma)
		value = token.StringValue()
	}
	var finallyKeyword *scanner.Token = nil
	if token.IsA(scanner.KeywordFinally) {
		finallyKeyword = token
		lastConsumed = this.ParseBlock(token, BlockKindFinallyClause)
		this.Listener.HandleFinallyBlock(finallyKeyword)
	} else {
		if catchCount == 0 {
			this.ReportRecoverableError(tryKeyword, diag.OnlyTry)
		}
	}
	this.Listener.EndTryStatement(catchCount, tryKeyword, finallyKeyword, lastConsumed)
	return lastConsumed
}

func (this *Parser) ParseSwitchStatement(token *scanner.Token) *scanner.Token {
	var switchKeyword *scanner.Token = nonNull(token.Next)
	this.Listener.BeginSwitchStatement(switchKeyword)
	token = this.EnsureParenthesizedCondition(switchKeyword, false)
	var savedLoopState LoopState = this.LoopState
	if this.LoopState == LoopStateOutsideLoop {
		this.LoopState = LoopStateInsideSwitch
	}
	token = this.ParseSwitchBlock(token)
	this.LoopState = savedLoopState
	this.Listener.EndSwitchStatement(switchKeyword, token)
	return token
}

func (this *Parser) ParseSwitchBlock(token *scanner.Token) *scanner.Token {
	var beginSwitch *scanner.Token = func() *scanner.Token {
		var _v *scanner.Token = this.EnsureBlock(token, BlockKindSwitchStatement)
		token = _v
		return _v
	}()
	this.Listener.BeginSwitchBlock(beginSwitch)
	var caseCount int = 0
	var defaultKeyword *scanner.Token = nil
	var colonAfterDefault *scanner.Token = nil
	for this.NotEofOrType(scanner.TokenTypeCloseCurlyBracket, nonNull(token.Next)) {
		var beginCase *scanner.Token = nonNull(token.Next)
		var expressionCount int = 0
		var labelCount int = 0
		var peek *scanner.Token = this.PeekPastLabels(beginCase)
		for {
			var value *string = peek.StringValue()
			if strEq(value, strp("default")) {
				for !(nonNull(token.Next) == peek) {
					token = this.ParseLabel(token)
					labelCount++
				}
				if defaultKeyword != nil {
					this.ReportRecoverableError(nonNull(token.Next), diag.SwitchHasMultipleDefaults)
				}
				defaultKeyword = nonNull(token.Next)
				colonAfterDefault = func() *scanner.Token { var _v *scanner.Token = this.EnsureColon(defaultKeyword); token = _v; return _v }()
				peek = nonNull(token.Next)
				break
			} else if strEq(value, strp("case")) {
				for !(nonNull(token.Next) == peek) {
					token = this.ParseLabel(token)
					labelCount++
				}
				var caseKeyword *scanner.Token = nonNull(token.Next)
				if defaultKeyword != nil {
					this.ReportRecoverableError(caseKeyword, diag.SwitchHasCaseAfterDefault)
				}
				this.Listener.BeginCaseExpression(caseKeyword)
				if this.IsPatternsFeatureEnabled {
					token = this.ParsePattern(caseKeyword, PatternContextMatching, 1)
				} else {
					token = this.ParseExpression(caseKeyword)
				}
				var next *scanner.Token = nonNull(token.Next)
				var when *scanner.Token
				if next.IsA(scanner.KeywordWhen) {
					when = func() *scanner.Token { var _v *scanner.Token = next; token = _v; return _v }()
					this.Listener.BeginSwitchCaseWhenClause(when)
					token = this.ParseExpression(token)
					this.Listener.EndSwitchCaseWhenClause(token)
				} else {
					this.Listener.HandleSwitchCaseNoWhenClause(token)
				}
				token = this.EnsureColon(token)
				this.Listener.EndCaseExpression(caseKeyword, when, token)
				expressionCount++
				peek = this.PeekPastLabels(nonNull(token.Next))
			} else if expressionCount > 0 {
				break
			} else {
				this.ReportRecoverableError(peek, diag.ExpectedToken.WithArguments("case"))
				var endGroup *scanner.Token = nonNull(beginSwitch.EndGroup())
				for token.Next != endGroup {
					token = nonNull(token.Next)
				}
				peek = this.PeekPastLabels(nonNull(token.Next))
				break
			}
		}
		token = this.ParseStatementsInSwitchCase(token, peek, beginCase, labelCount, expressionCount, defaultKeyword, colonAfterDefault)
		caseCount++
	}
	token = nonNull(token.Next)
	this.Listener.EndSwitchBlock(caseCount, beginSwitch, token)
	return token
}

func (this *Parser) PeekPastLabels(token *scanner.Token) *scanner.Token {
	for token.IsIdentifier() && nonNull(token.Next).IsA(scanner.TokenTypeColon) {
		token = nonNull(nonNull(token.Next).Next)
	}
	return token
}

func (this *Parser) ParseStatementsInSwitchCase(token *scanner.Token, peek *scanner.Token, begin *scanner.Token, labelCount int, expressionCount int, defaultKeyword *scanner.Token, colonAfterDefault *scanner.Token) *scanner.Token {
	this.Listener.BeginSwitchCase(labelCount, expressionCount, begin)
	var statementCount int = 0
	for nonNull(token.Next).Kind() != scanner.EOF_TOKEN {
		var value *string = peek.StringValue()
		if (strEq(value, strp("case"))) || (strEq(value, strp("default"))) || ((strEq(value, strp("}"))) && (nonNull(token.Next) == peek)) {
			break
		} else {
			var startToken *scanner.Token = nonNull(token.Next)
			token = this.ParseStatement(token)
			var next *scanner.Token = nonNull(token.Next)
			if next == startToken {
				this.ReportRecoverableError(next, diag.UnexpectedToken.WithArguments(next))
				token = next
			}
			statementCount++
		}
		peek = this.PeekPastLabels(nonNull(token.Next))
	}
	this.Listener.EndSwitchCase(labelCount, expressionCount, defaultKeyword, colonAfterDefault, statementCount, begin, token)
	return token
}

func (this *Parser) ParseBreakStatement(token *scanner.Token) *scanner.Token {
	var breakKeyword *scanner.Token = func() *scanner.Token { var _v *scanner.Token = nonNull(token.Next); token = _v; return _v }()
	var hasTarget bool = false
	if nonNull(token.Next).IsIdentifier() {
		token = this.EnsureIdentifier(token, IdentifierContextLabelReference)
		hasTarget = true
	} else if !this.IsBreakAllowed() {
		this.ReportRecoverableError(breakKeyword, diag.BreakOutsideOfLoop)
	}
	token = this.EnsureSemicolon(token)
	this.Listener.HandleBreakStatement(hasTarget, breakKeyword, token)
	return token
}

func (this *Parser) ParseAssert(token *scanner.Token, kind Assert) *scanner.Token {
	token = nonNull(token.Next)
	this.Listener.BeginAssert(token, kind)
	var assertKeyword *scanner.Token = token
	var leftParenthesis *scanner.Token = nonNull(token.Next)
	if !leftParenthesis.IsA(scanner.TokenTypeOpenParen) {
		this.ReportRecoverableError(leftParenthesis, diag.ExpectedButGot.WithArguments("("))
		leftParenthesis = this.Rewriter().InsertParens(token, true)
	}
	token = leftParenthesis
	var commaToken *scanner.Token = nil
	var old bool = this.MayParseFunctionExpressions
	this.MayParseFunctionExpressions = true
	token = this.ParseExpression(token)
	if nonNull(token.Next).IsA(scanner.TokenTypeComma) {
		token = nonNull(token.Next)
		if !nonNull(token.Next).IsA(scanner.TokenTypeCloseParen) {
			commaToken = token
			token = this.ParseExpression(token)
			if nonNull(token.Next).IsA(scanner.TokenTypeComma) {
				token = nonNull(token.Next)
			}
		}
	}
	var endGroup *scanner.Token = nonNull(leftParenthesis.EndGroup())
	if token.Next == endGroup {
		token = endGroup
	} else {
		if endGroup.IsSynthetic() {
			token = this.Rewriter().MoveSynthetic(token, endGroup)
		} else {
			this.ReportRecoverableErrorWithToken(nonNull(token.Next), diag.UnexpectedToken)
			token = endGroup
		}
	}
	this.MayParseFunctionExpressions = old
	if kind == AssertExpression {
		this.ReportRecoverableError(assertKeyword, diag.AssertAsExpression)
	} else if kind == AssertStatement {
		this.EnsureSemicolon(token)
	}
	this.Listener.EndAssert(assertKeyword, kind, leftParenthesis, commaToken, token)
	return token
}

func (this *Parser) ParseAssertStatement(token *scanner.Token) *scanner.Token {
	return nonNull(this.ParseAssert(token, AssertStatement).Next)
}

func (this *Parser) ParseContinueStatement(token *scanner.Token) *scanner.Token {
	var continueKeyword *scanner.Token = func() *scanner.Token { var _v *scanner.Token = nonNull(token.Next); token = _v; return _v }()
	var hasTarget bool = false
	if nonNull(token.Next).IsIdentifier() {
		token = this.EnsureIdentifier(token, IdentifierContextLabelReference)
		hasTarget = true
		if !this.IsContinueWithLabelAllowed() {
			this.ReportRecoverableError(continueKeyword, diag.ContinueOutsideOfLoop)
		}
	} else if !this.IsContinueAllowed() {
		this.ReportRecoverableError(continueKeyword, func() *diag.Message {
			if this.LoopState == LoopStateInsideSwitch {
				return diag.ContinueWithoutLabelInCase
			}
			return diag.ContinueOutsideOfLoop
		}())
	}
	token = this.EnsureSemicolon(token)
	this.Listener.HandleContinueStatement(hasTarget, continueKeyword, token)
	return token
}

func (this *Parser) ParseEmptyStatement(token *scanner.Token) *scanner.Token {
	token = nonNull(token.Next)
	this.Listener.HandleEmptyStatement(token)
	return token
}

func (this *Parser) ParseSwitchExpression(token *scanner.Token) *scanner.Token {
	var switchKeyword *scanner.Token = nonNull(token.Next)
	var old bool = this.MayParseFunctionExpressions
	this.MayParseFunctionExpressions = true
	this.Listener.BeginSwitchExpression(switchKeyword)
	token = this.EnsureParenthesizedCondition(switchKeyword, false)
	var beginSwitch *scanner.Token = func() *scanner.Token {
		var _v *scanner.Token = this.EnsureBlock(token, BlockKindSwitchExpression)
		token = _v
		return _v
	}()
	this.Listener.BeginSwitchExpressionBlock(beginSwitch)
	var next *scanner.Token = nonNull(token.Next)
	var caseCount int = 0
	if !next.IsA(scanner.TokenTypeCloseCurlyBracket) {
		this.MayParseFunctionExpressions = false
		for {
			this.Listener.BeginSwitchExpressionCase()
			var beginToken *scanner.Token = func() *scanner.Token { var _v *scanner.Token = nonNull(token.Next); next = _v; return _v }()
			if next.IsA(scanner.KeywordDefault) {
				this.ReportRecoverableError(next, diag.DefaultInSwitchExpression)
				this.Listener.HandleNoType(next)
				this.Listener.HandleWildcardPattern(nil, next)
				token = next
			} else {
				if next.IsA(scanner.KeywordCase) {
					this.ReportRecoverableError(next, diag.UnexpectedToken.WithArguments(next))
					token = next
				}
				token = this.ParsePattern(token, PatternContextMatching, 1)
			}
			this.Listener.HandleSwitchExpressionCasePattern(token)
			var when *scanner.Token
			next = nonNull(token.Next)
			if next.IsA(scanner.KeywordWhen) {
				when = func() *scanner.Token { var _v *scanner.Token = next; token = _v; return _v }()
				token = this.ParseExpression(token)
			}
			var arrow *scanner.Token
			if next.IsA(scanner.TokenTypeColon) {
				arrow = next
				this.ReportRecoverableError(arrow, diag.ExpectedButGot.WithArguments("=>"))
			} else {
				arrow = this.EnsureFunctionArrow(token)
			}
			token = arrow
			this.MayParseFunctionExpressions = true
			token = this.ParseExpression(token)
			this.MayParseFunctionExpressions = false
			this.Listener.EndSwitchExpressionCase(beginToken, when, arrow, token)
			caseCount++
			next = nonNull(token.Next)
			var comma *scanner.Token
			if next.IsA(scanner.TokenTypeComma) {
				comma = func() *scanner.Token { var _v *scanner.Token = next; token = _v; return _v }()
				next = nonNull(token.Next)
			} else if next.IsA(scanner.TokenTypeSemicolon) {
				this.ReportRecoverableError(next, diag.ExpectedButGot.WithArguments(","))
				comma = func() *scanner.Token { var _v *scanner.Token = next; token = _v; return _v }()
				next = nonNull(token.Next)
			}
			if next.IsA(scanner.TokenTypeCloseCurlyBracket) {
				break
			}
			if comma == nil {
				if looksLikePatternStart(next) {
					var comma *scanner.Token = scanner.NewSyntheticToken(scanner.TokenTypeComma, next.Offset)
					var message *diag.Message = diag.ExpectedButGot.WithArguments(",")
					token = this.RewriteAndRecover(token, message, comma)
				} else {
					var closingBracket *scanner.Token = nonNull(beginSwitch.EndGroup())
					comma = this.FindNextCommaOrSemicolon(next, closingBracket)
					if comma == nil {
						this.ReportRecoverableError(next, diag.ExpectedButGot.WithArguments("}"))
						next = closingBracket
						break
					} else {
						this.ReportRecoverableError(next, diag.ExpectedButGot.WithArguments(","))
						token = comma
						next = nonNull(token.Next)
					}
				}
			}
		}
	}
	this.Listener.EndSwitchExpressionBlock(caseCount, beginSwitch, next)
	this.MayParseFunctionExpressions = old
	token = next
	this.Listener.EndSwitchExpression(switchKeyword, token)
	return token
}

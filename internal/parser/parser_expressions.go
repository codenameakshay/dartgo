// Port of parser_impl.dart (expressions).

package parser

import (
	"github.com/codenameakshay/dartgo/internal/parser/diag"
	"github.com/codenameakshay/dartgo/internal/scanner"
	"strings"
)

func (this *Parser) AllowedToShortcutParseExpression() bool {
	return this.mode == parseFull
}

func (this *Parser) isIdentifierOrQuestionIdentifier(token *scanner.Token) bool {
	if token.IsIdentifier() {
		return true
	}
	if token.IsA(scanner.TokenTypeQuestion) {
		return nonNull(token.Next).IsIdentifier()
	}
	return false
}

func (this *Parser) ParseConditionalUriStar(token *scanner.Token) *scanner.Token {
	this.Listener.BeginConditionalUris(nonNull(token.Next))
	var count int = 0
	for nonNull(token.Next).IsA(scanner.KeywordIf) {
		count++
		token = this.ParseConditionalUri(token)
	}
	this.Listener.EndConditionalUris(count)
	return token
}

func (this *Parser) ParseConditionalUri(token *scanner.Token) *scanner.Token {
	var ifKeyword *scanner.Token = func() *scanner.Token { var _v *scanner.Token = nonNull(token.Next); token = _v; return _v }()
	this.Listener.BeginConditionalUri(token)
	var leftParen *scanner.Token = nonNull(token.Next)
	if !leftParen.IsA(scanner.TokenTypeOpenParen) {
		this.ReportRecoverableError(leftParen, diag.ExpectedButGot.WithArguments("("))
		leftParen = this.Rewriter().InsertParens(token, true)
	}
	token = this.ParseDottedName(leftParen)
	var next *scanner.Token = nonNull(token.Next)
	var equalitySign *scanner.Token
	if next.IsA(scanner.TokenTypeEqEq) {
		equalitySign = next
		token = this.EnsureLiteralString(next)
		next = nonNull(token.Next)
	}
	if next != leftParen.EndGroup() {
		var endGroup *scanner.Token = nonNull(leftParen.EndGroup())
		if endGroup.IsSynthetic() {
			next = this.Rewriter().MoveSynthetic(token, endGroup)
		} else {
			this.ReportRecoverableErrorWithToken(next, diag.UnexpectedToken)
			next = endGroup
		}
	}
	token = next
	token = this.EnsureLiteralString(token)
	this.Listener.EndConditionalUri(ifKeyword, leftParen, equalitySign)
	return token
}

func (this *Parser) ParseIdentifierList(token *scanner.Token) *scanner.Token {
	token = this.EnsureIdentifier(token, IdentifierContextCombinator)
	var count int = 1
	for nonNull(token.Next).IsA(scanner.TokenTypeComma) {
		token = this.EnsureIdentifier(nonNull(token.Next), IdentifierContextCombinator)
		count++
	}
	this.Listener.HandleIdentifierList(count)
	return token
}

func (this *Parser) ParseRecordType(start *scanner.Token, token *scanner.Token, isQuestionMarkPartOfType bool) *scanner.Token {
	token = nonNull(token.Next)
	this.Listener.BeginRecordType(start)
	var begin *scanner.Token = token
	var parameterCount int = 0
	var hasNamedFields bool = false
	var sawComma bool = false
	var illegalTrailingComma *scanner.Token
	for {
		var next *scanner.Token = nonNull(token.Next)
		if next.IsA(scanner.TokenTypeCloseParen) {
			token = next
			break
		} else if parameterCount == 0 && next.IsA(scanner.TokenTypeComma) && nonNull(next.Next).IsA(scanner.TokenTypeCloseParen) {
			illegalTrailingComma = next
			token = nonNull(next.Next)
			break
		}
		parameterCount++
		var value *string = next.StringValue()
		if strEq(value, strp("{")) {
			hasNamedFields = true
			token = this.ParseRecordTypeNamedFields(token)
			token = this.EnsureCloseParen(token, begin)
			break
		}
		token = this.ParseRecordTypeField(token, true)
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
		} else {
			sawComma = true
		}
		token = next
	}
	if parameterCount == 0 && illegalTrailingComma != nil {
		this.ReportRecoverableError(illegalTrailingComma, diag.RecordTypeZeroFieldsButTrailingComma)
	} else if parameterCount == 1 && !hasNamedFields && !sawComma {
		this.ReportRecoverableError(token, diag.RecordTypeOnePositionalFieldNoTrailingComma)
	}
	var questionMark *scanner.Token = nonNull(token.Next)
	if questionMark.IsA(scanner.TokenTypeQuestion) && isQuestionMarkPartOfType {
		token = questionMark
	} else {
		questionMark = nil
	}
	this.Listener.EndRecordType(start, questionMark, parameterCount, hasNamedFields)
	return token
}

func (this *Parser) ParseRecordTypeField(token *scanner.Token, identifierIsOptional bool) *scanner.Token {
	this.Listener.BeginRecordTypeEntry()
	token = this.ParseMetadataStar(token)
	token = computeType(token, true, false, false).EnsureTypeOrVoid(token, this)
	if nonNull(token.Next).IsIdentifier() || !identifierIsOptional {
		token = this.EnsureIdentifier(token, IdentifierContextRecordFieldDeclaration)
	} else {
		this.Listener.HandleNoName(nonNull(token.Next))
	}
	this.Listener.EndRecordTypeEntry()
	return token
}

func (this *Parser) ParseRecordTypeNamedFields(token *scanner.Token) *scanner.Token {
	var begin *scanner.Token = func() *scanner.Token { var _v *scanner.Token = nonNull(token.Next); token = _v; return _v }()
	this.Listener.BeginRecordTypeNamedFields(begin)
	var parameterCount int = 0
	var next *scanner.Token
	for {
		next = nonNull(token.Next)
		if next.IsA(scanner.TokenTypeCloseCurlyBracket) {
			break
		}
		token = this.ParseRecordTypeField(token, false)
		next = nonNull(token.Next)
		parameterCount++
		if !next.IsA(scanner.TokenTypeComma) {
			if !next.IsA(scanner.TokenTypeCloseCurlyBracket) {
				this.ReportRecoverableError(next, diag.ExpectedButGot.WithArguments("}"))
				next = nonNull(begin.EndGroup())
			}
			break
		}
		token = next
	}
	token = next
	if parameterCount == 0 {
		this.ReportRecoverableError(token, diag.EmptyRecordTypeNamedFieldsList)
	}
	this.Listener.EndRecordTypeNamedFields(parameterCount, begin)
	return token
}

func (this *Parser) ParsePrimaryConstructorOpt(kind DeclarationKind, token *scanner.Token, constKeyword *scanner.Token, allowExtensionTypeRepresentation bool) *scanner.Token {
	if nonNull(token.Next).IsA(scanner.TokenTypeOpenParen) || nonNull(token.Next).IsA(scanner.TokenTypePeriod) {
		var beginPrimaryConstructor *scanner.Token = nonNull(token.Next)
		switch kind {
		case DeclarationKindTopLevel:
		case DeclarationKindMixin:
			if this.IsPrimaryConstructorsFeatureEnabled {
				this.ReportRecoverableError(func() *scanner.Token {
					if _v := constKeyword; _v != nil {
						return _v
					}
					return beginPrimaryConstructor
				}(), diag.MixinPrimaryConstructor)
			} else {
				this.ReportRecoverableError(func() *scanner.Token {
					if _v := constKeyword; _v != nil {
						return _v
					}
					return beginPrimaryConstructor
				}(), diag.UnexpectedToken.WithArguments(func() *scanner.Token {
					if _v := constKeyword; _v != nil {
						return _v
					}
					return beginPrimaryConstructor
				}()))
			}
		case DeclarationKindExtension:
			if this.IsPrimaryConstructorsFeatureEnabled {
				this.ReportRecoverableError(func() *scanner.Token {
					if _v := constKeyword; _v != nil {
						return _v
					}
					return beginPrimaryConstructor
				}(), diag.ExtensionPrimaryConstructor)
			} else {
				this.ReportRecoverableError(func() *scanner.Token {
					if _v := constKeyword; _v != nil {
						return _v
					}
					return beginPrimaryConstructor
				}(), diag.UnexpectedToken.WithArguments(func() *scanner.Token {
					if _v := constKeyword; _v != nil {
						return _v
					}
					return beginPrimaryConstructor
				}()))
			}
		case DeclarationKindClass:
			break
		case DeclarationKindExtensionType:
			if !allowExtensionTypeRepresentation {
				this.ReportRecoverableError(func() *scanner.Token {
					if _v := constKeyword; _v != nil {
						return _v
					}
					return beginPrimaryConstructor
				}(), diag.ExtensionTypeAugmentationSpecifiesRepresentationField)
			}
			break
		case DeclarationKindEnum:
			break
		}
		this.Listener.BeginPrimaryConstructor(beginPrimaryConstructor)
		var hasConstructorName bool = beginPrimaryConstructor.IsA(scanner.TokenTypePeriod)
		if hasConstructorName {
			token = this.EnsureIdentifier(beginPrimaryConstructor, IdentifierContextPrimaryConstructorDeclaration)
		}
		if nonNull(token.Next).IsA(scanner.TokenTypeOpenParen) {
			token = this.ParseFormalParameters(token, MemberKindPrimaryConstructor)
		} else {
			var reportMissingParameters bool = func() bool {
				switch kind {
				case DeclarationKindClass, DeclarationKindEnum:
					return true
				case DeclarationKindExtensionType:
					return allowExtensionTypeRepresentation
				default:
					return false
				}
			}()
			if reportMissingParameters {
				this.ReportRecoverableError(token, diag.MissingPrimaryConstructorParameters)
			}
			this.Listener.HandleNoFormalParameters(token, MemberKindPrimaryConstructor)
		}
		this.Listener.EndPrimaryConstructor(kind, beginPrimaryConstructor, token, constKeyword, hasConstructorName)
	} else {
		if kind == DeclarationKindExtensionType && allowExtensionTypeRepresentation {
			this.ReportRecoverableError(token, diag.MissingPrimaryConstructor)
		} else if constKeyword != nil {
			if this.IsPrimaryConstructorsFeatureEnabled {
				switch kind {
				case DeclarationKindTopLevel:
				case DeclarationKindMixin:
					this.ReportRecoverableError(constKeyword, diag.MixinPrimaryConstructor)
				case DeclarationKindExtension:
					this.ReportRecoverableError(constKeyword, diag.ExtensionPrimaryConstructor)
				case DeclarationKindClass, DeclarationKindExtensionType, DeclarationKindEnum:
					this.ReportRecoverableError(constKeyword, diag.ConstWithoutPrimaryConstructor)
				}
			} else {
				this.ReportRecoverableError(constKeyword, diag.UnexpectedToken.WithArguments(constKeyword))
			}
		}
		this.Listener.HandleNoPrimaryConstructor(kind, token, constKeyword)
	}
	return token
}

func (this *Parser) ParsePrimaryConstructorBody(token *scanner.Token, augmentToken *scanner.Token) *scanner.Token {
	var beginToken *scanner.Token = func() *scanner.Token {
		if _v := augmentToken; _v != nil {
			return _v
		}
		return token
	}()
	var thisToken *scanner.Token = token
	this.Listener.BeginPrimaryConstructorBody(token, augmentToken)
	var beforeInitializers *scanner.Token = token
	token = this.ParseInitializersOpt(beforeInitializers)
	if token == beforeInitializers {
		beforeInitializers = nil
	}
	var next *scanner.Token = nonNull(token.Next)
	if next.IsA(scanner.KeywordAsync) || next.IsA(scanner.KeywordSync) {
		var modifier string = next.Lexeme()
		if nonNull(next.Next).IsA(scanner.TokenTypeStar) {
			modifier += "*"
		}
		this.ReportRecoverableError(next, diag.PrimaryConstructorBodyWithModifier.WithArguments(modifier))
	}
	token = this.ParseAsyncModifierOpt(token)
	token = this.parseDeclarationBody(token, this.InPlainSync(), false)
	this.Listener.EndPrimaryConstructorBody(beginToken, thisToken, func() *scanner.Token {
		if _t := beforeInitializers; _t != nil {
			return _t.Next
		}
		return nil
	}(), token)
	return token
}

func (this *Parser) isNewOrIdentifier(token *scanner.Token) bool {
	if token.IsIdentifier() {
		return true
	}
	if token.Kind() == scanner.KEYWORD_TOKEN {
		var value *string = token.StringValue()
		if strEq(value, strp("new")) {
			return true
		}
	}
	return false
}

func (this *Parser) tryRewriteNewToIdentifier(token *scanner.Token, context IdentifierContext) {
	if !context.AllowsNewAsIdentifier() {
		return
	}
	this.tryRewriteNewToIdentifierImpl(token)
}

func (this *Parser) tryRewriteNewToIdentifierImpl(token *scanner.Token) {
	var identifier *scanner.Token = nonNull(token.Next)
	if identifier.Kind() != scanner.KEYWORD_TOKEN {
		return
	}
	var value *string = identifier.StringValue()
	if !strEq(value, strp("new")) {
		return
	}
	var replacementToken *scanner.Token = this.Rewriter().ReplaceTokenFollowing(token, scanner.NewStringTokenImplFromString(scanner.TokenTypeIdentifier, identifier.Lexeme(), identifier.CharOffset(), nil))
	this.Listener.HandleNewAsIdentifier(replacementToken)
}

func (this *Parser) ParseSuperInitializerExpression(start *scanner.Token) *scanner.Token {
	var token *scanner.Token = nonNull(start.Next)
	var next *scanner.Token = nonNull(token.Next)
	if next.IsA(scanner.TokenTypePeriod) {
		token = next
		this.tryRewriteNewToIdentifier(token, IdentifierContextConstructorReferenceContinuation)
		next = nonNull(token.Next)
		if next.Kind() != scanner.IDENTIFIER_TOKEN {
			next = IdentifierContextExpressionContinuation.EnsureIdentifier(token, this)
		}
		token = next
		next = nonNull(token.Next)
	}
	if !next.IsA(scanner.TokenTypeOpenParen) {
		if next.IsA(scanner.TokenTypeQuestionPeriod) {
			token = next
			next = nonNull(token.Next)
			if !next.IsIdentifier() {
				next = this.Rewriter().InsertSyntheticIdentifier(token, "")
			}
			token = next
			next = nonNull(token.Next)
		}
		if next.IsA(scanner.TokenTypeEq) {
			if token.IsA(scanner.KeywordSuper) {
			} else {
				this.ReportRecoverableError(token, diag.FieldInitializedOutsideDeclaringClass)
			}
		} else if !next.IsA(scanner.TokenTypeOpenParen) {
			this.ReportRecoverableError(next, diag.ExpectedAfterButGot.WithArguments("("))
			this.Rewriter().InsertParens(token, false)
		}
	}
	return this.ParseInitializerExpressionRest(start)
}

func (this *Parser) ParseInitializerExpressionRest(token *scanner.Token) *scanner.Token {
	token = this.ParseExpression(token)
	this.Listener.EndInitializer(token)
	return token
}

func (this *Parser) IsUnaryMinus(token *scanner.Token) bool {
	return token.Kind() == scanner.IDENTIFIER_TOKEN && token.Lexeme() == "unary" && nonNull(token.Next).IsA(scanner.TokenTypeMinus)
}

func (this *Parser) ParseFunctionExpression(token *scanner.Token) *scanner.Token {
	var beginToken *scanner.Token = nonNull(token.Next)
	this.Listener.BeginFunctionExpression(beginToken)
	token = this.ParseFormalParametersRequiredOpt(token, MemberKindLocal)
	token = this.ParseAsyncOptBody(token, true, false)
	this.Listener.EndFunctionExpression(beginToken, token)
	return token
}

func (this *Parser) ParseFunctionLiteral(start *scanner.Token, beforeName *scanner.Token, name *scanner.Token, typeInfo TypeInfo, typeParam TypeParamOrArgInfo, context IdentifierContext) *scanner.Token {
	var formals *scanner.Token = typeParam.ParseVariables(name, this)
	this.Listener.BeginNamedFunctionExpression(nonNull(start.Next))
	typeInfo.ParseType(start, this)
	return this.ParseNamedFunctionRest(beforeName, nonNull(start.Next), formals, true)
}

func (this *Parser) ParseExpressionFunctionBody(token *scanner.Token, ofFunctionExpression bool) *scanner.Token {
	var begin *scanner.Token = token
	token = this.ParseExpression(token)
	if !ofFunctionExpression {
		token = this.EnsureSemicolon(token)
		this.Listener.HandleExpressionFunctionBody(begin, token)
	} else {
		this.Listener.HandleExpressionFunctionBody(begin, nil)
	}
	if this.InGenerator() {
		this.Listener.HandleInvalidStatement(begin, diag.GeneratorReturnsValue)
	}
	return token
}

func (this *Parser) ParseExpression(token *scanner.Token) *scanner.Token {
	if this.mode != parseFull {
		return this.skipExpression(token)
	}
	if func() int { _p := this.ExpressionDepth; this.ExpressionDepth++; return _p }() > 500 {
		var next *scanner.Token = nonNull(token.Next)
		this.ReportRecoverableError(next, diag.StackOverflow)
		var endGroup *scanner.Token = next.EndGroup()
		if endGroup != nil {
			for !next.IsEOF() && !(next == endGroup) {
				token = next
				next = nonNull(token.Next)
			}
		} else {
			for !next.IsEOF() && !(next.IsA(scanner.TokenTypeCloseParen) || next.IsA(scanner.TokenTypeCloseSquareBracket) || next.IsA(scanner.TokenTypeCloseCurlyBracket) || next.IsA(scanner.TokenTypeSemicolon)) {
				token = next
				next = nonNull(token.Next)
			}
		}
		if !token.IsEOF() {
			token = this.Rewriter().InsertSyntheticIdentifier(token, "")
			this.Listener.HandleIdentifier(token, IdentifierContextExpression)
		}
	} else {
		token = this.parseExpression(token, true)
	}
	this.ExpressionDepth--
	return token
}

func (this *Parser) ParseExpressionWithoutCascade(token *scanner.Token) *scanner.Token {
	return this.parseExpression(token, false)
}

func (this *Parser) parseExpression(token *scanner.Token, allowCascades bool) *scanner.Token {
	if this.IsPatternsFeatureEnabled && this.LooksLikeOuterPatternEquals(token) {
		return func() *scanner.Token {
			if allowCascades {
				return this.ParsePatternAssignment(token)
			}
			return this.parsePatternAssignment(token, false)
		}()
	}
	return func() *scanner.Token {
		if nonNull(token.Next).IsA(scanner.KeywordThrow) {
			return this.ParseThrowExpression(token, allowCascades)
		}
		return this.ParsePrecedenceExpression(token, scanner.ASSIGNMENT_PRECEDENCE, allowCascades, ConstantPatternContextNone)
	}()
}

func (this *Parser) CanParseAsConditional(question *scanner.Token) bool {
	var originalListener Listener = this.Listener
	var originalRewriter TokenStreamRewriter = this.CachedRewriter
	var nullListener *NullListener = func() *NullListener { var _v *NullListener = NewNullListener(); this.Listener = _v; return _v }()
	var undoableTokenStreamRewriter *UndoableTokenStreamRewriter = NewUndoableTokenStreamRewriter()
	this.CachedRewriter = undoableTokenStreamRewriter
	var isConditional bool = false
	var afterExpression1 *scanner.Token = this.ParseExpressionWithoutCascade(question)
	if !nullListener.HasErrors() && nonNull(afterExpression1.Next).IsA(scanner.TokenTypeColon) {
		this.ParseExpressionWithoutCascade(nonNull(afterExpression1.Next))
		if !nullListener.HasErrors() {
			isConditional = true
		}
	}
	undoableTokenStreamRewriter.Undo()
	this.Listener = originalListener
	this.CachedRewriter = originalRewriter
	return isConditional
}

func (this *Parser) ParseConditionalExpressionRest(token *scanner.Token) *scanner.Token {
	var question *scanner.Token = func() *scanner.Token { var _v *scanner.Token = nonNull(token.Next); token = _v; return _v }()
	this.Listener.BeginConditionalExpression(token)
	token = this.ParseExpressionWithoutCascade(token)
	var colon *scanner.Token = this.EnsureColon(token)
	this.Listener.HandleConditionalExpressionColon()
	token = this.ParseExpressionWithoutCascade(colon)
	this.Listener.EndConditionalExpression(question, colon, token)
	return token
}

func (this *Parser) ParsePrecedenceExpression(token *scanner.Token, precedence int, allowCascades bool, constantPatternContext ConstantPatternContext) *scanner.Token {
	var nextToken *scanner.Token = nonNull(token.Next)
	var isDotShorthand bool = this.isDotShorthand(nextToken)
	if !isDotShorthand {
		if nextToken.IsA(scanner.KeywordConst) && nonNull(nextToken.Next).IsA(scanner.TokenTypePeriod) {
			var constKeyword *scanner.Token = nextToken
			var dot *scanner.Token = nonNull(nextToken.Next)
			this.Listener.BeginConstDotShorthand(constKeyword)
			token = this.EnsureIdentifier(dot, IdentifierContextExpressionContinuation)
			this.Listener.HandleDotShorthandHead(dot)
			this.Listener.EndConstDotShorthand(constKeyword)
			this.Listener.HandleDotShorthandContext(dot)
			return token
		}
		if nextToken.IsA(scanner.TokenTypePeriod) {
			token = this.EnsureIdentifier(nextToken, IdentifierContextExpressionContinuation)
			this.Listener.HandleDotShorthandHead(nextToken)
			this.Listener.HandleDotShorthandContext(nextToken)
		} else {
			token = this.ParseUnaryExpression(token, allowCascades, constantPatternContext)
		}
	}
	var bangToken *scanner.Token = token
	if nonNull(token.Next).IsA(scanner.TokenTypeBang) {
		bangToken = nonNull(token.Next)
	}
	var typeArg TypeParamOrArgInfo = computeMethodTypeArguments(bangToken)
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
	token = this.parseDotShorthand(token, nextToken, isDotShorthand, allowCascades, typeArg, constantPatternContext)
	return this.parsePrecedenceExpressionLoop(precedence, allowCascades, typeArg, token, constantPatternContext, false)
}

func (this *Parser) computePrecedence(token *scanner.Token, forPattern bool) int {
	var type_ *scanner.TokenType = token.Type
	if type_ == scanner.TokenTypeBang {
		var nextType *scanner.TokenType = nonNull(token.Next).Type
		if (nextType == scanner.TokenTypePeriod) || (nextType == scanner.TokenTypeQuestion) || (nextType == scanner.TokenTypeOpenParen) || (nextType == scanner.TokenTypeOpenSquareBracket) || (nextType == scanner.TokenTypeQuestionPeriod) {
			return scanner.SELECTOR_PRECEDENCE
		}
		return scanner.POSTFIX_PRECEDENCE
	} else if type_ == scanner.TokenTypeGtGt {
		var nextType *scanner.TokenType = nonNull(token.Next).Type
		if (nextType == scanner.TokenTypeGtEq) && token.CharEnd() == nonNull(token.Next).Offset {
			return scanner.TokenTypeGtGtGtEq.Precedence
		}
	} else if type_ == scanner.TokenTypeQuestion {
		if forPattern {
			return scanner.SELECTOR_PRECEDENCE
		} else if nonNull(token.Next).IsA(scanner.TokenTypeOpenSquareBracket) {
			var isConditional bool = this.CanParseAsConditional(token)
			if !isConditional {
				return scanner.SELECTOR_PRECEDENCE
			}
		}
	} else if type_ == scanner.TokenTypeIdentifier {
		if !forPattern && !this.currentlyRecovering && func() bool { _, ok := parserTokenRecoveryReplacements[token.Lexeme()]; return ok }() {
			this.recoverAtPrecedenceLevel = true
		}
	}
	return type_.Precedence
}

func (this *Parser) ParseCascadeExpression(token *scanner.Token) *scanner.Token {
	var cascadeOperator *scanner.Token = func() *scanner.Token { var _v *scanner.Token = nonNull(token.Next); token = _v; return _v }()
	this.Listener.BeginCascade(cascadeOperator)
	var afterDots *scanner.Token = nonNull(token.Next)
	if afterDots.IsA(scanner.TokenTypeOpenSquareBracket) {
		token = this.ParseArgumentOrIndexStar(token, noTypeParamOrArg, false)
	} else if this.isAnonymousMethodsFeatureEnabled && this.beginsAnonymousMethod(afterDots) {
		token = this.parseAnonymousMethod(cascadeOperator, afterDots)
	} else {
		token = this.ParseSend(token, IdentifierContextExpressionContinuation, ConstantPatternContextNone)
		this.Listener.HandleCascadeAccess(cascadeOperator, token, cascadeOperator.IsA(scanner.TokenTypeQuestionPeriodPeriod))
	}
	var next *scanner.Token = nonNull(token.Next)
	var mark *scanner.Token
	for _first := true; _first || !(mark == token); _first = false {
		mark = token
		if next.IsA(scanner.TokenTypePeriod) || next.IsA(scanner.TokenTypeQuestionPeriod) {
			var isNullAware bool = next.IsA(scanner.TokenTypeQuestionPeriod)
			var period *scanner.Token = next
			var afterPeriod *scanner.Token = nonNull(period.Next)
			if this.isAnonymousMethodsFeatureEnabled && this.beginsAnonymousMethod(afterPeriod) {
				token = this.parseAnonymousMethod(period, afterPeriod)
			} else {
				token = this.ParseSend(next, IdentifierContextExpressionContinuation, ConstantPatternContextNone)
				next = nonNull(token.Next)
				this.Listener.HandleDotAccess(period, token, isNullAware)
			}
		} else if next.IsA(scanner.TokenTypeBang) {
			this.Listener.HandleNonNullAssertExpression(next)
			token = next
			next = nonNull(token.Next)
		}
		var typeArg TypeParamOrArgInfo = computeMethodTypeArguments(token)
		if typeArg != noTypeParamOrArg {
			token = typeArg.ParseArguments(token, this)
			next = nonNull(token.Next)
			if !next.IsA(scanner.TokenTypeOpenParen) {
				this.Listener.HandleTypeArgumentApplication(nonNull(token.Next))
				typeArg = noTypeParamOrArg
			}
		}
		var nextType *scanner.TokenType = next.Type
		if nextType == scanner.TokenTypeIndex {
			this.RewriteSquareBrackets(token)
		}
		token = this.ParseArgumentOrIndexStar(token, typeArg, false)
		next = nonNull(token.Next)
	}
	if next.Type.Precedence == scanner.ASSIGNMENT_PRECEDENCE {
		var assignment *scanner.Token = next
		token = this.ParseExpressionWithoutCascade(next)
		this.Listener.HandleAssignmentExpression(assignment, token)
	}
	this.Listener.EndCascade()
	return token
}

func (this *Parser) ParseUnaryExpression(token *scanner.Token, allowCascades bool, constantPatternContext ConstantPatternContext) *scanner.Token {
	var value *string = nonNull(token.Next).StringValue()
	if strEq(value, strp("await")) {
		if this.InPlainSync() {
			if !this.LooksLikeAwaitExpression(token, AwaitOrYieldContextUnaryExpression) {
				return this.ParsePrimary(token, IdentifierContextExpression, ConstantPatternContextNone)
			}
		}
		return this.ParseAwaitExpression(token, allowCascades)
	} else if strEq(value, strp("+")) {
		this.RewriteAndRecover(token, diag.UnsupportedPrefixPlus, scanner.NewSyntheticStringToken(scanner.TokenTypeIdentifier, "", nonNull(token.Next).Offset, -1))
		return this.ParsePrimary(token, IdentifierContextExpression, constantPatternContext)
	} else if (strEq(value, strp("!"))) || (strEq(value, strp("~"))) {
		var operator *scanner.Token = nonNull(token.Next)
		if constantPatternContext != ConstantPatternContextNone {
			this.ReportRecoverableError(operator, diag.InvalidConstantPatternUnary.WithArguments((*value)))
		}
		token = this.ParsePrecedenceExpression(operator, scanner.POSTFIX_PRECEDENCE, allowCascades, ConstantPatternContextNone)
		this.Listener.HandleUnaryPrefixExpression(operator)
		return token
	} else if strEq(value, strp("-")) {
		var operator *scanner.Token = nonNull(token.Next)
		if constantPatternContext == ConstantPatternContextExplicit {
			this.ReportRecoverableError(operator, diag.InvalidConstantPatternConstPrefix)
			constantPatternContext = ConstantPatternContextNone
		}
		token = this.ParsePrecedenceExpression(operator, scanner.POSTFIX_PRECEDENCE, allowCascades, func() ConstantPatternContext {
			if constantPatternContext != ConstantPatternContextNone {
				return ConstantPatternContextNumericLiteralOnly
			}
			return ConstantPatternContextNone
		}())
		this.Listener.HandleUnaryPrefixExpression(operator)
		return token
	} else if (strEq(value, strp("++"))) || (strEq(value, strp("--"))) {
		var operator *scanner.Token = nonNull(token.Next)
		token = this.ParsePrecedenceExpression(operator, scanner.POSTFIX_PRECEDENCE, allowCascades, ConstantPatternContextNone)
		this.Listener.HandleUnaryPrefixAssignmentExpression(operator)
		return token
	} else if this.UseImplicitCreationExpression && nonNull(token.Next).IsIdentifier() {
		var identifier *scanner.Token = nonNull(token.Next)
		if nonNull(identifier.Next).IsA(scanner.TokenTypePeriod) {
			identifier = nonNull(nonNull(identifier.Next).Next)
		}
		if identifier.IsIdentifier() {
			if nonNull(identifier.Next).IsA(scanner.TokenTypeLt) {
				var typeArg TypeParamOrArgInfo = computeTypeParamOrArg(identifier, false, false)
				if typeArg != noTypeParamOrArg {
					var endTypeArguments *scanner.Token = typeArg.Skip(identifier)
					var afterTypeArguments *scanner.Token = nonNull(endTypeArguments.Next)
					if afterTypeArguments.IsA(scanner.TokenTypePeriod) {
						var afterPeriod *scanner.Token = nonNull(afterTypeArguments.Next)
						if this.isNewOrIdentifier(afterPeriod) && nonNull(afterPeriod.Next).IsA(scanner.TokenTypeOpenParen) {
							return this.ParseImplicitCreationExpression(token, nonNull(identifier.Next), typeArg)
						}
					}
				}
			}
		}
	}
	return this.ParsePrimary(token, IdentifierContextExpression, constantPatternContext)
}

func (this *Parser) ParseArgumentOrIndexStar(token *scanner.Token, typeArg TypeParamOrArgInfo, checkedNullAware bool) *scanner.Token {
	var next *scanner.Token = nonNull(token.Next)
	var beginToken *scanner.Token = next
	for {
		var potentialNullAware bool = next.IsA(scanner.TokenTypeQuestion) && nonNull(next.Next).IsA(scanner.TokenTypeOpenSquareBracket)
		if potentialNullAware && !checkedNullAware {
			var isConditional bool = this.CanParseAsConditional(next)
			if isConditional {
				potentialNullAware = false
			}
		}
		if next.IsA(scanner.TokenTypeOpenSquareBracket) || potentialNullAware {
			var openSquareBracket *scanner.Token = next
			var question *scanner.Token
			if next.IsA(scanner.TokenTypeQuestion) {
				question = next
				next = nonNull(next.Next)
				openSquareBracket = next
			}
			var old bool = this.MayParseFunctionExpressions
			this.MayParseFunctionExpressions = true
			token = this.ParseExpression(next)
			next = nonNull(token.Next)
			this.MayParseFunctionExpressions = old
			if !next.IsA(scanner.TokenTypeCloseSquareBracket) {
				this.ReportRecoverableError(next, diag.ExpectedButGot.WithArguments("]"))
				var endGroup *scanner.Token = nonNull(openSquareBracket.EndGroup())
				if endGroup.IsSynthetic() {
					next = this.Rewriter().MoveSynthetic(token, endGroup)
				} else {
					next = endGroup
				}
			}
			this.Listener.HandleIndexedExpression(question, openSquareBracket, next)
			token = next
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
					this.Listener.HandleTypeArgumentApplication(nonNull(bangToken.Next))
					typeArg = noTypeParamOrArg
				}
			}
			next = nonNull(token.Next)
		} else if next.IsA(scanner.TokenTypeOpenParen) {
			if typeArg == noTypeParamOrArg {
				this.Listener.HandleNoTypeArguments(next)
			}
			token = this.ParseArguments(token)
			this.Listener.HandleSend(beginToken, token)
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
					this.Listener.HandleTypeArgumentApplication(nonNull(bangToken.Next))
					typeArg = noTypeParamOrArg
				}
			}
			next = nonNull(token.Next)
		} else {
			break
		}
	}
	return token
}

func (this *Parser) ParsePrimary(token *scanner.Token, context IdentifierContext, constantPatternContext ConstantPatternContext) *scanner.Token {
	this.tryRewriteNewToIdentifier(token, context)
	var next *scanner.Token = nonNull(token.Next)
	var kind int = next.Kind()
	if kind == scanner.IDENTIFIER_TOKEN {
		if constantPatternContext == ConstantPatternContextNumericLiteralOnly {
			this.ReportRecoverableError(next, diag.InvalidConstantPatternNegation)
			_ = constantPatternContext == ConstantPatternContextNone
		}
		return this.ParseSendOrFunctionLiteral(token, context, constantPatternContext)
	} else if kind == scanner.INT_TOKEN || kind == scanner.HEXADECIMAL_TOKEN {
		if constantPatternContext == ConstantPatternContextExplicit {
			this.ReportRecoverableError(next, diag.InvalidConstantPatternConstPrefix)
		}
		if (next.Type == scanner.TokenTypeIntWithSeparators) || (next.Type == scanner.TokenTypeHexadecimalWithSeparators) {
			return this.ParseLiteralIntWithSeparators(token)
		} else {
			return this.ParseLiteralInt(token)
		}
	} else if kind == scanner.DOUBLE_TOKEN {
		if constantPatternContext == ConstantPatternContextExplicit {
			this.ReportRecoverableError(next, diag.InvalidConstantPatternConstPrefix)
		}
		if next.Type == scanner.TokenTypeDoubleWithSeparators {
			return this.ParseLiteralDoubleWithSeparators(token)
		} else {
			return this.ParseLiteralDouble(token)
		}
	} else if kind == scanner.STRING_TOKEN {
		if constantPatternContext == ConstantPatternContextExplicit {
			this.ReportRecoverableError(next, diag.InvalidConstantPatternConstPrefix)
		} else if constantPatternContext == ConstantPatternContextNumericLiteralOnly {
			this.ReportRecoverableError(next, diag.InvalidConstantPatternNegation)
		}
		return this.ParseLiteralString(token)
	} else if kind == scanner.HASH_TOKEN {
		if constantPatternContext == ConstantPatternContextExplicit {
			this.ReportRecoverableError(next, diag.InvalidConstantPatternConstPrefix)
		} else if constantPatternContext == ConstantPatternContextNumericLiteralOnly {
			this.ReportRecoverableError(next, diag.InvalidConstantPatternNegation)
		}
		return this.ParseLiteralSymbol(token)
	} else if kind == scanner.KEYWORD_TOKEN {
		var value *string = next.StringValue()
		if (strEq(value, strp("true"))) || (strEq(value, strp("false"))) {
			if constantPatternContext == ConstantPatternContextExplicit {
				this.ReportRecoverableError(next, diag.InvalidConstantPatternConstPrefix)
			} else if constantPatternContext == ConstantPatternContextNumericLiteralOnly {
				this.ReportRecoverableError(next, diag.InvalidConstantPatternNegation)
			}
			return this.ParseLiteralBool(token)
		} else if strEq(value, strp("null")) {
			if constantPatternContext == ConstantPatternContextExplicit {
				this.ReportRecoverableError(next, diag.InvalidConstantPatternConstPrefix)
			} else if constantPatternContext == ConstantPatternContextNumericLiteralOnly {
				this.ReportRecoverableError(next, diag.InvalidConstantPatternNegation)
			}
			return this.ParseLiteralNull(token)
		} else if strEq(value, strp("this")) {
			return this.ParseThisExpression(token, context)
		} else if strEq(value, strp("super")) {
			return this.ParseSuperExpression(token, context)
		} else if strEq(value, strp("new")) {
			return this.ParseNewExpression(token)
		} else if strEq(value, strp("const")) {
			if constantPatternContext == ConstantPatternContextExplicit {
				this.ReportRecoverableError(next, diag.InvalidConstantPatternDuplicateConst)
			}
			return this.ParseConstExpression(token)
		} else if strEq(value, strp("void")) {
			return this.ParseSendOrFunctionLiteral(token, context, constantPatternContext)
		} else if !this.InPlainSync() && ((strEq(value, strp("yield"))) || (strEq(value, strp("async")))) {
		} else if strEq(value, strp("assert")) {
			return this.ParseAssert(token, AssertExpression)
		} else if this.IsPatternsFeatureEnabled && (strEq(value, strp("switch"))) {
			return this.ParseSwitchExpression(token)
		} else if next.IsIdentifier() {
			if constantPatternContext == ConstantPatternContextNumericLiteralOnly {
				this.ReportRecoverableError(next, diag.InvalidConstantPatternNegation)
				_ = constantPatternContext == ConstantPatternContextNone
			}
			return this.ParseSendOrFunctionLiteral(token, context, constantPatternContext)
		} else if strEq(value, strp("return")) {
			token = nonNull(token.Next)
			this.ReportRecoverableErrorWithToken(token, diag.UnexpectedToken)
			return this.ParsePrimary(token, context, ConstantPatternContextNone)
		} else {
		}
	} else if kind == scanner.OPEN_PAREN_TOKEN && !context.IsContinuation() {
		return this.ParseParenthesizedExpressionFunctionLiteralOrRecordLiteral(token, constantPatternContext)
	} else if kind == scanner.OPEN_SQUARE_BRACKET_TOKEN || nonNull(token.Next).IsA(scanner.TokenTypeIndex) {
		this.Listener.HandleNoTypeArguments(nonNull(token.Next))
		return this.ParseLiteralListSuffix(token, nil)
	} else if kind == scanner.OPEN_CURLY_BRACKET_TOKEN {
		this.Listener.HandleNoTypeArguments(nonNull(token.Next))
		return this.ParseLiteralSetOrMapSuffix(token, nil)
	} else if kind == scanner.LT_TOKEN {
		return this.ParseLiteralListSetMapOrFunction(token, nil)
	} else {
	}
	return this.ParseSend(token, context, constantPatternContext)
}

func (this *Parser) ParseParenthesizedExpressionFunctionLiteralOrRecordLiteral(token *scanner.Token, constantPatternContext ConstantPatternContext) *scanner.Token {
	var next *scanner.Token = nonNull(token.Next)
	if this.MayParseFunctionExpressions {
		var nextToken *scanner.Token = nonNull(nonNull(next.EndGroup()).Next)
		var kind int = nextToken.Kind()
		if kind == scanner.FUNCTION_TOKEN || kind == scanner.OPEN_CURLY_BRACKET_TOKEN {
			this.Listener.HandleNoTypeVariables(next)
			return this.ParseFunctionExpression(token)
		} else if kind == scanner.KEYWORD_TOKEN || kind == scanner.IDENTIFIER_TOKEN {
			if nextToken.IsA(scanner.KeywordAsync) || nextToken.IsA(scanner.KeywordSync) {
				this.Listener.HandleNoTypeVariables(next)
				return this.ParseFunctionExpression(token)
			}
			kind = nonNull(nextToken.Next).Kind()
			if kind == scanner.FUNCTION_TOKEN || kind == scanner.OPEN_CURLY_BRACKET_TOKEN {
				this.Listener.HandleNoTypeVariables(next)
				return this.ParseFunctionExpression(token)
			}
		}
	}
	var old bool = this.MayParseFunctionExpressions
	this.MayParseFunctionExpressions = true
	token = this.ParseParenthesizedExpressionOrRecordLiteral(token, nil, constantPatternContext)
	this.MayParseFunctionExpressions = old
	return token
}

func (this *Parser) ParseParenthesizedExpressionOrRecordLiteral(token *scanner.Token, constKeywordForRecord *scanner.Token, constantPatternContext ConstantPatternContext) *scanner.Token {
	var begin *scanner.Token = nonNull(token.Next)
	this.Listener.BeginParenthesizedExpressionOrRecordLiteral(begin)
	token = begin
	var count int = 0
	var wasRecord bool = constKeywordForRecord != nil
	var wasValidRecord bool = false
	var illegalTrailingComma *scanner.Token
	for {
		var next *scanner.Token = nonNull(token.Next)
		if next.IsA(scanner.TokenTypeCloseParen) {
			if count == 0 {
				wasRecord = true
			}
			break
		} else if count == 0 && next.IsA(scanner.TokenTypeComma) && nonNull(next.Next).IsA(scanner.TokenTypeCloseParen) {
			illegalTrailingComma = next
			wasRecord = true
			token = next
			break
		}
		var colon *scanner.Token = nil
		if nonNull(next.Next).IsA(scanner.TokenTypeColon) || next.IsA(scanner.TokenTypeColon) {
			wasRecord = true
			token = nonNull(this.EnsureIdentifier(token, IdentifierContextNamedRecordFieldReference).Next)
			colon = token
			wasValidRecord = true
		}
		var beginExpressionToken *scanner.Token = token
		token = this.ParseExpression(token)
		next = nonNull(token.Next)
		if colon != nil {
			this.Listener.HandleNamedRecordField(colon)
		} else {
			this.Listener.HandlePositionalRecordField(nonNull(beginExpressionToken.Next))
		}
		count++
		if !next.IsA(scanner.TokenTypeComma) {
			break
		} else {
			wasRecord = true
			wasValidRecord = true
		}
		token = next
	}
	token = this.EnsureCloseParen(token, begin)
	if wasRecord {
		if count == 0 && illegalTrailingComma != nil {
			this.ReportRecoverableError(illegalTrailingComma, diag.RecordLiteralZeroFieldsWithTrailingComma)
		} else if count == 1 && !wasValidRecord {
			this.ReportRecoverableError(token, diag.RecordLiteralOnePositionalFieldNoTrailingComma)
		} else if count == 0 && constantPatternContext != ConstantPatternContextNone {
			this.ReportRecoverableError(begin, diag.InvalidConstantPatternEmptyRecordLiteral)
		}
		this.Listener.EndRecordLiteral(begin, count, constKeywordForRecord)
	} else {
		this.Listener.EndParenthesizedExpression(begin)
	}
	return token
}

func (this *Parser) ParseExpressionInParenthesisRest(token *scanner.Token, allowCase bool) *scanner.Token {
	var begin *scanner.Token = token
	token = this.ParseExpression(token)
	var next *scanner.Token = nonNull(token.Next)
	if this.IsPatternsFeatureEnabled && next.IsA(scanner.KeywordCase) {
		var case_ *scanner.Token = func() *scanner.Token { var _v *scanner.Token = next; token = _v; return _v }()
		token = this.ParsePattern(token, PatternContextMatching, 1)
		next = nonNull(token.Next)
		var when *scanner.Token
		if next.IsA(scanner.KeywordWhen) {
			when = func() *scanner.Token { var _v *scanner.Token = next; token = _v; return _v }()
			this.Listener.BeginPatternGuard(when)
			token = this.ParseExpression(token)
			this.Listener.EndPatternGuard(when)
		}
		token = this.EnsureCloseParen(token, begin)
		this.Listener.HandleParenthesizedCondition(begin, case_, when)
	} else {
		token = this.EnsureCloseParen(token, begin)
		this.Listener.HandleParenthesizedCondition(begin, nil, nil)
	}
	return token
}

func (this *Parser) ParseThisExpression(token *scanner.Token, context IdentifierContext) *scanner.Token {
	var thisToken *scanner.Token = func() *scanner.Token { var _v *scanner.Token = nonNull(token.Next); token = _v; return _v }()
	this.Listener.HandleThisExpression(thisToken, context)
	var next *scanner.Token = nonNull(token.Next)
	if next.IsA(scanner.TokenTypeOpenParen) {
		this.Listener.HandleNoTypeArguments(next)
		token = this.ParseArguments(token)
		this.Listener.HandleSend(thisToken, token)
	}
	return token
}

func (this *Parser) ParseSuperExpression(token *scanner.Token, context IdentifierContext) *scanner.Token {
	var superToken *scanner.Token = func() *scanner.Token { var _v *scanner.Token = nonNull(token.Next); token = _v; return _v }()
	this.Listener.HandleSuperExpression(superToken, context)
	var next *scanner.Token = nonNull(token.Next)
	if next.IsA(scanner.TokenTypeOpenParen) {
		this.Listener.HandleNoTypeArguments(next)
		token = this.ParseArguments(token)
		this.Listener.HandleSend(superToken, token)
	} else if next.IsA(scanner.TokenTypeQuestionPeriod) {
		this.ReportRecoverableError(next, diag.SuperNullAware)
	}
	return token
}

func (this *Parser) ParseLiteralListSuffix(token *scanner.Token, constKeyword *scanner.Token) *scanner.Token {
	var beforeToken *scanner.Token = token
	var beginToken *scanner.Token = func() *scanner.Token { var _v *scanner.Token = nonNull(token.Next); token = _v; return _v }()
	var count int = 0
	if token.IsA(scanner.TokenTypeIndex) {
		token = nonNull(this.RewriteSquareBrackets(beforeToken).Next)
		this.Listener.HandleLiteralList(0, token, constKeyword, nonNull(token.Next))
		return nonNull(token.Next)
	}
	var old bool = this.MayParseFunctionExpressions
	this.MayParseFunctionExpressions = true
	for {
		var next *scanner.Token = nonNull(token.Next)
		if next.IsA(scanner.TokenTypeCloseSquareBracket) {
			token = next
			break
		}
		var ifCount int = 0
		var info LiteralEntryInfo = this.computeLiteralEntry(token)
		for info != nil {
			next = nonNull(token.Next)
			if info.HasEntry() {
				if next.IsA(scanner.TokenTypeQuestion) {
					var nullAwareToken *scanner.Token = next
					token = next
					token = this.ParseExpression(token)
					this.Listener.HandleNullAwareElement(nullAwareToken)
				} else {
					token = this.ParseExpression(token)
				}
			} else {
				token = info.Parse(token, this)
			}
			ifCount += info.IfConditionDelta()
			info = this.nextLiteralEntry(info, token)
		}
		next = nonNull(token.Next)
		count++
		if !next.IsA(scanner.TokenTypeComma) {
			if next.IsA(scanner.TokenTypeCloseSquareBracket) {
				token = next
				break
			}
			if !looksLikeLiteralEntry(next) {
				if nonNull(beginToken.EndGroup()).IsSynthetic() {
					token = this.Rewriter().MoveSynthetic(token, nonNull(beginToken.EndGroup()))
				} else {
					this.ReportRecoverableError(next, diag.ExpectedButGot.WithArguments("]"))
					token = nonNull(beginToken.EndGroup())
				}
				break
			}
			var comma *scanner.Token = scanner.NewSyntheticToken(scanner.TokenTypeComma, next.Offset)
			var message *diag.Message = func() *diag.Message {
				if ifCount > 0 {
					return diag.ExpectedElseOrComma
				}
				return diag.ExpectedButGot.WithArguments(",")
			}()
			next = this.RewriteAndRecover(token, message, comma)
		}
		token = next
	}
	this.MayParseFunctionExpressions = old
	this.Listener.HandleLiteralList(count, beginToken, constKeyword, token)
	return token
}

func (this *Parser) ParseLiteralSetOrMapSuffix(token *scanner.Token, constKeyword *scanner.Token) *scanner.Token {
	var leftBrace *scanner.Token = func() *scanner.Token { var _v *scanner.Token = nonNull(token.Next); token = _v; return _v }()
	var next *scanner.Token = nonNull(token.Next)
	if next.IsA(scanner.TokenTypeCloseCurlyBracket) {
		this.Listener.HandleLiteralSetOrMap(0, leftBrace, constKeyword, next, false)
		return next
	}
	var old bool = this.MayParseFunctionExpressions
	this.MayParseFunctionExpressions = true
	var count int = 0
	var hasSetEntry *bool
	for {
		var ifCount int = 0
		var info LiteralEntryInfo = this.computeLiteralEntry(token)
		if info == simpleEntry {
			token = this.ParseExpression(token)
			var isMapEntry bool = nonNull(token.Next).IsA(scanner.TokenTypeColon)
			if hasSetEntry == nil {
				hasSetEntry = ptr(!isMapEntry)
			}
			if isMapEntry {
				var colon *scanner.Token = nonNull(token.Next)
				token = colon
				var next *scanner.Token = nonNull(token.Next)
				var nullAwareValueToken *scanner.Token
				if next.IsA(scanner.TokenTypeQuestionPeriod) {
					token = func() *scanner.Token {
						var _v *scanner.Token = this.splitFollowingQuestionPeriod(token)
						nullAwareValueToken = _v
						return _v
					}()
				} else if next.IsA(scanner.TokenTypeQuestion) {
					token = func() *scanner.Token { var _v *scanner.Token = next; nullAwareValueToken = _v; return _v }()
				}
				token = this.ParseExpression(token)
				this.Listener.HandleLiteralMapEntry(colon, nonNull(token.Next), nil, nullAwareValueToken)
			}
		} else {
			for info != nil {
				if info.HasEntry() {
					var nullAwareKeyToken *scanner.Token
					var next *scanner.Token = nonNull(token.Next)
					if next.IsA(scanner.TokenTypeQuestion) {
						nullAwareKeyToken = next
						token = nullAwareKeyToken
					}
					token = this.ParseExpression(token)
					if nonNull(token.Next).IsA(scanner.TokenTypeColon) {
						var colon *scanner.Token = nonNull(token.Next)
						token = colon
						var nullAwareValueToken *scanner.Token
						var next *scanner.Token = nonNull(token.Next)
						if next.IsA(scanner.TokenTypeQuestionPeriod) {
							token = func() *scanner.Token {
								var _v *scanner.Token = this.splitFollowingQuestionPeriod(token)
								nullAwareValueToken = _v
								return _v
							}()
						} else if next.IsA(scanner.TokenTypeQuestion) {
							token = func() *scanner.Token { var _v *scanner.Token = next; nullAwareValueToken = _v; return _v }()
						}
						token = this.ParseExpression(token)
						this.Listener.HandleLiteralMapEntry(colon, nonNull(token.Next), nullAwareKeyToken, nullAwareValueToken)
					} else if nullAwareKeyToken != nil {
						this.Listener.HandleNullAwareElement(nullAwareKeyToken)
					}
				} else {
					token = info.Parse(token, this)
				}
				ifCount += info.IfConditionDelta()
				info = this.nextLiteralEntry(info, token)
			}
		}
		count++
		next = nonNull(token.Next)
		var comma *scanner.Token
		if next.IsA(scanner.TokenTypeComma) {
			comma = func() *scanner.Token { var _v *scanner.Token = next; token = _v; return _v }()
			next = nonNull(token.Next)
		}
		if next.IsA(scanner.TokenTypeCloseCurlyBracket) {
			this.Listener.HandleLiteralSetOrMap(count, leftBrace, constKeyword, next, func() bool {
				if _v := hasSetEntry; _v != nil {
					return *_v
				}
				return false
			}())
			this.MayParseFunctionExpressions = old
			return next
		}
		if comma == nil {
			if looksLikeLiteralEntry(next) {
				var comma *scanner.Token = scanner.NewSyntheticToken(scanner.TokenTypeComma, next.Offset)
				var message *diag.Message = func() *diag.Message {
					if ifCount > 0 {
						return diag.ExpectedElseOrComma
					}
					return diag.ExpectedButGot.WithArguments(",")
				}()
				token = this.RewriteAndRecover(token, message, comma)
			} else {
				this.ReportRecoverableError(next, diag.ExpectedButGot.WithArguments("}"))
				next = nonNull(leftBrace.EndGroup())
				this.Listener.HandleLiteralSetOrMap(count, leftBrace, constKeyword, next, func() bool {
					if _v := hasSetEntry; _v != nil {
						return *_v
					}
					return false
				}())
				this.MayParseFunctionExpressions = old
				return next
			}
		}
	}
}

func (this *Parser) computeLiteralEntry(token *scanner.Token) LiteralEntryInfo {
	if nonNull(token.Next).IsA(scanner.TokenTypeQuestionPeriod) {
		this.splitFollowingQuestionPeriod(token)
	}
	return computeLiteralEntry(token)
}

func (this *Parser) nextLiteralEntry(info LiteralEntryInfo, token *scanner.Token) LiteralEntryInfo {
	if nonNull(token.Next).IsA(scanner.TokenTypeQuestionPeriod) {
		this.splitFollowingQuestionPeriod(token)
	}
	return info.ComputeNext(token)
}

func (this *Parser) ParseLiteralFunctionSuffix(token *scanner.Token) *scanner.Token {
	var next *scanner.Token = nonNull(nonNull(nonNull(token.Next).EndGroup()).Next)
	var kind int = next.Kind()
	if kind != scanner.FUNCTION_TOKEN && kind != scanner.OPEN_CURLY_BRACKET_TOKEN && (kind != scanner.KEYWORD_TOKEN || !next.IsA(scanner.KeywordAsync) && !next.IsA(scanner.KeywordSync)) {
		this.ReportRecoverableErrorWithToken(next, diag.UnexpectedToken)
	}
	return this.ParseFunctionExpression(token)
}

func (this *Parser) ParseLiteralListSetMapOrFunction(start *scanner.Token, constKeyword *scanner.Token) *scanner.Token {
	var typeParamOrArg TypeParamOrArgInfo = computeTypeParamOrArg(start, true, false)
	var token *scanner.Token = typeParamOrArg.Skip(start)
	if nonNull(token.Next).IsA(scanner.TokenTypeOpenParen) {
		if constKeyword != nil {
			this.ReportRecoverableErrorWithToken(constKeyword, diag.UnexpectedToken)
		}
		token = typeParamOrArg.ParseVariables(start, this)
		return this.ParseLiteralFunctionSuffix(token)
	}
	token = typeParamOrArg.ParseArguments(start, this)
	var next *scanner.Token = nonNull(token.Next)
	if next.IsA(scanner.TokenTypeOpenCurlyBracket) {
		if typeParamOrArg.TypeArgumentCount() > 2 {
			this.ReportRecoverableErrorWithEnd(nonNull(start.Next), token, diag.SetOrMapLiteralTooManyTypeArguments)
		}
		return this.ParseLiteralSetOrMapSuffix(token, constKeyword)
	}
	if !next.IsA(scanner.TokenTypeOpenSquareBracket) && !next.IsA(scanner.TokenTypeIndex) {
		this.ReportRecoverableError(next, diag.ExpectedButGot.WithArguments("["))
		this.Rewriter().InsertSyntheticToken(token, scanner.TokenTypeIndex)
	}
	return this.ParseLiteralListSuffix(token, constKeyword)
}

func (this *Parser) ParseMapLiteralEntry(token *scanner.Token) *scanner.Token {
	var info LiteralEntryInfo = computeLiteralEntry(token)
	for info != nil {
		if info.HasEntry() {
			token = this.ParseExpression(token)
			var colon *scanner.Token = this.EnsureColon(token)
			token = this.ParseExpression(colon)
			this.Listener.HandleLiteralMapEntry(colon, nonNull(token.Next), nil, nil)
		} else {
			token = info.Parse(token, this)
		}
		info = info.ComputeNext(token)
	}
	return token
}

func (this *Parser) ParseSendOrFunctionLiteral(token *scanner.Token, context IdentifierContext, constantPatternContext ConstantPatternContext) *scanner.Token {
	if !this.MayParseFunctionExpressions || context.IsContinuation() {
		return this.ParseSend(token, context, constantPatternContext)
	}
	var typeInfo TypeInfo = computeType(token, false, false, false)
	var beforeName *scanner.Token = typeInfo.SkipType(token)
	var name *scanner.Token = nonNull(beforeName.Next)
	if name.IsIdentifier() {
		var typeParam TypeParamOrArgInfo = computeTypeParamOrArg(name, false, false)
		var next *scanner.Token = nonNull(typeParam.Skip(name).Next)
		if next.IsA(scanner.TokenTypeOpenParen) {
			if this.LooksLikeFunctionBody(nonNull(nonNull(next.EndGroup()).Next)) {
				return this.ParseFunctionLiteral(token, beforeName, name, typeInfo, typeParam, context)
			}
		}
	}
	return this.ParseSend(token, context, constantPatternContext)
}

func (this *Parser) ParseConstructorInvocationArguments(token *scanner.Token) *scanner.Token {
	var next *scanner.Token = nonNull(token.Next)
	if !next.IsA(scanner.TokenTypeOpenParen) {
		var typeArg TypeParamOrArgInfo = computeTypeParamOrArg(token, false, false)
		if typeArg == noTypeParamOrArg {
			this.ReportRecoverableError(token, diag.ExpectedAfterButGot.WithArguments("("))
		} else {
			this.ReportRecoverableError(token, diag.ConstructorWithTypeArguments)
			token = typeArg.ParseArguments(token, this)
			this.Listener.HandleInvalidTypeArguments(token)
			next = nonNull(token.Next)
		}
		if !next.IsA(scanner.TokenTypeOpenParen) {
			next = this.Rewriter().InsertParens(token, false)
		}
	}
	return this.ParseArgumentsRest(next)
}

func (this *Parser) ParseNewExpression(token *scanner.Token) *scanner.Token {
	var newKeyword *scanner.Token = nonNull(token.Next)
	var potentialTypeArg TypeParamOrArgInfo
	var next *scanner.Token = nonNull(newKeyword.Next)
	if next.Kind() == scanner.IDENTIFIER_TOKEN {
		var identifier *scanner.Token = next
		var value string = identifier.Lexeme()
		if (value == "Map" || value == "Set") && !nonNull(identifier.Next).IsA(scanner.TokenTypePeriod) {
			potentialTypeArg = computeTypeParamOrArg(identifier, false, false)
			var afterToken *scanner.Token = nonNull(potentialTypeArg.Skip(identifier).Next)
			if afterToken.IsA(scanner.TokenTypeOpenCurlyBracket) {
				this.ReportRecoverableErrorWithEnd(newKeyword, identifier, diag.LiteralWithClassAndNew.WithArguments(strings.ToLower(value), identifier))
				return this.ParsePrimary(identifier, IdentifierContextExpression, ConstantPatternContextNone)
			}
		} else if value == "List" && !nonNull(identifier.Next).IsA(scanner.TokenTypePeriod) {
			potentialTypeArg = computeTypeParamOrArg(identifier, false, false)
			var afterToken *scanner.Token = nonNull(potentialTypeArg.Skip(identifier).Next)
			if afterToken.IsA(scanner.TokenTypeOpenSquareBracket) || afterToken.IsA(scanner.TokenTypeIndex) {
				this.ReportRecoverableErrorWithEnd(newKeyword, identifier, diag.LiteralWithClassAndNew.WithArguments(strings.ToLower(value), identifier))
				return this.ParsePrimary(identifier, IdentifierContextExpression, ConstantPatternContextNone)
			}
		}
	} else {
		var notIdentifier *scanner.Token = next
		var value string = notIdentifier.Lexeme()
		if value == "<" {
			potentialTypeArg = computeTypeParamOrArg(newKeyword, false, false)
			var afterToken *scanner.Token = nonNull(potentialTypeArg.Skip(newKeyword).Next)
			if afterToken.IsA(scanner.TokenTypeOpenCurlyBracket) || afterToken.IsA(scanner.TokenTypeOpenSquareBracket) || afterToken.IsA(scanner.TokenTypeIndex) {
				this.ReportRecoverableError(newKeyword, diag.LiteralWithNew)
				return this.ParsePrimary(newKeyword, IdentifierContextExpression, ConstantPatternContextNone)
			}
		} else if value == "{" || value == "[" || value == "[]" {
			this.ReportRecoverableError(newKeyword, diag.LiteralWithNew)
			return this.ParsePrimary(newKeyword, IdentifierContextExpression, ConstantPatternContextNone)
		}
	}
	this.Listener.BeginNewExpression(newKeyword)
	token = this.ParseConstructorReference(newKeyword, ConstructorReferenceContextNew, potentialTypeArg)
	token = this.ParseConstructorInvocationArguments(token)
	this.Listener.EndNewExpression(newKeyword)
	return token
}

func (this *Parser) ParseImplicitCreationExpression(token *scanner.Token, openAngleBracket *scanner.Token, typeArg TypeParamOrArgInfo) *scanner.Token {
	var begin *scanner.Token = nonNull(token.Next)
	this.Listener.BeginImplicitCreationExpression(begin)
	token = this.ParseConstructorReference(token, ConstructorReferenceContextImplicit, typeArg)
	token = this.ParseConstructorInvocationArguments(token)
	this.Listener.EndImplicitCreationExpression(begin, openAngleBracket)
	return token
}

func (this *Parser) ParseConstExpression(token *scanner.Token) *scanner.Token {
	var constKeyword *scanner.Token = func() *scanner.Token { var _v *scanner.Token = nonNull(token.Next); token = _v; return _v }()
	var next *scanner.Token = nonNull(token.Next)
	var value *string = next.StringValue()
	if (strEq(value, strp("["))) || (strEq(value, strp("[]"))) {
		this.Listener.BeginConstLiteral(next)
		this.Listener.HandleNoTypeArguments(next)
		token = this.ParseLiteralListSuffix(token, constKeyword)
		this.Listener.EndConstLiteral(token)
		return token
	}
	if strEq(value, strp("(")) {
		this.Listener.BeginConstLiteral(next)
		token = this.ParseParenthesizedExpressionOrRecordLiteral(token, constKeyword, ConstantPatternContextNone)
		this.Listener.EndConstLiteral(token)
		return token
	}
	if strEq(value, strp("{")) {
		this.Listener.BeginConstLiteral(next)
		this.Listener.HandleNoTypeArguments(next)
		token = this.ParseLiteralSetOrMapSuffix(token, constKeyword)
		this.Listener.EndConstLiteral(token)
		return token
	}
	if strEq(value, strp("<")) {
		this.Listener.BeginConstLiteral(next)
		token = this.ParseLiteralListSetMapOrFunction(token, constKeyword)
		this.Listener.EndConstLiteral(token)
		return token
	}
	var lexeme string = next.Lexeme()
	var nextNext *scanner.Token = nonNull(next.Next)
	var potentialTypeArg TypeParamOrArgInfo
	if (lexeme == "Map" || lexeme == "Set") && !nextNext.IsA(scanner.TokenTypePeriod) {
		potentialTypeArg = computeTypeParamOrArg(next, false, false)
		var afterToken *scanner.Token = nonNull(potentialTypeArg.Skip(next).Next)
		if afterToken.IsA(scanner.TokenTypeOpenCurlyBracket) {
			var nextValue *string = nextNext.StringValue()
			if strEq(nextValue, strp("{")) {
				this.ReportRecoverableError(next, diag.LiteralWithClass.WithArguments(strings.ToLower(lexeme), next))
				this.Listener.BeginConstLiteral(nextNext)
				this.Listener.HandleNoTypeArguments(nextNext)
				token = this.ParseLiteralSetOrMapSuffix(next, constKeyword)
				this.Listener.EndConstLiteral(token)
				return token
			}
			if strEq(nextValue, strp("<")) {
				this.ReportRecoverableError(next, diag.LiteralWithClass.WithArguments(strings.ToLower(lexeme), next))
				this.Listener.BeginConstLiteral(nextNext)
				token = this.ParseLiteralListSetMapOrFunction(next, constKeyword)
				this.Listener.EndConstLiteral(token)
				return token
			}
		}
	} else if lexeme == "List" && !nextNext.IsA(scanner.TokenTypePeriod) {
		potentialTypeArg = computeTypeParamOrArg(next, false, false)
		var afterToken *scanner.Token = nonNull(potentialTypeArg.Skip(next).Next)
		if afterToken.IsA(scanner.TokenTypeOpenSquareBracket) || afterToken.IsA(scanner.TokenTypeIndex) {
			var nextValue *string = nextNext.StringValue()
			if (strEq(nextValue, strp("["))) || (strEq(nextValue, strp("[]"))) {
				this.ReportRecoverableError(next, diag.LiteralWithClass.WithArguments(strings.ToLower(lexeme), next))
				this.Listener.BeginConstLiteral(nextNext)
				this.Listener.HandleNoTypeArguments(nextNext)
				token = this.ParseLiteralListSuffix(next, constKeyword)
				this.Listener.EndConstLiteral(token)
				return token
			}
			if strEq(nextValue, strp("<")) {
				this.ReportRecoverableError(next, diag.LiteralWithClass.WithArguments(strings.ToLower(lexeme), next))
				this.Listener.BeginConstLiteral(nextNext)
				token = this.ParseLiteralListSetMapOrFunction(next, constKeyword)
				this.Listener.EndConstLiteral(token)
				return token
			}
		}
	}
	this.Listener.BeginConstExpression(constKeyword)
	token = this.ParseConstructorReference(token, ConstructorReferenceContextConst, potentialTypeArg)
	token = this.ParseConstructorInvocationArguments(token)
	this.Listener.EndConstExpression(constKeyword)
	return token
}

func (this *Parser) ParseLiteralInt(token *scanner.Token) *scanner.Token {
	token = nonNull(token.Next)
	this.Listener.HandleLiteralInt(token)
	return token
}

func (this *Parser) ParseLiteralIntWithSeparators(token *scanner.Token) *scanner.Token {
	token = nonNull(token.Next)
	this.Listener.HandleLiteralIntWithSeparators(token)
	return token
}

func (this *Parser) ParseLiteralDouble(token *scanner.Token) *scanner.Token {
	token = nonNull(token.Next)
	this.Listener.HandleLiteralDouble(token)
	return token
}

func (this *Parser) ParseLiteralDoubleWithSeparators(token *scanner.Token) *scanner.Token {
	token = nonNull(token.Next)
	this.Listener.HandleLiteralDoubleWithSeparators(token)
	return token
}

func (this *Parser) ParseLiteralString(token *scanner.Token) *scanner.Token {
	var startToken *scanner.Token = token
	var old bool = this.MayParseFunctionExpressions
	this.MayParseFunctionExpressions = true
	token = this.ParseSingleLiteralString(token)
	var count int = 1
	for nonNull(token.Next).Kind() == scanner.STRING_TOKEN {
		token = this.ParseSingleLiteralString(token)
		count++
	}
	if count > 1 {
		this.Listener.HandleAdjacentStringLiterals(startToken, count)
	}
	this.MayParseFunctionExpressions = old
	return token
}

func (this *Parser) ParseLiteralSymbol(token *scanner.Token) *scanner.Token {
	var hashToken *scanner.Token = func() *scanner.Token { var _v *scanner.Token = nonNull(token.Next); token = _v; return _v }()
	this.Listener.BeginLiteralSymbol(hashToken)
	var next *scanner.Token = nonNull(token.Next)
	if next.IsUserDefinableOperator() {
		this.Listener.HandleOperator(next)
		this.Listener.EndLiteralSymbol(hashToken, 1)
		return next
	} else if next.IsA(scanner.KeywordVoid) {
		this.Listener.HandleSymbolVoid(next)
		this.Listener.EndLiteralSymbol(hashToken, 1)
		return next
	} else {
		var count int = 1
		token = this.EnsureIdentifier(token, IdentifierContextLiteralSymbol)
		for nonNull(token.Next).IsA(scanner.TokenTypePeriod) {
			count++
			token = this.EnsureIdentifier(nonNull(token.Next), IdentifierContextLiteralSymbolContinuation)
		}
		this.Listener.EndLiteralSymbol(hashToken, count)
		return token
	}
}

func (this *Parser) ParseSingleLiteralString(token *scanner.Token) *scanner.Token {
	token = nonNull(token.Next)
	this.Listener.BeginLiteralString(token)
	var interpolationCount int = 0
	var next *scanner.Token = nonNull(token.Next)
	var kind int = next.Kind()
	for kind != scanner.EOF_TOKEN {
		if kind == scanner.STRING_INTERPOLATION_TOKEN {
			token = nonNull(this.ParseExpression(next).Next)
			if !token.IsA(scanner.TokenTypeCloseCurlyBracket) {
				this.ReportRecoverableError(token, diag.ExpectedButGot.WithArguments("}"))
				token = nonNull(next.EndGroup())
			}
			this.Listener.HandleInterpolationExpression(next, token)
		} else if kind == scanner.STRING_INTERPOLATION_IDENTIFIER_TOKEN {
			token = this.ParseIdentifierExpression(next)
			this.Listener.HandleInterpolationExpression(next, nil)
		} else {
			break
		}
		interpolationCount++
		token = this.ParseStringPart(token)
		next = nonNull(token.Next)
		kind = next.Kind()
	}
	this.Listener.EndLiteralString(interpolationCount, token)
	return token
}

func (this *Parser) ParseIdentifierExpression(token *scanner.Token) *scanner.Token {
	if this.mode != parseFull {
		return nonNull(token.Next)
	}
	var next *scanner.Token = nonNull(token.Next)
	if next.Kind() == scanner.KEYWORD_TOKEN && (strEq(next.StringValue(), strp("this"))) {
		this.Listener.HandleThisExpression(next, IdentifierContextExpression)
		return next
	} else {
		return this.ParseSend(token, IdentifierContextExpression, ConstantPatternContextNone)
	}
}

func (this *Parser) ParseLiteralBool(token *scanner.Token) *scanner.Token {
	token = nonNull(token.Next)
	this.Listener.HandleLiteralBool(token)
	return token
}

func (this *Parser) ParseLiteralNull(token *scanner.Token) *scanner.Token {
	token = nonNull(token.Next)
	this.Listener.HandleLiteralNull(token)
	return token
}

func (this *Parser) ParseSend(token *scanner.Token, context IdentifierContext, constantPatternContext ConstantPatternContext) *scanner.Token {
	var potentialTypeArg TypeParamOrArgInfo
	var afterToken *scanner.Token
	var next *scanner.Token = nonNull(token.Next)
	if next.Kind() == scanner.IDENTIFIER_TOKEN {
		var identifier *scanner.Token = next
		potentialTypeArg = computeTypeParamOrArg(identifier, false, false)
		afterToken = nonNull(potentialTypeArg.Skip(identifier).Next)
		if afterToken.IsA(scanner.TokenTypeOpenCurlyBracket) {
			var value string = identifier.Lexeme()
			if value == "Map" || value == "Set" {
				this.ReportRecoverableError(identifier, diag.LiteralWithClass.WithArguments(strings.ToLower(value), identifier))
				return this.ParsePrimary(identifier, context, ConstantPatternContextNone)
			}
		} else if (potentialTypeArg != noTypeParamOrArg && afterToken.IsA(scanner.TokenTypeOpenSquareBracket)) || afterToken.IsA(scanner.TokenTypeIndex) {
			var value string = identifier.Lexeme()
			if value == "List" {
				this.ReportRecoverableError(identifier, diag.LiteralWithClass.WithArguments(strings.ToLower(value), identifier))
				return this.ParsePrimary(identifier, context, ConstantPatternContextNone)
			}
		}
	}
	var beginToken *scanner.Token = func() *scanner.Token {
		var _v *scanner.Token = this.EnsureIdentifier(token, context)
		token = _v
		return _v
	}()
	if potentialTypeArg == nil {
		potentialTypeArg = computeTypeParamOrArg(token, false, false)
	}
	if afterToken == nil {
		afterToken = nonNull(potentialTypeArg.Skip(token).Next)
	}
	var typeArg TypeParamOrArgInfo
	if afterToken.IsA(scanner.TokenTypeOpenParen) && !potentialTypeArg.Recovered() {
		typeArg = potentialTypeArg
	} else {
		typeArg = noTypeParamOrArg
	}
	if typeArg != noTypeParamOrArg {
		token = typeArg.ParseArguments(token, this)
	}
	if constantPatternContext == ConstantPatternContextExplicit && !(nonNull(token.Next).IsA(scanner.TokenTypePeriod) || nonNull(token.Next).IsA(scanner.TokenTypeOpenParen) || nonNull(token.Next).IsA(scanner.TokenTypeLt)) {
		this.ReportRecoverableError(token, diag.InvalidConstantPatternConstPrefix)
		constantPatternContext = ConstantPatternContextNone
	}
	if typeArg == noTypeParamOrArg && !nonNull(token.Next).IsA(scanner.TokenTypeOpenParen) {
		this.Listener.HandleSendWithoutArguments(beginToken, token, nonNull(token.Next))
		return token
	}
	if typeArg == noTypeParamOrArg {
		token = this.ParseArgumentsOpt(token)
		this.Listener.HandleInvocationWithoutTypeArguments(beginToken, token)
		return token
	}
	token = this.ParseArgumentsOpt(token)
	this.Listener.HandleSend(beginToken, token)
	return token
}

func (this *Parser) ParseArgumentsOptMetadata(token *scanner.Token, hasTypeArguments bool) *scanner.Token {
	var next *scanner.Token = nonNull(token.Next)
	if !next.IsA(scanner.TokenTypeOpenParen) {
		this.Listener.HandleNoArguments(next)
		return token
	} else if token.CharEnd() == next.CharOffset() {
		return this.ParseArguments(token)
	} else {
		if hasTypeArguments {
			this.ReportRecoverableError(next, diag.MetadataSpaceBeforeParenthesis)
			return this.ParseArguments(token)
		}
		var startParen *scanner.Token = next
		var endParen *scanner.Token = nonNull(startParen.EndGroup())
		var afterParen *scanner.Token = nonNull(endParen.Next)
		var value *string = afterParen.StringValue()
		if (strEq(value, strp("class"))) || (strEq(value, strp("enum"))) {
			this.ReportRecoverableError(next, diag.MetadataSpaceBeforeParenthesis)
			return this.ParseArguments(token)
		}
		this.Listener.HandleNoArguments(next)
		return token
	}
}

func (this *Parser) ParseArgumentsOpt(token *scanner.Token) *scanner.Token {
	if this.mode != parseFull {
		return this.SkipArgumentsOpt(token)
	}
	var next *scanner.Token = nonNull(token.Next)
	if !next.IsA(scanner.TokenTypeOpenParen) {
		this.Listener.HandleNoArguments(next)
		return token
	} else {
		return this.ParseArguments(token)
	}
}

func (this *Parser) ParseArguments(token *scanner.Token) *scanner.Token {
	return this.ParseArgumentsRest(nonNull(token.Next))
}

func (this *Parser) ParseArgumentsRest(token *scanner.Token) *scanner.Token {
	var begin *scanner.Token = token
	this.Listener.BeginArguments(begin)
	var argumentCount int = 0
	var old bool = this.MayParseFunctionExpressions
	this.MayParseFunctionExpressions = true
	for {
		var next *scanner.Token = nonNull(token.Next)
		if next.IsA(scanner.TokenTypeCloseParen) {
			token = next
			break
		}
		var colon *scanner.Token = nil
		if nonNull(next.Next).IsA(scanner.TokenTypeColon) || next.IsA(scanner.TokenTypeColon) {
			token = nonNull(this.EnsureIdentifier(token, IdentifierContextNamedArgumentReference).Next)
			colon = token
		}
		var expressionHandled bool = false
		var beginExpressionToken *scanner.Token = token
		if this.AllowedToShortcutParseExpression() {
			var next1 *scanner.Token = nonNull(token.Next)
			if next1.IsA(scanner.TokenTypeIdentifier) {
				var next2 *scanner.Token = nonNull(next1.Next)
				if next2.IsA(scanner.TokenTypeComma) || next2.IsA(scanner.TokenTypeCloseParen) {
					this.Listener.HandleIdentifier(next1, IdentifierContextExpression)
					this.Listener.HandleSendWithoutArguments(next1, next1, next2)
					token = next1
					expressionHandled = true
				} else if next2.IsA(scanner.TokenTypePeriod) {
					var next3 *scanner.Token = nonNull(next2.Next)
					if next3.IsA(scanner.TokenTypeIdentifier) {
						var next4 *scanner.Token = nonNull(next3.Next)
						if next4.IsA(scanner.TokenTypeComma) || next4.IsA(scanner.TokenTypeCloseParen) {
							this.Listener.HandleIdentifier(next1, IdentifierContextExpression)
							this.Listener.HandleSendWithoutArguments(next1, next1, next2)
							this.Listener.HandleIdentifier(next3, IdentifierContextExpressionContinuation)
							this.Listener.HandleSendWithoutArguments(next3, next3, next4)
							this.Listener.HandleDotAccess(next2, next3, false)
							token = next3
							expressionHandled = true
						}
					}
				}
			} else if next1.IsA(scanner.TokenTypeString) {
				var next2 *scanner.Token = nonNull(next1.Next)
				if next2.IsA(scanner.TokenTypeComma) || next2.IsA(scanner.TokenTypeCloseParen) {
					this.Listener.BeginLiteralString(next1)
					this.Listener.EndLiteralString(0, next1)
					token = next1
					expressionHandled = true
				}
			}
		}
		if !expressionHandled {
			token = this.ParseExpression(token)
		}
		next = nonNull(token.Next)
		if colon != nil {
			this.Listener.HandleNamedArgument(colon)
		} else {
			this.Listener.HandlePositionalArgument(nonNull(beginExpressionToken.Next))
		}
		argumentCount++
		if !next.IsA(scanner.TokenTypeComma) {
			if next.IsA(scanner.TokenTypeCloseParen) {
				token = next
				break
			}
			if looksLikeExpressionStart(next) {
				next = this.RewriteAndRecover(token, diag.ExpectedButGot.WithArguments(","), scanner.NewSyntheticToken(scanner.TokenTypeComma, next.Offset))
			} else {
				token = this.EnsureCloseParen(token, begin)
				break
			}
		}
		token = next
	}
	this.MayParseFunctionExpressions = old
	this.Listener.EndArguments(argumentCount, begin, token)
	return token
}

func (this *Parser) ParseOptionallyInitializedIdentifier(token *scanner.Token) *scanner.Token {
	var nameToken *scanner.Token = this.EnsureIdentifier(token, IdentifierContextLocalVariableDeclaration)
	this.Listener.BeginInitializedIdentifier(nameToken)
	token = this.ParseVariableInitializerOpt(nameToken)
	this.Listener.EndInitializedIdentifier(nameToken)
	return token
}

func (this *Parser) ParseAwaitExpression(token *scanner.Token, allowCascades bool) *scanner.Token {
	var awaitToken *scanner.Token = nonNull(token.Next)
	this.Listener.BeginAwaitExpression(awaitToken)
	token = this.ParsePrecedenceExpression(awaitToken, scanner.POSTFIX_PRECEDENCE, allowCascades, ConstantPatternContextNone)
	if this.InAsync() {
		this.Listener.EndAwaitExpression(awaitToken, token)
	} else {
		var errorCode *diag.Message = diag.AwaitNotAsync
		this.ReportRecoverableError(awaitToken, errorCode)
		this.Listener.EndInvalidAwaitExpression(awaitToken, token, errorCode)
	}
	return token
}

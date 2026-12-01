// Port of parser_impl.dart (recovery).

package parser

import (
	"github.com/codenameakshay/dartgo/internal/parser/diag"
	"github.com/codenameakshay/dartgo/internal/scanner"
	"strings"
)

func (this *Parser) Rewriter() TokenStreamRewriter {
	return func() TokenStreamRewriter {
		if this.CachedRewriter == nil {
			this.CachedRewriter = NewTokenStreamRewriterImpl()
		}
		return this.CachedRewriter
	}()
}

func (this *Parser) ParseImportRecovery(token *scanner.Token) *scanner.Token {
	var primaryListener Listener = this.Listener
	var recoveryListener *ImportRecoveryListener = NewImportRecoveryListener()
	this.Listener = recoveryListener
	token = this.ParseConditionalUriStar(token)
	token = this.ParseImportPrefixOpt(token)
	token = this.ParseCombinatorStar(token)
	var firstDeferredKeyword *scanner.Token = recoveryListener.DeferredKeyword()
	var hasPrefix bool = recoveryListener.AsKeyword() != nil
	var hasCombinator bool = recoveryListener.HasCombinator()
	recoveryListener.SetListener(primaryListener)
	var semicolon *scanner.Token
	for _first := true; _first || semicolon == nil; _first = false {
		var start *scanner.Token = nonNull(token.Next)
		token = this.SkipUnexpectedTokenOpt(token, []string{"if", "deferred", "as", "hide", "show", ";"})
		recoveryListener.Clear()
		token = this.ParseConditionalUriStar(token)
		if recoveryListener.IfKeyword() != nil {
			if firstDeferredKeyword != nil {
			} else if hasPrefix {
			} else if hasCombinator {
			}
		}
		if nonNull(token.Next).IsA(scanner.KeywordDeferred) && !nonNull(nonNull(token.Next).Next).IsA(scanner.KeywordAs) {
			this.Listener.HandleImportPrefix(nonNull(token.Next), nil)
			token = nonNull(token.Next)
		} else {
			token = this.ParseImportPrefixOpt(token)
		}
		if recoveryListener.DeferredKeyword() != nil {
			if firstDeferredKeyword != nil {
				this.ReportRecoverableError(nonNull(recoveryListener.DeferredKeyword()), diag.DuplicateDeferred)
			} else {
				if hasPrefix {
					this.ReportRecoverableError(nonNull(recoveryListener.DeferredKeyword()), diag.DeferredAfterPrefix)
				}
				firstDeferredKeyword = recoveryListener.DeferredKeyword()
			}
		}
		if recoveryListener.AsKeyword() != nil {
			if hasPrefix {
				this.ReportRecoverableError(nonNull(recoveryListener.AsKeyword()), diag.DuplicatePrefix)
			} else {
				if hasCombinator {
					this.ReportRecoverableError(nonNull(recoveryListener.AsKeyword()), diag.PrefixAfterCombinator)
				}
				hasPrefix = true
			}
		}
		token = this.ParseCombinatorStar(token)
		hasCombinator = hasCombinator || recoveryListener.HasCombinator()
		if nonNull(token.Next).IsA(scanner.TokenTypeSemicolon) {
			semicolon = nonNull(token.Next)
		} else if start == nonNull(token.Next) {
			semicolon = this.EnsureSemicolon(token)
		}
		this.Listener.HandleRecoverImport(semicolon)
	}
	if firstDeferredKeyword != nil && !hasPrefix {
		this.ReportRecoverableError(firstDeferredKeyword, diag.MissingPrefixInDeferredImport)
	}
	return semicolon
}

func (this *Parser) SkipFormalParameters(token *scanner.Token, kind MemberKind) *scanner.Token {
	return this.SkipFormalParametersRest(nonNull(token.Next), kind)
}

func (this *Parser) SkipFormalParametersRest(token *scanner.Token, kind MemberKind) *scanner.Token {
	this.Listener.BeginOptionalFormalParameters(token)
	var closeBrace *scanner.Token = nonNull(token.EndGroup())
	this.Listener.EndFormalParameters(0, token, closeBrace, kind)
	return closeBrace
}

func (this *Parser) SkipBlock(token *scanner.Token) *scanner.Token {
	return nonNull(this.EnsureBlock(token, nil).EndGroup())
}

func (this *Parser) RecoveryEnumWith(token *scanner.Token, message *diag.Message) *scanner.Token {
	if nonNull(token.Next).IsA(scanner.KeywordWith) {
		this.ReportRecoverableError(nonNull(token.Next), message)
		var originalListener Listener = this.Listener
		this.Listener = NewNullListener()
		token = this.ParseEnumWithClauseOpt(token)
		this.Listener = originalListener
		return token
	}
	return nil
}

func (this *Parser) RecoveryEnumImplements(token *scanner.Token, message *diag.Message) *scanner.Token {
	if nonNull(token.Next).IsA(scanner.KeywordImplements) {
		this.ReportRecoverableError(nonNull(token.Next), message)
		var originalListener Listener = this.Listener
		this.Listener = NewNullListener()
		token = this.ParseClassOrMixinOrEnumImplementsOpt(token)
		this.Listener = originalListener
		return token
	}
	return nil
}

func (this *Parser) RecoverySmallLookAheadSkipTokens(token *scanner.Token, lookFor []*scanner.TokenType) *scanner.Token {
	var skipToken *scanner.Token = nonNull(token.Next)
	var foundWanted bool = false
	if looksLikeStartOfNextTopLevelDeclaration(skipToken) {
		return nil
	}
	var skipped int = 0
	for skipped < 3 {
		skipped++
		if isAnyOf(nonNull(skipToken.Next), lookFor) {
			foundWanted = true
			break
		}
		skipToken = nonNull(skipToken.Next)
		if looksLikeStartOfNextTopLevelDeclaration(skipToken) {
			return nil
		}
	}
	if foundWanted {
		if skipped == 1 {
			this.ReportRecoverableError(skipToken, diag.UnexpectedToken.WithArguments(skipToken))
		} else {
			this.ReportRecoverableErrorWithEnd(nonNull(token.Next), skipToken, diag.UnexpectedTokens)
		}
		return skipToken
	}
	return nil
}

func (this *Parser) ParseClassHeaderRecovery(token *scanner.Token, begin *scanner.Token, classKeyword *scanner.Token) *scanner.Token {
	return this.ParseDeclarationHeaderRecoveryInternal(token, begin, classKeyword, DeclarationHeaderKindClass)
}

func (this *Parser) ParseExtensionTypeHeaderRecovery(token *scanner.Token, extensionKeyword *scanner.Token) *scanner.Token {
	return this.ParseDeclarationHeaderRecoveryInternal(token, extensionKeyword, extensionKeyword, DeclarationHeaderKindExtensionType)
}

func (this *Parser) ParseDeclarationHeaderRecoveryInternal(token *scanner.Token, begin *scanner.Token, declarationKeyword *scanner.Token, kind DeclarationHeaderKind) *scanner.Token {
	var primaryListener Listener = this.Listener
	var recoveryListener *DeclarationHeaderRecoveryListener = NewDeclarationHeaderRecoveryListener()
	this.Listener = recoveryListener
	switch kind {
	case DeclarationHeaderKindClass:
		token = this.ParseClassHeaderOpt(token, begin, declarationKeyword)
	case DeclarationHeaderKindExtensionType:
		token = this.ParseClassOrMixinOrEnumImplementsOpt(token)
	}
	var hasExtends bool = recoveryListener.ExtendsKeyword() != nil
	var hasImplements bool = recoveryListener.ImplementsKeyword() != nil
	var hasWith bool = recoveryListener.WithKeyword() != nil
	recoveryListener.SetListener(primaryListener)
	var start *scanner.Token
	for _first := true; _first || !nonNull(token.Next).IsA(scanner.TokenTypeOpenCurlyBracket) && start != token; _first = false {
		start = token
		token = this.SkipUnexpectedTokenOpt(token, []string{"extends", "with", "implements", "{"})
		recoveryListener.Clear()
		if nonNull(token.Next).IsKeywordOrIdentifier() && dartContains([]string{"extend", "on"}, nonNull(token.Next).Lexeme()) {
			this.ReportRecoverableError(nonNull(token.Next), diag.ExpectedInstead.WithArguments("extends"))
			token = this.ParseClassExtendsSeenExtendsClause(nonNull(token.Next), token, kind)
		} else {
			token = this.ParseClassExtendsOpt(token, kind)
		}
		if recoveryListener.ExtendsKeyword() != nil {
			switch kind {
			case DeclarationHeaderKindClass:
				if hasExtends {
					this.ReportRecoverableError(nonNull(recoveryListener.ExtendsKeyword()), diag.MultipleExtends)
				} else {
					if hasWith {
						this.ReportRecoverableError(nonNull(recoveryListener.ExtendsKeyword()), diag.WithBeforeExtends)
					} else if hasImplements {
						this.ReportRecoverableError(nonNull(recoveryListener.ExtendsKeyword()), diag.ImplementsBeforeExtends)
					}
					hasExtends = true
				}
			case DeclarationHeaderKindExtensionType:
				this.ReportRecoverableError(nonNull(recoveryListener.ExtendsKeyword()), diag.ExtensionTypeExtends)
			}
		}
		token = this.ParseClassWithClauseOpt(token)
		if recoveryListener.WithKeyword() != nil {
			switch kind {
			case DeclarationHeaderKindClass:
				if hasWith {
					this.ReportRecoverableError(nonNull(recoveryListener.WithKeyword()), diag.MultipleWith)
				} else {
					if hasImplements {
						this.ReportRecoverableError(nonNull(recoveryListener.WithKeyword()), diag.ImplementsBeforeWith)
					}
					hasWith = true
				}
			case DeclarationHeaderKindExtensionType:
				this.ReportRecoverableError(nonNull(recoveryListener.WithKeyword()), diag.ExtensionTypeWith)
			}
		}
		token = this.ParseClassOrMixinOrEnumImplementsOpt(token)
		if recoveryListener.ImplementsKeyword() != nil {
			if hasImplements {
				this.ReportRecoverableError(nonNull(recoveryListener.ImplementsKeyword()), diag.MultipleImplements)
			} else {
				hasImplements = true
			}
		}
		this.Listener.HandleRecoverDeclarationHeader(kind)
	}
	this.Listener = primaryListener
	return token
}

func (this *Parser) ParseMixinHeaderRecovery(token *scanner.Token, mixinKeyword *scanner.Token, headerStart *scanner.Token, isAugmentation bool) *scanner.Token {
	var primaryListener Listener = this.Listener
	var recoveryListener *MixinHeaderRecoveryListener = NewMixinHeaderRecoveryListener()
	this.Listener = recoveryListener
	token = this.ParseMixinHeaderOpt(headerStart, nil, mixinKeyword, false)
	var hasOn bool = recoveryListener.OnKeyword() != nil
	var hasImplements bool = recoveryListener.ImplementsKeyword() != nil
	recoveryListener.SetListener(primaryListener)
	var start *scanner.Token
	for _first := true; _first || !nonNull(token.Next).IsA(scanner.TokenTypeOpenCurlyBracket) && start != token; _first = false {
		start = token
		token = this.SkipUnexpectedTokenOpt(token, []string{"on", "implements", "{"})
		recoveryListener.Clear()
		if nonNull(token.Next).IsKeywordOrIdentifier() && dartContains([]string{"extend", "extends"}, nonNull(token.Next).Lexeme()) {
			this.ReportRecoverableError(nonNull(token.Next), diag.ExpectedInstead.WithArguments("on"))
			token = this.ParseMixinOn(token)
		} else {
			token = this.ParseMixinOnOpt(token, isAugmentation)
		}
		if recoveryListener.OnKeyword() != nil {
			if hasOn {
				this.ReportRecoverableError(nonNull(recoveryListener.OnKeyword()), diag.MultipleOnClauses)
			} else {
				if hasImplements {
					this.ReportRecoverableError(nonNull(recoveryListener.OnKeyword()), diag.ImplementsBeforeOn)
				}
				hasOn = true
			}
		}
		token = this.ParseClassOrMixinOrEnumImplementsOpt(token)
		if recoveryListener.ImplementsKeyword() != nil {
			if hasImplements {
				this.ReportRecoverableError(nonNull(recoveryListener.ImplementsKeyword()), diag.MultipleImplements)
			} else {
				hasImplements = true
			}
		}
		if nonNull(token.Next).IsA(scanner.KeywordWith) {
			var withKeyword *scanner.Token = nonNull(token.Next)
			this.ReportRecoverableError(nonNull(token.Next), diag.MixinWithClause)
			token = this.ParseTypeList(withKeyword)
			this.Listener.HandleMixinWithClause(withKeyword)
		}
		this.Listener.HandleRecoverMixinHeader()
	}
	this.Listener = primaryListener
	return token
}

func (this *Parser) InsertSyntheticIdentifier(token *scanner.Token, context IdentifierContext, message *diag.Message, messageOnToken *scanner.Token) *scanner.Token {
	var next *scanner.Token = nonNull(token.Next)
	this.ReportRecoverableError(func() *scanner.Token {
		if _v := messageOnToken; _v != nil {
			return _v
		}
		return next
	}(), func() *diag.Message {
		if _v := message; _v != nil {
			return _v
		}
		return context.RecoveryTemplate().WithArguments(next)
	}())
	return this.Rewriter().InsertSyntheticIdentifier(token, "")
}

func (this *Parser) EnsureIdentifier(token *scanner.Token, context IdentifierContext) *scanner.Token {
	this.tryRewriteNewToIdentifier(token, context)
	var identifier *scanner.Token = nonNull(token.Next)
	if identifier.Kind() != scanner.IDENTIFIER_TOKEN {
		identifier = context.EnsureIdentifier(token, this)
	}
	this.Listener.HandleIdentifier(identifier, context)
	return identifier
}

func (this *Parser) EnsureIdentifierPotentiallyRecovered(token *scanner.Token, context IdentifierContext, isRecovered bool) *scanner.Token {
	var identifier *scanner.Token = nonNull(token.Next)
	if identifier.Kind() != scanner.IDENTIFIER_TOKEN {
		identifier = context.EnsureIdentifierPotentiallyRecovered(token, this, isRecovered)
	}
	this.Listener.HandleIdentifier(identifier, context)
	return identifier
}

func (this *Parser) EnsureBlock(token *scanner.Token, missingBlockKind *BlockKind) *scanner.Token {
	var next *scanner.Token = nonNull(token.Next)
	if next.IsA(scanner.TokenTypeOpenCurlyBracket) {
		return next
	}
	var template *diag.Template[func(lexeme *scanner.Token) *diag.Message] = func() *diag.Template[func(lexeme *scanner.Token) *diag.Message] {
		if _t := missingBlockKind; _t != nil {
			return _t.Template
		}
		return nil
	}()
	if template == nil {
		var message *diag.Message = func() *diag.Message {
			if _t := missingBlockKind; _t != nil {
				return _t.Message
			}
			return nil
		}()
		if message == nil {
			this.ReportRecoverableError(next, diag.ExpectedButGot.WithArguments("{"))
		} else {
			this.ReportRecoverableError(token, message)
		}
	} else {
		this.ReportRecoverableError(next, template.WithArguments(next))
	}
	return this.InsertBlock(token)
}

func (this *Parser) InsertBlock(token *scanner.Token) *scanner.Token {
	var next *scanner.Token = nonNull(token.Next)
	var beginGroup *scanner.Token = this.Rewriter().InsertToken(token, scanner.NewSyntheticBeginToken(scanner.TokenTypeOpenCurlyBracket, next.Offset, nil))
	var endGroup *scanner.Token = this.Rewriter().InsertToken(beginGroup, scanner.NewSyntheticToken(scanner.TokenTypeCloseCurlyBracket, next.Offset))
	beginGroup.SetEndGroup(endGroup)
	return beginGroup
}

func (this *Parser) EnsureCloseParen(token *scanner.Token, openParen *scanner.Token) *scanner.Token {
	var next *scanner.Token = nonNull(token.Next)
	if next.IsA(scanner.TokenTypeCloseParen) {
		return next
	}
	if nonNull(openParen.EndGroup()).IsSynthetic() {
		return this.Rewriter().MoveSynthetic(token, nonNull(openParen.EndGroup()))
	}
	this.ReportRecoverableError(next, diag.ExpectedButGot.WithArguments(")"))
	return nonNull(openParen.EndGroup())
}

func (this *Parser) EnsureColon(token *scanner.Token) *scanner.Token {
	var next *scanner.Token = nonNull(token.Next)
	if next.IsA(scanner.TokenTypeColon) {
		return next
	}
	var message *diag.Message = diag.ExpectedButGot.WithArguments(":")
	var newToken *scanner.Token = scanner.NewSyntheticToken(scanner.TokenTypeColon, next.CharOffset())
	return this.RewriteAndRecover(token, message, newToken)
}

func (this *Parser) EnsureFunctionArrow(token *scanner.Token) *scanner.Token {
	var next *scanner.Token = nonNull(token.Next)
	if next.IsA(scanner.TokenTypeFunction) {
		return next
	}
	var message *diag.Message = diag.ExpectedButGot.WithArguments("=>")
	var newToken *scanner.Token = scanner.NewSyntheticToken(scanner.TokenTypeFunction, next.CharOffset())
	return this.RewriteAndRecover(token, message, newToken)
}

func (this *Parser) EnsureLiteralString(token *scanner.Token) *scanner.Token {
	var next *scanner.Token = nonNull(token.Next)
	if next.Kind() != scanner.STRING_TOKEN {
		var message *diag.Message = diag.ExpectedString.WithArguments(next)
		var newToken *scanner.Token = scanner.NewSyntheticStringToken(scanner.TokenTypeString, "\"\"", next.CharOffset(), 0)
		this.RewriteAndRecover(token, message, newToken)
	}
	return this.ParseLiteralString(token)
}

func (this *Parser) EnsureSemicolon(token *scanner.Token) *scanner.Token {
	var next *scanner.Token = nonNull(token.Next)
	if next.IsA(scanner.TokenTypeSemicolon) {
		return next
	}
	this.ReportRecoverableError(findPreviousNonZeroLengthToken(token), diag.ExpectedAfterButGot.WithArguments(";"))
	return this.Rewriter().InsertSyntheticToken(token, scanner.TokenTypeSemicolon)
}

func (this *Parser) RewriteAndRecover(token *scanner.Token, message *diag.Message, newToken *scanner.Token) *scanner.Token {
	this.ReportRecoverableError(nonNull(token.Next), message)
	return this.Rewriter().InsertToken(token, newToken)
}

func (this *Parser) SkipUnexpectedTokenOpt(token *scanner.Token, expectedNext []string) *scanner.Token {
	var next *scanner.Token = nonNull(token.Next)
	if next.Keyword() == nil {
		var nextValue *string = nonNull(next.Next).StringValue()
		for _, expectedValue := range expectedNext {
			if strEq(nextValue, strp(expectedValue)) {
				this.ReportRecoverableErrorWithToken(next, diag.UnexpectedToken)
				return next
			}
		}
	}
	return token
}

func (this *Parser) SkipClassOrMixinOrExtensionBody(token *scanner.Token) *scanner.Token {
	return this.EnsureBlock(token, nil)
}

func (this *Parser) SkipFunctionBody(token *scanner.Token, isExpression bool, allowAbstract bool) *scanner.Token {
	token = this.SkipAsyncModifier(token)
	var next *scanner.Token = nonNull(token.Next)
	if next.IsA(scanner.KeywordNative) {
		var nativeToken *scanner.Token = next
		token = this.ParseNativeClause(token)
		next = nonNull(token.Next)
		if next.IsA(scanner.TokenTypeSemicolon) {
			this.Listener.HandleNativeFunctionBodySkipped(nativeToken, next)
			return nonNull(token.Next)
		}
		this.Listener.HandleNativeFunctionBodyIgnored(nativeToken, next)
	}
	var value *string = next.StringValue()
	if strEq(value, strp(";")) {
		token = next
		if !allowAbstract {
			this.ReportRecoverableError(token, diag.ExpectedBody)
		}
		this.Listener.HandleNoFunctionBody(token)
	} else if strEq(value, strp("=>")) {
		var beginToken *scanner.Token = next
		token = this.ParseExpression(next)
		if nonNull(token.Next).IsA(scanner.TokenTypeSemicolon) {
			token = nonNull(token.Next)
		}
		this.Listener.HandleFunctionBodySkipped(beginToken, token, true)
	} else if strEq(value, strp("=")) {
		var beginToken *scanner.Token = func() *scanner.Token { var _v *scanner.Token = next; token = _v; return _v }()
		this.ReportRecoverableError(token, diag.ExpectedBody)
		token = this.ParseExpression(token)
		if nonNull(token.Next).IsA(scanner.TokenTypeSemicolon) {
			token = nonNull(token.Next)
		}
		this.Listener.HandleFunctionBodySkipped(beginToken, token, true)
	} else {
		var beginToken *scanner.Token = nonNull(token.Next)
		token = this.SkipBlock(token)
		this.Listener.HandleFunctionBodySkipped(beginToken, token, false)
	}
	return token
}

func (this *Parser) SkipAsyncModifier(token *scanner.Token) *scanner.Token {
	var value *string = nonNull(token.Next).StringValue()
	if strEq(value, strp("async")) {
		token = nonNull(token.Next)
		value = nonNull(token.Next).StringValue()
		if strEq(value, strp("*")) {
			token = nonNull(token.Next)
		}
	} else if strEq(value, strp("sync")) {
		token = nonNull(token.Next)
		value = nonNull(token.Next).StringValue()
		if strEq(value, strp("*")) {
			token = nonNull(token.Next)
		}
	}
	return token
}

func (this *Parser) attemptPrecedenceLevelRecovery(token *scanner.Token, precedence int, currentLevel int, allowCascades bool, typeArg TypeParamOrArgInfo) bool {
	this.recoverAtPrecedenceLevel = false
	if !func() bool { _, ok := parserTokenRecoveryReplacements[nonNull(token.Next).Lexeme()]; return ok }() {
		return false
	}
	var replacements []*scanner.TokenType = parserTokenRecoveryReplacements[nonNull(token.Next).Lexeme()]
	for i := 0; i < len(replacements); i++ {
		var replacement *scanner.TokenType = replacements[i]
		if currentLevel >= 0 {
			var newLevel int = replacement.Precedence
			if newLevel > currentLevel {
				continue
			}
		}
		this.currentlyRecovering = true
		var originalListener Listener = this.Listener
		var originalRewriter TokenStreamRewriter = this.CachedRewriter
		var nullListener *NullListener = func() *NullListener { var _v *NullListener = NewNullListener(); this.Listener = _v; return _v }()
		var undoableTokenStreamRewriter *UndoableTokenStreamRewriter = NewUndoableTokenStreamRewriter()
		this.CachedRewriter = undoableTokenStreamRewriter
		this.Rewriter().ReplaceNextTokenWithSyntheticToken(token, replacement)
		var acceptRecovery bool = false
		var afterExpression *scanner.Token = this.parsePrecedenceExpressionLoop(precedence, allowCascades, typeArg, token, ConstantPatternContextNone, false)
		var afterExpressionNext *scanner.Token = nonNull(afterExpression.Next)
		if !nullListener.HasErrors() && token != afterExpression && (afterExpressionNext.IsA(scanner.TokenTypeSemicolon) || afterExpressionNext.IsA(scanner.TokenTypeComma) || afterExpressionNext.IsA(scanner.TokenTypeCloseParen) || afterExpressionNext.IsA(scanner.TokenTypeOpenCurlyBracket) || afterExpressionNext.IsA(scanner.TokenTypeCloseCurlyBracket) || afterExpressionNext.IsA(scanner.TokenTypeBar) || afterExpressionNext.IsA(scanner.TokenTypeBarBar) || afterExpressionNext.IsA(scanner.TokenTypeAmpersand) || afterExpressionNext.IsA(scanner.TokenTypeAmpersandAmpersand) || afterExpressionNext.IsA(scanner.TokenTypeEof) || (afterExpressionNext.IsA(scanner.TokenTypeIdentifier) && func() bool { _, ok := parserTokenRecoveryReplacements[afterExpressionNext.Lexeme()]; return ok }())) {
			acceptRecovery = true
		}
		this.currentlyRecovering = false
		this.recoverAtPrecedenceLevel = false
		undoableTokenStreamRewriter.Undo()
		this.Listener = originalListener
		this.CachedRewriter = originalRewriter
		if acceptRecovery {
			this.ReportRecoverableError(nonNull(token.Next), diag.BinaryOperatorWrittenOut.WithArguments(nonNull(token.Next).Lexeme(), replacement.Lexeme))
			this.Rewriter().ReplaceNextTokenWithSyntheticToken(token, replacement)
			return true
		}
	}
	return false
}

func (this *Parser) EnsureParenthesizedCondition(token *scanner.Token, allowCase bool) *scanner.Token {
	var openParen *scanner.Token = nonNull(token.Next)
	if !openParen.IsA(scanner.TokenTypeOpenParen) {
		this.ReportRecoverableError(openParen, diag.ExpectedToken.WithArguments("("))
		openParen = this.Rewriter().InsertParens(token, false)
	}
	token = this.ParseExpressionInParenthesisRest(openParen, allowCase)
	return token
}

func (this *Parser) EnsureArguments(token *scanner.Token) *scanner.Token {
	var next *scanner.Token = nonNull(token.Next)
	if !next.IsA(scanner.TokenTypeOpenParen) {
		this.ReportRecoverableError(token, diag.ExpectedAfterButGot.WithArguments("("))
		next = this.Rewriter().InsertParens(token, false)
	}
	return this.ParseArgumentsRest(next)
}

func (this *Parser) SkipArgumentsOpt(token *scanner.Token) *scanner.Token {
	var next *scanner.Token = nonNull(token.Next)
	this.Listener.HandleNoArguments(next)
	if next.IsA(scanner.TokenTypeOpenParen) {
		return nonNull(next.EndGroup())
	} else {
		return token
	}
}

func (this *Parser) SkipChainedAsIsOperators(token *scanner.Token) *scanner.Token {
	for {
		var next *scanner.Token = nonNull(token.Next)
		var value *string = next.StringValue()
		if !(strEq(value, strp("is"))) && !(strEq(value, strp("as"))) {
			return token
		}
		this.ReportRecoverableErrorWithToken(next, diag.UnexpectedToken)
		if nonNull(next.Next).IsA(scanner.TokenTypeBang) {
			next = nonNull(next.Next)
		}
		var typeInfo TypeInfo = this.ComputeTypeAfterIsOrAs(next)
		token = typeInfo.SkipType(next)
		next = nonNull(token.Next)
		value = next.StringValue()
	}
}

func (this *Parser) LooksLikeLocalFunction(token *scanner.Token) bool {
	if token.IsIdentifier() {
		if nonNull(token.Next).IsA(scanner.TokenTypeLt) {
			var typeParam TypeParamOrArgInfo = computeTypeParamOrArg(token, false, false)
			if typeParam == noTypeParamOrArg {
				return false
			}
			token = typeParam.Skip(token)
		}
		token = nonNull(token.Next)
		if token.IsA(scanner.TokenTypeOpenParen) {
			token = nonNull(nonNull(token.EndGroup()).Next)
			return token.IsA(scanner.TokenTypeOpenCurlyBracket) || token.IsA(scanner.TokenTypeFunction) || token.IsA(scanner.KeywordAsync) || token.IsA(scanner.KeywordSync)
		} else if token.IsA(scanner.TokenTypeFunction) {
			return true
		}
	}
	return false
}

func (this *Parser) LooksLikeFunctionBody(token *scanner.Token) bool {
	return token.IsA(scanner.TokenTypeOpenCurlyBracket) || token.IsA(scanner.TokenTypeFunction) || token.IsA(scanner.KeywordAsync) || token.IsA(scanner.KeywordSync)
}

func (this *Parser) LooksLikeExpressionAfterAwaitOrYield(token *scanner.Token, context AwaitOrYieldContext) bool {
	token = nonNull(token.Next)
	if token.IsIdentifier() {
		token = nonNull(token.Next)
		if token.IsA(scanner.TokenTypeOpenParen) {
			token = nonNull(nonNull(token.EndGroup()).Next)
			if token.IsA(scanner.TokenTypeSemicolon) || token.IsA(scanner.TokenTypePeriod) || token.IsA(scanner.TokenTypeComma) || token.IsA(scanner.TokenTypePeriodPeriod) || token.IsA(scanner.TokenTypeQuestion) || token.IsA(scanner.TokenTypeQuestionPeriod) || token.IsA(scanner.TokenTypeCloseParen) {
				return true
			} else if token.Type.IsBinaryOperator {
				return true
			}
		} else if token.IsA(scanner.TokenTypePeriod) || token.IsA(scanner.TokenTypeCloseParen) || token.IsA(scanner.TokenTypeCloseSquareBracket) {
			return true
		} else if token.IsA(scanner.TokenTypeComma) && context == AwaitOrYieldContextUnaryExpression {
			return true
		} else if token.Type.IsBinaryOperator {
			return true
		} else if token.IsA(scanner.TokenTypeSemicolon) && context == AwaitOrYieldContextUnaryExpression {
			return true
		}
	} else if token.Keyword() == scanner.KeywordNull {
		return true
	}
	return false
}

func (this *Parser) LooksLikeAwaitExpression(token *scanner.Token, context AwaitOrYieldContext) bool {
	token = nonNull(token.Next)
	return this.LooksLikeExpressionAfterAwaitOrYield(token, context)
}

func (this *Parser) LooksLikeYieldStatement(token *scanner.Token, context AwaitOrYieldContext) bool {
	token = nonNull(token.Next)
	return this.LooksLikeExpressionAfterAwaitOrYield(token, context)
}

func (this *Parser) RecoverFromInvalidMember(token *scanner.Token, beforeStart *scanner.Token, abstractToken *scanner.Token, augmentToken *scanner.Token, externalToken *scanner.Token, staticToken *scanner.Token, covariantToken *scanner.Token, lateToken *scanner.Token, varFinalOrConst *scanner.Token, beforeType *scanner.Token, typeInfo TypeInfo, getOrSet *scanner.Token, newToken *scanner.Token, kind DeclarationKind, enclosingDeclarationName *string) *scanner.Token {
	var next *scanner.Token = nonNull(token.Next)
	var value *string = next.StringValue()
	if strEq(value, strp("class")) {
		return this.ReportAndSkipClassInClass(next)
	} else if strEq(value, strp("enum")) {
		return this.ReportAndSkipEnumInClass(next)
	} else if strEq(value, strp("typedef")) {
		return this.ReportAndSkipTypedefInClass(next)
	} else if next.IsOperator() && next.EndGroup() == nil {
		return this.ParseInvalidOperatorDeclaration(beforeStart, abstractToken, augmentToken, externalToken, staticToken, covariantToken, lateToken, varFinalOrConst, beforeType, kind, enclosingDeclarationName)
	}
	if getOrSet != nil || (strEq(value, strp("("))) || (strEq(value, strp("=>"))) || (strEq(value, strp("{"))) {
		token = this.ParseMethod(beforeStart, abstractToken, augmentToken, externalToken, staticToken, covariantToken, lateToken, varFinalOrConst, beforeType, typeInfo, getOrSet, newToken, nonNull(token.Next), kind, enclosingDeclarationName, false)
	} else if token == beforeStart {
		this.ReportRecoverableErrorWithToken(next, diag.ExpectedClassMember)
		this.Listener.HandleInvalidMember(next)
		if !(strEq(value, strp("}"))) {
			token = next
		}
	} else {
		token = this.ParseFields(beforeStart, abstractToken, augmentToken, externalToken, staticToken, covariantToken, lateToken, varFinalOrConst, beforeType, typeInfo, nonNull(token.Next), kind, enclosingDeclarationName, false)
	}
	this.Listener.EndMember()
	return token
}

func (this *Parser) RecoverFromStackOverflow(token *scanner.Token) *scanner.Token {
	var next *scanner.Token = nonNull(token.Next)
	this.ReportRecoverableError(next, diag.StackOverflow)
	next = this.Rewriter().InsertSyntheticToken(token, scanner.TokenTypeSemicolon)
	this.Listener.HandleEmptyStatement(next)
	for this.NotEofOrType(scanner.TokenTypeCloseCurlyBracket, next) {
		token = next
		next = nonNull(token.Next)
	}
	return token
}

func (this *Parser) ReportRecoverableError(token *scanner.Token, message *diag.Message) {
	token = findNonZeroLengthToken(token)
	this.Listener.HandleRecoverableError(message, token, token)
}

func (this *Parser) ReportRecoverableErrorWithEnd(startToken *scanner.Token, endToken *scanner.Token, message *diag.Message) {
	this.Listener.HandleRecoverableError(message, startToken, endToken)
}

func (this *Parser) ReportExperimentNotEnabled(experimentalFlag ExperimentalFlag, startToken *scanner.Token, endToken *scanner.Token) {
	this.Listener.HandleExperimentNotEnabled(experimentalFlag, startToken, endToken)
}

func (this *Parser) ReportRecoverableErrorWithToken(token *scanner.Token, template *diag.Template[func(lexeme *scanner.Token) *diag.Message]) {
	token = findNonZeroLengthToken(token)
	this.Listener.HandleRecoverableError(template.WithArguments(token), token, token)
}

func (this *Parser) ReportAllErrorTokens(token *scanner.Token) *scanner.Token {
	for token.IsErrorToken() {
		this.Listener.HandleErrorToken(token)
		token = nonNull(token.Next)
	}
	return token
}

func (this *Parser) SkipErrorTokens(token *scanner.Token) *scanner.Token {
	for token.IsErrorToken() {
		token = nonNull(token.Next)
	}
	return token
}

func (this *Parser) ReportAndSkipClassInClass(token *scanner.Token) *scanner.Token {
	this.ReportRecoverableError(token, diag.ClassInClass)
	this.Listener.HandleInvalidMember(token)
	var next *scanner.Token = nonNull(token.Next)
	if next.IsIdentifier() {
		token = next
		next = nonNull(token.Next)
		if next.IsA(scanner.TokenTypeOpenCurlyBracket) && next.EndGroup() != nil {
			token = nonNull(next.EndGroup())
		}
	}
	this.Listener.EndMember()
	return token
}

func (this *Parser) ReportAndSkipEnumInClass(token *scanner.Token) *scanner.Token {
	this.ReportRecoverableError(token, diag.EnumInClass)
	this.Listener.HandleInvalidMember(token)
	var next *scanner.Token = nonNull(token.Next)
	if next.IsIdentifier() {
		token = next
		next = nonNull(token.Next)
		if next.IsA(scanner.TokenTypeOpenCurlyBracket) && next.EndGroup() != nil {
			token = nonNull(next.EndGroup())
		}
	}
	this.Listener.EndMember()
	return token
}

func (this *Parser) ReportAndSkipTypedefInClass(token *scanner.Token) *scanner.Token {
	this.ReportRecoverableError(token, diag.TypedefInClass)
	this.Listener.HandleInvalidMember(token)
	this.Listener.EndMember()
	return token
}

func (this *Parser) SyntheticPreviousToken(token *scanner.Token) *scanner.Token {
	if token.Previous != nil {
		return nonNull(token.Previous)
	}
	var before *scanner.Token = scanner.NewEOFToken(-1, nil)
	before.Next = token
	return before
}

func (this *Parser) FindDartDoc(token *scanner.Token) *scanner.Token {
	var comments *scanner.Token = token.PrecedingComments()
	var dartdoc *scanner.Token = nil
	var isMultiline bool = false
	for comments != nil {
		var lexeme string = comments.Lexeme()
		if strings.HasPrefix(lexeme, "///") {
			if !isMultiline {
				dartdoc = comments
				isMultiline = true
			}
		} else if strings.HasPrefix(lexeme, "/**") {
			dartdoc = comments
			isMultiline = false
		}
		comments = comments.Next
	}
	return dartdoc
}

func (this *Parser) FindNextCommaOrSemicolon(token *scanner.Token, limit *scanner.Token) *scanner.Token {
	for {
		if token.IsEOF() || (token == limit) {
			return nil
		}
		if token.IsA(scanner.TokenTypeComma) || token.IsA(scanner.TokenTypeSemicolon) {
			return token
		}
		token = func() *scanner.Token {
			if _v := token.EndGroup(); _v != nil {
				return _v
			}
			return nonNull(token.Next)
		}()
	}
}

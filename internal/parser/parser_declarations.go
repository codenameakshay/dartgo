// Port of parser_impl.dart (declarations).

package parser

import (
	"github.com/codenameakshay/dartgo/internal/parser/diag"
	"github.com/codenameakshay/dartgo/internal/scanner"
	"strconv"
)

func (this *Parser) InhibitPrinting(callback func() any) any {
	return callback()
}

func (this *Parser) InGenerator() bool {
	return this.AsyncState == AsyncModifierAsyncStar || this.AsyncState == AsyncModifierSyncStar
}

func (this *Parser) InAsync() bool {
	return this.AsyncState == AsyncModifierAsync || this.AsyncState == AsyncModifierAsyncStar
}

func (this *Parser) InPlainSync() bool {
	return this.AsyncState == AsyncModifierSync
}

func (this *Parser) IsBreakAllowed() bool {
	return this.LoopState != LoopStateOutsideLoop
}

func (this *Parser) IsContinueAllowed() bool {
	return this.LoopState == LoopStateInsideLoop
}

func (this *Parser) ParseUnit(token *scanner.Token) *scanner.Token {
	var errorToken *scanner.Token = token
	token = this.SkipErrorTokens(errorToken)
	this.Listener.BeginCompilationUnit(token)
	var count int = 0
	var directiveState *DirectiveContext = NewDirectiveContext(this.isEnhancedPartsFeatureEnabled)
	token = this.SyntheticPreviousToken(token)
	if nonNull(token.Next).Type == scanner.TokenTypeScriptTag {
		directiveState.CheckScriptTag(this, nonNull(token.Next))
		token = this.ParseScript(token)
	}
	for !nonNull(token.Next).IsEOF() {
		var start *scanner.Token = nonNull(token.Next)
		token = this.ParseTopLevelDeclarationImpl(token, directiveState)
		this.Listener.EndTopLevelDeclaration(token)
		count++
		if start == nonNull(token.Next) {
			token = nonNull(token.Next)
			this.Listener.BeginMetadataStar(token)
			this.Listener.EndMetadataStar(0)
			this.ReportRecoverableErrorWithToken(token, diag.ExpectedDeclaration)
			this.Listener.HandleInvalidTopLevelDeclaration(token)
			this.Listener.EndTopLevelDeclaration(token)
			count++
		}
	}
	token = nonNull(token.Next)
	this.ReportAllErrorTokens(errorToken)
	this.Listener.EndCompilationUnit(count, token)
	this.CachedRewriter = nil
	return token
}

func (this *Parser) ParseDirectives(token *scanner.Token) *scanner.Token {
	token = this.SkipErrorTokens(token)
	this.Listener.BeginCompilationUnit(token)
	var count int = 0
	var directiveState *DirectiveContext = NewDirectiveContext(this.isEnhancedPartsFeatureEnabled)
	token = this.SyntheticPreviousToken(token)
	for !nonNull(token.Next).IsEOF() {
		var start *scanner.Token = nonNull(token.Next)
		var nextValue *string = nonNull(start.Next).StringValue()
		if (strEq(nextValue, strp("."))) || (strEq(nextValue, strp("<"))) || (strEq(nextValue, strp("("))) {
			break
		}
		var reportTopLevelDeclarationEnd bool = true
		if nonNull(token.Next).Type == scanner.TokenTypeScriptTag {
			directiveState.CheckScriptTag(this, nonNull(token.Next))
			token = this.ParseScript(token)
			reportTopLevelDeclarationEnd = false
		} else {
			token = this.ParseMetadataStar(token)
			var keyword *scanner.Token = nonNull(token.Next)
			var value *string = keyword.StringValue()
			if strEq(value, strp("import")) {
				directiveState.CheckImport(this, keyword)
				token = this.ParseImport(keyword)
			} else if strEq(value, strp("export")) {
				directiveState.CheckExport(this, keyword)
				token = this.ParseExport(keyword)
			} else if strEq(value, strp("library")) {
				directiveState.CheckLibrary(this, keyword)
				token = this.ParseLibraryName(keyword)
			} else if strEq(value, strp("part")) {
				token = this.ParsePartOrPartOf(keyword, directiveState)
			} else if strEq(value, strp(";")) {
				token = start
				this.Listener.HandleDirectivesOnly()
				reportTopLevelDeclarationEnd = false
			} else {
				this.Listener.HandleDirectivesOnly()
				reportTopLevelDeclarationEnd = false
				break
			}
		}
		if reportTopLevelDeclarationEnd {
			this.Listener.EndTopLevelDeclaration(token)
		}
	}
	token = nonNull(token.Next)
	this.Listener.EndCompilationUnit(count, token)
	this.CachedRewriter = nil
	return token
}

func (this *Parser) ParseTopLevelDeclaration(token *scanner.Token) *scanner.Token {
	token = this.ParseTopLevelDeclarationImpl(this.SyntheticPreviousToken(token), nil)
	this.Listener.EndTopLevelDeclaration(token)
	return nonNull(token.Next)
}

func (this *Parser) ParseTopLevelDeclarationImpl(token *scanner.Token, directiveState *DirectiveContext) *scanner.Token {
	token = this.ParseMetadataStar(token)
	var next *scanner.Token = nonNull(token.Next)
	if next.IsTopLevelKeyword() {
		return this.ParseTopLevelKeywordDeclaration(nonNull(token.Next), token, next, nil, nil, nil, directiveState)
	}
	var beginToken *scanner.Token = nonNull(token.Next)
	var modifierStart *scanner.Token = token
	if next.IsModifier() {
		if next.IsA(scanner.KeywordVar) || next.IsA(scanner.KeywordLate) || (next.IsA(scanner.KeywordFinal) && (!nonNull(next.Next).IsA(scanner.KeywordClass) && !nonNull(next.Next).IsA(scanner.KeywordMixin) && !nonNull(next.Next).IsA(scanner.KeywordEnum))) || (next.IsA(scanner.KeywordConst) && !nonNull(next.Next).IsA(scanner.KeywordClass)) {
			func() {
				if _t := directiveState; _t != nil {
					_t.CheckDeclaration()
				}
			}()
			return this.ParseTopLevelMemberImpl(token)
		}
		for nonNull(token.Next).IsModifier() {
			token = nonNull(token.Next)
		}
	}
	next = nonNull(token.Next)
	var sealedToken *scanner.Token
	var baseToken *scanner.Token
	var interfaceToken *scanner.Token
	if next.IsIdentifier() && next.IsA(scanner.KeywordSealed) {
		sealedToken = next
		if nonNull(next.Next).IsA(scanner.KeywordClass) || nonNull(next.Next).IsA(scanner.KeywordMixin) || nonNull(next.Next).IsA(scanner.KeywordEnum) {
			next = nonNull(next.Next)
		} else if nonNull(next.Next).IsA(scanner.KeywordAbstract) && nonNull(nonNull(next.Next).Next).IsA(scanner.KeywordClass) {
			modifierStart = next
			next = nonNull(nonNull(next.Next).Next)
		}
	} else if next.IsIdentifier() && next.IsA(scanner.KeywordBase) {
		baseToken = next
		if nonNull(next.Next).IsA(scanner.KeywordClass) || nonNull(next.Next).IsA(scanner.KeywordMixin) || nonNull(next.Next).IsA(scanner.KeywordEnum) {
			next = nonNull(next.Next)
		}
	} else if next.IsIdentifier() && next.IsA(scanner.KeywordInterface) {
		interfaceToken = next
		if nonNull(next.Next).IsA(scanner.KeywordClass) || nonNull(next.Next).IsA(scanner.KeywordMixin) || nonNull(next.Next).IsA(scanner.KeywordEnum) {
			next = nonNull(next.Next)
		}
	}
	if next.IsTopLevelKeyword() {
		return this.ParseTopLevelKeywordDeclaration(beginToken, modifierStart, next, sealedToken, baseToken, interfaceToken, directiveState)
	} else if next.IsKeywordOrIdentifier() {
		func() {
			if _t := directiveState; _t != nil {
				_t.CheckDeclaration()
			}
		}()
		return this.ParseTopLevelMemberImpl(modifierStart)
	} else if modifierStart.Next != next {
		func() {
			if _t := directiveState; _t != nil {
				_t.CheckDeclaration()
			}
		}()
		return this.ParseTopLevelMemberImpl(modifierStart)
	} else if next.IsA(scanner.TokenTypeOpenParen) {
		func() {
			if _t := directiveState; _t != nil {
				_t.CheckDeclaration()
			}
		}()
		return this.ParseTopLevelMemberImpl(modifierStart)
	}
	if next.IsOperator() && nonNull(next.Next).IsA(scanner.TokenTypeOpenParen) {
		this.ReportRecoverableError(next, diag.TopLevelOperator)
		this.Rewriter().InsertSyntheticIdentifier(next, "#synthetic_function_"+strconv.Itoa(next.CharOffset()))
		return this.ParseTopLevelMemberImpl(next)
	}
	this.Listener.BeginTopLevelMember(next)
	return this.ParseInvalidTopLevelDeclaration(token)
}

func (this *Parser) ParseTopLevelKeywordDeclaration(beginToken *scanner.Token, modifierStart *scanner.Token, keyword *scanner.Token, sealedToken *scanner.Token, baseToken *scanner.Token, interfaceToken *scanner.Token, directiveState *DirectiveContext) *scanner.Token {
	var value *string = keyword.StringValue()
	if strEq(value, strp("class")) {
		return this.handleModifiersForClassDeclaration(beginToken, modifierStart, keyword, sealedToken, baseToken, interfaceToken, nil, directiveState)
	} else if strEq(value, strp("enum")) {
		func() {
			if _t := directiveState; _t != nil {
				_t.CheckDeclaration()
			}
		}()
		var context *ModifierContext = NewModifierContext(this)
		context.ParseEnumModifiers(modifierStart, keyword)
		if baseToken != nil {
			this.ReportRecoverableError(baseToken, diag.BaseEnum)
		}
		if context.FinalToken != nil {
			this.ReportRecoverableError(nonNull(context.FinalToken), diag.FinalEnum)
		}
		if interfaceToken != nil {
			this.ReportRecoverableError(interfaceToken, diag.InterfaceEnum)
		}
		if sealedToken != nil {
			this.ReportRecoverableError(sealedToken, diag.SealedEnum)
		}
		return this.ParseEnum(beginToken, context.AugmentToken, keyword)
	} else {
		var nextValue *string = nonNull(keyword.Next).StringValue()
		var typedefWithRecord bool = false
		if (strEq(value, strp("typedef"))) && (strEq(nextValue, strp("("))) {
			var endParen *scanner.Token = nonNull(keyword.Next).EndGroup()
			if endParen != nil && this.isIdentifierOrQuestionIdentifier(nonNull(endParen.Next)) {
				var typeInfo TypeInfo = computeType(keyword, false, false, false)
				if func() bool { _, ok := any(typeInfo).(*ComplexTypeInfo); return ok }() && typeInfo.(*ComplexTypeInfo).IsRecordType() {
					typedefWithRecord = true
				}
			}
		}
		if ((strEq(nextValue, strp("("))) || (strEq(nextValue, strp(".")))) && !typedefWithRecord {
			func() {
				if _t := directiveState; _t != nil {
					_t.CheckDeclaration()
				}
			}()
			return this.ParseTopLevelMemberImpl(modifierStart)
		} else if strEq(nextValue, strp("<")) {
			if strEq(value, strp("extension")) {
				var endGroup *scanner.Token = nonNull(keyword.Next).EndGroup()
				if endGroup != nil && nonNull(endGroup.Next).IsA(scanner.KeywordOn) {
					func() {
						if _t := directiveState; _t != nil {
							_t.CheckDeclaration()
						}
					}()
					var context *ModifierContext = NewModifierContext(this)
					context.ParseExtensionModifiers(modifierStart, keyword)
					return this.ParseExtension(beginToken, context.AugmentToken, keyword)
				}
			} else if strEq(value, strp("typedef")) {
				if func() bool {
					if _v := func() *bool {
						if _t := func() *scanner.Token {
							if _t := nonNull(keyword.Next).EndGroup(); _t != nil {
								return _t.Next
							}
							return nil
						}(); _t != nil {
							return ptr(_t.IsA(scanner.TokenTypeEq))
						}
						return nil
					}(); _v != nil {
						return *_v
					}
					return false
				}() {
					var context *ModifierContext = NewModifierContext(this)
					context.ParseTypedefModifiers(modifierStart, keyword)
					func() {
						if _t := directiveState; _t != nil {
							_t.CheckDeclaration()
						}
					}()
					return this.ParseTypedef(context.AugmentToken, keyword)
				}
			}
			func() {
				if _t := directiveState; _t != nil {
					_t.CheckDeclaration()
				}
			}()
			return this.ParseTopLevelMemberImpl(modifierStart)
		} else {
			var context *ModifierContext = NewModifierContext(this)
			if strEq(value, strp("import")) {
				context.ParseTopLevelKeywordModifiers(modifierStart, keyword)
				func() {
					if _t := directiveState; _t != nil {
						_t.CheckImport(this, keyword)
					}
				}()
				return this.ParseImport(keyword)
			} else if strEq(value, strp("export")) {
				context.ParseTopLevelKeywordModifiers(modifierStart, keyword)
				func() {
					if _t := directiveState; _t != nil {
						_t.CheckExport(this, keyword)
					}
				}()
				return this.ParseExport(keyword)
			} else if strEq(value, strp("typedef")) {
				context.ParseTypedefModifiers(modifierStart, keyword)
				func() {
					if _t := directiveState; _t != nil {
						_t.CheckDeclaration()
					}
				}()
				return this.ParseTypedef(context.AugmentToken, keyword)
			} else if strEq(value, strp("mixin")) {
				if strEq(nextValue, strp("class")) {
					return this.handleModifiersForClassDeclaration(beginToken, modifierStart, nonNull(keyword.Next), sealedToken, baseToken, interfaceToken, keyword, directiveState)
				}
				context.ParseMixinModifiers(modifierStart, keyword)
				if context.FinalToken != nil {
					this.ReportRecoverableError(nonNull(context.FinalToken), diag.FinalMixin)
				}
				if interfaceToken != nil {
					this.ReportRecoverableError(interfaceToken, diag.InterfaceMixin)
				}
				if sealedToken != nil {
					this.ReportRecoverableError(sealedToken, diag.SealedMixin)
				}
				func() {
					if _t := directiveState; _t != nil {
						_t.CheckDeclaration()
					}
				}()
				return this.ParseMixin(beginToken, context.AugmentToken, baseToken, keyword)
			} else if strEq(value, strp("extension")) {
				context.ParseExtensionModifiers(modifierStart, keyword)
				func() {
					if _t := directiveState; _t != nil {
						_t.CheckDeclaration()
					}
				}()
				return this.ParseExtension(nonNull(modifierStart.Next), context.AugmentToken, keyword)
			} else if strEq(value, strp("part")) {
				context.ParseTopLevelKeywordModifiers(modifierStart, keyword)
				return this.ParsePartOrPartOf(keyword, directiveState)
			} else if strEq(value, strp("library")) {
				func() {
					if _t := directiveState; _t != nil {
						_t.CheckLibrary(this, keyword)
					}
				}()
				context.ParseLibraryDirectiveModifiers(modifierStart, keyword)
				if augmentKeyword := context.AugmentToken; augmentKeyword != nil {
					return this.ParseLibraryAugmentation(augmentKeyword, keyword)
				} else {
					return this.ParseLibraryName(keyword)
				}
			}
		}
	}
	panic("Internal error: Unhandled top level keyword '" + dartStr(value) + "'.")
}

func (this *Parser) ParseLibraryAugmentation(augmentKeyword *scanner.Token, libraryKeyword *scanner.Token) *scanner.Token {
	this.Listener.BeginUncategorizedTopLevelDeclaration(libraryKeyword)
	this.Listener.BeginLibraryAugmentation(augmentKeyword, libraryKeyword)
	var start *scanner.Token = libraryKeyword
	var token *scanner.Token = this.EnsureLiteralString(start)
	var semicolon *scanner.Token = this.EnsureSemicolon(token)
	this.Listener.EndLibraryAugmentation(augmentKeyword, libraryKeyword, semicolon)
	return semicolon
}

func (this *Parser) ParseLibraryName(libraryKeyword *scanner.Token) *scanner.Token {
	this.Listener.BeginUncategorizedTopLevelDeclaration(libraryKeyword)
	this.Listener.BeginLibraryName(libraryKeyword)
	var token *scanner.Token = nonNull(libraryKeyword.Next)
	var hasName bool = !token.IsA(scanner.TokenTypeSemicolon)
	if hasName {
		token = this.ParseQualified(libraryKeyword, IdentifierContextLibraryName, IdentifierContextLibraryNameContinuation)
		token = this.EnsureSemicolon(token)
	} else {
		token = this.EnsureSemicolon(libraryKeyword)
	}
	this.Listener.EndLibraryName(libraryKeyword, token, hasName)
	return token
}

func (this *Parser) ParseImportPrefixOpt(token *scanner.Token) *scanner.Token {
	var next *scanner.Token = nonNull(token.Next)
	if next.IsA(scanner.KeywordDeferred) && nonNull(next.Next).IsA(scanner.KeywordAs) {
		var deferredToken *scanner.Token = next
		var asKeyword *scanner.Token = nonNull(next.Next)
		token = this.EnsureIdentifier(asKeyword, IdentifierContextImportPrefixDeclaration)
		this.Listener.HandleImportPrefix(deferredToken, asKeyword)
	} else if next.IsA(scanner.KeywordAs) {
		var asKeyword *scanner.Token = next
		token = this.EnsureIdentifier(next, IdentifierContextImportPrefixDeclaration)
		this.Listener.HandleImportPrefix(nil, asKeyword)
	} else {
		this.Listener.HandleImportPrefix(nil, nil)
	}
	return token
}

func (this *Parser) ParseImport(importKeyword *scanner.Token) *scanner.Token {
	this.Listener.BeginUncategorizedTopLevelDeclaration(importKeyword)
	this.Listener.BeginImport(importKeyword)
	var start *scanner.Token = importKeyword
	var token *scanner.Token = this.EnsureLiteralString(start)
	var uri *scanner.Token = token
	token = this.ParseConditionalUriStar(token)
	token = this.ParseImportPrefixOpt(token)
	token = nonNull(this.ParseCombinatorStar(token).Next)
	if token.IsA(scanner.TokenTypeSemicolon) {
		this.Listener.EndImport(importKeyword, token)
		return token
	} else {
		this.Listener.EndImport(importKeyword, nil)
		return this.ParseImportRecovery(uri)
	}
}

func (this *Parser) ParseExport(exportKeyword *scanner.Token) *scanner.Token {
	this.Listener.BeginUncategorizedTopLevelDeclaration(exportKeyword)
	this.Listener.BeginExport(exportKeyword)
	var token *scanner.Token = this.EnsureLiteralString(exportKeyword)
	token = this.ParseConditionalUriStar(token)
	token = this.ParseCombinatorStar(token)
	token = this.EnsureSemicolon(token)
	this.Listener.EndExport(exportKeyword, token)
	return token
}

func (this *Parser) ParseCombinatorStar(token *scanner.Token) *scanner.Token {
	var next *scanner.Token = nonNull(token.Next)
	this.Listener.BeginCombinators(next)
	var count int = 0
	for {
		var value *string = next.StringValue()
		if strEq(strp("hide"), value) {
			if count > 0 && this.isSingleCombinatorsFeatureEnabled {
				this.ReportRecoverableError(next, diag.MultipleCombinators)
			}
			token = this.ParseHide(token)
		} else if strEq(strp("show"), value) {
			if count > 0 && this.isSingleCombinatorsFeatureEnabled {
				this.ReportRecoverableError(next, diag.MultipleCombinators)
			}
			token = this.ParseShow(token)
		} else {
			this.Listener.EndCombinators(count)
			break
		}
		next = nonNull(token.Next)
		count++
	}
	return token
}

func (this *Parser) ParseHide(token *scanner.Token) *scanner.Token {
	var hideKeyword *scanner.Token = nonNull(token.Next)
	this.Listener.BeginHide(hideKeyword)
	token = this.ParseIdentifierList(hideKeyword)
	this.Listener.EndHide(hideKeyword)
	return token
}

func (this *Parser) ParseShow(token *scanner.Token) *scanner.Token {
	var showKeyword *scanner.Token = nonNull(token.Next)
	this.Listener.BeginShow(showKeyword)
	token = this.ParseIdentifierList(showKeyword)
	this.Listener.EndShow(showKeyword)
	return token
}

func (this *Parser) ParsePartOrPartOf(partKeyword *scanner.Token, directiveState *DirectiveContext) *scanner.Token {
	this.Listener.BeginUncategorizedTopLevelDeclaration(partKeyword)
	if nonNull(partKeyword.Next).IsA(scanner.KeywordOf) {
		func() {
			if _t := directiveState; _t != nil {
				_t.CheckPartOf(this, partKeyword)
			}
		}()
		return this.ParsePartOf(partKeyword)
	} else {
		func() {
			if _t := directiveState; _t != nil {
				_t.CheckPart(this, partKeyword)
			}
		}()
		return this.ParsePart(partKeyword)
	}
}

func (this *Parser) ParsePart(partKeyword *scanner.Token) *scanner.Token {
	this.Listener.BeginPart(partKeyword)
	var token *scanner.Token = this.EnsureLiteralString(partKeyword)
	token = this.EnsureSemicolon(token)
	this.Listener.EndPart(partKeyword, token)
	return token
}

func (this *Parser) ParsePartOf(partKeyword *scanner.Token) *scanner.Token {
	var ofKeyword *scanner.Token = nonNull(partKeyword.Next)
	this.Listener.BeginPartOf(partKeyword)
	var hasName bool = nonNull(ofKeyword.Next).IsIdentifier()
	var token *scanner.Token
	if hasName {
		token = this.ParseQualified(ofKeyword, IdentifierContextPartName, IdentifierContextPartNameContinuation)
	} else {
		token = this.EnsureLiteralString(ofKeyword)
	}
	token = this.EnsureSemicolon(token)
	this.Listener.EndPartOf(partKeyword, ofKeyword, token, hasName)
	return token
}

func (this *Parser) ParseMetadataStar(token *scanner.Token) *scanner.Token {
	this.Listener.BeginMetadataStar(nonNull(token.Next))
	var count int = 0
	for nonNull(token.Next).IsA(scanner.TokenTypeAt) {
		token = this.ParseMetadata(token)
		count++
	}
	this.Listener.EndMetadataStar(count)
	return token
}

func (this *Parser) ParseMetadata(token *scanner.Token) *scanner.Token {
	var atToken *scanner.Token = nonNull(token.Next)
	this.Listener.BeginMetadata(atToken)
	token = this.EnsureIdentifier(atToken, IdentifierContextMetadataReference)
	token = this.ParseQualifiedRestOpt(token, IdentifierContextMetadataContinuation)
	var hasTypeArguments bool = nonNull(token.Next).IsA(scanner.TokenTypeLt)
	token = computeTypeParamOrArg(token, false, false).ParseArguments(token, this)
	var period *scanner.Token = nil
	if nonNull(token.Next).IsA(scanner.TokenTypePeriod) {
		period = nonNull(token.Next)
		token = this.EnsureIdentifier(period, IdentifierContextMetadataContinuationAfterTypeArguments)
	}
	if hasTypeArguments && !nonNull(token.Next).IsA(scanner.TokenTypeOpenParen) {
		this.ReportRecoverableError(token, diag.MetadataTypeArgumentsUninstantiated)
	}
	token = this.ParseArgumentsOptMetadata(token, hasTypeArguments)
	this.Listener.EndMetadata(atToken, period, token)
	return token
}

func (this *Parser) ParseScript(token *scanner.Token) *scanner.Token {
	token = nonNull(token.Next)
	this.Listener.HandleScript(token)
	return token
}

func (this *Parser) ParseMixinApplicationRest(token *scanner.Token) *scanner.Token {
	var withKeyword *scanner.Token = nonNull(token.Next)
	if !withKeyword.IsA(scanner.KeywordWith) {
		this.ReportRecoverableError(withKeyword, diag.ExpectedButGot.WithArguments("with"))
		withKeyword = this.Rewriter().InsertSyntheticKeyword(token, scanner.KeywordWith)
		if !isValidNonRecordTypeReference(nonNull(withKeyword.Next)) {
			this.Rewriter().InsertSyntheticIdentifier(withKeyword, "")
		}
	}
	token = this.ParseTypeList(withKeyword)
	this.Listener.HandleNamedMixinApplicationWithClause(withKeyword)
	return token
}

func (this *Parser) ParseClassWithClauseOpt(token *scanner.Token) *scanner.Token {
	var withKeyword *scanner.Token = nonNull(token.Next)
	if withKeyword.IsA(scanner.KeywordWith) {
		token = this.ParseTypeList(withKeyword)
		this.Listener.HandleClassWithClause(withKeyword)
	} else {
		this.Listener.HandleClassNoWithClause()
	}
	return token
}

func (this *Parser) ParseEnumWithClauseOpt(token *scanner.Token) *scanner.Token {
	var withKeyword *scanner.Token = nonNull(token.Next)
	if withKeyword.IsA(scanner.KeywordWith) {
		token = this.ParseTypeList(withKeyword)
		this.Listener.HandleEnumWithClause(withKeyword)
	} else {
		this.Listener.HandleEnumNoWithClause()
	}
	return token
}

func (this *Parser) MissingParameterMessage(kind MemberKind) *diag.Message {
	switch kind {
	case MemberKindFunctionTypeAlias:
		return diag.MissingTypedefParameters
	case MemberKindStaticMethod, MemberKindNonStaticMethod:
		return diag.MissingMethodParameters
	case MemberKindTopLevelMethod, MemberKindExtensionNonStaticMethod, MemberKindExtensionStaticMethod, MemberKindExtensionTypeNonStaticMethod, MemberKindExtensionTypeStaticMethod, MemberKindCatch, MemberKindFactory, MemberKindFunctionTypedParameter, MemberKindGeneralizedFunctionType, MemberKindLocal, MemberKindAnonymousMethod, MemberKindNonStaticField, MemberKindStaticField, MemberKindTopLevelField, MemberKindPrimaryConstructor:
		return diag.MissingFunctionParameters
	}
	panic("unreachable")
}

func (this *Parser) ParseOptionalPositionalParameters(token *scanner.Token, kind MemberKind) *scanner.Token {
	var begin *scanner.Token = func() *scanner.Token { var _v *scanner.Token = nonNull(token.Next); token = _v; return _v }()
	this.Listener.BeginOptionalFormalParameters(begin)
	var parameterCount int = 0
	for {
		var next *scanner.Token = nonNull(token.Next)
		if next.IsA(scanner.TokenTypeCloseSquareBracket) {
			break
		}
		token = this.ParseFormalParameter(token, FormalParameterKindOptionalPositional, kind)
		next = nonNull(token.Next)
		parameterCount++
		if !next.IsA(scanner.TokenTypeComma) {
			if !next.IsA(scanner.TokenTypeCloseSquareBracket) {
				this.ReportRecoverableError(next, diag.ExpectedButGot.WithArguments("]"))
				next = nonNull(begin.EndGroup())
				for token.Next != next {
					token = nonNull(token.Next)
				}
			}
			break
		}
		token = next
	}
	if parameterCount == 0 {
		this.RewriteAndRecover(token, diag.EmptyOptionalParameterList, scanner.NewSyntheticStringToken(scanner.TokenTypeIdentifier, "", nonNull(token.Next).CharOffset(), 0))
		token = this.ParseFormalParameter(token, FormalParameterKindOptionalPositional, kind)
		parameterCount++
	}
	token = nonNull(token.Next)
	this.Listener.EndOptionalFormalParameters(parameterCount, begin, token, kind)
	return token
}

func (this *Parser) ParseOptionalNamedParameters(token *scanner.Token, kind MemberKind) *scanner.Token {
	var begin *scanner.Token = func() *scanner.Token { var _v *scanner.Token = nonNull(token.Next); token = _v; return _v }()
	this.Listener.BeginOptionalFormalParameters(begin)
	var parameterCount int = 0
	for {
		var next *scanner.Token = nonNull(token.Next)
		if next.IsA(scanner.TokenTypeCloseCurlyBracket) {
			break
		}
		token = this.ParseFormalParameter(token, FormalParameterKindOptionalNamed, kind)
		next = nonNull(token.Next)
		parameterCount++
		if !next.IsA(scanner.TokenTypeComma) {
			if !next.IsA(scanner.TokenTypeCloseCurlyBracket) {
				this.ReportRecoverableError(next, diag.ExpectedButGot.WithArguments("}"))
				next = nonNull(begin.EndGroup())
				for token.Next != next {
					token = nonNull(token.Next)
				}
			}
			break
		}
		token = next
	}
	if parameterCount == 0 {
		this.RewriteAndRecover(token, diag.EmptyNamedParameterList, scanner.NewSyntheticStringToken(scanner.TokenTypeIdentifier, "", nonNull(token.Next).CharOffset(), 0))
		token = this.ParseFormalParameter(token, FormalParameterKindOptionalNamed, kind)
		parameterCount++
	}
	token = nonNull(token.Next)
	this.Listener.EndOptionalFormalParameters(parameterCount, begin, token, kind)
	return token
}

func (this *Parser) ParseQualified(token *scanner.Token, context IdentifierContext, continuationContext IdentifierContext) *scanner.Token {
	token = this.EnsureIdentifier(token, context)
	for nonNull(token.Next).IsA(scanner.TokenTypePeriod) {
		token = this.ParseQualifiedRest(token, continuationContext)
	}
	return token
}

func (this *Parser) ParseQualifiedRestOpt(token *scanner.Token, continuationContext IdentifierContext) *scanner.Token {
	if nonNull(token.Next).IsA(scanner.TokenTypePeriod) {
		return this.ParseQualifiedRest(token, continuationContext)
	} else {
		return token
	}
}

func (this *Parser) ParseQualifiedRest(token *scanner.Token, context IdentifierContext) *scanner.Token {
	token = nonNull(token.Next)
	this.tryRewriteNewToIdentifier(token, context)
	var period *scanner.Token = token
	token = this.EnsureIdentifier(token, context)
	this.Listener.HandleQualified(period)
	return token
}

func (this *Parser) ParseEnum(beginToken *scanner.Token, augmentToken *scanner.Token, enumKeyword *scanner.Token) *scanner.Token {
	this.Listener.BeginEnumDeclarationPrelude(enumKeyword)
	var token *scanner.Token = enumKeyword
	var constToken *scanner.Token
	if nonNull(token.Next).IsA(scanner.KeywordConst) {
		token = func() *scanner.Token { var _v *scanner.Token = nonNull(token.Next); constToken = _v; return _v }()
	}
	token = this.EnsureIdentifier(token, IdentifierContextEnumDeclaration)
	var nameToken *scanner.Token = token
	var name string = nameToken.Lexeme()
	token = computeTypeParamOrArg(token, true, true).ParseVariables(token, this)
	this.Listener.BeginEnumDeclaration(beginToken, augmentToken, enumKeyword, nameToken)
	token = this.ParsePrimaryConstructorOpt(DeclarationKindEnum, token, constToken, true)
	token = this.ParseEnumHeaderOpt(token, enumKeyword)
	var leftBrace *scanner.Token = nonNull(token.Next)
	var elementCount int = 0
	var memberCount int = 0
	if leftBrace.IsA(scanner.TokenTypeSemicolon) {
		if !this.IsPrimaryConstructorsFeatureEnabled {
			this.ReportExperimentNotEnabled(ExperimentalFlagPrimaryConstructors, leftBrace, leftBrace)
		}
		this.Listener.HandleEnumHeader(augmentToken, enumKeyword, leftBrace)
		this.Listener.HandleNoEnumBody(leftBrace)
		token = leftBrace
	} else if leftBrace.IsA(scanner.TokenTypeOpenCurlyBracket) {
		this.Listener.HandleEnumHeader(augmentToken, enumKeyword, leftBrace)
		this.Listener.BeginEnumBody(leftBrace)
		token = leftBrace
		for {
			var next *scanner.Token = nonNull(token.Next)
			if next.IsA(scanner.TokenTypeCloseCurlyBracket) || next.IsA(scanner.TokenTypeSemicolon) {
				token = next
				break
			}
			token = this.ParseEnumElement(token)
			next = nonNull(token.Next)
			elementCount++
			if next.IsA(scanner.TokenTypeComma) {
				token = next
			} else if next.IsA(scanner.TokenTypeCloseCurlyBracket) || next.IsA(scanner.TokenTypeSemicolon) {
				token = next
				break
			} else {
				var endGroup *scanner.Token = nonNull(leftBrace.EndGroup())
				if endGroup.IsSynthetic() {
					token = this.Rewriter().MoveSynthetic(token, endGroup)
					break
				} else if next.IsIdentifier() {
					this.ReportRecoverableError(next, diag.ExpectedButGot.WithArguments(","))
				} else {
					this.ReportRecoverableError(next, diag.ExpectedButGot.WithArguments("}"))
					token = nonNull(leftBrace.EndGroup())
					break
				}
			}
		}
		this.Listener.HandleEnumElements(token, elementCount)
		if token.IsA(scanner.TokenTypeSemicolon) {
			for this.NotEofOrType(scanner.TokenTypeCloseCurlyBracket, nonNull(token.Next)) {
				token = this.ParseClassOrMixinOrExtensionOrEnumMemberImpl(token, DeclarationKindEnum, ptr(name))
				memberCount++
			}
			token = nonNull(token.Next)
		}
		this.Listener.EndEnumBody(leftBrace, token)
	} else {
		leftBrace = this.EnsureBlock(token, BlockKindEnumDeclaration)
		this.Listener.HandleEnumHeader(augmentToken, enumKeyword, leftBrace)
		this.Listener.BeginEnumBody(leftBrace)
		this.Listener.HandleEnumElements(token, elementCount)
		token = nonNull(leftBrace.EndGroup())
		this.Listener.EndEnumBody(leftBrace, token)
	}
	this.Listener.EndEnumDeclaration(beginToken, enumKeyword, leftBrace, memberCount, token)
	return token
}

func (this *Parser) ParseEnumHeaderOpt(token *scanner.Token, enumKeyword *scanner.Token) *scanner.Token {
	var lookForNext []*scanner.TokenType = []*scanner.TokenType{scanner.TokenTypeOpenCurlyBracket, scanner.KeywordWith, scanner.KeywordImplements}
	if !isAnyOf(nonNull(token.Next), lookForNext) {
		var skipToken *scanner.Token = this.RecoverySmallLookAheadSkipTokens(token, lookForNext)
		if skipToken != nil {
			token = skipToken
		}
	}
	var beforeWith *scanner.Token = token
	token = this.ParseEnumWithClauseOpt(token)
	var isOneOfFollowingValues func(token *scanner.Token) bool
	isOneOfFollowingValues = func(token *scanner.Token) bool {
		return token.IsA(scanner.TokenTypeOpenCurlyBracket) || token.IsA(scanner.KeywordImplements)
	}
	_ = isOneOfFollowingValues
	for !isOneOfFollowingValues(nonNull(token.Next)) {
		var skipToken *scanner.Token = func() *scanner.Token {
			if _v := this.RecoveryEnumWith(token, diag.MultipleClauses.WithArguments("with", "enum")); _v != nil {
				return _v
			}
			return this.RecoverySmallLookAheadSkipTokens(token, lookForNext)
		}()
		if skipToken != nil {
			token = skipToken
		} else {
			break
		}
	}
	token = this.ParseClassOrMixinOrEnumImplementsOpt(token)
	var hasWithClauses *bool
	for !nonNull(token.Next).IsA(scanner.TokenTypeOpenCurlyBracket) {
		if hasWithClauses == nil {
			hasWithClauses = ptr(nonNull(beforeWith.Next).IsA(scanner.KeywordWith))
		}
		var skipToken *scanner.Token = this.RecoveryEnumWith(token, func() *diag.Message {
			if *hasWithClauses {
				return diag.MultipleClauses.WithArguments("with", "enum")
			}
			return diag.OutOfOrderClauses.WithArguments("with", "implements")
		}())
		if skipToken != nil {
			hasWithClauses = ptr(true)
		}
		if skipToken == nil {
			skipToken = this.RecoveryEnumImplements(token, diag.MultipleClauses.WithArguments("implements", "enum"))
		}
		if skipToken == nil {
			skipToken = this.RecoverySmallLookAheadSkipTokens(token, lookForNext)
		}
		if skipToken != nil {
			token = skipToken
		} else {
			break
		}
	}
	return token
}

func (this *Parser) ParseEnumElement(token *scanner.Token) *scanner.Token {
	var beginToken *scanner.Token = token
	token = this.ParseMetadataStar(token)
	var augmentToken *scanner.Token
	if nonNull(token.Next).IsA(scanner.KeywordAugment) {
		augmentToken = nonNull(token.Next)
		token = nonNull(token.Next)
	}
	token = this.EnsureIdentifier(token, IdentifierContextEnumValueDeclaration)
	var hasTypeArgumentsOrDot bool = false
	{
		var start *scanner.Token = token
		this.Listener.HandleNoTypeNameInConstructorReference(nonNull(token.Next))
		this.Listener.BeginConstructorReference(start)
		var typeArg TypeParamOrArgInfo = computeTypeParamOrArg(token, false, false)
		if typeArg != noTypeParamOrArg {
			hasTypeArgumentsOrDot = true
		}
		token = typeArg.ParseArguments(token, this)
		var period *scanner.Token = nil
		if nonNull(token.Next).IsA(scanner.TokenTypePeriod) {
			hasTypeArgumentsOrDot = true
			period = nonNull(token.Next)
			token = this.EnsureIdentifier(period, IdentifierContextConstructorReferenceContinuationAfterTypeArguments)
		} else {
			this.Listener.HandleNoConstructorReferenceContinuationAfterTypeArguments(token)
		}
		this.Listener.EndConstructorReference(start, period, token, ConstructorReferenceContextConst)
	}
	var next *scanner.Token = nonNull(token.Next)
	if next.IsA(scanner.TokenTypeOpenParen) || hasTypeArgumentsOrDot {
		token = this.ParseConstructorInvocationArguments(token)
	} else {
		this.Listener.HandleNoArguments(token)
	}
	this.Listener.HandleEnumElement(beginToken, augmentToken)
	return token
}

func (this *Parser) ParseClassOrNamedMixinApplication(beginToken *scanner.Token, abstractToken *scanner.Token, sealedToken *scanner.Token, baseToken *scanner.Token, interfaceToken *scanner.Token, finalToken *scanner.Token, augmentToken *scanner.Token, mixinToken *scanner.Token, classKeyword *scanner.Token) *scanner.Token {
	this.Listener.BeginClassOrMixinOrNamedMixinApplicationPrelude(beginToken)
	var token *scanner.Token = classKeyword
	var constToken *scanner.Token
	if nonNull(token.Next).IsA(scanner.KeywordConst) {
		token = func() *scanner.Token { var _v *scanner.Token = nonNull(token.Next); constToken = _v; return _v }()
	}
	var name *scanner.Token = this.EnsureIdentifier(token, IdentifierContextClassOrMixinOrExtensionDeclaration)
	token = computeTypeParamOrArg(name, true, true).ParseVariables(name, this)
	if abstractToken != nil {
		if sealedToken != nil {
			this.ReportRecoverableError(sealedToken, diag.AbstractSealedClass)
		} else if finalToken != nil {
			if baseToken != nil {
				this.ReportRecoverableErrorWithEnd(finalToken, baseToken, diag.AbstractFinalBaseClass)
			} else if interfaceToken != nil {
				this.ReportRecoverableErrorWithEnd(finalToken, interfaceToken, diag.AbstractFinalInterfaceClass)
			}
		}
	}
	if nonNull(token.Next).IsA(scanner.TokenTypeEq) {
		if constToken != nil {
			this.ReportRecoverableError(constToken, diag.ConstWithoutPrimaryConstructor)
		}
		if augmentToken != nil {
			this.ReportRecoverableError(augmentToken, diag.MixinApplicationClassAugmentation)
		}
		this.Listener.BeginNamedMixinApplication(beginToken, abstractToken, sealedToken, baseToken, interfaceToken, finalToken, augmentToken, mixinToken, name)
		return this.ParseNamedMixinApplication(token, beginToken, classKeyword)
	} else {
		this.Listener.BeginClassDeclaration(beginToken, abstractToken, sealedToken, baseToken, interfaceToken, finalToken, augmentToken, mixinToken, name)
		return this.ParseClass(token, beginToken, classKeyword, constToken, name.Lexeme())
	}
}

func (this *Parser) ParseNamedMixinApplication(token *scanner.Token, begin *scanner.Token, classKeyword *scanner.Token) *scanner.Token {
	var equals *scanner.Token = func() *scanner.Token { var _v *scanner.Token = nonNull(token.Next); token = _v; return _v }()
	token = computeType(token, true, false, false).EnsureTypeNotVoid(token, this)
	token = this.ParseMixinApplicationRest(token)
	var implementsKeyword *scanner.Token = nil
	if nonNull(token.Next).IsA(scanner.KeywordImplements) {
		implementsKeyword = nonNull(token.Next)
		token = this.ParseTypeList(implementsKeyword)
	}
	token = this.EnsureSemicolon(token)
	this.Listener.EndNamedMixinApplication(begin, classKeyword, equals, implementsKeyword, token)
	return token
}

func (this *Parser) ParseClass(token *scanner.Token, beginToken *scanner.Token, classKeyword *scanner.Token, constToken *scanner.Token, className string) *scanner.Token {
	token = this.ParsePrimaryConstructorOpt(DeclarationKindClass, token, constToken, true)
	var headerStart *scanner.Token = token
	token = this.ParseClassHeaderOpt(token, beginToken, classKeyword)
	if nonNull(token.Next).IsA(scanner.TokenTypeSemicolon) {
		var semicolonToken *scanner.Token = func() *scanner.Token { var _v *scanner.Token = nonNull(token.Next); token = _v; return _v }()
		if !this.IsPrimaryConstructorsFeatureEnabled {
			this.ReportExperimentNotEnabled(ExperimentalFlagPrimaryConstructors, semicolonToken, semicolonToken)
		}
		this.Listener.HandleNoClassBody(semicolonToken)
	} else {
		if !nonNull(token.Next).IsA(scanner.TokenTypeOpenCurlyBracket) {
			token = this.ParseClassHeaderRecovery(headerStart, beginToken, classKeyword)
			this.EnsureBlock(token, BlockKindClassDeclaration)
		}
		token = this.ParseClassOrMixinOrExtensionBody(token, DeclarationKindClass, ptr(className))
	}
	this.Listener.EndClassDeclaration(beginToken, token)
	return token
}

func (this *Parser) ParseClassHeaderOpt(token *scanner.Token, begin *scanner.Token, classKeyword *scanner.Token) *scanner.Token {
	token = this.ParseClassExtendsOpt(token, DeclarationHeaderKindClass)
	token = this.ParseClassWithClauseOpt(token)
	token = this.ParseClassOrMixinOrEnumImplementsOpt(token)
	var nativeToken *scanner.Token
	if nonNull(token.Next).IsA(scanner.KeywordNative) {
		nativeToken = nonNull(token.Next)
		token = this.ParseNativeClause(token)
	}
	this.Listener.HandleClassHeader(begin, classKeyword, nativeToken)
	return token
}

func (this *Parser) ParseClassExtendsOpt(token *scanner.Token, kind DeclarationHeaderKind) *scanner.Token {
	var next *scanner.Token = nonNull(token.Next)
	if next.IsA(scanner.KeywordExtends) {
		token = this.ParseClassExtendsSeenExtendsClause(next, token, kind)
	} else {
		this.Listener.HandleNoType(token)
		this.Listener.HandleClassExtends(nil, 1)
	}
	return token
}

func (this *Parser) ParseClassExtendsSeenExtendsClause(extendsKeyword *scanner.Token, token *scanner.Token, kind DeclarationHeaderKind) *scanner.Token {
	var next *scanner.Token = extendsKeyword
	token = computeType(next, true, false, false).EnsureTypeNotVoid(next, this)
	var count int = 1
	if nonNull(token.Next).IsA(scanner.TokenTypeComma) {
		switch kind {
		case DeclarationHeaderKindClass:
			this.ReportRecoverableError(nonNull(token.Next), diag.MultipleExtends)
			break
		case DeclarationHeaderKindExtensionType:
			break
		}
		for nonNull(token.Next).IsA(scanner.TokenTypeComma) {
			next = nonNull(token.Next)
			token = computeType(next, true, false, false).EnsureTypeNotVoid(next, this)
			count++
		}
	}
	this.Listener.HandleClassExtends(extendsKeyword, count)
	return token
}

func (this *Parser) ParseClassOrMixinOrEnumImplementsOpt(token *scanner.Token) *scanner.Token {
	var implementsKeyword *scanner.Token
	var interfacesCount int = 0
	if nonNull(token.Next).IsA(scanner.KeywordImplements) {
		implementsKeyword = nonNull(token.Next)
		for _first := true; _first || nonNull(token.Next).IsA(scanner.TokenTypeComma); _first = false {
			token = computeType(nonNull(token.Next), true, false, false).EnsureTypeNotVoid(nonNull(token.Next), this)
			interfacesCount++
		}
	}
	this.Listener.HandleImplements(implementsKeyword, interfacesCount)
	return token
}

func (this *Parser) ParseMixin(beginToken *scanner.Token, augmentToken *scanner.Token, baseToken *scanner.Token, mixinKeyword *scanner.Token) *scanner.Token {
	this.Listener.BeginClassOrMixinOrNamedMixinApplicationPrelude(mixinKeyword)
	var token *scanner.Token = mixinKeyword
	var constKeyword *scanner.Token
	if nonNull(token.Next).Type == scanner.KeywordConst {
		token = func() *scanner.Token { var _v *scanner.Token = nonNull(token.Next); constKeyword = _v; return _v }()
	}
	var name *scanner.Token = this.EnsureIdentifier(token, IdentifierContextClassOrMixinOrExtensionDeclaration)
	var headerStart *scanner.Token = computeTypeParamOrArg(name, true, true).ParseVariables(name, this)
	this.Listener.BeginMixinDeclaration(beginToken, augmentToken, baseToken, mixinKeyword, name)
	token = this.ParseMixinHeaderOpt(headerStart, constKeyword, mixinKeyword, augmentToken != nil)
	if nonNull(token.Next).IsA(scanner.TokenTypeSemicolon) {
		var semicolonToken *scanner.Token = func() *scanner.Token { var _v *scanner.Token = nonNull(token.Next); token = _v; return _v }()
		if !this.IsPrimaryConstructorsFeatureEnabled {
			this.ReportExperimentNotEnabled(ExperimentalFlagPrimaryConstructors, semicolonToken, semicolonToken)
		}
		this.Listener.HandleNoMixinBody(semicolonToken)
	} else {
		if !nonNull(token.Next).IsA(scanner.TokenTypeOpenCurlyBracket) {
			token = this.ParseMixinHeaderRecovery(token, mixinKeyword, headerStart, augmentToken != nil)
			this.EnsureBlock(token, BlockKindMixinDeclaration)
		}
		token = this.ParseClassOrMixinOrExtensionBody(token, DeclarationKindMixin, ptr(name.Lexeme()))
	}
	this.Listener.EndMixinDeclaration(beginToken, token)
	return token
}

func (this *Parser) ParseMixinHeaderOpt(token *scanner.Token, constKeyword *scanner.Token, mixinKeyword *scanner.Token, isAugmentation bool) *scanner.Token {
	token = this.ParsePrimaryConstructorOpt(DeclarationKindMixin, token, constKeyword, true)
	token = this.ParseMixinOnOpt(token, isAugmentation)
	token = this.ParseClassOrMixinOrEnumImplementsOpt(token)
	this.Listener.HandleMixinHeader(mixinKeyword)
	return token
}

func (this *Parser) ParseMixinOnOpt(token *scanner.Token, isAugmentation bool) *scanner.Token {
	var onKeyword *scanner.Token = nonNull(token.Next)
	if !onKeyword.IsA(scanner.KeywordOn) {
		this.Listener.HandleMixinOn(nil, 0)
		return token
	}
	if isAugmentation {
		this.ReportRecoverableError(onKeyword, diag.MixinAugmentationHasOnClause)
	}
	return this.ParseMixinOn(token)
}

func (this *Parser) ParseMixinOn(token *scanner.Token) *scanner.Token {
	var onKeyword *scanner.Token = nonNull(token.Next)
	var typeCount int = 0
	for _first := true; _first || nonNull(token.Next).IsA(scanner.TokenTypeComma); _first = false {
		token = computeType(nonNull(token.Next), true, false, false).EnsureTypeNotVoid(nonNull(token.Next), this)
		typeCount++
	}
	this.Listener.HandleMixinOn(onKeyword, typeCount)
	return token
}

func (this *Parser) ParseExtension(beginToken *scanner.Token, augmentToken *scanner.Token, extensionKeyword *scanner.Token) *scanner.Token {
	var token *scanner.Token = extensionKeyword
	this.Listener.BeginExtensionDeclarationPrelude(extensionKeyword)
	if nonNull(token.Next).IsIdentifier() && nonNull(token.Next).Lexeme() == "type" {
		var typeKeyword *scanner.Token = nonNull(token.Next)
		return this.ParseExtensionTypeDeclaration(beginToken, nonNull(token.Next), augmentToken, extensionKeyword, typeKeyword)
	} else {
		return this.ParseExtensionDeclaration(beginToken, token, augmentToken, extensionKeyword)
	}
}

func (this *Parser) ParseExtensionDeclaration(beginToken *scanner.Token, token *scanner.Token, augmentToken *scanner.Token, extensionKeyword *scanner.Token) *scanner.Token {
	var constKeyword *scanner.Token
	if nonNull(token.Next).Type == scanner.KeywordConst {
		token = func() *scanner.Token { var _v *scanner.Token = nonNull(token.Next); constKeyword = _v; return _v }()
	}
	var name *scanner.Token = nonNull(token.Next)
	if name.IsIdentifier() && !name.IsA(scanner.KeywordOn) {
		token = name
		if name.Type.IsBuiltIn() {
			this.ReportRecoverableErrorWithToken(token, diag.BuiltInIdentifierInDeclaration)
		}
	} else {
		if augmentToken != nil {
			this.ReportRecoverableError(augmentToken, diag.ExtensionAugmentationWithoutName)
		}
		name = nil
	}
	token = computeTypeParamOrArg(token, true, false).ParseVariables(token, this)
	this.Listener.BeginExtensionDeclaration(augmentToken, extensionKeyword, name)
	token = this.ParsePrimaryConstructorOpt(DeclarationKindExtension, token, constKeyword, true)
	var onKeyword *scanner.Token = nonNull(token.Next)
	if augmentToken != nil {
		if !onKeyword.IsA(scanner.KeywordOn) {
			onKeyword = nil
		} else {
			this.ReportRecoverableError(onKeyword, diag.ExtensionAugmentationHasOnClause)
			var typeInfo TypeInfo = computeType(onKeyword, true, false, false)
			token = typeInfo.EnsureTypeOrVoid(onKeyword, this)
		}
	} else {
		if !onKeyword.IsA(scanner.KeywordOn) {
			if onKeyword.IsA(scanner.KeywordExtends) || onKeyword.IsA(scanner.KeywordImplements) || onKeyword.IsA(scanner.KeywordWith) {
				this.ReportRecoverableError(onKeyword, diag.ExpectedInstead.WithArguments("on"))
			} else {
				this.ReportRecoverableError(token, diag.ExpectedAfterButGot.WithArguments("on"))
				onKeyword = this.Rewriter().InsertSyntheticKeyword(token, scanner.KeywordOn)
			}
		}
		var typeInfo TypeInfo = computeType(onKeyword, true, false, false)
		token = typeInfo.EnsureTypeOrVoid(onKeyword, this)
	}
	if nonNull(token.Next).IsA(scanner.TokenTypeSemicolon) {
		var semicolonToken *scanner.Token = func() *scanner.Token { var _v *scanner.Token = nonNull(token.Next); token = _v; return _v }()
		if !this.IsPrimaryConstructorsFeatureEnabled {
			this.ReportExperimentNotEnabled(ExperimentalFlagPrimaryConstructors, semicolonToken, semicolonToken)
		}
		this.Listener.HandleNoExtensionBody(semicolonToken)
	} else {
		if !nonNull(token.Next).IsA(scanner.TokenTypeOpenCurlyBracket) {
			var next *scanner.Token = nonNull(token.Next)
			for !next.IsEOF() {
				if next.IsA(scanner.TokenTypeComma) || next.IsA(scanner.KeywordExtends) || next.IsA(scanner.KeywordImplements) || next.IsA(scanner.KeywordOn) || next.IsA(scanner.KeywordWith) {
					this.ReportRecoverableErrorWithToken(next, diag.UnexpectedToken)
					token = next
					next = nonNull(token.Next)
					if next.IsIdentifier() {
						token = next
						next = nonNull(token.Next)
					}
				} else {
					break
				}
			}
			this.EnsureBlock(token, BlockKindExtensionDeclaration)
		}
		token = this.ParseClassOrMixinOrExtensionBody(token, DeclarationKindExtension, func() *string {
			if _t := name; _t != nil {
				return ptr(_t.Lexeme())
			}
			return nil
		}())
	}
	this.Listener.EndExtensionDeclaration(beginToken, extensionKeyword, onKeyword, token)
	return token
}

func (this *Parser) ParseStringPart(token *scanner.Token) *scanner.Token {
	var next *scanner.Token = nonNull(token.Next)
	if next.Kind() != scanner.STRING_TOKEN {
		this.ReportRecoverableErrorWithToken(next, diag.ExpectedString)
		next = this.Rewriter().InsertToken(token, scanner.NewSyntheticStringToken(scanner.TokenTypeString, "", next.CharOffset(), -1))
	}
	this.Listener.HandleStringPart(next)
	return next
}

func (this *Parser) NotEofOrType(type_ *scanner.TokenType, token *scanner.Token) bool {
	return !token.IsA(scanner.TokenTypeEof) && !token.IsA(type_)
}

func (this *Parser) RewriteSquareBrackets(token *scanner.Token) *scanner.Token {
	var next *scanner.Token = nonNull(token.Next)
	var replacement *scanner.Token
	if next.IsSynthetic() {
		replacement = this.Link(scanner.NewSyntheticBeginToken(scanner.TokenTypeOpenSquareBracket, next.Offset, next.PrecedingComments()), scanner.NewSyntheticToken(scanner.TokenTypeCloseSquareBracket, next.Offset))
	} else {
		replacement = this.Link(scanner.NewBeginToken(scanner.TokenTypeOpenSquareBracket, next.Offset, next.PrecedingComments()), scanner.NewToken(scanner.TokenTypeCloseSquareBracket, next.Offset+1, nil))
	}
	this.Rewriter().ReplaceTokenFollowing(token, replacement)
	return token
}

func (this *Parser) ParseClassOrMixinOrExtensionBody(token *scanner.Token, kind DeclarationKind, enclosingDeclarationName *string) *scanner.Token {
	if this.mode == parseTopLevel {
		return this.SkipClassOrMixinOrExtensionBody(token)
	}
	var begin *scanner.Token = func() *scanner.Token { var _v *scanner.Token = nonNull(token.Next); token = _v; return _v }()
	savedInMixin := this.inMixin
	this.inMixin = kind == DeclarationKindMixin
	defer func() { this.inMixin = savedInMixin }()
	this.Listener.BeginClassOrMixinOrExtensionBody(kind, token)
	var count int = 0
	for this.NotEofOrType(scanner.TokenTypeCloseCurlyBracket, nonNull(token.Next)) {
		token = this.ParseClassOrMixinOrExtensionOrEnumMemberImpl(token, kind, enclosingDeclarationName)
		count++
	}
	token = nonNull(token.Next)
	this.Listener.EndClassOrMixinOrExtensionBody(kind, count, begin, token)
	return token
}

func (this *Parser) IsReservedKeyword(token *scanner.Token) bool {
	if !token.IsKeyword() {
		return false
	}
	return token.Type.IsReservedWord()
}

func (this *Parser) ParseNamedFunctionRest(beforeName *scanner.Token, begin *scanner.Token, formals *scanner.Token, isFunctionExpression bool) *scanner.Token {
	var token *scanner.Token = nonNull(beforeName.Next)
	this.Listener.BeginFunctionName(token)
	token = nonNull(this.EnsureIdentifier(beforeName, IdentifierContextLocalFunctionDeclaration).Next)
	if isFunctionExpression {
		this.ReportRecoverableError(nonNull(beforeName.Next), diag.NamedFunctionExpression)
	}
	this.Listener.EndFunctionName(begin, token, isFunctionExpression)
	token = this.ParseFormalParametersRequiredOpt(formals, MemberKindLocal)
	token = this.ParseInitializersOpt(token)
	token = this.ParseAsyncOptBody(token, isFunctionExpression, false)
	if isFunctionExpression {
		this.Listener.EndNamedFunctionExpression(token)
	} else {
		this.Listener.EndLocalFunctionDeclaration(token)
	}
	return token
}

func (this *Parser) ParseAsyncOptBody(token *scanner.Token, ofFunctionExpression bool, allowAbstract bool) *scanner.Token {
	var savedAsyncModifier AsyncModifier = this.AsyncState
	token = this.ParseAsyncModifierOpt(token)
	token = this.ParseFunctionBody(token, ofFunctionExpression, allowAbstract)
	this.AsyncState = savedAsyncModifier
	return token
}

func (this *Parser) isDotShorthand(token *scanner.Token) bool {
	if token.IsA(scanner.TokenTypePeriod) && (nonNull(token.Next).IsIdentifier() || nonNull(token.Next).IsA(scanner.KeywordNew)) {
		return true
	}
	if token.IsA(scanner.KeywordConst) && nonNull(token.Next).IsA(scanner.TokenTypePeriod) {
		var period *scanner.Token = nonNull(token.Next)
		if nonNull(period.Next).IsIdentifier() || nonNull(period.Next).IsA(scanner.KeywordNew) {
			return true
		}
	}
	return false
}

func (this *Parser) parseDotShorthand(token *scanner.Token, nextToken *scanner.Token, isDotShorthand bool, allowCascades bool, typeArg TypeParamOrArgInfo, constantPatternContext ConstantPatternContext) *scanner.Token {
	if !isDotShorthand {
		return token
	}
	if nextToken.IsA(scanner.KeywordConst) {
		var dot *scanner.Token = nonNull(nextToken.Next)
		this.Listener.BeginConstDotShorthand(nextToken)
		token = this.ParsePrimary(dot, IdentifierContextExpressionContinuation, constantPatternContext)
		this.Listener.HandleDotShorthandHead(dot)
		this.Listener.EndConstDotShorthand(nextToken)
		token = this.parsePrecedenceExpressionLoop(scanner.SELECTOR_PRECEDENCE, allowCascades, typeArg, token, constantPatternContext, false)
		this.Listener.HandleDotShorthandContext(dot)
	} else {
		var dot *scanner.Token = nonNull(token.Next)
		token = this.parsePrecedenceExpressionLoop(scanner.SELECTOR_PRECEDENCE, allowCascades, typeArg, token, constantPatternContext, true)
		var next *scanner.Token = nonNull(token.Next)
		if next.IsA(scanner.TokenTypeBang) {
			this.Listener.HandleNonNullAssertExpression(next)
			token = next
		}
		this.Listener.HandleDotShorthandContext(dot)
	}
	return token
}

func (this *Parser) splitFollowingQuestionPeriod(token *scanner.Token) *scanner.Token {
	var next *scanner.Token = nonNull(token.Next)
	var offset int = next.CharOffset()
	var newNext *scanner.Token = this.Rewriter().ReplaceTokenFollowing(token, scanner.NewToken(scanner.TokenTypeQuestion, offset, nil))
	this.Rewriter().InsertToken(newNext, scanner.NewToken(scanner.TokenTypePeriod, offset+1, nil))
	return newNext
}

func (this *Parser) PreviousToken(beforeToken *scanner.Token, token *scanner.Token) *scanner.Token {
	var next *scanner.Token = nonNull(beforeToken.Next)
	for next != token && next != beforeToken {
		beforeToken = next
		next = nonNull(beforeToken.Next)
	}
	return beforeToken
}

func (this *Parser) ParseInvalidTopLevelDeclaration(token *scanner.Token) *scanner.Token {
	var next *scanner.Token = nonNull(token.Next)
	this.ReportRecoverableErrorWithToken(next, func() *diag.Template[func(lexeme *scanner.Token) *diag.Message] {
		if next.IsA(scanner.TokenTypeSemicolon) {
			return diag.UnexpectedToken
		}
		return diag.ExpectedDeclaration
	}())
	if next.IsA(scanner.TokenTypeOpenCurlyBracket) {
		next = this.ParseInvalidBlock(token)
	}
	this.Listener.HandleInvalidTopLevelDeclaration(next)
	return next
}

func (this *Parser) Link(beginToken *scanner.Token, endToken *scanner.Token) *scanner.Token {
	beginToken.SetNext(endToken)
	beginToken.SetEndGroup(endToken)
	return beginToken
}

// Port of parser_impl.dart (members).

package parser

import (
	"github.com/codenameakshay/dartgo/internal/parser/diag"
	"github.com/codenameakshay/dartgo/internal/scanner"
	"strconv"
)

func (this *Parser) handleModifiersForClassDeclaration(beginToken *scanner.Token, modifierStart *scanner.Token, classKeyword *scanner.Token, sealedToken *scanner.Token, baseToken *scanner.Token, interfaceToken *scanner.Token, mixinToken *scanner.Token, directiveState *DirectiveContext) *scanner.Token {
	func() {
		if _t := directiveState; _t != nil {
			_t.CheckDeclaration()
		}
	}()
	var context *ModifierContext = NewModifierContext(this)
	if mixinToken != nil {
		context.ParseClassModifiers(modifierStart, mixinToken)
		if context.FinalToken != nil {
			this.ReportRecoverableError(nonNull(context.FinalToken), diag.FinalMixinClass)
		}
		if interfaceToken != nil {
			this.ReportRecoverableError(interfaceToken, diag.InterfaceMixinClass)
		}
		if sealedToken != nil {
			this.ReportRecoverableError(sealedToken, diag.SealedMixinClass)
		}
	} else {
		context.ParseClassModifiers(modifierStart, classKeyword)
	}
	return this.ParseClassOrNamedMixinApplication(beginToken, context.AbstractToken, sealedToken, baseToken, interfaceToken, context.FinalToken, context.AugmentToken, mixinToken, classKeyword)
}

func (this *Parser) ParseGetterOrFormalParameters(token *scanner.Token, name *scanner.Token, isGetter bool, kind MemberKind) *scanner.Token {
	var next *scanner.Token = nonNull(token.Next)
	if next.IsA(scanner.TokenTypeOpenParen) {
		if isGetter {
			this.ReportRecoverableError(next, diag.GetterWithFormals)
		}
		token = this.ParseFormalParameters(token, kind)
	} else if isGetter {
		this.Listener.HandleNoFormalParameters(next, kind)
	} else {
		if name.IsA(scanner.KeywordOperator) {
			var next *scanner.Token = nonNull(name.Next)
			if next.IsOperator() {
				name = next
			} else if this.IsUnaryMinus(next) {
				name = nonNull(next.Next)
			}
		}
		this.ReportRecoverableError(name, this.MissingParameterMessage(kind))
		token = this.Rewriter().InsertParens(token, false)
		token = this.ParseFormalParametersRest(token, kind)
	}
	return token
}

func (this *Parser) ParseTopLevelMember(token *scanner.Token) *scanner.Token {
	token = this.ParseMetadataStar(this.SyntheticPreviousToken(token))
	return nonNull(this.ParseTopLevelMemberImpl(token).Next)
}

func (this *Parser) ParseTopLevelMemberImpl(token *scanner.Token) *scanner.Token {
	var beforeStart *scanner.Token = token
	var next *scanner.Token = nonNull(token.Next)
	this.Listener.BeginTopLevelMember(next)
	var skippedNonLateLate *scanner.Token
	var abstractToken *scanner.Token
	var externalToken *scanner.Token
	var augmentToken *scanner.Token
	var lateToken *scanner.Token
	var varFinalOrConst *scanner.Token
	if isModifier(next) {
		if next.IsA(scanner.KeywordExternal) {
			externalToken = func() *scanner.Token { var _v *scanner.Token = next; token = _v; return _v }()
			next = nonNull(token.Next)
		} else if next.IsA(scanner.KeywordAugment) {
			augmentToken = func() *scanner.Token { var _v *scanner.Token = next; token = _v; return _v }()
			next = nonNull(token.Next)
		}
		if isModifier(next) {
			if next.IsA(scanner.KeywordFinal) {
				varFinalOrConst = func() *scanner.Token { var _v *scanner.Token = next; token = _v; return _v }()
				next = nonNull(token.Next)
			} else if next.IsA(scanner.KeywordVar) {
				varFinalOrConst = func() *scanner.Token { var _v *scanner.Token = next; token = _v; return _v }()
				next = nonNull(token.Next)
			} else if next.IsA(scanner.KeywordConst) {
				varFinalOrConst = func() *scanner.Token { var _v *scanner.Token = next; token = _v; return _v }()
				next = nonNull(token.Next)
			} else if next.IsA(scanner.KeywordLate) {
				lateToken = func() *scanner.Token { var _v *scanner.Token = next; token = _v; return _v }()
				next = nonNull(token.Next)
				if isModifier(next) && next.IsA(scanner.KeywordFinal) {
					varFinalOrConst = func() *scanner.Token { var _v *scanner.Token = next; token = _v; return _v }()
					next = nonNull(token.Next)
				}
			}
			if isModifier(next) {
				if varFinalOrConst != nil && (next.IsA(scanner.KeywordFinal) || next.IsA(scanner.KeywordVar) || next.IsA(scanner.KeywordConst)) {
				} else {
					var context *ModifierContext = func() *ModifierContext {
						_c := NewModifierContext(this)
						_c.ExternalToken = externalToken
						_c.AugmentToken = augmentToken
						_c.LateToken = lateToken
						_c.SetVarFinalOrConst(varFinalOrConst)
						return _c
					}()
					token = context.ParseTopLevelMemberModifiers(token)
					next = nonNull(token.Next)
					abstractToken = context.AbstractToken
					augmentToken = context.AugmentToken
					externalToken = context.ExternalToken
					lateToken = context.LateToken
					varFinalOrConst = context.VarFinalOrConst()
				}
			}
		}
	}
	if lateToken == nil {
		lateToken = skippedNonLateLate
	}
	var beforeType *scanner.Token = token
	if varFinalOrConst != nil && !varFinalOrConst.IsA(scanner.KeywordConst) {
		var afterOuterPattern *scanner.Token = this.SkipOuterPattern(beforeType)
		if afterOuterPattern != nil && (nonNull(afterOuterPattern.Next).IsA(scanner.TokenTypeEq)) {
			this.ReportRecoverableErrorWithEnd(nonNull(beforeType.Next), afterOuterPattern, diag.PatternVariableDeclarationOutsideFunctionOrMethod)
			var syntheticName *scanner.Token = this.Rewriter().InsertSyntheticIdentifier(beforeType, "")
			this.Rewriter().DropRange(syntheticName, nonNull(afterOuterPattern.Next))
			return this.ParseFields(beforeStart, abstractToken, augmentToken, externalToken, nil, nil, lateToken, varFinalOrConst, beforeType, noType, syntheticName, DeclarationKindTopLevel, nil, true)
		}
	}
	var typeInfo TypeInfo = computeType(token, false, true, false)
	token = typeInfo.SkipType(token)
	next = nonNull(token.Next)
	var getOrSet *scanner.Token
	var value *string = next.StringValue()
	if (strEq(value, strp("get"))) || (strEq(value, strp("set"))) {
		if nonNull(next.Next).IsIdentifier() {
			getOrSet = func() *scanner.Token { var _v *scanner.Token = next; token = _v; return _v }()
			next = nonNull(token.Next)
		}
	}
	var nameIsRecovered bool = false
	if typeInfo == noType && varFinalOrConst == nil && this.IsReservedKeyword(nonNull(next.Next)) && this.IndicatesMethodOrField(nonNull(nonNull(next.Next).Next)) {
		typeInfo = computeType(token, true, true, false)
		token = typeInfo.SkipType(token)
		next = nonNull(token.Next)
		nameIsRecovered = true
	}
	if next.Type != scanner.TokenTypeIdentifier {
		value = next.StringValue()
		if (strEq(value, strp("factory"))) || (strEq(value, strp("operator"))) {
			value = nonNull(next.Next).StringValue()
			if getOrSet == nil && !(strEq(value, strp("("))) && !(strEq(value, strp("{"))) && !(strEq(value, strp("<"))) && !(strEq(value, strp("=>"))) && !(strEq(value, strp("="))) && !(strEq(value, strp(";"))) && !(strEq(value, strp(","))) {
				value = next.StringValue()
				if strEq(value, strp("factory")) {
					this.ReportRecoverableError(next, diag.FactoryTopLevelDeclaration)
				} else {
					this.ReportRecoverableError(next, diag.TopLevelOperator)
					if nonNull(next.Next).IsOperator() {
						token = next
						next = nonNull(token.Next)
						if nonNull(next.Next).IsA(scanner.TokenTypeOpenParen) {
							this.Rewriter().InsertSyntheticIdentifier(next, "#synthetic_identifier_"+strconv.Itoa(next.CharOffset()))
						}
					}
				}
				this.Listener.HandleInvalidTopLevelDeclaration(next)
				return next
			}
		} else if !next.IsIdentifier() {
			if next.IsKeyword() {
			} else if token == beforeStart {
				return this.ParseInvalidTopLevelDeclaration(token)
			} else {
				this.InsertSyntheticIdentifier(token, IdentifierContextMethodDeclaration, nil, nil)
				next = nonNull(token.Next)
			}
		}
	}
	if nonNull(next.Next).IsA(scanner.TokenTypeBang) {
		next = nonNull(next.Next)
	}
	next = nonNull(next.Next)
	value = next.StringValue()
	if getOrSet != nil || (strEq(value, strp("("))) || (strEq(value, strp("{"))) || (strEq(value, strp("<"))) || (strEq(value, strp("."))) || (strEq(value, strp("=>"))) {
		if varFinalOrConst != nil {
			if varFinalOrConst.IsA(scanner.KeywordVar) {
				this.ReportRecoverableError(varFinalOrConst, diag.VarReturnType)
			} else {
				this.ReportRecoverableErrorWithToken(varFinalOrConst, diag.ExtraneousModifier)
			}
		} else if lateToken != nil {
			this.ReportRecoverableErrorWithToken(lateToken, diag.ExtraneousModifier)
		}
		if abstractToken != nil {
			this.ReportRecoverableErrorWithToken(abstractToken, diag.ExtraneousModifier)
		}
		return this.ParseTopLevelMethod(beforeStart, augmentToken, externalToken, beforeType, typeInfo, getOrSet, nonNull(token.Next), nameIsRecovered)
	}
	if getOrSet != nil {
		this.ReportRecoverableErrorWithToken(getOrSet, diag.ExtraneousModifier)
	}
	if !this.IsAugmentationsFeatureEnabled && abstractToken != nil {
		this.ReportRecoverableErrorWithToken(abstractToken, diag.ExtraneousModifier)
	}
	return this.ParseFields(beforeStart, abstractToken, augmentToken, externalToken, nil, nil, lateToken, varFinalOrConst, beforeType, typeInfo, nonNull(token.Next), DeclarationKindTopLevel, nil, nameIsRecovered)
}

func (this *Parser) ParseFields(beforeStart *scanner.Token, abstractToken *scanner.Token, augmentToken *scanner.Token, externalToken *scanner.Token, staticToken *scanner.Token, covariantToken *scanner.Token, lateToken *scanner.Token, varFinalOrConst *scanner.Token, beforeType *scanner.Token, typeInfo TypeInfo, name *scanner.Token, kind DeclarationKind, enclosingDeclarationName *string, nameIsRecovered bool) *scanner.Token {
	this.Listener.BeginFields(kind, augmentToken, abstractToken, externalToken, staticToken, covariantToken, lateToken, varFinalOrConst, beforeStart)
	if covariantToken != nil && lateToken == nil {
		if varFinalOrConst != nil && varFinalOrConst.IsA(scanner.KeywordFinal) {
			this.ReportRecoverableError(covariantToken, diag.FinalAndCovariant)
			covariantToken = nil
		}
	}
	if typeInfo == noType {
		if varFinalOrConst == nil {
			this.ReportRecoverableError(name, diag.MissingConstFinalVarOrType)
		}
	} else {
		if varFinalOrConst != nil && varFinalOrConst.IsA(scanner.KeywordVar) {
			this.ReportRecoverableError(varFinalOrConst, diag.TypeAfterVar)
		}
	}
	if abstractToken != nil && externalToken != nil {
		this.ReportRecoverableError(abstractToken, diag.AbstractExternalField)
	}
	var token *scanner.Token = typeInfo.ParseType(beforeType, this)
	var context IdentifierContext = func() IdentifierContext {
		if kind == DeclarationKindTopLevel {
			return IdentifierContextTopLevelVariableDeclaration
		}
		return IdentifierContextFieldDeclaration
	}()
	var firstName *scanner.Token = func() *scanner.Token {
		var _v *scanner.Token = this.EnsureIdentifierPotentiallyRecovered(token, context, nameIsRecovered)
		name = _v
		return _v
	}()
	if covariantToken != nil && lateToken != nil {
		if varFinalOrConst != nil && varFinalOrConst.IsA(scanner.KeywordFinal) {
			var next *scanner.Token = nonNull(name.Next)
			if next.IsA(scanner.TokenTypeEq) {
				this.ReportRecoverableError(covariantToken, diag.FinalAndCovariantLateWithInitializer)
				covariantToken = nil
			}
		}
	}
	var fieldCount int = 1
	token = this.ParseFieldInitializerOpt(name, name, lateToken, abstractToken, augmentToken, externalToken, varFinalOrConst, kind, enclosingDeclarationName)
	for nonNull(token.Next).IsA(scanner.TokenTypeComma) {
		name = this.EnsureIdentifier(nonNull(token.Next), context)
		token = this.ParseFieldInitializerOpt(name, name, lateToken, abstractToken, augmentToken, externalToken, varFinalOrConst, kind, enclosingDeclarationName)
		fieldCount++
	}
	var semicolon *scanner.Token = nonNull(token.Next)
	if semicolon.IsA(scanner.TokenTypeSemicolon) {
		token = semicolon
	} else {
		token = this.EnsureSemicolon(token)
	}
	switch kind {
	case DeclarationKindTopLevel:
		break
	case DeclarationKindClass, DeclarationKindMixin, DeclarationKindEnum:
		break
	case DeclarationKindExtension:
		if abstractToken != nil {
			this.ReportRecoverableError(firstName, diag.AbstractExtensionField)
		}
		if staticToken == nil && externalToken == nil {
			this.ReportRecoverableError(firstName, diag.ExtensionDeclaresInstanceField)
		}
		break
	case DeclarationKindExtensionType:
		if staticToken == nil && externalToken == nil {
			this.ReportRecoverableError(firstName, diag.ExtensionTypeDeclaresInstanceField)
		}
		break
	}
	if kind == DeclarationKindTopLevel {
		this.Listener.EndTopLevelFields(augmentToken, abstractToken, externalToken, staticToken, covariantToken, lateToken, varFinalOrConst, fieldCount, nonNull(beforeStart.Next), token)
	} else {
		this.Listener.EndFields(kind, abstractToken, augmentToken, externalToken, staticToken, covariantToken, lateToken, varFinalOrConst, fieldCount, nonNull(beforeStart.Next), token)
	}
	return token
}

func (this *Parser) ParseTopLevelMethod(beforeStart *scanner.Token, augmentToken *scanner.Token, externalToken *scanner.Token, beforeType *scanner.Token, typeInfo TypeInfo, getOrSet *scanner.Token, name *scanner.Token, nameIsRecovered bool) *scanner.Token {
	this.Listener.BeginTopLevelMethod(beforeStart, augmentToken, externalToken)
	var token *scanner.Token = typeInfo.ParseType(beforeType, this)
	name = this.EnsureIdentifierPotentiallyRecovered(func() *scanner.Token {
		if _v := getOrSet; _v != nil {
			return _v
		}
		return token
	}(), IdentifierContextTopLevelFunctionDeclaration, nameIsRecovered)
	var isGetter bool = false
	if getOrSet == nil {
		token = this.ParseMethodTypeVar(name)
	} else {
		isGetter = getOrSet.IsA(scanner.KeywordGet)
		token = name
		this.Listener.HandleNoTypeVariables(nonNull(token.Next))
	}
	token = this.ParseGetterOrFormalParameters(token, name, isGetter, MemberKindTopLevelMethod)
	var savedAsyncModifier AsyncModifier = this.AsyncState
	var asyncToken *scanner.Token = nonNull(token.Next)
	token = this.ParseAsyncModifierOpt(token)
	if getOrSet != nil && !this.InPlainSync() && getOrSet.IsA(scanner.KeywordSet) {
		this.ReportRecoverableError(asyncToken, diag.SetterNotSync)
	}
	var isExternal bool = externalToken != nil
	if isExternal && !nonNull(token.Next).IsA(scanner.TokenTypeSemicolon) {
		this.ReportRecoverableError(externalToken, diag.ExternalMethodWithBody)
	}
	token = this.parseDeclarationBody(token, isExternal || this.IsAugmentationsFeatureEnabled, false)
	this.AsyncState = savedAsyncModifier
	this.Listener.EndTopLevelMethod(nonNull(beforeStart.Next), getOrSet, token)
	return token
}

func (this *Parser) ParseMethodTypeVar(name *scanner.Token) *scanner.Token {
	if nonNull(name.Next).IsA(scanner.TokenTypeBang) {
		name = nonNull(name.Next)
		this.ReportRecoverableErrorWithToken(name, diag.UnexpectedToken)
	}
	if !nonNull(name.Next).IsA(scanner.TokenTypeLt) {
		return noTypeParamOrArg.ParseVariables(name, this)
	}
	var typeVar TypeParamOrArgInfo = computeTypeParamOrArg(name, true, false)
	var token *scanner.Token = typeVar.ParseVariables(name, this)
	if nonNull(token.Next).IsA(scanner.TokenTypeEq) {
		token = nonNull(token.Next)
		this.ReportRecoverableErrorWithToken(token, diag.UnexpectedToken)
	}
	return token
}

func (this *Parser) ParseFieldInitializerOpt(token *scanner.Token, name *scanner.Token, lateToken *scanner.Token, abstractToken *scanner.Token, augmentToken *scanner.Token, externalToken *scanner.Token, varFinalOrConst *scanner.Token, kind DeclarationKind, enclosingDeclarationName *string) *scanner.Token {
	if strEq(strp(name.Lexeme()), enclosingDeclarationName) {
		this.ReportRecoverableError(name, diag.MemberWithSameNameAsClass)
	}
	var next *scanner.Token = nonNull(token.Next)
	if next.IsA(scanner.TokenTypeEq) {
		var assignment *scanner.Token = next
		this.Listener.BeginFieldInitializer(next)
		token = this.ParseExpression(next)
		this.Listener.EndFieldInitializer(assignment, token)
	} else {
		if varFinalOrConst != nil && !name.IsSynthetic() {
			if varFinalOrConst.IsA(scanner.KeywordConst) {
				this.ReportRecoverableError(name, diag.ConstFieldWithoutInitializer.WithArguments(name.Lexeme()))
			} else if kind == DeclarationKindTopLevel && varFinalOrConst.IsA(scanner.KeywordFinal) && lateToken == nil && abstractToken == nil && externalToken == nil {
				this.ReportRecoverableError(name, diag.FinalFieldWithoutInitializer.WithArguments(name.Lexeme()))
			}
		}
		this.Listener.HandleNoFieldInitializer(nonNull(token.Next))
	}
	return token
}

func (this *Parser) ParseInitializersOpt(token *scanner.Token) *scanner.Token {
	if nonNull(token.Next).IsA(scanner.TokenTypeColon) {
		return this.ParseInitializers(nonNull(token.Next))
	} else {
		this.Listener.HandleNoInitializers()
		return token
	}
}

func (this *Parser) ParseInitializers(token *scanner.Token) *scanner.Token {
	var begin *scanner.Token = token
	this.Listener.BeginInitializers(begin)
	var count int = 0
	var old bool = this.MayParseFunctionExpressions
	this.MayParseFunctionExpressions = false
	var next *scanner.Token = begin
	for {
		token = this.ParseInitializer(next)
		count++
		next = nonNull(token.Next)
		if !next.IsA(scanner.TokenTypeComma) {
			if next.IsA(scanner.KeywordAssert) {
				next = nonNull(next.Next)
				if !next.IsA(scanner.TokenTypeOpenParen) {
					break
				}
			} else if next.IsA(scanner.KeywordThis) || next.IsA(scanner.KeywordSuper) {
				next = nonNull(next.Next)
				if !next.IsA(scanner.TokenTypeOpenParen) && !next.IsA(scanner.TokenTypePeriod) {
					break
				}
			} else if next.IsIdentifier() {
				next = nonNull(next.Next)
				if !next.IsA(scanner.TokenTypeEq) {
					break
				}
			} else {
				break
			}
			this.ReportRecoverableError(token, diag.ExpectedAfterButGot.WithArguments(","))
			next = this.Rewriter().InsertSyntheticToken(token, scanner.TokenTypeComma)
		}
	}
	this.MayParseFunctionExpressions = old
	this.Listener.EndInitializers(count, begin, token)
	return token
}

func (this *Parser) ParseInitializer(token *scanner.Token) *scanner.Token {
	var next *scanner.Token = nonNull(token.Next)
	this.Listener.BeginInitializer(next)
	var beforeExpression *scanner.Token = token
	if next.IsA(scanner.KeywordAssert) {
		token = this.ParseAssert(token, AssertInitializer)
		this.Listener.EndInitializer(token)
		return token
	} else if next.IsA(scanner.KeywordSuper) {
		return this.ParseSuperInitializerExpression(token)
	} else if next.IsA(scanner.KeywordThis) {
		token = next
		next = nonNull(token.Next)
		if next.IsA(scanner.TokenTypePeriod) {
			token = next
			var afterIdentifier *scanner.Token = nonNull(token.Next).Next
			if afterIdentifier != nil && afterIdentifier.IsA(scanner.TokenTypeOpenParen) {
				this.tryRewriteNewToIdentifier(token, IdentifierContextFieldInitializer)
			}
			next = nonNull(token.Next)
			if next.IsIdentifier() {
				token = next
			} else {
				token = this.InsertSyntheticIdentifier(token, IdentifierContextFieldInitializer, nil, nil)
			}
			next = nonNull(token.Next)
			if next.IsA(scanner.TokenTypeEq) {
				return this.ParseInitializerExpressionRest(beforeExpression)
			}
		}
		if next.IsA(scanner.TokenTypeOpenParen) {
			token = this.ParseInitializerExpressionRest(beforeExpression)
			next = nonNull(token.Next)
			if next.IsA(scanner.TokenTypeOpenCurlyBracket) || next.IsA(scanner.TokenTypeFunction) {
				this.ReportRecoverableError(next, diag.RedirectingConstructorWithBody)
			}
			return token
		}
		if token.IsA(scanner.KeywordThis) {
			this.ReportRecoverableError(next, diag.ExpectedButGot.WithArguments("."))
			this.Rewriter().InsertSyntheticToken(token, scanner.TokenTypePeriod)
			token = this.Rewriter().InsertSyntheticIdentifier(nonNull(token.Next), "")
			next = nonNull(token.Next)
		}
	} else if next.IsIdentifier() {
		var next2 *scanner.Token = nonNull(next.Next)
		if next2.IsA(scanner.TokenTypeEq) {
			return this.ParseInitializerExpressionRest(token)
		}
		if !next2.IsOperator() && !next2.IsA(scanner.TokenTypePeriod) {
			token = this.Rewriter().InsertSyntheticToken(next, scanner.TokenTypeEq)
			token = this.InsertSyntheticIdentifier(token, IdentifierContextExpression, diag.MissingAssignmentInInitializer, next)
			return this.ParseInitializerExpressionRest(beforeExpression)
		}
	} else {
		token = this.InsertSyntheticIdentifier(token, IdentifierContextFieldInitializer, diag.ExpectedAnInitializer, token)
		token = this.Rewriter().InsertSyntheticToken(token, scanner.TokenTypeEq)
		token = this.Rewriter().InsertSyntheticIdentifier(token, "")
		return this.ParseInitializerExpressionRest(beforeExpression)
	}
	token = this.InsertSyntheticIdentifier(beforeExpression, IdentifierContextFieldInitializer, diag.MissingAssignmentInInitializer, nil)
	this.Rewriter().InsertSyntheticToken(token, scanner.TokenTypeEq)
	return this.ParseInitializerExpressionRest(beforeExpression)
}

func (this *Parser) ParseNativeClause(token *scanner.Token) *scanner.Token {
	var nativeToken *scanner.Token = func() *scanner.Token { var _v *scanner.Token = nonNull(token.Next); token = _v; return _v }()
	var hasName bool = false
	if nonNull(token.Next).Kind() == scanner.STRING_TOKEN {
		hasName = true
		token = this.ParseLiteralString(token)
	}
	this.Listener.HandleNativeClause(nativeToken, hasName)
	this.ReportRecoverableError(nativeToken, diag.NativeClauseShouldBeAnnotation)
	return token
}

func (this *Parser) ParseClassMember(token *scanner.Token, className *string) *scanner.Token {
	return nonNull(this.ParseClassOrMixinOrExtensionOrEnumMemberImpl(this.SyntheticPreviousToken(token), DeclarationKindClass, className).Next)
}

func (this *Parser) ParseMixinMember(token *scanner.Token, mixinName string) *scanner.Token {
	return nonNull(this.ParseClassOrMixinOrExtensionOrEnumMemberImpl(this.SyntheticPreviousToken(token), DeclarationKindMixin, ptr(mixinName)).Next)
}

func (this *Parser) ParseExtensionMember(token *scanner.Token, extensionName string) *scanner.Token {
	return nonNull(this.ParseClassOrMixinOrExtensionOrEnumMemberImpl(this.SyntheticPreviousToken(token), DeclarationKindExtension, ptr(extensionName)).Next)
}

func (this *Parser) IndicatesMethodOrField(token *scanner.Token) bool {
	var value *string = token.StringValue()
	if (strEq(value, strp(";"))) || (strEq(value, strp("="))) || (strEq(value, strp("("))) || (strEq(value, strp("{"))) || (strEq(value, strp("=>"))) || (strEq(value, strp("<"))) {
		return true
	}
	return false
}

func (this *Parser) ParseClassOrMixinOrExtensionOrEnumMemberImpl(token *scanner.Token, kind DeclarationKind, enclosingDeclarationName *string) *scanner.Token {
	var beforeStart *scanner.Token = func() *scanner.Token { var _v *scanner.Token = this.ParseMetadataStar(token); token = _v; return _v }()
	var skippedNonLateLate *scanner.Token
	var covariantToken *scanner.Token
	var abstractToken *scanner.Token
	var augmentToken *scanner.Token
	var externalToken *scanner.Token
	var lateToken *scanner.Token
	var staticToken *scanner.Token
	var varFinalOrConst *scanner.Token
	var next *scanner.Token = nonNull(token.Next)
	if isModifier(next) {
		if next.IsA(scanner.KeywordExternal) {
			externalToken = func() *scanner.Token { var _v *scanner.Token = next; token = _v; return _v }()
			next = nonNull(token.Next)
		} else if next.IsA(scanner.KeywordAugment) {
			augmentToken = func() *scanner.Token { var _v *scanner.Token = next; token = _v; return _v }()
			next = nonNull(token.Next)
		} else if next.IsA(scanner.KeywordAbstract) {
			abstractToken = func() *scanner.Token { var _v *scanner.Token = next; token = _v; return _v }()
			next = nonNull(token.Next)
		}
		if isModifier(next) {
			if next.IsA(scanner.KeywordStatic) && abstractToken == nil {
				staticToken = func() *scanner.Token { var _v *scanner.Token = next; token = _v; return _v }()
				next = nonNull(token.Next)
			} else if next.IsA(scanner.KeywordCovariant) {
				covariantToken = func() *scanner.Token { var _v *scanner.Token = next; token = _v; return _v }()
				next = nonNull(token.Next)
			}
			if isModifier(next) {
				if next.IsA(scanner.KeywordFinal) {
					varFinalOrConst = func() *scanner.Token { var _v *scanner.Token = next; token = _v; return _v }()
					next = nonNull(token.Next)
				} else if next.IsA(scanner.KeywordVar) {
					varFinalOrConst = func() *scanner.Token { var _v *scanner.Token = next; token = _v; return _v }()
					next = nonNull(token.Next)
				} else if next.IsA(scanner.KeywordConst) && covariantToken == nil {
					varFinalOrConst = func() *scanner.Token { var _v *scanner.Token = next; token = _v; return _v }()
					next = nonNull(token.Next)
				} else if next.IsA(scanner.KeywordLate) {
					lateToken = func() *scanner.Token { var _v *scanner.Token = next; token = _v; return _v }()
					next = nonNull(token.Next)
					if isModifier(next) && next.IsA(scanner.KeywordFinal) {
						varFinalOrConst = func() *scanner.Token { var _v *scanner.Token = next; token = _v; return _v }()
						next = nonNull(token.Next)
					}
				}
				if isModifier(next) {
					var context *ModifierContext = func() *ModifierContext {
						_c := NewModifierContext(this)
						_c.CovariantToken = covariantToken
						_c.AugmentToken = augmentToken
						_c.ExternalToken = externalToken
						_c.LateToken = lateToken
						_c.StaticToken = staticToken
						_c.SetVarFinalOrConst(varFinalOrConst)
						_c.AbstractToken = abstractToken
						return _c
					}()
					token = context.ParseClassMemberModifiers(token)
					next = nonNull(token.Next)
					covariantToken = context.CovariantToken
					externalToken = context.ExternalToken
					lateToken = context.LateToken
					staticToken = context.StaticToken
					varFinalOrConst = context.VarFinalOrConst()
					abstractToken = context.AbstractToken
				}
			}
		}
	}
	if lateToken == nil {
		lateToken = skippedNonLateLate
	}
	this.Listener.BeginMember()
	var beforeType *scanner.Token = token
	if varFinalOrConst != nil && !varFinalOrConst.IsA(scanner.KeywordConst) {
		var afterOuterPattern *scanner.Token = this.SkipOuterPattern(beforeType)
		if afterOuterPattern != nil && (nonNull(afterOuterPattern.Next).IsA(scanner.TokenTypeEq)) {
			this.ReportRecoverableErrorWithEnd(nonNull(beforeType.Next), afterOuterPattern, diag.PatternVariableDeclarationOutsideFunctionOrMethod)
			var syntheticName *scanner.Token = this.Rewriter().InsertSyntheticIdentifier(beforeType, "")
			this.Rewriter().DropRange(syntheticName, nonNull(afterOuterPattern.Next))
			token = this.ParseFields(beforeStart, abstractToken, augmentToken, externalToken, staticToken, covariantToken, lateToken, varFinalOrConst, beforeType, noType, syntheticName, kind, enclosingDeclarationName, true)
			this.Listener.EndMember()
			return token
		}
	}
	var typeInfo TypeInfo = computeType(token, false, true, false)
	token = typeInfo.SkipType(token)
	next = nonNull(token.Next)
	var newToken *scanner.Token
	var getOrSet *scanner.Token
	var nameIsRecovered bool = false
	if next.IsA(scanner.KeywordNew) {
		newToken = next
		if !this.IsPrimaryConstructorsFeatureEnabled {
			this.ReportExperimentNotEnabled(ExperimentalFlagPrimaryConstructors, newToken, newToken)
		}
	} else if next.Type != scanner.TokenTypeIdentifier {
		var value *string = next.StringValue()
		if (strEq(value, strp("get"))) || (strEq(value, strp("set"))) {
			if nonNull(next.Next).IsIdentifier() {
				getOrSet = func() *scanner.Token { var _v *scanner.Token = next; token = _v; return _v }()
				next = nonNull(token.Next)
			} else if this.IsReservedKeyword(nonNull(next.Next)) && this.IndicatesMethodOrField(nonNull(nonNull(next.Next).Next)) {
				getOrSet = func() *scanner.Token { var _v *scanner.Token = next; token = _v; return _v }()
				next = nonNull(token.Next)
				nameIsRecovered = true
			}
		} else if strEq(value, strp("factory")) {
			var next2 *scanner.Token = nonNull(next.Next)
			if next2.IsIdentifier() || next2.IsModifier() || next2.IsA(scanner.KeywordNew) {
				if beforeType != token {
					this.ReportRecoverableError(token, diag.TypeBeforeFactory)
				}
				if abstractToken != nil {
					this.ReportRecoverableError(abstractToken, diag.AbstractClassMember)
				}
				token = this.ParseFactoryMethod(token, kind, beforeStart, augmentToken, externalToken, func() *scanner.Token {
					if _v := staticToken; _v != nil {
						return _v
					}
					return covariantToken
				}(), varFinalOrConst, true)
				this.Listener.EndMember()
				return token
			} else if this.IsPrimaryConstructorsFeatureEnabled && next2.IsA(scanner.TokenTypeOpenParen) {
				if typeInfo == noType && covariantToken == nil && lateToken == nil && staticToken == nil && (varFinalOrConst == nil || varFinalOrConst.IsA(scanner.KeywordConst)) && abstractToken == nil {
					token = this.ParseFactoryMethod(token, kind, beforeStart, augmentToken, externalToken, func() *scanner.Token {
						if _v := staticToken; _v != nil {
							return _v
						}
						return covariantToken
					}(), varFinalOrConst, false)
					this.Listener.EndMember()
					return token
				}
			}
		} else if strEq(value, strp("operator")) {
			var next2 *scanner.Token = nonNull(next.Next)
			var typeParam TypeParamOrArgInfo = computeTypeParamOrArg(next, false, false)
			if next2.IsUserDefinableOperator() && typeParam == noTypeParamOrArg {
				token = this.ParseMethod(beforeStart, abstractToken, augmentToken, externalToken, staticToken, covariantToken, lateToken, varFinalOrConst, beforeType, typeInfo, getOrSet, newToken, nonNull(token.Next), kind, enclosingDeclarationName, nameIsRecovered)
				this.Listener.EndMember()
				return token
			} else if next2.IsA(scanner.TokenTypeEqEqEq) || next2.IsA(scanner.TokenTypeBangEqEq) || (next2.IsOperator() && !next2.IsA(scanner.TokenTypeEq) && !next2.IsA(scanner.TokenTypeLt)) {
				return this.ParseInvalidOperatorDeclaration(beforeStart, abstractToken, augmentToken, externalToken, staticToken, covariantToken, lateToken, varFinalOrConst, beforeType, kind, enclosingDeclarationName)
			} else if this.IsUnaryMinus(next2) {
				token = this.ParseMethod(beforeStart, abstractToken, augmentToken, externalToken, staticToken, covariantToken, lateToken, varFinalOrConst, beforeType, typeInfo, getOrSet, newToken, nonNull(token.Next), kind, enclosingDeclarationName, nameIsRecovered)
				this.Listener.EndMember()
				return token
			}
		} else if strEq(value, strp("this")) {
			var next2 *scanner.Token = nonNull(next.Next)
			if next2.IsA(scanner.TokenTypeColon) || next2.IsA(scanner.TokenTypeSemicolon) || next2.IsA(scanner.TokenTypeOpenCurlyBracket) || next2.IsA(scanner.TokenTypeFunction) || next2.IsA(scanner.KeywordAsync) || next2.IsA(scanner.KeywordSync) {
				if !this.IsPrimaryConstructorsFeatureEnabled {
					this.ReportExperimentNotEnabled(ExperimentalFlagPrimaryConstructors, next, next)
				}
				if varFinalOrConst != nil {
					this.ReportRecoverableErrorWithToken(varFinalOrConst, diag.ExtraneousModifier)
				}
				if externalToken != nil {
					this.ReportRecoverableErrorWithToken(externalToken, diag.ExtraneousModifier)
				}
				if staticToken != nil {
					this.ReportRecoverableErrorWithToken(staticToken, diag.ExtraneousModifier)
				}
				if covariantToken != nil {
					this.ReportRecoverableErrorWithToken(covariantToken, diag.ExtraneousModifier)
				}
				if lateToken != nil {
					this.ReportRecoverableErrorWithToken(lateToken, diag.ExtraneousModifier)
				}
				token = this.ParsePrimaryConstructorBody(next)
				this.Listener.EndMember()
				return token
			}
		} else if !next.IsIdentifier() || ((strEq(value, strp("typedef"))) && token == beforeStart && nonNull(next.Next).IsIdentifier()) {
			if abstractToken != nil {
				this.ReportRecoverableError(abstractToken, diag.AbstractClassMember)
			}
			return this.RecoverFromInvalidMember(token, beforeStart, abstractToken, augmentToken, externalToken, staticToken, covariantToken, lateToken, varFinalOrConst, beforeType, typeInfo, getOrSet, newToken, kind, enclosingDeclarationName)
		}
	} else if typeInfo == noType && varFinalOrConst == nil {
		var next2 *scanner.Token = nonNull(next.Next)
		if next2.IsUserDefinableOperator() && next2.EndGroup() == nil {
			var value *string = nonNull(next2.Next).StringValue()
			if (strEq(value, strp("("))) || (strEq(value, strp("{"))) || (strEq(value, strp("=>"))) {
				return this.ParseInvalidOperatorDeclaration(beforeStart, abstractToken, augmentToken, externalToken, staticToken, covariantToken, lateToken, varFinalOrConst, beforeType, kind, enclosingDeclarationName)
			}
		} else if this.IsReservedKeyword(next2) && this.IndicatesMethodOrField(nonNull(next2.Next)) {
			typeInfo = computeType(token, true, true, false)
			token = typeInfo.SkipType(token)
			next = nonNull(token.Next)
			nameIsRecovered = true
		}
	}
	next = nonNull(next.Next)
	var value *string = next.StringValue()
	if getOrSet != nil || newToken != nil || (strEq(value, strp("("))) || (strEq(value, strp("{"))) || (strEq(value, strp("<"))) || (strEq(value, strp("."))) || (strEq(value, strp("=>"))) {
		token = this.ParseMethod(beforeStart, abstractToken, augmentToken, externalToken, staticToken, covariantToken, lateToken, varFinalOrConst, beforeType, typeInfo, getOrSet, newToken, nonNull(token.Next), kind, enclosingDeclarationName, nameIsRecovered)
	} else {
		if getOrSet != nil {
			this.ReportRecoverableErrorWithToken(getOrSet, diag.ExtraneousModifier)
		}
		token = this.ParseFields(beforeStart, abstractToken, augmentToken, externalToken, staticToken, covariantToken, lateToken, varFinalOrConst, beforeType, typeInfo, nonNull(token.Next), kind, enclosingDeclarationName, nameIsRecovered)
	}
	this.Listener.EndMember()
	return token
}

func (this *Parser) isConstructor(name *scanner.Token, getOrSet *scanner.Token, newToken *scanner.Token, enclosingDeclarationName *string, isOperator bool) bool {
	if newToken != nil {
		return true
	}
	var afterName *scanner.Token
	if name.IsKeywordOrIdentifier() {
		afterName = nonNull(name.Next)
	} else {
		afterName = name
	}
	if afterName.IsA(scanner.TokenTypePeriod) {
		return true
	}
	if isOperator {
		if afterName.IsOperator() {
			afterName = nonNull(afterName.Next)
		} else if this.IsUnaryMinus(afterName) {
			afterName = nonNull(nonNull(afterName.Next).Next)
		}
	}
	if afterName.IsA(scanner.TokenTypeBang) {
		afterName = nonNull(afterName.Next)
	}
	if afterName.IsA(scanner.TokenTypeLt) {
		if afterName.EndGroup() != nil {
			afterName = nonNull(nonNull(afterName.EndGroup()).Next)
			if afterName.IsA(scanner.TokenTypeEq) {
				afterName = nonNull(afterName.Next)
			}
		}
	}
	if afterName.IsA(scanner.TokenTypeOpenParen) {
		var afterParen *scanner.Token = nonNull(nonNull(afterName.EndGroup()).Next)
		if afterParen.IsA(scanner.TokenTypeColon) {
			return true
		}
	} else if afterName.IsA(scanner.TokenTypeColon) {
		return true
	}
	if getOrSet != nil {
		return false
	}
	if strEq(strp(name.Lexeme()), enclosingDeclarationName) {
		return true
	}
	return false
}

func (this *Parser) ParseMethod(beforeStart *scanner.Token, abstractToken *scanner.Token, augmentToken *scanner.Token, externalToken *scanner.Token, staticToken *scanner.Token, covariantToken *scanner.Token, lateToken *scanner.Token, varFinalOrConst *scanner.Token, beforeType *scanner.Token, typeInfo TypeInfo, getOrSet *scanner.Token, newToken *scanner.Token, name *scanner.Token, kind DeclarationKind, enclosingDeclarationName *string, nameIsRecovered bool) *scanner.Token {
	if abstractToken != nil {
		this.ReportRecoverableError(abstractToken, diag.AbstractClassMember)
	}
	if lateToken != nil {
		this.ReportRecoverableErrorWithToken(lateToken, diag.ExtraneousModifier)
	}
	var isOperator bool = false
	if getOrSet == nil && name.IsA(scanner.KeywordOperator) {
		var operator *scanner.Token = nonNull(name.Next)
		if operator.IsOperator() || operator.Kind() == scanner.EQ_EQ_EQ_TOKEN || operator.Kind() == scanner.BANG_EQ_EQ_TOKEN || this.IsUnaryMinus(operator) {
			isOperator = true
			if operator.IsA(scanner.TokenTypeGtGt) && nonNull(operator.Next).IsA(scanner.TokenTypeGt) && operator.CharEnd() == nonNull(operator.Next).CharOffset() {
				this.ReportExperimentNotEnabled(ExperimentalFlagTripleShift, operator, nonNull(operator.Next))
				operator = this.Rewriter().ReplaceNextTokensWithSyntheticToken(name, 2, scanner.TokenTypeGtGtGt)
			}
		}
	}
	var isConstructor bool = this.isConstructor(name, getOrSet, newToken, enclosingDeclarationName, isOperator)
	if staticToken != nil {
		if isOperator {
			this.ReportRecoverableError(staticToken, diag.StaticOperator)
			staticToken = nil
		}
	} else if covariantToken != nil {
		if getOrSet == nil || getOrSet.IsA(scanner.KeywordGet) {
			this.ReportRecoverableError(covariantToken, diag.CovariantMember)
			covariantToken = nil
		}
	}
	if varFinalOrConst != nil {
		if varFinalOrConst.IsA(scanner.KeywordConst) {
			if getOrSet != nil {
				this.ReportRecoverableErrorWithToken(varFinalOrConst, diag.ExtraneousModifier)
				varFinalOrConst = nil
			}
		} else if varFinalOrConst.IsA(scanner.KeywordVar) {
			this.ReportRecoverableError(varFinalOrConst, diag.VarReturnType)
			varFinalOrConst = nil
		} else {
			this.ReportRecoverableErrorWithToken(varFinalOrConst, diag.ExtraneousModifier)
			varFinalOrConst = nil
		}
	}
	if isConstructor {
		this.Listener.BeginConstructor(kind, augmentToken, externalToken, staticToken, covariantToken, varFinalOrConst, getOrSet, newToken, name, enclosingDeclarationName)
	} else {
		this.Listener.BeginMethod(kind, augmentToken, externalToken, staticToken, covariantToken, varFinalOrConst, getOrSet, name, enclosingDeclarationName)
	}
	var token *scanner.Token = typeInfo.ParseType(beforeType, this)
	token = func() *scanner.Token {
		if _v := getOrSet; _v != nil {
			return _v
		}
		return token
	}()
	var hasQualifiedName bool = false
	if isOperator {
		token = this.ParseOperatorName(token)
	} else if newToken != nil {
		token = nonNull(token.Next)
		if nonNull(token.Next).IsIdentifier() {
			var identifier *scanner.Token = func() *scanner.Token { var _v *scanner.Token = nonNull(token.Next); token = _v; return _v }()
			this.Listener.HandleIdentifier(identifier, IdentifierContextMethodDeclaration)
			var qualified *scanner.Token = this.ParseQualifiedRestOpt(token, IdentifierContextMethodDeclarationContinuation)
			if token != qualified {
				hasQualifiedName = true
				this.ReportRecoverableError(token, diag.NewConstructorQualifiedName)
			}
			token = qualified
		} else if nonNull(token.Next).IsA(scanner.KeywordNew) {
			var identifier *scanner.Token = func() *scanner.Token { var _v *scanner.Token = nonNull(token.Next); token = _v; return _v }()
			this.ReportRecoverableError(identifier, diag.NewConstructorNewName)
			this.Listener.HandleIdentifier(identifier, IdentifierContextMethodDeclaration)
		} else if nonNull(token.Next).IsA(scanner.TokenTypePeriod) && nonNull(nonNull(token.Next).Next).IsIdentifier() {
			var dot *scanner.Token = nonNull(token.Next)
			this.ReportRecoverableError(dot, diag.NewConstructorDotName)
			var identifier *scanner.Token = func() *scanner.Token { var _v *scanner.Token = nonNull(dot.Next); token = _v; return _v }()
			this.Listener.HandleIdentifier(identifier, IdentifierContextMethodDeclaration)
			var qualified *scanner.Token = this.ParseQualifiedRestOpt(token, IdentifierContextMethodDeclarationContinuation)
			if token != qualified {
				hasQualifiedName = true
				this.ReportRecoverableError(token, diag.NewConstructorQualifiedName)
			}
			token = qualified
		} else {
			this.Listener.HandleNoIdentifier(token, IdentifierContextMethodDeclaration)
		}
	} else {
		token = this.EnsureIdentifierPotentiallyRecovered(token, IdentifierContextMethodDeclaration, nameIsRecovered)
		var qualified *scanner.Token = this.ParseQualifiedRestOpt(token, IdentifierContextMethodDeclarationContinuation)
		if token != qualified {
			hasQualifiedName = true
		}
		token = qualified
	}
	var isConsideredGetter bool = false
	if getOrSet == nil {
		token = this.ParseMethodTypeVar(token)
	} else {
		isConsideredGetter = getOrSet.IsA(scanner.KeywordGet)
		this.Listener.HandleNoTypeVariables(nonNull(token.Next))
		if hasQualifiedName {
			isConsideredGetter = false
		} else if isConsideredGetter && nonNull(token.Next).IsA(scanner.TokenTypeColon) {
			isConsideredGetter = false
		} else if isConsideredGetter && strEq(strp(name.Lexeme()), enclosingDeclarationName) {
		}
	}
	var memberKind MemberKind
	switch kind {
	case DeclarationKindTopLevel, DeclarationKindClass, DeclarationKindMixin, DeclarationKindEnum:
		memberKind = func() MemberKind {
			if staticToken != nil {
				return MemberKindStaticMethod
			}
			return MemberKindNonStaticMethod
		}()
	case DeclarationKindExtension:
		memberKind = func() MemberKind {
			if staticToken != nil {
				return MemberKindExtensionStaticMethod
			}
			return MemberKindExtensionNonStaticMethod
		}()
	case DeclarationKindExtensionType:
		memberKind = func() MemberKind {
			if staticToken != nil {
				return MemberKindExtensionTypeStaticMethod
			}
			return MemberKindExtensionTypeNonStaticMethod
		}()
	}
	var beforeParam *scanner.Token = token
	var beforeInitializers *scanner.Token = this.ParseGetterOrFormalParameters(token, name, isConsideredGetter, memberKind)
	token = this.ParseInitializersOpt(beforeInitializers)
	if token == beforeInitializers {
		beforeInitializers = nil
	}
	var savedAsyncModifier AsyncModifier = this.AsyncState
	var asyncToken *scanner.Token = nonNull(token.Next)
	token = this.ParseAsyncModifierOpt(token)
	if getOrSet != nil && !this.InPlainSync() && getOrSet.IsA(scanner.KeywordSet) {
		this.ReportRecoverableError(asyncToken, diag.SetterNotSync)
	}
	var bodyStart *scanner.Token = nonNull(token.Next)
	if externalToken != nil {
		if !bodyStart.IsA(scanner.TokenTypeSemicolon) {
			this.ReportRecoverableError(bodyStart, diag.ExternalMethodWithBody)
		}
	}
	if bodyStart.IsA(scanner.TokenTypeEq) {
		this.ReportRecoverableError(bodyStart, diag.RedirectionInNonFactory)
		token = this.ParseRedirectingFactoryBody(token)
	} else {
		token = this.parseDeclarationBody(token, (staticToken == nil || externalToken != nil || this.IsAugmentationsFeatureEnabled) && this.InPlainSync(), !isConstructor)
	}
	this.AsyncState = savedAsyncModifier
	if isConstructor {
		if newToken == nil && !strEq(strp(name.Lexeme()), enclosingDeclarationName) {
			this.ReportRecoverableError(name, diag.ConstructorWithWrongName)
		}
		if staticToken != nil {
			this.ReportRecoverableError(staticToken, diag.StaticConstructor)
		}
		if getOrSet != nil {
			if getOrSet.IsA(scanner.KeywordGet) {
				this.ReportRecoverableError(getOrSet, diag.GetterConstructor)
			} else {
				this.ReportRecoverableError(getOrSet, diag.SetterConstructor)
			}
		}
		if typeInfo != noType {
			this.ReportRecoverableError(nonNull(beforeType.Next), diag.ConstructorWithReturnType)
		}
		if beforeInitializers != nil && externalToken != nil {
			this.ReportRecoverableError(nonNull(beforeInitializers.Next), diag.ExternalConstructorWithInitializer)
		}
		switch kind {
		case DeclarationKindMixin:
			this.ReportRecoverableError(name, diag.MixinDeclaresConstructor)
			break
		case DeclarationKindExtension:
			this.ReportRecoverableError(name, diag.ExtensionDeclaresConstructor)
			break
		case DeclarationKindClass, DeclarationKindExtensionType, DeclarationKindEnum:
			break
		case DeclarationKindTopLevel:
			panic("Internal error: TopLevel constructor.")
		}
		this.Listener.EndConstructor(kind, nonNull(beforeStart.Next), newToken, nonNull(beforeParam.Next), func() *scanner.Token {
			if _t := beforeInitializers; _t != nil {
				return _t.Next
			}
			return nil
		}(), token)
	} else {
		if strEq(strp(name.Lexeme()), enclosingDeclarationName) && getOrSet != nil {
			this.ReportRecoverableError(name, diag.MemberWithSameNameAsClass)
		}
		if varFinalOrConst != nil {
			this.ReportRecoverableError(varFinalOrConst, diag.ConstMethod)
		}
		switch kind {
		case DeclarationKindClass, DeclarationKindMixin, DeclarationKindEnum:
			break
		case DeclarationKindExtension:
			if bodyStart.IsA(scanner.TokenTypeSemicolon) && externalToken == nil {
				this.ReportRecoverableError(func() *scanner.Token {
					if isOperator {
						return nonNull(name.Next)
					}
					return name
				}(), diag.ExtensionDeclaresAbstractMember)
			}
			break
		case DeclarationKindExtensionType:
			if bodyStart.IsA(scanner.TokenTypeSemicolon) && externalToken == nil {
				this.ReportRecoverableError(func() *scanner.Token {
					if isOperator {
						return nonNull(name.Next)
					}
					return name
				}(), diag.ExtensionTypeDeclaresAbstractMember)
			}
			break
		case DeclarationKindTopLevel:
			panic("Internal error: TopLevel method.")
		}
		this.Listener.EndMethod(kind, getOrSet, nonNull(beforeStart.Next), nonNull(beforeParam.Next), func() *scanner.Token {
			if _t := beforeInitializers; _t != nil {
				return _t.Next
			}
			return nil
		}(), token)
	}
	return token
}

func (this *Parser) ParseFactoryMethod(token *scanner.Token, kind DeclarationKind, beforeStart *scanner.Token, augmentToken *scanner.Token, externalToken *scanner.Token, staticOrCovariant *scanner.Token, varFinalOrConst *scanner.Token, hasName bool) *scanner.Token {
	var factoryKeyword *scanner.Token = func() *scanner.Token { var _v *scanner.Token = nonNull(token.Next); token = _v; return _v }()
	if !isValidNonRecordTypeReference(nonNull(token.Next)) {
		var context *ModifierContext = func() *ModifierContext {
			_c := NewModifierContext(this)
			_c.ExternalToken = externalToken
			_c.SetStaticOrCovariant(staticOrCovariant)
			_c.SetVarFinalOrConst(varFinalOrConst)
			return _c
		}()
		token = context.ParseModifiersAfterFactory(token)
		externalToken = context.ExternalToken
		staticOrCovariant = func() *scanner.Token {
			if _v := context.StaticToken; _v != nil {
				return _v
			}
			return context.CovariantToken
		}()
		varFinalOrConst = context.VarFinalOrConst()
	}
	if staticOrCovariant != nil {
		this.ReportRecoverableErrorWithToken(staticOrCovariant, diag.ExtraneousModifier)
	}
	if varFinalOrConst != nil && !varFinalOrConst.IsA(scanner.KeywordConst) {
		this.ReportRecoverableErrorWithToken(varFinalOrConst, diag.ExtraneousModifier)
		varFinalOrConst = nil
	}
	this.Listener.BeginFactory(kind, beforeStart, augmentToken, externalToken, varFinalOrConst)
	if !hasName {
		this.Listener.HandleNoIdentifier(token, IdentifierContextMethodDeclaration)
	} else if nonNull(token.Next).IsA(scanner.KeywordNew) && !nonNull(nonNull(token.Next).Next).IsA(scanner.TokenTypePeriod) {
		var identifier *scanner.Token = func() *scanner.Token { var _v *scanner.Token = nonNull(token.Next); token = _v; return _v }()
		this.ReportRecoverableError(identifier, diag.FactoryConstructorNewName)
		this.Listener.HandleIdentifier(identifier, IdentifierContextMethodDeclaration)
	} else {
		token = this.EnsureIdentifier(token, IdentifierContextMethodDeclaration)
		token = this.ParseQualifiedRestOpt(token, IdentifierContextMethodDeclarationContinuation)
	}
	token = this.ParseMethodTypeVar(token)
	token = this.ParseFormalParametersRequiredOpt(token, MemberKindFactory)
	var asyncToken *scanner.Token = nonNull(token.Next)
	token = this.ParseAsyncModifierOpt(token)
	var next *scanner.Token = nonNull(token.Next)
	if !this.InPlainSync() {
		this.ReportRecoverableError(asyncToken, diag.FactoryNotSync)
	}
	if next.IsA(scanner.TokenTypeEq) {
		if externalToken != nil {
			this.ReportRecoverableError(next, diag.ExternalFactoryRedirection)
		}
		token = this.ParseRedirectingFactoryBody(token)
	} else if externalToken != nil {
		if !next.IsA(scanner.TokenTypeSemicolon) {
			this.ReportRecoverableError(next, diag.ExternalFactoryWithBody)
		}
		token = this.ParseFunctionBody(token, false, true)
	} else {
		if varFinalOrConst != nil && !next.IsA(scanner.KeywordNative) {
			if varFinalOrConst.IsA(scanner.KeywordConst) {
				this.Listener.HandleConstFactory(varFinalOrConst)
			}
		}
		token = this.parseDeclarationBody(token, this.IsAugmentationsFeatureEnabled, false)
	}
	switch kind {
	case DeclarationKindClass, DeclarationKindEnum, DeclarationKindExtensionType:
		break
	case DeclarationKindMixin:
		this.ReportRecoverableError(factoryKeyword, diag.MixinDeclaresConstructor)
		break
	case DeclarationKindExtension:
		this.ReportRecoverableError(factoryKeyword, diag.ExtensionDeclaresConstructor)
		break
	case DeclarationKindTopLevel:
		panic("Internal error: TopLevel factory.")
	}
	this.Listener.EndFactory(kind, nonNull(beforeStart.Next), factoryKeyword, token)
	return token
}

func (this *Parser) ParseOperatorName(token *scanner.Token) *scanner.Token {
	var beforeToken *scanner.Token = token
	token = nonNull(token.Next)
	var next *scanner.Token = nonNull(token.Next)
	if next.IsUserDefinableOperator() {
		if computeTypeParamOrArg(token, false, false) != noTypeParamOrArg {
			this.Listener.HandleIdentifier(token, IdentifierContextMethodDeclaration)
			return token
		} else {
			this.Listener.HandleOperatorName(token, next)
			return next
		}
	} else if next.IsA(scanner.TokenTypeOpenParen) {
		return this.EnsureIdentifier(beforeToken, IdentifierContextOperatorName)
	} else if this.IsUnaryMinus(next) {
		this.ReportRecoverableErrorWithToken(next, diag.UnexpectedToken)
		next = nonNull(next.Next)
		this.Listener.HandleOperatorName(token, next)
		return next
	} else {
		if next.Type != scanner.TokenTypeEqEqEq && next.Type != scanner.TokenTypeBangEqEq {
			this.ReportRecoverableErrorWithToken(next, diag.InvalidOperator)
		}
		this.Listener.HandleInvalidOperatorName(token, next)
		return next
	}
}

func (this *Parser) ParseConstructorReference(token *scanner.Token, constructorReferenceContext ConstructorReferenceContext, typeArg TypeParamOrArgInfo) *scanner.Token {
	var start *scanner.Token
	start = this.EnsureIdentifier(token, IdentifierContextConstructorReference)
	this.Listener.BeginConstructorReference(start)
	token = this.ParseQualifiedRestOpt(start, IdentifierContextConstructorReferenceContinuation)
	if typeArg == nil {
		typeArg = computeTypeParamOrArg(token, false, false)
	}
	token = typeArg.ParseArguments(token, this)
	var period *scanner.Token = nil
	if nonNull(token.Next).IsA(scanner.TokenTypePeriod) {
		period = nonNull(token.Next)
		token = this.EnsureIdentifier(period, IdentifierContextConstructorReferenceContinuationAfterTypeArguments)
	} else {
		this.Listener.HandleNoConstructorReferenceContinuationAfterTypeArguments(token)
	}
	this.Listener.EndConstructorReference(start, period, token, constructorReferenceContext)
	return token
}

func (this *Parser) ParseRedirectingFactoryBody(token *scanner.Token) *scanner.Token {
	token = nonNull(token.Next)
	this.Listener.BeginRedirectingFactoryBody(token)
	var equals *scanner.Token = token
	token = this.ParseConstructorReference(token, ConstructorReferenceContextRedirectingFactory, nil)
	token = this.EnsureSemicolon(token)
	this.Listener.EndRedirectingFactoryBody(equals, token)
	return token
}

func (this *Parser) ParseFunctionBody(token *scanner.Token, ofFunctionExpression bool, allowAbstract bool) *scanner.Token {
	if this.mode != parseFull {
		return this.SkipFunctionBody(token, ofFunctionExpression, allowAbstract)
	}
	var next *scanner.Token = nonNull(token.Next)
	if next.IsA(scanner.KeywordNative) {
		var nativeToken *scanner.Token = next
		token = this.ParseNativeClause(token)
		next = nonNull(token.Next)
		if next.IsA(scanner.TokenTypeSemicolon) {
			this.Listener.HandleNativeFunctionBody(nativeToken, next)
			return next
		}
		this.ReportRecoverableError(next, diag.ExternalMethodWithBody)
		this.Listener.HandleNativeFunctionBodyIgnored(nativeToken, next)
	}
	if next.IsA(scanner.TokenTypeSemicolon) {
		if !allowAbstract {
			this.ReportRecoverableError(next, diag.ExpectedBody)
		}
		this.Listener.HandleEmptyFunctionBody(next)
		return next
	} else if next.IsA(scanner.TokenTypeFunction) {
		return this.ParseExpressionFunctionBody(next, ofFunctionExpression)
	} else if next.IsA(scanner.TokenTypeEq) {
		this.ReportRecoverableError(next, diag.ExpectedBody)
		next = this.Rewriter().InsertToken(next, scanner.NewSyntheticToken(scanner.TokenTypeFunction, nonNull(next.Next).CharOffset()))
		var begin *scanner.Token = next
		token = this.ParseExpression(next)
		if !ofFunctionExpression {
			token = this.EnsureSemicolon(token)
			this.Listener.HandleExpressionFunctionBody(begin, token)
		} else {
			this.Listener.HandleExpressionFunctionBody(begin, nil)
		}
		return token
	}
	var begin *scanner.Token = next
	var statementCount int = 0
	if !next.IsA(scanner.TokenTypeOpenCurlyBracket) {
		if next.IsA(scanner.KeywordReturn) {
			this.ReportRecoverableError(next, diag.ExpectedBody)
			next = this.Rewriter().InsertToken(next, scanner.NewSyntheticToken(scanner.TokenTypeFunction, nonNull(next.Next).CharOffset()))
			return this.ParseExpressionFunctionBody(next, ofFunctionExpression)
		}
		if next.IsKeywordOrIdentifier() && nonNull(next.Next).IsA(scanner.TokenTypeFunction) {
			this.ReportRecoverableErrorWithToken(next, diag.UnexpectedToken)
			return this.ParseExpressionFunctionBody(nonNull(next.Next), ofFunctionExpression)
		}
		if next.IsKeywordOrIdentifier() && nonNull(next.Next).IsA(scanner.TokenTypeOpenCurlyBracket) {
			this.ReportRecoverableErrorWithToken(next, diag.UnexpectedToken)
			token = next
			begin = func() *scanner.Token { var _v *scanner.Token = nonNull(token.Next); next = _v; return _v }()
		} else {
			token = this.EnsureBlock(token, BlockKindFunctionBody)
			this.Listener.HandleInvalidFunctionBody(token)
			return nonNull(token.EndGroup())
		}
	}
	var savedLoopState LoopState = this.LoopState
	this.LoopState = LoopStateOutsideLoop
	this.Listener.BeginBlockFunctionBody(begin)
	token = next
	for this.NotEofOrType(scanner.TokenTypeCloseCurlyBracket, nonNull(token.Next)) {
		var startToken *scanner.Token = nonNull(token.Next)
		token = this.ParseStatement(token)
		if nonNull(token.Next) == startToken {
			this.ReportRecoverableError(token, diag.UnexpectedToken.WithArguments(token))
			token = nonNull(token.Next)
		}
		statementCount++
	}
	token = nonNull(token.Next)
	this.Listener.EndBlockFunctionBody(statementCount, begin, token)
	this.LoopState = savedLoopState
	return token
}

func (this *Parser) ParseAsyncModifierOpt(token *scanner.Token) *scanner.Token {
	var async *scanner.Token
	var star *scanner.Token
	this.AsyncState = AsyncModifierSync
	var next *scanner.Token = nonNull(token.Next)
	if next.IsA(scanner.KeywordAsync) {
		async = func() *scanner.Token { var _v *scanner.Token = next; token = _v; return _v }()
		next = nonNull(token.Next)
		if next.IsA(scanner.TokenTypeStar) {
			this.AsyncState = AsyncModifierAsyncStar
			star = next
			token = next
		} else {
			this.AsyncState = AsyncModifierAsync
		}
	} else if next.IsA(scanner.KeywordSync) {
		async = func() *scanner.Token { var _v *scanner.Token = next; token = _v; return _v }()
		next = nonNull(token.Next)
		if next.IsA(scanner.TokenTypeStar) {
			this.AsyncState = AsyncModifierSyncStar
			star = next
			token = next
		} else {
			this.ReportRecoverableError(async, diag.InvalidSyncModifier)
		}
	}
	this.Listener.HandleAsyncModifier(async, star)
	if !this.InPlainSync() && nonNull(token.Next).IsA(scanner.TokenTypeSemicolon) {
		this.ReportRecoverableError(nonNull(token.Next), diag.AbstractNotSync)
	}
	return token
}

func (this *Parser) beginsAnonymousMethod(token *scanner.Token) bool {
	if token.IsA(scanner.TokenTypeOpenCurlyBracket) || token.IsA(scanner.TokenTypeFunction) {
		return true
	}
	if token.IsA(scanner.TokenTypeOpenParen) {
		var matchingParenthesis *scanner.Token = token.EndGroup()
		if matchingParenthesis != nil {
			var afterMatch *scanner.Token = matchingParenthesis.Next
			if afterMatch != nil && (afterMatch.IsA(scanner.TokenTypeOpenCurlyBracket) || afterMatch.IsA(scanner.TokenTypeFunction)) {
				return true
			}
		}
	}
	return false
}

func (this *Parser) parseAnonymousMethod(punctuation *scanner.Token, afterPunctuation *scanner.Token) *scanner.Token {
	var currentToken *scanner.Token
	this.Listener.BeginAnonymousMethodInvocation(punctuation)
	if afterPunctuation.IsA(scanner.TokenTypeOpenParen) {
		currentToken = this.ParseFormalParameters(punctuation, MemberKindAnonymousMethod)
	} else {
		this.Listener.HandleImplicitFormalParameters(punctuation)
		currentToken = punctuation
	}
	var afterParameters *scanner.Token = nonNull(currentToken.Next)
	var functionDefinition *scanner.Token = nil
	var isExpression bool
	if afterParameters.IsA(scanner.TokenTypeOpenCurlyBracket) {
		isExpression = false
		currentToken = this.ParseBlock(currentToken, BlockKindFunctionBody)
	} else if afterParameters.IsA(scanner.TokenTypeFunction) {
		isExpression = true
		functionDefinition = afterParameters
		currentToken = this.ParseExpressionWithoutCascade(afterParameters)
	} else {
		this.ReportRecoverableError(afterParameters, diag.ExpectedButGot2.WithArguments("{", "=>"))
		functionDefinition = this.Rewriter().InsertSyntheticToken(currentToken, scanner.TokenTypeFunction)
		isExpression = true
		currentToken = this.ParseExpressionWithoutCascade(functionDefinition)
	}
	this.Listener.EndAnonymousMethodInvocation(punctuation, functionDefinition, currentToken, isExpression)
	return currentToken
}

func (this *Parser) ParseIsOperatorRest(token *scanner.Token) *scanner.Token {
	var operator *scanner.Token = func() *scanner.Token { var _v *scanner.Token = nonNull(token.Next); token = _v; return _v }()
	var not *scanner.Token = nil
	if nonNull(token.Next).IsA(scanner.TokenTypeBang) {
		not = func() *scanner.Token { var _v *scanner.Token = nonNull(token.Next); token = _v; return _v }()
	}
	this.Listener.BeginIsOperatorType(operator)
	var typeInfo TypeInfo = this.ComputeTypeAfterIsOrAs(token)
	token = typeInfo.EnsureTypeNotVoid(token, this)
	this.Listener.EndIsOperatorType(operator)
	this.Listener.HandleIsOperator(operator, not)
	return this.SkipChainedAsIsOperators(token)
}

func (this *Parser) ParseAsOperatorRest(token *scanner.Token) *scanner.Token {
	var operator *scanner.Token = func() *scanner.Token { var _v *scanner.Token = nonNull(token.Next); token = _v; return _v }()
	this.Listener.BeginAsOperatorType(operator)
	var typeInfo TypeInfo = this.ComputeTypeAfterIsOrAs(token)
	token = typeInfo.EnsureTypeNotVoid(token, this)
	this.Listener.EndAsOperatorType(operator)
	this.Listener.HandleAsOperator(operator)
	return this.SkipChainedAsIsOperators(token)
}

func (this *Parser) ParseInvalidOperatorDeclaration(beforeStart *scanner.Token, abstractToken *scanner.Token, augmentToken *scanner.Token, externalToken *scanner.Token, staticToken *scanner.Token, covariantToken *scanner.Token, lateToken *scanner.Token, varFinalOrConst *scanner.Token, beforeType *scanner.Token, kind DeclarationKind, enclosingDeclarationName *string) *scanner.Token {
	var typeInfo TypeInfo = computeType(beforeStart, false, true, false)
	var beforeName *scanner.Token = typeInfo.SkipType(beforeType)
	var next *scanner.Token = nonNull(beforeName.Next)
	if next.IsA(scanner.KeywordOperator) {
		next = nonNull(next.Next)
	} else {
		var operator *scanner.Token = next
		if !next.IsOperator() && nonNull(next.Next).IsOperator() {
			beforeName = next
			operator = nonNull(next.Next)
		}
		this.ReportRecoverableError(operator, diag.MissingOperatorKeyword)
		this.Rewriter().InsertSyntheticKeyword(beforeName, scanner.KeywordOperator)
		typeInfo = computeType(beforeStart, true, true, false)
		beforeName = typeInfo.SkipType(beforeType)
		next = nonNull(beforeName.Next)
		if !next.IsOperator() && nonNull(next.Next).IsOperator() && (strEq(next.StringValue(), strp("operator"))) {
			next = nonNull(next.Next)
		}
	}
	var token *scanner.Token = this.ParseMethod(beforeStart, abstractToken, augmentToken, externalToken, staticToken, covariantToken, lateToken, varFinalOrConst, beforeType, typeInfo, nil, nil, nonNull(beforeName.Next), kind, enclosingDeclarationName, false)
	this.Listener.EndMember()
	return token
}

// Port of parser_impl.dart (types).

package parser

import (
	"github.com/codenameakshay/dartgo/internal/parser/diag"
	"github.com/codenameakshay/dartgo/internal/scanner"
)

func (this *Parser) ParseTypeList(token *scanner.Token) *scanner.Token {
	this.Listener.BeginTypeList(nonNull(token.Next))
	token = computeType(token, true, false, false).EnsureTypeOrVoid(token, this)
	var count int = 1
	for nonNull(token.Next).IsA(scanner.TokenTypeComma) {
		token = computeType(nonNull(token.Next), true, false, false).EnsureTypeOrVoid(nonNull(token.Next), this)
		count++
	}
	this.Listener.EndTypeList(count)
	return token
}

func (this *Parser) ParseTypedef(augmentToken *scanner.Token, typedefKeyword *scanner.Token) *scanner.Token {
	if augmentToken != nil {
		this.ReportRecoverableError(augmentToken, diag.TypedefAugmentation)
	}
	this.Listener.BeginUncategorizedTopLevelDeclaration(typedefKeyword)
	this.Listener.BeginTypedef(typedefKeyword)
	var typeInfo TypeInfo = computeType(typedefKeyword, false, false, false)
	var token *scanner.Token = typeInfo.SkipType(typedefKeyword)
	var next *scanner.Token = nonNull(token.Next)
	var equals *scanner.Token
	var typeParam TypeParamOrArgInfo = computeTypeParamOrArg(next, true, false)
	var newStyle bool = false
	var newStyleParseAsRecovered bool = false
	if typeInfo == noType {
		var skip *scanner.Token = typeParam.Skip(next)
		if nonNull(skip.Next).IsA(scanner.TokenTypeEq) {
			newStyle = true
			newStyleParseAsRecovered = true
		} else if skip.IsA(scanner.TokenTypeEq) {
			newStyle = true
			newStyleParseAsRecovered = false
		} else if skip.IsA(scanner.TokenTypeLt) {
			if func() bool {
				if _v := func() *bool {
					if _t := func() *scanner.Token {
						if _t := skip.EndGroup(); _t != nil {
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
				var newTypeParam TypeParamOrArgInfo = computeTypeParamOrArg(token, true, false)
				skip = newTypeParam.Skip(token)
				if nonNull(skip.Next).IsA(scanner.TokenTypeEq) {
					typeParam = newTypeParam
					newStyle = true
					newStyleParseAsRecovered = false
				}
			}
		}
	}
	if newStyle {
		token = this.EnsureIdentifierPotentiallyRecovered(token, IdentifierContextTypedefDeclaration, newStyleParseAsRecovered)
		token = typeParam.ParseVariables(token, this)
		next = nonNull(token.Next)
		if !next.IsA(scanner.TokenTypeEq) && nonNull(next.Next).IsA(scanner.TokenTypeEq) {
			next = nonNull(next.Next)
		}
		if next.IsA(scanner.TokenTypeEq) {
			equals = next
			var type_ TypeInfo = computeType(equals, true, false, false)
			if !type_.IsFunctionType() {
				var skippedType *scanner.Token = type_.SkipType(equals)
				if nonNull(skippedType.Next).IsA(scanner.TokenTypeOpenParen) && nonNull(skippedType.Next).EndGroup() != nil && nonNull(nonNull(nonNull(skippedType.Next).EndGroup()).Next).IsA(scanner.TokenTypeSemicolon) {
					var functionToken *scanner.Token = this.Rewriter().InsertSyntheticKeyword(skippedType, scanner.KeywordFunction)
					this.ReportRecoverableError(functionToken, diag.ExpectedButGot.WithArguments("Function"))
					type_ = computeType(equals, true, false, false)
				} else if func() bool { _, ok := any(type_).(*NoType); return ok }() && nonNull(skippedType.Next).IsA(scanner.TokenTypeLt) && nonNull(skippedType.Next).EndGroup() != nil {
					var endGroup *scanner.Token = nonNull(nonNull(skippedType.Next).EndGroup())
					var recover_ bool = false
					if nonNull(endGroup.Next).IsA(scanner.TokenTypeSemicolon) {
						this.ReportRecoverableError(endGroup, this.MissingParameterMessage(MemberKindFunctionTypeAlias))
						this.Rewriter().InsertParens(endGroup, false)
						recover_ = true
					} else if nonNull(endGroup.Next).IsA(scanner.TokenTypeOpenParen) && nonNull(endGroup.Next).EndGroup() != nil && nonNull(nonNull(nonNull(endGroup.Next).EndGroup()).Next).IsA(scanner.TokenTypeSemicolon) {
						recover_ = true
					}
					if recover_ {
						var functionToken *scanner.Token = this.Rewriter().InsertSyntheticKeyword(equals, scanner.KeywordFunction)
						this.ReportRecoverableError(functionToken, diag.ExpectedButGot.WithArguments("Function"))
						type_ = computeType(equals, true, false, false)
					}
				} else {
				}
			}
			token = type_.EnsureTypeOrVoid(equals, this)
		} else {
			token = this.ParseFormalParametersRequiredOpt(next, MemberKindFunctionTypeAlias)
		}
	} else {
		token = typeInfo.ParseType(typedefKeyword, this)
		next = nonNull(token.Next)
		var isIdentifierRecovered bool = false
		if next.Kind() != scanner.IDENTIFIER_TOKEN && nonNull(typeParam.Skip(next).Next).IsA(scanner.TokenTypeOpenParen) {
			isIdentifierRecovered = true
		}
		token = this.EnsureIdentifierPotentiallyRecovered(token, IdentifierContextTypedefDeclaration, isIdentifierRecovered)
		token = typeParam.ParseVariables(token, this)
		token = this.ParseFormalParametersRequiredOpt(token, MemberKindFunctionTypeAlias)
	}
	token = this.EnsureSemicolon(token)
	this.Listener.EndTypedef(augmentToken, typedefKeyword, equals, token)
	return token
}

func (this *Parser) ParseExtensionTypeDeclaration(beginToken *scanner.Token, token *scanner.Token, augmentToken *scanner.Token, extensionKeyword *scanner.Token, typeKeyword *scanner.Token) *scanner.Token {
	var constKeyword *scanner.Token = nil
	if nonNull(token.Next).IsA(scanner.KeywordConst) {
		token = func() *scanner.Token { var _v *scanner.Token = nonNull(token.Next); constKeyword = _v; return _v }()
	}
	var name *scanner.Token
	if nonNull(token.Next).IsIdentifier() {
		name = nonNull(token.Next)
		if name.Type.IsBuiltIn() {
			this.ReportRecoverableErrorWithToken(token, diag.BuiltInIdentifierInDeclaration)
		}
	} else {
		name = IdentifierContextClassOrMixinOrExtensionDeclaration.EnsureIdentifier(token, this)
	}
	token = name
	token = computeTypeParamOrArg(token, true, false).ParseVariables(token, this)
	this.Listener.BeginExtensionTypeDeclaration(augmentToken, extensionKeyword, name)
	token = this.ParsePrimaryConstructorOpt(DeclarationKindExtensionType, token, constKeyword, augmentToken == nil)
	var start *scanner.Token = token
	token = this.ParseClassOrMixinOrEnumImplementsOpt(token)
	if nonNull(token.Next).IsA(scanner.TokenTypeSemicolon) {
		var semicolonToken *scanner.Token = func() *scanner.Token { var _v *scanner.Token = nonNull(token.Next); token = _v; return _v }()
		if !this.IsPrimaryConstructorsFeatureEnabled {
			this.ReportExperimentNotEnabled(ExperimentalFlagPrimaryConstructors, semicolonToken, semicolonToken)
		}
		this.Listener.HandleNoExtensionTypeBody(semicolonToken)
	} else {
		if !nonNull(token.Next).IsA(scanner.TokenTypeOpenCurlyBracket) {
			token = this.ParseExtensionTypeHeaderRecovery(start, extensionKeyword)
			this.EnsureBlock(token, BlockKindExtensionTypeDeclaration)
		}
		token = this.ParseClassOrMixinOrExtensionBody(token, DeclarationKindExtensionType, ptr(name.Lexeme()))
	}
	this.Listener.EndExtensionTypeDeclaration(beginToken, augmentToken, extensionKeyword, typeKeyword, token)
	return token
}

func (this *Parser) ParseTypeVariablesOpt(token *scanner.Token) *scanner.Token {
	return computeTypeParamOrArg(token, true, false).ParseVariables(token, this)
}

func (this *Parser) ComputeTypeAfterIsOrAs(token *scanner.Token) TypeInfo {
	var typeInfo TypeInfo = computeType(token, true, false, false)
	if typeInfo.IsNullable() {
		var skipToken *scanner.Token = typeInfo.SkipType(token)
		var next *scanner.Token = nonNull(skipToken.Next)
		if next.IsA(scanner.TokenTypeCloseParen) || next.IsA(scanner.TokenTypeCloseCurlyBracket) || next.IsA(scanner.TokenTypeCloseSquareBracket) || next.IsA(scanner.TokenTypeQuestion) || next.IsA(scanner.TokenTypeQuestionQuestion) || next.IsA(scanner.TokenTypeComma) || next.IsA(scanner.TokenTypeSemicolon) || next.IsA(scanner.TokenTypeColon) || next.IsA(scanner.KeywordIs) || next.IsA(scanner.KeywordAs) || next.IsA(scanner.TokenTypePeriodPeriod) || next.IsA(scanner.TokenTypeBarBar) || next.IsA(scanner.TokenTypeAmpersandAmpersand) || next.IsA(scanner.TokenTypeEof) {
			return typeInfo
		}
		if next.IsA(scanner.TokenTypeOpenCurlyBracket) || next.IsA(scanner.KeywordWhen) {
			var isConditional bool = this.CanParseAsConditional(skipToken)
			if !isConditional {
				return typeInfo
			}
		}
		typeInfo = typeInfo.AsNonNullable()
	}
	return typeInfo
}

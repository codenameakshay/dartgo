// Port of parser_impl.dart (patterns).

package parser

import (
	"github.com/codenameakshay/dartgo/internal/parser/diag"
	"github.com/codenameakshay/dartgo/internal/scanner"
)

func (this *Parser) checkForInvalidConstantPatternOperator(constantPatternContext ConstantPatternContext, precedence int, token *scanner.Token, next *scanner.Token, type_ *scanner.TokenType, tokenLevel int) ConstantPatternContext {
	if constantPatternContext != ConstantPatternContextNone && precedence <= tokenLevel && tokenLevel < scanner.SELECTOR_PRECEDENCE {
		if constantPatternContext == ConstantPatternContextExplicit {
			this.ReportRecoverableError(token, diag.InvalidConstantPatternConstPrefix)
		} else if tokenLevel <= scanner.MULTIPLICATIVE_PRECEDENCE {
			this.ReportRecoverableError(next, diag.InvalidConstantPatternBinary.WithArguments(type_.Lexeme))
		} else {
		}
		return ConstantPatternContextNone
	}
	return constantPatternContext
}

func (this *Parser) ParsePattern(token *scanner.Token, patternContext PatternContext, precedence int) *scanner.Token {
	this.Listener.BeginPattern(token)
	var start *scanner.Token = nonNull(token.Next)
	token = this.ParsePrimaryPattern(token, patternContext)
	for {
		var next *scanner.Token = nonNull(token.Next)
		var tokenLevel int = this.computePrecedence(next, true)
		if tokenLevel < precedence {
			this.Listener.EndPattern(token)
			return token
		}
		switch next.Lexeme() {
		case "as":
			if !this.IsLastPatternAllowedInsideUnaryPattern {
				this.ReportRecoverableErrorWithEnd(start, token, diag.InvalidInsideUnaryPattern)
			}
			var operator *scanner.Token = func() *scanner.Token { var _v *scanner.Token = next; token = _v; return _v }()
			this.Listener.BeginAsOperatorType(token)
			var typeInfo TypeInfo = this.ComputeTypeAfterIsOrAs(token)
			token = typeInfo.EnsureTypeNotVoid(token, this)
			this.Listener.EndAsOperatorType(operator)
			this.Listener.HandleCastPattern(operator)
			break
		case "!":
			if !this.IsLastPatternAllowedInsideUnaryPattern {
				this.ReportRecoverableErrorWithEnd(start, token, diag.InvalidInsideUnaryPattern)
			}
			this.Listener.HandleNullAssertPattern(next)
			token = next
			break
		case "?":
			if !this.IsLastPatternAllowedInsideUnaryPattern {
				this.ReportRecoverableErrorWithEnd(start, token, diag.InvalidInsideUnaryPattern)
			}
			this.Listener.HandleNullCheckPattern(next)
			token = next
			break
		case "&&", "||":
			this.Listener.BeginBinaryPattern(next)
			token = this.ParsePattern(next, patternContext, tokenLevel+1)
			this.Listener.EndBinaryPattern(next)
			break
		default:
			this.Listener.EndPattern(token)
			return token
		}
		this.IsLastPatternAllowedInsideUnaryPattern = false
	}
}

func (this *Parser) ParsePrimaryPattern(token *scanner.Token, patternContext PatternContext) *scanner.Token {
	var start *scanner.Token = token
	_ = start
	var typeArg TypeParamOrArgInfo = computeTypeParamOrArg(token, true, false)
	var next *scanner.Token = nonNull(typeArg.Skip(token).Next)
	switch next.Lexeme() {
	case "[]", "[":
		token = typeArg.ParseArguments(token, this)
		token = this.ParseListPatternSuffix(token, patternContext)
		this.IsLastPatternAllowedInsideUnaryPattern = true
		return token
	case "{":
		token = typeArg.ParseArguments(token, this)
		token = this.ParseMapPatternSuffix(token, patternContext)
		this.IsLastPatternAllowedInsideUnaryPattern = true
		return token
	}
	next = nonNull(token.Next)
	switch next.Lexeme() {
	case "var", "final":
		this.IsLastPatternAllowedInsideUnaryPattern = true
		return this.ParseVariablePattern(token, patternContext, noType)
	case "(":
		var afterEndGroup *scanner.Token = nonNull(nonNull(next.EndGroup()).Next)
		if afterEndGroup.IsIdentifier() || (afterEndGroup.IsA(scanner.TokenTypeQuestion) && nonNull(afterEndGroup.Next).IsIdentifier()) {
			var typeInfo TypeInfo = computeVariablePatternType(token, true)
			if func() bool { _, ok := any(typeInfo).(*ComplexTypeInfo); return ok }() && typeInfo.(*ComplexTypeInfo).IsRecordType() && !typeInfo.(*ComplexTypeInfo).Recovered() {
				this.IsLastPatternAllowedInsideUnaryPattern = true
				return this.ParseVariablePattern(token, patternContext, typeInfo.(*ComplexTypeInfo))
			}
		}
		var nextNext *scanner.Token = nonNull(next.Next)
		if nextNext.IsA(scanner.TokenTypeCloseParen) {
			this.Listener.HandleRecordPattern(next, 0)
			token = nextNext
		} else {
			token = this.ParseParenthesizedPatternOrRecordPattern(token, patternContext)
		}
		this.IsLastPatternAllowedInsideUnaryPattern = true
		return token
	case "const":
		var const_ *scanner.Token = next
		this.Listener.BeginConstantPattern(const_)
		token = this.ParsePrecedenceExpression(const_, scanner.EQUALITY_PRECEDENCE, false, ConstantPatternContextExplicit)
		this.Listener.EndConstantPattern(const_)
		this.IsLastPatternAllowedInsideUnaryPattern = true
		return token
	}
	var type_ *scanner.TokenType = next.Type
	if type_.IsRelationalOperator() || type_.IsEqualityOperator() {
		var operator *scanner.Token = next
		token = this.ParsePrecedenceExpression(next, scanner.BITWISE_OR_PRECEDENCE, false, ConstantPatternContextNone)
		this.Listener.HandleRelationalPattern(operator)
		this.IsLastPatternAllowedInsideUnaryPattern = false
		return token
	}
	var typeInfo TypeInfo = computeVariablePatternType(token, false)
	if typeInfo != noType {
		this.IsLastPatternAllowedInsideUnaryPattern = true
		return this.ParseVariablePattern(token, patternContext, typeInfo)
	}
	if next.IsIdentifier() {
		var beforeFirstIdentifier *scanner.Token = token
		var firstIdentifier *scanner.Token = func() *scanner.Token { var _v *scanner.Token = next; token = _v; return _v }()
		next = nonNull(token.Next)
		var dot *scanner.Token
		var secondIdentifier *scanner.Token
		if next.IsA(scanner.TokenTypePeriod) {
			dot = func() *scanner.Token { var _v *scanner.Token = next; token = _v; return _v }()
			next = nonNull(token.Next)
			if next.IsIdentifier() {
				secondIdentifier = func() *scanner.Token { var _v *scanner.Token = next; token = _v; return _v }()
			} else {
				secondIdentifier = IdentifierContextExpressionContinuation.EnsureIdentifier(token, this)
			}
		}
		var potentialTypeArg TypeParamOrArgInfo = computeTypeParamOrArg(token, false, false)
		var afterToken *scanner.Token = nonNull(potentialTypeArg.Skip(token).Next)
		if afterToken.IsA(scanner.TokenTypeOpenParen) && !potentialTypeArg.Recovered() {
			var typeArg TypeParamOrArgInfo = potentialTypeArg
			token = typeArg.ParseArguments(token, this)
			token = this.ParseObjectPatternRest(token, patternContext)
			this.Listener.HandleObjectPattern(firstIdentifier, dot, secondIdentifier)
			this.IsLastPatternAllowedInsideUnaryPattern = true
			return token
		} else if dot == nil {
			var name string = firstIdentifier.Lexeme()
			if !patternContext.IsRefutable() || name == "_" {
				this.IsLastPatternAllowedInsideUnaryPattern = true
				return this.ParseVariablePattern(beforeFirstIdentifier, patternContext, typeInfo)
			} else if func() bool { _, ok := illegalPatternIdentifiers[name]; return ok }() {
				this.ReportRecoverableError(firstIdentifier, diag.IllegalPatternIdentifierName.WithArguments(firstIdentifier))
			}
		}
		token = beforeFirstIdentifier
	}
	this.Listener.BeginConstantPattern(nil)
	token = this.ParsePrecedenceExpression(token, scanner.EQUALITY_PRECEDENCE, false, ConstantPatternContextImplicit)
	this.Listener.EndConstantPattern(nil)
	this.IsLastPatternAllowedInsideUnaryPattern = true
	return token
}

func (this *Parser) ParseVariablePattern(token *scanner.Token, patternContext PatternContext, typeInfo TypeInfo) *scanner.Token {
	var isBareIdentifier bool = false
	var keyword *scanner.Token
	if typeInfo != noType {
		token = typeInfo.ParseType(token, this)
	} else {
		var next *scanner.Token = nonNull(token.Next)
		if next.IsA(scanner.KeywordVar) || next.IsA(scanner.KeywordFinal) {
			token = func() *scanner.Token { var _v *scanner.Token = next; keyword = _v; return _v }()
			var nextIsParen bool = nonNull(token.Next).IsA(scanner.TokenTypeOpenParen)
			typeInfo = computeVariablePatternType(token, nextIsParen)
			token = typeInfo.ParseType(token, this)
		} else {
			isBareIdentifier = true
		}
	}
	var next *scanner.Token = nonNull(token.Next)
	if next.IsIdentifier() {
		token = next
	} else {
		token = this.InsertSyntheticIdentifier(token, IdentifierContextLocalVariableDeclaration, nil, nil)
	}
	var variableName string = token.Lexeme()
	switch patternContext {
	case PatternContextDeclaration:
		if keyword != nil {
			this.ReportRecoverableError(keyword, diag.VariablePatternKeywordInDeclarationContext)
		}
		break
	case PatternContextMatching:
		if typeInfo != noType && keyword != nil && keyword.IsA(scanner.KeywordVar) {
			this.ReportRecoverableError(keyword, diag.TypeAfterVar)
		}
		break
	case PatternContextAssignment:
		if !isBareIdentifier {
			this.ReportRecoverableError(token, diag.PatternAssignmentDeclaresVariable.WithArguments(func() string {
				if len(variableName) == 0 {
					return "(unnamed)"
				}
				return variableName
			}()))
		}
		break
	}
	var inAssignmentPattern bool = patternContext == PatternContextAssignment
	if variableName == "_" {
		if isBareIdentifier {
			this.Listener.HandleNoType(token)
		}
		this.Listener.HandleWildcardPattern(keyword, token)
	} else if inAssignmentPattern && isBareIdentifier {
		if func() bool { _, ok := illegalPatternIdentifiers[variableName]; return ok }() {
			this.ReportRecoverableError(token, diag.IllegalPatternAssignmentVariableName.WithArguments(token))
		}
		this.Listener.HandleAssignedVariablePattern(token)
	} else {
		if func() bool { _, ok := illegalPatternIdentifiers[variableName]; return ok }() {
			this.ReportRecoverableError(token, diag.IllegalPatternVariableName.WithArguments(token))
		}
		if isBareIdentifier {
			this.Listener.HandleNoType(token)
		}
		this.Listener.HandleDeclaredVariablePattern(keyword, token, inAssignmentPattern)
	}
	return token
}

func (this *Parser) ParseListPatternSuffix(token *scanner.Token, patternContext PatternContext) *scanner.Token {
	var beforeToken *scanner.Token = token
	var beginToken *scanner.Token = func() *scanner.Token { var _v *scanner.Token = nonNull(token.Next); token = _v; return _v }()
	var count int = 0
	if token.IsA(scanner.TokenTypeIndex) {
		token = nonNull(this.RewriteSquareBrackets(beforeToken).Next)
		this.Listener.HandleListPattern(0, token, nonNull(token.Next))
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
		if next.IsA(scanner.TokenTypePeriodPeriodPeriod) {
			var dots *scanner.Token = next
			token = next
			next = nonNull(token.Next)
			var hasSubPattern bool = looksLikePatternStart(next)
			if hasSubPattern {
				token = this.ParsePattern(token, patternContext, 1)
			}
			this.Listener.HandleRestPattern(dots, hasSubPattern)
		} else {
			token = this.ParsePattern(token, patternContext, 1)
			if next == token.Next {
				token = nonNull(token.Next)
			}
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
			var message *diag.Message = diag.ExpectedButGot.WithArguments(",")
			next = this.RewriteAndRecover(token, message, comma)
		}
		token = next
	}
	this.Listener.HandleListPattern(count, beginToken, token)
	this.MayParseFunctionExpressions = old
	return token
}

func (this *Parser) ParseMapPatternSuffix(token *scanner.Token, patternContext PatternContext) *scanner.Token {
	var leftBrace *scanner.Token = func() *scanner.Token { var _v *scanner.Token = nonNull(token.Next); token = _v; return _v }()
	var next *scanner.Token = nonNull(token.Next)
	if next.IsA(scanner.TokenTypeCloseCurlyBracket) {
		this.Listener.HandleMapPattern(0, leftBrace, next)
		return next
	}
	var old bool = this.MayParseFunctionExpressions
	this.MayParseFunctionExpressions = true
	var count int = 0
	for {
		if next.IsA(scanner.TokenTypePeriodPeriodPeriod) {
			var dots *scanner.Token = next
			token = next
			next = nonNull(token.Next)
			var hasSubPattern bool = looksLikePatternStart(next)
			if hasSubPattern {
				token = this.ParsePattern(token, patternContext, 1)
			}
			this.Listener.HandleRestPattern(dots, hasSubPattern)
		} else {
			token = this.ParseExpression(token)
			var colon *scanner.Token = nonNull(token.Next)
			if !colon.IsA(scanner.TokenTypeColon) {
				colon = this.RewriteAndRecover(token, diag.ExpectedButGot.WithArguments(":"), scanner.NewSyntheticToken(scanner.TokenTypeColon, next.CharOffset()))
			}
			token = this.ParsePattern(colon, patternContext, 1)
			if next == token.Next {
				token = nonNull(token.Next)
			}
			this.Listener.HandleMapPatternEntry(colon, nonNull(token.Next))
		}
		count++
		next = nonNull(token.Next)
		var comma *scanner.Token
		if next.IsA(scanner.TokenTypeComma) {
			comma = func() *scanner.Token { var _v *scanner.Token = next; token = _v; return _v }()
			next = nonNull(token.Next)
		}
		if next.IsA(scanner.TokenTypeCloseCurlyBracket) {
			break
		}
		if comma == nil {
			if looksLikeLiteralEntry(next) {
				var comma *scanner.Token = scanner.NewSyntheticToken(scanner.TokenTypeComma, next.Offset)
				var message *diag.Message = diag.ExpectedButGot.WithArguments(",")
				token = this.RewriteAndRecover(token, message, comma)
			} else {
				this.ReportRecoverableError(next, diag.ExpectedButGot.WithArguments("}"))
				next = nonNull(leftBrace.EndGroup())
				break
			}
		}
	}
	this.MayParseFunctionExpressions = old
	this.Listener.HandleMapPattern(count, leftBrace, next)
	return next
}

func (this *Parser) ParseParenthesizedPatternOrRecordPattern(token *scanner.Token, patternContext PatternContext) *scanner.Token {
	var begin *scanner.Token = nonNull(token.Next)
	var old bool = this.MayParseFunctionExpressions
	this.MayParseFunctionExpressions = true
	token = begin
	var count int = 0
	var wasRecord bool = false
	var wasValidRecord bool = false
	for {
		var next *scanner.Token = nonNull(token.Next)
		if (count > 0 || wasRecord) && next.IsA(scanner.TokenTypeCloseParen) {
			break
		}
		var colon *scanner.Token = nil
		if next.IsA(scanner.TokenTypeColon) {
			wasRecord = true
			wasValidRecord = true
			this.Listener.HandleNoName(token)
			colon = func() *scanner.Token { var _v *scanner.Token = next; token = _v; return _v }()
		} else if !next.IsA(scanner.TokenTypeOpenParen) && nonNull(next.Next).IsA(scanner.TokenTypeColon) {
			wasRecord = true
			token = nonNull(this.EnsureIdentifier(token, IdentifierContextNamedRecordFieldReference).Next)
			colon = token
			wasValidRecord = true
		}
		token = this.ParsePattern(token, patternContext, 1)
		next = nonNull(token.Next)
		if wasRecord || colon != nil {
			this.Listener.HandlePatternField(colon)
		}
		count++
		if !next.IsA(scanner.TokenTypeComma) {
			break
		} else {
			if !wasRecord && colon == nil {
				this.Listener.HandlePatternField(colon)
			}
			wasRecord = true
			wasValidRecord = true
		}
		token = next
	}
	token = this.EnsureCloseParen(token, begin)
	if wasRecord {
		if count == 1 && !wasValidRecord {
			this.ReportRecoverableError(token, diag.RecordLiteralOnePositionalFieldNoTrailingComma)
		}
		this.Listener.HandleRecordPattern(begin, count)
	} else {
		this.Listener.HandleParenthesizedPattern(begin)
	}
	this.MayParseFunctionExpressions = old
	return token
}

func (this *Parser) ParseObjectPatternRest(token *scanner.Token, patternContext PatternContext) *scanner.Token {
	var begin *scanner.Token = func() *scanner.Token { var _v *scanner.Token = nonNull(token.Next); token = _v; return _v }()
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
		if next.IsA(scanner.TokenTypeColon) {
			this.Listener.HandleNoName(token)
			colon = func() *scanner.Token { var _v *scanner.Token = next; token = _v; return _v }()
		} else if nonNull(next.Next).IsA(scanner.TokenTypeColon) {
			token = nonNull(this.EnsureIdentifier(token, IdentifierContextNamedArgumentReference).Next)
			colon = token
		}
		token = this.ParsePattern(token, patternContext, 1)
		next = nonNull(token.Next)
		this.Listener.HandlePatternField(colon)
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
	this.Listener.HandleObjectPatternFields(argumentCount, begin, token)
	return token
}

func (this *Parser) LooksLikeOuterPatternEquals(token *scanner.Token) bool {
	var afterOuterPattern *scanner.Token = this.SkipOuterPattern(token)
	if afterOuterPattern == nil {
		return false
	}
	return nonNull(afterOuterPattern.Next).IsA(scanner.TokenTypeEq)
}

func (this *Parser) SkipOuterPattern(token *scanner.Token) *scanner.Token {
	var next *scanner.Token = nonNull(token.Next)
	if next.IsIdentifier() {
		token = next
		next = nonNull(token.Next)
		if !next.IsA(scanner.TokenTypePeriod) {
			return this.SkipObjectPatternRest(token)
		}
		token = next
		next = nonNull(token.Next)
		if next.IsIdentifier() {
			return this.SkipObjectPatternRest(next)
		} else {
			return nil
		}
	}
	var typeParamOrArg TypeParamOrArgInfo = computeTypeParamOrArg(token, false, false)
	token = typeParamOrArg.Skip(token)
	next = nonNull(token.Next)
	if next.IsA(scanner.TokenTypeIndex) {
		return next
	}
	if next.IsA(scanner.TokenTypeOpenSquareBracket) || next.IsA(scanner.TokenTypeOpenCurlyBracket) {
		return next.EndGroup()
	}
	if typeParamOrArg == noTypeParamOrArg && next.IsA(scanner.TokenTypeOpenParen) {
		return next.EndGroup()
	}
	return nil
}

func (this *Parser) SkipObjectPatternRest(token *scanner.Token) *scanner.Token {
	var typeParamOrArg TypeParamOrArgInfo = computeTypeParamOrArg(token, false, false)
	token = typeParamOrArg.Skip(token)
	var next *scanner.Token = token.Next
	if next == nil {
		return nil
	}
	if !next.IsA(scanner.TokenTypeOpenParen) {
		return nil
	}
	return next.EndGroup()
}

func (this *Parser) ParsePatternVariableDeclarationStatement(keyword *scanner.Token, start *scanner.Token, varOrFinal *scanner.Token) *scanner.Token {
	var token *scanner.Token = this.ParsePattern(keyword, PatternContextDeclaration, 1)
	var equals *scanner.Token = nonNull(token.Next)
	token = this.ParseExpression(equals)
	var semicolon *scanner.Token = this.EnsureSemicolon(token)
	this.Listener.HandlePatternVariableDeclarationStatement(keyword, equals, semicolon)
	return semicolon
}

func (this *Parser) ParsePatternAssignment(token *scanner.Token) *scanner.Token {
	return this.parsePatternAssignment(token, true)
}

func (this *Parser) parsePatternAssignment(token *scanner.Token, allowCascades bool) *scanner.Token {
	token = this.ParsePattern(token, PatternContextAssignment, 1)
	var equals *scanner.Token = nonNull(token.Next)
	token = func() *scanner.Token {
		if allowCascades {
			return this.ParseExpression(equals)
		}
		return this.ParseExpressionWithoutCascade(equals)
	}()
	this.Listener.HandlePatternAssignment(equals)
	return token
}

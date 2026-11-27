// Port of type_info_impl.dart.

package parser

import (
	"github.com/codenameakshay/dartgo/internal/parser/diag"
	"github.com/codenameakshay/dartgo/internal/scanner"
	"strconv"
)

var simpleType TypeInfo = NewSimpleType()

var simpleNullableType TypeInfo = NewSimpleNullableType()

var prefixedType TypeInfo = NewPrefixedType()

var simpleTypeWith1Argument TypeInfo = NewSimpleTypeWith1Argument(simpleTypeArgument1)

var simpleTypeWith1ArgumentGtEq TypeInfo = NewSimpleTypeWith1Argument(simpleTypeArgument1GtEq)

var simpleTypeWith1ArgumentGtGt TypeInfo = NewSimpleTypeWith1Argument(simpleTypeArgument1GtGt)

var simpleNullableTypeWith1Argument TypeInfo = NewSimpleNullableTypeWith1Argument()

var simpleTypeArgument1 TypeParamOrArgInfo = NewSimpleTypeArgument1()

var simpleTypeArgument1GtEq TypeParamOrArgInfo = NewSimpleTypeArgument1GtEq()

var simpleTypeArgument1GtGt TypeParamOrArgInfo = NewSimpleTypeArgument1GtGt()

type NoType struct {
}

func (this *NoType) initNoType() {
}

func NewNoType() *NoType {
	this := &NoType{}
	this.initNoType()
	return this
}

func (this *NoType) AsNonNullable() TypeInfo {
	return this
}

func (this *NoType) CouldBeExpression() bool {
	return false
}

func (this *NoType) HasTypeArguments() bool {
	return false
}

func (this *NoType) IsNullable() bool {
	return false
}

func (this *NoType) IsFunctionType() bool {
	return false
}

func (this *NoType) Recovered() bool {
	return false
}

func (this *NoType) EnsureTypeNotVoid(token *scanner.Token, parser *Parser) *scanner.Token {
	parser.ReportRecoverableErrorWithToken(nonNull(token.Next), diag.ExpectedType)
	parser.Rewriter().InsertSyntheticIdentifier(token, "")
	return simpleType.ParseType(token, parser)
}

func (this *NoType) EnsureTypeOrVoid(token *scanner.Token, parser *Parser) *scanner.Token {
	return this.EnsureTypeNotVoid(token, parser)
}

func (this *NoType) ParseTypeNotVoid(token *scanner.Token, parser *Parser) *scanner.Token {
	return this.ParseType(token, parser)
}

func (this *NoType) ParseType(token *scanner.Token, parser *Parser) *scanner.Token {
	parser.Listener.HandleNoType(token)
	return token
}

func (this *NoType) SkipType(token *scanner.Token) *scanner.Token {
	return token
}

func (this *NoType) String() string {
	return "NoType()"
}

type PrefixedType struct {
}

func (this *PrefixedType) initPrefixedType() {
}

func NewPrefixedType() *PrefixedType {
	this := &PrefixedType{}
	this.initPrefixedType()
	return this
}

func (this *PrefixedType) AsNonNullable() TypeInfo {
	return this
}

func (this *PrefixedType) CouldBeExpression() bool {
	return true
}

func (this *PrefixedType) HasTypeArguments() bool {
	return false
}

func (this *PrefixedType) IsNullable() bool {
	return false
}

func (this *PrefixedType) IsFunctionType() bool {
	return false
}

func (this *PrefixedType) Recovered() bool {
	return false
}

func (this *PrefixedType) EnsureTypeNotVoid(token *scanner.Token, parser *Parser) *scanner.Token {
	return this.ParseType(token, parser)
}

func (this *PrefixedType) EnsureTypeOrVoid(token *scanner.Token, parser *Parser) *scanner.Token {
	return this.ParseType(token, parser)
}

func (this *PrefixedType) ParseTypeNotVoid(token *scanner.Token, parser *Parser) *scanner.Token {
	return this.ParseType(token, parser)
}

func (this *PrefixedType) ParseType(token *scanner.Token, parser *Parser) *scanner.Token {
	var start *scanner.Token = func() *scanner.Token { var _v *scanner.Token = nonNull(token.Next); token = _v; return _v }()
	var listener Listener = parser.Listener
	listener.HandleIdentifier(token, IdentifierContextPrefixedTypeReference)
	var period *scanner.Token = func() *scanner.Token { var _v *scanner.Token = nonNull(token.Next); token = _v; return _v }()
	token = nonNull(token.Next)
	listener.HandleIdentifier(token, IdentifierContextTypeReferenceContinuation)
	listener.HandleQualified(period)
	listener.HandleNoTypeArguments(nonNull(token.Next))
	listener.HandleType(start, nil)
	return token
}

func (this *PrefixedType) SkipType(token *scanner.Token) *scanner.Token {
	return nonNull(nonNull(nonNull(token.Next).Next).Next)
}

func (this *PrefixedType) String() string {
	return "PrefixedType()"
}

type SimpleNullableTypeWith1Argument struct {
	simpleTypeWith1ArgumentBase
}

func (this *SimpleNullableTypeWith1Argument) initSimpleNullableTypeWith1Argument() {
	this.simpleTypeWith1ArgumentBase.initSimpleTypeWith1ArgumentBase(simpleTypeArgument1)
}

func NewSimpleNullableTypeWith1Argument() *SimpleNullableTypeWith1Argument {
	this := &SimpleNullableTypeWith1Argument{}
	this.initSimpleNullableTypeWith1Argument()
	this.selfSimpleTypeWith1Argument = this
	return this
}

func (this *SimpleNullableTypeWith1Argument) AsNonNullable() TypeInfo {
	return simpleTypeWith1Argument
}

func (this *SimpleNullableTypeWith1Argument) IsNullable() bool {
	return true
}

func (this *SimpleNullableTypeWith1Argument) IsFunctionType() bool {
	return false
}

func (this *SimpleNullableTypeWith1Argument) Recovered() bool {
	return false
}

func (this *SimpleNullableTypeWith1Argument) ParseTypeRest(start *scanner.Token, token *scanner.Token, parser *Parser) *scanner.Token {
	token = nonNull(token.Next)
	parser.Listener.HandleType(start, token)
	return token
}

func (this *SimpleNullableTypeWith1Argument) SkipType(token *scanner.Token) *scanner.Token {
	token = nonNull(this.simpleTypeWith1ArgumentBase.SkipType(token).Next)
	return token
}

func (this *SimpleNullableTypeWith1Argument) String() string {
	return "SimpleNullableTypeWith1Argument()"
}

type simpleTypeWith1ArgumentBase struct {
	selfSimpleTypeWith1Argument SimpleTypeWith1Argument
	typeArg                     TypeParamOrArgInfo
}

type SimpleTypeWith1Argument interface {
	EnsureTypeNotVoid(token *scanner.Token, parser *Parser) *scanner.Token
	EnsureTypeOrVoid(token *scanner.Token, parser *Parser) *scanner.Token
	ParseTypeNotVoid(token *scanner.Token, parser *Parser) *scanner.Token
	ParseType(token *scanner.Token, parser *Parser) *scanner.Token
	ParseTypeRest(start *scanner.Token, token *scanner.Token, parser *Parser) *scanner.Token
	SkipType(token *scanner.Token) *scanner.Token
	String() string
	TypeArg() TypeParamOrArgInfo
	AsNonNullable() TypeInfo
	CouldBeExpression() bool
	HasTypeArguments() bool
	IsNullable() bool
	IsFunctionType() bool
	Recovered() bool
}

func (this *simpleTypeWith1ArgumentBase) initSimpleTypeWith1ArgumentBase(typeArg TypeParamOrArgInfo) {
	this.typeArg = typeArg
}

func NewSimpleTypeWith1Argument(typeArg TypeParamOrArgInfo) SimpleTypeWith1Argument {
	this := &simpleTypeWith1ArgumentBase{}
	this.initSimpleTypeWith1ArgumentBase(typeArg)
	this.selfSimpleTypeWith1Argument = this
	return this
}

func (this *simpleTypeWith1ArgumentBase) TypeArg() TypeParamOrArgInfo { return this.typeArg }

func (this *simpleTypeWith1ArgumentBase) AsNonNullable() TypeInfo {
	return this
}

func (this *simpleTypeWith1ArgumentBase) CouldBeExpression() bool {
	return false
}

func (this *simpleTypeWith1ArgumentBase) HasTypeArguments() bool {
	return true
}

func (this *simpleTypeWith1ArgumentBase) IsNullable() bool {
	return false
}

func (this *simpleTypeWith1ArgumentBase) IsFunctionType() bool {
	return false
}

func (this *simpleTypeWith1ArgumentBase) Recovered() bool {
	return false
}

func (this *simpleTypeWith1ArgumentBase) EnsureTypeNotVoid(token *scanner.Token, parser *Parser) *scanner.Token {
	return this.ParseType(token, parser)
}

func (this *simpleTypeWith1ArgumentBase) EnsureTypeOrVoid(token *scanner.Token, parser *Parser) *scanner.Token {
	return this.ParseType(token, parser)
}

func (this *simpleTypeWith1ArgumentBase) ParseTypeNotVoid(token *scanner.Token, parser *Parser) *scanner.Token {
	return this.ParseType(token, parser)
}

func (this *simpleTypeWith1ArgumentBase) ParseType(token *scanner.Token, parser *Parser) *scanner.Token {
	var start *scanner.Token = func() *scanner.Token { var _v *scanner.Token = nonNull(token.Next); token = _v; return _v }()
	parser.Listener.HandleIdentifier(token, IdentifierContextTypeReference)
	token = this.TypeArg().ParseArguments(token, parser)
	return this.selfSimpleTypeWith1Argument.ParseTypeRest(start, token, parser)
}

func (this *simpleTypeWith1ArgumentBase) ParseTypeRest(start *scanner.Token, token *scanner.Token, parser *Parser) *scanner.Token {
	parser.Listener.HandleType(start, nil)
	return token
}

func (this *simpleTypeWith1ArgumentBase) SkipType(token *scanner.Token) *scanner.Token {
	token = nonNull(token.Next)
	return this.TypeArg().Skip(token)
}

func (this *simpleTypeWith1ArgumentBase) String() string {
	return "SimpleTypeWith1Argument(typeArg: " + dartStr(this.TypeArg()) + ")"
}

type SimpleNullableType struct {
	simpleTypeBase
}

func (this *SimpleNullableType) initSimpleNullableType() {
	this.simpleTypeBase.initSimpleTypeBase()
}

func NewSimpleNullableType() *SimpleNullableType {
	this := &SimpleNullableType{}
	this.initSimpleNullableType()
	this.selfSimpleType = this
	return this
}

func (this *SimpleNullableType) AsNonNullable() TypeInfo {
	return simpleType
}

func (this *SimpleNullableType) IsNullable() bool {
	return true
}

func (this *SimpleNullableType) IsFunctionType() bool {
	return false
}

func (this *SimpleNullableType) Recovered() bool {
	return false
}

func (this *SimpleNullableType) ParseTypeRest(start *scanner.Token, parser *Parser) *scanner.Token {
	var token *scanner.Token = nonNull(start.Next)
	parser.Listener.HandleType(start, token)
	return token
}

func (this *SimpleNullableType) SkipType(token *scanner.Token) *scanner.Token {
	return nonNull(nonNull(token.Next).Next)
}

func (this *SimpleNullableType) String() string {
	return "SimpleNullableType()"
}

type simpleTypeBase struct {
	selfSimpleType SimpleType
}

type SimpleType interface {
	EnsureTypeNotVoid(token *scanner.Token, parser *Parser) *scanner.Token
	EnsureTypeOrVoid(token *scanner.Token, parser *Parser) *scanner.Token
	ParseTypeNotVoid(token *scanner.Token, parser *Parser) *scanner.Token
	ParseType(token *scanner.Token, parser *Parser) *scanner.Token
	ParseTypeRest(token *scanner.Token, parser *Parser) *scanner.Token
	SkipType(token *scanner.Token) *scanner.Token
	String() string
	AsNonNullable() TypeInfo
	CouldBeExpression() bool
	HasTypeArguments() bool
	IsNullable() bool
	IsFunctionType() bool
	Recovered() bool
}

func (this *simpleTypeBase) initSimpleTypeBase() {
}

func NewSimpleType() SimpleType {
	this := &simpleTypeBase{}
	this.initSimpleTypeBase()
	this.selfSimpleType = this
	return this
}

func (this *simpleTypeBase) AsNonNullable() TypeInfo {
	return this
}

func (this *simpleTypeBase) CouldBeExpression() bool {
	return true
}

func (this *simpleTypeBase) HasTypeArguments() bool {
	return false
}

func (this *simpleTypeBase) IsNullable() bool {
	return false
}

func (this *simpleTypeBase) IsFunctionType() bool {
	return false
}

func (this *simpleTypeBase) Recovered() bool {
	return false
}

func (this *simpleTypeBase) EnsureTypeNotVoid(token *scanner.Token, parser *Parser) *scanner.Token {
	return this.ParseType(token, parser)
}

func (this *simpleTypeBase) EnsureTypeOrVoid(token *scanner.Token, parser *Parser) *scanner.Token {
	return this.ParseType(token, parser)
}

func (this *simpleTypeBase) ParseTypeNotVoid(token *scanner.Token, parser *Parser) *scanner.Token {
	return this.ParseType(token, parser)
}

func (this *simpleTypeBase) ParseType(token *scanner.Token, parser *Parser) *scanner.Token {
	token = nonNull(token.Next)
	parser.Listener.HandleIdentifier(token, IdentifierContextTypeReference)
	token = noTypeParamOrArg.ParseArguments(token, parser)
	return this.selfSimpleType.ParseTypeRest(token, parser)
}

func (this *simpleTypeBase) ParseTypeRest(token *scanner.Token, parser *Parser) *scanner.Token {
	parser.Listener.HandleType(token, nil)
	return token
}

func (this *simpleTypeBase) SkipType(token *scanner.Token) *scanner.Token {
	return nonNull(token.Next)
}

func (this *simpleTypeBase) String() string {
	return "SimpleType()"
}

type VoidType struct {
}

func (this *VoidType) initVoidType() {
}

func NewVoidType() *VoidType {
	this := &VoidType{}
	this.initVoidType()
	return this
}

func (this *VoidType) AsNonNullable() TypeInfo {
	return this
}

func (this *VoidType) CouldBeExpression() bool {
	return false
}

func (this *VoidType) HasTypeArguments() bool {
	return false
}

func (this *VoidType) IsNullable() bool {
	return false
}

func (this *VoidType) IsFunctionType() bool {
	return false
}

func (this *VoidType) Recovered() bool {
	return false
}

func (this *VoidType) EnsureTypeNotVoid(token *scanner.Token, parser *Parser) *scanner.Token {
	parser.ReportRecoverableError(nonNull(token.Next), diag.InvalidVoid)
	return simpleType.ParseTypeNotVoid(token, parser)
}

func (this *VoidType) EnsureTypeOrVoid(token *scanner.Token, parser *Parser) *scanner.Token {
	return this.ParseType(token, parser)
}

func (this *VoidType) ParseTypeNotVoid(token *scanner.Token, parser *Parser) *scanner.Token {
	return this.EnsureTypeNotVoid(token, parser)
}

func (this *VoidType) ParseType(token *scanner.Token, parser *Parser) *scanner.Token {
	var voidKeyword *scanner.Token = func() *scanner.Token { var _v *scanner.Token = nonNull(token.Next); token = _v; return _v }()
	var hasTypeArguments bool = false
	if nonNull(token.Next).IsA(scanner.TokenTypeLt) {
		var typeParam TypeParamOrArgInfo = computeTypeParamOrArg(token, false, false)
		if typeParam != noTypeParamOrArg {
			hasTypeArguments = true
			parser.ReportRecoverableError(nonNull(token.Next), diag.VoidWithTypeArguments)
			token = typeParam.ParseArguments(token, parser)
		}
	}
	if hasTypeArguments {
		parser.Listener.HandleVoidKeywordWithTypeArguments(voidKeyword)
	} else {
		parser.Listener.HandleVoidKeyword(voidKeyword)
	}
	return token
}

func (this *VoidType) SkipType(token *scanner.Token) *scanner.Token {
	token = nonNull(token.Next)
	if nonNull(token.Next).IsA(scanner.TokenTypeLt) {
		var typeParam TypeParamOrArgInfo = computeTypeParamOrArg(token, false, false)
		if typeParam != noTypeParamOrArg {
			token = typeParam.Skip(token)
		}
	}
	return token
}

func (this *VoidType) String() string {
	return "VoidType()"
}

func looksLikeName(token *scanner.Token) bool {
	return token.Kind() == scanner.IDENTIFIER_TOKEN || token.IsA(scanner.KeywordThis) || token.IsA(scanner.KeywordSuper) || (token.IsIdentifier() && (!token.IsA(scanner.KeywordTypedef) || !nonNull(token.Next).IsIdentifier()))
}

func looksLikeNameOrEndOfBlock(token *scanner.Token) bool {
	return looksLikeName(token) || token.IsEOF() || token.IsA(scanner.TokenTypeCloseCurlyBracket)
}

func looksLikeTypeParamOrArg(inDeclaration bool, token *scanner.Token) bool {
	if inDeclaration && token.Kind() == scanner.IDENTIFIER_TOKEN {
		var next *scanner.Token = nonNull(token.Next)
		if next.Kind() == scanner.IDENTIFIER_TOKEN || next.IsA(scanner.TokenTypeComma) || isCloser(next) {
			return true
		}
	}
	return false
}

type ComplexTypeInfo struct {
	start                      *scanner.Token
	typeArguments              TypeParamOrArgInfo
	beforeQuestionMark         *scanner.Token
	end                        *scanner.Token
	typeVariableStarters       *Link[*scanner.Token]
	gftHasReturnType           *bool
	isRecordType               bool
	gftReturnTypeHasRecordType bool
	recovered                  bool
}

func (this *ComplexTypeInfo) initComplexTypeInfo(beforeStart *scanner.Token, typeArguments TypeParamOrArgInfo) {
	this.typeVariableStarters = (*Link[*scanner.Token])(nil)
	this.isRecordType = false
	this.gftReturnTypeHasRecordType = false
	this.typeArguments = typeArguments
	this.start = nonNull(beforeStart.Next)
	this.recovered = typeArguments.Recovered()
}

func NewComplexTypeInfo(beforeStart *scanner.Token, typeArguments TypeParamOrArgInfo) *ComplexTypeInfo {
	this := &ComplexTypeInfo{}
	this.initComplexTypeInfo(beforeStart, typeArguments)
	return this
}

func (this *ComplexTypeInfo) initComplexTypeInfo_nonNullable(start *scanner.Token, typeArguments TypeParamOrArgInfo, end *scanner.Token, typeVariableStarters *Link[*scanner.Token], gftHasReturnType *bool, isRecordType bool, gftReturnTypeHasRecordType bool, recovered bool) {
	this.typeVariableStarters = (*Link[*scanner.Token])(nil)
	this.isRecordType = false
	this.gftReturnTypeHasRecordType = false
	this.start = start
	this.typeArguments = typeArguments
	this.end = end
	this.typeVariableStarters = typeVariableStarters
	this.gftHasReturnType = gftHasReturnType
	this.isRecordType = isRecordType
	this.gftReturnTypeHasRecordType = gftReturnTypeHasRecordType
	this.recovered = recovered
}

func NewComplexTypeInfo_nonNullable(start *scanner.Token, typeArguments TypeParamOrArgInfo, end *scanner.Token, typeVariableStarters *Link[*scanner.Token], gftHasReturnType *bool, isRecordType bool, gftReturnTypeHasRecordType bool, recovered bool) *ComplexTypeInfo {
	this := &ComplexTypeInfo{}
	this.initComplexTypeInfo_nonNullable(start, typeArguments, end, typeVariableStarters, gftHasReturnType, isRecordType, gftReturnTypeHasRecordType, recovered)
	return this
}

func (this *ComplexTypeInfo) Start() *scanner.Token { return this.start }

func (this *ComplexTypeInfo) SetStart(v *scanner.Token) { this.start = v }

func (this *ComplexTypeInfo) TypeArguments() TypeParamOrArgInfo { return this.typeArguments }

func (this *ComplexTypeInfo) BeforeQuestionMark() *scanner.Token { return this.beforeQuestionMark }

func (this *ComplexTypeInfo) SetBeforeQuestionMark(v *scanner.Token) { this.beforeQuestionMark = v }

func (this *ComplexTypeInfo) End() *scanner.Token { return this.end }

func (this *ComplexTypeInfo) SetEnd(v *scanner.Token) { this.end = v }

func (this *ComplexTypeInfo) TypeVariableStarters() *Link[*scanner.Token] {
	return this.typeVariableStarters
}

func (this *ComplexTypeInfo) SetTypeVariableStarters(v *Link[*scanner.Token]) {
	this.typeVariableStarters = v
}

func (this *ComplexTypeInfo) GftHasReturnType() *bool { return this.gftHasReturnType }

func (this *ComplexTypeInfo) SetGftHasReturnType(v *bool) { this.gftHasReturnType = v }

func (this *ComplexTypeInfo) IsRecordType() bool { return this.isRecordType }

func (this *ComplexTypeInfo) SetIsRecordType(v bool) { this.isRecordType = v }

func (this *ComplexTypeInfo) GftReturnTypeHasRecordType() bool {
	return this.gftReturnTypeHasRecordType
}

func (this *ComplexTypeInfo) SetGftReturnTypeHasRecordType(v bool) {
	this.gftReturnTypeHasRecordType = v
}

func (this *ComplexTypeInfo) Recovered() bool { return this.recovered }

func (this *ComplexTypeInfo) SetRecovered(v bool) { this.recovered = v }

func (this *ComplexTypeInfo) AsNonNullable() TypeInfo {
	return func() TypeInfo {
		if this.BeforeQuestionMark() == nil {
			return this
		}
		return NewComplexTypeInfo_nonNullable(this.Start(), this.TypeArguments(), this.BeforeQuestionMark(), this.TypeVariableStarters(), this.GftHasReturnType(), this.IsRecordType(), this.GftReturnTypeHasRecordType(), this.Recovered())
	}()
}

func (this *ComplexTypeInfo) CouldBeExpression() bool {
	return this.TypeArguments() == noTypeParamOrArg && this.TypeVariableStarters().IsEmpty()
}

func (this *ComplexTypeInfo) HasTypeArguments() bool {
	return !(func() bool { _, ok := any(this.TypeArguments()).(*NoTypeParamOrArg); return ok }())
}

func (this *ComplexTypeInfo) IsNullable() bool {
	return this.BeforeQuestionMark() != nil
}

func (this *ComplexTypeInfo) IsFunctionType() bool {
	return this.GftHasReturnType() != nil
}

func (this *ComplexTypeInfo) EnsureTypeNotVoid(token *scanner.Token, parser *Parser) *scanner.Token {
	return this.ParseType(token, parser)
}

func (this *ComplexTypeInfo) EnsureTypeOrVoid(token *scanner.Token, parser *Parser) *scanner.Token {
	return this.ParseType(token, parser)
}

func (this *ComplexTypeInfo) ParseTypeNotVoid(token *scanner.Token, parser *Parser) *scanner.Token {
	return this.ParseType(token, parser)
}

func (this *ComplexTypeInfo) ParseType(token *scanner.Token, parser *Parser) *scanner.Token {
	if this.Start().IsA(scanner.TokenTypePeriod) {
		this.start = parser.InsertSyntheticIdentifier(token, IdentifierContextPrefixedTypeReference, nil, nil)
	}
	var typeVariableEndGroups []*scanner.Token = []*scanner.Token{}
	for t := this.TypeVariableStarters(); t.IsNotEmpty(); t = t.Tail {
		parser.Listener.BeginFunctionType(this.Start())
		typeVariableEndGroups = append(typeVariableEndGroups, computeTypeParamOrArg(t.Head, true, false).ParseVariables(t.Head, parser))
	}
	if ptrEq(this.GftHasReturnType(), false) {
		noType.ParseType(token, parser)
	} else if this.IsRecordType() {
		token = parser.ParseRecordType(this.Start(), token, this.BeforeQuestionMark() != nil)
	} else if this.GftReturnTypeHasRecordType() {
		token = parser.ParseRecordType(this.Start(), token, true)
	} else {
		var typeRefOrPrefix *scanner.Token = nonNull(token.Next)
		if typeRefOrPrefix.IsA(scanner.KeywordVoid) {
			token = voidType.ParseType(token, parser)
		} else {
			if !typeRefOrPrefix.IsA(scanner.TokenTypePeriod) && !nonNull(typeRefOrPrefix.Next).IsA(scanner.TokenTypePeriod) {
				token = parser.EnsureIdentifier(token, IdentifierContextTypeReference)
			} else {
				token = parser.EnsureIdentifier(token, IdentifierContextPrefixedTypeReference)
				token = parser.ParseQualifiedRest(token, IdentifierContextTypeReferenceContinuation)
				if token.IsSynthetic() && this.End() == typeRefOrPrefix.Next {
					this.end = token
				}
			}
			token = this.TypeArguments().ParseArguments(token, parser)
			var questionMark *scanner.Token = nonNull(token.Next)
			if questionMark.IsA(scanner.TokenTypeQuestion) && ((len(typeVariableEndGroups) > 0) || this.BeforeQuestionMark() != nil) {
				token = questionMark
			} else {
				questionMark = nil
			}
			parser.Listener.HandleType(typeRefOrPrefix, questionMark)
		}
	}
	var endGroupIndex int = len(typeVariableEndGroups) - 1
	for t := this.TypeVariableStarters(); t.IsNotEmpty(); t = t.Tail {
		token = nonNull(token.Next)
		var functionToken *scanner.Token = token
		if nonNull(token.Next).IsA(scanner.TokenTypeLt) {
			token = typeVariableEndGroups[endGroupIndex]
		}
		token = parser.ParseFormalParametersRequiredOpt(token, MemberKindGeneralizedFunctionType)
		var questionMark *scanner.Token = nonNull(token.Next)
		if questionMark.IsA(scanner.TokenTypeQuestion) && (endGroupIndex > 0 || this.BeforeQuestionMark() != nil) {
			token = questionMark
		} else {
			questionMark = nil
		}
		endGroupIndex--
		parser.Listener.EndFunctionType(functionToken, questionMark)
	}
	this.end = token
	return token
}

func (this *ComplexTypeInfo) SkipType(token *scanner.Token) *scanner.Token {
	return nonNull(this.End())
}

func (this *ComplexTypeInfo) ComputeNoTypeGFT(beforeStart *scanner.Token, required bool) TypeInfo {
	this.ComputeRest(beforeStart, required)
	if this.GftHasReturnType() == nil {
		return func() TypeInfo {
			if required {
				return simpleType
			}
			return noType
		}()
	}
	return this
}

func (this *ComplexTypeInfo) ComputeRecordType(required bool) TypeInfo {
	var token *scanner.Token = this.Start()
	var endGroup *scanner.Token = nonNull(token.EndGroup())
	this.checkIfRecordTypeParenthesisAreRecovered(token, endGroup)
	token = endGroup
	if !required {
		var next *scanner.Token = nonNull(token.Next)
		if next.IsA(scanner.TokenTypeQuestion) {
			next = nonNull(next.Next)
		}
		var getOrSet bool = false
		if next.IsKeyword() && (next.IsA(scanner.KeywordGet) || next.IsA(scanner.KeywordSet)) && nonNull(next.Next).IsIdentifier() {
			getOrSet = true
			next = nonNull(next.Next)
		}
		if next.IsIdentifier() {
			var afterIdentifier *scanner.Token = nonNull(next.Next)
			if !(afterIdentifier.IsA(scanner.TokenTypeSemicolon) || afterIdentifier.IsA(scanner.TokenTypeEq) || afterIdentifier.IsA(scanner.TokenTypeLt) || afterIdentifier.IsA(scanner.TokenTypeOpenParen) || afterIdentifier.IsA(scanner.TokenTypeComma) || afterIdentifier.IsA(scanner.TokenTypeCloseParen) || afterIdentifier.IsA(scanner.KeywordIn) || afterIdentifier.IsA(scanner.TokenTypeCloseCurlyBracket) || afterIdentifier.IsA(scanner.TokenTypeColon) || afterIdentifier.IsA(scanner.TokenTypeCloseSquareBracket) || afterIdentifier.IsA(scanner.TokenTypeEof)) {
				if getOrSet && (afterIdentifier.IsA(scanner.TokenTypeFunction) || afterIdentifier.IsA(scanner.TokenTypeOpenCurlyBracket) || afterIdentifier.IsA(scanner.KeywordAsync) || afterIdentifier.IsA(scanner.KeywordSync) || afterIdentifier.IsA(scanner.TokenTypeEof)) {
				} else if next.IsA(scanner.KeywordOperator) && afterIdentifier.IsUserDefinableOperator() {
				} else {
					return noType
				}
			}
		} else if (next.IsA(scanner.KeywordThis) || next.IsA(scanner.KeywordSuper)) && nonNull(next.Next).IsA(scanner.TokenTypePeriod) {
		} else {
			if this.Recovered() || !(next.IsA(scanner.TokenTypeComma) || next.IsA(scanner.TokenTypeGt) || next.IsA(scanner.TokenTypeGtGt) || next.IsA(scanner.TokenTypeGtGtEq) || next.IsA(scanner.TokenTypeGtGtGt) || next.IsA(scanner.TokenTypeGtGtGtEq) || next.IsA(scanner.TokenTypeEof)) {
				return noType
			}
		}
	}
	this.beforeQuestionMark = nil
	this.end = token
	token = nonNull(token.Next)
	if token.IsA(scanner.TokenTypeQuestion) {
		this.beforeQuestionMark = this.End()
		this.end = token
		token = nonNull(token.Next)
	}
	this.isRecordType = true
	return this
}

func (this *ComplexTypeInfo) checkIfRecordTypeParenthesisAreRecovered(token *scanner.Token, endGroup *scanner.Token) {
	var parameterCount int = 0
	var hasNamedFields bool = false
	var hasComma bool = false
	for {
		var next *scanner.Token = nonNull(token.Next)
		if next.IsA(scanner.TokenTypeCloseParen) {
			token = next
			break
		} else if hasNamedFields && next.IsA(scanner.TokenTypeCloseCurlyBracket) && nonNull(next.Next).IsA(scanner.TokenTypeCloseParen) {
			token = nonNull(next.Next)
			break
		}
		parameterCount++
		var value *string = next.StringValue()
		if !hasNamedFields && (strEq(value, strp("{"))) {
			hasNamedFields = true
			token = nonNull(token.Next)
		}
		if nonNull(token.Next).IsA(scanner.TokenTypeAt) {
			token = skipMetadata(token)
		}
		var type_ TypeInfo = computeType(token, true, false, false)
		if type_.Recovered() {
			this.recovered = true
			return
		}
		token = type_.SkipType(token)
		if nonNull(token.Next).IsIdentifier() {
			token = nonNull(token.Next)
		} else if hasNamedFields {
			this.recovered = true
			return
		}
		next = nonNull(token.Next)
		if !next.IsA(scanner.TokenTypeComma) {
			var next *scanner.Token = nonNull(token.Next)
			if next.IsA(scanner.TokenTypeCloseParen) {
				token = next
			} else if next.IsA(scanner.TokenTypeCloseCurlyBracket) && nonNull(next.Next).IsA(scanner.TokenTypeCloseParen) {
				token = nonNull(next.Next)
			} else {
				this.recovered = true
				return
			}
			break
		} else {
			hasComma = true
		}
		token = next
	}
	if !this.Recovered() && ((parameterCount == 1 && !hasNamedFields && !hasComma) || token != endGroup) {
		this.recovered = true
		return
	}
}

func (this *ComplexTypeInfo) ComputeVoidGFT(required bool) TypeInfo {
	this.ComputeRest(this.Start(), required)
	if this.GftHasReturnType() == nil {
		return voidType
	}
	return this
}

func (this *ComplexTypeInfo) ComputeIdentifierGFT(required bool) TypeInfo {
	this.ComputeRest(this.Start(), required)
	if this.GftHasReturnType() == nil {
		return simpleType
	}
	return this
}

func (this *ComplexTypeInfo) ComputeRecordTypeGFT(required bool) TypeInfo {
	this.ComputeRest(nonNull(this.Start().EndGroup()), required)
	if this.GftHasReturnType() == nil {
		return this.ComputeRecordType(required)
	}
	this.gftReturnTypeHasRecordType = true
	return this
}

func (this *ComplexTypeInfo) ComputeIdentifierQuestionGFT(required bool) TypeInfo {
	this.ComputeRest(this.Start(), required)
	if this.GftHasReturnType() == nil {
		return simpleNullableType
	}
	return this
}

func (this *ComplexTypeInfo) ComputeRecordTypeQuestionGFT(required bool) TypeInfo {
	this.ComputeRest(nonNull(this.Start().EndGroup()), required)
	if this.GftHasReturnType() == nil {
		return this.ComputeRecordType(required)
	}
	this.gftReturnTypeHasRecordType = true
	return this
}

func (this *ComplexTypeInfo) ComputeBuiltinOrVarAsType(required bool) *ComplexTypeInfo {
	this.end = this.TypeArguments().Skip(this.Start())
	this.ComputeRest(nonNull(this.End()), required)
	return this
}

func (this *ComplexTypeInfo) ComputeSimpleWithTypeArguments(required bool) TypeInfo {
	this.end = this.TypeArguments().Skip(this.Start())
	this.ComputeRest(nonNull(this.End()), required)
	if !required && !looksLikeNameOrEndOfBlock(nonNull(nonNull(this.End()).Next)) && this.GftHasReturnType() == nil {
		return noType
	}
	return this
}

func (this *ComplexTypeInfo) ComputePrefixedType(required bool) TypeInfo {
	var token *scanner.Token = this.Start()
	if !token.IsA(scanner.TokenTypePeriod) {
		token = nonNull(token.Next)
	}
	if nonNull(token.Next).IsKeywordOrIdentifier() {
		token = nonNull(token.Next)
	}
	this.end = this.TypeArguments().Skip(token)
	this.ComputeRest(nonNull(this.End()), required)
	if !required && !looksLikeName(nonNull(nonNull(this.End()).Next)) && this.GftHasReturnType() == nil {
		return noType
	}
	return this
}

func (this *ComplexTypeInfo) ComputeRest(token *scanner.Token, required bool) {
	if nonNull(token.Next).IsA(scanner.TokenTypeQuestion) {
		this.beforeQuestionMark = token
		this.end = func() *scanner.Token { var _v *scanner.Token = nonNull(token.Next); token = _v; return _v }()
	}
	token = nonNull(token.Next)
	for token.IsA(scanner.KeywordFunction) {
		var typeVariableStart *scanner.Token = token
		token = computeTypeParamOrArg(token, true, false).Skip(token)
		token = nonNull(token.Next)
		if !token.IsA(scanner.TokenTypeOpenParen) {
			break
		}
		if token.EndGroup() == nil {
			break
		}
		token = nonNull(token.EndGroup())
		if !required {
			var next *scanner.Token = nonNull(token.Next)
			if next.IsA(scanner.TokenTypeQuestion) {
				next = nonNull(next.Next)
			}
			if !(next.IsIdentifier() || next.IsA(scanner.KeywordThis) || next.IsA(scanner.KeywordSuper)) {
				break
			}
		}
		if this.gftHasReturnType == nil {
			this.gftHasReturnType = ptr(typeVariableStart != this.Start())
		}
		this.typeVariableStarters = this.TypeVariableStarters().Prepend(typeVariableStart)
		this.beforeQuestionMark = nil
		this.end = token
		token = nonNull(token.Next)
		if token.IsA(scanner.TokenTypeQuestion) {
			this.beforeQuestionMark = this.End()
			this.end = token
			token = nonNull(token.Next)
		}
	}
}

func (this *ComplexTypeInfo) String() string {
	return "ComplexTypeInfo(" + "start: " + dartStr(this.Start()) + ", " + "typeArguments: " + dartStr(this.TypeArguments()) + ", " + "beforeQuestionMark: " + dartStr(this.BeforeQuestionMark()) + ", " + "end: " + dartStr(this.End()) + ", typeVariableStarters: " + dartStr(this.TypeVariableStarters()) + ", " + "gftHasReturnType: " + dartStr(this.GftHasReturnType()) + ", " + "isRecordType: " + strconv.FormatBool(this.IsRecordType()) + ", " + "gftReturnTypeHasRecordType: " + strconv.FormatBool(this.GftReturnTypeHasRecordType()) + ", " + "recovered: " + strconv.FormatBool(this.Recovered()) + ")"
}

type NoTypeParamOrArg struct {
	typeParamOrArgInfoBase
}

func (this *NoTypeParamOrArg) initNoTypeParamOrArg() {
	this.typeParamOrArgInfoBase.initTypeParamOrArgInfoBase()
}

func NewNoTypeParamOrArg() *NoTypeParamOrArg {
	this := &NoTypeParamOrArg{}
	this.initNoTypeParamOrArg()
	this.selfTypeParamOrArgInfo = this
	return this
}

func (this *NoTypeParamOrArg) TypeArgumentCount() int {
	return 0
}

func (this *NoTypeParamOrArg) ParseArguments(token *scanner.Token, parser *Parser) *scanner.Token {
	parser.Listener.HandleNoTypeArguments(nonNull(token.Next))
	return token
}

func (this *NoTypeParamOrArg) ParseVariables(token *scanner.Token, parser *Parser) *scanner.Token {
	parser.Listener.HandleNoTypeVariables(nonNull(token.Next))
	return token
}

func (this *NoTypeParamOrArg) Skip(token *scanner.Token) *scanner.Token {
	return token
}

func (this *NoTypeParamOrArg) String() string {
	return "NoTypeParamOrArg()"
}

type simpleTypeArgument1Base struct {
	typeParamOrArgInfoBase
	selfSimpleTypeArgument1 SimpleTypeArgument1
}

type SimpleTypeArgument1 interface {
	ParseArguments(token *scanner.Token, parser *Parser) *scanner.Token
	ParseVariables(token *scanner.Token, parser *Parser) *scanner.Token
	Skip(token *scanner.Token) *scanner.Token
	SkipEndGroup(token *scanner.Token) *scanner.Token
	ParseEndGroup(beginGroup *scanner.Token, token *scanner.Token) *scanner.Token
	String() string
	IsSimpleTypeArgument() bool
	TypeArgumentCount() int
	TypeInfo() TypeInfo
	Recovered() bool
}

func (this *simpleTypeArgument1Base) initSimpleTypeArgument1Base() {
	this.typeParamOrArgInfoBase.initTypeParamOrArgInfoBase()
}

func NewSimpleTypeArgument1() SimpleTypeArgument1 {
	this := &simpleTypeArgument1Base{}
	this.initSimpleTypeArgument1Base()
	this.selfSimpleTypeArgument1 = this
	this.selfTypeParamOrArgInfo = this
	return this
}

func (this *simpleTypeArgument1Base) IsSimpleTypeArgument() bool {
	return true
}

func (this *simpleTypeArgument1Base) TypeArgumentCount() int {
	return 1
}

func (this *simpleTypeArgument1Base) TypeInfo() TypeInfo {
	return simpleTypeWith1Argument
}

func (this *simpleTypeArgument1Base) ParseArguments(token *scanner.Token, parser *Parser) *scanner.Token {
	var beginGroup *scanner.Token = nonNull(token.Next)
	var endGroup *scanner.Token = this.selfSimpleTypeArgument1.ParseEndGroup(beginGroup, nonNull(beginGroup.Next))
	var listener Listener = parser.Listener
	listener.BeginTypeArguments(beginGroup)
	simpleType.ParseType(beginGroup, parser)
	parser.Listener.EndTypeArguments(1, beginGroup, endGroup)
	return endGroup
}

func (this *simpleTypeArgument1Base) ParseVariables(token *scanner.Token, parser *Parser) *scanner.Token {
	var beginGroup *scanner.Token = nonNull(token.Next)
	token = nonNull(beginGroup.Next)
	var endGroup *scanner.Token = this.selfSimpleTypeArgument1.ParseEndGroup(beginGroup, token)
	var listener Listener = parser.Listener
	listener.BeginTypeVariables(beginGroup)
	listener.BeginMetadataStar(token)
	listener.EndMetadataStar(0)
	listener.HandleIdentifier(token, IdentifierContextTypeVariableDeclaration)
	listener.BeginTypeVariable(token)
	listener.HandleTypeVariablesDefined(token, 1)
	listener.HandleNoType(token)
	listener.EndTypeVariable(endGroup, 0, nil, nil)
	listener.EndTypeVariables(beginGroup, endGroup)
	return endGroup
}

func (this *simpleTypeArgument1Base) Skip(token *scanner.Token) *scanner.Token {
	token = nonNull(token.Next)
	token = nonNull(token.Next)
	return this.selfSimpleTypeArgument1.SkipEndGroup(token)
}

func (this *simpleTypeArgument1Base) SkipEndGroup(token *scanner.Token) *scanner.Token {
	token = nonNull(token.Next)
	return token
}

func (this *simpleTypeArgument1Base) ParseEndGroup(beginGroup *scanner.Token, token *scanner.Token) *scanner.Token {
	token = nonNull(token.Next)
	return token
}

func (this *simpleTypeArgument1Base) String() string {
	return "SimpleTypeArgument1()"
}

type SimpleTypeArgument1GtEq struct {
	simpleTypeArgument1Base
}

func (this *SimpleTypeArgument1GtEq) initSimpleTypeArgument1GtEq() {
	this.simpleTypeArgument1Base.initSimpleTypeArgument1Base()
}

func NewSimpleTypeArgument1GtEq() *SimpleTypeArgument1GtEq {
	this := &SimpleTypeArgument1GtEq{}
	this.initSimpleTypeArgument1GtEq()
	this.selfSimpleTypeArgument1 = this
	this.selfTypeParamOrArgInfo = this
	return this
}

func (this *SimpleTypeArgument1GtEq) TypeInfo() TypeInfo {
	return simpleTypeWith1ArgumentGtEq
}

func (this *SimpleTypeArgument1GtEq) SkipEndGroup(token *scanner.Token) *scanner.Token {
	token = nonNull(token.Next)
	return splitGtEq(token)
}

func (this *SimpleTypeArgument1GtEq) ParseEndGroup(beginGroup *scanner.Token, beforeEndGroup *scanner.Token) *scanner.Token {
	var endGroup *scanner.Token = nonNull(beforeEndGroup.Next)
	if !endGroup.IsA(scanner.TokenTypeGt) {
		endGroup = splitGtEq(endGroup)
		nonNull(endGroup.Next).SetNext(nonNull(nonNull(endGroup.Next).Next))
	}
	beforeEndGroup.SetNext(endGroup)
	return endGroup
}

func (this *SimpleTypeArgument1GtEq) String() string {
	return "SimpleTypeArgument1GtEq()"
}

type SimpleTypeArgument1GtGt struct {
	simpleTypeArgument1Base
}

func (this *SimpleTypeArgument1GtGt) initSimpleTypeArgument1GtGt() {
	this.simpleTypeArgument1Base.initSimpleTypeArgument1Base()
}

func NewSimpleTypeArgument1GtGt() *SimpleTypeArgument1GtGt {
	this := &SimpleTypeArgument1GtGt{}
	this.initSimpleTypeArgument1GtGt()
	this.selfSimpleTypeArgument1 = this
	this.selfTypeParamOrArgInfo = this
	return this
}

func (this *SimpleTypeArgument1GtGt) TypeInfo() TypeInfo {
	return simpleTypeWith1ArgumentGtGt
}

func (this *SimpleTypeArgument1GtGt) SkipEndGroup(token *scanner.Token) *scanner.Token {
	token = nonNull(token.Next)
	return splitGtGt(token)
}

func (this *SimpleTypeArgument1GtGt) ParseEndGroup(beginGroup *scanner.Token, beforeEndGroup *scanner.Token) *scanner.Token {
	var endGroup *scanner.Token = nonNull(beforeEndGroup.Next)
	if !endGroup.IsA(scanner.TokenTypeGt) {
		endGroup = splitGtGt(endGroup)
		nonNull(endGroup.Next).SetNext(nonNull(nonNull(endGroup.Next).Next))
	}
	beforeEndGroup.SetNext(endGroup)
	return endGroup
}

func (this *SimpleTypeArgument1GtGt) String() string {
	return "SimpleTypeArgument1GtGt()"
}

type ComplexTypeParamOrArgInfo struct {
	typeParamOrArgInfoBase
	start             *scanner.Token
	inDeclaration     bool
	allowsVariance    bool
	typeArgumentCount int
	skipEnd           *scanner.Token
	recovered         bool
}

func (this *ComplexTypeParamOrArgInfo) initComplexTypeParamOrArgInfo(token *scanner.Token, inDeclaration bool, allowsVariance bool) {
	this.typeArgumentCount = 0
	this.recovered = false
	this.typeParamOrArgInfoBase.initTypeParamOrArgInfoBase()
	this.inDeclaration = inDeclaration
	this.allowsVariance = allowsVariance
	this.start = nonNull(token.Next)
}

func NewComplexTypeParamOrArgInfo(token *scanner.Token, inDeclaration bool, allowsVariance bool) *ComplexTypeParamOrArgInfo {
	this := &ComplexTypeParamOrArgInfo{}
	this.initComplexTypeParamOrArgInfo(token, inDeclaration, allowsVariance)
	this.selfTypeParamOrArgInfo = this
	return this
}

func (this *ComplexTypeParamOrArgInfo) Start() *scanner.Token { return this.start }

func (this *ComplexTypeParamOrArgInfo) InDeclaration() bool { return this.inDeclaration }

func (this *ComplexTypeParamOrArgInfo) AllowsVariance() bool { return this.allowsVariance }

func (this *ComplexTypeParamOrArgInfo) TypeArgumentCount() int { return this.typeArgumentCount }

func (this *ComplexTypeParamOrArgInfo) SetTypeArgumentCount(v int) { this.typeArgumentCount = v }

func (this *ComplexTypeParamOrArgInfo) SkipEnd() *scanner.Token { return this.skipEnd }

func (this *ComplexTypeParamOrArgInfo) SetSkipEnd(v *scanner.Token) { this.skipEnd = v }

func (this *ComplexTypeParamOrArgInfo) Recovered() bool { return this.recovered }

func (this *ComplexTypeParamOrArgInfo) SetRecovered(v bool) { this.recovered = v }

func (this *ComplexTypeParamOrArgInfo) Compute() TypeParamOrArgInfo {
	var token *scanner.Token
	var next *scanner.Token = this.Start()
	for {
		var typeInfo TypeInfo = computeType(next, true, this.InDeclaration(), false)
		this.recovered = boolOr(this.Recovered(), typeInfo.Recovered())
		if typeInfo == noType {
			for typeInfo == noType && nonNull(next.Next).IsA(scanner.TokenTypeAt) {
				next = skipMetadata(next)
				typeInfo = computeType(next, true, this.InDeclaration(), false)
			}
			if typeInfo == noType {
				if next == this.Start() && !this.InDeclaration() && !isCloser(nonNull(next.Next)) && !nonNull(next.Next).IsA(scanner.TokenTypeComma) {
					return noTypeParamOrArg
				}
				if !nonNull(next.Next).IsA(scanner.TokenTypeComma) {
					token = next
					next = nonNull(token.Next)
					break
				}
			}
		}
		this.typeArgumentCount++
		token = typeInfo.SkipType(next)
		next = nonNull(token.Next)
		if next.IsA(scanner.KeywordExtends) {
			token = computeType(next, true, this.InDeclaration(), false).SkipType(next)
			next = nonNull(token.Next)
		}
		if !next.IsA(scanner.TokenTypeComma) {
			this.skipEnd = splitCloser(next)
			if this.SkipEnd() != nil {
				return this
			}
			if !this.InDeclaration() {
				return noTypeParamOrArg
			}
			if !looksLikeTypeParamOrArg(this.InDeclaration(), next) {
				break
			}
			next = token
		}
	}
	this.skipEnd = splitCloser(next)
	if this.SkipEnd() == nil {
		this.recovered = true
		if next.IsA(scanner.TokenTypeOpenParen) {
			token = nonNull(next.EndGroup())
			next = nonNull(token.Next)
		}
		this.skipEnd = splitCloser(next)
		if this.SkipEnd() == nil {
			this.skipEnd = splitCloser(nonNull(next.Next))
		}
		if this.SkipEnd() == nil {
			this.skipEnd = syntheticGt(next)
		}
	}
	return this
}

func (this *ComplexTypeParamOrArgInfo) ParseArguments(token *scanner.Token, parser *Parser) *scanner.Token {
	var next *scanner.Token = this.Start()
	parser.Listener.BeginTypeArguments(this.Start())
	var count int = 0
	for {
		var typeInfo TypeInfo = computeType(next, true, this.InDeclaration(), false)
		if typeInfo == noType {
			for typeInfo == noType && nonNull(next.Next).IsA(scanner.TokenTypeAt) {
				var atToken *scanner.Token = nonNull(next.Next)
				next = skipMetadata(next)
				parser.ReportRecoverableErrorWithEnd(atToken, next, diag.AnnotationOnTypeArgument)
				typeInfo = computeType(next, true, this.InDeclaration(), false)
			}
		}
		token = typeInfo.EnsureTypeOrVoid(next, parser)
		next = nonNull(token.Next)
		count++
		if !next.IsA(scanner.TokenTypeComma) {
			if parseCloser(token) {
				break
			}
			if !looksLikeTypeParamOrArg(this.InDeclaration(), next) {
				token = this.ParseUnexpectedEnd(token, true, parser)
				break
			}
			next = this.ParseMissingComma(token, parser)
		}
	}
	var endGroup *scanner.Token = nonNull(token.Next)
	parser.Listener.EndTypeArguments(count, this.Start(), endGroup)
	return endGroup
}

func (this *ComplexTypeParamOrArgInfo) ParseVariables(token *scanner.Token, parser *Parser) *scanner.Token {
	var next *scanner.Token = this.Start()
	var listener Listener = parser.Listener
	listener.BeginTypeVariables(this.Start())
	var count int = 0
	var typeStarts *Link[*scanner.Token] = (*Link[*scanner.Token])(nil)
	var superTypeInfos *Link[TypeInfo] = (*Link[TypeInfo])(nil)
	var variances *Link[*scanner.Token] = (*Link[*scanner.Token])(nil)
	for {
		token = parser.ParseMetadataStar(next)
		var variance *scanner.Token = nonNull(next.Next)
		var identifier *scanner.Token = variance.Next
		if this.AllowsVariance() && isVariance(variance) && identifier != nil && identifier.IsKeywordOrIdentifier() {
			variances = variances.Prepend(variance)
			for identifier != nil && isVariance(identifier) && identifier.Next != nil && nonNull(identifier.Next).IsKeywordOrIdentifier() {
				parser.ReportRecoverableError(identifier, diag.MultipleVarianceModifiers)
				variance = nonNull(variance.Next)
				identifier = nonNull(identifier.Next)
			}
			token = variance
		} else {
			variances = variances.Prepend(nil)
		}
		next = parser.EnsureIdentifier(token, IdentifierContextTypeVariableDeclaration)
		token = next
		listener.BeginTypeVariable(token)
		typeStarts = typeStarts.Prepend(token)
		next = nonNull(token.Next)
		if next.IsA(scanner.KeywordExtends) {
			var typeInfo TypeInfo = computeType(next, true, this.InDeclaration(), false)
			token = typeInfo.SkipType(next)
			next = nonNull(token.Next)
			superTypeInfos = superTypeInfos.Prepend(typeInfo)
		} else {
			superTypeInfos = superTypeInfos.Prepend(nil)
		}
		count++
		if !next.IsA(scanner.TokenTypeComma) {
			if isCloser(token) {
				break
			}
			if !looksLikeTypeParamOrArg(this.InDeclaration(), next) {
				break
			}
			next = this.ParseMissingComma(token, parser)
		}
	}
	listener.HandleTypeVariablesDefined(token, count)
	var token3 *scanner.Token = nil
	for typeStarts.IsNotEmpty() {
		var token2 *scanner.Token = typeStarts.Head
		var typeInfo TypeInfo = superTypeInfos.Head
		var variance *scanner.Token = variances.Head
		var extendsOrSuper *scanner.Token = nil
		var next2 *scanner.Token = nonNull(token2.Next)
		if typeInfo != nil {
			extendsOrSuper = next2
			token2 = typeInfo.EnsureTypeNotVoid(next2, parser)
			next2 = nonNull(token2.Next)
		} else {
			listener.HandleNoType(token2)
		}
		if token3 == nil {
			token3 = token2
		}
		listener.EndTypeVariable(next2, func() int { count--; return count }(), extendsOrSuper, variance)
		typeStarts = typeStarts.Tail
		superTypeInfos = superTypeInfos.Tail
		variances = variances.Tail
	}
	if !parseCloser(nonNull(token3)) {
		token3 = this.ParseUnexpectedEnd(token3, false, parser)
	}
	var endGroup *scanner.Token = nonNull(token3.Next)
	listener.EndTypeVariables(this.Start(), endGroup)
	return endGroup
}

func (this *ComplexTypeParamOrArgInfo) ParseMissingComma(token *scanner.Token, parser *Parser) *scanner.Token {
	var next *scanner.Token = nonNull(token.Next)
	parser.ReportRecoverableError(next, diag.ExpectedButGot.WithArguments(","))
	return parser.Rewriter().InsertToken(token, scanner.NewSyntheticToken(scanner.TokenTypeComma, next.CharOffset()))
}

func (this *ComplexTypeParamOrArgInfo) ParseUnexpectedEnd(token *scanner.Token, isArguments bool, parser *Parser) *scanner.Token {
	var next *scanner.Token = nonNull(token.Next)
	var errorReported bool = token.IsSynthetic() || (next.IsSynthetic() && !next.IsEOF())
	var typeFollowsExtends bool = false
	if next.IsA(scanner.KeywordExtends) {
		if !errorReported {
			parser.ReportRecoverableError(token, diag.ExpectedAfterButGot.WithArguments(">"))
			errorReported = true
		}
		token = next
		next = nonNull(token.Next)
		typeFollowsExtends = isValidNonRecordTypeReference(next)
		if parseCloser(token) {
			return token
		}
	}
	if typeFollowsExtends || next.IsA(scanner.KeywordDynamic) || next.IsA(scanner.KeywordVoid) || next.IsA(scanner.KeywordFunction) {
		var invalidType TypeInfo = computeType(token, true, false, false)
		if invalidType != noType {
			if !errorReported {
				parser.ReportRecoverableError(token, diag.ExpectedAfterButGot.WithArguments(">"))
				errorReported = true
			}
			var originalListener Listener = parser.Listener
			parser.Listener = NewForwardingListener(nil)
			token = invalidType.ParseType(token, parser)
			next = nonNull(token.Next)
			parser.Listener = originalListener
			if parseCloser(token) {
				return token
			}
		}
	}
	var invalidTypeVar TypeParamOrArgInfo = computeTypeParamOrArg(token, this.InDeclaration(), false)
	if invalidTypeVar != noTypeParamOrArg {
		if !errorReported {
			parser.ReportRecoverableError(token, diag.ExpectedAfterButGot.WithArguments(">"))
			errorReported = true
		}
		var originalListener Listener = parser.Listener
		parser.Listener = NewForwardingListener(nil)
		token = func() *scanner.Token {
			if isArguments {
				return invalidTypeVar.ParseArguments(token, parser)
			}
			return invalidTypeVar.ParseVariables(token, parser)
		}()
		next = nonNull(token.Next)
		parser.Listener = originalListener
		if parseCloser(token) {
			return token
		}
	}
	if next.IsA(scanner.TokenTypeOpenParen) && next.EndGroup() != nil {
		if !errorReported {
			parser.ReportRecoverableError(token, diag.ExpectedAfterButGot.WithArguments(">"))
			errorReported = true
		}
		token = nonNull(next.EndGroup())
		next = nonNull(token.Next)
		if parseCloser(token) {
			return token
		}
	}
	if !errorReported {
		parser.ReportRecoverableError(token, diag.ExpectedAfterButGot.WithArguments(">"))
	}
	if parseCloser(next) {
		return next
	}
	var endGroup *scanner.Token = this.Start().EndGroup()
	if endGroup != nil {
		for token.Next != endGroup && !token.IsEOF() && token.CharOffset() <= endGroup.CharOffset() {
			token = nonNull(token.Next)
		}
	} else {
		endGroup = syntheticGt(next)
		endGroup.SetNext(next)
		token.SetNext(endGroup)
	}
	return token
}

func (this *ComplexTypeParamOrArgInfo) Skip(token *scanner.Token) *scanner.Token {
	return nonNull(this.SkipEnd())
}

func (this *ComplexTypeParamOrArgInfo) String() string {
	return "ComplexTypeParamOrArgInfo(" + "start: " + dartStr(this.Start()) + ", " + "inDeclaration: " + strconv.FormatBool(this.InDeclaration()) + ", " + "allowsVariance: " + strconv.FormatBool(this.AllowsVariance()) + ", " + "typeArgumentCount: " + strconv.Itoa(this.TypeArgumentCount()) + ", " + "skipEnd: " + dartStr(this.SkipEnd()) + ", " + "recovered: " + strconv.FormatBool(this.Recovered()) + ")"
}

func isVariance(token *scanner.Token) bool {
	return token.IsA(scanner.KeywordIn) || token.IsA(scanner.KeywordInout) || token.IsA(scanner.KeywordOut)
}

func isCloser(token *scanner.Token) bool {
	return token.IsA(scanner.TokenTypeGt) || token.IsA(scanner.TokenTypeGtGt) || token.IsA(scanner.TokenTypeGtEq) || token.IsA(scanner.TokenTypeGtGtGt) || token.IsA(scanner.TokenTypeGtGtEq) || token.IsA(scanner.TokenTypeGtGtGtEq)
}

func parseCloser(beforeCloser *scanner.Token) bool {
	var unsplit *scanner.Token = nonNull(beforeCloser.Next)
	var split *scanner.Token = splitCloser(unsplit)
	if split == unsplit {
		return true
	} else if split == nil {
		return false
	}
	nonNull(split.Next).SetNext(nonNull(unsplit.Next))
	beforeCloser.SetNext(split)
	return true
}

func splitCloser(closer *scanner.Token) *scanner.Token {
	if closer.IsA(scanner.TokenTypeGt) {
		return closer
	} else if closer.IsA(scanner.TokenTypeGtGt) {
		return splitGtGt(closer)
	} else if closer.IsA(scanner.TokenTypeGtEq) {
		return splitGtEq(closer)
	} else if closer.IsA(scanner.TokenTypeGtGtGt) {
		return splitGtFromGtGtGt(closer)
	} else if closer.IsA(scanner.TokenTypeGtGtEq) {
		return splitGtFromGtGtEq(closer)
	} else if closer.IsA(scanner.TokenTypeGtGtGtEq) {
		return splitGtFromGtGtGtEq(closer)
	}
	return nil
}

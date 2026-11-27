// Port of type_info.dart.

package parser

import (
	"github.com/codenameakshay/dartgo/internal/scanner"
)

type TypeInfo interface {
	EnsureTypeNotVoid(token *scanner.Token, parser *Parser) *scanner.Token
	EnsureTypeOrVoid(token *scanner.Token, parser *Parser) *scanner.Token
	ParseTypeNotVoid(token *scanner.Token, parser *Parser) *scanner.Token
	ParseType(token *scanner.Token, parser *Parser) *scanner.Token
	SkipType(token *scanner.Token) *scanner.Token
	AsNonNullable() TypeInfo
	CouldBeExpression() bool
	IsNullable() bool
	IsFunctionType() bool
	HasTypeArguments() bool
	Recovered() bool
}

type typeParamOrArgInfoBase struct {
	selfTypeParamOrArgInfo TypeParamOrArgInfo
}

type TypeParamOrArgInfo interface {
	ParseArguments(token *scanner.Token, parser *Parser) *scanner.Token
	ParseVariables(token *scanner.Token, parser *Parser) *scanner.Token
	Skip(token *scanner.Token) *scanner.Token
	IsSimpleTypeArgument() bool
	TypeArgumentCount() int
	Recovered() bool
	TypeInfo() TypeInfo
}

func (this *typeParamOrArgInfoBase) initTypeParamOrArgInfoBase() {
}

func (this *typeParamOrArgInfoBase) IsSimpleTypeArgument() bool {
	return false
}

func (this *typeParamOrArgInfoBase) Recovered() bool {
	return false
}

func (this *typeParamOrArgInfoBase) TypeInfo() TypeInfo {
	panic("Internal error: " + dartStr(dartTypeName(this)) + " is not a SimpleTypeArgument.")
}

var noType TypeInfo = NewNoType()

var noTypeParamOrArg TypeParamOrArgInfo = NewNoTypeParamOrArg()

var voidType TypeInfo = NewVoidType()

func isGeneralizedFunctionType(token *scanner.Token) bool {
	return token.IsA(scanner.KeywordFunction) && (nonNull(token.Next).IsA(scanner.TokenTypeLt) || nonNull(token.Next).IsA(scanner.TokenTypeOpenParen))
}

func isPossibleRecordType(token *scanner.Token) bool {
	return token.IsA(scanner.TokenTypeOpenParen) && token.EndGroup() != nil && !nonNull(token.EndGroup()).IsSynthetic()
}

func isValidNonRecordTypeReference(token *scanner.Token) bool {
	var type_ *scanner.TokenType = token.Type
	var kind int = type_.Kind
	if scanner.IDENTIFIER_TOKEN == kind {
		return true
	}
	if scanner.KEYWORD_TOKEN == kind {
		return type_.IsPseudo() || (type_.IsBuiltIn() && nonNull(token.Next).IsA(scanner.TokenTypePeriod)) || type_.IsA(scanner.KeywordDynamic) || type_.IsA(scanner.KeywordFunction) || type_.IsA(scanner.KeywordVoid)
	}
	return false
}

func computeType(token *scanner.Token, required bool, inDeclaration bool, acceptKeywordForSimpleType bool) TypeInfo {
	var next *scanner.Token = nonNull(token.Next)
	if !isValidNonRecordTypeReference(next) && !isPossibleRecordType(next) {
		if next.Type.IsBuiltIn() {
			var typeParamOrArg TypeParamOrArgInfo = computeTypeParamOrArg(next, inDeclaration, false)
			if typeParamOrArg != noTypeParamOrArg {
				if required || looksLikeName(nonNull(typeParamOrArg.Skip(next).Next)) {
					return func() *ComplexTypeInfo {
						_c := NewComplexTypeInfo(token, typeParamOrArg).ComputeBuiltinOrVarAsType(required)
						_c.SetRecovered(true)
						return _c
					}()
				}
			} else if required || isGeneralizedFunctionType(nonNull(next.Next)) {
				var value *string = next.StringValue()
				if !(strEq(strp("get"), value)) && !(strEq(strp("set"), value)) && !(strEq(strp("factory"), value)) && !(strEq(strp("operator"), value)) && !((strEq(strp("typedef"), value)) && nonNull(next.Next).IsIdentifier()) {
					return func() *ComplexTypeInfo {
						_c := NewComplexTypeInfo(token, typeParamOrArg).ComputeBuiltinOrVarAsType(required)
						_c.SetRecovered(true)
						return _c
					}()
				}
			}
		} else if required {
			if next.IsA(scanner.TokenTypePeriod) {
				var result TypeInfo = NewComplexTypeInfo(token, computeTypeParamOrArg(next, inDeclaration, false)).ComputePrefixedType(required)
				if func() bool { _, ok := any(result).(*ComplexTypeInfo); return ok }() {
					result.(*ComplexTypeInfo).SetRecovered(true)
				}
				return result
			} else if next.IsA(scanner.KeywordVar) && isAnyOf(nonNull(next.Next), []*scanner.TokenType{scanner.TokenTypeLt, scanner.TokenTypeComma, scanner.TokenTypeGt}) {
				return func() *ComplexTypeInfo {
					_c := NewComplexTypeInfo(token, computeTypeParamOrArg(next, inDeclaration, false)).ComputeBuiltinOrVarAsType(required)
					_c.SetRecovered(true)
					return _c
				}()
			}
		}
		return noType
	}
	if next.IsA(scanner.KeywordVoid) {
		next = nonNull(next.Next)
		if isGeneralizedFunctionType(next) {
			return NewComplexTypeInfo(token, noTypeParamOrArg).ComputeVoidGFT(required)
		}
		return voidType
	}
	if isGeneralizedFunctionType(next) {
		return NewComplexTypeInfo(token, noTypeParamOrArg).ComputeNoTypeGFT(token, required)
	}
	if isPossibleRecordType(next) {
		var after *scanner.Token = nonNull(nonNull(next.EndGroup()).Next)
		if isGeneralizedFunctionType(after) {
			return NewComplexTypeInfo(token, noTypeParamOrArg).ComputeRecordTypeGFT(required)
		}
		if after.IsA(scanner.TokenTypeQuestion) && isGeneralizedFunctionType(nonNull(after.Next)) {
			return NewComplexTypeInfo(token, noTypeParamOrArg).ComputeRecordTypeQuestionGFT(required)
		}
		return NewComplexTypeInfo(token, noTypeParamOrArg).ComputeRecordType(required)
	}
	var typeParamOrArg TypeParamOrArgInfo = computeTypeParamOrArg(next, inDeclaration, false)
	if typeParamOrArg != noTypeParamOrArg {
		if typeParamOrArg.IsSimpleTypeArgument() {
			next = nonNull(typeParamOrArg.Skip(next).Next)
			if next.IsA(scanner.TokenTypeQuestion) {
				next = nonNull(next.Next)
				if !isGeneralizedFunctionType(next) {
					if (required || looksLikeName(next)) && typeParamOrArg == simpleTypeArgument1 {
						return simpleNullableTypeWith1Argument
					}
					return noType
				}
			} else if !isGeneralizedFunctionType(next) {
				if required || looksLikeName(next) {
					return typeParamOrArg.TypeInfo()
				}
				return noType
			}
		}
		return NewComplexTypeInfo(token, typeParamOrArg).ComputeSimpleWithTypeArguments(required)
	}
	next = nonNull(next.Next)
	if next.IsA(scanner.TokenTypePeriod) {
		next = nonNull(next.Next)
		if isValidNonRecordTypeReference(next) {
			typeParamOrArg = computeTypeParamOrArg(next, inDeclaration, false)
			next = nonNull(next.Next)
			if typeParamOrArg == noTypeParamOrArg {
				if next.IsA(scanner.TokenTypeQuestion) {
					next = nonNull(next.Next)
					if !isGeneralizedFunctionType(next) {
						if required || looksLikeName(next) {
						} else {
							return noType
						}
					}
				} else {
					if !isGeneralizedFunctionType(next) {
						if required || looksLikeName(next) {
							return prefixedType
						} else {
							return noType
						}
					}
				}
			}
			return NewComplexTypeInfo(token, typeParamOrArg).ComputePrefixedType(required)
		}
		if required {
			typeParamOrArg = computeTypeParamOrArg(nonNull(nonNull(token.Next).Next), inDeclaration, false)
			return NewComplexTypeInfo(token, typeParamOrArg).ComputePrefixedType(required)
		}
		return noType
	}
	if isGeneralizedFunctionType(next) {
		return NewComplexTypeInfo(token, noTypeParamOrArg).ComputeIdentifierGFT(required)
	}
	if next.IsA(scanner.TokenTypeQuestion) {
		next = nonNull(next.Next)
		if isGeneralizedFunctionType(next) {
			return NewComplexTypeInfo(token, noTypeParamOrArg).ComputeIdentifierQuestionGFT(required)
		} else if required || looksLikeName(next) {
			return simpleNullableType
		}
	} else if required || looksLikeName(next) || (acceptKeywordForSimpleType && next.IsKeywordOrIdentifier() && isOkNextValueInFormalParameter(nonNull(next.Next))) {
		return simpleType
	}
	return noType
}

func computeVariablePatternType(token *scanner.Token, required bool) TypeInfo {
	var typeInfo TypeInfo = computeType(token, required, false, false)
	var afterType *scanner.Token = typeInfo.SkipType(token)
	if !(afterType == token) {
		var next *scanner.Token = nonNull(afterType.Next)
		if next.IsIdentifier() {
			if next.IsA(scanner.KeywordAs) || next.IsA(scanner.KeywordWhen) {
				return noType
			}
		}
	}
	return typeInfo
}

func computeTypeParamOrArg(token *scanner.Token, inDeclaration bool, allowsVariance bool) TypeParamOrArgInfo {
	var beginGroup *scanner.Token = nonNull(token.Next)
	if !beginGroup.IsA(scanner.TokenTypeLt) {
		return noTypeParamOrArg
	}
	return computeTypeParamOrArgImpl(token, beginGroup, inDeclaration, allowsVariance)
}

func computeTypeParamOrArgImpl(token *scanner.Token, beginGroup *scanner.Token, inDeclaration bool, allowsVariance bool) TypeParamOrArgInfo {
	var next *scanner.Token = nonNull(beginGroup.Next)
	if next.Kind() == scanner.IDENTIFIER_TOKEN || next.Type.IsPseudo() {
		if nonNull(next.Next).IsA(scanner.TokenTypeGt) {
			return simpleTypeArgument1
		} else if nonNull(next.Next).IsA(scanner.TokenTypeGtGt) {
			return simpleTypeArgument1GtGt
		} else if nonNull(next.Next).IsA(scanner.TokenTypeGtEq) {
			return simpleTypeArgument1GtEq
		}
	} else if next.IsA(scanner.TokenTypeOpenParen) {
		var recordType bool = false
		if isPossibleRecordType(next) {
			var type_ TypeInfo = computeType(beginGroup, false, false, false)
			if func() bool { _, ok := any(type_).(*ComplexTypeInfo); return ok }() && (type_.(*ComplexTypeInfo).IsRecordType() || type_.(*ComplexTypeInfo).GftReturnTypeHasRecordType()) && !type_.(*ComplexTypeInfo).Recovered() {
				recordType = true
			}
		}
		if !recordType {
			return noTypeParamOrArg
		}
	}
	return NewComplexTypeParamOrArgInfo(token, inDeclaration, allowsVariance).Compute()
}

func computeMethodTypeArguments(token *scanner.Token) TypeParamOrArgInfo {
	var typeArg TypeParamOrArgInfo = computeTypeParamOrArg(token, false, false)
	return func() TypeParamOrArgInfo {
		if mayFollowTypeArgs(nonNull(typeArg.Skip(token).Next).TypeIndex()) && !typeArg.Recovered() {
			return typeArg
		}
		return noTypeParamOrArg
	}()
}

var illegalPatternIdentifiers map[string]struct{} = map[string]struct{}{"when": {}, "as": {}}

func mayFollowTypeArgs(tokenTypeIndex int) bool {
	var table []bool = []bool{true, false, false, false, false, false, false, false, false, false, false, false, false, false, false, false, false, false, true, false, false, false, false, false, true, true, false, false, true, true, true, false, true, false, false, false, false, false, false, false, false, false, false, false, false, false, false, false, false, false, false, false, true, false, false, false, true, false, false, false, false, false, false, false, false, true, false, false, false, false, false, false, false, false, false, false, false, false, false, false, false, false, false, false, false, false, false, false, false, false, false, false, false, false, false, false, false, false, false, false, false, false, false, false, false, false, false, false, false, false, false, false, false, false, false, false, false, false, false, false, false, false, false, false, false, false, false, false, false, false, false, false, false, false, false, false, false, false, false, false, false, false, false, false, false, false, false, false, false, false, false, false, false, false, false, false, false, false, false, false, false, false, false, false, false, false, false, false, false, false, false, false, false, false, false, false, false, false, false, false, false, false, false, false, false, false, false, false, false, false, false, false, false, false, false, false, false, false, false, false, false, false, false, false, false, false, false, false, false, false, false, false, false, false, false, false, false, false, false, false, false, false, false, false, false, false, false, false, false, false, false, false, false, false, false, false, false, false, false, false, false, false, false, false, false, false, false, false, false, false, false, false, false, false, false, false}
	return table[tokenTypeIndex]
}

func mayFollowTypeArgs_helper_for_testing(tokenTypeIndex int) bool {
	return tokenTypeIndex == scanner.TokenTypeOpenParen.Index || tokenTypeIndex == scanner.TokenTypePeriod.Index || tokenTypeIndex == scanner.TokenTypeEqEq.Index || tokenTypeIndex == scanner.TokenTypeBangEq.Index || tokenTypeIndex == scanner.TokenTypeCloseParen.Index || tokenTypeIndex == scanner.TokenTypeCloseSquareBracket.Index || tokenTypeIndex == scanner.TokenTypeCloseCurlyBracket.Index || tokenTypeIndex == scanner.TokenTypeSemicolon.Index || tokenTypeIndex == scanner.TokenTypeColon.Index || tokenTypeIndex == scanner.TokenTypeComma.Index || tokenTypeIndex == scanner.TokenTypeEof.Index
}

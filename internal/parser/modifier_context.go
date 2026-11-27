// Port of modifier_context.dart.

package parser

import (
	"github.com/codenameakshay/dartgo/internal/parser/diag"
	"github.com/codenameakshay/dartgo/internal/scanner"
)

func isModifier(token *scanner.Token) bool {
	if !token.IsModifier() {
		return false
	} else if token.Type.IsBuiltIn() {
		var next *scanner.Token = nonNull(token.Next)
		var keyword *scanner.TokenType = next.Keyword()
		if keyword == nil && !next.IsIdentifier() || keyword == scanner.KeywordIn {
			if next.IsA(scanner.TokenTypeOpenParen) {
				var afterGroup *scanner.Token = nonNull(nonNull(next.EndGroup()).Next)
				if afterGroup.IsIdentifier() || thisOrSuperWithDot(afterGroup) {
					return true
				} else if afterGroup.IsA(scanner.TokenTypeQuestion) && (nonNull(afterGroup.Next).IsIdentifier() || thisOrSuperWithDot(nonNull(afterGroup.Next))) {
					return true
				}
			}
			return false
		}
	}
	return true
}

func thisOrSuperWithDot(token *scanner.Token) bool {
	if token.IsA(scanner.KeywordThis) || token.IsA(scanner.KeywordSuper) {
		return nonNull(token.Next).IsA(scanner.TokenTypePeriod)
	}
	return false
}

type ModifierContext struct {
	Parser         *Parser
	AbstractToken  *scanner.Token
	AugmentToken   *scanner.Token
	ConstToken     *scanner.Token
	CovariantToken *scanner.Token
	ExternalToken  *scanner.Token
	FinalToken     *scanner.Token
	LateToken      *scanner.Token
	RequiredToken  *scanner.Token
	StaticToken    *scanner.Token
	VarToken       *scanner.Token
	afterFactory   bool
}

func (this *ModifierContext) initModifierContext(parser *Parser) {
	this.afterFactory = false
	this.Parser = parser
}

func NewModifierContext(parser *Parser) *ModifierContext {
	this := &ModifierContext{}
	this.initModifierContext(parser)
	return this
}

func (this *ModifierContext) SetStaticOrCovariant(staticOrCovariant *scanner.Token) {
	if staticOrCovariant == nil {
		this.CovariantToken = nil
		this.StaticToken = nil
	} else if staticOrCovariant.IsA(scanner.KeywordCovariant) {
		this.CovariantToken = staticOrCovariant
		this.StaticToken = nil
	} else if staticOrCovariant.IsA(scanner.KeywordStatic) {
		this.CovariantToken = nil
		this.StaticToken = staticOrCovariant
	} else {
		panic("Internal error: " + "Unexpected staticOrCovariant '" + dartStr(staticOrCovariant) + "'.")
	}
}

func (this *ModifierContext) VarFinalOrConst() *scanner.Token {
	return func() *scanner.Token {
		if _v := func() *scanner.Token {
			if _v := this.VarToken; _v != nil {
				return _v
			}
			return this.FinalToken
		}(); _v != nil {
			return _v
		}
		return this.ConstToken
	}()
}

func (this *ModifierContext) SetVarFinalOrConst(varFinalOrConst *scanner.Token) {
	if varFinalOrConst == nil {
		this.VarToken = nil
		this.FinalToken = nil
		this.ConstToken = nil
	} else if varFinalOrConst.IsA(scanner.KeywordVar) {
		this.VarToken = varFinalOrConst
		this.FinalToken = nil
		this.ConstToken = nil
	} else if varFinalOrConst.IsA(scanner.KeywordFinal) {
		this.VarToken = nil
		this.FinalToken = varFinalOrConst
		this.ConstToken = nil
	} else if varFinalOrConst.IsA(scanner.KeywordConst) {
		this.VarToken = nil
		this.FinalToken = nil
		this.ConstToken = varFinalOrConst
	} else {
		panic("Internal error: Unexpected varFinalOrConst '" + dartStr(varFinalOrConst) + "'.")
	}
}

func (this *ModifierContext) ParseClassModifiers(token *scanner.Token, keyword *scanner.Token) *scanner.Token {
	token = this.parseModifiers(token)
	if this.ConstToken != nil {
		this.ReportTopLevelModifierError(nonNull(this.ConstToken), keyword)
	}
	if this.ExternalToken != nil {
		this.ReportTopLevelModifierError(nonNull(this.ExternalToken), keyword)
	}
	this.ReportExtraneousModifier(this.CovariantToken)
	this.ReportExtraneousModifier(this.LateToken)
	this.ReportExtraneousModifier(this.RequiredToken)
	this.ReportExtraneousModifier(this.StaticToken)
	this.ReportExtraneousModifier(this.VarToken)
	return token
}

func (this *ModifierContext) ParseEnumModifiers(token *scanner.Token, keyword *scanner.Token) *scanner.Token {
	token = this.parseModifiers(token)
	this.ReportTopLevelModifierError(this.ConstToken, keyword)
	this.ReportTopLevelModifierError(this.ExternalToken, keyword)
	this.ReportExtraneousModifier(this.AbstractToken)
	this.ReportExtraneousModifier(this.CovariantToken)
	this.ReportExtraneousModifier(this.LateToken)
	this.ReportExtraneousModifier(this.RequiredToken)
	this.ReportExtraneousModifier(this.StaticToken)
	this.ReportExtraneousModifier(this.VarToken)
	return token
}

func (this *ModifierContext) ParseExtensionModifiers(token *scanner.Token, keyword *scanner.Token) *scanner.Token {
	token = this.parseModifiers(token)
	this.ReportTopLevelModifierError(this.ConstToken, keyword)
	this.ReportTopLevelModifierError(this.ExternalToken, keyword)
	this.ReportExtraneousModifier(this.AbstractToken)
	this.ReportExtraneousModifier(this.CovariantToken)
	this.ReportExtraneousModifier(this.LateToken)
	this.ReportExtraneousModifier(this.RequiredToken)
	this.ReportExtraneousModifier(this.StaticToken)
	this.ReportExtraneousModifier(this.VarToken)
	return token
}

func (this *ModifierContext) ParseMixinModifiers(token *scanner.Token, keyword *scanner.Token) *scanner.Token {
	token = this.parseModifiers(token)
	this.ReportTopLevelModifierError(this.ConstToken, keyword)
	this.ReportTopLevelModifierError(this.ExternalToken, keyword)
	this.ReportExtraneousModifier(this.AbstractToken)
	this.ReportExtraneousModifier(this.CovariantToken)
	this.ReportExtraneousModifier(this.LateToken)
	this.ReportExtraneousModifier(this.RequiredToken)
	this.ReportExtraneousModifier(this.StaticToken)
	this.ReportExtraneousModifier(this.VarToken)
	return token
}

func (this *ModifierContext) ParseTopLevelKeywordModifiers(token *scanner.Token, keyword *scanner.Token) *scanner.Token {
	token = this.parseModifiers(token)
	this.ReportTopLevelModifierError(this.ConstToken, keyword)
	this.ReportTopLevelModifierError(this.ExternalToken, keyword)
	this.ReportExtraneousModifier(this.AbstractToken)
	this.ReportExtraneousModifier(this.AugmentToken)
	this.ReportExtraneousModifier(this.CovariantToken)
	this.ReportExtraneousModifier(this.FinalToken)
	this.ReportExtraneousModifier(this.LateToken)
	this.ReportExtraneousModifier(this.RequiredToken)
	this.ReportExtraneousModifier(this.StaticToken)
	this.ReportExtraneousModifier(this.VarToken)
	return token
}

func (this *ModifierContext) ParseClassMemberModifiers(token *scanner.Token) *scanner.Token {
	token = this.parseModifiers(token)
	this.ReportExtraneousModifier(this.RequiredToken)
	return token
}

func (this *ModifierContext) ParseFormalParameterModifiers(token *scanner.Token, parameterKind FormalParameterKind, memberKind MemberKind) *scanner.Token {
	token = this.parseModifiers(token)
	if memberKind == MemberKindPrimaryConstructor {
		if !parameterKind.IsNamed() {
			this.ReportExtraneousModifier(this.RequiredToken)
		}
	} else {
		if parameterKind != FormalParameterKindOptionalNamed {
			this.ReportExtraneousModifier(this.RequiredToken)
		}
	}
	switch memberKind {
	case MemberKindStaticMethod, MemberKindTopLevelMethod, MemberKindAnonymousMethod:
		this.ReportExtraneousModifier(this.CovariantToken)
	case MemberKindExtensionNonStaticMethod, MemberKindExtensionStaticMethod:
		this.ReportExtraneousModifierInExtension(this.CovariantToken)
	case MemberKindExtensionTypeNonStaticMethod, MemberKindExtensionTypeStaticMethod:
		this.ReportExtraneousModifierInExtensionType(this.CovariantToken)
	case MemberKindPrimaryConstructor:
		if this.CovariantToken != nil {
			if this.Parser.IsPrimaryConstructorsFeatureEnabled {
				if this.VarFinalOrConst() == nil || !nonNull(this.VarFinalOrConst()).IsA(scanner.KeywordVar) {
					this.Parser.ReportRecoverableError(nonNull(this.CovariantToken), diag.InvalidCovariantModifierInPrimaryConstructor)
				}
			} else {
				this.Parser.ReportRecoverableErrorWithToken(nonNull(this.CovariantToken), diag.ExtraneousModifierInPrimaryConstructor)
			}
		}
	case MemberKindCatch, MemberKindFactory, MemberKindFunctionTypeAlias, MemberKindFunctionTypedParameter, MemberKindGeneralizedFunctionType, MemberKindLocal, MemberKindNonStaticMethod, MemberKindNonStaticField, MemberKindStaticField, MemberKindTopLevelField:
	}
	if this.ConstToken != nil {
		this.ReportExtraneousModifier(this.ConstToken)
	} else if memberKind == MemberKindGeneralizedFunctionType {
		if this.VarFinalOrConst() != nil {
			this.Parser.ReportRecoverableError(nonNull(this.VarFinalOrConst()), diag.FunctionTypedParameterVar)
		}
	}
	this.ReportExtraneousModifier(this.AbstractToken)
	this.ReportExtraneousModifier(this.ExternalToken)
	this.ReportExtraneousModifier(this.LateToken)
	this.ReportExtraneousModifier(this.StaticToken)
	return token
}

func (this *ModifierContext) ParseLibraryDirectiveModifiers(token *scanner.Token, keyword *scanner.Token) *scanner.Token {
	token = this.parseModifiers(token)
	this.ReportTopLevelModifierError(this.ConstToken, keyword)
	this.ReportTopLevelModifierError(this.ExternalToken, keyword)
	this.ReportExtraneousModifier(this.AbstractToken)
	this.ReportExtraneousModifier(this.CovariantToken)
	this.ReportExtraneousModifier(this.FinalToken)
	this.ReportExtraneousModifier(this.LateToken)
	this.ReportExtraneousModifier(this.RequiredToken)
	this.ReportExtraneousModifier(this.StaticToken)
	this.ReportExtraneousModifier(this.VarToken)
	return token
}

func (this *ModifierContext) ParseModifiersAfterFactory(token *scanner.Token) *scanner.Token {
	this.afterFactory = true
	token = this.parseModifiers(token)
	if this.AbstractToken != nil {
		this.Parser.ReportRecoverableError(nonNull(this.AbstractToken), diag.AbstractClassMember)
	}
	this.ReportExtraneousModifier(this.LateToken)
	this.ReportExtraneousModifier(this.RequiredToken)
	return token
}

func (this *ModifierContext) ParseTopLevelMemberModifiers(token *scanner.Token) *scanner.Token {
	token = this.parseModifiers(token)
	this.ReportExtraneousModifier(this.CovariantToken)
	this.ReportExtraneousModifier(this.RequiredToken)
	this.ReportExtraneousModifier(this.StaticToken)
	return token
}

func (this *ModifierContext) ParseTypedefModifiers(token *scanner.Token, keyword *scanner.Token) *scanner.Token {
	token = this.parseModifiers(token)
	this.ReportTopLevelModifierError(this.ConstToken, keyword)
	this.ReportTopLevelModifierError(this.ExternalToken, keyword)
	this.ReportExtraneousModifier(this.AbstractToken)
	this.ReportExtraneousModifier(this.CovariantToken)
	this.ReportExtraneousModifier(this.FinalToken)
	this.ReportExtraneousModifier(this.LateToken)
	this.ReportExtraneousModifier(this.RequiredToken)
	this.ReportExtraneousModifier(this.StaticToken)
	this.ReportExtraneousModifier(this.VarToken)
	return token
}

func (this *ModifierContext) ParseVariableDeclarationModifiers(token *scanner.Token) *scanner.Token {
	token = this.parseModifiers(token)
	this.ReportExtraneousModifier(this.AbstractToken)
	this.ReportExtraneousModifier(this.CovariantToken)
	this.ReportExtraneousModifier(this.ExternalToken)
	this.ReportExtraneousModifier(this.RequiredToken)
	this.ReportExtraneousModifier(this.StaticToken)
	this.ReportExtraneousModifier(this.AugmentToken)
	return token
}

func (this *ModifierContext) parseModifiers(token *scanner.Token) *scanner.Token {
	var next *scanner.Token = nonNull(token.Next)
	for {
		var value *string = next.StringValue()
		if isModifier(next) {
			if strEq(strp("abstract"), value) {
				token = this.parseAbstract(token)
			} else if strEq(strp("augment"), value) {
				token = this.parseAugment(token)
			} else if strEq(strp("const"), value) {
				token = this.parseConst(token)
			} else if strEq(strp("covariant"), value) {
				token = this.parseCovariant(token)
			} else if strEq(strp("external"), value) {
				token = this.parseExternal(token)
			} else if strEq(strp("final"), value) {
				token = this.parseFinal(token)
			} else if strEq(strp("late"), value) {
				token = this.parseLate(token)
			} else if strEq(strp("required"), value) {
				token = this.parseRequired(token)
			} else if strEq(strp("static"), value) {
				token = this.parseStatic(token)
			} else if strEq(strp("var"), value) {
				token = this.parseVar(token)
			} else {
				panic("Internal Error: Unhandled modifier: " + dartStr(value))
			}
		} else if this.afterFactory && (strEq(strp("factory"), value)) {
			this.Parser.ReportRecoverableErrorWithToken(next, diag.DuplicatedModifier)
			token = next
		} else {
			break
		}
		next = nonNull(token.Next)
	}
	return token
}

func (this *ModifierContext) parseAbstract(token *scanner.Token) *scanner.Token {
	var next *scanner.Token = nonNull(token.Next)
	if this.AbstractToken == nil {
		this.AbstractToken = next
		if this.VarFinalOrConst() != nil {
			this.ReportModifierOutOfOrder(next, nonNull(this.VarFinalOrConst()).Lexeme())
		} else if this.CovariantToken != nil {
			this.ReportModifierOutOfOrder(next, nonNull(this.CovariantToken).Lexeme())
		}
		return next
	}
	this.Parser.ReportRecoverableErrorWithToken(next, diag.DuplicatedModifier)
	return next
}

func (this *ModifierContext) parseAugment(token *scanner.Token) *scanner.Token {
	var next *scanner.Token = nonNull(token.Next)
	if this.AugmentToken == nil {
		this.AugmentToken = next
		if this.VarFinalOrConst() != nil {
			this.ReportModifierOutOfOrder(next, nonNull(this.VarFinalOrConst()).Lexeme())
		} else if this.AbstractToken != nil {
			this.ReportModifierOutOfOrder(next, nonNull(this.AbstractToken).Lexeme())
		} else if this.ConstToken != nil {
			this.ReportModifierOutOfOrder(next, nonNull(this.ConstToken).Lexeme())
		} else if this.CovariantToken != nil {
			this.ReportModifierOutOfOrder(next, nonNull(this.CovariantToken).Lexeme())
		} else if this.FinalToken != nil {
			this.ReportModifierOutOfOrder(next, nonNull(this.FinalToken).Lexeme())
		} else if this.LateToken != nil {
			this.ReportModifierOutOfOrder(next, nonNull(this.LateToken).Lexeme())
		} else if this.StaticToken != nil {
			this.ReportModifierOutOfOrder(next, nonNull(this.StaticToken).Lexeme())
		} else if this.ExternalToken != nil {
			this.ReportConflictingModifiers(next, nonNull(this.ExternalToken))
		}
		return next
	}
	this.Parser.ReportRecoverableErrorWithToken(next, diag.DuplicatedModifier)
	return next
}

func (this *ModifierContext) parseConst(token *scanner.Token) *scanner.Token {
	var next *scanner.Token = nonNull(token.Next)
	if this.VarFinalOrConst() == nil && this.CovariantToken == nil {
		this.ConstToken = next
		if this.afterFactory {
			this.ReportModifierOutOfOrder(next, "factory")
		} else if this.LateToken != nil {
			this.ReportConflictingModifiers(next, nonNull(this.LateToken))
		}
		return next
	}
	if this.ConstToken != nil {
		this.Parser.ReportRecoverableErrorWithToken(next, diag.DuplicatedModifier)
	} else if this.CovariantToken != nil {
		this.ReportConflictingModifiers(next, nonNull(this.CovariantToken))
	} else if this.FinalToken != nil {
		this.Parser.ReportRecoverableError(next, diag.ConstAndFinal)
	} else if this.VarToken != nil {
		this.ReportConflictingModifiers(next, nonNull(this.VarToken))
	} else {
		panic("Internal Error: Unexpected varFinalOrConst: " + dartStr(this.VarFinalOrConst()))
	}
	return next
}

func (this *ModifierContext) parseCovariant(token *scanner.Token) *scanner.Token {
	var next *scanner.Token = nonNull(token.Next)
	if this.ConstToken == nil && this.CovariantToken == nil && this.StaticToken == nil && !this.afterFactory {
		this.CovariantToken = next
		if this.VarToken != nil {
			this.ReportModifierOutOfOrder(next, nonNull(this.VarToken).Lexeme())
		} else if this.FinalToken != nil {
			this.ReportModifierOutOfOrder(next, nonNull(this.FinalToken).Lexeme())
		} else if this.LateToken != nil {
			this.ReportModifierOutOfOrder(next, nonNull(this.LateToken).Lexeme())
		}
		return next
	}
	if this.CovariantToken != nil {
		this.Parser.ReportRecoverableErrorWithToken(next, diag.DuplicatedModifier)
	} else if this.afterFactory {
		this.ReportExtraneousModifier(next)
	} else if this.ConstToken != nil {
		this.ReportConflictingModifiers(next, nonNull(this.ConstToken))
	} else if this.StaticToken != nil {
		this.Parser.ReportRecoverableError(next, diag.CovariantAndStatic)
	} else {
		panic("Internal Error: Unhandled recovery: " + dartStr(next))
	}
	return next
}

func (this *ModifierContext) parseExternal(token *scanner.Token) *scanner.Token {
	var next *scanner.Token = nonNull(token.Next)
	if this.ExternalToken == nil {
		this.ExternalToken = next
		if this.afterFactory {
			this.ReportModifierOutOfOrder(next, "factory")
		} else if this.ConstToken != nil {
			this.ReportModifierOutOfOrder(next, nonNull(this.ConstToken).Lexeme())
		} else if this.StaticToken != nil {
			this.ReportModifierOutOfOrder(next, nonNull(this.StaticToken).Lexeme())
		} else if this.LateToken != nil {
			this.ReportModifierOutOfOrder(next, nonNull(this.LateToken).Lexeme())
		} else if this.VarFinalOrConst() != nil {
			this.ReportModifierOutOfOrder(next, nonNull(this.VarFinalOrConst()).Lexeme())
		} else if this.CovariantToken != nil {
			this.ReportModifierOutOfOrder(next, nonNull(this.CovariantToken).Lexeme())
		} else if this.AugmentToken != nil {
			this.ReportConflictingModifiers(next, nonNull(this.AugmentToken))
		}
		return next
	}
	this.Parser.ReportRecoverableErrorWithToken(next, diag.DuplicatedModifier)
	return next
}

func (this *ModifierContext) parseFinal(token *scanner.Token) *scanner.Token {
	var next *scanner.Token = nonNull(token.Next)
	if this.VarFinalOrConst() == nil && !this.afterFactory {
		this.FinalToken = next
		return next
	}
	if this.FinalToken != nil {
		this.Parser.ReportRecoverableErrorWithToken(next, diag.DuplicatedModifier)
	} else if this.afterFactory {
		this.ReportExtraneousModifier(next)
	} else if this.ConstToken != nil {
		this.Parser.ReportRecoverableError(next, diag.ConstAndFinal)
	} else if this.VarToken != nil {
		this.Parser.ReportRecoverableError(next, diag.FinalAndVar)
	} else if this.LateToken != nil {
		this.ReportModifierOutOfOrder(next, nonNull(this.LateToken).Lexeme())
	} else {
		panic("Internal Error: Unexpected varFinalOrConst: " + dartStr(this.VarFinalOrConst()))
	}
	return next
}

func (this *ModifierContext) parseLate(token *scanner.Token) *scanner.Token {
	var next *scanner.Token = nonNull(token.Next)
	if this.LateToken == nil {
		this.LateToken = next
		if this.ConstToken != nil {
			this.ReportConflictingModifiers(next, nonNull(this.ConstToken))
		} else if this.VarToken != nil {
			this.ReportModifierOutOfOrder(next, nonNull(this.VarToken).Lexeme())
		} else if this.FinalToken != nil {
			this.ReportModifierOutOfOrder(next, nonNull(this.FinalToken).Lexeme())
		}
		return next
	}
	this.Parser.ReportRecoverableErrorWithToken(next, diag.DuplicatedModifier)
	return next
}

func (this *ModifierContext) parseRequired(token *scanner.Token) *scanner.Token {
	var next *scanner.Token = nonNull(token.Next)
	if this.RequiredToken == nil {
		this.RequiredToken = next
		if this.ConstToken != nil {
			this.ReportModifierOutOfOrder(nonNull(this.RequiredToken), nonNull(this.ConstToken).Lexeme())
		} else if this.CovariantToken != nil {
			this.ReportModifierOutOfOrder(nonNull(this.RequiredToken), nonNull(this.CovariantToken).Lexeme())
		} else if this.FinalToken != nil {
			this.ReportModifierOutOfOrder(nonNull(this.RequiredToken), nonNull(this.FinalToken).Lexeme())
		} else if this.VarToken != nil {
			this.ReportModifierOutOfOrder(nonNull(this.RequiredToken), nonNull(this.VarToken).Lexeme())
		}
		return next
	}
	this.Parser.ReportRecoverableErrorWithToken(next, diag.DuplicatedModifier)
	return next
}

func (this *ModifierContext) parseStatic(token *scanner.Token) *scanner.Token {
	var next *scanner.Token = nonNull(token.Next)
	if this.CovariantToken == nil && this.StaticToken == nil && !this.afterFactory {
		this.StaticToken = next
		if this.AbstractToken != nil && this.Parser.IsAugmentationsFeatureEnabled {
			this.ReportModifierOutOfOrder(next, nonNull(this.AbstractToken).Lexeme())
		} else if this.ConstToken != nil {
			this.ReportModifierOutOfOrder(next, nonNull(this.ConstToken).Lexeme())
		} else if this.FinalToken != nil {
			this.ReportModifierOutOfOrder(next, nonNull(this.FinalToken).Lexeme())
		} else if this.LateToken != nil {
			this.ReportModifierOutOfOrder(next, nonNull(this.LateToken).Lexeme())
		} else if this.VarToken != nil {
			this.ReportModifierOutOfOrder(next, nonNull(this.VarToken).Lexeme())
		}
		return next
	}
	if this.CovariantToken != nil {
		this.Parser.ReportRecoverableError(next, diag.CovariantAndStatic)
	} else if this.StaticToken != nil {
		this.Parser.ReportRecoverableErrorWithToken(next, diag.DuplicatedModifier)
	} else if this.afterFactory {
		this.ReportExtraneousModifier(next)
	} else {
		panic("Internal Error: Unhandled recovery: " + dartStr(next))
	}
	return next
}

func (this *ModifierContext) parseVar(token *scanner.Token) *scanner.Token {
	var next *scanner.Token = nonNull(token.Next)
	if this.VarFinalOrConst() == nil && !this.afterFactory {
		this.VarToken = next
		return next
	}
	if this.VarToken != nil {
		this.Parser.ReportRecoverableErrorWithToken(next, diag.DuplicatedModifier)
	} else if this.afterFactory {
		this.ReportExtraneousModifier(next)
	} else if this.ConstToken != nil {
		this.ReportConflictingModifiers(next, nonNull(this.ConstToken))
	} else if this.FinalToken != nil {
		this.Parser.ReportRecoverableError(next, diag.FinalAndVar)
	} else {
		panic("Internal Error: Unexpected varFinalOrConst: " + dartStr(this.VarFinalOrConst()))
	}
	return next
}

func (this *ModifierContext) ReportConflictingModifiers(modifier *scanner.Token, earlierModifier *scanner.Token) {
	this.Parser.ReportRecoverableError(modifier, diag.ConflictingModifiers.WithArguments(earlierModifier.Lexeme(), modifier.Lexeme()))
}

func (this *ModifierContext) ReportExtraneousModifier(modifier *scanner.Token) {
	if modifier != nil {
		this.Parser.ReportRecoverableErrorWithToken(modifier, diag.ExtraneousModifier)
	}
}

func (this *ModifierContext) ReportTopLevelModifierError(modifier *scanner.Token, afterModifiers *scanner.Token) {
	if modifier != nil {
		if modifier.IsA(scanner.KeywordConst) && afterModifiers.IsA(scanner.KeywordClass) {
			this.Parser.ReportRecoverableError(modifier, diag.ConstClass)
		} else if modifier.IsA(scanner.KeywordExternal) {
			if afterModifiers.IsA(scanner.KeywordClass) {
				this.Parser.ReportRecoverableError(modifier, diag.ExternalClass)
			} else if afterModifiers.IsA(scanner.KeywordEnum) {
				this.Parser.ReportRecoverableError(modifier, diag.ExternalEnum)
			} else if afterModifiers.IsA(scanner.KeywordTypedef) {
				this.Parser.ReportRecoverableError(modifier, diag.ExternalTypedef)
			} else {
				this.Parser.ReportRecoverableErrorWithToken(modifier, diag.ExtraneousModifier)
			}
		} else {
			this.Parser.ReportRecoverableErrorWithToken(modifier, diag.ExtraneousModifier)
		}
	}
}

func (this *ModifierContext) ReportExtraneousModifierInExtension(modifier *scanner.Token) {
	if modifier != nil {
		this.Parser.ReportRecoverableErrorWithToken(modifier, diag.ExtraneousModifierInExtension)
	}
}

func (this *ModifierContext) ReportExtraneousModifierInExtensionType(modifier *scanner.Token) {
	if modifier != nil {
		this.Parser.ReportRecoverableErrorWithToken(modifier, diag.ExtraneousModifierInExtensionType)
	}
}

func (this *ModifierContext) ReportExtraneousModifierInPrimaryConstructor(modifier *scanner.Token) {
	if modifier != nil {
		this.Parser.ReportRecoverableErrorWithToken(modifier, diag.ExtraneousModifierInPrimaryConstructor)
	}
}

func (this *ModifierContext) ReportModifierOutOfOrder(modifier *scanner.Token, beforeModifier string) {
	this.Parser.ReportRecoverableError(modifier, diag.ModifierOutOfOrder.WithArguments(beforeModifier, modifier.Lexeme()))
}

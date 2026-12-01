// Port of identifier_context_impl.dart.

package parser

import (
	"github.com/codenameakshay/dartgo/internal/parser/diag"
	"github.com/codenameakshay/dartgo/internal/scanner"
)

type CatchParameterIdentifierContext struct {
	identifierContextBase
}

func (this *CatchParameterIdentifierContext) initCatchParameterIdentifierContext() {
	this.identifierContextBase.initIdentifierContextBase("catchParameter", nil, false, false, false, true, false, false, diag.ExpectedIdentifier)
}

func NewCatchParameterIdentifierContext() *CatchParameterIdentifierContext {
	this := &CatchParameterIdentifierContext{}
	this.initCatchParameterIdentifierContext()
	this.selfIdentifierContext = this
	return this
}

func (this *CatchParameterIdentifierContext) EnsureIdentifier(token *scanner.Token, parser *Parser) *scanner.Token {
	var identifier *scanner.Token = nonNull(token.Next)
	if identifier.IsIdentifier() {
		checkAsyncAwaitYieldAsIdentifier(identifier, parser)
		return identifier
	}
	parser.ReportRecoverableError(identifier, diag.CatchSyntax)
	if looksLikeStatementStart(identifier) || identifier.IsA(scanner.TokenTypeComma) || identifier.IsA(scanner.TokenTypeCloseParen) || identifier.IsA(scanner.TokenTypeEof) {
		return parser.Rewriter().InsertSyntheticIdentifier(token, "")
	} else if !identifier.IsKeywordOrIdentifier() {
		return parser.Rewriter().InsertSyntheticIdentifier(identifier, "")
	}
	return identifier
}

type ClassOrMixinOrExtensionIdentifierContext struct {
	identifierContextBase
}

func (this *ClassOrMixinOrExtensionIdentifierContext) initClassOrMixinOrExtensionIdentifierContext() {
	this.identifierContextBase.initIdentifierContextBase("classOrMixinDeclaration", nil, true, false, false, false, false, false, diag.ExpectedIdentifier)
}

func NewClassOrMixinOrExtensionIdentifierContext() *ClassOrMixinOrExtensionIdentifierContext {
	this := &ClassOrMixinOrExtensionIdentifierContext{}
	this.initClassOrMixinOrExtensionIdentifierContext()
	this.selfIdentifierContext = this
	return this
}

func (this *ClassOrMixinOrExtensionIdentifierContext) isOneOfFollowingValues(token *scanner.Token) bool {
	return token.IsA(scanner.TokenTypeLt) || token.IsA(scanner.TokenTypeOpenCurlyBracket) || token.IsA(scanner.KeywordExtends) || token.IsA(scanner.KeywordWith) || token.IsA(scanner.KeywordImplements) || token.IsA(scanner.KeywordOn) || token.IsA(scanner.TokenTypeEq) || token.IsA(scanner.TokenTypeOpenParen) || token.IsA(scanner.TokenTypePeriod) || token.IsA(scanner.TokenTypeEof)
}

func (this *ClassOrMixinOrExtensionIdentifierContext) EnsureIdentifier(token *scanner.Token, parser *Parser) *scanner.Token {
	var identifier *scanner.Token = nonNull(token.Next)
	if identifier.Type.IsPseudo() {
		return identifier
	}
	if identifier.IsEOF() || (looksLikeStartOfNextTopLevelDeclaration(identifier) && (identifier.Next == nil || !this.isOneOfFollowingValues(nonNull(identifier.Next)))) || (this.isOneOfFollowingValues(identifier) && (identifier.Next == nil || !this.isOneOfFollowingValues(nonNull(identifier.Next)))) {
		identifier = parser.InsertSyntheticIdentifier(token, this, diag.ExpectedIdentifier.WithArguments(identifier), nil)
	} else if identifier.Type.IsBuiltIn() {
		parser.ReportRecoverableErrorWithToken(identifier, diag.BuiltInIdentifierInDeclaration)
	} else {
		if !identifier.IsKeywordOrIdentifier() {
			parser.ReportRecoverableErrorWithToken(identifier, diag.ExpectedIdentifier)
			identifier = parser.Rewriter().InsertSyntheticIdentifier(identifier, "")
		} else {
			parser.ReportRecoverableErrorWithToken(identifier, diag.ExpectedIdentifierButGotKeyword)
		}
	}
	return identifier
}

type CombinatorIdentifierContext struct {
	identifierContextBase
}

func (this *CombinatorIdentifierContext) initCombinatorIdentifierContext() {
	this.identifierContextBase.initIdentifierContextBase("combinator", nil, false, false, false, true, false, false, diag.ExpectedIdentifier)
}

func NewCombinatorIdentifierContext() *CombinatorIdentifierContext {
	this := &CombinatorIdentifierContext{}
	this.initCombinatorIdentifierContext()
	this.selfIdentifierContext = this
	return this
}

func (this *CombinatorIdentifierContext) isOneOfFollowingValues(token *scanner.Token) bool {
	return token.IsA(scanner.TokenTypeSemicolon) || token.IsA(scanner.TokenTypeComma) || token.IsA(scanner.KeywordIf) || token.IsA(scanner.KeywordAs) || token.IsA(scanner.KeywordShow) || token.IsA(scanner.KeywordHide) || token.IsA(scanner.TokenTypeEof)
}

func (this *CombinatorIdentifierContext) EnsureIdentifier(token *scanner.Token, parser *Parser) *scanner.Token {
	var identifier *scanner.Token = nonNull(token.Next)
	if identifier.IsIdentifier() {
		if !looksLikeStartOfNextTopLevelDeclaration(identifier) || this.isOneOfFollowingValues(nonNull(identifier.Next)) {
			return identifier
		}
	}
	if this.isOneOfFollowingValues(identifier) {
		identifier = parser.InsertSyntheticIdentifier(token, this, diag.ExpectedIdentifier.WithArguments(identifier), nil)
	} else if looksLikeStartOfNextTopLevelDeclaration(identifier) && (identifier.Next == nil || !this.isOneOfFollowingValues(nonNull(identifier.Next))) {
		identifier = parser.InsertSyntheticIdentifier(token, this, diag.ExpectedIdentifier.WithArguments(identifier), nil)
	} else {
		if !identifier.IsKeywordOrIdentifier() {
			parser.ReportRecoverableErrorWithToken(identifier, diag.ExpectedIdentifier)
			identifier = parser.Rewriter().InsertSyntheticIdentifier(identifier, "")
		} else {
			parser.ReportRecoverableErrorWithToken(identifier, diag.ExpectedIdentifierButGotKeyword)
		}
	}
	return identifier
}

type ConstructorReferenceIdentifierContext struct {
	identifierContextBase
}

func (this *ConstructorReferenceIdentifierContext) initConstructorReferenceIdentifierContext() {
	this.identifierContextBase.initIdentifierContextBase("constructorReference", nil, false, false, false, true, false, true, diag.ExpectedIdentifier)
}

func NewConstructorReferenceIdentifierContext() *ConstructorReferenceIdentifierContext {
	this := &ConstructorReferenceIdentifierContext{}
	this.initConstructorReferenceIdentifierContext()
	this.selfIdentifierContext = this
	return this
}

func (this *ConstructorReferenceIdentifierContext) initConstructorReferenceIdentifierContextContinuation() {
	this.identifierContextBase.initIdentifierContextBase("constructorReferenceContinuation", nil, false, false, false, true, true, false, diag.ExpectedIdentifier)
}

func NewConstructorReferenceIdentifierContextContinuation() *ConstructorReferenceIdentifierContext {
	this := &ConstructorReferenceIdentifierContext{}
	this.initConstructorReferenceIdentifierContextContinuation()
	this.selfIdentifierContext = this
	return this
}

func (this *ConstructorReferenceIdentifierContext) initConstructorReferenceIdentifierContextContinuationAfterTypeArguments() {
	this.identifierContextBase.initIdentifierContextBase("constructorReferenceContinuationAfterTypeArguments", nil, false, false, false, true, true, false, diag.ExpectedIdentifier)
}

func NewConstructorReferenceIdentifierContextContinuationAfterTypeArguments() *ConstructorReferenceIdentifierContext {
	this := &ConstructorReferenceIdentifierContext{}
	this.initConstructorReferenceIdentifierContextContinuationAfterTypeArguments()
	this.selfIdentifierContext = this
	return this
}

func (this *ConstructorReferenceIdentifierContext) AllowsNewAsIdentifier() bool {
	return this.IsContinuation()
}

func (this *ConstructorReferenceIdentifierContext) EnsureIdentifier(token *scanner.Token, parser *Parser) *scanner.Token {
	var identifier *scanner.Token = nonNull(token.Next)
	if identifier.IsIdentifier() {
		checkAsyncAwaitYieldAsIdentifier(identifier, parser)
		return identifier
	}
	if !identifier.IsKeywordOrIdentifier() {
		identifier = parser.InsertSyntheticIdentifier(token, this, diag.ExpectedIdentifier.WithArguments(identifier), nil)
	} else {
		parser.ReportRecoverableErrorWithToken(identifier, diag.ExpectedIdentifierButGotKeyword)
	}
	return identifier
}

type DottedNameIdentifierContext struct {
	identifierContextBase
}

func (this *DottedNameIdentifierContext) initDottedNameIdentifierContext() {
	this.identifierContextBase.initIdentifierContextBase("dottedName", nil, false, false, false, true, false, false, diag.ExpectedIdentifier)
}

func NewDottedNameIdentifierContext() *DottedNameIdentifierContext {
	this := &DottedNameIdentifierContext{}
	this.initDottedNameIdentifierContext()
	this.selfIdentifierContext = this
	return this
}

func (this *DottedNameIdentifierContext) initDottedNameIdentifierContextContinuation() {
	this.identifierContextBase.initIdentifierContextBase("dottedNameContinuation", nil, false, false, false, true, true, false, diag.ExpectedIdentifier)
}

func NewDottedNameIdentifierContextContinuation() *DottedNameIdentifierContext {
	this := &DottedNameIdentifierContext{}
	this.initDottedNameIdentifierContextContinuation()
	this.selfIdentifierContext = this
	return this
}

func (this *DottedNameIdentifierContext) isOneOfFollowingValues(token *scanner.Token) bool {
	return token.IsA(scanner.TokenTypePeriod) || token.IsA(scanner.TokenTypeEqEq) || token.IsA(scanner.TokenTypeCloseParen) || token.IsA(scanner.TokenTypeEof)
}

func (this *DottedNameIdentifierContext) EnsureIdentifier(token *scanner.Token, parser *Parser) *scanner.Token {
	var identifier *scanner.Token = nonNull(token.Next)
	if identifier.IsIdentifier() {
		if !identifier.IsTopLevelKeyword() || this.isOneOfFollowingValues(nonNull(identifier.Next)) {
			return identifier
		}
	}
	if looksLikeStartOfNextTopLevelDeclaration(identifier) || this.isOneOfFollowingValues(identifier) {
		identifier = parser.InsertSyntheticIdentifier(token, this, diag.ExpectedIdentifier.WithArguments(identifier), nil)
	} else {
		if !identifier.IsKeywordOrIdentifier() {
			parser.ReportRecoverableErrorWithToken(identifier, diag.ExpectedIdentifier)
			identifier = parser.Rewriter().InsertSyntheticIdentifier(identifier, "")
		} else {
			parser.ReportRecoverableErrorWithToken(identifier, diag.ExpectedIdentifierButGotKeyword)
		}
	}
	return identifier
}

type EnumDeclarationIdentifierContext struct {
	identifierContextBase
}

func (this *EnumDeclarationIdentifierContext) initEnumDeclarationIdentifierContext() {
	this.identifierContextBase.initIdentifierContextBase("enumDeclaration", nil, true, false, false, false, false, false, diag.ExpectedIdentifier)
}

func NewEnumDeclarationIdentifierContext() *EnumDeclarationIdentifierContext {
	this := &EnumDeclarationIdentifierContext{}
	this.initEnumDeclarationIdentifierContext()
	this.selfIdentifierContext = this
	return this
}

func (this *EnumDeclarationIdentifierContext) EnsureIdentifier(token *scanner.Token, parser *Parser) *scanner.Token {
	var identifier *scanner.Token = nonNull(token.Next)
	if identifier.Type.IsPseudo() {
		return identifier
	}
	if looksLikeStartOfNextTopLevelDeclaration(identifier) || identifier.IsA(scanner.TokenTypeOpenCurlyBracket) || identifier.IsA(scanner.TokenTypeEof) {
		identifier = parser.InsertSyntheticIdentifier(token, this, diag.ExpectedIdentifier.WithArguments(identifier), nil)
	} else if identifier.Type.IsBuiltIn() {
		parser.ReportRecoverableErrorWithToken(identifier, diag.BuiltInIdentifierInDeclaration)
	} else {
		if !identifier.IsKeywordOrIdentifier() {
			parser.ReportRecoverableErrorWithToken(identifier, diag.ExpectedIdentifier)
			identifier = parser.Rewriter().InsertSyntheticIdentifier(identifier, "")
		} else {
			parser.ReportRecoverableErrorWithToken(identifier, diag.ExpectedIdentifierButGotKeyword)
		}
	}
	return identifier
}

type EnumValueDeclarationIdentifierContext struct {
	identifierContextBase
}

func (this *EnumValueDeclarationIdentifierContext) initEnumValueDeclarationIdentifierContext() {
	this.identifierContextBase.initIdentifierContextBase("enumValueDeclaration", nil, true, false, false, true, false, false, diag.ExpectedIdentifier)
}

func NewEnumValueDeclarationIdentifierContext() *EnumValueDeclarationIdentifierContext {
	this := &EnumValueDeclarationIdentifierContext{}
	this.initEnumValueDeclarationIdentifierContext()
	this.selfIdentifierContext = this
	return this
}

func (this *EnumValueDeclarationIdentifierContext) EnsureIdentifier(token *scanner.Token, parser *Parser) *scanner.Token {
	var identifier *scanner.Token = nonNull(token.Next)
	if identifier.IsIdentifier() {
		return identifier
	}
	if looksLikeStartOfNextTopLevelDeclaration(identifier) || identifier.IsA(scanner.TokenTypeComma) || identifier.IsA(scanner.TokenTypeCloseCurlyBracket) || identifier.IsA(scanner.TokenTypeEof) {
		parser.ReportRecoverableErrorWithToken(identifier, diag.ExpectedIdentifier)
		return parser.Rewriter().InsertSyntheticIdentifier(token, "")
	} else if !identifier.IsKeywordOrIdentifier() {
		parser.ReportRecoverableErrorWithToken(identifier, diag.ExpectedIdentifier)
		return parser.Rewriter().InsertSyntheticIdentifier(identifier, "")
	} else {
		parser.ReportRecoverableErrorWithToken(identifier, diag.ExpectedIdentifierButGotKeyword)
	}
	return identifier
}

type ExpressionIdentifierContext struct {
	identifierContextBase
}

func (this *ExpressionIdentifierContext) initExpressionIdentifierContext() {
	this.identifierContextBase.initIdentifierContextBase("expression", nil, false, false, false, true, false, true, diag.ExpectedIdentifier)
}

func NewExpressionIdentifierContext() *ExpressionIdentifierContext {
	this := &ExpressionIdentifierContext{}
	this.initExpressionIdentifierContext()
	this.selfIdentifierContext = this
	return this
}

func (this *ExpressionIdentifierContext) initExpressionIdentifierContextContinuation() {
	this.identifierContextBase.initIdentifierContextBase("expressionContinuation", nil, false, false, false, true, true, false, diag.ExpectedIdentifier)
}

func NewExpressionIdentifierContextContinuation() *ExpressionIdentifierContext {
	this := &ExpressionIdentifierContext{}
	this.initExpressionIdentifierContextContinuation()
	this.selfIdentifierContext = this
	return this
}

func (this *ExpressionIdentifierContext) AllowsNewAsIdentifier() bool {
	return this.IsContinuation()
}

func (this *ExpressionIdentifierContext) EnsureIdentifier(token *scanner.Token, parser *Parser) *scanner.Token {
	var identifier *scanner.Token = nonNull(token.Next)
	if identifier.IsIdentifier() {
		if identifier.IsA(scanner.KeywordAwait) && nonNull(identifier.Next).IsIdentifier() {
			parser.ReportRecoverableErrorWithToken(identifier, diag.UnexpectedToken)
			return nonNull(identifier.Next)
		} else {
			checkAsyncAwaitYieldAsIdentifier(identifier, parser)
		}
		return identifier
	}
	var reportErrorAt *scanner.Token = identifier
	if token.IsA(scanner.TokenTypeStringInterpolationIdentifier) && identifier.IsKeyword() && nonNull(identifier.Next).Kind() == scanner.STRING_TOKEN {
		parser.ReportRecoverableErrorWithToken(identifier, diag.ExpectedIdentifierButGotKeyword)
		return identifier
	} else if !looksLikeStatementStart(identifier) {
		if identifier.IsKeywordOrIdentifier() {
			if this.IsContinuation() || !(identifier.IsA(scanner.KeywordAs) || identifier.IsA(scanner.KeywordIs) || identifier.IsA(scanner.TokenTypeEof)) {
				parser.ReportRecoverableErrorWithToken(identifier, diag.ExpectedIdentifierButGotKeyword)
				return identifier
			}
		} else if !identifier.IsOperator() && !(identifier.IsA(scanner.TokenTypePeriod) || identifier.IsA(scanner.TokenTypeComma) || identifier.IsA(scanner.TokenTypeOpenParen) || identifier.IsA(scanner.TokenTypeCloseParen) || identifier.IsA(scanner.TokenTypeOpenSquareBracket) || identifier.IsA(scanner.TokenTypeCloseSquareBracket) || identifier.IsA(scanner.TokenTypeOpenCurlyBracket) || identifier.IsA(scanner.TokenTypeCloseCurlyBracket) || identifier.IsA(scanner.TokenTypeQuestion) || identifier.IsA(scanner.TokenTypeColon) || identifier.IsA(scanner.TokenTypeSemicolon) || identifier.IsA(scanner.TokenTypeEof)) {
			token = identifier
			identifier = nonNull(token.Next)
		}
	}
	parser.ReportRecoverableErrorWithToken(reportErrorAt, diag.ExpectedIdentifier)
	return parser.Rewriter().InsertSyntheticIdentifier(token, "")
}

type FieldDeclarationIdentifierContext struct {
	identifierContextBase
}

func (this *FieldDeclarationIdentifierContext) initFieldDeclarationIdentifierContext() {
	this.identifierContextBase.initIdentifierContextBase("fieldDeclaration", nil, true, false, false, true, false, false, diag.ExpectedIdentifier)
}

func NewFieldDeclarationIdentifierContext() *FieldDeclarationIdentifierContext {
	this := &FieldDeclarationIdentifierContext{}
	this.initFieldDeclarationIdentifierContext()
	this.selfIdentifierContext = this
	return this
}

func (this *FieldDeclarationIdentifierContext) EnsureIdentifier(token *scanner.Token, parser *Parser) *scanner.Token {
	var identifier *scanner.Token = nonNull(token.Next)
	if identifier.IsIdentifier() {
		return identifier
	}
	if identifier.IsA(scanner.TokenTypeSemicolon) || identifier.IsA(scanner.TokenTypeEq) || identifier.IsA(scanner.TokenTypeComma) || identifier.IsA(scanner.TokenTypeCloseCurlyBracket) || identifier.IsA(scanner.TokenTypeEof) || looksLikeStartOfNextClassMember(identifier) {
		return parser.InsertSyntheticIdentifier(token, this, nil, nil)
	} else if !identifier.IsKeywordOrIdentifier() {
		return parser.InsertSyntheticIdentifier(identifier, this, diag.ExpectedIdentifier.WithArguments(identifier), identifier)
	} else {
		parser.ReportRecoverableErrorWithToken(identifier, diag.ExpectedIdentifierButGotKeyword)
		return identifier
	}
}

func (this *FieldDeclarationIdentifierContext) EnsureIdentifierPotentiallyRecovered(token *scanner.Token, parser *Parser, isRecovered bool) *scanner.Token {
	var identifier *scanner.Token = nonNull(token.Next)
	if identifier.IsIdentifier() {
		return identifier
	}
	if !isRecovered || !identifier.IsKeywordOrIdentifier() {
		return this.EnsureIdentifier(token, parser)
	}
	parser.ReportRecoverableErrorWithToken(identifier, diag.ExpectedIdentifierButGotKeyword)
	return identifier
}

type FieldInitializerIdentifierContext struct {
	identifierContextBase
}

func (this *FieldInitializerIdentifierContext) initFieldInitializerIdentifierContext() {
	this.identifierContextBase.initIdentifierContextBase("fieldInitializer", nil, true, false, false, true, true, false, diag.ExpectedIdentifier)
}

func NewFieldInitializerIdentifierContext() *FieldInitializerIdentifierContext {
	this := &FieldInitializerIdentifierContext{}
	this.initFieldInitializerIdentifierContext()
	this.selfIdentifierContext = this
	return this
}

func (this *FieldInitializerIdentifierContext) AllowsNewAsIdentifier() bool {
	return true
}

func (this *FieldInitializerIdentifierContext) EnsureIdentifier(token *scanner.Token, parser *Parser) *scanner.Token {
	var identifier *scanner.Token = nonNull(token.Next)
	if identifier.IsIdentifier() {
		return identifier
	}
	parser.ReportRecoverableErrorWithToken(identifier, diag.ExpectedIdentifier)
	return parser.Rewriter().InsertSyntheticIdentifier(token, "")
}

type FormalParameterDeclarationIdentifierContext struct {
	identifierContextBase
}

func (this *FormalParameterDeclarationIdentifierContext) initFormalParameterDeclarationIdentifierContext() {
	this.identifierContextBase.initIdentifierContextBase("formalParameterDeclaration", nil, true, false, false, true, false, false, diag.ExpectedIdentifier)
}

func NewFormalParameterDeclarationIdentifierContext() *FormalParameterDeclarationIdentifierContext {
	this := &FormalParameterDeclarationIdentifierContext{}
	this.initFormalParameterDeclarationIdentifierContext()
	this.selfIdentifierContext = this
	return this
}

func (this *FormalParameterDeclarationIdentifierContext) isOneOfFollowingValues(token *scanner.Token) bool {
	return token.IsA(scanner.TokenTypeColon) || token.IsA(scanner.TokenTypeEq) || token.IsA(scanner.TokenTypeComma) || token.IsA(scanner.TokenTypeOpenParen) || token.IsA(scanner.TokenTypeCloseParen) || token.IsA(scanner.TokenTypeOpenSquareBracket) || token.IsA(scanner.TokenTypeCloseSquareBracket) || token.IsA(scanner.TokenTypeOpenCurlyBracket) || token.IsA(scanner.TokenTypeCloseCurlyBracket) || token.IsA(scanner.TokenTypeEof)
}

func (this *FormalParameterDeclarationIdentifierContext) EnsureIdentifier(token *scanner.Token, parser *Parser) *scanner.Token {
	var identifier *scanner.Token = nonNull(token.Next)
	if identifier.IsIdentifier() {
		checkAsyncAwaitYieldAsIdentifier(identifier, parser)
		return identifier
	}
	if ((looksLikeStartOfNextTopLevelDeclaration(identifier) || looksLikeStartOfNextClassMember(identifier) || looksLikeStatementStart(identifier)) && !isOkNextValueInFormalParameter(nonNull(identifier.Next))) || this.isOneOfFollowingValues(identifier) {
		identifier = parser.InsertSyntheticIdentifier(token, this, diag.ExpectedIdentifier.WithArguments(identifier), nil)
	} else {
		if !identifier.IsKeywordOrIdentifier() {
			parser.ReportRecoverableErrorWithToken(identifier, diag.ExpectedIdentifier)
			identifier = parser.Rewriter().InsertSyntheticIdentifier(identifier, "")
		} else {
			parser.ReportRecoverableErrorWithToken(identifier, diag.ExpectedIdentifierButGotKeyword)
		}
	}
	return identifier
}

type RecordFieldDeclarationIdentifierContext struct {
	identifierContextBase
}

func (this *RecordFieldDeclarationIdentifierContext) initRecordFieldDeclarationIdentifierContext() {
	this.identifierContextBase.initIdentifierContextBase("recordFieldDeclaration", nil, true, false, false, true, false, false, diag.ExpectedIdentifier)
}

func NewRecordFieldDeclarationIdentifierContext() *RecordFieldDeclarationIdentifierContext {
	this := &RecordFieldDeclarationIdentifierContext{}
	this.initRecordFieldDeclarationIdentifierContext()
	this.selfIdentifierContext = this
	return this
}

func (this *RecordFieldDeclarationIdentifierContext) EnsureIdentifier(token *scanner.Token, parser *Parser) *scanner.Token {
	var identifier *scanner.Token = nonNull(token.Next)
	if identifier.IsIdentifier() {
		checkAsyncAwaitYieldAsIdentifier(identifier, parser)
		return identifier
	}
	if ((looksLikeStartOfNextTopLevelDeclaration(identifier) || looksLikeStartOfNextClassMember(identifier) || looksLikeStatementStart(identifier)) && !isOkNextValueInFormalParameter(nonNull(identifier.Next))) || identifier.IsA(scanner.TokenTypeColon) || identifier.IsA(scanner.TokenTypeEq) || identifier.IsA(scanner.TokenTypeComma) || identifier.IsA(scanner.TokenTypeOpenParen) || identifier.IsA(scanner.TokenTypeCloseParen) || identifier.IsA(scanner.TokenTypeOpenSquareBracket) || identifier.IsA(scanner.TokenTypeCloseSquareBracket) || identifier.IsA(scanner.TokenTypeOpenCurlyBracket) || identifier.IsA(scanner.TokenTypeCloseCurlyBracket) || identifier.IsA(scanner.TokenTypeEof) {
		identifier = parser.InsertSyntheticIdentifier(token, this, diag.ExpectedIdentifier.WithArguments(identifier), nil)
	} else {
		if !identifier.IsKeywordOrIdentifier() {
			parser.ReportRecoverableErrorWithToken(identifier, diag.ExpectedIdentifier)
			identifier = parser.Rewriter().InsertSyntheticIdentifier(identifier, "")
		} else {
			parser.ReportRecoverableErrorWithToken(identifier, diag.ExpectedIdentifierButGotKeyword)
		}
	}
	return identifier
}

type ImportPrefixIdentifierContext struct {
	identifierContextBase
}

func (this *ImportPrefixIdentifierContext) initImportPrefixIdentifierContext() {
	this.identifierContextBase.initIdentifierContextBase("importPrefixDeclaration", nil, true, false, false, false, false, false, diag.ExpectedIdentifier)
}

func NewImportPrefixIdentifierContext() *ImportPrefixIdentifierContext {
	this := &ImportPrefixIdentifierContext{}
	this.initImportPrefixIdentifierContext()
	this.selfIdentifierContext = this
	return this
}

func (this *ImportPrefixIdentifierContext) isOneOfFollowingValues(token *scanner.Token) bool {
	return token.IsA(scanner.TokenTypeSemicolon) || token.IsA(scanner.KeywordIf) || token.IsA(scanner.KeywordShow) || token.IsA(scanner.KeywordHide) || token.IsA(scanner.KeywordDeferred) || token.IsA(scanner.KeywordAs) || token.IsA(scanner.TokenTypeEof)
}

func (this *ImportPrefixIdentifierContext) EnsureIdentifier(token *scanner.Token, parser *Parser) *scanner.Token {
	var identifier *scanner.Token = nonNull(token.Next)
	if identifier.Type.IsPseudo() {
		return identifier
	}
	if identifier.Type.IsBuiltIn() && this.isOneOfFollowingValues(nonNull(identifier.Next)) {
		parser.ReportRecoverableErrorWithToken(identifier, diag.BuiltInIdentifierInDeclaration)
	} else if looksLikeStartOfNextTopLevelDeclaration(identifier) && (identifier.Next == nil || !this.isOneOfFollowingValues(nonNull(identifier.Next))) {
		identifier = parser.InsertSyntheticIdentifier(token, this, diag.ExpectedIdentifier.WithArguments(identifier), nil)
	} else if this.isOneOfFollowingValues(identifier) {
		identifier = parser.InsertSyntheticIdentifier(token, this, diag.ExpectedIdentifier.WithArguments(identifier), nil)
	} else {
		if !identifier.IsKeywordOrIdentifier() {
			parser.ReportRecoverableErrorWithToken(identifier, diag.ExpectedIdentifier)
			identifier = parser.Rewriter().InsertSyntheticIdentifier(identifier, "")
		} else {
			parser.ReportRecoverableErrorWithToken(identifier, diag.ExpectedIdentifierButGotKeyword)
		}
	}
	return identifier
}

type LiteralSymbolIdentifierContext struct {
	identifierContextBase
}

func (this *LiteralSymbolIdentifierContext) initLiteralSymbolIdentifierContext() {
	this.identifierContextBase.initIdentifierContextBase("literalSymbol", nil, false, false, true, true, false, false, diag.ExpectedIdentifier)
}

func NewLiteralSymbolIdentifierContext() *LiteralSymbolIdentifierContext {
	this := &LiteralSymbolIdentifierContext{}
	this.initLiteralSymbolIdentifierContext()
	this.selfIdentifierContext = this
	return this
}

func (this *LiteralSymbolIdentifierContext) initLiteralSymbolIdentifierContextContinuation() {
	this.identifierContextBase.initIdentifierContextBase("literalSymbolContinuation", nil, false, false, true, true, true, false, diag.ExpectedIdentifier)
}

func NewLiteralSymbolIdentifierContextContinuation() *LiteralSymbolIdentifierContext {
	this := &LiteralSymbolIdentifierContext{}
	this.initLiteralSymbolIdentifierContextContinuation()
	this.selfIdentifierContext = this
	return this
}

func (this *LiteralSymbolIdentifierContext) EnsureIdentifier(token *scanner.Token, parser *Parser) *scanner.Token {
	var identifier *scanner.Token = nonNull(token.Next)
	if identifier.IsIdentifier() {
		return identifier
	}
	if !identifier.IsKeywordOrIdentifier() {
		identifier = parser.InsertSyntheticIdentifier(token, this, diag.ExpectedIdentifier.WithArguments(identifier), nil)
	} else {
		parser.ReportRecoverableErrorWithToken(identifier, diag.ExpectedIdentifierButGotKeyword)
	}
	return identifier
}

type LocalFunctionDeclarationIdentifierContext struct {
	identifierContextBase
}

func (this *LocalFunctionDeclarationIdentifierContext) initLocalFunctionDeclarationIdentifierContext() {
	this.identifierContextBase.initIdentifierContextBase("localFunctionDeclaration", nil, true, false, false, true, false, false, diag.ExpectedIdentifier)
}

func NewLocalFunctionDeclarationIdentifierContext() *LocalFunctionDeclarationIdentifierContext {
	this := &LocalFunctionDeclarationIdentifierContext{}
	this.initLocalFunctionDeclarationIdentifierContext()
	this.selfIdentifierContext = this
	return this
}

func (this *LocalFunctionDeclarationIdentifierContext) initLocalFunctionDeclarationIdentifierContextContinuation() {
	this.identifierContextBase.initIdentifierContextBase("localFunctionDeclarationContinuation", nil, true, false, false, true, true, false, diag.ExpectedIdentifier)
}

func NewLocalFunctionDeclarationIdentifierContextContinuation() *LocalFunctionDeclarationIdentifierContext {
	this := &LocalFunctionDeclarationIdentifierContext{}
	this.initLocalFunctionDeclarationIdentifierContextContinuation()
	this.selfIdentifierContext = this
	return this
}

func (this *LocalFunctionDeclarationIdentifierContext) EnsureIdentifier(token *scanner.Token, parser *Parser) *scanner.Token {
	var identifier *scanner.Token = nonNull(token.Next)
	if identifier.IsIdentifier() {
		checkAsyncAwaitYieldAsIdentifier(identifier, parser)
		return identifier
	}
	if identifier.IsA(scanner.TokenTypePeriod) || identifier.IsA(scanner.TokenTypeOpenParen) || identifier.IsA(scanner.TokenTypeOpenCurlyBracket) || identifier.IsA(scanner.TokenTypeFunction) || identifier.IsA(scanner.TokenTypeEof) || looksLikeStatementStart(identifier) {
		identifier = parser.InsertSyntheticIdentifier(token, this, diag.ExpectedIdentifier.WithArguments(identifier), nil)
	} else {
		if !identifier.IsKeywordOrIdentifier() {
			parser.ReportRecoverableErrorWithToken(identifier, diag.ExpectedIdentifier)
			identifier = parser.Rewriter().InsertSyntheticIdentifier(identifier, "")
		} else {
			parser.ReportRecoverableErrorWithToken(identifier, diag.ExpectedIdentifierButGotKeyword)
		}
	}
	return identifier
}

type LabelDeclarationIdentifierContext struct {
	identifierContextBase
}

func (this *LabelDeclarationIdentifierContext) initLabelDeclarationIdentifierContext() {
	this.identifierContextBase.initIdentifierContextBase("labelDeclaration", nil, true, false, false, true, false, false, diag.ExpectedIdentifier)
}

func NewLabelDeclarationIdentifierContext() *LabelDeclarationIdentifierContext {
	this := &LabelDeclarationIdentifierContext{}
	this.initLabelDeclarationIdentifierContext()
	this.selfIdentifierContext = this
	return this
}

func (this *LabelDeclarationIdentifierContext) EnsureIdentifier(token *scanner.Token, parser *Parser) *scanner.Token {
	var identifier *scanner.Token = nonNull(token.Next)
	if identifier.IsIdentifier() {
		checkAsyncAwaitYieldAsIdentifier(identifier, parser)
		return identifier
	}
	if identifier.IsA(scanner.TokenTypeColon) || identifier.IsA(scanner.TokenTypeEof) || looksLikeStatementStart(identifier) {
		identifier = parser.InsertSyntheticIdentifier(token, this, diag.ExpectedIdentifier.WithArguments(identifier), nil)
	} else {
		if !identifier.IsKeywordOrIdentifier() {
			parser.ReportRecoverableErrorWithToken(identifier, diag.ExpectedIdentifier)
			identifier = parser.Rewriter().InsertSyntheticIdentifier(identifier, "")
		} else {
			parser.ReportRecoverableErrorWithToken(identifier, diag.ExpectedIdentifierButGotKeyword)
		}
	}
	return identifier
}

type LabelReferenceIdentifierContext struct {
	identifierContextBase
}

func (this *LabelReferenceIdentifierContext) initLabelReferenceIdentifierContext() {
	this.identifierContextBase.initIdentifierContextBase("labelReference", nil, false, false, false, true, false, false, diag.ExpectedIdentifier)
}

func NewLabelReferenceIdentifierContext() *LabelReferenceIdentifierContext {
	this := &LabelReferenceIdentifierContext{}
	this.initLabelReferenceIdentifierContext()
	this.selfIdentifierContext = this
	return this
}

func (this *LabelReferenceIdentifierContext) EnsureIdentifier(token *scanner.Token, parser *Parser) *scanner.Token {
	var identifier *scanner.Token = nonNull(token.Next)
	if identifier.IsIdentifier() {
		checkAsyncAwaitYieldAsIdentifier(identifier, parser)
		return identifier
	}
	if identifier.IsA(scanner.TokenTypeSemicolon) || identifier.IsA(scanner.TokenTypeEof) {
		identifier = parser.InsertSyntheticIdentifier(token, this, diag.ExpectedIdentifier.WithArguments(identifier), nil)
	} else {
		if !identifier.IsKeywordOrIdentifier() {
			parser.ReportRecoverableErrorWithToken(identifier, diag.ExpectedIdentifier)
			identifier = parser.Rewriter().InsertSyntheticIdentifier(identifier, "")
		} else {
			parser.ReportRecoverableErrorWithToken(identifier, diag.ExpectedIdentifierButGotKeyword)
		}
	}
	return identifier
}

type LibraryIdentifierContext struct {
	identifierContextBase
}

func (this *LibraryIdentifierContext) initLibraryIdentifierContext() {
	this.identifierContextBase.initIdentifierContextBase("libraryName", nil, false, true, false, true, false, false, diag.ExpectedIdentifier)
}

func NewLibraryIdentifierContext() *LibraryIdentifierContext {
	this := &LibraryIdentifierContext{}
	this.initLibraryIdentifierContext()
	this.selfIdentifierContext = this
	return this
}

func (this *LibraryIdentifierContext) initLibraryIdentifierContextContinuation() {
	this.identifierContextBase.initIdentifierContextBase("libraryNameContinuation", nil, false, true, false, true, true, false, diag.ExpectedIdentifier)
}

func NewLibraryIdentifierContextContinuation() *LibraryIdentifierContext {
	this := &LibraryIdentifierContext{}
	this.initLibraryIdentifierContextContinuation()
	this.selfIdentifierContext = this
	return this
}

func (this *LibraryIdentifierContext) initLibraryIdentifierContextPartName() {
	this.identifierContextBase.initIdentifierContextBase("partName", nil, false, true, false, true, false, false, diag.ExpectedIdentifier)
}

func NewLibraryIdentifierContextPartName() *LibraryIdentifierContext {
	this := &LibraryIdentifierContext{}
	this.initLibraryIdentifierContextPartName()
	this.selfIdentifierContext = this
	return this
}

func (this *LibraryIdentifierContext) initLibraryIdentifierContextPartNameContinuation() {
	this.identifierContextBase.initIdentifierContextBase("partNameContinuation", nil, false, true, false, true, true, false, diag.ExpectedIdentifier)
}

func NewLibraryIdentifierContextPartNameContinuation() *LibraryIdentifierContext {
	this := &LibraryIdentifierContext{}
	this.initLibraryIdentifierContextPartNameContinuation()
	this.selfIdentifierContext = this
	return this
}

func (this *LibraryIdentifierContext) isOneOfFollowingValues(token *scanner.Token) bool {
	return token.IsA(scanner.TokenTypePeriod) || token.IsA(scanner.TokenTypeSemicolon) || token.IsA(scanner.TokenTypeEof)
}

func (this *LibraryIdentifierContext) EnsureIdentifier(token *scanner.Token, parser *Parser) *scanner.Token {
	var identifier *scanner.Token = nonNull(token.Next)
	if identifier.IsIdentifier() {
		var next *scanner.Token = nonNull(identifier.Next)
		if !looksLikeStartOfNextTopLevelDeclaration(identifier) || this.isOneOfFollowingValues(next) {
			return identifier
		}
	}
	if this.isOneOfFollowingValues(identifier) {
		identifier = parser.InsertSyntheticIdentifier(token, this, diag.ExpectedIdentifier.WithArguments(identifier), nil)
	} else if looksLikeStartOfNextTopLevelDeclaration(identifier) && (identifier.Next == nil || !this.isOneOfFollowingValues(nonNull(identifier.Next))) {
		identifier = parser.InsertSyntheticIdentifier(token, this, diag.ExpectedIdentifier.WithArguments(identifier), nil)
	} else {
		if !identifier.IsKeywordOrIdentifier() {
			parser.ReportRecoverableErrorWithToken(identifier, diag.ExpectedIdentifier)
			identifier = parser.Rewriter().InsertSyntheticIdentifier(identifier, "")
		} else {
			parser.ReportRecoverableErrorWithToken(identifier, diag.ExpectedIdentifierButGotKeyword)
		}
	}
	return identifier
}

type LocalVariableDeclarationIdentifierContext struct {
	identifierContextBase
}

func (this *LocalVariableDeclarationIdentifierContext) initLocalVariableDeclarationIdentifierContext() {
	this.identifierContextBase.initIdentifierContextBase("localVariableDeclaration", nil, true, false, false, true, false, false, diag.ExpectedIdentifier)
}

func NewLocalVariableDeclarationIdentifierContext() *LocalVariableDeclarationIdentifierContext {
	this := &LocalVariableDeclarationIdentifierContext{}
	this.initLocalVariableDeclarationIdentifierContext()
	this.selfIdentifierContext = this
	return this
}

func (this *LocalVariableDeclarationIdentifierContext) EnsureIdentifier(token *scanner.Token, parser *Parser) *scanner.Token {
	var identifier *scanner.Token = nonNull(token.Next)
	if identifier.IsIdentifier() {
		checkAsyncAwaitYieldAsIdentifier(identifier, parser)
		return identifier
	}
	if identifier.IsA(scanner.TokenTypeSemicolon) || identifier.IsA(scanner.TokenTypeEq) || identifier.IsA(scanner.TokenTypeComma) || identifier.IsA(scanner.TokenTypeOpenCurlyBracket) || identifier.IsA(scanner.TokenTypeCloseCurlyBracket) || identifier.IsA(scanner.TokenTypeCloseParen) || identifier.IsA(scanner.TokenTypeEof) || looksLikeStatementStart(identifier) || identifier.Kind() == scanner.STRING_TOKEN {
		identifier = parser.InsertSyntheticIdentifier(token, this, diag.ExpectedIdentifier.WithArguments(identifier), nil)
	} else {
		if !identifier.IsKeywordOrIdentifier() {
			parser.ReportRecoverableErrorWithToken(identifier, diag.ExpectedIdentifier)
			identifier = parser.Rewriter().InsertSyntheticIdentifier(identifier, "")
		} else {
			parser.ReportRecoverableErrorWithToken(identifier, diag.ExpectedIdentifierButGotKeyword)
		}
	}
	return identifier
}

type MetadataReferenceIdentifierContext struct {
	identifierContextBase
}

func (this *MetadataReferenceIdentifierContext) initMetadataReferenceIdentifierContext() {
	this.identifierContextBase.initIdentifierContextBase("metadataReference", nil, false, false, false, true, false, true, diag.ExpectedIdentifier)
}

func NewMetadataReferenceIdentifierContext() *MetadataReferenceIdentifierContext {
	this := &MetadataReferenceIdentifierContext{}
	this.initMetadataReferenceIdentifierContext()
	this.selfIdentifierContext = this
	return this
}

func (this *MetadataReferenceIdentifierContext) initMetadataReferenceIdentifierContextContinuation() {
	this.identifierContextBase.initIdentifierContextBase("metadataContinuation", nil, false, false, false, true, true, false, diag.ExpectedIdentifier)
}

func NewMetadataReferenceIdentifierContextContinuation() *MetadataReferenceIdentifierContext {
	this := &MetadataReferenceIdentifierContext{}
	this.initMetadataReferenceIdentifierContextContinuation()
	this.selfIdentifierContext = this
	return this
}

func (this *MetadataReferenceIdentifierContext) initMetadataReferenceIdentifierContextContinuationAfterTypeArguments() {
	this.identifierContextBase.initIdentifierContextBase("metadataContinuationAfterTypeArguments", nil, false, false, false, true, true, false, diag.ExpectedIdentifier)
}

func NewMetadataReferenceIdentifierContextContinuationAfterTypeArguments() *MetadataReferenceIdentifierContext {
	this := &MetadataReferenceIdentifierContext{}
	this.initMetadataReferenceIdentifierContextContinuationAfterTypeArguments()
	this.selfIdentifierContext = this
	return this
}

func (this *MetadataReferenceIdentifierContext) EnsureIdentifier(token *scanner.Token, parser *Parser) *scanner.Token {
	var identifier *scanner.Token = nonNull(token.Next)
	if identifier.IsIdentifier() {
		checkAsyncAwaitYieldAsIdentifier(identifier, parser)
		return identifier
	}
	if identifier.IsA(scanner.TokenTypeOpenCurlyBracket) || identifier.IsA(scanner.TokenTypeCloseCurlyBracket) || identifier.IsA(scanner.TokenTypeOpenParen) || identifier.IsA(scanner.TokenTypeCloseParen) || identifier.IsA(scanner.TokenTypeCloseSquareBracket) || identifier.IsA(scanner.TokenTypeEof) || looksLikeStartOfNextTopLevelDeclaration(identifier) || looksLikeStartOfNextClassMember(identifier) || looksLikeStatementStart(identifier) {
		identifier = parser.InsertSyntheticIdentifier(token, this, diag.ExpectedIdentifier.WithArguments(identifier), nil)
	} else {
		if !identifier.IsKeywordOrIdentifier() {
			parser.ReportRecoverableErrorWithToken(identifier, diag.ExpectedIdentifier)
			identifier = parser.Rewriter().InsertSyntheticIdentifier(identifier, "")
		} else {
			parser.ReportRecoverableErrorWithToken(identifier, diag.ExpectedIdentifierButGotKeyword)
		}
	}
	return identifier
}

func (this *MetadataReferenceIdentifierContext) AllowsNewAsIdentifier() bool {
	return this.IsContinuation()
}

type MethodDeclarationIdentifierContext struct {
	identifierContextBase
}

func (this *MethodDeclarationIdentifierContext) initMethodDeclarationIdentifierContext() {
	this.identifierContextBase.initIdentifierContextBase("methodDeclaration", nil, true, false, false, true, false, false, diag.ExpectedIdentifier)
}

func NewMethodDeclarationIdentifierContext() *MethodDeclarationIdentifierContext {
	this := &MethodDeclarationIdentifierContext{}
	this.initMethodDeclarationIdentifierContext()
	this.selfIdentifierContext = this
	return this
}

func (this *MethodDeclarationIdentifierContext) initMethodDeclarationIdentifierContextContinuation() {
	this.identifierContextBase.initIdentifierContextBase("methodDeclarationContinuation", nil, true, false, false, true, true, false, diag.ExpectedIdentifier)
}

func NewMethodDeclarationIdentifierContextContinuation() *MethodDeclarationIdentifierContext {
	this := &MethodDeclarationIdentifierContext{}
	this.initMethodDeclarationIdentifierContextContinuation()
	this.selfIdentifierContext = this
	return this
}

func (this *MethodDeclarationIdentifierContext) initMethodDeclarationIdentifierContextPrimaryConstructor() {
	this.identifierContextBase.initIdentifierContextBase("primaryConstructorDeclaration", nil, true, false, false, true, true, false, diag.ExpectedIdentifier)
}

func NewMethodDeclarationIdentifierContextPrimaryConstructor() *MethodDeclarationIdentifierContext {
	this := &MethodDeclarationIdentifierContext{}
	this.initMethodDeclarationIdentifierContextPrimaryConstructor()
	this.selfIdentifierContext = this
	return this
}

func (this *MethodDeclarationIdentifierContext) initMethodDeclarationIdentifierContextOperatorName() {
	this.identifierContextBase.initIdentifierContextBase("operatorName", nil, true, false, false, true, false, false, diag.ExpectedIdentifier)
}

func NewMethodDeclarationIdentifierContextOperatorName() *MethodDeclarationIdentifierContext {
	this := &MethodDeclarationIdentifierContext{}
	this.initMethodDeclarationIdentifierContextOperatorName()
	this.selfIdentifierContext = this
	return this
}

func (this *MethodDeclarationIdentifierContext) AllowsNewAsIdentifier() bool {
	return this.IsContinuation()
}

func (this *MethodDeclarationIdentifierContext) EnsureIdentifier(token *scanner.Token, parser *Parser) *scanner.Token {
	var identifier *scanner.Token = nonNull(token.Next)
	if identifier.IsIdentifier() {
		return identifier
	}
	if identifier.IsUserDefinableOperator() && !this.IsContinuation() {
		return parser.InsertSyntheticIdentifier(identifier, this, diag.MissingOperatorKeyword, identifier)
	} else if identifier.IsA(scanner.TokenTypePeriod) || identifier.IsA(scanner.TokenTypeOpenParen) || identifier.IsA(scanner.TokenTypeOpenCurlyBracket) || identifier.IsA(scanner.TokenTypeFunction) || identifier.IsA(scanner.TokenTypeCloseCurlyBracket) || identifier.IsA(scanner.TokenTypeEof) || looksLikeStartOfNextClassMember(identifier) {
		return parser.InsertSyntheticIdentifier(token, this, nil, nil)
	} else if !identifier.IsKeywordOrIdentifier() {
		return parser.InsertSyntheticIdentifier(identifier, this, diag.ExpectedIdentifier.WithArguments(identifier), identifier)
	} else {
		parser.ReportRecoverableErrorWithToken(identifier, diag.ExpectedIdentifierButGotKeyword)
		return identifier
	}
}

func (this *MethodDeclarationIdentifierContext) EnsureIdentifierPotentiallyRecovered(token *scanner.Token, parser *Parser, isRecovered bool) *scanner.Token {
	var identifier *scanner.Token = nonNull(token.Next)
	if identifier.IsIdentifier() {
		return identifier
	}
	if !isRecovered || !identifier.IsKeywordOrIdentifier() {
		return this.EnsureIdentifier(token, parser)
	}
	parser.ReportRecoverableErrorWithToken(identifier, diag.ExpectedIdentifierButGotKeyword)
	return identifier
}

type NamedArgumentReferenceIdentifierContext struct {
	identifierContextBase
}

func (this *NamedArgumentReferenceIdentifierContext) initNamedArgumentReferenceIdentifierContext() {
	this.identifierContextBase.initIdentifierContextBase("namedArgumentReference", ptr(true), false, false, false, true, false, false, diag.ExpectedIdentifier)
}

func NewNamedArgumentReferenceIdentifierContext() *NamedArgumentReferenceIdentifierContext {
	this := &NamedArgumentReferenceIdentifierContext{}
	this.initNamedArgumentReferenceIdentifierContext()
	this.selfIdentifierContext = this
	return this
}

func (this *NamedArgumentReferenceIdentifierContext) EnsureIdentifier(token *scanner.Token, parser *Parser) *scanner.Token {
	var identifier *scanner.Token = nonNull(token.Next)
	if identifier.IsIdentifier() {
		checkAsyncAwaitYieldAsIdentifier(identifier, parser)
		return identifier
	}
	if identifier.IsA(scanner.TokenTypeColon) || identifier.IsA(scanner.TokenTypeEof) {
		identifier = parser.InsertSyntheticIdentifier(token, this, diag.ExpectedIdentifier.WithArguments(identifier), nil)
	} else {
		if !identifier.IsKeywordOrIdentifier() {
			parser.ReportRecoverableErrorWithToken(identifier, diag.ExpectedIdentifier)
			identifier = parser.Rewriter().InsertSyntheticIdentifier(identifier, "")
		} else {
			parser.ReportRecoverableErrorWithToken(identifier, diag.ExpectedIdentifierButGotKeyword)
		}
	}
	return identifier
}

type NamedRecordFieldReferenceIdentifierContext struct {
	identifierContextBase
}

func (this *NamedRecordFieldReferenceIdentifierContext) initNamedRecordFieldReferenceIdentifierContext() {
	this.identifierContextBase.initIdentifierContextBase("namedRecordFieldReference", ptr(true), false, false, false, true, false, false, diag.ExpectedIdentifier)
}

func NewNamedRecordFieldReferenceIdentifierContext() *NamedRecordFieldReferenceIdentifierContext {
	this := &NamedRecordFieldReferenceIdentifierContext{}
	this.initNamedRecordFieldReferenceIdentifierContext()
	this.selfIdentifierContext = this
	return this
}

func (this *NamedRecordFieldReferenceIdentifierContext) EnsureIdentifier(token *scanner.Token, parser *Parser) *scanner.Token {
	var identifier *scanner.Token = nonNull(token.Next)
	if identifier.IsIdentifier() {
		checkAsyncAwaitYieldAsIdentifier(identifier, parser)
		return identifier
	}
	if identifier.IsA(scanner.TokenTypeColon) || identifier.IsA(scanner.TokenTypeEof) {
		identifier = parser.InsertSyntheticIdentifier(token, this, diag.ExpectedIdentifier.WithArguments(identifier), nil)
	} else {
		if !identifier.IsKeywordOrIdentifier() {
			parser.ReportRecoverableErrorWithToken(identifier, diag.ExpectedIdentifier)
			identifier = parser.Rewriter().InsertSyntheticIdentifier(identifier, "")
		} else {
			parser.ReportRecoverableErrorWithToken(identifier, diag.ExpectedIdentifierButGotKeyword)
		}
	}
	return identifier
}

type TopLevelDeclarationIdentifierContext struct {
	identifierContextBase
	followingValues []*scanner.TokenType
}

func (this *TopLevelDeclarationIdentifierContext) initTopLevelDeclarationIdentifierContext(name string, followingValues []*scanner.TokenType) {
	this.followingValues = followingValues
	this.identifierContextBase.initIdentifierContextBase(name, nil, true, false, false, true, false, false, diag.ExpectedIdentifier)
}

func NewTopLevelDeclarationIdentifierContext(name string, followingValues []*scanner.TokenType) *TopLevelDeclarationIdentifierContext {
	this := &TopLevelDeclarationIdentifierContext{}
	this.initTopLevelDeclarationIdentifierContext(name, followingValues)
	this.selfIdentifierContext = this
	return this
}

func (this *TopLevelDeclarationIdentifierContext) FollowingValues() []*scanner.TokenType {
	return this.followingValues
}

func (this *TopLevelDeclarationIdentifierContext) EnsureIdentifier(token *scanner.Token, parser *Parser) *scanner.Token {
	var identifier *scanner.Token = nonNull(token.Next)
	if identifier.IsIdentifier() {
		var next *scanner.Token = nonNull(identifier.Next)
		if !looksLikeStartOfNextTopLevelDeclaration(identifier) || isAnyOf(next, this.FollowingValues()) {
			return identifier
		}
	}
	if looksLikeStartOfNextTopLevelDeclaration(identifier) || isAnyOf(identifier, this.FollowingValues()) {
		identifier = parser.InsertSyntheticIdentifier(token, this, diag.ExpectedIdentifier.WithArguments(identifier), nil)
	} else if identifier.Type.IsBuiltIn() {
		parser.ReportRecoverableErrorWithToken(identifier, diag.BuiltInIdentifierInDeclaration)
	} else {
		if !identifier.IsKeywordOrIdentifier() {
			parser.ReportRecoverableErrorWithToken(identifier, diag.ExpectedIdentifier)
			identifier = parser.Rewriter().InsertSyntheticIdentifier(identifier, "")
		} else {
			parser.ReportRecoverableErrorWithToken(identifier, diag.ExpectedIdentifierButGotKeyword)
		}
	}
	return identifier
}

func (this *TopLevelDeclarationIdentifierContext) EnsureIdentifierPotentiallyRecovered(token *scanner.Token, parser *Parser, isRecovered bool) *scanner.Token {
	var identifier *scanner.Token = nonNull(token.Next)
	if identifier.IsIdentifier() {
		var next *scanner.Token = nonNull(identifier.Next)
		if !looksLikeStartOfNextTopLevelDeclaration(identifier) || isAnyOf(next, this.FollowingValues()) {
			return identifier
		}
	}
	if !isRecovered || !identifier.IsKeywordOrIdentifier() {
		return this.EnsureIdentifier(token, parser)
	}
	parser.ReportRecoverableErrorWithToken(identifier, diag.ExpectedIdentifierButGotKeyword)
	return identifier
}

type TypedefDeclarationIdentifierContext struct {
	identifierContextBase
}

func (this *TypedefDeclarationIdentifierContext) initTypedefDeclarationIdentifierContext() {
	this.identifierContextBase.initIdentifierContextBase("typedefDeclaration", nil, true, false, false, false, false, false, diag.ExpectedIdentifier)
}

func NewTypedefDeclarationIdentifierContext() *TypedefDeclarationIdentifierContext {
	this := &TypedefDeclarationIdentifierContext{}
	this.initTypedefDeclarationIdentifierContext()
	this.selfIdentifierContext = this
	return this
}

func (this *TypedefDeclarationIdentifierContext) isOneOfFollowingValues(token *scanner.Token) bool {
	return token.IsA(scanner.TokenTypeOpenParen) || token.IsA(scanner.TokenTypeLt) || token.IsA(scanner.TokenTypeEq) || token.IsA(scanner.TokenTypeSemicolon) || token.IsA(scanner.TokenTypeEof)
}

func (this *TypedefDeclarationIdentifierContext) EnsureIdentifier(token *scanner.Token, parser *Parser) *scanner.Token {
	var identifier *scanner.Token = nonNull(token.Next)
	if identifier.Type.IsPseudo() {
		if identifier.IsA(scanner.KeywordFunction) {
			parser.ReportRecoverableErrorWithToken(identifier, diag.ExpectedIdentifierButGotKeyword)
		}
		return identifier
	}
	if identifier.Type.IsBuiltIn() && this.isOneOfFollowingValues(nonNull(identifier.Next)) {
		parser.ReportRecoverableErrorWithToken(identifier, diag.BuiltInIdentifierInDeclaration)
	} else if looksLikeStartOfNextTopLevelDeclaration(identifier) || this.isOneOfFollowingValues(identifier) {
		identifier = parser.InsertSyntheticIdentifier(token, this, diag.ExpectedIdentifier.WithArguments(identifier), nil)
	} else {
		if !identifier.IsKeywordOrIdentifier() {
			parser.ReportRecoverableErrorWithToken(identifier, diag.ExpectedIdentifier)
			identifier = parser.Rewriter().InsertSyntheticIdentifier(identifier, "")
		} else {
			parser.ReportRecoverableErrorWithToken(identifier, diag.ExpectedIdentifierButGotKeyword)
		}
	}
	return identifier
}

func (this *TypedefDeclarationIdentifierContext) EnsureIdentifierPotentiallyRecovered(token *scanner.Token, parser *Parser, isRecovered bool) *scanner.Token {
	var identifier *scanner.Token = nonNull(token.Next)
	if identifier.Type.IsPseudo() {
		if identifier.IsA(scanner.KeywordFunction) {
			parser.ReportRecoverableErrorWithToken(identifier, diag.ExpectedIdentifierButGotKeyword)
		}
		return identifier
	}
	if !isRecovered || !identifier.IsKeywordOrIdentifier() {
		return this.EnsureIdentifier(token, parser)
	}
	parser.ReportRecoverableErrorWithToken(identifier, diag.ExpectedIdentifierButGotKeyword)
	return identifier
}

type TypeReferenceIdentifierContext struct {
	identifierContextBase
}

func (this *TypeReferenceIdentifierContext) initTypeReferenceIdentifierContext() {
	this.identifierContextBase.initIdentifierContextBase("typeReference", nil, false, false, false, false, false, true, diag.ExpectedType)
}

func NewTypeReferenceIdentifierContext() *TypeReferenceIdentifierContext {
	this := &TypeReferenceIdentifierContext{}
	this.initTypeReferenceIdentifierContext()
	this.selfIdentifierContext = this
	return this
}

func (this *TypeReferenceIdentifierContext) initTypeReferenceIdentifierContextContinuation() {
	this.identifierContextBase.initIdentifierContextBase("typeReferenceContinuation", nil, false, false, false, false, true, false, diag.ExpectedIdentifier)
}

func NewTypeReferenceIdentifierContextContinuation() *TypeReferenceIdentifierContext {
	this := &TypeReferenceIdentifierContext{}
	this.initTypeReferenceIdentifierContextContinuation()
	this.selfIdentifierContext = this
	return this
}

func (this *TypeReferenceIdentifierContext) initTypeReferenceIdentifierContextPrefixed() {
	this.identifierContextBase.initIdentifierContextBase("prefixedTypeReference", nil, false, false, false, true, false, true, diag.ExpectedType)
}

func NewTypeReferenceIdentifierContextPrefixed() *TypeReferenceIdentifierContext {
	this := &TypeReferenceIdentifierContext{}
	this.initTypeReferenceIdentifierContextPrefixed()
	this.selfIdentifierContext = this
	return this
}

func (this *TypeReferenceIdentifierContext) EnsureIdentifier(token *scanner.Token, parser *Parser) *scanner.Token {
	var next *scanner.Token = nonNull(token.Next)
	if isValidNonRecordTypeReference(next) {
		return next
	} else if next.IsKeywordOrIdentifier() {
		if next.IsA(scanner.KeywordVoid) {
			parser.ReportRecoverableError(next, diag.InvalidVoid)
		} else if next.Type.IsBuiltIn() {
			if !this.IsBuiltInIdentifierAllowed() {
				parser.ReportRecoverableErrorWithToken(next, diag.BuiltInIdentifierAsType)
			}
		} else if next.IsA(scanner.KeywordVar) {
			parser.ReportRecoverableError(next, diag.VarAsTypeName)
		} else {
			parser.ReportRecoverableErrorWithToken(next, diag.ExpectedType)
		}
		return next
	}
	parser.ReportRecoverableErrorWithToken(next, diag.ExpectedType)
	if !(next.IsA(scanner.TokenTypeLt) || next.IsA(scanner.TokenTypeGt) || next.IsA(scanner.TokenTypeGtGt) || next.IsA(scanner.TokenTypeGtGtGt) || next.IsA(scanner.TokenTypeCloseParen) || next.IsA(scanner.TokenTypeOpenSquareBracket) || next.IsA(scanner.TokenTypeCloseSquareBracket) || next.IsA(scanner.TokenTypeIndex) || next.IsA(scanner.TokenTypeOpenCurlyBracket) || next.IsA(scanner.TokenTypeCloseCurlyBracket) || next.IsA(scanner.TokenTypeComma) || next.IsA(scanner.TokenTypeSemicolon) || next.IsA(scanner.TokenTypeEof)) {
		token = next
		next = nonNull(token.Next)
	}
	return parser.Rewriter().InsertSyntheticIdentifier(token, "")
}

type TypeVariableDeclarationIdentifierContext struct {
	identifierContextBase
}

func (this *TypeVariableDeclarationIdentifierContext) initTypeVariableDeclarationIdentifierContext() {
	this.identifierContextBase.initIdentifierContextBase("typeVariableDeclaration", nil, true, false, false, false, false, false, diag.ExpectedIdentifier)
}

func NewTypeVariableDeclarationIdentifierContext() *TypeVariableDeclarationIdentifierContext {
	this := &TypeVariableDeclarationIdentifierContext{}
	this.initTypeVariableDeclarationIdentifierContext()
	this.selfIdentifierContext = this
	return this
}

func (this *TypeVariableDeclarationIdentifierContext) isOneOfFollowingValues(token *scanner.Token) bool {
	return token.IsA(scanner.TokenTypeLt) || token.IsA(scanner.TokenTypeGt) || token.IsA(scanner.TokenTypeGtGt) || token.IsA(scanner.TokenTypeGtGtGt) || token.IsA(scanner.TokenTypeSemicolon) || token.IsA(scanner.TokenTypeCloseCurlyBracket) || token.IsA(scanner.KeywordExtends) || token.IsA(scanner.KeywordSuper) || token.IsA(scanner.TokenTypeEq) || token.IsA(scanner.TokenTypeGtEq) || token.IsA(scanner.TokenTypeEof)
}

func (this *TypeVariableDeclarationIdentifierContext) EnsureIdentifier(token *scanner.Token, parser *Parser) *scanner.Token {
	var identifier *scanner.Token = nonNull(token.Next)
	if identifier.Type.IsPseudo() {
		return identifier
	}
	if looksLikeStartOfNextTopLevelDeclaration(identifier) || looksLikeStartOfNextClassMember(identifier) || looksLikeStatementStart(identifier) || this.isOneOfFollowingValues(identifier) {
		parser.ReportRecoverableErrorWithToken(identifier, diag.ExpectedIdentifier)
		identifier = parser.Rewriter().InsertSyntheticIdentifier(token, "")
	} else if identifier.Type.IsBuiltIn() {
		parser.ReportRecoverableErrorWithToken(identifier, diag.BuiltInIdentifierInDeclaration)
	} else {
		if !identifier.IsKeywordOrIdentifier() {
			parser.ReportRecoverableErrorWithToken(identifier, diag.ExpectedIdentifier)
			identifier = parser.Rewriter().InsertSyntheticIdentifier(identifier, "")
		} else {
			parser.ReportRecoverableErrorWithToken(identifier, diag.ExpectedIdentifierButGotKeyword)
		}
	}
	return identifier
}

func checkAsyncAwaitYieldAsIdentifier(identifier *scanner.Token, parser *Parser) {
	if !parser.InPlainSync() && identifier.Type.IsPseudo() {
		if identifier.IsA(scanner.KeywordAwait) {
			parser.ReportRecoverableError(identifier, diag.AwaitAsIdentifier)
		} else if identifier.IsA(scanner.KeywordYield) {
			parser.ReportRecoverableError(identifier, diag.YieldAsIdentifier)
		}
	}
}

func looksLikeStartOfNextClassMember(token *scanner.Token) bool {
	return token.IsModifier() || token.IsA(scanner.TokenTypeAt) || token.IsA(scanner.KeywordGet) || token.IsA(scanner.KeywordSet) || token.IsA(scanner.KeywordVoid) || token.IsA(scanner.TokenTypeEof)
}

func looksLikeStartOfNextTopLevelDeclaration(token *scanner.Token) bool {
	return token.IsTopLevelKeyword() || token.IsA(scanner.KeywordConst) || token.IsA(scanner.KeywordGet) || token.IsA(scanner.KeywordFinal) || token.IsA(scanner.KeywordSet) || token.IsA(scanner.KeywordVar) || token.IsA(scanner.KeywordVoid) || token.IsA(scanner.TokenTypeEof)
}

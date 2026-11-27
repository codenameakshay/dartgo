// Port of identifier_context.dart.

package parser

import (
	"github.com/codenameakshay/dartgo/internal/parser/diag"
	"github.com/codenameakshay/dartgo/internal/scanner"
)

type identifierContextBase struct {
	selfIdentifierContext        IdentifierContext
	name                         string
	inDeclaration                bool
	inLibraryOrPartOfDeclaration bool
	inSymbol                     bool
	isContinuation               bool
	isScopeReference             bool
	isBuiltInIdentifierAllowed   bool
	allowedInConstantExpression  bool
	recoveryTemplate             *diag.Template[func(lexeme *scanner.Token) *diag.Message]
}

type IdentifierContext interface {
	String() string
	EnsureIdentifier(token *scanner.Token, parser *Parser) *scanner.Token
	EnsureIdentifierPotentiallyRecovered(token *scanner.Token, parser *Parser, isRecovered bool) *scanner.Token
	InDeclaration() bool
	InLibraryOrPartOfDeclaration() bool
	InSymbol() bool
	IsContinuation() bool
	IsScopeReference() bool
	IsBuiltInIdentifierAllowed() bool
	AllowedInConstantExpression() bool
	RecoveryTemplate() *diag.Template[func(lexeme *scanner.Token) *diag.Message]
	AllowsNewAsIdentifier() bool
}

func (this *identifierContextBase) initIdentifierContextBase(name string, allowedInConstantExpression *bool, inDeclaration bool, inLibraryOrPartOfDeclaration bool, inSymbol bool, isBuiltInIdentifierAllowed bool, isContinuation bool, isScopeReference bool, recoveryTemplate *diag.Template[func(lexeme *scanner.Token) *diag.Message]) {
	this.name = name
	this.inDeclaration = inDeclaration
	this.inLibraryOrPartOfDeclaration = inLibraryOrPartOfDeclaration
	this.inSymbol = inSymbol
	this.isBuiltInIdentifierAllowed = isBuiltInIdentifierAllowed
	this.isContinuation = isContinuation
	this.isScopeReference = isScopeReference
	this.recoveryTemplate = recoveryTemplate
	this.allowedInConstantExpression = func() bool {
		if _v := allowedInConstantExpression; _v != nil {
			return *_v
		}
		return (inDeclaration || isContinuation || inSymbol)
	}()
}

func (this *identifierContextBase) InDeclaration() bool { return this.inDeclaration }

func (this *identifierContextBase) InLibraryOrPartOfDeclaration() bool {
	return this.inLibraryOrPartOfDeclaration
}

func (this *identifierContextBase) InSymbol() bool { return this.inSymbol }

func (this *identifierContextBase) IsContinuation() bool { return this.isContinuation }

func (this *identifierContextBase) IsScopeReference() bool { return this.isScopeReference }

func (this *identifierContextBase) IsBuiltInIdentifierAllowed() bool {
	return this.isBuiltInIdentifierAllowed
}

func (this *identifierContextBase) AllowedInConstantExpression() bool {
	return this.allowedInConstantExpression
}

func (this *identifierContextBase) RecoveryTemplate() *diag.Template[func(lexeme *scanner.Token) *diag.Message] {
	return this.recoveryTemplate
}

var IdentifierContextImportPrefixDeclaration *ImportPrefixIdentifierContext = NewImportPrefixIdentifierContext()

var IdentifierContextDottedName *DottedNameIdentifierContext = NewDottedNameIdentifierContext()

var IdentifierContextDottedNameContinuation *DottedNameIdentifierContext = NewDottedNameIdentifierContextContinuation()

var IdentifierContextCombinator *CombinatorIdentifierContext = NewCombinatorIdentifierContext()

var IdentifierContextMetadataReference *MetadataReferenceIdentifierContext = NewMetadataReferenceIdentifierContext()

var IdentifierContextMetadataContinuation *MetadataReferenceIdentifierContext = NewMetadataReferenceIdentifierContextContinuation()

var IdentifierContextMetadataContinuationAfterTypeArguments *MetadataReferenceIdentifierContext = NewMetadataReferenceIdentifierContextContinuationAfterTypeArguments()

var IdentifierContextTypedefDeclaration *TypedefDeclarationIdentifierContext = NewTypedefDeclarationIdentifierContext()

var IdentifierContextFieldInitializer *FieldInitializerIdentifierContext = NewFieldInitializerIdentifierContext()

var IdentifierContextFormalParameterDeclaration *FormalParameterDeclarationIdentifierContext = NewFormalParameterDeclarationIdentifierContext()

var IdentifierContextRecordFieldDeclaration *RecordFieldDeclarationIdentifierContext = NewRecordFieldDeclarationIdentifierContext()

var IdentifierContextCatchParameter *CatchParameterIdentifierContext = NewCatchParameterIdentifierContext()

var IdentifierContextLibraryName *LibraryIdentifierContext = NewLibraryIdentifierContext()

var IdentifierContextLibraryNameContinuation *LibraryIdentifierContext = NewLibraryIdentifierContextContinuation()

var IdentifierContextPartName *LibraryIdentifierContext = NewLibraryIdentifierContextPartName()

var IdentifierContextPartNameContinuation *LibraryIdentifierContext = NewLibraryIdentifierContextPartNameContinuation()

var IdentifierContextEnumDeclaration *EnumDeclarationIdentifierContext = NewEnumDeclarationIdentifierContext()

var IdentifierContextEnumValueDeclaration *EnumValueDeclarationIdentifierContext = NewEnumValueDeclarationIdentifierContext()

var IdentifierContextClassOrMixinOrExtensionDeclaration *ClassOrMixinOrExtensionIdentifierContext = NewClassOrMixinOrExtensionIdentifierContext()

var IdentifierContextTypeVariableDeclaration *TypeVariableDeclarationIdentifierContext = NewTypeVariableDeclarationIdentifierContext()

var IdentifierContextPrefixedTypeReference *TypeReferenceIdentifierContext = NewTypeReferenceIdentifierContextPrefixed()

var IdentifierContextTypeReference *TypeReferenceIdentifierContext = NewTypeReferenceIdentifierContext()

var IdentifierContextTypeReferenceContinuation *TypeReferenceIdentifierContext = NewTypeReferenceIdentifierContextContinuation()

var IdentifierContextTopLevelVariableDeclaration *TopLevelDeclarationIdentifierContext = NewTopLevelDeclarationIdentifierContext("topLevelVariableDeclaration", []*scanner.TokenType{scanner.TokenTypeSemicolon, scanner.TokenTypeEq, scanner.TokenTypeComma, scanner.TokenTypeEof})

var IdentifierContextFieldDeclaration *FieldDeclarationIdentifierContext = NewFieldDeclarationIdentifierContext()

var IdentifierContextTopLevelFunctionDeclaration *TopLevelDeclarationIdentifierContext = NewTopLevelDeclarationIdentifierContext("topLevelFunctionDeclaration", []*scanner.TokenType{scanner.TokenTypeLt, scanner.TokenTypeOpenParen, scanner.TokenTypeOpenCurlyBracket, scanner.TokenTypeFunction, scanner.KeywordAsync, scanner.KeywordSync, scanner.TokenTypeEof})

var IdentifierContextMethodDeclaration *MethodDeclarationIdentifierContext = NewMethodDeclarationIdentifierContext()

var IdentifierContextMethodDeclarationContinuation *MethodDeclarationIdentifierContext = NewMethodDeclarationIdentifierContextContinuation()

var IdentifierContextOperatorName *MethodDeclarationIdentifierContext = NewMethodDeclarationIdentifierContextContinuation()

var IdentifierContextLocalFunctionDeclaration *LocalFunctionDeclarationIdentifierContext = NewLocalFunctionDeclarationIdentifierContext()

var IdentifierContextLocalFunctionDeclarationContinuation *LocalFunctionDeclarationIdentifierContext = NewLocalFunctionDeclarationIdentifierContextContinuation()

var IdentifierContextConstructorReference *ConstructorReferenceIdentifierContext = NewConstructorReferenceIdentifierContext()

var IdentifierContextConstructorReferenceContinuation *ConstructorReferenceIdentifierContext = NewConstructorReferenceIdentifierContextContinuation()

var IdentifierContextConstructorReferenceContinuationAfterTypeArguments *ConstructorReferenceIdentifierContext = NewConstructorReferenceIdentifierContextContinuationAfterTypeArguments()

var IdentifierContextPrimaryConstructorDeclaration IdentifierContext = NewMethodDeclarationIdentifierContextPrimaryConstructor()

var IdentifierContextLabelDeclaration *LabelDeclarationIdentifierContext = NewLabelDeclarationIdentifierContext()

var IdentifierContextLiteralSymbol *LiteralSymbolIdentifierContext = NewLiteralSymbolIdentifierContext()

var IdentifierContextLiteralSymbolContinuation *LiteralSymbolIdentifierContext = NewLiteralSymbolIdentifierContextContinuation()

var IdentifierContextExpression *ExpressionIdentifierContext = NewExpressionIdentifierContext()

var IdentifierContextExpressionContinuation *ExpressionIdentifierContext = NewExpressionIdentifierContextContinuation()

var IdentifierContextNamedArgumentReference *NamedArgumentReferenceIdentifierContext = NewNamedArgumentReferenceIdentifierContext()

var IdentifierContextNamedRecordFieldReference *NamedRecordFieldReferenceIdentifierContext = NewNamedRecordFieldReferenceIdentifierContext()

var IdentifierContextLocalVariableDeclaration *LocalVariableDeclarationIdentifierContext = NewLocalVariableDeclarationIdentifierContext()

var IdentifierContextLabelReference *LabelReferenceIdentifierContext = NewLabelReferenceIdentifierContext()

func (this *identifierContextBase) String() string {
	return this.name
}

func (this *identifierContextBase) AllowsNewAsIdentifier() bool {
	return false
}

func (this *identifierContextBase) EnsureIdentifierPotentiallyRecovered(token *scanner.Token, parser *Parser, isRecovered bool) *scanner.Token {
	return this.selfIdentifierContext.EnsureIdentifier(token, parser)
}

func looksLikeExpressionStart(next *scanner.Token) bool {
	return next.IsIdentifier() || next.IsKeyword() && !looksLikeStatementStart(next) || next.IsA(scanner.TokenTypeDouble) || next.IsA(scanner.TokenTypeDoubleWithSeparators) || next.IsA(scanner.TokenTypeHash) || next.IsA(scanner.TokenTypeHexadecimal) || next.IsA(scanner.TokenTypeHexadecimalWithSeparators) || next.IsA(scanner.TokenTypeIdentifier) || next.IsA(scanner.TokenTypeInt) || next.IsA(scanner.TokenTypeIntWithSeparators) || next.IsA(scanner.TokenTypeString) || next.IsA(scanner.TokenTypeOpenCurlyBracket) || next.IsA(scanner.TokenTypeOpenParen) || next.IsA(scanner.TokenTypeOpenSquareBracket) || next.IsA(scanner.TokenTypeIndex) || next.IsA(scanner.TokenTypeLt) || next.IsA(scanner.TokenTypeBang) || next.IsA(scanner.TokenTypeMinus) || next.IsA(scanner.TokenTypeTilde) || next.IsA(scanner.TokenTypePlusPlus) || next.IsA(scanner.TokenTypeMinusMinus)
}

func looksLikePatternStart(next *scanner.Token) bool {
	return next.IsIdentifier() || next.IsA(scanner.TokenTypeDouble) || next.IsA(scanner.TokenTypeDoubleWithSeparators) || next.IsA(scanner.TokenTypeHash) || next.IsA(scanner.TokenTypeHexadecimal) || next.IsA(scanner.TokenTypeHexadecimalWithSeparators) || next.IsA(scanner.TokenTypeIdentifier) || next.IsA(scanner.TokenTypeInt) || next.IsA(scanner.TokenTypeIntWithSeparators) || next.IsA(scanner.TokenTypeString) || next.IsA(scanner.KeywordNull) || next.IsA(scanner.KeywordFalse) || next.IsA(scanner.KeywordTrue) || next.IsA(scanner.TokenTypeOpenCurlyBracket) || next.IsA(scanner.TokenTypeOpenParen) || next.IsA(scanner.TokenTypeOpenSquareBracket) || next.IsA(scanner.TokenTypeIndex) || next.IsA(scanner.TokenTypeLt) || next.IsA(scanner.TokenTypeLtEq) || next.IsA(scanner.TokenTypeGt) || next.IsA(scanner.TokenTypeGtEq) || next.IsA(scanner.TokenTypeBangEq) || next.IsA(scanner.TokenTypeEqEq) || next.IsA(scanner.KeywordVar) || next.IsA(scanner.KeywordFinal) || next.IsA(scanner.KeywordConst)
}

func looksLikeStatementStart(token *scanner.Token) bool {
	return token.IsA(scanner.TokenTypeAt) || token.IsA(scanner.KeywordAssert) || token.IsA(scanner.KeywordBreak) || token.IsA(scanner.KeywordContinue) || token.IsA(scanner.KeywordDo) || token.IsA(scanner.KeywordElse) || token.IsA(scanner.KeywordFinal) || token.IsA(scanner.KeywordFor) || token.IsA(scanner.KeywordIf) || token.IsA(scanner.KeywordReturn) || token.IsA(scanner.KeywordSwitch) || token.IsA(scanner.KeywordTry) || token.IsA(scanner.KeywordVar) || token.IsA(scanner.KeywordVoid) || token.IsA(scanner.KeywordWhile) || token.IsA(scanner.TokenTypeEof)
}

func isOkNextValueInFormalParameter(token *scanner.Token) bool {
	return token.IsA(scanner.TokenTypeEq) || token.IsA(scanner.TokenTypeColon) || token.IsA(scanner.TokenTypeComma) || token.IsA(scanner.TokenTypeCloseParen) || token.IsA(scanner.TokenTypeCloseSquareBracket) || token.IsA(scanner.TokenTypeCloseCurlyBracket)
}

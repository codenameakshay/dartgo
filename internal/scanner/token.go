// Port of token.dart.
//
// The Dart token class hierarchy (SimpleToken, StringToken, BeginToken,
// KeywordToken, Synthetic*Token, CommentToken, ErrorToken, ...) is one Go
// struct with a class tag: the parser port rewrites token links in place and
// needs plain field access (Next, Previous, EndToken) and pointer identity.
// Constructors keep the Dart class names.

package scanner

import "strconv"

const (
	NO_PRECEDENCE             = 0
	ASSIGNMENT_PRECEDENCE     = 1
	CASCADE_PRECEDENCE        = 2
	CONDITIONAL_PRECEDENCE    = 3
	IF_NULL_PRECEDENCE        = 4
	LOGICAL_OR_PRECEDENCE     = 5
	LOGICAL_AND_PRECEDENCE    = 6
	EQUALITY_PRECEDENCE       = 7
	RELATIONAL_PRECEDENCE     = 8
	BITWISE_OR_PRECEDENCE     = 9
	BITWISE_XOR_PRECEDENCE    = 10
	BITWISE_AND_PRECEDENCE    = 11
	SHIFT_PRECEDENCE          = 12
	ADDITIVE_PRECEDENCE       = 13
	MULTIPLICATIVE_PRECEDENCE = 14
	PREFIX_PRECEDENCE         = 15
	POSTFIX_PRECEDENCE        = 16
	SELECTOR_PRECEDENCE       = 17
)

type KeywordStyle uint8

const (
	KeywordStyleNone KeywordStyle = iota
	KeywordStyleReserved
	KeywordStyleBuiltIn
	KeywordStylePseudo
)

// TokenType is also the Dart Keyword class: a keyword is a TokenType whose
// KeywordStyle is not KeywordStyleNone.
type TokenType struct {
	Index                              int
	Lexeme                             string
	Name                               string
	Precedence                         int
	Kind                               int
	BinaryOperatorOfCompoundAssignment *TokenType
	IsBinaryOperator                   bool
	IsModifier                         bool
	IsOperator                         bool
	IsTopLevelKeyword                  bool
	IsUserDefinableOperator            bool
	StringValueShouldBeNull            bool
	KeywordStyle                       KeywordStyle
}

type Keyword = TokenType

// StringValue returns nil where Dart's stringValue is null.
func (t *TokenType) StringValue() *string {
	if t.StringValueShouldBeNull {
		return nil
	}
	return &t.Lexeme
}

func (t *TokenType) IsAdditiveOperator() bool       { return t.Precedence == ADDITIVE_PRECEDENCE }
func (t *TokenType) IsAssignmentOperator() bool     { return t.Precedence == ASSIGNMENT_PRECEDENCE }
func (t *TokenType) IsMultiplicativeOperator() bool { return t.Precedence == MULTIPLICATIVE_PRECEDENCE }
func (t *TokenType) IsShiftOperator() bool          { return t.Precedence == SHIFT_PRECEDENCE }
func (t *TokenType) IsUnaryPostfixOperator() bool   { return t.Precedence == POSTFIX_PRECEDENCE }
func (t *TokenType) IsSelectorOperator() bool       { return t.Precedence == SELECTOR_PRECEDENCE }
func (t *TokenType) IsKeyword() bool                { return t.Kind == KEYWORD_TOKEN }
func (t *TokenType) IsBuiltIn() bool                { return t.KeywordStyle == KeywordStyleBuiltIn }
func (t *TokenType) IsPseudo() bool                 { return t.KeywordStyle == KeywordStylePseudo }
func (t *TokenType) IsReservedWord() bool           { return t.KeywordStyle == KeywordStyleReserved }
func (t *TokenType) IsBuiltInOrPseudo() bool        { return t.IsBuiltIn() || t.IsPseudo() }

func (t *TokenType) IsAssociativeOperator() bool {
	return t == TokenTypeAmpersand ||
		t == TokenTypeAmpersandAmpersand ||
		t == TokenTypeBar ||
		t == TokenTypeBarBar ||
		t == TokenTypeCaret ||
		t == TokenTypePlus ||
		t == TokenTypeStar
}

func (t *TokenType) IsEqualityOperator() bool {
	return t == TokenTypeBangEq || t == TokenTypeEqEq
}

func (t *TokenType) IsIncrementOperator() bool {
	return t == TokenTypePlusPlus || t == TokenTypeMinusMinus
}

func (t *TokenType) IsRelationalOperator() bool {
	return t == TokenTypeLt || t == TokenTypeLtEq || t == TokenTypeGt || t == TokenTypeGtEq
}

func (t *TokenType) IsUnaryPrefixOperator() bool {
	return t.Precedence == PREFIX_PRECEDENCE ||
		t == TokenTypeMinus ||
		t == TokenTypePlusPlus ||
		t == TokenTypeMinusMinus
}

func (t *TokenType) String() string { return t.Name }

// Code generated from token.dart; keep in sync with upstream by diff.

var TokenTypeUnused = &TokenType{Index: 255, Lexeme: "", Name: "UNUSED", Precedence: NO_PRECEDENCE, Kind: EOF_TOKEN}
var TokenTypeEof = &TokenType{Index: 0, Lexeme: "", Name: "EOF", Precedence: NO_PRECEDENCE, Kind: EOF_TOKEN}
var TokenTypeDouble = &TokenType{Index: 1, Lexeme: "double", Name: "DOUBLE", Precedence: NO_PRECEDENCE, Kind: DOUBLE_TOKEN, StringValueShouldBeNull: true}
var TokenTypeDoubleWithSeparators = &TokenType{Index: 2, Lexeme: "double", Name: "DOUBLE_WITH_SEPARATORS", Precedence: NO_PRECEDENCE, Kind: DOUBLE_TOKEN, StringValueShouldBeNull: true}
var TokenTypeHexadecimal = &TokenType{Index: 3, Lexeme: "hexadecimal", Name: "HEXADECIMAL", Precedence: NO_PRECEDENCE, Kind: HEXADECIMAL_TOKEN, StringValueShouldBeNull: true}
var TokenTypeHexadecimalWithSeparators = &TokenType{Index: 4, Lexeme: "hexadecimal", Name: "HEXADECIMAL_WITH_SEPARATORS", Precedence: NO_PRECEDENCE, Kind: HEXADECIMAL_TOKEN, StringValueShouldBeNull: true}
var TokenTypeIdentifier = &TokenType{Index: 5, Lexeme: "identifier", Name: "IDENTIFIER", Precedence: NO_PRECEDENCE, Kind: IDENTIFIER_TOKEN, StringValueShouldBeNull: true}
var TokenTypeInt = &TokenType{Index: 6, Lexeme: "int", Name: "INT", Precedence: NO_PRECEDENCE, Kind: INT_TOKEN, StringValueShouldBeNull: true}
var TokenTypeIntWithSeparators = &TokenType{Index: 7, Lexeme: "int", Name: "INT_WITH_SEPARATORS", Precedence: NO_PRECEDENCE, Kind: INT_TOKEN, StringValueShouldBeNull: true}
var TokenTypeMultiLineComment = &TokenType{Index: 8, Lexeme: "comment", Name: "MULTI_LINE_COMMENT", Precedence: NO_PRECEDENCE, Kind: COMMENT_TOKEN, StringValueShouldBeNull: true}
var TokenTypeScriptTag = &TokenType{Index: 9, Lexeme: "script", Name: "SCRIPT_TAG", Precedence: NO_PRECEDENCE, Kind: SCRIPT_TOKEN}
var TokenTypeSingleLineComment = &TokenType{Index: 10, Lexeme: "comment", Name: "SINGLE_LINE_COMMENT", Precedence: NO_PRECEDENCE, Kind: COMMENT_TOKEN, StringValueShouldBeNull: true}
var TokenTypeString = &TokenType{Index: 11, Lexeme: "string", Name: "STRING", Precedence: NO_PRECEDENCE, Kind: STRING_TOKEN, StringValueShouldBeNull: true}
var TokenTypeAmpersand = &TokenType{Index: 12, Lexeme: "&", Name: "AMPERSAND", Precedence: BITWISE_AND_PRECEDENCE, Kind: AMPERSAND_TOKEN, IsBinaryOperator: true, IsOperator: true, IsUserDefinableOperator: true}
var TokenTypeAmpersandAmpersand = &TokenType{Index: 13, Lexeme: "&&", Name: "AMPERSAND_AMPERSAND", Precedence: LOGICAL_AND_PRECEDENCE, Kind: AMPERSAND_AMPERSAND_TOKEN, IsBinaryOperator: true, IsOperator: true}
var TokenTypeAmpersandAmpersandEq = &TokenType{Index: 14, Lexeme: "&&=", Name: "AMPERSAND_AMPERSAND_EQ", Precedence: ASSIGNMENT_PRECEDENCE, Kind: AMPERSAND_AMPERSAND_EQ_TOKEN, IsOperator: true, BinaryOperatorOfCompoundAssignment: TokenTypeAmpersandAmpersand}
var TokenTypeAmpersandEq = &TokenType{Index: 15, Lexeme: "&=", Name: "AMPERSAND_EQ", Precedence: ASSIGNMENT_PRECEDENCE, Kind: AMPERSAND_EQ_TOKEN, IsOperator: true, BinaryOperatorOfCompoundAssignment: TokenTypeAmpersand}
var TokenTypeAt = &TokenType{Index: 16, Lexeme: "@", Name: "AT", Precedence: NO_PRECEDENCE, Kind: AT_TOKEN}
var TokenTypeBang = &TokenType{Index: 17, Lexeme: "!", Name: "BANG", Precedence: PREFIX_PRECEDENCE, Kind: BANG_TOKEN, IsOperator: true}
var TokenTypeBangEq = &TokenType{Index: 18, Lexeme: "!=", Name: "BANG_EQ", Precedence: EQUALITY_PRECEDENCE, Kind: BANG_EQ_TOKEN, IsOperator: true}
var TokenTypeBangEqEq = &TokenType{Index: 19, Lexeme: "!==", Name: "BANG_EQ_EQ", Precedence: EQUALITY_PRECEDENCE, Kind: BANG_EQ_EQ_TOKEN}
var TokenTypeBar = &TokenType{Index: 20, Lexeme: "|", Name: "BAR", Precedence: BITWISE_OR_PRECEDENCE, Kind: BAR_TOKEN, IsBinaryOperator: true, IsOperator: true, IsUserDefinableOperator: true}
var TokenTypeBarBar = &TokenType{Index: 21, Lexeme: "||", Name: "BAR_BAR", Precedence: LOGICAL_OR_PRECEDENCE, Kind: BAR_BAR_TOKEN, IsBinaryOperator: true, IsOperator: true}
var TokenTypeBarBarEq = &TokenType{Index: 22, Lexeme: "||=", Name: "BAR_BAR_EQ", Precedence: ASSIGNMENT_PRECEDENCE, Kind: BAR_BAR_EQ_TOKEN, IsOperator: true, BinaryOperatorOfCompoundAssignment: TokenTypeBarBar}
var TokenTypeBarEq = &TokenType{Index: 23, Lexeme: "|=", Name: "BAR_EQ", Precedence: ASSIGNMENT_PRECEDENCE, Kind: BAR_EQ_TOKEN, IsOperator: true, BinaryOperatorOfCompoundAssignment: TokenTypeBar}
var TokenTypeColon = &TokenType{Index: 24, Lexeme: ":", Name: "COLON", Precedence: NO_PRECEDENCE, Kind: COLON_TOKEN}
var TokenTypeComma = &TokenType{Index: 25, Lexeme: ",", Name: "COMMA", Precedence: NO_PRECEDENCE, Kind: COMMA_TOKEN}
var TokenTypeCaret = &TokenType{Index: 26, Lexeme: "^", Name: "CARET", Precedence: BITWISE_XOR_PRECEDENCE, Kind: CARET_TOKEN, IsBinaryOperator: true, IsOperator: true, IsUserDefinableOperator: true}
var TokenTypeCaretEq = &TokenType{Index: 27, Lexeme: "^=", Name: "CARET_EQ", Precedence: ASSIGNMENT_PRECEDENCE, Kind: CARET_EQ_TOKEN, IsOperator: true, BinaryOperatorOfCompoundAssignment: TokenTypeCaret}
var TokenTypeCloseCurlyBracket = &TokenType{Index: 28, Lexeme: "}", Name: "CLOSE_CURLY_BRACKET", Precedence: NO_PRECEDENCE, Kind: CLOSE_CURLY_BRACKET_TOKEN}
var TokenTypeCloseParen = &TokenType{Index: 29, Lexeme: ")", Name: "CLOSE_PAREN", Precedence: NO_PRECEDENCE, Kind: CLOSE_PAREN_TOKEN}
var TokenTypeCloseSquareBracket = &TokenType{Index: 30, Lexeme: "]", Name: "CLOSE_SQUARE_BRACKET", Precedence: NO_PRECEDENCE, Kind: CLOSE_SQUARE_BRACKET_TOKEN}
var TokenTypeEq = &TokenType{Index: 31, Lexeme: "=", Name: "EQ", Precedence: ASSIGNMENT_PRECEDENCE, Kind: EQ_TOKEN, IsOperator: true}
var TokenTypeEqEq = &TokenType{Index: 32, Lexeme: "==", Name: "EQ_EQ", Precedence: EQUALITY_PRECEDENCE, Kind: EQ_EQ_TOKEN, IsBinaryOperator: true, IsOperator: true, IsUserDefinableOperator: true}
var TokenTypeEqEqEq = &TokenType{Index: 33, Lexeme: "===", Name: "EQ_EQ_EQ", Precedence: EQUALITY_PRECEDENCE, Kind: EQ_EQ_EQ_TOKEN}
var TokenTypeFunction = &TokenType{Index: 34, Lexeme: "=>", Name: "FUNCTION", Precedence: NO_PRECEDENCE, Kind: FUNCTION_TOKEN}
var TokenTypeGt = &TokenType{Index: 35, Lexeme: ">", Name: "GT", Precedence: RELATIONAL_PRECEDENCE, Kind: GT_TOKEN, IsBinaryOperator: true, IsOperator: true, IsUserDefinableOperator: true}
var TokenTypeGtEq = &TokenType{Index: 36, Lexeme: ">=", Name: "GT_EQ", Precedence: RELATIONAL_PRECEDENCE, Kind: GT_EQ_TOKEN, IsBinaryOperator: true, IsOperator: true, IsUserDefinableOperator: true}
var TokenTypeGtGt = &TokenType{Index: 37, Lexeme: ">>", Name: "GT_GT", Precedence: SHIFT_PRECEDENCE, Kind: GT_GT_TOKEN, IsBinaryOperator: true, IsOperator: true, IsUserDefinableOperator: true}
var TokenTypeGtGtEq = &TokenType{Index: 38, Lexeme: ">>=", Name: "GT_GT_EQ", Precedence: ASSIGNMENT_PRECEDENCE, Kind: GT_GT_EQ_TOKEN, IsOperator: true, BinaryOperatorOfCompoundAssignment: TokenTypeGtGt}
var TokenTypeGtGtGt = &TokenType{Index: 39, Lexeme: ">>>", Name: "GT_GT_GT", Precedence: SHIFT_PRECEDENCE, Kind: GT_GT_GT_TOKEN, IsBinaryOperator: true, IsOperator: true, IsUserDefinableOperator: true}
var TokenTypeGtGtGtEq = &TokenType{Index: 40, Lexeme: ">>>=", Name: "GT_GT_GT_EQ", Precedence: ASSIGNMENT_PRECEDENCE, Kind: GT_GT_GT_EQ_TOKEN, IsOperator: true, BinaryOperatorOfCompoundAssignment: TokenTypeGtGtGt}
var TokenTypeHash = &TokenType{Index: 41, Lexeme: "#", Name: "HASH", Precedence: NO_PRECEDENCE, Kind: HASH_TOKEN}
var TokenTypeIndex = &TokenType{Index: 42, Lexeme: "[]", Name: "INDEX", Precedence: SELECTOR_PRECEDENCE, Kind: INDEX_TOKEN, IsOperator: true, IsUserDefinableOperator: true}
var TokenTypeIndexEq = &TokenType{Index: 43, Lexeme: "[]=", Name: "INDEX_EQ", Precedence: NO_PRECEDENCE, Kind: INDEX_EQ_TOKEN, IsOperator: true, IsUserDefinableOperator: true}
var TokenTypeLt = &TokenType{Index: 44, Lexeme: "<", Name: "LT", Precedence: RELATIONAL_PRECEDENCE, Kind: LT_TOKEN, IsBinaryOperator: true, IsOperator: true, IsUserDefinableOperator: true}
var TokenTypeLtEq = &TokenType{Index: 45, Lexeme: "<=", Name: "LT_EQ", Precedence: RELATIONAL_PRECEDENCE, Kind: LT_EQ_TOKEN, IsBinaryOperator: true, IsOperator: true, IsUserDefinableOperator: true}
var TokenTypeLtLt = &TokenType{Index: 46, Lexeme: "<<", Name: "LT_LT", Precedence: SHIFT_PRECEDENCE, Kind: LT_LT_TOKEN, IsBinaryOperator: true, IsOperator: true, IsUserDefinableOperator: true}
var TokenTypeLtLtEq = &TokenType{Index: 47, Lexeme: "<<=", Name: "LT_LT_EQ", Precedence: ASSIGNMENT_PRECEDENCE, Kind: LT_LT_EQ_TOKEN, IsOperator: true, BinaryOperatorOfCompoundAssignment: TokenTypeLtLt}
var TokenTypeMinus = &TokenType{Index: 48, Lexeme: "-", Name: "MINUS", Precedence: ADDITIVE_PRECEDENCE, Kind: MINUS_TOKEN, IsBinaryOperator: true, IsOperator: true, IsUserDefinableOperator: true}
var TokenTypeMinusEq = &TokenType{Index: 49, Lexeme: "-=", Name: "MINUS_EQ", Precedence: ASSIGNMENT_PRECEDENCE, Kind: MINUS_EQ_TOKEN, IsOperator: true, BinaryOperatorOfCompoundAssignment: TokenTypeMinus}
var TokenTypeMinusMinus = &TokenType{Index: 50, Lexeme: "--", Name: "MINUS_MINUS", Precedence: POSTFIX_PRECEDENCE, Kind: MINUS_MINUS_TOKEN, IsOperator: true}
var TokenTypeOpenCurlyBracket = &TokenType{Index: 51, Lexeme: "{", Name: "OPEN_CURLY_BRACKET", Precedence: NO_PRECEDENCE, Kind: OPEN_CURLY_BRACKET_TOKEN}
var TokenTypeOpenParen = &TokenType{Index: 52, Lexeme: "(", Name: "OPEN_PAREN", Precedence: SELECTOR_PRECEDENCE, Kind: OPEN_PAREN_TOKEN}
var TokenTypeOpenSquareBracket = &TokenType{Index: 53, Lexeme: "[", Name: "OPEN_SQUARE_BRACKET", Precedence: SELECTOR_PRECEDENCE, Kind: OPEN_SQUARE_BRACKET_TOKEN}
var TokenTypePercent = &TokenType{Index: 54, Lexeme: "%", Name: "PERCENT", Precedence: MULTIPLICATIVE_PRECEDENCE, Kind: PERCENT_TOKEN, IsBinaryOperator: true, IsOperator: true, IsUserDefinableOperator: true}
var TokenTypePercentEq = &TokenType{Index: 55, Lexeme: "%=", Name: "PERCENT_EQ", Precedence: ASSIGNMENT_PRECEDENCE, Kind: PERCENT_EQ_TOKEN, IsOperator: true, BinaryOperatorOfCompoundAssignment: TokenTypePercent}
var TokenTypePeriod = &TokenType{Index: 56, Lexeme: ".", Name: "PERIOD", Precedence: SELECTOR_PRECEDENCE, Kind: PERIOD_TOKEN}
var TokenTypePeriodPeriod = &TokenType{Index: 57, Lexeme: "..", Name: "PERIOD_PERIOD", Precedence: CASCADE_PRECEDENCE, Kind: PERIOD_PERIOD_TOKEN, IsOperator: true}
var TokenTypePlus = &TokenType{Index: 58, Lexeme: "+", Name: "PLUS", Precedence: ADDITIVE_PRECEDENCE, Kind: PLUS_TOKEN, IsBinaryOperator: true, IsOperator: true, IsUserDefinableOperator: true}
var TokenTypePlusEq = &TokenType{Index: 59, Lexeme: "+=", Name: "PLUS_EQ", Precedence: ASSIGNMENT_PRECEDENCE, Kind: PLUS_EQ_TOKEN, IsOperator: true, BinaryOperatorOfCompoundAssignment: TokenTypePlus}
var TokenTypePlusPlus = &TokenType{Index: 60, Lexeme: "++", Name: "PLUS_PLUS", Precedence: POSTFIX_PRECEDENCE, Kind: PLUS_PLUS_TOKEN, IsOperator: true}
var TokenTypeQuestion = &TokenType{Index: 61, Lexeme: "?", Name: "QUESTION", Precedence: CONDITIONAL_PRECEDENCE, Kind: QUESTION_TOKEN, IsOperator: true}
var TokenTypeQuestionPeriod = &TokenType{Index: 62, Lexeme: "?.", Name: "QUESTION_PERIOD", Precedence: SELECTOR_PRECEDENCE, Kind: QUESTION_PERIOD_TOKEN, IsOperator: true}
var TokenTypeQuestionQuestion = &TokenType{Index: 63, Lexeme: "??", Name: "QUESTION_QUESTION", Precedence: IF_NULL_PRECEDENCE, Kind: QUESTION_QUESTION_TOKEN, IsBinaryOperator: true, IsOperator: true}
var TokenTypeQuestionQuestionEq = &TokenType{Index: 64, Lexeme: "??=", Name: "QUESTION_QUESTION_EQ", Precedence: ASSIGNMENT_PRECEDENCE, Kind: QUESTION_QUESTION_EQ_TOKEN, IsOperator: true, BinaryOperatorOfCompoundAssignment: TokenTypeQuestionQuestion}
var TokenTypeSemicolon = &TokenType{Index: 65, Lexeme: ";", Name: "SEMICOLON", Precedence: NO_PRECEDENCE, Kind: SEMICOLON_TOKEN}
var TokenTypeSlash = &TokenType{Index: 66, Lexeme: "/", Name: "SLASH", Precedence: MULTIPLICATIVE_PRECEDENCE, Kind: SLASH_TOKEN, IsBinaryOperator: true, IsOperator: true, IsUserDefinableOperator: true}
var TokenTypeSlashEq = &TokenType{Index: 67, Lexeme: "/=", Name: "SLASH_EQ", Precedence: ASSIGNMENT_PRECEDENCE, Kind: SLASH_EQ_TOKEN, IsOperator: true, BinaryOperatorOfCompoundAssignment: TokenTypeSlash}
var TokenTypeStar = &TokenType{Index: 68, Lexeme: "*", Name: "STAR", Precedence: MULTIPLICATIVE_PRECEDENCE, Kind: STAR_TOKEN, IsBinaryOperator: true, IsOperator: true, IsUserDefinableOperator: true}
var TokenTypeStarEq = &TokenType{Index: 69, Lexeme: "*=", Name: "STAR_EQ", Precedence: ASSIGNMENT_PRECEDENCE, Kind: STAR_EQ_TOKEN, IsOperator: true, BinaryOperatorOfCompoundAssignment: TokenTypeStar}
var TokenTypeStringInterpolationExpression = &TokenType{Index: 70, Lexeme: "${", Name: "STRING_INTERPOLATION_EXPRESSION", Precedence: NO_PRECEDENCE, Kind: STRING_INTERPOLATION_TOKEN}
var TokenTypeStringInterpolationIdentifier = &TokenType{Index: 71, Lexeme: "$", Name: "STRING_INTERPOLATION_IDENTIFIER", Precedence: NO_PRECEDENCE, Kind: STRING_INTERPOLATION_IDENTIFIER_TOKEN}
var TokenTypeTilde = &TokenType{Index: 72, Lexeme: "~", Name: "TILDE", Precedence: PREFIX_PRECEDENCE, Kind: TILDE_TOKEN, IsOperator: true, IsUserDefinableOperator: true}
var TokenTypeTildeSlash = &TokenType{Index: 73, Lexeme: "~/", Name: "TILDE_SLASH", Precedence: MULTIPLICATIVE_PRECEDENCE, Kind: TILDE_SLASH_TOKEN, IsBinaryOperator: true, IsOperator: true, IsUserDefinableOperator: true}
var TokenTypeTildeSlashEq = &TokenType{Index: 74, Lexeme: "~/=", Name: "TILDE_SLASH_EQ", Precedence: ASSIGNMENT_PRECEDENCE, Kind: TILDE_SLASH_EQ_TOKEN, IsOperator: true, BinaryOperatorOfCompoundAssignment: TokenTypeTildeSlash}
var TokenTypeBackping = &TokenType{Index: 75, Lexeme: "`", Name: "BACKPING", Precedence: NO_PRECEDENCE, Kind: BACKPING_TOKEN}
var TokenTypeBackslash = &TokenType{Index: 76, Lexeme: "\\", Name: "BACKSLASH", Precedence: NO_PRECEDENCE, Kind: BACKSLASH_TOKEN}
var TokenTypePeriodPeriodPeriod = &TokenType{Index: 77, Lexeme: "...", Name: "PERIOD_PERIOD_PERIOD", Precedence: NO_PRECEDENCE, Kind: PERIOD_PERIOD_PERIOD_TOKEN}
var TokenTypePeriodPeriodPeriodQuestion = &TokenType{Index: 78, Lexeme: "...?", Name: "PERIOD_PERIOD_PERIOD_QUESTION", Precedence: NO_PRECEDENCE, Kind: PERIOD_PERIOD_PERIOD_QUESTION_TOKEN}
var TokenTypeQuestionPeriodPeriod = &TokenType{Index: 79, Lexeme: "?..", Name: "QUESTION_PERIOD_PERIOD", Precedence: CASCADE_PRECEDENCE, Kind: QUESTION_PERIOD_PERIOD_TOKEN}
var TokenTypeBadInput = &TokenType{Index: 80, Lexeme: "malformed input", Name: "BAD_INPUT", Precedence: NO_PRECEDENCE, Kind: BAD_INPUT_TOKEN, StringValueShouldBeNull: true}
var TokenTypeRecovery = &TokenType{Index: 81, Lexeme: "recovery", Name: "RECOVERY", Precedence: NO_PRECEDENCE, Kind: RECOVERY_TOKEN, StringValueShouldBeNull: true}

var KeywordAbstract = &Keyword{Index: 82, Lexeme: "abstract", Name: "ABSTRACT", Precedence: NO_PRECEDENCE, Kind: KEYWORD_TOKEN, KeywordStyle: KeywordStyleBuiltIn, IsModifier: true}
var KeywordAs = &Keyword{Index: 83, Lexeme: "as", Name: "AS", Precedence: RELATIONAL_PRECEDENCE, Kind: KEYWORD_TOKEN, KeywordStyle: KeywordStyleBuiltIn}
var KeywordAssert = &Keyword{Index: 84, Lexeme: "assert", Name: "ASSERT", Precedence: NO_PRECEDENCE, Kind: KEYWORD_TOKEN, KeywordStyle: KeywordStyleReserved}
var KeywordAsync = &Keyword{Index: 85, Lexeme: "async", Name: "ASYNC", Precedence: NO_PRECEDENCE, Kind: KEYWORD_TOKEN, KeywordStyle: KeywordStylePseudo}
var KeywordAugment = &Keyword{Index: 86, Lexeme: "augment", Name: "AUGMENT", Precedence: NO_PRECEDENCE, Kind: KEYWORD_TOKEN, KeywordStyle: KeywordStyleBuiltIn, IsModifier: true}
var KeywordAwait = &Keyword{Index: 87, Lexeme: "await", Name: "AWAIT", Precedence: NO_PRECEDENCE, Kind: KEYWORD_TOKEN, KeywordStyle: KeywordStylePseudo}
var KeywordBase = &Keyword{Index: 88, Lexeme: "base", Name: "BASE", Precedence: NO_PRECEDENCE, Kind: KEYWORD_TOKEN, KeywordStyle: KeywordStylePseudo}
var KeywordBreak = &Keyword{Index: 89, Lexeme: "break", Name: "BREAK", Precedence: NO_PRECEDENCE, Kind: KEYWORD_TOKEN, KeywordStyle: KeywordStyleReserved}
var KeywordCase = &Keyword{Index: 90, Lexeme: "case", Name: "CASE", Precedence: NO_PRECEDENCE, Kind: KEYWORD_TOKEN, KeywordStyle: KeywordStyleReserved}
var KeywordCatch = &Keyword{Index: 91, Lexeme: "catch", Name: "CATCH", Precedence: NO_PRECEDENCE, Kind: KEYWORD_TOKEN, KeywordStyle: KeywordStyleReserved}
var KeywordClass = &Keyword{Index: 92, Lexeme: "class", Name: "CLASS", Precedence: NO_PRECEDENCE, Kind: KEYWORD_TOKEN, KeywordStyle: KeywordStyleReserved, IsTopLevelKeyword: true}
var KeywordConst = &Keyword{Index: 93, Lexeme: "const", Name: "CONST", Precedence: NO_PRECEDENCE, Kind: KEYWORD_TOKEN, KeywordStyle: KeywordStyleReserved, IsModifier: true}
var KeywordContinue = &Keyword{Index: 94, Lexeme: "continue", Name: "CONTINUE", Precedence: NO_PRECEDENCE, Kind: KEYWORD_TOKEN, KeywordStyle: KeywordStyleReserved}
var KeywordCovariant = &Keyword{Index: 95, Lexeme: "covariant", Name: "COVARIANT", Precedence: NO_PRECEDENCE, Kind: KEYWORD_TOKEN, KeywordStyle: KeywordStyleBuiltIn, IsModifier: true}
var KeywordDefault = &Keyword{Index: 96, Lexeme: "default", Name: "DEFAULT", Precedence: NO_PRECEDENCE, Kind: KEYWORD_TOKEN, KeywordStyle: KeywordStyleReserved}
var KeywordDeferred = &Keyword{Index: 97, Lexeme: "deferred", Name: "DEFERRED", Precedence: NO_PRECEDENCE, Kind: KEYWORD_TOKEN, KeywordStyle: KeywordStyleBuiltIn}
var KeywordDo = &Keyword{Index: 98, Lexeme: "do", Name: "DO", Precedence: NO_PRECEDENCE, Kind: KEYWORD_TOKEN, KeywordStyle: KeywordStyleReserved}
var KeywordDynamic = &Keyword{Index: 99, Lexeme: "dynamic", Name: "DYNAMIC", Precedence: NO_PRECEDENCE, Kind: KEYWORD_TOKEN, KeywordStyle: KeywordStyleBuiltIn}
var KeywordElse = &Keyword{Index: 100, Lexeme: "else", Name: "ELSE", Precedence: NO_PRECEDENCE, Kind: KEYWORD_TOKEN, KeywordStyle: KeywordStyleReserved}
var KeywordEnum = &Keyword{Index: 101, Lexeme: "enum", Name: "ENUM", Precedence: NO_PRECEDENCE, Kind: KEYWORD_TOKEN, KeywordStyle: KeywordStyleReserved, IsTopLevelKeyword: true}
var KeywordExport = &Keyword{Index: 102, Lexeme: "export", Name: "EXPORT", Precedence: NO_PRECEDENCE, Kind: KEYWORD_TOKEN, KeywordStyle: KeywordStyleBuiltIn, IsTopLevelKeyword: true}
var KeywordExtends = &Keyword{Index: 103, Lexeme: "extends", Name: "EXTENDS", Precedence: NO_PRECEDENCE, Kind: KEYWORD_TOKEN, KeywordStyle: KeywordStyleReserved}
var KeywordExtension = &Keyword{Index: 104, Lexeme: "extension", Name: "EXTENSION", Precedence: NO_PRECEDENCE, Kind: KEYWORD_TOKEN, KeywordStyle: KeywordStyleBuiltIn, IsTopLevelKeyword: true}
var KeywordExternal = &Keyword{Index: 105, Lexeme: "external", Name: "EXTERNAL", Precedence: NO_PRECEDENCE, Kind: KEYWORD_TOKEN, KeywordStyle: KeywordStyleBuiltIn, IsModifier: true}
var KeywordFactory = &Keyword{Index: 106, Lexeme: "factory", Name: "FACTORY", Precedence: NO_PRECEDENCE, Kind: KEYWORD_TOKEN, KeywordStyle: KeywordStyleBuiltIn}
var KeywordFalse = &Keyword{Index: 107, Lexeme: "false", Name: "FALSE", Precedence: NO_PRECEDENCE, Kind: KEYWORD_TOKEN, KeywordStyle: KeywordStyleReserved}
var KeywordFinal = &Keyword{Index: 108, Lexeme: "final", Name: "FINAL", Precedence: NO_PRECEDENCE, Kind: KEYWORD_TOKEN, KeywordStyle: KeywordStyleReserved, IsModifier: true}
var KeywordFinally = &Keyword{Index: 109, Lexeme: "finally", Name: "FINALLY", Precedence: NO_PRECEDENCE, Kind: KEYWORD_TOKEN, KeywordStyle: KeywordStyleReserved}
var KeywordFor = &Keyword{Index: 110, Lexeme: "for", Name: "FOR", Precedence: NO_PRECEDENCE, Kind: KEYWORD_TOKEN, KeywordStyle: KeywordStyleReserved}
var KeywordFunction = &Keyword{Index: 111, Lexeme: "Function", Name: "FUNCTION", Precedence: NO_PRECEDENCE, Kind: KEYWORD_TOKEN, KeywordStyle: KeywordStyleBuiltIn}
var KeywordGet = &Keyword{Index: 112, Lexeme: "get", Name: "GET", Precedence: NO_PRECEDENCE, Kind: KEYWORD_TOKEN, KeywordStyle: KeywordStyleBuiltIn}
var KeywordHide = &Keyword{Index: 113, Lexeme: "hide", Name: "HIDE", Precedence: NO_PRECEDENCE, Kind: KEYWORD_TOKEN, KeywordStyle: KeywordStylePseudo}
var KeywordIf = &Keyword{Index: 114, Lexeme: "if", Name: "IF", Precedence: NO_PRECEDENCE, Kind: KEYWORD_TOKEN, KeywordStyle: KeywordStyleReserved}
var KeywordImplements = &Keyword{Index: 115, Lexeme: "implements", Name: "IMPLEMENTS", Precedence: NO_PRECEDENCE, Kind: KEYWORD_TOKEN, KeywordStyle: KeywordStyleBuiltIn}
var KeywordImport = &Keyword{Index: 116, Lexeme: "import", Name: "IMPORT", Precedence: NO_PRECEDENCE, Kind: KEYWORD_TOKEN, KeywordStyle: KeywordStyleBuiltIn, IsTopLevelKeyword: true}
var KeywordIn = &Keyword{Index: 117, Lexeme: "in", Name: "IN", Precedence: NO_PRECEDENCE, Kind: KEYWORD_TOKEN, KeywordStyle: KeywordStyleReserved}
var KeywordInout = &Keyword{Index: 118, Lexeme: "inout", Name: "INOUT", Precedence: NO_PRECEDENCE, Kind: KEYWORD_TOKEN, KeywordStyle: KeywordStylePseudo}
var KeywordInterface = &Keyword{Index: 119, Lexeme: "interface", Name: "INTERFACE", Precedence: NO_PRECEDENCE, Kind: KEYWORD_TOKEN, KeywordStyle: KeywordStyleBuiltIn}
var KeywordIs = &Keyword{Index: 120, Lexeme: "is", Name: "IS", Precedence: RELATIONAL_PRECEDENCE, Kind: KEYWORD_TOKEN, KeywordStyle: KeywordStyleReserved}
var KeywordLate = &Keyword{Index: 121, Lexeme: "late", Name: "LATE", Precedence: NO_PRECEDENCE, Kind: KEYWORD_TOKEN, KeywordStyle: KeywordStyleBuiltIn, IsModifier: true}
var KeywordLibrary = &Keyword{Index: 122, Lexeme: "library", Name: "LIBRARY", Precedence: NO_PRECEDENCE, Kind: KEYWORD_TOKEN, KeywordStyle: KeywordStyleBuiltIn, IsTopLevelKeyword: true}
var KeywordMixin = &Keyword{Index: 123, Lexeme: "mixin", Name: "MIXIN", Precedence: NO_PRECEDENCE, Kind: KEYWORD_TOKEN, KeywordStyle: KeywordStyleBuiltIn, IsTopLevelKeyword: true}
var KeywordNative = &Keyword{Index: 124, Lexeme: "native", Name: "NATIVE", Precedence: NO_PRECEDENCE, Kind: KEYWORD_TOKEN, KeywordStyle: KeywordStylePseudo}
var KeywordNew = &Keyword{Index: 125, Lexeme: "new", Name: "NEW", Precedence: NO_PRECEDENCE, Kind: KEYWORD_TOKEN, KeywordStyle: KeywordStyleReserved}
var KeywordNull = &Keyword{Index: 126, Lexeme: "null", Name: "NULL", Precedence: NO_PRECEDENCE, Kind: KEYWORD_TOKEN, KeywordStyle: KeywordStyleReserved}
var KeywordOf = &Keyword{Index: 127, Lexeme: "of", Name: "OF", Precedence: NO_PRECEDENCE, Kind: KEYWORD_TOKEN, KeywordStyle: KeywordStylePseudo}
var KeywordOn = &Keyword{Index: 128, Lexeme: "on", Name: "ON", Precedence: NO_PRECEDENCE, Kind: KEYWORD_TOKEN, KeywordStyle: KeywordStylePseudo}
var KeywordOperator = &Keyword{Index: 129, Lexeme: "operator", Name: "OPERATOR", Precedence: NO_PRECEDENCE, Kind: KEYWORD_TOKEN, KeywordStyle: KeywordStyleBuiltIn}
var KeywordOut = &Keyword{Index: 130, Lexeme: "out", Name: "OUT", Precedence: NO_PRECEDENCE, Kind: KEYWORD_TOKEN, KeywordStyle: KeywordStylePseudo}
var KeywordPart = &Keyword{Index: 131, Lexeme: "part", Name: "PART", Precedence: NO_PRECEDENCE, Kind: KEYWORD_TOKEN, KeywordStyle: KeywordStyleBuiltIn, IsTopLevelKeyword: true}
var KeywordPatch = &Keyword{Index: 132, Lexeme: "patch", Name: "PATCH", Precedence: NO_PRECEDENCE, Kind: KEYWORD_TOKEN, KeywordStyle: KeywordStylePseudo}
var KeywordRequired = &Keyword{Index: 133, Lexeme: "required", Name: "REQUIRED", Precedence: NO_PRECEDENCE, Kind: KEYWORD_TOKEN, KeywordStyle: KeywordStyleBuiltIn, IsModifier: true}
var KeywordRethrow = &Keyword{Index: 134, Lexeme: "rethrow", Name: "RETHROW", Precedence: NO_PRECEDENCE, Kind: KEYWORD_TOKEN, KeywordStyle: KeywordStyleReserved}
var KeywordReturn = &Keyword{Index: 135, Lexeme: "return", Name: "RETURN", Precedence: NO_PRECEDENCE, Kind: KEYWORD_TOKEN, KeywordStyle: KeywordStyleReserved}
var KeywordSealed = &Keyword{Index: 136, Lexeme: "sealed", Name: "SEALED", Precedence: NO_PRECEDENCE, Kind: KEYWORD_TOKEN, KeywordStyle: KeywordStylePseudo}
var KeywordSet = &Keyword{Index: 137, Lexeme: "set", Name: "SET", Precedence: NO_PRECEDENCE, Kind: KEYWORD_TOKEN, KeywordStyle: KeywordStyleBuiltIn}
var KeywordShow = &Keyword{Index: 138, Lexeme: "show", Name: "SHOW", Precedence: NO_PRECEDENCE, Kind: KEYWORD_TOKEN, KeywordStyle: KeywordStylePseudo}
var KeywordSource = &Keyword{Index: 139, Lexeme: "source", Name: "SOURCE", Precedence: NO_PRECEDENCE, Kind: KEYWORD_TOKEN, KeywordStyle: KeywordStylePseudo}
var KeywordStatic = &Keyword{Index: 140, Lexeme: "static", Name: "STATIC", Precedence: NO_PRECEDENCE, Kind: KEYWORD_TOKEN, KeywordStyle: KeywordStyleBuiltIn, IsModifier: true}
var KeywordSuper = &Keyword{Index: 141, Lexeme: "super", Name: "SUPER", Precedence: NO_PRECEDENCE, Kind: KEYWORD_TOKEN, KeywordStyle: KeywordStyleReserved}
var KeywordSwitch = &Keyword{Index: 142, Lexeme: "switch", Name: "SWITCH", Precedence: NO_PRECEDENCE, Kind: KEYWORD_TOKEN, KeywordStyle: KeywordStyleReserved}
var KeywordSync = &Keyword{Index: 143, Lexeme: "sync", Name: "SYNC", Precedence: NO_PRECEDENCE, Kind: KEYWORD_TOKEN, KeywordStyle: KeywordStylePseudo}
var KeywordThis = &Keyword{Index: 144, Lexeme: "this", Name: "THIS", Precedence: NO_PRECEDENCE, Kind: KEYWORD_TOKEN, KeywordStyle: KeywordStyleReserved}
var KeywordThrow = &Keyword{Index: 145, Lexeme: "throw", Name: "THROW", Precedence: NO_PRECEDENCE, Kind: KEYWORD_TOKEN, KeywordStyle: KeywordStyleReserved}
var KeywordTrue = &Keyword{Index: 146, Lexeme: "true", Name: "TRUE", Precedence: NO_PRECEDENCE, Kind: KEYWORD_TOKEN, KeywordStyle: KeywordStyleReserved}
var KeywordTry = &Keyword{Index: 147, Lexeme: "try", Name: "TRY", Precedence: NO_PRECEDENCE, Kind: KEYWORD_TOKEN, KeywordStyle: KeywordStyleReserved}
var KeywordTypedef = &Keyword{Index: 148, Lexeme: "typedef", Name: "TYPEDEF", Precedence: NO_PRECEDENCE, Kind: KEYWORD_TOKEN, KeywordStyle: KeywordStyleBuiltIn, IsTopLevelKeyword: true}
var KeywordVar = &Keyword{Index: 149, Lexeme: "var", Name: "VAR", Precedence: NO_PRECEDENCE, Kind: KEYWORD_TOKEN, KeywordStyle: KeywordStyleReserved, IsModifier: true}
var KeywordVoid = &Keyword{Index: 150, Lexeme: "void", Name: "VOID", Precedence: NO_PRECEDENCE, Kind: KEYWORD_TOKEN, KeywordStyle: KeywordStyleReserved}
var KeywordWhen = &Keyword{Index: 151, Lexeme: "when", Name: "WHEN", Precedence: NO_PRECEDENCE, Kind: KEYWORD_TOKEN, KeywordStyle: KeywordStylePseudo}
var KeywordWhile = &Keyword{Index: 152, Lexeme: "while", Name: "WHILE", Precedence: NO_PRECEDENCE, Kind: KEYWORD_TOKEN, KeywordStyle: KeywordStyleReserved}
var KeywordWith = &Keyword{Index: 153, Lexeme: "with", Name: "WITH", Precedence: NO_PRECEDENCE, Kind: KEYWORD_TOKEN, KeywordStyle: KeywordStyleReserved}
var KeywordYield = &Keyword{Index: 154, Lexeme: "yield", Name: "YIELD", Precedence: NO_PRECEDENCE, Kind: KEYWORD_TOKEN, KeywordStyle: KeywordStylePseudo}

var TokenTypeAs = KeywordAs
var TokenTypeIs = KeywordIs

var allTokenTypes = []*TokenType{
	TokenTypeEof,
	TokenTypeDouble,
	TokenTypeDoubleWithSeparators,
	TokenTypeHexadecimal,
	TokenTypeHexadecimalWithSeparators,
	TokenTypeIdentifier,
	TokenTypeInt,
	TokenTypeIntWithSeparators,
	TokenTypeMultiLineComment,
	TokenTypeScriptTag,
	TokenTypeSingleLineComment,
	TokenTypeString,
	TokenTypeAmpersand,
	TokenTypeAmpersandAmpersand,
	TokenTypeAmpersandAmpersandEq,
	TokenTypeAmpersandEq,
	TokenTypeAt,
	TokenTypeBang,
	TokenTypeBangEq,
	TokenTypeBangEqEq,
	TokenTypeBar,
	TokenTypeBarBar,
	TokenTypeBarBarEq,
	TokenTypeBarEq,
	TokenTypeColon,
	TokenTypeComma,
	TokenTypeCaret,
	TokenTypeCaretEq,
	TokenTypeCloseCurlyBracket,
	TokenTypeCloseParen,
	TokenTypeCloseSquareBracket,
	TokenTypeEq,
	TokenTypeEqEq,
	TokenTypeEqEqEq,
	TokenTypeFunction,
	TokenTypeGt,
	TokenTypeGtEq,
	TokenTypeGtGt,
	TokenTypeGtGtEq,
	TokenTypeGtGtGt,
	TokenTypeGtGtGtEq,
	TokenTypeHash,
	TokenTypeIndex,
	TokenTypeIndexEq,
	TokenTypeLt,
	TokenTypeLtEq,
	TokenTypeLtLt,
	TokenTypeLtLtEq,
	TokenTypeMinus,
	TokenTypeMinusEq,
	TokenTypeMinusMinus,
	TokenTypeOpenCurlyBracket,
	TokenTypeOpenParen,
	TokenTypeOpenSquareBracket,
	TokenTypePercent,
	TokenTypePercentEq,
	TokenTypePeriod,
	TokenTypePeriodPeriod,
	TokenTypePlus,
	TokenTypePlusEq,
	TokenTypePlusPlus,
	TokenTypeQuestion,
	TokenTypeQuestionPeriod,
	TokenTypeQuestionQuestion,
	TokenTypeQuestionQuestionEq,
	TokenTypeSemicolon,
	TokenTypeSlash,
	TokenTypeSlashEq,
	TokenTypeStar,
	TokenTypeStarEq,
	TokenTypeStringInterpolationExpression,
	TokenTypeStringInterpolationIdentifier,
	TokenTypeTilde,
	TokenTypeTildeSlash,
	TokenTypeTildeSlashEq,
	TokenTypeBackping,
	TokenTypeBackslash,
	TokenTypePeriodPeriodPeriod,
	TokenTypePeriodPeriodPeriodQuestion,
	TokenTypeQuestionPeriodPeriod,
	TokenTypeBadInput,
	TokenTypeRecovery,
}

var KeywordValues = []*Keyword{
	KeywordAbstract,
	KeywordAs,
	KeywordAssert,
	KeywordAsync,
	KeywordAugment,
	KeywordAwait,
	KeywordBase,
	KeywordBreak,
	KeywordCase,
	KeywordCatch,
	KeywordClass,
	KeywordConst,
	KeywordContinue,
	KeywordCovariant,
	KeywordDefault,
	KeywordDeferred,
	KeywordDo,
	KeywordDynamic,
	KeywordElse,
	KeywordEnum,
	KeywordExport,
	KeywordExtends,
	KeywordExtension,
	KeywordExternal,
	KeywordFactory,
	KeywordFalse,
	KeywordFinal,
	KeywordFinally,
	KeywordFor,
	KeywordFunction,
	KeywordGet,
	KeywordHide,
	KeywordIf,
	KeywordImplements,
	KeywordImport,
	KeywordIn,
	KeywordInout,
	KeywordInterface,
	KeywordIs,
	KeywordLate,
	KeywordLibrary,
	KeywordMixin,
	KeywordNative,
	KeywordNew,
	KeywordNull,
	KeywordOf,
	KeywordOn,
	KeywordOperator,
	KeywordOut,
	KeywordPart,
	KeywordPatch,
	KeywordRequired,
	KeywordRethrow,
	KeywordReturn,
	KeywordSealed,
	KeywordSet,
	KeywordShow,
	KeywordSource,
	KeywordStatic,
	KeywordSuper,
	KeywordSwitch,
	KeywordSync,
	KeywordThis,
	KeywordThrow,
	KeywordTrue,
	KeywordTry,
	KeywordTypedef,
	KeywordVar,
	KeywordVoid,
	KeywordWhen,
	KeywordWhile,
	KeywordWith,
	KeywordYield,
}

var tokenTypesByIndex [256]*TokenType

// Keywords maps keyword lexemes to keywords.
var Keywords = map[string]*Keyword{}

func init() {
	for i := range tokenTypesByIndex {
		tokenTypesByIndex[i] = TokenTypeUnused
	}
	for _, t := range allTokenTypes {
		tokenTypesByIndex[t.Index] = t
	}
	for _, k := range KeywordValues {
		tokenTypesByIndex[k.Index] = k
		Keywords[k.Lexeme] = k
	}
}

type tokenClass uint8

const (
	classSimple tokenClass = iota
	classBegin
	classKeyword
	classString
	classComment
	classDartDoc
	classLanguageVersion
	classSyntheticBegin
	classSyntheticKeyword
	classSyntheticString
	classSynthetic
	classReplacement
	classError
)

type languageVersion struct {
	major, minor int
}

// Token is a link in the doubly linked token list. Offsets and lengths count
// UTF-16 code units, like the Dart scanner.
type Token struct {
	Type             *TokenType
	Previous         *Token
	Next             *Token
	EndToken         *Token // BeginToken EndGroup, or CommentToken Parent
	precedingComment *Token
	rare             *tokenRare
	value            string
	Offset           int
	length           int32
	class            tokenClass
}

// tokenRare holds the fields few tokens use, which keeps Token at 96 bytes.
type tokenRare struct {
	beforeSynthetic *Token           // synthetic tokens
	replacedToken   *Token           // replacement tokens
	err             *errorData       // error tokens
	version         *languageVersion // language version comments
}

func NewToken(typ *TokenType, offset int, precedingComment *Token) *Token {
	t := &Token{Type: typ, Offset: offset, class: classSimple}
	t.SetPrecedingComments(precedingComment)
	return t
}

func NewEOFToken(offset int, precedingComments *Token) *Token {
	eof := NewToken(TokenTypeEof, offset, precedingComments)
	eof.Previous = eof
	eof.Next = eof
	return eof
}

func NewBeginToken(typ *TokenType, offset int, precedingComment *Token) *Token {
	t := &Token{Type: typ, Offset: offset, class: classBegin}
	t.SetPrecedingComments(precedingComment)
	return t
}

func NewKeywordToken(keyword *Keyword, offset int, precedingComment *Token) *Token {
	t := &Token{Type: keyword, Offset: offset, class: classKeyword}
	t.SetPrecedingComments(precedingComment)
	return t
}

func NewSyntheticBeginToken(typ *TokenType, offset int, precedingComment *Token) *Token {
	t := &Token{Type: typ, Offset: offset, class: classSyntheticBegin}
	t.SetPrecedingComments(precedingComment)
	return t
}

func NewSyntheticKeywordToken(keyword *Keyword, offset int) *Token {
	return &Token{Type: keyword, Offset: offset, class: classSyntheticKeyword}
}

// NewSyntheticStringToken takes length < 0 for Dart's null length.
func NewSyntheticStringToken(typ *TokenType, value string, offset int, length int) *Token {
	if length < 0 {
		length = utf16Length(value)
	}
	return &Token{Type: typ, Offset: offset, class: classSyntheticString, value: value, length: int32(length)}
}

func NewSyntheticToken(typ *TokenType, offset int) *Token {
	return &Token{Type: typ, Offset: offset, class: classSynthetic}
}

func NewReplacementToken(typ *TokenType, replacedToken *Token) *Token {
	t := &Token{Type: typ, Offset: replacedToken.Offset, class: classReplacement, rare: &tokenRare{replacedToken: replacedToken}}
	t.SetPrecedingComments(replacedToken.PrecedingComments())
	return t
}

func (t *Token) ReplacedToken() *Token {
	if t.rare == nil {
		return nil
	}
	return t.rare.replacedToken
}

// The Is...Token tests are false for nil, like Dart's `is` on null.
func (t *Token) IsBeginToken() bool {
	return t != nil && (t.class == classBegin || t.class == classSyntheticBegin)
}

func (t *Token) IsKeywordToken() bool {
	return t != nil && (t.class == classKeyword || t.class == classSyntheticKeyword)
}

func (t *Token) IsStringToken() bool {
	if t == nil {
		return false
	}
	switch t.class {
	case classString, classComment, classDartDoc, classLanguageVersion, classSyntheticString:
		return true
	}
	return false
}

func (t *Token) IsCommentToken() bool {
	return t != nil && (t.class == classComment || t.class == classDartDoc || t.class == classLanguageVersion)
}

func (t *Token) IsDocumentationCommentToken() bool { return t.class == classDartDoc }

func (t *Token) IsLanguageVersionToken() bool { return t.class == classLanguageVersion }

func (t *Token) IsErrorToken() bool { return t != nil && t.class == classError }

func (t *Token) IsSyntheticToken() bool {
	switch t.class {
	case classSyntheticBegin, classSyntheticKeyword, classSyntheticString, classSynthetic, classReplacement:
		return true
	}
	return false
}

func (t *Token) Major() int { return t.rare.version.major }
func (t *Token) Minor() int { return t.rare.version.minor }

func (t *Token) TypeIndex() int { return t.Type.Index }

func (t *Token) CharCount() int {
	if t.class == classError && (t.rare.err.kind == errUnterminatedString || t.rare.err.kind == errUnterminatedToken) {
		return t.rare.err.endOffset - t.Offset
	}
	return t.Length()
}

func (t *Token) CharOffset() int { return t.Offset }

func (t *Token) CharEnd() int { return t.End() }

// BeforeSynthetic is nil unless the token is a synthetic one.
func (t *Token) BeforeSynthetic() *Token {
	if t.IsSyntheticToken() && t.rare != nil {
		return t.rare.beforeSynthetic
	}
	return nil
}

func (t *Token) SetBeforeSynthetic(previous *Token) {
	if t.IsSyntheticToken() {
		if t.rare == nil {
			t.rare = &tokenRare{}
		}
		t.rare.beforeSynthetic = previous
	}
}

func (t *Token) End() int { return t.Offset + t.Length() }

func (t *Token) EndGroup() *Token {
	if t.IsBeginToken() {
		return t.EndToken
	}
	return nil
}

func (t *Token) SetEndGroup(token *Token) { t.EndToken = token }

func (t *Token) IsEOF() bool { return t.Type == TokenTypeEof }

func (t *Token) IsIdentifier() bool {
	switch t.class {
	case classString, classComment, classDartDoc, classLanguageVersion, classSyntheticString:
		return t.Type.Kind == IDENTIFIER_TOKEN
	case classKeyword, classSyntheticKeyword:
		return t.Type.IsPseudo() || t.Type.IsBuiltIn()
	}
	return false
}

func (t *Token) IsKeyword() bool { return t.IsKeywordToken() }

func (t *Token) IsKeywordOrIdentifier() bool {
	return t.IsKeywordToken() || t.IsIdentifier()
}

func (t *Token) IsModifier() bool { return t.Type.IsModifier }

func (t *Token) IsOperator() bool { return t.Type.IsOperator }

func (t *Token) IsSynthetic() bool {
	switch t.class {
	case classSyntheticBegin, classSyntheticString, classSynthetic, classReplacement:
		return true
	}
	return t.Length() == 0
}

func (t *Token) IsTopLevelKeyword() bool { return t.Type.IsTopLevelKeyword }

func (t *Token) IsUserDefinableOperator() bool { return t.Type.IsUserDefinableOperator }

func (t *Token) Keyword() *Keyword {
	if t.IsKeywordToken() {
		return t.Type
	}
	return nil
}

func (t *Token) Kind() int { return t.Type.Kind }

// Length is in UTF-16 code units.
func (t *Token) Length() int {
	switch t.class {
	case classString, classComment, classDartDoc, classLanguageVersion, classSyntheticString:
		return int(t.length)
	case classSyntheticBegin, classSyntheticKeyword, classSynthetic, classReplacement:
		return 0
	case classError:
		return t.rare.err.length(t)
	}
	return len(t.Type.Lexeme)
}

// Lexeme panics for error tokens, like the Dart getter throws.
func (t *Token) Lexeme() string {
	switch t.class {
	case classString, classComment, classDartDoc, classLanguageVersion, classSyntheticString:
		return t.value
	case classError:
		panic("lexeme of an ErrorToken")
	}
	return t.Type.Lexeme
}

func (t *Token) PrecedingComments() *Token { return t.precedingComment }

func (t *Token) SetPrecedingComments(comment *Token) {
	t.precedingComment = comment
	t.setCommentParent(comment)
}

func (t *Token) StringValue() *string { return t.Type.StringValue() }

func (t *Token) MatchesAny(types []*TokenType) bool {
	for _, tt := range types {
		if t.Type == tt {
			return true
		}
	}
	return false
}

func (t *Token) SetNext(token *Token) *Token {
	t.Next = token
	token.Previous = t
	token.SetBeforeSynthetic(t)
	return token
}

func (t *Token) SetNextWithoutSettingPrevious(token *Token) *Token {
	t.Next = token
	return token
}

// IsA reports whether the token has type value.
func (t *Token) IsA(value *TokenType) bool { return value.Index == t.Type.Index }

// CommentParent returns the non-comment token this comment precedes.
func (t *Token) CommentParent() *Token {
	if t.IsCommentToken() {
		return t.EndToken
	}
	return nil
}

func (t *Token) setCommentParent(comment *Token) {
	for comment != nil {
		comment.EndToken = t
		comment = comment.Next
	}
}

func LexicallyFirst(tokens ...*Token) *Token {
	var result *Token
	for i, t := range tokens {
		if i == 0 || result == nil || t != nil && t.Offset < result.Offset {
			result = t
		}
	}
	return result
}

// String is Dart's Token.toString: the lexeme, except for error tokens, which
// describe themselves.
func (t *Token) String() string {
	if t.class == classError {
		switch t.rare.err.kind {
		case errEncoding:
			return "EncodingErrorToken()"
		case errNonAsciiIdentifier:
			return "NonAsciiIdentifierToken(" + strconv.Itoa(t.rare.err.character) + ")"
		case errNonAsciiWhitespace:
			return "NonAsciiWhitespaceToken(" + strconv.Itoa(t.rare.err.character) + ")"
		case errAsciiControlCharacter:
			return "AsciiControlCharacterToken(" + strconv.Itoa(t.rare.err.character) + ")"
		case errUnsupportedOperator:
			return "UnsupportedOperator(" + t.rare.err.token.Lexeme() + ")"
		case errUnterminatedString:
			return "UnterminatedString(" + t.rare.err.start + ")"
		case errUnterminatedToken:
			return "UnterminatedToken(" + t.rare.err.code.Name + ")"
		case errUnmatchedToken:
			return "UnmatchedToken(" + t.rare.err.begin.Lexeme() + ")"
		}
	}
	return t.Lexeme()
}

func (t *TokenType) IsA(value *TokenType) bool { return value.Index == t.Index }

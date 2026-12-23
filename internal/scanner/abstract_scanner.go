// Port of abstract_scanner.dart.
//
// Only Utf8BytesScanner is ported, so the methods of Dart's AbstractScanner are
// declared on *Utf8BytesScanner (they call its Advance, Peek, ... directly
// instead of through an interface, which keeps Advance inlinable). The state
// they share lives in AbstractScanner.

package scanner

import "strings"

type LanguageVersionChanged func(scanner *Utf8BytesScanner, languageVersion *Token)

const lazyAssignmentEnabled = false

type AbstractScanner struct {
	includeComments        bool
	languageVersionChanged LanguageVersionChanged
	splitSurrogates        bool

	enableTripleShift   bool
	enableAugmentations bool
	docCommentsOnly     bool
	tokenSlabSize       int
	tokenSlab           []Token

	// tokenStart is the string offset for the next token that will be created.
	tokenStart int

	// TokenStartShift is added to the start of every token, as DocImportStringScanner
	// maps the offsets of a doc import into the unit.
	TokenStartShift int

	tokens    *Token
	tail      *Token
	errorTail *Token

	hasErrors bool

	openBraceWithMissingEndForPossibleRecovery *Token

	// offsetForCurlyBracketRecoveryStart is -1 where Dart has null.
	offsetForCurlyBracketRecoveryStart int

	comments     *Token
	commentsTail *Token

	lineStarts *LineStarts

	groupingStack *Link

	inRecoveryOption bool
	recoveryCount    int
	allowLazyStrings bool
}

func newAbstractScanner(config *ScannerConfiguration, includeComments bool, languageVersionChanged LanguageVersionChanged, numberOfBytesHint int, allowLazyStrings bool) AbstractScanner {
	ensureKeywordStateTable()
	eof := NewEOFToken(-1, nil)
	s := AbstractScanner{
		includeComments:                    includeComments,
		languageVersionChanged:             languageVersionChanged,
		enableTripleShift:                  true,
		tokenStart:                         -1,
		tokens:                             eof,
		tail:                               eof,
		errorTail:                          eof,
		offsetForCurlyBracketRecoveryStart: -1,
		lineStarts:                         NewLineStarts(numberOfBytesHint),
		allowLazyStrings:                   allowLazyStrings,
	}
	s.SetConfiguration(config)
	return s
}

func newRecoveryOptionAbstractScanner(copyFrom *AbstractScanner) AbstractScanner {
	eof := NewEOFToken(-1, nil)
	return AbstractScanner{
		lineStarts:                         NewLineStarts(1000),
		includeComments:                    false,
		inRecoveryOption:                   true,
		allowLazyStrings:                   true,
		tokens:                             eof,
		tail:                               eof,
		errorTail:                          eof,
		offsetForCurlyBracketRecoveryStart: -1,
		enableTripleShift:                  copyFrom.enableTripleShift,
		tokenStart:                         copyFrom.tokenStart,
		groupingStack:                      copyFrom.groupingStack,
	}
}

func (s *AbstractScanner) SetConfiguration(config *ScannerConfiguration) {
	if config != nil {
		s.enableTripleShift = config.EnableTripleShift
		s.enableAugmentations = config.EnableAugmentations
		s.splitSurrogates = config.SplitSurrogates
		s.docCommentsOnly = config.DocCommentsOnly
		s.tokenSlabSize = config.TokenSlabSize
	}
}

func (s *AbstractScanner) allocToken() *Token {
	if s.tokenSlabSize <= 0 {
		return new(Token)
	}
	if len(s.tokenSlab) == 0 {
		s.tokenSlab = make([]Token, s.tokenSlabSize)
	}
	t := &s.tokenSlab[0]
	s.tokenSlab = s.tokenSlab[1:]
	return t
}

func (s *AbstractScanner) HasErrors() bool { return s.hasErrors }

func (s *AbstractScanner) LineStarts() *LineStarts { return s.lineStarts }

// FirstToken returns the first token scanned by this scanner.
func (s *AbstractScanner) FirstToken() *Token { return s.tokens.Next }

func (s *Utf8BytesScanner) BeginToken() {
	s.tokenStart = s.StringOffset() + s.TokenStartShift
}

func (s *Utf8BytesScanner) AppendSubstringToken(typ *TokenType, start int, asciiOnly bool, extraOffset int) {
	s.AppendToken(s.CreateSubstringToken(typ, start, asciiOnly, extraOffset, s.allowLazyStrings))
}

func (s *Utf8BytesScanner) AppendSyntheticSubstringToken(typ *TokenType, start int, asciiOnly bool, syntheticChars string) {
	s.AppendToken(s.CreateSyntheticSubstringToken(typ, start, asciiOnly, syntheticChars))
}

func (s *Utf8BytesScanner) AppendPrecedenceToken(typ *TokenType) {
	t := s.allocToken()
	t.Type = typ
	t.Offset = s.tokenStart
	t.class = classSimple
	t.SetPrecedingComments(s.comments)
	s.AppendToken(t)
}

func (s *Utf8BytesScanner) Select(choice int, yes, no *TokenType) int {
	next := s.Advance()
	if next == choice {
		s.AppendPrecedenceToken(yes)
		return s.Advance()
	}
	s.AppendPrecedenceToken(no)
	return next
}

func (s *Utf8BytesScanner) AppendKeywordToken(keyword *Keyword) {
	if keyword == KeywordThis {
		s.DiscardOpenLt()
	}
	t := s.allocToken()
	t.Type = keyword
	t.Offset = s.tokenStart
	t.class = classKeyword
	t.SetPrecedingComments(s.comments)
	s.AppendToken(t)
}

func (s *Utf8BytesScanner) getLineOf(token *Token) int {
	if s.lineStarts.IsEmpty() {
		return -1
	}
	offset := token.Offset
	low, high := 0, s.lineStarts.Length()-1
	for low < high {
		mid := high - ((high - low) >> 1)
		pivot := s.lineStarts.At(mid)
		if pivot <= offset {
			low = mid
		} else {
			high = mid - 1
		}
	}
	return low
}

// spacesAtStartOfLogicalLineOf finds the indentation of the logical line of
// token, e.g. the indentation of the `if` for the `{` of
//
//	if (a &&
//	    b) {
//	}
func (s *Utf8BytesScanner) spacesAtStartOfLogicalLineOf(token *Token) int {
	if s.lineStarts.IsEmpty() {
		return -1
	}

	if token.IsA(TokenTypeOpenCurlyBracket) {
		if token.Previous == nil {
			return -1
		}
		previous := token.Previous
		foundWanted := false
		if previous.IsA(TokenTypeCloseParen) {
			closeParen := token.Previous
			candidate := closeParen.Previous
			for candidate != nil {
				if candidate.EndGroup() == closeParen {
					break
				}
				if candidate.IsEOF() {
					break
				}
				if candidate.EndGroup() != nil {
					if candidate.EndGroup().Offset > closeParen.Offset {
						break
					}
				}
				candidate = candidate.Previous
			}
			if candidate != nil && candidate.EndGroup() == closeParen && candidate.Previous != nil {
				token = candidate.Previous
				if token.IsA(KeywordIf) ||
					token.IsA(KeywordFor) ||
					token.IsA(KeywordWhile) ||
					token.IsA(KeywordSwitch) ||
					token.IsA(KeywordCatch) {
					foundWanted = true
				}
			}
		} else if previous.IsA(KeywordElse) ||
			previous.IsA(KeywordTry) ||
			previous.IsA(KeywordFinally) {
			foundWanted = true
		} else if previous.IsA(TokenTypeEq) &&
			(previous.Previous != nil && previous.Previous.IsA(TokenTypeIdentifier)) {
			foundWanted = true
		} else if previous.IsA(KeywordConst) &&
			(previous.Previous != nil && previous.Previous.IsA(TokenTypeEq)) &&
			(previous.Previous.Previous != nil && previous.Previous.Previous.IsA(TokenTypeIdentifier)) {
			foundWanted = true
		}
		if !foundWanted {
			return -1
		}
	}

	lineIndex := s.getLineOf(token)
	if lineIndex == 0 {
		if s.tokens.Next != nil {
			return s.tokens.Next.CharOffset()
		}
		return -1
	}

	lineStartOfToken := s.lineStarts.At(lineIndex)
	candidate := token.Previous
	for candidate != nil && candidate.Offset >= lineStartOfToken {
		candidate = candidate.Previous
	}
	if candidate != nil {
		return candidate.Next.Offset - lineStartOfToken
	}

	return -1
}

// GetOffsetForCurlyBracketRecoveryStart returns -1 where Dart returns null.
//
// If there was a single missing `}` when tokenizing, it tries to find the
// actual `{` that is missing the `}`: the last `{` between the one currently
// missing a `}` and the end of the stream whose indentation differs from the
// indentation of the `}` it was matched with.
func (s *Utf8BytesScanner) GetOffsetForCurlyBracketRecoveryStart() int {
	if s.openBraceWithMissingEndForPossibleRecovery == nil {
		return -1
	}
	next := s.openBraceWithMissingEndForPossibleRecovery.Next
	var lastMismatch *Token
	for next != nil && !next.IsEOF() {
		if next.IsA(TokenTypeOpenCurlyBracket) ||
			next.IsA(TokenTypeStringInterpolationExpression) {
			if s.getLineOf(next) != s.getLineOf(next.EndGroup()) {
				indentOfNext := s.spacesAtStartOfLogicalLineOf(next)
				if indentOfNext >= 0 &&
					indentOfNext != s.spacesAtStartOfLogicalLineOf(next.EndGroup()) {
					lastMismatch = next
				}
			}
		}
		next = next.Next
	}
	if lastMismatch != nil {
		return lastMismatch.Offset
	}
	return -1
}

func (s *Utf8BytesScanner) AppendEofToken() {
	s.BeginToken()
	s.DiscardOpenLt()
	if !s.groupingStack.IsEmpty() &&
		s.groupingStack.Head.IsA(TokenTypeOpenCurlyBracket) &&
		s.groupingStack.Tail.IsEmpty() {
		s.openBraceWithMissingEndForPossibleRecovery = s.groupingStack.Head
	}
	for !s.groupingStack.IsEmpty() {
		s.UnmatchedBeginGroup(s.groupingStack.Head)
		s.groupingStack = s.groupingStack.Tail
	}
	s.AppendToken(NewEOFToken(s.tokenStart, s.comments))
}

// LineFeedInMultiline notifies on $LF characters in multi-line comments or
// strings.
func (s *Utf8BytesScanner) LineFeedInMultiline() {
	s.lineStarts.Add(s.StringOffset() + 1)
}

func (s *Utf8BytesScanner) AppendBeginGroup(typ *TokenType) {
	token := s.allocToken()
	token.Type = typ
	token.Offset = s.tokenStart
	token.class = classBegin
	token.SetPrecedingComments(s.comments)
	s.AppendToken(token)

	if typ.Kind != LT_TOKEN && typ.Kind != OPEN_PAREN_TOKEN {
		s.DiscardOpenLt()
	}
	s.groupingStack = s.groupingStack.Prepend(token)
}

func (s *Utf8BytesScanner) AppendEndGroup(typ *TokenType, openKind int) int {
	foundMatchingBrace := s.DiscardBeginGroupUntil(openKind)
	return s.AppendEndGroupInternal(foundMatchingBrace, typ, openKind)
}

// AppendEndGroupInternal appends the end group (parenthesis, bracket etc). If
// foundMatchingBrace is true the grouping stack is updated, otherwise it is left
// alone and this end token is basically ignored.
func (s *Utf8BytesScanner) AppendEndGroupInternal(foundMatchingBrace bool, typ *TokenType, openKind int) int {
	if !foundMatchingBrace {
		s.AppendPrecedenceToken(typ)
		return s.Advance()
	}
	s.AppendPrecedenceToken(typ)
	closeToken := s.tail
	begin := s.groupingStack.Head
	if begin.Kind() != openKind {
		begin.SetEndGroup(closeToken)
		s.groupingStack = s.groupingStack.Tail
		// "start-of-text" signals that we are back in string scanning mode.
		return C_STX
	}
	begin.SetEndGroup(closeToken)
	s.groupingStack = s.groupingStack.Tail
	return s.Advance()
}

func (s *Utf8BytesScanner) AppendGt(typ *TokenType) {
	s.AppendPrecedenceToken(typ)
	if s.groupingStack.IsEmpty() {
		return
	}
	if s.groupingStack.Head.Kind() == LT_TOKEN {
		s.groupingStack.Head.SetEndGroup(s.tail)
		s.groupingStack = s.groupingStack.Tail
	}
}

func (s *Utf8BytesScanner) AppendGtGt(typ *TokenType) {
	s.AppendPrecedenceToken(typ)
	if s.groupingStack.IsEmpty() {
		return
	}
	if s.groupingStack.Head.Kind() == LT_TOKEN {
		// Don't assign endGroup: in "T<U<V>>", the '>>' token closes the outer
		// '<', the inner '<' is left without endGroup.
		s.groupingStack = s.groupingStack.Tail
	}
	if s.groupingStack.IsEmpty() {
		return
	}
	if s.groupingStack.Head.Kind() == LT_TOKEN {
		s.groupingStack.Head.SetEndGroup(s.tail)
		s.groupingStack = s.groupingStack.Tail
	}
}

func (s *Utf8BytesScanner) AppendGtGtGt(typ *TokenType) {
	s.AppendPrecedenceToken(typ)
	if s.groupingStack.IsEmpty() {
		return
	}

	// Don't assign endGroup: in "T<U<V<X>>>", the '>>>' token closes the outer
	// '<', all the inner '<' are left without endGroups.
	if s.groupingStack.Head.Kind() == LT_TOKEN {
		s.groupingStack = s.groupingStack.Tail
	}
	if s.groupingStack.IsEmpty() {
		return
	}
	if s.groupingStack.Head.Kind() == LT_TOKEN {
		s.groupingStack = s.groupingStack.Tail
	}
	if s.groupingStack.IsEmpty() {
		return
	}
	if s.groupingStack.Head.Kind() == LT_TOKEN {
		s.groupingStack.Head.SetEndGroup(s.tail)
		s.groupingStack = s.groupingStack.Tail
	}
}

// PrependErrorToken prepends token to the token stream.
func (s *Utf8BytesScanner) PrependErrorToken(token *Token) {
	s.hasErrors = true
	if s.errorTail == s.tail {
		s.AppendToken(token)
		s.errorTail = s.tail
	} else {
		token.Next = s.errorTail.Next
		token.Next.Previous = token
		s.errorTail.Next = token
		token.Previous = s.errorTail
		s.errorTail = s.errorTail.Next
	}
}

// DiscardBeginGroupUntil discards begin group tokens up to one that matches
// openKind and returns true, or returns false if there is none. This recovers
// nicely from situations like "{[}" and "{foo());}", but not
// "foo(() {bar());});".
func (s *Utf8BytesScanner) DiscardBeginGroupUntil(openKind int) bool {
	originalStack := s.groupingStack

	first := true
	for {
		s.DiscardOpenLt()
		if s.groupingStack.IsEmpty() {
			break
		}
		begin := s.groupingStack.Head
		if openKind == begin.Kind() ||
			(openKind == OPEN_CURLY_BRACKET_TOKEN &&
				begin.Kind() == STRING_INTERPOLATION_TOKEN) {
			if first {
				return true
			}
			break
		}
		first = false
		s.groupingStack = s.groupingStack.Tail
		if s.groupingStack.IsEmpty() {
			break
		}
	}

	s.recoveryCount++

	if s.groupingStack.IsEmpty() {
		s.groupingStack = originalStack
		return false
	}

	// A matching group is somewhere in the stack: try both inserting synthetic
	// closers and ignoring this token, and keep the one that gives fewest
	// rewrites later. Not done nested, to avoid exponential runtime.
	if !s.inRecoveryOption {
		var typ *TokenType
		switch openKind {
		case OPEN_SQUARE_BRACKET_TOKEN:
			typ = TokenTypeCloseSquareBracket
		case OPEN_CURLY_BRACKET_TOKEN:
			typ = TokenTypeCloseCurlyBracket
		case OPEN_PAREN_TOKEN:
			typ = TokenTypeCloseParen
		default:
			panic("Unexpected openKind")
		}

		var option1Recoveries int
		{
			option1 := s.CreateRecoveryOptionScanner()
			option1.InsertSyntheticClosers(originalStack, s.groupingStack)
			option1Recoveries = option1.RecoveryOptionTokenizer(
				option1.AppendEndGroupInternal(true, typ, openKind))
			option1Recoveries += option1.groupingStack.SlowLength()
		}

		var option2Recoveries int
		{
			option2 := s.CreateRecoveryOptionScanner()
			option2.groupingStack = originalStack
			option2Recoveries = option2.RecoveryOptionTokenizer(
				option2.AppendEndGroupInternal(false, typ, openKind))
			// One more to make this option pay for ignoring this token.
			option2Recoveries += option2.groupingStack.SlowLength() + 1
		}

		// The option runs might have set invalid endGroup pointers.
		for link := originalStack; link.IsNotEmpty(); link = link.Tail {
			link.Head.EndToken = nil
		}

		if option2Recoveries < option1Recoveries {
			s.groupingStack = originalStack
			return false
		}
	}

	s.InsertSyntheticClosers(originalStack, s.groupingStack)
	return true
}

func (s *Utf8BytesScanner) InsertSyntheticClosers(originalStack, entryToUse *Link) {
	for originalStack != entryToUse {
		if entryToUse.Head.Kind() != LT_TOKEN {
			s.UnmatchedBeginGroup(originalStack.Head)
		}
		originalStack = originalStack.Tail
	}
}

// DiscardOpenLt discards '<' from the grouping stack. It is called when the
// scanner recognizes something that cannot be part of a type parameter or
// argument list.
func (s *Utf8BytesScanner) DiscardOpenLt() {
	for !s.groupingStack.IsEmpty() && s.groupingStack.Head.Kind() == LT_TOKEN {
		s.groupingStack = s.groupingStack.Tail
	}
}

// DiscardInterpolation discards '${' from the grouping stack, when the
// scanner finds an unterminated interpolation expression.
func (s *Utf8BytesScanner) DiscardInterpolation() {
	for !s.groupingStack.IsEmpty() {
		beginToken := s.groupingStack.Head
		s.UnmatchedBeginGroup(beginToken)
		s.groupingStack = s.groupingStack.Tail
		if beginToken.Kind() == STRING_INTERPOLATION_TOKEN {
			break
		}
	}
}

// UnmatchedBeginGroup reports begin as unmatched. A synthetic closer is
// inserted so that the diet parser, which assumes well-balanced groups and never
// looks at endGroup, can keep skipping from begin to endGroup:
//
//	[begin] --next--> [tail]
//	[begin] --endG--> [synthetic] --next--> [next] --next--> [tail]
func (s *Utf8BytesScanner) UnmatchedBeginGroup(begin *Token) {
	typ := closeBraceInfoFor(begin)
	synthetic := NewSyntheticToken(typ, s.tokenStart)
	synthetic.SetBeforeSynthetic(s.tail)
	s.AppendToken(synthetic)
	begin.SetEndGroup(s.tail)
	s.PrependErrorToken(NewUnmatchedToken(begin))
	s.recoveryCount++
}

func (s *Utf8BytesScanner) Tokenize() *Token {
	for !s.AtEndOfFile() {
		next := s.scanHeaderLookingForLanguageVersion(s.Advance())
		for next != C_EOF {
			next = s.BigSwitch(next)
		}
		s.AppendEofToken()
	}

	// Always pretend that there's a line at the end of the file.
	s.lineStarts.Add(s.StringOffset() + 1)

	return s.FirstToken()
}

func (s *Utf8BytesScanner) scanHeaderLookingForLanguageVersion(next int) int {
	if next != C_EOF {
		oldTail := s.tail
		next = s.BigHeaderSwitch(next)
		if next != C_EOF && s.tail.Kind() == SCRIPT_TOKEN {
			oldTail = s.tail
			next = s.BigHeaderSwitch(next)
		}
		for next != C_EOF && s.tail == oldTail {
			next = s.BigHeaderSwitch(next)
		}
	}
	return next
}

// TokenizeDirectives scans directives and as little as possible after them.
func (s *Utf8BytesScanner) TokenizeDirectives() *Token {
	next := s.scanHeaderLookingForLanguageVersion(s.Advance())

	theFirstToken := s.tokens.Next
	if theFirstToken != nil {
		if theFirstToken.Kind() == SCRIPT_TOKEN {
			if !isTokenPossibleStartOfDirective(theFirstToken.Next) {
				return s.tokenizeDirectivesEndHelper(
					!(theFirstToken.Next == nil || theFirstToken.Next.IsEOF()))
			}
		} else {
			if !isTokenPossibleStartOfDirective(theFirstToken) {
				return s.tokenizeDirectivesEndHelper(true)
			}
		}
	}

	for next != C_EOF {
		oldTail := s.tail
		next = s.BigSwitch(next)
		if oldTail != s.tail {
			if oldTail.IsA(TokenTypeSemicolon) {
				if !isTokenPossibleStartOfDirective(oldTail.Next) {
					return s.tokenizeDirectivesEndHelper(true)
				}
			}
		}
	}

	return s.tokenizeDirectivesEndHelper(false)
}

func isTokenPossibleStartOfDirective(token *Token) bool {
	if token == nil {
		return false
	}
	stringValue := token.StringValue()
	if stringValue == nil {
		return false
	}
	switch *stringValue {
	case "@", "part", "library", "import", "export":
		return true
	}
	return false
}

func (s *Utf8BytesScanner) tokenizeDirectivesEndHelper(removeLast bool) *Token {
	if removeLast {
		s.tail = s.tail.Previous
		s.tail.Next = nil
	}

	for !s.groupingStack.IsEmpty() {
		s.groupingStack = s.groupingStack.Tail
	}
	s.AppendEofToken()

	s.lineStarts.Add(s.StringOffset() + 1)
	return s.FirstToken()
}

// RecoveryOptionTokenizer tokenizes a (small) part of the data, to test a
// recovery option. It returns the number of recoveries performed.
func (s *Utf8BytesScanner) RecoveryOptionTokenizer(next int) int {
	iterations := 0
	for !s.AtEndOfFile() {
		for next != C_EOF {
			next = s.BigSwitch(next)
			iterations++

			if iterations > 100 {
				return s.recoveryCount
			}
		}
	}
	return s.recoveryCount
}

func (s *Utf8BytesScanner) BigHeaderSwitch(next int) int {
	if next != C_SLASH {
		return s.BigSwitch(next)
	}
	s.BeginToken()
	if C_SLASH != s.Peek() {
		return s.TokenizeSlashOrComment(next)
	}
	return s.TokenizeLanguageVersionOrSingleLineComment(next)
}

func (s *Utf8BytesScanner) BigSwitch(next int) int {
	s.BeginToken()
	if next == C_SPACE || next == C_TAB || next == C_CR {
		return s.SkipSpaces()
	}
	if next == C_LF {
		s.lineStarts.Add(s.StringOffset() + 1)
		return s.SkipSpaces()
	}

	nextLower := next | 0x20

	if C_a <= nextLower && nextLower <= C_z {
		if C_r == next {
			return s.TokenizeRawStringKeywordOrIdentifier(next)
		}
		return s.TokenizeKeywordOrIdentifier(next, true)
	}

	if next == C_CLOSE_PAREN {
		return s.AppendEndGroup(TokenTypeCloseParen, OPEN_PAREN_TOKEN)
	}

	if next == C_OPEN_PAREN {
		s.AppendBeginGroup(TokenTypeOpenParen)
		return s.Advance()
	}

	if next == C_SEMICOLON {
		s.AppendPrecedenceToken(TokenTypeSemicolon)
		s.DiscardOpenLt()
		return s.Advance()
	}

	if next == C_PERIOD {
		return s.TokenizeDotsOrNumber(next)
	}

	if next == C_COMMA {
		s.AppendPrecedenceToken(TokenTypeComma)
		return s.Advance()
	}

	if next == C_EQ {
		return s.TokenizeEquals(next)
	}

	if next == C_CLOSE_CURLY_BRACKET {
		if s.offsetForCurlyBracketRecoveryStart != -1 &&
			!s.groupingStack.IsEmpty() &&
			s.groupingStack.Head.IsA(TokenTypeOpenCurlyBracket) &&
			s.groupingStack.Head.Offset == s.offsetForCurlyBracketRecoveryStart {
			// This instance of the scanner was instructed to recover this
			// opening curly bracket.
			s.UnmatchedBeginGroup(s.groupingStack.Head)
			s.groupingStack = s.groupingStack.Tail
		}
		return s.AppendEndGroup(TokenTypeCloseCurlyBracket, OPEN_CURLY_BRACKET_TOKEN)
	}

	if next == C_SLASH {
		return s.TokenizeSlashOrComment(next)
	}

	if next == C_OPEN_CURLY_BRACKET {
		s.AppendBeginGroup(TokenTypeOpenCurlyBracket)
		return s.Advance()
	}

	if next == C_DQ || next == C_SQ {
		return s.TokenizeString(next, s.ScanOffset(), false)
	}

	if next == C_UNDERSCORE {
		return s.TokenizeKeywordOrIdentifier(next, true)
	}

	if next == C_COLON {
		s.AppendPrecedenceToken(TokenTypeColon)
		return s.Advance()
	}

	if next == C_LT {
		return s.TokenizeLessThan(next)
	}

	if next == C_GT {
		return s.TokenizeGreaterThan(next)
	}

	if next == C_BANG {
		return s.TokenizeExclamation(next)
	}

	if next == C_OPEN_SQUARE_BRACKET {
		return s.TokenizeOpenSquareBracket(next)
	}

	if next == C_CLOSE_SQUARE_BRACKET {
		return s.AppendEndGroup(TokenTypeCloseSquareBracket, OPEN_SQUARE_BRACKET_TOKEN)
	}

	if next == C_AT {
		return s.TokenizeAt(next)
	}

	if next >= C_1 && next <= C_9 {
		return s.TokenizeNumber(next)
	}

	if next == C_AMPERSAND {
		return s.TokenizeAmpersand(next)
	}

	if next == C_0 {
		return s.TokenizeHexOrNumber(next)
	}

	if next == C_QUESTION {
		return s.TokenizeQuestion(next)
	}

	if next == C_BAR {
		return s.TokenizeBar(next)
	}

	if next == C_PLUS {
		return s.TokenizePlus(next)
	}

	if next == C_DOLLAR {
		return s.TokenizeKeywordOrIdentifier(next, true)
	}

	if next == C_MINUS {
		return s.TokenizeMinus(next)
	}

	if next == C_STAR {
		return s.TokenizeMultiply(next)
	}

	if next == C_CARET {
		return s.TokenizeCaret(next)
	}

	if next == C_TILDE {
		return s.TokenizeTilde(next)
	}

	if next == C_PERCENT {
		return s.TokenizePercent(next)
	}

	if next == C_BACKPING {
		s.AppendPrecedenceToken(TokenTypeBackping)
		return s.Advance()
	}

	if next == C_BACKSLASH {
		s.AppendPrecedenceToken(TokenTypeBackslash)
		return s.Advance()
	}

	if next == C_HASH {
		return s.TokenizeTag(next)
	}

	if next < 0x1f {
		return s.Unexpected(next)
	}

	next = s.CurrentAsUnicode(next)

	return s.Unexpected(next)
}

func (s *Utf8BytesScanner) TokenizeTag(next int) int {
	// # or #!.*[\n\r]
	if s.ScanOffset() == 0 {
		if s.Peek() == C_BANG {
			start := s.ScanOffset()
			asciiOnly := true
			for {
				next = s.Advance()
				if next > 127 {
					asciiOnly = false
				}
				if !(next != C_LF && next != C_CR && next != C_EOF) {
					break
				}
			}
			if !asciiOnly {
				s.HandleUnicode(start)
			}
			s.AppendSubstringToken(TokenTypeScriptTag, start, asciiOnly, 0)
			return next
		}
	}
	s.AppendPrecedenceToken(TokenTypeHash)
	return s.Advance()
}

func (s *Utf8BytesScanner) TokenizeTilde(next int) int {
	// ~ ~/ ~/=
	next = s.Advance()
	if next == C_SLASH {
		return s.Select(C_EQ, TokenTypeTildeSlashEq, TokenTypeTildeSlash)
	}
	s.AppendPrecedenceToken(TokenTypeTilde)
	return next
}

func (s *Utf8BytesScanner) TokenizeOpenSquareBracket(next int) int {
	// [ [] []=
	next = s.Advance()
	if next == C_CLOSE_SQUARE_BRACKET {
		return s.Select(C_EQ, TokenTypeIndexEq, TokenTypeIndex)
	}
	s.AppendBeginGroup(TokenTypeOpenSquareBracket)
	return next
}

func (s *Utf8BytesScanner) TokenizeCaret(next int) int {
	// ^ ^=
	return s.Select(C_EQ, TokenTypeCaretEq, TokenTypeCaret)
}

func (s *Utf8BytesScanner) TokenizeQuestion(next int) int {
	// ? ?. ?.. ?? ??=
	next = s.Advance()
	if next == C_QUESTION {
		return s.Select(C_EQ, TokenTypeQuestionQuestionEq, TokenTypeQuestionQuestion)
	} else if next == C_PERIOD {
		next = s.Advance()
		if C_PERIOD == next {
			s.AppendPrecedenceToken(TokenTypeQuestionPeriodPeriod)
			return s.Advance()
		}
		s.AppendPrecedenceToken(TokenTypeQuestionPeriod)
		return next
	}
	s.AppendPrecedenceToken(TokenTypeQuestion)
	return next
}

func (s *Utf8BytesScanner) TokenizeBar(next int) int {
	// | || |= ||=
	next = s.Advance()
	if next == C_BAR {
		next = s.Advance()
		if lazyAssignmentEnabled && next == C_EQ {
			s.AppendPrecedenceToken(TokenTypeBarBarEq)
			return s.Advance()
		}
		s.AppendPrecedenceToken(TokenTypeBarBar)
		return next
	} else if next == C_EQ {
		s.AppendPrecedenceToken(TokenTypeBarEq)
		return s.Advance()
	}
	s.AppendPrecedenceToken(TokenTypeBar)
	return next
}

func (s *Utf8BytesScanner) TokenizeAmpersand(next int) int {
	// && &= & &&=
	next = s.Advance()
	if next == C_AMPERSAND {
		next = s.Advance()
		if lazyAssignmentEnabled && next == C_EQ {
			s.AppendPrecedenceToken(TokenTypeAmpersandAmpersandEq)
			return s.Advance()
		}
		s.AppendPrecedenceToken(TokenTypeAmpersandAmpersand)
		return next
	} else if next == C_EQ {
		s.AppendPrecedenceToken(TokenTypeAmpersandEq)
		return s.Advance()
	}
	s.AppendPrecedenceToken(TokenTypeAmpersand)
	return next
}

func (s *Utf8BytesScanner) TokenizePercent(next int) int {
	// % %=
	return s.Select(C_EQ, TokenTypePercentEq, TokenTypePercent)
}

func (s *Utf8BytesScanner) TokenizeMultiply(next int) int {
	// * *=
	return s.Select(C_EQ, TokenTypeStarEq, TokenTypeStar)
}

func (s *Utf8BytesScanner) TokenizeMinus(next int) int {
	// - -- -=
	next = s.Advance()
	if next == C_MINUS {
		s.AppendPrecedenceToken(TokenTypeMinusMinus)
		return s.Advance()
	} else if next == C_EQ {
		s.AppendPrecedenceToken(TokenTypeMinusEq)
		return s.Advance()
	}
	s.AppendPrecedenceToken(TokenTypeMinus)
	return next
}

func (s *Utf8BytesScanner) TokenizePlus(next int) int {
	// + ++ +=
	next = s.Advance()
	if C_PLUS == next {
		s.AppendPrecedenceToken(TokenTypePlusPlus)
		return s.Advance()
	} else if C_EQ == next {
		s.AppendPrecedenceToken(TokenTypePlusEq)
		return s.Advance()
	}
	s.AppendPrecedenceToken(TokenTypePlus)
	return next
}

func (s *Utf8BytesScanner) TokenizeExclamation(next int) int {
	// ! !=
	// !== is kept for user-friendly error reporting.
	next = s.Advance()
	if next == C_EQ {
		next := s.Advance()
		if next == C_EQ {
			s.AppendPrecedenceToken(TokenTypeBangEqEq)
			s.PrependErrorToken(NewUnsupportedOperator(s.tail, s.tokenStart))
			return s.Advance()
		}
		s.AppendPrecedenceToken(TokenTypeBangEq)
		return next
	}
	s.AppendPrecedenceToken(TokenTypeBang)
	return next
}

func (s *Utf8BytesScanner) TokenizeEquals(next int) int {
	// = == =>
	// === is kept for user-friendly error reporting.

	// Type parameters and arguments cannot contain any token that starts with
	// '='.
	s.DiscardOpenLt()

	next = s.Advance()
	if next == C_EQ {
		next := s.Advance()
		if next == C_EQ {
			s.AppendPrecedenceToken(TokenTypeEqEqEq)
			s.PrependErrorToken(NewUnsupportedOperator(s.tail, s.tokenStart))
			return s.Advance()
		}
		s.AppendPrecedenceToken(TokenTypeEqEq)
		return next
	} else if next == C_GT {
		s.AppendPrecedenceToken(TokenTypeFunction)
		return s.Advance()
	}
	s.AppendPrecedenceToken(TokenTypeEq)
	return next
}

func (s *Utf8BytesScanner) TokenizeGreaterThan(next int) int {
	// > >= >> >>= >>> >>>=
	next = s.Advance()
	if C_EQ == next {
		s.AppendPrecedenceToken(TokenTypeGtEq)
		return s.Advance()
	} else if C_GT == next {
		next = s.Advance()
		if C_EQ == next {
			s.AppendPrecedenceToken(TokenTypeGtGtEq)
			return s.Advance()
		} else if s.enableTripleShift && C_GT == next {
			next = s.Advance()
			if C_EQ == next {
				s.AppendPrecedenceToken(TokenTypeGtGtGtEq)
				return s.Advance()
			}
			s.AppendGtGtGt(TokenTypeGtGtGt)
			return next
		}
		s.AppendGtGt(TokenTypeGtGt)
		return next
	}
	s.AppendGt(TokenTypeGt)
	return next
}

func (s *Utf8BytesScanner) TokenizeLessThan(next int) int {
	// < <= << <<=
	next = s.Advance()
	if C_EQ == next {
		s.AppendPrecedenceToken(TokenTypeLtEq)
		return s.Advance()
	} else if C_LT == next {
		return s.Select(C_EQ, TokenTypeLtLtEq, TokenTypeLtLt)
	}
	s.AppendBeginGroup(TokenTypeLt)
	return next
}

func (s *Utf8BytesScanner) unexpectedSeparator(start int) {
	s.PrependErrorToken(NewUnterminatedToken(diagUnexpectedSeparatorInNumber, start, s.StringOffset()))
}

func (s *Utf8BytesScanner) TokenizeNumber(next int) int {
	start := s.ScanOffset()
	hasSeparators := false
	previousWasSeparator := false
	for {
		next = s.Advance()
		if C_0 <= next && next <= C_9 {
			previousWasSeparator = false
			continue
		} else if next == C_UNDERSCORE {
			hasSeparators = true
			previousWasSeparator = true
			continue
		} else if next == C_e || next == C_E {
			if previousWasSeparator {
				s.unexpectedSeparator(start)
			}
			return s.TokenizeFractionPart(next, start, hasSeparators)
		} else {
			if next == C_PERIOD {
				if previousWasSeparator {
					s.unexpectedSeparator(start)
				}
				nextnext := s.Peek()
				if C_0 <= nextnext && nextnext <= C_9 {
					s.Advance()
					return s.TokenizeFractionPart(nextnext, start, hasSeparators)
				}
				tokenType := TokenTypeInt
				if hasSeparators {
					tokenType = TokenTypeIntWithSeparators
				}
				s.AppendSubstringToken(tokenType, start, true, 0)
				return next
			}
			if previousWasSeparator {
				s.unexpectedSeparator(start)
			}
			tokenType := TokenTypeInt
			if hasSeparators {
				tokenType = TokenTypeIntWithSeparators
			}
			s.AppendSubstringToken(tokenType, start, true, 0)
			return next
		}
	}
}

func (s *Utf8BytesScanner) TokenizeHexOrNumber(next int) int {
	x := s.Peek()
	if x == C_x || x == C_X {
		return s.TokenizeHex(next)
	}
	return s.TokenizeNumber(next)
}

func (s *Utf8BytesScanner) TokenizeHex(next int) int {
	start := s.ScanOffset()
	next = s.Advance() // Advance past the $x or $X.
	hasDigits := false
	hasSeparators := false
	previousWasSeparator := false
	for {
		next = s.Advance()
		if (C_0 <= next && next <= C_9) ||
			(C_A <= next && next <= C_F) ||
			(C_a <= next && next <= C_f) {
			hasDigits = true
			previousWasSeparator = false
		} else if next == C_UNDERSCORE {
			if !hasDigits {
				s.unexpectedSeparator(start)
			}
			hasSeparators = true
			previousWasSeparator = true
		} else {
			if !hasDigits {
				s.PrependErrorToken(NewUnterminatedToken(diagExpectedHexDigit, start, s.StringOffset()))
				// Recovery
				s.AppendSyntheticSubstringToken(TokenTypeHexadecimal, start, true, "0")
				return next
			}
			if previousWasSeparator {
				s.unexpectedSeparator(start)
			}
			tokenType := TokenTypeHexadecimal
			if hasSeparators {
				tokenType = TokenTypeHexadecimalWithSeparators
			}
			s.AppendSubstringToken(tokenType, start, true, 0)
			return next
		}
	}
}

func (s *Utf8BytesScanner) TokenizeDotsOrNumber(next int) int {
	start := s.ScanOffset()
	next = s.Advance()
	if C_0 <= next && next <= C_9 {
		return s.TokenizeFractionPart(next, start, false)
	} else if C_PERIOD == next {
		next = s.Advance()
		if next == C_PERIOD {
			next = s.Advance()
			if next == C_QUESTION {
				s.AppendPrecedenceToken(TokenTypePeriodPeriodPeriodQuestion)
				return s.Advance()
			}
			s.AppendPrecedenceToken(TokenTypePeriodPeriodPeriod)
			return next
		}
		s.AppendPrecedenceToken(TokenTypePeriodPeriod)
		return next
	}
	s.AppendPrecedenceToken(TokenTypePeriod)
	return next
}

// TokenizeFractionPart requires next to be in [0-9eE].
func (s *Utf8BytesScanner) TokenizeFractionPart(next int, start int, hasSeparators bool) int {
	done := false
	previousWasSeparator := false
LOOP:
	for !done {
		if C_0 <= next && next <= C_9 {
			previousWasSeparator = false
		} else if C_UNDERSCORE == next {
			hasSeparators = true
			previousWasSeparator = true
		} else if C_e == next || C_E == next {
			if previousWasSeparator {
				s.unexpectedSeparator(start)
			}
			previousWasSeparator = false
			next = s.Advance()
			for next == C_UNDERSCORE {
				s.unexpectedSeparator(start)
				hasSeparators = true
				previousWasSeparator = true
				next = s.Advance()
			}
			if next == C_PLUS || next == C_MINUS {
				previousWasSeparator = false
				next = s.Advance()
			}
			hasExponentDigits := false
			for {
				if C_0 <= next && next <= C_9 {
					hasExponentDigits = true
					previousWasSeparator = false
				} else if next == C_UNDERSCORE {
					if !hasExponentDigits {
						s.unexpectedSeparator(start)
					}
					hasSeparators = true
					previousWasSeparator = true
				} else {
					if !hasExponentDigits {
						typ := TokenTypeDouble
						if hasSeparators {
							typ = TokenTypeDoubleWithSeparators
						}
						s.AppendSyntheticSubstringToken(typ, start, true, "0")
						s.PrependErrorToken(NewUnterminatedToken(diagMissingExponent, s.tokenStart, s.StringOffset()))
						return next
					}
					break
				}
				next = s.Advance()
			}
			if previousWasSeparator {
				s.unexpectedSeparator(start)
			}

			done = true
			continue LOOP
		} else {
			if previousWasSeparator {
				s.unexpectedSeparator(start)
			}
			done = true
			continue LOOP
		}
		next = s.Advance()
	}
	tokenType := TokenTypeDouble
	if hasSeparators {
		tokenType = TokenTypeDoubleWithSeparators
	}
	s.AppendSubstringToken(tokenType, start, true, 0)
	return next
}

func (s *Utf8BytesScanner) TokenizeSlashOrComment(next int) int {
	start := s.ScanOffset()
	next = s.Advance()
	if C_STAR == next {
		return s.TokenizeMultiLineComment(next, start)
	} else if C_SLASH == next {
		return s.TokenizeSingleLineComment(next, start)
	} else if C_EQ == next {
		s.AppendPrecedenceToken(TokenTypeSlashEq)
		return s.Advance()
	}
	s.AppendPrecedenceToken(TokenTypeSlash)
	return next
}

func (s *Utf8BytesScanner) TokenizeLanguageVersionOrSingleLineComment(next int) int {
	start := s.ScanOffset()
	next = s.Advance()

	// Dart doc
	if C_SLASH == s.Peek() {
		return s.TokenizeSingleLineComment(next, start)
	}

	// "@dart"
	next = s.Advance()
	for C_SPACE == next {
		next = s.Advance()
	}
	if C_AT != next {
		return s.TokenizeSingleLineCommentRest(next, start, false)
	}
	next = s.Advance()
	if C_d != next {
		return s.TokenizeSingleLineCommentRest(next, start, false)
	}
	next = s.Advance()
	if C_a != next {
		return s.TokenizeSingleLineCommentRest(next, start, false)
	}
	next = s.Advance()
	if C_r != next {
		return s.TokenizeSingleLineCommentRest(next, start, false)
	}
	next = s.Advance()
	if C_t != next {
		return s.TokenizeSingleLineCommentRest(next, start, false)
	}
	next = s.Advance()

	// "="
	for C_SPACE == next {
		next = s.Advance()
	}
	if C_EQ != next {
		return s.TokenizeSingleLineCommentRest(next, start, false)
	}
	next = s.Advance()

	// major
	for C_SPACE == next {
		next = s.Advance()
	}
	major := 0
	majorStart := s.ScanOffset()
	for isDigit(next) {
		major = major*10 + next - C_0
		next = s.Advance()
	}
	if s.ScanOffset() == majorStart {
		return s.TokenizeSingleLineCommentRest(next, start, false)
	}

	// minor
	if C_PERIOD != next {
		return s.TokenizeSingleLineCommentRest(next, start, false)
	}
	next = s.Advance()
	minor := 0
	minorStart := s.ScanOffset()
	for isDigit(next) {
		minor = minor*10 + next - C_0
		next = s.Advance()
	}
	if s.ScanOffset() == minorStart {
		return s.TokenizeSingleLineCommentRest(next, start, false)
	}

	// trailing spaces
	for C_SPACE == next {
		next = s.Advance()
	}
	if next != C_LF && next != C_CR && next != C_EOF {
		return s.TokenizeSingleLineCommentRest(next, start, false)
	}

	languageVersion := s.CreateLanguageVersionToken(start, major, minor)
	if s.languageVersionChanged != nil {
		s.languageVersionChanged(s, languageVersion)
	}
	if s.includeComments {
		s.appendToCommentStream(languageVersion)
	}
	return next
}

func (s *Utf8BytesScanner) TokenizeSingleLineComment(next int, start int) int {
	next = s.Advance()
	dartdoc := C_SLASH == next
	return s.TokenizeSingleLineCommentRest(next, start, dartdoc)
}

func (s *Utf8BytesScanner) TokenizeSingleLineCommentRest(next int, start int, dartdoc bool) int {
	asciiOnly := true
	if next > 127 {
		asciiOnly = false
	}
	if C_LF == next || C_CR == next || C_EOF == next {
		s.tokenizeSingleLineCommentAppend(asciiOnly, start, dartdoc)
		return next
	}
	if !s.ScanUntilLineEnd() {
		asciiOnly = false
	}
	s.tokenizeSingleLineCommentAppend(asciiOnly, start, dartdoc)
	return s.Current()
}

func (s *Utf8BytesScanner) tokenizeSingleLineCommentAppend(asciiOnly bool, start int, dartdoc bool) {
	if !asciiOnly {
		s.HandleUnicode(start)
	}
	if dartdoc {
		s.AppendDartDoc(start, TokenTypeSingleLineComment, asciiOnly)
	} else {
		s.AppendComment(start, TokenTypeSingleLineComment, asciiOnly)
	}
}

func (s *Utf8BytesScanner) TokenizeMultiLineComment(next int, start int) int {
	asciiOnlyComment := true // Track if the entire comment is ASCII.
	asciiOnlyLines := true   // Track ASCII since the last handleUnicode.
	unicodeStart := start
	nesting := 1
	next = s.Advance()
	dartdoc := C_STAR == next
	for {
		if C_EOF == next {
			if !asciiOnlyLines {
				s.HandleUnicode(unicodeStart)
			}
			s.PrependErrorToken(NewUnterminatedToken(diagUnterminatedComment, s.tokenStart, s.StringOffset()))
			s.AdvanceAfterError()
			break
		} else if C_STAR == next {
			next = s.Advance()
			if C_SLASH == next {
				nesting--
				if 0 == nesting {
					if !asciiOnlyLines {
						s.HandleUnicode(unicodeStart)
					}
					next = s.Advance()
					if dartdoc {
						s.AppendDartDoc(start, TokenTypeMultiLineComment, asciiOnlyComment)
					} else {
						s.AppendComment(start, TokenTypeMultiLineComment, asciiOnlyComment)
					}
					break
				} else {
					next = s.Advance()
				}
			}
		} else if C_SLASH == next {
			next = s.Advance()
			if C_STAR == next {
				next = s.Advance()
				nesting++
			}
		} else if next == C_LF {
			if !asciiOnlyLines {
				// Synchronize the string offset in the utf8 scanner.
				s.HandleUnicode(unicodeStart)
				asciiOnlyLines = true
				unicodeStart = s.ScanOffset()
			}
			s.LineFeedInMultiline()
			next = s.Advance()
		} else {
			if next > 127 {
				asciiOnlyLines = false
				asciiOnlyComment = false
			}
			next = s.Advance()
		}
	}
	return next
}

func (s *Utf8BytesScanner) AppendComment(start int, typ *TokenType, asciiOnly bool) {
	if !s.includeComments || s.docCommentsOnly {
		return
	}
	newComment := s.CreateCommentToken(typ, start, asciiOnly, 0)
	s.appendToCommentStream(newComment)
}

func (s *Utf8BytesScanner) AppendDartDoc(start int, typ *TokenType, asciiOnly bool) {
	if !s.includeComments {
		return
	}
	newComment := s.CreateDartDocToken(typ, start, asciiOnly, 0)
	s.appendToCommentStream(newComment)
}

// AppendToken appends token to the tail of the current stream of tokens.
func (s *Utf8BytesScanner) AppendToken(token *Token) {
	s.tail.Next = token
	token.Previous = s.tail
	s.tail = token
	if s.comments != nil && s.comments == token.PrecedingComments() {
		s.comments = nil
		s.commentsTail = nil
	}
}

func (s *Utf8BytesScanner) appendToCommentStream(newComment *Token) {
	if s.comments == nil {
		s.comments = newComment
		s.commentsTail = s.comments
	} else {
		s.commentsTail.Next = newComment
		s.commentsTail.Next.Previous = s.commentsTail
		s.commentsTail = s.commentsTail.Next
	}
}

func (s *Utf8BytesScanner) TokenizeRawStringKeywordOrIdentifier(next int) int {
	// next is $r.
	nextnext := s.Peek()
	if nextnext == C_DQ || nextnext == C_SQ {
		start := s.ScanOffset()
		next = s.Advance()
		return s.TokenizeString(next, start, true)
	}
	return s.TokenizeKeywordOrIdentifier(next, true)
}

func (s *Utf8BytesScanner) TokenizeKeywordOrIdentifier(next int, allowDollar bool) int {
	state := KeywordStateTable()
	start := s.ScanOffset()
	// We allow a leading capital character.
	if C_A <= next && next <= C_z {
		state = state.Next(next)
		next = s.Advance()
	}
	for !state.IsNull() && C_a <= next && next <= C_z {
		state = state.Next(next)
		next = s.Advance()
	}
	if state.IsNull() {
		return s.TokenizeIdentifier(next, start, allowDollar)
	}
	keyword := state.Keyword()
	if keyword == nil {
		return s.TokenizeIdentifier(next, start, allowDollar)
	}
	if !s.enableAugmentations && keyword == KeywordAugment {
		return s.TokenizeIdentifier(next, start, allowDollar)
	}
	if (C_A <= next && next <= C_Z) ||
		(C_0 <= next && next <= C_9) ||
		next == C_UNDERSCORE ||
		(allowDollar && next == C_DOLLAR) {
		return s.TokenizeIdentifier(next, start, allowDollar)
	}
	s.AppendKeywordToken(keyword)
	return next
}

// TokenizeIdentifier: allowDollar can exclude '$', which is not allowed as
// part of a string interpolation identifier.
func (s *Utf8BytesScanner) TokenizeIdentifier(next int, start int, allowDollar bool) int {
	if allowDollar {
		if isIdentifierChar(next, true) {
			next = s.PassIdentifierCharAllowDollar()
			s.AppendSubstringToken(TokenTypeIdentifier, start, true, 0)
		} else {
			// Identifier ends here.
			if start == s.ScanOffset() {
				return s.Unexpected(next)
			}
			s.AppendSubstringToken(TokenTypeIdentifier, start, true, 0)
		}
	} else {
		for {
			if isIdentifierChar(next, false) {
				next = s.Advance()
			} else {
				// Identifier ends here.
				if start == s.ScanOffset() {
					return s.Unexpected(next)
				}
				s.AppendSubstringToken(TokenTypeIdentifier, start, true, 0)
				break
			}
		}
	}
	return next
}

func (s *Utf8BytesScanner) TokenizeAt(next int) int {
	s.AppendPrecedenceToken(TokenTypeAt)
	return s.Advance()
}

func (s *Utf8BytesScanner) TokenizeString(next int, start int, raw bool) int {
	quoteChar := next
	next = s.Advance()
	if quoteChar == next {
		next = s.Advance()
		if quoteChar == next {
			// Multiline string.
			return s.TokenizeMultiLineString(quoteChar, start, raw)
		}
		// Empty string.
		s.AppendSubstringToken(TokenTypeString, start, true, 0)
		return next
	}
	if raw {
		return s.TokenizeSingleLineRawString(next, quoteChar, start)
	}
	return s.TokenizeSingleLineString(next, quoteChar, start)
}

// TokenizeSingleLineString: next is the first character after the quote and
// quoteStart is the scanOffset of the quote.
//
// The token contains a substring of the source file, including the string
// quotes and backslashes for escaping. For interpolated strings, the parts
// before and after are separate tokens:
//
//	"a $b c"
//
// gives StringToken("a $), StringToken(b) and StringToken( c").
func (s *Utf8BytesScanner) TokenizeSingleLineString(next int, quoteChar int, quoteStart int) int {
	start := quoteStart
	asciiOnly := true
	for next != quoteChar {
		if next == C_BACKSLASH {
			next = s.Advance()
		} else if next == C_DOLLAR {
			if !asciiOnly {
				s.HandleUnicode(start)
			}
			next = s.TokenizeStringInterpolation(start, asciiOnly)
			start = s.ScanOffset()
			asciiOnly = true
			continue
		}
		if next <= C_CR && (next == C_LF || next == C_CR || next == C_EOF) {
			if !asciiOnly {
				s.HandleUnicode(start)
			}
			s.UnterminatedString(quoteChar, quoteStart, start, asciiOnly, false, false)
			return next
		}
		if next > 127 {
			asciiOnly = false
		}
		next = s.Advance()
	}
	if !asciiOnly {
		s.HandleUnicode(start)
	}
	// Advance past the quote character.
	next = s.Advance()
	s.AppendSubstringToken(TokenTypeString, start, asciiOnly, 0)
	return next
}

func (s *Utf8BytesScanner) TokenizeStringInterpolation(start int, asciiOnly bool) int {
	s.AppendSubstringToken(TokenTypeString, start, asciiOnly, 0)
	s.BeginToken() // $ starts here.
	next := s.Advance()
	if next == C_OPEN_CURLY_BRACKET {
		return s.TokenizeInterpolatedExpression(next)
	}
	return s.TokenizeInterpolatedIdentifier(next)
}

func (s *Utf8BytesScanner) TokenizeInterpolatedExpression(next int) int {
	s.AppendBeginGroup(TokenTypeStringInterpolationExpression)
	if s.offsetForCurlyBracketRecoveryStart != -1 &&
		s.tokenStart == s.offsetForCurlyBracketRecoveryStart {
		// This instance of the scanner was instructed to recover this string
		// interpolation start.
		s.DiscardInterpolation()
		return s.Advance()
	}
	s.BeginToken()     // The expression starts here.
	next = s.Advance() // Move past the curly bracket.
	for next != C_EOF && next != C_STX {
		next = s.BigSwitch(next)
	}
	if next == C_EOF {
		s.BeginToken()
		s.DiscardInterpolation()
		return next
	}
	next = s.Advance() // Move past the $STX.
	s.BeginToken()     // The string interpolation suffix starts here.
	return next
}

func (s *Utf8BytesScanner) TokenizeInterpolatedIdentifier(next int) int {
	s.AppendPrecedenceToken(TokenTypeStringInterpolationIdentifier)

	if C_a <= next && next <= C_z || C_A <= next && next <= C_Z || next == C_UNDERSCORE {
		s.BeginToken() // The identifier starts here.
		next = s.TokenizeKeywordOrIdentifier(next, false)
	} else {
		s.BeginToken() // The synthetic identifier starts here.
		s.AppendSyntheticSubstringToken(TokenTypeIdentifier, s.ScanOffset(), true, "")
		s.PrependErrorToken(NewUnterminatedToken(diagUnexpectedDollarInString, s.tokenStart, s.StringOffset()))
	}
	s.BeginToken() // The string interpolation suffix starts here.
	return next
}

func (s *Utf8BytesScanner) TokenizeSingleLineRawString(next int, quoteChar int, quoteStart int) int {
	asciiOnly := true
	for next != C_EOF {
		if next == quoteChar {
			if !asciiOnly {
				s.HandleUnicode(quoteStart)
			}
			next = s.Advance()
			s.AppendSubstringToken(TokenTypeString, quoteStart, asciiOnly, 0)
			return next
		} else if next == C_LF || next == C_CR {
			if !asciiOnly {
				s.HandleUnicode(quoteStart)
			}
			s.UnterminatedString(quoteChar, quoteStart, quoteStart, asciiOnly, false, true)
			return next
		} else if next > 127 {
			asciiOnly = false
		}
		next = s.Advance()
	}
	if !asciiOnly {
		s.HandleUnicode(quoteStart)
	}
	s.UnterminatedString(quoteChar, quoteStart, quoteStart, asciiOnly, false, true)
	return next
}

func (s *Utf8BytesScanner) TokenizeMultiLineRawString(quoteChar int, quoteStart int) int {
	asciiOnlyString := true
	asciiOnlyLine := true
	unicodeStart := quoteStart
	next := s.Advance() // Advance past the (last) quote (of three).
outer:
	for next != C_EOF {
		for next != quoteChar {
			if next == C_LF {
				if !asciiOnlyLine {
					// Synchronize the string offset in the utf8 scanner.
					s.HandleUnicode(unicodeStart)
					asciiOnlyLine = true
					unicodeStart = s.ScanOffset()
				}
				s.LineFeedInMultiline()
			} else if next > 127 {
				asciiOnlyLine = false
				asciiOnlyString = false
			}
			next = s.Advance()
			if next == C_EOF {
				break outer
			}
		}
		next = s.Advance()
		if next == quoteChar {
			next = s.Advance()
			if next == quoteChar {
				if !asciiOnlyLine {
					s.HandleUnicode(unicodeStart)
				}
				next = s.Advance()
				s.AppendSubstringToken(TokenTypeString, quoteStart, asciiOnlyString, 0)
				return next
			}
		}
	}
	if !asciiOnlyLine {
		s.HandleUnicode(unicodeStart)
	}
	s.UnterminatedString(quoteChar, quoteStart, quoteStart, asciiOnlyLine, true, true)
	return next
}

func (s *Utf8BytesScanner) TokenizeMultiLineString(quoteChar int, quoteStart int, raw bool) int {
	if raw {
		return s.TokenizeMultiLineRawString(quoteChar, quoteStart)
	}
	start := quoteStart
	asciiOnlyString := true
	asciiOnlyLine := true
	unicodeStart := start
	next := s.Advance() // Advance past the (last) quote (of three).
	for next != C_EOF {
		if next == C_DOLLAR {
			if !asciiOnlyLine {
				s.HandleUnicode(unicodeStart)
			}
			next = s.TokenizeStringInterpolation(start, asciiOnlyString)
			start = s.ScanOffset()
			unicodeStart = start
			asciiOnlyString = true // A new string token is created for the rest.
			asciiOnlyLine = true
			continue
		}
		if next == quoteChar {
			next = s.Advance()
			if next == quoteChar {
				next = s.Advance()
				if next == quoteChar {
					if !asciiOnlyLine {
						s.HandleUnicode(unicodeStart)
					}
					next = s.Advance()
					s.AppendSubstringToken(TokenTypeString, start, asciiOnlyString, 0)
					return next
				}
			}
			continue
		}
		if next == C_BACKSLASH {
			next = s.Advance()
			if next == C_EOF {
				break
			}
		}
		if next == C_LF {
			if !asciiOnlyLine {
				// Synchronize the string offset in the utf8 scanner.
				s.HandleUnicode(unicodeStart)
				asciiOnlyLine = true
				unicodeStart = s.ScanOffset()
			}
			s.LineFeedInMultiline()
		} else if next > 127 {
			asciiOnlyString = false
			asciiOnlyLine = false
		}
		next = s.Advance()
	}
	if !asciiOnlyLine {
		s.HandleUnicode(unicodeStart)
	}
	s.UnterminatedString(quoteChar, quoteStart, start, asciiOnlyString, true, false)
	return next
}

func (s *Utf8BytesScanner) Unexpected(character int) int {
	errorToken := BuildUnexpectedCharacterToken(character, s.tokenStart)
	var lowSurrogate *Token
	if s.splitSurrogates && character > 0xFFFF {
		c := character - 0x10000
		errorToken = BuildUnexpectedCharacterToken(0xD800+c>>10, s.tokenStart)
		lowSurrogate = BuildUnexpectedCharacterToken(0xDC00+c&0x3FF, s.tokenStart+1)
	}
	if errorToken.IsNonAsciiIdentifierToken() {
		var charOffset int
		var identifier strings.Builder
		if s.tail.IsA(TokenTypeIdentifier) && s.tail.CharEnd() == s.tokenStart {
			charOffset = s.tail.CharOffset()
			identifier.WriteString(s.tail.Lexeme())
			s.tail = s.tail.Previous
		} else {
			charOffset = errorToken.CharOffset()
		}
		if lowSurrogate != nil {
			identifier.WriteRune(rune(character))
			s.PrependErrorToken(errorToken)
			s.PrependErrorToken(lowSurrogate)
		} else {
			identifier.WriteRune(rune(errorToken.rare.err.character))
			s.PrependErrorToken(errorToken)
		}
		next := s.AdvanceAfterError()
		for isIdentifierChar(next, true) {
			identifier.WriteByte(byte(next))
			next = s.Advance()
		}
		s.AppendToken(NewStringTokenImplFromString(TokenTypeIdentifier, identifier.String(), charOffset, s.comments))
		return next
	}
	s.PrependErrorToken(errorToken)
	return s.AdvanceAfterError()
}

func (s *Utf8BytesScanner) UnterminatedString(quoteChar int, quoteStart int, start int, asciiOnly, isMultiLine, isRaw bool) {
	suffix := string(rune(quoteChar))
	if isMultiLine {
		suffix = suffix + suffix + suffix
	}
	prefix := suffix
	if isRaw {
		prefix = "r" + suffix
	}

	s.AppendSyntheticSubstringToken(TokenTypeString, start, asciiOnly, suffix)
	// Ensure that the error is reported on a visible token
	errorStart := quoteStart
	if s.tokenStart < s.StringOffset() {
		errorStart = s.tokenStart
	}
	s.PrependErrorToken(NewUnterminatedString(prefix, errorStart, s.StringOffset()))
}

func (s *Utf8BytesScanner) AdvanceAfterError() int {
	if s.AtEndOfFile() {
		return C_EOF
	}
	return s.Advance() // Ensure progress.
}

func closeBraceInfoFor(begin *Token) *TokenType {
	switch begin.Lexeme() {
	case "(":
		return TokenTypeCloseParen
	case "[":
		return TokenTypeCloseSquareBracket
	case "{":
		return TokenTypeCloseCurlyBracket
	case "<":
		return TokenTypeGt
	case "${":
		return TokenTypeCloseCurlyBracket
	}
	panic("closeBraceInfoFor: " + begin.Lexeme())
}

// LineStarts is Dart's LineStarts list (without the typed-data narrowing).
type LineStarts struct {
	array []int
}

func NewLineStarts(numberOfBytesHint int) *LineStarts {
	// Dart source averages ~40 bytes per line.
	l := &LineStarts{array: make([]int, 0, 1+numberOfBytesHint/38)}
	// The first line starts at character offset 0.
	l.Add(0)
	return l
}

func (l *LineStarts) Add(value int) { l.array = append(l.array, value) }

func (l *LineStarts) Length() int { return len(l.array) }

func (l *LineStarts) IsEmpty() bool { return len(l.array) == 0 }

func (l *LineStarts) At(index int) int { return l.array[index] }

func (l *LineStarts) Last() int { return l.array[len(l.array)-1] }

// Slice is the line starts; the scanner no longer adds to them once it is done.
func (l *LineStarts) Slice() []int { return l.array }

// ScannerConfiguration contains information for configuring which tokens the
// scanner produces based upon the Dart language level.
type ScannerConfiguration struct {
	// SplitSurrogates scans like the analyzer's string scanner instead of the byte
	// scanner: a character outside the basic plane is the two UTF-16 units of its
	// surrogate pair, and a byte order mark stays in the lexeme it starts.
	SplitSurrogates bool

	EnableTripleShift   bool
	EnableAugmentations bool
	// DocCommentsOnly skips regular // and /* */ comments while keeping ///, /**, and // @dart=.
	DocCommentsOnly bool
	// TokenSlabSize batches scanned Token allocations in slices of this length when > 0.
	TokenSlabSize int
}

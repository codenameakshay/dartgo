// Port of token_stream_rewriter.dart.

package parser

import (
	"github.com/codenameakshay/dartgo/internal/scanner"
)

type tokenStreamRewriterBase struct {
	selfTokenStreamRewriter TokenStreamRewriter
}

type TokenStreamRewriter interface {
	DropRange(before *scanner.Token, after *scanner.Token)
	InsertParens(token *scanner.Token, includeIdentifier bool) *scanner.Token
	InsertBlock(previousToken *scanner.Token) struct {
		F0 *scanner.Token
		F1 *scanner.Token
	}
	InsertToken(token *scanner.Token, newToken *scanner.Token) *scanner.Token
	MoveSynthetic(token *scanner.Token, endGroup *scanner.Token) *scanner.Token
	ReplaceTokenFollowing(previousToken *scanner.Token, replacementToken *scanner.Token) *scanner.Token
	lastTokenInChain(firstToken *scanner.Token) *scanner.Token
	ReplaceNextTokenWithSyntheticToken(previousToken *scanner.Token, newTokenType *scanner.TokenType) *scanner.Token
	ReplaceNextTokensWithSyntheticToken(previousToken *scanner.Token, count int, newTokenType *scanner.TokenType) *scanner.Token
	InsertSyntheticIdentifier(token *scanner.Token, value string) *scanner.Token
	InsertSyntheticKeyword(token *scanner.Token, keyword *scanner.TokenType) *scanner.Token
	InsertSyntheticToken(token *scanner.Token, newTokenType *scanner.TokenType) *scanner.Token
	setNext(setOn *scanner.Token, nextToken *scanner.Token) *scanner.Token
	setEndGroup(setOn *scanner.Token, endGroup *scanner.Token)
	setOffset(setOn *scanner.Token, offset int)
	setPrecedingComments(setOn *scanner.Token, comment *scanner.Token)
	setPrevious(setOn *scanner.Token, previous *scanner.Token)
}

func (this *tokenStreamRewriterBase) initTokenStreamRewriterBase() {
}

func (this *tokenStreamRewriterBase) DropRange(before *scanner.Token, after *scanner.Token) {
	this.selfTokenStreamRewriter.setNext(before, after)
}

func (this *tokenStreamRewriterBase) InsertParens(token *scanner.Token, includeIdentifier bool) *scanner.Token {
	if !(!token.IsEOF() || token.Offset < 0) {
		panic("Internal Error: Rewriting at eof.")
	}
	var next *scanner.Token = nonNull(token.Next)
	var offset int = next.CharOffset()
	var leftParen *scanner.Token = func() *scanner.Token {
		var _v *scanner.Token = scanner.NewSyntheticBeginToken(scanner.TokenTypeOpenParen, offset, nil)
		next = _v
		return _v
	}()
	if includeIdentifier {
		next = this.selfTokenStreamRewriter.setNext(next, scanner.NewSyntheticStringToken(scanner.TokenTypeIdentifier, "", offset, 0))
	}
	next = this.selfTokenStreamRewriter.setNext(next, scanner.NewSyntheticToken(scanner.TokenTypeCloseParen, offset))
	this.selfTokenStreamRewriter.setEndGroup(leftParen, next)
	this.selfTokenStreamRewriter.setNext(next, nonNull(token.Next))
	this.selfTokenStreamRewriter.setNext(token, leftParen)
	return leftParen
}

func (this *tokenStreamRewriterBase) InsertBlock(previousToken *scanner.Token) struct {
	F0 *scanner.Token
	F1 *scanner.Token
} {
	var followingToken *scanner.Token = nonNull(previousToken.Next)
	var offset int = followingToken.CharOffset()
	var leftBracket *scanner.Token = scanner.NewSyntheticBeginToken(scanner.TokenTypeOpenCurlyBracket, offset, nil)
	var rightBracket *scanner.Token = scanner.NewSyntheticToken(scanner.TokenTypeCloseCurlyBracket, offset)
	this.InsertToken(previousToken, leftBracket)
	this.InsertToken(leftBracket, rightBracket)
	this.selfTokenStreamRewriter.setEndGroup(leftBracket, rightBracket)
	return struct {
		F0 *scanner.Token
		F1 *scanner.Token
	}{leftBracket, rightBracket}
}

func (this *tokenStreamRewriterBase) InsertToken(token *scanner.Token, newToken *scanner.Token) *scanner.Token {
	if !(!token.IsEOF() || token.Offset < 0) {
		panic("Internal Error: Rewriting at eof.")
	}
	this.selfTokenStreamRewriter.setNext(newToken, nonNull(token.Next))
	this.selfTokenStreamRewriter.setNext(token, newToken)
	return newToken
}

func (this *tokenStreamRewriterBase) MoveSynthetic(token *scanner.Token, endGroup *scanner.Token) *scanner.Token {
	if !(!token.IsEOF() || token.Offset < 0) {
		panic("Internal Error: Rewriting at eof.")
	}
	if token == endGroup {
		return endGroup
	}
	var errorToken *scanner.Token
	if endGroup.Next.IsErrorToken() && endGroup.Next.ErrorCode().Name == "UnmatchedToken" {
		errorToken = endGroup.Next
	}
	this.selfTokenStreamRewriter.setNext(nonNull(endGroup.BeforeSynthetic()), nonNull((func() *scanner.Token {
		if _v := errorToken; _v != nil {
			return _v
		}
		return endGroup
	}()).Next))
	var next *scanner.Token = nonNull(token.Next)
	this.selfTokenStreamRewriter.setNext(token, endGroup)
	this.selfTokenStreamRewriter.setNext(func() *scanner.Token {
		if _v := errorToken; _v != nil {
			return _v
		}
		return endGroup
	}(), next)
	this.selfTokenStreamRewriter.setOffset(endGroup, next.Offset)
	if errorToken != nil {
		this.selfTokenStreamRewriter.setOffset(errorToken, next.Offset)
	}
	return endGroup
}

func (this *tokenStreamRewriterBase) ReplaceTokenFollowing(previousToken *scanner.Token, replacementToken *scanner.Token) *scanner.Token {
	var replacedToken *scanner.Token = nonNull(previousToken.Next)
	this.selfTokenStreamRewriter.setNext(previousToken, replacementToken)
	this.selfTokenStreamRewriter.setPrecedingComments(replacementToken, replacedToken.PrecedingComments())
	this.selfTokenStreamRewriter.setNext(this.lastTokenInChain(replacementToken), nonNull(replacedToken.Next))
	return replacementToken
}

func (this *tokenStreamRewriterBase) lastTokenInChain(firstToken *scanner.Token) *scanner.Token {
	var previous *scanner.Token
	var current *scanner.Token = firstToken
	for current.Next != nil && nonNull(current.Next).Type != scanner.TokenTypeEof {
		if previous != nil {
			this.selfTokenStreamRewriter.setPrevious(current, previous)
		}
		previous = current
		current = nonNull(current.Next)
	}
	if previous != nil {
		this.selfTokenStreamRewriter.setPrevious(current, previous)
	}
	return current
}

func (this *tokenStreamRewriterBase) ReplaceNextTokenWithSyntheticToken(previousToken *scanner.Token, newTokenType *scanner.TokenType) *scanner.Token {
	var replacement *scanner.Token = scanner.NewReplacementToken(newTokenType, nonNull(previousToken.Next))
	this.InsertToken(previousToken, replacement)
	this.selfTokenStreamRewriter.setNext(replacement, nonNull(nonNull(replacement.Next).Next))
	return replacement
}

func (this *tokenStreamRewriterBase) ReplaceNextTokensWithSyntheticToken(previousToken *scanner.Token, count int, newTokenType *scanner.TokenType) *scanner.Token {
	var replacement *scanner.Token = scanner.NewReplacementToken(newTokenType, nonNull(previousToken.Next))
	this.InsertToken(previousToken, replacement)
	var end *scanner.Token = nonNull(replacement.Next)
	for count > 0 {
		count--
		end = nonNull(end.Next)
	}
	this.selfTokenStreamRewriter.setNext(replacement, end)
	return replacement
}

func (this *tokenStreamRewriterBase) InsertSyntheticIdentifier(token *scanner.Token, value string) *scanner.Token {
	return this.InsertToken(token, scanner.NewSyntheticStringToken(scanner.TokenTypeIdentifier, value, nonNull(token.Next).CharOffset(), 0))
}

func (this *tokenStreamRewriterBase) InsertSyntheticKeyword(token *scanner.Token, keyword *scanner.TokenType) *scanner.Token {
	return this.InsertToken(token, scanner.NewSyntheticKeywordToken(keyword, nonNull(token.Next).CharOffset()))
}

func (this *tokenStreamRewriterBase) InsertSyntheticToken(token *scanner.Token, newTokenType *scanner.TokenType) *scanner.Token {
	return this.InsertToken(token, scanner.NewSyntheticToken(newTokenType, nonNull(token.Next).CharOffset()))
}

type TokenStreamRewriterImpl struct {
	tokenStreamRewriterBase
}

func (this *TokenStreamRewriterImpl) initTokenStreamRewriterImpl() {
	this.tokenStreamRewriterBase.initTokenStreamRewriterBase()
}

func NewTokenStreamRewriterImpl() *TokenStreamRewriterImpl {
	this := &TokenStreamRewriterImpl{}
	this.initTokenStreamRewriterImpl()
	this.selfTokenStreamRewriter = this
	return this
}

func (this *TokenStreamRewriterImpl) setNext(setOn *scanner.Token, nextToken *scanner.Token) *scanner.Token {
	return setOn.SetNext(nextToken)
}

func (this *TokenStreamRewriterImpl) setEndGroup(setOn *scanner.Token, endGroup *scanner.Token) {
	setOn.SetEndGroup(endGroup)
}

func (this *TokenStreamRewriterImpl) setOffset(setOn *scanner.Token, offset int) {
	setOn.Offset = offset
}

func (this *TokenStreamRewriterImpl) setPrecedingComments(setOn *scanner.Token, comment *scanner.Token) {
	setOn.SetPrecedingComments(comment)
}

func (this *TokenStreamRewriterImpl) setPrevious(setOn *scanner.Token, previous *scanner.Token) {
	setOn.Previous = previous
}

type TokenStreamChange interface {
	Undo()
}

type NextTokenStreamChange struct {
	setOn                    *scanner.Token
	setOnNext                *scanner.Token
	nextToken                *scanner.Token
	nextTokenPrevious        *scanner.Token
	nextTokenBeforeSynthetic *scanner.Token
}

func (this *NextTokenStreamChange) initNextTokenStreamChange(rewriter *UndoableTokenStreamRewriter, setOn *scanner.Token, nextToken *scanner.Token) {
	this.setOn = setOn
	this.nextToken = nextToken
	this.setOnNext = setOn.Next
	this.nextTokenPrevious = nextToken.Previous
	this.nextTokenBeforeSynthetic = nextToken.BeforeSynthetic()
	rewriter.changes = append(rewriter.changes, this)
	this.SetOn().Next = this.NextToken()
	this.NextToken().Previous = this.SetOn()
	this.NextToken().SetBeforeSynthetic(this.SetOn())
}

func NewNextTokenStreamChange(rewriter *UndoableTokenStreamRewriter, setOn *scanner.Token, nextToken *scanner.Token) *NextTokenStreamChange {
	this := &NextTokenStreamChange{}
	this.initNextTokenStreamChange(rewriter, setOn, nextToken)
	return this
}

func (this *NextTokenStreamChange) SetOn() *scanner.Token { return this.setOn }

func (this *NextTokenStreamChange) SetOnNext() *scanner.Token { return this.setOnNext }

func (this *NextTokenStreamChange) NextToken() *scanner.Token { return this.nextToken }

func (this *NextTokenStreamChange) NextTokenPrevious() *scanner.Token { return this.nextTokenPrevious }

func (this *NextTokenStreamChange) NextTokenBeforeSynthetic() *scanner.Token {
	return this.nextTokenBeforeSynthetic
}

func (this *NextTokenStreamChange) Undo() {
	this.NextToken().SetBeforeSynthetic(this.NextTokenBeforeSynthetic())
	this.NextToken().Previous = this.NextTokenPrevious()
	this.SetOn().Next = this.SetOnNext()
}

type EndGroupTokenStreamChange struct {
	setOn    *scanner.Token
	endGroup *scanner.Token
}

func (this *EndGroupTokenStreamChange) initEndGroupTokenStreamChange(rewriter *UndoableTokenStreamRewriter, setOn *scanner.Token, endGroup *scanner.Token) {
	this.setOn = setOn
	this.endGroup = setOn.EndGroup()
	rewriter.changes = append(rewriter.changes, this)
	this.SetOn().SetEndGroup(endGroup)
}

func NewEndGroupTokenStreamChange(rewriter *UndoableTokenStreamRewriter, setOn *scanner.Token, endGroup *scanner.Token) *EndGroupTokenStreamChange {
	this := &EndGroupTokenStreamChange{}
	this.initEndGroupTokenStreamChange(rewriter, setOn, endGroup)
	return this
}

func (this *EndGroupTokenStreamChange) SetOn() *scanner.Token { return this.setOn }

func (this *EndGroupTokenStreamChange) EndGroup() *scanner.Token { return this.endGroup }

func (this *EndGroupTokenStreamChange) Undo() {
	this.SetOn().SetEndGroup(this.EndGroup())
}

type OffsetTokenStreamChange struct {
	setOn  *scanner.Token
	offset int
}

func (this *OffsetTokenStreamChange) initOffsetTokenStreamChange(rewriter *UndoableTokenStreamRewriter, setOn *scanner.Token, offset int) {
	this.setOn = setOn
	this.offset = setOn.Offset
	rewriter.changes = append(rewriter.changes, this)
	this.SetOn().Offset = offset
}

func NewOffsetTokenStreamChange(rewriter *UndoableTokenStreamRewriter, setOn *scanner.Token, offset int) *OffsetTokenStreamChange {
	this := &OffsetTokenStreamChange{}
	this.initOffsetTokenStreamChange(rewriter, setOn, offset)
	return this
}

func (this *OffsetTokenStreamChange) SetOn() *scanner.Token { return this.setOn }

func (this *OffsetTokenStreamChange) Offset() int { return this.offset }

func (this *OffsetTokenStreamChange) Undo() {
	this.SetOn().Offset = this.Offset()
}

type PrecedingCommentsTokenStreamChange struct {
	setOn   *scanner.Token
	comment *scanner.Token
}

func (this *PrecedingCommentsTokenStreamChange) initPrecedingCommentsTokenStreamChange(rewriter *UndoableTokenStreamRewriter, setOn *scanner.Token, comment *scanner.Token) {
	this.setOn = setOn
	this.comment = setOn.PrecedingComments()
	rewriter.changes = append(rewriter.changes, this)
	this.SetOn().SetPrecedingComments(comment)
}

func NewPrecedingCommentsTokenStreamChange(rewriter *UndoableTokenStreamRewriter, setOn *scanner.Token, comment *scanner.Token) *PrecedingCommentsTokenStreamChange {
	this := &PrecedingCommentsTokenStreamChange{}
	this.initPrecedingCommentsTokenStreamChange(rewriter, setOn, comment)
	return this
}

func (this *PrecedingCommentsTokenStreamChange) SetOn() *scanner.Token { return this.setOn }

func (this *PrecedingCommentsTokenStreamChange) Comment() *scanner.Token { return this.comment }

func (this *PrecedingCommentsTokenStreamChange) Undo() {
	this.SetOn().SetPrecedingComments(this.Comment())
}

type PreviousTokenStreamChange struct {
	setOn    *scanner.Token
	previous *scanner.Token
}

func (this *PreviousTokenStreamChange) initPreviousTokenStreamChange(rewriter *UndoableTokenStreamRewriter, setOn *scanner.Token, previous *scanner.Token) {
	this.setOn = setOn
	this.previous = nonNull(setOn.Previous)
	rewriter.changes = append(rewriter.changes, this)
	this.SetOn().Previous = previous
}

func NewPreviousTokenStreamChange(rewriter *UndoableTokenStreamRewriter, setOn *scanner.Token, previous *scanner.Token) *PreviousTokenStreamChange {
	this := &PreviousTokenStreamChange{}
	this.initPreviousTokenStreamChange(rewriter, setOn, previous)
	return this
}

func (this *PreviousTokenStreamChange) SetOn() *scanner.Token { return this.setOn }

func (this *PreviousTokenStreamChange) Previous() *scanner.Token { return this.previous }

func (this *PreviousTokenStreamChange) Undo() {
	this.SetOn().Previous = this.Previous()
}

type UndoableTokenStreamRewriter struct {
	tokenStreamRewriterBase
	changes []TokenStreamChange
}

func (this *UndoableTokenStreamRewriter) initUndoableTokenStreamRewriter() {
	this.tokenStreamRewriterBase.initTokenStreamRewriterBase()
	this.changes = []TokenStreamChange{}
}

func NewUndoableTokenStreamRewriter() *UndoableTokenStreamRewriter {
	this := &UndoableTokenStreamRewriter{}
	this.initUndoableTokenStreamRewriter()
	this.selfTokenStreamRewriter = this
	return this
}

func (this *UndoableTokenStreamRewriter) Undo() {
	for i := len(this.changes) - 1; i >= 0; i-- {
		var change TokenStreamChange = this.changes[i]
		change.Undo()
	}
	this.changes = this.changes[:0]
}

func (this *UndoableTokenStreamRewriter) setEndGroup(setOn *scanner.Token, endGroup *scanner.Token) {
	NewEndGroupTokenStreamChange(this, setOn, endGroup)
}

func (this *UndoableTokenStreamRewriter) setNext(setOn *scanner.Token, nextToken *scanner.Token) *scanner.Token {
	return NewNextTokenStreamChange(this, setOn, nextToken).NextToken()
}

func (this *UndoableTokenStreamRewriter) setOffset(setOn *scanner.Token, offset int) {
	NewOffsetTokenStreamChange(this, setOn, offset)
}

func (this *UndoableTokenStreamRewriter) setPrecedingComments(setOn *scanner.Token, comment *scanner.Token) {
	NewPrecedingCommentsTokenStreamChange(this, setOn, comment)
}

func (this *UndoableTokenStreamRewriter) setPrevious(setOn *scanner.Token, previous *scanner.Token) {
	NewPreviousTokenStreamChange(this, setOn, previous)
}

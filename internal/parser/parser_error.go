// Port of parser_error.dart.

package parser

import (
	"strconv"

	"github.com/codenameakshay/dartgo/internal/parser/diag"
	"github.com/codenameakshay/dartgo/internal/scanner"
)

type ParserError struct {
	// BeginOffset is the character offset from the beginning of the file where this error starts.
	BeginOffset int
	// EndOffset is the character offset from the beginning of the file where this error ends.
	EndOffset int
	Message   *diag.Message
}

func NewParserError(beginOffset, endOffset int, message *diag.Message) *ParserError {
	return &ParserError{BeginOffset: beginOffset, EndOffset: endOffset, Message: message}
}

func NewParserErrorFromTokens(begin, end *scanner.Token, message *diag.Message) *ParserError {
	return NewParserError(begin.CharOffset(), end.CharOffset()+end.CharCount(), message)
}

func (e *ParserError) String() string {
	correction := "null"
	if e.Message.CorrectionMessage != "" {
		correction = e.Message.CorrectionMessage
	}
	return "@" + strconv.Itoa(e.BeginOffset) + ": " + e.Message.ProblemMessage + "\n" + correction
}

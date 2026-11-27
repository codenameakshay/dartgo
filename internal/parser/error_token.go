package parser

import (
	"github.com/codenameakshay/dartgo/internal/parser/diag"
	"github.com/codenameakshay/dartgo/internal/scanner"
)

// AssertionMessage is ErrorToken.assertionMessage.
func AssertionMessage(t *scanner.Token) *diag.Message {
	code := t.ErrorCode().Name
	switch code {
	case "Encoding":
		return diag.Encoding
	case "NonAsciiIdentifier":
		c, _ := t.Character()
		return diag.NonAsciiIdentifier.WithArguments(string(rune(c)), c)
	case "NonAsciiWhitespace":
		c, _ := t.Character()
		return diag.NonAsciiWhitespace.WithArguments(c)
	case "AsciiControlCharacter":
		c, _ := t.Character()
		return diag.AsciiControlCharacter.WithArguments(c)
	case "UnsupportedOperator":
		return diag.UnsupportedOperator.WithArguments(t.OperatorToken())
	case "UnterminatedString":
		start, _ := t.Start()
		return diag.UnterminatedString.WithArguments(scanner.CloseQuoteFor(start), start)
	case "UnmatchedToken":
		return diag.UnmatchedToken.WithArguments(scanner.CloseBraceFor(t.Begin().Lexeme()), t.Begin())
	case "ExpectedHexDigit":
		return diag.ExpectedHexDigit
	case "MissingExponent":
		return diag.MissingExponent
	case "UnterminatedComment":
		return diag.UnterminatedComment
	case "UnexpectedSeparatorInNumber":
		return diag.UnexpectedSeparatorInNumber
	case "UnexpectedDollarInString":
		return diag.UnexpectedDollarInString
	}
	panic("unknown error token code " + code)
}

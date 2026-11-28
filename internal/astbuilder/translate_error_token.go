package astbuilder

import (
	"github.com/codenameakshay/dartgo/internal/diagnostic"
	"github.com/codenameakshay/dartgo/internal/parser/diag"
	"github.com/codenameakshay/dartgo/internal/scanner"
)

// translateErrorToken reports the analyzer diagnostic for an error token.
// Port of translate_error_token.dart.
func translateErrorToken(token *scanner.Token, reportError func(*diagnostic.Located)) {
	charOffset := token.CharOffset()
	endOffset, ok := token.EndOffset()
	if !ok {
		endOffset = charOffset
	}
	makeError := func(l diagnostic.Locatable) {
		if isAtEnd(token, charOffset) {
			charOffset--
		}
		reportError(l.AtOffset(1, charOffset))
	}
	code := diag.Code{Name: token.ErrorCode().Name}
	pseudo, hasPseudo := code.PseudoSharedCode()
	if hasPseudo {
		switch pseudo {
		case diag.PseudoSharedCodeEncoding:
			reportError(diagnostic.Encoding.AtOffset(1, charOffset))
			return
		case diag.PseudoSharedCodeUnterminatedStringLiteral:
			reportError(diagnostic.UnterminatedStringLiteral.AtOffset(1, endOffset-1))
			return
		case diag.PseudoSharedCodeUnterminatedMultiLineComment:
			reportError(diagnostic.UnterminatedMultiLineComment.AtOffset(1, endOffset-1))
			return
		case diag.PseudoSharedCodeMissingDigit:
			charOffset = endOffset - 1
			makeError(diagnostic.MissingDigit.AtOffset(0, 0))
			return
		case diag.PseudoSharedCodeMissingHexDigit:
			charOffset = endOffset - 1
			makeError(diagnostic.MissingHexDigit.AtOffset(0, 0))
			return
		case diag.PseudoSharedCodeIllegalCharacter:
			c, _ := token.Character()
			makeError(diagnostic.IllegalCharacter.WithArguments()(c))
			return
		case diag.PseudoSharedCodeUnexpectedSeparatorInNumber:
			makeError(diagnostic.UnexpectedSeparatorInNumber.AtOffset(0, 0))
			return
		case diag.PseudoSharedCodeUnsupportedOperator:
			makeError(diagnostic.UnsupportedOperator.WithArguments()(token.OperatorToken().Lexeme()))
			return
		}
	}
	switch token.ErrorCode().Name {
	case "UnmatchedToken":
		begin := token.Begin()
		charOffset = begin.EndToken.CharOffset()
		typ := begin.Type
		switch {
		case typ == scanner.TokenTypeOpenCurlyBracket || typ == scanner.TokenTypeStringInterpolationExpression:
			makeError(diagnostic.ExpectedToken.WithArguments()("}"))
			return
		case typ == scanner.TokenTypeOpenSquareBracket:
			makeError(diagnostic.ExpectedToken.WithArguments()("]"))
			return
		case typ == scanner.TokenTypeOpenParen:
			makeError(diagnostic.ExpectedToken.WithArguments()(")"))
			return
		case typ == scanner.TokenTypeLt:
			makeError(diagnostic.ExpectedToken.WithArguments()(">"))
			return
		}
	case "UnexpectedDollarInString":
		makeError(diagnostic.MissingIdentifier.AtOffset(0, 0))
		return
	}
	panic("UnimplementedError: " + token.ErrorCode().Name)
}

func isAtEnd(token *scanner.Token, charOffset int) bool {
	for {
		token = token.Next
		if token.IsEOF() {
			return token.CharOffset() == charOffset
		}
		if token.Kind() != scanner.BAD_INPUT_TOKEN {
			return false
		}
	}
}

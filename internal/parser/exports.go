package parser

import (
	"github.com/codenameakshay/dartgo/internal/parser/diag"
	"github.com/codenameakshay/dartgo/internal/scanner"
)

// Exported forms of the helpers the parser keeps private, for the AST builder.

func Optional(value string, token *scanner.Token) bool { return optional(value, token) }

func LengthForToken(token *scanner.Token) int { return lengthForToken(token) }

func LengthOfSpan(begin, end *scanner.Token) int { return lengthOfSpan(begin, end) }

func IsLetter(c int) bool { return isLetter(c) }

func IsLetterOrDigit(c int) bool { return isLetterOrDigit(c) }

func IsWhitespace(c int) bool { return isWhitespace(c) }

func IsDigit(c int) bool { return isDigit(c) }

func GetExperimentNotEnabledMessage(flag ExperimentalFlag) *diag.Message {
	return getExperimentNotEnabledMessage(flag)
}

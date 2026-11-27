// Port of parser.dart: the error-collecting entry point.

package parser

import (
	"github.com/codenameakshay/dartgo/internal/parser/diag"
	"github.com/codenameakshay/dartgo/internal/scanner"
)

// ErrorCollectingListener records the recoverable errors of a parse.
type ErrorCollectingListener struct {
	NopListener
	RecoverableErrors []*ParserError
}

func (l *ErrorCollectingListener) HandleRecoverableError(message *diag.Message, startToken, endToken *scanner.Token) {
	// TODO(danrubel): Ignore this error until we deprecate `native` support.
	if message == diag.NativeClauseShouldBeAnnotation {
		return
	}
	l.RecoverableErrors = append(l.RecoverableErrors, NewParserErrorFromTokens(startToken, endToken, message))
}

// Parse parses tokens and returns the recoverable errors.
func Parse(tokens *scanner.Token, experimentalFeatures ExperimentalFeatures, useImplicitCreationExpression bool) []*ParserError {
	listener := &ErrorCollectingListener{}
	NewParser(listener, experimentalFeatures, useImplicitCreationExpression).ParseUnit(tokens)
	return listener.RecoverableErrors
}

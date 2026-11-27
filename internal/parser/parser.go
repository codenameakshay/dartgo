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

func (l *ErrorCollectingListener) HandleErrorToken(token *scanner.Token) {
	l.HandleRecoverableError(AssertionMessage(token), token, token)
}

func (l *ErrorCollectingListener) HandleExperimentNotEnabled(flag ExperimentalFlag, startToken, endToken *scanner.Token) {
	l.HandleRecoverableError(getExperimentNotEnabledMessage(flag), startToken, endToken)
}

func (l *ErrorCollectingListener) HandleUnescapeError(message *diag.Message, location *scanner.Token, offset, length int) {
	l.HandleRecoverableError(message, location, location)
}

func (l *ErrorCollectingListener) HandleInvalidStatement(token *scanner.Token, message *diag.Message) {
	l.HandleRecoverableError(message, token, token)
}

// Parse parses tokens and returns the recoverable errors.
func Parse(tokens *scanner.Token, experimentalFeatures ExperimentalFeatures, useImplicitCreationExpression bool) []*ParserError {
	listener := &ErrorCollectingListener{}
	NewParser(listener, experimentalFeatures, useImplicitCreationExpression).ParseUnit(tokens)
	return listener.RecoverableErrors
}

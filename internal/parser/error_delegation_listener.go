// Port of error_delegation_listener.dart.

package parser

import (
	"github.com/codenameakshay/dartgo/internal/parser/diag"
	"github.com/codenameakshay/dartgo/internal/scanner"
)

// ErrorDelegationListener forwards recoverable errors to Delegate and ignores
// all other events.
type ErrorDelegationListener struct {
	NopListener
	Delegate Listener
}

func NewErrorDelegationListener(delegate Listener) *ErrorDelegationListener {
	return &ErrorDelegationListener{Delegate: delegate}
}

func (l *ErrorDelegationListener) HandleRecoverableError(message *diag.Message, startToken, endToken *scanner.Token) {
	l.Delegate.HandleRecoverableError(message, startToken, endToken)
}

func (l *ErrorDelegationListener) HandleErrorToken(token *scanner.Token) {
	l.HandleRecoverableError(AssertionMessage(token), token, token)
}

func (l *ErrorDelegationListener) HandleExperimentNotEnabled(flag ExperimentalFlag, startToken, endToken *scanner.Token) {
	l.HandleRecoverableError(getExperimentNotEnabledMessage(flag), startToken, endToken)
}

func (l *ErrorDelegationListener) HandleUnescapeError(message *diag.Message, location *scanner.Token, offset, length int) {
	l.HandleRecoverableError(message, location, location)
}

func (l *ErrorDelegationListener) HandleInvalidStatement(token *scanner.Token, message *diag.Message) {
	l.HandleRecoverableError(message, token, token)
}

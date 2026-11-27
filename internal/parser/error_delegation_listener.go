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

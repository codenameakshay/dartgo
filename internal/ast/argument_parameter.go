package ast

import "github.com/codenameakshay/dartgo/internal/model"

// ArgumentCorrespondingParameter is Argument.correspondingParameter: an expression's
// ExpressionImpl.correspondingParameter, a named argument's parameter from its argument list.
func ArgumentCorrespondingParameter(a Argument) model.InternalFormalParameterElement {
	if e, ok := a.(Expression); ok {
		return CorrespondingParameter(e)
	}
	if p, ok := a.Parent().(*ArgumentList); ok {
		return p.staticParameterFor(a)
	}
	return nil
}

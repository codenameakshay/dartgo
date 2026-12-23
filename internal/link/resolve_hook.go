package link

import (
	"github.com/codenameakshay/dartgo/internal/ast"
	. "github.com/codenameakshay/dartgo/internal/model"
	"github.com/codenameakshay/dartgo/internal/resolve"
)

// The resolver builds the default types of a generic function expression's
// type parameters with summary2's DefaultTypesBuilder, which lives here.
func init() {
	resolve.NewDefaultTypesBuilder = func(getTypeParameterNode func(FragmentImpl) ast.Node) resolve.DefaultTypesBuilder {
		return NewDefaultTypesBuilder(getTypeParameterNode)
	}
}

// setDefaultType leaves the default type of a linked type parameter alone when resolution
// builds the default types of a function a second time (internal/resolve/shared_writes.go).
func setDefaultType(element TypeParameterElementImpl, value TypeImpl) {
	if !KeepsLinked(element, func() bool { return SameType(element.DefaultType(), value) }) {
		element.SetDefaultType(value)
	}
}

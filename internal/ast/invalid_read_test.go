package ast

import (
	"github.com/codenameakshay/dartgo/internal/model"
	"testing"
)

func TestInvalidReadPreservesRecovery(t *testing.T) {
	node := NewSimpleIdentifier(nil)
	node.SetElement(model.DynamicElementImpl_instance)
	node.SetStaticType(model.InvalidTypeImpl_instance)
	node.SetInvalidRead(true)
	if !node.InvalidRead() || node.Element() != model.DynamicElementImpl_instance || node.StaticType() != model.InvalidTypeImpl_instance {
		t.Fatal("invalid read lost its recovery element or type")
	}
	node.SetInvalidRead(false)
	if node.InvalidRead() {
		t.Fatal("invalid read marker was not cleared")
	}
}

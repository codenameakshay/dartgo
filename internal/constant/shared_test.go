package constant

import (
	"testing"

	. "github.com/codenameakshay/dartgo/internal/model"
)

type nonConstConstructor struct{ ConstructorElement }

func (*nonConstConstructor) IsConst() bool { return false }

func TestProbedConstructorIsConstOnlyForItsProber(t *testing.T) {
	c := &nonConstConstructor{}
	TemporaryConstConstructorElements.Set(c, GoroutineID())
	defer TemporaryConstConstructorElements.m.Delete(c)
	if !_Collector_isConstConstructorElement(c) {
		t.Error("the prober must see a const constructor")
	}
	other := make(chan bool)
	go func() { other <- _Collector_isConstConstructorElement(c) }()
	if <-other {
		t.Error("a library analyzed at the same time sees a const constructor")
	}
}

func TestWrappingAStateLeavesItAlone(t *testing.T) {
	state := NewGenericState(rtNewOrderedMap[string, CDartObjectImpl](), nil, false)
	first := NewDartObjectImpl_(nil, DynamicTypeImpl_instance, DynamicTypeImpl_instance, state, nil)
	NewDartObjectImpl_forVariable(first, nil)
	if state._object() != first {
		t.Error("the state of a shared constant was written to")
	}
}

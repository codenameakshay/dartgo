//go:build dartgo_debug

package model

import (
	"fmt"
	"runtime"
	"strings"
)

func rtMarkFrozen(LibraryElementImpl) {}

// rtAssertMutable panics when a setter writes to what the linker made after its library was
// frozen. Other goroutines read it without a lock then. Constant values are stored atomically.
func rtAssertMutable(o any) {
	var e ElementImpl
	switch o := o.(type) {
	case ElementImpl:
		e = o
	case FragmentImpl:
		lib, _ := libraryOrNil(o.Element()).(*libraryElementImplObj)
		if lib == nil || !lib.frozenF.Load() || o.Id() >= lib.frozenBelow {
			return
		}
		panic(fmt.Sprintf("model: setter called on %T of the frozen library %v", o, lib.Uri()))
	default:
		return
	}
	if libraryOrNil(e) == nil || !IsLinked(e) {
		return
	}
	pc, _, _, _ := runtime.Caller(1)
	if name := runtime.FuncForPC(pc).Name(); strings.HasSuffix(name, ".SetEvaluationResult") || strings.HasSuffix(name, ".SetIsConstantEvaluated") || strings.HasSuffix(name, ".SetIsCycleFree") {
		return
	}
	panic(fmt.Sprintf("model: setter called on %T of the frozen library %v", o, e.Library().Uri()))
}

func libraryOrNil(e Element) (lib LibraryElement) {
	defer func() {
		if recover() != nil {
			lib = nil
		}
	}()
	return e.Library()
}

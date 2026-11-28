//go:build dartgo_debug

package model

import (
	"fmt"
	"sync"
)

var rtFrozenLibraries sync.Map

func rtMarkFrozen(library LibraryElementImpl) { rtFrozenLibraries.Store(library, struct{}{}) }

func rtAssertMutable(o any) {
	e, ok := o.(Element)
	if !ok {
		return
	}
	lib := libraryOrNil(e)
	if lib == nil {
		return
	}
	if _, frozen := rtFrozenLibraries.Load(lib); frozen {
		panic(fmt.Sprintf("model: setter called on %T of the frozen library %v", o, lib.Uri()))
	}
}

func libraryOrNil(e Element) (lib LibraryElement) {
	defer func() {
		if recover() != nil {
			lib = nil
		}
	}()
	return e.Library()
}

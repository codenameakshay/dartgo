package model

import "testing"

func TestLinkedLibraryKeepsItsElements(t *testing.T) {
	x, _ := concurrencyWorld(t)
	library := x.TestLibrary()
	name := "v"
	fragment := NewTopLevelVariableFragmentImpl(&name)
	variable := NewTopLevelVariableElementImpl(library.Reference().(LibraryReference).GetOrCreateTopLevelVariable(name), fragment)
	library.AddTopLevelVariable(variable)
	alias := x.ClassElement("A").(*classElementImplObj)
	alias.f__firstFragment.(ClassFragmentImpl).SetIsMixinApplication(true)
	alias.SetSupertype(nil)
	alias.f__constructors = nil
	if IsLinked(alias) || KeepsLinked(alias, func() bool { return false }) || IsOrderSensitive(library) {
		t.Error("the library is not frozen yet")
	}
	MarkLinked(library)
	if variable.(*topLevelVariableElementImplObj).f__type == nil {
		t.Error("the first reader of the variable's type would store it")
	}
	alias.f__constructors = nil
	if alias.Constructors(); alias.f__constructors != nil {
		t.Error("a reader built the constructors again")
	}

	Freeze(library)
	if !IsLinked(alias) || !KeepsLinked(alias, func() bool { return true }) || IsOrderSensitive(library) {
		t.Error("an equal value must be left alone, and does not mark the library")
	}
	if !KeepsLinked(alias, func() bool { return false }) || !IsOrderSensitive(library) {
		t.Error("another value must be left alone, and marks the library")
	}
	late := NewClassFragmentImpl(&name)
	if late.Id() < library.(*libraryElementImplObj).frozenBelow {
		t.Error("an element made after freezing counts as linked")
	}
}

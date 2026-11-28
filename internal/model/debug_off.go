//go:build !dartgo_debug

package model

func rtAssertMutable(any) {}

func rtMarkFrozen(LibraryElementImpl) {}

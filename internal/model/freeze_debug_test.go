//go:build dartgo_debug

package model

import "testing"

func TestFrozenElementSetterPanics(t *testing.T) {
	x, _ := concurrencyWorld(t)
	c := x.ClassElement("A").(ClassElementImpl)
	c.SetIsBase(true)
	Freeze(x.TestLibrary())
	defer func() {
		if recover() == nil {
			t.Fatal("setter on a frozen element did not panic")
		}
	}()
	c.SetIsBase(false)
}

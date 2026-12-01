package model

import "testing"

func TestDisplayStringPositionalParameterNames(t *testing.T) {
	x := NewIsAssignableToTest()
	x.SetUp()
	typ := x.ParseType("void Function(int value, {String name})", nil)
	for _, tc := range []struct {
		include bool
		want    string
	}{
		{false, "void Function(int, {String name})"},
		{true, "void Function(int value, {String name})"},
	} {
		if got := typ.GetDisplayString(tc.include, false, true); got != tc.want {
			t.Errorf("include names %v: got %q, want %q", tc.include, got, tc.want)
		}
	}
}

func TestTypeOperationDepthIsGoroutineLocal(t *testing.T) {
	x := NewIsAssignableToTest()
	x.SetUp()
	ts := x.TypeSystem()
	for range TypeSystemImpl__maxTypeOperationDepth {
		ts.EnterTypeOperation()
	}
	defer func() {
		for range TypeSystemImpl__maxTypeOperationDepth {
			ts.ExitTypeOperation()
		}
	}()
	done := make(chan bool)
	go func() {
		outermost := ts.EnterTypeOperation()
		ts.ExitTypeOperation()
		done <- outermost
	}()
	if !<-done {
		t.Error("another goroutine consumed this operation's depth budget")
	}
	func() {
		defer ts.ExitTypeOperation()
		defer func() {
			if _, ok := recover().(TypeOperationDepthLimitExceeded); !ok {
				t.Error("expected depth-limit exception")
			}
		}()
		ts.EnterTypeOperation()
		t.Error("expected the recursive operation to exceed the limit")
	}()
}

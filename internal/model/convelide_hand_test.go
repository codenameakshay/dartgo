package model

import (
	"runtime"
	"testing"
)

type malformedFunctionType struct{ FunctionTypeImpl }

func (malformedFunctionType) TypeParameters() []TypeParameterElement {
	return []TypeParameterElement{nil}
}

func TestFunctionTypeEqualityChecksConvertedParameters(t *testing.T) {
	f := NewFunctionTypeImpl(nil, nil, NullabilitySuffix_none, DynamicTypeImpl_instance, nil)
	defer func() {
		if _, ok := recover().(*runtime.TypeAssertionError); !ok {
			t.Error("equality skipped the invalid type parameter when counts differed")
		}
	}()
	f.Equal(malformedFunctionType{f})
}

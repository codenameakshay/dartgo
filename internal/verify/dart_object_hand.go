package verify

import (
	"reflect"

	. "github.com/codenameakshay/dartgo/internal/model"
)

// The parts of DartObjectImpl (internal/constant) that model.DartObject does not
// declare; fixerrs.py turns o.M() into dartObjectM(o) where the compiler reports M
// missing. A value without the method (or nil) answers null.

func dartObjectType(o DartObject) TypeImpl {
	if v, ok := o.(interface{ Type() TypeImpl }); ok {
		return v.Type()
	}
	return nil
}

func dartObjectToBoolValue(o DartObject) *bool {
	if v, ok := o.(interface{ ToBoolValue() *bool }); ok {
		return v.ToBoolValue()
	}
	return nil
}

func dartObjectToIntValue(o DartObject) *int {
	if v, ok := o.(interface{ ToIntValue() *int }); ok {
		return v.ToIntValue()
	}
	return nil
}

// dartObjectToListValue is toListValue; internal/constant's list element type is its own.
func dartObjectToListValue(o DartObject) []DartObject {
	m := reflect.ValueOf(o).MethodByName("ToListValue")
	if o == nil || !m.IsValid() {
		return nil
	}
	l := m.Call(nil)[0]
	if l.IsNil() {
		return nil
	}
	out := make([]DartObject, l.Len())
	for i := range out {
		out[i], _ = l.Index(i).Interface().(DartObject)
	}
	return out
}

// dartObjectToMapValue is toMapValue as an ordered map.
func dartObjectToMapValue(o DartObject) *OrderedMap[DartObject, DartObject] {
	m := reflect.ValueOf(o).MethodByName("ToMapValue")
	if o == nil || !m.IsValid() {
		return nil
	}
	v := m.Call(nil)[0]
	if v.IsNil() {
		return nil
	}
	out := NewOrderedMap[DartObject, DartObject]()
	es := v.MethodByName("Entries").Call(nil)[0]
	for i := 0; i < es.Len(); i++ {
		e := es.Index(i)
		k, _ := e.FieldByName("Key").Interface().(DartObject)
		val, _ := e.FieldByName("Value").Interface().(DartObject)
		out.Put(k, val)
	}
	return out
}

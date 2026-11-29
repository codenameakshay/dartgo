package constant

import (
	. "github.com/codenameakshay/dartgo/internal/model"
)

// Hand port of has_invalid_type.dart and has_type_parameter_reference.dart: a
// RecursiveTypeVisitor without type alias arguments, stopping at the first match.

func HasInvalidType(type_ DartType) bool {
	return typeContains(type_, func(t DartType) bool { _, ok := t.(InvalidType); return ok })
}

func HasTypeParameterReference(type_ DartType) bool {
	return typeContains(type_, func(t DartType) bool { _, ok := t.(TypeParameterType); return ok })
}

func typeContains(t DartType, match func(DartType) bool) bool {
	if isNilNode(t) {
		return false
	}
	if match(t) {
		return true
	}
	switch t := t.(type) {
	case FunctionType:
		if typeContains(t.ReturnType(), match) {
			return true
		}
		for _, tp := range t.TypeParameters() {
			if b := tp.Bound(); !isNilNode(b) && typeContains(b, match) {
				return true
			}
		}
		for _, p := range t.FormalParameters() {
			if typeContains(p.Type(), match) {
				return true
			}
		}
	case InterfaceType:
		for _, a := range t.TypeArguments() {
			if typeContains(a, match) {
				return true
			}
		}
	case RecordType:
		for _, f := range t.PositionalFields() {
			if typeContains(f.Type(), match) {
				return true
			}
		}
		for _, f := range t.NamedFields() {
			if typeContains(f.Type(), match) {
				return true
			}
		}
	}
	return false
}

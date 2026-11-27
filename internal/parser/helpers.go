package parser

import (
	"reflect"
	"strconv"
	"strings"
)

// Helpers for the Dart idioms the mechanical port keeps as written.

func ptr[T any](v T) *T { return &v }

func strp(s string) *string { return &s }

// strEq compares two Dart String? values.
func strEq(a, b *string) bool {
	if a == nil || b == nil {
		return a == b
	}
	return *a == *b
}

// dartStr is Dart's string interpolation of a value.
func dartStr(v any) string {
	if v == nil {
		return "null"
	}
	if rv := reflect.ValueOf(v); rv.Kind() == reflect.Pointer && rv.IsNil() {
		return "null"
	}
	switch x := v.(type) {
	case string:
		return x
	case int:
		return strconv.Itoa(x)
	case bool:
		return strconv.FormatBool(x)
	case *string:
		if x == nil {
			return "null"
		}
		return *x
	case interface{ String() string }:
		return x.String()
	}
	panic("dartStr: unsupported value")
}

func dartContains[T comparable](list []T, v T) bool {
	for _, x := range list {
		if x == v {
			return true
		}
	}
	return false
}

func dartPadLeft(s string, width int, pad string) string {
	if len(s) >= width {
		return s
	}
	return strings.Repeat(pad, width-len(s)) + s
}

func dartTypeName(v any) string {
	t := reflect.TypeOf(v)
	for t.Kind() == reflect.Pointer {
		t = t.Elem()
	}
	return t.Name()
}

func dartFilled[T any](n int, v T) []T {
	l := make([]T, n)
	for i := range l {
		l[i] = v
	}
	return l
}

// ptrEq compares a Dart T? with a T.
func ptrEq[T comparable](a *T, b T) bool { return a != nil && *a == b }

func boolOr(a, b bool) bool  { return a || b }
func boolAnd(a, b bool) bool { return a && b }
func boolXor(a, b bool) bool { return a != b }

// nonNull is Dart's postfix `!`: it throws for null.
func nonNull[T comparable](v T) T {
	var zero T
	if v == zero {
		panic("Null check operator used on a null value")
	}
	return v
}

// nilSafe converts a possibly-nil pointer to an interface without making a non-nil interface of a nil pointer.
func nilSafe[I any, P comparable](p P) I {
	var zero P
	if p == zero {
		var none I
		return none
	}
	return any(p).(I)
}

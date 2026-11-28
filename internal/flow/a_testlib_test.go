package flow

import (
	"fmt"
	"reflect"
	"regexp"
	"runtime"
	"sort"
	"strings"
	"testing"
)

type matcher func(actual any) string

type testFailure struct{ msg string }

var (
	curT       *testing.T
	setUps     []func() any
	tearDowns  []func() any
	groupDepth int
)

func runDartMain(t *testing.T, main func() any) {
	curT = t
	setUps, tearDowns = nil, nil
	main()
}

func Group(name string, body func()) {
	t := curT
	su, td := setUps, tearDowns
	t.Run(name, func(t *testing.T) {
		prev := curT
		curT = t
		defer func() { curT = prev; setUps, tearDowns = su, td }()
		body()
	})
}

func SetUp(f func() any)    { setUps = append(setUps, f) }
func TearDown(f func() any) { tearDowns = append(tearDowns, f) }

func DartTest(name string, body func() any) {
	su := append([]func() any(nil), setUps...)
	td := append([]func() any(nil), tearDowns...)
	curT.Run(name, func(t *testing.T) {
		prev := curT
		curT = t
		defer func() { curT = prev }()
		defer func() {
			for _, f := range td {
				f()
			}
		}()
		defer func() {
			if r := recover(); r != nil {
				if tf, ok := r.(testFailure); ok {
					t.Fatal(tf.msg)
				}
				buf := make([]byte, 4096)
				buf = buf[:runtime.Stack(buf, false)]
				t.Fatalf("panic: %v\n%s", r, buf)
			}
		}()
		for _, f := range su {
			f()
		}
		body()
	})
}

func Fail(msg string) any { panic(testFailure{msg}) }

func fail(format string, args ...any) { panic(testFailure{fmt.Sprintf(format, args...)}) }

func Expect(actual any, m any, reason *string) {
	var mm matcher
	switch v := m.(type) {
	case matcher:
		mm = v
	case func(any) string:
		mm = v
	default:
		mm = Equals(m)
	}
	if msg := mm(actual); msg != "" {
		if reason != nil {
			msg += " (" + *reason + ")"
		}
		fail("%s", msg)
	}
}

func isNilValue(v any) bool {
	if v == nil {
		return true
	}
	rv := reflect.ValueOf(v)
	switch rv.Kind() {
	case reflect.Ptr, reflect.Interface, reflect.Map, reflect.Slice, reflect.Func:
		return rv.IsNil()
	}
	return false
}

func unwrapView(v any) any {
	switch x := v.(type) {
	case SharedTypeView:
		return x.Unwrap()
	case SharedTypeSchemaView:
		return x.Unwrap()
	}
	return v
}

func deepEq(a, b any) bool {
	a, b = unwrapView(a), unwrapView(b)
	if m, ok := b.(matcher); ok {
		return m(a) == ""
	}
	if isNilValue(a) && isNilValue(b) {
		return true
	}
	if ea, ok := a.(interface{ Equal(any) bool }); ok {
		return ea.Equal(b)
	}
	if ea, ok := a.(interface{ Equals(any) bool }); ok {
		return ea.Equals(b)
	}
	ra, rb := reflect.ValueOf(a), reflect.ValueOf(b)
	if ra.Kind() == reflect.Slice && rb.Kind() == reflect.Slice {
		if ra.Len() != rb.Len() {
			return false
		}
		for i := 0; i < ra.Len(); i++ {
			if !deepEq(ra.Index(i).Interface(), rb.Index(i).Interface()) {
				return false
			}
		}
		return true
	}
	if ra.Kind() == reflect.Map && rb.Kind() == reflect.Slice || ra.Kind() == reflect.Slice && rb.Kind() == reflect.Map {
		x, y := stringsOf(a), stringsOf(b)
		sort.Strings(x)
		sort.Strings(y)
		return reflect.DeepEqual(x, y)
	}
	if ra.Kind() == reflect.Map && rb.Kind() == reflect.Map {
		if ra.Len() != rb.Len() {
			return false
		}
		for _, k := range ra.MapKeys() {
			vb := rb.MapIndex(k)
			if !vb.IsValid() || !deepEq(ra.MapIndex(k).Interface(), vb.Interface()) {
				return false
			}
		}
		return true
	}
	if ra.Kind() == reflect.Ptr && rb.Kind() == reflect.Ptr && !ra.IsNil() && !rb.IsNil() && ra.Elem().Kind() != reflect.Struct {
		return deepEq(ra.Elem().Interface(), rb.Elem().Interface())
	}
	defer func() { recover() }()
	return a == b
}

func Equals(expected any) matcher {
	return func(actual any) string {
		if deepEq(actual, expected) {
			return ""
		}
		return fmt.Sprintf("Expected: %v\n  Actual: %v", expected, actual)
	}
}

func Same(expected any) matcher {
	return func(actual any) (msg string) {
		defer func() {
			if recover() != nil {
				msg = fmt.Sprintf("Expected the same instance as %v, got %v", expected, actual)
			}
		}()
		if isNilValue(actual) && isNilValue(expected) {
			return ""
		}
		ra, rb := reflect.ValueOf(actual), reflect.ValueOf(expected)
		if ra.Kind() == reflect.Slice && rb.Kind() == reflect.Slice {
			if ra.Len() == rb.Len() && (ra.Len() == 0 || ra.Pointer() == rb.Pointer()) {
				return ""
			}
			return fmt.Sprintf("Expected the same instance as %v, got %v", expected, actual)
		}
		if actual == expected {
			return ""
		}
		return fmt.Sprintf("Expected the same instance as %v, got %v", expected, actual)
	}
}

func IsNot(m any) matcher {
	mm, ok := m.(matcher)
	if !ok {
		mm = Equals(m)
	}
	return func(actual any) string {
		if mm(actual) == "" {
			return fmt.Sprintf("Expected a value other than the matcher's, got %v", actual)
		}
		return ""
	}
}

var IsNull matcher = func(actual any) string {
	if isNilValue(actual) {
		return ""
	}
	return fmt.Sprintf("Expected null, got %v", actual)
}

var IsNotNull matcher = func(actual any) string {
	if !isNilValue(actual) {
		return ""
	}
	return "Expected a non-null value"
}

var IsEmpty matcher = func(actual any) string {
	if reflect.ValueOf(actual).Len() == 0 {
		return ""
	}
	return fmt.Sprintf("Expected empty, got %v", actual)
}

var IsTrue matcher = Equals(true)
var IsFalse matcher = Equals(false)

func Contains(item any) matcher {
	return func(actual any) string {
		rv := reflect.ValueOf(actual)
		if s, ok := actual.(string); ok {
			if strs, ok := item.(string); ok && strings.Contains(s, strs) {
				return ""
			}
		} else if rv.Kind() == reflect.Slice {
			for i := 0; i < rv.Len(); i++ {
				if deepEq(rv.Index(i).Interface(), item) {
					return ""
				}
			}
		} else if rv.Kind() == reflect.Map {
			for _, k := range rv.MapKeys() {
				if deepEq(k.Interface(), item) {
					return ""
				}
			}
		}
		return fmt.Sprintf("Expected %v to contain %v", actual, item)
	}
}

func StartsWith(prefix string) matcher {
	return func(actual any) string {
		if s, ok := actual.(string); ok && strings.HasPrefix(s, prefix) {
			return ""
		}
		return fmt.Sprintf("Expected a string starting with %q, got %v", prefix, actual)
	}
}

func Predicate(f func(any) bool, description *string) matcher {
	return func(actual any) string {
		if f(actual) {
			return ""
		}
		d := ""
		if description != nil {
			d = *description
		}
		return fmt.Sprintf("Expected %s, got %v", d, actual)
	}
}

func UnorderedEquals(expected any) matcher {
	return func(actual any) string {
		a, b := stringsOf(actual), stringsOf(expected)
		sort.Strings(a)
		sort.Strings(b)
		if reflect.DeepEqual(a, b) {
			return ""
		}
		return fmt.Sprintf("Expected elements %v in any order, got %v", b, a)
	}
}

func stringsOf(v any) []string {
	rv := reflect.ValueOf(v)
	var out []string
	switch rv.Kind() {
	case reflect.Slice:
		for i := 0; i < rv.Len(); i++ {
			out = append(out, rtStr(rv.Index(i).Interface()))
		}
	case reflect.Map:
		for _, k := range rv.MapKeys() {
			out = append(out, rtStr(k.Interface()))
		}
	}
	return out
}

func ThrowsA(m any) matcher {
	return func(actual any) (msg string) {
		defer func() {
			if r := recover(); r != nil {
				if _, isFail := r.(testFailure); isFail {
					msg = ""
				}
				msg = ""
			}
		}()
		switch f := actual.(type) {
		case func():
			f()
		case func() any:
			f()
		default:
			return "ThrowsA needs a function"
		}
		return "Expected the call to throw"
	}
}

func greaterThan(v int) matcher {
	return func(actual any) string {
		if a, ok := actual.(int); ok && a > v {
			return ""
		}
		return fmt.Sprintf("Expected a value greater than %d, got %v", v, actual)
	}
}

func greaterThanOrEqualTo(v int) matcher {
	return func(actual any) string {
		if a, ok := actual.(int); ok && a >= v {
			return ""
		}
		return fmt.Sprintf("Expected a value >= %d, got %v", v, actual)
	}
}

func TestFlowAnalysis(t *testing.T) { runDartMain(t, Main) }

func TestFlowLink(t *testing.T) { runDartMain(t, Main_) }

func TestAssignedVariables(t *testing.T) { runDartMain(t, Main__) }

var anything matcher = func(any) string { return "" }

var ReturnsNormally matcher = func(actual any) string {
	switch f := actual.(type) {
	case func():
		f()
	case func() any:
		f()
	}
	return ""
}

type Matcher = matcher

func test(name string, body func() any) { DartTest(name, body) }

func group(name string, body func() any) { Group(name, func() { body() }) }

func wrapMatcher(v any) any {
	switch m := v.(type) {
	case matcher:
		return m
	case func(any) string:
		return matcher(m)
	}
	return Equals(v)
}

type checkSubject struct{ v any }

func check(v any) checkSubject { return checkSubject{v} }

func (c checkSubject) IdenticalTo() func(any) {
	return func(expected any) {
		if msg := Same(expected)(c.v); msg != "" {
			fail("%s", msg)
		}
	}
}

func (c checkSubject) Equals() func(any) {
	return func(expected any) {
		if msg := Equals(expected)(c.v); msg != "" {
			fail("%s", msg)
		}
	}
}

func (c checkSubject) IsEmpty() func() {
	return func() {
		if msg := IsEmpty(c.v); msg != "" {
			fail("%s", msg)
		}
	}
}

func (c checkSubject) IsNull() func() {
	return func() {
		if msg := IsNull(c.v); msg != "" {
			fail("%s", msg)
		}
	}
}

func (c checkSubject) Length() checkSubject { return checkSubject{reflect.ValueOf(c.v).Len()} }

var internTable = map[string][]Type{}

func internType[T Type](t T) T {
	var typ Type = t
	key := fmt.Sprintf("%T|%s", typ, typ.Type())
	if h, ok := any(typ).(interface{ Hash() int }); ok {
		key = fmt.Sprintf("%T|%d", typ, h.Hash())
	}
	for _, c := range internTable[key] {
		if eq, ok := any(c).(interface{ Equal(any) bool }); ok {
			if eq.Equal(typ) {
				return c.(T)
			}
		} else if fmt.Sprintf("%T", c) == fmt.Sprintf("%T", typ) {
			return c.(T)
		}
	}
	internTable[key] = append(internTable[key], typ)
	return t
}

func listHash[T any](xs []T) int { return rtHashAllOf(xs) }

func listEq[T any](a, b []T) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if !rtEquals(a[i], b[i]) {
			return false
		}
	}
	return true
}

var typeTokenRegexp = regexp.MustCompile(`[_a-zA-Z][_a-zA-Z0-9]*|\(|\)|<|>|,|\?|\*|&|\{|\}|\[|\]`)

func sublistCopy[T any](xs []T, end int) []T { return append([]T(nil), xs[:end]...) }

var identRe = regexp.MustCompile("^[_a-zA-Z][_a-zA-Z0-9]*")

type namedView interface{ Unwrap() SharedType }

func unwrapNamedView(named []Rec_F0_string_F1_SharedTypeView) []Rec_F0_string_F1_SharedType {
	out := make([]Rec_F0_string_F1_SharedType, len(named))
	for i, n := range named {
		out[i] = Rec_F0_string_F1_SharedType{F0: n.F0, F1: n.F1.Unwrap()}
	}
	return out
}

func unwrapNamedSchema(named []Rec_F0_string_F1_SharedTypeSchemaView) []Rec_F0_string_F1_SharedType {
	out := make([]Rec_F0_string_F1_SharedType, len(named))
	for i, n := range named {
		out[i] = Rec_F0_string_F1_SharedType{F0: n.F0, F1: n.F1.Unwrap()}
	}
	return out
}

func unwrapPositional[V namedView](positional []V) []SharedType {
	out := make([]SharedType, len(positional))
	for i, p := range positional {
		out[i] = p.Unwrap()
	}
	return out
}

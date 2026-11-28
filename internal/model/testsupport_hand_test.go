package model

import (
	"fmt"
	"reflect"
	"regexp"
	"runtime/debug"
	"sort"
	"strings"
	"testing"
)

// Hand-written support for the analyzer's type-system tests translated by portgen:
// the expect/matcher surface of package:test, the reflective test loader and the
// test analysis context over the mock SDK.

type Matcher struct {
	name string
	arg  any
}

var (
	IsTrue     = Matcher{name: "isTrue"}
	IsFalse    = Matcher{name: "isFalse"}
	IsNull     = Matcher{name: "isNull"}
	IsNotNull  = Matcher{name: "isNotNull"}
	IsEmpty    = Matcher{name: "isEmpty"}
	IsNotEmpty = Matcher{name: "isNotEmpty"}
)

func Equals(expected any) Matcher            { return Matcher{"equals", expected} }
func HasLength(m any) Matcher                { return Matcher{"hasLength", m} }
func Same(expected any) Matcher              { return Matcher{"same", expected} }
func UnorderedEquals(expected []any) Matcher { return Matcher{"unorderedEquals", expected} }
func IsNot(m any) Matcher                    { return Matcher{"isNot", m} }
func ThrowsA(m any) Matcher                  { return Matcher{"throwsA", m} }
func Contains(expected any) Matcher          { return Matcher{"contains", expected} }
func IsA[T any]() Matcher                    { return Matcher{"isA", func(v any) bool { _, ok := v.(T); return ok }} }

var NewTypeMatcher = func() Matcher { return Matcher{name: "isA", arg: func(any) bool { return true }} }

var Anything = Matcher{name: "anything"}

var currentT *testing.T

func Fail(message string) any {
	currentT.Helper()
	currentT.Fatalf("%s", message)
	return nil
}

func Expect(actual any, matcher any, reason *string) {
	currentT.Helper()
	m, ok := matcher.(Matcher)
	if !ok {
		m = Equals(matcher)
	}
	if m.name == "throwsA" {
		fn := reflect.ValueOf(actual)
		panicked := func() (p bool) {
			defer func() {
				if recover() != nil {
					p = true
				}
			}()
			fn.Call(nil)
			return false
		}()
		if !panicked {
			currentT.Fatalf("expected the call to throw")
		}
		return
	}
	if err := match(actual, m); err != "" {
		why := ""
		if reason != nil {
			why = " (" + *reason + ")"
		}
		currentT.Fatalf("expected %s, got %s%s", err, describe(actual), why)
	}
}

func isNilValue(v any) bool {
	if v == nil {
		return true
	}
	switch rv := reflect.ValueOf(v); rv.Kind() {
	case reflect.Pointer, reflect.Interface, reflect.Map, reflect.Slice, reflect.Func:
		return rv.IsNil()
	}
	return false
}

func describe(v any) string {
	if isNilValue(v) {
		return "null"
	}
	if s, ok := v.(interface{ GetDisplayString(bool, bool) string }); ok {
		return s.GetDisplayString(false, true)
	}
	return fmt.Sprintf("%v", v)
}

func lenOf(v any) (int, bool) {
	rv := reflect.ValueOf(v)
	switch rv.Kind() {
	case reflect.Slice, reflect.Map, reflect.String, reflect.Array:
		return rv.Len(), true
	case reflect.Pointer:
		if l, ok := v.(interface{ Len() int }); ok {
			return l.Len(), true
		}
	}
	return 0, false
}

func sameValue(a, b any) bool {
	if isNilValue(a) || isNilValue(b) {
		return isNilValue(a) && isNilValue(b)
	}
	ra, rb := reflect.ValueOf(a), reflect.ValueOf(b)
	if ra.Kind() == reflect.Pointer && rb.Kind() == reflect.Pointer {
		return ra.Pointer() == rb.Pointer()
	}
	if ra.Comparable() && rb.Comparable() {
		return a == b
	}
	return false
}

func derefBasic(v any) any {
	switch x := v.(type) {
	case *string:
		return *x
	case *int:
		return *x
	case *bool:
		return *x
	}
	return v
}

// asGoTable turns an ordered map or set into a Go map: the matcher equals compares maps and sets without their order.
func asGoTable(v any) any {
	rv := reflect.ValueOf(v)
	if rv.Kind() != reflect.Pointer {
		return v
	}
	for _, name := range []string{"ToMap", "ToSet"} {
		if m := rv.MethodByName(name); m.IsValid() {
			return m.Call(nil)[0].Interface()
		}
	}
	return v
}

func valuesEqual(a, b any) bool {
	if m, ok := b.(Matcher); ok {
		return match(a, m) == ""
	}
	if isNilValue(a) || isNilValue(b) {
		return isNilValue(a) && isNilValue(b)
	}
	a, b = derefBasic(a), derefBasic(b)
	a, b = asGoTable(a), asGoTable(b)
	if ra, rb := reflect.ValueOf(a), reflect.ValueOf(b); ra.Kind() == reflect.Map && rb.Kind() == reflect.Map {
		return reflect.DeepEqual(a, b)
	}
	if ra, rb := reflect.ValueOf(a), reflect.ValueOf(b); ra.Kind() == reflect.Slice && rb.Kind() == reflect.Slice {
		if ra.Len() != rb.Len() {
			return false
		}
		for i := 0; i < ra.Len(); i++ {
			if !valuesEqual(ra.Index(i).Interface(), rb.Index(i).Interface()) {
				return false
			}
		}
		return true
	}
	return rtEquals(a, b)
}

func match(actual any, m Matcher) string {
	switch m.name {
	case "isTrue":
		if b, ok := actual.(bool); !ok || !b {
			return "true"
		}
	case "isFalse":
		if b, ok := actual.(bool); !ok || b {
			return "false"
		}
	case "isNull":
		if !isNilValue(actual) {
			return "null"
		}
	case "isNotNull":
		if isNilValue(actual) {
			return "not null"
		}
	case "isEmpty":
		if n, ok := lenOf(actual); !ok || n != 0 {
			return "empty"
		}
	case "isNotEmpty":
		if n, ok := lenOf(actual); !ok || n == 0 {
			return "not empty"
		}
	case "equals":
		if !valuesEqual(actual, m.arg) {
			return "equal to " + describe(m.arg)
		}
	case "same":
		if !sameValue(actual, m.arg) {
			return "the same instance as " + describe(m.arg)
		}
	case "hasLength":
		n, ok := lenOf(actual)
		if !ok {
			return "a value with a length"
		}
		if inner, isM := m.arg.(Matcher); isM {
			return match(n, inner)
		}
		if n != toInt(m.arg) {
			return fmt.Sprintf("length %v", m.arg)
		}
	case "isNot":
		inner, isM := m.arg.(Matcher)
		if !isM {
			inner = Equals(m.arg)
		}
		if match(actual, inner) == "" {
			return "not " + inner.name
		}
	case "unorderedEquals":
		want := m.arg.([]any)
		got := toAnySlice(actual)
		if len(got) != len(want) {
			return fmt.Sprintf("%d elements", len(want))
		}
		used := make([]bool, len(want))
		for _, g := range got {
			found := false
			for i, w := range want {
				if !used[i] && valuesEqual(g, w) {
					used[i], found = true, true
					break
				}
			}
			if !found {
				return "the same elements in any order"
			}
		}
	case "contains":
		for _, g := range toAnySlice(actual) {
			if valuesEqual(g, m.arg) {
				return ""
			}
		}
		return "contains " + describe(m.arg)
	case "isA":
		if !m.arg.(func(any) bool)(actual) {
			return "an instance of the type"
		}
	default:
		return "supported matcher " + m.name
	}
	return ""
}

func toInt(v any) int {
	switch x := v.(type) {
	case int:
		return x
	}
	return -1
}

func toAnySlice(v any) []any {
	rv := reflect.ValueOf(v)
	if rv.Kind() != reflect.Slice {
		if m := rv.MethodByName("Items"); m.IsValid() {
			rv = m.Call(nil)[0]
		} else if rv.Kind() == reflect.Map {
			var out []any
			for _, k := range rv.MapKeys() {
				out = append(out, k.Interface())
			}
			return out
		} else {
			return nil
		}
	}
	out := make([]any, rv.Len())
	for i := range out {
		out[i] = rv.Index(i).Interface()
	}
	return out
}

type suite struct {
	file, name string
	make       func() AbstractTypeSystemTest
	marks      map[string]string
}

var suites []suite

func RegisterSuite(file, name string, make func() AbstractTypeSystemTest, marks map[string]string) {
	suites = append(suites, suite{file, name, make, marks})
}

type TestAnalysisContext interface {
	RootReference() RootReference
	AnalysisSession() AnalysisSessionImpl
	AnalysisOptions() TestAnalysisOptions
	CoreLibrary() LibraryElementImpl
	AsyncLibrary() LibraryElementImpl
	TypeProvider() TypeProviderImpl
	TypeSystem() TypeSystemImpl
	DeclaredVariables() DeclaredVariables
	SourceFactory() SourceFactory
}

type TestAnalysisOptions interface {
	StrictCasts() bool
}

type testAnalysisOptions struct{}

func (testAnalysisOptions) StrictCasts() bool { return false }

type testSource struct{ uri string }

func (s testSource) Uri() string      { return s.uri }
func (s testSource) FullName() string { return s.uri }
func (s testSource) Hash() int        { return len(s.uri) }

type testSourceFactory struct{}

func (testSourceFactory) ForUri(uri string) Source { return testSource{uri} }

type testSession struct {
	hierarchy ClassHierarchy
	inherit   InheritanceManager3
}

func (s *testSession) ClassHierarchy() ClassHierarchy          { return s.hierarchy }
func (s *testSession) InheritanceManager() InheritanceManager3 { return s.inherit }
func (s *testSession) ElementFactory() LinkedElementFactory    { return nil }

type testAnalysisContext struct {
	root     RootReference
	session  *testSession
	core     LibraryElementImpl
	async    LibraryElementImpl
	provider TypeProviderImpl
	system   TypeSystemImpl
}

func (c *testAnalysisContext) RootReference() RootReference         { return c.root }
func (c *testAnalysisContext) AnalysisSession() AnalysisSessionImpl { return c.session }
func (c *testAnalysisContext) AnalysisOptions() TestAnalysisOptions { return testAnalysisOptions{} }
func (c *testAnalysisContext) CoreLibrary() LibraryElementImpl      { return c.core }
func (c *testAnalysisContext) AsyncLibrary() LibraryElementImpl     { return c.async }
func (c *testAnalysisContext) TypeProvider() TypeProviderImpl       { return c.provider }
func (c *testAnalysisContext) TypeSystem() TypeSystemImpl           { return c.system }
func (c *testAnalysisContext) DeclaredVariables() DeclaredVariables { return nil }
func (c *testAnalysisContext) SourceFactory() SourceFactory         { return testSourceFactory{} }

func newTestAnalysisContext() TestAnalysisContext {
	c := &testAnalysisContext{root: NewRootReference()}
	c.session = &testSession{hierarchy: NewClassHierarchy(), inherit: NewInheritanceManager3()}
	sdk := NewMockSdkElements(c, c.root, c.session)
	c.core, c.async = sdk.CoreLibrary(), sdk.AsyncLibrary()
	c.provider = NewTypeProviderImpl(c.async, c.core)
	c.system = NewTypeSystemImpl(c.provider)
	for _, l := range []LibraryElementImpl{c.core, c.async} {
		l.SetTypeProvider(c.provider)
		l.SetTypeSystem(c.system)
	}
	return c
}

func (this *abstractTypeSystemTestObj) SetUp() {
	c := newTestAnalysisContext()
	this.f_analysisContext = c
	this.f__hasTestLibrary = false
	this.f_typeProvider = c.TypeProvider()
	this.f_typeSystem = c.TypeSystem()
	this.f_typeSystemOperations = NewTypeSystemOperations(this.f_typeSystem, false)
}

func TestAnalyzerTypeSystemPort(t *testing.T) {
	sort.SliceStable(suites, func(i, j int) bool {
		if suites[i].file != suites[j].file {
			return suites[i].file < suites[j].file
		}
		return suites[i].name < suites[j].name
	})
	for _, s := range suites {
		proto := s.make()
		typ := reflect.TypeOf(proto)
		var names []string
		for i := 0; i < typ.NumMethod(); i++ {
			if n := typ.Method(i).Name; strings.HasPrefix(n, "Test_") {
				names = append(names, n)
			}
		}
		for _, name := range names {
			dartName := "test_" + strings.TrimPrefix(name, "Test_")
			t.Run(s.file+"/"+s.name+"/"+dartName, func(t *testing.T) {
				if mark := s.marks[dartName]; mark != "" {
					t.Skipf("marked %s in the analyzer", mark)
				}
				currentT = t
				defer func() {
					if r := recover(); r != nil {
						if _, ok := r.(error); !ok {
							t.Errorf("panic: %v\n%s", r, shortStack())
						} else {
							t.Errorf("panic: %v\n%s", r, shortStack())
						}
					}
				}()
				inst := s.make()
				inst.SetUp()
				reflect.ValueOf(inst).MethodByName(name).Call(nil)
			})
		}
	}
}

func new_TokenStream_fromString(input string) _TokenStream {
	tokens := tokenizerRE.FindAllString(input, -1)
	return new_TokenStream_(tokens)
}

var tokenizerRE = regexp.MustCompile(`[$a-zA-Z_][$\w]*|<|>|\+|-|\*|/|%|~|&|\||\^|,|\?|\(|\)|\{|\}|\[|\]|=|;`)

func shortStack() string {
	lines := strings.Split(string(debug.Stack()), "\n")
	var out []string
	for _, l := range lines {
		if strings.Contains(l, "internal/model/") && !strings.Contains(l, "testsupport_hand_test.go") {
			out = append(out, strings.TrimSpace(l))
			if len(out) >= 6 {
				break
			}
		}
	}
	return strings.Join(out, "\n")
}

package oracleprint

import (
	"strings"
	"testing"

	. "github.com/codenameakshay/dartgo/internal/model"
)

type testSource struct{ uri string }

func (s testSource) Uri() string      { return s.uri }
func (s testSource) FullName() string { return s.uri }
func (s testSource) Hash() int        { return len(s.uri) }

type testSourceFactory struct{}

func (testSourceFactory) ForUri(uri string) Source { return testSource{uri} }

type testContext struct{}

func (testContext) DeclaredVariables() DeclaredVariables { return nil }
func (testContext) SourceFactory() SourceFactory         { return testSourceFactory{} }

type testSession struct {
	hierarchy ClassHierarchy
	inherit   InheritanceManager3
}

func (s *testSession) ClassHierarchy() ClassHierarchy          { return s.hierarchy }
func (s *testSession) InheritanceManager() InheritanceManager3 { return s.inherit }
func (s *testSession) ElementFactory() LinkedElementFactory    { return nil }

func ptr[T any](v T) *T { return &v }

type lib struct {
	root RootReference
	ref  LibraryReference
	el   LibraryElementImpl
	frag LibraryFragmentImpl
}

func newLib(uri string) *lib {
	root := NewRootReference()
	session := &testSession{hierarchy: NewClassHierarchy(), inherit: NewInheritanceManager3()}
	el := NewLibraryElementImpl(testContext{}, session, "", 0, 0, NewFeatureSet_latestLanguageVersion(nil))
	ref := root.GetOrCreateLibrary(uri)
	el.SetReference(ref)
	ref.SetElement(el)
	frag := NewLibraryFragmentImpl(el, NewLineInfo([]int{0}), testSource{uri})
	el.SetFirstFragment(frag)
	return &lib{root, ref, el, frag}
}

func (l *lib) addClass(name string, nameOffset, firstToken int) (ClassFragmentImpl, ClassElementImpl) {
	f := NewClassFragmentImpl(ptr(name))
	f.SetNameOffset(ptr(nameOffset))
	f.SetFirstTokenOffset(ptr(firstToken))
	e := NewClassElementImpl(l.ref.DeclareClass(name), f)
	l.frag.AddClass(f)
	l.el.AddClass(e)
	return f, e
}

func (l *lib) typeOf(e InterfaceElementImpl) InterfaceTypeImpl {
	return NewInterfaceTypeImpl(nil, e, NullabilitySuffix_none, nil)
}

func printLib(l *lib, cfg Config) string {
	return LibraryText(l.el, cfg)
}

const testLibraryUri = "package:test/test.dart"

func TestEmptyLibrary(t *testing.T) {
	l := newLib(testLibraryUri)
	got := printLib(l, NewConfig())
	want := "library\n  reference: <testLibrary>\n  fragments\n    #F0 <testLibraryFragment>\n      element: <testLibrary>\n"
	if got != want {
		t.Fatalf("got:\n%s\nwant:\n%s", got, want)
	}
}

func TestSubstitutionPrintsSyntheticParametersInDeclarationOrder(t *testing.T) {
	l := newLib(testLibraryUri)
	f, e := l.addClass("C", 6, 0)
	z, a := NewTypeParameterFragmentImpl(nil, ptr("Z")), NewTypeParameterFragmentImpl(nil, ptr("A"))
	NewTypeParameterElementImpl(z)
	NewTypeParameterElementImpl(a)
	f.SetTypeParameters([]TypeParameterFragmentImpl{z, a})
	c := NewConstructorFragmentImpl("new")
	f.AddConstructor(c)
	constructor := NewConstructorElementImpl(c, ptr("new"), e.Reference().(MemberContainerReference).DeclareConstructor("new"))
	substitution := Substitution_fromPairs2(e.TypeParameters(), []DartType{DynamicTypeImpl_instance, VoidTypeImpl_instance})
	var text strings.Builder
	printer := NewElementPrinter(NewElementPrinterConfiguration(), NewTreeStringSink("", &text))
	printer.WriteNamedElement2("constructor", NewSubstitutedConstructorElementImpl(constructor, substitution))
	if want := "substitution: {Z: dynamic, A: void}"; !strings.Contains(text.String(), want) {
		t.Fatalf("want %q in:\n%s", want, text.String())
	}
}

func (l *lib) addCoreClass(name string) ClassElementImpl {
	_, e := l.addClass(name, 0, 0)
	return e
}

func TestClassWithFieldAndMethod(t *testing.T) {
	l := newLib(testLibraryUri)
	cf, ce := l.addClass("A", 6, 0)
	cref := ce.Reference().(MemberContainerReference)

	ff := NewFieldFragmentImpl(ptr("f"))
	ff.SetNameOffset(ptr(18))
	ff.SetFirstTokenOffset(ptr(12))
	ff.SetIsOriginDeclaration(true)
	fe := NewFieldElementImpl(ff, cref.DeclareField("f"))
	fe.SetType(l.typeOf(ce))
	fe.SetHasEnclosingTypeParameterReference(false)
	cf.AddField(ff)
	ce.AddField(fe)

	mf := NewMethodFragmentImpl(ptr("m"))
	mf.SetNameOffset(ptr(32))
	mf.SetFirstTokenOffset(ptr(27))
	mf.SetIsOriginDeclaration(true)
	mf.SetCodeRange(27, 11)
	me := NewMethodElementImpl(mf, ptr("m"), cref.DeclareMethod("m"))
	me.SetReturnType(VoidTypeImpl_instance)
	me.SetHasEnclosingTypeParameterReference(false)
	cf.AddMethod(mf)
	ce.AddMethod(me)

	cfg := NewConfig()
	cfg.SetWithCodeRanges(true)
	got := printLib(l, cfg)
	want := `library
  reference: <testLibrary>
  fragments
    #F0 <testLibraryFragment>
      element: <testLibrary>
      classes
        #F1 class A (nameOffset:6) (firstTokenOffset:0) (offset:6)
          element: <testLibrary>::@class::A
          fields
            #F2 isOriginDeclaration f (nameOffset:18) (firstTokenOffset:12) (offset:18)
              element: <testLibrary>::@class::A::@field::f
          methods
            #F3 isOriginDeclaration m (nameOffset:32) (firstTokenOffset:27) (offset:32)
              element: <testLibrary>::@class::A::@method::m
              codeOffset: 27
              codeLength: 11
  classes
    class A
      reference: <testLibrary>::@class::A
      firstFragment: #F1
      fields
        isOriginDeclaration f
          reference: <testLibrary>::@class::A::@field::f
          firstFragment: #F2
          type: A
      methods
        isOriginDeclaration m
          reference: <testLibrary>::@class::A::@method::m
          firstFragment: #F3
          returnType: void
`
	if got != want {
		t.Fatalf("got:\n%s\nwant:\n%s", got, want)
	}
}

func TestTypedefFunctionType(t *testing.T) {
	l := newLib(testLibraryUri)
	_, ae := l.addClass("A", 6, 0)
	at := l.typeOf(ae)

	tf := NewTypeAliasFragmentImpl(ptr(17), ptr("F"))
	tf.SetNameOffset(ptr(25))
	te := NewTypeAliasElementImpl(l.ref.DeclareTypeAlias("F"), tf)
	pf := NewFormalParameterFragmentImpl(nil, ptr("x"), nil, ParameterKind_REQUIRED)
	pe := NewFormalParameterElementImpl(pf, nil)
	pe.SetType(at)
	te.SetAliasedType(NewFunctionTypeImpl(nil, []InternalFormalParameterElement{pe}, NullabilitySuffix_none, at, nil))
	l.frag.AddTypeAlias(tf)
	l.el.AddTypeAlias(te)

	got := printLib(l, NewConfig())
	for _, want := range []string{
		"      typeAliases\n        #F2 F (nameOffset:25) (firstTokenOffset:17) (offset:25)\n          element: <testLibrary>::@typeAlias::F\n",
		"  typeAliases\n    F\n      reference: <testLibrary>::@typeAlias::F\n      firstFragment: #F2\n      aliasedType: A Function(A)\n",
	} {
		if !strings.Contains(got, want) {
			t.Fatalf("missing:\n%s\nin:\n%s", want, got)
		}
	}
}

func TestExtension(t *testing.T) {
	l := newLib(testLibraryUri)
	_, ae := l.addClass("A", 6, 0)

	ef := NewExtensionFragmentImpl(ptr("E"))
	ef.SetNameOffset(ptr(21))
	ef.SetFirstTokenOffset(ptr(11))
	ee := NewExtensionElementImpl(l.ref.DeclareExtension("E"), ef)
	ee.SetExtendedType(l.typeOf(ae))
	l.frag.AddExtension(ef)
	l.el.AddExtension(ee)

	got := printLib(l, NewConfig())
	for _, want := range []string{
		"      extensions\n        #F2 extension E (nameOffset:21) (firstTokenOffset:11) (offset:21)\n          element: <testLibrary>::@extension::E\n",
		"  extensions\n    extension E\n      reference: <testLibrary>::@extension::E\n      firstFragment: #F2\n      extendedType: A\n      onDeclaration: <testLibrary>::@class::A\n",
	} {
		if !strings.Contains(got, want) {
			t.Fatalf("missing:\n%s\nin:\n%s", want, got)
		}
	}
}

func TestExportScope(t *testing.T) {
	l := newLib(testLibraryUri)
	_, ae := l.addClass("A", 6, 0)
	l.el.SetExportEntries([]ExportEntry{NewExportEntry(nil, "A", ae.Reference().(ExportableReference))})
	l.el.SetExportNamespace(NewNamespace(OrderedMapFromGo(map[string]Element{"A": ae})))

	cfg := OracleConfig()
	cfg.SetWithAllSupertypes(false)
	got := printLib(l, cfg)
	for _, want := range []string{
		"  exportEntries\n    declared <testLibrary>::@class::A\n  exportNamespace\n    A: <testLibrary>::@class::A\n",
	} {
		if !strings.Contains(got, want) {
			t.Fatalf("missing:\n%s\nin:\n%s", want, got)
		}
	}
}

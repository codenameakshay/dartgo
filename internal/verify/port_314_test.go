package verify

import (
	"strings"
	"testing"

	"github.com/codenameakshay/dartgo/internal/ast"
	"github.com/codenameakshay/dartgo/internal/astbuilder"
	"github.com/codenameakshay/dartgo/internal/diagnostic"
	"github.com/codenameakshay/dartgo/internal/features"
	"github.com/codenameakshay/dartgo/internal/model"
)

func TestDeprecatedImplicitUsageMessages(t *testing.T) {
	for _, kind := range []elementUsageKind{elementUsageExplicit, elementUsageImplicitSuper, elementUsageImplicitType} {
		for _, message := range []string{"", "Use the replacement"} {
			r := diagnostic.NewReporter()
			reporter := NewDeprecatedElementUsageReporter(r).(*deprecatedElementUsageReporterObj)
			reporter.reportUsage(model.NewSourceRange(7, 3), "A.new", &message, false, kind)
			if len(r.Diagnostics) != 1 {
				t.Fatalf("kind %d: got %d diagnostics", kind, len(r.Diagnostics))
			}
			got := r.Diagnostics[0]
			prefix := []string{"'A.new' is deprecated", "The implicitly invoked super constructor 'A.new' is deprecated", "The implicitly referenced type 'A.new' is deprecated"}[kind]
			if got.Offset != 7 || got.Length != 3 || !strings.HasPrefix(got.Message, prefix) {
				t.Errorf("kind %d: %#v", kind, got)
			}
			if message != "" && !strings.HasSuffix(got.Message, message+".") {
				t.Errorf("missing normalized details: %s", got.Message)
			}
			reporter.reportUsage(model.NewSourceRange(10, 1), "A.new", &message, true, kind)
			if len(r.Diagnostics) != 1 {
				t.Error("reported same-package deprecation")
			}
		}
	}
}

func TestLanguageVersionQuotedNumber(t *testing.T) {
	for _, tc := range []struct{ source, code string }{
		{"// @dart=\"2.0\"\nvoid f() {}", "invalid_language_version_override_number"},
		{"// @dart: 2.0\nvoid f() {}", "invalid_language_version_override_equals"},
	} {
		fs := features.Latest()
		parsed := astbuilder.ParseFile(tc.source, fs, fs, features.CurrentVersion)
		r := diagnostic.NewReporter()
		NewLanguageVersionOverrideVerifier(r).Verify(parsed.Unit)
		if len(r.Diagnostics) != 1 || r.Diagnostics[0].Code.DiagnosticCode().Unique() != tc.code {
			t.Errorf("%q: got %s %s", tc.source, r.Diagnostics[0].Code.DiagnosticCode().Name, r.Diagnostics[0].Message)
		}
	}
}

func TestConstructorUsageRangesExcludeArguments(t *testing.T) {
	const source = "class A { A.named(int x); } class B extends A { B() : super.named(42); B.other() : this(); }"
	fs := features.Latest()
	parsed := astbuilder.ParseFile(source, fs, fs, features.CurrentVersion)
	count := 0
	var walk func(ast.Node)
	walk = func(n ast.Node) {
		switch n.(type) {
		case *ast.SuperConstructorInvocation, *ast.RedirectingConstructorInvocation:
			at, kind := elementUsageRange(nil, n, n)
			start, length := entitySpan(at)
			text := source[start : start+length]
			if text != "super.named" && text != "this" {
				t.Errorf("range covers %q", text)
			}
			if kind != elementUsageExplicit {
				t.Errorf("kind %d", kind)
			}
			count++
		}
		for _, child := range ast.NamedChildEntities(n) {
			if child.Node != nil {
				walk(child.Node)
			}
		}
	}
	walk(parsed.Unit)
	if count != 2 {
		t.Fatalf("visited %d invocations", count)
	}
}

type voidResultVerifier struct {
	ErrorVerifier
	reporter *diagnostic.Reporter
}

func (v *voidResultVerifier) CheckForUseOfVoidResult(expression ASTExpression) bool {
	v.reporter.Report(diagnostic.UseOfVoidResult.At(expression))
	return true
}

func TestMapEntryReportsBothVoidResults(t *testing.T) {
	const source = "void f() {} void g() { var m = <int, int>{f(): f()}; }"
	fs := features.Latest()
	parsed := astbuilder.ParseFile(source, fs, fs, features.CurrentVersion)
	var entry *ast.MapLiteralEntry
	var walk func(ast.Node)
	walk = func(n ast.Node) {
		if e, ok := n.(*ast.MapLiteralEntry); ok {
			entry = e
			return
		}
		for _, child := range ast.NamedChildEntities(n) {
			if child.Node != nil {
				walk(child.Node)
			}
		}
	}
	walk(parsed.Unit)
	if entry == nil {
		t.Fatal("no map entry")
	}
	entry.Key().SetStaticType(model.VoidTypeImpl_instance)
	entry.Value().SetStaticType(model.VoidTypeImpl_instance)
	r := diagnostic.NewReporter()
	verifier := NewLiteralElementVerifier(nil, nil, r, &voidResultVerifier{reporter: r}, nil, nil, false, true, false, model.DynamicTypeImpl_instance, model.DynamicTypeImpl_instance)
	verifier.Verify(entry)
	if len(r.Diagnostics) != 2 {
		t.Fatalf("got %d void diagnostics, want 2", len(r.Diagnostics))
	}
	if r.Diagnostics[0].Offset != entry.Key().Offset() || r.Diagnostics[1].Offset != entry.Value().Offset() {
		t.Fatal("wrong key/value diagnostic ranges")
	}
}

func TestMultipleCombinatorsUsesLibraryFeatureSet(t *testing.T) {
	const source = "import 'a.dart' show A hide B;"
	for _, enabled := range []bool{false, true} {
		flags := []string(nil)
		if enabled {
			flags = []string{"single-combinators"}
		}
		fs := features.NewFeatureSet(features.CurrentVersion, flags)
		parsed := astbuilder.ParseFile(source, fs, fs, features.CurrentVersion)
		r := diagnostic.NewReporter()
		v := &errorVerifierObj{
			f__currentLibrary:    model.NewLibraryElementImpl(nil, nil, "test", 0, 0, model.NewFeatureSetFromSyntax(fs)),
			f_diagnosticReporter: r,
		}
		v._reportForMultipleCombinators(parsed.Unit.Directives().Slice()[0].(NamespaceDirective))
		want := 1
		if enabled {
			want = 0
		}
		if len(r.Diagnostics) != want {
			t.Fatalf("single-combinators=%v: got %d diagnostics, want %d", enabled, len(r.Diagnostics), want)
		}
		if want != 0 {
			d := r.Diagnostics[0]
			if d.Code.DiagnosticCode().Unique() != "multiple_combinators_deprecated" || source[d.Offset:d.Offset+d.Length] != "show A hide B" {
				t.Fatalf("wrong warning/range: %+v", d)
			}
		}
	}
}

func TestDeferredAnnotationInvocationIsNotConstantReference(t *testing.T) {
	for _, text := range []string{"p.c", "p.C()", "p.C.named()"} {
		src := "@" + text + " void f() {}"
		fs := features.Latest()
		parsed := astbuilder.ParseFile(src, fs, fs, features.CurrentVersion)
		annotation := parsed.Unit.Declarations().Slice()[0].Metadata().Slice()[0]
		name := "p"
		prefix := model.NewPrefixElementImpl(model.NewPrefixFragmentImpl(nil, true, &name, nil), "p")
		annotation.Name().(*ast.PrefixedIdentifier).Prefix().SetElement(prefix)
		r := diagnostic.NewReporter()
		v := &errorVerifierObj{f_diagnosticReporter: r}
		v._checkForInvalidAnnotationFromDeferredLibrary(annotation)
		want := 0
		if text == "p.c" {
			want = 1
		}
		if len(r.Diagnostics) != want {
			t.Errorf("%s: got %d reference diagnostics, want %d", text, len(r.Diagnostics), want)
		}
	}
}

type mixinIndexVerifier struct {
	ErrorVerifier
	indices []int
}

func (*mixinIndexVerifier) _checkForExtendsOrImplementsDisallowedClass(ASTNamedType) bool {
	return false
}
func (*mixinIndexVerifier) _checkForExtendsOrImplementsDeferredClass(ASTNamedType, model.LocatableDiagnostic) bool {
	return false
}
func (v *mixinIndexVerifier) _checkForMixinSuperclassConstraints(index int, _ NamedTypeImpl) bool {
	v.indices = append(v.indices, index)
	return false
}
func (*mixinIndexVerifier) _checkForMixinSuperInvokedMembers(int, ASTNamedType, model.InterfaceElement, model.InterfaceType) bool {
	return false
}

type mixinIndexType struct {
	model.InterfaceTypeImpl
	element model.MixinElementImpl
	valid   bool
}

func (t *mixinIndexType) Element() model.Element      { return t.element }
func (t *mixinIndexType) IsValidSuperinterface() bool { return t.valid }

func TestMixinConstraintsUseAugmentationFragmentIndex(t *testing.T) {
	fs := features.Latest()
	parsed := astbuilder.ParseFile("class C with M, Bad, N {}", fs, fs, features.CurrentVersion)
	with := parsed.Unit.Declarations().Slice()[0].(*ast.ClassDeclaration).WithClause()
	name := "M"
	mixin := model.NewMixinElementImpl(model.NewLibraryReference_("test:").GetOrCreateMixin(name), model.NewMixinFragmentImpl(&name))
	for i, node := range with.MixinTypes().Slice() {
		node.SetType(&mixinIndexType{element: mixin, valid: i != 1})
	}
	fragment := model.NewClassFragmentImpl(&name)
	fragment.SetWithClauseMixinStartIndex(4)
	base := &errorVerifierObj{}
	v := &mixinIndexVerifier{ErrorVerifier: base}
	base.self = v
	base._checkForAllMixinErrorCodes(fragment, with)
	if len(v.indices) != 2 || v.indices[0] != 4 || v.indices[1] != 5 {
		t.Fatalf("mixin indices = %v, want [4 5]", v.indices)
	}
}

func TestMalformedDeclarationsWithoutFragments(t *testing.T) {
	fs := features.Latest()
	parsed := astbuilder.ParseFile("class C { C([int x]) : ; void f([int x]) => ; }", fs, fs, features.CurrentVersion)
	r := diagnostic.NewReporter()
	v := &errorVerifierObj{f_diagnosticReporter: r}
	v.self = v
	fields := &constructorFieldsVerifierObj{}
	class := parsed.Unit.Declarations().Slice()[0].(*ast.ClassDeclaration)
	for _, member := range class.Body().Members().Slice() {
		switch member := member.(type) {
		case *ast.ConstructorDeclaration:
			fields._addConstructor(r, nil, member)
			v._checkUseOfDefaultValuesInParameters(member.Parameters())
		case *ast.MethodDeclaration:
			v._checkUseOfDefaultValuesInParameters(member.Parameters())
		}
	}
}

func TestSelfRepresentingInteropExtensionTypeTerminates(t *testing.T) {
	fs := features.Latest()
	parsed := astbuilder.ParseFile("extension type A(A a) {}", fs, fs, features.CurrentVersion)
	node := parsed.Unit.Declarations().Slice()[0].(*ast.ExtensionTypeDeclaration)
	name := "A"
	fragment := model.NewExtensionTypeFragmentImpl(&name)
	element := model.NewExtensionTypeElementImpl(model.NewLibraryReference_("test:").GetOrCreateExtensionType(name), fragment)
	fieldName := "a"
	field := model.NewFieldElementImpl(model.NewFieldFragmentImpl(&fieldName), model.NewLibraryReference_("test:").GetOrCreateClass("A").GetOrCreateField(fieldName))
	field.SetType(model.NewInterfaceTypeImpl(nil, element, model.NullabilitySuffix_none, nil))
	element.SetFields([]model.FieldElementImpl{field})
	node.SetDeclaredFragment(fragment)
	if isInteropExtensionType(element) {
		t.Fatal("a representation cycle is not a JS interop type")
	}
	VerifyJsInterop(parsed.Unit, diagnostic.NewReporter())
}

func TestAugmentationSetterWithoutParameters(t *testing.T) {
	name := "foo"
	fragment := model.NewFieldFragmentImpl(&name)
	fragment.SetIsAbstract(true)
	fragment.SetHasImplicitType(true)
	getter := model.NewGetterFragmentImpl(&name)
	model.NewGetterElementImpl(model.NewLibraryReference_("test:").GetOrCreateGetter(name), getter)
	getter.SetPreviousFragment(model.NewGetterFragmentImpl(&name))
	setter := model.NewSetterFragmentImpl(&name)
	model.NewSetterElementImpl(model.NewLibraryReference_("test:").GetOrCreateSetter(name), setter)
	setter.SetPreviousFragment(model.NewSetterFragmentImpl(&name))
	fragment.SetInducedGetter(getter)
	fragment.SetInducedSetter(setter)
	(&errorVerifierObj{}).checkAugmentationVariableTypes(nil, fragment)
}

func TestRedirectCycleUsesLinkerFlag(t *testing.T) {
	fs := features.Latest()
	parsed := astbuilder.ParseFile("class C { factory C() = D; }", fs, fs, features.CurrentVersion)
	node := parsed.Unit.Declarations().Slice()[0].(*ast.ClassDeclaration).Body().Members().Slice()[0].(*ast.ConstructorDeclaration)
	name := ""
	fragment := model.NewConstructorFragmentImpl(name)
	ref := model.NewLibraryReference_("test:").GetOrCreateClass("C").GetOrCreateConstructor(name)
	element := model.NewConstructorElementImpl(fragment, &name, ref)
	r := diagnostic.NewReporter()
	v := &errorVerifierObj{f_diagnosticReporter: r}
	if v._checkForRecursiveFactoryRedirect(node, element) {
		t.Fatal("reported a cycle without linker flag")
	}
	element.SetIsInRedirectingConstructorCycle(true)
	if !v._checkForRecursiveFactoryRedirect(node, element) || len(r.Diagnostics) != 1 {
		t.Fatal("did not report linker-recorded cycle")
	}
}

func TestIndexAssignmentRetainsReadUsage(t *testing.T) {
	for _, operator := range []string{"+=", "??="} {
		fs := features.Latest()
		parsed := astbuilder.ParseFile("void f() { a[0] "+operator+" 1; }", fs, fs, features.CurrentVersion)
		var assignment *ast.AssignmentExpression
		var walk func(ast.Node)
		walk = func(node ast.Node) {
			if n, ok := node.(*ast.AssignmentExpression); ok {
				assignment = n
			}
			for _, child := range ast.NamedChildEntities(node) {
				if child.Node != nil {
					walk(child.Node)
				}
			}
		}
		walk(parsed.Unit)
		name := "[]"
		ref := model.NewLibraryReference_("test:").GetOrCreateExtension("E").GetOrCreateMethod(name)
		read := model.NewMethodElementImpl(model.NewMethodFragmentImpl(&name), &name, ref)
		assignment.SetReadElement(read)
		visitor := NewGatherUsedLocalElementsVisitor(nil)
		assignment.Accept(visitor)
		if _, ok := visitor.UsedElements().Members()[read]; !ok {
			t.Errorf("%s lost the index read operator usage", operator)
		}
	}
}

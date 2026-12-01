package link

import (
	"strings"
	"testing"

	"github.com/codenameakshay/dartgo/internal/ast"
	"github.com/codenameakshay/dartgo/internal/astbuilder"
	"github.com/codenameakshay/dartgo/internal/features"
	. "github.com/codenameakshay/dartgo/internal/model"
)

func TestPort314DuplicateParts(t *testing.T) {
	for _, sources := range []map[string]string{
		{"a.dart": "part 'b.dart'; part 'b.dart';", "b.dart": "part of 'a.dart'; class B {}"},
		{"a.dart": "part 'b.dart'; part './b.dart';", "b.dart": "part of 'a.dart'; class B {}"},
	} {
		g := projectFromSources(t, sources, "a.dart")
		res, err := LinkProject(g, parseLink)
		if err != nil {
			t.Fatal(err)
		}
		for uri, lib := range res.Libraries {
			if !strings.HasSuffix(uri, "/a.dart") {
				continue
			}
			if got := len(lib.Classes()); got != 1 {
				t.Errorf("classes = %d, want 1", got)
			}
			parts := lib.FirstFragment().(LibraryFragmentImpl).Parts()
			if len(parts) != 2 {
				t.Fatalf("parts = %d, want 2", len(parts))
			}
			if _, ok := parts[1].Uri().(DirectiveUriWithUnit); ok {
				t.Error("duplicate part contributed a fragment")
			}
			if _, ok := parts[1].Uri().(DirectiveUriWithSource); !ok {
				t.Error("duplicate part lost its source")
			}
		}
	}
}

func TestPort314RedirectingConstructorCycles(t *testing.T) {
	g := projectFromSources(t, map[string]string{"a.dart": `class A {
  const A() : this.b();
  const A.b() : this.c();
  const A.c() : this.b();
  const A.end();
 }`}, "a.dart")
	res, err := LinkProject(g, parseLink)
	if err != nil {
		t.Fatal(err)
	}
	for uri, lib := range res.Libraries {
		if !strings.HasSuffix(uri, "/a.dart") {
			continue
		}
		for _, c := range lib.Classes()[0].Constructors() {
			want := *c.Name() == "b" || *c.Name() == "c"
			if got := c.(ConstructorElementImpl).IsInRedirectingConstructorCycle(); got != want {
				t.Errorf("%s: cycle = %v, want %v", *c.Name(), got, want)
			}
		}
	}
}

func TestPort314PrimaryConstructorRanges(t *testing.T) {
	for _, source := range []string{"class A(int x) {}", "class A.named(int x) { this {} }"} {
		fs := features.Latest()
		unit := astbuilder.ParseFile(source, fs, fs, features.CurrentVersion).Unit
		node := unit.Declarations().At(0).(*ast.ClassDeclaration)
		primary := node.NamePart().(*ast.PrimaryConstructorDeclaration)
		var body *ast.PrimaryConstructorBody
		for _, member := range node.Body().Members().Slice() {
			if b, ok := member.(*ast.PrimaryConstructorBody); ok {
				body = b
			}
		}
		fragment := NewConstructorFragmentImpl("new")
		applyPrimaryConstructor(fragment, primary, body)
		header := fragment.PrimaryHeaderCodeRange()
		start := strings.Index(source, "(")
		if primary.ConstructorName() != nil {
			start = primary.ConstructorName().Offset()
		}
		if header == nil {
			t.Fatal("missing primary header range")
		}
		if header.Offset() != start || header.End() != primary.End() {
			t.Errorf("header = %v, want %d..%d", header, start, primary.End())
		}
		if body == nil {
			if fragment.PrimaryBodyCodeRange() != nil {
				t.Error("unexpected body range")
			}
		} else if r := fragment.PrimaryBodyCodeRange(); r == nil || r.Offset() != body.Offset() || r.Length() != body.Length() {
			t.Error("wrong body range")
		}
	}
}

func TestPort314InferenceIgnoresAugmentationInitializer(t *testing.T) {
	g := projectFromSources(t, map[string]string{"a.dart": "var x; augment var x = 1;"}, "a.dart")
	for _, cycle := range g.Cycles {
		for _, file := range cycle.Libraries {
			file.Features = features.NewFeatureSet(features.CurrentVersion, []string{"augmentations"})
		}
	}
	res, err := LinkProject(g, parseLink)
	if err != nil {
		t.Fatal(err)
	}
	for uri, lib := range res.Libraries {
		if !strings.HasSuffix(uri, "/a.dart") {
			continue
		}
		variable := lib.TopLevelVariables()[0].(TopLevelVariableElementImpl)
		if len(variable.Fragments()) != 2 {
			t.Fatal("augmentation did not link")
		}
		if got := variable.Type(); got != DynamicTypeImpl_instance {
			t.Errorf("type = %v, want dynamic", got)
		}
		if variable.IsTypeInferredFromInitializer() {
			t.Error("inferred from augmentation initializer")
		}
	}
}

func TestPort314OverrideInferenceFlag(t *testing.T) {
	g := projectFromSources(t, map[string]string{"a.dart": `abstract class A {
  int get x;
  set y(String value);
 }
 class B extends A {
  var x;
  var y;
 }`}, "a.dart")
	res, err := LinkProject(g, parseLink)
	if err != nil {
		t.Fatal(err)
	}
	for uri, lib := range res.Libraries {
		if !strings.HasSuffix(uri, "/a.dart") {
			continue
		}
		for _, field := range lib.Classes()[1].Fields() {
			if !field.(FieldElementImpl).IsTypeInferredFromOverride() {
				t.Errorf("%s not inferred from override", *field.Name())
			}
		}
	}
}

func TestPort314OrphanPartCycle(t *testing.T) {
	g := projectFromSources(t, map[string]string{
		"a.dart": "part of 'b.dart'; part 'b.dart'; class A {}",
		"b.dart": "part of 'a.dart'; part 'a.dart'; class B {}",
	}, "a.dart")
	res, err := LinkProject(g, parseLink)
	if err != nil {
		t.Fatal(err)
	}
	for uri, lib := range res.Libraries {
		if !strings.HasSuffix(uri, "/a.dart") {
			continue
		}
		seen := map[string]bool{}
		for _, class := range lib.Classes() {
			name := *class.Name()
			if seen[name] {
				t.Errorf("duplicate class %s from part cycle", name)
			}
			seen[name] = true
		}
	}
}

func TestPort314ConstantInitializerAlreadyInferred(t *testing.T) {
	fs := features.Latest()
	unit := astbuilder.ParseFile("const x = 1; const replacement = 2;", fs, fs, features.CurrentVersion).Unit
	node := unit.Declarations().At(0).(*ast.TopLevelVariableDeclaration).Variables().Variables().At(0)
	replacement := unit.Declarations().At(1).(*ast.TopLevelVariableDeclaration).Variables().Variables().At(0).Initializer()
	fragment := NewTopLevelVariableFragmentImpl(rtPtr("x"))
	refs := NewLibraryReferenceBuilder(NewLibraryReference_("file:///test.dart"))
	element := NewTopLevelVariableElementImpl(refs.DeclareTopLevelVariable(rtPtr("x")), fragment)
	element.SetIsTypeInferredFromInitializer(true)
	fragment.SetConstantInitializer(node.Initializer())
	cached := element.ConstantInitializerData()
	node.SetInitializer(replacement)
	linker := &linkerObj{f__fragmentNodes: map[FragmentImpl]ASTAstNode{fragment: node}}
	// No scope is needed: inference has already resolved the initializer.
	resolveConstantVariable(linker, nil, element)
	if fragment.ConstantInitializer() != replacement {
		t.Error("rewritten initializer was not retained")
	}
	if got := element.ConstantInitializerData(); got == cached || got.Expression() != replacement {
		t.Error("cached initializer was not reset")
	}
}

func TestPort314MixinAugmentationStartIndex(t *testing.T) {
	g := projectFromSources(t, map[string]string{"a.dart": "mixin M {} mixin N {} class A with M {} augment class A with N {}"}, "a.dart")
	for _, cycle := range g.Cycles {
		for _, file := range cycle.Libraries {
			file.Features = features.NewFeatureSet(features.CurrentVersion, []string{"augmentations"})
		}
	}
	res, err := LinkProject(g, parseLink)
	if err != nil {
		t.Fatal(err)
	}
	for uri, lib := range res.Libraries {
		if !strings.HasSuffix(uri, "/a.dart") {
			continue
		}
		class := lib.Classes()[0]
		if got := len(class.Mixins()); got != 2 {
			t.Fatalf("mixins = %d, want 2", got)
		}
		fragments := class.Fragments()
		if len(fragments) != 2 {
			t.Fatal("augmentation did not link")
		}
		for i, fragment := range fragments {
			if got := fragment.(InterfaceFragmentImpl).WithClauseMixinStartIndex(); got != i {
				t.Errorf("fragment %d start = %d", i, got)
			}
		}
	}
}

func TestPort314LinkedFeatureSet(t *testing.T) {
	for _, enabled := range []bool{false, true} {
		g := projectFromSources(t, map[string]string{"a.dart": "class A {}"}, "a.dart")
		if enabled {
			for _, cycle := range g.Cycles {
				for _, file := range cycle.Libraries {
					file.Features = features.NewFeatureSet(features.CurrentVersion, []string{"promotion-chain-intersection-join", "receiver-type-inference", "single-combinators", "augmentations"})
				}
			}
		}
		res, err := LinkProject(g, parseLink)
		if err != nil {
			t.Fatal(err)
		}
		for uri, lib := range res.Libraries {
			if !strings.HasSuffix(uri, "/a.dart") {
				continue
			}
			for _, feature := range []Feature{Feature_promotion_chain_intersection_join, Feature_receiver_type_inference, Feature_single_combinators, Feature_getter_setter_error, Feature_augmentations} {
				if got, want := lib.FeatureSet().IsEnabled(feature), enabled || feature == Feature_getter_setter_error; got != want {
					t.Errorf("feature %v enabled = %v, want %v", feature, got, want)
				}
			}
		}
	}
}

func TestPort314DifferentGetterAndSetterTypes(t *testing.T) {
	for _, tt := range []struct {
		name, getter, setter, field string
		wantError                   bool
	}{
		{"different", "int", "String", "var", true},
		{"same", "int", "int", "var", false},
		{"final", "int", "String", "final", false},
		{"explicit", "int", "String", "Object", false},
	} {
		t.Run(tt.name, func(t *testing.T) {
			source := "abstract class A { " + tt.getter + " get x; set x(" + tt.setter + " value); } class B implements A { " + tt.field + " x; }"
			g := projectFromSources(t, map[string]string{"a.dart": source}, "a.dart")
			res, err := LinkProject(g, parseLink)
			if err != nil {
				t.Fatal(err)
			}
			for uri, lib := range res.Libraries {
				if !strings.HasSuffix(uri, "/a.dart") {
					continue
				}
				field := lib.Classes()[1].Fields()[0].(FieldElementImpl)
				inferenceError, ok := field.TypeInferenceError().(TopLevelInferenceErrorDifferentGetterAndSetterTypes)
				if ok != tt.wantError {
					t.Fatalf("inference error = %v, want different types = %v", field.TypeInferenceError(), tt.wantError)
				}
				if ok && (inferenceError.GetterType() != tt.getter || inferenceError.SetterType() != tt.setter) {
					t.Errorf("inference error types = %s, %s", inferenceError.GetterType(), inferenceError.SetterType())
				}
			}
		})
	}
}

func TestPort314RedirectingFactoryCycles(t *testing.T) {
	g := projectFromSources(t, map[string]string{"a.dart": `abstract class A<T> {
  factory A() = A<T>.b;
  factory A.b() = B<T>;
  factory A.end() = C<T>;
}
class B<T> implements A<T> { factory B() = A<T>.b; }
class C<T> implements A<T> { C(); }`}, "a.dart")
	res, err := LinkProject(g, parseLink)
	if err != nil {
		t.Fatal(err)
	}
	for uri, lib := range res.Libraries {
		if !strings.HasSuffix(uri, "/a.dart") {
			continue
		}
		for _, cls := range lib.Classes() {
			for _, c := range cls.Constructors() {
				want := *cls.Name() == "B" || (*cls.Name() == "A" && *c.Name() == "b")
				if got := c.(ConstructorElementImpl).IsInRedirectingConstructorCycle(); got != want {
					t.Errorf("%s.%s: cycle = %v, want %v", *cls.Name(), *c.Name(), got, want)
				}
			}
		}
	}
}

func TestPort314RedirectingCycleKinds(t *testing.T) {
	for _, source := range []string{
		`class E { E.self() : this.self(); E.a() : this.b(); E.b() : this.a(); E.tail() : this.a(); E.end(); }`,
		`enum E { v.end(); const E.self() : this.self(); const E.a() : this.b(); const E.b() : this.a(); const E.tail() : this.a(); const E.end(); }`,
		`extension type E(int x) { E.self() : this.self(); E.a() : this.b(); E.b() : this.a(); E.tail() : this.a(); E.end() : this(0); }`,
		`class E { factory E.self() = E.self; factory E.a() = E.b; factory E.b() = E.a; factory E.tail() = E.a; E.end(); }`,
	} {
		g := projectFromSources(t, map[string]string{"a.dart": source}, "a.dart")
		res, err := LinkProject(g, parseLink)
		if err != nil {
			t.Fatal(err)
		}
		for uri, lib := range res.Libraries {
			if !strings.HasSuffix(uri, "/a.dart") {
				continue
			}
			for _, instance := range instanceElementsOf(lib) {
				for _, c := range instance.(InterfaceElementImpl).Constructors() {
					want := *c.Name() == "self" || *c.Name() == "a" || *c.Name() == "b"
					if got := c.(ConstructorElementImpl).IsInRedirectingConstructorCycle(); got != want {
						t.Errorf("%s in %s: cycle = %v, want %v", *c.Name(), source, got, want)
					}
				}
			}
		}
	}
}

func TestPort314AugmentedParameterOrigins(t *testing.T) {
	for _, source := range []string{
		"class A { A({int n1 = 0}); augment A(int p1) {} }",
		"class A({var int n1 = 0}) {} augment class A { augment A(int p1); }",
	} {
		t.Run(source, func(t *testing.T) {
			g := projectFromSources(t, map[string]string{
				"a.dart":                source,
				"analysis_options.yaml": "analyzer:\n  enable-experiment:\n    - augmentations\n",
			}, "a.dart")
			result, err := LinkProject(g, parseLink)
			if err != nil {
				t.Fatal(err)
			}
			for uri, lib := range result.Libraries {
				if !strings.HasSuffix(uri, "/a.dart") {
					continue
				}
				for _, field := range lib.Classes()[0].Fields() {
					if !field.IsOriginDeclaringFormalParameter() {
						continue
					}
					parameter := field.DeclaringFormalParameter()
					if parameter == nil || parameter.Field() != field {
						t.Fatal("declaring parameter lost its field")
					}
				}
				constructor := lib.Classes()[0].Constructors()[0]
				parameters := constructor.(ExecutableElementImpl).FormalParametersIncludingRecovery()
				if len(parameters) != 2 {
					t.Fatalf("parameters = %d, want 2", len(parameters))
				}
				for _, p := range parameters {
					for _, f := range p.Fragments() {
						fragment := f.(FormalParameterFragmentImpl)
						if fragment.IsOriginDeclaration() {
							if fragment.IsOriginOtherFragmentOfEnclosing() {
								t.Fatal("origin marked synthetic")
							}
							if *fragment.Name() == "n1" && fragment.ConstantInitializer() == nil {
								t.Fatal("original named parameter lost default")
							}
						} else if !fragment.IsOriginOtherFragmentOfEnclosing() {
							t.Fatal("synthetic parameter lost origin marker")
						}
					}
				}
			}
		})
	}
}

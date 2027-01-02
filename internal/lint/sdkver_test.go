package lint

import (
	"fmt"
	"strings"
	"testing"

	"github.com/codenameakshay/dartgo/internal/ast"
	"github.com/codenameakshay/dartgo/internal/astbuilder"
	"github.com/codenameakshay/dartgo/internal/diagnostic"
	"github.com/codenameakshay/dartgo/internal/features"
	"github.com/codenameakshay/dartgo/internal/libanalyzer"
	"github.com/codenameakshay/dartgo/internal/libgraph"
	"github.com/codenameakshay/dartgo/internal/model"
	"github.com/codenameakshay/dartgo/internal/project"
	"github.com/codenameakshay/dartgo/internal/sdkver"
)

type sdkverTestCase struct {
	name    string
	rule    string
	oldVer  string
	newVer  string
	source  string
	langVer *features.Version
	setup   func(u *ast.CompilationUnit, lib *libanalyzer.Library)
	wantOld string
	wantNew string
}

func formatLintDiags(ds []*diagnostic.Diagnostic) string {
	parts := make([]string, len(ds))
	for i, d := range ds {
		parts[i] = fmt.Sprintf("%s@%d:%d", d.Code.Unique(), d.Offset, d.Length)
	}
	return strings.Join(parts, ",")
}

type testSource struct{ uri string }

func (s testSource) Uri() string      { return s.uri }
func (s testSource) FullName() string { return s.uri }
func (s testSource) Hash() int        { return len(s.uri) }

type testSession struct {
	inherit   model.InheritanceManager3
	hierarchy model.ClassHierarchy
}

func (s *testSession) ClassHierarchy() model.ClassHierarchy          { return s.hierarchy }
func (s *testSession) InheritanceManager() model.InheritanceManager3 { return s.inherit }
func (s *testSession) ElementFactory() model.LinkedElementFactory    { return nil }

type testBodyContext struct{}

func (testBodyContext) MayCompleteNormally() bool { return true }

func makeTestLibrary(name string) (model.LibraryElementImpl, model.LibraryFragmentImpl) {
	lib := model.NewLibraryElementImpl(nil, &testSession{
		inherit:   model.NewInheritanceManager3(),
		hierarchy: model.NewClassHierarchy(),
	}, name, 0, len(name), nil)
	frag := model.NewLibraryFragmentImpl(lib, nil, testSource{name})
	lib.SetFirstFragment(frag)
	return lib, frag
}

func makeClassIn(lib model.LibraryElementImpl, frag model.LibraryFragmentImpl, name string) (model.ClassElementImpl, model.ClassFragmentImpl) {
	n := name
	cf := model.NewClassFragmentImpl(&n)
	cf.SetEnclosingFragment(frag)
	libRef := model.NewRootReference().GetOrCreateLibrary(*lib.Name())
	ce := model.NewClassElementImpl(libRef.DeclareClass(name), cf)
	return ce, cf
}

func makeMinimalTypeLib() (model.LibraryElementImpl, model.TypeProviderImpl, model.TypeSystemImpl) {
	coreLib, coreFrag := makeTestLibrary("dart.core")
	asyncLib, asyncFrag := makeTestLibrary("dart.async")
	coreNames := []string{
		"Object", "Null", "bool", "int", "double", "num", "String",
		"Symbol", "Type", "List", "Set", "Map", "Iterable", "Function",
		"Record", "Enum", "Deprecated", "Error", "Exception",
	}
	var coreClasses []model.ClassElementImpl
	var coreFrags []model.ClassFragmentImpl
	for _, name := range coreNames {
		ce, cf := makeClassIn(coreLib, coreFrag, name)
		coreClasses = append(coreClasses, ce)
		coreFrags = append(coreFrags, cf)
	}
	coreFrag.SetClasses(coreFrags)
	coreLib.SetClasses(coreClasses)

	asyncNames := []string{"Future", "FutureOr", "Stream", "StreamSubscription"}
	var asyncClasses []model.ClassElementImpl
	var asyncFrags []model.ClassFragmentImpl
	for _, name := range asyncNames {
		ce, cf := makeClassIn(asyncLib, asyncFrag, name)
		asyncClasses = append(asyncClasses, ce)
		asyncFrags = append(asyncFrags, cf)
	}
	asyncFrag.SetClasses(asyncFrags)
	asyncLib.SetClasses(asyncClasses)

	tp := model.NewTypeProviderImpl(asyncLib, coreLib)
	ts := model.NewTypeSystemImpl(tp)
	for _, l := range []model.LibraryElementImpl{coreLib, asyncLib} {
		l.SetTypeProvider(tp)
		l.SetTypeSystem(ts)
	}
	testLib, _ := makeTestLibrary("test")
	testLib.SetTypeProvider(tp)
	testLib.SetTypeSystem(ts)
	return testLib, tp, ts
}

func runLintWithSDK(t *testing.T, ver, rule, source string, langVer *features.Version, setup func(*ast.CompilationUnit, *libanalyzer.Library)) string {
	t.Helper()
	prev := sdkver.String()
	t.Cleanup(func() { sdkver.Set(prev) })
	sdkver.Set(ver)

	v := features.Version{Major: 3, Minor: 14}
	set := features.Latest()
	if langVer != nil {
		v = *langVer
		set = features.NewFeatureSet(v, nil)
	}
	parsed := astbuilder.ParseFile(source, set, set, v)
	f := &libanalyzer.File{
		Path:     "/pkg/lib/test.dart",
		Content:  source,
		Unit:     parsed.Unit,
		Reporter: diagnostic.NewReporter(),
		State:    &libgraph.File{Path: "/pkg/lib/test.dart", Exists: true, Package: &project.WSPackage{Root: "/pkg", Name: "pkg"}},
	}
	lib := &libanalyzer.Library{
		Files:   []*libanalyzer.File{f},
		Options: testOptions{rules: []string{rule}},
		Data:    map[string]any{},
	}
	if setup != nil {
		setup(parsed.Unit, lib)
	}
	run(lib)
	return formatLintDiags(f.Reporter.Diagnostics)
}

func TestLintRuleSDKVersionGates(t *testing.T) {
	strPtr := func(s string) *string { return &s }
	makeMethod := func(name string, static bool) (model.MethodElementImpl, model.MethodFragmentImpl) {
		mf := model.NewMethodFragmentImpl(strPtr(name))
		mf.SetIsStatic(static)
		clsRef := model.NewRootReference().GetOrCreateLibrary("test").DeclareClass("A")
		me := model.NewMethodElementImpl(mf, strPtr(name), clsRef.DeclareMethod(name))
		return me, mf
	}
	makeParam := func(name string, typ model.TypeImpl, required, named bool) (model.FormalParameterElementImpl, model.FormalParameterFragmentImpl) {
		kind := model.ParameterKind_REQUIRED
		if named && required {
			kind = model.ParameterKind_NAMED_REQUIRED
		} else if named {
			kind = model.ParameterKind_NAMED
		}
		pf := model.NewFormalParameterFragmentImpl(nil, strPtr(name), nil, kind)
		pe := model.NewFormalParameterElementImpl(pf, nil)
		pe.SetType(typ)
		return pe, pf
	}
	makeDeclaringParam := func(name string, typ model.TypeImpl) (model.FieldFormalParameterElementImpl, model.FieldFormalParameterFragmentImpl) {
		ff := model.NewFieldFragmentImpl(strPtr(name))
		clsRef := model.NewRootReference().GetOrCreateLibrary("test").DeclareClass("C")
		fe := model.NewFieldElementImpl(ff, clsRef.DeclareField(name))
		fe.SetType(typ)
		pf := model.NewFieldFormalParameterFragmentImpl(nil, strPtr(name), nil, model.ParameterKind_REQUIRED, nil)
		pf.SetIsDeclaring(true)
		pe := model.NewFieldFormalParameterElementImpl(pf)
		pe.SetField(fe)
		pe.SetType(typ)
		return pe, pf
	}
	makeMetaAnnotation := func(libName, getterName string) model.ElementAnnotationImpl {
		mLib, mFrag := makeTestLibrary(libName)
		gf := model.NewGetterFragmentImpl(strPtr(getterName))
		gf.SetEnclosingFragment(mFrag)
		libRef := model.NewRootReference().GetOrCreateLibrary(libName)
		ge := model.NewGetterElementImpl(libRef.DeclareGetter(getterName), gf)
		_ = mLib
		annUnit := astbuilder.ParseFile("@"+getterName+" class _ {}", features.Latest(), features.Latest(), features.Version{Major: 3, Minor: 14}).Unit
		var annNode *ast.Annotation
		ast.Walk(annUnit, func(n ast.Node) bool {
			if a, ok := n.(*ast.Annotation); ok && annNode == nil {
				annNode = a
			}
			return true
		})
		annNode.SetElement(ge)
		ann := model.NewElementAnnotationImpl(mFrag, annNode)
		return ann
	}
	makeCtor := func(owner model.InterfaceElementImpl, name string, isConst bool) (model.ConstructorElementImpl, model.ConstructorFragmentImpl) {
		cf := model.NewConstructorFragmentImpl(name)
		cf.SetIsConst(isConst)
		cf.SetEnclosingFragment(owner.FirstFragment().(model.InstanceFragmentImpl))
		clsRef := model.NewRootReference().GetOrCreateLibrary("test").DeclareClass(owner.DisplayName())
		ce := model.NewConstructorElementImpl(cf, strPtr(name), clsRef.DeclareConstructor(name))
		return ce, cf
	}

	cases := []sdkverTestCase{
		{
			name:    "eol_at_end_of_file_missing",
			rule:    "eol_at_end_of_file",
			oldVer:  "3.12.2",
			newVer:  "3.13.0",
			source:  "void f() {}",
			wantOld: "eol_at_end_of_file@11:1",
			wantNew: "eol_at_end_of_file_missing@11:1",
		},
		{
			name:    "eol_at_end_of_file_too_many",
			rule:    "eol_at_end_of_file",
			oldVer:  "3.12.2",
			newVer:  "3.13.0",
			source:  "void f() {}\n\n",
			wantOld: "eol_at_end_of_file@11:1",
			wantNew: "eol_at_end_of_file_too_many@11:1",
		},
		{
			name:    "unintended_html_in_doc_comment_multiline",
			rule:    "unintended_html_in_doc_comment",
			oldVer:  "3.13.7",
			newVer:  "3.14.0",
			source:  "/**\n *     List<int>\n */\nclass C {}",
			wantOld: "unintended_html_in_doc_comment@15:5",
			wantNew: "",
		},
		{
			name:    "directives_ordering_part_of_doc_imports",
			rule:    "directives_ordering",
			oldVer:  "3.13.7",
			newVer:  "3.14.0",
			source:  "/// @docImport 'package:a/a.dart';\n/// @docImport 'dart:core';\npart of 'main.dart';\n",
			wantOld: "",
			wantNew: "directives_ordering_dart@43:19",
		},
		{
			name:    "prefer_if_elements_to_conditional_expressions_if_element",
			rule:    "prefer_if_elements_to_conditional_expressions",
			oldVer:  "3.12.2",
			newVer:  "3.13.0",
			source:  "var x = [if (true) true ? 1 : 2];",
			wantOld: "",
			wantNew: "prefer_if_elements_to_conditional_expressions@19:12",
		},
		{
			name:    "avoid_final_parameters_top_level",
			rule:    "avoid_final_parameters",
			oldVer:  "3.11.1",
			newVer:  "3.12.0",
			source:  "void f(final int x) {}",
			langVer: &features.Version{Major: 3, Minor: 11},
			wantOld: "avoid_final_parameters@7:11",
			wantNew: "avoid_final_parameters@7:5",
		},
		{
			name:    "avoid_final_parameters_ctor_range",
			rule:    "avoid_final_parameters",
			oldVer:  "3.11.1",
			newVer:  "3.12.0",
			source:  "class A { A(final int x); }",
			langVer: &features.Version{Major: 3, Minor: 11},
			wantOld: "avoid_final_parameters@12:11",
			wantNew: "avoid_final_parameters@12:5",
		},
		{
			name:    "avoid_final_parameters_field_formal",
			rule:    "avoid_final_parameters",
			oldVer:  "3.12.2",
			newVer:  "3.13.0",
			source:  "class A { int x; A(final this.x); }",
			langVer: &features.Version{Major: 3, Minor: 11},
			wantOld: "avoid_final_parameters@19:5",
			wantNew: "",
		},
		{
			name:    "avoid_shadowing_type_parameters_function_expression",
			rule:    "avoid_shadowing_type_parameters",
			oldVer:  "3.12.2",
			newVer:  "3.13.0",
			source:  "void f<T>() { var g = <T>() {}; }",
			wantOld: "",
			wantNew: "avoid_shadowing_type_parameters@23:1",
		},
		{
			name:    "sort_constructors_first_primary_body",
			rule:    "sort_constructors_first",
			oldVer:  "3.11.1",
			newVer:  "3.12.0",
			source:  "class C() { void m() {} this; }",
			wantOld: "",
			wantNew: "sort_constructors_first@24:4",
		},
		{
			name:    "sort_constructors_first_range",
			rule:    "sort_constructors_first",
			oldVer:  "3.11.1",
			newVer:  "3.12.0",
			source:  "class C { void m() {} C.a(); }",
			wantOld: "sort_constructors_first@22:1",
			wantNew: "sort_constructors_first@22:3",
		},
		{
			name:    "sort_unnamed_constructors_first_new_head",
			rule:    "sort_unnamed_constructors_first",
			oldVer:  "3.11.1",
			newVer:  "3.12.0",
			source:  "class C { C.a(); new(); }",
			wantOld: "",
			wantNew: "sort_unnamed_constructors_first@17:3",
		},
		{
			name:    "empty_constructor_bodies_primary",
			rule:    "empty_constructor_bodies",
			oldVer:  "3.11.1",
			newVer:  "3.12.0",
			source:  "class C() { this {} }",
			wantOld: "",
			wantNew: "empty_constructor_bodies@17:2",
		},
		{
			name:    "slash_for_doc_comments_primary_body",
			rule:    "slash_for_doc_comments",
			oldVer:  "3.11.1",
			newVer:  "3.12.0",
			source:  "class C() { /** doc */ this; }",
			wantOld: "",
			wantNew: "slash_for_doc_comments@12:10",
		},
		{
			name:    "use_function_type_syntax_for_parameters_field_formal",
			rule:    "use_function_type_syntax_for_parameters",
			oldVer:  "3.12.2",
			newVer:  "3.13.0",
			source:  "class A { Function x; A(int this.x()); }",
			wantOld: "",
			wantNew: "use_function_type_syntax_for_parameters@24:12",
		},
		{
			name:   "avoid_annotating_with_dynamic_default_value",
			rule:   "avoid_annotating_with_dynamic",
			oldVer: "3.12.2",
			newVer: "3.13.0",
			source: "void f([dynamic x = 1]) {}",
			setup: func(u *ast.CompilationUnit, _ *libanalyzer.Library) {
				ast.Walk(u, func(n ast.Node) bool {
					if nt, ok := n.(*ast.NamedType); ok {
						nt.SetType(model.DynamicTypeImpl_instance)
					}
					return true
				})
			},
			wantOld: "avoid_annotating_with_dynamic@8:9",
			wantNew: "avoid_annotating_with_dynamic@8:13",
		},
		{
			name:   "strict_top_level_inference_index_eq",
			rule:   "strict_top_level_inference",
			oldVer: "3.12.2",
			newVer: "3.13.0",
			source: "class A { operator []=(int i, int v) {} }",
			setup: func(u *ast.CompilationUnit, _ *libanalyzer.Library) {
				lib, frag := makeTestLibrary("test")
				_, cf := makeClassIn(lib, frag, "A")
				_, mf := makeMethod("[]=", false)
				mf.SetEnclosingFragment(cf)
				ast.Walk(u, func(n ast.Node) bool {
					switch n := n.(type) {
					case *ast.ClassDeclaration:
						n.SetDeclaredFragment(cf)
					case *ast.MethodDeclaration:
						n.SetDeclaredFragment(mf)
					}
					return true
				})
			},
			wantOld: "strict_top_level_inference_add_type@19:3",
			wantNew: "",
		},
		{
			name:    "type_annotate_public_apis_index_eq",
			rule:    "type_annotate_public_apis",
			oldVer:  "3.12.2",
			newVer:  "3.13.0",
			source:  "class A { operator []=(int i, int v) {} }",
			wantOld: "type_annotate_public_apis@19:3",
			wantNew: "",
		},
		{
			name:   "avoid_classes_with_only_static_members_range",
			rule:   "avoid_classes_with_only_static_members",
			oldVer: "3.11.1",
			newVer: "3.12.0",
			source: "class A { static void f() {} }",
			setup: func(u *ast.CompilationUnit, _ *libanalyzer.Library) {
				lib, frag := makeTestLibrary("test")
				ce, cf := makeClassIn(lib, frag, "A")
				me, _ := makeMethod("f", true)
				ce.SetMethods([]model.MethodElementImpl{me})
				ast.Walk(u, func(n ast.Node) bool {
					if c, ok := n.(*ast.ClassDeclaration); ok {
						c.SetDeclaredFragment(cf)
					}
					return true
				})
			},
			wantOld: "avoid_classes_with_only_static_members@0:30",
			wantNew: "avoid_classes_with_only_static_members@6:1",
		},
		{
			name:   "avoid_positional_boolean_parameters_single",
			rule:   "avoid_positional_boolean_parameters",
			oldVer: "3.13.7",
			newVer: "3.14.0",
			source: "void f(bool a) {}",
			setup: func(u *ast.CompilationUnit, _ *libanalyzer.Library) {
				_, tp, _ := makeMinimalTypeLib()
				ast.Walk(u, func(n ast.Node) bool {
					switch n := n.(type) {
					case *ast.FunctionDeclaration:
						ff := model.NewTopLevelFunctionFragmentImpl(strPtr("f"))
						libRef := model.NewRootReference().GetOrCreateLibrary("test")
						model.NewTopLevelFunctionElementImpl(libRef.DeclareTopLevelFunction("f"), ff)
						n.SetDeclaredFragment(ff)
					case *ast.RegularFormalParameter:
						_, pf := makeParam("a", tp.BoolType().(model.TypeImpl), true, false)
						n.SetDeclaredFragment(pf)
					}
					return true
				})
			},
			wantOld: "avoid_positional_boolean_parameters@7:6",
			wantNew: "",
		},
		{
			name:   "use_is_even_rather_than_modulo_other_int",
			rule:   "use_is_even_rather_than_modulo",
			oldVer: "3.13.7",
			newVer: "3.14.0",
			source: "bool f(int x) => x % 2 == 3;",
			setup: func(u *ast.CompilationUnit, _ *libanalyzer.Library) {
				_, tp, _ := makeMinimalTypeLib()
				ast.Walk(u, func(n ast.Node) bool {
					if e, ok := n.(ast.Expression); ok {
						switch e.(type) {
						case *ast.SimpleIdentifier, *ast.IntegerLiteral, *ast.BinaryExpression:
							e.SetStaticType(tp.IntType().(model.TypeImpl))
						}
					}
					return true
				})
			},
			wantOld: "use_is_even_rather_than_modulo@17:10",
			wantNew: "",
		},
		{
			name:   "public_member_api_docs_empty_class_body",
			rule:   "public_member_api_docs",
			oldVer: "3.11.1",
			newVer: "3.12.0",
			source: "class C();",
			setup: func(u *ast.CompilationUnit, _ *libanalyzer.Library) {
				lib, frag := makeTestLibrary("test")
				_, cf := makeClassIn(lib, frag, "C")
				u.SetDeclaredFragment(frag)
				ast.Walk(u, func(n ast.Node) bool {
					if c, ok := n.(*ast.ClassDeclaration); ok {
						c.SetDeclaredFragment(cf)
					}
					return true
				})
			},
			wantOld: "",
			wantNew: "public_member_api_docs@6:1",
		},
		{
			name:   "public_member_api_docs_primary_declaring_param",
			rule:   "public_member_api_docs",
			oldVer: "3.13.7",
			newVer: "3.14.0",
			source: "class C(final int x) {}",
			setup: func(u *ast.CompilationUnit, _ *libanalyzer.Library) {
				lib, tp, _ := makeMinimalTypeLib()
				frag := lib.FirstFragment().(model.LibraryFragmentImpl)
				_, cf := makeClassIn(lib, frag, "C")
				_, pf := makeDeclaringParam("x", tp.IntType().(model.TypeImpl))
				u.SetDeclaredFragment(frag)
				ast.Walk(u, func(n ast.Node) bool {
					switch n := n.(type) {
					case *ast.ClassDeclaration:
						n.SetDeclaredFragment(cf)
					case *ast.RegularFormalParameter:
						n.SetDeclaredFragment(pf)
					}
					return true
				})
			},
			wantOld: "public_member_api_docs@6:1",
			wantNew: "public_member_api_docs@6:1,public_member_api_docs@18:1",
		},
		{
			name:   "prefer_final_locals_switch_expr_case",
			rule:   "prefer_final_locals",
			oldVer: "3.13.7",
			newVer: "3.14.0",
			source: "int f(int x) => switch (x) { var y => y };",
			setup: func(u *ast.CompilationUnit, _ *libanalyzer.Library) {
				ast.Walk(u, func(n ast.Node) bool {
					if v, ok := n.(*ast.DeclaredVariablePattern); ok {
						pf := model.NewBindPatternVariableFragmentImpl(nil, strPtr("y"), nil)
						model.NewBindPatternVariableElementImpl(pf)
						v.SetDeclaredFragment(pf)
					}
					return true
				})
			},
			wantOld: "prefer_final_locals@29:5",
			wantNew: "",
		},
		{
			name:   "unnecessary_async_dynamic",
			rule:   "unnecessary_async",
			oldVer: "3.12.2",
			newVer: "3.13.0",
			source: "dynamic f() async => 1;",
			setup: func(u *ast.CompilationUnit, lib *libanalyzer.Library) {
				testLib, _, _ := makeMinimalTypeLib()
				lib.Element = testLib
				ast.Walk(u, func(n ast.Node) bool {
					if fn, ok := n.(*ast.FunctionDeclaration); ok {
						ff := model.NewTopLevelFunctionFragmentImpl(strPtr("f"))
						libRef := model.NewRootReference().GetOrCreateLibrary("test")
						fe := model.NewTopLevelFunctionElementImpl(libRef.DeclareTopLevelFunction("f"), ff)
						fe.SetReturnType(model.DynamicTypeImpl_instance)
						fn.SetDeclaredFragment(ff)
						fn.FunctionExpression().Body().SetBodyContext(testBodyContext{})
					}
					return true
				})
			},
			wantOld: "",
			wantNew: "unnecessary_async@12:5",
		},
		{
			name:   "no_dynamic_casts_if_case",
			rule:   "no_dynamic_casts",
			oldVer: "3.13.7",
			newVer: "3.14.0",
			source: "void f(dynamic d) { if (d case int x) {} }",
			setup: func(u *ast.CompilationUnit, lib *libanalyzer.Library) {
				testLib, _, _ := makeMinimalTypeLib()
				lib.Element = testLib
				ast.Walk(u, func(n ast.Node) bool {
					if id, ok := n.(*ast.SimpleIdentifier); ok && id.Name() == "d" {
						id.SetStaticType(model.DynamicTypeImpl_instance)
					}
					return true
				})
			},
			wantOld: "no_dynamic_casts@24:1",
			wantNew: "",
		},
		{
			name:   "unawaited_futures_future_or",
			rule:   "unawaited_futures",
			oldVer: "3.13.7",
			newVer: "3.14.0",
			source: "void f(dynamic x) async { x; }",
			setup: func(u *ast.CompilationUnit, lib *libanalyzer.Library) {
				testLib, tp, _ := makeMinimalTypeLib()
				lib.Element = testLib
				futOr := tp.FutureOrType(tp.IntType()).(model.TypeImpl)
				ast.Walk(u, func(n ast.Node) bool {
					if id, ok := n.(*ast.SimpleIdentifier); ok && id.Name() == "x" {
						id.SetStaticType(futOr)
					}
					return true
				})
			},
			wantOld: "",
			wantNew: "unawaited_future_or@26:1",
		},
		{
			name:   "discarded_futures_future_or_code",
			rule:   "discarded_futures",
			oldVer: "3.13.7",
			newVer: "3.14.0",
			source: "void f(dynamic x) { x; }",
			setup: func(u *ast.CompilationUnit, lib *libanalyzer.Library) {
				testLib, tp, _ := makeMinimalTypeLib()
				lib.Element = testLib
				futOr := tp.FutureOrType(tp.IntType()).(model.TypeImpl)
				ast.Walk(u, func(n ast.Node) bool {
					if id, ok := n.(*ast.SimpleIdentifier); ok && id.Name() == "x" {
						id.SetStaticType(futOr)
					}
					return true
				})
			},
			wantOld: "discarded_futures@20:1",
			wantNew: "discarded_future_or@20:1",
		},
		{
			name:   "unnecessary_constructor_name_duplicate",
			rule:   "unnecessary_constructor_name",
			oldVer: "3.11.1",
			newVer: "3.12.0",
			source: "class A { A(); A.new(); }",
			setup: func(u *ast.CompilationUnit, _ *libanalyzer.Library) {
				lib, frag := makeTestLibrary("test")
				ce, _ := makeClassIn(lib, frag, "A")
				c1, cf1 := makeCtor(ce, "new", false)
				c2, cf2 := makeCtor(ce, "new", false)
				ce.SetConstructors([]model.ConstructorElementImpl{c1, c2})
				i := 0
				ast.Walk(u, func(n ast.Node) bool {
					if cd, ok := n.(*ast.ConstructorDeclaration); ok {
						if i == 0 {
							cd.SetDeclaredFragment(cf1)
						} else {
							cd.SetDeclaredFragment(cf2)
						}
						i++
					}
					return true
				})
			},
			wantOld: "unnecessary_constructor_name@17:3",
			wantNew: "",
		},
		{
			name:    "use_null_aware_elements_spread",
			rule:    "use_null_aware_elements",
			oldVer:  "3.11.1",
			newVer:  "3.12.0",
			source:  "void f(List<int>? x) { [if (x != null) ...x]; }",
			langVer: &features.Version{Major: 3, Minor: 11},
			setup: func(u *ast.CompilationUnit, _ *libanalyzer.Library) {
				pf := model.NewFormalParameterFragmentImpl(nil, strPtr("x"), nil, model.ParameterKind_REQUIRED)
				pe := model.NewFormalParameterElementImpl(pf, nil)
				ast.Walk(u, func(n ast.Node) bool {
					if id, ok := n.(*ast.SimpleIdentifier); ok && id.Name() == "x" {
						id.SetElement(pe)
					}
					return true
				})
			},
			wantOld: "",
			wantNew: "use_null_aware_elements@24:2",
		},
		{
			name:    "unnecessary_null_checks_pattern_decl",
			rule:    "unnecessary_null_checks",
			oldVer:  "3.11.1",
			newVer:  "3.12.0",
			source:  "void f(int? x) { var (a!) = x; }",
			langVer: &features.Version{Major: 3, Minor: 11},
			setup: func(u *ast.CompilationUnit, lib *libanalyzer.Library) {
				testLib, tp, ts := makeMinimalTypeLib()
				lib.Element = testLib
				intQ := ts.MakeNullable(tp.IntType().(model.TypeImpl)).(model.TypeImpl)
				ast.Walk(u, func(n ast.Node) bool {
					if np, ok := n.(*ast.NullAssertPattern); ok {
						np.SetMatchedValueType(intQ)
					}
					return true
				})
			},
			wantOld: "unnecessary_null_checks@23:1",
			wantNew: "",
		},
		{
			name:   "unnecessary_null_checks_promotable_lhs",
			rule:   "unnecessary_null_checks",
			oldVer: "3.12.2",
			newVer: "3.13.0",
			source: "void f(int? a, int? b) { a = b!; }",
			setup: func(u *ast.CompilationUnit, lib *libanalyzer.Library) {
				testLib, tp, ts := makeMinimalTypeLib()
				lib.Element = testLib
				intQ := ts.MakeNullable(tp.IntType().(model.TypeImpl)).(model.TypeImpl)
				pfa := model.NewFormalParameterFragmentImpl(nil, strPtr("a"), nil, model.ParameterKind_REQUIRED)
				pea := model.NewFormalParameterElementImpl(pfa, nil)
				pea.SetType(intQ)
				ast.Walk(u, func(n ast.Node) bool {
					switch n := n.(type) {
					case *ast.AssignmentExpression:
						n.SetWriteElement(pea)
						n.SetWriteType(intQ)
					case *ast.SimpleIdentifier:
						if n.Name() == "a" {
							n.SetElement(pea)
							n.SetStaticType(intQ)
						}
					}
					return true
				})
			},
			wantOld: "unnecessary_null_checks@30:1",
			wantNew: "",
		},
		{
			name:   "type_literal_in_constant_pattern_matched_type",
			rule:   "type_literal_in_constant_pattern",
			oldVer: "3.12.2",
			newVer: "3.13.0",
			source: "void f(Type t) { switch (t) { case int: break; } }",
			setup: func(u *ast.CompilationUnit, lib *libanalyzer.Library) {
				testLib, tp, _ := makeMinimalTypeLib()
				lib.Element = testLib
				typeT := tp.TypeType().(model.TypeImpl)
				ast.Walk(u, func(n ast.Node) bool {
					switch n := n.(type) {
					case *ast.ConstantPattern:
						n.SetMatchedValueType(typeT)
					case *ast.SimpleIdentifier:
						if n.Name() == "int" {
							n.SetStaticType(typeT)
						}
					}
					return true
				})
			},
			wantOld: "type_literal_in_constant_pattern@35:3",
			wantNew: "",
		},
		{
			name:   "invalid_runtime_check_with_js_interop_types_catch",
			rule:   "invalid_runtime_check_with_js_interop_types",
			oldVer: "3.11.1",
			newVer: "3.12.0",
			source: "void f() { try {} on JSObject catch (_) {} }",
			setup: func(u *ast.CompilationUnit, lib *libanalyzer.Library) {
				jsLib, jsFrag := makeTestLibrary("dart:js_interop")
				etf := model.NewExtensionTypeFragmentImpl(strPtr("JSObject"))
				etf.SetEnclosingFragment(jsFrag)
				libRef := model.NewRootReference().GetOrCreateLibrary("dart:js_interop")
				ete := model.NewExtensionTypeElementImpl(libRef.DeclareExtensionType("JSObject"), etf)
				_ = jsLib
				jsType := ete.ThisType().(model.TypeImpl)
				testLib, _, _ := makeMinimalTypeLib()
				lib.Element = testLib
				ast.Walk(u, func(n ast.Node) bool {
					if nt, ok := n.(*ast.NamedType); ok && nt.Name().Lexeme() == "JSObject" {
						nt.SetType(jsType)
					}
					return true
				})
			},
			wantOld: "",
			wantNew: "invalid_runtime_check_with_js_interop_types_catch_clause_js_interop_type@21:8",
		},
		{
			name:   "unrelated_type_equality_checks_null_non_nullable",
			rule:   "unrelated_type_equality_checks",
			oldVer: "3.12.2",
			newVer: "3.13.0",
			source: "bool f(int x, Null y) => x == y;",
			setup: func(u *ast.CompilationUnit, lib *libanalyzer.Library) {
				testLib, tp, _ := makeMinimalTypeLib()
				lib.Element = testLib
				ast.Walk(u, func(n ast.Node) bool {
					switch n := n.(type) {
					case *ast.BinaryExpression:
						n.SetStaticType(tp.BoolType().(model.TypeImpl))
					case *ast.SimpleIdentifier:
						if n.Name() == "x" {
							n.SetStaticType(tp.IntType().(model.TypeImpl))
						} else if n.Name() == "y" {
							n.SetStaticType(tp.NullType().(model.TypeImpl))
						}
					}
					return true
				})
			},
			wantOld: "",
			wantNew: "unrelated_type_equality_checks_in_expression@27:2",
		},
		{
			name:   "simplify_variable_pattern_object_dynamic",
			rule:   "simplify_variable_pattern",
			oldVer: "3.12.2",
			newVer: "3.13.0",
			source: "void f(dynamic d) { if (d case dynamic(x: var x)) {} }",
			setup: func(u *ast.CompilationUnit, lib *libanalyzer.Library) {
				testLib, _, _ := makeMinimalTypeLib()
				lib.Element = testLib
				ast.Walk(u, func(n ast.Node) bool {
					if nt, ok := n.(*ast.NamedType); ok {
						nt.SetType(model.DynamicTypeImpl_instance)
					}
					return true
				})
			},
			wantOld: "",
			wantNew: "simplify_variable_pattern@39:1",
		},
		{
			name:   "parameter_assignments_prefix_neg",
			rule:   "parameter_assignments",
			oldVer: "3.12.2",
			newVer: "3.13.0",
			source: "int f(int x) { x = 1; return -x; }",
			setup: func(u *ast.CompilationUnit, _ *libanalyzer.Library) {
				pf := model.NewFormalParameterFragmentImpl(nil, strPtr("x"), nil, model.ParameterKind_REQUIRED)
				pe := model.NewFormalParameterElementImpl(pf, nil)
				info := &ast.LocalVariableInfo{}
				info.AddPotentiallyMutated(pe)
				ast.Walk(u, func(n ast.Node) bool {
					switch n := n.(type) {
					case *ast.BlockFunctionBody:
						n.SetLocalVariableInfo(info)
					case *ast.RegularFormalParameter:
						n.SetDeclaredFragment(pf)
					case *ast.AssignmentExpression:
						n.SetWriteElement(pe)
					case *ast.SimpleIdentifier:
						if n.Name() == "x" {
							n.SetElement(pe)
						}
					}
					return true
				})
			},
			wantOld: "parameter_assignments@15:5,parameter_assignments@29:2",
			wantNew: "parameter_assignments@15:5",
		},
		{
			name:   "parameter_assignments_primary",
			rule:   "parameter_assignments",
			oldVer: "3.11.1",
			newVer: "3.12.0",
			source: "class C(int x) { this { x = 1; } }",
			setup: func(u *ast.CompilationUnit, _ *libanalyzer.Library) {
				pf := model.NewFormalParameterFragmentImpl(nil, strPtr("x"), nil, model.ParameterKind_REQUIRED)
				pe := model.NewFormalParameterElementImpl(pf, nil)
				info := &ast.LocalVariableInfo{}
				info.AddPotentiallyMutated(pe)
				ast.Walk(u, func(n ast.Node) bool {
					switch n := n.(type) {
					case *ast.BlockFunctionBody:
						n.SetLocalVariableInfo(info)
					case *ast.RegularFormalParameter:
						n.SetDeclaredFragment(pf)
					case *ast.AssignmentExpression:
						n.SetWriteElement(pe)
					case *ast.SimpleIdentifier:
						if n.Name() == "x" {
							n.SetElement(pe)
						}
					}
					return true
				})
			},
			wantOld: "",
			wantNew: "parameter_assignments@24:5",
		},
		{
			name:   "cascade_invocations_switch_case",
			rule:   "cascade_invocations",
			oldVer: "3.12.2",
			newVer: "3.13.0",
			source: "void f(Object o, int i) { switch (i) { case 0: o.toString(); o.toString(); } }",
			setup: func(u *ast.CompilationUnit, _ *libanalyzer.Library) {
				pf := model.NewFormalParameterFragmentImpl(nil, strPtr("o"), nil, model.ParameterKind_REQUIRED)
				pe := model.NewFormalParameterElementImpl(pf, nil)
				me, _ := makeMethod("toString", false)
				ast.Walk(u, func(n ast.Node) bool {
					if id, ok := n.(*ast.SimpleIdentifier); ok {
						if id.Name() == "o" {
							id.SetElement(pe)
						} else if id.Name() == "toString" {
							id.SetElement(me)
						}
					}
					return true
				})
			},
			wantOld: "",
			wantNew: "cascade_invocations@61:13",
		},
		{
			name:   "cascade_invocations_per_stmt",
			rule:   "cascade_invocations",
			oldVer: "3.12.2",
			newVer: "3.13.0",
			source: "void f(Object o) { o.toString(); o.toString(); o.toString(); }",
			setup: func(u *ast.CompilationUnit, _ *libanalyzer.Library) {
				pf := model.NewFormalParameterFragmentImpl(nil, strPtr("o"), nil, model.ParameterKind_REQUIRED)
				pe := model.NewFormalParameterElementImpl(pf, nil)
				me, _ := makeMethod("toString", false)
				ast.Walk(u, func(n ast.Node) bool {
					if id, ok := n.(*ast.SimpleIdentifier); ok {
						if id.Name() == "o" {
							id.SetElement(pe)
						} else if id.Name() == "toString" {
							id.SetElement(me)
						}
					}
					return true
				})
			},
			wantOld: "cascade_invocations@33:13,cascade_invocations@47:13",
			wantNew: "cascade_invocations@33:27",
		},
		{
			name:   "library_private_types_in_public_api_class_type_alias",
			rule:   "library_private_types_in_public_api",
			oldVer: "3.12.2",
			newVer: "3.13.0",
			source: "class _P {} mixin _M {} class C = _P with _M;",
			setup: func(u *ast.CompilationUnit, _ *libanalyzer.Library) {
				lib, frag := makeTestLibrary("test")
				pClass, _ := makeClassIn(lib, frag, "_P")
				u.SetDeclaredFragment(frag)
				ast.Walk(u, func(n ast.Node) bool {
					if nt, ok := n.(*ast.NamedType); ok && nt.Name().Lexeme() == "_P" {
						nt.SetElement(pClass)
						nt.SetType(pClass.ThisType().(model.TypeImpl))
					}
					return true
				})
			},
			wantOld: "library_private_types_in_public_api@34:2",
			wantNew: "",
		},
		{
			name:   "prefer_const_constructors_in_immutables_primary",
			rule:   "prefer_const_constructors_in_immutables",
			oldVer: "3.11.1",
			newVer: "3.12.0",
			source: "class C() { }",
			setup: func(u *ast.CompilationUnit, _ *libanalyzer.Library) {
				coreLib, coreFrag := makeTestLibrary("dart.core")
				obj, _ := makeClassIn(coreLib, coreFrag, "Object")
				objCtor, _ := makeCtor(obj, "new", true)
				obj.SetConstructors([]model.ConstructorElementImpl{objCtor})
				lib, frag := makeTestLibrary("test")
				ce, cf := makeClassIn(lib, frag, "C")
				ce.SetSupertype(obj.ThisType().(model.InterfaceTypeImpl))
				cf.SetMetadata(model.NewMetadataImpl([]model.ElementAnnotationImpl{
					makeMetaAnnotation("meta", "immutable"),
				}))
				_, ctorFrag := makeCtor(ce, "new", false)
				ctorFrag.SetEnclosingFragment(cf)
				ast.Walk(u, func(n ast.Node) bool {
					if p, ok := n.(*ast.PrimaryConstructorDeclaration); ok {
						p.SetDeclaredFragment(ctorFrag)
					}
					return true
				})
			},
			wantOld: "",
			wantNew: "prefer_const_constructors_in_immutables@6:1",
		},
		{
			name:   "prefer_final_fields_primary",
			rule:   "prefer_final_fields",
			oldVer: "3.11.1",
			newVer: "3.12.0",
			source: "class C(var int _x) {}",
			setup: func(u *ast.CompilationUnit, _ *libanalyzer.Library) {
				lib, tp, _ := makeMinimalTypeLib()
				frag := lib.FirstFragment().(model.LibraryFragmentImpl)
				_, cf := makeClassIn(lib, frag, "C")
				pe, pf := makeDeclaringParam("_x", tp.IntType().(model.TypeImpl))
				pe.Field().FirstFragment().(model.FieldFragmentImpl).SetEnclosingFragment(cf)
				ast.Walk(u, func(n ast.Node) bool {
					switch n := n.(type) {
					case *ast.ClassDeclaration:
						n.SetDeclaredFragment(cf)
					case *ast.RegularFormalParameter:
						n.SetDeclaredFragment(pf)
					}
					return true
				})
			},
			wantOld: "",
			wantNew: "prefer_final_fields@8:10",
		},
		{
			name:   "unnecessary_underscores_declaring_param",
			rule:   "unnecessary_underscores",
			oldVer: "3.11.1",
			newVer: "3.12.0",
			source: "class C(final int __) {}",
			setup: func(u *ast.CompilationUnit, _ *libanalyzer.Library) {
				_, tp, _ := makeMinimalTypeLib()
				_, pf := makeDeclaringParam("__", tp.IntType().(model.TypeImpl))
				ast.Walk(u, func(n ast.Node) bool {
					if p, ok := n.(*ast.RegularFormalParameter); ok {
						p.SetDeclaredFragment(pf)
					}
					return true
				})
			},
			wantOld: "unnecessary_underscores@18:2",
			wantNew: "",
		},
		{
			name:   "no_leading_underscores_for_local_identifiers_primary",
			rule:   "no_leading_underscores_for_local_identifiers",
			oldVer: "3.11.1",
			newVer: "3.12.0",
			source: "class C(final int _x) {}",
			setup: func(u *ast.CompilationUnit, _ *libanalyzer.Library) {
				_, tp, _ := makeMinimalTypeLib()
				_, pf := makeDeclaringParam("_x", tp.IntType().(model.TypeImpl))
				ast.Walk(u, func(n ast.Node) bool {
					if p, ok := n.(*ast.RegularFormalParameter); ok {
						p.SetDeclaredFragment(pf)
					}
					return true
				})
			},
			wantOld: "no_leading_underscores_for_local_identifiers@18:2",
			wantNew: "",
		},
		{
			name:   "avoid_field_initializers_in_const_classes_primary_declaring",
			rule:   "avoid_field_initializers_in_const_classes",
			oldVer: "3.13.7",
			newVer: "3.14.0",
			source: "class const C(int x) { final int y = x; }",
			setup: func(u *ast.CompilationUnit, _ *libanalyzer.Library) {
				lib, frag := makeTestLibrary("test")
				ce, cf := makeClassIn(lib, frag, "C")
				ctor, ctorFrag := makeCtor(ce, "", true)
				pf := model.NewFormalParameterFragmentImpl(nil, strPtr("x"), nil, model.ParameterKind_REQUIRED)
				pe := model.NewFormalParameterElementImpl(pf, nil)
				ctorFrag.SetFormalParameters([]model.FormalParameterFragmentImpl{pf})
				ce.SetConstructors([]model.ConstructorElementImpl{ctor})
				ast.Walk(u, func(n ast.Node) bool {
					switch n := n.(type) {
					case *ast.ClassDeclaration:
						n.SetDeclaredFragment(cf)
					case *ast.PrimaryConstructorDeclaration:
						n.SetDeclaredFragment(ctorFrag)
					case *ast.RegularFormalParameter:
						n.SetDeclaredFragment(pf)
					case *ast.SimpleIdentifier:
						if n.Name() == "x" {
							n.SetElement(pe)
						}
					}
					return true
				})
			},
			wantOld: "avoid_field_initializers_in_const_classes@33:5",
			wantNew: "",
		},
		{
			name:   "use_key_in_widget_constructors_visible_for_testing",
			rule:   "use_key_in_widget_constructors",
			oldVer: "3.12.2",
			newVer: "3.13.0",
			source: "class W { W(); }",
			setup: func(u *ast.CompilationUnit, _ *libanalyzer.Library) {
				flutterLib, flutterFrag := makeTestLibrary("package:flutter/src/widgets/framework.dart")
				widget, _ := makeClassIn(flutterLib, flutterFrag, "Widget")
				lib, frag := makeTestLibrary("test")
				ce, cf := makeClassIn(lib, frag, "W")
				ce.SetSupertype(widget.ThisType().(model.InterfaceTypeImpl))
				cf.SetMetadata(model.NewMetadataImpl([]model.ElementAnnotationImpl{
					makeMetaAnnotation("meta", "visibleForTesting"),
				}))
				ctor, ctorFrag := makeCtor(ce, "", false)
				ce.SetConstructors([]model.ConstructorElementImpl{ctor})
				ast.Walk(u, func(n ast.Node) bool {
					switch n := n.(type) {
					case *ast.ClassDeclaration:
						n.SetDeclaredFragment(cf)
					case *ast.ConstructorDeclaration:
						n.SetDeclaredFragment(ctorFrag)
					}
					return true
				})
			},
			wantOld: "use_key_in_widget_constructors@6:1,use_key_in_widget_constructors@10:1",
			wantNew: "",
		},
		{
			name:   "always_put_required_named_parameters_first_super",
			rule:   "always_put_required_named_parameters_first",
			oldVer: "3.13.7",
			newVer: "3.14.0",
			source: "class B { B({super.a, required super.b}); }",
			setup: func(u *ast.CompilationUnit, _ *libanalyzer.Library) {
				lib, frag := makeTestLibrary("test")
				superClass, _ := makeClassIn(lib, frag, "A")
				superCtor, superCtorFrag := makeCtor(superClass, "new", false)
				saF := model.NewFormalParameterFragmentImpl(nil, strPtr("a"), nil, model.ParameterKind_NAMED)
				saF.SetEnclosingFragment(superCtorFrag)
				model.NewFormalParameterElementImpl(saF, nil)
				sbF := model.NewFormalParameterFragmentImpl(nil, strPtr("b"), nil, model.ParameterKind_NAMED_REQUIRED)
				sbF.SetEnclosingFragment(superCtorFrag)
				model.NewFormalParameterElementImpl(sbF, nil)
				superCtorFrag.SetFormalParameters([]model.FormalParameterFragmentImpl{saF, sbF})
				superClass.SetConstructors([]model.ConstructorElementImpl{superCtor})
				bClass, _ := makeClassIn(lib, frag, "B")
				bCtor, bCtorFrag := makeCtor(bClass, "new", false)
				bCtor.SetSuperConstructor(superCtor)
				var bParams []model.FormalParameterFragmentImpl
				ast.Walk(u, func(n ast.Node) bool {
					if sp, ok := n.(*ast.SuperFormalParameter); ok {
						kind := model.ParameterKind_NAMED
						if sp.RequiredKeyword() != nil {
							kind = model.ParameterKind_NAMED_REQUIRED
						}
						pf := model.NewSuperFormalParameterFragmentImpl(nil, strPtr(sp.Name().Lexeme()), nil, kind)
						pf.SetEnclosingFragment(bCtorFrag)
						model.NewSuperFormalParameterElementImpl(pf)
						sp.SetDeclaredFragment(pf)
						bParams = append(bParams, pf)
					}
					return true
				})
				bCtorFrag.SetFormalParameters(bParams)
				bClass.SetConstructors([]model.ConstructorElementImpl{bCtor})
			},
			wantOld: "always_put_required_named_parameters_first@37:1",
			wantNew: "",
		},
		{
			name:   "avoid_slow_async_io_dir_exists",
			rule:   "avoid_slow_async_io",
			oldVer: "3.11.1",
			newVer: "3.12.0",
			source: "void f(Directory d) { d.exists(); }",
			setup: func(u *ast.CompilationUnit, _ *libanalyzer.Library) {
				ioLib, ioFrag := makeTestLibrary("dart.io")
				dir, _ := makeClassIn(ioLib, ioFrag, "Directory")
				ast.Walk(u, func(n ast.Node) bool {
					if id, ok := n.(*ast.SimpleIdentifier); ok && id.Name() == "d" {
						id.SetStaticType(dir.ThisType().(model.TypeImpl))
					}
					return true
				})
			},
			wantOld: "avoid_slow_async_io@22:10",
			wantNew: "",
		},
		{
			name:   "avoid_unused_constructor_parameters_primary_init",
			rule:   "avoid_unused_constructor_parameters",
			oldVer: "3.12.2",
			newVer: "3.13.0",
			source: "class C(int x) { final int y = x; }",
			setup: func(u *ast.CompilationUnit, _ *libanalyzer.Library) {
				lib, frag := makeTestLibrary("test")
				ce, _ := makeClassIn(lib, frag, "C")
				_, cf := makeCtor(ce, "new", false)
				pf := model.NewFormalParameterFragmentImpl(nil, strPtr("x"), nil, model.ParameterKind_REQUIRED)
				pe := model.NewFormalParameterElementImpl(pf, nil)
				ast.Walk(u, func(n ast.Node) bool {
					switch n := n.(type) {
					case *ast.PrimaryConstructorDeclaration:
						n.SetDeclaredFragment(cf)
					case *ast.RegularFormalParameter:
						n.SetDeclaredFragment(pf)
					case *ast.SimpleIdentifier:
						if n.Name() == "x" {
							n.SetElement(pe)
						}
					}
					return true
				})
			},
			wantOld: "avoid_unused_constructor_parameters@8:5",
			wantNew: "",
		},
		{
			name:   "prefer_asserts_in_initializer_lists_primary",
			rule:   "prefer_asserts_in_initializer_lists",
			oldVer: "3.11.1",
			newVer: "3.12.0",
			source: "class C() { this { assert(true); } }",
			setup: func(u *ast.CompilationUnit, _ *libanalyzer.Library) {
				lib, frag := makeTestLibrary("test")
				ce, _ := makeClassIn(lib, frag, "C")
				_, cf := makeCtor(ce, "new", false)
				ast.Walk(u, func(n ast.Node) bool {
					if p, ok := n.(*ast.PrimaryConstructorDeclaration); ok {
						p.SetDeclaredFragment(cf)
					}
					return true
				})
			},
			wantOld: "",
			wantNew: "prefer_asserts_in_initializer_lists@19:6",
		},
		{
			name:   "prefer_const_constructors_in_immutables_ext_type_primary",
			rule:   "prefer_const_constructors_in_immutables",
			oldVer: "3.11.1",
			newVer: "3.12.0",
			source: "extension type E.foo(int i) {}",
			setup: func(u *ast.CompilationUnit, _ *libanalyzer.Library) {
				_, frag := makeTestLibrary("test")
				etf := model.NewExtensionTypeFragmentImpl(strPtr("E"))
				etf.SetEnclosingFragment(frag)
				etf.SetMetadata(model.NewMetadataImpl([]model.ElementAnnotationImpl{
					makeMetaAnnotation("meta", "immutable"),
				}))
				libRef := model.NewRootReference().GetOrCreateLibrary("test")
				ete := model.NewExtensionTypeElementImpl(libRef.DeclareExtensionType("E"), etf)
				_, cf := makeCtor(ete, "foo", false)
				cf.SetEnclosingFragment(etf)
				ast.Walk(u, func(n ast.Node) bool {
					switch n := n.(type) {
					case *ast.ExtensionTypeDeclaration:
						n.SetDeclaredFragment(etf)
					case *ast.PrimaryConstructorDeclaration:
						n.SetDeclaredFragment(cf)
					}
					return true
				})
			},
			wantOld: "prefer_const_constructors_in_immutables@15:1",
			wantNew: "prefer_const_constructors_in_immutables@15:5",
		},
		{
			name:   "tighten_type_of_initializing_formals_primary",
			rule:   "tighten_type_of_initializing_formals",
			oldVer: "3.11.1",
			newVer: "3.12.0",
			source: "class C(int? x) { int? x; this : assert(x != null); }",
			setup: func(u *ast.CompilationUnit, lib *libanalyzer.Library) {
				testLib, tp, ts := makeMinimalTypeLib()
				lib.Element = testLib
				intQ := ts.MakeNullable(tp.IntType().(model.TypeImpl)).(model.TypeImpl)
				pf := model.NewFieldFormalParameterFragmentImpl(nil, strPtr("x"), nil, model.ParameterKind_REQUIRED, nil)
				pe := model.NewFieldFormalParameterElementImpl(pf)
				pe.SetType(intQ)
				ast.Walk(u, func(n ast.Node) bool {
					switch n := n.(type) {
					case *ast.FieldFormalParameter:
						n.SetDeclaredFragment(pf)
					case *ast.RegularFormalParameter:
						n.SetDeclaredFragment(pf)
					case *ast.SimpleIdentifier:
						if n.Name() == "x" {
							n.SetElement(pe)
							n.SetStaticType(intQ)
						}
					}
					return true
				})
			},
			wantOld: "",
			wantNew: "tighten_type_of_initializing_formals@8:6",
		},
		{
			name:   "unnecessary_null_aware_operator_on_extension_on_nullable_non_nullable",
			rule:   "unnecessary_null_aware_operator_on_extension_on_nullable",
			oldVer: "3.11.1",
			newVer: "3.12.0",
			source: "void f(int x) { x?.ext(); }",
			setup: func(u *ast.CompilationUnit, lib *libanalyzer.Library) {
				testLib, tp, ts := makeMinimalTypeLib()
				lib.Element = testLib
				extFrag := model.NewExtensionFragmentImpl(strPtr("E"))
				extFrag.SetEnclosingFragment(testLib.FirstFragment().(model.LibraryFragmentImpl))
				libRef := model.NewRootReference().GetOrCreateLibrary("test")
				extRef := libRef.DeclareExtension("E")
				extElem := model.NewExtensionElementImpl(extRef, extFrag)
				extElem.SetExtendedType(ts.MakeNullable(tp.IntType().(model.TypeImpl)).(model.TypeImpl))
				mf := model.NewMethodFragmentImpl(strPtr("ext"))
				mf.SetEnclosingFragment(extFrag)
				me := model.NewMethodElementImpl(mf, strPtr("ext"), extRef.DeclareMethod("ext"))
				ast.Walk(u, func(n ast.Node) bool {
					if id, ok := n.(*ast.SimpleIdentifier); ok {
						if id.Name() == "x" {
							id.SetStaticType(tp.IntType().(model.TypeImpl))
						} else if id.Name() == "ext" {
							id.SetElement(me)
						}
					}
					return true
				})
			},
			wantOld: "unnecessary_null_aware_operator_on_extension_on_nullable@17:2",
			wantNew: "",
		},
		{
			name:   "no_leading_underscores_for_local_identifiers_shadowed",
			rule:   "no_leading_underscores_for_local_identifiers",
			oldVer: "3.13.7",
			newVer: "3.14.0",
			source: "void f(int x) { int _x = 1; _x; }",
			setup: func(u *ast.CompilationUnit, _ *libanalyzer.Library) {
				_, frag := makeTestLibrary("test")
				vf := model.NewTopLevelVariableFragmentImpl(strPtr("x"))
				vf.SetEnclosingFragment(frag)
				ve := model.NewTopLevelVariableElementImpl(model.NewRootReference().GetOrCreateLibrary("test").DeclareTopLevelVariable("x"), vf)
				lf := model.NewLocalVariableFragmentImpl(nil, strPtr("_x"))
				le := lf.Element().(model.LocalVariableElementImpl)
				scope := model.NewLocalScope(nil, nil)
				scope.Add(ve)
				u.SetNameScope(scope)
				ast.Walk(u, func(n ast.Node) bool {
					switch n := n.(type) {
					case *ast.VariableDeclaration:
						n.SetDeclaredFragment(lf)
					case *ast.SimpleIdentifier:
						if n.Name() == "_x" {
							n.SetElement(le)
						}
					}
					return true
				})
			},
			wantOld: "no_leading_underscores_for_local_identifiers@20:2",
			wantNew: "no_leading_underscores_for_local_identifiers_shadowed@20:2",
		},
		{
			name:   "no_leading_underscores_for_library_prefixes_shadowed",
			rule:   "no_leading_underscores_for_library_prefixes",
			oldVer: "3.13.7",
			newVer: "3.14.0",
			source: "import 'dart:core' as _a; _a.int a = 1;",
			setup: func(u *ast.CompilationUnit, _ *libanalyzer.Library) {
				_, frag := makeTestLibrary("test")
				pf := model.NewPrefixFragmentImpl(nil, false, strPtr("_a"), nil)
				pf.SetEnclosingFragment(frag)
				pe := model.NewPrefixElementImpl(pf, "_a")
				vf := model.NewTopLevelVariableFragmentImpl(strPtr("a"))
				vf.SetEnclosingFragment(frag)
				ve := model.NewTopLevelVariableElementImpl(model.NewRootReference().GetOrCreateLibrary("test").DeclareTopLevelVariable("a"), vf)
				scope := model.NewLocalScope(nil, nil)
				scope.Add(ve)
				u.SetNameScope(scope)
				ast.Walk(u, func(n ast.Node) bool {
					switch n := n.(type) {
					case *ast.ImportPrefixReference:
						n.SetElement(pe)
					case *ast.SimpleIdentifier:
						if n.Name() == "_a" {
							n.SetElement(pe)
						}
					case *ast.VariableDeclaration:
						if n.Name().Lexeme() == "a" {
							n.SetDeclaredFragment(vf)
						}
					}
					return true
				})
			},
			wantOld: "no_leading_underscores_for_library_prefixes@22:2",
			wantNew: "no_leading_underscores_for_library_prefixes_shadowed@22:2",
		},
		{
			name:   "cascade_invocations_critical_setter",
			rule:   "cascade_invocations",
			oldVer: "3.12.2",
			newVer: "3.13.0",
			source: "void f(dynamic o) { o.a = () {}; o.b = () { o.c(); }; }",
			setup: func(u *ast.CompilationUnit, _ *libanalyzer.Library) {
				pf := model.NewFormalParameterFragmentImpl(nil, strPtr("o"), nil, model.ParameterKind_REQUIRED)
				pe := model.NewFormalParameterElementImpl(pf, nil)
				ast.Walk(u, func(n ast.Node) bool {
					if id, ok := n.(*ast.SimpleIdentifier); ok && id.Name() == "o" {
						id.SetElement(pe)
					}
					return true
				})
			},
			wantOld: "cascade_invocations@33:20",
			wantNew: "",
		},
		{
			name:   "use_super_parameters_named_range",
			rule:   "use_super_parameters",
			oldVer: "3.11.1",
			newVer: "3.12.0",
			source: "class A { A.v({int? a}); } class B extends A { B.v({int? a}) : super.v(a: a); }",
			setup: func(u *ast.CompilationUnit, l *libanalyzer.Library) {
				lib, _, _ := makeMinimalTypeLib()
				frag := lib.FirstFragment().(model.LibraryFragmentImpl)
				l.Element = lib
				aClass, _ := makeClassIn(lib, frag, "A")
				aCtor, aCtorFrag := makeCtor(aClass, "v", false)
				paF := model.NewFormalParameterFragmentImpl(nil, strPtr("a"), nil, model.ParameterKind_NAMED)
				paF.SetEnclosingFragment(aCtorFrag)
				paE := model.NewFormalParameterElementImpl(paF, nil)
				aCtorFrag.SetFormalParameters([]model.FormalParameterFragmentImpl{paF})
				aClass.SetConstructors([]model.ConstructorElementImpl{aCtor})
				bClass, _ := makeClassIn(lib, frag, "B")
				bClass.SetSupertype(aClass.ThisType().(model.InterfaceTypeImpl))
				var bpE model.FormalParameterElementImpl
				ast.Walk(u, func(n ast.Node) bool {
					switch n := n.(type) {
					case *ast.SuperConstructorInvocation:
						n.SetElement(aCtor)
						n.ArgumentList().SetCorrespondingStaticParameters([]model.InternalFormalParameterElement{paE})
					case *ast.ConstructorDeclaration:
						if n.TypeName().Name() == "B" {
							_, cf := makeCtor(bClass, "v", false)
							n.SetDeclaredFragment(cf)
						}
					case *ast.RegularFormalParameter:
						if n.Name().Lexeme() == "a" && ancestor[*ast.ClassDeclaration](n).NamePart().TypeName().Lexeme() == "B" {
							pf := model.NewFormalParameterFragmentImpl(nil, strPtr("a"), nil, model.ParameterKind_NAMED)
							bpE = model.NewFormalParameterElementImpl(pf, nil)
							n.SetDeclaredFragment(pf)
						}
					case *ast.SimpleIdentifier:
						if n.Name() == "a" && bpE != nil && ancestor[*ast.SuperConstructorInvocation](n) != nil {
							n.SetElement(bpE)
						}
					}
					return true
				})
			},
			wantOld: "use_super_parameters_single@49:1",
			wantNew: "use_super_parameters_single@47:3",
		},
		{
			name:   "unreachable_from_main_nested_unused",
			rule:   "unreachable_from_main",
			oldVer: "3.12.2",
			newVer: "3.13.0",
			source: "void main() {} class C { void m() {} }",
			setup: func(u *ast.CompilationUnit, _ *libanalyzer.Library) {
				lib, frag := makeTestLibrary("test")
				_, cf := makeClassIn(lib, frag, "C")
				_, mf := makeMethod("m", false)
				mf.SetEnclosingFragment(cf)
				ff := model.NewTopLevelFunctionFragmentImpl(strPtr("main"))
				ff.SetEnclosingFragment(frag)
				model.NewTopLevelFunctionElementImpl(model.NewRootReference().GetOrCreateLibrary("test").DeclareTopLevelFunction("main"), ff)
				u.SetDeclaredFragment(frag)
				ast.Walk(u, func(n ast.Node) bool {
					switch n := n.(type) {
					case *ast.FunctionDeclaration:
						n.SetDeclaredFragment(ff)
					case *ast.ClassDeclaration:
						n.SetDeclaredFragment(cf)
					case *ast.MethodDeclaration:
						n.SetDeclaredFragment(mf)
					}
					return true
				})
			},
			wantOld: "unreachable_from_main@21:1,unreachable_from_main@30:1",
			wantNew: "unreachable_from_main@21:1",
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			gotOld := runLintWithSDK(t, tc.oldVer, tc.rule, tc.source, tc.langVer, tc.setup)
			gotNew := runLintWithSDK(t, tc.newVer, tc.rule, tc.source, tc.langVer, tc.setup)
			if gotOld != tc.wantOld {
				t.Errorf("%s (%s): want %q, got %q", tc.name, tc.oldVer, tc.wantOld, gotOld)
			}
			if gotNew != tc.wantNew {
				t.Errorf("%s (%s): want %q, got %q", tc.name, tc.newVer, tc.wantNew, gotNew)
			}
		})
	}
}

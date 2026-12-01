package constant

import (
	"math"
	"testing"

	"github.com/codenameakshay/dartgo/internal/ast"
	"github.com/codenameakshay/dartgo/internal/astbuilder"
	"github.com/codenameakshay/dartgo/internal/diagnostic"
	"github.com/codenameakshay/dartgo/internal/features"
	. "github.com/codenameakshay/dartgo/internal/model"
	"github.com/codenameakshay/dartgo/internal/scanner"
)

func literalForTest(text string) IntegerLiteral {
	return ast.NewIntegerLiteral(scanner.NewStringTokenImplFromString(scanner.TokenTypeInt, text, 0, nil), nil)
}

func TestIntegerLiteral314(t *testing.T) {
	for _, c := range []struct {
		text    string
		negated bool
		want    int
		valid   bool
	}{
		{"9223372036854775808", true, math.MinInt64, true},
		{"9223372036854775808", false, 0, false},
		{"9223372036854775809", true, 0, false},
		{"9_223_372_036_854_775_808", true, math.MinInt64, true},
		{"0xffffffffffffffff", false, -1, true},
		{"0xffffffffffffffff", true, 0, false},
		{"0x8000000000000000", true, math.MinInt64, true},
	} {
		got := parseIntegerInt(literalForTest(c.text), c.negated)
		if (got != nil) != c.valid || got != nil && *got != c.want {
			t.Errorf("%s negated=%v: got %v, want %d (valid=%v)", c.text, c.negated, got, c.want, c.valid)
		}
	}
	for _, c := range []struct {
		text    string
		negated bool
		want    float64
		valid   bool
	}{
		{"9223372036854775808", true, -9223372036854775808, true},
		{"9007199254740993", false, 0, false},
		{"0x20000000000000", true, -9007199254740992, true},
		{"0009007199254740992", false, 9007199254740992, true},
	} {
		got := parseIntegerDouble(literalForTest(c.text), c.negated)
		if (got != nil) != c.valid || got != nil && *got != c.want {
			t.Errorf("double %s: got %v, want %g (valid=%v)", c.text, got, c.want, c.valid)
		}
	}
}

func TestInvalidNamedConstantArgument314(t *testing.T) {
	fs := features.Latest()
	parsed := astbuilder.ParseFile("const x = const C(a: foo());", fs, fs, features.CurrentVersion)
	found := false
	ast.Walk(parsed.Unit, func(node ast.Node) bool {
		if named, ok := node.(*ast.NamedArgument); ok {
			found = true
			result := NewInvalidConstant_genericError(false, named.ArgumentExpression())
			if result.LocatableDiagnostic().DiagnosticCode() != diagnostic.ConstWithNonConstantArgument {
				t.Errorf("named argument diagnostic = %v", result.LocatableDiagnostic().DiagnosticCode())
			}
		}
		return true
	})
	if !found {
		t.Fatal("no named argument")
	}
}

func TestConstRecordTypeParameter314(t *testing.T) {
	fs := features.Latest()
	parsed := astbuilder.ParseFile("void f<T>() { const <(T, {T name})>[]; }", fs, fs, features.CurrentVersion)
	parameter := NewTypeParameterElementImpl_synthetic("T")
	reporter := diagnostic.NewReporter()
	verifier := &constantVerifierObj{f__diagnosticReporter: reporter}
	verifier.self = verifier
	ast.Walk(parsed.Unit, func(node ast.Node) bool {
		if named, ok := node.(*ast.NamedType); ok && named.Name().Lexeme() == "T" {
			named.SetElement(parameter)
		}
		return true
	})
	ast.Walk(parsed.Unit, func(node ast.Node) bool {
		if record, ok := node.(*ast.RecordTypeAnnotation); ok {
			verifier._checkForConstWithTypeParameters(record, ConstWithTypeParameters, nil)
			return false
		}
		return true
	})
	if len(reporter.Diagnostics) != 2 {
		t.Fatalf("got %d diagnostics, want 2", len(reporter.Diagnostics))
	}
}

func TestPrefixIncrementConstant314(t *testing.T) {
	for _, text := range []string{"++a", "--a"} {
		fs := features.Latest()
		parsed := astbuilder.ParseFile("void f() { var a = 0; var b = "+text+"; }", fs, fs, features.CurrentVersion)
		found := false
		ast.Walk(parsed.Unit, func(n ast.Node) bool {
			if prefix, ok := n.(*ast.PrefixExpression); ok {
				found = true
				value := (&constantVisitorObj{}).VisitPrefixExpression(prefix).(CInvalidConstant)
				if value.Offset() != prefix.Offset() || value.Length() != prefix.Length() {
					t.Errorf("%s: diagnostic range = %d,%d; want %d,%d", text, value.Offset(), value.Length(), prefix.Offset(), prefix.Length())
				}
			}
			return true
		})
		if !found {
			t.Fatal("no prefix expression")
		}
	}
}

func TestInvalidAnnotationArgument314(t *testing.T) {
	for _, source := range []string{"@C(foo()) void f() {}", "@C(a: foo()) void f() {}"} {
		fs := features.Latest()
		parsed := astbuilder.ParseFile(source, fs, fs, features.CurrentVersion)
		found := false
		ast.Walk(parsed.Unit, func(n ast.Node) bool {
			if call, ok := n.(*ast.MethodInvocation); ok {
				found = true
				value := NewInvalidConstant_genericError(false, call)
				if value.LocatableDiagnostic().DiagnosticCode() != diagnostic.ConstWithNonConstantArgument {
					t.Errorf("%s: code = %v", source, value.LocatableDiagnostic().DiagnosticCode())
				}
			}
			return true
		})
		if !found {
			t.Fatal("no argument call")
		}
	}
}

func TestInvalidRecoveredRead314(t *testing.T) {
	node := ast.NewSimpleIdentifier(scanner.NewStringTokenImplFromString(scanner.TokenTypeIdentifier, "dynamic", 0, nil))
	node.SetElement(DynamicElementImpl_instance)
	node.SetStaticType(InvalidTypeImpl_instance)
	node.SetInvalidRead(true)
	visitor := &constantVisitorObj{f__evaluationEngine: NewConstantEvaluationEngine(CNewConstantEvaluationConfiguration(), nil)}
	result := visitor._getConstantValue(node.Element(), node, node, nil, node)
	if _, ok := result.(CInvalidConstant); !ok {
		t.Fatalf("recovered read evaluated to %T, want invalid constant", result)
	}
	if node.Element() != DynamicElementImpl_instance {
		t.Fatal("evaluation discarded recovery element on the AST")
	}
}

func TestDotShorthandPotentiallyConstantRange314(t *testing.T) {
	source := `class A {
  static A get a => A();
  const A();
}
class B {
  final A a;
  const B() : a = .a;
}
`
	fs := features.Latest()
	unit := astbuilder.ParseFile(source, fs, fs, features.CurrentVersion).Unit
	found := false
	ast.Walk(unit, func(node ast.Node) bool {
		if shorthand, ok := node.(*ast.DotShorthandPropertyAccess); ok {
			found = true
			refs := NewLibraryReferenceBuilder(NewLibraryReference_("file:///test.dart"))
			container := refs.DeclareClass(rtPtr("A"))
			fieldFragment := NewFieldFragmentImpl(rtPtr("a"))
			field := NewFieldElementImpl(fieldFragment, refs.DeclareMemberField(container, rtPtr("a")))
			getter := NewGetterElementImpl(refs.DeclareMemberGetter(container, rtPtr("a")), NewGetterFragmentImpl(rtPtr("a")))
			getter.SetVariable(field)
			methodFragment := NewMethodFragmentImpl(rtPtr("a"))
			method := NewMethodElementImpl(methodFragment, rtPtr("a"), refs.DeclareMemberMethod(container, rtPtr("a")))
			for _, tc := range []struct {
				name                                    string
				element                                 Element
				isConst, isStatic, invalidRead, invalid bool
			}{
				{"unresolved", nil, false, false, false, true},
				{"getter", getter, false, false, false, true},
				{"const getter", getter, true, false, false, false},
				{"static tearoff", method, false, true, false, false},
				{"instance method", method, false, false, false, true},
				{"invalid recovery", getter, true, false, true, true},
			} {
				t.Run(tc.name, func(t *testing.T) {
					fieldFragment.SetIsConst(tc.isConst)
					methodFragment.SetIsStatic(tc.isStatic)
					shorthand.PropertyName().SetElement(tc.element)
					shorthand.PropertyName().SetInvalidRead(tc.invalidRead)
					nodes := GetNotPotentiallyConstants(shorthand, nil)
					if !tc.invalid {
						if len(nodes) != 0 {
							t.Fatal("valid constant was collected")
						}
					} else if len(nodes) != 1 || nodes[0].Offset() != 91 || nodes[0].Length() != 2 {
						t.Fatalf("non-constant range = %v, want .a at 91:2", nodes)
					}
				})
			}
		}
		return true
	})
	if !found {
		t.Fatal("missing dot-shorthand expression")
	}
}

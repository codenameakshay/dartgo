package resolve

import (
	"github.com/codenameakshay/dartgo/internal/typeinfer"
	"testing"

	"github.com/codenameakshay/dartgo/internal/ast"
	"github.com/codenameakshay/dartgo/internal/astbuilder"
	"github.com/codenameakshay/dartgo/internal/features"
	"github.com/codenameakshay/dartgo/internal/flow"
	. "github.com/codenameakshay/dartgo/internal/model"
)

type reachabilityFlow struct {
	flow.FlowAnalysis[ASTAstNodeImpl, StatementImpl, ASTExpressionImpl, PromotableElementImpl]
	reachable bool
}

func (f reachabilityFlow) IsReachable() bool { return f.reachable }

func TestRecordMayCompleteNormally(t *testing.T) {
	helper := &flowAnalysisHelperObj{}
	resolver := &resolverVisitorObj{f_flowAnalysis: helper}
	node := ast.NewEmptyStatement(nil)
	resolver.recordMayCompleteNormally(node)
	if !node.MayCompleteNormally() {
		t.Fatal("without flow, statements may complete normally")
	}
	for _, reachable := range []bool{false, true, false} {
		helper.SetFlow(reachabilityFlow{reachable: reachable})
		resolver.recordMayCompleteNormally(node)
		if node.MayCompleteNormally() != reachable {
			t.Fatalf("reachability = %v, mayCompleteNormally = %v", reachable, node.MayCompleteNormally())
		}
	}
}

func TestThisAccessibilityScope(t *testing.T) {
	resolver := &resolverVisitorObj{}
	if resolver.IsThisAccessible() {
		t.Fatal("this is accessible outside a body")
	}
	resolver.WithThisAccessibility(true, func() {
		if !resolver.IsThisAccessible() {
			t.Fatal("instance body did not enable this")
		}
		resolver.WithThisAccessibility(false, func() {
			if resolver.IsThisAccessible() {
				t.Fatal("nested static context retained this")
			}
		})
		if !resolver.IsThisAccessible() {
			t.Fatal("nested context did not restore this")
		}
		func() {
			defer func() { _ = recover() }()
			resolver.WithThisAccessibility(false, func() { panic("test") })
		}()
		if !resolver.IsThisAccessible() {
			t.Fatal("panic did not restore this")
		}
	})
	if resolver.IsThisAccessible() {
		t.Fatal("instance body leaked this")
	}
}

func TestSuperSemanticTypeKeepsV1Recovery(t *testing.T) {
	bare := ast.NewSuperExpression(nil)
	bare.SetStaticType(DynamicTypeImpl_instance)
	if got := ExpressionImplExtension_typeOrThrow(bare); got != InvalidTypeImpl_instance {
		t.Fatalf("bare super semantic type = %v", got)
	}
	if bare.StaticType() != DynamicTypeImpl_instance {
		t.Fatal("semantic recovery changed the V1 static type")
	}
	ast.NewFunctionExpressionInvocation(nil, bare, nil)
	if got := ExpressionImplExtension_typeOrThrow(bare); got != DynamicTypeImpl_instance {
		t.Fatalf("callable super receiver type = %v", got)
	}
	ast.NewPropertyAccess(nil, ast.NewSimpleIdentifier(nil), bare)
	if got := ExpressionImplExtension_typeOrThrow(bare); got != DynamicTypeImpl_instance {
		t.Fatalf("super receiver type = %v", got)
	}
}

type accessibilityField struct {
	FieldElementImpl
	static bool
}

func (f accessibilityField) IsStatic() bool { return f.static }
func (f accessibilityField) IsLate() bool   { return true }
func (f accessibilityField) IsConst() bool  { return false }

type accessibilityFragment struct {
	VariableFragmentImpl
	field FieldElement
}

func (f accessibilityFragment) Element() Element { return f.field }

func TestSummaryThisAccessibilityUsesElement(t *testing.T) {
	fs := features.Latest()
	parsed := astbuilder.ParseFile("extension E on int { late var x = this; }", fs, fs, features.Version{Major: 3, Minor: 14})
	var declaration *ast.VariableDeclaration
	ast.Walk(parsed.Unit, func(node ast.Node) bool {
		if n, ok := node.(*ast.VariableDeclaration); ok {
			declaration = n
		}
		return true
	})
	if declaration == nil {
		t.Fatal("missing field declaration")
	}
	for _, static := range []bool{true, false} {
		declaration.SetDeclaredFragment(accessibilityFragment{field: accessibilityField{static: static}})
		if got := summaryInitializerThisAccessible(declaration.Initializer()); got == static {
			t.Fatalf("static element=%v, accessibility=%v", static, got)
		}
	}
}

func TestDart314TypeAnalyzerOptions(t *testing.T) {
	for _, enabled := range []bool{false, true} {
		var flags []string
		if enabled {
			flags = []string{"promotion-chain-intersection-join", "receiver-type-inference"}
		}
		options := ComputeTypeAnalyzerOptions(NewFeatureSetFromSyntax(features.NewFeatureSet(features.CurrentVersion, flags)))
		if options.PromotionChainIntersectionJoinEnabled != enabled || options.ReceiverTypeInferenceEnabled != enabled {
			t.Fatalf("flags=%v options=%+v", flags, options)
		}
	}
}

type defaultParameterElement struct {
	FormalParameterElementImpl
	resets int
}

// Library is nil: the element was not linked.
func (*defaultParameterElement) Library() LibraryElement { return nil }

func (e *defaultParameterElement) Type() DartType            { return DynamicTypeImpl_instance }
func (e *defaultParameterElement) ResetConstantInitializer() { e.resets++ }

type defaultParameterFragment struct {
	FormalParameterFragmentImpl
	element     *defaultParameterElement
	initializer ASTExpressionImpl
}

func (f *defaultParameterFragment) Element() Element { return f.element }
func (f *defaultParameterFragment) SetConstantInitializer(value ExpressionImpl) {
	f.initializer = value.(ASTExpressionImpl)
}

type defaultParameterResolver struct {
	ResolverVisitor
	expression ASTExpressionImpl
}

func (*defaultParameterResolver) CheckUnreachableNode(ASTAstNode) {}
func (r *defaultParameterResolver) AnalyzeExpression(n ASTExpressionImpl, _ flow.SharedTypeSchemaView, _, _, _ bool) typeinfer.ExpressionTypeAnalysisResult {
	r.expression = n.(ASTExpressionImpl)
	return nil
}
func (r *defaultParameterResolver) PopRewrite() ASTExpressionImpl { return r.expression }

func TestDefaultParameterRefreshesConstantInitializer(t *testing.T) {
	fs := features.Latest()
	parsed := astbuilder.ParseFile("void f([p = null]) {}", fs, fs, features.Version{Major: 3, Minor: 14})
	var parameter FormalParameterImpl
	ast.Walk(parsed.Unit, func(n ast.Node) bool {
		if p, ok := n.(FormalParameterImpl); ok {
			parameter = p
		}
		return true
	})
	if parameter == nil {
		t.Fatal("missing parameter")
	}
	fragment := &defaultParameterFragment{element: &defaultParameterElement{}}
	parameter.SetDeclaredFragment(fragment)
	resolver := &resolverVisitorObj{self: &defaultParameterResolver{}}
	resolver._visitFormalParameter(parameter)
	if fragment.initializer != parameter.DefaultClause().Value() || fragment.element.resets != 1 {
		t.Fatal("full resolution did not refresh the summary default value")
	}
}

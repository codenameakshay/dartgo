package resolve

import (
	"reflect"

	"github.com/codenameakshay/dartgo/internal/ast"
	. "github.com/codenameakshay/dartgo/internal/flow"
	. "github.com/codenameakshay/dartgo/internal/model"
)

// The resolver entry points of the analyzer's AST classes (ast.dart):
// FunctionBodyImpl.resolve, ExpressionImpl.recordNullShortedType and
// DartPatternImpl.computePatternSchema / resolvePattern.

type sharedMatchContext = MatchContext[ASTAstNodeImpl, ASTExpressionImpl, DartPatternImpl, PromotableElementImpl]

// resolveBody is FunctionBodyImpl.resolve: resolver.visit<Kind>(body, imposedType).
func resolveBody(body ast.Node, resolver ResolverVisitor, imposedType TypeImpl) TypeImpl {
	if t, ok := dispatchBody(body, resolver, imposedType); ok {
		return t
	}
	m := reflect.ValueOf(resolver).MethodByName("Visit" + body.NodeKind().String())
	out := m.Call([]reflect.Value{reflect.ValueOf(body), reflect.ValueOf(&imposedType).Elem()})
	t, _ := out[0].Interface().(TypeImpl)
	return t
}

func recordNullShortedType(node ast.Expression, t TypeImpl) { node.SetStaticType(t) }

func optTypeView(t ast.TypeAnnotation) *SharedTypeView {
	if isNilNode(t) {
		return nil
	}
	v := NewSharedTypeView(TypeAnnotationImplExtension_typeOrThrow(t))
	return &v
}

func patternNodes[T ast.Node](l *ast.NodeList[T]) []ASTAstNodeImpl {
	out := make([]ASTAstNodeImpl, l.Len())
	for i, e := range l.Slice() {
		out[i] = e
	}
	return out
}

func computePatternSchema(node ast.DartPattern, r ResolverVisitor) TypeImpl {
	var s SharedTypeSchemaView
	switch n := node.(type) {
	case *ast.AssignedVariablePattern:
		if e, ok := n.Element().(PromotableElementImpl); ok {
			s = r.AnalyzeAssignedVariablePatternSchema(e)
		} else {
			s = r.TypeOps().UnknownType()
		}
	case *ast.CastPattern:
		s = r.AnalyzeCastPatternSchema()
	case *ast.ConstantPattern:
		s = r.AnalyzeConstantPatternSchema()
	case *ast.DeclaredVariablePattern:
		s = r.AnalyzeDeclaredVariablePatternSchema(optTypeView(n.Type()))
	case *ast.ListPattern:
		var elementType *SharedTypeView
		if ta := n.TypeArguments(); ta != nil && ta.Arguments().Len() > 0 {
			v := NewSharedTypeView(TypeAnnotationImplExtension_typeOrThrow(ta.Arguments().At(0)))
			elementType = &v
		}
		s = r.AnalyzeListPatternSchema(elementType, patternNodes(n.Elements()))
	case *ast.LogicalAndPattern:
		s = r.AnalyzeLogicalAndPatternSchema(n.LeftOperand(), n.RightOperand())
	case *ast.LogicalOrPattern:
		s = r.AnalyzeLogicalOrPatternSchema(n.LeftOperand(), n.RightOperand())
	case *ast.MapPattern:
		var typeArguments *Rec_KeyType_SharedTypeView_ValueType_SharedTypeView
		if ta := n.TypeArguments(); ta != nil && ta.Arguments().Len() == 2 {
			typeArguments = &Rec_KeyType_SharedTypeView_ValueType_SharedTypeView{
				KeyType:   NewSharedTypeView(TypeAnnotationImplExtension_typeOrThrow(ta.Arguments().At(0))),
				ValueType: NewSharedTypeView(TypeAnnotationImplExtension_typeOrThrow(ta.Arguments().At(1))),
			}
		}
		s = r.AnalyzeMapPatternSchema(patternNodes(n.Elements()), typeArguments)
	case *ast.NullAssertPattern:
		s = r.AnalyzeNullCheckOrAssertPatternSchema(n.Pattern(), true)
	case *ast.NullCheckPattern:
		s = r.AnalyzeNullCheckOrAssertPatternSchema(n.Pattern(), false)
	case *ast.ObjectPattern:
		s = r.AnalyzeObjectPatternSchema(NewSharedTypeView(TypeAnnotationImplExtension_typeOrThrow(n.Type())))
	case *ast.ParenthesizedPattern:
		s = r.DispatchPatternSchema(n.Pattern())
	case *ast.RecordPattern:
		s = r.AnalyzeRecordPatternSchema(r.BuildSharedPatternFields(n.Fields().Slice(), false))
	case *ast.RelationalPattern:
		s = r.AnalyzeRelationalPatternSchema()
	case *ast.WildcardPattern:
		s = r.AnalyzeDeclaredVariablePatternSchema(optTypeView(n.Type()))
	default:
		panic("resolve: computePatternSchema of " + node.NodeKind().String())
	}
	return s.Unwrap().(TypeImpl)
}

func resolvePattern(node ast.DartPattern, r ResolverVisitor, context sharedMatchContext) PatternResult {
	switch n := node.(type) {
	case *ast.AssignedVariablePattern:
		return r.ResolveAssignedVariablePattern(context, n)
	case *ast.CastPattern:
		n.Type().Accept(r)
		requiredType := TypeAnnotationImplExtension_typeOrThrow(n.Type())
		result := r.AnalyzeCastPattern(context, n.Pattern(), n, NewSharedTypeView(requiredType))
		r.CheckPatternNeverMatchesValueType(context, result.MatchedValueType().Unwrap().(TypeImpl), n, requiredType)
		return result
	case *ast.ConstantPattern:
		result := r.AnalyzeConstantPattern(context, n, n.Expression())
		n.SetExpression(r.PopRewrite())
		return result
	case *ast.DeclaredVariablePattern:
		element := n.DeclaredFragment().Element().(BindPatternVariableElementImpl)
		name := ""
		if p := element.Name(); p != nil {
			name = *p
		}
		result := r.AnalyzeDeclaredVariablePattern(context, n, element, name, optTypeView(n.Type()))
		staticType := result.StaticType().Unwrap().(TypeImpl)
		element.SetType(staticType)
		r.CheckPatternNeverMatchesValueType(context, result.MatchedValueType().Unwrap().(TypeImpl), n, staticType)
		return result
	case *ast.ListPattern:
		return r.ListPatternResolver().Resolve(context, n)
	case *ast.LogicalAndPattern:
		return r.AnalyzeLogicalAndPattern(context, n, n.LeftOperand(), n.RightOperand())
	case *ast.LogicalOrPattern:
		result := r.AnalyzeLogicalOrPattern(context, n, n.LeftOperand(), n.RightOperand())
		r.NullSafetyDeadCodeVerifier().FlowEnd(n.RightOperand())
		return result
	case *ast.MapPattern:
		return r.ResolveMapPattern(context, n)
	case *ast.NullAssertPattern:
		return r.AnalyzeNullCheckOrAssertPattern(context, n, n.Pattern(), true)
	case *ast.NullCheckPattern:
		return r.AnalyzeNullCheckOrAssertPattern(context, n, n.Pattern(), false)
	case *ast.ObjectPattern:
		result := r.AnalyzeObjectPattern(context, n, r.BuildSharedPatternFields(n.Fields().Slice(), true))
		r.CheckPatternNeverMatchesValueType(context, result.MatchedValueType().Unwrap().(TypeImpl), n, result.RequiredType().Unwrap().(TypeImpl))
		return result
	case *ast.ParenthesizedPattern:
		return r.DispatchPattern(context, n.Pattern())
	case *ast.RecordPattern:
		result := r.AnalyzeRecordPattern(context, n, r.BuildSharedPatternFields(n.Fields().Slice(), false))
		if !n.HasDuplicateNamedField() {
			r.CheckPatternNeverMatchesValueType(context, result.MatchedValueType().Unwrap().(TypeImpl), n, result.RequiredType().Unwrap().(TypeImpl))
		}
		return result
	case *ast.RelationalPattern:
		result := r.AnalyzeRelationalPattern(context, n, n.Operand())
		r.PopRewrite()
		return result
	case *ast.WildcardPattern:
		declared := optTypeView(n.Type())
		result := r.AnalyzeWildcardPattern(context, declared, n)
		if declared != nil {
			r.CheckPatternNeverMatchesValueType(context, result.MatchedValueType().Unwrap().(TypeImpl), n, declared.Unwrap().(TypeImpl))
		}
		return result
	}
	panic("resolve: resolvePattern of " + node.NodeKind().String())
}

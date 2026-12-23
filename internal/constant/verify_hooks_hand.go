package constant

import (
	"github.com/codenameakshay/dartgo/internal/ast"
	"github.com/codenameakshay/dartgo/internal/diagnostic"
	. "github.com/codenameakshay/dartgo/internal/model"
	"github.com/codenameakshay/dartgo/internal/scanner"
	"github.com/codenameakshay/dartgo/internal/verify"
)

// The verifiers' hooks into constant evaluation: ExpressionImpl.computeConstantValue
// and canBeConst of instance creations (with lint/constants.dart's
// hasConstantVerifierError).
func init() {
	verify.ComputeConstantValue = func(e ast.Expression) verify.AttemptedConstantEvaluationResult {
		library, source := unitLibrary(e)
		if library == nil {
			return nil
		}
		declared := library.DeclaredVariables()
		var dependencies []ConstantEvaluationTarget
		e.Accept(NewReferenceFinder(func(t ConstantEvaluationTarget) { dependencies = append(dependencies, t) }))
		CComputeConstants(CNewConstantEvaluationConfiguration(), dependencies, declared, library.FeatureSet())
		listener := NewRecordingDiagnosticListener()
		visitor := NewConstantVisitor(NewConstantEvaluationEngine(CNewConstantEvaluationConfiguration(), declared), library, NewDiagnosticReporter(listener, source), nil, nil, nil)
		constant := visitor.EvaluateAndReportInvalidConstant(e)
		diagnostics := listener.Diagnostics()
		for _, d := range diagnostics {
			if d.Code == diagnostic.InvalidConstant {
				return nil
			}
		}
		r := attemptedResult{diagnostics: diagnostics}
		if v, ok := constant.(CDartObjectImpl); ok {
			r.value = v
		}
		return r
	}
	verify.CanBeConst = func(e ast.Expression) bool {
		if n, ok := e.(ast.TypedLiteral); ok {
			old := n.ConstKeyword()
			n.SetConstKeyword(scanner.NewKeywordToken(scanner.KeywordConst, n.Offset(), nil))
			defer n.SetConstKeyword(old)
			return !hasConstantVerifierError(n)
		}
		var element Element
		switch n := e.(type) {
		case *ast.InstanceCreationExpression:
			element = n.ConstructorName().Element()
		case *ast.DotShorthandConstructorInvocation:
			element = n.ConstructorName().Element()
		default:
			return false
		}
		c, ok := element.(InternalConstructorElement)
		if !ok || isNilNode(c) || !c.IsConst() {
			return false
		}
		c.BaseElement().(ConstructorElementImpl).ComputeConstantDependencies()
		keyword := scanner.NewKeywordToken(scanner.KeywordConst, e.Offset(), nil)
		switch n := e.(type) {
		case *ast.InstanceCreationExpression:
			old := n.Keyword()
			n.SetKeyword(keyword)
			defer n.SetKeyword(old)
		case *ast.DotShorthandConstructorInvocation:
			old := n.ConstKeyword()
			n.SetConstKeyword(keyword)
			defer n.SetConstKeyword(old)
		}
		return !hasConstantVerifierError(e)
	}
}

// CanDeclareConst probes the constant verifier without changing the resolved declaration.
func CanDeclareConst(n ast.Node) bool {
	var fragment ConstructorFragmentImpl
	var keyword *scanner.Token
	var setKeyword func(*scanner.Token)
	switch n := n.(type) {
	case *ast.ConstructorDeclaration:
		fragment, keyword, setKeyword = n.DeclaredFragment(), n.ConstKeyword(), n.SetConstKeyword
	case *ast.PrimaryConstructorDeclaration:
		fragment, keyword, setKeyword = n.DeclaredFragment(), n.ConstKeyword(), n.SetConstKeyword
	default:
		return false
	}
	if fragment == nil {
		return false
	}
	e := fragment.Element()
	if cls, ok := e.EnclosingElement().(ClassElement); ok && cls.HasNonFinalField() {
		return false
	}
	TemporaryConstConstructorElements.Set(e, GoroutineID())
	setKeyword(scanner.NewKeywordToken(scanner.KeywordConst, n.Offset(), nil))
	defer func() {
		TemporaryConstConstructorElements.m.Delete(e)
		setKeyword(keyword)
	}()
	return !hasConstantVerifierError(n)
}

type attemptedResult struct {
	value       DartObject
	diagnostics []Diagnostic
}

func (r attemptedResult) Value() DartObject { return r.value }
func (r attemptedResult) Diagnostics() []any {
	out := make([]any, len(r.diagnostics))
	for i, d := range r.diagnostics {
		out[i] = d
	}
	return out
}

func unitLibrary(n ast.Node) (LibraryElementImpl, Source) {
	unit := ast.ThisOrAncestorOfType[*ast.CompilationUnit](n)
	if unit == nil {
		return nil, nil
	}
	fragment := unit.DeclaredFragment()
	if isNilNode(fragment) {
		return nil, nil
	}
	library, _ := fragment.Element().(LibraryElementImpl)
	return library, fragment.Source()
}

// hasConstantVerifierError is AstNodeExtension.hasConstantVerifierError.
func hasConstantVerifierError(n ast.Node) bool {
	library, source := unitLibrary(n)
	if library == nil {
		return false
	}
	declared := library.DeclaredVariables()
	dependencies := NewConstantExpressionsDependenciesFinder()
	n.Accept(dependencies)
	CComputeConstants(CNewConstantEvaluationConfiguration(), dependencies.Dependencies().Items(), declared, library.FeatureSet())
	listener := NewRecordingDiagnosticListener()
	n.Accept(NewConstantVerifier(NewDiagnosticReporter(listener, source), library, declared, false))
	for _, d := range listener.Diagnostics() {
		if constErrorCodes[d.Code] {
			return true
		}
	}
	return false
}

// constErrorCodes are the codes _ConstantDiagnosticListener counts.
var constErrorCodes = map[*diagnostic.Code]bool{}

func init() {
	for _, c := range []DiagnosticCode{
		ConstConstructorConstantFromDeferredLibrary, ConstConstructorWithFieldInitializedByNonConst,
		ConstEvalExtensionMethod, ConstEvalExtensionTypeMethod, ConstEvalMethodInvocation, ConstEvalPropertyAccess,
		ConstEvalTypeBool, ConstEvalTypeBoolInt, ConstEvalTypeBoolNumString, ConstEvalTypeInt, ConstEvalTypeNum,
		ConstEvalTypeNumString, ConstEvalTypeString, ConstEvalThrowsException, ConstEvalThrowsIdbze, ConstEvalForElement,
		ConstMapKeyNotPrimitiveEquality, ConstSetElementNotPrimitiveEquality, ConstTypeParameter, ConstWithNonConst,
		ConstWithNonConstantArgument, ConstWithTypeParameters, ConstWithTypeParametersConstructorTearoff,
		DiagInvalidConstant, MissingConstInListLiteral, MissingConstInMapLiteral, MissingConstInSetLiteral,
		NonBoolCondition, NonConstantListElement, NonConstantMapElement, NonConstantMapKey, NonConstantMapValue,
		NonConstantRecordField, NonConstantSetElement,
	} {
		constErrorCodes[c.DiagnosticCode()] = true
	}
}

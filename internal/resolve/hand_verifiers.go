package resolve

import (
	"github.com/codenameakshay/dartgo/internal/ast"
	"github.com/codenameakshay/dartgo/internal/diagnostic"
	. "github.com/codenameakshay/dartgo/internal/model"
)

// What the translated verifiers (assignment_verifier.go, base_or_final_type_verifier.go,
// bool_expression_verifier.go, dead_code_verifier.go, nullable_dereference_verifier.go;
// unit tool/portgen/units/resolveverify.json, postgen.py resolveverify) need by hand.

// Element2Extension_diagnosticRange is Element2Extension.diagnosticRange.
func Element2Extension_diagnosticRange(element Element, source diagnostic.Source) SourceRange {
	impl, ok := element.NonSynthetic().BaseElement().(ElementImpl)
	if !ok {
		return NewSourceRange(-1, 0)
	}
	location := impl.FirstFragmentLocation()
	offset, length := -1, 0
	if o := location.NameOffset(); o != nil {
		offset = *o
	}
	if n := location.Name(); n != nil {
		length = rtUTF16Length(*n)
	}
	return NewSourceRange(offset, length)
}

// assertionMessage is the message of an Assertion (AssertInitializer or AssertStatement).
func assertionMessage(node ast.Node) ast.Node {
	switch n := node.(type) {
	case *ast.AssertStatement:
		if n.Message() != nil {
			return n.Message()
		}
	case *ast.AssertInitializer:
		if n.Message() != nil {
			return n.Message()
		}
	}
	return nil
}

type breakDoStatementVisitor struct {
	doStatement       *ast.DoStatement
	hasBreakStatement bool
}

func (v *breakDoStatementVisitor) VisitBreakStatement(node *ast.BreakStatement) {
	if node.Target() == ast.Node(v.doStatement) {
		v.hasBreakStatement = true
	}
}

func (v *breakDoStatementVisitor) VisitNode(node ast.Node) {
	node.VisitChildren(v)
}

// DoStatementExtension_hasBreakStatement is DoStatementExtension.hasBreakStatement.
func DoStatementExtension_hasBreakStatement(node *ast.DoStatement) bool {
	v := &breakDoStatementVisitor{doStatement: node}
	node.Body().VisitChildren(v)
	return v.hasBreakStatement
}

// CheckForTypeParameterBoundRecursion is error_verifier.dart's checkForTypeParameterBoundRecursion.
func CheckForTypeParameterBoundRecursion(reporter DiagnosticReporter, list *ast.NodeList[*ast.TypeParameter]) {
	parameters := list.Slice()
	var elementToNode map[Element]*ast.TypeParameter
	for _, parameter := range parameters {
		if parameter.Bound() == nil {
			continue
		}
		if elementToNode == nil {
			elementToNode = map[Element]*ast.TypeParameter{}
			for _, p := range parameters {
				elementToNode[p.DeclaredFragment().Element()] = p
			}
		}
		current := parameter
		for step := 0; current != nil; step++ {
			if boundNode, ok := current.Bound().(*ast.NamedType); ok {
				boundType := boundNode.Type().(TypeImpl).ExtensionTypeErasure()
				current = elementToNode[boundType.Element()]
			} else {
				current = nil
			}
			if step == len(parameters) {
				element := parameter.DeclaredFragment().Element().(TypeParameterElementImpl)
				reporter.Report(TypeParameterSupertypeOfItsBound.WithArguments()(element.Bound(), element.DisplayName()).At(parameter.Name()))
				break
			}
		}
	}
}

func init() { ReportInferenceFailure = reportInferenceFailure }

// reportInferenceFailure is GenericInferrer._reportInferenceFailure (strict-inference).
func reportInferenceFailure(reporter DiagnosticReporter, errorEntity SyntacticEntity, genericMetadataIsEnabled bool) {
	if n, ok := errorEntity.(ast.Node); ok && n.Parent() != nil {
		if _, ok := n.Parent().(ast.InvocationExpression); ok {
			if _, ok := n.Parent().Parent().(*ast.AsExpression); ok {
				return
			}
		}
	}
	switch e := errorEntity.(type) {
	case *ast.ConstructorName:
		if it, ok := e.Type().Type().(InterfaceType); ok && it.Element().Metadata().HasOptionalTypeArgs() {
			return
		}
		name := namedTypeQualifiedName(e.Type())
		if e.Name() != nil {
			name = namedTypeQualifiedName(e.Type()) + "." + e.Name().Name()
		}
		reporter.Report(InferenceFailureOnInstanceCreation.WithArguments()(name).At(e))
	case *ast.Annotation:
		if !genericMetadataIsEnabled {
			return
		}
		named, _ := e.Name().(interface{ Element() Element })
		if named == nil {
			return
		}
		if el := named.Element(); el != nil && !el.Metadata().HasOptionalTypeArgs() {
			name := e.Name().Name()
			if e.ConstructorName() != nil {
				name += "." + e.ConstructorName().Name()
			}
			reporter.Report(InferenceFailureOnInstanceCreation.WithArguments()(name).At(e))
		}
	case *ast.SimpleIdentifier:
		el := e.Element()
		if el == nil {
			return
		}
		if v, ok := el.(VariableElement); ok {
			t := v.Type()
			if it, ok := t.(InterfaceType); ok && it.Element().Metadata().HasOptionalTypeArgs() {
				return
			}
			if a := t.Alias(); a != nil && a.Element().Metadata().HasOptionalTypeArgs() {
				return
			}
		}
		if !el.Metadata().HasOptionalTypeArgs() {
			reporter.Report(InferenceFailureOnFunctionInvocation.WithArguments()(e.Name()).At(e))
		}
	case ast.Expression:
		if t := e.StaticType(); t != nil {
			reporter.Report(InferenceFailureOnGenericInvocation.WithArguments()(t.GetDisplayString(false, false, true)).At(e))
		}
	}
}

func namedTypeQualifiedName(t *ast.NamedType) string {
	if p := t.ImportPrefix(); p != nil {
		return p.Name().Lexeme() + "." + t.Name().Lexeme()
	}
	return t.Name().Lexeme()
}

// bodyMayCompleteNormallyRange is the range checkForBodyMayCompleteNormally reports at.
func bodyMayCompleteNormallyRange(errorNode SyntacticEntity) SourceRange {
	switch n := errorNode.(type) {
	case *ast.ConstructorDeclaration:
		return constructorErrorRange(n)
	case *ast.BlockFunctionBody:
		b := n.Block().LeftBracket()
		return NewSourceRange(b.Offset, b.Length())
	}
	offset, length := diagnostic.Span(errorNode)
	return NewSourceRange(offset, length)
}

// constructorErrorRange is ConstructorDeclarationImpl.errorRange.
func constructorErrorRange(n *ast.ConstructorDeclaration) SourceRange {
	var startOffset, startEnd int
	switch {
	case n.TypeName() != nil:
		startOffset, startEnd = n.TypeName().Offset(), n.TypeName().End()
	case n.NewKeyword() != nil:
		startOffset, startEnd = n.NewKeyword().Offset, n.NewKeyword().End()
	default:
		startOffset, startEnd = n.FactoryKeyword().Offset, n.FactoryKeyword().End()
	}
	end := startEnd
	if n.Name() != nil {
		end = n.Name().End()
	}
	return NewSourceRange(startOffset, end-startOffset)
}

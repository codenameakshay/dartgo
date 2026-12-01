package resolve

import (
	"strings"

	"github.com/codenameakshay/dartgo/internal/ast"
	. "github.com/codenameakshay/dartgo/internal/model"
	"github.com/codenameakshay/dartgo/internal/scanner"
	"github.com/codenameakshay/dartgo/internal/typeinfer"
)

// Extensions of the analyzer's dart/ast/extensions.dart and utilities.

func ExpressionImplExtension_typeOrThrow(e ast.Expression) TypeImpl {
	t := expressionSemanticType(e)
	if t == nil {
		panic("No type: " + e.ToSource())
	}
	return t
}

func ExpressionExtension_typeOrThrow(e ast.Expression) TypeImpl {
	return ExpressionImplExtension_typeOrThrow(e)
}

func TypeAnnotationImplExtension_typeOrThrow(t ast.TypeAnnotation) TypeImpl {
	ty := t.Type()
	if ty == nil {
		panic("No type: " + nodeSource(t))
	}
	return ty
}

func TypeAnnotationExtension_typeOrThrow(t ast.TypeAnnotation) TypeImpl {
	return TypeAnnotationImplExtension_typeOrThrow(t)
}

func IdentifierImplExtension_toNamedType(id ast.Identifier, question *scanner.Token, typeArguments *ast.TypeArgumentList) *ast.NamedType {
	n := ast.ToNamedType(id, question, typeArguments)
	switch id := id.(type) {
	case *ast.PrefixedIdentifier:
		n.ImportPrefix().SetElement(id.Prefix().Element())
		n.SetElement(id.Identifier().Element())
	case *ast.SimpleIdentifier:
		n.SetElement(id.Element())
	}
	return n
}

func NamedTypeExtension_qualifiedName(n *ast.NamedType) string {
	if p := n.ImportPrefix(); p != nil {
		return p.Name().Lexeme() + "." + n.Name().Lexeme()
	}
	return n.Name().Lexeme()
}

func FormalParameterExtension_isOfLocalFunction(p ast.FormalParameter) bool {
	for n := p.Parent(); n != nil; n = n.Parent() {
		if _, ok := n.(ast.FunctionBody); ok {
			return true
		}
	}
	return false
}

func RecordTypeAnnotationExtension_fields(node *ast.RecordTypeAnnotation) []ast.RecordTypeAnnotationField {
	var out []ast.RecordTypeAnnotationField
	for _, f := range node.PositionalFields().Slice() {
		out = append(out, f)
	}
	if nf := node.NamedFields(); nf != nil {
		for _, f := range nf.Fields().Slice() {
			out = append(out, f)
		}
	}
	return out
}

func IterableOfStringExtension_commaSeparatedWithAnd(s []string) string {
	switch len(s) {
	case 0:
		return ""
	case 1:
		return s[0]
	case 2:
		return s[0] + " and " + s[1]
	}
	return strings.Join(s[:len(s)-1], ", ") + ", and " + s[len(s)-1]
}

func nodeSource(n ast.Node) string {
	var b strings.Builder
	for t := n.BeginToken(); t != nil; t = t.Next {
		if b.Len() > 0 {
			b.WriteByte(' ')
		}
		b.WriteString(t.Lexeme())
		if t == n.EndToken() {
			break
		}
	}
	return b.String()
}

// AstNodeWithNameScopeMixin is a node that carries its own name scope.
type AstNodeWithNameScopeMixin interface {
	NameScope() Scope
}

type SwitchStatementCaseGroup = *ast.SwitchStatementCaseGroup
type LocalVariableInfo = *ast.LocalVariableInfo

func NewLocalVariableInfo() LocalVariableInfo { return &ast.LocalVariableInfo{} }

// The shared type analyzer's pattern helpers under the analyzer's names.
type RecordPatternField[N comparable, P comparable] = typeinfer.SharedRecordPatternField[N, P]

func NewRecordPatternField(name *string, node ASTAstNodeImpl, pattern DartPatternImpl) RecordPatternField[ASTAstNodeImpl, DartPatternImpl] {
	return typeinfer.NewSharedRecordPatternField[ASTAstNodeImpl, DartPatternImpl](name, node, pattern)
}

func NewMapPatternEntry(key ASTExpressionImpl, value DartPatternImpl) typeinfer.SharedMapPatternEntry[ASTExpressionImpl, DartPatternImpl] {
	return typeinfer.NewSharedMapPatternEntry[ASTExpressionImpl, DartPatternImpl](key, value)
}

// AST constructors under the analyzer's names; tool/portgen passes named
// arguments in name order.

var (
	NewConstructorNameImpl                   = ast.NewConstructorName
	NewConstructorReferenceImpl              = ast.NewConstructorReference
	NewDotShorthandConstructorInvocationImpl = ast.NewDotShorthandConstructorInvocation
	NewDotShorthandPropertyAccessImpl        = ast.NewDotShorthandPropertyAccess
	NewFunctionExpressionInvocationImpl      = ast.NewFunctionExpressionInvocation
	NewFunctionReferenceImpl                 = ast.NewFunctionReference
	NewImportPrefixReferenceImpl             = ast.NewImportPrefixReference
	NewInstanceCreationExpressionImpl        = ast.NewInstanceCreationExpression
	NewMethodInvocationImpl                  = ast.NewMethodInvocation
	NewNamedTypeImpl                         = ast.NewNamedType
	NewPrefixedIdentifierImpl                = ast.NewPrefixedIdentifier
	NewPropertyAccessImpl                    = ast.NewPropertyAccess
	NewSimpleIdentifierImpl                  = ast.NewSimpleIdentifier
	NewTypeLiteralImpl                       = ast.NewTypeLiteral
)

func NewExtensionOverrideImpl(argumentList *ast.ArgumentList, element ExtensionElementImpl, importPrefix *ast.ImportPrefixReference, name *scanner.Token, typeArguments *ast.TypeArgumentList) *ast.ExtensionOverride {
	n := ast.NewExtensionOverride(argumentList, importPrefix, name, typeArguments)
	n.SetElement(element)
	return n
}

func NewImplicitCallReferenceImpl(element MethodElement, expression ast.Expression, typeArgumentTypes []DartType, typeArguments *ast.TypeArgumentList) *ast.ImplicitCallReference {
	n := ast.NewImplicitCallReference(expression, typeArguments)
	n.SetElement(element)
	n.SetTypeArgumentTypes(typeArgumentTypes)
	return n
}

// VerifySuperFormalParameters is verifySuperFormalParameters
// (error/super_formal_parameters_verifier.dart).
type VerifySuperFormalParametersResult = *verifySuperFormalParametersResult

type verifySuperFormalParametersResult struct {
	positionalArgumentCount int
	namedArgumentNames      []string
}

func (r *verifySuperFormalParametersResult) PositionalArgumentCount() int {
	return r.positionalArgumentCount
}
func (r *verifySuperFormalParametersResult) NamedArgumentNames() []string {
	return r.namedArgumentNames
}

func VerifySuperFormalParameters(diagnosticReporter DiagnosticReporter, formalParameterList *ast.FormalParameterList, hasExplicitPositionalArguments bool) VerifySuperFormalParametersResult {
	result := &verifySuperFormalParametersResult{namedArgumentNames: []string{}}
	for _, parameter := range formalParameterList.Parameters().Slice() {
		if p, ok := parameter.(*ast.SuperFormalParameter); ok {
			fragment := p.DeclaredFragment()
			if p.IsNamed() {
				if name := fragment.Name(); name != nil {
					result.namedArgumentNames = append(result.namedArgumentNames, *name)
				}
			} else {
				result.positionalArgumentCount++
				if hasExplicitPositionalArguments {
					diagnosticReporter.Report(PositionalSuperFormalParameterWithPositionalArgument.At(p.Name()))
				}
			}
		}
	}
	return result
}

// V1 exposes the legacy super-reference type. V2 wraps a bare super in an
// InvalidSuperExpression whose semantic type is invalid, without changing that
// projected child. Keep the distinction when feeding types into inference.
func expressionSemanticType(e ast.Expression) TypeImpl {
	if _, ok := e.(*ast.SuperExpression); ok {
		receiver := false
		switch parent := e.Parent().(type) {
		case *ast.PropertyAccess:
			receiver = parent.Target() == e
		case *ast.MethodInvocation:
			receiver = parent.Target() == e
		case *ast.BinaryExpression:
			operator := parent.Operator().Type
			receiver = parent.LeftOperand() == e && ((operator.IsUserDefinableOperator && operator.IsBinaryOperator) || operator == TokenType_BANG_EQ)
		case *ast.PrefixExpression:
			receiver = parent.Operand() == e && (parent.Operator().Type == TokenType_MINUS || parent.Operator().Type == scanner.TokenTypeTilde)
		case *ast.FunctionExpressionInvocation:
			receiver = parent.Function() == e
		case *ast.IndexExpression:
			receiver = parent.Target() == e
		}
		if !receiver {
			return InvalidTypeImpl_instance
		}
	}
	return e.StaticType()
}

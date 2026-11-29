//go:build verifyport

package verify

import (
	"github.com/codenameakshay/dartgo/internal/ast"
	. "github.com/codenameakshay/dartgo/internal/model"
	"github.com/codenameakshay/dartgo/internal/scanner"
)

// Members of the analyzer's AST classes that internal/ast does not have; fixerrs.py
// turns x.M(...) into nodeM(x, ...) where the compiler reports M missing.

func nodeElement(n ast.Node) Element {
	if e, ok := n.(interface{ Element() Element }); ok {
		return e.Element()
	}
	return nil
}

func nodeCorrespondingParameter(n ast.Node) InternalFormalParameterElement {
	if a, ok := n.(ast.Argument); ok {
		return ast.ArgumentCorrespondingParameter(a)
	}
	if e, ok := n.(ast.Expression); ok {
		return ast.CorrespondingParameter(e)
	}
	return nil
}

// nodeDeclaredFragment is Declaration.declaredFragment.
func nodeDeclaredFragment(n ast.Node) Fragment {
	if d, ok := n.(interface{ DeclaredFragment() Fragment }); ok {
		return d.DeclaredFragment()
	}
	switch d := n.(type) {
	case *ast.ClassDeclaration:
		return nilFragment(d.DeclaredFragment())
	case *ast.ClassTypeAlias:
		return nilFragment(d.DeclaredFragment())
	case *ast.EnumDeclaration:
		return nilFragment(d.DeclaredFragment())
	case *ast.MixinDeclaration:
		return nilFragment(d.DeclaredFragment())
	case *ast.ExtensionDeclaration:
		return nilFragment(d.DeclaredFragment())
	case *ast.ExtensionTypeDeclaration:
		return nilFragment(d.DeclaredFragment())
	case *ast.FunctionDeclaration:
		return nilFragment(d.DeclaredFragment())
	case *ast.FunctionTypeAlias:
		return nilFragment(d.DeclaredFragment())
	case *ast.GenericTypeAlias:
		return nilFragment(d.DeclaredFragment())
	case *ast.MethodDeclaration:
		return nilFragment(d.DeclaredFragment())
	case *ast.ConstructorDeclaration:
		return nilFragment(d.DeclaredFragment())
	case *ast.VariableDeclaration:
		return nilFragment(d.DeclaredFragment())
	case *ast.EnumConstantDeclaration:
		return nilFragment(d.DeclaredFragment())
	case *ast.TypeParameter:
		return nilFragment(d.DeclaredFragment())
	case ast.FormalParameter:
		return nilFragment(d.DeclaredFragment())
	}
	return nil
}

func nilFragment[F Fragment](f F) Fragment {
	if isNilNode(f) {
		return nil
	}
	return f
}

// nodeErrorRange is ConstructorDeclaration.errorRange and PrimaryConstructorDeclaration.errorRange.
func nodeErrorRange(n ast.Node) SourceRange {
	switch n := n.(type) {
	case *ast.ConstructorDeclaration:
		var start, end SyntacticEntity
		if t := n.TypeName(); t != nil {
			start = t
		} else if k := n.NewKeyword(); k != nil {
			start = k
		} else {
			start = n.FactoryKeyword()
		}
		end = start
		if name := n.Name(); name != nil {
			end = name
		}
		return NewSourceRange(nodeOffset(start), nodeEnd(end)-nodeOffset(start))
	case *ast.PrimaryConstructorDeclaration:
		start := n.BeginToken()
		end := start.End()
		if c := n.ConstructorName(); c != nil {
			end = c.End()
		}
		return NewSourceRange(start.Offset, end-start.Offset)
	}
	panic("verify: errorRange of a non-constructor")
}

// nodeSourceRange is the sourceRange of a node or token.
func nodeSourceRange(n any) SourceRange {
	offset, length := entitySpan(n)
	return NewSourceRange(offset, length)
}

func nodeOffset(n any) int {
	offset, _ := entitySpan(n)
	return offset
}

func nodeLength(n any) int {
	_, length := entitySpan(n)
	return length
}

func nodeEnd(n any) int {
	offset, length := entitySpan(n)
	return offset + length
}

func prefixIsDeferred(e Element) bool {
	if p, ok := e.(PrefixElement); ok {
		for _, f := range p.Fragments() {
			if f.(PrefixFragment).IsDeferred() {
				return true
			}
		}
	}
	return false
}

// nodeIsDeferred is NamedType.isDeferred and PrefixedIdentifier.isDeferred.
func nodeIsDeferred(n ast.Node) bool {
	switch n := n.(type) {
	case *ast.NamedType:
		if p := n.ImportPrefix(); p != nil {
			return prefixIsDeferred(p.Element())
		}
	case *ast.PrefixedIdentifier:
		return prefixIsDeferred(n.Prefix().Element())
	}
	return false
}

// nodeImmediatelyNegated is IntegerLiteral.immediatelyNegated.
func nodeImmediatelyNegated(n *ast.IntegerLiteral) bool {
	p, ok := n.Parent().(*ast.PrefixExpression)
	return ok && p.Operator().Type == scanner.TokenTypeMinus
}

// CanBeConst is InstanceCreationExpression.canBeConst and
// DotShorthandConstructorInvocation.canBeConst: the constant verifier's verdict on
// the expression made const. internal/constant sets it.
var CanBeConst func(n ast.Expression) bool

func nodeCanBeConst(n ast.Expression) bool { return CanBeConst != nil && CanBeConst(n) }

// nodeFunctionType is GenericTypeAlias.functionType.
func nodeFunctionType(n *ast.GenericTypeAlias) *ast.GenericFunctionType {
	f, _ := n.Type().(*ast.GenericFunctionType)
	return f
}

// nodeRepresentationFormalParameter is ExtensionTypeDeclaration.representationFormalParameter.
func nodeRepresentationFormalParameter(n *ast.ExtensionTypeDeclaration) *ast.RegularFormalParameter {
	pc, ok := n.NamePart().(*ast.PrimaryConstructorDeclaration)
	if !ok {
		return nil
	}
	ps := pc.FormalParameters().Parameters().Slice()
	if len(ps) == 0 {
		return nil
	}
	p, _ := ps[0].(*ast.RegularFormalParameter)
	return p
}

// nodeVariablePattern is DartPattern.variablePattern.
func nodeVariablePattern(n ast.Node) ast.VariablePattern {
	switch n := n.(type) {
	case *ast.CastPattern:
		return nodeVariablePattern(n.Pattern())
	case *ast.NullAssertPattern:
		return nodeVariablePattern(n.Pattern())
	case *ast.NullCheckPattern:
		return nodeVariablePattern(n.Pattern())
	case *ast.ParenthesizedPattern:
		return nodeVariablePattern(n.Pattern())
	case ast.VariablePattern:
		return n
	}
	return nil
}

// nodeInDeclarationContext is SimpleIdentifier.inDeclarationContext.
func nodeInDeclarationContext(n *ast.SimpleIdentifier) bool {
	switch p := n.Parent().(type) {
	case *ast.ImportDirective:
		return p.Prefix() == n
	case *ast.Label:
		switch p.Parent().(type) {
		case ast.Statement, *ast.SwitchCase, *ast.SwitchDefault, *ast.SwitchPatternCase:
			return true
		}
	}
	return false
}

// nodeParameterFragments is FormalParameterList.parameterFragments.
func nodeParameterFragments(n *ast.FormalParameterList) []FormalParameterFragmentImpl {
	var out []FormalParameterFragmentImpl
	for _, p := range n.Parameters().Slice() {
		out = append(out, p.DeclaredFragment())
	}
	return out
}

func nodeToSource(n ast.Node) string { return ast.ToSource(n) }

func nodeFinalKeyword(n ast.Node) *scanner.Token {
	if f, ok := n.(interface{ FinalKeyword() *scanner.Token }); ok {
		return f.FinalKeyword()
	}
	if f, ok := n.(interface{ FinalOrVarKeyword() *scanner.Token }); ok {
		if k := f.FinalOrVarKeyword(); k != nil && k.Keyword() == scanner.KeywordFinal {
			return k
		}
	}
	return nil
}

func nodeFinalOrVarKeyword(n ast.Node) *scanner.Token {
	if f, ok := n.(interface{ FinalOrVarKeyword() *scanner.Token }); ok {
		return f.FinalOrVarKeyword()
	}
	return nil
}

func nodeIsConst(n ast.Node) bool {
	if c, ok := n.(interface{ IsConst() bool }); ok {
		return c.IsConst()
	}
	return false
}

// nodeNodeCovering is CompilationUnit.nodeCovering.
func nodeNodeCovering(unit ast.Node, offset, length int) ast.Node {
	end := offset + length
	if offset < 0 || end > unit.End() {
		return nil
	}
	cur := unit
	for {
		var next ast.Node
		for _, e := range ast.NamedChildEntities(cur) {
			if c := e.Node; c != nil && c.Offset() <= offset && end <= c.End() {
				next = c
				break
			}
		}
		if next == nil {
			return cur
		}
		cur = next
	}
}

// nodeSlice is a NodeList's items; nil for a null list.
func nodeSlice[T ast.Node](l *ast.NodeList[T]) []T {
	if l == nil {
		return nil
	}
	return l.Slice()
}

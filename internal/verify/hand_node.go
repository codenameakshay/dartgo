package verify

import (
	"reflect"

	"github.com/codenameakshay/dartgo/internal/ast"
	. "github.com/codenameakshay/dartgo/internal/model"
	"github.com/codenameakshay/dartgo/internal/scanner"
	"github.com/codenameakshay/dartgo/internal/tosource"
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

func nodeToSource(n ast.Node) string { return tosource.ToSource(n) }

func nodeFinalKeyword(n ast.Node) *scanner.Token {
	if f, ok := n.(interface{ FinalKeyword() *scanner.Token }); ok {
		return f.FinalKeyword()
	}
	if f, ok := n.(interface{ FinalOrVarKeyword() *scanner.Token }); ok {
		if k := f.FinalOrVarKeyword(); k != nil && k.Keyword() == scanner.KeywordFinal {
			return k
		}
	}
	if f, ok := n.(interface{ ConstFinalOrVarKeyword() *scanner.Token }); ok {
		if k := f.ConstFinalOrVarKeyword(); k != nil && k.Keyword() == scanner.KeywordFinal {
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

// nodeNodeCovering is CompilationUnit.nodeCovering (named parameters in name order: length, offset).
func nodeNodeCovering(unit ast.Node, length, offset int) ast.Node {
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

// ImportDirectiveImpl_areSyntacticallyIdenticalExceptUri is ImportDirectiveImpl.areSyntacticallyIdenticalExceptUri.
func ImportDirectiveImpl_areSyntacticallyIdenticalExceptUri(node1, node2 ast.NamespaceDirective) bool {
	i1, ok1 := node1.(*ast.ImportDirective)
	i2, ok2 := node2.(*ast.ImportDirective)
	if ok1 && ok2 {
		var p1, p2 *string
		if p := i1.Prefix(); p != nil {
			n := p.Name()
			p1 = &n
		}
		if p := i2.Prefix(); p != nil {
			n := p.Name()
			p2 = &n
		}
		if (p1 == nil) != (p2 == nil) || p1 != nil && *p1 != *p2 {
			return false
		}
	}
	sameNames := func(a, b []*ast.SimpleIdentifier) bool {
		if len(a) != len(b) {
			return false
		}
		for i := range a {
			if a[i].Name() != b[i].Name() {
				return false
			}
		}
		return true
	}
	c1, c2 := node1.Combinators().Slice(), node2.Combinators().Slice()
	if len(c1) != len(c2) {
		return false
	}
	for i := range c1 {
		switch a := c1[i].(type) {
		case *ast.HideCombinator:
			b, ok := c2[i].(*ast.HideCombinator)
			if !ok || !sameNames(a.HiddenNames().Slice(), b.HiddenNames().Slice()) {
				return false
			}
		case *ast.ShowCombinator:
			b, ok := c2[i].(*ast.ShowCombinator)
			if !ok || !sameNames(a.ShownNames().Slice(), b.ShownNames().Slice()) {
				return false
			}
		default:
			return false
		}
	}
	return true
}

// visitChildrenWithHooks is AstNode.visitChildrenWithHooks: the children in order,
// where a hook takes the child (or the node list) of its parameter type in place
// of visitor. A hook's child is the node's getter result of that type.
func visitChildrenWithHooks(node ast.Node, visitor any, hooks ...any) {
	nv := reflect.ValueOf(node)
	type hook struct {
		fn    reflect.Value
		value any
		list  bool
		done  bool
	}
	var hs []*hook
	for _, h := range hooks {
		if h == nil || reflect.ValueOf(h).IsNil() {
			continue
		}
		fn := reflect.ValueOf(h)
		p := fn.Type().In(0)
		for i := 0; i < nv.NumMethod(); i++ {
			m := nv.Method(i)
			if m.Type().NumIn() == 0 && m.Type().NumOut() == 1 && m.Type().Out(0) == p && nv.Type().Method(i).Name != "Parent" {
				v := m.Call(nil)[0]
				if v.Kind() == reflect.Pointer && v.IsNil() || v.Kind() == reflect.Interface && v.IsNil() {
					continue
				}
				_, isList := v.Interface().(interface{ Len() int })
				hs = append(hs, &hook{fn: fn, value: v.Interface(), list: isList})
				break
			}
		}
	}
	for _, e := range ast.NamedChildEntities(node) {
		c := e.Node
		if c == nil {
			continue
		}
		handled := false
		for _, h := range hs {
			if h.list {
				items := reflect.ValueOf(h.value).MethodByName("Slice").Call(nil)[0]
				for i := 0; i < items.Len(); i++ {
					if items.Index(i).Interface() == any(c) {
						handled = true
						if !h.done {
							h.done = true
							h.fn.Call([]reflect.Value{reflect.ValueOf(h.value)})
						}
					}
				}
			} else if h.value == any(c) {
				handled = true
				h.fn.Call([]reflect.Value{reflect.ValueOf(h.value)})
			}
		}
		if !handled {
			c.Accept(visitor)
		}
	}
}

// nodeListAccept is NodeList.accept: each node in order.
func nodeListAccept[T ast.Node](l *ast.NodeList[T], visitor any) {
	for _, n := range l.Slice() {
		n.Accept(visitor)
	}
}

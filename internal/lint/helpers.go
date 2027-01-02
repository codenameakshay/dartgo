package lint

import (
	"sort"
	"strings"

	"github.com/codenameakshay/dartgo/internal/ast"
	"github.com/codenameakshay/dartgo/internal/features"
	"github.com/codenameakshay/dartgo/internal/model"
	"github.com/codenameakshay/dartgo/internal/scanner"
	"github.com/codenameakshay/dartgo/internal/sdkver"
)

func ancestor[N ast.Node](node ast.Node) N {
	for p := node.Parent(); p != nil; p = p.Parent() {
		if result, ok := p.(N); ok {
			return result
		}
	}
	var zero N
	return zero
}

type lintWalk func(ast.Node) bool

func (v lintWalk) VisitNode(n ast.Node) {
	if v(n) {
		n.VisitChildren(v)
	}
}

func nullLiteral(e ast.Expression) bool {
	if e == nil {
		return false
	}
	_, ok := e.UnParenthesized().(*ast.NullLiteral)
	return ok
}

func underscores(s string) bool { return s != "" && strings.Trim(s, "_") == "" }

func privateToken(t *scanner.Token) bool {
	return t != nil && strings.HasPrefix(t.Lexeme(), "_")
}

func (c *context) feature(f *features.Feature) bool {
	set := c.library.Files[0].Unit.FeatureSet()
	return set != nil && set.IsEnabled(f)
}

func (c *context) line(offset int) int {
	starts := c.file.Unit.LineInfo().LineStarts
	return sort.Search(len(starts), func(i int) bool { return starts[i] > offset })
}

func elementOf(e ast.Expression) model.Element {
	if n, ok := e.(interface{ Element() model.Element }); ok {
		return n.Element()
	}
	return nil
}

func elementIs(e model.Element, name, uri string) bool {
	return e != nil && e.Name() != nil && *e.Name() == name && e.Library() != nil && e.Library().Uri() == uri
}

func implements(t model.DartType, name, uri string) bool {
	return hasInterface(t, func(e model.Element) bool { return elementIs(e, name, uri) })
}

func elementInNamedLibrary(e model.Element, name, library string) bool {
	return e != nil && e.Name() != nil && *e.Name() == name && e.Library() != nil && e.Library().Name() != nil && *e.Library().Name() == library
}

func extendsClass(t model.DartType, name, library string) bool {
	seen := map[model.InterfaceElement]bool{}
	it, ok := t.(model.InterfaceType)
	for ok && !seen[it.Element().(model.InterfaceElement)] {
		e := it.Element().(model.InterfaceElement)
		if elementInNamedLibrary(e, name, library) {
			return true
		}
		seen[e] = true
		it = it.Superclass()
		ok = it != nil
	}
	return false
}

// implementsInterface mirrors the linter's typeForInterfaceCheck and isSameAs.
func implementsInterface(t model.DartType, name, library string) bool {
	for {
		p, ok := t.(model.TypeParameterType)
		if !ok {
			break
		}
		t = p.Bound()
	}
	if t == nil {
		return false
	}
	if !sdkver.Before(3, 12, 0) {
		t = t.ExtensionTypeErasure()
	}
	return hasInterface(t, func(e model.Element) bool {
		return elementInNamedLibrary(e, name, library)
	})
}

func hasInterface(t model.DartType, match func(model.Element) bool) bool {
	it, ok := t.(model.InterfaceType)
	if !ok {
		return false
	}
	if match(it.Element()) {
		return true
	}
	for _, super := range it.Element().(model.InterfaceElement).AllSupertypes() {
		if match(super.Element()) {
			return true
		}
	}
	return false
}

func onParameters(r *registry, check func(*context, ast.FormalParameter)) {
	on(r, func(c *context, n *ast.RegularFormalParameter) { check(c, n) })
	on(r, func(c *context, n *ast.FieldFormalParameter) { check(c, n) })
	on(r, func(c *context, n *ast.SuperFormalParameter) { check(c, n) })
}

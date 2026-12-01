package resolve

import (
	"net/url"
	"strings"

	"github.com/codenameakshay/dartgo/internal/ast"
	"github.com/codenameakshay/dartgo/internal/features"
	. "github.com/codenameakshay/dartgo/internal/model"
)

// bindDocImports binds the V1 directive in each library documentation import.
// The graph supplies only successfully loaded libraries, so match by URI rather
// than index (an unresolved import must not shift the following bindings).
func bindDocImports(unit *ast.CompilationUnit, fragment LibraryFragmentImpl, libraries []LibraryElement, parent DocImportScope) []LibraryImportImpl {
	base, err := url.Parse(fragment.Source().Uri())
	if err != nil {
		return nil
	}
	var comment *ast.Comment
	for _, directive := range unit.Directives().Slice() {
		switch d := directive.(type) {
		case *ast.LibraryDirective:
			comment = d.DocumentationComment()
		case *ast.PartOfDirective:
			if !unit.FeatureSet().IsEnabled(features.FeatureEnhanced_parts) {
				return nil
			}
			comment = d.DocumentationComment()
		default:
			continue
		}
		break
	}
	if comment == nil {
		return nil
	}
	var imports []LibraryImportImpl
	prefixes := map[string]*boundDocPrefix{}
	for _, doc := range comment.DocImports() {
		directive := doc.Import
		literal, ok := directive.Uri().(*ast.SimpleStringLiteral)
		if !ok {
			continue
		}
		relative, err := url.Parse(literal.Value())
		if err != nil {
			continue
		}
		uri := base.ResolveReference(relative).String()
		if base.Opaque != "" && !relative.IsAbs() {
			// Dart treats package: URIs as hierarchical paths; net/url treats
			// them as opaque and would discard the package name.
			pathBase := &url.URL{Path: "/" + base.Opaque}
			uri = base.Scheme + ":" + strings.TrimPrefix(pathBase.ResolveReference(relative).String(), "/")
		}
		var imported LibraryElementImpl
		var source Source
		for _, library := range libraries {
			candidate := library.FirstFragment().(LibraryFragmentImpl).Source()
			if candidate.Uri() == uri {
				imported = library.(LibraryElementImpl)
				source = candidate
				break
			}
		}
		{
			var combinators []NamespaceCombinator
			for _, node := range directive.Combinators().Slice() {
				switch n := node.(type) {
				case *ast.ShowCombinator:
					c := NewShowElementCombinatorImpl()
					c.SetOffset(n.Keyword().Offset)
					c.SetEnd(n.End())
					var names []string
					for _, name := range n.ShownNames().Slice() {
						names = append(names, name.Name())
					}
					c.SetShownNames(names)
					combinators = append(combinators, c)
				case *ast.HideCombinator:
					c := NewHideElementCombinatorImpl()
					c.SetOffset(n.Keyword().Offset)
					c.SetEnd(n.End())
					var names []string
					for _, name := range n.HiddenNames().Slice() {
						names = append(names, name.Name())
					}
					c.SetHiddenNames(names)
					combinators = append(combinators, c)
				}
			}
			var resolvedURI DirectiveUri = NewDirectiveUriWithRelativeUriImpl(relative.String(), literal.Value())
			if imported != nil {
				resolvedURI = NewDirectiveUriWithLibraryImpl(imported, relative.String(), literal.Value(), source)
			}
			var prefixFragment PrefixFragmentImpl
			var prefix *boundDocPrefix
			if name := directive.Prefix(); name != nil {
				text, offset := name.Name(), name.Offset()
				prefixFragment = NewPrefixFragmentImpl(nil, directive.DeferredKeyword() != nil, &text, &offset)
				prefixFragment.SetOffset(offset)
				prefixFragment.SetEnclosingFragment(fragment)
				prefix = prefixes[text]
				if prefix == nil {
					var enclosing DocImportPrefixElementImpl
					if parent != nil {
						enclosing = parent.LookupPrefix(text)
					}
					prefix = &boundDocPrefix{DocImportPrefixElementImpl: NewDocImportPrefixElementImpl(enclosing, prefixFragment, text)}
					prefixes[text] = prefix
				} else {
					prefix.AddFragment(prefixFragment)
				}
				prefixFragment.SetElement(prefix)
				name.SetElement(prefix)
			}
			element := NewLibraryImportImpl(combinators, directive.ImportKeyword().Offset, false, prefixFragment, resolvedURI)
			element.SetLibraryFragment(fragment)
			directive.SetLibraryImport(element)
			imports = append(imports, element)
			if prefix != nil {
				prefix.imports = append(prefix.imports, element)
			}
		}
	}
	for _, prefix := range prefixes {
		var enclosing PrefixScope
		if p := prefix.EnclosingPrefix(); p != nil && !prefixFragmentDeferred(prefix.imports) {
			enclosing = p.Scope().(PrefixScope)
		}
		prefix.scope = NewPrefixScope(fragment, prefix.imports, enclosing, prefix)
	}
	return imports
}

// The generated model eagerly builds a prefix scope before imports are attached.
// Keep the documentation prefix's scope with its completed import group.
type boundDocPrefix struct {
	DocImportPrefixElementImpl
	imports []LibraryImportImpl
	scope   PrefixScope
}

func (p *boundDocPrefix) Scope() Scope { return p.scope }

func (p *boundDocPrefix) Imports() []LibraryImport {
	result := make([]LibraryImport, len(p.imports))
	for i, item := range p.imports {
		result[i] = item
	}
	return result
}

func prefixFragmentDeferred(imports []LibraryImportImpl) bool {
	for _, imp := range imports {
		if imp.Prefix().(PrefixFragmentImpl).IsDeferred() {
			return true
		}
	}
	return false
}

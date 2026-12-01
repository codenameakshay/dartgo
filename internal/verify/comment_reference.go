package verify

import (
	"sort"

	"github.com/codenameakshay/dartgo/internal/ast"
	"github.com/codenameakshay/dartgo/internal/diagnostic"
	. "github.com/codenameakshay/dartgo/internal/model"
)

// Comment components are identifier leaves in the retained V1 expression.
func checkCommentReference(reporter DiagnosticReporter, reference CommentReference) {
	var components []ASTSimpleIdentifier
	var collect func(ast.Node)
	collect = func(n ast.Node) {
		if id, ok := n.(ASTSimpleIdentifier); ok {
			components = append(components, id)
			return
		}
		for _, child := range ast.NamedChildEntities(n) {
			if child.Node != nil {
				collect(child.Node)
			}
		}
	}
	collect(reference)
	libraryNames := func(libraries []LibraryElement) string {
		unique := map[string]bool{}
		for _, library := range libraries {
			if library != nil {
				unique[library.Uri()] = true
			}
		}
		names := make([]string, 0, len(unique))
		for uri := range unique {
			names = append(names, uri)
		}
		sort.Strings(names)
		return IterableOfStringExtension_quotedAndCommaSeparatedWithAnd(names)
	}
	if len(components) == 1 {
		if prefix, ok := components[0].Element().(PrefixElement); ok {
			libraries := prefix.ScopeLibraries()
			if len(libraries) > 1 {
				reporter.Report(diagnostic.AmbiguousCommentReferencePrefix.WithArguments()(libraryNames(libraries), components[0].Name()).At(components[0]))
			}
			return
		}
	}
	for _, component := range components {
		if element, ok := component.Element().(MultiplyDefinedElementImpl); ok {
			var libraries []LibraryElement
			for _, conflicting := range element.ConflictingElements() {
				if library := conflicting.Library(); library != nil {
					libraries = append(libraries, library)
				}
			}
			reporter.Report(diagnostic.AmbiguousCommentReferenceName.WithArguments()(libraryNames(libraries), component.Name()).At(component))
		}
	}
}

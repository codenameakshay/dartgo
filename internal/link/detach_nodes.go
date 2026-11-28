package link

import (
	"github.com/codenameakshay/dartgo/internal/ast"
	. "github.com/codenameakshay/dartgo/internal/model"
)

// detachRetainedNodes is the linker's in-memory part of detach_nodes.dart.
// Keep the original syntax for the printer; do not sanitize it for serialization.
func detachRetainedNodes(library LibraryElementImpl) {
	detach := func(value any) {
		if node, ok := value.(ast.Node); ok && !isNilNode(node) {
			ast.DetachFromUnit(node)
		}
	}
	detachMetadata := func(metadata Metadata) {
		for _, annotation := range metadata.Annotations() {
			detach(annotation.(ElementAnnotationImpl).AnnotationAst())
		}
	}
	var visit func(Fragment)
	visit = func(fragment Fragment) {
		detachMetadata(fragment.Metadata())
		switch f := fragment.(type) {
		case VariableFragmentImpl:
			detach(f.ConstantInitializer())
		case ConstructorFragmentImpl:
			for _, initializer := range f.ConstantInitializers() {
				detach(initializer)
			}
		}
		for _, child := range fragment.Children() {
			visit(child)
		}
	}
	detachMetadata(library.Metadata())
	for _, fragment := range library.Internal().Fragments() {
		visit(fragment)
		for _, directive := range fragment.LibraryImports() {
			detachMetadata(directive.Metadata())
		}
		for _, directive := range fragment.LibraryExports() {
			detachMetadata(directive.Metadata())
		}
		for _, directive := range fragment.Parts() {
			detachMetadata(directive.Metadata())
		}
	}
}

package verify

import (
	"strings"

	"github.com/codenameakshay/dartgo/internal/ast"
	"github.com/codenameakshay/dartgo/internal/diagnostic"
	. "github.com/codenameakshay/dartgo/internal/model"
)

// VerifyJsInterop mirrors analyzer's JsInteropVerifier, including its deliberately
// narrow dart:js_interop representation check (not legacy @staticInterop types).
func VerifyJsInterop(unit *ast.CompilationUnit, reporter DiagnosticReporter) {
	for _, declaration := range unit.Declarations().Slice() {
		extension, ok := declaration.(*ast.ExtensionTypeDeclaration)
		if !ok || extension.DeclaredFragment() == nil {
			continue
		}
		element, ok := extension.DeclaredFragment().Element().(ExtensionTypeElement)
		if !ok || !isInteropExtensionType(element) {
			continue
		}
		for _, member := range extension.Body().Members().Slice() {
			constructor, ok := member.(*ast.ConstructorDeclaration)
			if !ok || constructor.ExternalKeyword() == nil {
				continue
			}
			for _, annotation := range constructor.Metadata().Slice() {
				if metadata := annotation.ElementAnnotation(); metadata != nil && metadata.IsJS() {
					reporter.Report(diagnostic.JsInteropExtensionConstructorJsAnnotationHasNoEffect.At(annotation.Name()))
				}
			}
		}
	}
}

func isInteropExtensionType(element ExtensionTypeElement) bool {
	visited := map[ExtensionTypeElement]bool{}
	for {
		if visited[element] {
			return false
		}
		visited[element] = true
		if name := element.Name(); name != nil && strings.HasPrefix(*name, "JS") && element.Library().Uri() == "dart:js_interop" {
			return true
		}
		representation, ok := element.Representation().Type().(InterfaceType)
		if !ok {
			return false
		}
		next, ok := representation.Element().(ExtensionTypeElement)
		if !ok {
			return false
		}
		element = next
	}
}

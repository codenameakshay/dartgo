package lint

import (
	"github.com/codenameakshay/dartgo/internal/ast"
	"github.com/codenameakshay/dartgo/internal/diagnostic"
	"github.com/codenameakshay/dartgo/internal/verify"
)

var codeAnalyzerToBeDeprecatedUse = &diagnostic.Code{
	Name: "analyzer_to_be_deprecated_use", UniqueName: "analyzer_to_be_deprecated_use",
	Problem:    "'{0}' is to be deprecated, and should be used only by declarations that are also to be deprecated.{1}",
	Correction: "Try using the replacement, or annotating the enclosing declaration with '@ToBeDeprecated'.",
	Type:       diagnostic.TypeLint, NumParameters: 2,
}

func registerAnalyzerToBeDeprecatedUse() {
	defineNode(codeAnalyzerToBeDeprecatedUse, func(c *context, _ *ast.CompilationUnit) {
		verify.VisitToBeDeprecatedUses(c.library, c.file, func(at any, name string, message *string) {
			details := ""
			if message != nil {
				details = " " + *message
			}
			c.report(codeAnalyzerToBeDeprecatedUse, at, name, details)
		})
	})
}

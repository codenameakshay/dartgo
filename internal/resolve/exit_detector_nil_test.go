package resolve

import (
	"testing"

	"github.com/codenameakshay/dartgo/internal/ast"
	"github.com/codenameakshay/dartgo/internal/astbuilder"
	"github.com/codenameakshay/dartgo/internal/features"
)

// A try statement without a finally block hands the detector a nil *Block inside a
// non-nil interface; use_build_context_synchronously crashed on it (localsend).
func TestExitDetectorTryWithoutFinally(t *testing.T) {
	set := features.Latest()
	src := "void f() { try { g(); } catch (_) { return; } }"
	res := astbuilder.ParseFile(src, set, set, features.Version{Major: 3, Minor: 13})
	fn := res.Unit.Declarations().Slice()[0].(*ast.FunctionDeclaration)
	body := fn.FunctionExpression().Body().(*ast.BlockFunctionBody)
	try := body.Block().Statements().Slice()[0]
	if ExitDetector_exits(try) {
		t.Fatal("a try whose body completes normally does not exit")
	}
}

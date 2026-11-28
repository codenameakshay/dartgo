package oracleprint

import (
	"strconv"
	"strings"

	"github.com/codenameakshay/dartgo/internal/ast"
)

// ResolvedUnitText is oracle/lib/resolved_dump.dart's resolvedNodeText with its default
// configuration: the unit printed with offsets and parameter elements, then the unit's
// invalid nodes.
func ResolvedUnitText(unit *ast.CompilationUnit) string {
	var b strings.Builder
	sink := NewTreeStringSink("", &b)
	p := &astPrinter{sink: sink, ep: NewElementPrinter(NewElementPrinterConfiguration(), sink), params: true}
	p.node(unit)
	if invalid := unit.InvalidNodes(); len(invalid) > 0 {
		sink.WritelnWithIndent("invalidNodes")
		sink.WithIndent(func() {
			for _, n := range invalid {
				sink.WritelnWithIndent(n.NodeKind().String() + "Impl [" + strconv.Itoa(n.Offset()) + ", " + strconv.Itoa(n.End()) + ")")
			}
		})
	}
	return b.String()
}

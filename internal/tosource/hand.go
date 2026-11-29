// Package tosource is the analyzer's ToSourceVisitor (AstNode.toSource).
package tosource

import (
	"reflect"
	"strings"

	"github.com/codenameakshay/dartgo/internal/ast"
)

// ToSource is AstNode.toSource: the node printed by the analyzer's ToSourceVisitor.
func ToSource(n ast.Node) string {
	var b strings.Builder
	n.Accept(NewToSourceVisitor(&b))
	return b.String()
}

type AstVisitor interface{}

func (this *toSourceVisitorObj) _w(o any) {
	b := this.f_sink.(*strings.Builder)
	switch o := o.(type) {
	case string:
		b.WriteString(o)
	default:
		b.WriteString(rtStr(o))
	}
}

// listNodes is the nodes of a NodeList of any element type (none for nil).
func listNodes(list any) []ast.Node {
	l, ok := list.(interface{ Nodes() []ast.Node })
	if !ok || isNilNode(l) {
		return nil
	}
	return l.Nodes()
}

func isNilNode(x any) bool {
	if x == nil {
		return true
	}
	v := reflect.ValueOf(x)
	return v.Kind() == reflect.Pointer && v.IsNil()
}

type NodeList[T ast.Node] = *ast.NodeList[T]

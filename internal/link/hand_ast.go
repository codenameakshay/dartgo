//go:build wip

package link

import (
	"reflect"

	"github.com/codenameakshay/dartgo/internal/ast"
	"github.com/codenameakshay/dartgo/internal/model"
)

func isNilNode(x any) bool {
	if x == nil {
		return true
	}
	v := reflect.ValueOf(x)
	return v.Kind() == reflect.Pointer && v.IsNil()
}

// acceptNode is node.accept(visitor) for a node, a nil node or a NodeList.
func acceptNode(v any, x any) {
	if isNilNode(x) {
		return
	}
	switch t := x.(type) {
	case ast.NodeSequence:
		for _, n := range t.Nodes() {
			n.Accept(v)
		}
	case ast.Node:
		t.Accept(v)
	}
}

type NodeList[T ast.Node] = *ast.NodeList[T]

type NodeListImpl[T ast.Node] = *ast.NodeList[T]

type AstVisitor interface{}

// declaredFragment is the analyzer's Declaration.declaredFragment, which the Go
// nodes declare with a type per node.
func declaredFragment(n ast.Node) model.FragmentImpl {
	m := reflect.ValueOf(n).MethodByName("DeclaredFragment")
	if !m.IsValid() {
		return nil
	}
	f, _ := m.Call(nil)[0].Interface().(model.FragmentImpl)
	return f
}

//go:build wip

package link

import (
	"fmt"
	"reflect"
	"sync"

	"github.com/codenameakshay/dartgo/internal/ast"
)

func isNilNode(x any) bool {
	if x == nil {
		return true
	}
	v := reflect.ValueOf(x)
	return v.Kind() == reflect.Pointer && v.IsNil()
}

type visitKey struct {
	t reflect.Type
	k ast.NodeKind
}

var visitMethods sync.Map

// dispatchVisit calls the Visit<Kind> method of visitor on n. A visitor without
// one panics, as the analyzer's ThrowingAstVisitor throws.
func dispatchVisit(visitor any, n ast.Node) {
	t := reflect.TypeOf(visitor)
	key := visitKey{t, n.NodeKind()}
	m, ok := visitMethods.Load(key)
	if !ok {
		meth, found := t.MethodByName("Visit" + n.NodeKind().String())
		if found {
			m = meth
		} else {
			m = (*reflect.Method)(nil)
		}
		visitMethods.Store(key, m)
	}
	meth, found := m.(reflect.Method)
	if !found {
		panic(fmt.Sprintf("%T does not visit %s", visitor, n.NodeKind()))
	}
	meth.Func.Call([]reflect.Value{reflect.ValueOf(visitor), reflect.ValueOf(n)})
}

// acceptNode is node.accept(visitor) for a node, a nil node or a NodeList.
func acceptNode(v any, x any) {
	if isNilNode(x) {
		return
	}
	switch t := x.(type) {
	case ast.NodeSequence:
		for _, n := range t.Nodes() {
			dispatchVisit(v, n)
		}
	case ast.Node:
		dispatchVisit(v, t)
	}
}

type NodeList[T ast.Node] = *ast.NodeList[T]

type NodeListImpl[T ast.Node] = *ast.NodeList[T]

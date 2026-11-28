package ast

import (
	"fmt"
	"reflect"
	"sync"
)

type visitKey struct {
	t reflect.Type
	k NodeKind
}

var visitMethods sync.Map

func dispatchVisit(visitor any, n Node) {
	t := reflect.TypeOf(visitor)
	key := visitKey{t, n.NodeKind()}
	m, ok := visitMethods.Load(key)
	if !ok {
		meth, found := t.MethodByName("Visit" + n.NodeKind().String())
		if found {
			m = &meth
		} else {
			m = (*reflect.Method)(nil)
		}
		visitMethods.Store(key, m)
	}
	meth := m.(*reflect.Method)
	if meth == nil {
		if nv, ok := visitor.(NodeVisitor); ok {
			nv.VisitNode(n)
			return
		}
		panic(fmt.Sprintf("%T does not visit %s", visitor, n.NodeKind()))
	}
	meth.Func.Call([]reflect.Value{reflect.ValueOf(visitor), reflect.ValueOf(n)})
}

// NodeVisitor is a visitor that handles every node kind it has no Visit<Kind>
// method for, as the analyzer's RecursiveAstVisitor does.
type NodeVisitor interface {
	VisitNode(n Node)
}

func visitChildren(visitor any, n Node) {
	for _, e := range n.ChildEntities() {
		if e.Node != nil {
			e.Node.Accept(visitor)
		}
	}
}

// Accept visits every element of the list.
func (l *NodeList[E]) Accept(visitor any) any {
	for _, e := range l.elems {
		e.Accept(visitor)
	}
	return nil
}

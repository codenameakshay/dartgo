package ast

import (
	"fmt"
	"reflect"
	"sync"
)

type visitKey struct {
	t      reflect.Type
	k      NodeKind
	inStmt bool
}

var visitMethods sync.Map

// GeneralizingVisitor marks a visitor as the analyzer's GeneralizingAstVisitor:
// a node kind it has no Visit<Kind> method for goes to the method of its
// nearest supertype that it has (Visit<Category>), and finally VisitNode.
type GeneralizingVisitor interface {
	GeneralizingAstVisitor()
}

func lookupVisit(t reflect.Type, name string) *reflect.Method {
	if meth, ok := t.MethodByName("Visit" + name); ok {
		return &meth
	}
	return nil
}

func dispatchVisit(visitor any, n Node) any {
	t := reflect.TypeOf(visitor)
	_, inStmt := n.Parent().(*FunctionDeclarationStatement)
	inStmt = inStmt && n.NodeKind() == KindFunctionDeclaration
	key := visitKey{t, n.NodeKind(), inStmt}
	m, ok := visitMethods.Load(key)
	if !ok {
		name := n.NodeKind().String()
		meth := lookupVisit(t, name)
		if _, gen := visitor.(GeneralizingVisitor); gen && meth == nil {
			if inStmt {
				name = "Node"
				meth = lookupVisit(t, name)
			}
			for meth == nil && name != "Node" && name != "" {
				name = generalizingParent[name]
				meth = lookupVisit(t, name)
			}
		}
		m = meth
		visitMethods.Store(key, m)
	}
	meth := m.(*reflect.Method)
	if meth == nil {
		if nv, ok := visitor.(NodeVisitor); ok {
			nv.VisitNode(n)
			return nil
		}
		panic(fmt.Sprintf("%T does not visit %s", visitor, n.NodeKind()))
	}
	in := []reflect.Value{reflect.ValueOf(visitor), reflect.ValueOf(n)}
	// Visit methods may take more parameters (the resolver's context type), which
	// Accept passes as their zero values, the analyzer's defaults.
	for i := 2; i < meth.Type.NumIn(); i++ {
		in = append(in, reflect.Zero(meth.Type.In(i)))
	}
	out := meth.Func.Call(in)
	if len(out) == 0 {
		return nil
	}
	return out[0].Interface()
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

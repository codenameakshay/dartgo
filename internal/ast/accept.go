package ast

import (
	"fmt"
	"reflect"
	"sync"
	"sync/atomic"

	"github.com/codenameakshay/dartgo/internal/scanner"
)

type visitFn func(visitor any, n Node) any

// visitTable holds, for one visitor type, the resolved visit function of each
// node kind, plus one slot for a function declaration statement's declaration.
type visitTable [len(kindNames) + 1]atomic.Pointer[visitFn]

var (
	visitTables   atomic.Pointer[map[reflect.Type]*visitTable]
	visitTablesMu sync.Mutex
)

func visitTableOf(t reflect.Type) *visitTable {
	if m := visitTables.Load(); m != nil {
		if tab, ok := (*m)[t]; ok {
			return tab
		}
	}
	visitTablesMu.Lock()
	defer visitTablesMu.Unlock()
	old := visitTables.Load()
	if old != nil {
		if tab, ok := (*old)[t]; ok {
			return tab
		}
	}
	next := map[reflect.Type]*visitTable{}
	if old != nil {
		for k, v := range *old {
			next[k] = v
		}
	}
	tab := new(visitTable)
	next[t] = tab
	visitTables.Store(&next)
	return tab
}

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

const (
	shapeNone = iota
	shapeVoid
	shapeAny
	shapeBool
)

var anyType = reflect.TypeFor[any]()

func visitShapeOf(mt reflect.Type) int {
	switch {
	case mt.NumOut() == 0:
		return shapeVoid
	case mt.NumOut() == 1 && mt.Out(0) == anyType:
		return shapeAny
	case mt.NumOut() == 1 && mt.Out(0) == reflect.TypeFor[bool]():
		return shapeBool
	}
	return shapeNone
}

func dispatchVisit(visitor any, n Node) any {
	kind := n.NodeKind()
	slot := int(kind)
	inStmt := false
	if kind == KindFunctionDeclaration {
		_, inStmt = n.Parent().(*FunctionDeclarationStatement)
		if inStmt {
			slot = len(kindNames)
		}
	}
	tab := visitTableOf(reflect.TypeOf(visitor))
	if f := tab[slot].Load(); f != nil {
		return (*f)(visitor, n)
	}
	fn := buildVisit(reflect.TypeOf(visitor), visitor, kind, inStmt)
	tab[slot].Store(&fn)
	return fn(visitor, n)
}

func buildVisit(t reflect.Type, visitor any, kind NodeKind, inStmt bool) visitFn {
	name := kind.String()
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
	if meth == nil {
		return func(visitor any, n Node) any {
			if nv, ok := visitor.(NodeVisitor); ok {
				nv.VisitNode(n)
				return nil
			}
			panic(fmt.Sprintf("%T does not visit %s", visitor, n.NodeKind()))
		}
	}
	if meth.Name == "Visit"+kind.String() {
		if fn := fastVisit[kind](meth.Type); fn != nil {
			return fn
		}
	}
	// Visit methods may take more parameters (the resolver's context type), which
	// Accept passes as their zero values, the analyzer's defaults.
	extra := make([]reflect.Value, 0, meth.Type.NumIn())
	for i := 2; i < meth.Type.NumIn(); i++ {
		extra = append(extra, reflect.Zero(meth.Type.In(i)))
	}
	call := meth.Func.Call
	if meth.Type.IsVariadic() {
		call = meth.Func.CallSlice
	}
	return func(visitor any, n Node) any {
		in := make([]reflect.Value, 2, 2+len(extra))
		in[0], in[1] = reflect.ValueOf(visitor), reflect.ValueOf(n)
		out := call(append(in, extra...))
		if len(out) == 0 {
			return nil
		}
		return out[0].Interface()
	}
}

// NodeVisitor is a visitor that handles every node kind it has no Visit<Kind>
// method for, as the analyzer's RecursiveAstVisitor does.
type NodeVisitor interface {
	VisitNode(n Node)
}

// offsetOrder notes whether the offsets of the tokens and nodes given to it
// never decrease. Like sourceOrdered, it reads no offset when given only one.
type offsetOrder struct {
	pt        *scanner.Token
	pn        Node
	count     int
	last      int
	unordered bool
}

func (c *offsetOrder) token(t *scanner.Token) { c.step(t, nil) }

func (c *offsetOrder) node(n Node) { c.step(nil, n) }

func (c *offsetOrder) step(t *scanner.Token, n Node) {
	switch c.count {
	case 0:
		c.pt, c.pn, c.count = t, n, 1
		return
	case 1:
		c.last = entityOffset(c.pt, c.pn)
		c.count = 2
	}
	cur := entityOffset(t, n)
	if cur < c.last {
		c.unordered = true
	}
	c.last = cur
}

func entityOffset(t *scanner.Token, n Node) int {
	if t != nil {
		return t.Offset
	}
	return n.Offset()
}

// visitChildren is the generic walk. Generated nodes walk their fields in
// grammar order instead, and come here only when that is not source order.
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

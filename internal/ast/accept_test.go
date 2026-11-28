package ast

import (
	"fmt"
	"slices"
	"sync"
	"testing"

	"github.com/codenameakshay/dartgo/internal/scanner"
)

type recorder struct{ seen []Node }

func (r *recorder) VisitNode(n Node) { r.seen = append(r.seen, n) }

func legacyChildren(n Node) (nodes []Node, ok bool) {
	defer func() { ok = recover() == nil }()
	for _, e := range n.ChildEntities() {
		if e.Node != nil {
			nodes = append(nodes, e.Node)
		}
	}
	return nodes, true
}

func TestVisitChildrenMatchesChildEntities(t *testing.T) {
	for _, k := range NodeKinds {
		n := dummyOfKind(k, true)
		want, ok := legacyChildren(n)
		if !ok {
			continue
		}
		r := &recorder{}
		n.VisitChildren(r)
		if !slices.Equal(r.seen, want) {
			t.Errorf("%v: VisitChildren visited %d nodes, ChildEntities has %d (or the order differs)", k, len(r.seen), len(want))
		}
	}
}

func orderedArgs(n int) *ArgumentList {
	tok := func(off int) *scanner.Token { return scanner.NewToken(scanner.TokenTypeIdentifier, off, nil) }
	args := make([]Argument, n)
	for i := range args {
		args[i] = NewSimpleIdentifier(tok(1 + i))
	}
	return NewArgumentList(args, tok(0), tok(n+1))
}

func TestVisitChildrenOrdered(t *testing.T) {
	l := orderedArgs(3)
	if !l.childrenInOrder() {
		t.Fatal("source-ordered children reported unordered")
	}
	r := &recorder{}
	l.VisitChildren(r)
	if len(r.seen) != 3 || r.seen[0] != Node(l.Arguments().At(0)) {
		t.Fatalf("visited %v", r.seen)
	}
}

type voidV struct{ n int }

func (v *voidV) VisitSimpleIdentifier(*SimpleIdentifier) { v.n++ }

type anyV struct{}

func (anyV) VisitSimpleIdentifier(n *SimpleIdentifier) any { return n.NodeKind() }

type boolV struct{}

func (boolV) VisitSimpleIdentifier(*SimpleIdentifier) bool { return true }

type extraV struct{}

func (extraV) VisitSimpleIdentifier(n *SimpleIdentifier, s string, i int) string {
	return fmt.Sprint(n.NodeKind(), s == "", i)
}

type strV struct{}

func (strV) VisitSimpleIdentifier(*SimpleIdentifier) string { return "s" }

func TestAcceptShapes(t *testing.T) {
	id := dummySimpleIdentifier(false)
	v := &voidV{}
	for range 2 {
		if id.Accept(v) != nil {
			t.Error("void must return nil")
		}
		if id.Accept(anyV{}) != KindSimpleIdentifier {
			t.Error("any return")
		}
		if id.Accept(boolV{}) != true {
			t.Error("bool return")
		}
		if got := id.Accept(extraV{}); got != "SimpleIdentifier true 0" {
			t.Errorf("extra params: %v", got)
		}
		if id.Accept(strV{}) != "s" {
			t.Error("string return")
		}
	}
	if v.n != 2 {
		t.Errorf("void visitor ran %d times", v.n)
	}
	if id.Accept(&recorder{}) != nil {
		t.Error("VisitNode fallback")
	}
	defer func() {
		if got := fmt.Sprint(recover()); got != "ast.anyV does not visit Block" {
			t.Errorf("panic message %q", got)
		}
	}()
	dummyBlock(false).Accept(anyV{})
}

type genericVisitor[T comparable] struct{ result T }

func (v *genericVisitor[T]) VisitSimpleIdentifier(*SimpleIdentifier) any { return v.result }

type promotedVisitor[T comparable] struct{ *genericVisitor[T] }

type variadicContextVisitor struct{}

func (variadicContextVisitor) VisitSimpleIdentifier(_ *SimpleIdentifier, ctx *int, flags ...string) bool {
	return ctx == nil && len(flags) == 0
}

func TestAcceptDefaultsVariadicContext(t *testing.T) {
	id := dummySimpleIdentifier(false)
	for range 2 {
		if got := id.Accept(variadicContextVisitor{}); got != true {
			t.Errorf("default context = %v, want true", got)
		}
	}
}

func TestAcceptConcurrentPromotedGenericMethods(t *testing.T) {
	id := dummySimpleIdentifier(false)
	var workers sync.WaitGroup
	start := make(chan struct{})
	for i := range 32 {
		workers.Add(1)
		go func() {
			defer workers.Done()
			v := promotedVisitor[int]{&genericVisitor[int]{result: i}}
			s := fmt.Sprint(i)
			w := promotedVisitor[string]{&genericVisitor[string]{result: s}}
			<-start
			for range 10 {
				if got := id.Accept(v); got != i {
					t.Errorf("promoted int method = %v, want %d", got, i)
				}
				if got := id.Accept(w); got != s {
					t.Errorf("promoted string method = %v, want %q", got, s)
				}
			}
		}()
	}
	close(start)
	workers.Wait()
}

func BenchmarkAcceptVoid(b *testing.B) {
	id, v := dummySimpleIdentifier(false), &voidV{}
	b.ReportAllocs()
	for range b.N {
		id.Accept(v)
	}
}

func BenchmarkAcceptAny(b *testing.B) {
	id := dummySimpleIdentifier(false)
	b.ReportAllocs()
	for range b.N {
		id.Accept(anyV{})
	}
}

func BenchmarkAcceptExtraParams(b *testing.B) {
	id := dummySimpleIdentifier(false)
	b.ReportAllocs()
	for range b.N {
		id.Accept(extraV{})
	}
}

func BenchmarkVisitChildren(b *testing.B) {
	l, v := orderedArgs(4), &voidV{}
	b.ReportAllocs()
	for range b.N {
		l.VisitChildren(v)
	}
}

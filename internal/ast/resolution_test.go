package ast

import "testing"

type generalizingProbe struct{ seen []string }

func (*generalizingProbe) GeneralizingAstVisitor() {}

func (p *generalizingProbe) VisitIdentifier(n Identifier) bool {
	p.seen = append(p.seen, "Identifier")
	return true
}

func (p *generalizingProbe) VisitExpression(n Expression) bool {
	p.seen = append(p.seen, "Expression")
	n.VisitChildren(p)
	return false
}

func (p *generalizingProbe) VisitNode(n Node) bool {
	p.seen = append(p.seen, "Node")
	return false
}

func TestGeneralizingDispatchAndResult(t *testing.T) {
	p := &generalizingProbe{}
	if got := dummySimpleIdentifier(false).Accept(p); got != true {
		t.Fatalf("SimpleIdentifier result %v", got)
	}
	paren := NewParenthesizedExpression(dummySimpleIdentifier(false), dummyToken(), dummyToken())
	if got := paren.Accept(p); got != false {
		t.Fatalf("ParenthesizedExpression result %v", got)
	}
	dummySwitchStatement(false).Accept(p)
	want := []string{"Identifier", "Expression", "Identifier", "Node"}
	if len(p.seen) != len(want) {
		t.Fatalf("seen %v, want %v", p.seen, want)
	}
	for i := range want {
		if p.seen[i] != want[i] {
			t.Fatalf("seen %v, want %v", p.seen, want)
		}
	}
}

func TestMemberGroups(t *testing.T) {
	empty := func() *SwitchDefault { return NewSwitchDefault(dummyToken(), dummyToken(), nil, nil) }
	full := func() *SwitchDefault {
		return NewSwitchDefault(dummyToken(), dummyToken(), []*Label{dummyLabel(false)}, []Statement{dummyBlock(false)})
	}
	s := NewSwitchStatement(dummySimpleIdentifier(false), dummyToken(), dummyToken(),
		[]SwitchMember{empty(), full(), empty(), full(), empty()}, dummyToken(), dummyToken(), dummyToken())
	g := s.MemberGroups()
	if len(g) != 3 || len(g[0].Members) != 2 || !g[0].HasLabels || len(g[1].Members) != 2 || len(g[2].Members) != 1 || g[2].HasLabels {
		t.Fatalf("groups %+v", g)
	}
	if &s.MemberGroups()[0] != &g[0] {
		t.Fatal("groups are recomputed")
	}
}

func TestResolutionState(t *testing.T) {
	l := dummySetOrMapLiteral(false)
	if l.IsMap() || l.IsSet() {
		t.Fatal("literal starts resolved")
	}
	l.BecomeMap()
	if !l.IsMap() {
		t.Fatal("BecomeMap")
	}

	b := dummyBreakStatement(false)
	target := dummyBlock(false)
	b.SetTarget(target)
	if target.Parent() == Node(b) {
		t.Fatal("break target became a child")
	}

	paren := NewParenthesizedExpression(dummySimpleIdentifier(false), dummyToken(), dummyToken())
	repl := dummySimpleIdentifier(false)
	ReplaceWith(paren.Expression(), repl)
	if paren.Expression() != Expression(repl) || repl.Parent() != Node(paren) {
		t.Fatal("ReplaceWith")
	}

	m := NewOrderedMap[int]()
	m.Set("b", 1)
	m.Set("a", 2)
	m.Set("b", 3)
	if k := m.Keys(); len(k) != 2 || k[0] != "b" || m.Values()[0] != 3 {
		t.Fatalf("ordered map %v %v", m.Keys(), m.Values())
	}
}

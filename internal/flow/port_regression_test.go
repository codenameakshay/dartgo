package flow

import (
	"sync"
	"testing"
)

func TestSSADebugIDsAreStableAcrossConcurrentAnalyses(t *testing.T) {
	nodes := make([]SsaNode, 32)
	names := make([]string, len(nodes))
	for i := range nodes {
		nodes[i] = NewSsaNode(nil)
	}
	var wg sync.WaitGroup
	for i := range nodes {
		wg.Add(1)
		go func() {
			defer wg.Done()
			names[i] = nodes[i].String()
		}()
	}
	wg.Wait()
	seen := map[string]bool{}
	for i, name := range names {
		if seen[name] || nodes[i].String() != name {
			t.Fatalf("SSA debug ID is not stable and unique: %q", name)
		}
		seen[name] = true
	}
}

type zeroFinalOperations struct{ FlowAnalysisOperations[int] }

func (zeroFinalOperations) IsFinal(v int) bool { return v == 0 }

func TestSyntheticPromotionKeysAreNotTheZeroVariable(t *testing.T) {
	assigned := NewAssignedVariables[int, int]()
	keys := assigned.PromotionKeyStore()
	flow := NewFlowAnalysis[int, int, int, int](zeroFinalOperations{}, assigned, TypeAnalyzerOptions{InferenceUpdate4Enabled: true}).(FlowModelHelper)
	if !flow.IsFinal(keys.KeyForVariable(0)) {
		t.Fatal("the actual zero-valued variable is final")
	}
	if flow.IsFinal(keys.ThisPromotionKey()) || flow.IsFinal(keys.MakeTemporaryKey()) {
		t.Fatal("synthetic keys must not inherit finality from a variable")
	}
}

func TestCatchWithNoBindingsDoesNotAllocateVariableKeys(t *testing.T) {
	body := new(int)
	assigned := NewAssignedVariables[*int, *int]()
	assigned.BeginNode()
	assigned.EndNode(body, false)
	flow := NewFlowAnalysis[*int, *int, *int, *int](nil, assigned, TypeAnalyzerOptions{})
	flow.TryCatchStatement_bodyBegin()
	flow.TryCatchStatement_bodyEnd(body)
	keys := assigned.PromotionKeyStore()
	before := keys.MakeTemporaryKey()
	flow.TryCatchStatement_catchBegin(nil, nil)
	if after := keys.MakeTemporaryKey(); after != before+1 {
		t.Fatal("catch without parameters created a variable binding")
	}
	flow.TryCatchStatement_catchEnd()
	flow.TryCatchStatement_end()
}

type pointerFlowLink struct{ FlowLinkObj[*pointerFlowLink] }

func TestFlowLinkReaderAcceptsAConcretePointerLink(t *testing.T) {
	root, leaf := new(pointerFlowLink), new(pointerFlowLink)
	Init_FlowLink(&root.FlowLinkObj, root, 5, nil, nil)
	Init_FlowLink(&leaf.FlowLinkObj, leaf, 5, root, root)
	reader := NewFlowLinkReader[*pointerFlowLink]()
	if got := reader.Get(leaf, 5); got != leaf {
		t.Fatal("reader did not return the newest link")
	}
	if got := reader.Get(nil, 5); got != nil {
		t.Fatal("reader returned a cached link for a nil chain")
	}
	diff := reader.Diff(leaf, root)
	if diff.Ancestor != root || len(diff.Entries) != 1 || diff.Entries[0].Right() != root {
		t.Fatal("diff did not preserve the common ancestor")
	}
}

type valueEqualType struct {
	SharedType
	name string
}

func (v *valueEqualType) Equal(other any) bool {
	o, ok := other.(*valueEqualType)
	return ok && v.name == o.name
}

type equalityOperations struct {
	FlowAnalysisOperations[int]
	declared SharedTypeView
}

func (o equalityOperations) IsSubtypeOf(left, right SharedTypeView) bool {
	return rtEquals(left.Unwrap(), right.Unwrap())
}

func (o equalityOperations) VariableType(int) SharedTypeView { return o.declared }

func TestFlowJoinsEqualTypesFromDifferentInstances(t *testing.T) {
	left := NewSharedTypeView(&valueEqualType{name: "int"})
	right := NewSharedTypeView(&valueEqualType{name: "int"})
	a, b := []SharedTypeView{left}, []SharedTypeView{right}
	if joined := PromotionModel_joinPromotedTypes(a, b, equalityOperations{}); len(joined) != 1 {
		t.Fatal("promotion to the same type on both branches was lost")
	}
	if joined := PromotionModel_joinTested(a, b); len(joined) != 1 {
		t.Fatal("equal tested types were treated as separate types")
	}
}

func TestFlowReportsLatestDemotionForEqualTypes(t *testing.T) {
	declared := NewSharedTypeView(&valueEqualType{name: "num"})
	first := NewSharedTypeView(&valueEqualType{name: "int"})
	second := NewSharedTypeView(&valueEqualType{name: "int"})
	assigned := NewAssignedVariables[int, int]()
	f := NewFlowAnalysis[int, int, int, int](equalityOperations{declared: declared}, assigned, TypeAnalyzerOptions{}).(*_flowAnalysisImplObj[int, int, int, int])
	key := assigned.PromotionKeyStore().KeyForVariable(1)
	latest, older := NewDemoteViaExplicitWrite(1, 9), NewDemoteViaExplicitWrite(1, 8)
	history := NewNonPromotionHistory(second, latest, NewNonPromotionHistory(first, older, nil))
	node := NewSsaNode(nil)
	model := NewPromotionModel(true, history, nil, node, nil, false)
	f.f__current = f.f__current.UpdatePromotionInfo(f, key, model)
	reasons := f.WhyNotPromoted(new_Reference_trivial(false, f.f__current, key, node, declared))()
	if len(reasons) != 1 || reasons[second] != latest {
		t.Fatalf("reasons = %v, want only the most recent write", reasons)
	}
}

func TestReassignMissingAssignmentInfoLeavesDestinationIntact(t *testing.T) {
	assigned := NewAssignedVariables[int, int]()
	assigned.BeginNode()
	assigned.EndNode(2, false)
	want := assigned.GetInfoForNode(2)
	panicked := func() (failed bool) {
		defer func() { failed = recover() != nil }()
		assigned.ReassignInfo(1, 2)
		return false
	}()
	if !panicked {
		t.Fatal("reassigning missing assignment info must fail at the call")
	}
	if found := assigned.GetInfoForNode(2); found != want {
		t.Fatal("failed reassignment changed the destination")
	}
}

func TestWriteCapturedPromotionModelCanBeFormatted(t *testing.T) {
	model := NewPromotionModel_fresh(false, nil)
	const want = "PromotionModel(null, writeCaptured: true)"
	if got := model.String(); got != want {
		t.Fatalf("captured model = %q, want %q", got, want)
	}
}

type reasonVisitor struct {
	NonPromotionReasonVisitor[any, any, any]
}

func (reasonVisitor) VisitDemoteViaExplicitWrite(reason DemoteViaExplicitWrite[any]) any {
	return [2]any{reason.Variable(), reason.Node()}
}

func (reasonVisitor) VisitDemoteViaSuspension(reason DemoteViaSuspension[any]) any {
	return [2]any{reason.Variable(), reason.Node()}
}

func TestTypedDemotionReasonsReachVisitor(t *testing.T) {
	for _, reason := range []NonPromotionReason{NewDemoteViaExplicitWrite(3, "write"), NewDemoteViaSuspension(4, "await")} {
		want := [2]any{3, "write"}
		if _, ok := reason.(DemoteViaSuspension[int]); ok {
			want = [2]any{4, "await"}
		}
		if got := reason.Accept(reasonVisitor{}); got != want {
			t.Errorf("visited %v, want %v", got, want)
		}
	}
}

func TestFlowKeepsIdenticalLookingNodesAndVariablesSeparate(t *testing.T) {
	type ident struct{ name string }
	left, right := &ident{"same"}, &ident{"same"}
	assigned := NewAssignedVariables[*ident, *ident]()
	assigned.Declare(left, false)
	assigned.Declare(right, false)
	for _, node := range []*ident{left, right} {
		assigned.BeginNode()
		assigned.Read(node)
		assigned.EndNode(node, false)
	}
	assigned.Finish()
	keys := assigned.PromotionKeyStore()
	if lk, rk := keys.KeyForVariable(left), keys.KeyForVariable(right); lk == rk {
		t.Fatal("different variables shared a promotion key")
	}
	for _, node := range []*ident{left, right} {
		reads := assigned.GetInfoForNode(node).Read()
		if _, ok := reads[keys.KeyForVariable(node)]; !ok || len(reads) != 1 {
			t.Fatalf("node %p has the wrong reads: %v", node, reads)
		}
	}
}

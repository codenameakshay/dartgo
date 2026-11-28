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

type pointerFlowLink struct{ flowLinkObj[*pointerFlowLink] }

func TestFlowLinkReaderAcceptsAConcretePointerLink(t *testing.T) {
	root, leaf := new(pointerFlowLink), new(pointerFlowLink)
	init_FlowLink(&root.flowLinkObj, root, 5, nil, nil)
	init_FlowLink(&leaf.flowLinkObj, leaf, 5, root, root)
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

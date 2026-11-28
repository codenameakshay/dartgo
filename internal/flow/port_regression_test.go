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

package constant

import (
	"sync"

	. "github.com/codenameakshay/dartgo/internal/model"
)

// Different libraries can be the first users of the same imported constant.
// Keep the dependency walk and publication of all members of a cycle together.
var evaluationMu sync.Mutex

// Hand port of compute.dart: computeConstants evaluates the targets in dependency
// order, reporting cycles.

func init() {
	ComputeConstants = func(_ ConstantEvaluationConfiguration, constants []ConstantEvaluationTarget, declaredVariables DeclaredVariables, featureSet FeatureSet) {
		CComputeConstants(CNewConstantEvaluationConfiguration(), constants, declaredVariables, featureSet)
	}
}

func CComputeConstants(configuration CConstantEvaluationConfiguration, constants []ConstantEvaluationTarget, declaredVariables DeclaredVariables, featureSet FeatureSet) {
	for _, constant := range constants {
		if !targetIsEvaluated(constant) {
			evaluationMu.Lock()
			defer evaluationMu.Unlock()
			computeConstants(configuration, constants, declaredVariables)
			return
		}
	}
}

func computeConstants(configuration CConstantEvaluationConfiguration, constants []ConstantEvaluationTarget, declaredVariables DeclaredVariables) {
	engine := NewConstantEvaluationEngine(configuration, declaredVariables)
	deps := func(t ConstantEvaluationTarget) []ConstantEvaluationTarget {
		var out []ConstantEvaluationTarget
		engine.ComputeDependencies(t, func(d ConstantEvaluationTarget) { out = append(out, d) })
		return out
	}
	evaluateScc := func(scc []ConstantEvaluationTarget) {
		for _, constant := range scc {
			if c, ok := constant.(ConstructorElementImpl); ok {
				c.SetIsCycleFree(false)
			}
			engine.GenerateCycleError(scc, constant)
		}
	}
	for _, constant := range constants {
		walkDependencies(constant, targetIsEvaluated, deps, engine.ComputeConstantValue, evaluateScc)
	}
}

func targetIsEvaluated(t ConstantEvaluationTarget) bool {
	return t.(interface{ IsConstantEvaluated() bool }).IsConstantEvaluated()
}

// targetLibraryFragment is ConstantEvaluationTarget.libraryFragment.
func targetLibraryFragment(t ConstantEvaluationTarget) LibraryFragmentImpl {
	var f any
	switch t := t.(type) {
	case interface{ LibraryFragment() LibraryFragmentImpl }:
		f = t.LibraryFragment()
	case interface{ LibraryFragment() LibraryFragment }:
		f = t.LibraryFragment()
	}
	lf, _ := f.(LibraryFragmentImpl)
	return lf
}

//go:build resolvewip

// Hand port of _fe_analyzer_shared's deferred_function_literal_heuristic.dart
// with its DependencyWalker (util/dependency_walker.dart); the translation of
// the F-bounded generics does not compile.

package resolve

// FunctionLiteralDependencies plans the stages in which deferred function
// literal arguments are type inferred. DeferredParamInfo must be a ParamInfo.
type FunctionLiteralDependencies[TypeVariable comparable, ParamInfo any, DeferredParamInfo any] interface {
	PlanReconciliationStages() [][]DeferredParamInfo
	TypeVarsFreeInParamParams(param DeferredParamInfo) []TypeVariable
	TypeVarsFreeInParamReturns(param ParamInfo) []TypeVariable
	is_FunctionLiteralDependencies()
}

type functionLiteralDependenciesObj[TypeVariable comparable, ParamInfo any, DeferredParamInfo any] struct {
	self         FunctionLiteralDependencies[TypeVariable, ParamInfo, DeferredParamInfo]
	f_paramNodes []*literalDepNode[ParamInfo]
}

func (this *functionLiteralDependenciesObj[TypeVariable, ParamInfo, DeferredParamInfo]) is_FunctionLiteralDependencies() {
}

// literalDepNode is _Node: a parameter, the parameters it depends on, and the
// Tarjan bookkeeping of DependencyWalker's Node.
type literalDepNode[ParamInfo any] struct {
	param              ParamInfo
	stageNum           int
	evaluated          bool
	dependencies       []*literalDepNode[ParamInfo]
	deferredParamIndex int // -1: not deferred
	index, lowLink     int
}

// nodeSet is a Dart Set of nodes: insertion ordered.
type nodeSet[ParamInfo any] struct {
	list []*literalDepNode[ParamInfo]
	seen map[*literalDepNode[ParamInfo]]bool
}

func (s *nodeSet[ParamInfo]) add(n *literalDepNode[ParamInfo]) {
	if s.seen == nil {
		s.seen = map[*literalDepNode[ParamInfo]]bool{}
	}
	if !s.seen[n] {
		s.seen[n] = true
		s.list = append(s.list, n)
	}
}

func init_FunctionLiteralDependencies[TypeVariable comparable, ParamInfo any, DeferredParamInfo any](this *functionLiteralDependenciesObj[TypeVariable, ParamInfo, DeferredParamInfo], self FunctionLiteralDependencies[TypeVariable, ParamInfo, DeferredParamInfo], deferredParams []DeferredParamInfo, typeVariables []TypeVariable, unDeferredParams []ParamInfo) {
	this.self = self
	dependingOn := map[TypeVariable]*nodeSet[ParamInfo]{}
	constraining := map[TypeVariable]*nodeSet[ParamInfo]{}
	add := func(m map[TypeVariable]*nodeSet[ParamInfo], v TypeVariable, n *literalDepNode[ParamInfo]) {
		if m[v] == nil {
			m[v] = &nodeSet[ParamInfo]{}
		}
		m[v].add(n)
	}
	for i, param := range deferredParams {
		node := &literalDepNode[ParamInfo]{param: any(param).(ParamInfo), deferredParamIndex: i}
		this.f_paramNodes = append(this.f_paramNodes, node)
		for _, v := range self.TypeVarsFreeInParamParams(param) {
			add(dependingOn, v, node)
		}
		for _, v := range self.TypeVarsFreeInParamReturns(node.param) {
			add(constraining, v, node)
		}
	}
	for _, param := range unDeferredParams {
		node := &literalDepNode[ParamInfo]{param: param, deferredParamIndex: -1}
		this.f_paramNodes = append(this.f_paramNodes, node)
		for _, v := range self.TypeVarsFreeInParamReturns(param) {
			add(constraining, v, node)
		}
	}
	for _, v := range typeVariables {
		if d := dependingOn[v]; d != nil {
			for _, node := range d.list {
				if c := constraining[v]; c != nil {
					node.dependencies = append(node.dependencies, c.list...)
				}
			}
		}
	}
}

func (this *functionLiteralDependenciesObj[TypeVariable, ParamInfo, DeferredParamInfo]) PlanReconciliationStages() [][]DeferredParamInfo {
	var stages [][]*literalDepNode[ParamInfo]
	evaluateScc := func(nodes []*literalDepNode[ParamInfo]) {
		stageNum := 0
		for _, node := range nodes {
			for _, dep := range node.dependencies {
				if dep.evaluated && dep.stageNum >= stageNum {
					stageNum = dep.stageNum + 1
				}
			}
		}
		if len(stages) <= stageNum {
			stages = append(stages, nil)
		}
		for _, node := range nodes {
			node.stageNum = stageNum
			node.evaluated = true
			if node.deferredParamIndex >= 0 {
				stages[stageNum] = append(stages[stageNum], node)
			}
		}
	}
	for _, start := range this.f_paramNodes {
		if start.evaluated {
			continue
		}
		index := 1
		var stack []*literalDepNode[ParamInfo]
		var strongConnect func(node *literalDepNode[ParamInfo])
		strongConnect = func(node *literalDepNode[ParamInfo]) {
			node.index, node.lowLink = index, index
			index++
			stack = append(stack, node)
			for _, dep := range node.dependencies {
				if dep.evaluated || dep == node {
					continue
				}
				if dep.index == 0 {
					strongConnect(dep)
					if dep.lowLink < node.lowLink {
						node.lowLink = dep.lowLink
					}
				} else if dep.index < node.lowLink {
					node.lowLink = dep.index
				}
			}
			if node.lowLink == node.index {
				var scc []*literalDepNode[ParamInfo]
				for {
					other := stack[len(stack)-1]
					stack = stack[:len(stack)-1]
					scc = append(scc, other)
					if other == node {
						break
					}
				}
				evaluateScc(scc)
			}
		}
		strongConnect(start)
	}
	out := make([][]DeferredParamInfo, len(stages))
	for i, stage := range stages {
		sortStableByIndex(stage)
		for _, node := range stage {
			out[i] = append(out[i], any(node.param).(DeferredParamInfo))
		}
	}
	return out
}

func sortStableByIndex[ParamInfo any](stage []*literalDepNode[ParamInfo]) {
	for i := 1; i < len(stage); i++ {
		for j := i; j > 0 && stage[j-1].deferredParamIndex > stage[j].deferredParamIndex; j-- {
			stage[j-1], stage[j] = stage[j], stage[j-1]
		}
	}
}

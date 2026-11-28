//go:build wip

package link

// walkDependencies is DependencyWalker.walk: Tarjan's algorithm over the nodes
// reachable from start that are not evaluated yet, evaluating each component after
// the components it depends on.
func walkDependencies[N comparable](start N, isEvaluated func(N) bool, dependencies func(N) []N, evaluate func(N), evaluateScc func([]N)) {
	if isEvaluated(start) {
		return
	}
	index := 1
	type state struct{ index, lowLink int }
	states := map[N]*state{}
	deps := map[N][]N{}
	var stack []N
	var strongConnect func(node N)
	strongConnect = func(node N) {
		hasTrivialCycle := false
		st := &state{index, index}
		index++
		states[node] = st
		stack = append(stack, node)
		d, ok := deps[node]
		if !ok {
			d = dependencies(node)
			deps[node] = d
		}
		for _, dependency := range d {
			if isEvaluated(dependency) {
				continue
			}
			if node == dependency {
				hasTrivialCycle = true
			} else if ds := states[dependency]; ds == nil {
				strongConnect(dependency)
				if l := states[dependency].lowLink; l < st.lowLink {
					st.lowLink = l
				}
			} else if ds.index < st.lowLink {
				st.lowLink = ds.index
			}
		}
		if st.lowLink == st.index {
			if stack[len(stack)-1] == node {
				stack = stack[:len(stack)-1]
				if hasTrivialCycle {
					evaluateScc([]N{node})
				} else {
					evaluate(node)
				}
				return
			}
			var scc []N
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

func (this *_implementsWalkerObj) Walk(start _ImplementsNode) {
	walkDependencies(start, func(n _ImplementsNode) bool { return n.IsEvaluated() },
		func(n _ImplementsNode) []_ImplementsNode { return n.ComputeDependencies() }, this.self.Evaluate, this.self.EvaluateScc)
}

func (this *_walkerObj) Walk(start _Node) {
	walkDependencies(start, func(n _Node) bool { return n.IsEvaluated() },
		func(n _Node) []_Node { return n.ComputeDependencies() }, this.self.Evaluate, this.self.EvaluateScc)
}

func (this *simplyBoundedDependencyWalkerObj) Walk(start SimplyBoundedNode) {
	walkDependencies(start, func(n SimplyBoundedNode) bool { return n.IsEvaluated() },
		func(n SimplyBoundedNode) []SimplyBoundedNode { return n.ComputeDependencies() }, this.self.Evaluate, this.self.EvaluateScc)
}

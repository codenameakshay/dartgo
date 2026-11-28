// Port of back_end/solver.dart.
package format

const maxAttempts = 10000

type Solver struct {
	cache            *SolutionCache
	pageWidth        int
	leadingIndent    int
	subsequentIndent int
	queue            *priorityQueue
}

// NewSolver takes the subsequent indent explicitly; Dart defaults it to the leading indent.
func NewSolver(cache *SolutionCache, pageWidth, leadingIndent, subsequentIndent int) *Solver {
	return &Solver{cache, pageWidth, leadingIndent, subsequentIndent, newPriorityQueue()}
}

func (s *Solver) Format(root Piece, rootState *State) *Solution {
	solution := NewSolution(s.cache, root, s.pageWidth, s.leadingIndent, s.subsequentIndent, rootState)
	s.queue.add(solution)
	best := solution
	attempts := 0
	for s.queue.isNotEmpty() && attempts < maxAttempts {
		solution := s.queue.removeFirst()
		attempts++
		if solution.IsValid() {
			if solution.Overflow() == 0 {
				best = solution
				break
			}
			if !best.IsValid() || solution.Overflow() < best.Overflow() {
				best = solution
			}
		}
		for _, expanded := range solution.Expand(s.cache, root, s.pageWidth, s.leadingIndent, s.subsequentIndent) {
			s.queue.add(expanded)
		}
	}
	return best
}

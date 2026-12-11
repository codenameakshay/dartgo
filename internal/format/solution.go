// Port of back_end/solution.dart.
package format

type stateNode struct {
	piece  *PieceBase
	state  State
	parent *stateNode
}

type Solution struct {
	pieceStates   *stateNode
	allowedStates map[Piece][]State
	cache         *SolutionCache
	cost          int
	subtreeCost   int
	code          *GroupCode
	isValid       bool
	isDeadEnd     bool
	overflow      int
	expandPieces  []Piece
}

func NewSolution(cache *SolutionCache, root Piece, pageWidth, leadingIndent, subsequentIndent int, rootState *State) *Solution {
	s := newSolution(cache, root, 0, nil, nil, rootState)
	s.format(cache, root, pageWidth, leadingIndent, subsequentIndent)
	return s
}

func newSolution(cache *SolutionCache, root Piece, cost int, pieceStates *stateNode, allowed map[Piece][]State, rootState *State) *Solution {
	var s *Solution
	if cache != nil {
		s = cache.allocSolution()
	} else {
		s = &Solution{}
	}
	s.cache = cache
	s.cost = cost
	s.pieceStates = pieceStates
	s.allowedStates = allowed
	s.isValid = true
	if rootState != nil {
		s.bind(root, *rootState)
	}
	return s
}

func (s *Solution) Cost() int        { return s.cost + s.subtreeCost }
func (s *Solution) Code() *GroupCode { return s.code }
func (s *Solution) IsValid() bool    { return s.isValid }
func (s *Solution) Overflow() int    { return s.overflow }

func (s *Solution) TryBindByPageWidth(piece Piece, pageWidth int) bool {
	if state := piece.FixedStateForPageWidth(pageWidth); state != nil {
		s.bind(piece, *state)
		return true
	}
	return false
}

func (s *Solution) PieceState(piece Piece) State {
	if st, ok := s.PieceStateIfBound(piece); ok {
		return st
	}
	return StateUnsplit
}

func (s *Solution) PieceStateIfBound(piece Piece) (State, bool) {
	return s.lookup(piece.base())
}

func (s *Solution) lookup(b *PieceBase) (State, bool) {
	if b.flags&pieceFlagPinned != 0 {
		return b.pinnedState, true
	}
	for n := s.pieceStates; n != nil; n = n.parent {
		if n.piece == b {
			return n.state, true
		}
	}
	return State{}, false
}

func (s *Solution) IsBound(piece Piece) bool {
	_, ok := s.PieceStateIfBound(piece)
	return ok
}

func (s *Solution) constrain(other Piece, st State) { s.bind(other, st) }

func (s *Solution) AddOverflow(overflow int) { s.overflow += overflow }

func (s *Solution) MergeSubtree(sub *Solution) {
	s.overflow += sub.overflow
	s.subtreeCost += sub.Cost()
}

func (s *Solution) Invalidate(piece Piece) {
	if piece.PinnedState() != nil {
		return
	}
	s.isValid = false
}

func (s *Solution) Expand(cache *SolutionCache, root Piece, pageWidth, leadingIndent, subsequentIndent int) []*Solution {
	if len(s.expandPieces) == 0 {
		return nil
	}
	var solutions []*Solution
	for i, expandPiece := range s.expandPieces {
		states, ok := s.allowedStates[expandPiece]
		if !ok {
			states = expandPiece.AdditionalStates()
		}
		for _, state := range states {
			var allowed map[Piece][]State
			if s.allowedStates != nil {
				allowed = make(map[Piece][]State, len(s.allowedStates))
				for k, v := range s.allowedStates {
					allowed[k] = v
				}
			}
			expanded := newSolution(cache, root, s.cost, s.pieceStates, allowed, nil)

			valid := true
			for j := 0; j < i; j++ {
				expanded.bind(s.expandPieces[j], StateUnsplit)
				if expanded.isDeadEnd {
					valid = false
					break
				}
			}
			if !valid {
				continue
			}

			expanded.bind(expandPiece, state)
			if !expanded.isDeadEnd {
				expanded.format(cache, root, pageWidth, leadingIndent, subsequentIndent)
				if !expanded.isDeadEnd {
					solutions = append(solutions, expanded)
				}
			}
		}
	}
	return solutions
}

func (s *Solution) CompareTo(other *Solution) int {
	if s.Cost() != other.Cost() {
		return cmpInt(s.Cost(), other.Cost())
	}
	if s.overflow != other.overflow {
		return cmpInt(s.overflow, other.overflow)
	}
	var stackBuf [32]*PieceBase
	pieces := stackBuf[:0]
	for n := s.pieceStates; n != nil; n = n.parent {
		pieces = append(pieces, n.piece)
	}
	for i := len(pieces) - 1; i >= 0; i-- {
		a, ok := s.lookup(pieces[i])
		if !ok {
			a = StateUnsplit
		}
		b, ok := other.lookup(pieces[i])
		if !ok {
			b = StateUnsplit
		}
		if a != b {
			return a.CompareTo(b)
		}
	}
	return 0
}

func (s *Solution) format(cache *SolutionCache, root Piece, pageWidth, leadingIndent, subsequentIndent int) {
	writer := NewCodeWriter(pageWidth, leadingIndent, subsequentIndent, cache, s)
	writer.Format(root, false)
	s.code, s.expandPieces = writer.Finish()
	cache.writers = append(cache.writers, writer)
}

func (s *Solution) bind(piece Piece, state State) {
	if s.isDeadEnd {
		return
	}
	bound, isBound := s.PieceStateIfBound(piece)
	switch {
	case !isBound:
		s.cost += piece.StateCost(state)
		if s.cache != nil {
			s.pieceStates = s.cache.allocStateNode(piece.base(), state, s.pieceStates)
		} else {
			s.pieceStates = &stateNode{piece.base(), state, s.pieceStates}
		}
		piece.ApplyConstraints(state, s)
		if !s.isDeadEnd {
			v := &s.cache.bindVisitor
			saved := *v
			v.s, v.piece, v.state = s, piece, state
			if v.fn == nil {
				v.fn = v.visit
			}
			piece.ForEachChild(v.fn)
			v.s, v.piece, v.state = saved.s, saved.piece, saved.state
		}
	case bound != state:
		s.isDeadEnd = true
		s.isValid = false
	}
}

func (s *Solution) constrainOffspring(piece Piece) {
	for _, offspring := range piece.StatefulOffspring() {
		if s.isDeadEnd {
			break
		}
		if bound, ok := s.PieceStateIfBound(offspring); ok {
			if offspring.ContainsNewline(bound) {
				s.isDeadEnd = true
				s.isValid = false
			}
		} else if _, has := s.allowedStates[offspring]; s.allowedStates == nil || !has {
			allowedUnsplit := !offspring.ContainsNewline(StateUnsplit)
			states := offspring.AdditionalStates()
			var remaining []State
			for _, st := range states {
				if !offspring.ContainsNewline(st) {
					remaining = append(remaining, st)
				}
			}
			switch {
			case !allowedUnsplit && len(remaining) == 0:
				s.isDeadEnd = true
				s.isValid = false
			case len(remaining) == 0:
				s.bind(offspring, StateUnsplit)
			case !allowedUnsplit && len(remaining) == 1:
				s.bind(offspring, remaining[0])
			case len(remaining) < len(states):
				if s.allowedStates == nil {
					s.allowedStates = map[Piece][]State{}
				}
				s.allowedStates[offspring] = remaining
			}
		}
	}
}

// bindVisitor is the reusable ForEachChild callback of Solution.bind. bind saves and
// restores its fields around the call because bind recurses through constraints.
type bindVisitor struct {
	s     *Solution
	piece Piece
	state State
	fn    func(Piece)
}

func (v *bindVisitor) visit(child Piece) {
	s := v.s
	if s.isDeadEnd {
		return
	}
	piece, state := v.piece, v.state
	allowed := piece.AllowedChildShapes(state, child)
	if allowed.Length() == 1 && allowed.Contains(ShapeInline) {
		s.constrainOffspring(child)
	}
}

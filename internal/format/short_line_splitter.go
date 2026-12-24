// Port of short/line_splitting/line_splitter.dart, rule_set.dart and
// solve_state_queue.dart.
package format

// lineSplitterMaxAttempts caps the number of attempts of the solver.
//
// If the optimal solution isn't found after this many tries, it just uses the
// best it found so far.
const lineSplitterMaxAttempts = 5000

// LineSplitter takes a set of chunks and determines the best values for its rules in
// order to fit it inside the page boundary.
//
// It starts off with a SolveState where all rules are unbound, which implicitly treats
// them as unsplit, and pulls states off a queue sorted by cost, binding more rules of
// the first line that is too long each time. See line_splitter.dart for why this finds
// the best solution.
type LineSplitter struct {
	writer *LineWriter

	// chunks is the list of chunks being split.
	chunks []*Chunk

	// rules is the set of soft rules whose values are being selected, in the order the
	// chunks use them.
	rules []*Rule

	// blockIndentation is the number of characters of additional indentation to apply to
	// each line.
	blockIndentation int

	queue SolveStateQueue

	// usedNestingLevels and splitSpans are scratch lists of SolveState.
	usedNestingLevels []*NestingLevel
	splitSpans        []*Span

	// states and ints are memory for the solve states. The first usedStates and usedInts
	// are in use.
	states     []*SolveState
	usedStates int
	ints       []int32
	usedInts   int
}

// newLineSplitter returns a splitter for writer that tries to fit chunks into the page
// width. The caller must give it back with release.
func (w *LineWriter) newLineSplitter(chunks []*Chunk, blockIndentation int) *LineSplitter {
	var s *LineSplitter
	if n := len(w.splitters); n != 0 {
		s = w.splitters[n-1]
		w.splitters = w.splitters[:n-1]
	} else {
		s = &LineSplitter{writer: w}
		s.queue.splitter = s
	}
	s.chunks, s.blockIndentation = chunks, blockIndentation

	// Collect the set of rules that we need to select values for. Store the rule's
	// index in the rule so we can get from a chunk to a rule index quickly.
	for _, chunk := range chunks {
		if !s.hasRule(chunk.rule) {
			chunk.rule.index = int32(len(s.rules))
			s.rules = append(s.rules, chunk.rule)
		}
	}

	// Now that every used rule has an index, tell the rules to discard any
	// constraints on unindexed rules.
	for _, rule := range s.rules {
		rule.forgetUnusedRules()
	}
	return s
}

// release makes the memory of s available to other lines.
func (s *LineSplitter) release() {
	s.rules = s.rules[:0]
	s.queue.length = 0
	s.usedStates, s.usedInts = 0, 0
	s.writer.splitters = append(s.writer.splitters, s)
}

// newState returns an empty state.
func (s *LineSplitter) newState() *SolveState {
	if s.usedStates == len(s.states) {
		s.states = append(s.states, &SolveState{})
	}
	state := s.states[s.usedStates]
	s.usedStates++
	*state = SolveState{}
	return state
}

// newInts returns a list of n elements with any value.
func (s *LineSplitter) newInts(n int) []int32 {
	if s.usedInts+n > len(s.ints) {
		s.ints = make([]int32, max(n, 256, min(2*len(s.ints), 1<<16)))
		s.usedInts = 0
	}
	list := s.ints[s.usedInts : s.usedInts+n : s.usedInts+n]
	s.usedInts += n
	return list
}

func (s *LineSplitter) cloneRules(rules RuleSet) RuleSet {
	clone := RuleSet(s.newInts(len(rules)))
	copy(clone, rules)
	return clone
}

// hasRule is whether rule is in rules. The index of a rule that is not may be left over
// from another splitter.
func (s *LineSplitter) hasRule(rule *Rule) bool {
	return rule.index >= 0 && int(rule.index) < len(s.rules) && s.rules[rule.index] == rule
}

// apply determines the best way to split the chunks into lines that fit in the page, if
// possible. The result is valid until the splitter is released.
func (s *LineSplitter) apply() SplitSet {
	// Start with a completely unbound, unsplit solution.
	unbound := RuleSet(s.newInts(len(s.rules)))
	clear(unbound)
	bestSolution := NewSolveState(s, unbound)
	s.queue.add(bestSolution)

	attempts := 0
	for s.queue.length != 0 {
		state := s.queue.removeFirst()

		if state.isBetterThan(bestSolution) {
			bestSolution = state

			// Since we sort solutions by cost the first solution we find that
			// fits is the winner.
			if bestSolution.overflowChars == 0 {
				break
			}
		}

		if attempts > lineSplitterMaxAttempts {
			break
		}
		attempts++

		// Try bumping the rule values for rules whose chunks are on long lines.
		state.expand()
	}

	return bestSolution.splits
}

// RuleSet is an optimized data structure for storing a set of values for some rules.
//
// It is a list whose indices are the indices of the rules. Each element is one more
// than the value the rule is bound to, or zero if it is not bound.
type RuleSet []int32

// contains is whether rule is bound in this set. Hardened rules are implicitly bound.
func (s RuleSet) contains(rule *Rule) bool { return rule.isHardened || s[rule.index] != 0 }

// getValue gets the bound value for rule or ruleUnsplit if it is not bound.
func (s RuleSet) getValue(rule *Rule) int {
	// Hardened rules are implicitly bound.
	if rule.isHardened {
		return rule.fullySplitValue()
	}
	if value := s[rule.index]; value != 0 {
		return int(value) - 1
	}
	return ruleUnsplit
}

// tryBind binds rule to value then checks to see if that violates any constraints.
//
// Returns true if all constraints between the bound rules are valid. Even if not, this
// still modifies the RuleSet.
//
// If an unbound rule gets constrained to ruleMustSplit, it is added to mustSplitRules,
// if that is not nil.
func (s RuleSet) tryBind(rule *Rule, value int, mustSplitRules *[]*Rule) bool {
	s[rule.index] = int32(value) + 1

	// Test this rule against the other rules being bound.
	for i := range rule.constraints {
		c := &rule.constraints[i]
		other := c.other

		// Hardened rules are implicitly bound.
		bound, otherValue := true, 0
		if other.isHardened {
			otherValue = other.fullySplitValue()
		} else if v := s[other.index]; v != 0 {
			otherValue = int(v) - 1
		} else {
			bound = false
		}

		constraint := c.constrain(value)

		if !bound {
			// The other rule is unbound, so see if we can constrain it eagerly to
			// a value now.
			if constraint == ruleMustSplit {
				// If we know the rule has to split and there's only one way it can,
				// just bind that.
				if other.numValues() == 2 {
					if !s.tryBind(other, 1, mustSplitRules) {
						return false
					}
				} else if mustSplitRules != nil {
					*mustSplitRules = append(*mustSplitRules, other)
				}
			} else if constraint != ruleNoConstraint {
				// Bind the other rule to its value and recursively propagate its
				// constraints.
				if !s.tryBind(other, constraint, mustSplitRules) {
					return false
				}
			}
		} else {
			// It's already bound, so see if the new rule's constraint disallows
			// that value.
			if constraint == ruleMustSplit {
				if otherValue == ruleUnsplit {
					return false
				}
			} else if constraint != ruleNoConstraint {
				if otherValue != constraint {
					return false
				}
			}

			// See if the other rule's constraint allows us to use this value.
			constraint = other.constrain(otherValue, rule)
			if constraint == ruleMustSplit {
				if value == ruleUnsplit {
					return false
				}
			} else if constraint != ruleNoConstraint {
				if value != constraint {
					return false
				}
			}
		}
	}

	return true
}

// SplitSet tracks, for each chunk, if it has been split and, if so, what the chosen
// column is for the following line.
type SplitSet struct {
	// columns has the column of the chunk at that index in the chunk list, or -1 if that
	// chunk did not split.
	columns []int32

	// cost is the cost of the solution that led to these splits.
	cost int
}

// shouldSplitAt is whether the chunk at index should be split.
func (s *SplitSet) shouldSplitAt(index int) bool { return s.columns[index] != -1 }

// getColumn gets the zero-based starting column for the chunk at index.
func (s *SplitSet) getColumn(index int) int { return int(s.columns[index]) }

// SolveStateQueue is a priority queue of SolveStates to consider while line splitting.
//
// This is a heap that also handles the "overlap" logic that allows one SolveState to
// supercede another: when a new state is added to the heap, it will be discarded, or a
// previously enqueued one will be discarded, if two overlap.
type SolveStateQueue struct {
	splitter *LineSplitter

	// queue is the heap in its first length entries.
	queue  []*SolveState
	length int
}

// add adds state to the queue.
func (q *SolveStateQueue) add(state *SolveState) {
	if q.tryOverlap(state) {
		return
	}

	if q.length == len(q.queue) {
		q.queue = append(q.queue, nil)
	}

	q.bubbleUp(state, q.length)
	q.length++
}

func (q *SolveStateQueue) removeFirst() *SolveState {
	// Remove the highest priority state.
	result := q.queue[0]
	q.length--

	// Fill the gap with the one at the end of the list and re-heapify.
	if q.length > 0 {
		last := q.queue[q.length]
		q.queue[q.length] = nil
		q.bubbleDown(last, 0)
	}

	return result
}

// compare orders a relative to b.
//
// This is a best-first ordering that prefers cheaper states even if they overflow
// because this ensures it finds the best solution first as soon as it finds one that
// fits in the page so it can early out.
func (q *SolveStateQueue) compare(a, b *SolveState) int {
	if comparison := compareScore(a, b); comparison != 0 {
		return comparison
	}
	return q.compareRules(a, b)
}

// compareScore compares the overflow and cost of a to b.
func compareScore(a, b *SolveState) int {
	if a.splits.cost != b.splits.cost {
		return compareInts(a.splits.cost, b.splits.cost)
	}
	return compareInts(a.overflowChars, b.overflowChars)
}

func compareInts(a, b int) int {
	if a < b {
		return -1
	}
	if a > b {
		return 1
	}
	return 0
}

// compareRules distinguishes states based on the rule values just so that states with
// the same cost range but different rule values don't get considered identical and
// inadvertantly merged.
func (q *SolveStateQueue) compareRules(a, b *SolveState) int {
	for _, rule := range q.splitter.rules {
		if comparison := compareInts(a.getValue(rule), b.getValue(rule)); comparison != 0 {
			return comparison
		}
	}

	// The way SolveStates are expanded should guarantee that we never generate
	// the exact same state twice. Getting here implies that that failed.
	panic("StateError: unreachable")
}

// tryOverlap determines if any already enqueued state overlaps state.
//
// If so, chooses the best and discards the other.
func (q *SolveStateQueue) tryOverlap(state *SolveState) bool {
	if q.length == 0 {
		return false
	}

	// Count positions from one instead of zero. This gives the numbers some
	// nice properties. For example, all right children are odd, their left
	// sibling is even, and the parent is found by shifting right by one.
	// Valid range for position is [1..length], inclusive.
	position := 1

	// Pre-order depth first search, omit child nodes if the current node has
	// lower priority than state, because all nodes lower in the heap will
	// also have lower priority.
	for {
		index := position - 1
		enqueued := q.queue[index]

		comparison := compareScore(enqueued, state)

		if comparison == 0 {
			overlap := enqueued.compareOverlap(state)
			if overlap < 0 {
				// The old state is better, so just discard the new one.
				return true
			} else if overlap > 0 {
				// The new state is better than the enqueued one, so replace it.
				q.queue[index] = state
				return true
			}
			// We can't merge them, so sort by their bound rule values.
			comparison = q.compareRules(enqueued, state)
		}

		if comparison < 0 {
			// Element may be in subtree. Continue with the left child, if any.
			leftChildPosition := position * 2
			if leftChildPosition <= q.length {
				position = leftChildPosition
				continue
			}
		}

		// Find the next right sibling or right ancestor sibling.
		for {
			for position&1 != 0 {
				// While position is a right child, go to the parent.
				position >>= 1
			}

			// Then go to the right sibling of the left child.
			position++
			if position <= q.length { // Fails if last element is a left child.
				break
			}
		}
		if position == 1 { // At root again. Happens for right-most element.
			return false
		}
	}
}

// bubbleUp places element in the heap at index or above.
func (q *SolveStateQueue) bubbleUp(element *SolveState, index int) {
	for index > 0 {
		parentIndex := (index - 1) / 2
		parent := q.queue[parentIndex]

		if q.compare(element, parent) > 0 {
			break
		}

		q.queue[index] = parent
		index = parentIndex
	}

	q.queue[index] = element
}

// bubbleDown places element in the heap at index or below.
func (q *SolveStateQueue) bubbleDown(element *SolveState, index int) {
	rightChildIndex := index*2 + 2

	for rightChildIndex < q.length {
		leftChildIndex := rightChildIndex - 1
		leftChild := q.queue[leftChildIndex]
		rightChild := q.queue[rightChildIndex]

		minChildIndex, minChild := rightChildIndex, rightChild
		if q.compare(leftChild, rightChild) < 0 {
			minChildIndex, minChild = leftChildIndex, leftChild
		}

		if q.compare(element, minChild) <= 0 {
			q.queue[index] = element
			return
		}

		q.queue[index] = minChild
		index = minChildIndex
		rightChildIndex = index*2 + 2
	}

	leftChildIndex := rightChildIndex - 1
	if leftChildIndex < q.length {
		child := q.queue[leftChildIndex]
		if q.compare(element, child) > 0 {
			q.queue[index] = child
			index = leftChildIndex
		}
	}

	q.queue[index] = element
}

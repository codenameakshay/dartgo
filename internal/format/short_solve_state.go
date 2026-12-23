// Port of short/line_splitting/solve_state.dart.
package format

import "slices"

// SolveState is a possibly incomplete solution in the line splitting search space.
//
// It binds some subset of the rules to values while leaving the rest unbound. Even if
// rules are unbound, a state can also usually be used as a solution by treating all
// unbound rules as unsplit.
type SolveState struct {
	splitter   *LineSplitter
	ruleValues RuleSet

	// liveRules are the unbound rules in this state that can be bound to produce new more
	// refined states: the unbound rules inside the first line that is overflowing, and
	// those that a bound rule constrains to split. The element at the index of a rule of
	// the splitter is whether it is live.
	liveRules []bool

	// staleLiveRules are the live rules that are not in the splitter's rules.
	staleLiveRules []*Rule

	// liveRuleCount is the size of the set of live rules.
	liveRuleCount int

	// splits is the set of splits chosen for this state.
	splits SplitSet

	// overflowChars is the number of characters that do not fit inside the page with this
	// set of splits.
	overflowChars int

	// isIncomplete is whether an unbound rule is constrained to split, so that this state
	// is not a complete solution when its unbound rules are left unsplit.
	isIncomplete bool

	// hasOverlapData is whether the fields below, which compare two states for overlap,
	// have been calculated. That is slow and only needed when two states have the same
	// score.
	hasOverlapData bool

	// constraints are the constraints the bound rules in this state have on the remaining
	// unbound rules, by rule index, or ruleNoConstraint.
	constraints []int

	// unboundConstraints are the unbound rule values that are disallowed because they
	// would place invalid constraints on the currently bound values, in rule order.
	unboundConstraints []disallowedValues

	// boundRulesInUnboundLines are the bound rules that appear inside lines also
	// containing unbound rules, by rule index.
	boundRulesInUnboundLines []bool
}

// disallowedValues is the set of disallowed values of an unbound rule, sorted.
type disallowedValues struct {
	rule   int
	values []int
}

// NewSolveState creates the state that binds ruleValues.
func NewSolveState(splitter *LineSplitter, ruleValues RuleSet) *SolveState {
	s := splitter.newState()
	s.splitter, s.ruleValues = splitter, ruleValues
	s.calculateSplits()
	s.calculateCost()
	return s
}

// getValue gets the value to use for rule, either the bound value or ruleUnsplit if it
// isn't bound.
func (s *SolveState) getValue(rule *Rule) int { return s.ruleValues.getValue(rule) }

// isBetterThan is whether this state is a better solution to use as the final result
// than other.
func (s *SolveState) isBetterThan(other *SolveState) bool {
	// If this state contains an unbound rule that we know can't be left
	// unsplit, we can't pick this as a solution.
	if s.isIncomplete {
		return false
	}

	// Prefer the solution that fits the most in the page.
	if s.overflowChars != other.overflowChars {
		return s.overflowChars < other.overflowChars
	}

	// Otherwise, prefer the best cost.
	return s.splits.cost < other.splits.cost
}

// compareOverlap determines if this state "overlaps" other.
//
// Two states overlap if they currently have the same score and we can tell for certain
// that they won't diverge as their unbound rules are bound. If that's the case, then
// whichever state is better now (based on their currently bound rule values) is the one
// that will always win, regardless of how they get expanded.
//
// Returns a negative number if this state is better, or a positive one if other wins. If
// the states do not overlap, returns 0.
func (s *SolveState) compareOverlap(other *SolveState) int {
	if !s.isOverlapping(other) {
		return 0
	}

	// They do overlap, so see which one wins.
	return s.splitter.queue.compareRules(s, other)
}

// expand enqueues more solve states to consider based on this one.
//
// For each unbound rule in this state that occurred in the first long line, enqueue
// solve states that bind that rule to each value it can have and bind all previous
// rules to zero. (In other words, try all subsolutions where that rule becomes the
// first new rule to split at.)
func (s *SolveState) expand() {
	unsplitRules := s.splitter.cloneRules(s.ruleValues)

	// Walk down the rules looking for unbound ones to try.
	triedRules := 0
	for i, rule := range s.splitter.rules {
		if s.liveRules != nil && s.liveRules[i] {
			// We found one worth trying, so try all of its values.
			numValues := rule.numValues()
			for value := 1; value < numValues; value++ {
				boundRules := s.splitter.cloneRules(unsplitRules)

				var mustSplitRules []*Rule
				valid := boundRules.tryBind(rule, value, &mustSplitRules)

				// Make sure we don't violate the constraints of the bound rules.
				if !valid {
					continue
				}

				state := NewSolveState(s.splitter, boundRules)

				// If some unbound rules are constrained to split, remember that.
				if len(mustSplitRules) != 0 {
					state.isIncomplete = true
					for _, rule := range mustSplitRules {
						state.addLiveRule(rule)
					}
				}

				s.splitter.queue.add(state)
			}

			// Stop once we've tried all of the ones we can.
			triedRules++
			if triedRules == s.liveRuleCount {
				break
			}
		}

		// Fill in previous unbound rules with zero.
		if !s.ruleValues.contains(rule) {
			// If this fails, that rule is already bound to some other value.
			if !unsplitRules.tryBind(rule, 0, nil) {
				break
			}
		}
	}
}

func (s *SolveState) addLiveRule(rule *Rule) {
	if !s.splitter.hasRule(rule) {
		if !slices.Contains(s.staleLiveRules, rule) {
			s.staleLiveRules = append(s.staleLiveRules, rule)
			s.liveRuleCount++
		}
		return
	}
	if s.liveRules == nil {
		s.liveRules = make([]bool, len(s.splitter.rules))
	}
	if !s.liveRules[rule.index] {
		s.liveRules[rule.index] = true
		s.liveRuleCount++
	}
}

// isOverlapping is whether other overlaps this state.
func (s *SolveState) isOverlapping(other *SolveState) bool {
	s.initOverlapData()
	other.initOverlapData()

	// Lines that contain both bound and unbound rules must have the same
	// bound values.
	for i, contained := range s.boundRulesInUnboundLines {
		if contained != other.boundRulesInUnboundLines[i] {
			return false
		}
		if contained {
			rule := s.splitter.rules[i]
			if s.getValue(rule) != other.getValue(rule) {
				return false
			}
		}
	}

	if !slices.Equal(s.constraints, other.constraints) {
		return false
	}

	if len(s.unboundConstraints) != len(other.unboundConstraints) {
		return false
	}

	for _, disallowed := range s.unboundConstraints {
		found := false
		for _, otherDisallowed := range other.unboundConstraints {
			if otherDisallowed.rule == disallowed.rule {
				found = true
				if !slices.Equal(disallowed.values, otherDisallowed.values) {
					return false
				}
				break
			}
		}
		if !found {
			// The Dart code asserts with `!` that the other state has the rule too.
			panic("Null check operator used on a null value")
		}
	}

	return true
}

// calculateSplits calculates the SplitSet for this solve state, assuming any unbound
// rules are set to zero.
func (s *SolveState) calculateSplits() {
	splitter := s.splitter
	columns := splitter.newInts(len(splitter.chunks))

	// Figure out which expression nesting levels got split and need to be
	// assigned columns.
	usedNestingLevels := splitter.usedNestingLevels[:0]
	for i, chunk := range splitter.chunks {
		if !chunk.rule.isSplit(s.getValue(chunk.rule), chunk) {
			columns[i] = -1
			continue
		}
		columns[i] = 0
		nesting := chunk.nesting
		if !nesting.isMarked {
			nesting.isMarked = true
			usedNestingLevels = append(usedNestingLevels, nesting)
			nesting.clearTotalUsedIndent()
		}
	}

	for _, nesting := range usedNestingLevels {
		nesting.refreshTotalUsedIndent()
	}
	for _, nesting := range usedNestingLevels {
		nesting.isMarked = false
	}
	splitter.usedNestingLevels = usedNestingLevels

	for i, chunk := range splitter.chunks {
		if columns[i] == -1 || chunk.flushLeft {
			continue
		}

		// Add in the chunk's indent and any expression nesting.
		indent := int32(splitter.blockIndentation) + chunk.indent + chunk.nesting.totalUsedIndent

		if chunk.indentBlock(s) {
			indent += shortIndentExpression
		}

		columns[i] = indent
	}

	s.splits.columns = columns
}

// calculateCost evaluates the cost (i.e. the relative "badness") of splitting the line
// into physical lines based on the current set of rules.
func (s *SolveState) calculateCost() {
	splitter := s.splitter
	pageWidth := splitter.writer.pageWidth

	// Calculate the length of each line and apply the cost of any spans that
	// get split.
	cost := 0
	length := 0

	foundOverflowRules := false
	start := 0

	endLine := func(end int) {
		// Track lines that went over the length. It is only rules contained in
		// long lines that we may want to split.
		if length > pageWidth {
			s.overflowChars += length - pageWidth

			// Only try rules that are in the first long line, since we know at
			// least one of them *will* be split.
			if !foundOverflowRules {
				for i := start; i < end; i++ {
					if s.addLiveRules(splitter.chunks[i].rule) {
						foundOverflowRules = true
					}
				}
			}
		}

		start = end
	}

	// The list of spans that contain chunks that ended up splitting. These are
	// made unique by marking the spans during the run, adding them to this list
	// to be able to unmark them again. We have to keep track of uniqueness to
	// avoid double-counting if more than one split occurs in it.
	splitSpans := splitter.splitSpans[:0]

	// The nesting level of the chunk that ended the previous line.
	var previousNesting *NestingLevel

	for i, chunk := range splitter.chunks {
		isSplit := s.splits.shouldSplitAt(i)
		if isSplit {
			endLine(i)

			for node := chunk.spans; node != nil; node = node.next {
				if span := node.span; !span.isMarked {
					span.isMarked = true
					splitSpans = append(splitSpans, span)
					cost += int(span.cost)
				}
			}

			// Do not allow sequential lines to have the same indentation but for
			// different reasons. In other words, don't allow different expressions
			// to claim the same nesting level on subsequent lines.
			//
			// For the most part, we prevent this by the constraints on splits. But
			// there are a couple of squirrely cases where it's hard to prevent by
			// construction. Instead, this outlaws it by penalizing it very heavily
			// if it happens to get this far.
			totalIndent := chunk.nesting.totalUsedIndent
			if previousNesting != nil && totalIndent != 0 &&
				totalIndent == previousNesting.totalUsedIndent &&
				chunk.nesting != previousNesting {
				s.overflowChars += 10000
			}

			previousNesting = chunk.nesting

			// Start the new line.
			length = s.splits.getColumn(i)
		} else if chunk.spaceWhenUnsplit {
			length++
		}

		if chunk.block != nil {
			if isSplit {
				// Include the cost of the nested block.
				cost += splitter.writer.formatBlock(chunk.block, s.splits.getColumn(i)).cost
			} else {
				// Include the nested block inline, if any.
				length += chunk.block.unsplitLength
			}
		}

		length += int(chunk.textLength)
	}

	// Add the costs for the rules that have any splits.
	for i, value := range s.ruleValues {
		if value > ruleUnsplit+1 {
			cost += int(splitter.rules[i].cost)
		}
	}

	// Unmark spans again so they're ready for another run.
	for _, span := range splitSpans {
		span.isMarked = false
	}
	splitter.splitSpans = splitSpans

	// Finish the last line.
	endLine(len(splitter.chunks))

	s.splits.cost = cost
}

// addLiveRules adds rule and all of the rules it constrains to the set of live rules.
//
// Only does this if the rule is a valid soft rule. Returns true if any new live rules
// were added.
func (s *SolveState) addLiveRules(rule *Rule) bool {
	added := false
	for _, constrained := range rule.getAllConstrainedRules() {
		if s.ruleValues.contains(constrained) {
			continue
		}

		s.addLiveRule(constrained)
		added = true
	}

	return added
}

// initOverlapData calculates what is needed to compare two states for overlap.
func (s *SolveState) initOverlapData() {
	if s.hasOverlapData {
		return
	}
	s.hasOverlapData = true
	s.initBoundRulesInUnboundLines()
	s.initConstraints()
	s.initUnboundConstraints()
}

func (s *SolveState) initBoundRulesInUnboundLines() {
	rules := make([]bool, len(s.splitter.rules))
	hasUnbound := false
	start := 0

	endLine := func(end int) {
		if hasUnbound {
			for _, chunk := range s.splitter.chunks[start:end] {
				if s.ruleValues.contains(chunk.rule) {
					rules[chunk.rule.index] = true
				}
			}
		}
		start = end
		hasUnbound = false
	}

	for i, chunk := range s.splitter.chunks {
		if s.splits.shouldSplitAt(i) {
			endLine(i)
		}
		if !s.ruleValues.contains(chunk.rule) {
			hasUnbound = true
		}
	}
	endLine(len(s.splitter.chunks))

	s.boundRulesInUnboundLines = rules
}

func (s *SolveState) initConstraints() {
	constraints := make([]int, len(s.splitter.rules))
	for i := range constraints {
		constraints[i] = ruleNoConstraint
	}

	for _, bound := range s.splitter.rules {
		if !s.ruleValues.contains(bound) {
			continue
		}
		value := s.getValue(bound)
		for i := range bound.constraints {
			c := &bound.constraints[i]
			unbound := c.other
			if !s.splitter.hasRule(unbound) || s.ruleValues.contains(unbound) {
				continue
			}

			if constraint := c.constrain(value); constraint != ruleNoConstraint {
				constraints[unbound.index] = constraint
			}
		}
	}

	s.constraints = constraints
}

func (s *SolveState) initUnboundConstraints() {
	for index, unbound := range s.splitter.rules {
		if s.ruleValues.contains(unbound) {
			continue
		}

		var values []int
		numValues := unbound.numValues()
		for i := range unbound.constraints {
			c := &unbound.constraints[i]
			bound := c.other
			if !s.splitter.hasRule(bound) || !s.ruleValues.contains(bound) {
				continue
			}

			boundValue := s.getValue(bound)

			for value := 0; value < numValues; value++ {
				constraint := c.constrain(value)

				// If the unbound rule doesn't place any constraint on this bound
				// rule, we're fine.
				if constraint == ruleNoConstraint {
					continue
				}

				// If the bound rule's value already meets the constraint it applies,
				// we don't need to track it. This way, two states that have the
				// same bound value, one of which has a satisfied constraint, are
				// still allowed to overlap.
				if constraint == boundValue {
					continue
				}
				if constraint == ruleMustSplit && boundValue != ruleUnsplit {
					continue
				}

				values = append(values, value)
			}
		}

		if len(values) != 0 {
			slices.Sort(values)
			s.unboundConstraints = append(s.unboundConstraints, disallowedValues{index, slices.Compact(values)})
		}
	}
}

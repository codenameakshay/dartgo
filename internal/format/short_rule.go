// Port of short/rule/rule.dart, argument.dart, combinator.dart and type_argument.dart.
package format

import "math"

// Special rule values and constraints of rule.dart.
const (
	// ruleUnsplit is the value that splits no chunks.
	ruleUnsplit = 0

	// ruleMustSplit is the constraint "any value as long as something splits".
	ruleMustSplit = -1

	// ruleFullSplitConstraint means the rule must split to its fully split value. That
	// value is not known yet when the constraint is added.
	ruleFullSplitConstraint = -2

	// ruleNoConstraint is the null that Rule.constrain returns.
	ruleNoConstraint = math.MinInt
)

// RuleKind is the Dart class of a Rule.
type RuleKind uint8

const (
	RuleKindSimple RuleKind = iota
	RuleKindPositional
	RuleKindNamed
	RuleKindTypeArgument
	RuleKindCombinator
)

// Rule is a constraint that determines the different ways a related set of chunks may
// be split. The subclasses are one struct, so asking a rule for its state in the
// line splitter needs no dynamic dispatch.
type Rule struct {
	kind RuleKind

	// isHardened is whether the rule is in a permanent "must fully split" state.
	isHardened bool

	// ignoreInnerRules is `!splitsOnInnerRules`. Only argument rules ever set it, while
	// a collection argument is written.
	ignoreInnerRules bool

	cost int32

	// index is the index of this rule in the LineSplitter's list of rules, or -1.
	index int32

	// leadingCollections and trailingCollections are the number of collection arguments
	// at the start or end of a positional argument list. Not both are positive.
	leadingCollections, trailingCollections int32

	// combinators is the number of combinators (CombinatorRule._names.length).
	combinators int32

	// hardSplitIn is the id of the builder whose hardSplitRules contain this rule.
	hardSplitIn int32

	// constraints are what this rule implies about other rules, in insertion order.
	constraints []ruleConstraints

	// lists has the lists that many rules do not need. It is not nil for argument and
	// type argument rules.
	lists *ruleLists
}

// ruleLists are lists of a rule.
type ruleLists struct {
	// arguments are the chunks before each argument (argument and type argument rules).
	arguments []*Chunk

	// allConstrainedRules is the cached result of getAllConstrainedRules.
	allConstrainedRules []*Rule
}

// ruleConstraints are the constraints a rule places on other.
type ruleConstraints struct {
	other *Rule
	first ruleConstraint

	// rest are the constraints after the first one, if any.
	rest *[]ruleConstraint
}

// ruleConstraint forces the other rule to otherValue when the first rule's value is in
// min to max, inclusive.
type ruleConstraint struct {
	min, max, otherValue int32
}

// newRule creates a rule of the given class.
func (m *shortMemory) newRule(kind RuleKind, cost int) *Rule {
	r := m.rules.next()
	r.kind, r.cost, r.index = kind, int32(cost), -1
	if kind == RuleKindPositional || kind == RuleKindNamed || kind == RuleKindTypeArgument {
		r.lists = m.ruleLists.next()
	}
	return r
}

// NewRule is Rule(cost).
func (m *shortMemory) NewRule(cost int) *Rule { return m.newRule(RuleKindSimple, cost) }

// NewHardRule is Rule.hard: a rule that is already fully split. It costs nothing since
// it is always applied.
func (m *shortMemory) NewHardRule() *Rule {
	r := m.newRule(RuleKindSimple, 0)
	r.isHardened = true
	return r
}

// dummyRule is Rule.dummy, the rule of dummy chunks. It must not be modified.
var dummyRule = &Rule{index: -1, isHardened: true}

// NewPositionalRule creates a rule for a positional argument list. collectionRule splits
// the collection arguments; it may be nil when there are none.
func (m *shortMemory) NewPositionalRule(collectionRule *Rule, argumentCount, leadingCollections, trailingCollections int) *Rule {
	r := m.newRule(RuleKindPositional, CostNormal)
	r.leadingCollections, r.trailingCollections = int32(leadingCollections), int32(trailingCollections)
	r.lists.arguments = m.chunkLists.take(argumentCount)

	// Don't split inside collections if there are leading collections and
	// we split before the first argument.
	if leadingCollections > 0 {
		r.addConstraint(1, collectionRule, ruleUnsplit)
	}

	// If we're only splitting before the non-collection arguments, the
	// intent is to split inside the collections, so force that here.
	if leadingCollections > 0 || trailingCollections > 0 {
		r.addConstraint(argumentCount+1, collectionRule, 1)
	}

	// Split before a single argument. If it's in the middle of the collection
	// arguments, don't allow them to split.
	for argument := 0; argument < leadingCollections; argument++ {
		r.addConstraint(argumentCount-argument+1, collectionRule, ruleUnsplit)
	}
	for argument := argumentCount - trailingCollections; argument < argumentCount; argument++ {
		r.addConstraint(argumentCount-argument+1, collectionRule, ruleUnsplit)
	}
	return r
}

// NewNamedRule creates a rule for a list of named arguments or parameters.
func (m *shortMemory) NewNamedRule(collectionRule *Rule, leadingCollections, trailingCollections int) *Rule {
	r := m.newRule(RuleKindNamed, CostNormal)
	if leadingCollections > 0 || trailingCollections > 0 {
		// Split only before the first argument. Don't allow the collections to split.
		r.addConstraint(1, collectionRule, ruleUnsplit)
	}
	return r
}

// NewTypeArgumentRule creates a rule for a list of type arguments or type parameters.
func (m *shortMemory) NewTypeArgumentRule() *Rule {
	return m.newRule(RuleKindTypeArgument, CostTypeArgument)
}

// NewCombinatorRule creates a rule for a list of combinators.
func (m *shortMemory) NewCombinatorRule() *Rule {
	return m.newRule(RuleKindCombinator, CostNormal)
}

// numValues is the number of different states this rule can be in.
func (r *Rule) numValues() int {
	switch r.kind {
	case RuleKindPositional:
		// Can split before any one argument or none.
		result := len(r.lists.arguments) + 1

		// If there are multiple arguments, can split before all of them.
		if len(r.lists.arguments) > 1 {
			result++
		}

		// When there are collection arguments, there are two ways we can split on
		// "all" arguments: with the collections split internally or not.
		if r.leadingCollections > 0 || r.trailingCollections > 0 {
			result++
		}
		return result
	case RuleKindNamed:
		return 3
	case RuleKindTypeArgument:
		if len(r.lists.arguments) == 1 {
			return 2
		}
		return len(r.lists.arguments) + 2
	case RuleKindCombinator:
		if r.combinators == 2 {
			return 5 // Wrap first set of names, second, or both.
		}
		return 3 // Wrap the names.
	}
	return 2
}

// fullySplitValue is the rule value that forces this rule into its maximally split state.
func (r *Rule) fullySplitValue() int { return r.numValues() - 1 }

func (r *Rule) harden() { r.isHardened = true }

// isSplit is whether chunk should split when this rule has value.
func (r *Rule) isSplit(value int, chunk *Chunk) bool {
	if r.kind == RuleKindTypeArgument {
		// Don't split at all.
		if value == ruleUnsplit {
			return false
		}

		// Split before every argument.
		if value == r.numValues()-1 {
			return true
		}

		// Split before a single argument. Try later arguments before earlier ones
		// to try to keep as much on the first line as possible.
		return chunk == r.lists.arguments[len(r.lists.arguments)-value]
	}

	if r.isHardened {
		return true
	}

	if value == ruleUnsplit {
		return false
	}

	switch r.kind {
	case RuleKindPositional:
		return r.isPositionalSplit(value, chunk)
	case RuleKindNamed:
		// Move all arguments to the second line as a unit, or split before all of them.
		return value != 1 || chunk == r.lists.arguments[0]
	case RuleKindCombinator:
		switch {
		case value == 1:
			// Just split at the combinators.
			return chunk.combinator == chunkIsCombinator
		case value == 2:
			// Split at the combinators and the first set of names.
			return chunk.combinator == chunkIsCombinator || chunk.combinator == 1
		case value == 3 && r.combinators == 2:
			// Two sets of combinators, so just split at the combinators and the
			// second set of names.
			return chunk.combinator == chunkIsCombinator || chunk.combinator == 2
		}
	}
	return true
}

func (r *Rule) isPositionalSplit(value int, chunk *Chunk) bool {
	arguments := r.lists.arguments

	// Split only before the first argument. Keep the entire argument list
	// together on the next line.
	if value == 1 {
		return chunk == arguments[0]
	}

	// Split before a single argument. Try later arguments before earlier ones
	// to try to keep as much on the first line as possible.
	if value <= len(arguments) {
		return chunk == arguments[len(arguments)-value+1]
	}

	// Only split before the non-collection arguments.
	if value == len(arguments)+1 {
		for i := 0; i < int(r.leadingCollections); i++ {
			if chunk == arguments[i] {
				return false
			}
		}
		for i := len(arguments) - int(r.trailingCollections); i < len(arguments); i++ {
			if chunk == arguments[i] {
				return false
			}
		}
		return true
	}

	// Split before all of the arguments, even the collections.
	return true
}

// constrain determines if other's value should be constrained given that this rule has
// value: a value other must take, ruleMustSplit, or ruleNoConstraint.
func (r *Rule) constrain(value int, other *Rule) int {
	if value == ruleUnsplit {
		return ruleNoConstraint
	}
	for i := range r.constraints {
		if r.constraints[i].other == other {
			return r.constraints[i].constrain(value)
		}
	}
	return ruleNoConstraint
}

// constrain is Rule.constrain when the entry for the other rule is known.
func (c *ruleConstraints) constrain(value int) int {
	if value == ruleUnsplit {
		return ruleNoConstraint
	}
	if value >= int(c.first.min) && value <= int(c.first.max) {
		return c.otherValue(int(c.first.otherValue))
	}
	if c.rest != nil {
		for _, constraint := range *c.rest {
			if value >= int(constraint.min) && value <= int(constraint.max) {
				return c.otherValue(int(constraint.otherValue))
			}
		}
	}
	return ruleNoConstraint
}

func (c *ruleConstraints) otherValue(value int) int {
	if value == ruleFullSplitConstraint {
		return c.other.fullySplitValue()
	}
	return value
}

// addConstraint constrains other to otherValue when this rule has value.
func (r *Rule) addConstraint(value int, other *Rule, otherValue int) {
	r.addRangeConstraint(value, value, other, otherValue)
}

// addRangeConstraint constrains other to otherValue when this rule's value is between
// min and max, inclusive.
func (r *Rule) addRangeConstraint(min, max int, other *Rule, otherValue int) {
	constraint := ruleConstraint{int32(min), int32(max), int32(otherValue)}
	for i := range r.constraints {
		if r.constraints[i].other == other {
			if r.constraints[i].first == constraint {
				return // The first one that applies wins, so this adds nothing.
			}
			if r.constraints[i].rest == nil {
				r.constraints[i].rest = new([]ruleConstraint)
			}
			*r.constraints[i].rest = append(*r.constraints[i].rest, constraint)
			return
		}
	}
	r.constraints = append(r.constraints, ruleConstraints{other: other, first: constraint})
}

// constrainWhenSplit constrains other to its fully split value when this rule is split
// in any way.
func (r *Rule) constrainWhenSplit(other *Rule) {
	r.addRangeConstraint(1, 100000, other, ruleFullSplitConstraint)
}

// constrainWhenFullySplit constrains other to its fully split value when this rule is
// fully split.
func (r *Rule) constrainWhenFullySplit(other *Rule) {
	r.addConstraint(r.fullySplitValue(), other, ruleFullSplitConstraint)
}

// addNamedArgsConstraints builds any constraints from this positional argument rule onto
// the rule used for the subsequent named arguments, or for the calls after the
// properties at the beginning of a call chain.
func (r *Rule) addNamedArgsConstraints(rule *Rule) {
	// If the positional args are one-per-line, the named args are too.
	r.constrainWhenFullySplit(rule)

	// Otherwise, if there is any split in the positional arguments, don't
	// allow the named arguments on the same line as them.
	r.addRangeConstraint(1, r.fullySplitValue(), rule, ruleMustSplit)
}

// forgetUnusedRules discards constraints on any rule that doesn't have an index.
func (r *Rule) forgetUnusedRules() {
	kept := r.constraints[:0]
	for _, c := range r.constraints {
		if c.other.index >= 0 {
			kept = append(kept, c)
		}
	}
	clear(r.constraints[len(kept):])
	r.constraints = kept

	// Clear the cached ones too.
	if r.lists != nil {
		r.lists.allConstrainedRules = nil
	}
}

// getAllConstrainedRules is the transitive closure of the rules this rule places
// constraints on, including itself, in the order they are found.
func (r *Rule) getAllConstrainedRules() []*Rule {
	if r.lists == nil {
		r.lists = &ruleLists{}
	}
	if r.lists.allConstrainedRules == nil {
		r.lists.allConstrainedRules = traverseConstraints(nil, r)
	}
	return r.lists.allConstrainedRules
}

func traverseConstraints(rules []*Rule, rule *Rule) []*Rule {
	for _, r := range rules {
		if r == rule {
			return rules
		}
	}

	rules = append(rules, rule)
	for i := range rule.constraints {
		rules = traverseConstraints(rules, rule.constraints[i].other)
	}
	return rules
}

// beforeArgument remembers chunk as containing the split right before an argument. It
// is nil when there is no such split.
func (r *Rule) beforeArgument(chunk *Chunk) { r.lists.arguments = append(r.lists.arguments, chunk) }

func (r *Rule) disableSplitOnInnerRules() { r.ignoreInnerRules = true }
func (r *Rule) enableSplitOnInnerRules()  { r.ignoreInnerRules = false }

// A chunk belongs to one rule, so instead of the sets of chunks of CombinatorRule the
// chunk says what it is to its rule: chunkIsCombinator for the chunk before a
// combinator, or the 1-based number of the combinator that the chunk precedes a name of.
// A chunk that several splits were merged into always has a hardened rule, which does
// not look at this.
const chunkIsCombinator = -1

// addCombinator adds a new combinator. It must be called before adding any names.
func (r *Rule) addCombinator(chunk *Chunk) {
	r.combinators++
	if chunk != dummyChunk {
		chunk.combinator = chunkIsCombinator
	}
}

// addName adds a chunk prior to a name to the current combinator.
func (r *Rule) addName(chunk *Chunk) {
	if chunk != dummyChunk {
		chunk.combinator = r.combinators
	}
}

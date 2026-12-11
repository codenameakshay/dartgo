// Port of piece/piece.dart.
package format

import (
	"fmt"
	"reflect"
	"strings"
)

// Constrain pins another piece to a state when this piece is in a state.
type Constrain interface {
	constrain(other Piece, constrainedState State)
}

type pinConstrain struct{}

func (pinConstrain) constrain(other Piece, st State) { other.Pin(st) }

// State is a way a piece can be split. States with equal values are the same state.
type State struct {
	value int32
	Cost  int32
}

var (
	StateUnsplit = State{0, 0}
	StateSplit   = State{255, 1}
)

// NewState is Dart's `State(value, cost: cost)`.
func NewState(value, cost int) State { return State{int32(value), int32(cost)} }

func (s State) CompareTo(o State) int { return cmpInt(int(s.value), int(o.value)) }

func (s State) String() string { return fmt.Sprintf("◦%d", s.value) }

func cmpInt(a, b int) int {
	if a < b {
		return -1
	}
	if a > b {
		return 1
	}
	return 0
}

// splitOnlyStates is the shared AdditionalStates of pieces that only split one way.
var splitOnlyStates = []State{StateSplit}

func b2i(b bool) int {
	if b {
		return 1
	}
	return 0
}

// Shape is how a piece's output looks to its parent.
type Shape int

const (
	ShapeInline Shape = iota
	ShapeBlock
	ShapeHeadline
	ShapeOther
)

// ShapeSet is a Dart Set<Shape>.
type ShapeSet uint8

func shapeBit(s Shape) ShapeSet { return 1 << uint(s) }

const (
	ShapeAll           ShapeSet = 1<<ShapeInline | 1<<ShapeBlock | 1<<ShapeHeadline | 1<<ShapeOther
	ShapeOnlyBlock     ShapeSet = 1 << ShapeBlock
	ShapeOnlyInline    ShapeSet = 1 << ShapeInline
	ShapeInlineOrBlock ShapeSet = 1<<ShapeInline | 1<<ShapeBlock
)

func (s ShapeSet) Contains(sh Shape) bool { return s&shapeBit(sh) != 0 }

func (s ShapeSet) Length() int {
	n := 0
	for ; s != 0; s &= s - 1 {
		n++
	}
	return n
}

// ShapeAnyIf is Shape.anyIf.
func ShapeAnyIf(condition bool) ShapeSet {
	if condition {
		return ShapeAll
	}
	return ShapeOnlyInline
}

func (s Shape) Merge(other Shape) Shape {
	switch {
	case s == ShapeInline:
		return other
	case other == ShapeInline:
		return s
	}
	return ShapeOther
}

// Piece is a chunk of code that can split in one of several ways.
// Every concrete piece embeds PieceBase and calls Init(self) in its constructor.
type Piece interface {
	base() *PieceBase

	AdditionalStates() []State
	PinnedState() *State
	ContainsHardNewline() bool
	CalculateContainsHardNewline() bool
	TotalCharacters() int
	CalculateTotalCharacters() int
	ApplyConstraints(state State, constrain Constrain)
	AllowedChildShapes(state State, child Piece) ShapeSet
	ContainsNewline(state State) bool
	Format(writer *CodeWriter, state State)
	ForEachChild(callback func(Piece))
	FixedStateForPageWidth(pageWidth int) *State
	StateCost(state State) int
	Pin(state State)
	PreventSplit()
	StatefulOffspring() []Piece
	DebugName() string
}

const (
	pieceFlagPinned uint8 = 1 << iota
	pieceFlagHardNewlineDone
	pieceFlagHardNewline
	pieceFlagTotalCharsDone
	pieceFlagOffspringDone
)

// PieceBase has the Piece members that have a default implementation.
type PieceBase struct {
	self        Piece
	offspring   []Piece
	lineEpoch   uint64
	pinnedState State
	totalChars  int32
	flags       uint8
}

func (b *PieceBase) Init(self Piece) { b.self = self }

func (b *PieceBase) base() *PieceBase { return b }

func (b *PieceBase) AdditionalStates() []State { return nil }

func (b *PieceBase) PinnedState() *State {
	if b.flags&pieceFlagPinned != 0 {
		return &b.pinnedState
	}
	return nil
}

func (b *PieceBase) ContainsHardNewline() bool {
	if b.flags&pieceFlagHardNewlineDone == 0 {
		if b.self.CalculateContainsHardNewline() {
			b.flags |= pieceFlagHardNewline
		}
		b.flags |= pieceFlagHardNewlineDone
	}
	return b.flags&pieceFlagHardNewline != 0
}

func (b *PieceBase) CalculateContainsHardNewline() bool {
	any := false
	b.self.ForEachChild(func(c Piece) {
		if c.ContainsHardNewline() {
			any = true
		}
	})
	return any
}

func (b *PieceBase) TotalCharacters() int {
	if b.flags&pieceFlagTotalCharsDone == 0 {
		b.totalChars = int32(b.self.CalculateTotalCharacters())
		b.flags |= pieceFlagTotalCharsDone
	}
	return int(b.totalChars)
}

func (b *PieceBase) CalculateTotalCharacters() int {
	total := 0
	b.self.ForEachChild(func(c Piece) { total += c.TotalCharacters() })
	return total
}

func (b *PieceBase) ApplyConstraints(state State, constrain Constrain) {}

func (b *PieceBase) AllowedChildShapes(state State, child Piece) ShapeSet { return ShapeAll }

func (b *PieceBase) ContainsNewline(state State) bool {
	return state != StateUnsplit || b.self.ContainsHardNewline()
}

func (b *PieceBase) FixedStateForPageWidth(pageWidth int) *State { return nil }

func (b *PieceBase) StateCost(state State) int { return int(state.Cost) }

func (b *PieceBase) Pin(state State) {
	if b.flags&pieceFlagPinned != 0 {
		return
	}
	b.pinnedState = state
	b.flags |= pieceFlagPinned
	b.self.ApplyConstraints(state, pinConstrain{})
}

func (b *PieceBase) PreventSplit() { b.Pin(StateUnsplit) }

func (b *PieceBase) StatefulOffspring() []Piece {
	if b.flags&pieceFlagOffspringDone == 0 {
		var result []Piece
		var traverse func(Piece)
		traverse = func(p Piece) {
			if len(p.AdditionalStates()) > 0 {
				result = append(result, p)
			}
			p.ForEachChild(traverse)
		}
		traverse(b.self)
		b.offspring = result
		b.flags |= pieceFlagOffspringDone
	}
	return b.offspring
}

func (b *PieceBase) DebugName() string {
	t := reflect.TypeOf(b.self)
	for t.Kind() == reflect.Ptr {
		t = t.Elem()
	}
	return strings.ReplaceAll(t.Name(), "Piece", "")
}

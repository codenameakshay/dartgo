// Port of loop_state.dart.

package parser

type LoopState int

const (
	LoopStateOutsideLoop LoopState = iota
	LoopStateInsideSwitch
	LoopStateInsideLoop
)

var loopStateNames = [...]string{"OutsideLoop", "InsideSwitch", "InsideLoop"}

var LoopStateValues = []LoopState{LoopStateOutsideLoop, LoopStateInsideSwitch, LoopStateInsideLoop}

func (this LoopState) Name() string { return loopStateNames[this] }

func (this LoopState) Index() int { return int(this) }

func (this LoopState) String() string { return "LoopState." + loopStateNames[this] }

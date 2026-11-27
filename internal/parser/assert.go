// Port of assert.dart.

package parser

type Assert int

const (
	AssertExpression Assert = iota
	AssertInitializer
	AssertStatement
)

var assertNames = [...]string{"Expression", "Initializer", "Statement"}

var AssertValues = []Assert{AssertExpression, AssertInitializer, AssertStatement}

func (this Assert) Name() string { return assertNames[this] }

func (this Assert) Index() int { return int(this) }

func (this Assert) String() string { return "Assert." + assertNames[this] }

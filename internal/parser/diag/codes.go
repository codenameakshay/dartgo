// Port of the parts of messages/codes.dart the parser reports through.

package diag

import (
	"strconv"
	"strings"
)

// NoLength is the length reported for a message that has no span.
const NoLength = 1

// Code is Dart's Code: the name of a message, possibly of a template.
type Code struct {
	Name     string
	template bool
}

func (c *Code) String() string {
	if c.template {
		return "Template(" + c.Name + ")"
	}
	return c.Name
}

// Arg is one entry of Message.arguments, which Dart keeps in insertion order.
type Arg struct {
	Key   string
	Value any
}

// Message is Dart's Message. A MessageCode is a Message with isCode set; it
// prints as its name only.
type Message struct {
	Code              *Code
	ProblemMessage    string
	CorrectionMessage string // "" where Dart has null
	Arguments         []Arg
	isCode            bool
}

type coder interface{ GetCode() *Code }

func (m *Message) GetCode() *Code { return m.Code }

func NewMessageCode(name, problemMessage, correctionMessage string) *Message {
	return &Message{Code: &Code{Name: name}, ProblemMessage: problemMessage, CorrectionMessage: correctionMessage, isCode: true}
}

func NewMessage(code coder, problemMessage, correctionMessage string, arguments []Arg) *Message {
	return &Message{Code: code.GetCode(), ProblemMessage: problemMessage, CorrectionMessage: correctionMessage, Arguments: arguments}
}

func (m *Message) String() string {
	if m.isCode {
		return m.Code.Name
	}
	correction := "null"
	if m.CorrectionMessage != "" {
		correction = m.CorrectionMessage
	}
	var args strings.Builder
	args.WriteString("{")
	for i, a := range m.Arguments {
		if i > 0 {
			args.WriteString(", ")
		}
		args.WriteString(a.Key + ": " + argString(a.Value))
	}
	args.WriteString("}")
	return "Message[" + m.Code.String() + ", " + m.ProblemMessage + ", " + correction + ", " + args.String() + "]"
}

func argString(v any) string {
	switch x := v.(type) {
	case nil:
		return "null"
	case string:
		return x
	case int:
		return strconv.Itoa(x)
	case bool:
		return strconv.FormatBool(x)
	case interface{ String() string }:
		return x.String()
	}
	return "?"
}

// Template is Dart's Template; WithArguments builds a Message.
type Template[F any] struct {
	Code          Code
	WithArguments F
}

func NewTemplate[F any](name string, withArguments F) *Template[F] {
	return &Template[F]{Code: Code{Name: name, template: true}, WithArguments: withArguments}
}

func (t *Template[F]) GetCode() *Code { return &t.Code }

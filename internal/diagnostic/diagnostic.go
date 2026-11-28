// Package diagnostic holds the analyzer's diagnostics as the syntax tree builder reports them.
package diagnostic

import (
	"strconv"
	"strings"

	"github.com/codenameakshay/dartgo/internal/scanner"
)

// Type is the analyzer's DiagnosticType of a code.
type Type int

const (
	TypeUnknown Type = iota
	TypeCompileTimeError
	TypeHint
	TypeStaticWarning
	TypeSyntacticError
	TypeTodo
)

// Code is a diagnostic code with its message template; {0}, {1} stand for arguments.
type Code struct {
	Name    string
	Problem string
	Type    Type
}

// CodeWithArguments is a code that takes arguments through WithArguments.
type CodeWithArguments[F any] struct {
	Code          Code
	WithArguments F
}

// Located is a code with arguments, not yet placed in the source.
type Located struct {
	code   *Code
	args   []any
	offset int
	length int
}

func newLocated(code *Code, args []any) *Located { return &Located{code: code, args: args} }

// Diagnostic is a diagnostic reported for a range of the source.
type Diagnostic struct {
	Code    *Code
	Offset  int
	Length  int
	Message string
}

// Locatable is a code or a code with arguments that can be placed in the source.
type Locatable interface {
	AtOffset(length, offset int) *Located
	At(entity any) *Located
}

// span is what a diagnostic can be reported at: a node or a token.
func span(entity any) (offset, length int) {
	switch e := entity.(type) {
	case interface {
		Offset() int
		Length() int
	}:
		return e.Offset(), e.Length()
	case *scanner.Token:
		return e.Offset, e.Length()
	}
	panic("diagnostic: not a syntactic entity")
}

func (c *Code) AtOffset(length, offset int) *Located {
	return &Located{code: c, offset: offset, length: length}
}

func (c *Code) At(entity any) *Located {
	offset, length := span(entity)
	return c.AtOffset(length, offset)
}

func (l *Located) at(offset, length int) *Located {
	return &Located{code: l.code, args: l.args, offset: offset, length: length}
}

// Offset and Length of the range the diagnostic is reported at.
func (l *Located) Offset() int { return l.offset }

func (l *Located) Length() int { return l.length }

func (l *Located) AtOffset(length, offset int) *Located { return l.at(offset, length) }

func (l *Located) At(entity any) *Located {
	offset, length := span(entity)
	return l.at(offset, length)
}

func (c *CodeWithArguments[F]) AtOffset(offset, length int) *Located {
	return c.Code.AtOffset(offset, length)
}

// Format substitutes the arguments for the {n} placeholders of a message template.
func Format(template string, args []any) string {
	var b strings.Builder
	for i := 0; i < len(template); i++ {
		if template[i] == '{' {
			j := strings.IndexByte(template[i:], '}')
			if j > 0 {
				if n, err := strconv.Atoi(template[i+1 : i+j]); err == nil && n < len(args) {
					b.WriteString(argString(args[n]))
					i += j
					continue
				}
			}
		}
		b.WriteByte(template[i])
	}
	return b.String()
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

// Reporter collects diagnostics in report order.
type Reporter struct {
	Diagnostics []*Diagnostic
	seen        map[Diagnostic]bool
	// LockLevel above zero suppresses reports, as inside comments.
	LockLevel int
}

func NewReporter() *Reporter { return &Reporter{} }

func (r *Reporter) Report(l *Located) *Diagnostic {
	d := &Diagnostic{Code: l.code, Offset: l.offset, Length: l.length, Message: Format(l.code.Problem, l.args)}
	r.ReportError(d)
	return d
}

// ReportCode reports a code with arguments at a range.
func (r *Reporter) ReportCode(code *Code, offset, length int, args []any) {
	r.ReportError(&Diagnostic{Code: code, Offset: offset, Length: length, Message: Format(code.Problem, args)})
}

func (r *Reporter) ReportError(d *Diagnostic) {
	if r.LockLevel != 0 {
		return
	}
	// The analyzer records diagnostics in a set: an equal one is not recorded twice.
	if r.seen == nil {
		r.seen = map[Diagnostic]bool{}
	}
	if r.seen[*d] {
		return
	}
	r.seen[*d] = true
	r.Diagnostics = append(r.Diagnostics, d)
}

//go:build verifyport

package verify

import (
	"github.com/codenameakshay/dartgo/internal/diagnostic"
	"github.com/codenameakshay/dartgo/internal/scanner"
)

// The diagnostics the verifiers report, under the analyzer's names. A vReporter
// receives them; the library analyzer adapts its own reporter to it.

// vCode is a DiagnosticWithoutArguments.
type vCode struct{ Code *diagnostic.Code }

// vCodeArgs is a DiagnosticWithArguments; WithArguments returns the code's argument function.
type vCodeArgs[F any] struct {
	Code *diagnostic.Code
	F    F
}

func (c vCodeArgs[F]) WithArguments() F { return c.F }

type DiagnosticWithoutArguments = vCode
type DiagnosticWithArguments[F any] = vCodeArgs[F]

// vLocatable is a LocatableDiagnostic: a code with its arguments and context messages.
type vLocatable struct {
	Code            *diagnostic.Code
	Arguments       []any
	ContextMessages []vMessage
}

func newLocatable(code *diagnostic.Code, args ...any) vLocatable {
	return vLocatable{Code: code, Arguments: args}
}

// vLocated is a LocatableDiagnostic placed at a range of the source.
type vLocated struct {
	vLocatable
	Offset, Length int
}

// vMessage is a DiagnosticMessage: a context message at a range of a file.
type vMessage struct {
	FilePath       string
	Offset, Length int
	Message        string
	URL            *string
}

type DiagnosticMessage = vMessage
type DiagnosticMessageImpl = vMessage

func NewDiagnosticMessageImpl(filePath string, length int, message string, offset int, url *string) vMessage {
	return vMessage{FilePath: filePath, Offset: offset, Length: length, Message: message, URL: url}
}

// vReporter is what the verifiers ask of the analyzer's DiagnosticReporter.
type vReporter interface {
	Report(d vLocated)
}

func entitySpan(entity any) (offset, length int) {
	switch e := entity.(type) {
	case *scanner.Token:
		return e.Offset, e.Length()
	case interface {
		Offset() int
		Length() int
	}:
		return e.Offset(), e.Length()
	}
	panic("verify: not a syntactic entity")
}

func (c vCode) locatable() vLocatable { return vLocatable{Code: c.Code} }

func (c vCode) At(entity any) vLocated               { return c.locatable().At(entity) }
func (c vCode) AtOffset(length, offset int) vLocated { return c.locatable().AtOffset(length, offset) }
func (c vCode) AtSourceRange(r SourceRange) vLocated { return c.locatable().AtSourceRange(r) }
func (c vCode) WithContextMessages(m []vMessage) vLocatable {
	return c.locatable().WithContextMessages(m)
}

func (l vLocatable) At(entity any) vLocated {
	offset, length := entitySpan(entity)
	return vLocated{l, offset, length}
}

func (l vLocatable) AtOffset(length, offset int) vLocated { return vLocated{l, offset, length} }

func (l vLocatable) AtSourceRange(r SourceRange) vLocated { return vLocated{l, r.Offset(), r.Length()} }

func (l vLocatable) WithContextMessages(m []vMessage) vLocatable {
	l.ContextMessages = m
	return l
}

type SourceRange struct{ offset, length int }

func NewSourceRange(offset, length int) SourceRange { return SourceRange{offset, length} }
func (r SourceRange) Offset() int                   { return r.offset }
func (r SourceRange) Length() int                   { return r.length }
func (r SourceRange) End() int                      { return r.offset + r.length }

func vReport(r vReporter, d vLocated) { r.Report(d) }

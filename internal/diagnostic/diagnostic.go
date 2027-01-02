// Package diagnostic holds the analyzer's diagnostic codes and the reporter that
// records diagnostics. See doc.go for the call shape the translated code uses.
package diagnostic

import (
	"regexp"
	"strconv"
	"sync"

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
	TypeLint
)

// Severity is the analyzer's DiagnosticSeverity.
type Severity int

const (
	SeverityNone Severity = iota
	SeverityInfo
	SeverityWarning
	SeverityError
)

// Name is the severity's name as the analyzer prints it (DiagnosticSeverity.name).
func (s Severity) Name() string {
	return [...]string{"NONE", "INFO", "WARNING", "ERROR"}[s]
}

// Severity of the diagnostics of this type.
func (t Type) Severity() Severity {
	switch t {
	case TypeCompileTimeError, TypeSyntacticError:
		return SeverityError
	case TypeStaticWarning:
		return SeverityWarning
	case TypeHint, TypeTodo, TypeLint:
		return SeverityInfo
	}
	return SeverityNone
}

// Code is a diagnostic code with its message templates; {0}, {1} stand for arguments.
type Code struct {
	Name string
	// UniqueName is empty when it equals Name.
	UniqueName             string
	Problem                string
	Correction             string
	Type                   Type
	NumParameters          int
	HasPublishedDocs       bool
	IsUnresolvedIdentifier bool
}

// Unique is the code's unique name (DiagnosticCode.uniqueName).
func (c *Code) Unique() string {
	if c.UniqueName != "" {
		return c.UniqueName
	}
	return c.Name
}

// Severity of the code before analysis options change it.
func (c *Code) Severity() Severity { return c.Type.Severity() }

// IsIgnorable reports whether `// ignore` comments can suppress the code.
func (c *Code) IsIgnorable() bool { return c.Severity() != SeverityError }

// DiagnosticCode is implemented by every code: a *Code and a *CodeWithArguments.
type DiagnosticCode interface {
	DiagnosticCode() *Code
}

func (c *Code) DiagnosticCode() *Code { return c }

// CodeWithArguments is a code that takes arguments through WithArguments.
type CodeWithArguments[F any] struct {
	Code
	withArguments F
}

func (c *CodeWithArguments[F]) DiagnosticCode() *Code { return &c.Code }

// WithArguments returns the function that applies the arguments, named
// parameters in name order: diag.Xyz.WithArguments()(a, b).
func (c *CodeWithArguments[F]) WithArguments() F { return c.withArguments }

// DiagnosticMessage is a context message of a diagnostic.
type DiagnosticMessage struct {
	FilePath string
	Offset   int
	Length   int
	Message  string
	URL      *string
}

// LocatableDiagnostic is a code with its arguments and context messages, not yet
// placed in the source. A code without arguments is one itself.
type LocatableDiagnostic interface {
	DiagnosticCode
	Arguments() []any
	ContextMessages() []DiagnosticMessage
	At(entity any) *Located
	AtOffset(length, offset int) *Located
	AtSourceRange(r any) *Located
	WithContextMessages(messages []DiagnosticMessage) LocatableDiagnostic
}

// Locatable is the part of a LocatableDiagnostic the AST builder uses.
type Locatable interface {
	AtOffset(length, offset int) *Located
	At(entity any) *Located
}

// Range is a source range (SourceRange).
type Range interface {
	Offset() int
	Length() int
}

type locatable struct {
	code     *Code
	args     []any
	messages []DiagnosticMessage
}

func newLocatable(code *Code, args []any) LocatableDiagnostic {
	return &locatable{code: code, args: args}
}

// NewLocatable is LocatableDiagnosticImpl(code, arguments, contextMessages).
func NewLocatable(code DiagnosticCode, args []any, messages []DiagnosticMessage) LocatableDiagnostic {
	return &locatable{code: code.DiagnosticCode(), args: args, messages: messages}
}

func (l *locatable) DiagnosticCode() *Code                { return l.code }
func (l *locatable) Arguments() []any                     { return l.args }
func (l *locatable) ContextMessages() []DiagnosticMessage { return l.messages }
func (l *locatable) AtOffset(length, offset int) *Located { return &Located{l, offset, length} }
func (l *locatable) At(entity any) *Located               { o, n := Span(entity); return l.AtOffset(n, o) }
func (l *locatable) AtSourceRange(r any) *Located         { return l.At(r) }
func (l *locatable) WithContextMessages(m []DiagnosticMessage) LocatableDiagnostic {
	return &locatable{l.code, l.args, append(append([]DiagnosticMessage(nil), l.messages...), m...)}
}

func (c *Code) Arguments() []any                     { return nil }
func (c *Code) ContextMessages() []DiagnosticMessage { return nil }
func (c *Code) AtOffset(length, offset int) *Located { return &Located{c, offset, length} }
func (c *Code) At(entity any) *Located               { o, n := Span(entity); return c.AtOffset(n, o) }
func (c *Code) AtSourceRange(r any) *Located         { return c.At(r) }
func (c *Code) WithContextMessages(m []DiagnosticMessage) LocatableDiagnostic {
	return &locatable{code: c, messages: append([]DiagnosticMessage(nil), m...)}
}

// Located is a LocatableDiagnostic placed at a range of the source (LocatedDiagnostic).
type Located struct {
	Locatable LocatableDiagnostic
	offset    int
	length    int
}

func (l *Located) Offset() int { return l.offset }
func (l *Located) Length() int { return l.length }

// Placed at another range.
func (l *Located) AtOffset(length, offset int) *Located { return &Located{l.Locatable, offset, length} }
func (l *Located) At(entity any) *Located               { o, n := Span(entity); return l.AtOffset(n, o) }

// Span is the offset and length of what a diagnostic can be reported at: a node, a token or a range (nil, as in tests, is 0, 0).
func Span(entity any) (offset, length int) {
	switch e := entity.(type) {
	case nil:
		return 0, 0
	case *scanner.Token:
		return e.Offset, e.Length()
	case interface {
		Offset() int
		Length() int
	}:
		return e.Offset(), e.Length()
	case interface {
		Offset() int
		End() int
	}:
		return e.Offset(), e.End() - e.Offset()
	}
	panic("diagnostic: not a syntactic entity")
}

// Diagnostic is a diagnostic reported for a range of a source.
type Diagnostic struct {
	Code            *Code
	Offset          int
	Length          int
	Message         string
	Correction      string
	ContextMessages []DiagnosticMessage
	// Evaluated says that the position comes from a constant that did not evaluate. That
	// constant can be another library's, and then so is the offset.
	Evaluated bool
}

var placeholder = sync.OnceValue(func() *regexp.Regexp { return regexp.MustCompile(`\{(\d+)\}`) })

// Format substitutes the arguments for the {n} placeholders of a message template (formatList).
func Format(template string, args []any) string {
	if len(args) == 0 {
		return template
	}
	return placeholder().ReplaceAllStringFunc(template, func(m string) string {
		n, _ := strconv.Atoi(m[1 : len(m)-1])
		if n >= len(args) {
			return m
		}
		return ArgString(args[n])
	})
}

// ArgString is an argument as the analyzer prints it in a message (toString).
func ArgString(v any) string {
	switch x := v.(type) {
	case nil:
		return "null"
	case string:
		return x
	case int:
		return strconv.Itoa(x)
	case bool:
		return strconv.FormatBool(x)
	case *scanner.Token:
		return x.Lexeme()
	case interface{ GetDisplayString(bool, bool) string }:
		return x.GetDisplayString(false, true)
	case interface{ DisplayString(bool, bool) string }:
		return x.DisplayString(false, false)
	case interface{ Lexeme() string }:
		return x.Lexeme()
	case interface{ String() string }:
		return x.String()
	}
	return "?"
}

// ConvertTypeNames replaces the types and elements among the arguments with their
// display strings and returns the context messages that disambiguate equal names
// (convertTypeNames). internal/model sets it; without it ArgString formats them.
var ConvertTypeNames func(args []any) []DiagnosticMessage

// Source is what a reporter reports against.
type Source interface {
	FullName() string
	Uri() string
}

// Listener records diagnostics once each in report order (RecordingDiagnosticListener:
// the analyzer keeps them in a set, so an equal one is not recorded twice).
type Listener struct {
	Diagnostics []*Diagnostic
	// Evaluated says that a diagnostic with an Evaluated position was reported, even if
	// it was dropped later: whether an ignore comment matches depends on the position.
	Evaluated bool
	seen      map[diagnosticKey]bool
}

type diagnosticKey struct {
	code           *Code
	offset, length int
	message        string
}

func (l *Listener) OnDiagnostic(d *Diagnostic) {
	l.Evaluated = l.Evaluated || d.Evaluated
	if l.seen == nil {
		l.seen = map[diagnosticKey]bool{}
	}
	k := diagnosticKey{d.Code, d.Offset, d.Length, d.Message}
	if l.seen[k] {
		return
	}
	l.seen[k] = true
	l.Diagnostics = append(l.Diagnostics, d)
}

// Reporter is the analyzer's DiagnosticReporter: it creates diagnostics and
// passes them to its listener. A nil reporter or listener drops everything.
type Reporter struct {
	*Listener
	source    Source
	lockLevel int
}

// NewReporter records into a listener of its own.
func NewReporter() *Reporter { return &Reporter{Listener: &Listener{}} }

// NewSourceReporter reports against source into a listener of its own.
func NewSourceReporter(source Source) *Reporter {
	return &Reporter{Listener: &Listener{}, source: source}
}

// NewListenerReporter reports against source into listener, which reporters may share.
func NewListenerReporter(listener *Listener, source Source) *Reporter {
	return &Reporter{Listener: listener, source: source}
}

func (r *Reporter) Source() Source {
	if r == nil {
		return nil
	}
	return r.source
}

// LockLevel above zero suppresses reports, as inside comments.
func (r *Reporter) LockLevel() int {
	if r == nil {
		return 0
	}
	return r.lockLevel
}

func (r *Reporter) SetLockLevel(level int) {
	if r != nil {
		r.lockLevel = level
	}
}

// Report records a located diagnostic (LiterateDiagnosticReporter.report).
func (r *Reporter) Report(l *Located) *Diagnostic {
	return r.create(l.Locatable.DiagnosticCode(), l.offset, l.length, l.Locatable.Arguments(), l.Locatable.ContextMessages())
}

// AtEvaluated is AtOffset for a range taken from an invalid constant.
func (r *Reporter) AtEvaluated(offset, length int, code DiagnosticCode, args []any, messages []DiagnosticMessage) *Diagnostic {
	return r.report(&Diagnostic{Code: code.DiagnosticCode(), Offset: offset, Length: length, ContextMessages: messages, Evaluated: true}, args)
}

// AtOffset reports code with arguments and context messages at a range.
func (r *Reporter) AtOffset(offset, length int, code DiagnosticCode, args []any, messages []DiagnosticMessage) *Diagnostic {
	return r.create(code.DiagnosticCode(), offset, length, args, messages)
}

// AtNode, AtToken and AtEntity report at a syntactic entity.
func (r *Reporter) AtNode(node any, code DiagnosticCode, args []any, messages []DiagnosticMessage) *Diagnostic {
	o, n := Span(node)
	return r.AtOffset(o, n, code, args, messages)
}

func (r *Reporter) AtToken(token any, code DiagnosticCode, args []any, messages []DiagnosticMessage) *Diagnostic {
	return r.AtNode(token, code, args, messages)
}

func (r *Reporter) AtEntity(entity any, code DiagnosticCode, args []any, messages []DiagnosticMessage) *Diagnostic {
	return r.AtNode(entity, code, args, messages)
}

func (r *Reporter) AtSourceRange(rng Range, code DiagnosticCode, args []any, messages []DiagnosticMessage) *Diagnostic {
	return r.AtOffset(rng.Offset(), rng.Length(), code, args, messages)
}

// ReportCode reports a code with arguments at a range.
func (r *Reporter) ReportCode(code *Code, offset, length int, args []any) {
	r.create(code, offset, length, args, nil)
}

func (r *Reporter) create(code *Code, offset, length int, args []any, messages []DiagnosticMessage) *Diagnostic {
	return r.report(&Diagnostic{Code: code, Offset: offset, Length: length, ContextMessages: messages}, args)
}

// report fills in d's messages from args and records it.
func (r *Reporter) report(d *Diagnostic, args []any) *Diagnostic {
	code := d.Code
	args = append([]any(nil), args...)
	d.ContextMessages = append([]DiagnosticMessage(nil), d.ContextMessages...)
	if ConvertTypeNames != nil && r.records() {
		d.ContextMessages = append(d.ContextMessages, ConvertTypeNames(args)...)
	}
	problem, correction := code.texts()
	d.Message = Format(problem, args)
	if correction != "" {
		d.Correction = Format(correction, args)
	}
	r.ReportError(d)
	return d
}

func (r *Reporter) records() bool { return r != nil && r.Listener != nil && r.lockLevel == 0 }

// ReportError passes d to the listener unless the reporter is locked.
func (r *Reporter) ReportError(d *Diagnostic) {
	if r.records() {
		r.OnDiagnostic(d)
	}
}

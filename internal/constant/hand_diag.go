package constant

import (
	"sync"

	"github.com/codenameakshay/dartgo/internal/diagnostic"
	. "github.com/codenameakshay/dartgo/internal/model"
)

// The analyzer's diagnostic listeners: each records what the reporter made for it
// reports.

type diagnosticListener struct{ reporter *diagnostic.Reporter }

type RecordingDiagnosticListener = *diagnosticListener
type BooleanDiagnosticListener = *diagnosticListener

func NewRecordingDiagnosticListener() *diagnosticListener { return &diagnosticListener{} }
func NewBooleanDiagnosticListener() *diagnosticListener   { return &diagnosticListener{} }

func (l *diagnosticListener) Diagnostics() []Diagnostic {
	if l.reporter == nil {
		return nil
	}
	return l.reporter.Diagnostics
}

func (l *diagnosticListener) DiagnosticReported() bool { return len(l.Diagnostics()) != 0 }

func NewDiagnosticReporter(listener *diagnosticListener, source Source) DiagnosticReporter {
	r := diagnostic.NewSourceReporter(source)
	if listener != nil {
		listener.reporter = r
	}
	return r
}

type DiagnosticMessageImpl = DiagnosticMessage

func NewDiagnosticMessageImpl(filePath string, length int, message string, offset int, url *string) DiagnosticMessageImpl {
	return DiagnosticMessage{FilePath: filePath, Length: length, Message: message, Offset: offset, URL: url}
}

// annotationAdditionalErrors is ElementAnnotationImpl.additionalErrors: what
// evaluating an annotation's constructor call reported, by annotation.
var annotationAdditionalErrors sync.Map

// AnnotationConstantEvaluationErrors is ElementAnnotationImpl.constantEvaluationErrors.
func AnnotationConstantEvaluationErrors(a ElementAnnotationImpl) []Diagnostic {
	if r, ok := a.EvaluationResult().(CInvalidConstant); ok {
		l := r.LocatableDiagnostic()
		source := a.LibraryFragment().Source()
		d := diagnostic.NewSourceReporter(source)
		return []Diagnostic{d.AtOffset(r.Offset(), r.Length(), l, l.Arguments(), l.ContextMessages())}
	}
	if v, ok := annotationAdditionalErrors.Load(a); ok {
		return v.([]Diagnostic)
	}
	return nil
}

// elementDiagnosticRange is Element2Extension.diagnosticRange.
func elementDiagnosticRange(e Element) diagnostic.Range {
	location := e.NonSynthetic().BaseElement().(ElementImpl).FirstFragmentLocation()
	offset, length := -1, 0
	if o := location.NameOffset(); o != nil {
		offset = *o
	}
	if n := location.Name(); n != nil {
		length = len(*n)
	}
	return sourceRange{offset, length}
}

type sourceRange struct{ offset, length int }

func (r sourceRange) Offset() int { return r.offset }
func (r sourceRange) Length() int { return r.length }

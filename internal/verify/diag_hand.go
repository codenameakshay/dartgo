//go:build verifyport

package verify

import "github.com/codenameakshay/dartgo/internal/diagnostic"

// The analyzer's diagnostic names over internal/diagnostic (see its doc.go).

type DiagnosticWithoutArguments = *diagnostic.Code
type DiagnosticWithArguments[F any] = *diagnostic.CodeWithArguments[F]
type DiagnosticMessageImpl = diagnostic.DiagnosticMessage

func NewDiagnosticMessageImpl(filePath string, length int, message string, offset int, url *string) DiagnosticMessageImpl {
	return diagnostic.DiagnosticMessage{FilePath: filePath, Offset: offset, Length: length, Message: message, URL: url}
}

type SourceRange struct{ offset, length int }

func NewSourceRange(offset, length int) SourceRange { return SourceRange{offset, length} }
func (r SourceRange) Offset() int                   { return r.offset }
func (r SourceRange) Length() int                   { return r.length }
func (r SourceRange) End() int                      { return r.offset + r.length }

func entitySpan(entity any) (offset, length int) { return diagnostic.Span(entity) }

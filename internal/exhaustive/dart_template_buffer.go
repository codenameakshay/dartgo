// Port of pkg/_fe_analyzer_shared/lib/src/exhaustiveness/dart_template_buffer.dart.
package exhaustive

import "strings"

// DartTemplateBuffer accumulates a Dart code template: strings interspersed
// with semantic nodes that refer to parts of the user's program. The semantic
// values (constant, enum value, type) are client-defined and passed as any.
type DartTemplateBuffer interface {
	Write(text string)
	WriteBoolValue(value bool)
	WriteCoreType(name string)
	WriteEnumValue(value any, name string)
	WriteGeneralConstantValue(value any, name string)
	WriteGeneralType(typ any, name string)
}

// SimpleDartBuffer discards semantic information and produces a plain string.
type SimpleDartBuffer struct{ b strings.Builder }

func NewSimpleDartBuffer() *SimpleDartBuffer { return &SimpleDartBuffer{} }

func (s *SimpleDartBuffer) String() string    { return s.b.String() }
func (s *SimpleDartBuffer) Write(text string) { s.b.WriteString(text) }
func (s *SimpleDartBuffer) WriteBoolValue(value bool) {
	if value {
		s.b.WriteString("true")
	} else {
		s.b.WriteString("false")
	}
}
func (s *SimpleDartBuffer) WriteCoreType(name string)             { s.b.WriteString(name) }
func (s *SimpleDartBuffer) WriteEnumValue(value any, name string) { s.b.WriteString(name) }
func (s *SimpleDartBuffer) WriteGeneralConstantValue(value any, name string) {
	s.b.WriteString(name)
}
func (s *SimpleDartBuffer) WriteGeneralType(typ any, name string) { s.b.WriteString(name) }

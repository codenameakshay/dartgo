package oracleprint

import (
	"io"
	"strings"

	. "github.com/codenameakshay/dartgo/internal/model"
)

type Config = ElementTextConfiguration

func NewConfig() Config {
	return NewElementTextConfiguration(ElementTextConfiguration__filterTrue)
}

func OracleConfig() Config {
	c := NewConfig()
	c.SetWithCodeRanges(true)
	c.SetWithExportScope(true)
	c.SetWithAllSupertypes(true)
	return c
}

func LibraryText(library LibraryElementImpl, cfg Config) string {
	return GetLibraryText(cfg, "", library)
}

func (this *treeStringSinkObj) Write(o any) {
	_, _ = io.WriteString(this.f__sink.(io.Writer), rtStr(o))
}

func (this *treeStringSinkObj) WriteIndent() {
	this.self.Write(this.f__indent)
}

func (this *treeStringSinkObj) Writeln(o any) {
	this.self.Write(o)
	this.self.Write("\n")
}

func (this *idMapObj) OpIndex(object any) string {
	switch o := object.(type) {
	case Expression:
		return idFor(this.f_expressionMap, o, "expression_")
	case FragmentImpl:
		return idFor(this.f_fragmentMap, o, "#F")
	case ElementImpl:
		return idFor(this.f_elementMap, o, "#E")
	case PartIncludeImpl:
		return idFor(this.f_partMap, o, "part_")
	}
	return "???"
}

func idFor[K comparable](m map[K]string, k K, prefix string) string {
	if id, ok := m[k]; ok {
		return id
	}
	id := prefix + itoa(len(m))
	m[k] = id
	return id
}

func itoa(n int) string { return rtStr(n) }

func (this *_abstractElementWriterObj) _createAstPrinter() any { return nil }

func (this *_abstractElementWriterObj) _writeNode(node AstNode) {
	this.f__sink.WriteIndent()
	writeAstNode(this.f__sink, this.f__elementPrinter, node)
}

func (this *_abstractElementWriterObj) _writeExportEntries(e LibraryElementImpl) {
	entries := rtSortedBy(e.ExportEntries(), func(x ExportEntry) string { return x.Reference().DebugString(nil) })
	for _, entry := range entries {
		this.f__sink.WriteIndentedLine(func() {
			if entry.IsDeclared() {
				this.f__sink.Write("declared ")
			} else {
				locs := make([]string, 0, len(entry.Locations()))
				for _, l := range entry.Locations() {
					locs = append(locs, l.String())
				}
				this.f__sink.Write("exported[" + strings.Join(locs, ", ") + "] ")
			}
			this.f__elementPrinter.WriteReference(entry.Reference())
		})
	}
}

func (this *_element2WriterObj) _writeTypeInferenceError(err TopLevelInferenceError) {
	switch e := err.(type) {
	case nil:
	case interface{ Cycle() []string }:
		this.f__sink.WritelnWithIndent("typeInferenceError: dependencyCycle")
		this.f__sink.WithIndent(func() {
			this.f__sink.WritelnWithIndent("arguments: [" + strings.Join(e.Cycle(), ", ") + "]")
		})
	default:
		this.f__sink.WritelnWithIndent("typeInferenceError: overrideNoCombinedSuperSignature")
	}
}

// dartRuntimeType is the Dart runtimeType name of a model object: *model.fooImplObj is FooImpl.
func dartRuntimeType(v any) string {
	name := rtTypeOf(v)
	name = name[strings.LastIndexByte(name, '.')+1:]
	name = strings.TrimSuffix(name, "Obj")
	return strings.ToUpper(name[:1]) + name[1:]
}

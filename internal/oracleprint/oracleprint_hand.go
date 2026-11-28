package oracleprint

import (
	"io"
	"sort"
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

// nonPromotabilityEntries is info's entries in the linker's insertion order, which Dart's
// map keeps; names the linker did not record follow, sorted.
func nonPromotabilityEntries(info map[string]FieldNameNonPromotabilityInfo) []rtEntry[string, FieldNameNonPromotabilityInfo] {
	out := make([]rtEntry[string, FieldNameNonPromotabilityInfo], 0, len(info))
	seen := map[string]bool{}
	for _, k := range FieldNameNonPromotabilityOrder(info) {
		if v, ok := info[k]; ok && !seen[k] {
			seen[k] = true
			out = append(out, rtEntry[string, FieldNameNonPromotabilityInfo]{k, v})
		}
	}
	var rest []string
	for k := range info {
		if !seen[k] {
			rest = append(rest, k)
		}
	}
	sort.Strings(rest)
	for _, k := range rest {
		out = append(out, rtEntry[string, FieldNameNonPromotabilityInfo]{k, info[k]})
	}
	return out
}

// Member substitutions are built in the owner's type-parameter order. Offsets
// alone cannot recover that order for synthetic or recovered parameters.
func substitutionEntries(m map[TypeParameterElement]DartType) []rtEntry[TypeParameterElement, DartType] {
	out := rtEntries(m)
	if len(out) < 2 {
		return out
	}
	order := map[TypeParameterElement]int{}
	owner := out[0].Key.EnclosingElement()
	if generic, ok := owner.(interface{ TypeParameters() []TypeParameterElement }); ok && rtEvery(out, func(e rtEntry[TypeParameterElement, DartType]) bool {
		return e.Key.EnclosingElement() == owner
	}) {
		for i, parameter := range generic.TypeParameters() {
			order[parameter] = i + 1
		}
	}
	offset := func(e TypeParameterElement) int {
		if f, ok := e.(interface{ FirstFragment() Fragment }); ok && f.FirstFragment() != nil {
			return f.FirstFragment().Offset()
		}
		return -1
	}
	sort.SliceStable(out, func(i, j int) bool {
		pi, pj := order[out[i].Key], order[out[j].Key]
		if pi != pj {
			return pj == 0 || pi != 0 && pi < pj
		}
		oi, oj := offset(out[i].Key), offset(out[j].Key)
		if oi != oj {
			return oi < oj
		}
		ni, nj := rtStr(out[i].Key.Name()), rtStr(out[j].Key.Name())
		if ni != nj {
			return ni < nj
		}
		return out[i].Value.GetDisplayString(false, true) < out[j].Value.GetDisplayString(false, true)
	})
	return out
}

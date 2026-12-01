package model

import "github.com/codenameakshay/dartgo/internal/diagnostic"

// The analyzer's diagnostic types as the translated code names them.
type (
	Diagnostic          = *diagnostic.Diagnostic
	LocatableDiagnostic = diagnostic.LocatableDiagnostic
	LocatedDiagnostic   = *diagnostic.Located
	DiagnosticMessage   = diagnostic.DiagnosticMessage
	DiagnosticReporter  = *diagnostic.Reporter
)

var CouldNotInfer = diagnostic.CouldNotInfer

// LiterateDiagnosticReporter_report reports d; a nil reporter drops it.
func LiterateDiagnosticReporter_report(reporter DiagnosticReporter, d LocatedDiagnostic) Diagnostic {
	return reporter.Report(d)
}

func init() { diagnostic.ConvertTypeNames = ConvertTypeNames }

type typeToConvert struct {
	index       int
	displayName string
	elements    []Element
}

// ConvertTypeNames is the analyzer's convertTypeNames: types and elements among
// the arguments become display strings; equal display strings get "where ..."
// suffixes and context messages that say where each name is defined.
func ConvertTypeNames(arguments []any) []DiagnosticMessage {
	var order []string
	groups := map[string][]typeToConvert{}
	for i, argument := range arguments {
		var c typeToConvert
		switch a := argument.(type) {
		case TypeImpl:
			c = typeToConvert{i, a.GetDisplayString(false, true, true), nil}
			c.elements = typeElements(a)
		case Element:
			c = typeToConvert{i, a.DisplayString(false, false, false), []Element{a}}
		default:
			continue
		}
		if _, ok := groups[c.displayName]; !ok {
			order = append(order, c.displayName)
		}
		groups[c.displayName] = append(groups[c.displayName], c)
	}
	var messages []DiagnosticMessage
	for _, key := range order {
		group := groups[key]
		if len(group) == 1 {
			arguments[group[0].index] = group[0].displayName
			continue
		}
		nameToElements := map[string]map[Element]bool{}
		for _, t := range group {
			for _, e := range t.elements {
				name := elementName(e)
				if nameToElements[name] == nil {
					nameToElements[name] = map[Element]bool{}
				}
				nameToElements[name][e] = true
			}
		}
		for _, t := range group {
			buffer := ""
			for _, e := range t.elements {
				nonSynthetic := e.NonSynthetic()
				name := elementName(nonSynthetic)
				path, offset, length := elementLocation(nonSynthetic)
				if len(nameToElements[name]) > 1 {
					if buffer == "" {
						buffer = "where "
					} else {
						buffer += ", "
					}
					buffer += name + " is defined in " + path
				}
				messages = append(messages, DiagnosticMessage{FilePath: path, Message: name + " is defined in " + path, Offset: offset, Length: length})
			}
			if buffer != "" {
				arguments[t.index] = t.displayName + " (" + buffer + ")"
			} else {
				arguments[t.index] = t.displayName
			}
		}
	}
	return messages
}

func elementName(e Element) string {
	if n := e.Name(); n != nil {
		return *n
	}
	if _, ok := e.(ExtensionElement); ok {
		return "<unnamed extension>"
	}
	return "<unnamed>"
}

// typeElements is _TypeToConvert.allElements: the named interface elements the
// type's display string mentions.
func typeElements(t DartType) []Element {
	var elements []Element
	seen := map[Element]bool{}
	var add func(t DartType)
	add = func(t DartType) {
		switch t := t.(type) {
		case FunctionType:
			add(t.ReturnType())
			for _, p := range t.FormalParameters() {
				add(p.Type())
			}
		case RecordType:
			for _, f := range t.PositionalFields() {
				add(f.Type())
			}
			for _, f := range t.NamedFields() {
				add(f.Type())
			}
		case InterfaceType:
			e := Element(t.Element())
			if !seen[e] {
				seen[e] = true
				elements = append(elements, e)
				for _, a := range t.TypeArguments() {
					add(a)
				}
			}
		}
	}
	add(t)
	out := elements[:0]
	for _, e := range elements {
		if n := e.Name(); n != nil && *n != "" {
			out = append(out, e)
		}
	}
	return out
}

// elementLocation is _DiagnosticLocation.forElement.
func elementLocation(e Element) (path string, offset, length int) {
	impl, ok := e.NonSynthetic().(ElementImpl)
	if !ok {
		return "", -1, 0
	}
	location := impl.FirstFragmentLocation()
	if f := location.LibraryFragment(); f != nil {
		path = f.Source().FullName()
	}
	switch {
	case location.NameOffset() != nil:
		offset = *location.NameOffset()
		if n := location.Name(); n != nil {
			length = rtUTF16Length(*n)
		}
	case location.FirstTokenOffset() != nil:
		offset = *location.FirstTokenOffset()
	default:
		offset = -1
	}
	return path, offset, length
}

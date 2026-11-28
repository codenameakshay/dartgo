// Port of pkg/_fe_analyzer_shared/lib/src/exhaustiveness/test_helper.dart.
package exhaustive

import (
	"sort"
	"strings"
)

// Tags used for id-testing of exhaustiveness.
const (
	TagError            = "error"
	TagScrutineeType    = "type"
	TagScrutineeFields  = "fields"
	TagSpace            = "space"
	TagSubtypes         = "subtypes"
	TagExpandedSubtypes = "expandedSubtypes"
	TagCheckingOrder    = "checkingOrder"
)

// SpacesToText returns a textual representation for space used for testing.
func SpacesToText(space *Space) string {
	text := space.String()
	if strings.HasPrefix(text, "[") && (strings.HasSuffix(text, "]") || strings.HasSuffix(text, "]?")) {
		return "<" + text + ">"
	}
	return text
}

// FieldsToText returns a textual representation for fieldsOfInterest used for
// testing.
func FieldsToText(typ StaticType, objectFieldLookup ObjectPropertyLookup, fieldsOfInterest []Key) string {
	sorted := append([]Key{}, fieldsOfInterest...)
	sort.SliceStable(sorted, func(i, j int) bool { return sorted[i].CompareTo(sorted[j]) < 0 })
	var sb strings.Builder
	comma := ""
	sb.WriteString("{")
	for _, key := range sorted {
		sb.WriteString(comma)
		if ek, ok := key.(*ExtensionKey); ok {
			sb.WriteString(ek.ReceiverType.String() + "." + ek.name + ":" + StaticTypeToText(ek.Type))
		} else {
			fieldType := typ.GetPropertyType(objectFieldLookup, key)
			sb.WriteString(key.Name() + ":")
			if fieldType != nil {
				sb.WriteString(StaticTypeToText(fieldType))
			} else {
				sb.WriteString("-")
			}
		}
		comma = ","
	}
	sb.WriteString("}")
	return sb.String()
}

func StaticTypeToText(typ StaticType) string { return typ.String() }

// TypesToText returns a textual representation of types used for testing, or
// "" and false when types is empty.
func TypesToText(types []StaticType) (string, bool) {
	if len(types) == 0 {
		return "", false
	}
	parts := make([]string, len(types))
	for i, t := range types {
		parts[i] = StaticTypeToText(t)
	}
	return "{" + strings.Join(parts, ",") + "}", true
}

func NonExhaustivenessToText(n *NonExhaustiveness) string {
	var sb strings.Builder
	sb.WriteString("non-exhaustive:")
	delimiter := ""
	for _, w := range n.Witnesses {
		sb.WriteString(delimiter)
		witnessText := w.AsWitness()
		correctionText := w.AsCorrection()
		if witnessText != correctionText {
			sb.WriteString(witnessText + "/" + correctionText)
		} else {
			sb.WriteString(witnessText)
		}
		delimiter = ";"
	}
	return sb.String()
}

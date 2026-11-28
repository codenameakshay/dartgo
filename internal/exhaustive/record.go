// Port of pkg/_fe_analyzer_shared/lib/src/exhaustiveness/types/record.dart.
package exhaustive

import "strings"

// RecordStaticType is the StaticType for a record type.
type RecordStaticType[T comparable] struct {
	*TypeBasedStaticType[T]
}

func NewRecordStaticType[T comparable](typeOperations TypeOperations[T], fieldLookup FieldLookup[T], typ T) *RecordStaticType[T] {
	r := &RecordStaticType[T]{newTypeBasedStaticType(typeOperations, fieldLookup, typ, false)}
	r.setSelf(r)
	return r
}

func (r *RecordStaticType[T]) IsRecord() bool { return true }

func (r *RecordStaticType[T]) SpaceToText(spaceProperties, additionalSpaceProperties *KeyMap[*Space]) string {
	var sb strings.Builder
	sb.WriteString("(")
	comma := ""
	text := func(key Key, st StaticType) string {
		if s, ok := spaceProperties.Get(key); ok {
			return s.String()
		}
		return st.String()
	}
	for _, e := range r.Fields().Entries() {
		switch e.Key.(type) {
		case *RecordIndexKey:
			sb.WriteString(comma)
			comma = ", "
			sb.WriteString(text(e.Key, e.Value))
		case *RecordNameKey:
			sb.WriteString(comma)
			comma = ", "
			sb.WriteString(e.Key.Name() + ": " + text(e.Key, e.Value))
		}
	}
	sb.WriteString(")")
	additionalStart := "("
	additionalEnd := ""
	comma = ""
	for _, m := range []*KeyMap[*Space]{spaceProperties, additionalSpaceProperties} {
		for _, e := range m.Entries() {
			if _, isRecord := e.Key.(RecordKey); !isRecord {
				sb.WriteString(additionalStart)
				additionalStart = ""
				additionalEnd = ")"
				sb.WriteString(comma)
				comma = ", "
				sb.WriteString(e.Key.Name() + ": " + e.Value.String())
			}
		}
	}
	sb.WriteString(additionalEnd)
	return sb.String()
}

func (r *RecordStaticType[T]) WitnessToDart(buffer DartTemplateBuffer, witness *PropertyWitness, witnessFields *KeyMap[*PropertyWitness], forCorrection bool) {
	buffer.Write("(")
	comma := ""
	for _, e := range r.Fields().Entries() {
		switch e.Key.(type) {
		case *RecordIndexKey:
			buffer.Write(comma)
			comma = ", "
			if field, ok := witnessFields.Get(e.Key); ok {
				field.WitnessToDart(buffer, forCorrection)
			} else {
				buffer.Write("_")
			}
		case *RecordNameKey:
			buffer.Write(comma)
			comma = ", "
			buffer.Write(e.Key.Name())
			buffer.Write(": ")
			if field, ok := witnessFields.Get(e.Key); ok {
				field.WitnessToDart(buffer, forCorrection)
			} else {
				buffer.Write("_")
			}
		}
	}
	buffer.Write(")")
	writeObjectFields(buffer, witnessFields, forCorrection, func(k Key) bool {
		_, isRecord := k.(RecordKey)
		return !isRecord
	})
}

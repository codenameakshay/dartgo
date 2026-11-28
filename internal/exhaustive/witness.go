// Port of pkg/_fe_analyzer_shared/lib/src/exhaustiveness/witness.dart.
package exhaustive

// Predicate describes a pattern that matches the value or a field accessed
// from it. Used only to generate the witness description.
type Predicate struct {
	// Path is the path of getters from the original matched value to the value
	// tested by this predicate.
	Path *Path
	// StaticType is the static type of the context; ValueType is a subtype of it.
	StaticType StaticType
	// ValueType is the type this predicate tests.
	ValueType StaticType
}

func NewPredicate(path *Path, staticType, valueType StaticType) *Predicate {
	return &Predicate{path, staticType, valueType}
}

func (p *Predicate) String() string {
	return "Predicate(path=" + p.Path.String() + ",type=" + p.ValueType.String() + ")"
}

// Witness shows an unmatched case: it builds a pattern-like string from its
// predicates.
type Witness struct {
	predicates []*Predicate
	witness    *PropertyWitness
}

func NewWitness(predicates []*Predicate) *Witness { return &Witness{predicates: predicates} }

func (w *Witness) build() *PropertyWitness {
	if w.witness == nil {
		witness := NewPropertyWitness()
		for _, p := range w.predicates {
			here := witness
			for _, field := range p.Path.ToList() {
				here = here.Properties.PutIfAbsent(field, NewPropertyWitness)
			}
			here.StaticType = p.StaticType
			here.ValueType = p.ValueType
		}
		w.witness = witness
	}
	return w.witness
}

func (w *Witness) AsWitness() string    { return w.build().AsWitness() }
func (w *Witness) AsCorrection() string { return w.build().AsCorrection() }

func (w *Witness) ToDart(buffer DartTemplateBuffer, forCorrection bool) {
	w.build().WitnessToDart(buffer, forCorrection)
}

func (w *Witness) String() string { return w.build().String() }

// PropertyWitness turns a list of Predicates into a string.
type PropertyWitness struct {
	StaticType StaticType
	ValueType  StaticType
	Properties *KeyMap[*PropertyWitness]
}

func NewPropertyWitness() *PropertyWitness {
	return &PropertyWitness{StaticTypeNullableObject, StaticTypeNullableObject, NewKeyMap[*PropertyWitness]()}
}

type witnessGroup struct {
	typ    StaticType
	fields *KeyMap[*PropertyWitness]
}

func (p *PropertyWitness) WitnessToDart(buffer DartTemplateBuffer, forCorrection bool) {
	if p.Properties.Len() > 0 {
		var groups []*witnessGroup
		byType := map[uint64][]*witnessGroup{}
		group := func(t StaticType) *KeyMap[*PropertyWitness] {
			h := staticTypeHash(t)
			for _, g := range byType[h] {
				if g.typ.Equal(t) {
					return g.fields
				}
			}
			g := &witnessGroup{t, NewKeyMap[*PropertyWitness]()}
			groups = append(groups, g)
			byType[h] = append(byType[h], g)
			return g.fields
		}
		for _, e := range p.Properties.Entries() {
			if forCorrection && e.Value.IsTrivial() {
				continue
			}
			if ek, ok := e.Key.(*ExtensionKey); ok {
				group(ek.ReceiverType).Put(e.Key, e.Value)
			} else {
				group(p.ValueType).Put(e.Key, e.Value)
			}
		}
		if len(groups) > 0 {
			and := ""
			for _, g := range groups {
				buffer.Write(and)
				and = " && "
				g.typ.WitnessToDart(buffer, p, g.fields, forCorrection)
			}
			return
		}
	}
	p.ValueType.WitnessToDart(buffer, p, nil, forCorrection)
}

func (p *PropertyWitness) IsTrivial() bool {
	if !p.StaticType.IsSubtypeOf(p.ValueType) {
		return false
	}
	for _, e := range p.Properties.Entries() {
		if !e.Value.IsTrivial() {
			return false
		}
	}
	return true
}

// AsWitness returns the witness as pattern syntax including all subproperties.
func (p *PropertyWitness) AsWitness() string {
	b := NewSimpleDartBuffer()
	p.WitnessToDart(b, false)
	return b.String()
}

// AsCorrection returns the witness as pattern syntax without subproperties
// that fully match the static type.
func (p *PropertyWitness) AsCorrection() string {
	b := NewSimpleDartBuffer()
	p.WitnessToDart(b, true)
	return b.String()
}

func (p *PropertyWitness) String() string { return p.AsWitness() }

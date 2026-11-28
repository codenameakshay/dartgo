package exhaustive

import (
	"fmt"
	"strings"
	"testing"
)

// The expected texts were produced by running the Dart implementation on the
// same environment (test_helper.dart nonExhaustivenessToText).
func TestWitnessText(t *testing.T) {
	env := newTestEnv()
	a := env.createClass("A", sealed())
	b := env.createClass("B", inherits(a))
	c := env.createClass("C", inherits(a))
	r := env.createRecordType(F("x", a), F("y", a))
	k := env.createClass("K", withFields(F("f", a)))

	for _, tc := range []struct {
		name  string
		typ   StaticType
		cases []any
		want  string
	}{
		{"sealed missing subtype", a, []any{b}, "non-exhaustive:C()"},
		{"empty switch lists every subtype", a, []any{}, "non-exhaustive:B();C()"},
		{"nullable missing null", a.Nullable(), []any{b, c}, "non-exhaustive:null"},
		{"record field", r, []any{ty(r, F("x", b))}, "non-exhaustive:(x: C(), y: _)"},
		{"record nested", r, []any{ty(r, F("x", b), F("y", b)), ty(r, F("x", c))}, "non-exhaustive:(x: B(), y: C())"},
		{"object field", k, []any{ty(k, F("f", b))}, "non-exhaustive:K(f: C())"},
		{"nullable object", k.Nullable(), []any{ty(k, F("f", a))}, "non-exhaustive:null"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			n := ComputeExhaustiveness(env, tc.typ, make([]bool, len(tc.cases)), parseSpaces(tc.cases), nil)
			if n == nil {
				t.Fatalf("exhaustive, want %q", tc.want)
			}
			if got := NonExhaustivenessToText(n); got != tc.want {
				t.Errorf("got %q, want %q", got, tc.want)
			}
		})
	}
}

func TestWitnessOrdersFieldsByDartCodeUnits(t *testing.T) {
	env := newTestEnv()
	a := env.createClass("A", sealed())
	b := env.createClass("B", inherits(a))
	env.createClass("C", inherits(a))
	const bmp, supplementary = "Ａ", "𐐀"
	k := env.createClass("K", withFields(F(bmp, a), F(supplementary, a)))
	cases := parseSpaces([]any{ty(k, F(bmp, b), F(supplementary, b))})
	n := ComputeExhaustiveness(env, k, []bool{false}, cases, nil)
	if n == nil || len(n.Witnesses) == 0 {
		t.Fatal("missing witness")
	}
	const want = "K(𐐀: B(), Ａ: C())"
	if got := n.Witnesses[0].AsWitness(); got != want {
		t.Fatalf("witness = %q, want %q", got, want)
	}
	if NewMapKey(1, supplementary).CompareTo(NewMapKey(2, bmp)) >= 0 ||
		NewExtensionKey(k, supplementary, a).CompareTo(NewExtensionKey(k, bmp, a)) >= 0 {
		t.Fatal("map and extension keys must also sort by UTF-16 code units")
	}
}

type namedWitnessType struct{ countedExpansionLeaf }

func (t namedWitnessType) Equal(other StaticType) bool {
	if o, ok := other.(namedWitnessType); ok {
		return t.countedExpansionLeaf.Equal(o.countedExpansionLeaf)
	}
	return false
}

func (t namedWitnessType) WitnessToDart(buffer DartTemplateBuffer, _ *PropertyWitness, _ *KeyMap[*PropertyWitness], _ bool) {
	buffer.Write(t.name)
}

func TestWitnessGroupsExtensionReceiversWithoutComparingEveryPair(t *testing.T) {
	const n = 500
	var hits int
	witness := NewPropertyWitness()
	names := make([]string, 0, n)
	for i := range n {
		name := fmt.Sprintf("Receiver%d()", i)
		names = append(names, name)
		receiver := namedWitnessType{countedExpansionLeaf{StaticTypeNever, name, &hits}}
		witness.Properties.Put(NewExtensionKey(receiver, "field", StaticTypeNever), NewPropertyWitness())
	}
	if got := witness.AsWitness(); got != strings.Join(names, " && ") {
		t.Fatal("extension receiver groups lost witness order")
	}
	if hits > 6*n {
		t.Fatalf("grouping %d extension receivers used %d equality checks", n, hits)
	}
}

package project

import (
	"errors"
	"fmt"
	"hash/maphash"
	"math"
	"regexp"
	"strconv"
	"strings"
	"sync"
	"unicode/utf8"
)

// NodeKind is the kind of a YAML node.
type NodeKind int

const (
	ScalarNode NodeKind = iota
	MapNode
	ListNode
)

// Node is a parsed YAML value. A scalar's Value is nil, bool, int, float64 or string;
// map entries keep their source order.
type Node struct {
	Kind  NodeKind
	Value any
	List  []*Node
	Keys  []*Node
	Vals  []*Node
	start yposition
	end   int
	hash  uint64
}

// Offset and Length give the node's source span in UTF-16 code units.
func (n *Node) Offset() int { return n.start.offset }
func (n *Node) Length() int { return n.end - n.start.offset }

// YAMLLineStarts returns Dart LineInfo offsets for decoded YAML file content.
func YAMLLineStarts(src string) []int {
	text := encodeUTF16(src)
	starts := []int{0}
	for i, c := range text {
		if c == cLF || c == cCR && (i+1 == len(text) || text[i+1] != cLF) {
			starts = append(starts, i+1)
		}
	}
	return starts
}

// ValueAt is the value of the entry whose key is the string key, or nil.
func (n *Node) ValueAt(key string) *Node {
	if n == nil || n.Kind != MapNode {
		return nil
	}
	for i, k := range n.Keys {
		if k.Kind == ScalarNode {
			if s, ok := k.Value.(string); ok && s == key {
				return n.Vals[i]
			}
		}
	}
	return nil
}

// KeyAt returns the source node of a string key, or nil.
func (n *Node) KeyAt(key string) *Node {
	if n != nil && n.Kind == MapNode {
		for _, k := range n.Keys {
			if s, ok := k.String(); ok && s == key {
				return k
			}
		}
	}
	return nil
}

// HasKey compares YAML keys (which need not be strings).
func (n *Node) HasKey(key *Node) bool {
	if n != nil && n.Kind == MapNode {
		for _, k := range n.Keys {
			if yamlEqual(k, key) {
				return true
			}
		}
	}
	return false
}

// IsNullScalar reports whether n is a scalar null.
func (n *Node) IsNullScalar() bool { return n != nil && n.Kind == ScalarNode && n.Value == nil }

// String is the scalar's value when it is a string.
func (n *Node) String() (string, bool) {
	if n != nil && n.Kind == ScalarNode {
		s, ok := n.Value.(string)
		return s, ok
	}
	return "", false
}

// Bool is the scalar's value when it is a bool.
func (n *Node) Bool() (bool, bool) {
	if n != nil && n.Kind == ScalarNode {
		b, ok := n.Value.(bool)
		return b, ok
	}
	return false, false
}

// Any converts the tree to map[string]any, []any and scalars, the shape ParseYAML returns.
func (n *Node) Any() any {
	if n == nil {
		return nil
	}
	switch n.Kind {
	case MapNode:
		m := map[string]any{}
		for i, k := range n.Keys {
			m[fmt.Sprint(k.Value)] = n.Vals[i].Any()
		}
		return m
	case ListNode:
		l := make([]any, len(n.List))
		for i, e := range n.List {
			l[i] = e.Any()
		}
		return l
	}
	return n.Value
}

// DartString renders n like Dart's toString() of the value package:yaml hands out:
// `{a: 1, b: [x, y]}`, `null`, unquoted strings and doubles such as `1.0` or `1e+20`.
func (n *Node) DartString() string {
	var b strings.Builder
	n.writeDart(&b)
	return b.String()
}

func (n *Node) writeDart(b *strings.Builder) {
	switch {
	case n == nil:
		b.WriteString("null")
	case n.Kind == ListNode:
		b.WriteByte('[')
		for i, e := range n.List {
			if i > 0 {
				b.WriteString(", ")
			}
			e.writeDart(b)
		}
		b.WriteByte(']')
	case n.Kind == MapNode:
		b.WriteByte('{')
		for i, k := range n.Keys {
			if i > 0 {
				b.WriteString(", ")
			}
			k.writeDart(b)
			b.WriteString(": ")
			n.Vals[i].writeDart(b)
		}
		b.WriteByte('}')
	default:
		b.WriteString(dartScalarString(n.Value))
	}
}

func dartScalarString(v any) string {
	switch v := v.(type) {
	case nil:
		return "null"
	case float64:
		return dartDoubleString(v)
	case string:
		return v
	}
	return fmt.Sprint(v)
}

// dartDoubleString is Dart's double.toString().
func dartDoubleString(f float64) string {
	switch {
	case math.IsNaN(f):
		return "NaN"
	case math.IsInf(f, 1):
		return "Infinity"
	case math.IsInf(f, -1):
		return "-Infinity"
	case f == 0:
		if math.Signbit(f) {
			return "-0.0"
		}
		return "0.0"
	}
	sign := ""
	if f < 0 {
		sign, f = "-", -f
	}
	e := strconv.FormatFloat(f, 'e', -1, 64)
	mant, exp, _ := strings.Cut(e, "e")
	digits := strings.Replace(mant, ".", "", 1)
	x, _ := strconv.Atoi(exp)
	k, n := len(digits), x+1
	switch {
	case k <= n && n <= 21:
		return sign + digits + strings.Repeat("0", n-k) + ".0"
	case 0 < n && n <= 21:
		return sign + digits[:n] + "." + digits[n:]
	case -6 < n && n <= 0:
		return sign + "0." + strings.Repeat("0", -n) + digits
	}
	m := digits[:1]
	if k > 1 {
		m += "." + digits[1:]
	}
	es := "+"
	if n-1 < 0 {
		es = "-"
	}
	return sign + m + "e" + es + strconv.Itoa(abs(n-1))
}

func abs(i int) int {
	if i < 0 {
		return -i
	}
	return i
}

// ParseYAML reads YAML like package:yaml's loadYamlNode. Maps are map[string]any,
// lists []any; scalars are string, int, float64, bool or nil.
func ParseYAML(src string) (any, error) {
	n, err := ParseYAMLNode(src)
	if n == nil {
		return nil, err
	}
	return n.Any(), err
}

// ParseYAMLNode reads YAML like package:yaml's loadYamlNode: the whole of YAML 1.2
// with its core schema, one document at most, and an error wherever package:yaml
// throws. A stream with no document gives a nil node. Aliases share their node;
// expanding more than 16384 nodes through aliases is an error.
func ParseYAMLNode(src string) (*Node, error) {
	node, _, err := ParseYAMLNodeWithWarnings(src)
	return node, err
}

// ParseYAMLNodeWithWarnings also reports whether package:yaml would emit a
// directive warning while loading the document.
func ParseYAMLNodeWithWarnings(src string) (*Node, bool, error) {
	if !utf8.ValidString(src) {
		return nil, false, fmt.Errorf("invalid UTF-8 in YAML")
	}
	// Dart's UTF-8 decoder drops a leading BOM when the file is read.
	scanner := newYScanner(strings.TrimPrefix(src, "\ufeff"))
	node, err := loadYAML(scanner)
	return node, scanner.warned, err
}

func scalarNode(v any) *Node { return &Node{Kind: ScalarNode, Value: v} }

func (n *Node) addEntry(index map[uint64][]*Node, key, value *Node) error {
	hash := key.keyHash()
	for _, existing := range index[hash] {
		if yamlEqual(key, existing) {
			return fmt.Errorf("duplicate mapping key")
		}
	}
	index[hash] = append(index[hash], key)
	n.Keys = append(n.Keys, key)
	n.Vals = append(n.Vals, value)
	return nil
}

var yamlKeySeed = maphash.MakeSeed()

func (n *Node) keyHash() uint64 {
	if n.hash != 0 {
		return n.hash
	}
	const mix = 0x9e3779b185ebca87
	switch n.Kind {
	case ListNode:
		n.hash = uint64(ListNode)
		for _, child := range n.List {
			n.hash = n.hash*mix ^ child.keyHash()
		}
	case MapNode:
		n.hash = uint64(MapNode)
		for i, key := range n.Keys {
			kh := maphash.Comparable(yamlKeySeed, yamlMapEntryKey(key))
			// Map equality does not depend on entry order.
			n.hash += (kh*mix ^ n.Vals[i].keyHash()) * mix
		}
	default:
		n.hash = maphash.Comparable(yamlKeySeed, yamlScalarKey(n.Value))
	}
	return n.hash
}

func yamlMapEntryKey(key *Node) any {
	if key.Kind == ScalarNode {
		return yamlScalarKey(key.Value)
	}
	return key
}

// yamlEqual is package:yaml's deepEquals on mapping keys. Inside a map, a key
// that is a collection only matches the identical node, as Dart's
// Map.containsKey compares with ==.
func yamlEqual(a, b *Node) bool {
	if a == b {
		return true
	}
	if a.Kind != b.Kind {
		return false
	}
	switch a.Kind {
	case ListNode:
		if len(a.List) != len(b.List) {
			return false
		}
		for i := range a.List {
			if !yamlEqual(a.List[i], b.List[i]) {
				return false
			}
		}
		return true
	case MapNode:
		if len(a.Keys) != len(b.Keys) {
			return false
		}
		entries := make(map[any]*Node, len(b.Keys))
		for i, key := range b.Keys {
			entries[yamlMapEntryKey(key)] = b.Vals[i]
		}
		for i, key := range a.Keys {
			if v, ok := entries[yamlMapEntryKey(key)]; !ok || !yamlEqual(a.Vals[i], v) {
				return false
			}
		}
		return true
	}
	return yamlScalarKey(a.Value) == yamlScalarKey(b.Value)
}

func yamlScalarKey(value any) any {
	if f, ok := value.(float64); ok {
		if math.IsNaN(f) {
			return struct{}{}
		}
		if f >= -0x1p63 && f < 0x1p63 {
			if i := int(f); float64(i) == f {
				return i
			}
		}
	}
	return value
}

// resolvePlain is package:yaml's core-schema resolution of an untagged plain scalar.
func resolvePlain(s string) any {
	if s == "" {
		return nil
	}
	var v any
	ok := false
	switch c := s[0]; {
	case c == '.' || c == '+' || c == '-' || (c >= '0' && c <= '9'):
		v, ok = parseYAMLNumber(s, true, true)
	case (c == 'n' || c == 'N') && len(s) == 4:
		ok = s == "null" || s == "Null" || s == "NULL"
	case (c == 't' || c == 'T') && len(s) == 4, (c == 'f' || c == 'F') && len(s) == 5:
		v, ok = parseYAMLBool(s)
	case s == "~":
		ok = true
	}
	if !ok {
		return s
	}
	return v
}

// resolveTagged resolves a scalar with an explicit tag; ok is false where package:yaml throws.
func resolveTagged(tag, s string) (any, bool) {
	switch tag {
	case "tag:yaml.org,2002:null":
		return nil, s == "" || s == "null" || s == "Null" || s == "NULL" || s == "~"
	case "tag:yaml.org,2002:bool":
		return parseYAMLBool(s)
	case "tag:yaml.org,2002:int":
		if s == "" {
			return nil, false
		}
		return parseYAMLNumber(s, true, false)
	case "tag:yaml.org,2002:float":
		if len(s) < 2 {
			return nil, false
		}
		return parseYAMLNumber(s, false, true)
	case "tag:yaml.org,2002:str":
		return s, true
	}
	return nil, false
}

func parseYAMLBool(s string) (any, bool) {
	switch s {
	case "true", "True", "TRUE":
		return true, true
	case "false", "False", "FALSE":
		return false, true
	}
	return nil, false
}

func isASCIIDigit(c byte) bool { return c >= '0' && c <= '9' }

func parseYAMLNumber(s string, allowInt, allowFloat bool) (any, bool) {
	first := s[0]
	if allowInt && len(s) == 1 {
		if isASCIIDigit(first) {
			return int(first - '0'), true
		}
		return nil, false
	}
	second := s[1]
	if allowInt && first == '0' {
		if second == 'x' {
			return dartIntTryParseHex(s)
		}
		if second == 'o' {
			return dartIntTryParse(s[2:], 8)
		}
	}
	if isASCIIDigit(first) || ((first == '+' || first == '-') && isASCIIDigit(second)) {
		if allowInt {
			if v, ok := dartIntTryParse(s, 10); ok {
				return v, true
			}
		}
		if allowFloat {
			return dartDoubleTryParse(s)
		}
		return nil, false
	}
	if !allowFloat {
		return nil, false
	}
	if (first == '.' && isASCIIDigit(second)) || ((first == '-' || first == '+') && second == '.') {
		switch s {
		case "+.inf", "+.Inf", "+.INF":
			return math.Inf(1), true
		case "-.inf", "-.Inf", "-.INF":
			return math.Inf(-1), true
		}
		return dartDoubleTryParse(s)
	}
	switch s {
	case ".inf", ".Inf", ".INF":
		return math.Inf(1), true
	case ".nan", ".NaN", ".NAN":
		return math.NaN(), true
	}
	return nil, false
}

// dartTrim is Dart's String.trim().
func dartTrim(s string) string {
	return strings.TrimFunc(s, func(r rune) bool {
		switch {
		case r >= 0x09 && r <= 0x0D, r == 0x20, r == 0x85, r == 0xA0, r == 0x1680,
			r >= 0x2000 && r <= 0x200A, r == 0x2028, r == 0x2029, r == 0x202F,
			r == 0x205F, r == 0x3000, r == 0xFEFF:
			return true
		}
		return false
	})
}

// dartIntTryParse is int.tryParse(s, radix: radix) for radix 8 and 10.
func dartIntTryParse(s string, radix int) (any, bool) {
	s = dartTrim(s)
	v, err := strconv.ParseInt(s, radix, 64)
	if err != nil {
		return nil, false
	}
	return int(v), true
}

// dartIntTryParseHex is int.tryParse on a `0x` literal, which wraps values up to 2^64-1.
func dartIntTryParseHex(s string) (any, bool) {
	s = dartTrim(s)
	v, err := strconv.ParseUint(s[2:], 16, 64)
	if err != nil {
		return nil, false
	}
	return int(int64(v)), true
}

var dartDoubleRe = sync.OnceValue(func() *regexp.Regexp {
	return regexp.MustCompile(`^[+-]?(?:[0-9]+(?:\.[0-9]*)?|\.[0-9]+)(?:[eE][+-]?[0-9]+)?$`)
})

// dartDoubleTryParse is double.tryParse for the decimal forms the YAML resolver reaches.
func dartDoubleTryParse(s string) (any, bool) {
	s = dartTrim(s)
	if !dartDoubleRe().MatchString(s) {
		return nil, false
	}
	f, err := strconv.ParseFloat(s, 64)
	if err != nil && !errors.Is(err, strconv.ErrRange) {
		return nil, false
	}
	return f, true
}

// DumpYAML is the canonical dump of src that oracle/bin/yaml.dart prints from
// package:yaml: one line per node, scalars tagged with their type, `error` when
// loading fails.
func DumpYAML(src string) string {
	n, err := ParseYAMLNode(src)
	if err != nil {
		return "error\n"
	}
	var b strings.Builder
	dumpNode(&b, n, 0, "")
	return b.String()
}

func dumpNode(b *strings.Builder, n *Node, depth int, prefix string) {
	b.WriteString(strings.Repeat("  ", depth))
	b.WriteString(prefix)
	switch {
	case n == nil:
		b.WriteString("null\n")
	case n.Kind == MapNode:
		fmt.Fprintf(b, "map %d\n", len(n.Keys))
		for i, k := range n.Keys {
			dumpNode(b, k, depth+1, "? ")
			dumpNode(b, n.Vals[i], depth+1, ": ")
		}
	case n.Kind == ListNode:
		fmt.Fprintf(b, "list %d\n", len(n.List))
		for _, e := range n.List {
			dumpNode(b, e, depth+1, "- ")
		}
	default:
		switch v := n.Value.(type) {
		case nil:
			b.WriteString("null")
		case bool:
			fmt.Fprintf(b, "bool %t", v)
		case int:
			fmt.Fprintf(b, "int %d", v)
		case float64:
			b.WriteString("double " + dartDoubleString(v))
		case string:
			b.WriteString("str " + dumpQuote(v))
		}
		b.WriteByte('\n')
	}
}

func dumpQuote(s string) string {
	var b strings.Builder
	b.WriteByte('"')
	for _, r := range s {
		switch {
		case r == '"':
			b.WriteString(`\"`)
		case r == '\\':
			b.WriteString(`\\`)
		case r == '\n':
			b.WriteString(`\n`)
		case r == '\t':
			b.WriteString(`\t`)
		case r == '\r':
			b.WriteString(`\r`)
		case r >= 0x20 && r <= 0x7e:
			b.WriteRune(r)
		case r > 0xFFFF:
			r -= 0x10000
			fmt.Fprintf(&b, `\u%04x\u%04x`, 0xD800+(r>>10), 0xDC00+(r&0x3FF))
		default:
			fmt.Fprintf(&b, `\u%04x`, r)
		}
	}
	b.WriteByte('"')
	return b.String()
}

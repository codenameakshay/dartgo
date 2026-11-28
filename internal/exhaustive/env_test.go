// Port of pkg/_fe_analyzer_shared/test/exhaustiveness/env.dart: a small test
// type environment of classes, sealed hierarchies and records.
package exhaustive

import (
	"fmt"
	"sort"
	"strings"
)

type envClass struct {
	name     string
	isSealed bool
	isEnum   bool
}

type envKind int

const (
	kindInterface envKind = iota
	kindNullable
	kindRecord
)

// envType is an interned test type: structurally equal types are the same
// pointer, so *envType works as the comparable T of the package.
type envType struct {
	kind       envKind
	cls        *envClass
	inner      *envType
	positional []*envType
	named      *KeyMap[*envType]
	key        string
	str        string
}

type (
	envEnumElement      = string
	envEnumElementValue = string
)

type testEnv struct {
	classes    map[string]*envClass
	fields     map[*envClass]*KeyMap[*envType]
	supertypes map[*envClass][]*envType
	subtypes   map[*envClass][]*envType
	types      map[string]*envType
	cache      *ExhaustivenessCache[*envType, *envClass, *envClass, envEnumElement, envEnumElementValue]

	object, never, boolT, nullableObject, nullT *envType
	objectClass, neverClass, boolClass          *envClass
}

type classOpts struct {
	sealed   bool
	inherits []StaticType
	fields   []Field
}

type classOpt func(*classOpts)

func sealed() classOpt { return func(o *classOpts) { o.sealed = true } }
func inherits(ts ...StaticType) classOpt {
	return func(o *classOpts) { o.inherits = append(o.inherits, ts...) }
}
func withFields(fs ...Field) classOpt {
	return func(o *classOpts) { o.fields = append(o.fields, fs...) }
}

// Field is a named field of a record or class; Value is a StaticType or, for
// spaces, anything parseSpace accepts.
type Field struct {
	Name  string
	Value any
}

func F(name string, value any) Field { return Field{name, value} }

func newTestEnv() *testEnv {
	e := &testEnv{
		classes:    map[string]*envClass{},
		fields:     map[*envClass]*KeyMap[*envType]{},
		supertypes: map[*envClass][]*envType{},
		subtypes:   map[*envClass][]*envType{},
		types:      map[string]*envType{},
	}
	e.objectClass = &envClass{name: "Object"}
	e.boolClass = &envClass{name: "bool"}
	e.neverClass = &envClass{name: "Never"}
	e.object = e.iface(e.objectClass)
	e.never = e.iface(e.neverClass)
	e.boolT = e.iface(e.boolClass)
	e.nullableObject = e.nullable(e.object)
	e.nullT = e.nullable(e.never)
	e.addClass(e.objectClass)
	e.addClass(e.neverClass)
	e.addClass(e.boolClass)
	e.cache = NewExhaustivenessCache[*envType, *envClass, *envClass, envEnumElement, envEnumElementValue](
		&envTypeOperations{e}, envEnumOperations{}, &envSealedClassOperations{e})
	return e
}

func (e *testEnv) intern(t *envType) *envType {
	if have, ok := e.types[t.key]; ok {
		return have
	}
	e.types[t.key] = t
	return t
}

func (e *testEnv) iface(c *envClass) *envType {
	return e.intern(&envType{kind: kindInterface, cls: c, key: "i:" + c.name, str: c.name})
}

func (e *testEnv) nullable(t *envType) *envType {
	return e.intern(&envType{kind: kindNullable, inner: t, key: "n:" + t.key, str: t.str + "?"})
}

func (e *testEnv) record(positional []*envType, named *KeyMap[*envType]) *envType {
	var parts []string
	for _, p := range positional {
		parts = append(parts, p.key)
	}
	var names []string
	for _, ent := range named.Entries() {
		names = append(names, ent.Key.Name()+"="+ent.Value.key)
	}
	sort.Strings(names)
	key := "r:" + strings.Join(parts, ",") + "|" + strings.Join(names, ",")

	var sb strings.Builder
	sb.WriteString("(")
	comma := ""
	for _, p := range positional {
		sb.WriteString(comma + p.str)
		comma = ", "
	}
	if named.Len() > 0 {
		sb.WriteString(comma + "{")
		comma = ""
		for _, ent := range named.Entries() {
			sb.WriteString(comma + ent.Key.Name() + ": " + ent.Value.str)
			comma = ", "
		}
		sb.WriteString("}")
	}
	sb.WriteString(")")
	return e.intern(&envType{kind: kindRecord, positional: positional, named: named, key: key, str: sb.String()})
}

func (e *testEnv) addClass(c *envClass) {
	if _, dup := e.classes[c.name]; dup {
		panic("Duplicate class '" + c.name + "'")
	}
	e.classes[c.name] = c
}

func containsType(ts []*envType, t *envType) bool {
	for _, x := range ts {
		if x == t {
			return true
		}
	}
	return false
}

func (e *testEnv) addSupertype(t, supertype *envType) {
	if !containsType(e.supertypes[t.cls], supertype) {
		e.supertypes[t.cls] = append(e.supertypes[t.cls], supertype)
	}
	if !containsType(e.subtypes[supertype.cls], t) {
		e.subtypes[supertype.cls] = append(e.subtypes[supertype.cls], t)
	}
}

func (e *testEnv) typeFromStaticType(t StaticType) *envType {
	if tb, ok := t.(interface{ TypeForTesting() *envType }); ok {
		return tb.TypeForTesting()
	}
	if u, ok := nullableUnderlying(t); ok {
		return e.nullable(e.typeFromStaticType(u))
	}
	switch {
	case t.Equal(StaticTypeNonNullableObject):
		return e.object
	case t.Equal(StaticTypeNullableObject):
		return e.nullableObject
	case t.Equal(StaticTypeNever):
		return e.never
	}
	panic(fmt.Sprintf("Unexpected StaticType %v (%T).", t, t))
}

func (e *testEnv) createClass(name string, opts ...classOpt) StaticType {
	var o classOpts
	for _, f := range opts {
		f(&o)
	}
	cls := &envClass{name: name, isSealed: o.sealed}
	e.addClass(cls)
	typ := e.iface(cls)
	e.addSupertype(typ, e.object)
	for _, inherit := range o.inherits {
		supertype := e.typeFromStaticType(inherit)
		if supertype.kind != kindInterface {
			panic(fmt.Sprintf("Unexpected supertype %v.", supertype.str))
		}
		e.addSupertype(typ, supertype)
	}

	if len(o.fields) > 0 {
		fieldMap := NewKeyMap[*envType]()
		e.fields[cls] = fieldMap
		for _, f := range o.fields {
			if fieldMap.Has(NewNameKey(f.Name)) {
				panic(fmt.Sprintf("Duplicate field '%s' in %s.", f.Name, name))
			}
			fieldMap.Put(NewNameKey(f.Name), e.typeFromStaticType(f.Value.(StaticType)))
		}
	}

	sealedCount := 0
	for _, supertype := range e.supertypes[cls] {
		if supertype.cls.isSealed {
			sealedCount++
		}
	}
	// A sealed type's subtypes may not be shared with another sealed sibling
	// supertype; allowing it would make expansion more complex.
	if sealedCount > 1 {
		panic("Can only have one sealed supertype.")
	}
	return e.cache.GetStaticType(typ)
}

func (e *testEnv) createRecordType(named ...Field) StaticType {
	namedTypes := NewKeyMap[*envType]()
	for _, f := range named {
		namedTypes.Put(NewRecordNameKey(f.Name), e.typeFromStaticType(f.Value.(StaticType)))
	}
	return e.cache.GetStaticType(e.record(nil, namedTypes))
}

func (e *testEnv) GetObjectFieldType(key Key) StaticType { return e.cache.GetObjectFieldType(key) }

type envTypeOperations struct{ env *testEnv }

func (o *envTypeOperations) BoolType() *envType              { return o.env.boolT }
func (o *envTypeOperations) NonNullableObjectType() *envType { return o.env.object }
func (o *envTypeOperations) NullableObjectType() *envType    { return o.env.nullableObject }

func (o *envTypeOperations) GetFieldTypes(t *envType) *KeyMap[*envType] {
	fields := NewKeyMap[*envType]()
	switch t.kind {
	case kindInterface:
		for _, supertype := range o.env.supertypes[t.cls] {
			for _, ent := range o.GetFieldTypes(supertype).Entries() {
				fields.Put(ent.Key, ent.Value)
			}
		}
		for _, ent := range o.env.fields[t.cls].Entries() {
			fields.Put(ent.Key, ent.Value)
		}
	case kindRecord:
		for _, ent := range o.GetFieldTypes(o.env.object).Entries() {
			fields.Put(ent.Key, ent.Value)
		}
		for i, p := range t.positional {
			fields.Put(NewRecordIndexKey(i), p)
		}
		for _, ent := range t.named.Entries() {
			fields.Put(NewRecordNameKey(ent.Key.Name()), ent.Value)
		}
	default:
		return o.GetFieldTypes(o.env.object)
	}
	return fields
}

func (o *envTypeOperations) GetNonNullable(t *envType) *envType {
	if t.kind == kindNullable {
		return t.inner
	}
	return t
}
func (o *envTypeOperations) IsBoolType(t *envType) bool            { return t == o.env.boolT }
func (o *envTypeOperations) IsNeverType(t *envType) bool           { return t == o.env.never }
func (o *envTypeOperations) IsNonNullableObject(t *envType) bool   { return t == o.env.object }
func (o *envTypeOperations) IsDynamic(t *envType) bool             { return t == o.env.nullableObject }
func (o *envTypeOperations) IsNullType(t *envType) bool            { return t == o.env.nullT }
func (o *envTypeOperations) IsNullable(t *envType) bool            { return t.kind == kindNullable }
func (o *envTypeOperations) IsPotentiallyNullable(t *envType) bool { return t.kind == kindNullable }
func (o *envTypeOperations) IsNullableObject(t *envType) bool      { return t == o.env.nullableObject }

func (o *envTypeOperations) IsSubtypeOf(s, t *envType) bool {
	env := o.env
	if s == t || t == env.nullableObject || s == env.never {
		return true
	}
	if s == env.nullT && t.kind == kindNullable {
		return true
	}
	if s.kind == kindNullable {
		if t.kind == kindNullable {
			return o.IsSubtypeOf(s.inner, t.inner)
		}
		return false
	}
	if t.kind == kindNullable {
		return o.IsSubtypeOf(s, t.inner)
	}
	if s.kind == kindInterface && t.kind == kindInterface {
		if t.cls == env.objectClass {
			return true
		}
		for _, supertype := range env.supertypes[s.cls] {
			if o.IsSubtypeOf(supertype, t) {
				return true
			}
		}
	}
	return false
}

func (o *envTypeOperations) TypeToString(t *envType) string { return t.str }
func (o *envTypeOperations) IsRecordType(t *envType) bool   { return t.kind == kindRecord }
func (o *envTypeOperations) Overapproximate(t *envType) *envType {
	return t
}
func (o *envTypeOperations) IsGeneric(*envType) bool { return false }
func (o *envTypeOperations) InstantiateFuture(*envType) *envType {
	panic("_TypeOperations.getFutureOrFutureType")
}
func (o *envTypeOperations) GetFutureOrTypeArgument(*envType) (*envType, bool) { return nil, false }
func (o *envTypeOperations) GetListElementType(*envType) (*envType, bool)      { return nil, false }
func (o *envTypeOperations) GetListType(*envType) (*envType, bool)             { return nil, false }
func (o *envTypeOperations) GetMapValueType(*envType) (*envType, bool)         { return nil, false }
func (o *envTypeOperations) HasSimpleName(t *envType) bool                     { return t.kind == kindInterface }
func (o *envTypeOperations) GetTypeVariableBound(*envType) (*envType, bool)    { return nil, false }
func (o *envTypeOperations) GetExtensionTypeErasure(t *envType) *envType       { return t }
func (o *envTypeOperations) IsEnum(t *envType) bool {
	return t.kind == kindInterface && t.cls.isEnum
}
func (o *envTypeOperations) LibraryUri(*envType) string { return "" }

type envEnumOperations struct{}

func (envEnumOperations) GetEnumClass(t *envType) (*envClass, bool) {
	if t.kind == kindInterface && t.cls.isEnum {
		return t.cls, true
	}
	return nil, false
}
func (envEnumOperations) GetEnumElementName(envEnumElement) string {
	panic("_EnumOperations.getEnumElementName")
}
func (envEnumOperations) GetEnumElementType(envEnumElement) *envType {
	panic("_EnumOperations.getEnumElementType")
}
func (envEnumOperations) GetEnumElementValue(envEnumElement) (envEnumElementValue, bool) {
	panic("_EnumOperations.getEnumElementValue")
}
func (envEnumOperations) GetEnumElements(*envClass) []envEnumElement {
	panic("_EnumOperations.getEnumElements")
}

type envSealedClassOperations struct{ env *testEnv }

func (o *envSealedClassOperations) GetDirectSubclasses(sealedClass *envClass) []*envClass {
	var classes []*envClass
	for _, subtype := range o.env.subtypes[sealedClass] {
		classes = append(classes, subtype.cls)
	}
	return classes
}

func (o *envSealedClassOperations) GetSealedClass(t *envType) (*envClass, bool) {
	if t.kind == kindInterface && t.cls.isSealed {
		return t.cls, true
	}
	return nil, false
}

func (o *envSealedClassOperations) GetSubclassAsInstanceOf(subClass *envClass, _ *envType) (*envType, bool) {
	return o.env.iface(subClass), true
}

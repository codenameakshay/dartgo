// Ported by hand from analyzer/lib/src/generated/exhaustiveness.dart against
// internal/exhaustive (the shared exhaustiveness checker).

package constant

import (
	"github.com/codenameakshay/dartgo/internal/ast"
	ex "github.com/codenameakshay/dartgo/internal/exhaustive"
	. "github.com/codenameakshay/dartgo/internal/model"
	"github.com/codenameakshay/dartgo/internal/scanner"
)

type exCache = ex.ExhaustivenessCache[TypeImpl, InterfaceElement, EnumElement, FieldElement, FieldElement]

// AnalyzerExhaustivenessCache is the analyzer's ExhaustivenessCache over its types.
// Enum element values are identified by their enum field.
type AnalyzerExhaustivenessCache = *analyzerExhaustivenessCache

type analyzerExhaustivenessCache struct {
	*exCache
	typeSystem TypeSystemImpl
	// uniqueValues canonicalizes constant values with primitive equality by
	// their type and state, as the analyzer's value equality does.
	uniqueValues map[string]*uniqueValue
}

type uniqueValue struct{ key string }

func NewAnalyzerExhaustivenessCache(typeSystem TypeSystemImpl, enclosingLibrary LibraryElement) AnalyzerExhaustivenessCache {
	ops := &analyzerTypeOperations{typeSystem: typeSystem, enclosingLibrary: enclosingLibrary, interfaceFieldTypes: map[InterfaceTypeImpl]*ex.KeyMap[TypeImpl]{}}
	return &analyzerExhaustivenessCache{
		exCache:      ex.NewExhaustivenessCache[TypeImpl, InterfaceElement, EnumElement, FieldElement, FieldElement](ops, analyzerEnumOperations{}, analyzerSealedClassOperations{typeSystem}),
		typeSystem:   typeSystem,
		uniqueValues: map[string]*uniqueValue{},
	}
}

func (c *analyzerExhaustivenessCache) uniqueStaticType(value CDartObjectImpl) ex.StaticType {
	text := stateString(value.State())
	// ponytail: value equality approximated by type and state text; exact for
	// the primitive-equality constants switch cases use.
	key := value.Type().GetDisplayString(false, false, true) + "\x00" + text
	u, ok := c.uniqueValues[key]
	if !ok {
		u = &uniqueValue{key}
		c.uniqueValues[key] = u
	}
	return c.GetUniqueStaticType(value.Type(), u, text)
}

type analyzerEnumOperations struct{}

func (analyzerEnumOperations) GetEnumClass(type_ TypeImpl) (EnumElement, bool) {
	if t, ok := type_.(InterfaceTypeImpl); ok {
		if e, ok := t.Element().(EnumElement); ok {
			return e, true
		}
	}
	return nil, false
}

func (analyzerEnumOperations) GetEnumElementName(enumField FieldElement) string {
	return optName(enumField.EnclosingElement().Name()) + "." + optName(enumField.Name())
}

func (analyzerEnumOperations) GetEnumElements(enumClass EnumElement) []FieldElement {
	var out []FieldElement
	for _, f := range enumClass.Fields() {
		if f.IsEnumConstant() {
			out = append(out, f)
		}
	}
	return out
}

func (analyzerEnumOperations) GetEnumElementType(enumField FieldElement) TypeImpl {
	return enumField.Type().(TypeImpl)
}

func (analyzerEnumOperations) GetEnumElementValue(enumField FieldElement) (FieldElement, bool) {
	if v := enumField.ComputeConstantValue(); v == nil {
		return nil, false
	}
	return enumField, true
}

func optName(s *string) string {
	if s == nil {
		return ""
	}
	return *s
}

type analyzerSealedClassOperations struct{ typeSystem TypeSystemImpl }

func (o analyzerSealedClassOperations) GetDirectSubclasses(sealedClass InterfaceElement) []InterfaceElement {
	c, ok := sealedClass.(ClassElementImpl)
	if !ok {
		return nil
	}
	var out []InterfaceElement
	for _, s := range c.DirectSubtypesOfSealed() {
		out = append(out, s)
	}
	return out
}

func (o analyzerSealedClassOperations) GetSealedClass(type_ TypeImpl) (InterfaceElement, bool) {
	if t, ok := type_.(InterfaceTypeImpl); ok {
		if c, ok := t.Element().(ClassElementImpl); ok && c.IsSealed() {
			return c, true
		}
	}
	return nil, false
}

func (o analyzerSealedClassOperations) GetSubclassAsInstanceOf(subClass InterfaceElement, sealedClassType TypeImpl) (TypeImpl, bool) {
	sub := subClass.(InterfaceElementImpl)
	sealed := sealedClassType.(InterfaceTypeImpl)
	thisType := sub.ThisType().(InterfaceTypeImpl)
	asSealed := thisType.AsInstanceOf(sealed.Element().(InterfaceElement))
	if isNilNode(asSealed) {
		return nil, false
	}
	thisArgs := thisType.TypeArguments()
	if len(thisArgs) == 0 {
		return thisType, true
	}
	sealedArgs := asSealed.TypeArguments()
	trivial := len(thisArgs) == len(sealedArgs)
	if trivial {
		for i := range thisArgs {
			if !thisArgs[i].(TypeImpl).Equal(sealedArgs[i]) {
				trivial = false
				break
			}
		}
	}
	if trivial {
		typeParameters := sub.TypeParameters()
		substitution := Substitution_fromPairs2(typeParameters, sealed.TypeArguments())
		for i, tp := range typeParameters {
			if bound := tp.Bound(); !isNilNode(bound) && !o.typeSystem.IsSubtypeOf(sealed.TypeArguments()[i].(TypeImpl), substitution.SubstituteType(bound, false).(TypeImpl)) {
				trivial = false
				break
			}
		}
	}
	if trivial {
		args := make([]TypeImpl, len(sealed.TypeArguments()))
		for i, a := range sealed.TypeArguments() {
			args[i] = a.(TypeImpl)
		}
		return sub.InstantiateImpl(NullabilitySuffix_none, args), true
	}
	return TypeParameterReplacer_replaceTypeVariables(o.typeSystem, thisType), true
}

type analyzerTypeOperations struct {
	typeSystem          TypeSystemImpl
	enclosingLibrary    LibraryElement
	interfaceFieldTypes map[InterfaceTypeImpl]*ex.KeyMap[TypeImpl]
}

func (o *analyzerTypeOperations) typeProvider() TypeProviderImpl {
	return o.typeSystem.TypeProvider().(TypeProviderImpl)
}

func (o *analyzerTypeOperations) BoolType() TypeImpl { return o.typeProvider().BoolType().(TypeImpl) }
func (o *analyzerTypeOperations) NonNullableObjectType() TypeImpl {
	return o.typeSystem.ObjectNone()
}
func (o *analyzerTypeOperations) NullableObjectType() TypeImpl {
	return o.typeSystem.ObjectQuestion()
}
func (o *analyzerTypeOperations) GetExtensionTypeErasure(t TypeImpl) TypeImpl {
	return t.ExtensionTypeErasure().(TypeImpl)
}

func (o *analyzerTypeOperations) GetFieldTypes(t TypeImpl) *ex.KeyMap[TypeImpl] {
	switch t := t.(type) {
	case InterfaceTypeImpl:
		return o.interfaceFields(t)
	case RecordTypeImpl:
		fields := ex.NewKeyMap[TypeImpl]()
		for _, e := range o.GetFieldTypes(o.typeProvider().ObjectType().(TypeImpl)).Entries() {
			fields.Put(e.Key, e.Value)
		}
		for i, f := range t.PositionalFields() {
			fields.Put(ex.NewRecordIndexKey(i), f.Type().(TypeImpl))
		}
		for _, f := range t.NamedFields() {
			fields.Put(ex.NewRecordNameKey(f.Name()), f.Type().(TypeImpl))
		}
		return fields
	}
	return o.GetFieldTypes(o.typeProvider().ObjectType().(TypeImpl))
}

func (o *analyzerTypeOperations) interfaceFields(t InterfaceTypeImpl) *ex.KeyMap[TypeImpl] {
	if fields, ok := o.interfaceFieldTypes[t]; ok {
		return fields
	}
	fields := ex.NewKeyMap[TypeImpl]()
	o.interfaceFieldTypes[t] = fields
	for _, s := range t.AllSupertypes() {
		for _, e := range o.interfaceFields(s.(InterfaceTypeImpl)).Entries() {
			fields.Put(e.Key, e.Value)
		}
	}
	for _, g := range t.Getters() {
		if (g.IsPrivate() && g.Library() != o.enclosingLibrary) || g.Name() == nil || g.IsStatic() {
			continue
		}
		fields.Put(ex.NewNameKey(*g.Name()), g.Type().ReturnType().(TypeImpl))
	}
	for _, m := range t.Methods() {
		if (m.IsPrivate() && m.Library() != o.enclosingLibrary) || m.Name() == nil || m.IsStatic() {
			continue
		}
		fields.Put(ex.NewNameKey(*m.Name()), m.Type().(TypeImpl))
	}
	return fields
}

func (o *analyzerTypeOperations) GetFutureOrTypeArgument(t TypeImpl) (TypeImpl, bool) {
	if t.IsDartAsyncFutureOr() {
		return o.typeSystem.FutureOrBase(t), true
	}
	return nil, false
}

func (o *analyzerTypeOperations) GetListElementType(t TypeImpl) (TypeImpl, bool) {
	if l := t.AsInstanceOf(o.typeProvider().ListElement()); !isNilNode(l) {
		return l.TypeArguments()[0].(TypeImpl), true
	}
	return nil, false
}

func (o *analyzerTypeOperations) GetListType(t TypeImpl) (TypeImpl, bool) {
	if l := t.AsInstanceOf(o.typeProvider().ListElement()); !isNilNode(l) {
		return l.(TypeImpl), true
	}
	return nil, false
}

func (o *analyzerTypeOperations) GetMapValueType(t TypeImpl) (TypeImpl, bool) {
	if m := t.AsInstanceOf(o.typeProvider().MapElement()); !isNilNode(m) {
		return m.TypeArguments()[1].(TypeImpl), true
	}
	return nil, false
}

func (o *analyzerTypeOperations) GetNonNullable(t TypeImpl) TypeImpl {
	return o.typeSystem.PromoteToNonNull(t).(TypeImpl)
}

func (o *analyzerTypeOperations) GetTypeVariableBound(t TypeImpl) (TypeImpl, bool) {
	if tp, ok := t.(TypeParameterTypeImpl); ok {
		return tp.Bound().(TypeImpl), true
	}
	return nil, false
}

func (o *analyzerTypeOperations) HasSimpleName(t TypeImpl) bool {
	switch t.(type) {
	case InterfaceTypeImpl, DynamicTypeImpl, VoidTypeImpl, NeverTypeImpl, TypeParameterTypeImpl:
		return true
	}
	return false
}

func (o *analyzerTypeOperations) InstantiateFuture(t TypeImpl) TypeImpl {
	return o.typeProvider().FutureType(t).(TypeImpl)
}

func (o *analyzerTypeOperations) IsBoolType(t TypeImpl) bool {
	return t.IsDartCoreBool() && !o.IsNullable(t)
}
func (o *analyzerTypeOperations) IsDynamic(t TypeImpl) bool {
	_, ok := t.(DynamicTypeImpl)
	return ok
}
func (o *analyzerTypeOperations) IsEnum(t TypeImpl) bool {
	if i, ok := t.(InterfaceTypeImpl); ok {
		_, ok := i.Element().(EnumElement)
		return ok
	}
	return false
}
func (o *analyzerTypeOperations) IsGeneric(t TypeImpl) bool {
	i, ok := t.(InterfaceTypeImpl)
	return ok && len(i.TypeArguments()) > 0
}
func (o *analyzerTypeOperations) IsNeverType(t TypeImpl) bool {
	_, ok := t.(NeverTypeImpl)
	return ok
}
func (o *analyzerTypeOperations) IsNonNullableObject(t TypeImpl) bool {
	return t.IsDartCoreObject() && !o.IsNullable(t)
}
func (o *analyzerTypeOperations) IsNullable(t TypeImpl) bool {
	return t.NullabilitySuffix() == NullabilitySuffix_question
}
func (o *analyzerTypeOperations) IsNullableObject(t TypeImpl) bool {
	return t.IsDartCoreObject() && o.IsNullable(t)
}
func (o *analyzerTypeOperations) IsNullType(t TypeImpl) bool { return t.IsDartCoreNull() }
func (o *analyzerTypeOperations) IsPotentiallyNullable(t TypeImpl) bool {
	return o.typeSystem.IsPotentiallyNullable(t)
}
func (o *analyzerTypeOperations) IsRecordType(t TypeImpl) bool {
	_, ok := t.(RecordTypeImpl)
	return ok && !o.IsNullable(t)
}
func (o *analyzerTypeOperations) IsSubtypeOf(s, t TypeImpl) bool {
	return o.typeSystem.IsSubtypeOf(s, t)
}
func (o *analyzerTypeOperations) LibraryUri(t TypeImpl) string {
	if e := t.Element(); !isNilNode(e) {
		if l := e.Library(); !isNilNode(l) {
			return rtStr(l.Uri())
		}
	}
	return ""
}
func (o *analyzerTypeOperations) Overapproximate(t TypeImpl) TypeImpl {
	return TypeParameterReplacer_replaceTypeVariables(o.typeSystem, t)
}
func (o *analyzerTypeOperations) TypeToString(t TypeImpl) string { return t.String() }

// PatternConverter creates the exhaustiveness spaces of patterns.
type PatternConverter = *patternConverter

type patternConverter struct {
	*ex.SpaceCreator[DartPattern, TypeImpl]
	languageVersion       Version
	featureSet            FeatureSet
	cache                 AnalyzerExhaustivenessCache
	mapPatternKeyValues   *rtOrderedMap[ASTExpression, CDartObjectImpl]
	constantPatternValues *rtOrderedMap[ConstantPattern, CDartObjectImpl]
	hasInvalidType        bool
}

func NewPatternConverter(cache AnalyzerExhaustivenessCache, constantPatternValues *rtOrderedMap[ConstantPattern, CDartObjectImpl], featureSet FeatureSet, languageVersion Version, mapPatternKeyValues *rtOrderedMap[ASTExpression, CDartObjectImpl]) PatternConverter {
	c := &patternConverter{languageVersion: languageVersion, featureSet: featureSet, cache: cache, mapPatternKeyValues: mapPatternKeyValues, constantPatternValues: constantPatternValues}
	c.SpaceCreator = ex.NewSpaceCreator[DartPattern, TypeImpl](c)
	return c
}

func (c *patternConverter) HasInvalidType() bool { return c.hasInvalidType }

func (c *patternConverter) TypeOperations() ex.TypeOperations[TypeImpl] {
	return c.cache.exCache.TypeOperations()
}
func (c *patternConverter) ObjectFieldLookup() ex.ObjectPropertyLookup { return c.cache }
func (c *patternConverter) HasLanguageVersion(major, minor int) bool {
	return c.languageVersion.OpGe(NewVersion(major, minor, 0))
}
func (c *patternConverter) CreateUnknownStaticType() ex.StaticType {
	return c.cache.GetUnknownStaticType()
}
func (c *patternConverter) CreateStaticType(t TypeImpl) ex.StaticType {
	if _, ok := t.(InvalidTypeImpl); ok {
		c.hasInvalidType = true
	}
	return c.cache.GetStaticType(t)
}
func (c *patternConverter) CreateListType(t TypeImpl, r *ex.ListTypeRestriction[TypeImpl]) ex.StaticType {
	return c.cache.GetListStaticType(t, r)
}
func (c *patternConverter) CreateMapType(t TypeImpl, r *ex.MapTypeRestriction[TypeImpl]) ex.StaticType {
	return c.cache.GetMapStaticType(t, r)
}

func (c *patternConverter) DispatchPattern(path *ex.Path, contextType ex.StaticType, pattern DartPattern, nonNull bool) *ex.Space {
	switch p := pattern.(type) {
	case *ast.DeclaredVariablePattern:
		return c.CreateVariableSpace(path, contextType, p.DeclaredFragment().Element().(VariableElement).Type().(TypeImpl), nonNull)
	case *ast.ObjectPattern:
		var fields []ex.NamedPattern[DartPattern]
		extensionPropertyTypes := map[string]TypeImpl{}
		for _, field := range p.Fields().Slice() {
			name := patternFieldEffectiveName(field)
			if name == nil {
				continue
			}
			fields = append(fields, ex.NamedPattern[DartPattern]{Name: *name, Pattern: field.Pattern()})
			element := field.Element()
			var extensionType TypeImpl
			if isNilNode(element) {
			} else if acc, ok := element.(InternalPropertyAccessorElement); ok && isExtensionMember(acc.EnclosingElement()) {
				extensionType = acc.ReturnType().(TypeImpl)
			} else if exe, ok := element.(InternalExecutableElement); ok && isExtensionMember(exe.EnclosingElement()) {
				extensionType = exe.Type().(TypeImpl)
			}
			if extensionType != nil {
				extensionPropertyTypes[*name] = extensionType
			}
		}
		return c.CreateObjectSpace(path, contextType, TypeAnnotationExtension_typeOrThrow(p.Type()), fields, extensionPropertyTypes, nonNull)
	case *ast.WildcardPattern:
		var t *TypeImpl
		if ta := p.Type(); !isNilNode(ta) {
			v := TypeAnnotationExtension_typeOrThrow(ta)
			t = &v
		}
		return c.CreateWildcardSpace(path, contextType, t, nonNull)
	case *ast.RecordPattern:
		dynamicType := c.cache.typeSystem.TypeProvider().DynamicType().(TypeImpl)
		var positionalPatterns []DartPattern
		var positionalFields []RecordTypePositionalFieldImpl
		var namedPatterns []ex.NamedPattern[DartPattern]
		var namedFields []RecordTypeNamedFieldImpl
		for _, field := range p.Fields().Slice() {
			if field.Name() == nil {
				positionalFields = append(positionalFields, NewRecordTypePositionalFieldImpl(dynamicType))
				positionalPatterns = append(positionalPatterns, field.Pattern())
			} else if name := patternFieldEffectiveName(field); name != nil {
				namedFields = append(namedFields, NewRecordTypeNamedFieldImpl(*name, dynamicType))
				namedPatterns = append(namedPatterns, ex.NamedPattern[DartPattern]{Name: *name, Pattern: field.Pattern()})
			}
		}
		recordType := NewRecordTypeImpl(nil, namedFields, NullabilitySuffix_none, positionalFields)
		return c.CreateRecordSpace(path, contextType, recordType, positionalPatterns, namedPatterns)
	case *ast.LogicalOrPattern:
		return c.CreateLogicalOrSpace(path, contextType, p.LeftOperand(), p.RightOperand(), nonNull)
	case *ast.NullCheckPattern:
		return c.CreateNullCheckSpace(path, contextType, p.Pattern())
	case *ast.ParenthesizedPattern:
		return c.DispatchPattern(path, contextType, p.Pattern(), nonNull)
	case *ast.NullAssertPattern:
		return c.CreateNullAssertSpace(path, contextType, p.Pattern())
	case *ast.CastPattern:
		return c.CreateCastSpace(path, contextType, TypeAnnotationExtension_typeOrThrow(p.Type()), p.Pattern(), nonNull)
	case *ast.LogicalAndPattern:
		return c.CreateLogicalAndSpace(path, contextType, p.LeftOperand(), p.RightOperand(), nonNull)
	case *ast.RelationalPattern:
		return c.CreateRelationalSpace(path)
	case *ast.ListPattern:
		t := p.RequiredType().(InterfaceTypeImpl)
		elementType := t.TypeArguments()[0].(TypeImpl)
		var head, tail []DartPattern
		var rest *DartPattern
		hasRest := false
		for _, element := range p.Elements().Slice() {
			if r, ok := element.(*ast.RestPatternElement); ok {
				if sub := r.Pattern(); !isNilNode(sub) {
					s := DartPattern(sub)
					rest = &s
				}
				hasRest = true
			} else if hasRest {
				tail = append(tail, element.(DartPattern))
			} else {
				head = append(head, element.(DartPattern))
			}
		}
		return c.CreateListSpace(path, t, elementType, head, rest, tail, hasRest, p.TypeArguments() != nil)
	case *ast.MapPattern:
		t := p.RequiredType().(InterfaceTypeImpl)
		keyType := t.TypeArguments()[0].(TypeImpl)
		valueType := t.TypeArguments()[1].(TypeImpl)
		var entries []ex.MapKeyPattern[DartPattern]
		for _, element := range p.Elements().Slice() {
			entry, ok := element.(*ast.MapPatternEntry)
			if !ok {
				continue
			}
			constant := c.mapPatternKeyValues.Get(entry.Key())
			if constant == nil {
				return c.CreateUnknownSpace(path)
			}
			entries = append(entries, ex.MapKeyPattern[DartPattern]{Key: ex.NewMapKey(constant, stateString(constant.State())), Pattern: entry.Value()})
		}
		mapType := c.cache.typeSystem.TypeProvider().MapType(keyType, valueType).(TypeImpl)
		return c.CreateMapSpace(path, mapType, keyType, valueType, entries, p.TypeArguments() != nil)
	case *ast.ConstantPattern:
		if value := c.constantPatternValues.Get(p); value != nil {
			return c.convertConstantValue(value, path)
		}
		c.hasInvalidType = true
		return c.CreateUnknownSpace(path)
	}
	return c.CreateUnknownSpace(path)
}

func isExtensionMember(e Element) bool {
	switch e.(type) {
	case ExtensionElementImpl, ExtensionTypeElementImpl:
		return true
	}
	return false
}

// patternFieldEffectiveName is PatternFieldImpl.effectiveName.
func patternFieldEffectiveName(field *ast.PatternField) *string {
	nameNode := field.Name()
	if nameNode == nil {
		return nil
	}
	if t := nameNode.Name(); t != nil {
		s := t.Lexeme()
		return &s
	}
	if v := variablePatternOf(field.Pattern()); v != nil {
		s := v.Name().Lexeme()
		return &s
	}
	return nil
}

func (c *patternConverter) convertConstantValue(value CDartObjectImpl, path *ex.Path) *ex.Space {
	t := value.Type()
	state := value.State()
	if value.IsNull() {
		return ex.NewSpace(path, ex.StaticTypeNull, nil, nil)
	}
	switch s := state.(type) {
	case BoolState:
		if v := s.Value(); v != nil {
			return ex.NewSpace(path, c.cache.GetBoolValueStaticType(*v), nil, nil)
		}
	case RecordState:
		properties := ex.NewKeyMap[*ex.Space]()
		for i, f := range s.PositionalFields() {
			key := ex.NewRecordIndexKey(i)
			properties.Put(key, c.convertConstantValue(f, path.Add(key)))
		}
		for _, e := range s.NamedFields().Entries() {
			key := ex.NewRecordNameKey(e.Key)
			properties.Put(key, c.convertConstantValue(e.Value, path.Add(key)))
		}
		return ex.NewSpace(path, c.cache.GetStaticType(t), properties, nil)
	}
	if it, ok := t.(InterfaceTypeImpl); ok {
		if enum, ok := it.Element().(EnumElementImpl); ok {
			if field := enumFieldOf(enum, value); field != nil {
				return ex.NewSpace(path, c.cache.GetEnumElementStaticType(enum, field), nil, nil)
			}
		}
	}
	var staticType ex.StaticType
	if value.HasPrimitiveEquality(c.featureSet) {
		staticType = c.cache.uniqueStaticType(value)
	} else {
		staticType = c.cache.GetUnknownStaticType()
	}
	return ex.NewSpace(path, staticType, nil, nil)
}

// enumFieldOf is the enum constant field whose value is value.
func enumFieldOf(enum EnumElementImpl, value CDartObjectImpl) FieldElement {
	if v := value.Variable(); v != nil {
		if f, ok := v.BaseElement().(FieldElement); ok && f.IsEnumConstant() {
			return f
		}
	}
	for _, f := range enum.Fields() {
		if !f.IsEnumConstant() {
			continue
		}
		if fv, ok := f.ComputeConstantValue().(CDartObjectImpl); ok && fv.Equal(value) {
			return f
		}
	}
	return nil
}

func stateString(s InstanceState) string { return s.(interface{ String() string }).String() }

// variablePatternOf is DartPatternImpl.variablePattern.
func variablePatternOf(p ast.DartPattern) interface{ Name() *scanner.Token } {
	switch p := p.(type) {
	case *ast.DeclaredVariablePattern:
		return p
	case *ast.AssignedVariablePattern:
		return p
	case *ast.CastPattern:
		return variablePatternOf(p.Pattern())
	case *ast.NullAssertPattern:
		return variablePatternOf(p.Pattern())
	case *ast.NullCheckPattern:
		return variablePatternOf(p.Pattern())
	case *ast.ParenthesizedPattern:
		return variablePatternOf(p.Pattern())
	}
	return nil
}

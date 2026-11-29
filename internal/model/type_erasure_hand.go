package model

// EraseExtensionTypesWith erases extension types, allowing the caller to
// retain selected interfaces or substitute another representation first.
func EraseExtensionTypesWith(t TypeImpl, replace func(InterfaceTypeImpl) TypeImpl) TypeImpl {
	v := &customExtensionTypeErasure{replace: replace, visiting: map[Element]bool{}}
	init_ExtensionTypeErasure(&v.extensionTypeErasureObj, v)
	return v.Perform(t)
}

type customExtensionTypeErasure struct {
	extensionTypeErasureObj
	replace  func(InterfaceTypeImpl) TypeImpl
	visiting map[Element]bool
}

func (v *customExtensionTypeErasure) VisitInterfaceType(t InterfaceType) any {
	if x := v.replace(t.(InterfaceTypeImpl)); x != nil {
		return x
	}
	return v.extensionTypeErasureObj.VisitInterfaceType(t)
}

func (v *customExtensionTypeErasure) VisitTypeParameterType(t TypeParameterType) any {
	e := t.Element().(TypeParameterElementImpl)
	if v.visiting[e] {
		return t
	}
	v.visiting[e] = true
	defer delete(v.visiting, e)
	b := v.Perform(t.Bound().(TypeImpl))
	alias, _ := t.Alias().(InstantiatedTypeAliasElementImpl)
	return NewTypeParameterTypeImpl(alias, e, NullabilitySuffix_none, b)
}

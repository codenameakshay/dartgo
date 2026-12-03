package verify

import . "github.com/codenameakshay/dartgo/internal/model"

// inheritedConcreteMember is e.GetInheritedConcreteMember(name) without copying the
// inherited member map twice per lookup, which is quadratic for classes with
// thousands of members (generated localizations).
func inheritedConcreteMember(e InterfaceElement, name Name) ExecutableElement {
	ie, ok := e.(InterfaceElementImpl)
	if !ok {
		return e.GetInheritedConcreteMember(name)
	}
	if m := ie.InheritanceManager().GetInheritedConcreteMap(ie).Get(name); m != nil {
		return m
	}
	return nil
}

// declaredMembers is the first method, getter and setter of each name declared by
// one class, by the names GetMethod (lookup name), GetGetter and GetSetter match.
type declaredMembers struct {
	methods, getters, setters map[string]ExecutableElement
}

func indexMembers[T ExecutableElement](members []T, key func(T) *string) map[string]ExecutableElement {
	m := make(map[string]ExecutableElement, len(members))
	for _, e := range members {
		if n := key(e); n != nil {
			if _, ok := m[*n]; !ok {
				m[*n] = e
			}
		}
	}
	return m
}

// members indexes the declared members of e once per verifier, so walking the
// supertypes of every member of a large class does not rescan them.
func (this *mustCallSuperVerifierObj) members(e InterfaceElement) *declaredMembers {
	if d, ok := this.f_members[e]; ok {
		return d
	}
	if this.f_members == nil {
		this.f_members = map[InterfaceElement]*declaredMembers{}
	}
	d := &declaredMembers{
		methods: indexMembers(e.Methods(), func(e MethodElement) *string { return e.LookupName() }),
		getters: indexMembers(e.Getters(), func(e GetterElement) *string { return e.Name() }),
		setters: indexMembers(e.Setters(), func(e SetterElement) *string { return e.Name() }),
	}
	this.f_members[e] = d
	return d
}

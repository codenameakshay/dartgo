package model

// Dart's Set literals and toSet() keep insertion order; a Go map does not. The
// generated code calls orderedDistinct where a set's order reaches a list. After a
// model regen, re-apply the edits marked "regen: re-apply" (grep for it).

// orderedDistinct is xs without repeats, first occurrences in order: Dart's xs.toSet().toList().
func orderedDistinct[T comparable](xs []T) []T {
	seen := make(map[T]struct{}, len(xs))
	out := make([]T, 0, len(xs))
	for _, x := range xs {
		if _, ok := seen[x]; !ok {
			seen[x] = struct{}{}
			out = append(out, x)
		}
	}
	return out
}

// orderedPrefixElements is the values of _prefixElements in Dart's insertion order:
// the named prefixes of the fragment, in import order.
func (this *libraryFragmentScopeObj) orderedPrefixElements() []PrefixElementImpl {
	var out []PrefixElementImpl
	seen := map[string]bool{}
	for _, p := range this.f_fragment.Prefixes() {
		name := p.Name()
		if name == nil || seen[*name] {
			continue
		}
		seen[*name] = true
		if v, ok := this.f__prefixElements[*name]; ok {
			out = append(out, v)
		}
	}
	return out
}

// conflictingOf is what PrefixScope._addElement adds for element, in order.
func conflictingOf(element Element) []Element {
	if m, ok := element.(MultiplyDefinedElementImpl); ok {
		return m.ConflictingElements()
	}
	return []Element{element}
}

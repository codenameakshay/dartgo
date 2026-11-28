package model

type linkClassHierarchy struct {
	*classHierarchyObj
}

// NewLinkClassHierarchy shares the hierarchy across concurrently linked cycles.
func NewLinkClassHierarchy() ClassHierarchy {
	h := &linkClassHierarchy{&classHierarchyObj{}}
	init_ClassHierarchy(h.classHierarchyObj, h)
	return h
}

func (h *linkClassHierarchy) Remove(element InterfaceElementImpl) {
	element.ResetCachedAllSupertypes()
	h.mu.Lock()
	delete(h.f__map, element)
	h.mu.Unlock()
}

package model

// NewRootReferenceWithLibraries gives a linker its own root map while keeping
// the identity of the library references that its dependencies use.
func NewRootReferenceWithLibraries(libraries []LibraryReference) RootReference {
	root := NewRootReference().(*rootReferenceObj)
	for _, ref := range libraries {
		root.f__libraries.Put(ref.UriString(), ref)
	}
	return root
}

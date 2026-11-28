package ast

// NamedChildEntities is the analyzer's namedChildEntities: the children in
// grammar order, not sorted by offset, as the resolved AST printer writes them.
func NamedChildEntities(n Node) []Entity {
	if x, ok := n.(interface{ namedChildEntities() []Entity }); ok {
		return x.namedChildEntities()
	}
	return n.ChildEntities()
}

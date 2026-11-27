package ast

// ChildEntities places the delimiters where they stand among the parameters.
func (n *FormalParameterList) ChildEntities() []Entity {
	es := []Entity{{Name: "leftParenthesis", Token: n.leftParenthesis}}
	leftDelimiterNeeded := n.leftDelimiter != nil
	for _, p := range n.parameters.elems {
		if leftDelimiterNeeded && n.leftDelimiter.Offset < p.Offset() {
			es = append(es, Entity{Name: "leftDelimiter", Token: n.leftDelimiter})
			leftDelimiterNeeded = false
		}
		es = append(es, Entity{Name: "parameter", Node: p})
	}
	if n.rightDelimiter != nil {
		es = append(es, Entity{Name: "rightDelimiter", Token: n.rightDelimiter})
	}
	return append(es, Entity{Name: "rightParenthesis", Token: n.rightParenthesis})
}

package ast

import "github.com/codenameakshay/dartgo/internal/scanner"

// ToNamedType is IdentifierImplExtension.toNamedType.
func ToNamedType(id Identifier, question *scanner.Token, typeArguments *TypeArgumentList) *NamedType {
	switch n := id.(type) {
	case *PrefixedIdentifier:
		return NewNamedType(
			NewImportPrefixReference(n.prefix.token, n.period),
			n.identifier.token,
			question,
			typeArguments,
		)
	case *SimpleIdentifier:
		return NewNamedType(nil, n.token, question, typeArguments)
	}
	panic("UnimplementedError")
}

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
	return sourceOrdered(append(es, Entity{Name: "rightParenthesis", Token: n.rightParenthesis}))
}

// variableDeclarationDocumentationComment is VariableDeclarationImpl.documentationComment:
// a variable without its own comment uses the one on the field or top-level declaration
// around its list.
func variableDeclarationDocumentationComment(n *VariableDeclaration) *Comment {
	if n.documentationComment != nil {
		return n.documentationComment
	}
	if p := n.Parent(); p != nil {
		if a, ok := p.Parent().(interface{ DocumentationComment() *Comment }); ok {
			return a.DocumentationComment()
		}
	}
	return nil
}

package ast

import "github.com/codenameakshay/dartgo/internal/scanner"

func grammarChildEntities(n Node) []Entity {
	if x, ok := n.(interface{ namedChildEntities() []Entity }); ok {
		return x.namedChildEntities()
	}
	return n.ChildEntities()
}

// LinkNodeTokens chains the tokens of a synthetic tree in grammar order, as the
// analyzer's AstNodeImpl.linkNodeTokens does.
func LinkNodeTokens(root Node) {
	var last *scanner.Token
	var walk func(n Node)
	walk = func(n Node) {
		for _, e := range grammarChildEntities(n) {
			switch {
			case e.Token != nil:
				if last != nil {
					last.Next = e.Token
				}
				e.Token.Previous = last
				last = e.Token
			case e.Node != nil:
				walk(e.Node)
			}
		}
	}
	walk(root)
}

// AddElements appends elements to the literal and relinks its tokens.
func (n *ListLiteral) AddElements(more []CollectionElement) {
	elems := append(append([]CollectionElement{}, n.elements.elems...), more...)
	n.elements.init(n, elems)
	LinkNodeTokens(n)
}

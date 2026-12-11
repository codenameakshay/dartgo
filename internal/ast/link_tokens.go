package ast

import "github.com/codenameakshay/dartgo/internal/scanner"

// DetachFromUnit keeps a retained subtree without its enclosing AST or tokens.
// Call only after the linker has finished reading the original compilation unit.
func DetachFromUnit(n Node) {
	n.setParent(nil)
	begin := n.BeginToken()
	end := n.EndToken()
	if begin != nil {
		begin.Previous = nil
	}
	if end != nil {
		end.Next = nil
	}
	for t := begin; t != nil; t = t.Next {
		t.SetPrecedingComments(nil)
		if t == end || t.Next == t {
			break
		}
	}
	Walk(n, func(child Node) bool {
		if id, ok := child.(*SimpleIdentifier); ok {
			id.SetScopeLookupResult(nil)
		}
		return true
	})
}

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

package ast

var (
	emptyClassMembers  NodeList[ClassMember]
	emptyEnumConstants NodeList[*EnumConstantDeclaration]
)

func (l *NodeList[E]) Length() int     { return len(l.elems) }
func (l *NodeList[E]) OpIndex(i int) E { return l.elems[i] }

// ToSource renders the node's tokens; the analyzer's ToSourceVisitor also
// normalises spacing, which no linker output depends on.
func (n *Annotation) ToSource() string { return nodeToSource(n) }

func nodeToSource(n Node) string {
	var b []byte
	for t := n.BeginToken(); t != nil; t = t.Next {
		if len(b) > 0 {
			b = append(b, ' ')
		}
		b = append(b, t.Lexeme()...)
		if t == n.EndToken() {
			break
		}
	}
	return string(b)
}

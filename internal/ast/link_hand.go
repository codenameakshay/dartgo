package ast

var (
	emptyClassMembers  NodeList[ClassMember]
	emptyEnumConstants NodeList[*EnumConstantDeclaration]
)

func (l *NodeList[E]) Length() int     { return len(l.elems) }
func (l *NodeList[E]) OpIndex(i int) E { return l.elems[i] }

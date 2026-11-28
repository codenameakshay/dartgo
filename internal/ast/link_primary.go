package ast

import "github.com/codenameakshay/dartgo/internal/scanner"

func primaryConstructorBodyOf(parent Node) *PrimaryConstructorBody {
	var body Node
	switch p := parent.(type) {
	case *ClassDeclaration:
		body = p.body
	case *EnumDeclaration:
		body = p.body
	case *ExtensionTypeDeclaration:
		body = p.body
	}
	if members, ok := body.(interface{ Members() *NodeList[ClassMember] }); ok {
		for _, member := range members.Members().Slice() {
			if b, ok := member.(*PrimaryConstructorBody); ok {
				return b
			}
		}
	}
	return nil
}

// Body is the class member that holds the primary constructor's initializers
// and body, or nil.
func (n *PrimaryConstructorDeclaration) Body() *PrimaryConstructorBody {
	return primaryConstructorBodyOf(n.Parent())
}

// Declaration is the primary constructor this body belongs to, or nil.
func (n *PrimaryConstructorBody) Declaration() *PrimaryConstructorDeclaration {
	var namePart ClassNamePart
	switch p := n.Parent().(type) {
	case *BlockClassBody, *BlockEnumBody, *EmptyClassBody, *EmptyEnumBody:
		switch d := p.Parent().(type) {
		case *ClassDeclaration:
			namePart = d.namePart
		case *EnumDeclaration:
			namePart = d.namePart
		case *ExtensionTypeDeclaration:
			namePart = d.namePart
		}
	}
	d, _ := namePart.(*PrimaryConstructorDeclaration)
	return d
}

// FinalOrVarKeyword is ConstFinalOrVarKeyword when it is `final` or `var`.
func (n *RegularFormalParameter) FinalOrVarKeyword() *scanner.Token {
	if t := n.constFinalOrVarKeyword; t != nil {
		if k := t.Keyword(); k == scanner.KeywordFinal || k == scanner.KeywordVar {
			return t
		}
	}
	return nil
}

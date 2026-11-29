package ast

// ToSource is AstNode.toSource for any node.
func ToSource(n Node) string { return nodeToSource(n) }

package ast

// SingleStringArgument is the value of the annotation's only argument when that
// argument is a simple string literal, as the analyzer's sinceSdkVersion reads it.
func (n *Annotation) SingleStringArgument() (string, bool) {
	if n.arguments == nil || n.arguments.arguments.Len() != 1 {
		return "", false
	}
	if s, ok := n.arguments.arguments.At(0).(*SimpleStringLiteral); ok {
		return s.Value(), true
	}
	return "", false
}

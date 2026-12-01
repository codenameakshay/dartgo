package ast

// InvalidRead distinguishes an invalid named read from the element retained for
// V1 error recovery. Consumers must not interpret that element as a valid read.
func (n *SimpleIdentifier) InvalidRead() bool { return n.invalidRead }

func (n *SimpleIdentifier) SetInvalidRead(value bool) { n.invalidRead = value }

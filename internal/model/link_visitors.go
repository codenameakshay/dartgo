package model

// LinkTypeVisitorBase lets a visitor outside this package satisfy TypeVisitor,
// whose marker method is unexported.
type LinkTypeVisitorBase struct{}

func (LinkTypeVisitorBase) is_TypeVisitor() {}

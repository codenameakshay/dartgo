package model

// LinkTypeVisitorBase lets a visitor outside this package satisfy TypeVisitor,
// whose marker method is unexported.
type LinkTypeVisitorBase struct{}

func (LinkTypeVisitorBase) is_TypeVisitor() {}

// LinkReplacementVisitor lets a visitor outside this package extend
// ReplacementVisitor: embed it and call InitLinkReplacementVisitor.
type LinkReplacementVisitor struct{ replacementVisitorObj }

func InitLinkReplacementVisitor(this *LinkReplacementVisitor, self ReplacementVisitor) {
	init_ReplacementVisitor(&this.replacementVisitorObj, self)
}

// TypeArguments is ReplacementVisitor._typeArguments for the linker's builder visits.
func (this *LinkReplacementVisitor) TypeArguments(parameters []TypeParameterElementImpl, arguments []TypeImpl) []TypeImpl {
	return this._typeArguments(parameters, arguments)
}

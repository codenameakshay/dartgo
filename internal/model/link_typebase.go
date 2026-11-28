package model

import "github.com/codenameakshay/dartgo/internal/flow"

// LinkTypeBase lets a type that only exists while linking (the analyzer's
// TypeBuilder subclasses) satisfy TypeImpl, whose marker methods are unexported.
// Every method but the markers panics, as the analyzer's noSuchMethod does.
type LinkTypeBase struct{}

func (LinkTypeBase) is_DartType()   {}
func (LinkTypeBase) Is_SharedType() {}
func (LinkTypeBase) is_TypeImpl()   {}

func linkTypeUnsupported() { panic("type builder used before it was built") }

func (LinkTypeBase) Accept(TypeVisitor) any { linkTypeUnsupported(); return nil }
func (LinkTypeBase) AcceptWithArgument(TypeVisitorWithArgument, any) any {
	linkTypeUnsupported()
	return nil
}
func (LinkTypeBase) Alias() InstantiatedTypeAliasElement         { linkTypeUnsupported(); return nil }
func (LinkTypeBase) AppendTo(ElementDisplayStringBuilder)        { linkTypeUnsupported() }
func (LinkTypeBase) AsInstanceOf(InterfaceElement) InterfaceType { linkTypeUnsupported(); return nil }
func (LinkTypeBase) AsQuestionType(bool) flow.SharedType         { linkTypeUnsupported(); return nil }
func (LinkTypeBase) Element() Element                            { linkTypeUnsupported(); return nil }
func (LinkTypeBase) ExtensionTypeErasure() DartType              { linkTypeUnsupported(); return nil }
func (LinkTypeBase) GetDisplayString(bool, bool) string          { linkTypeUnsupported(); return "" }
func (LinkTypeBase) IsBottom() bool                              { linkTypeUnsupported(); return false }
func (LinkTypeBase) IsDartAsyncFuture() bool                     { linkTypeUnsupported(); return false }
func (LinkTypeBase) IsDartAsyncFutureOr() bool                   { linkTypeUnsupported(); return false }
func (LinkTypeBase) IsDartAsyncStream() bool                     { linkTypeUnsupported(); return false }
func (LinkTypeBase) IsDartCoreBool() bool                        { linkTypeUnsupported(); return false }
func (LinkTypeBase) IsDartCoreDouble() bool                      { linkTypeUnsupported(); return false }
func (LinkTypeBase) IsDartCoreEnum() bool                        { linkTypeUnsupported(); return false }
func (LinkTypeBase) IsDartCoreFunction() bool                    { linkTypeUnsupported(); return false }
func (LinkTypeBase) IsDartCoreInt() bool                         { linkTypeUnsupported(); return false }
func (LinkTypeBase) IsDartCoreIterable() bool                    { linkTypeUnsupported(); return false }
func (LinkTypeBase) IsDartCoreList() bool                        { linkTypeUnsupported(); return false }
func (LinkTypeBase) IsDartCoreMap() bool                         { linkTypeUnsupported(); return false }
func (LinkTypeBase) IsDartCoreNull() bool                        { linkTypeUnsupported(); return false }
func (LinkTypeBase) IsDartCoreNum() bool                         { linkTypeUnsupported(); return false }
func (LinkTypeBase) IsDartCoreObject() bool                      { linkTypeUnsupported(); return false }
func (LinkTypeBase) IsDartCoreRecord() bool                      { linkTypeUnsupported(); return false }
func (LinkTypeBase) IsDartCoreSet() bool                         { linkTypeUnsupported(); return false }
func (LinkTypeBase) IsDartCoreString() bool                      { linkTypeUnsupported(); return false }
func (LinkTypeBase) IsDartCoreSymbol() bool                      { linkTypeUnsupported(); return false }
func (LinkTypeBase) IsDartCoreType() bool                        { linkTypeUnsupported(); return false }
func (LinkTypeBase) IsQuestionType() bool                        { linkTypeUnsupported(); return false }
func (LinkTypeBase) IsStructurallyEqualTo(flow.SharedType) bool  { linkTypeUnsupported(); return false }
func (LinkTypeBase) Name() *string                               { linkTypeUnsupported(); return nil }
func (LinkTypeBase) ReferencesAny(*rtOrderedSet[TypeParameterElementImpl]) bool {
	linkTypeUnsupported()
	return false
}
func (LinkTypeBase) WithAlias(InstantiatedTypeAliasElementImpl) TypeImpl {
	linkTypeUnsupported()
	return nil
}

func (LinkTypeBase) DisplayStringShared() string { linkTypeUnsupported(); return "" }

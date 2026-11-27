// Port of member_kind.dart.

package parser

type MemberKind int

const (
	MemberKindCatch MemberKind = iota
	MemberKindFactory
	MemberKindFunctionTypeAlias
	MemberKindFunctionTypedParameter
	MemberKindGeneralizedFunctionType
	MemberKindLocal
	MemberKindAnonymousMethod
	MemberKindNonStaticMethod
	MemberKindStaticMethod
	MemberKindTopLevelMethod
	MemberKindExtensionNonStaticMethod
	MemberKindExtensionStaticMethod
	MemberKindExtensionTypeNonStaticMethod
	MemberKindExtensionTypeStaticMethod
	MemberKindNonStaticField
	MemberKindStaticField
	MemberKindTopLevelField
	MemberKindPrimaryConstructor
)

var memberKindNames = [...]string{"Catch", "Factory", "FunctionTypeAlias", "FunctionTypedParameter", "GeneralizedFunctionType", "Local", "AnonymousMethod", "NonStaticMethod", "StaticMethod", "TopLevelMethod", "ExtensionNonStaticMethod", "ExtensionStaticMethod", "ExtensionTypeNonStaticMethod", "ExtensionTypeStaticMethod", "NonStaticField", "StaticField", "TopLevelField", "PrimaryConstructor"}

var MemberKindValues = []MemberKind{MemberKindCatch, MemberKindFactory, MemberKindFunctionTypeAlias, MemberKindFunctionTypedParameter, MemberKindGeneralizedFunctionType, MemberKindLocal, MemberKindAnonymousMethod, MemberKindNonStaticMethod, MemberKindStaticMethod, MemberKindTopLevelMethod, MemberKindExtensionNonStaticMethod, MemberKindExtensionStaticMethod, MemberKindExtensionTypeNonStaticMethod, MemberKindExtensionTypeStaticMethod, MemberKindNonStaticField, MemberKindStaticField, MemberKindTopLevelField, MemberKindPrimaryConstructor}

func (this MemberKind) Name() string { return memberKindNames[this] }

func (this MemberKind) Index() int { return int(this) }

func (this MemberKind) String() string { return "MemberKind." + memberKindNames[this] }

// Port of declaration_kind.dart.

package parser

type DeclarationKind int

const (
	DeclarationKindTopLevel DeclarationKind = iota
	DeclarationKindClass
	DeclarationKindMixin
	DeclarationKindExtension
	DeclarationKindExtensionType
	DeclarationKindEnum
)

var declarationKindNames = [...]string{"TopLevel", "Class", "Mixin", "Extension", "ExtensionType", "Enum"}

var DeclarationKindValues = []DeclarationKind{DeclarationKindTopLevel, DeclarationKindClass, DeclarationKindMixin, DeclarationKindExtension, DeclarationKindExtensionType, DeclarationKindEnum}

func (this DeclarationKind) Name() string { return declarationKindNames[this] }

func (this DeclarationKind) Index() int { return int(this) }

func (this DeclarationKind) String() string { return "DeclarationKind." + declarationKindNames[this] }

type DeclarationHeaderKind int

const (
	DeclarationHeaderKindClass DeclarationHeaderKind = iota
	DeclarationHeaderKindExtensionType
)

var declarationHeaderKindNames = [...]string{"Class", "ExtensionType"}

var DeclarationHeaderKindValues = []DeclarationHeaderKind{DeclarationHeaderKindClass, DeclarationHeaderKindExtensionType}

func (this DeclarationHeaderKind) Name() string { return declarationHeaderKindNames[this] }

func (this DeclarationHeaderKind) Index() int { return int(this) }

func (this DeclarationHeaderKind) String() string {
	return "DeclarationHeaderKind." + declarationHeaderKindNames[this]
}

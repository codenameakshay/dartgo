// Port of formal_parameter_kind.dart.

package parser

type FormalParameterKind int

const (
	FormalParameterKindRequiredPositional FormalParameterKind = iota
	FormalParameterKindRequiredNamed
	FormalParameterKindOptionalNamed
	FormalParameterKindOptionalPositional
)

var formalParameterKindNames = [...]string{"requiredPositional", "requiredNamed", "optionalNamed", "optionalPositional"}

var FormalParameterKindValues = []FormalParameterKind{FormalParameterKindRequiredPositional, FormalParameterKindRequiredNamed, FormalParameterKindOptionalNamed, FormalParameterKindOptionalPositional}

func (this FormalParameterKind) Name() string { return formalParameterKindNames[this] }

func (this FormalParameterKind) Index() int { return int(this) }

func (this FormalParameterKind) String() string {
	return "FormalParameterKind." + formalParameterKindNames[this]
}

func (this FormalParameterKind) IsRequiredPositional() bool {
	return FormalParameterKindRequiredPositional == this
}

func (this FormalParameterKind) IsOptionalNamed() bool {
	return FormalParameterKindOptionalNamed == this
}

func (this FormalParameterKind) IsOptionalPositional() bool {
	return FormalParameterKindOptionalPositional == this
}

func (this FormalParameterKind) IsRequiredNamed() bool {
	return FormalParameterKindRequiredNamed == this
}

func (this FormalParameterKind) IsRequired() bool {
	return this.IsRequiredPositional() || this.IsRequiredNamed()
}

func (this FormalParameterKind) IsOptional() bool {
	return this.IsOptionalPositional() || this.IsOptionalNamed()
}

func (this FormalParameterKind) IsPositional() bool {
	return this.IsRequiredPositional() || this.IsOptionalPositional()
}

func (this FormalParameterKind) IsNamed() bool {
	return this.IsRequiredNamed() || this.IsOptionalNamed()
}

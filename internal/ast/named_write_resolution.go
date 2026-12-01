package ast

import "github.com/codenameakshay/dartgo/internal/model"

// NamedWriteResolution is the shared V1/V2 resolution of a for-each identifier.
type NamedWriteResolution interface{ isNamedWriteResolution() }

type InvalidNamedWriteResolution struct{ RecoveryElement model.Element }
type SetterInvocationResolution struct {
	Element      model.Element
	AcceptedType model.TypeImpl
}
type VariableWriteResolution struct {
	Element      model.Element
	AcceptedType model.TypeImpl
}
type DynamicPropertyWriteResolution struct{ AcceptedType model.TypeImpl }

func (*InvalidNamedWriteResolution) isNamedWriteResolution()    {}
func (*SetterInvocationResolution) isNamedWriteResolution()     {}
func (*VariableWriteResolution) isNamedWriteResolution()        {}
func (*DynamicPropertyWriteResolution) isNamedWriteResolution() {}

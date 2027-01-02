// Ported from analyzer/lib/src/dart/constant/value.dart (first by tool/portgen, then by hand).

package constant

import (
	. "github.com/codenameakshay/dartgo/internal/model"
	"github.com/codenameakshay/dartgo/internal/sdkver"
	"math"
	"strings"
	"sync/atomic"
)

type BoolState interface {
	InstanceState
	Equal(other any) bool
	String() string
	Value() *bool
	Hash() int
	is_BoolState()
}
type boolStateObj struct {
	instanceStateObj
	self    BoolState
	f_value *bool
}

func (this *boolStateObj) is_BoolState()     {}
func (this *boolStateObj) is_InstanceState() {}
func (this *boolStateObj) Value() *bool      { return this.f_value }
func init_BoolState(this *boolStateObj, self BoolState, value *bool) {
	this.self = self
	this.f_value = value
	init_InstanceState(&this.instanceStateObj, self)
}

func NewBoolState(value *bool) BoolState {
	o := &boolStateObj{}
	init_BoolState(o, o, value)
	return o
}

var BoolState_FALSE_STATE BoolState = NewBoolState(rtPtr(false))

var BoolState_TRUE_STATE BoolState = NewBoolState(rtPtr(true))

var BoolState_UNKNOWN_VALUE BoolState = NewBoolState(nil)

func (this *boolStateObj) Hash() int {
	return func() int {
		if this.f_value == nil {
			return 0
		}
		return (func() int {
			if *this.f_value {
				return 2
			}
			return 3
		}())
	}()
}

func (this *boolStateObj) IsBool() bool {
	return true
}

func (this *boolStateObj) IsBoolNumStringOrNull() bool {
	return true
}

func (this *boolStateObj) IsUnknown() bool {
	return this.f_value == nil
}

func (this *boolStateObj) TypeName() string {
	return "bool"
}

func (this *boolStateObj) Equal(other any) bool {
	return rtIs[BoolState](other) && (this.f_value == other.(BoolState).Value())
}

func (this *boolStateObj) ConvertToBool() BoolState {
	return this.self
}

func (this *boolStateObj) ConvertToString() StringState {
	if this.f_value == nil {
		return StringState_UNKNOWN_VALUE
	}
	return NewStringState(rtPtr(func() string {
		if *this.f_value {
			return "true"
		}
		return "false"
	}()))
}

func (this *boolStateObj) EqualEqual(typeSystem TypeSystemImpl, rightOperand InstanceState) BoolState {
	return this.self.IsIdentical(typeSystem, rightOperand)
}

func (this *boolStateObj) HasPrimitiveEquality(featureSet FeatureSet) bool {
	return true
}

func (this *boolStateObj) IsIdentical(typeSystem TypeSystemImpl, rightOperand InstanceState) BoolState {
	if this.f_value == nil {
		return BoolState_UNKNOWN_VALUE
	}
	if rtIs[BoolState](rightOperand) {
		var rightValue *bool = rightOperand.(BoolState).Value()
		if rightValue == nil {
			return BoolState_UNKNOWN_VALUE
		}
		return BoolState_from((*this.f_value == *rightValue))
	}
	return BoolState_FALSE_STATE
}

func (this *boolStateObj) LazyAnd(rightOperandComputer func() InstanceState) BoolState {
	if rtPtrEq(this.f_value, false) {
		return BoolState_FALSE_STATE
	}
	var rightOperand InstanceState = rightOperandComputer()
	this.self.AssertBool(rightOperand)
	return func() BoolState {
		if this.f_value == nil {
			return BoolState_UNKNOWN_VALUE
		}
		return rightOperand.ConvertToBool()
	}()
}

func (this *boolStateObj) LazyOr(rightOperandComputer func() InstanceState) BoolState {
	if rtPtrEq(this.f_value, true) {
		return BoolState_TRUE_STATE
	}
	var rightOperand InstanceState = rightOperandComputer()
	this.self.AssertBool(rightOperand)
	return func() BoolState {
		if this.f_value == nil {
			return BoolState_UNKNOWN_VALUE
		}
		return rightOperand.ConvertToBool()
	}()
}

func (this *boolStateObj) LogicalNot() BoolState {
	if this.f_value == nil {
		return BoolState_UNKNOWN_VALUE
	}
	return func() BoolState {
		if *this.f_value {
			return BoolState_FALSE_STATE
		}
		return BoolState_TRUE_STATE
	}()
}

func (this *boolStateObj) String() string {
	return func() string {
		if this.f_value == nil {
			return "-unknown-"
		}
		return (func() string {
			if *this.f_value {
				return "true"
			}
			return "false"
		}())
	}()
}

func BoolState_from(value bool) BoolState {
	return func() BoolState {
		if value {
			return BoolState_TRUE_STATE
		}
		return BoolState_FALSE_STATE
	}()
}

type ConstructorInvocationImpl interface {
	Constructor() ConstructorElement
	PositionalArguments() []CDartObjectImpl
	NamedArguments() *rtOrderedMap[string, CDartObjectImpl]
	SetPositionalArguments(v []CDartObjectImpl)
	SetNamedArguments(v *rtOrderedMap[string, CDartObjectImpl])
	is_ConstructorInvocationImpl()
}
type constructorInvocationImplObj struct {
	self                  ConstructorInvocationImpl
	f_constructor         ConstructorElement
	f_positionalArguments []CDartObjectImpl
	f_namedArguments      *rtOrderedMap[string, CDartObjectImpl]
}

func (this *constructorInvocationImplObj) is_ConstructorInvocationImpl()   {}
func (this *constructorInvocationImplObj) Constructor() ConstructorElement { return this.f_constructor }
func (this *constructorInvocationImplObj) PositionalArguments() []CDartObjectImpl {
	return this.f_positionalArguments
}
func (this *constructorInvocationImplObj) SetPositionalArguments(v []CDartObjectImpl) {
	rtAssertMutable(this.self)
	this.f_positionalArguments = v
}
func (this *constructorInvocationImplObj) NamedArguments() *rtOrderedMap[string, CDartObjectImpl] {
	return this.f_namedArguments
}
func (this *constructorInvocationImplObj) SetNamedArguments(v *rtOrderedMap[string, CDartObjectImpl]) {
	rtAssertMutable(this.self)
	this.f_namedArguments = v
}
func init_ConstructorInvocationImpl(this *constructorInvocationImplObj, self ConstructorInvocationImpl, constructor ConstructorElement, positionalArguments []CDartObjectImpl, namedArguments *rtOrderedMap[string, CDartObjectImpl]) {
	this.self = self
	this.f_constructor = constructor
	this.f_positionalArguments = positionalArguments
	this.f_namedArguments = namedArguments
}

func NewConstructorInvocationImpl(constructor ConstructorElement, positionalArguments []CDartObjectImpl, namedArguments *rtOrderedMap[string, CDartObjectImpl]) ConstructorInvocationImpl {
	o := &constructorInvocationImplObj{}
	init_ConstructorInvocationImpl(o, o, constructor, positionalArguments, namedArguments)
	return o
}

type CDartObjectImpl interface {
	DartObject
	Constant
	Equal(other any) bool
	Add(typeSystem TypeSystemImpl, rightOperand CDartObjectImpl) CDartObjectImpl
	BitNot(typeSystem TypeSystemImpl) CDartObjectImpl
	CastToType(typeSystem TypeSystemImpl, castType CDartObjectImpl) CDartObjectImpl
	Concatenate(typeSystem TypeSystemImpl, rightOperand CDartObjectImpl) CDartObjectImpl
	ConvertToBool(typeSystem TypeSystemImpl) CDartObjectImpl
	Divide(typeSystem TypeSystemImpl, rightOperand CDartObjectImpl) CDartObjectImpl
	EagerAnd(typeSystem TypeSystemImpl, rightOperand CDartObjectImpl) CDartObjectImpl
	EagerOr(typeSystem TypeSystemImpl, rightOperand CDartObjectImpl) CDartObjectImpl
	EagerXor(typeSystem TypeSystemImpl, rightOperand CDartObjectImpl) CDartObjectImpl
	EqualEqual(typeSystem TypeSystemImpl, featureSet FeatureSet, rightOperand CDartObjectImpl) CDartObjectImpl
	GetField(name string) DartObject
	GreaterThan(typeSystem TypeSystemImpl, rightOperand CDartObjectImpl) CDartObjectImpl
	GreaterThanOrEqual(typeSystem TypeSystemImpl, rightOperand CDartObjectImpl) CDartObjectImpl
	HasPrimitiveEquality(featureSet FeatureSet) bool
	HasType(typeSystem TypeSystemImpl, testedType CDartObjectImpl) CDartObjectImpl
	IntegerDivide(typeSystem TypeSystemImpl, rightOperand CDartObjectImpl) CDartObjectImpl
	IsIdentical2(typeSystem TypeSystemImpl, rightOperand CDartObjectImpl) CDartObjectImpl
	LazyAnd(typeSystem TypeSystemImpl, rightOperandComputer func() CDartObjectImpl) CDartObjectImpl
	LazyOr(typeSystem TypeSystemImpl, rightOperandComputer func() CDartObjectImpl) CDartObjectImpl
	LessThan(typeSystem TypeSystemImpl, rightOperand CDartObjectImpl) CDartObjectImpl
	LessThanOrEqual(typeSystem TypeSystemImpl, rightOperand CDartObjectImpl) CDartObjectImpl
	LogicalNot(typeSystem TypeSystemImpl) CDartObjectImpl
	LogicalShiftRight(typeSystem TypeSystemImpl, rightOperand CDartObjectImpl) CDartObjectImpl
	Minus(typeSystem TypeSystemImpl, rightOperand CDartObjectImpl) CDartObjectImpl
	Negated(typeSystem TypeSystemImpl) CDartObjectImpl
	NotEqual(typeSystem TypeSystemImpl, featureSet FeatureSet, rightOperand CDartObjectImpl) CDartObjectImpl
	PerformToString(typeSystem TypeSystemImpl) CDartObjectImpl
	Remainder(typeSystem TypeSystemImpl, rightOperand CDartObjectImpl) CDartObjectImpl
	ShiftLeft(typeSystem TypeSystemImpl, rightOperand CDartObjectImpl) CDartObjectImpl
	ShiftRight(typeSystem TypeSystemImpl, rightOperand CDartObjectImpl) CDartObjectImpl
	StringLength(typeSystem TypeSystemImpl) CDartObjectImpl
	Times(typeSystem TypeSystemImpl, rightOperand CDartObjectImpl) CDartObjectImpl
	ToBoolValue() *bool
	ToDoubleValue() *float64
	ToFunctionValue() InternalExecutableElement
	ToIntValue() *int
	ToListValue() []CDartObjectImpl
	ToMapValue() *rtHashMap[CDartObjectImpl, CDartObjectImpl]
	ToRecordValue() *Rec_Named_PrtOrderedMap_string_DartObject_Positional_DartObject
	ToSetValueRt() *rtHashSet[CDartObjectImpl]
	String() string
	ToStringValue() *string
	ToSymbolValue() *string
	ToTypeValue() TypeImpl
	ToTypeValueNotExtensionTypeErased() TypeImpl
	TypeInstantiate(typeSystem TypeSystemImpl, type_ FunctionTypeImpl, typeArguments []TypeImpl) CDartObjectImpl
	UpdateEnumConstant(index int, name string)
	_assertType(object CDartObjectImpl)
	_typeSystem() TypeSystemImpl
	Type() TypeImpl
	TypeNotExtensionTypeErased() TypeImpl
	State() InstanceState
	Variable() VariableElementImpl
	ConstructorInvocation() ConstructorInvocationImpl
	Fields() *rtOrderedMap[string, CDartObjectImpl]
	Hash() int
	HasKnownValue() bool
	IsBool() bool
	IsBoolNumStringOrNull() bool
	IsInt() bool
	IsInvalid() bool
	IsNull() bool
	IsUnknown() bool
	is_DartObjectImpl()
}
type dartObjectImplObj struct {
	self                         CDartObjectImpl
	f__typeSystem                TypeSystemImpl
	f_type                       TypeImpl
	f_typeNotExtensionTypeErased TypeImpl
	f_state                      InstanceState
	f_variable                   VariableElementImpl
}

func (this *dartObjectImplObj) is_DartObjectImpl()          {}
func (this *dartObjectImplObj) is_Constant()                {}
func (this *dartObjectImplObj) _typeSystem() TypeSystemImpl { return this.f__typeSystem }
func (this *dartObjectImplObj) Type() TypeImpl              { return this.f_type }
func (this *dartObjectImplObj) TypeNotExtensionTypeErased() TypeImpl {
	return this.f_typeNotExtensionTypeErased
}
func (this *dartObjectImplObj) State() InstanceState          { return this.f_state }
func (this *dartObjectImplObj) Variable() VariableElementImpl { return this.f_variable }
func NewDartObjectImpl(typeSystem TypeSystemImpl, type_ TypeImpl, state InstanceState, variable VariableElementImpl) CDartObjectImpl {
	return NewDartObjectImpl_(typeSystem, type_.ExtensionTypeErasure().(TypeImpl), type_, state, variable)
}

func NewDartObjectImpl_forVariable(other CDartObjectImpl, variable VariableElementImpl) CDartObjectImpl {
	return NewDartObjectImpl_(other._typeSystem(), other.Type(), other.TypeNotExtensionTypeErased(), other.State(), variable)
}

func NewDartObjectImpl_validWithUnknownValue(typeSystem TypeSystemImpl, type_ TypeImpl) CDartObjectImpl {
	if type_.IsDartCoreBool() {
		return NewDartObjectImpl(typeSystem, type_, BoolState_UNKNOWN_VALUE, nil)
	} else if type_.IsDartCoreDouble() {
		return NewDartObjectImpl(typeSystem, type_, DoubleState_UNKNOWN_VALUE, nil)
	} else if type_.IsDartCoreInt() {
		return NewDartObjectImpl(typeSystem, type_, IntState_UNKNOWN_VALUE, nil)
	} else if type_.IsDartCoreList() {
		return NewDartObjectImpl(typeSystem, type_, NewListState_unknown(typeSystem.TypeProvider().DynamicType().(TypeImpl)), nil)
	} else if type_.IsDartCoreMap() {
		return NewDartObjectImpl(typeSystem, type_, NewMapState_unknown(typeSystem.TypeProvider().DynamicType().(TypeImpl), typeSystem.TypeProvider().DynamicType().(TypeImpl)), nil)
	} else if type_.IsDartCoreSet() {
		return NewDartObjectImpl(typeSystem, type_, NewSetState_unknown(typeSystem.TypeProvider().DynamicType().(TypeImpl)), nil)
	} else if type_.IsDartCoreString() {
		return NewDartObjectImpl(typeSystem, type_, StringState_UNKNOWN_VALUE, nil)
	}
	return NewDartObjectImpl(typeSystem, type_, NewGenericState(rtNewOrderedMap[string, CDartObjectImpl](), nil, true), nil)
}

func NewDartObjectImpl_withExtensionType(state InstanceState, type_ TypeImpl, typeNotExtensionTypeErased TypeImpl, typeSystem TypeSystemImpl, variable VariableElementImpl) CDartObjectImpl {
	return NewDartObjectImpl_(typeSystem, type_, typeNotExtensionTypeErased, state, variable)
}

func init_DartObjectImpl_(this *dartObjectImplObj, self CDartObjectImpl, typeSystem TypeSystemImpl, type_ TypeImpl, typeNotExtensionTypeErased TypeImpl, state InstanceState, variable VariableElementImpl) {
	this.self = self
	this.f__typeSystem = typeSystem
	this.f_type = type_
	this.f_typeNotExtensionTypeErased = typeNotExtensionTypeErased
	this.f_state = state
	this.f_variable = variable
	{
		_s140 := this.f_state
		_ = _s140
		if rtIs[GenericState](_s140) {
			var state GenericState = _s140.(GenericState)
			// Only the object's type is read, and all objects that share a state have the
			// same. A state that has one can be in a constant that other libraries read.
			if state._object() == nil {
				state.set_object(this.self)
			}
		}
	}
}

func NewDartObjectImpl_(typeSystem TypeSystemImpl, type_ TypeImpl, typeNotExtensionTypeErased TypeImpl, state InstanceState, variable VariableElementImpl) CDartObjectImpl {
	o := &dartObjectImplObj{}
	init_DartObjectImpl_(o, o, typeSystem, type_, typeNotExtensionTypeErased, state, variable)
	return o
}

func (this *dartObjectImplObj) ConstructorInvocation() ConstructorInvocationImpl {
	return func() ConstructorInvocationImpl {
		if _t141 := rtTryCast[GenericState](this.f_state); _t141 != nil {
			return _t141.Invocation()
		}
		return nil
	}()
}

func (this *dartObjectImplObj) Fields() *rtOrderedMap[string, CDartObjectImpl] {
	return this.f_state.Fields()
}

func (this *dartObjectImplObj) Hash() int {
	return rtHashAll(this.f_type, this.f_state)
}

func (this *dartObjectImplObj) HasKnownValue() bool {
	return !this.f_state.IsUnknown()
}

func (this *dartObjectImplObj) IsBool() bool {
	return this.f_state.IsBool()
}

func (this *dartObjectImplObj) IsBoolNumStringOrNull() bool {
	return this.f_state.IsBoolNumStringOrNull()
}

func (this *dartObjectImplObj) IsInt() bool {
	return this.f_state.IsInt()
}

func (this *dartObjectImplObj) IsInvalid() bool {
	return this.f_state.IsInvalid() || HasInvalidType(this.f_type)
}

func (this *dartObjectImplObj) IsNull() bool {
	return rtIs[NullState](this.f_state)
}

func (this *dartObjectImplObj) IsUnknown() bool {
	return this.f_state.IsUnknown()
}

func (this *dartObjectImplObj) Equal(other any) bool {
	if rtIs[CDartObjectImpl](other) {
		return this.f__typeSystem.RuntimeTypesEqual(this.f_type, other.(CDartObjectImpl).Type()) && rtEquals(this.f_state, other.(CDartObjectImpl).State())
	}
	return false
}

func (this *dartObjectImplObj) Add(typeSystem TypeSystemImpl, rightOperand CDartObjectImpl) CDartObjectImpl {
	var result InstanceState = this.f_state.Add(rightOperand.State())
	if rtIs[IntState](result) {
		return NewDartObjectImpl(typeSystem, typeSystem.TypeProvider().IntType().(InterfaceTypeImpl), result.(IntState), nil)
	} else if rtIs[DoubleState](result) {
		return NewDartObjectImpl(typeSystem, typeSystem.TypeProvider().DoubleType().(InterfaceTypeImpl), result.(DoubleState), nil)
	} else if rtIs[StringState](result) {
		return NewDartObjectImpl(typeSystem, typeSystem.TypeProvider().StringType().(InterfaceTypeImpl), result.(StringState), nil)
	}
	panic("add returned a " + rtStr(rtTypeOf(result)))
}

func (this *dartObjectImplObj) BitNot(typeSystem TypeSystemImpl) CDartObjectImpl {
	return NewDartObjectImpl(typeSystem, typeSystem.TypeProvider().IntType().(InterfaceTypeImpl), this.f_state.BitNot(), nil)
}

func (this *dartObjectImplObj) CastToType(typeSystem TypeSystemImpl, castType CDartObjectImpl) CDartObjectImpl {
	this.self._assertType(castType)
	var resultType TypeImpl = (castType.State().(TypeState)).Type()
	if resultType == nil {
		return this.self
	}
	if this.self.IsInvalid() || castType.IsInvalid() {
		return this.self
	}
	if HasTypeParameterReference(resultType) {
		return this.self
	}
	if !typeSystem.IsSubtypeOf(this.f_type, resultType) {
		panic(NewEvaluationException(ConstEvalThrowsException, false))
	}
	return this.self
}

func (this *dartObjectImplObj) Concatenate(typeSystem TypeSystemImpl, rightOperand CDartObjectImpl) CDartObjectImpl {
	return NewDartObjectImpl(typeSystem, typeSystem.TypeProvider().StringType().(InterfaceTypeImpl), this.f_state.Concatenate(rightOperand.State()), nil)
}

func (this *dartObjectImplObj) ConvertToBool(typeSystem TypeSystemImpl) CDartObjectImpl {
	var boolType InterfaceTypeImpl = typeSystem.TypeProvider().BoolType().(InterfaceTypeImpl)
	if this.f_type == boolType {
		return this.self
	}
	return NewDartObjectImpl(typeSystem, boolType, this.f_state.ConvertToBool(), nil)
}

func (this *dartObjectImplObj) Divide(typeSystem TypeSystemImpl, rightOperand CDartObjectImpl) CDartObjectImpl {
	var result InstanceState = this.f_state.Divide(rightOperand.State())
	if rtIs[IntState](result) {
		return NewDartObjectImpl(typeSystem, typeSystem.TypeProvider().IntType().(InterfaceTypeImpl), result.(IntState), nil)
	} else if rtIs[DoubleState](result) {
		return NewDartObjectImpl(typeSystem, typeSystem.TypeProvider().DoubleType().(InterfaceTypeImpl), result.(DoubleState), nil)
	}
	panic("divide returned a " + rtStr(rtTypeOf(result)))
}

func (this *dartObjectImplObj) EagerAnd(typeSystem TypeSystemImpl, rightOperand CDartObjectImpl) CDartObjectImpl {
	if this.self.IsBool() && rightOperand.IsBool() {
		return NewDartObjectImpl(typeSystem, typeSystem.TypeProvider().BoolType().(InterfaceTypeImpl), this.f_state.LogicalAnd(rightOperand.State()), nil)
	} else if this.self.IsInt() && rightOperand.IsInt() {
		return NewDartObjectImpl(typeSystem, typeSystem.TypeProvider().IntType().(InterfaceTypeImpl), this.f_state.BitAnd(rightOperand.State()), nil)
	}
	panic(NewEvaluationException(ConstEvalTypeBoolInt, false))
}

func (this *dartObjectImplObj) EagerOr(typeSystem TypeSystemImpl, rightOperand CDartObjectImpl) CDartObjectImpl {
	if this.self.IsBool() && rightOperand.IsBool() {
		return NewDartObjectImpl(typeSystem, typeSystem.TypeProvider().BoolType().(InterfaceTypeImpl), this.f_state.LogicalOr(rightOperand.State()), nil)
	} else if this.self.IsInt() && rightOperand.IsInt() {
		return NewDartObjectImpl(typeSystem, typeSystem.TypeProvider().IntType().(InterfaceTypeImpl), this.f_state.BitOr(rightOperand.State()), nil)
	}
	panic(NewEvaluationException(ConstEvalTypeBoolInt, false))
}

func (this *dartObjectImplObj) EagerXor(typeSystem TypeSystemImpl, rightOperand CDartObjectImpl) CDartObjectImpl {
	if this.self.IsBool() && rightOperand.IsBool() {
		return NewDartObjectImpl(typeSystem, typeSystem.TypeProvider().BoolType().(InterfaceTypeImpl), this.f_state.LogicalXor(rightOperand.State()), nil)
	} else if this.self.IsInt() && rightOperand.IsInt() {
		return NewDartObjectImpl(typeSystem, typeSystem.TypeProvider().IntType().(InterfaceTypeImpl), this.f_state.BitXor(rightOperand.State()), nil)
	}
	panic(NewEvaluationException(ConstEvalTypeBoolInt, false))
}

func (this *dartObjectImplObj) EqualEqual(typeSystem TypeSystemImpl, featureSet FeatureSet, rightOperand CDartObjectImpl) CDartObjectImpl {
	if this.self.IsNull() || rightOperand.IsNull() {
		return NewDartObjectImpl(typeSystem, typeSystem.TypeProvider().BoolType().(InterfaceTypeImpl), func() BoolState {
			if this.self.IsNull() && rightOperand.IsNull() {
				return BoolState_TRUE_STATE
			}
			return BoolState_FALSE_STATE
		}(), nil)
	}
	if featureSet.IsEnabled(Feature_patterns) {
		if rtIs[DoubleState](this.f_state) || this.self.HasPrimitiveEquality(featureSet) {
			return NewDartObjectImpl(typeSystem, typeSystem.TypeProvider().BoolType().(InterfaceTypeImpl), this.f_state.EqualEqual(typeSystem, rightOperand.State()), nil)
		}
	} else {
		if this.self.IsBoolNumStringOrNull() {
			return NewDartObjectImpl(typeSystem, typeSystem.TypeProvider().BoolType().(InterfaceTypeImpl), this.f_state.EqualEqual(typeSystem, rightOperand.State()), nil)
		}
	}
	panic(NewEvaluationException(func() DiagnosticWithoutArguments {
		if featureSet.IsEnabled(Feature_patterns) {
			return ConstEvalPrimitiveEquality
		}
		return ConstEvalTypeBoolNumString
	}(), false))
}

func (this *dartObjectImplObj) GetField(name string) DartObject {
	var state InstanceState = this.self.State()
	if rtIs[GenericState](state) {
		return state.(GenericState).Fields().Get(name)
	} else if rtIs[RecordState](state) {
		return state.(RecordState).GetField(name)
	}
	return nil
}

func (this *dartObjectImplObj) GreaterThan(typeSystem TypeSystemImpl, rightOperand CDartObjectImpl) CDartObjectImpl {
	return NewDartObjectImpl(typeSystem, typeSystem.TypeProvider().BoolType().(InterfaceTypeImpl), this.f_state.GreaterThan(rightOperand.State()), nil)
}

func (this *dartObjectImplObj) GreaterThanOrEqual(typeSystem TypeSystemImpl, rightOperand CDartObjectImpl) CDartObjectImpl {
	return NewDartObjectImpl(typeSystem, typeSystem.TypeProvider().BoolType().(InterfaceTypeImpl), this.f_state.GreaterThanOrEqual(rightOperand.State()), nil)
}

func (this *dartObjectImplObj) HasPrimitiveEquality(featureSet FeatureSet) bool {
	return this.f_state.HasPrimitiveEquality(featureSet)
}

func (this *dartObjectImplObj) HasType(typeSystem TypeSystemImpl, testedType CDartObjectImpl) CDartObjectImpl {
	this.self._assertType(testedType)
	var typeType TypeImpl = (testedType.State().(TypeState)).Type()
	var state BoolState
	if typeType == nil {
		state = BoolState_TRUE_STATE
	} else {
		state = BoolState_from(typeSystem.IsSubtypeOf(this.f_type, typeType))
	}
	return NewDartObjectImpl(typeSystem, typeSystem.TypeProvider().BoolType().(InterfaceTypeImpl), state, nil)
}

func (this *dartObjectImplObj) IntegerDivide(typeSystem TypeSystemImpl, rightOperand CDartObjectImpl) CDartObjectImpl {
	return NewDartObjectImpl(typeSystem, typeSystem.TypeProvider().IntType().(InterfaceTypeImpl), this.f_state.IntegerDivide(rightOperand.State()), nil)
}

func (this *dartObjectImplObj) IsIdentical2(typeSystem TypeSystemImpl, rightOperand CDartObjectImpl) CDartObjectImpl {
	if this.f_type.IsDartCoreInt() && rightOperand.Type().IsDartCoreDouble() || this.f_type.IsDartCoreDouble() && rightOperand.Type().IsDartCoreInt() {
		return NewDartObjectImpl(typeSystem, typeSystem.TypeProvider().BoolType().(InterfaceTypeImpl), BoolState_UNKNOWN_VALUE, nil)
	}
	if !this.f__typeSystem.RuntimeTypesEqual(this.f_type, rightOperand.Type()) {
		return NewDartObjectImpl(typeSystem, typeSystem.TypeProvider().BoolType().(InterfaceTypeImpl), NewBoolState(rtPtr(false)), nil)
	}
	return NewDartObjectImpl(typeSystem, typeSystem.TypeProvider().BoolType().(InterfaceTypeImpl), this.f_state.IsIdentical(typeSystem, rightOperand.State()), nil)
}

func (this *dartObjectImplObj) LazyAnd(typeSystem TypeSystemImpl, rightOperandComputer func() CDartObjectImpl) CDartObjectImpl {
	return NewDartObjectImpl(typeSystem, typeSystem.TypeProvider().BoolType().(InterfaceTypeImpl), this.f_state.LazyAnd(func() InstanceState {
		return rightOperandComputer().State()
	}), nil)
}

func (this *dartObjectImplObj) LazyOr(typeSystem TypeSystemImpl, rightOperandComputer func() CDartObjectImpl) CDartObjectImpl {
	return NewDartObjectImpl(typeSystem, typeSystem.TypeProvider().BoolType().(InterfaceTypeImpl), this.f_state.LazyOr(func() InstanceState {
		return rightOperandComputer().State()
	}), nil)
}

func (this *dartObjectImplObj) LessThan(typeSystem TypeSystemImpl, rightOperand CDartObjectImpl) CDartObjectImpl {
	return NewDartObjectImpl(typeSystem, typeSystem.TypeProvider().BoolType().(InterfaceTypeImpl), this.f_state.LessThan(rightOperand.State()), nil)
}

func (this *dartObjectImplObj) LessThanOrEqual(typeSystem TypeSystemImpl, rightOperand CDartObjectImpl) CDartObjectImpl {
	return NewDartObjectImpl(typeSystem, typeSystem.TypeProvider().BoolType().(InterfaceTypeImpl), this.f_state.LessThanOrEqual(rightOperand.State()), nil)
}

func (this *dartObjectImplObj) LogicalNot(typeSystem TypeSystemImpl) CDartObjectImpl {
	return NewDartObjectImpl(typeSystem, typeSystem.TypeProvider().BoolType().(InterfaceTypeImpl), this.f_state.LogicalNot(), nil)
}

func (this *dartObjectImplObj) LogicalShiftRight(typeSystem TypeSystemImpl, rightOperand CDartObjectImpl) CDartObjectImpl {
	return NewDartObjectImpl(typeSystem, typeSystem.TypeProvider().IntType().(InterfaceTypeImpl), this.f_state.LogicalShiftRight(rightOperand.State()), nil)
}

func (this *dartObjectImplObj) Minus(typeSystem TypeSystemImpl, rightOperand CDartObjectImpl) CDartObjectImpl {
	var result InstanceState = this.f_state.Minus(rightOperand.State())
	if rtIs[IntState](result) {
		return NewDartObjectImpl(typeSystem, typeSystem.TypeProvider().IntType().(InterfaceTypeImpl), result.(IntState), nil)
	} else if rtIs[DoubleState](result) {
		return NewDartObjectImpl(typeSystem, typeSystem.TypeProvider().DoubleType().(InterfaceTypeImpl), result.(DoubleState), nil)
	}
	panic("minus returned a " + rtStr(rtTypeOf(result)))
}

func (this *dartObjectImplObj) Negated(typeSystem TypeSystemImpl) CDartObjectImpl {
	var result InstanceState = this.f_state.Negated()
	if rtIs[IntState](result) {
		return NewDartObjectImpl(typeSystem, typeSystem.TypeProvider().IntType().(InterfaceTypeImpl), result.(IntState), nil)
	} else if rtIs[DoubleState](result) {
		return NewDartObjectImpl(typeSystem, typeSystem.TypeProvider().DoubleType().(InterfaceTypeImpl), result.(DoubleState), nil)
	}
	panic("negated returned a " + rtStr(rtTypeOf(result)))
}

func (this *dartObjectImplObj) NotEqual(typeSystem TypeSystemImpl, featureSet FeatureSet, rightOperand CDartObjectImpl) CDartObjectImpl {
	return this.self.EqualEqual(typeSystem, featureSet, rightOperand).LogicalNot(typeSystem)
}

func (this *dartObjectImplObj) PerformToString(typeSystem TypeSystemImpl) CDartObjectImpl {
	var stringType InterfaceTypeImpl = typeSystem.TypeProvider().StringType().(InterfaceTypeImpl)
	if this.f_type == stringType {
		return this.self
	}
	return NewDartObjectImpl(typeSystem, stringType, this.f_state.ConvertToString(), nil)
}

func (this *dartObjectImplObj) Remainder(typeSystem TypeSystemImpl, rightOperand CDartObjectImpl) CDartObjectImpl {
	var result InstanceState = this.f_state.Remainder(rightOperand.State())
	if rtIs[IntState](result) {
		return NewDartObjectImpl(typeSystem, typeSystem.TypeProvider().IntType().(InterfaceTypeImpl), result.(IntState), nil)
	} else if rtIs[DoubleState](result) {
		return NewDartObjectImpl(typeSystem, typeSystem.TypeProvider().DoubleType().(InterfaceTypeImpl), result.(DoubleState), nil)
	}
	panic("remainder returned a " + rtStr(rtTypeOf(result)))
}

func (this *dartObjectImplObj) ShiftLeft(typeSystem TypeSystemImpl, rightOperand CDartObjectImpl) CDartObjectImpl {
	return NewDartObjectImpl(typeSystem, typeSystem.TypeProvider().IntType().(InterfaceTypeImpl), this.f_state.ShiftLeft(rightOperand.State()), nil)
}

func (this *dartObjectImplObj) ShiftRight(typeSystem TypeSystemImpl, rightOperand CDartObjectImpl) CDartObjectImpl {
	return NewDartObjectImpl(typeSystem, typeSystem.TypeProvider().IntType().(InterfaceTypeImpl), this.f_state.ShiftRight(rightOperand.State()), nil)
}

func (this *dartObjectImplObj) StringLength(typeSystem TypeSystemImpl) CDartObjectImpl {
	return NewDartObjectImpl(typeSystem, typeSystem.TypeProvider().IntType().(InterfaceTypeImpl), this.f_state.StringLength(), nil)
}

func (this *dartObjectImplObj) Times(typeSystem TypeSystemImpl, rightOperand CDartObjectImpl) CDartObjectImpl {
	var result InstanceState = this.f_state.Times(rightOperand.State())
	if rtIs[IntState](result) {
		return NewDartObjectImpl(typeSystem, typeSystem.TypeProvider().IntType().(InterfaceTypeImpl), result.(IntState), nil)
	} else if rtIs[DoubleState](result) {
		return NewDartObjectImpl(typeSystem, typeSystem.TypeProvider().DoubleType().(InterfaceTypeImpl), result.(DoubleState), nil)
	}
	panic("times returned a " + rtStr(rtTypeOf(result)))
}

func (this *dartObjectImplObj) ToBoolValue() *bool {
	var state InstanceState = this.self.State()
	if rtIs[BoolState](state) {
		return state.(BoolState).Value()
	}
	return nil
}

func (this *dartObjectImplObj) ToDoubleValue() *float64 {
	var state InstanceState = this.self.State()
	if rtIs[DoubleState](state) {
		return state.(DoubleState).Value()
	}
	return nil
}

func (this *dartObjectImplObj) ToFunctionValue() InternalExecutableElement {
	var state InstanceState = this.self.State()
	return func() ExecutableElementImpl {
		if rtIs[FunctionState](state) {
			return state.(FunctionState).Element()
		}
		return nil
	}()
}

func (this *dartObjectImplObj) ToIntValue() *int {
	var state InstanceState = this.self.State()
	if rtIs[IntState](state) {
		return state.(IntState).Value()
	}
	return nil
}

func (this *dartObjectImplObj) ToListValue() []CDartObjectImpl {
	var state InstanceState = this.self.State()
	if rtIs[ListState](state) {
		return state.(ListState).Elements()
	}
	return nil
}

func (this *dartObjectImplObj) ToMapValue() *rtHashMap[CDartObjectImpl, CDartObjectImpl] {
	var state InstanceState = this.self.State()
	if rtIs[MapState](state) {
		return state.(MapState).Entries()
	}
	return nil
}

func (this *dartObjectImplObj) ToRecordValue() *Rec_Named_PrtOrderedMap_string_DartObject_Positional_DartObject {
	{
		_s142 := this.f_state
		_ = _s142
		if rtIs[RecordState](_s142) {
			var positionalFields []CDartObjectImpl = _s142.(RecordState).PositionalFields()
			var namedFields *rtOrderedMap[string, CDartObjectImpl] = _s142.(RecordState).NamedFields()
			return rtPtr(Rec_Named_PrtOrderedMap_string_DartObject_Positional_DartObject{Positional: rtConvSlice[DartObject, CDartObjectImpl](positionalFields), Named: rtConvOrderedMap[string, DartObject, CDartObjectImpl](namedFields)})
		} else {
			return nil
		}
	}
}

func (this *dartObjectImplObj) ToSetValueRt() *rtHashSet[CDartObjectImpl] {
	var state InstanceState = this.self.State()
	if rtIs[SetState](state) {
		return state.(SetState).Elements()
	}
	return nil
}

func (this *dartObjectImplObj) String() string {
	return this.f_type.GetDisplayString(false, false, true) + " (" + rtStr(this.f_state) + ")"
}

func (this *dartObjectImplObj) ToStringValue() *string {
	var state InstanceState = this.self.State()
	if rtIs[StringState](state) {
		return state.(StringState).Value()
	}
	return nil
}

func (this *dartObjectImplObj) ToSymbolValue() *string {
	var state InstanceState = this.self.State()
	if rtIs[SymbolState](state) {
		return state.(SymbolState).Value()
	}
	return nil
}

func (this *dartObjectImplObj) ToTypeValue() TypeImpl {
	return func() TypeImpl {
		if _t143 := rtTryCast[TypeState](this.f_state); _t143 != nil {
			return _t143.Type()
		}
		return nil
	}()
}

func (this *dartObjectImplObj) ToTypeValueNotExtensionTypeErased() TypeImpl {
	return func() TypeImpl {
		if _t144 := rtTryCast[TypeState](this.f_state); _t144 != nil {
			return _t144.TypeNotExtensionTypeErased()
		}
		return nil
	}()
}

func (this *dartObjectImplObj) TypeInstantiate(typeSystem TypeSystemImpl, type_ FunctionTypeImpl, typeArguments []TypeImpl) CDartObjectImpl {
	var functionState FunctionState = this.f_state.(FunctionState)
	return NewDartObjectImpl(typeSystem, type_, NewFunctionState(functionState.Element(), typeArguments, functionState._viaTypeAlias()), nil)
}

func (this *dartObjectImplObj) UpdateEnumConstant(index int, name string) {
	var state GenericState = this.self.State().(GenericState)
	state.set_hashCode(nil)
	var fields *rtOrderedMap[string, CDartObjectImpl] = state.Fields()
	fields.Put("index", NewDartObjectImpl(this.f__typeSystem, this.f__typeSystem.TypeProvider().IntType().(InterfaceTypeImpl), NewIntState(rtPtr(index)), nil))
	fields.Put("_name", NewDartObjectImpl(this.f__typeSystem, this.f__typeSystem.TypeProvider().StringType().(InterfaceTypeImpl), NewStringState(rtPtr(name)), nil))
}

func (this *dartObjectImplObj) _assertType(object CDartObjectImpl) {
	if !(rtIs[TypeState](object.State())) {
		panic(NewEvaluationException(ConstEvalTypeType, false))
	}
}

type DoubleState interface {
	NumState
	Equal(other any) bool
	String() string
	Value() *float64
	Hash() int
	is_DoubleState()
}
type doubleStateObj struct {
	numStateObj
	self    DoubleState
	f_value *float64
}

func (this *doubleStateObj) is_DoubleState()   {}
func (this *doubleStateObj) is_NumState()      {}
func (this *doubleStateObj) is_InstanceState() {}
func (this *doubleStateObj) Value() *float64   { return this.f_value }
func init_DoubleState(this *doubleStateObj, self DoubleState, value *float64) {
	this.self = self
	this.f_value = value
	init_NumState(&this.numStateObj, self)
}

func NewDoubleState(value *float64) DoubleState {
	o := &doubleStateObj{}
	init_DoubleState(o, o, value)
	return o
}

var DoubleState_UNKNOWN_VALUE DoubleState = NewDoubleState(nil)

func (this *doubleStateObj) Hash() int {
	return func() int {
		if this.f_value == nil {
			return 0
		}
		return rtHash(this.f_value)
	}()
}

func (this *doubleStateObj) IsUnknown() bool {
	return this.f_value == nil
}

func (this *doubleStateObj) TypeName() string {
	return "double"
}

func (this *doubleStateObj) Equal(other any) bool {
	return rtIs[DoubleState](other) && (this.f_value == other.(DoubleState).Value())
}

func (this *doubleStateObj) Add(rightOperand InstanceState) InstanceState {
	this.self.AssertNumOrNull(rightOperand)
	if this.f_value == nil {
		return DoubleState_UNKNOWN_VALUE
	}
	if rtIs[IntState](rightOperand) {
		var rightValue *int = rightOperand.(IntState).Value()
		if rightValue == nil {
			return DoubleState_UNKNOWN_VALUE
		}
		return NewDoubleState(rtPtr((*this.f_value) + float64((*rightValue))))
	} else if rtIs[DoubleState](rightOperand) {
		var rightValue *float64 = rightOperand.(DoubleState).Value()
		if rightValue == nil {
			return DoubleState_UNKNOWN_VALUE
		}
		return NewDoubleState(rtPtr((*this.f_value) + (*rightValue)))
	}
	panic(NewEvaluationException(ConstEvalThrowsException, false))
}

func (this *doubleStateObj) ConvertToString() StringState {
	if this.f_value == nil {
		return StringState_UNKNOWN_VALUE
	}
	return NewStringState(rtPtr(DoubleToString(*this.f_value)))
}

func (this *doubleStateObj) Divide(rightOperand InstanceState) NumState {
	this.self.AssertNumOrNull(rightOperand)
	if this.f_value == nil {
		return DoubleState_UNKNOWN_VALUE
	}
	if rtIs[IntState](rightOperand) {
		var rightValue *int = rightOperand.(IntState).Value()
		if rightValue == nil {
			return DoubleState_UNKNOWN_VALUE
		}
		return NewDoubleState(rtPtr((*this.f_value) / float64((*rightValue))))
	} else if rtIs[DoubleState](rightOperand) {
		var rightValue *float64 = rightOperand.(DoubleState).Value()
		if rightValue == nil {
			return DoubleState_UNKNOWN_VALUE
		}
		return NewDoubleState(rtPtr((*this.f_value) / (*rightValue)))
	}
	panic(NewEvaluationException(ConstEvalThrowsException, false))
}

func (this *doubleStateObj) GreaterThan(rightOperand InstanceState) BoolState {
	this.self.AssertNumOrNull(rightOperand)
	if this.f_value == nil {
		return BoolState_UNKNOWN_VALUE
	}
	if rtIs[IntState](rightOperand) {
		var rightValue *int = rightOperand.(IntState).Value()
		if rightValue == nil {
			return BoolState_UNKNOWN_VALUE
		}
		return BoolState_from((*this.f_value) > float64((*rightValue)))
	} else if rtIs[DoubleState](rightOperand) {
		var rightValue *float64 = rightOperand.(DoubleState).Value()
		if rightValue == nil {
			return BoolState_UNKNOWN_VALUE
		}
		return BoolState_from((*this.f_value) > (*rightValue))
	}
	panic(NewEvaluationException(ConstEvalThrowsException, false))
}

func (this *doubleStateObj) GreaterThanOrEqual(rightOperand InstanceState) BoolState {
	this.self.AssertNumOrNull(rightOperand)
	if this.f_value == nil {
		return BoolState_UNKNOWN_VALUE
	}
	if rtIs[IntState](rightOperand) {
		var rightValue *int = rightOperand.(IntState).Value()
		if rightValue == nil {
			return BoolState_UNKNOWN_VALUE
		}
		return BoolState_from((*this.f_value) >= float64((*rightValue)))
	} else if rtIs[DoubleState](rightOperand) {
		var rightValue *float64 = rightOperand.(DoubleState).Value()
		if rightValue == nil {
			return BoolState_UNKNOWN_VALUE
		}
		return BoolState_from((*this.f_value) >= (*rightValue))
	}
	panic(NewEvaluationException(ConstEvalThrowsException, false))
}

func (this *doubleStateObj) IntegerDivide(rightOperand InstanceState) IntState {
	this.self.AssertNumOrNull(rightOperand)
	if this.f_value == nil {
		return IntState_UNKNOWN_VALUE
	}
	if rtIs[IntState](rightOperand) {
		var rightValue *int = rightOperand.(IntState).Value()
		if rightValue == nil {
			return IntState_UNKNOWN_VALUE
		}
		var result float64 = (*this.f_value) / float64((*rightValue))
		if isFinite(result) {
			return NewIntState(rtPtr(int(result)))
		}
	} else if rtIs[DoubleState](rightOperand) {
		var rightValue *float64 = rightOperand.(DoubleState).Value()
		if rightValue == nil {
			return IntState_UNKNOWN_VALUE
		}
		var result float64 = (*this.f_value) / (*rightValue)
		if isFinite(result) {
			return NewIntState(rtPtr(int(result)))
		}
	}
	panic(NewEvaluationException(ConstEvalThrowsException, false))
}

func (this *doubleStateObj) IsIdentical(typeSystem TypeSystemImpl, rightOperand InstanceState) BoolState {
	var value *float64 = this.self.Value()
	if value == nil {
		return BoolState_UNKNOWN_VALUE
	} else if math.IsNaN((*value)) {
		return BoolState_FALSE_STATE
	}
	if rtIs[DoubleState](rightOperand) {
		var rightValue *float64 = rightOperand.(DoubleState).Value()
		if rightValue == nil {
			return BoolState_UNKNOWN_VALUE
		} else if math.IsNaN((*rightValue)) {
			return BoolState_FALSE_STATE
		}
		return BoolState_from(((*value) == (*rightValue)))
	} else if rtIs[IntState](rightOperand) {
		var rightValue *int = rightOperand.(IntState).Value()
		if rightValue == nil {
			return BoolState_UNKNOWN_VALUE
		}
		return BoolState_from(((*value) == float64((*rightValue))))
	}
	return BoolState_FALSE_STATE
}

func (this *doubleStateObj) LessThan(rightOperand InstanceState) BoolState {
	this.self.AssertNumOrNull(rightOperand)
	if this.f_value == nil {
		return BoolState_UNKNOWN_VALUE
	}
	if rtIs[IntState](rightOperand) {
		var rightValue *int = rightOperand.(IntState).Value()
		if rightValue == nil {
			return BoolState_UNKNOWN_VALUE
		}
		return BoolState_from((*this.f_value) < float64((*rightValue)))
	} else if rtIs[DoubleState](rightOperand) {
		var rightValue *float64 = rightOperand.(DoubleState).Value()
		if rightValue == nil {
			return BoolState_UNKNOWN_VALUE
		}
		return BoolState_from((*this.f_value) < (*rightValue))
	}
	panic(NewEvaluationException(ConstEvalThrowsException, false))
}

func (this *doubleStateObj) LessThanOrEqual(rightOperand InstanceState) BoolState {
	this.self.AssertNumOrNull(rightOperand)
	if this.f_value == nil {
		return BoolState_UNKNOWN_VALUE
	}
	if rtIs[IntState](rightOperand) {
		var rightValue *int = rightOperand.(IntState).Value()
		if rightValue == nil {
			return BoolState_UNKNOWN_VALUE
		}
		return BoolState_from((*this.f_value) <= float64((*rightValue)))
	} else if rtIs[DoubleState](rightOperand) {
		var rightValue *float64 = rightOperand.(DoubleState).Value()
		if rightValue == nil {
			return BoolState_UNKNOWN_VALUE
		}
		return BoolState_from((*this.f_value) <= (*rightValue))
	}
	panic(NewEvaluationException(ConstEvalThrowsException, false))
}

func (this *doubleStateObj) Minus(rightOperand InstanceState) NumState {
	this.self.AssertNumOrNull(rightOperand)
	if this.f_value == nil {
		return DoubleState_UNKNOWN_VALUE
	}
	if rtIs[IntState](rightOperand) {
		var rightValue *int = rightOperand.(IntState).Value()
		if rightValue == nil {
			return DoubleState_UNKNOWN_VALUE
		}
		return NewDoubleState(rtPtr((*this.f_value) - float64((*rightValue))))
	} else if rtIs[DoubleState](rightOperand) {
		var rightValue *float64 = rightOperand.(DoubleState).Value()
		if rightValue == nil {
			return DoubleState_UNKNOWN_VALUE
		}
		return NewDoubleState(rtPtr((*this.f_value) - (*rightValue)))
	}
	panic(NewEvaluationException(ConstEvalThrowsException, false))
}

func (this *doubleStateObj) Negated() NumState {
	if this.f_value == nil {
		return DoubleState_UNKNOWN_VALUE
	}
	return NewDoubleState(rtPtr(-(*this.f_value)))
}

func (this *doubleStateObj) Remainder(rightOperand InstanceState) NumState {
	this.self.AssertNumOrNull(rightOperand)
	if this.f_value == nil {
		return DoubleState_UNKNOWN_VALUE
	}
	if rtIs[IntState](rightOperand) {
		var rightValue *int = rightOperand.(IntState).Value()
		if rightValue == nil {
			return DoubleState_UNKNOWN_VALUE
		}
		return NewDoubleState(rtPtr(math.Mod((*this.f_value), float64((*rightValue)))))
	} else if rtIs[DoubleState](rightOperand) {
		var rightValue *float64 = rightOperand.(DoubleState).Value()
		if rightValue == nil {
			return DoubleState_UNKNOWN_VALUE
		}
		return NewDoubleState(rtPtr(math.Mod((*this.f_value), (*rightValue))))
	}
	panic(NewEvaluationException(ConstEvalThrowsException, false))
}

func (this *doubleStateObj) Times(rightOperand InstanceState) NumState {
	this.self.AssertNumOrNull(rightOperand)
	if this.f_value == nil {
		return DoubleState_UNKNOWN_VALUE
	}
	if rtIs[IntState](rightOperand) {
		var rightValue *int = rightOperand.(IntState).Value()
		if rightValue == nil {
			return DoubleState_UNKNOWN_VALUE
		}
		return NewDoubleState(rtPtr((*this.f_value) * float64((*rightValue))))
	} else if rtIs[DoubleState](rightOperand) {
		var rightValue *float64 = rightOperand.(DoubleState).Value()
		if rightValue == nil {
			return DoubleState_UNKNOWN_VALUE
		}
		return NewDoubleState(rtPtr((*this.f_value) * (*rightValue)))
	}
	panic(NewEvaluationException(ConstEvalThrowsException, false))
}

func (this *doubleStateObj) String() string {
	return func() string {
		if this.f_value == nil {
			return "-unknown-"
		}
		return DoubleToString(*this.f_value)
	}()
}

type EvaluationException interface {
	LocatableDiagnostic() LocatableDiagnostic
	IsRuntimeException() bool
	is_EvaluationException()
}
type evaluationExceptionObj struct {
	self                  EvaluationException
	f_locatableDiagnostic LocatableDiagnostic
	f_isRuntimeException  bool
}

func (this *evaluationExceptionObj) is_EvaluationException() {}
func (this *evaluationExceptionObj) LocatableDiagnostic() LocatableDiagnostic {
	return this.f_locatableDiagnostic
}
func (this *evaluationExceptionObj) IsRuntimeException() bool { return this.f_isRuntimeException }
func init_EvaluationException(this *evaluationExceptionObj, self EvaluationException, locatableDiagnostic LocatableDiagnostic, isRuntimeException bool) {
	this.self = self
	this.f_locatableDiagnostic = locatableDiagnostic
	this.f_isRuntimeException = isRuntimeException
}

func NewEvaluationException(locatableDiagnostic LocatableDiagnostic, isRuntimeException bool) EvaluationException {
	o := &evaluationExceptionObj{}
	init_EvaluationException(o, o, locatableDiagnostic, isRuntimeException)
	return o
}

type FunctionState interface {
	InstanceState
	Equal(other any) bool
	String() string
	Element() ExecutableElementImpl
	TypeArguments() []TypeImpl
	_viaTypeAlias() TypeAliasElementImpl
	Hash() int
	is_FunctionState()
}
type functionStateObj struct {
	instanceStateObj
	self            FunctionState
	f_element       ExecutableElementImpl
	f_typeArguments []TypeImpl
	f__viaTypeAlias TypeAliasElementImpl
}

func (this *functionStateObj) is_FunctionState()                   {}
func (this *functionStateObj) is_InstanceState()                   {}
func (this *functionStateObj) Element() ExecutableElementImpl      { return this.f_element }
func (this *functionStateObj) TypeArguments() []TypeImpl           { return this.f_typeArguments }
func (this *functionStateObj) _viaTypeAlias() TypeAliasElementImpl { return this.f__viaTypeAlias }
func init_FunctionState(this *functionStateObj, self FunctionState, element ExecutableElementImpl, typeArguments []TypeImpl, viaTypeAlias TypeAliasElementImpl) {
	this.self = self
	this.f_element = element
	this.f_typeArguments = typeArguments
	this.f__viaTypeAlias = viaTypeAlias
	init_InstanceState(&this.instanceStateObj, self)
}

func NewFunctionState(element ExecutableElementImpl, typeArguments []TypeImpl, viaTypeAlias TypeAliasElementImpl) FunctionState {
	o := &functionStateObj{}
	init_FunctionState(o, o, element, typeArguments, viaTypeAlias)
	return o
}

func (this *functionStateObj) Hash() int {
	return rtHash(this.f_element)
}

func (this *functionStateObj) TypeName() string {
	return "Function"
}

func (this *functionStateObj) Equal(other any) bool {
	if !(rtIs[FunctionState](other)) {
		return false
	}
	if this.f_element != other.(FunctionState).Element() {
		return false
	}
	var typeArguments []TypeImpl = this.self.TypeArguments()
	var otherTypeArguments []TypeImpl = other.(FunctionState).TypeArguments()
	if typeArguments == nil || otherTypeArguments == nil {
		return typeArguments == nil && otherTypeArguments == nil
	}
	if len(typeArguments) != len(otherTypeArguments) {
		return false
	}
	if this.f__viaTypeAlias != other.(FunctionState)._viaTypeAlias() {
		return false
	}
	for i := 0; i < len(typeArguments); i++ {
		if typeArguments[i] != otherTypeArguments[i] {
			return false
		}
	}
	return true
}

func (this *functionStateObj) ConvertToString() StringState {
	return NewStringState(this.f_element.Name())
}

func (this *functionStateObj) EqualEqual(typeSystem TypeSystemImpl, rightOperand InstanceState) BoolState {
	return this.self.IsIdentical(typeSystem, rightOperand)
}

func (this *functionStateObj) HasPrimitiveEquality(featureSet FeatureSet) bool {
	return true
}

func (this *functionStateObj) IsIdentical(typeSystem TypeSystemImpl, rightOperand InstanceState) BoolState {
	if rtIs[FunctionState](rightOperand) {
		var otherElement ExecutableElementImpl = rightOperand.(FunctionState).Element()
		if this.f_element.BaseElement().(ExecutableElementImpl) != otherElement.BaseElement().(ExecutableElementImpl) {
			return BoolState_FALSE_STATE
		}
		if this.f__viaTypeAlias != rightOperand.(FunctionState)._viaTypeAlias() {
			return BoolState_FALSE_STATE
		}
		var typeArguments []TypeImpl = this.self.TypeArguments()
		var otherTypeArguments []TypeImpl = rightOperand.(FunctionState).TypeArguments()
		if typeArguments == nil || otherTypeArguments == nil {
			return BoolState_from(typeArguments == nil && otherTypeArguments == nil)
		}
		if len(typeArguments) != len(otherTypeArguments) {
			return BoolState_FALSE_STATE
		}
		for i := 0; i < len(typeArguments); i++ {
			if !typeSystem.RuntimeTypesEqual(typeArguments[i], otherTypeArguments[i]) {
				return BoolState_FALSE_STATE
			}
		}
		return BoolState_TRUE_STATE
	}
	return BoolState_FALSE_STATE
}

func (this *functionStateObj) String() string {
	return func() string {
		if _v145 := this.f_element.Name(); _v145 != nil {
			return *_v145
		}
		return "<unnamed>"
	}()
}

type GenericState interface {
	InstanceState
	Equal(other any) bool
	String() string
	_object() CDartObjectImpl
	_fieldMap() *rtOrderedMap[string, CDartObjectImpl]
	_hashCode() *int
	Invocation() ConstructorInvocationImpl
	Hash() int
	set_object(v CDartObjectImpl)
	set_hashCode(v *int)
	set_fieldMap(v *rtOrderedMap[string, CDartObjectImpl])
	is_GenericState()
}
type genericStateObj struct {
	instanceStateObj
	self            GenericState
	f__object       CDartObjectImpl
	f__fieldMap     *rtOrderedMap[string, CDartObjectImpl]
	f__hashCode     *int
	f_invocation    ConstructorInvocationImpl
	f_isUnknown     bool
	lz_GenericState rtLazyLock
	lzd__hashCode   rtLazyDone
}

func (this *genericStateObj) is_GenericState()         {}
func (this *genericStateObj) is_InstanceState()        {}
func (this *genericStateObj) _object() CDartObjectImpl { return this.f__object }
func (this *genericStateObj) set_object(v CDartObjectImpl) {
	rtAssertMutable(this.self)
	this.f__object = v
}
func (this *genericStateObj) _fieldMap() *rtOrderedMap[string, CDartObjectImpl] {
	return this.f__fieldMap
}
func (this *genericStateObj) set_fieldMap(v *rtOrderedMap[string, CDartObjectImpl]) {
	rtAssertMutable(this.self)
	this.f__fieldMap = v
}
func (this *genericStateObj) _hashCode() *int { return this.f__hashCode }
func (this *genericStateObj) set_hashCode(v *int) {
	rtAssertMutable(this.self)
	this.lzd__hashCode.Store(false)
	this.f__hashCode = v
}
func (this *genericStateObj) Invocation() ConstructorInvocationImpl { return this.f_invocation }
func (this *genericStateObj) IsUnknown() bool                       { return this.f_isUnknown }
func init_GenericState(this *genericStateObj, self GenericState, fieldMap *rtOrderedMap[string, CDartObjectImpl], invocation ConstructorInvocationImpl, isUnknown bool) {
	this.self = self
	this.f__fieldMap = fieldMap
	this.f_invocation = invocation
	this.f_isUnknown = isUnknown
	init_InstanceState(&this.instanceStateObj, self)
}

func NewGenericState(fieldMap *rtOrderedMap[string, CDartObjectImpl], invocation ConstructorInvocationImpl, isUnknown bool) GenericState {
	o := &genericStateObj{}
	init_GenericState(o, o, fieldMap, invocation, isUnknown)
	return o
}

var GenericState_SUPERCLASS_FIELD string = "(super)"

func (this *genericStateObj) Fields() *rtOrderedMap[string, CDartObjectImpl] {
	return this.f__fieldMap
}

func (this *genericStateObj) Hash() int {
	var all []any
	all = append(all, rtConvSlice[any, string](this.f__fieldMap.Keys())...)
	all = append(all, rtConvSlice[any, CDartObjectImpl](this.f__fieldMap.Values())...)
	return rtHashAllOf(all)
}

func (this *genericStateObj) TypeName() string {
	return "user defined type"
}

func (this *genericStateObj) Equal(other any) bool {
	if rtIs[GenericState](other) {
		var otherFields map[string]struct{} = rtSetOf[string](rtOrderedSetOf[string](other.(GenericState)._fieldMap().Keys()...).Items()...)
		for _, fieldName := range rtOrderedSetOf[string](this.f__fieldMap.Keys()...).Items() {
			if !rtEquals(this.f__fieldMap.Get(fieldName), other.(GenericState)._fieldMap().Get(fieldName)) {
				return false
			}
			rtSetRemove[string](otherFields, fieldName)
		}
		for fieldName := range otherFields {
			if !rtEquals(other.(GenericState)._fieldMap().Get(fieldName), this.f__fieldMap.Get(fieldName)) {
				return false
			}
		}
		return true
	}
	return false
}

func (this *genericStateObj) ConvertToString() StringState {
	return StringState_UNKNOWN_VALUE
}

func (this *genericStateObj) EqualEqual(typeSystem TypeSystemImpl, rightOperand InstanceState) BoolState {
	return this.self.IsIdentical(typeSystem, rightOperand)
}

func (this *genericStateObj) HasPrimitiveEquality(featureSet FeatureSet) bool {
	var type_ TypeImpl = this.f__object.Type()
	if rtIs[InterfaceTypeImpl](type_) {
		var isFromDartCoreObject func(element ExecutableElement) bool
		isFromDartCoreObject = func(element ExecutableElement) bool {
			var enclosing Element = func() Element {
				if _t148 := element; _t148 != nil {
					return _t148.EnclosingElement()
				}
				return nil
			}()
			return rtIs[ClassElement](enclosing) && enclosing.(ClassElement).IsDartCoreObject()
		}
		_ = isFromDartCoreObject
		var element InterfaceElementImpl = type_.(InterfaceTypeImpl).Element().(InterfaceElementImpl)
		var library LibraryElementImpl = element.Library().(LibraryElementImpl)
		var eqEq InternalMethodElement = rtAsNil[InternalMethodElement](type_.(InterfaceTypeImpl).LookUpMethod("==", library, true, false, false))
		if !isFromDartCoreObject(eqEq) {
			return false
		}
		if featureSet.IsEnabled(Feature_patterns) {
			var hash InternalGetterElement = rtAsNil[InternalGetterElement](type_.(InterfaceTypeImpl).LookUpGetter("hashCode", library, true, false, false))
			if !isFromDartCoreObject(hash) {
				return false
			}
		}
		return true
	} else {
		return false
	}
}

func (this *genericStateObj) IsIdentical(typeSystem TypeSystemImpl, rightOperand InstanceState) BoolState {
	return BoolState_from(rtEquals(this.self, rightOperand))
}

func (this *genericStateObj) String() string {
	var buffer *strings.Builder = &strings.Builder{}
	var fieldNames []string = rtCopy(this.f__fieldMap.Keys())
	rtSort(fieldNames, nil)
	var first bool = true
	for _, fieldName := range fieldNames {
		if first {
			first = false
		} else {
			buffer.WriteString("; ")
		}
		buffer.WriteString(fieldName)
		buffer.WriteString(" = ")
		buffer.WriteString(rtStr(this.f__fieldMap.Get(fieldName)))
	}
	return rtStr(buffer)
}

type InstanceState interface {
	Add(rightOperand InstanceState) InstanceState
	AssertBool(state InstanceState)
	AssertIntOrNull(state InstanceState)
	AssertNumOrNull(state InstanceState)
	AssertNumStringOrNull(state InstanceState)
	AssertString(state InstanceState)
	BitAnd(rightOperand InstanceState) IntState
	BitNot() IntState
	BitOr(rightOperand InstanceState) IntState
	BitXor(rightOperand InstanceState) IntState
	Concatenate(rightOperand InstanceState) StringState
	ConvertToBool() BoolState
	ConvertToString() StringState
	Divide(rightOperand InstanceState) NumState
	EqualEqual(typeSystem TypeSystemImpl, rightOperand InstanceState) BoolState
	GreaterThan(rightOperand InstanceState) BoolState
	GreaterThanOrEqual(rightOperand InstanceState) BoolState
	HasPrimitiveEquality(featureSet FeatureSet) bool
	IntegerDivide(rightOperand InstanceState) IntState
	IsIdentical(typeSystem TypeSystemImpl, rightOperand InstanceState) BoolState
	LazyAnd(rightOperandComputer func() InstanceState) BoolState
	LazyOr(rightOperandComputer func() InstanceState) BoolState
	LessThan(rightOperand InstanceState) BoolState
	LessThanOrEqual(rightOperand InstanceState) BoolState
	LogicalAnd(rightOperand InstanceState) BoolState
	LogicalNot() BoolState
	LogicalOr(rightOperand InstanceState) BoolState
	LogicalShiftRight(rightOperand InstanceState) IntState
	LogicalXor(rightOperand InstanceState) BoolState
	Minus(rightOperand InstanceState) NumState
	Negated() NumState
	Remainder(rightOperand InstanceState) NumState
	ShiftLeft(rightOperand InstanceState) IntState
	ShiftRight(rightOperand InstanceState) IntState
	StringLength() IntState
	Times(rightOperand InstanceState) NumState
	Fields() *rtOrderedMap[string, CDartObjectImpl]
	IsBool() bool
	IsBoolNumStringOrNull() bool
	IsInt() bool
	IsInvalid() bool
	IsNull() bool
	IsUnknown() bool
	TypeName() string
	Equal(other any) bool
	Hash() int
	is_InstanceState()
}
type instanceStateObj struct {
	self InstanceState
}

func (this *instanceStateObj) is_InstanceState()    {}
func (this *instanceStateObj) Equal(other any) bool { return any(this.self) == other }

func (this *instanceStateObj) Hash() int { return rtHash(any(this.self)) }

func init_InstanceState(this *instanceStateObj, self InstanceState) {
	this.self = self
}

func (this *instanceStateObj) Fields() *rtOrderedMap[string, CDartObjectImpl] {
	return nil
}

func (this *instanceStateObj) IsBool() bool {
	return false
}

func (this *instanceStateObj) IsBoolNumStringOrNull() bool {
	return false
}

func (this *instanceStateObj) IsInt() bool {
	return false
}

func (this *instanceStateObj) IsInvalid() bool {
	return false
}

func (this *instanceStateObj) IsNull() bool {
	return false
}

func (this *instanceStateObj) IsUnknown() bool {
	return false
}

func (this *instanceStateObj) Add(rightOperand InstanceState) InstanceState {
	if rtIs[StringState](this.self) && rtIs[StringState](rightOperand) {
		return this.self.Concatenate(rightOperand.(StringState))
	}
	this.self.AssertNumStringOrNull(this.self)
	this.self.AssertNumStringOrNull(rightOperand)
	panic(NewEvaluationException(ConstEvalThrowsException, false))
}

func (this *instanceStateObj) AssertBool(state InstanceState) {
	if !(rtIs[BoolState](state)) {
		panic(NewEvaluationException(ConstEvalTypeBool, false))
	}
}

func (this *instanceStateObj) AssertIntOrNull(state InstanceState) {
	if !(rtIs[IntState](state) || rtIs[NullState](state)) {
		panic(NewEvaluationException(ConstEvalTypeInt, false))
	}
}

func (this *instanceStateObj) AssertNumOrNull(state InstanceState) {
	if !(rtIs[NumState](state) || rtIs[NullState](state)) {
		panic(NewEvaluationException(ConstEvalTypeNum, false))
	}
}

func (this *instanceStateObj) AssertNumStringOrNull(state InstanceState) {
	if !(rtIs[NumState](state) || rtIs[StringState](state) || rtIs[NullState](state)) {
		panic(NewEvaluationException(ConstEvalTypeNumString, false))
	}
}

func (this *instanceStateObj) AssertString(state InstanceState) {
	if !(rtIs[StringState](state)) {
		panic(NewEvaluationException(ConstEvalTypeString, false))
	}
}

func (this *instanceStateObj) BitAnd(rightOperand InstanceState) IntState {
	this.self.AssertIntOrNull(this.self)
	this.self.AssertIntOrNull(rightOperand)
	panic(NewEvaluationException(ConstEvalThrowsException, false))
}

func (this *instanceStateObj) BitNot() IntState {
	this.self.AssertIntOrNull(this.self)
	panic(NewEvaluationException(ConstEvalThrowsException, false))
}

func (this *instanceStateObj) BitOr(rightOperand InstanceState) IntState {
	this.self.AssertIntOrNull(this.self)
	this.self.AssertIntOrNull(rightOperand)
	panic(NewEvaluationException(ConstEvalThrowsException, false))
}

func (this *instanceStateObj) BitXor(rightOperand InstanceState) IntState {
	this.self.AssertIntOrNull(this.self)
	this.self.AssertIntOrNull(rightOperand)
	panic(NewEvaluationException(ConstEvalThrowsException, false))
}

func (this *instanceStateObj) Concatenate(rightOperand InstanceState) StringState {
	this.self.AssertString(rightOperand)
	panic(NewEvaluationException(ConstEvalThrowsException, false))
}

func (this *instanceStateObj) ConvertToBool() BoolState {
	return BoolState_FALSE_STATE
}

func (this *instanceStateObj) Divide(rightOperand InstanceState) NumState {
	this.self.AssertNumOrNull(this.self)
	this.self.AssertNumOrNull(rightOperand)
	panic(NewEvaluationException(ConstEvalThrowsException, false))
}

func (this *instanceStateObj) GreaterThan(rightOperand InstanceState) BoolState {
	this.self.AssertNumOrNull(this.self)
	this.self.AssertNumOrNull(rightOperand)
	panic(NewEvaluationException(ConstEvalThrowsException, false))
}

func (this *instanceStateObj) GreaterThanOrEqual(rightOperand InstanceState) BoolState {
	this.self.AssertNumOrNull(this.self)
	this.self.AssertNumOrNull(rightOperand)
	panic(NewEvaluationException(ConstEvalThrowsException, false))
}

func (this *instanceStateObj) HasPrimitiveEquality(featureSet FeatureSet) bool {
	return false
}

func (this *instanceStateObj) IntegerDivide(rightOperand InstanceState) IntState {
	this.self.AssertNumOrNull(this.self)
	this.self.AssertNumOrNull(rightOperand)
	panic(NewEvaluationException(ConstEvalThrowsException, false))
}

func (this *instanceStateObj) LazyAnd(rightOperandComputer func() InstanceState) BoolState {
	this.self.AssertBool(this.self)
	if rtEquals(this.self.ConvertToBool(), BoolState_FALSE_STATE) {
		return this.self.(BoolState)
	}
	var rightOperand InstanceState = rightOperandComputer()
	this.self.AssertBool(rightOperand)
	return rightOperand.ConvertToBool()
}

func (this *instanceStateObj) LazyOr(rightOperandComputer func() InstanceState) BoolState {
	this.self.AssertBool(this.self)
	if rtEquals(this.self.ConvertToBool(), BoolState_TRUE_STATE) {
		return this.self.(BoolState)
	}
	var rightOperand InstanceState = rightOperandComputer()
	this.self.AssertBool(rightOperand)
	return rightOperand.ConvertToBool()
}

func (this *instanceStateObj) LessThan(rightOperand InstanceState) BoolState {
	this.self.AssertNumOrNull(this.self)
	this.self.AssertNumOrNull(rightOperand)
	panic(NewEvaluationException(ConstEvalThrowsException, false))
}

func (this *instanceStateObj) LessThanOrEqual(rightOperand InstanceState) BoolState {
	this.self.AssertNumOrNull(this.self)
	this.self.AssertNumOrNull(rightOperand)
	panic(NewEvaluationException(ConstEvalThrowsException, false))
}

func (this *instanceStateObj) LogicalAnd(rightOperand InstanceState) BoolState {
	this.self.AssertBool(this.self)
	this.self.AssertBool(rightOperand)
	var leftValue *bool = this.self.ConvertToBool().Value()
	var rightValue *bool = rightOperand.ConvertToBool().Value()
	if leftValue == nil || rightValue == nil {
		return BoolState_UNKNOWN_VALUE
	}
	return BoolState_from(rtAnd((*leftValue), (*rightValue)))
}

func (this *instanceStateObj) LogicalNot() BoolState {
	this.self.AssertBool(this.self)
	return BoolState_TRUE_STATE
}

func (this *instanceStateObj) LogicalOr(rightOperand InstanceState) BoolState {
	this.self.AssertBool(this.self)
	this.self.AssertBool(rightOperand)
	var leftValue *bool = this.self.ConvertToBool().Value()
	var rightValue *bool = rightOperand.ConvertToBool().Value()
	if leftValue == nil || rightValue == nil {
		return BoolState_UNKNOWN_VALUE
	}
	return BoolState_from(rtOr((*leftValue), (*rightValue)))
}

func (this *instanceStateObj) LogicalShiftRight(rightOperand InstanceState) IntState {
	this.self.AssertIntOrNull(this.self)
	this.self.AssertIntOrNull(rightOperand)
	panic(NewEvaluationException(ConstEvalThrowsException, false))
}

func (this *instanceStateObj) LogicalXor(rightOperand InstanceState) BoolState {
	this.self.AssertBool(this.self)
	this.self.AssertBool(rightOperand)
	var leftValue *bool = this.self.ConvertToBool().Value()
	var rightValue *bool = rightOperand.ConvertToBool().Value()
	if leftValue == nil || rightValue == nil {
		return BoolState_UNKNOWN_VALUE
	}
	return BoolState_from(rtXor((*leftValue), (*rightValue)))
}

func (this *instanceStateObj) Minus(rightOperand InstanceState) NumState {
	this.self.AssertNumOrNull(this.self)
	this.self.AssertNumOrNull(rightOperand)
	panic(NewEvaluationException(ConstEvalThrowsException, false))
}

func (this *instanceStateObj) Negated() NumState {
	this.self.AssertNumOrNull(this.self)
	panic(NewEvaluationException(ConstEvalThrowsException, false))
}

func (this *instanceStateObj) Remainder(rightOperand InstanceState) NumState {
	this.self.AssertNumOrNull(this.self)
	this.self.AssertNumOrNull(rightOperand)
	panic(NewEvaluationException(ConstEvalThrowsException, false))
}

func (this *instanceStateObj) ShiftLeft(rightOperand InstanceState) IntState {
	this.self.AssertIntOrNull(this.self)
	this.self.AssertIntOrNull(rightOperand)
	panic(NewEvaluationException(ConstEvalThrowsException, false))
}

func (this *instanceStateObj) ShiftRight(rightOperand InstanceState) IntState {
	this.self.AssertIntOrNull(this.self)
	this.self.AssertIntOrNull(rightOperand)
	panic(NewEvaluationException(ConstEvalThrowsException, false))
}

func (this *instanceStateObj) StringLength() IntState {
	this.self.AssertString(this.self)
	panic(NewEvaluationException(ConstEvalThrowsException, false))
}

func (this *instanceStateObj) Times(rightOperand InstanceState) NumState {
	this.self.AssertNumOrNull(this.self)
	this.self.AssertNumOrNull(rightOperand)
	panic(NewEvaluationException(ConstEvalThrowsException, false))
}

type IntState interface {
	NumState
	Equal(other any) bool
	String() string
	Value() *int
	Hash() int
	is_IntState()
}
type intStateObj struct {
	numStateObj
	self    IntState
	f_value *int
}

func (this *intStateObj) is_IntState()      {}
func (this *intStateObj) is_NumState()      {}
func (this *intStateObj) is_InstanceState() {}
func (this *intStateObj) Value() *int       { return this.f_value }
func init_IntState(this *intStateObj, self IntState, value *int) {
	this.self = self
	this.f_value = value
	init_NumState(&this.numStateObj, self)
}

func NewIntState(value *int) IntState {
	o := &intStateObj{}
	init_IntState(o, o, value)
	return o
}

var IntState_UNKNOWN_VALUE IntState = NewIntState(nil)

func (this *intStateObj) Hash() int {
	return func() int {
		if this.f_value == nil {
			return 0
		}
		return rtHash(this.f_value)
	}()
}

func (this *intStateObj) IsInt() bool {
	return true
}

func (this *intStateObj) IsUnknown() bool {
	return this.f_value == nil
}

func (this *intStateObj) TypeName() string {
	return "int"
}

func (this *intStateObj) Equal(other any) bool {
	return rtIs[IntState](other) && (rtPtrEqP(this.f_value, other.(IntState).Value()))
}

func (this *intStateObj) Add(rightOperand InstanceState) InstanceState {
	this.self.AssertNumOrNull(rightOperand)
	if this.f_value == nil {
		if rtIs[DoubleState](rightOperand) {
			return DoubleState_UNKNOWN_VALUE
		}
		return IntState_UNKNOWN_VALUE
	}
	if rtIs[IntState](rightOperand) {
		var rightValue *int = rightOperand.(IntState).Value()
		if rightValue == nil {
			return IntState_UNKNOWN_VALUE
		}
		return NewIntState(rtPtr((*this.f_value) + (*rightValue)))
	} else if rtIs[DoubleState](rightOperand) {
		var rightValue *float64 = rightOperand.(DoubleState).Value()
		if rightValue == nil {
			return DoubleState_UNKNOWN_VALUE
		}
		return NewDoubleState(rtPtr(float64((*this.f_value)) + (*rightValue)))
	}
	panic(NewEvaluationException(ConstEvalThrowsException, false))
}

func (this *intStateObj) BitAnd(rightOperand InstanceState) IntState {
	this.self.AssertIntOrNull(rightOperand)
	if this.f_value == nil {
		return IntState_UNKNOWN_VALUE
	}
	if rtIs[IntState](rightOperand) {
		var rightValue *int = rightOperand.(IntState).Value()
		if rightValue == nil {
			return IntState_UNKNOWN_VALUE
		}
		return NewIntState(rtPtr((*this.f_value) & (*rightValue)))
	}
	panic(NewEvaluationException(ConstEvalThrowsException, false))
}

func (this *intStateObj) BitNot() IntState {
	if this.f_value == nil {
		return IntState_UNKNOWN_VALUE
	}
	return NewIntState(rtPtr(^(*this.f_value)))
}

func (this *intStateObj) BitOr(rightOperand InstanceState) IntState {
	this.self.AssertIntOrNull(rightOperand)
	if this.f_value == nil {
		return IntState_UNKNOWN_VALUE
	}
	if rtIs[IntState](rightOperand) {
		var rightValue *int = rightOperand.(IntState).Value()
		if rightValue == nil {
			return IntState_UNKNOWN_VALUE
		}
		return NewIntState(rtPtr((*this.f_value) | (*rightValue)))
	}
	panic(NewEvaluationException(ConstEvalThrowsException, false))
}

func (this *intStateObj) BitXor(rightOperand InstanceState) IntState {
	this.self.AssertIntOrNull(rightOperand)
	if this.f_value == nil {
		return IntState_UNKNOWN_VALUE
	}
	if rtIs[IntState](rightOperand) {
		var rightValue *int = rightOperand.(IntState).Value()
		if rightValue == nil {
			return IntState_UNKNOWN_VALUE
		}
		return NewIntState(rtPtr((*this.f_value) ^ (*rightValue)))
	}
	panic(NewEvaluationException(ConstEvalThrowsException, false))
}

func (this *intStateObj) ConvertToString() StringState {
	if this.f_value == nil {
		return StringState_UNKNOWN_VALUE
	}
	return NewStringState(rtPtr(rtStr(this.f_value)))
}

func (this *intStateObj) Divide(rightOperand InstanceState) NumState {
	this.self.AssertNumOrNull(rightOperand)
	if this.f_value == nil {
		return DoubleState_UNKNOWN_VALUE
	}
	if rtIs[IntState](rightOperand) {
		var rightValue *int = rightOperand.(IntState).Value()
		if rightValue == nil {
			return DoubleState_UNKNOWN_VALUE
		} else {
			return NewDoubleState(rtPtr(float64((*this.f_value)) / float64((*rightValue))))
		}
	} else if rtIs[DoubleState](rightOperand) {
		var rightValue *float64 = rightOperand.(DoubleState).Value()
		if rightValue == nil {
			return DoubleState_UNKNOWN_VALUE
		}
		return NewDoubleState(rtPtr(float64((*this.f_value)) / (*rightValue)))
	}
	panic(NewEvaluationException(ConstEvalThrowsException, false))
}

func (this *intStateObj) GreaterThan(rightOperand InstanceState) BoolState {
	this.self.AssertNumOrNull(rightOperand)
	if this.f_value == nil {
		return BoolState_UNKNOWN_VALUE
	}
	if rtIs[IntState](rightOperand) {
		var rightValue *int = rightOperand.(IntState).Value()
		if rightValue == nil {
			return BoolState_UNKNOWN_VALUE
		}
		return BoolState_from(rtCompare((*this.f_value), (*rightValue)) > 0)
	} else if rtIs[DoubleState](rightOperand) {
		var rightValue *float64 = rightOperand.(DoubleState).Value()
		if rightValue == nil {
			return BoolState_UNKNOWN_VALUE
		}
		return BoolState_from(float64((*this.f_value)) > (*rightValue))
	}
	panic(NewEvaluationException(ConstEvalThrowsException, false))
}

func (this *intStateObj) GreaterThanOrEqual(rightOperand InstanceState) BoolState {
	this.self.AssertNumOrNull(rightOperand)
	if this.f_value == nil {
		return BoolState_UNKNOWN_VALUE
	}
	if rtIs[IntState](rightOperand) {
		var rightValue *int = rightOperand.(IntState).Value()
		if rightValue == nil {
			return BoolState_UNKNOWN_VALUE
		}
		return BoolState_from(rtCompare((*this.f_value), (*rightValue)) >= 0)
	} else if rtIs[DoubleState](rightOperand) {
		var rightValue *float64 = rightOperand.(DoubleState).Value()
		if rightValue == nil {
			return BoolState_UNKNOWN_VALUE
		}
		return BoolState_from(float64((*this.f_value)) >= (*rightValue))
	}
	panic(NewEvaluationException(ConstEvalThrowsException, false))
}

func (this *intStateObj) HasPrimitiveEquality(featureSet FeatureSet) bool {
	return true
}

func (this *intStateObj) IntegerDivide(rightOperand InstanceState) IntState {
	this.self.AssertNumOrNull(rightOperand)
	if this.f_value == nil {
		return IntState_UNKNOWN_VALUE
	}
	if rtIs[IntState](rightOperand) {
		var rightValue *int = rightOperand.(IntState).Value()
		if rightValue == nil {
			return IntState_UNKNOWN_VALUE
		} else if (*rightValue) == 0 {
			panic(NewEvaluationException(ConstEvalThrowsIdbze, true))
		}
		return NewIntState(rtPtr((*this.f_value) / (*rightValue)))
	} else if rtIs[DoubleState](rightOperand) {
		var rightValue *float64 = rightOperand.(DoubleState).Value()
		if rightValue == nil {
			return IntState_UNKNOWN_VALUE
		}
		var result float64 = float64((*this.f_value)) / (*rightValue)
		if isFinite(result) {
			return NewIntState(rtPtr(int(result)))
		}
	}
	panic(NewEvaluationException(ConstEvalThrowsException, false))
}

func (this *intStateObj) IsIdentical(typeSystem TypeSystemImpl, rightOperand InstanceState) BoolState {
	if this.f_value == nil {
		return BoolState_UNKNOWN_VALUE
	}
	if rtIs[IntState](rightOperand) {
		var rightValue *int = rightOperand.(IntState).Value()
		if rightValue == nil {
			return BoolState_UNKNOWN_VALUE
		}
		return BoolState_from(rtPtrEq(this.f_value, (*rightValue)))
	} else if rtIs[DoubleState](rightOperand) {
		var rightValue *float64 = rightOperand.(DoubleState).Value()
		if rightValue == nil {
			return BoolState_UNKNOWN_VALUE
		}
		return BoolState_from((*rightValue) == float64((*this.f_value)))
	}
	return BoolState_FALSE_STATE
}

func (this *intStateObj) LessThan(rightOperand InstanceState) BoolState {
	this.self.AssertNumOrNull(rightOperand)
	if this.f_value == nil {
		return BoolState_UNKNOWN_VALUE
	}
	if rtIs[IntState](rightOperand) {
		var rightValue *int = rightOperand.(IntState).Value()
		if rightValue == nil {
			return BoolState_UNKNOWN_VALUE
		}
		return BoolState_from(rtCompare((*this.f_value), (*rightValue)) < 0)
	} else if rtIs[DoubleState](rightOperand) {
		var rightValue *float64 = rightOperand.(DoubleState).Value()
		if rightValue == nil {
			return BoolState_UNKNOWN_VALUE
		}
		return BoolState_from(float64((*this.f_value)) < (*rightValue))
	}
	panic(NewEvaluationException(ConstEvalThrowsException, false))
}

func (this *intStateObj) LessThanOrEqual(rightOperand InstanceState) BoolState {
	this.self.AssertNumOrNull(rightOperand)
	if this.f_value == nil {
		return BoolState_UNKNOWN_VALUE
	}
	if rtIs[IntState](rightOperand) {
		var rightValue *int = rightOperand.(IntState).Value()
		if rightValue == nil {
			return BoolState_UNKNOWN_VALUE
		}
		return BoolState_from(rtCompare((*this.f_value), (*rightValue)) <= 0)
	} else if rtIs[DoubleState](rightOperand) {
		var rightValue *float64 = rightOperand.(DoubleState).Value()
		if rightValue == nil {
			return BoolState_UNKNOWN_VALUE
		}
		return BoolState_from(float64((*this.f_value)) <= (*rightValue))
	}
	panic(NewEvaluationException(ConstEvalThrowsException, false))
}

func (this *intStateObj) LogicalShiftRight(rightOperand InstanceState) IntState {
	this.self.AssertIntOrNull(rightOperand)
	if this.f_value == nil {
		return IntState_UNKNOWN_VALUE
	}
	if rtIs[IntState](rightOperand) {
		var rightValue *int = rightOperand.(IntState).Value()
		if rightValue == nil {
			return IntState_UNKNOWN_VALUE
		} else if (*rightValue) >= 64 {
			return NewIntState(rtPtr(0))
		} else if (*rightValue) >= 0 {
			return NewIntState(rtPtr(((*this.f_value) >> (*rightValue)) & ((1 << (64 - (*rightValue))) - 1)))
		}
	}
	panic(NewEvaluationException(ConstEvalThrowsException, false))
}

func (this *intStateObj) Minus(rightOperand InstanceState) NumState {
	this.self.AssertNumOrNull(rightOperand)
	if this.f_value == nil {
		if rtIs[DoubleState](rightOperand) {
			return DoubleState_UNKNOWN_VALUE
		}
		return IntState_UNKNOWN_VALUE
	}
	if rtIs[IntState](rightOperand) {
		var rightValue *int = rightOperand.(IntState).Value()
		if rightValue == nil {
			return IntState_UNKNOWN_VALUE
		}
		return NewIntState(rtPtr((*this.f_value) - (*rightValue)))
	} else if rtIs[DoubleState](rightOperand) {
		var rightValue *float64 = rightOperand.(DoubleState).Value()
		if rightValue == nil {
			return DoubleState_UNKNOWN_VALUE
		}
		return NewDoubleState(rtPtr(float64((*this.f_value)) - (*rightValue)))
	}
	panic(NewEvaluationException(ConstEvalThrowsException, false))
}

func (this *intStateObj) Negated() NumState {
	if this.f_value == nil {
		return IntState_UNKNOWN_VALUE
	}
	return NewIntState(rtPtr(-(*this.f_value)))
}

func (this *intStateObj) Remainder(rightOperand InstanceState) NumState {
	this.self.AssertNumOrNull(rightOperand)
	if this.f_value == nil {
		if rtIs[DoubleState](rightOperand) {
			return DoubleState_UNKNOWN_VALUE
		}
		return IntState_UNKNOWN_VALUE
	}
	if rtIs[IntState](rightOperand) {
		var rightValue *int = rightOperand.(IntState).Value()
		if rightValue == nil {
			return IntState_UNKNOWN_VALUE
		}
		if (*rightValue) != 0 {
			return NewIntState(rtPtr(rtMod((*this.f_value), (*rightValue))))
		}
	} else if rtIs[DoubleState](rightOperand) {
		var rightValue *float64 = rightOperand.(DoubleState).Value()
		if rightValue == nil {
			return DoubleState_UNKNOWN_VALUE
		}
		return NewDoubleState(rtPtr(math.Mod(float64((*this.f_value)), (*rightValue))))
	}
	panic(NewEvaluationException(ConstEvalThrowsException, false))
}

func (this *intStateObj) ShiftLeft(rightOperand InstanceState) IntState {
	this.self.AssertIntOrNull(rightOperand)
	if this.f_value == nil {
		return IntState_UNKNOWN_VALUE
	}
	if rtIs[IntState](rightOperand) {
		var rightValue *int = rightOperand.(IntState).Value()
		if rightValue == nil {
			return IntState_UNKNOWN_VALUE
		} else if intBitLength(*rightValue) > 31 {
			return IntState_UNKNOWN_VALUE
		}
		if (*rightValue) >= 0 {
			return NewIntState(rtPtr((*this.f_value) << (*rightValue)))
		}
	}
	panic(NewEvaluationException(ConstEvalThrowsException, false))
}

func (this *intStateObj) ShiftRight(rightOperand InstanceState) IntState {
	this.self.AssertIntOrNull(rightOperand)
	if this.f_value == nil {
		return IntState_UNKNOWN_VALUE
	}
	if rtIs[IntState](rightOperand) {
		var rightValue *int = rightOperand.(IntState).Value()
		if rightValue == nil {
			return IntState_UNKNOWN_VALUE
		} else if intBitLength(*rightValue) > 31 {
			return IntState_UNKNOWN_VALUE
		}
		if (*rightValue) >= 0 {
			return NewIntState(rtPtr((*this.f_value) >> (*rightValue)))
		}
	}
	panic(NewEvaluationException(ConstEvalThrowsException, false))
}

func (this *intStateObj) Times(rightOperand InstanceState) NumState {
	this.self.AssertNumOrNull(rightOperand)
	if this.f_value == nil {
		if rtIs[DoubleState](rightOperand) {
			return DoubleState_UNKNOWN_VALUE
		}
		return IntState_UNKNOWN_VALUE
	}
	if rtIs[IntState](rightOperand) {
		var rightValue *int = rightOperand.(IntState).Value()
		if rightValue == nil {
			return IntState_UNKNOWN_VALUE
		}
		return NewIntState(rtPtr((*this.f_value) * (*rightValue)))
	} else if rtIs[DoubleState](rightOperand) {
		var rightValue *float64 = rightOperand.(DoubleState).Value()
		if rightValue == nil {
			return DoubleState_UNKNOWN_VALUE
		}
		return NewDoubleState(rtPtr(float64((*this.f_value)) * (*rightValue)))
	}
	panic(NewEvaluationException(ConstEvalThrowsException, false))
}

func (this *intStateObj) String() string {
	return func() string {
		if this.f_value == nil {
			return "-unknown-"
		}
		return rtStr(this.f_value)
	}()
}

type CInvalidConstant interface {
	Constant
	Offset() int
	Length() int
	LocatableDiagnostic() LocatableDiagnostic
	AvoidReporting() bool
	IsRuntimeException() bool
	IsUnresolved() bool
	SetLocatableDiagnostic(v LocatableDiagnostic)
	SetAvoidReporting(v bool)
	is_InvalidConstant()
}
type invalidConstantObj struct {
	self                  CInvalidConstant
	f_offset              int
	f_length              int
	f_locatableDiagnostic atomic.Pointer[LocatableDiagnostic]
	f_avoidReporting      atomic.Bool
	f_isRuntimeException  bool
	f_isUnresolved        bool
}

func (this *invalidConstantObj) is_InvalidConstant() {}
func (this *invalidConstantObj) is_Constant()        {}
func (this *invalidConstantObj) Offset() int         { return this.f_offset }
func (this *invalidConstantObj) Length() int         { return this.f_length }
func (this *invalidConstantObj) LocatableDiagnostic() LocatableDiagnostic {
	return *this.f_locatableDiagnostic.Load()
}
func (this *invalidConstantObj) SetLocatableDiagnostic(v LocatableDiagnostic) {
	rtAssertMutable(this.self)
	this.f_locatableDiagnostic.Store(&v)
}
func (this *invalidConstantObj) AvoidReporting() bool { return this.f_avoidReporting.Load() }
func (this *invalidConstantObj) SetAvoidReporting(v bool) {
	rtAssertMutable(this.self)
	this.f_avoidReporting.Store(v)
}
func (this *invalidConstantObj) IsRuntimeException() bool { return this.f_isRuntimeException }
func (this *invalidConstantObj) IsUnresolved() bool       { return this.f_isUnresolved }
func NewInvalidConstant_copyWithEntity(entity SyntacticEntity, other CInvalidConstant) CInvalidConstant {
	return NewInvalidConstant_forEntity(other.AvoidReporting(), entity, other.IsRuntimeException(), other.IsUnresolved(), other.LocatableDiagnostic())
}

func init_InvalidConstant_forElement(this *invalidConstantObj, self CInvalidConstant, avoidReporting bool, element Element, isRuntimeException bool, isUnresolved bool, locatableDiagnostic LocatableDiagnostic) {
	this.self = self
	init_InvalidConstant_(this, self, avoidReporting, isRuntimeException, isUnresolved, len((*element.Name())), locatableDiagnostic, func() int {
		if _v149 := element.FirstFragment().NameOffset(); _v149 != nil {
			return *_v149
		}
		return -1
	}())
}

func NewInvalidConstant_forElement(avoidReporting bool, element Element, isRuntimeException bool, isUnresolved bool, locatableDiagnostic LocatableDiagnostic) CInvalidConstant {
	o := &invalidConstantObj{}
	init_InvalidConstant_forElement(o, o, avoidReporting, element, isRuntimeException, isUnresolved, locatableDiagnostic)
	return o
}

func init_InvalidConstant_forEntity(this *invalidConstantObj, self CInvalidConstant, avoidReporting bool, entity SyntacticEntity, isRuntimeException bool, isUnresolved bool, locatableDiagnostic LocatableDiagnostic) {
	this.self = self
	init_InvalidConstant_(this, self, avoidReporting, isRuntimeException, isUnresolved, entityLength(entity), locatableDiagnostic, entityOffset(entity))
}

func NewInvalidConstant_forEntity(avoidReporting bool, entity SyntacticEntity, isRuntimeException bool, isUnresolved bool, locatableDiagnostic LocatableDiagnostic) CInvalidConstant {
	o := &invalidConstantObj{}
	init_InvalidConstant_forEntity(o, o, avoidReporting, entity, isRuntimeException, isUnresolved, locatableDiagnostic)
	return o
}

func NewInvalidConstant_genericError(isUnresolved bool, node ASTAstNode) CInvalidConstant {
	parent := node.Parent()
	older := sdkver.Before(3, 14, 0)
	if named, ok := parent.(NamedArgument); ok && !older {
		parent = named.Parent()
	}
	if arguments, ok := parent.(ArgumentList); ok {
		if _, ok := arguments.Parent().(ASTAnnotation); ok && !older {
			return NewInvalidConstant_forEntity(false, node, false, isUnresolved, ConstWithNonConstantArgument)
		}
		if invocation, ok := arguments.Parent().(InstanceCreationExpression); ok && invocation.IsConst() {
			return NewInvalidConstant_forEntity(false, node, false, isUnresolved, ConstWithNonConstantArgument)
		}
	}

	return NewInvalidConstant_forEntity(false, node, false, isUnresolved, DiagInvalidConstant)
}

func init_InvalidConstant_(this *invalidConstantObj, self CInvalidConstant, avoidReporting bool, isRuntimeException bool, isUnresolved bool, length int, locatableDiagnostic LocatableDiagnostic, offset int) {
	this.self = self
	this.f_avoidReporting.Store(avoidReporting)
	this.f_isRuntimeException = isRuntimeException
	this.f_isUnresolved = isUnresolved
	this.f_length = length
	this.f_locatableDiagnostic.Store(&locatableDiagnostic)
	this.f_offset = offset
}

func NewInvalidConstant_(avoidReporting bool, isRuntimeException bool, isUnresolved bool, length int, locatableDiagnostic LocatableDiagnostic, offset int) CInvalidConstant {
	o := &invalidConstantObj{}
	init_InvalidConstant_(o, o, avoidReporting, isRuntimeException, isUnresolved, length, locatableDiagnostic, offset)
	return o
}

type ListState interface {
	InstanceState
	Equal(other any) bool
	String() string
	ElementType() TypeImpl
	Elements() []CDartObjectImpl
	Hash() int
	SetElements(v []CDartObjectImpl)
	is_ListState()
}
type listStateObj struct {
	instanceStateObj
	self          ListState
	f_elementType TypeImpl
	f_elements    []CDartObjectImpl
	f_isUnknown   bool
	f_hashCode    int
}

func (this *listStateObj) is_ListState()               {}
func (this *listStateObj) is_InstanceState()           {}
func (this *listStateObj) ElementType() TypeImpl       { return this.f_elementType }
func (this *listStateObj) Elements() []CDartObjectImpl { return this.f_elements }
func (this *listStateObj) SetElements(v []CDartObjectImpl) {
	rtAssertMutable(this.self)
	this.f_elements = v
}
func (this *listStateObj) IsUnknown() bool { return this.f_isUnknown }
func (this *listStateObj) Hash() int       { return this.f_hashCode }
func init_ListState(this *listStateObj, self ListState, elementType TypeImpl, elements []CDartObjectImpl, isUnknown bool) {
	this.self = self
	this.f_elements = elements
	this.f_isUnknown = isUnknown
	this.f_elementType = elementType.ExtensionTypeErasure().(TypeImpl)
	init_InstanceState(&this.instanceStateObj, self)
	this.f_hashCode = rtHashAllOf(this.f_elements)
}

func NewListState(elementType TypeImpl, elements []CDartObjectImpl, isUnknown bool) ListState {
	o := &listStateObj{}
	init_ListState(o, o, elementType, elements, isUnknown)
	return o
}

func NewListState_unknown(elementType TypeImpl) ListState {
	return NewListState(elementType, []CDartObjectImpl{}, true)
}

func (this *listStateObj) TypeName() string {
	return "List"
}

func (this *listStateObj) Equal(other any) bool {
	if rtIs[ListState](other) {
		var otherElements []CDartObjectImpl = other.(ListState).Elements()
		var count int = len(this.f_elements)
		if len(otherElements) != count {
			return false
		} else if count == 0 {
			return true
		}
		for i := 0; i < count; i++ {
			if !rtEquals(this.f_elements[i], otherElements[i]) {
				return false
			}
		}
		return true
	}
	return false
}

func (this *listStateObj) ConvertToString() StringState {
	return StringState_UNKNOWN_VALUE
}

func (this *listStateObj) EqualEqual(typeSystem TypeSystemImpl, rightOperand InstanceState) BoolState {
	return this.self.IsIdentical(typeSystem, rightOperand)
}

func (this *listStateObj) HasPrimitiveEquality(featureSet FeatureSet) bool {
	return true
}

func (this *listStateObj) IsIdentical(typeSystem TypeSystemImpl, rightOperand InstanceState) BoolState {
	if this.f_isUnknown || rightOperand.IsUnknown() {
		return BoolState_UNKNOWN_VALUE
	}
	if !(rtIs[ListState](rightOperand)) {
		return BoolState_FALSE_STATE
	}
	return BoolState_from(typeSystem.Normalize(this.f_elementType) == typeSystem.Normalize(rightOperand.(ListState).ElementType()) && rtEquals(this.self, rightOperand.(ListState)))
}

func (this *listStateObj) String() string {
	var buffer *strings.Builder = &strings.Builder{}
	buffer.WriteString("[")
	var first bool = true
	for _, element := range this.f_elements {
		if first {
			first = false
		} else {
			buffer.WriteString(", ")
		}
		buffer.WriteString(rtStr(element))
	}
	buffer.WriteString("]")
	return rtStr(buffer)
}

type MapState interface {
	InstanceState
	Equal(other any) bool
	String() string
	_keyType() TypeImpl
	_valueType() TypeImpl
	Entries() *rtHashMap[CDartObjectImpl, CDartObjectImpl]
	_isUnknown() bool
	Hash() int
	SetEntries(v *rtHashMap[CDartObjectImpl, CDartObjectImpl])
	is_MapState()
}
type mapStateObj struct {
	instanceStateObj
	self         MapState
	f__keyType   TypeImpl
	f__valueType TypeImpl
	f_entries    *rtHashMap[CDartObjectImpl, CDartObjectImpl]
	f__isUnknown bool
	f_hashCode   int
}

func (this *mapStateObj) is_MapState()         {}
func (this *mapStateObj) is_InstanceState()    {}
func (this *mapStateObj) _keyType() TypeImpl   { return this.f__keyType }
func (this *mapStateObj) _valueType() TypeImpl { return this.f__valueType }
func (this *mapStateObj) Entries() *rtHashMap[CDartObjectImpl, CDartObjectImpl] {
	return this.f_entries
}
func (this *mapStateObj) SetEntries(v *rtHashMap[CDartObjectImpl, CDartObjectImpl]) {
	rtAssertMutable(this.self)
	this.f_entries = v
}
func (this *mapStateObj) _isUnknown() bool { return this.f__isUnknown }
func (this *mapStateObj) Hash() int        { return this.f_hashCode }
func init_MapState(this *mapStateObj, self MapState, entries *rtHashMap[CDartObjectImpl, CDartObjectImpl], isUnknown bool, keyType TypeImpl, valueType TypeImpl) {
	this.self = self
	this.f_entries = entries
	this.f__keyType = keyType.ExtensionTypeErasure().(TypeImpl)
	this.f__valueType = valueType.ExtensionTypeErasure().(TypeImpl)
	this.f__isUnknown = isUnknown
	init_InstanceState(&this.instanceStateObj, self)
	this.f_hashCode = rtHashAllOf(func() []any {
		var _l151 []any
		_l151 = append(_l151, rtConvSlice[any, CDartObjectImpl](this.f_entries.Keys())...)
		_l151 = append(_l151, rtConvSlice[any, CDartObjectImpl](this.f_entries.Values())...)
		return _l151
	}())
}

func NewMapState(entries *rtHashMap[CDartObjectImpl, CDartObjectImpl], isUnknown bool, keyType TypeImpl, valueType TypeImpl) MapState {
	o := &mapStateObj{}
	init_MapState(o, o, entries, isUnknown, keyType, valueType)
	return o
}

func NewMapState_unknown(keyType TypeImpl, valueType TypeImpl) MapState {
	return NewMapState(rtNewHashMap[CDartObjectImpl, CDartObjectImpl](), true, keyType, valueType)
}

func (this *mapStateObj) IsUnknown() bool {
	return this.f__isUnknown
}

func (this *mapStateObj) TypeName() string {
	return "Map"
}

func (this *mapStateObj) Equal(other any) bool {
	if rtIs[MapState](other) {
		var otherElements *rtHashMap[CDartObjectImpl, CDartObjectImpl] = other.(MapState).Entries()
		var count int = this.f_entries.Len()
		if otherElements.Len() != count {
			return false
		} else if count == 0 {
			return true
		}
		for _, key := range this.f_entries.Keys() {
			var value CDartObjectImpl = this.f_entries.Get(key)
			var otherValue CDartObjectImpl = otherElements.Get(key)
			if !rtEquals(value, otherValue) {
				return false
			}
		}
		return true
	}
	return false
}

func (this *mapStateObj) ConvertToString() StringState {
	return StringState_UNKNOWN_VALUE
}

func (this *mapStateObj) EqualEqual(typeSystem TypeSystemImpl, rightOperand InstanceState) BoolState {
	return this.self.IsIdentical(typeSystem, rightOperand)
}

func (this *mapStateObj) HasPrimitiveEquality(featureSet FeatureSet) bool {
	return true
}

func (this *mapStateObj) IsIdentical(typeSystem TypeSystemImpl, rightOperand InstanceState) BoolState {
	if this.self.IsUnknown() || rightOperand.IsUnknown() {
		return BoolState_UNKNOWN_VALUE
	}
	if !(rtIs[MapState](rightOperand)) {
		return BoolState_FALSE_STATE
	}
	return BoolState_from(typeSystem.Normalize(this.f__keyType) == typeSystem.Normalize(rightOperand.(MapState)._keyType()) && typeSystem.Normalize(this.f__valueType) == typeSystem.Normalize(rightOperand.(MapState)._valueType()) && rtEquals(this.self, rightOperand.(MapState)))
}

func (this *mapStateObj) String() string {
	var buffer *strings.Builder = &strings.Builder{}
	buffer.WriteString("{")
	var first bool = true
	this.f_entries.ForEach(func(key CDartObjectImpl, value CDartObjectImpl) {
		if first {
			first = false
		} else {
			buffer.WriteString(", ")
		}
		buffer.WriteString(rtStr(key))
		buffer.WriteString(" = ")
		buffer.WriteString(rtStr(value))
	})
	buffer.WriteString("}")
	return rtStr(buffer)
}

type NullState interface {
	InstanceState
	Equal(other any) bool
	String() string
	Hash() int
	is_NullState()
}
type nullStateObj struct {
	instanceStateObj
	self        NullState
	f_isInvalid bool
}

func (this *nullStateObj) is_NullState()     {}
func (this *nullStateObj) is_InstanceState() {}
func (this *nullStateObj) IsInvalid() bool   { return this.f_isInvalid }
func init_NullState(this *nullStateObj, self NullState, isInvalid bool) {
	this.self = self
	this.f_isInvalid = isInvalid
	init_InstanceState(&this.instanceStateObj, self)
}

func NewNullState(isInvalid bool) NullState {
	o := &nullStateObj{}
	init_NullState(o, o, isInvalid)
	return o
}

var NullState_NULL_STATE NullState = NewNullState(false)

func (this *nullStateObj) Hash() int {
	return 0
}

func (this *nullStateObj) IsBoolNumStringOrNull() bool {
	return true
}

func (this *nullStateObj) IsNull() bool {
	return true
}

func (this *nullStateObj) TypeName() string {
	return "Null"
}

func (this *nullStateObj) Equal(other any) bool {
	return rtIs[NullState](other)
}

func (this *nullStateObj) ConvertToBool() BoolState {
	panic(NewEvaluationException(ConstEvalThrowsException, false))
}

func (this *nullStateObj) ConvertToString() StringState {
	return NewStringState(rtPtr("null"))
}

func (this *nullStateObj) EqualEqual(typeSystem TypeSystemImpl, rightOperand InstanceState) BoolState {
	return this.self.IsIdentical(typeSystem, rightOperand)
}

func (this *nullStateObj) HasPrimitiveEquality(featureSet FeatureSet) bool {
	return true
}

func (this *nullStateObj) IsIdentical(typeSystem TypeSystemImpl, rightOperand InstanceState) BoolState {
	return BoolState_from(rtIs[NullState](rightOperand))
}

func (this *nullStateObj) LogicalNot() BoolState {
	panic(NewEvaluationException(ConstEvalThrowsException, false))
}

func (this *nullStateObj) String() string {
	return "null"
}

type NumState interface {
	InstanceState
	Equal(other any) bool
	Hash() int
	is_NumState()
}
type numStateObj struct {
	instanceStateObj
	self NumState
}

func (this *numStateObj) is_NumState()         {}
func (this *numStateObj) is_InstanceState()    {}
func (this *numStateObj) Equal(other any) bool { return any(this.self) == other }

func (this *numStateObj) Hash() int { return rtHash(any(this.self)) }

func init_NumState(this *numStateObj, self NumState) {
	this.self = self
	init_InstanceState(&this.instanceStateObj, self)
}

func (this *numStateObj) IsBoolNumStringOrNull() bool {
	return true
}

func (this *numStateObj) EqualEqual(typeSystem TypeSystemImpl, rightOperand InstanceState) BoolState {
	return this.self.IsIdentical(typeSystem, rightOperand)
}

type RecordState interface {
	InstanceState
	Equal(other any) bool
	GetField(name string) DartObject
	String() string
	PositionalFields() []CDartObjectImpl
	NamedFields() *rtOrderedMap[string, CDartObjectImpl]
	Hash() int
	SetPositionalFields(v []CDartObjectImpl)
	SetNamedFields(v *rtOrderedMap[string, CDartObjectImpl])
	is_RecordState()
}
type recordStateObj struct {
	instanceStateObj
	self               RecordState
	f_positionalFields []CDartObjectImpl
	f_namedFields      *rtOrderedMap[string, CDartObjectImpl]
	f_hashCode         int
}

func (this *recordStateObj) is_RecordState()                     {}
func (this *recordStateObj) is_InstanceState()                   {}
func (this *recordStateObj) PositionalFields() []CDartObjectImpl { return this.f_positionalFields }
func (this *recordStateObj) SetPositionalFields(v []CDartObjectImpl) {
	rtAssertMutable(this.self)
	this.f_positionalFields = v
}
func (this *recordStateObj) NamedFields() *rtOrderedMap[string, CDartObjectImpl] {
	return this.f_namedFields
}
func (this *recordStateObj) SetNamedFields(v *rtOrderedMap[string, CDartObjectImpl]) {
	rtAssertMutable(this.self)
	this.f_namedFields = v
}
func (this *recordStateObj) Hash() int { return this.f_hashCode }
func init_RecordState(this *recordStateObj, self RecordState, positionalFields []CDartObjectImpl, namedFields *rtOrderedMap[string, CDartObjectImpl]) {
	this.self = self
	this.f_positionalFields = positionalFields
	this.f_namedFields = namedFields
	init_InstanceState(&this.instanceStateObj, self)
	this.f_hashCode = rtHashAllOf(func() []any {
		var _l152 []any
		_l152 = append(_l152, rtConvSlice[any, CDartObjectImpl](this.f_positionalFields)...)
		_l152 = append(_l152, rtConvSlice[any, CDartObjectImpl](this.f_namedFields.Values())...)
		return _l152
	}())
}

func NewRecordState(positionalFields []CDartObjectImpl, namedFields *rtOrderedMap[string, CDartObjectImpl]) RecordState {
	o := &recordStateObj{}
	init_RecordState(o, o, positionalFields, namedFields)
	return o
}

func (this *recordStateObj) TypeName() string {
	return "Record"
}

func (this *recordStateObj) Equal(other any) bool {
	if !(rtIs[RecordState](other)) {
		return false
	}
	var positionalCount int = len(this.f_positionalFields)
	var otherPositionalFields []CDartObjectImpl = other.(RecordState).PositionalFields()
	if len(otherPositionalFields) != positionalCount {
		return false
	}
	var namedCount int = this.f_namedFields.Len()
	var otherNamedFields *rtOrderedMap[string, CDartObjectImpl] = other.(RecordState).NamedFields()
	if otherNamedFields.Len() != namedCount {
		return false
	}
	for i := 0; i < positionalCount; i++ {
		if !rtEquals(this.f_positionalFields[i], otherPositionalFields[i]) {
			return false
		}
	}
	for _, entry := range this.f_namedFields.Entries() {
		var otherValue CDartObjectImpl = otherNamedFields.Get(entry.Key)
		if otherValue == nil {
			return false
		}
		if !rtEquals(entry.Value, otherValue) {
			return false
		}
	}
	return true
}

func (this *recordStateObj) ConvertToString() StringState {
	return StringState_UNKNOWN_VALUE
}

func (this *recordStateObj) EqualEqual(typeSystem TypeSystemImpl, rightOperand InstanceState) BoolState {
	return this.self.IsIdentical(typeSystem, rightOperand)
}

func (this *recordStateObj) GetField(name string) DartObject {
	var index *int = RecordTypeExtension_positionalFieldIndex(name)
	if index != nil && (*index) < len(this.f_positionalFields) {
		return this.f_positionalFields[(*index)]
	} else {
		return this.f_namedFields.Get(name)
	}
}

func (this *recordStateObj) HasPrimitiveEquality(featureSet FeatureSet) bool {
	return rtEvery(func() []CDartObjectImpl {
		var _l153 []CDartObjectImpl
		_l153 = append(_l153, this.f_positionalFields...)
		_l153 = append(_l153, this.f_namedFields.Values()...)
		return _l153
	}(), func(e CDartObjectImpl) bool {
		return e.HasPrimitiveEquality(featureSet)
	})
}

func (this *recordStateObj) IsIdentical(typeSystem TypeSystemImpl, rightOperand InstanceState) BoolState {
	if !rtEquals(this.self, rightOperand) {
		return BoolState_FALSE_STATE
	}
	return BoolState_UNKNOWN_VALUE
}

func (this *recordStateObj) String() string {
	var buffer *strings.Builder = &strings.Builder{}
	buffer.WriteString("(")
	var first bool = true
	for _, value := range this.f_positionalFields {
		if first {
			first = false
		} else {
			buffer.WriteString(", ")
		}
		buffer.WriteString(rtStr(value))
	}
	var entries []rtEntry[string, CDartObjectImpl] = rtCopy(this.f_namedFields.Entries())
	if len(entries) > 0 {
		rtSort(entries, func(first rtEntry[string, CDartObjectImpl], second rtEntry[string, CDartObjectImpl]) int {
			return rtCompare(first.Key, second.Key)
		})
		if !first {
			buffer.WriteString(", ")
			first = true
		}
		buffer.WriteString("{")
		for _, entry := range entries {
			if first {
				first = false
			} else {
				buffer.WriteString(", ")
			}
			buffer.WriteString(entry.Key)
			buffer.WriteString(": ")
			buffer.WriteString(rtStr(entry.Value))
		}
		buffer.WriteString("}")
	}
	buffer.WriteString(")")
	return rtStr(buffer)
}

type SetState interface {
	InstanceState
	Equal(other any) bool
	String() string
	_elementType() TypeImpl
	Elements() *rtHashSet[CDartObjectImpl]
	_isUnknown() bool
	Hash() int
	SetElements(v *rtHashSet[CDartObjectImpl])
	is_SetState()
}
type setStateObj struct {
	instanceStateObj
	self           SetState
	f__elementType TypeImpl
	f_elements     *rtHashSet[CDartObjectImpl]
	f__isUnknown   bool
	f_hashCode     int
}

func (this *setStateObj) is_SetState()                          {}
func (this *setStateObj) is_InstanceState()                     {}
func (this *setStateObj) _elementType() TypeImpl                { return this.f__elementType }
func (this *setStateObj) Elements() *rtHashSet[CDartObjectImpl] { return this.f_elements }
func (this *setStateObj) SetElements(v *rtHashSet[CDartObjectImpl]) {
	rtAssertMutable(this.self)
	this.f_elements = v
}
func (this *setStateObj) _isUnknown() bool { return this.f__isUnknown }
func (this *setStateObj) Hash() int        { return this.f_hashCode }
func init_SetState(this *setStateObj, self SetState, elementType TypeImpl, elements *rtHashSet[CDartObjectImpl], isUnknown bool) {
	this.self = self
	this.f_elements = elements
	this.f__elementType = elementType.ExtensionTypeErasure().(TypeImpl)
	this.f__isUnknown = isUnknown
	init_InstanceState(&this.instanceStateObj, self)
	this.f_hashCode = rtHashAllOf(this.f_elements.Items())
}

func NewSetState(elementType TypeImpl, elements *rtHashSet[CDartObjectImpl], isUnknown bool) SetState {
	o := &setStateObj{}
	init_SetState(o, o, elementType, elements, isUnknown)
	return o
}

func NewSetState_unknown(elementType TypeImpl) SetState {
	return NewSetState(elementType, rtNewHashSet[CDartObjectImpl](), true)
}

func (this *setStateObj) IsUnknown() bool {
	return this.f__isUnknown
}

func (this *setStateObj) TypeName() string {
	return "Set"
}

func (this *setStateObj) Equal(other any) bool {
	if rtIs[SetState](other) {
		var currentElements []CDartObjectImpl = rtCopy(this.f_elements.Items())
		var otherElements []CDartObjectImpl = rtCopy(other.(SetState).Elements().Items())
		var count int = len(currentElements)
		if len(otherElements) != count {
			return false
		} else if count == 0 {
			return true
		}
		for i := 0; i < count; i++ {
			if !rtEquals(currentElements[i], otherElements[i]) {
				return false
			}
		}
		return true
	}
	return false
}

func (this *setStateObj) ConvertToString() StringState {
	return StringState_UNKNOWN_VALUE
}

func (this *setStateObj) EqualEqual(typeSystem TypeSystemImpl, rightOperand InstanceState) BoolState {
	return this.self.IsIdentical(typeSystem, rightOperand)
}

func (this *setStateObj) HasPrimitiveEquality(featureSet FeatureSet) bool {
	return true
}

func (this *setStateObj) IsIdentical(typeSystem TypeSystemImpl, rightOperand InstanceState) BoolState {
	if this.self.IsUnknown() || rightOperand.IsUnknown() {
		return BoolState_UNKNOWN_VALUE
	}
	if !(rtIs[SetState](rightOperand)) {
		return BoolState_FALSE_STATE
	}
	return BoolState_from(typeSystem.Normalize(this.f__elementType) == typeSystem.Normalize(rightOperand.(SetState)._elementType()) && rtEquals(this.self, rightOperand.(SetState)))
}

func (this *setStateObj) String() string {
	var buffer *strings.Builder = &strings.Builder{}
	buffer.WriteString("{")
	var first bool = true
	for _, element := range this.f_elements.Items() {
		if first {
			first = false
		} else {
			buffer.WriteString(", ")
		}
		buffer.WriteString(rtStr(element))
	}
	buffer.WriteString("}")
	return rtStr(buffer)
}

type StringState interface {
	InstanceState
	Equal(other any) bool
	String() string
	Value() *string
	Hash() int
	is_StringState()
}
type stringStateObj struct {
	instanceStateObj
	self    StringState
	f_value *string
}

func (this *stringStateObj) is_StringState()   {}
func (this *stringStateObj) is_InstanceState() {}
func (this *stringStateObj) Value() *string    { return this.f_value }
func init_StringState(this *stringStateObj, self StringState, value *string) {
	this.self = self
	this.f_value = value
	init_InstanceState(&this.instanceStateObj, self)
}

func NewStringState(value *string) StringState {
	o := &stringStateObj{}
	init_StringState(o, o, value)
	return o
}

var StringState_UNKNOWN_VALUE StringState = NewStringState(nil)

func (this *stringStateObj) Hash() int {
	return func() int {
		if this.f_value == nil {
			return 0
		}
		return rtHash(this.f_value)
	}()
}

func (this *stringStateObj) IsBoolNumStringOrNull() bool {
	return true
}

func (this *stringStateObj) IsUnknown() bool {
	return this.f_value == nil
}

func (this *stringStateObj) TypeName() string {
	return "String"
}

func (this *stringStateObj) Equal(other any) bool {
	return rtIs[StringState](other) && (rtPtrEqP(this.f_value, other.(StringState).Value()))
}

func (this *stringStateObj) Concatenate(rightOperand InstanceState) StringState {
	if this.f_value == nil {
		return StringState_UNKNOWN_VALUE
	}
	if rtIs[StringState](rightOperand) {
		var rightValue *string = rightOperand.(StringState).Value()
		if rightValue == nil {
			return StringState_UNKNOWN_VALUE
		}
		return NewStringState(rtPtr(rtStr(this.f_value) + (*rightValue)))
	}
	return this.instanceStateObj.Concatenate(rightOperand)
}

func (this *stringStateObj) ConvertToString() StringState {
	return this.self
}

func (this *stringStateObj) EqualEqual(typeSystem TypeSystemImpl, rightOperand InstanceState) BoolState {
	return this.self.IsIdentical(typeSystem, rightOperand)
}

func (this *stringStateObj) HasPrimitiveEquality(featureSet FeatureSet) bool {
	return true
}

func (this *stringStateObj) IsIdentical(typeSystem TypeSystemImpl, rightOperand InstanceState) BoolState {
	if this.f_value == nil {
		return BoolState_UNKNOWN_VALUE
	}
	if rtIs[StringState](rightOperand) {
		var rightValue *string = rightOperand.(StringState).Value()
		if rightValue == nil {
			return BoolState_UNKNOWN_VALUE
		}
		return BoolState_from(rtPtrEq(this.f_value, (*rightValue)))
	}
	return BoolState_FALSE_STATE
}

func (this *stringStateObj) StringLength() IntState {
	if this.f_value == nil {
		return IntState_UNKNOWN_VALUE
	}
	return NewIntState(rtPtr(utf16Len(*this.f_value)))
}

func (this *stringStateObj) String() string {
	return func() string {
		if this.f_value == nil {
			return "-unknown-"
		}
		return "'" + rtStr(this.f_value) + "'"
	}()
}

type SymbolState interface {
	InstanceState
	Equal(other any) bool
	String() string
	Value() *string
	Hash() int
	is_SymbolState()
}
type symbolStateObj struct {
	instanceStateObj
	self    SymbolState
	f_value *string
}

func (this *symbolStateObj) is_SymbolState()   {}
func (this *symbolStateObj) is_InstanceState() {}
func (this *symbolStateObj) Value() *string    { return this.f_value }
func init_SymbolState(this *symbolStateObj, self SymbolState, value *string) {
	this.self = self
	this.f_value = value
	init_InstanceState(&this.instanceStateObj, self)
}

func NewSymbolState(value *string) SymbolState {
	o := &symbolStateObj{}
	init_SymbolState(o, o, value)
	return o
}

func (this *symbolStateObj) Hash() int {
	return func() int {
		if this.f_value == nil {
			return 0
		}
		return rtHash(this.f_value)
	}()
}

func (this *symbolStateObj) TypeName() string {
	return "Symbol"
}

func (this *symbolStateObj) Equal(other any) bool {
	return rtIs[SymbolState](other) && (rtPtrEqP(this.f_value, other.(SymbolState).Value()))
}

func (this *symbolStateObj) ConvertToString() StringState {
	if this.f_value == nil {
		return StringState_UNKNOWN_VALUE
	}
	return NewStringState(this.f_value)
}

func (this *symbolStateObj) EqualEqual(typeSystem TypeSystemImpl, rightOperand InstanceState) BoolState {
	return this.self.IsIdentical(typeSystem, rightOperand)
}

func (this *symbolStateObj) HasPrimitiveEquality(featureSet FeatureSet) bool {
	return true
}

func (this *symbolStateObj) IsIdentical(typeSystem TypeSystemImpl, rightOperand InstanceState) BoolState {
	if this.f_value == nil {
		return BoolState_UNKNOWN_VALUE
	}
	if rtIs[SymbolState](rightOperand) {
		var rightValue *string = rightOperand.(SymbolState).Value()
		if rightValue == nil {
			return BoolState_UNKNOWN_VALUE
		}
		return BoolState_from(rtPtrEq(this.f_value, (*rightValue)))
	}
	return BoolState_FALSE_STATE
}

func (this *symbolStateObj) String() string {
	return func() string {
		if this.f_value == nil {
			return "-unknown-"
		}
		return "#" + rtStr(this.f_value)
	}()
}

type TypeState interface {
	InstanceState
	Equal(other any) bool
	String() string
	Type() TypeImpl
	TypeNotExtensionTypeErased() TypeImpl
	Hash() int
	is_TypeState()
}
type typeStateObj struct {
	instanceStateObj
	self                         TypeState
	f_type                       TypeImpl
	f_typeNotExtensionTypeErased TypeImpl
}

func (this *typeStateObj) is_TypeState()     {}
func (this *typeStateObj) is_InstanceState() {}
func (this *typeStateObj) Type() TypeImpl    { return this.f_type }
func (this *typeStateObj) TypeNotExtensionTypeErased() TypeImpl {
	return this.f_typeNotExtensionTypeErased
}
func NewTypeState(type_ TypeImpl) TypeState {
	return NewTypeState_(func() TypeImpl {
		if _t154 := type_; _t154 != nil {
			return _t154.ExtensionTypeErasure().(TypeImpl)
		}
		return nil
	}(), type_)
}

func init_TypeState_(this *typeStateObj, self TypeState, type_ TypeImpl, typeNotExtensionTypeErased TypeImpl) {
	this.self = self
	this.f_type = type_
	this.f_typeNotExtensionTypeErased = typeNotExtensionTypeErased
	init_InstanceState(&this.instanceStateObj, self)
}

func NewTypeState_(type_ TypeImpl, typeNotExtensionTypeErased TypeImpl) TypeState {
	o := &typeStateObj{}
	init_TypeState_(o, o, type_, typeNotExtensionTypeErased)
	return o
}

func (this *typeStateObj) Hash() int {
	return func() int {
		if _v155 := func() *int {
			if _t156 := this.f_type; _t156 != nil {
				return rtPtr(rtHash(_t156))
			}
			return nil
		}(); _v155 != nil {
			return *_v155
		}
		return 0
	}()
}

func (this *typeStateObj) TypeName() string {
	return "Type"
}

func (this *typeStateObj) Equal(other any) bool {
	return rtIs[TypeState](other) && (this.f_type == other.(TypeState).Type())
}

func (this *typeStateObj) ConvertToString() StringState {
	{
		_s157 := this.f_type
		_ = _s157
		if _s157 != nil {
			var type_ TypeImpl = _s157
			return NewStringState(rtPtr(type_.GetDisplayString(false, false, true)))
		}
	}
	return StringState_UNKNOWN_VALUE
}

func (this *typeStateObj) EqualEqual(typeSystem TypeSystemImpl, rightOperand InstanceState) BoolState {
	return this.self.IsIdentical(typeSystem, rightOperand)
}

func (this *typeStateObj) HasPrimitiveEquality(featureSet FeatureSet) bool {
	return true
}

func (this *typeStateObj) IsIdentical(typeSystem TypeSystemImpl, rightOperand InstanceState) BoolState {
	var type_ TypeImpl = this.self.Type()
	if type_ == nil {
		return BoolState_UNKNOWN_VALUE
	}
	if rtIs[TypeState](rightOperand) {
		var rightType TypeImpl = rightOperand.(TypeState).Type()
		if rightType == nil {
			return BoolState_UNKNOWN_VALUE
		}
		return BoolState_from(typeSystem.RuntimeTypesEqual(type_, rightType))
	}
	return BoolState_FALSE_STATE
}

func (this *typeStateObj) String() string {
	return func() string {
		if _v158 := func() *string {
			if _t159 := this.f_type; _t159 != nil {
				return rtPtr(_t159.GetDisplayString(false, false, true))
			}
			return nil
		}(); _v158 != nil {
			return *_v158
		}
		return "-unknown-"
	}()
}

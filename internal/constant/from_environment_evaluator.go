// Ported from analyzer/lib/src/dart/constant/from_environment_evaluator.dart (first by tool/portgen, then by hand).

package constant

import (
	. "github.com/codenameakshay/dartgo/internal/model"
)

type FromEnvironmentEvaluator interface {
	GetBool(name *string, defaultValue CDartObjectImpl) CDartObjectImpl
	GetInt(name *string, defaultValue CDartObjectImpl) CDartObjectImpl
	GetString(name *string, defaultValue CDartObjectImpl) CDartObjectImpl
	HasEnvironment(name *string) CDartObjectImpl
	_typeSystem() TypeSystemImpl
	_declaredVariables() DeclaredVariables
	is_FromEnvironmentEvaluator()
}
type fromEnvironmentEvaluatorObj struct {
	self                 FromEnvironmentEvaluator
	f__typeSystem        TypeSystemImpl
	f__declaredVariables DeclaredVariables
}

func (this *fromEnvironmentEvaluatorObj) is_FromEnvironmentEvaluator() {}
func (this *fromEnvironmentEvaluatorObj) _typeSystem() TypeSystemImpl  { return this.f__typeSystem }
func (this *fromEnvironmentEvaluatorObj) _declaredVariables() DeclaredVariables {
	return this.f__declaredVariables
}
func init_FromEnvironmentEvaluator(this *fromEnvironmentEvaluatorObj, self FromEnvironmentEvaluator, typeSystem TypeSystemImpl, declaredVariables DeclaredVariables) {
	this.self = self
	this.f__typeSystem = typeSystem
	this.f__declaredVariables = declaredVariables
}

func NewFromEnvironmentEvaluator(typeSystem TypeSystemImpl, declaredVariables DeclaredVariables) FromEnvironmentEvaluator {
	o := &fromEnvironmentEvaluatorObj{}
	init_FromEnvironmentEvaluator(o, o, typeSystem, declaredVariables)
	return o
}

func (this *fromEnvironmentEvaluatorObj) GetBool(name *string, defaultValue CDartObjectImpl) CDartObjectImpl {
	var str *string = func() *string {
		if name != nil {
			return declaredGet(this.f__declaredVariables, (*name))
		}
		return nil
	}()
	if rtPtrEq(str, "true") {
		return NewDartObjectImpl(this.f__typeSystem, this.f__typeSystem.TypeProvider().BoolType().(InterfaceTypeImpl), BoolState_TRUE_STATE, nil)
	}
	if rtPtrEq(str, "false") {
		return NewDartObjectImpl(this.f__typeSystem, this.f__typeSystem.TypeProvider().BoolType().(InterfaceTypeImpl), BoolState_FALSE_STATE, nil)
	}
	if defaultValue != nil {
		return defaultValue
	}
	return NewDartObjectImpl(this.f__typeSystem, this.f__typeSystem.TypeProvider().BoolType().(InterfaceTypeImpl), BoolState_FALSE_STATE, nil)
}

func (this *fromEnvironmentEvaluatorObj) GetInt(name *string, defaultValue CDartObjectImpl) CDartObjectImpl {
	var str *string = func() *string {
		if name != nil {
			return declaredGet(this.f__declaredVariables, (*name))
		}
		return nil
	}()
	if str != nil {
		var _tr160 CDartObjectImpl
		var _tr160d bool
		func() {
			defer func() {
				if _r161 := recover(); _r161 != nil {
					if rtIs[any](_r161) {
					} else {
						panic(_r161)
					}
				}
			}()
			var value int = rtParseInt((*str))
			_tr160 = NewDartObjectImpl(this.f__typeSystem, this.f__typeSystem.TypeProvider().IntType().(InterfaceTypeImpl), NewIntState(rtPtr(value)), nil)
			_tr160d = true
			return
		}()
		if _tr160d {
			return _tr160
		}
	}
	if defaultValue != nil {
		return defaultValue
	}
	return NewDartObjectImpl(this.f__typeSystem, this.f__typeSystem.TypeProvider().IntType().(InterfaceTypeImpl), NewIntState(rtPtr(0)), nil)
}

func (this *fromEnvironmentEvaluatorObj) GetString(name *string, defaultValue CDartObjectImpl) CDartObjectImpl {
	var str *string = func() *string {
		if name != nil {
			return declaredGet(this.f__declaredVariables, (*name))
		}
		return nil
	}()
	if str != nil {
		return NewDartObjectImpl(this.f__typeSystem, this.f__typeSystem.TypeProvider().StringType().(InterfaceTypeImpl), NewStringState(rtPtr((*str))), nil)
	}
	if defaultValue != nil {
		return defaultValue
	}
	return NewDartObjectImpl(this.f__typeSystem, this.f__typeSystem.TypeProvider().StringType().(InterfaceTypeImpl), NewStringState(rtPtr("")), nil)
}

func (this *fromEnvironmentEvaluatorObj) HasEnvironment(name *string) CDartObjectImpl {
	var value bool = name != nil && declaredGet(this.f__declaredVariables, (*name)) != nil
	return NewDartObjectImpl(this.f__typeSystem, this.f__typeSystem.TypeProvider().BoolType().(InterfaceTypeImpl), NewBoolState(rtPtr(value)), nil)
}

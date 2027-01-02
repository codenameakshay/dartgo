package verify

import (
	. "github.com/codenameakshay/dartgo/internal/model"
	"github.com/codenameakshay/dartgo/internal/sdkver"
)

// before314 reports whether the target SDK is older than Dart 3.14.
func before314() bool { return sdkver.Before(3, 14, 0) }

// before313 reports whether the target SDK is older than Dart 3.13.
func before313() bool { return sdkver.Before(3, 13, 0) }

// before312 reports whether the target SDK is older than Dart 3.12.
func before312() bool { return sdkver.Before(3, 12, 0) }

// constructorNameAsWritten is the constructor's name with its import prefix and without type
// arguments, which Dart 3.13 and older print where later ones print the display name.
func constructorNameAsWritten(name ConstructorName) string {
	s := name.Type().Name().Lexeme()
	if prefix := name.Type().ImportPrefix(); prefix != nil {
		s = prefix.Name().Lexeme() + "." + s
	}
	if name.Name() != nil {
		s += "." + name.Name().Name()
	}
	return s
}

// olderVerifyMapLiteralEntry is _verifyMapLiteralEntry up to Dart 3.13: a void key or value
// stops the other checks of the entry.
func (this *literalElementVerifierObj) olderVerifyMapLiteralEntry(entry MapLiteralEntry) {
	var mapKeyType TypeImpl = this.self.MapKeyType()
	var keyType TypeImpl = ExpressionExtension_typeOrThrow(entry.Key())
	if entry.KeyQuestion() != nil && rtIs[VoidType](keyType) {
		this.f__errorVerifier.CheckForUseOfVoidResult(entry.Key())
		return
	}
	if !(rtIs[VoidType](mapKeyType)) && this.f__errorVerifier.CheckForUseOfVoidResult(entry.Key()) {
		return
	}
	var mapValueType TypeImpl = this.self.MapValueType()
	var valueType TypeImpl = ExpressionExtension_typeOrThrow(entry.Value())
	if entry.ValueQuestion() != nil && rtIs[VoidType](valueType) {
		this.f__errorVerifier.CheckForUseOfVoidResult(entry.Value())
		return
	}
	if !(rtIs[VoidType](mapValueType)) && this.f__errorVerifier.CheckForUseOfVoidResult(entry.Value()) {
		return
	}
	if entry.KeyQuestion() != nil {
		keyType = this.f_typeSystem.PromoteToNonNull(keyType).(TypeImpl)
	}
	if !this.f_typeSystem.IsAssignableTo(keyType, mapKeyType, this.self._strictCasts()) {
		if entry.KeyQuestion() == nil && this.f_typeSystem.IsAssignableTo(keyType, this.f_typeSystem.MakeNullable(mapKeyType), this.self._strictCasts()) {
			LiterateDiagnosticReporter_report(this.f__diagnosticReporter, MapKeyTypeNotAssignableNullability.WithArguments()(keyType, mapKeyType).At(entry.Key()))
		} else {
			LiterateDiagnosticReporter_report(this.f__diagnosticReporter, MapKeyTypeNotAssignable.WithArguments()(keyType, mapKeyType).At(entry.Key()))
		}
	}
	if entry.ValueQuestion() != nil {
		valueType = this.f_typeSystem.PromoteToNonNull(valueType).(TypeImpl)
	}
	if !this.f_typeSystem.IsAssignableTo(valueType, mapValueType, this.self._strictCasts()) {
		if entry.ValueQuestion() == nil && this.f_typeSystem.IsAssignableTo(valueType, this.f_typeSystem.MakeNullable(mapValueType), this.self._strictCasts()) {
			LiterateDiagnosticReporter_report(this.f__diagnosticReporter, MapValueTypeNotAssignableNullability.WithArguments()(valueType, mapValueType).At(entry.Value()))
		} else {
			LiterateDiagnosticReporter_report(this.f__diagnosticReporter, MapValueTypeNotAssignable.WithArguments()(valueType, mapValueType).At(entry.Value()))
		}
	}
}

// olderBoolConstValue is _maybeGetBoolConstValue, which Dart 3.13 and older use for isLeaf.
func olderBoolConstValue(expr ASTExpression) bool {
	value := olderMaybeBoolConstValue(expr)
	return value != nil && *value
}

func olderMaybeBoolConstValue(expr ASTExpression) *bool {
	if rtIs[BooleanLiteral](expr) {
		return rtPtr(expr.(BooleanLiteral).Value())
	}
	if rtIs[Identifier](expr) {
		var element Element = nodeElement(expr.(Identifier))
		if rtIs[VariableElement](element) && element.(VariableElement).IsConst() {
			return func() *bool {
				if _t654 := element.(VariableElement).ComputeConstantValue(); _t654 != nil {
					return dartObjectToBoolValue(_t654)
				}
				return nil
			}()
		}
		if rtIs[PropertyAccessorElement](element) {
			var variable PropertyInducingElement = element.(PropertyAccessorElement).Variable()
			if variable.IsConst() {
				return func() *bool {
					if _t655 := variable.ComputeConstantValue(); _t655 != nil {
						return dartObjectToBoolValue(_t655)
					}
					return nil
				}()
			}
		}
	}
	return nil
}

// olderFutureThenOnError checks the onError handler of Future.then up to Dart 3.12, which did not
// check what it returns.
func (this *errorHandlerVerifierObj) olderFutureThenOnError(argument NamedArgument) {
	callback := argument.ArgumentExpression()
	if t, ok := callback.StaticType().(FunctionTypeImpl); ok {
		this.self._checkErrorHandlerFunctionType(argument, callback, t, this.f__typeProvider.VoidType().(VoidTypeImpl), rtIs[FunctionExpression](callback))
	}
}

func (this *errorHandlerVerifierObj) olderCheckReturnType(expectedType, returnType TypeImpl, callback ASTExpression) {
	if !this.f__typeSystem.IsAssignableTo(returnType, expectedType, this.f__strictCasts) {
		LiterateDiagnosticReporter_report(this.f__diagnosticReporter, ReturnTypeInvalidForCatchError.WithArguments()(returnType, expectedType).At(callback))
	}
}

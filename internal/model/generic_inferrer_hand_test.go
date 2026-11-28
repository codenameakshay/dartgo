package model

import "github.com/codenameakshay/dartgo/internal/diagnostic"

func (this *genericFunctionInferenceTestObj) _inferCall(ft FunctionTypeImpl, arguments []TypeImpl, expectError bool, returnType TypeImpl) []DartType {
	reporter := diagnostic.NewReporter()
	inferrer := this.f_typeSystem.SetupGenericTypeInference(returnType, nil, ft.ReturnType().(TypeImpl), reporter, nil, true, true, false, nil, false, false,
		rtConvSlice[TypeParameterElementImpl, TypeParameterElement](ft.TypeParameters()), this.f_typeSystemOperations)
	inferrer.ConstrainArguments2(arguments, nil, rtConvSlice[InternalFormalParameterElement, FormalParameterElement](ft.FormalParameters()))
	typeArguments := inferrer.ChooseFinalTypes()
	if expectError {
		if len(reporter.Diagnostics) != 1 || reporter.Diagnostics[0].Code != diagnostic.CouldNotInfer.DiagnosticCode() {
			currentT.Errorf("expected exactly 1 could not infer error, got %v", reporter.Diagnostics)
		}
	} else if len(reporter.Diagnostics) != 0 {
		currentT.Errorf("did not expect any errors, got %v", reporter.Diagnostics)
	}
	return rtConvSlice[DartType, TypeImpl](typeArguments)
}

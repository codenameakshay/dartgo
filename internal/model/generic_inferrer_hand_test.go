package model

type recordingDiagnosticReporter struct {
	DiagnosticReporterBase
	diagnostics []Diagnostic
}

func (r *recordingDiagnosticReporter) ReportDiagnostic(d Diagnostic) {
	r.diagnostics = append(r.diagnostics, d)
}

func (this *genericFunctionInferenceTestObj) _inferCall(ft FunctionTypeImpl, arguments []TypeImpl, expectError bool, returnType TypeImpl) []DartType {
	reporter := &recordingDiagnosticReporter{}
	inferrer := this.f_typeSystem.SetupGenericTypeInference(returnType, nil, ft.ReturnType().(TypeImpl), reporter, "null", true, true, false, nil, false, false,
		rtConvSlice[TypeParameterElementImpl, TypeParameterElement](ft.TypeParameters()), this.f_typeSystemOperations)
	inferrer.ConstrainArguments2(arguments, nil, rtConvSlice[InternalFormalParameterElement, FormalParameterElement](ft.FormalParameters()))
	typeArguments := inferrer.ChooseFinalTypes()
	if expectError {
		if len(reporter.diagnostics) != 1 || reporter.diagnostics[0].(reportedDiagnostic).Code != "could_not_infer" {
			currentT.Errorf("expected exactly 1 could not infer error, got %v", reporter.diagnostics)
		}
	} else if len(reporter.diagnostics) != 0 {
		currentT.Errorf("did not expect any errors, got %v", reporter.diagnostics)
	}
	return rtConvSlice[DartType, TypeImpl](typeArguments)
}

package model

import "github.com/codenameakshay/dartgo/internal/flow"

type ConstraintGenerationSource int

const (
	ConstraintGenerationSource_argument ConstraintGenerationSource = iota
	ConstraintGenerationSource_genericFunctionInContext
	ConstraintGenerationSource_returnType
)

type inferenceLogWriterIface interface {
	EnterConstraintGeneration(source ConstraintGenerationSource, a TypeImpl, b TypeImpl)
	ExitConstraintGeneration()
	EnterGenericInference(typeParameters []flow.SharedTypeParameter, fnType FunctionTypeImpl)
	ExitGenericInference(failed bool, d bool, finalTypes []flow.SharedType)
	RecordGeneratedConstraint(typeParameter TypeParameterElementImpl, constraint MergedTypeConstraint)
	RecordPreliminaryTypes(types []flow.SharedType)
}

func InferenceLogWriter() inferenceLogWriterIface { return nil }

// _reportInferenceFailure needs the syntax tree (parents of the error entity); the diagnostic is not reported yet.
func (this *genericInferrerObj) _reportInferenceFailure(diagnosticReporter DiagnosticReporter, errorEntity SyntacticEntity, genericMetadataIsEnabled bool) {
}

type LocatableDiagnostic struct{ Code, Message string }

func (d LocatableDiagnostic) At(entity SyntacticEntity) Diagnostic {
	return reportedDiagnostic{LocatableDiagnostic: d, Entity: entity}
}

type reportedDiagnostic struct {
	LocatableDiagnostic
	Entity SyntacticEntity
}

type couldNotInferCode struct{}

var CouldNotInfer couldNotInferCode

func (couldNotInferCode) WithArguments() func(string, string) LocatableDiagnostic {
	return func(message string, name string) LocatableDiagnostic {
		return LocatableDiagnostic{Code: "could_not_infer", Message: "Couldn't infer type parameter '" + name + "'." + message}
	}
}

func LiterateDiagnosticReporter_report(reporter DiagnosticReporter, d Diagnostic) Diagnostic {
	if r, ok := reporter.(interface {
		ReportDiagnostic(d Diagnostic)
	}); ok {
		r.ReportDiagnostic(d)
	}
	return d
}

func Max[T int | float64](a, b T) T {
	if a > b {
		return a
	}
	return b
}

// A list read out of a map and appended to is written back: the translator aliases it as a local.
func (this *genericInferrerObj) _tryMatchSubtypeOf(t1 TypeImpl, t2 TypeImpl, origin TypeConstraintOrigin, covariant bool, nodeForTesting AstNodeImpl) bool {
	gatherer := NewTypeConstraintGatherer(this.f_dataForTesting, this.f_inferenceUsingBoundsIsEnabled, this.f__typeParameters, this.f__typeSystemOperations)
	success := gatherer.PerformSubtypeConstraintGenerationInternal(t1, t2, nodeForTesting, !covariant)
	if success {
		constraints := map[TypeParameterElementImpl]MergedTypeConstraint{}
		for k, v := range gatherer.ComputeConstraints().ToMap() {
			constraints[any(k).(TypeParameterElementImpl)] = v
		}
		for i, typeParameter := range this.f__typeParameters {
			constraint := constraints[typeParameter]
			if constraint != nil && !constraint.IsEmpty(this.f__typeSystemOperations) && rtEquals(this.f__typesInferredSoFar[i], UnknownInferredType_instance) {
				constraint.SetOrigin(origin)
				this.f__constraints.Put(typeParameter, append(this.f__constraints.Get(typeParameter), constraint))
				if w := InferenceLogWriter(); w != nil {
					w.RecordGeneratedConstraint(typeParameter, constraint)
				}
			}
		}
	}
	return success
}

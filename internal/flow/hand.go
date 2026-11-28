package flow

import "reflect"

func isAbsentArgument(value any) bool {
	v := reflect.ValueOf(value)
	switch v.Kind() {
	case reflect.Invalid:
		return true
	case reflect.Pointer, reflect.Chan, reflect.UnsafePointer:
		return v.IsZero()
	default:
		return false
	}
}

func addNonPromotionReason(reasons map[SharedTypeView]NonPromotionReason, typ SharedTypeView, reason NonPromotionReason, replace bool) {
	for key := range reasons {
		if key.Equal(typ) {
			if replace {
				reasons[key] = reason
			}
			return
		}
	}
	reasons[typ] = reason
}

type TypeAnalyzerOptions struct {
	PatternsEnabled                       bool
	InferenceUpdate3Enabled               bool
	RespectImplicitlyTypedVarInitializers bool
	FieldPromotionEnabled                 bool
	InferenceUpdate4Enabled               bool
	ThisPromotionEnabled                  bool
	SoundFlowAnalysisEnabled              bool
}

type PromotionKeyStoreBase interface {
	MakeTemporaryKey() int
	ThisPromotionKey() int
}

func asNode[N comparable, S comparable](s S) N { return any(s).(N) }

func NewTypeAnalyzerOptions(fieldPromotionEnabled, inferenceUpdate3Enabled, inferenceUpdate4Enabled, patternsEnabled, respectImplicitlyTypedVarInitializers, soundFlowAnalysisEnabled, thisPromotionEnabled bool) TypeAnalyzerOptions {
	return TypeAnalyzerOptions{
		PatternsEnabled:                       patternsEnabled,
		InferenceUpdate3Enabled:               inferenceUpdate3Enabled,
		RespectImplicitlyTypedVarInitializers: respectImplicitlyTypedVarInitializers,
		FieldPromotionEnabled:                 fieldPromotionEnabled,
		InferenceUpdate4Enabled:               inferenceUpdate4Enabled,
		ThisPromotionEnabled:                  thisPromotionEnabled,
		SoundFlowAnalysisEnabled:              soundFlowAnalysisEnabled,
	}
}
